package domain

import (
	"fmt"
	"reflect"

	"github.com/EPOS-ERIC/epos-platform/packages/go/apperror"
	"github.com/google/uuid"
)

// HTTPMethod is the method of a prepared upstream request.
type HTTPMethod string

const (
	HTTPMethodGet    HTTPMethod = "GET"
	HTTPMethodPost   HTTPMethod = "POST"
	HTTPMethodPut    HTTPMethod = "PUT"
	HTTPMethodDelete HTTPMethod = "DELETE"
)

// Valid reports whether the platform supports this method for upstream requests.
func (m HTTPMethod) Valid() bool {
	switch m {
	case HTTPMethodGet, HTTPMethodPost, HTTPMethodPut, HTTPMethodDelete:
		return true
	default:
		return false
	}
}

// WebServiceType is the discriminator for draft and stored service configurations.
type WebServiceType string

const (
	WebServiceTypeWMS     WebServiceType = "WMS"
	WebServiceTypeHTTP    WebServiceType = "HTTP"
	WebServiceTypeWMTS    WebServiceType = "WMTS"
	WebServiceTypeWFS     WebServiceType = "WFS"
	WebServiceTypeDynamic WebServiceType = "DYNAMIC"
)

// Valid reports whether the discriminator names a supported service configuration.
func (t WebServiceType) Valid() bool {
	switch t {
	case WebServiceTypeWMS, WebServiceTypeHTTP, WebServiceTypeWMTS, WebServiceTypeWFS, WebServiceTypeDynamic:
		return true
	default:
		return false
	}
}

// WebServiceVisibleOn identifies a view where clients may display the distribution.
type WebServiceVisibleOn string

const (
	WebServiceVisibleOnGraph WebServiceVisibleOn = "GRAPH"
	WebServiceVisibleOnTable WebServiceVisibleOn = "TABLE"
	WebServiceVisibleOnMap   WebServiceVisibleOn = "MAP"
)

// Valid reports whether the view is a supported display target.
func (v WebServiceVisibleOn) Valid() bool {
	switch v {
	case WebServiceVisibleOnGraph, WebServiceVisibleOnTable, WebServiceVisibleOnMap:
		return true
	default:
		return false
	}
}

// isTypedNilWebService detects a nil concrete value held in a non-nil interface.
func isTypedNilWebService(value any) bool {
	if value == nil {
		return false
	}
	v := reflect.ValueOf(value)
	kind := v.Kind()
	if kind == reflect.Chan || kind == reflect.Func || kind == reflect.Interface ||
		kind == reflect.Map || kind == reflect.Pointer || kind == reflect.Slice {
		return v.IsNil()
	}
	return false
}

// WebService is a stored service configuration, including variants that clients access directly.
// Normalize validates and canonicalizes its stored metadata in place.
type WebService interface {
	ServiceType() WebServiceType
	Common() *WebServiceCommon
	Normalize() error
}

// ExecutableWebService is a stored service for which the backend can prepare an upstream request.
// PrepareAccess only renders the request; retrieval is handled separately.
type ExecutableWebService interface {
	WebService
	NativeFormats() []NativeFormat
	PrepareAccess(DistributionAccessInput) (PreparedHTTPRequest, error)
}

// WebServiceCommon holds stored identity, display settings and provider metadata shared by all variants.
type WebServiceCommon struct {
	ID               uuid.UUID
	ResourceID       uuid.UUID
	VisibleOn        []WebServiceVisibleOn
	Provider         *OrganizationMetadata
	DocumentationURI *string
	ContactPoints    []ContactPoint
	Keywords         []string
}

// Common returns the shared metadata so callers need not inspect the concrete variant.
func (w *WebServiceCommon) Common() *WebServiceCommon {
	return w
}

// Normalize validates the stored service ID and references and normalizes display and documentation metadata.
func (w *WebServiceCommon) Normalize() error {
	if w.ID == uuid.Nil {
		return fmt.Errorf("web service ID is required: %w", apperror.Default(apperror.CodeValidationFailed))
	}

	visibleOn, err := normalizeWebServiceVisibleOn(w.VisibleOn)
	if err != nil {
		return fmt.Errorf("visible on: %w", err)
	}
	w.VisibleOn = visibleOn
	w.Keywords, err = normalizeKeywords(w.Keywords)
	if err != nil {
		return fmt.Errorf("keywords: %w", err)
	}

	if err := normalizeOptionalHTTPURL(w.DocumentationURI, "documentation_uri"); err != nil {
		return err
	}

	if w.Provider != nil {
		if err := w.Provider.Normalize(); err != nil {
			return fmt.Errorf("provider: %w", err)
		}
	}

	if err := validateContactPoints(w.ContactPoints, "web service contact point"); err != nil {
		return fmt.Errorf("contact points: %w", err)
	}

	return nil
}

// ########### INPUT ###########

// WebServiceInput is draft configuration with validation errors targeted at caller-controlled fields.
type WebServiceInput interface {
	ServiceType() WebServiceType
	CommonInput() *WebServiceCommonInput
	Normalize() error
}

// WebServiceCommonInput contains caller-controlled web-service fields.
type WebServiceCommonInput struct {
	ResourceID       *uuid.UUID
	VisibleOn        []WebServiceVisibleOn
	ProviderID       *uuid.UUID
	DocumentationURI *string
	ContactPointIDs  []uuid.UUID
	Keywords         []string
}

// CommonInput returns the shared draft fields without inspecting the concrete variant.
func (w *WebServiceCommonInput) CommonInput() *WebServiceCommonInput {
	return w
}

// Normalize validates draft references and normalizes shared display and documentation metadata.
func (w *WebServiceCommonInput) Normalize() error {
	visibleOn, err := normalizeWebServiceVisibleOn(w.VisibleOn)
	if err != nil {
		return apperror.Field("visible_on", "Audience selection must contain supported values.", err)
	}
	w.VisibleOn = visibleOn
	w.Keywords, err = normalizeKeywordInput(w.Keywords)
	if err != nil {
		return err
	}

	if w.ProviderID != nil && *w.ProviderID == uuid.Nil {
		return apperror.Field("provider", "Provider must be a valid UUID.", nil)
	}
	if err := validateUUIDListField(w.ContactPointIDs, "contact_points", "Contact point"); err != nil {
		return err
	}
	if err := normalizeOptionalHTTPURL(w.DocumentationURI, "documentation_uri"); err != nil {
		return err
	}
	return nil
}
