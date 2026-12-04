package domain

import "github.com/EPOS-ERIC/epos-platform/packages/go/apperror"

// HTTPWebServiceInput is draft configuration for an HTTP distribution without a required point selection.
type HTTPWebServiceInput struct {
	GenericWebServiceInput
}

// ServiceType identifies this draft as HTTP.
func (*HTTPWebServiceInput) ServiceType() WebServiceType {
	return WebServiceTypeHTTP
}

// Normalize validates and canonicalizes the draft with HTTP-specific role rules.
func (w *HTTPWebServiceInput) Normalize() error {
	if w == nil {
		return apperror.Default(apperror.CodeInternal)
	}
	return w.normalize(WebServiceTypeHTTP)
}

// HTTPWebService is a stored distribution whose provider request is built from configured parameters and templates.
type HTTPWebService struct {
	GenericWebService
}

// ServiceType identifies the stored service as HTTP.
func (*HTTPWebService) ServiceType() WebServiceType {
	return WebServiceTypeHTTP
}

// Normalize validates stored configuration in place and reports invalid metadata as an internal error.
func (w *HTTPWebService) Normalize() error {
	if w == nil {
		return apperror.Default(apperror.CodeInternal)
	}
	if err := w.normalize(WebServiceTypeHTTP); err != nil {
		return internalValidationError(err)
	}
	return nil
}

// NativeFormats returns the provider formats declared by the FORMAT role or the service's fixed format.
func (w *HTTPWebService) NativeFormats() []NativeFormat {
	return w.nativeFormats()
}

// PrepareAccess resolves HTTP assignments, defaults and semantic fields, then renders the request without sending it.
func (w *HTTPWebService) PrepareAccess(input DistributionAccessInput) (PreparedHTTPRequest, error) {
	_, ok := input.Input.(HTTPAccessInput)
	if !ok {
		return PreparedHTTPRequest{}, apperror.Field("type", "Request type does not match service configuration.", nil)
	}

	values, err := w.prepareAccessValues(input)
	if err != nil {
		return PreparedHTTPRequest{}, err
	}

	return w.prepareHTTPRequest(values)
}
