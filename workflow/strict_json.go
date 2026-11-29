package workflow

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"unicode/utf8"
)

// validateStrictJSON checks one JSON value without changing its raw bytes.
func validateStrictJSON(data []byte) error {
	if !utf8.Valid(data) {
		return errors.New("JSON must contain valid UTF-8")
	}
	if !json.Valid(data) {
		return errors.New("expected exactly one valid JSON value")
	}
	if err := validateUnicodeEscapes(data); err != nil {
		return err
	}

	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	return validateJSONValue(decoder)
}

// isJSONObject checks the existing object-shape contract before strict checks.
func isJSONObject(data []byte) bool {
	return json.Valid(data) && bytes.TrimSpace(data)[0] == '{'
}

// validateUnicodeEscapes assumes syntactically valid JSON. At that point,
// backslashes only occur as string escapes, and every \u has four hex digits.
func validateUnicodeEscapes(data []byte) error {
	for i := 0; i < len(data); i++ {
		if data[i] != '\\' {
			continue
		}
		i++
		if data[i] != 'u' {
			continue
		}
		code, _ := strconv.ParseUint(string(data[i+1:i+5]), 16, 16)
		i += 4

		if code >= 0xD800 && code <= 0xDBFF {
			// A high surrogate must be followed by an escaped low surrogate.
			if i+6 >= len(data) || data[i+1] != '\\' || data[i+2] != 'u' {
				return errors.New("JSON contains an unpaired Unicode surrogate")
			}
			low, _ := strconv.ParseUint(string(data[i+3:i+7]), 16, 16)
			if low < 0xDC00 || low > 0xDFFF {
				return errors.New("JSON contains an unpaired Unicode surrogate")
			}
			i += 6
		} else if code >= 0xDC00 && code <= 0xDFFF {
			return errors.New("JSON contains an unpaired Unicode surrogate")
		}
	}
	return nil
}

// validateJSONValue consumes one value, tracking keys independently per object.
func validateJSONValue(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return err
	}

	switch token {
	case json.Delim('{'):
		seen := make(map[string]bool)
		for decoder.More() {
			keyToken, err := decoder.Token()
			if err != nil {
				return err
			}
			key, ok := keyToken.(string)
			if !ok {
				return errors.New("expected JSON object property name")
			}
			if seen[key] {
				return fmt.Errorf("duplicate JSON property %q", key)
			}
			seen[key] = true
			if err := validateJSONValue(decoder); err != nil {
				return err
			}
		}
		_, err = decoder.Token() // Closing object delimiter.
		return err

	case json.Delim('['):
		for decoder.More() {
			if err := validateJSONValue(decoder); err != nil {
				return err
			}
		}
		_, err = decoder.Token() // Closing array delimiter.
		return err
	}

	return nil
}
