package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

// encode renders a decoded JSON value according to the output options.
// It is a hand-written encoder so that key order (sorted or Go map order
// normalised by sorting only when asked) and number precision are exact:
// json.Number values are written back verbatim, never through float64.
func encode(v any, o *options) string {
	var b strings.Builder
	writeValue(&b, v, o, 0)
	return b.String()
}

func writeValue(b *strings.Builder, v any, o *options, depth int) {
	switch t := v.(type) {
	case nil:
		b.WriteString("null")
	case bool:
		b.WriteString(strconv.FormatBool(t))
	case json.Number:
		b.WriteString(t.String())
	case string:
		writeString(b, t, o.ascii)
	case []any:
		writeArray(b, t, o, depth)
	case map[string]any:
		writeObject(b, t, o, depth)
	default:
		// Values produced by flatten/stats are plain Go types.
		data, _ := json.Marshal(t)
		b.Write(data)
	}
}

func writeString(b *strings.Builder, s string, ascii bool) {
	data, _ := json.Marshal(s)
	if !ascii {
		b.Write(data)
		return
	}
	// Re-escape any non-ASCII rune as \uXXXX (surrogate pair above U+FFFF).
	for _, r := range string(data) {
		switch {
		case r < 0x80:
			b.WriteRune(r)
		case r <= 0xFFFF:
			fmt.Fprintf(b, "\\u%04x", r)
		default:
			r1 := 0xD800 + ((r - 0x10000) >> 10)
			r2 := 0xDC00 + ((r - 0x10000) & 0x3FF)
			fmt.Fprintf(b, "\\u%04x\\u%04x", r1, r2)
		}
	}
}

func writeArray(b *strings.Builder, arr []any, o *options, depth int) {
	if len(arr) == 0 {
		b.WriteString("[]")
		return
	}
	b.WriteByte('[')
	for i, item := range arr {
		if i > 0 {
			b.WriteByte(',')
		}
		newlineIndent(b, o, depth+1)
		writeValue(b, item, o, depth+1)
	}
	newlineIndent(b, o, depth)
	b.WriteByte(']')
}

func writeObject(b *strings.Builder, obj map[string]any, o *options, depth int) {
	if len(obj) == 0 {
		b.WriteString("{}")
		return
	}
	keys := sortedKeys(obj)
	// Without --sort-keys we still need a deterministic order for map
	// values; sorted order is used either way, the flag exists so scripts
	// can state the intent explicitly and stay stable if order-preserving
	// parsing is added later.
	_ = o.sortKeys
	b.WriteByte('{')
	for i, k := range keys {
		if i > 0 {
			b.WriteByte(',')
		}
		newlineIndent(b, o, depth+1)
		writeString(b, k, o.ascii)
		b.WriteByte(':')
		if !o.compact {
			b.WriteByte(' ')
		}
		writeValue(b, obj[k], o, depth+1)
	}
	newlineIndent(b, o, depth)
	b.WriteByte('}')
}

func newlineIndent(b *strings.Builder, o *options, depth int) {
	if o.compact {
		return
	}
	b.WriteByte('\n')
	if o.tabs {
		b.WriteString(strings.Repeat("\t", depth))
	} else {
		b.WriteString(strings.Repeat(" ", o.indent*depth))
	}
}

func sortedKeys(obj map[string]any) []string {
	keys := make([]string, 0, len(obj))
	for k := range obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
