package handlers

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func protoOptionalUUID(value orchestratorapi.OptUUID) *string {
	if !value.Set {
		return nil
	}
	return new(value.Value.String())
}

//nolint:dupl // Parameter variants intentionally map their distinct typed schemas.
func toProtoParameterDraft(v orchestratorapi.ParameterDraft) *scientificmetadatav1.ParameterInput {
	result := &scientificmetadatav1.ParameterInput{}
	switch {
	case v.IsStringParameterDraft():
		x := v.StringParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.Role = toProtoParameterRole(x.Role)
		result.Location = toProtoParameterLocation(x.Location)
		result.Explode = x.Explode
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ParameterInput_String_{String_: &scientificmetadatav1.StringParameter{
			Default:        x.Default.Or(nil),
			Enum:           toProtoStringEnumOptions(x.Enum),
			Pattern:        toClientStringPtr(x.Pattern),
			MultipleValues: x.MultipleValues,
		}}
	case v.IsBooleanParameterDraft():
		x := v.BooleanParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.Role = toProtoParameterRole(x.Role)
		result.Location = toProtoParameterLocation(x.Location)
		result.Explode = x.Explode
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ParameterInput_Boolean{Boolean: &scientificmetadatav1.BooleanParameter{Default: protoOptionalBool(x.Default)}}
	case v.IsIntegerParameterDraft():
		x := v.IntegerParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.Role = toProtoParameterRole(x.Role)
		result.Location = toProtoParameterLocation(x.Location)
		result.Explode = x.Explode
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ParameterInput_Integer{Integer: &scientificmetadatav1.IntegerParameter{
			Minimum:        protoOptionalInt64(x.Minimum),
			Maximum:        protoOptionalInt64(x.Maximum),
			Default:        x.Default.Or(nil),
			Enum:           toProtoIntegerEnumOptions(x.Enum),
			MultipleValues: x.MultipleValues,
		}}
	case v.IsFloatParameterDraft():
		x := v.FloatParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.Role = toProtoParameterRole(x.Role)
		result.Location = toProtoParameterLocation(x.Location)
		result.Explode = x.Explode
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ParameterInput_Float{Float: &scientificmetadatav1.FloatParameter{
			Minimum:        protoOptionalFloat(x.Minimum),
			Maximum:        protoOptionalFloat(x.Maximum),
			Default:        x.Default.Or(nil),
			Enum:           toProtoFloatEnumOptions(x.Enum),
			MultipleValues: x.MultipleValues,
		}}
	case v.IsDateTimeParameterDraft():
		x := v.DateTimeParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.Role = toProtoParameterRole(x.Role)
		result.Location = toProtoParameterLocation(x.Location)
		result.Explode = x.Explode
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ParameterInput_DateTime{DateTime: &scientificmetadatav1.DateTimeParameter{
			Minimum: protoOptionalTime(x.Minimum),
			Maximum: protoOptionalTime(x.Maximum),
			Default: protoOptionalTime(x.Default),
			Layout:  toClientStringPtr(x.Layout),
		}}
	case v.IsTemplateParameterDraft():
		x := v.TemplateParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.Role = toProtoParameterRole(x.Role)
		result.Location = toProtoParameterLocation(x.Location)
		result.Explode = x.Explode
		result.ReadOnly = x.ReadOnly
		template := &scientificmetadatav1.TemplateParameterInput{Template: x.Template}
		for _, parameter := range x.Parameters {
			template.Parameters = append(template.Parameters, toProtoScalarParameterDraft(parameter))
		}
		result.Value = &scientificmetadatav1.ParameterInput_Template{Template: template}
	default:
		return nil
	}
	return result
}

func toProtoScalarParameterDraft(v orchestratorapi.ScalarParameterDraft) *scientificmetadatav1.ScalarParameterInput {
	result := &scientificmetadatav1.ScalarParameterInput{}
	switch {
	case v.IsStringScalarParameterDraft():
		x := v.StringScalarParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Role = toProtoParameterRole(x.Role)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ScalarParameterInput_String_{String_: &scientificmetadatav1.ScalarStringParameter{
			Default: x.Default.Or(nil),
			Enum:    toProtoStringEnumOptions(x.Enum),
			Pattern: toClientStringPtr(x.Pattern),
		}}
	case v.IsBooleanScalarParameterDraft():
		x := v.BooleanScalarParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Role = toProtoParameterRole(x.Role)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ScalarParameterInput_Boolean{Boolean: &scientificmetadatav1.ScalarBooleanParameter{Default: protoOptionalBool(x.Default)}}
	case v.IsIntegerScalarParameterDraft():
		x := v.IntegerScalarParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Role = toProtoParameterRole(x.Role)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ScalarParameterInput_Integer{Integer: &scientificmetadatav1.ScalarIntegerParameter{
			Minimum: protoOptionalInt64(x.Minimum),
			Maximum: protoOptionalInt64(x.Maximum),
			Default: x.Default.Or(nil),
			Enum:    toProtoIntegerEnumOptions(x.Enum),
		}}
	case v.IsFloatScalarParameterDraft():
		x := v.FloatScalarParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Role = toProtoParameterRole(x.Role)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Required = x.Required
		result.Description = toClientStringPtr(x.Description)
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ScalarParameterInput_Float{Float: &scientificmetadatav1.ScalarFloatParameter{
			Minimum: protoOptionalFloat(x.Minimum),
			Maximum: protoOptionalFloat(x.Maximum),
			Default: x.Default.Or(nil),
			Enum:    toProtoFloatEnumOptions(x.Enum),
		}}
	case v.IsDateTimeScalarParameterDraft():
		x := v.DateTimeScalarParameterDraft
		result.ResourceId = protoOptionalUUID(x.ResourceID)
		result.Role = toProtoParameterRole(x.Role)
		result.Position = x.Position
		result.Name = x.Name
		result.Label = x.Label
		result.Description = toClientStringPtr(x.Description)
		result.Required = x.Required
		result.ReadOnly = x.ReadOnly
		result.Value = &scientificmetadatav1.ScalarParameterInput_DateTime{DateTime: &scientificmetadatav1.ScalarDateTimeParameter{
			Minimum: protoOptionalTime(x.Minimum),
			Maximum: protoOptionalTime(x.Maximum),
			Default: protoOptionalTime(x.Default),
			Layout:  toClientStringPtr(x.Layout),
		}}
	}
	return result
}

func toProtoStringEnumOptions(values []orchestratorapi.StringEnumOption) []*scientificmetadatav1.StringEnumOption {
	if values == nil {
		return nil
	}
	result := make([]*scientificmetadatav1.StringEnumOption, len(values))
	for i, value := range values {
		result[i] = &scientificmetadatav1.StringEnumOption{Value: value.Value, Label: protoOptionalEnumLabel(value.Label)}
	}
	return result
}

func toProtoIntegerEnumOptions(values []orchestratorapi.IntegerEnumOption) []*scientificmetadatav1.IntegerEnumOption {
	if values == nil {
		return nil
	}
	result := make([]*scientificmetadatav1.IntegerEnumOption, len(values))
	for i, value := range values {
		result[i] = &scientificmetadatav1.IntegerEnumOption{Value: value.Value, Label: protoOptionalEnumLabel(value.Label)}
	}
	return result
}

func toProtoFloatEnumOptions(values []orchestratorapi.FloatEnumOption) []*scientificmetadatav1.FloatEnumOption {
	if values == nil {
		return nil
	}
	result := make([]*scientificmetadatav1.FloatEnumOption, len(values))
	for i, value := range values {
		result[i] = &scientificmetadatav1.FloatEnumOption{Value: value.Value, Label: protoOptionalEnumLabel(value.Label)}
	}
	return result
}

func protoOptionalEnumLabel(value orchestratorapi.OptString) *string {
	if !value.Set {
		return nil
	}
	return new(value.Value)
}

func toAPIStringEnumOptions(values []*scientificmetadatav1.StringEnumOption) ([]orchestratorapi.StringEnumOption, error) {
	if values == nil {
		return nil, nil
	}
	result := make([]orchestratorapi.StringEnumOption, len(values))
	for i, value := range values {
		if value == nil {
			return nil, fmt.Errorf("upstream string enum option %d is nil", i)
		}
		result[i] = orchestratorapi.StringEnumOption{Value: value.Value, Label: apiEnumLabel(value.Label)}
	}
	return result, nil
}

func toAPIIntegerEnumOptions(values []*scientificmetadatav1.IntegerEnumOption) ([]orchestratorapi.IntegerEnumOption, error) {
	if values == nil {
		return nil, nil
	}
	result := make([]orchestratorapi.IntegerEnumOption, len(values))
	for i, value := range values {
		if value == nil {
			return nil, fmt.Errorf("upstream integer enum option %d is nil", i)
		}
		result[i] = orchestratorapi.IntegerEnumOption{Value: value.Value, Label: apiEnumLabel(value.Label)}
	}
	return result, nil
}

func toAPIFloatEnumOptions(values []*scientificmetadatav1.FloatEnumOption) ([]orchestratorapi.FloatEnumOption, error) {
	if values == nil {
		return nil, nil
	}
	result := make([]orchestratorapi.FloatEnumOption, len(values))
	for i, value := range values {
		if value == nil {
			return nil, fmt.Errorf("upstream float enum option %d is nil", i)
		}
		result[i] = orchestratorapi.FloatEnumOption{Value: value.Value, Label: apiEnumLabel(value.Label)}
	}
	return result, nil
}

func apiEnumLabel(value *string) orchestratorapi.OptString {
	if value == nil {
		return orchestratorapi.OptString{}
	}
	return orchestratorapi.NewOptString(*value)
}

func toProtoParameterLocation(value orchestratorapi.ParameterLocation) scientificmetadatav1.WebServiceParameterLocation {
	switch value {
	case orchestratorapi.ParameterLocationPATH:
		return scientificmetadatav1.WebServiceParameterLocation_WEB_SERVICE_PARAMETER_LOCATION_PATH
	case orchestratorapi.ParameterLocationQUERY:
		return scientificmetadatav1.WebServiceParameterLocation_WEB_SERVICE_PARAMETER_LOCATION_QUERY
	case orchestratorapi.ParameterLocationHEADER:
		return scientificmetadatav1.WebServiceParameterLocation_WEB_SERVICE_PARAMETER_LOCATION_HEADER
	default:
		return scientificmetadatav1.WebServiceParameterLocation_WEB_SERVICE_PARAMETER_LOCATION_UNSPECIFIED
	}
}

func toProtoParameterRole(value orchestratorapi.OptNilParameterRole) scientificmetadatav1.WebServiceParameterRole {
	role, ok := value.Get()
	if !ok {
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_UNSPECIFIED
	}
	switch role {
	case orchestratorapi.ParameterRoleFORMAT:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_FORMAT
	case orchestratorapi.ParameterRoleSTARTDATE:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_START_DATE
	case orchestratorapi.ParameterRoleENDDATE:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_END_DATE
	case orchestratorapi.ParameterRoleMINLON:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_MIN_LON
	case orchestratorapi.ParameterRoleMAXLON:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_MAX_LON
	case orchestratorapi.ParameterRoleMINLAT:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_MIN_LAT
	case orchestratorapi.ParameterRoleMAXLAT:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_MAX_LAT
	case orchestratorapi.ParameterRoleLONGITUDE:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_LONGITUDE
	case orchestratorapi.ParameterRoleLATITUDE:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_LATITUDE
	default:
		return scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_UNSPECIFIED
	}
}

func protoOptionalBool(v orchestratorapi.OptNilBool) *bool {
	if !v.Set || v.Null {
		return nil
	}
	return new(v.Value)
}

func protoOptionalInt64(v orchestratorapi.OptNilInt64) *int64 {
	if !v.Set || v.Null {
		return nil
	}
	return new(v.Value)
}

func protoOptionalFloat(v orchestratorapi.OptNilFloat64) *float64 {
	if !v.Set || v.Null {
		return nil
	}
	return new(v.Value)
}

func protoOptionalTime(v orchestratorapi.OptNilDateTime) *timestamppb.Timestamp {
	if !v.Set || v.Null {
		return nil
	}
	return timestamppb.New(v.Value)
}
