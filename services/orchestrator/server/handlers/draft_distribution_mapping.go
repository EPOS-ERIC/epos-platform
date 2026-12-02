package handlers

import (
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	orchestratorapi "github.com/EPOS-ERIC/epos-platform/services/orchestrator/gen/orchestratorapi"
	"github.com/google/uuid"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func toProtoTemporal(v orchestratorapi.OptTemporalCoverage) *scientificmetadatav1.Temporal {
	if !v.Set {
		return nil
	}
	r := &scientificmetadatav1.Temporal{}
	if v.Value.Start.Set && !v.Value.Start.Null {
		r.Start = timestamppb.New(v.Value.Start.Value)
	}
	if v.Value.End.Set && !v.Value.End.Null {
		r.End = timestamppb.New(v.Value.End.Value)
	}
	return r
}

func toProtoGeologicalTemporal(v orchestratorapi.GeologicalTemporalCoverage) *scientificmetadatav1.GeologicalTemporalCoverage {
	result := &scientificmetadatav1.GeologicalTemporalCoverage{}
	if v.StartMya.Set && !v.StartMya.Null {
		result.StartMya = new(v.StartMya.Value)
	}
	if v.EndMya.Set && !v.EndMya.Null {
		result.EndMya = new(v.EndMya.Value)
	}
	return result
}

func toProtoWebServiceDraft(v orchestratorapi.WebServiceDraft) *scientificmetadatav1.WebServiceInput {
	r := &scientificmetadatav1.WebServiceInput{}
	switch v.Type {
	case orchestratorapi.HttpWebServiceDraftWebServiceDraft:
		service := v.HttpWebServiceDraft
		mapped := toProtoHTTPWebServiceDraft(service)
		r.Service = &scientificmetadatav1.WebServiceInput_Http{Http: mapped}
	case orchestratorapi.DynamicWebServiceDraftWebServiceDraft:
		service := v.DynamicWebServiceDraft
		generic := toProtoHTTPWebServiceDraft(orchestratorapi.HttpWebServiceDraft{
			ResourceID:       service.ResourceID,
			VisibleOn:        service.VisibleOn,
			Provider:         service.Provider,
			DocumentationURI: service.DocumentationURI,
			ContactPoints:    service.ContactPoints,
			Keywords:         service.Keywords,
			TemplateURL:      service.TemplateURL,
			Method:           service.Method,
			Format:           service.Format,
			Parameters:       service.Parameters,
			BodyContentType:  service.BodyContentType,
			BodyTemplate:     service.BodyTemplate,
			BodyRequired:     service.BodyRequired,
			BodyParameters:   service.BodyParameters,
		})
		r.Service = &scientificmetadatav1.WebServiceInput_Dynamic{Dynamic: &scientificmetadatav1.DynamicWebServiceInput{
			Common:      generic.Common,
			TemplateUrl: generic.TemplateUrl,
			Method:      generic.Method,
			Format:      generic.Format,
			Parameters:  generic.Parameters,
			Body:        generic.Body,
		}}
	case orchestratorapi.WfsWebServiceDraftWebServiceDraft:
		service := v.WfsWebServiceDraft
		mapped := toProtoWFSWebServiceConfigurationDraft(service)
		mapped.Common = toProtoWebServiceCommonInput(service.ResourceID, service.VisibleOn, service.Provider, service.DocumentationURI, service.ContactPoints, service.Keywords)
		r.Service = &scientificmetadatav1.WebServiceInput_Wfs{Wfs: mapped}
	case orchestratorapi.WmsWebServiceDraftWebServiceDraft:
		service := v.WmsWebServiceDraft
		mapped := toProtoWMSWebServiceConfigurationDraft(service)
		mapped.Common = toProtoWebServiceCommonInput(service.ResourceID, service.VisibleOn, service.Provider, service.DocumentationURI, service.ContactPoints, service.Keywords)
		r.Service = &scientificmetadatav1.WebServiceInput_Wms{Wms: mapped}
	case orchestratorapi.WmtsWebServiceDraftWebServiceDraft:
		service := v.WmtsWebServiceDraft
		mapped := toProtoWMTSWebServiceConfigurationDraft(service)
		mapped.Common = toProtoWebServiceCommonInput(service.ResourceID, service.VisibleOn, service.Provider, service.DocumentationURI, service.ContactPoints, service.Keywords)
		r.Service = &scientificmetadatav1.WebServiceInput_Wmts{Wmts: mapped}
	default:
		return r
	}
	return r
}

func toProtoWebServiceCommonInput(resourceID orchestratorapi.OptUUID, visibleOn orchestratorapi.OptNilWebServiceVisibleOnArray, provider orchestratorapi.OptUUID, documentation orchestratorapi.OptURI, contacts []uuid.UUID, keywords []orchestratorapi.Keyword) *scientificmetadatav1.WebServiceCommonInput {
	result := &scientificmetadatav1.WebServiceCommonInput{
		ResourceId:    protoOptionalUUID(resourceID),
		ProviderId:    protoOptionalUUID(provider),
		VisibleOn:     toProtoWebServiceVisibleOn(visibleOn),
		ContactPoints: uuidStrings(contacts),
		Keywords:      toProtoKeywords(keywords),
	}
	if documentation.Set {
		result.DocumentationUri = new(documentation.Value.String())
	}
	return result
}

func toProtoHTTPWebServiceDraft(value orchestratorapi.HttpWebServiceDraft) *scientificmetadatav1.HTTPWebServiceInput {
	result := &scientificmetadatav1.HTTPWebServiceInput{
		Common:      toProtoWebServiceCommonInput(value.ResourceID, value.VisibleOn, value.Provider, value.DocumentationURI, value.ContactPoints, value.Keywords),
		TemplateUrl: value.TemplateURL,
		Method:      toProtoWebServiceMethod(value.Method),
		Format:      value.Format,
	}
	for _, parameter := range value.Parameters {
		result.Parameters = append(result.Parameters, toProtoParameterDraft(parameter))
	}
	if value.BodyRequired.Set || value.BodyContentType.Set || value.BodyTemplate.Set || len(value.BodyParameters) > 0 {
		result.Body = &scientificmetadatav1.RequestBodyInput{
			ContentType: value.BodyContentType.Value,
			Template:    value.BodyTemplate.Value,
		}
		if value.BodyRequired.Set {
			result.Body.Required = new(value.BodyRequired.Value)
		}
		for _, parameter := range value.BodyParameters {
			result.Body.Parameters = append(result.Body.Parameters, toProtoScalarParameterDraft(parameter))
		}
	}
	return result
}

func toProtoWFSWebServiceConfigurationDraft(value orchestratorapi.WfsWebServiceDraft) *scientificmetadatav1.WFSWebServiceInput {
	result := &scientificmetadatav1.WFSWebServiceInput{
		GetFeatureTemplateUrl: value.GetFeatureTemplateURL,
		Version:               string(value.Version),
		DefaultFeatureType:    value.DefaultFeatureType,
		DefaultOutputFormat:   value.DefaultOutputFormat,
		ResultLimit:           protoOptionalInt64(value.ResultLimit),
		ResultLimitEditable:   value.ResultLimitEditable,
	}
	result.FeatureTypes = value.FeatureTypes
	result.OutputFormats = value.OutputFormats
	for _, parameter := range value.Parameters {
		result.Parameters = append(result.Parameters, toProtoParameterDraft(parameter))
	}
	return result
}

func toProtoWMTSWebServiceConfigurationDraft(value orchestratorapi.WmtsWebServiceDraft) *scientificmetadatav1.WMTSWebServiceInput {
	result := &scientificmetadatav1.WMTSWebServiceInput{CapabilitiesUrl: value.CapabilitiesURL.String(), DefaultLayer: value.DefaultLayer}
	for _, layer := range value.Layers {
		mapped := &scientificmetadatav1.WMTSLayerInput{
			Name:       layer.Name,
			ResourceId: protoOptionalUUID(layer.ResourceID),
		}

		if layer.DefaultStyle.Set {
			mapped.DefaultStyle = new(layer.DefaultStyle.Value)
		}
		mapped.Styles = layer.Styles
		result.Layers = append(result.Layers, mapped)
	}
	for _, parameter := range value.GetTileParameters {
		result.GetTileParameters = append(result.GetTileParameters, toProtoParameterDraft(parameter))
	}
	for _, parameter := range value.GetFeatureInfoParameters {
		result.GetFeatureInfoParameters = append(result.GetFeatureInfoParameters, toProtoParameterDraft(parameter))
	}
	return result
}

func toProtoWMSWebServiceConfigurationDraft(value orchestratorapi.WmsWebServiceDraft) *scientificmetadatav1.WMSWebServiceInput {
	result := &scientificmetadatav1.WMSWebServiceInput{
		CapabilitiesUrl:      value.CapabilitiesURL.String(),
		DefaultLayer:         value.DefaultLayer,
		TransparencyEditable: value.TransparencyEditable,
		DefaultTransparency:  value.DefaultTransparency,
	}
	for _, layer := range value.Layers {
		mapped := &scientificmetadatav1.WMSLayerInput{
			ResourceId:   protoOptionalUUID(layer.ResourceID),
			Name:         layer.Name,
			DefaultStyle: layer.DefaultStyle,
			Styles:       layer.Styles,
		}

		result.Layers = append(result.Layers, mapped)
	}
	for _, parameter := range value.GetMapParameters {
		result.GetMapParameters = append(result.GetMapParameters, toProtoParameterDraft(parameter))
	}
	for _, parameter := range value.GetFeatureInfoParameters {
		result.GetFeatureInfoParameters = append(result.GetFeatureInfoParameters, toProtoParameterDraft(parameter))
	}
	return result
}

func toProtoDistribution(v orchestratorapi.DistributionDraft) (*scientificmetadatav1.DistributionInput, error) {
	title, description, license, byteSize := distributionFields(v)
	distributionType, err := toProtoDistributionType(v.Type)
	if err != nil {
		return nil, err
	}
	r := &scientificmetadatav1.DistributionInput{
		Type:        distributionType,
		Title:       title,
		Description: description,
		License:     license,
		ByteSize:    byteSize,
	}
	if v.IsWebServiceDistributionDraft() {
		x := v.WebServiceDistributionDraft
		r.ResourceId = protoOptionalUUID(x.ResourceID)
		r.Delivery = &scientificmetadatav1.DistributionInput_WebService{
			WebService: toProtoWebServiceDraft(x.WebService),
		}
		return r, nil
	}

	x := v.DownloadableFileDistributionDraft
	r.ResourceId = protoOptionalUUID(x.ResourceID)
	r.Delivery = &scientificmetadatav1.DistributionInput_DownloadableFile{
		DownloadableFile: &scientificmetadatav1.DownloadableFile{
			Url:    x.DownloadableFile.URL.String(),
			Format: x.DownloadableFile.Format,
		},
	}
	return r, nil
}

func distributionFields(v orchestratorapi.DistributionDraft) (string, string, *string, *int64) {
	if v.IsWebServiceDistributionDraft() {
		x := v.WebServiceDistributionDraft
		return x.Title, x.Description.Value, toClientStringPtr(x.License), protoOptionalInt64(x.ByteSize)
	}
	x := v.DownloadableFileDistributionDraft
	return x.Title, x.Description.Value, toClientStringPtr(x.License), protoOptionalInt64(x.ByteSize)
}

func toProtoWebServiceMethod(value orchestratorapi.WebServiceMethod) scientificmetadatav1.WebServiceMethod {
	switch value {
	case orchestratorapi.WebServiceMethodGET:
		return scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_GET
	case orchestratorapi.WebServiceMethodPOST:
		return scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_POST
	case orchestratorapi.WebServiceMethodPUT:
		return scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_PUT
	case orchestratorapi.WebServiceMethodDELETE:
		return scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_DELETE
	default:
		return scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_UNSPECIFIED
	}
}

func toProtoWebServiceVisibleOn(value orchestratorapi.OptNilWebServiceVisibleOnArray) []scientificmetadatav1.WebServiceVisibleOn {
	values, ok := value.Get()
	if !ok {
		return nil
	}
	result := make([]scientificmetadatav1.WebServiceVisibleOn, len(values))
	for i, item := range values {
		switch item {
		case orchestratorapi.WebServiceVisibleOnGRAPH:
			result[i] = scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_GRAPH
		case orchestratorapi.WebServiceVisibleOnTABLE:
			result[i] = scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_TABLE
		case orchestratorapi.WebServiceVisibleOnMAP:
			result[i] = scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_MAP
		default:
			result[i] = scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_UNSPECIFIED
		}
	}
	return result
}
