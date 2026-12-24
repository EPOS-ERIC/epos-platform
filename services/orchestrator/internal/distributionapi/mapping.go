// Package distributionapi maps distribution requests for the HTTP API and MCP.
package distributionapi

import (
	"maps"
	"math"
	"net/url"
	"unicode/utf8"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/EPOS-ERIC/epos-platform/services/orchestrator/domain"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
)

type distributionRequestFields interface {
	GetParameters() orchestratorapi.DistributionAccessParameters
	GetOutputFormat() orchestratorapi.OptDistributionOutputFormat
	GetBbox() orchestratorapi.DistributionBBox
	GetTemporalRange() orchestratorapi.OptDistributionTemporalRange
}

func FromAPIDistributionAccess(request orchestratorapi.DistributionAccessRequest, id uuid.UUID) (domain.AccessRequest, error) {
	var fields distributionRequestFields
	var variant domain.WebServiceAccessInput
	var conversionID orchestratorapi.OptDistributionConversionID
	switch request.Type {
	case orchestratorapi.HTTPDistributionAccessRequestDistributionAccessRequest:
		value := &request.HTTPDistributionAccessRequest
		fields, conversionID = value, value.ConversionID
		variant = domain.HTTPAccessInput{}
	case orchestratorapi.DynamicDistributionAccessRequestDistributionAccessRequest:
		value := &request.DynamicDistributionAccessRequest
		fields, conversionID = value, value.ConversionID
		variant = domain.DynamicAccessInput{Longitude: value.Longitude, Latitude: value.Latitude}
	case orchestratorapi.WFSDistributionAccessRequestDistributionAccessRequest:
		value := &request.WFSDistributionAccessRequest
		fields, conversionID = value, value.ConversionID
		variant = fromAPIWFSAccessOptions(value.FeatureType)
	default:
		return domain.AccessRequest{}, apperror.Field("type", "Request type is not supported.", nil)
	}
	input, err := fromAPIDistributionRequest(id, fields, variant)
	if err != nil {
		return domain.AccessRequest{}, err
	}
	if value, ok := conversionID.Get(); ok {
		input.ConversionID = new(uuid.UUID(value))
	}
	return input, nil
}

func FromAPIDistributionPrepare(request orchestratorapi.DistributionPrepareRequest, id uuid.UUID) (domain.AccessRequest, error) {
	switch request.Type {
	case orchestratorapi.HTTPDistributionPrepareRequestDistributionPrepareRequest:
		return fromAPIDistributionRequest(id, &request.HTTPDistributionPrepareRequest, domain.HTTPAccessInput{})
	case orchestratorapi.DynamicDistributionPrepareRequestDistributionPrepareRequest:
		value := &request.DynamicDistributionPrepareRequest
		return fromAPIDistributionRequest(id, value, domain.DynamicAccessInput{Longitude: value.Longitude, Latitude: value.Latitude})
	case orchestratorapi.WFSDistributionPrepareRequestDistributionPrepareRequest:
		value := &request.WFSDistributionPrepareRequest
		return fromAPIDistributionRequest(id, value, fromAPIWFSAccessOptions(value.FeatureType))
	default:
		return domain.AccessRequest{}, apperror.Field("type", "Request type is not supported.", nil)
	}
}

func fromAPIWFSAccessOptions(featureType orchestratorapi.OptString) domain.WFSAccessInput {
	var input domain.WFSAccessInput
	if value, ok := featureType.Get(); ok {
		input.FeatureType = new(value)
	}
	return input
}

func fromAPIDistributionRequest(id uuid.UUID, fields distributionRequestFields, variant domain.WebServiceAccessInput) (domain.AccessRequest, error) {
	input := domain.AccessRequest{DistributionID: id}
	if value, ok := fields.GetOutputFormat().Get(); ok {
		input.OutputFormat = new(string(value))
	}
	if value := fields.GetBbox(); value != nil {
		if len(value) != 4 {
			return domain.AccessRequest{}, apperror.Field("bbox", "Bounds must contain west, south, east and north.", nil)
		}
		input.BBox = &domain.BoundingBox{
			West:  value[0],
			South: value[1],
			East:  value[2],
			North: value[3],
		}
	}
	if value, ok := fields.GetTemporalRange().Get(); ok {
		input.TemporalRange = &domain.TemporalRange{Start: value.Start, End: value.End}
	}
	parameters := fields.GetParameters()
	input.Parameters = make([]domain.AccessParameter, len(parameters))
	for i, parameter := range parameters {
		value, err := fromAPIAccessValue(parameter.Value)
		if err != nil {
			return domain.AccessRequest{}, apperror.Default(apperror.CodeInternal)
		}
		input.Parameters[i] = domain.AccessParameter{ID: parameter.ID, Value: value}
	}
	input.Input = variant

	return input, nil
}

func ToAPIPreparedDistributionRequest(request domain.PreparedRequest) (orchestratorapi.PreparedDistributionRequest, error) {
	endpoint, err := url.Parse(request.URL)
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") {
		return orchestratorapi.PreparedDistributionRequest{}, apperror.Default(apperror.CodeInternal)
	}

	if !utf8.Valid(request.Body) {
		return orchestratorapi.PreparedDistributionRequest{}, apperror.Default(apperror.CodeInternal)
	}

	method := orchestratorapi.PreparedDistributionRequestMethod(request.Method)
	if err := method.Validate(); err != nil {
		return orchestratorapi.PreparedDistributionRequest{}, apperror.Default(apperror.CodeInternal)
	}

	return orchestratorapi.PreparedDistributionRequest{
		Method:  method,
		URL:     *endpoint,
		Headers: maps.Clone(request.Headers),
		Body:    orchestratorapi.NilString{Value: string(request.Body), Null: request.Body == nil},
	}, nil
}

func fromAPIAccessValue(value orchestratorapi.DistributionAccessParameterValue) (domain.AccessValue, error) {
	switch value.Type {
	case orchestratorapi.DistributionAccessScalarDistributionAccessParameterValue:
		return fromAPIAccessScalar(value.DistributionAccessScalar)
	case orchestratorapi.DistributionAccessScalarArrayDistributionAccessParameterValue:
		items := make(domain.AccessArray, len(value.DistributionAccessScalarArray))
		for i, item := range value.DistributionAccessScalarArray {
			scalar, err := fromAPIAccessScalar(item)
			if err != nil {
				return nil, err
			}
			items[i] = scalar
		}
		return items, nil
	default:
		return nil, apperror.Default(apperror.CodeInternal)
	}
}

func fromAPIAccessScalar(value orchestratorapi.DistributionAccessScalar) (domain.AccessScalar, error) {
	switch value.Type {
	case orchestratorapi.StringDistributionAccessScalar:
		return domain.AccessString(value.String), nil
	case orchestratorapi.BoolDistributionAccessScalar:
		return domain.AccessBoolean(value.Bool), nil
	case orchestratorapi.Float64DistributionAccessScalar:
		number := value.Float64
		// MaxInt64 rounds up to 2^63 as float64, so the upper bound is exclusive.
		if math.Trunc(number) == number && number >= math.MinInt64 && number < -float64(math.MinInt64) {
			return domain.AccessInteger(number), nil
		}
		return domain.AccessFloat(number), nil
	default:
		return nil, apperror.Default(apperror.CodeInternal)
	}
}
