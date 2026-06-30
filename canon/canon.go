package canon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
)

// Options controls output layout. Indent may be empty for compact JSON.
type Options struct {
	Indent string
}

// Canonicalize decodes one JSON value, normalizes numbers, and emits a
// deterministic byte sequence with lexicographically sorted object keys.
func Canonicalize(data []byte, opts Options) ([]byte, error) {
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.UseNumber()

	var value any
	if err := dec.Decode(&value); err != nil {
		return nil, fmt.Errorf("decode json: %w", err)
	}

	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		if err == nil {
			return nil, fmt.Errorf("decode json: multiple top-level values")
		}
		return nil, fmt.Errorf("decode json: %w", err)
	}

	normalized, err := normalize(value)
	if err != nil {
		return nil, err
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if opts.Indent != "" {
		enc.SetIndent("", opts.Indent)
	}
	if err := enc.Encode(normalized); err != nil {
		return nil, fmt.Errorf("encode json: %w", err)
	}
	return bytes.TrimSuffix(buf.Bytes(), []byte{10}), nil
}

func normalize(value any) (any, error) {
	switch v := value.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for key, item := range v {
			next, err := normalize(item)
			if err != nil {
				return nil, err
			}
			out[key] = next
		}
		return out, nil
	case []any:
		out := make([]any, len(v))
		for i, item := range v {
			next, err := normalize(item)
			if err != nil {
				return nil, err
			}
			out[i] = next
		}
		return out, nil
	case json.Number:
		number, err := canonicalNumber(v.String())
		if err != nil {
			return nil, fmt.Errorf("number %q: %w", v.String(), err)
		}
		return json.Number(number), nil
	default:
		return v, nil
	}
}

func canonicalNumber(raw string) (string, error) {
	if raw == "" {
		return "", fmt.Errorf("empty number")
	}
	sign := ""
	s := raw
	if s[0] == '-' {
		sign = "-"
		s = s[1:]
	}
	if s == "" {
		return "", fmt.Errorf("missing digits")
	}

	exponent := 0
	if i := strings.IndexAny(s, "eE"); i >= 0 {
		mantissa, expPart := s[:i], s[i+1:]
		if mantissa == "" || expPart == "" {
			return "", fmt.Errorf("malformed exponent")
		}
		parsed, err := strconv.Atoi(expPart)
		if err != nil {
			return "", fmt.Errorf("exponent: %w", err)
		}
		if parsed > 100000 || parsed < -100000 {
			return "", fmt.Errorf("exponent out of range")
		}
		exponent = parsed
		s = mantissa
	}

	intPart, fracPart := s, ""
	if i := strings.IndexByte(s, '.'); i >= 0 {
		intPart, fracPart = s[:i], s[i+1:]
		if fracPart == "" {
			return "", fmt.Errorf("missing fraction digits")
		}
	}
	if intPart == "" || !allDigits(intPart) {
		return "", fmt.Errorf("invalid integer part")
	}
	if fracPart != "" && !allDigits(fracPart) {
		return "", fmt.Errorf("invalid fraction part")
	}
	if len(intPart) > 1 && intPart[0] == '0' {
		return "", fmt.Errorf("leading zero")
	}

	digits := intPart + fracPart
	point := len(intPart) + exponent
	lead := 0
	for lead < len(digits)-1 && digits[lead] == '0' {
		lead++
	}
	if lead > 0 {
		digits = digits[lead:]
		point -= lead
	}
	if allZero(digits) {
		return "0", nil
	}

	var out string
	if point <= 0 {
		out = "0." + strings.Repeat("0", -point) + digits
	} else if point >= len(digits) {
		out = digits + strings.Repeat("0", point-len(digits))
	} else {
		out = digits[:point] + "." + digits[point:]
	}
	if i := strings.IndexByte(out, '.'); i >= 0 {
		out = strings.TrimRight(out, "0")
		out = strings.TrimRight(out, ".")
	}
	return sign + out, nil
}

func allDigits(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func allZero(s string) bool {
	for _, r := range s {
		if r != '0' {
			return false
		}
	}
	return true
}
