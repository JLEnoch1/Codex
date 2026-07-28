package contracts

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	MaxContractBytes    = 16 << 20
	MaxJSONDepth        = 32
	MaxObjectProperties = 256
	MaxArrayElements    = 20000
	MaxJSONStringBytes  = 1 << 20
	maxSafeJSONInteger  = int64(9007199254740991)
)

var (
	ErrContractTooLarge = errors.New("JSON contract exceeds size limit")
	ErrJSONDepth        = errors.New("JSON nesting exceeds depth limit")
	ErrJSONCollection   = errors.New("JSON collection exceeds item limit")
	ErrJSONString       = errors.New("JSON string exceeds size limit")
	ErrTrailingData     = errors.New("trailing JSON data")
	ErrMalformedJSON    = errors.New("malformed JSON")
)

// ParseStrictJSON parses one bounded UTF-8 JSON value without information-losing recovery.
func ParseStrictJSON(raw []byte) (any, error) {
	if len(raw) > MaxContractBytes {
		return nil, ErrContractTooLarge
	}
	if !utf8.Valid(raw) {
		return nil, ErrInvalidUnicode
	}
	if err := validateUnicodeEscapes(raw); err != nil {
		return nil, err
	}

	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	value, err := parseJSONValue(decoder, 0)
	if err != nil {
		return nil, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err == nil {
			return nil, ErrTrailingData
		}
		return nil, fmt.Errorf("%w: %v", ErrMalformedJSON, err)
	}
	return value, nil
}

func parseJSONValue(decoder *json.Decoder, depth int) (any, error) {
	token, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMalformedJSON, err)
	}
	switch token := token.(type) {
	case json.Delim:
		if depth+1 > MaxJSONDepth {
			return nil, ErrJSONDepth
		}
		switch token {
		case '{':
			object := make(map[string]any)
			count := 0
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return nil, fmt.Errorf("%w: %v", ErrMalformedJSON, err)
				}
				key, ok := keyToken.(string)
				if !ok {
					return nil, ErrMalformedJSON
				}
				if len(key) > MaxJSONStringBytes {
					return nil, ErrJSONString
				}
				if _, exists := object[key]; exists {
					return nil, fmt.Errorf("%w: %q", ErrDuplicateKey, key)
				}
				count++
				if count > MaxObjectProperties {
					return nil, ErrJSONCollection
				}
				value, err := parseJSONValue(decoder, depth+1)
				if err != nil {
					return nil, err
				}
				object[key] = value
			}
			if closing, err := decoder.Token(); err != nil || closing != json.Delim('}') {
				return nil, ErrMalformedJSON
			}
			return object, nil
		case '[':
			array := make([]any, 0)
			for decoder.More() {
				if len(array) >= MaxArrayElements {
					return nil, ErrJSONCollection
				}
				value, err := parseJSONValue(decoder, depth+1)
				if err != nil {
					return nil, err
				}
				array = append(array, value)
			}
			if closing, err := decoder.Token(); err != nil || closing != json.Delim(']') {
				return nil, ErrMalformedJSON
			}
			return array, nil
		default:
			return nil, ErrMalformedJSON
		}
	case string:
		if len(token) > MaxJSONStringBytes {
			return nil, ErrJSONString
		}
		return token, nil
	case json.Number:
		if err := validateJSONNumber(token.String()); err != nil {
			return nil, err
		}
		return token, nil
	case bool, nil:
		return token, nil
	default:
		return nil, ErrMalformedJSON
	}
}

func validateJSONNumber(number string) error {
	value, err := strconv.ParseFloat(number, 64)
	if err != nil || math.IsInf(value, 0) || math.IsNaN(value) {
		return ErrUnsafeNumber
	}
	if !strings.ContainsAny(number, ".eE") {
		integer, ok := new(big.Int).SetString(number, 10)
		if !ok {
			return ErrUnsafeNumber
		}
		limit := big.NewInt(maxSafeJSONInteger)
		if new(big.Int).Abs(integer).Cmp(limit) > 0 {
			return ErrUnsafeNumber
		}
	}
	return nil
}

func validateUnicodeEscapes(raw []byte) error {
	inString := false
	for index := 0; index < len(raw); index++ {
		switch raw[index] {
		case '"':
			inString = !inString
		case '\\':
			if !inString {
				continue
			}
			index++
			if index >= len(raw) {
				return ErrMalformedJSON
			}
			if raw[index] != 'u' {
				continue
			}
			value, ok := decodeHexQuad(raw, index+1)
			if !ok {
				return ErrMalformedJSON
			}
			index += 4
			if value >= 0xd800 && value <= 0xdbff {
				if index+6 >= len(raw) || raw[index+1] != '\\' || raw[index+2] != 'u' {
					return ErrInvalidUnicode
				}
				low, ok := decodeHexQuad(raw, index+3)
				if !ok || low < 0xdc00 || low > 0xdfff {
					return ErrInvalidUnicode
				}
				index += 6
			} else if value >= 0xdc00 && value <= 0xdfff {
				return ErrInvalidUnicode
			}
		}
	}
	return nil
}

func decodeHexQuad(raw []byte, start int) (uint16, bool) {
	if start+4 > len(raw) {
		return 0, false
	}
	var value uint16
	for _, character := range raw[start : start+4] {
		value <<= 4
		switch {
		case character >= '0' && character <= '9':
			value += uint16(character - '0')
		case character >= 'a' && character <= 'f':
			value += uint16(character-'a') + 10
		case character >= 'A' && character <= 'F':
			value += uint16(character-'A') + 10
		default:
			return 0, false
		}
	}
	return value, true
}
