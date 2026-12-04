package domain

import "github.com/EPOS-ERIC/epos-platform/packages/go/apperror"

// DynamicWebServiceInput is draft HTTP configuration with required LONGITUDE and LATITUDE roles.
type DynamicWebServiceInput struct {
	GenericWebServiceInput
}

// ServiceType identifies this draft as DYNAMIC.
func (*DynamicWebServiceInput) ServiceType() WebServiceType {
	return WebServiceTypeDynamic
}

// Normalize validates the shared HTTP configuration and requires exactly one parameter for each point coordinate.
func (w *DynamicWebServiceInput) Normalize() error {
	if w == nil {
		return apperror.Default(apperror.CodeInternal)
	}
	return w.normalize(WebServiceTypeDynamic)
}

// DynamicWebService is a stored distribution that adds a caller-selected point to the shared HTTP request model.
type DynamicWebService struct {
	GenericWebService
}

// ServiceType identifies the stored service as DYNAMIC.
func (*DynamicWebService) ServiceType() WebServiceType {
	return WebServiceTypeDynamic
}

// Normalize validates stored configuration and point roles in place, treating invalid metadata as an internal error.
func (w *DynamicWebService) Normalize() error {
	if w == nil {
		return apperror.Default(apperror.CodeInternal)
	}
	if err := w.normalize(WebServiceTypeDynamic); err != nil {
		return internalValidationError(err)
	}
	return nil
}

// NativeFormats returns the provider formats declared by the FORMAT role or the service's fixed format.
func (w *DynamicWebService) NativeFormats() []NativeFormat {
	return w.nativeFormats()
}

// PrepareAccess binds the selected point after resolving shared access fields, then renders the provider request.
// Both coordinates count as supplied values for template activation.
func (w *DynamicWebService) PrepareAccess(input DistributionAccessInput) (PreparedHTTPRequest, error) {
	dynamic, ok := input.Input.(DynamicAccessInput)
	if !ok {
		return PreparedHTTPRequest{}, apperror.Field("type", "Request type does not match service configuration.", nil)
	}

	longitude := w.parameterWithRole(WebServiceParameterRoleLongitude)
	latitude := w.parameterWithRole(WebServiceParameterRoleLatitude)
	if longitude == nil || latitude == nil {
		return PreparedHTTPRequest{}, apperror.Default(apperror.CodeInternal)
	}

	values, err := w.prepareAccessValues(input)
	if err != nil {
		return PreparedHTTPRequest{}, err
	}

	if err := values.bindRole(longitude, "longitude", AccessFloat(dynamic.Longitude)); err != nil {
		return PreparedHTTPRequest{}, err
	}

	if err := values.bindRole(latitude, "latitude", AccessFloat(dynamic.Latitude)); err != nil {
		return PreparedHTTPRequest{}, err
	}

	return w.prepareHTTPRequest(values)
}
