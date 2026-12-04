package domain

import (
	"fmt"
	"net/url"
	"slices"
	"strings"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
)

// wfsReservedParameters lists platform-owned query keys for both supported versions.
var wfsReservedParameters = reservedParameterNames(
	"SERVICE",
	"REQUEST",
	"VERSION",
	"TYPENAME",
	"TYPENAMES",
)

// validateWFSChoices requires unique, nonblank feature types and an exact match for the default.
func validateWFSChoices(values []string, selected string) error {
	if len(values) == 0 {
		return apperror.Field("feature_types", "Configure at least one choice.", nil)
	}

	seen := make(map[string]struct{}, len(values))
	for i, value := range values {
		target := fmt.Sprintf("feature_types[%d]", i)
		if value == "" || strings.TrimSpace(value) != value {
			return apperror.Field(target, "Choices must not be blank or contain surrounding whitespace.", nil)
		}

		if _, exists := seen[value]; exists {
			return apperror.Field(target, "Choices must be unique.", nil)
		}

		seen[value] = struct{}{}
	}

	if _, exists := seen[selected]; !exists {
		return apperror.Field("default_feature_type", "Default must match a configured choice.", nil)
	}

	return nil
}

// ############### INPUT ###############

// WFSWebServiceInput is draft configuration for a GetFeature endpoint, its allowed selections and custom parameters.
type WFSWebServiceInput struct {
	WebServiceCommonInput
	GetFeatureTemplateURL string
	Version               string
	FeatureTypes          []string
	DefaultFeatureType    string
	Format                string
	Parameters            []WebServiceParameterInput
}

// ServiceType identifies this draft as WFS.
func (*WFSWebServiceInput) ServiceType() WebServiceType {
	return WebServiceTypeWFS
}

// Normalize validates WFS version, defaults, custom parameters and template configuration as draft input.
func (value *WFSWebServiceInput) Normalize() error {
	if err := value.WebServiceCommonInput.Normalize(); err != nil {
		return err
	}

	value.GetFeatureTemplateURL = strings.TrimSpace(value.GetFeatureTemplateURL)
	if value.Version != "1.1.0" && value.Version != "2.0.0" {
		return apperror.Field("version", "Select WFS version 1.1.0 or 2.0.0.", nil)
	}

	if err := validateWFSChoices(value.FeatureTypes, value.DefaultFeatureType); err != nil {
		return err
	}

	value.Format = strings.TrimSpace(value.Format)
	if value.Format == "" {
		return apperror.Field("format", "Format must not be blank.", nil)
	}

	parameters, err := parseWebServiceParameterInputs(value.Parameters, "parameters")
	if err != nil {
		return err
	}

	if err := validateWFSParameters(value.GetFeatureTemplateURL, parameters); err != nil {
		return err
	}

	value.Parameters = parameters
	return validateTemplateDefaults("parameters", parameters, nil)
}

// validateWFSParameters checks role compatibility and matches URL path placeholders to declared parameters.
// Platform-owned query keys are reserved in both parameter definitions and the URL.
func validateWFSParameters(templateURL string, parameters []WebServiceParameterInput) error {
	err := validateWebServiceParameterRoles(WebServiceTypeWFS, parameters, "parameters", nil)
	if err != nil {
		return err
	}

	for i, parameter := range parameters {
		target := fmt.Sprintf("parameters[%d]", i)
		if parameter.Location != ParameterLocationPath && parameter.Location != ParameterLocationQuery {
			return apperror.Field(target+".location", "WFS parameters must use PATH or QUERY location.", nil)
		}

		_, reserved := wfsReservedParameters[strings.ToUpper(parameter.Name)]
		if parameter.Location == ParameterLocationQuery && reserved {
			return apperror.Field(target+".name", "Standard WFS parameters cannot be redefined.", nil)
		}

		if parameter.Location == ParameterLocationQuery &&
			strings.EqualFold(parameter.Name, "OUTPUTFORMAT") &&
			(parameter.Role == nil || *parameter.Role != WebServiceParameterRoleFormat) {
			return apperror.Field(target+".role", "outputFormat must use the FORMAT role.", nil)
		}
	}

	endpoint, err := url.Parse(templateURL)
	if err != nil || endpoint.Host == "" || (endpoint.Scheme != "http" && endpoint.Scheme != "https") || endpoint.Fragment != "" {
		return apperror.Field("get_feature_template_url", "URL must be an absolute HTTP(S) URL without a fragment.", err)
	}

	if pathPlaceholderPattern.MatchString(endpoint.Host) || pathPlaceholderPattern.MatchString(endpoint.RawQuery) {
		return apperror.Field("get_feature_template_url", "Placeholders are only supported in the URL path.", nil)
	}

	if err := validatePathParameters(templateURL, pathParameterNames(parameters)); err != nil {
		return apperror.Field("get_feature_template_url", "Template URL placeholders must match declared path parameters.", err)
	}

	query, err := url.ParseQuery(endpoint.RawQuery)
	if err != nil {
		return apperror.Field("get_feature_template_url", "URL query must be valid.", err)
	}

	for name := range query {
		_, reserved := wfsReservedParameters[strings.ToUpper(name)]
		if reserved {
			return apperror.Field("get_feature_template_url", "Platform-generated WFS parameters must not appear in the URL query.", nil)
		}
	}

	return nil
}

// ############### END INPUT ###############

// WFSWebService is a stored GetFeature configuration with provider choices and optional custom filters.
type WFSWebService struct {
	WebServiceCommon
	GetFeatureTemplateURL string
	Version               string
	FeatureTypes          []string
	DefaultFeatureType    string
	Format                string
	Parameters            []WebServiceParameter
}

// ServiceType identifies the stored service as WFS.
func (w *WFSWebService) ServiceType() WebServiceType {
	return WebServiceTypeWFS
}

// Normalize reapplies the draft rules to stored configuration while preserving parameter identities.
// Invalid stored metadata is reported as an internal error.
func (w *WFSWebService) Normalize() (err error) {
	defer func() {
		if err != nil {
			err = internalValidationError(err)
		}
	}()

	if err := w.WebServiceCommon.Normalize(); err != nil {
		return err
	}

	w.GetFeatureTemplateURL = strings.TrimSpace(w.GetFeatureTemplateURL)
	if w.Version != "1.1.0" && w.Version != "2.0.0" {
		return apperror.Field("version", "Select WFS version 1.1.0 or 2.0.0.", nil)
	}

	err = validateWFSChoices(w.FeatureTypes, w.DefaultFeatureType)
	if err != nil {
		return err
	}

	w.Format = strings.TrimSpace(w.Format)
	if w.Format == "" {
		return apperror.Field("format", "Format must not be blank.", nil)
	}

	err = validatePersistedWebServiceParameters(w.Parameters)
	if err != nil {
		return err
	}

	parameters, err := parseWebServiceParameterInputs(webServiceParameterInputs(w.Parameters), "parameters")
	if err != nil {
		return err
	}

	err = validateWFSParameters(w.GetFeatureTemplateURL, parameters)
	if err != nil {
		return err
	}

	err = validateTemplateDefaults("parameters", parameters, nil)
	if err != nil {
		return err
	}

	w.Parameters, err = applyNormalizedWebServiceParameters(w.Parameters, parameters)
	return err
}

// SupportsBBox reports whether the service has all four bbox roles.
func (w *WFSWebService) SupportsBBox() bool {
	return (GenericWebService{Parameters: w.Parameters}).SupportsBBox()
}

// SupportsTemporalRange reports whether the service has both custom date roles.
func (w *WFSWebService) SupportsTemporalRange() bool {
	return (GenericWebService{Parameters: w.Parameters}).SupportsTemporalRange()
}

// NativeFormats returns formats from the FORMAT role or the fixed provider format.
func (w *WFSWebService) NativeFormats() []NativeFormat {
	return (&GenericWebService{Parameters: w.Parameters, Format: w.Format}).nativeFormats()
}

// PrepareAccess renders a WFS GetFeature request without contacting the provider.
// It uses the shared renderer for custom parameters and adds the version-specific WFS query keys.
// Configured parameters handle optional WFS keys and custom bbox and temporal roles.
func (w *WFSWebService) PrepareAccess(input DistributionAccessInput) (PreparedHTTPRequest, error) {
	wfs, ok := input.Input.(WFSAccessInput)
	if !ok {
		return PreparedHTTPRequest{}, apperror.Field("type", "Request type does not match service configuration.", nil)
	}

	featureType := w.DefaultFeatureType
	if wfs.FeatureType != nil {
		featureType = *wfs.FeatureType
	}

	if !slices.Contains(w.FeatureTypes, featureType) {
		return PreparedHTTPRequest{}, apperror.Field("feature_type", "Select a configured feature type.", nil)
	}

	featureKey := "typeName"
	switch w.Version {
	case "1.1.0":
	case "2.0.0":
		featureKey = "typeNames"
	default:
		return PreparedHTTPRequest{}, apperror.Default(apperror.CodeInternal)
	}

	query := url.Values{
		"SERVICE":  {"WFS"},
		"REQUEST":  {"GetFeature"},
		"VERSION":  {w.Version},
		featureKey: {featureType},
	}

	renderer := GenericWebService{
		TemplateURL: w.GetFeatureTemplateURL,
		Method:      HTTPMethodGet,
		Parameters:  w.Parameters,
		Format:      w.Format,
	}

	values, err := renderer.prepareAccessValues(input)
	if err != nil {
		return PreparedHTTPRequest{}, err
	}

	request, err := renderer.prepareHTTPRequest(values)
	if err != nil {
		return PreparedHTTPRequest{}, err
	}

	endpoint, err := url.Parse(request.URL)
	if err != nil {
		return PreparedHTTPRequest{}, apperror.Default(apperror.CodeInternal)
	}

	if endpoint.RawQuery != "" {
		endpoint.RawQuery += "&"
	}

	endpoint.RawQuery += query.Encode()
	request.URL = endpoint.String()
	return request, nil
}
