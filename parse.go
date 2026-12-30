package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
)

// parse decodes a JSON document preserving number precision (json.Number)
// and object key order is intentionally not preserved: documents are held
// as map[string]any and the encoder decides the output order.
func parse(data []byte) (any, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("empty input")
	}
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	var doc any
	if err := dec.Decode(&doc); err != nil {
		return nil, describeError(trimmed, err)
	}
	// Reject trailing garbage after the first value.
	if dec.More() {
		return nil, fmt.Errorf("unexpected data after end of JSON value")
	}
	return doc, nil
}

// describeError turns a decoder error into a line/column message.
func describeError(data []byte, err error) error {
	if synErr, ok := err.(*json.SyntaxError); ok {
		line, col := lineColumn(data, synErr.Offset)
		return fmt.Errorf("invalid JSON at line %d, column %d: %s", line, col, synErr.Error())
	}
	if err.Error() == "unexpected EOF" {
		line, col := lineColumn(data, int64(len(data)))
		return fmt.Errorf("invalid JSON at line %d, column %d: unexpected end of input", line, col)
	}
	return fmt.Errorf("invalid JSON: %w", err)
}

// lineColumn converts a 1-based byte offset into line and column numbers.
func lineColumn(data []byte, offset int64) (line, col int) {
	line, col = 1, 1
	limit := int(offset) - 1
	if limit > len(data) {
		limit = len(data)
	}
	for i := 0; i < limit; i++ {
		if data[i] == '\n' {
			line++
			col = 1
		} else {
			col++
		}
	}
	return line, col
}

// typeName returns the JSON type name of a decoded value.
func typeName(v any) string {
	switch v.(type) {
	case nil:
		return "null"
	case bool:
		return "boolean"
	case json.Number:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return fmt.Sprintf("%T", v)
	}
}

// isScalar reports whether v is a leaf value (not array/object).
func isScalar(v any) bool {
	switch v.(type) {
	case []any, map[string]any:
		return false
	default:
		return true
	}
}

// describe renders a short human description of a value for error messages.
func describe(v any) string {
	switch t := v.(type) {
	case string:
		if len(t) > 24 {
			t = t[:24] + "..."
		}
		return fmt.Sprintf("string %q", t)
	case []any:
		return fmt.Sprintf("array of %d items", len(t))
	case map[string]any:
		keys := sortedKeys(t)
		if len(keys) > 4 {
			keys = append(keys[:4], "...")
		}
		return "object with keys " + strings.Join(keys, ", ")
	default:
		return typeName(v)
	}
}
