package handlers

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/chat"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/clients"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/contactpoints"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/contactrequest"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/converter"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/distributionaccess"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/identity"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/metadatasync"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/organizations"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/portalconfigurator"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/resource"
	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/validate"
	"go.opentelemetry.io/otel/trace"
)

// ogenHandler is the HTTP boundary. Pure proxy operations call the concrete
// Scientific Metadata client; identity orchestration remains in identity.Service.
type ogenHandler struct {
	scientificMetadataClient *clients.ScientificMetadata
	portalConfigurator       *portalconfigurator.Service
	identity                 *identity.Service
	distributionAccess       *distributionaccess.Service
	contactRequest           *contactrequest.Service
	resource                 *resource.Service
	converter                *converter.Service
	log                      *slog.Logger
	organizations            *organizations.Service
	contactPoints            *contactpoints.Service
	metadataSync             *metadatasync.Worker
	chat                     *chat.Service
	capabilities             domain.Capabilities
}

func NewOgenHandler(
	identity *identity.Service,
	scientificMetadataClient *clients.ScientificMetadata,
	portalConfigurator *portalconfigurator.Service,
	distributionAccess *distributionaccess.Service,
	contactRequest *contactrequest.Service,
	resources *resource.Service,
	converter *converter.Service,
	log *slog.Logger,
	organizationService *organizations.Service,
	contactPointService *contactpoints.Service,
	metadataSync *metadatasync.Worker,
	chatService *chat.Service,
	capabilities domain.Capabilities,
) *ogenHandler {
	return &ogenHandler{
		scientificMetadataClient: scientificMetadataClient,
		portalConfigurator:       portalConfigurator,
		identity:                 identity,
		distributionAccess:       distributionAccess,
		contactRequest:           contactRequest,
		resource:                 resources,
		converter:                converter,
		log:                      log,
		organizations:            organizationService,
		contactPoints:            contactPointService,
		metadataSync:             metadataSync,
		chat:                     chatService,
		capabilities:             capabilities,
	}
}

var _ orchestratorapi.Handler = (*ogenHandler)(nil)

func (h *ogenHandler) NewError(ctx context.Context, err error) *orchestratorapi.OrchestratorErrorStatusCode {
	status, response := problemResponse(ctx, err)
	reportHTTPError(h.log, ctx, err, status)
	return &orchestratorapi.OrchestratorErrorStatusCode{
		StatusCode: status,
		Response:   response,
	}
}

// problemResponse maps an error to the Orchestrator HTTP status and Problem body.
func problemResponse(ctx context.Context, err error) (int, orchestratorapi.Problem) {
	appErr := applicationError(err)
	status := apperror.HTTPStatus(appErr.Code)
	problem := orchestratorapi.Problem{
		Type:   string(appErr.Code),
		Title:  http.StatusText(status),
		Status: status,
		Detail: orchestratorapi.NewOptString(appErr.Detail),
	}
	if appErr.Target != "" {
		problem.Target = orchestratorapi.NewOptString(appErr.Target)
	}
	spanContext := trace.SpanContextFromContext(ctx)
	if spanContext.TraceID().IsValid() {
		problem.Instance = orchestratorapi.NewOptString(spanContext.TraceID().String())
	}
	return status, problem
}

// applicationError normalizes transport and application errors to a safe AppError.
func applicationError(err error) *apperror.AppError {
	if appErr, ok := errors.AsType[*apperror.AppError](err); ok {
		if !apperror.Known(appErr.Code) {
			return apperror.Default(apperror.CodeInternal)
		}
		safe := apperror.New(appErr.Code, appErr.Detail)
		safe.Target = appErr.Target
		return safe
	}

	if maxBytesErr, ok := errors.AsType[*http.MaxBytesError](err); ok {
		return apperror.New(apperror.CodeRequestTooLarge, fmt.Sprintf("Request body exceeds %d bytes.", maxBytesErr.Limit))
	}

	if _, ok := errors.AsType[*validate.InvalidContentTypeError](err); ok {
		return apperror.Default(apperror.CodeUnsupportedMedia)
	}

	if paramErr, ok := errors.AsType[*ogenerrors.DecodeParamError](err); ok {
		target, fieldErr := validationLeaf(paramErr.Err, paramErr.Name)
		return apperror.Field(target, validationDetail(fieldErr), err)
	}

	requestErr, decodeRequest := errors.AsType[*ogenerrors.DecodeRequestError](err)
	var bodyTarget string
	if decodeRequest {
		switch orchestratorapi.OperationName(requestErr.OperationName()) {
		case orchestratorapi.AccessDistributionOperation, orchestratorapi.PrepareDistributionOperation:
			bodyTarget = strings.Join(decodedBodyFields(err), ".")
		}
	}

	validationErr, ok := errors.AsType[*validate.Error](err)
	if ok && len(validationErr.Fields) > 0 {
		target, fieldErr := validationLeaf(validationErr, bodyTarget)
		return apperror.Field(target, validationDetail(fieldErr), err)
	}

	_, decodeParams := errors.AsType[*ogenerrors.DecodeParamsError](err)
	if decodeRequest || decodeParams {
		if target := decodedURITarget(err); target != "" {
			return apperror.Field(target, "Value must be a valid URI.", err)
		}
		if bodyTarget != "" {
			if _, ok := errors.AsType[*time.ParseError](err); ok {
				return apperror.Field(bodyTarget, "Value must be a valid RFC 3339 timestamp.", err)
			}
			return apperror.Field(bodyTarget, "Value is invalid.", err)
		}
		return apperror.New(apperror.CodeValidationFailed, "The request is invalid.")
	}

	switch {
	case errors.Is(err, ogenerrors.ErrSecurityRequirementIsNotSatisfied):
		return apperror.Default(apperror.CodeUnauthenticated)
	case errors.Is(err, context.DeadlineExceeded):
		return apperror.Default(apperror.CodeUpstreamTimeout)
	default:
		return apperror.Default(apperror.CodeInternal)
	}
}

func validationLeaf(err error, target string) (string, error) {
	validationErr, ok := errors.AsType[*validate.Error](err)
	if !ok || len(validationErr.Fields) == 0 {
		return target, err
	}
	field := validationErr.Fields[0]
	switch {
	case strings.HasPrefix(field.Name, "["):
		target += field.Name
	case target == "":
		target = field.Name
	default:
		target += "." + field.Name
	}
	return validationLeaf(field.Error, target)
}

func validationDetail(err error) string {
	if errors.Is(err, validate.ErrFieldRequired) {
		return "Field is required."
	}
	if minLengthErr, ok := errors.AsType[*validate.MinLengthError](err); ok {
		if minLengthErr.Len == 0 {
			return "Field must not be blank."
		}
		return fmt.Sprintf("Must contain at least %d characters.", minLengthErr.MinLength)
	}
	if maxLengthErr, ok := errors.AsType[*validate.MaxLengthError](err); ok {
		return fmt.Sprintf("Must contain no more than %d characters.", maxLengthErr.MaxLength)
	}
	if _, ok := errors.AsType[*validate.NoRegexMatchError](err); ok {
		return "Value has an invalid format."
	}
	if _, ok := errors.AsType[*validate.DuplicateItemsError](err); ok {
		return "Items must be unique."
	}
	return "Value is invalid."
}
