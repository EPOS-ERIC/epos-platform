// Package ogenvalidation extracts field paths and safe messages from ogen errors.
package ogenvalidation

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/ogen-go/ogen/ogenerrors"
	"github.com/ogen-go/ogen/validate"
)

// URITarget finds the uniquely identifiable malformed URI field in decoded JSON.
// It returns an empty target when the match is ambiguous or cannot be recovered.
func URITarget(data []byte, err error) string {
	if bodyErr, ok := errors.AsType[*ogenerrors.DecodeBodyError](err); ok {
		data, err = bodyErr.Body, bodyErr.Err
	}

	uriErr, ok := errors.AsType[*url.Error](err)
	if !ok {
		return ""
	}
	fields := DecodeFields(err)
	if len(fields) == 0 {
		return ""
	}

	var value any
	if json.Unmarshal(data, &value) != nil {
		return ""
	}
	matches := uriTargets(value, fields, uriErr.URL, "")
	if len(matches) != 1 {
		return ""
	}
	return matches[0]
}

func uriTargets(value any, fields []string, invalid, path string) []string {
	if items, ok := value.([]any); ok {
		var matches []string
		for i, item := range items {
			matches = append(matches, uriTargets(item, fields, invalid, fmt.Sprintf("%s[%d]", path, i))...)
		}
		return matches
	}
	if len(fields) == 0 {
		if text, ok := value.(string); ok && text == invalid {
			return []string{path}
		}
		return nil
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil
	}
	next, ok := object[fields[0]]
	if !ok {
		return nil
	}
	if path != "" {
		path += "."
	}
	return uriTargets(next, fields[1:], invalid, path+fields[0])
}

// DecodeFields extracts generated field names from an ogen decode error.
func DecodeFields(err error) []string {
	if bodyErr, ok := errors.AsType[*ogenerrors.DecodeBodyError](err); ok {
		err = bodyErr.Err
	}

	var fields []string
	for current := err; current != nil; current = errors.Unwrap(current) {
		next := errors.Unwrap(current)
		if next == nil {
			break
		}
		prefix, ok := strings.CutSuffix(current.Error(), ": "+next.Error())
		if !ok {
			continue
		}
		quoted, ok := strings.CutPrefix(prefix, "decode field ")
		if !ok {
			continue
		}
		field, err := strconv.Unquote(quoted)
		if err != nil {
			return nil
		}
		fields = append(fields, field)
	}
	return fields
}

// Leaf returns the first invalid field path and the error for that field.
func Leaf(err error, target string) (string, error) {
	validationErr, ok := errors.AsType[*validate.Error](err)
	if !ok || len(validationErr.Fields) == 0 {
		return target, err
	}
	field := validationErr.Fields[0]
	switch {
	case strings.HasPrefix(field.Name, "["):
		target += field.Name
	case target == "":
		target = field.Name
	default:
		target += "." + field.Name
	}
	return Leaf(field.Error, target)
}

// Detail describes a validation error without exposing the rejected value.
func Detail(err error) string {
	if errors.Is(err, validate.ErrFieldRequired) {
		return "Field is required."
	}
	if minLengthErr, ok := errors.AsType[*validate.MinLengthError](err); ok {
		if minLengthErr.Len == 0 {
			return "Field must not be blank."
		}
		return fmt.Sprintf("Must contain at least %d characters.", minLengthErr.MinLength)
	}
	if maxLengthErr, ok := errors.AsType[*validate.MaxLengthError](err); ok {
		return fmt.Sprintf("Must contain no more than %d characters.", maxLengthErr.MaxLength)
	}
	if _, ok := errors.AsType[*validate.NoRegexMatchError](err); ok {
		return "Value has an invalid format."
	}
	if _, ok := errors.AsType[*validate.DuplicateItemsError](err); ok {
		return "Items must be unique."
	}
	return "Value is invalid."
}
