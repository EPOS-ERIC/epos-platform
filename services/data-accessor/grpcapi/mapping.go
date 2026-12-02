package grpcapi

import (
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	dataaccessorv1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/data_accessor/v1"
	"github.com/EPOS-ERIC/epos-platform/services/data-accessor/domain"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toDomainRetrievalInput(request *dataaccessorv1.RetrieveStreamRequest) (domain.RetrievalInput, error) {
	if request == nil {
		return domain.RetrievalInput{}, apperror.Field("request", "Request is required.", nil)
	}
	method, err := toDomainHTTPMethod(request.GetMethod())
	if err != nil {
		return domain.RetrievalInput{}, err
	}
	resourceID, err := uuid.Parse(request.GetResourceId())
	if err != nil {
		return domain.RetrievalInput{}, apperror.Field("resource_id", "Value is invalid.", err)
	}
	versionID, err := uuid.Parse(request.GetVersionId())
	if err != nil {
		return domain.RetrievalInput{}, apperror.Field("version_id", "Value is invalid.", err)
	}
	retrievalInput := domain.RetrievalInput{
		ResourceID:      resourceID,
		VersionID:       versionID,
		Method:          method,
		URL:             request.GetUrl(),
		Headers:         request.GetHeaders(),
		Body:            request.GetBody(),
		SkipPersistence: request.GetSkipPersistence(),
	}
	return retrievalInput, nil
}

func toDomainHTTPMethod(method dataaccessorv1.HTTPMethod) (string, error) {
	switch method {
	case dataaccessorv1.HTTPMethod_HTTP_METHOD_UNSPECIFIED:
		return "", nil
	case dataaccessorv1.HTTPMethod_HTTP_METHOD_GET:
		return "GET", nil
	case dataaccessorv1.HTTPMethod_HTTP_METHOD_POST:
		return "POST", nil
	case dataaccessorv1.HTTPMethod_HTTP_METHOD_PUT:
		return "PUT", nil
	case dataaccessorv1.HTTPMethod_HTTP_METHOD_DELETE:
		return "DELETE", nil
	default:
		return "", apperror.Field("method", "Value is invalid.", fmt.Errorf("method is invalid"))
	}
}

func toProtoRetrievalRecord(record domain.RetrievalRecord) *dataaccessorv1.RetrievalRecord {
	resourceID := ""
	if record.ResourceID != uuid.Nil {
		resourceID = record.ResourceID.String()
	}
	versionID := ""
	if record.VersionID != uuid.Nil {
		versionID = record.VersionID.String()
	}
	return &dataaccessorv1.RetrievalRecord{
		Id:               record.ID,
		Method:           record.Method,
		UrlTemplate:      record.URLTemplate,
		GeneratedUrl:     record.GeneratedURL,
		HttpStatus:       int32(record.HTTPStatus),
		ContentType:      record.ContentType,
		IsBinary:         record.IsBinary,
		PayloadHash:      record.PayloadHash,
		PayloadSizeBytes: record.PayloadSize,
		UsedAuth:         record.UsedAuth,
		FetchedAt:        timestamppb.New(record.FetchedAt),
		CreatedAt:        timestamppb.New(record.CreatedAt),
		ResourceId:       resourceID,
		VersionId:        versionID,
		OutputParameters: toProtoOutputParameters(record.OutputParameters),
	}
}

func toProtoOutputParameters(parameters []domain.OutputParameter) []*dataaccessorv1.OutputParameter {
	output := make([]*dataaccessorv1.OutputParameter, 0, len(parameters))
	for _, parameter := range parameters {
		kind, ok := toProtoOutputParameterKind(parameter.Kind)
		if !ok {
			continue
		}
		output = append(output, &dataaccessorv1.OutputParameter{Name: parameter.Name, Kind: kind})
	}
	return output
}

func toProtoOutputParameterKind(kind string) (dataaccessorv1.OutputParameterKind, bool) {
	switch kind {
	case "STRING":
		return dataaccessorv1.OutputParameterKind_OUTPUT_PARAMETER_KIND_STRING, true
	case "BOOLEAN":
		return dataaccessorv1.OutputParameterKind_OUTPUT_PARAMETER_KIND_BOOLEAN, true
	case "INTEGER":
		return dataaccessorv1.OutputParameterKind_OUTPUT_PARAMETER_KIND_INTEGER, true
	case "FLOAT":
		return dataaccessorv1.OutputParameterKind_OUTPUT_PARAMETER_KIND_FLOAT, true
	case "DATETIME":
		return dataaccessorv1.OutputParameterKind_OUTPUT_PARAMETER_KIND_DATETIME, true
	case "JSON":
		return dataaccessorv1.OutputParameterKind_OUTPUT_PARAMETER_KIND_JSON, true
	case "BINARY":
		return dataaccessorv1.OutputParameterKind_OUTPUT_PARAMETER_KIND_BINARY, true
	default:
		return dataaccessorv1.OutputParameterKind_OUTPUT_PARAMETER_KIND_UNSPECIFIED, false
	}
}
