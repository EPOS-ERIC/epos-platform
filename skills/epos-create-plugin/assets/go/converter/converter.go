package converter

import "errors"

// Convert is an identity example; replace it with the requested conversion.
func Convert(input []byte) ([]byte, error) {
	if len(input) == 0 {
		return nil, errors.New("input is empty")
	}
	return input, nil
}
