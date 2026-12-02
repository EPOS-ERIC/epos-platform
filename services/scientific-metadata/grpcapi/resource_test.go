package grpcapi

import (
	"slices"
	"testing"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	scientificmetadatav1 "github.com/EPOS-ERIC/epos-platform/packages/protobuf/gen/go/scientific_metadata/v1"
	"github.com/EPOS-ERIC/epos-platform/services/scientific-metadata/domain"
	"github.com/google/uuid"
)

func TestParameterMappingsUseScalarTemplateAndBodyChildren(t *testing.T) {
	child := domain.Parameter{
		Name:   "value",
		Label:  "Value",
		Schema: domain.StringSchema{Enum: []domain.StringEnumOption{{Value: "one"}, {Value: "two"}}},
		ID:     uuid.New(),
	}
	value := domain.Parameter{
		Name:  "filter",
		Label: "Filter",
		Schema: domain.TemplateSchema{
			Template:   "{{.value}}",
			Parameters: []domain.Parameter{child},
		},
		ID: uuid.New(),
	}

	proto := parameterOutput(domain.WebServiceParameter{Parameter: value, Location: domain.ParameterLocationQuery})
	template := proto.GetTemplate()
	if template == nil || len(template.Parameters) != 1 {
		t.Fatalf("template parameters = %+v, want one scalar parameter", template)
	}
	if template.Parameters[0].GetString_() == nil || len(template.Parameters[0].GetString_().GetEnum()) != 2 {
		t.Fatalf("template child = %+v, want scalar string parameter", template.Parameters[0])
	}
	inputProto := &scientificmetadatav1.ParameterInput{
		Name:  "filter",
		Label: "Filter",
		Value: &scientificmetadatav1.ParameterInput_Template{Template: &scientificmetadatav1.TemplateParameterInput{
			Template: "{{.value}}",
			Parameters: []*scientificmetadatav1.ScalarParameterInput{{
				Name:  "value",
				Label: "Value",
				Value: &scientificmetadatav1.ScalarParameterInput_String_{String_: &scientificmetadatav1.ScalarStringParameter{
					Enum: []*scientificmetadatav1.StringEnumOption{{Value: "one"}, {Value: "two"}},
				}},
			}},
		}},
	}
	mapped, err := parameterInput(inputProto)
	if err != nil {
		t.Fatalf("parameterInput() error = %v", err)
	}
	mappedTemplate, ok := mapped.Schema.(domain.TemplateSchemaInput)
	if !ok || len(mappedTemplate.Parameters) != 1 || len(mappedTemplate.Parameters[0].Schema.(domain.StringSchema).Enum) != 2 {
		t.Fatalf("mapped template = %+v, want one scalar child", mapped.Schema)
	}

	contentType := "application/json"
	bodyTemplate := "{{.value}}"
	documentationURI := "https://example.test/docs"
	service, err := toDomainWebServiceInput(&scientificmetadatav1.WebServiceInput{
		Service: &scientificmetadatav1.WebServiceInput_Http{Http: &scientificmetadatav1.HTTPWebServiceInput{
			Common:      &scientificmetadatav1.WebServiceCommonInput{DocumentationUri: &documentationURI},
			TemplateUrl: "https://example.test",
			Method:      scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_POST,
			Format:      "application/json",
			Body: &scientificmetadatav1.RequestBodyInput{
				ContentType: contentType,
				Template:    bodyTemplate,
				Parameters: []*scientificmetadatav1.ScalarParameterInput{{
					Name:  "value",
					Label: "Value",
					Value: &scientificmetadatav1.ScalarParameterInput_String_{String_: &scientificmetadatav1.ScalarStringParameter{
						Enum: []*scientificmetadatav1.StringEnumOption{{Value: "one"}, {Value: "two"}},
					}},
				}},
			},
		}},
	})
	if err != nil {
		t.Fatalf("toDomainWebServiceInput() error = %v", err)
	}
	if service.CommonInput().DocumentationURI == nil || *service.CommonInput().DocumentationURI != documentationURI {
		t.Fatalf("documentation URI = %v, want %q", service.CommonInput().DocumentationURI, documentationURI)
	}
	configuration := service.(*domain.HTTPWebServiceInput)
	if configuration.Body == nil || len(configuration.Body.Parameters) != 1 {
		t.Fatalf("mapped body = %+v, want one scalar child", configuration.Body)
	}
}

func TestWebServiceParameterMappingsPreserveExplode(t *testing.T) {
	parameter := &scientificmetadatav1.ParameterInput{
		Name:  "value",
		Label: "Value",
		Value: &scientificmetadatav1.ParameterInput_String_{String_: &scientificmetadatav1.StringParameter{
			Default:        []string{"one", "two"},
			Enum:           []*scientificmetadatav1.StringEnumOption{{Value: "one"}, {Value: "two"}},
			MultipleValues: true,
		}},
		Location: scientificmetadatav1.WebServiceParameterLocation_WEB_SERVICE_PARAMETER_LOCATION_QUERY,
		Explode:  true,
	}
	input, err := toDomainWebServiceInput(&scientificmetadatav1.WebServiceInput{
		Service: &scientificmetadatav1.WebServiceInput_Http{Http: &scientificmetadatav1.HTTPWebServiceInput{
			Common: &scientificmetadatav1.WebServiceCommonInput{VisibleOn: []scientificmetadatav1.WebServiceVisibleOn{
				scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_GRAPH,
				scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_MAP,
			}},
			TemplateUrl: "https://example.test/{?value}",
			Method:      scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_GET,
			Format:      "application/json",
			Parameters:  []*scientificmetadatav1.ParameterInput{parameter},
		}},
	})
	if err != nil {
		t.Fatalf("toDomainWebServiceInput() error = %v", err)
	}
	configuration := input.(*domain.HTTPWebServiceInput)
	if len(configuration.Parameters) != 1 || !configuration.Parameters[0].Explode {
		t.Fatalf("input parameters = %+v, want explode parameter", configuration.Parameters)
	}
	if got := configuration.Parameters[0].Schema.(domain.StringSchema).Default; !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("input default = %v, want [one two]", got)
	}
	if input.ServiceType() != domain.WebServiceTypeHTTP || !slices.Equal(input.CommonInput().VisibleOn, []domain.WebServiceVisibleOn{domain.WebServiceVisibleOnGraph, domain.WebServiceVisibleOnMap}) {
		t.Fatalf("input web-service fields = type %q, visible on %v", input.ServiceType(), input.CommonInput().VisibleOn)
	}

	id := uuid.New()
	documentationURI := "https://example.test/docs"
	output := toProtoWebService(&domain.HTTPWebService{
		ID:               id,
		DocumentationURI: &documentationURI,
		VisibleOn: []domain.WebServiceVisibleOn{
			domain.WebServiceVisibleOnGraph,
			domain.WebServiceVisibleOnMap,
		},
		TemplateURL: "https://example.test/{?value}",
		Method:      domain.HTTPMethodGet,
		Format:      "application/json",
		Parameters: []domain.WebServiceParameter{{
			Name:     "value",
			Label:    "Value",
			Schema:   domain.StringSchema{Default: []string{"one", "two"}, Enum: []domain.StringEnumOption{{Value: "one"}, {Value: "two"}}, MultipleValues: true},
			ID:       id,
			Location: domain.ParameterLocationQuery,
			Explode:  true,
		}},
	})
	if len(output.GetHttp().GetParameters()) != 1 || !output.GetHttp().GetParameters()[0].GetExplode() {
		t.Fatalf("output parameters = %+v, want explode parameter", output.GetHttp().GetParameters())
	}
	if got := output.GetHttp().GetParameters()[0].GetString_().Default; !slices.Equal(got, []string{"one", "two"}) {
		t.Fatalf("output default = %v, want [one two]", got)
	}
	common := output.GetHttp().GetCommon()
	if len(common.VisibleOn) != 2 || common.VisibleOn[0] != scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_GRAPH || common.VisibleOn[1] != scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_MAP {
		t.Fatalf("output web-service visible on = %v", common.VisibleOn)
	}
	if common.GetDocumentationUri() != documentationURI {
		t.Fatalf("documentation URI = %q, want %q", common.GetDocumentationUri(), documentationURI)
	}
}

func TestWebServiceInputRejectsUnspecifiedEnums(t *testing.T) {
	base := func() *scientificmetadatav1.WebServiceInput {
		return &scientificmetadatav1.WebServiceInput{
			Service: &scientificmetadatav1.WebServiceInput_Http{Http: &scientificmetadatav1.HTTPWebServiceInput{
				TemplateUrl: "https://example.test",
				Format:      "application/json",
				Method:      scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_GET,
			}},
		}
	}

	method := base()
	method.GetHttp().Method = scientificmetadatav1.WebServiceMethod_WEB_SERVICE_METHOD_UNSPECIFIED
	if _, err := toDomainWebServiceInput(method); !apperror.IsCode(err, apperror.CodeValidationFailed) {
		t.Fatalf("unspecified method error = %v, want validation_failed", err)
	}

	typeValue := base()
	typeValue.Service = nil
	if _, err := toDomainWebServiceInput(typeValue); !apperror.IsCode(err, apperror.CodeValidationFailed) {
		t.Fatalf("unspecified type error = %v, want validation_failed", err)
	}

	visibleOn := base()
	visibleOn.GetHttp().Common = &scientificmetadatav1.WebServiceCommonInput{VisibleOn: []scientificmetadatav1.WebServiceVisibleOn{
		scientificmetadatav1.WebServiceVisibleOn_WEB_SERVICE_VISIBLE_ON_UNSPECIFIED,
	}}
	if _, err := toDomainWebServiceInput(visibleOn); !apperror.IsCode(err, apperror.CodeValidationFailed) {
		t.Fatalf("unspecified visible-on error = %v, want validation_failed", err)
	}

	parameter := base()
	parameter.GetHttp().Parameters = []*scientificmetadatav1.ParameterInput{{
		Name:  "value",
		Label: "Value",
		Value: &scientificmetadatav1.ParameterInput_String_{String_: &scientificmetadatav1.StringParameter{}},
	}}
	if _, err := toDomainWebServiceInput(parameter); !apperror.IsCode(err, apperror.CodeValidationFailed) {
		t.Fatalf("unspecified parameter location error = %v, want validation_failed", err)
	}
}
