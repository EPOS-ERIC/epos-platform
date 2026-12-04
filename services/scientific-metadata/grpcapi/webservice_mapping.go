package grpcapi

import (
	"fmt"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/google/uuid"
)

func toProtoWebService(value domain.WebService) *scientificmetadatav1.WebService {
	common := value.Common()
	commonOutput := &scientificmetadatav1.WebServiceCommon{
		Id:               common.ID.String(),
		ResourceId:       common.ResourceID.String(),
		VisibleOn:        webServiceVisibleOnOutput(common.VisibleOn),
		DocumentationUri: common.DocumentationURI,
		Keywords:         common.Keywords,
	}
	if common.Provider != nil {
		commonOutput.ProviderReference = referenceOutput(common.Provider.ID, common.Provider.Name)
	}
	for _, contact := range common.ContactPoints {
		commonOutput.ContactPoints = append(commonOutput.ContactPoints, contact.ID.String())
	}
	result := &scientificmetadatav1.WebService{}
	switch service := value.(type) {
	case *domain.HTTPWebService:
		mapped := toProtoHTTPWebService(service.GenericWebService)
		mapped.Common = commonOutput
		mapped.NativeFormats = toProtoNativeFormats(service.NativeFormats())
		result.Service = &scientificmetadatav1.WebService_Http{Http: mapped}
	case *domain.DynamicWebService:
		generic := toProtoHTTPWebService(service.GenericWebService)
		result.Service = &scientificmetadatav1.WebService_Dynamic{Dynamic: &scientificmetadatav1.DynamicWebService{
			Common:                commonOutput,
			TemplateUrl:           generic.TemplateUrl,
			Format:                generic.Format,
			Method:                generic.Method,
			Parameters:            generic.Parameters,
			Body:                  generic.Body,
			NativeFormats:         toProtoNativeFormats(service.NativeFormats()),
			SupportsBbox:          generic.SupportsBbox,
			SupportsTemporalRange: generic.SupportsTemporalRange,
		}}
	case *domain.WFSWebService:
		mapped := toProtoWFSWebServiceConfiguration(service)
		mapped.Common = commonOutput
		mapped.NativeFormats = toProtoNativeFormats(service.NativeFormats())
		result.Service = &scientificmetadatav1.WebService_Wfs{Wfs: mapped}
	case *domain.WMSWebService:
		mapped := toProtoWMSWebServiceConfiguration(service)
		mapped.Common = commonOutput
		result.Service = &scientificmetadatav1.WebService_Wms{Wms: mapped}
	case *domain.WMTSWebService:
		mapped := toProtoWMTSWebServiceConfiguration(service)
		mapped.Common = commonOutput
		result.Service = &scientificmetadatav1.WebService_Wmts{Wmts: mapped}
	}
	return result
}

func toProtoHTTPWebService(value domain.GenericWebService) *scientificmetadatav1.HTTPWebService {
	result := &scientificmetadatav1.HTTPWebService{
		TemplateUrl:           value.TemplateURL,
		Format:                value.Format,
		Method:                webServiceMethodOutput(value.Method),
		SupportsBbox:          value.SupportsBBox(),
		SupportsTemporalRange: value.SupportsTemporalRange(),
	}
	for _, parameter := range value.Parameters {
		result.Parameters = append(result.Parameters, parameterOutput(parameter))
	}
	if value.Body != nil {
		result.Body = &scientificmetadatav1.RequestBody{
			ContentType: value.Body.ContentType,
			Template:    value.Body.Template,
			Required:    value.Body.Required,
		}
		for _, parameter := range value.Body.Parameters {
			result.Body.Parameters = append(result.Body.Parameters, scalarParameterOutput(parameter))
		}
	}
	return result
}

func toProtoWFSWebServiceConfiguration(value *domain.WFSWebService) *scientificmetadatav1.WFSWebService {
	result := &scientificmetadatav1.WFSWebService{
		GetFeatureTemplateUrl: value.GetFeatureTemplateURL,
		Version:               value.Version,
		FeatureTypes:          value.FeatureTypes,
		DefaultFeatureType:    value.DefaultFeatureType,
		Format:                value.Format,
		SupportsBbox:          value.SupportsBBox(),
		SupportsTemporalRange: value.SupportsTemporalRange(),
	}
	for _, parameter := range value.Parameters {
		result.Parameters = append(result.Parameters, parameterOutput(parameter))
	}
	return result
}

func toProtoWMTSWebServiceConfiguration(value *domain.WMTSWebService) *scientificmetadatav1.WMTSWebService {
	result := &scientificmetadatav1.WMTSWebService{CapabilitiesUrl: value.CapabilitiesURL, DefaultLayer: value.DefaultLayer}
	for _, layer := range value.Layers {
		result.Layers = append(result.Layers, &scientificmetadatav1.WMTSLayer{
			Id:           layer.ID.String(),
			ResourceId:   layer.ResourceID.String(),
			Name:         layer.Name,
			DefaultStyle: layer.DefaultStyle,
			Styles:       layer.Styles,
		})
	}
	for _, parameter := range value.GetTileParameters {
		result.GetTileParameters = append(result.GetTileParameters, parameterOutput(parameter))
	}
	for _, parameter := range value.GetFeatureInfoParameters {
		result.GetFeatureInfoParameters = append(result.GetFeatureInfoParameters, parameterOutput(parameter))
	}
	return result
}

func toProtoWMSWebServiceConfiguration(value *domain.WMSWebService) *scientificmetadatav1.WMSWebService {
	result := &scientificmetadatav1.WMSWebService{
		CapabilitiesUrl:      value.CapabilitiesURL,
		DefaultLayer:         value.DefaultLayer,
		TransparencyEditable: value.TransparencyEditable,
		DefaultTransparency:  value.DefaultTransparency,
	}
	for _, parameter := range value.GetMapParameters {
		result.GetMapParameters = append(result.GetMapParameters, parameterOutput(parameter))
	}
	for _, parameter := range value.GetFeatureInfoParameters {
		result.GetFeatureInfoParameters = append(result.GetFeatureInfoParameters, parameterOutput(parameter))
	}
	for _, layer := range value.Layers {
		mapped := &scientificmetadatav1.WMSLayer{
			Id:           layer.ID.String(),
			ResourceId:   layer.ResourceID.String(),
			Name:         layer.Name,
			DefaultStyle: layer.DefaultStyle,
			Styles:       layer.Styles,
		}
		result.Layers = append(result.Layers, mapped)
	}
	return result
}

func toDomainWebServiceInput(value *scientificmetadatav1.WebServiceInput) (domain.WebServiceInput, error) {
	if value == nil {
		return nil, apperror.New(apperror.CodeValidationFailed, "web service is required") //nolint:wrapcheck
	}
	var commonValue *scientificmetadatav1.WebServiceCommonInput
	var service domain.WebServiceInput
	var err error
	switch v := value.GetService().(type) {
	case *scientificmetadatav1.WebServiceInput_Http:
		if v.Http == nil {
			return nil, apperror.Field("", "HTTP web service is required.", nil)
		}
		commonValue = v.Http.Common
		var generic domain.GenericWebServiceInput
		generic, err = toDomainGenericWebServiceInput(v.Http.GetTemplateUrl(), v.Http.GetMethod(), v.Http.GetFormat(), v.Http.GetParameters(), v.Http.GetBody())
		service = &domain.HTTPWebServiceInput{GenericWebServiceInput: generic}
	case *scientificmetadatav1.WebServiceInput_Dynamic:
		if v.Dynamic == nil {
			return nil, apperror.Field("", "DYNAMIC web service is required.", nil)
		}
		commonValue = v.Dynamic.Common
		var generic domain.GenericWebServiceInput
		generic, err = toDomainGenericWebServiceInput(v.Dynamic.GetTemplateUrl(), v.Dynamic.GetMethod(), v.Dynamic.GetFormat(), v.Dynamic.GetParameters(), v.Dynamic.GetBody())
		service = &domain.DynamicWebServiceInput{GenericWebServiceInput: generic}
	case *scientificmetadatav1.WebServiceInput_Wfs:
		if v.Wfs == nil {
			return nil, apperror.Field("", "WFS web service is required.", nil)
		}
		commonValue = v.Wfs.Common
		service, err = toDomainWFSWebServiceInput(v.Wfs)
	case *scientificmetadatav1.WebServiceInput_Wms:
		if v.Wms == nil {
			return nil, apperror.Field("", "WMS web service is required.", nil)
		}
		commonValue = v.Wms.Common
		service, err = toDomainWMSWebServiceInput(v.Wms)
	case *scientificmetadatav1.WebServiceInput_Wmts:
		if v.Wmts == nil {
			return nil, apperror.Field("", "WMTS web service is required.", nil)
		}
		commonValue = v.Wmts.Common
		service, err = toDomainWMTSWebServiceInput(v.Wmts)
	default:
		return nil, apperror.Field("", "Web service is required.", nil)
	}
	if err != nil {
		return nil, fmt.Errorf("map web service: %w", err)
	}
	if commonValue == nil {
		return service, nil
	}
	var resourceID *uuid.UUID
	if commonValue.ResourceId != nil {
		id, err := parseUUIDAt(*commonValue.ResourceId, "web service resource ID", "resource_id")
		if err != nil {
			return nil, err
		}
		resourceID = &id
	}
	contactPoints, err := resourceParseUUIDs(commonValue.GetContactPoints(), "web service contact point", "contact_points")
	if err != nil {
		return nil, err
	}
	var providerID *uuid.UUID
	if commonValue.ProviderId != nil {
		id, err := parseUUIDAt(commonValue.GetProviderId(), "web service provider", "provider")
		if err != nil {
			return nil, err
		}
		providerID = &id
	}
	visibleOn, err := webServiceVisibleOnInput(commonValue.GetVisibleOn())
	if err != nil {
		return nil, err
	}
	common := domain.WebServiceCommonInput{
		ResourceID:       resourceID,
		VisibleOn:        visibleOn,
		ProviderID:       providerID,
		DocumentationURI: commonValue.DocumentationUri,
		ContactPointIDs:  contactPoints,
		Keywords:         commonValue.Keywords,
	}
	*service.CommonInput() = common
	return service, nil
}

func toDomainGenericWebServiceInput(template string, methodValue scientificmetadatav1.WebServiceMethod, format string, parameterValues []*scientificmetadatav1.ParameterInput, bodyValue *scientificmetadatav1.RequestBodyInput) (domain.GenericWebServiceInput, error) {
	method, err := webServiceMethodInput(methodValue)
	if err != nil {
		return domain.GenericWebServiceInput{}, err
	}
	parameters, err := toDomainWebServiceParameters(parameterValues, "parameters")
	if err != nil {
		return domain.GenericWebServiceInput{}, err
	}
	var body *domain.RequestBodyInput
	if bodyValue != nil {
		bodyParameters := make([]domain.ParameterInput, 0, len(bodyValue.GetParameters()))
		for i, parameter := range bodyValue.GetParameters() {
			mapped, err := scalarParameterInput(parameter)
			if err != nil {
				return domain.GenericWebServiceInput{}, fmt.Errorf("map body parameter: %w", apperror.PrefixTarget(err, fmt.Sprintf("body_parameters[%d]", i)))
			}
			bodyParameters = append(bodyParameters, mapped)
		}
		body = &domain.RequestBodyInput{
			Required:    bodyValue.Required,
			ContentType: bodyValue.GetContentType(),
			Template:    bodyValue.GetTemplate(),
			Parameters:  bodyParameters,
		}
	}
	return domain.GenericWebServiceInput{
		TemplateURL: template,
		Method:      method,
		Body:        body,
		Parameters:  parameters,
		Format:      format,
	}, nil
}

func toDomainWFSWebServiceInput(value *scientificmetadatav1.WFSWebServiceInput) (*domain.WFSWebServiceInput, error) {
	parameters, err := toDomainWebServiceParameters(value.GetParameters(), "parameters")
	if err != nil {
		return nil, err
	}
	return &domain.WFSWebServiceInput{
		GetFeatureTemplateURL: value.GetGetFeatureTemplateUrl(),
		Version:               value.GetVersion(),
		FeatureTypes:          value.GetFeatureTypes(),
		DefaultFeatureType:    value.GetDefaultFeatureType(),
		Format:                value.GetFormat(),
		Parameters:            parameters,
	}, nil
}

func toDomainWMTSWebServiceInput(value *scientificmetadatav1.WMTSWebServiceInput) (*domain.WMTSWebServiceInput, error) {
	layers := make([]domain.WMTSLayerInput, 0, len(value.GetLayers()))
	for i, layer := range value.GetLayers() {
		if layer == nil {
			return nil, apperror.Field(fmt.Sprintf("layers[%d]", i), "WMTS layer is required.", nil)
		}
		resourceID, err := layerResourceID(layer.ResourceId, i)
		if err != nil {
			return nil, err
		}
		layers = append(layers, domain.WMTSLayerInput{
			ResourceID:   resourceID,
			Name:         layer.GetName(),
			DefaultStyle: layer.DefaultStyle,
			Styles:       layer.GetStyles(),
		})
	}
	tile, err := toDomainWebServiceParameters(value.GetGetTileParameters(), "get_tile_parameters")
	if err != nil {
		return nil, err
	}
	info, err := toDomainWebServiceParameters(value.GetGetFeatureInfoParameters(), "get_feature_info_parameters")
	if err != nil {
		return nil, err
	}
	return &domain.WMTSWebServiceInput{CapabilitiesURL: value.GetCapabilitiesUrl(), DefaultLayer: value.GetDefaultLayer(), Layers: layers, GetTileParameters: tile, GetFeatureInfoParameters: info}, nil
}

func toDomainWMSWebServiceInput(value *scientificmetadatav1.WMSWebServiceInput) (*domain.WMSWebServiceInput, error) {
	layers := make([]domain.WMSLayerInput, 0, len(value.GetLayers()))
	for i, layer := range value.GetLayers() {
		if layer == nil {
			return nil, apperror.Field(fmt.Sprintf("layers[%d]", i), "WMS layer is required.", nil)
		}
		resourceID, err := layerResourceID(layer.ResourceId, i)
		if err != nil {
			return nil, err
		}
		layers = append(layers, domain.WMSLayerInput{
			ResourceID:   resourceID,
			Name:         layer.GetName(),
			DefaultStyle: layer.GetDefaultStyle(),
			Styles:       layer.GetStyles(),
		})
	}
	getMapParameters, err := toDomainWebServiceParameters(value.GetGetMapParameters(), "get_map_parameters")
	if err != nil {
		return nil, err
	}
	getFeatureInfoParameters, err := toDomainWebServiceParameters(value.GetGetFeatureInfoParameters(), "get_feature_info_parameters")
	if err != nil {
		return nil, err
	}
	return &domain.WMSWebServiceInput{
		CapabilitiesURL:          value.GetCapabilitiesUrl(),
		DefaultLayer:             value.GetDefaultLayer(),
		Layers:                   layers,
		TransparencyEditable:     value.GetTransparencyEditable(),
		DefaultTransparency:      value.GetDefaultTransparency(),
		GetMapParameters:         getMapParameters,
		GetFeatureInfoParameters: getFeatureInfoParameters,
	}, nil
}

func layerResourceID(value *string, index int) (*uuid.UUID, error) {
	if value == nil {
		return nil, nil
	}
	id, err := parseUUIDAt(*value, "layer resource ID", fmt.Sprintf("layers[%d].resource_id", index))
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func toDomainWebServiceParameters(values []*scientificmetadatav1.ParameterInput, target string) ([]domain.WebServiceParameterInput, error) {
	result := make([]domain.WebServiceParameterInput, 0, len(values))
	for i, value := range values {
		mapped, err := webServiceParameterInput(value)
		if err != nil {
			return nil, fmt.Errorf("map parameter: %w", apperror.PrefixTarget(err, fmt.Sprintf("%s[%d]", target, i)))
		}
		result = append(result, mapped)
	}
	return result, nil
}
