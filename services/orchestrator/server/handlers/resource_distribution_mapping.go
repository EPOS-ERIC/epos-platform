package handlers

import (
	"fmt"

	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toAPIDistribution(value *scientificmetadatav1.Distribution) (orchestratorapi.Distribution, error) {
	resourceID, err := parseUUID("distribution.resource_id", value.GetResourceId())
	if err != nil {
		return orchestratorapi.Distribution{}, err
	}
	switch {
	case value.GetDownloadableFile() != nil:
		if value.GetType() != scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_DOWNLOADABLE_FILE {
			return orchestratorapi.Distribution{}, fmt.Errorf("upstream distribution type does not match downloadable-file delivery")
		}
		v := value.GetDownloadableFile()
		fileURL, err := parseURI(v.Url)
		if err != nil {
			return orchestratorapi.Distribution{}, fmt.Errorf("decode upstream downloadable_file.url: %w", err)
		}
		id, err := parseUUID("downloadable_file_distribution.id", value.Id)
		if err != nil {
			return orchestratorapi.Distribution{}, err
		}
		return orchestratorapi.NewDownloadableFileDistributionDistribution(orchestratorapi.DownloadableFileDistribution{
			ID:          id,
			ResourceID:  resourceID,
			Title:       value.Title,
			Description: value.Description,
			License:     toAPINilString(value.License),
			Type:        orchestratorapi.DownloadableFileDistributionTypeDOWNLOADABLEFILE,
			ByteSize:    toAPINilInt64(value.ByteSize),
			DownloadableFile: orchestratorapi.DownloadableFile{
				URL:    fileURL,
				Format: v.Format,
			},
		}), nil
	case value.GetWebService() != nil:
		if value.GetType() != scientificmetadatav1.DistributionType_DISTRIBUTION_TYPE_WEB_SERVICE {
			return orchestratorapi.Distribution{}, fmt.Errorf("upstream distribution type does not match web-service delivery")
		}
		v := value.GetWebService()
		id, err := parseUUID("web_service_distribution.id", value.Id)
		if err != nil {
			return orchestratorapi.Distribution{}, err
		}
		webService, err := toAPIWebService(v)
		if err != nil {
			return orchestratorapi.Distribution{}, err
		}
		return orchestratorapi.NewWebServiceDistributionDistribution(orchestratorapi.WebServiceDistribution{
			ID:          id,
			ResourceID:  resourceID,
			Title:       value.Title,
			Description: value.Description,
			License:     toAPINilString(value.License),
			Type:        orchestratorapi.WebServiceDistributionTypeWEBSERVICE,
			ByteSize:    toAPINilInt64(value.ByteSize),
			WebService:  webService,
		}), nil
	default:
		return orchestratorapi.Distribution{}, fmt.Errorf("unsupported upstream distribution type")
	}
}

func toAPIAvailableFormats(values []*scientificmetadatav1.NativeFormat) ([]orchestratorapi.AvailableFormat, error) {
	if len(values) == 0 {
		return nil, fmt.Errorf("upstream web-service native formats are missing")
	}

	result := make([]orchestratorapi.AvailableFormat, 0, len(values))
	for _, value := range values {
		if value == nil {
			return nil, fmt.Errorf("upstream native format is nil")
		}
		result = append(result, orchestratorapi.NewOriginalFormatAvailableFormat(orchestratorapi.OriginalFormat{
			Kind:         orchestratorapi.OriginalFormatKindORIGINAL,
			OutputFormat: value.OutputFormat,
			Label:        value.Label,
		}))
	}

	// TODO: combine native capabilities with configured CONVERTED entries when conversion support exists.
	return result, nil
}

func toAPIWebServiceCommon(value *scientificmetadatav1.WebServiceCommon) (orchestratorapi.HttpWebService, error) {
	if value == nil {
		return orchestratorapi.HttpWebService{}, fmt.Errorf("upstream web-service common fields are missing")
	}
	id, err := parseUUID("web_service.id", value.Id)
	if err != nil {
		return orchestratorapi.HttpWebService{}, err
	}
	resourceID, err := parseUUID("web_service.resource_id", value.GetResourceId())
	if err != nil {
		return orchestratorapi.HttpWebService{}, err
	}
	visibleOn, err := toAPIWebServiceVisibleOn(value.VisibleOn)
	if err != nil {
		return orchestratorapi.HttpWebService{}, err
	}
	result := orchestratorapi.HttpWebService{
		ID:            id,
		ResourceID:    resourceID,
		VisibleOn:     visibleOn,
		ContactPoints: make([]uuid.UUID, 0, len(value.ContactPoints)),
	}
	if len(value.Keywords) > 0 {
		result.Keywords = toAPIKeywords(value.Keywords)
	}
	if value.ProviderReference != nil {
		providerID, err := parseUUID("web_service.provider_id", value.ProviderReference.GetId())
		if err != nil {
			return orchestratorapi.HttpWebService{}, err
		}
		result.Provider.SetTo(orchestratorapi.ResourceVersionReference{
			ID:   providerID,
			Name: value.ProviderReference.GetName(),
		})
	}
	documentationURI, err := toAPIOptURI("web_service.documentation_uri", value.DocumentationUri)
	if err != nil {
		return orchestratorapi.HttpWebService{}, err
	}
	result.DocumentationURI = documentationURI
	for _, contactPoint := range value.ContactPoints {
		id, err := parseUUID("web_service.contact_point_id", contactPoint)
		if err != nil {
			return orchestratorapi.HttpWebService{}, err
		}
		result.ContactPoints = append(result.ContactPoints, id)
	}
	return result, nil
}

func toAPIWebService(value *scientificmetadatav1.WebService) (orchestratorapi.DatasetWebService, error) {
	switch service := value.GetService().(type) {
	case *scientificmetadatav1.WebService_Http:
		if service.Http == nil {
			break
		}
		result, err := toAPIGenericWebService(service.Http.Common, service.Http.TemplateUrl, service.Http.Method, service.Http.Format, service.Http.Parameters, service.Http.Body, service.Http.NativeFormats)
		if err != nil {
			return orchestratorapi.DatasetWebService{}, err
		}
		result.Type = orchestratorapi.HttpWebServiceTypeHTTP
		result.SupportsBbox = service.Http.GetSupportsBbox()
		result.SupportsTemporalRange = service.Http.GetSupportsTemporalRange()
		return orchestratorapi.NewHttpWebServiceDatasetWebService(result), nil
	case *scientificmetadatav1.WebService_Dynamic:
		if service.Dynamic == nil {
			break
		}
		v := service.Dynamic
		generic, err := toAPIGenericWebService(v.Common, v.TemplateUrl, v.Method, v.Format, v.Parameters, v.Body, v.NativeFormats)
		if err != nil {
			return orchestratorapi.DatasetWebService{}, err
		}
		result := orchestratorapi.DynamicWebService{
			ID:                    generic.ID,
			ResourceID:            generic.ResourceID,
			VisibleOn:             generic.VisibleOn,
			Provider:              generic.Provider,
			DocumentationURI:      generic.DocumentationURI,
			ContactPoints:         generic.ContactPoints,
			Keywords:              generic.Keywords,
			Type:                  orchestratorapi.DynamicWebServiceTypeDYNAMIC,
			TemplateURL:           generic.TemplateURL,
			Method:                generic.Method,
			Parameters:            generic.Parameters,
			BodyContentType:       generic.BodyContentType,
			BodyTemplate:          generic.BodyTemplate,
			BodyRequired:          generic.BodyRequired,
			BodyParameters:        generic.BodyParameters,
			Format:                generic.Format,
			AvailableFormats:      generic.AvailableFormats,
			SupportsBbox:          v.GetSupportsBbox(),
			SupportsTemporalRange: v.GetSupportsTemporalRange(),
		}
		return orchestratorapi.NewDynamicWebServiceDatasetWebService(result), nil
	case *scientificmetadatav1.WebService_Wfs:
		if service.Wfs == nil {
			break
		}
		result, err := toAPIWFSWebServiceConfiguration(service.Wfs)
		if err != nil {
			return orchestratorapi.DatasetWebService{}, err
		}
		return orchestratorapi.NewWfsWebServiceDatasetWebService(result), nil
	case *scientificmetadatav1.WebService_Wms:
		if service.Wms == nil {
			break
		}
		result, err := toAPIWMSWebServiceConfiguration(service.Wms)
		if err != nil {
			return orchestratorapi.DatasetWebService{}, err
		}
		return orchestratorapi.NewWmsWebServiceDatasetWebService(result), nil
	case *scientificmetadatav1.WebService_Wmts:
		if service.Wmts == nil {
			break
		}
		result, err := toAPIWMTSWebServiceConfiguration(service.Wmts)
		if err != nil {
			return orchestratorapi.DatasetWebService{}, err
		}
		return orchestratorapi.NewWmtsWebServiceDatasetWebService(result), nil
	}
	return orchestratorapi.DatasetWebService{}, fmt.Errorf("upstream web-service variant is missing")
}

func toAPIGenericWebService(common *scientificmetadatav1.WebServiceCommon, template string, methodValue scientificmetadatav1.WebServiceMethod, format string, parameters []*scientificmetadatav1.Parameter, body *scientificmetadatav1.RequestBody, nativeFormats []*scientificmetadatav1.NativeFormat) (orchestratorapi.HttpWebService, error) {
	result, err := toAPIWebServiceCommon(common)
	if err != nil {
		return orchestratorapi.HttpWebService{}, err
	}
	result.Method, err = toAPIWebServiceMethod(methodValue)
	if err != nil {
		return orchestratorapi.HttpWebService{}, err
	}
	result.AvailableFormats, err = toAPIAvailableFormats(nativeFormats)
	if err != nil {
		return orchestratorapi.HttpWebService{}, err
	}
	result.TemplateURL = template
	result.Format = format
	for _, parameter := range parameters {
		if parameter == nil {
			continue
		}
		mapped, err := toAPIParameter(parameter)
		if err != nil {
			return orchestratorapi.HttpWebService{}, err
		}
		result.Parameters = append(result.Parameters, mapped)
	}
	if body == nil {
		return result, nil
	}
	result.BodyContentType.SetTo(body.ContentType)
	result.BodyTemplate.SetTo(body.Template)
	result.BodyRequired.SetTo(body.Required)
	for _, parameter := range body.Parameters {
		if parameter == nil {
			continue
		}
		mapped, err := toAPIScalarParameter(parameter)
		if err != nil {
			return orchestratorapi.HttpWebService{}, err
		}
		result.BodyParameters = append(result.BodyParameters, mapped)
	}
	return result, nil
}

func toAPIWFSWebServiceConfiguration(value *scientificmetadatav1.WFSWebService) (orchestratorapi.WfsWebService, error) {
	common, err := toAPIWebServiceCommon(value.Common)
	if err != nil {
		return orchestratorapi.WfsWebService{}, err
	}
	formats, err := toAPIAvailableFormats(value.NativeFormats)
	if err != nil {
		return orchestratorapi.WfsWebService{}, err
	}
	version := orchestratorapi.WfsWebServiceVersion(value.GetVersion())
	if err := version.Validate(); err != nil {
		return orchestratorapi.WfsWebService{}, fmt.Errorf("upstream WFS version is invalid: %w", err)
	}
	result := orchestratorapi.WfsWebService{
		ID:                    common.ID,
		ResourceID:            common.ResourceID,
		VisibleOn:             common.VisibleOn,
		Provider:              common.Provider,
		DocumentationURI:      common.DocumentationURI,
		ContactPoints:         common.ContactPoints,
		Keywords:              common.Keywords,
		AvailableFormats:      formats,
		Type:                  orchestratorapi.WfsWebServiceTypeWFS,
		GetFeatureTemplateURL: value.GetGetFeatureTemplateUrl(),
		Version:               version,
		DefaultFeatureType:    value.GetDefaultFeatureType(),
		Format:                value.GetFormat(),
		SupportsBbox:          value.GetSupportsBbox(),
		SupportsTemporalRange: value.GetSupportsTemporalRange(),
	}
	result.FeatureTypes = value.GetFeatureTypes()
	result.Parameters, err = toAPIParameters(value.GetParameters())
	if err != nil {
		return orchestratorapi.WfsWebService{}, err
	}
	return result, nil
}

func toAPIWMTSWebServiceConfiguration(value *scientificmetadatav1.WMTSWebService) (orchestratorapi.WmtsWebService, error) {
	common, err := toAPIWebServiceCommon(value.Common)
	if err != nil {
		return orchestratorapi.WmtsWebService{}, err
	}
	capabilitiesURL, err := parseURI(value.GetCapabilitiesUrl())
	if err != nil {
		return orchestratorapi.WmtsWebService{}, fmt.Errorf("decode upstream wmts.capabilities_url: %w", err)
	}
	result := orchestratorapi.WmtsWebService{
		ID:               common.ID,
		ResourceID:       common.ResourceID,
		VisibleOn:        common.VisibleOn,
		Provider:         common.Provider,
		DocumentationURI: common.DocumentationURI,
		ContactPoints:    common.ContactPoints,
		Keywords:         common.Keywords,
		Type:             orchestratorapi.WmtsWebServiceTypeWMTS,
		CapabilitiesURL:  capabilitiesURL,
		DefaultLayer:     value.GetDefaultLayer(),
	}
	for _, layer := range value.GetLayers() {
		if layer == nil {
			return orchestratorapi.WmtsWebService{}, fmt.Errorf("upstream WMTS layer is nil")
		}
		id, err := parseUUID("wmts.layer.id", layer.GetId())
		if err != nil {
			return orchestratorapi.WmtsWebService{}, err
		}
		resourceID, err := parseUUID("wmts.layer.resource_id", layer.GetResourceId())
		if err != nil {
			return orchestratorapi.WmtsWebService{}, err
		}

		mapped := orchestratorapi.WmtsLayer{
			ID:         id,
			ResourceID: resourceID,
			Name:       layer.GetName(),
		}

		if layer.DefaultStyle != nil {
			mapped.DefaultStyle.SetTo(*layer.DefaultStyle)
		}
		mapped.Styles = layer.GetStyles()
		result.Layers = append(result.Layers, mapped)
	}
	result.GetTileParameters, err = toAPIParameters(value.GetGetTileParameters())
	if err != nil {
		return orchestratorapi.WmtsWebService{}, err
	}
	result.GetFeatureInfoParameters, err = toAPIParameters(value.GetGetFeatureInfoParameters())
	if err != nil {
		return orchestratorapi.WmtsWebService{}, err
	}
	return result, nil
}

func toAPIWMSWebServiceConfiguration(value *scientificmetadatav1.WMSWebService) (orchestratorapi.WmsWebService, error) {
	common, err := toAPIWebServiceCommon(value.Common)
	if err != nil {
		return orchestratorapi.WmsWebService{}, err
	}
	capabilitiesURL, err := parseURI(value.GetCapabilitiesUrl())
	if err != nil {
		return orchestratorapi.WmsWebService{}, fmt.Errorf("decode upstream wms.capabilities_url: %w", err)
	}
	result := orchestratorapi.WmsWebService{
		ID:                   common.ID,
		ResourceID:           common.ResourceID,
		VisibleOn:            common.VisibleOn,
		Provider:             common.Provider,
		DocumentationURI:     common.DocumentationURI,
		ContactPoints:        common.ContactPoints,
		Keywords:             common.Keywords,
		Type:                 orchestratorapi.WmsWebServiceTypeWMS,
		CapabilitiesURL:      capabilitiesURL,
		DefaultLayer:         value.GetDefaultLayer(),
		TransparencyEditable: value.GetTransparencyEditable(),
		DefaultTransparency:  value.GetDefaultTransparency(),
	}
	for _, layer := range value.GetLayers() {
		if layer == nil {
			return orchestratorapi.WmsWebService{}, fmt.Errorf("upstream WMS layer is nil")
		}
		id, err := parseUUID("wms.layer.id", layer.GetId())
		if err != nil {
			return orchestratorapi.WmsWebService{}, err
		}
		resourceID, err := parseUUID("wms.layer.resource_id", layer.GetResourceId())
		if err != nil {
			return orchestratorapi.WmsWebService{}, err
		}
		mapped := orchestratorapi.WmsLayer{
			ID:           id,
			ResourceID:   resourceID,
			Name:         layer.GetName(),
			DefaultStyle: layer.GetDefaultStyle(),
			Styles:       layer.GetStyles(),
		}
		result.Layers = append(result.Layers, mapped)
	}
	result.GetMapParameters, err = toAPIParameters(value.GetGetMapParameters())
	if err != nil {
		return orchestratorapi.WmsWebService{}, err
	}
	result.GetFeatureInfoParameters, err = toAPIParameters(value.GetGetFeatureInfoParameters())
	if err != nil {
		return orchestratorapi.WmsWebService{}, err
	}
	return result, nil
}

func toAPIParameters(values []*scientificmetadatav1.Parameter) ([]orchestratorapi.Parameter, error) {
	result := make([]orchestratorapi.Parameter, 0, len(values))
	for _, value := range values {
		if value == nil {
			return nil, fmt.Errorf("upstream parameter is nil")
		}
		mapped, err := toAPIParameter(value)
		if err != nil {
			return nil, err
		}
		result = append(result, mapped)
	}
	return result, nil
}

func toAPIWebServiceMethod(value scientificmetadatav1.WebServiceMethod) (orchestratorapi.WebServiceMethod, error) {
	switch value {
	case scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_GET:
		return orchestratorapi.WebServiceMethodGET, nil
	case scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_POST:
		return orchestratorapi.WebServiceMethodPOST, nil
	case scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_PUT:
		return orchestratorapi.WebServiceMethodPUT, nil
	case scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_DELETE:
		return orchestratorapi.WebServiceMethodDELETE, nil
	default:
		return "", fmt.Errorf("unsupported upstream web service method %q", value)
	}
}

func toAPIWebServiceType(value scientificmetadatav1.WebServiceType) (orchestratorapi.WebServiceType, error) {
	switch value {
	case scientificmetadatav1.WebServiceType_WEB_SERVICE_TYPE_WMS:
		return orchestratorapi.WebServiceTypeWMS, nil
	case scientificmetadatav1.WebServiceType_WEB_SERVICE_TYPE_HTTP:
		return orchestratorapi.WebServiceTypeHTTP, nil
	case scientificmetadatav1.WebServiceType_WEB_SERVICE_TYPE_WMTS:
		return orchestratorapi.WebServiceTypeWMTS, nil
	case scientificmetadatav1.WebServiceType_WEB_SERVICE_TYPE_WFS:
		return orchestratorapi.WebServiceTypeWFS, nil
	case scientificmetadatav1.WebServiceType_WEB_SERVICE_TYPE_DYNAMIC:
		return orchestratorapi.WebServiceTypeDYNAMIC, nil
	default:
		return "", fmt.Errorf("unsupported upstream web service type %q", value)
	}
}

func toAPIWebServiceVisibleOn(values []scientificmetadatav1.WebServiceVisibleOn) (orchestratorapi.OptNilWebServiceVisibleOnArray, error) {
	if len(values) == 0 {
		return orchestratorapi.OptNilWebServiceVisibleOnArray{}, nil
	}
	result := make([]orchestratorapi.WebServiceVisibleOn, len(values))
	for i, value := range values {
		switch value {
		case scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_GRAPH:
			result[i] = orchestratorapi.WebServiceVisibleOnGRAPH
		case scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_TABLE:
			result[i] = orchestratorapi.WebServiceVisibleOnTABLE
		case scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_MAP:
			result[i] = orchestratorapi.WebServiceVisibleOnMAP
		default:
			return orchestratorapi.OptNilWebServiceVisibleOnArray{}, fmt.Errorf("unsupported upstream web service visible-on value %q", value)
		}
	}
	return orchestratorapi.NewOptNilWebServiceVisibleOnArray(result), nil
}

func toAPIParameter(value *scientificmetadatav1.Parameter) (orchestratorapi.Parameter, error) {
	if value == nil {
		return orchestratorapi.Parameter{}, fmt.Errorf("upstream parameter is nil")
	}
	id, err := parseUUID("web_service.parameter.id", value.GetId())
	if err != nil {
		return orchestratorapi.Parameter{}, err
	}
	resourceID, err := parseUUID("web_service.parameter.resource_id", value.GetResourceId())
	if err != nil {
		return orchestratorapi.Parameter{}, err
	}
	description := toAPINilString(value.Description)
	role, err := toAPIParameterRole(value.Role)
	if err != nil {
		return orchestratorapi.Parameter{}, err
	}
	location, err := toAPIParameterLocation(value.Location)
	if err != nil {
		return orchestratorapi.Parameter{}, err
	}
	switch {
	case value.GetString_() != nil:
		v := value.GetString_()
		enum, err := toAPIStringEnumOptions(v.Enum)
		if err != nil {
			return orchestratorapi.Parameter{}, err
		}
		return orchestratorapi.NewStringParameterParameter(orchestratorapi.StringParameter{
			ID:             id,
			ResourceID:     resourceID,
			Kind:           orchestratorapi.StringParameterKindSTRING,
			Position:       value.Position,
			Name:           value.Name,
			Label:          value.Label,
			Description:    description,
			Required:       value.Required,
			Role:           role,
			Location:       location,
			Explode:        value.Explode,
			MultipleValues: v.MultipleValues,
			ReadOnly:       value.ReadOnly,
			Default:        toAPINilStringArray(v.Default),
			Enum:           enum,
			Pattern:        toAPINilString(v.Pattern),
		}), nil
	case value.GetBoolean() != nil:
		v := value.GetBoolean()
		return orchestratorapi.NewBooleanParameterParameter(orchestratorapi.BooleanParameter{
			ID:          id,
			ResourceID:  resourceID,
			Kind:        orchestratorapi.BooleanParameterKindBOOLEAN,
			Position:    value.Position,
			Name:        value.Name,
			Label:       value.Label,
			Description: description,
			Required:    value.Required,
			Role:        role,
			Location:    location,
			Explode:     value.Explode,
			ReadOnly:    value.ReadOnly,
			Default:     toAPINilBool(v.Default),
		}), nil
	case value.GetInteger() != nil:
		v := value.GetInteger()
		enum, err := toAPIIntegerEnumOptions(v.Enum)
		if err != nil {
			return orchestratorapi.Parameter{}, err
		}
		return orchestratorapi.NewIntegerParameterParameter(orchestratorapi.IntegerParameter{
			ID:             id,
			ResourceID:     resourceID,
			Kind:           orchestratorapi.IntegerParameterKindINTEGER,
			Position:       value.Position,
			Name:           value.Name,
			Label:          value.Label,
			Description:    description,
			Required:       value.Required,
			Role:           role,
			Location:       location,
			Explode:        value.Explode,
			MultipleValues: v.MultipleValues,
			ReadOnly:       value.ReadOnly,
			Minimum:        toAPINilInt64(v.Minimum),
			Maximum:        toAPINilInt64(v.Maximum),
			Default:        toAPINilInt64Array(v.Default),
			Enum:           enum,
		}), nil
	case value.GetFloat() != nil:
		v := value.GetFloat()
		enum, err := toAPIFloatEnumOptions(v.Enum)
		if err != nil {
			return orchestratorapi.Parameter{}, err
		}
		return orchestratorapi.NewFloatParameterParameter(orchestratorapi.FloatParameter{
			ID:             id,
			ResourceID:     resourceID,
			Kind:           orchestratorapi.FloatParameterKindFLOAT,
			Position:       value.Position,
			Name:           value.Name,
			Label:          value.Label,
			Description:    description,
			Required:       value.Required,
			Role:           role,
			Location:       location,
			Explode:        value.Explode,
			MultipleValues: v.MultipleValues,
			ReadOnly:       value.ReadOnly,
			Minimum:        toAPINilFloat64(v.Minimum),
			Maximum:        toAPINilFloat64(v.Maximum),
			Default:        toAPINilFloat64Array(v.Default),
			Enum:           enum,
		}), nil
	case value.GetDateTime() != nil:
		v := value.GetDateTime()
		return orchestratorapi.NewDateTimeParameterParameter(orchestratorapi.DateTimeParameter{
			ID:          id,
			ResourceID:  resourceID,
			Kind:        orchestratorapi.DateTimeParameterKindDATETIME,
			Position:    value.Position,
			Name:        value.Name,
			Label:       value.Label,
			Description: description,
			Required:    value.Required,
			Role:        role,
			Location:    location,
			Explode:     value.Explode,
			ReadOnly:    value.ReadOnly,
			Minimum:     toAPINilTime(v.Minimum),
			Maximum:     toAPINilTime(v.Maximum),
			Default:     toAPINilTime(v.Default),
			Layout:      toAPINilString(v.Layout),
		}), nil
	case value.GetTemplate() != nil:
		v := value.GetTemplate()
		parameters := make([]orchestratorapi.ScalarParameter, 0, len(v.Parameters))
		for _, parameter := range v.Parameters {
			mapped, err := toAPIScalarParameter(parameter)
			if err != nil {
				return orchestratorapi.Parameter{}, err
			}
			parameters = append(parameters, mapped)
		}
		return orchestratorapi.NewTemplateParameterParameter(orchestratorapi.TemplateParameter{
			ID:          id,
			ResourceID:  resourceID,
			Kind:        orchestratorapi.TemplateParameterKindTEMPLATE,
			Position:    value.Position,
			Name:        value.Name,
			Label:       value.Label,
			Description: description,
			Required:    value.Required,
			Role:        role,
			Location:    location,
			Explode:     value.Explode,
			ReadOnly:    value.ReadOnly,
			Template:    v.Template,
			Parameters:  parameters,
		}), nil
	default:
		return orchestratorapi.Parameter{}, fmt.Errorf("unsupported upstream parameter type")
	}
}

func toAPIScalarParameter(value *scientificmetadatav1.ScalarParameter) (orchestratorapi.ScalarParameter, error) {
	if value == nil {
		return orchestratorapi.ScalarParameter{}, fmt.Errorf("upstream scalar parameter is nil")
	}
	id, err := parseUUID("web_service.scalar_parameter.id", value.Id)
	if err != nil {
		return orchestratorapi.ScalarParameter{}, err
	}
	resourceID, err := parseUUID("web_service.scalar_parameter.resource_id", value.GetResourceId())
	if err != nil {
		return orchestratorapi.ScalarParameter{}, err
	}
	description := toAPINilString(value.Description)
	role, err := toAPIParameterRole(value.Role)
	if err != nil {
		return orchestratorapi.ScalarParameter{}, err
	}
	switch {
	case value.GetString_() != nil:
		v := value.GetString_()
		enum, err := toAPIStringEnumOptions(v.Enum)
		if err != nil {
			return orchestratorapi.ScalarParameter{}, err
		}
		return orchestratorapi.NewStringScalarParameterScalarParameter(orchestratorapi.StringScalarParameter{
			Role:        role,
			ID:          id,
			ResourceID:  resourceID,
			Kind:        orchestratorapi.StringScalarParameterKindSTRING,
			Position:    value.Position,
			Name:        value.Name,
			Label:       value.Label,
			Description: description,
			Required:    value.Required,
			ReadOnly:    value.ReadOnly,
			Default:     toAPINilStringArray(v.Default),
			Enum:        enum,
			Pattern:     toAPINilString(v.Pattern),
		}), nil
	case value.GetBoolean() != nil:
		v := value.GetBoolean()
		return orchestratorapi.NewBooleanScalarParameterScalarParameter(orchestratorapi.BooleanScalarParameter{
			Role:        role,
			ID:          id,
			ResourceID:  resourceID,
			Kind:        orchestratorapi.BooleanScalarParameterKindBOOLEAN,
			Position:    value.Position,
			Name:        value.Name,
			Label:       value.Label,
			Description: description,
			Required:    value.Required,
			ReadOnly:    value.ReadOnly,
			Default:     toAPINilBool(v.Default),
		}), nil
	case value.GetInteger() != nil:
		v := value.GetInteger()
		enum, err := toAPIIntegerEnumOptions(v.Enum)
		if err != nil {
			return orchestratorapi.ScalarParameter{}, err
		}
		return orchestratorapi.NewIntegerScalarParameterScalarParameter(orchestratorapi.IntegerScalarParameter{
			Role:        role,
			ID:          id,
			ResourceID:  resourceID,
			Kind:        orchestratorapi.IntegerScalarParameterKindINTEGER,
			Position:    value.Position,
			Name:        value.Name,
			Label:       value.Label,
			Description: description,
			Required:    value.Required,
			ReadOnly:    value.ReadOnly,
			Minimum:     toAPINilInt64(v.Minimum),
			Maximum:     toAPINilInt64(v.Maximum),
			Default:     toAPINilInt64Array(v.Default),
			Enum:        enum,
		}), nil
	case value.GetFloat() != nil:
		v := value.GetFloat()
		enum, err := toAPIFloatEnumOptions(v.Enum)
		if err != nil {
			return orchestratorapi.ScalarParameter{}, err
		}
		return orchestratorapi.NewFloatScalarParameterScalarParameter(orchestratorapi.FloatScalarParameter{
			Role:        role,
			ID:          id,
			ResourceID:  resourceID,
			Kind:        orchestratorapi.FloatScalarParameterKindFLOAT,
			Position:    value.Position,
			Name:        value.Name,
			Label:       value.Label,
			Description: description,
			Required:    value.Required,
			ReadOnly:    value.ReadOnly,
			Minimum:     toAPINilFloat64(v.Minimum),
			Maximum:     toAPINilFloat64(v.Maximum),
			Default:     toAPINilFloat64Array(v.Default),
			Enum:        enum,
		}), nil
	case value.GetDateTime() != nil:
		v := value.GetDateTime()
		return orchestratorapi.NewDateTimeScalarParameterScalarParameter(orchestratorapi.DateTimeScalarParameter{
			Role:        role,
			ID:          id,
			ResourceID:  resourceID,
			Kind:        orchestratorapi.DateTimeScalarParameterKindDATETIME,
			Position:    value.Position,
			Name:        value.Name,
			Label:       value.Label,
			Description: description,
			Required:    value.Required,
			ReadOnly:    value.ReadOnly,
			Minimum:     toAPINilTime(v.Minimum),
			Maximum:     toAPINilTime(v.Maximum),
			Default:     toAPINilTime(v.Default),
			Layout:      toAPINilString(v.Layout),
		}), nil
	default:
		return orchestratorapi.ScalarParameter{}, fmt.Errorf("unsupported upstream scalar parameter type")
	}
}

func toAPINilTime(value *timestamppb.Timestamp) orchestratorapi.OptNilDateTime {
	result := orchestratorapi.OptNilDateTime{}
	if value != nil {
		result.SetTo(value.AsTime())
	}
	return result
}

func toAPINilInt64(value *int64) orchestratorapi.OptNilInt64 {
	result := orchestratorapi.OptNilInt64{}
	if value != nil {
		result.SetTo(*value)
	}
	return result
}

func toAPINilFloat64(value *float64) orchestratorapi.OptNilFloat64 {
	result := orchestratorapi.OptNilFloat64{}
	if value != nil {
		result.SetTo(*value)
	}
	return result
}

func toAPINilStringArray(value []string) orchestratorapi.OptNilStringArray {
	result := orchestratorapi.OptNilStringArray{}
	if value != nil {
		result.SetTo(value)
	}
	return result
}

func toAPINilInt64Array(value []int64) orchestratorapi.OptNilInt64Array {
	result := orchestratorapi.OptNilInt64Array{}
	if value != nil {
		result.SetTo(value)
	}
	return result
}

func toAPINilFloat64Array(value []float64) orchestratorapi.OptNilFloat64Array {
	result := orchestratorapi.OptNilFloat64Array{}
	if value != nil {
		result.SetTo(value)
	}
	return result
}

func toAPINilBool(value *bool) orchestratorapi.OptNilBool {
	result := orchestratorapi.OptNilBool{}
	if value != nil {
		result.SetTo(*value)
	}
	return result
}

func toAPIParameterLocation(value scientificmetadatav1.WebServiceParameterLocation) (orchestratorapi.ParameterLocation, error) {
	switch value {
	case scientificmetadatav1.WebServiceParameterLocation_WEB_SERVICE_PARAMETER_LOCATION_PATH:
		return orchestratorapi.ParameterLocationPATH, nil
	case scientificmetadatav1.WebServiceParameterLocation_WEB_SERVICE_PARAMETER_LOCATION_QUERY:
		return orchestratorapi.ParameterLocationQUERY, nil
	case scientificmetadatav1.WebServiceParameterLocation_WEB_SERVICE_PARAMETER_LOCATION_HEADER:
		return orchestratorapi.ParameterLocationHEADER, nil
	default:
		return "", fmt.Errorf("unsupported upstream parameter location %q", value)
	}
}

func toAPIParameterRole(value scientificmetadatav1.WebServiceParameterRole) (orchestratorapi.OptNilParameterRole, error) {
	result := orchestratorapi.OptNilParameterRole{}
	switch value {
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_UNSPECIFIED:
		return result, nil
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_FORMAT:
		result.SetTo(orchestratorapi.ParameterRoleFORMAT)
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_START_DATE:
		result.SetTo(orchestratorapi.ParameterRoleSTARTDATE)
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_END_DATE:
		result.SetTo(orchestratorapi.ParameterRoleENDDATE)
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_MIN_LON:
		result.SetTo(orchestratorapi.ParameterRoleMINLON)
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_MAX_LON:
		result.SetTo(orchestratorapi.ParameterRoleMAXLON)
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_MIN_LAT:
		result.SetTo(orchestratorapi.ParameterRoleMINLAT)
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_MAX_LAT:
		result.SetTo(orchestratorapi.ParameterRoleMAXLAT)
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_LONGITUDE:
		result.SetTo(orchestratorapi.ParameterRoleLONGITUDE)
	case scientificmetadatav1.WebServiceParameterRole_WEB_SERVICE_PARAMETER_ROLE_LATITUDE:
		result.SetTo(orchestratorapi.ParameterRoleLATITUDE)
	default:
		return orchestratorapi.OptNilParameterRole{}, fmt.Errorf("unsupported upstream parameter role %q", value)
	}
	return result, nil
}
