package nodes

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"christiangeorgelucas/uri-template-tools/internal/uritemplate"
)

// parseVariablesJSON decodes a JSON object text into uritemplate.Values,
// per the package's VARIABLE VALUE SHAPE convention (see messages.proto):
// each value must be a JSON string, a JSON array of strings, or a JSON
// object of strings. Associative-array (object) key order is preserved
// from the input text — via json.Decoder's token stream rather than
// map[string]interface{}, which Go does not order — since RFC 6570
// expansion of an associative-array value is order-sensitive. A blank
// input is treated as "no variables", equivalent to "{}". A JSON null
// value for a variable is silently skipped (RFC 6570 "undefined"), never
// an error.
func parseVariablesJSON(raw string) (uritemplate.Values, error) {
	if strings.TrimSpace(raw) == "" {
		return uritemplate.Values{}, nil
	}

	dec := json.NewDecoder(strings.NewReader(raw))
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("not valid JSON: %w", err)
	}
	delim, ok := tok.(json.Delim)
	if !ok || delim != '{' {
		return nil, fmt.Errorf("must be a JSON object at the top level")
	}

	values := uritemplate.Values{}
	for dec.More() {
		keyTok, err := dec.Token()
		if err != nil {
			return nil, fmt.Errorf("malformed JSON: %w", err)
		}
		name, ok := keyTok.(string)
		if !ok {
			return nil, fmt.Errorf("malformed JSON: expected a string key")
		}

		val, err := decodeVariableValue(dec)
		if err != nil {
			return nil, fmt.Errorf("variable %q: %w", name, err)
		}
		if val != nil {
			values.Set(name, *val)
		}
	}
	if _, err := dec.Token(); err != nil { // consume closing '}'
		return nil, fmt.Errorf("malformed JSON: %w", err)
	}
	return values, nil
}

// decodeVariableValue reads exactly one JSON value from dec and converts it
// to a uritemplate.Value, or returns (nil, nil) for a JSON null.
func decodeVariableValue(dec *json.Decoder) (*uritemplate.Value, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, fmt.Errorf("malformed JSON: %w", err)
	}

	switch t := tok.(type) {
	case nil:
		return nil, nil
	case string:
		v := uritemplate.String(t)
		return &v, nil
	case json.Delim:
		switch t {
		case '[':
			var items []string
			for dec.More() {
				elTok, err := dec.Token()
				if err != nil {
					return nil, fmt.Errorf("malformed JSON: %w", err)
				}
				s, ok := elTok.(string)
				if !ok {
					return nil, fmt.Errorf("array values must all be strings")
				}
				items = append(items, s)
			}
			if _, err := dec.Token(); err != nil { // closing ']'
				return nil, fmt.Errorf("malformed JSON: %w", err)
			}
			v := uritemplate.List(items...)
			return &v, nil
		case '{':
			var kv []string
			for dec.More() {
				kTok, err := dec.Token()
				if err != nil {
					return nil, fmt.Errorf("malformed JSON: %w", err)
				}
				k, ok := kTok.(string)
				if !ok {
					return nil, fmt.Errorf("object keys must be strings")
				}
				vTok, err := dec.Token()
				if err != nil {
					return nil, fmt.Errorf("malformed JSON: %w", err)
				}
				vs, ok := vTok.(string)
				if !ok {
					return nil, fmt.Errorf("associative-array values must all be strings")
				}
				kv = append(kv, k, vs)
			}
			if _, err := dec.Token(); err != nil { // closing '}'
				return nil, fmt.Errorf("malformed JSON: %w", err)
			}
			if len(kv) == 0 {
				v := uritemplate.List()
				return &v, nil
			}
			v := uritemplate.KV(kv...)
			return &v, nil
		default:
			return nil, fmt.Errorf("unexpected JSON token")
		}
	default:
		// number or bool
		return nil, fmt.Errorf("value must be a string, an array of strings, or an object of strings")
	}
}

// valueToJSON renders one extracted uritemplate.Value (String or List — the
// only two shapes Match ever produces) into a plain Go value marshalable by
// encoding/json.
func valueToJSON(v uritemplate.Value) interface{} {
	if v.T == uritemplate.ValueTypeList {
		if v.V == nil {
			return []string{}
		}
		return v.V
	}
	if len(v.V) > 0 {
		return v.V[0]
	}
	return ""
}

// valuesToJSON renders extracted match Values as a JSON object text.
// encoding/json sorts map keys when marshaling a map, so output is
// deterministic across runs.
func valuesToJSON(values uritemplate.Values) (string, error) {
	out := make(map[string]interface{}, len(values))
	for name, v := range values {
		out[name] = valueToJSON(v)
	}
	b, err := json.Marshal(out)
	if err != nil {
		return "", err
	}
	if bytes.Equal(b, []byte("null")) {
		return "{}", nil
	}
	return string(b), nil
}
