package domain

import (
	"strconv"
	"time"

	"github.com/google/uuid"
)

// DistributionAccessInput combines service-specific input with optional native format and filters.
// Nil selectors and filters leave the stored defaults in effect.
type DistributionAccessInput struct {
	Input         WebServiceAccessInput
	OutputFormat  *string
	BBox          *BoundingBox
	TemporalRange *TemporalRange
	Parameters    []DistributionAccessParameter
}

// WebServiceAccessInput is the service-specific part of an access request.
// Its concrete type must match the stored distribution type.
type WebServiceAccessInput interface {
	webServiceAccessInput()
}

// HTTPAccessInput identifies an HTTP access request.
type HTTPAccessInput struct{}

// webServiceAccessInput marks HTTPAccessInput as an access request variant.
func (HTTPAccessInput) webServiceAccessInput() {}

// DynamicAccessInput contains the required point.
type DynamicAccessInput struct {
	Longitude float64
	Latitude  float64
}

// webServiceAccessInput marks DynamicAccessInput as an access request variant.
func (DynamicAccessInput) webServiceAccessInput() {}

// WFSAccessInput contains optional GetFeature overrides.
type WFSAccessInput struct {
	FeatureType *string
}

// webServiceAccessInput marks WFSAccessInput as an access request variant.
func (WFSAccessInput) webServiceAccessInput() {}

// BoundingBox names the four bounds. The platform does not reproject the coordinates.
type BoundingBox struct {
	// West is equivalent to minimum longigude
	West float64
	// South is equivalent to minimum latitude
	South float64
	// East is equivalent to maximum longigude
	East float64
	// North is equivalent to maximum latitude
	North float64
}

// TemporalRange holds the two instants before provider-specific date formatting.
type TemporalRange struct {
	Start time.Time
	End   time.Time
}

// DistributionAccessParameter assigns a value to a role-free parameter by its configured ID.
type DistributionAccessParameter struct {
	ID    uuid.UUID
	Value AccessValue
}

// AccessValue preserves scalar types and scalar/array shape at the transport boundary.
type AccessValue interface {
	// TypeName returns a readable type name without exposing the value.
	TypeName() string
	accessValue()
}

// AccessScalar restricts array elements and template children to scalar values.
type AccessScalar interface {
	AccessValue
	// Text returns unescaped outbound text; validation must happen before serialization.
	Text() string
	accessScalar()
}

type (
	AccessString  string
	AccessBoolean bool
	AccessInteger int64
	AccessFloat   float64
	AccessArray   []AccessScalar
)

// accessValue marks AccessString as a supported assignment value.
func (AccessString) accessValue() {}

// accessValue marks AccessBoolean as a supported assignment value.
func (AccessBoolean) accessValue() {}

// accessValue marks AccessInteger as a supported assignment value.
func (AccessInteger) accessValue() {}

// accessValue marks AccessFloat as a supported assignment value.
func (AccessFloat) accessValue() {}

// accessValue marks AccessArray as a supported assignment value.
func (AccessArray) accessValue() {}

// TypeName returns the validation label for strings.
func (AccessString) TypeName() string { return "string" }

// TypeName returns the validation label for booleans.
func (AccessBoolean) TypeName() string { return "boolean" }

// TypeName returns the validation label for integers.
func (AccessInteger) TypeName() string { return "integer" }

// TypeName returns the validation label for floating-point numbers.
func (AccessFloat) TypeName() string { return "float" }

// TypeName returns the validation label for arrays.
func (AccessArray) TypeName() string { return "array" }

// accessScalar marks AccessString as a valid scalar or array element.
func (AccessString) accessScalar() {}

// accessScalar marks AccessBoolean as a valid scalar or array element.
func (AccessBoolean) accessScalar() {}

// accessScalar marks AccessInteger as a valid scalar or array element.
func (AccessInteger) accessScalar() {}

// accessScalar marks AccessFloat as a valid scalar or array element.
func (AccessFloat) accessScalar() {}

// Text returns the string unchanged, without URL or JSON escaping.
func (value AccessString) Text() string { return string(value) }

// Text returns true or false.
func (value AccessBoolean) Text() string { return strconv.FormatBool(bool(value)) }

// Text returns the integer in signed decimal notation.
func (value AccessInteger) Text() string { return strconv.FormatInt(int64(value), 10) }

// Text returns the float's shortest round-trippable representation.
func (value AccessFloat) Text() string { return strconv.FormatFloat(float64(value), 'g', -1, 64) }

// PreparedHTTPRequest is a fully rendered upstream request; nil Body means absent.
type PreparedHTTPRequest struct {
	Method  HTTPMethod
	URL     string
	Headers map[string]string
	Body    []byte
}

// DistributionAccess identifies the resource and version whose metadata produced the rendered request.
type DistributionAccess struct {
	ResourceID uuid.UUID
	VersionID  uuid.UUID
	PreparedHTTPRequest
}
