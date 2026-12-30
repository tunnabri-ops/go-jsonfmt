package main

import (
	"fmt"
	"strconv"
	"strings"
)

// query extracts a value using a dotted path with optional [index] parts,
// for example "user.tags[0]", "items[2].price" or "[0].id" for a root array.
// A leading "$." is accepted and ignored.
func query(doc any, path string) (any, error) {
	steps, err := parsePath(path)
	if err != nil {
		return nil, err
	}
	current := doc
	trail := "$"
	for _, step := range steps {
		switch s := step.(type) {
		case string:
			obj, ok := current.(map[string]any)
			if !ok {
				return nil, fmt.Errorf("query %q: %s is %s, not an object", path, trail, describe(current))
			}
			value, ok := obj[s]
			if !ok {
				return nil, fmt.Errorf("query %q: key %q not found at %s (%s)", path, s, trail, describe(current))
			}
			current = value
			trail += "." + s
		case int:
			arr, ok := current.([]any)
			if !ok {
				return nil, fmt.Errorf("query %q: %s is %s, not an array", path, trail, describe(current))
			}
			idx := s
			if idx < 0 {
				idx += len(arr) // negative indexes count from the end
			}
			if idx < 0 || idx >= len(arr) {
				return nil, fmt.Errorf("query %q: index %d out of range at %s (array of %d items)", path, s, trail, len(arr))
			}
			current = arr[idx]
			trail += fmt.Sprintf("[%d]", s)
		}
	}
	return current, nil
}

// parsePath splits "a.b[0].c" into ["a", "b", 0, "c"].
func parsePath(path string) ([]any, error) {
	p := strings.TrimSpace(path)
	p = strings.TrimPrefix(p, "$")
	p = strings.TrimPrefix(p, ".")
	if p == "" {
		return nil, fmt.Errorf("query path is empty")
	}
	var steps []any
	i := 0
	for i < len(p) {
		switch p[i] {
		case '.':
			i++
			if i >= len(p) {
				return nil, fmt.Errorf("query %q: trailing dot", path)
			}
		case '[':
			end := strings.IndexByte(p[i:], ']')
			if end < 0 {
				return nil, fmt.Errorf("query %q: missing closing ]", path)
			}
			inner := strings.TrimSpace(p[i+1 : i+end])
			if inner == "" {
				return nil, fmt.Errorf("query %q: empty [] index", path)
			}
			// Quoted keys: ["some key"]
			if len(inner) >= 2 && (inner[0] == '"' || inner[0] == '\'') && inner[len(inner)-1] == inner[0] {
				steps = append(steps, inner[1:len(inner)-1])
			} else {
				n, err := strconv.Atoi(inner)
				if err != nil {
					return nil, fmt.Errorf("query %q: %q is not a valid index", path, inner)
				}
				steps = append(steps, n)
			}
			i += end + 1
		default:
			start := i
			for i < len(p) && p[i] != '.' && p[i] != '[' {
				i++
			}
			key := strings.TrimSpace(p[start:i])
			if key == "" {
				return nil, fmt.Errorf("query %q: empty key", path)
			}
			steps = append(steps, key)
		}
	}
	return steps, nil
}

// keyPaths lists the dotted path of every object key in the document,
// in sorted order, one path per line when rendered.
func keyPaths(doc any) []string {
	var paths []string
	var walk func(v any, prefix string)
	walk = func(v any, prefix string) {
		switch t := v.(type) {
		case map[string]any:
			for _, k := range sortedKeys(t) {
				p := k
				if prefix != "" {
					p = prefix + "." + k
				}
				paths = append(paths, p)
				walk(t[k], p)
			}
		case []any:
			for i, item := range t {
				walk(item, fmt.Sprintf("%s[%d]", prefix, i))
			}
		}
	}
	walk(doc, "")
	if len(paths) == 0 {
		return []string{"(no object keys)"}
	}
	return paths
}

// flatten converts nested objects and arrays into a single-level object
// whose keys are dotted paths, e.g. {"a": {"b": [1]}} -> {"a.b[0]": 1}.
func flatten(doc any) map[string]any {
	out := map[string]any{}
	var walk func(v any, prefix string)
	walk = func(v any, prefix string) {
		switch t := v.(type) {
		case map[string]any:
			if len(t) == 0 {
				out[prefix] = t
				return
			}
			for _, k := range sortedKeys(t) {
				p := k
				if prefix != "" {
					p = prefix + "." + k
				}
				walk(t[k], p)
			}
		case []any:
			if len(t) == 0 {
				out[prefix] = t
				return
			}
			for i, item := range t {
				walk(item, fmt.Sprintf("%s[%d]", prefix, i))
			}
		default:
			out[prefix] = v
		}
	}
	if isScalar(doc) {
		out["$"] = doc
		return out
	}
	walk(doc, "")
	return out
}
