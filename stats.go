package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// stats summarises the shape of a JSON document.
type stats struct {
	bytes      int
	rootType   string
	maxDepth   int
	objects    int
	arrays     int
	keys       int
	arrayItems int
	strings    int
	numbers    int
	booleans   int
	nulls      int
	longestStr int
	largestArr int
	uniqueKeys map[string]int
	numberMin  *float64
	numberMax  *float64
}

func collectStats(doc any, size int) *stats {
	s := &stats{bytes: size, rootType: typeName(doc), uniqueKeys: map[string]int{}}
	s.walk(doc, 1)
	return s
}

func (s *stats) walk(v any, depth int) {
	if depth > s.maxDepth {
		s.maxDepth = depth
	}
	switch t := v.(type) {
	case map[string]any:
		s.objects++
		s.keys += len(t)
		for k, child := range t {
			s.uniqueKeys[k]++
			s.walk(child, depth+1)
		}
	case []any:
		s.arrays++
		s.arrayItems += len(t)
		if len(t) > s.largestArr {
			s.largestArr = len(t)
		}
		for _, child := range t {
			s.walk(child, depth+1)
		}
	case string:
		s.strings++
		if len(t) > s.longestStr {
			s.longestStr = len(t)
		}
	case json.Number:
		s.numbers++
		if f, err := t.Float64(); err == nil {
			if s.numberMin == nil || f < *s.numberMin {
				v := f
				s.numberMin = &v
			}
			if s.numberMax == nil || f > *s.numberMax {
				v := f
				s.numberMax = &v
			}
		}
	case bool:
		s.booleans++
	case nil:
		s.nulls++
	}
}

func renderStats(s *stats) string {
	var b strings.Builder
	row := func(label string, value any) {
		fmt.Fprintf(&b, "%-18s %v\n", label+":", value)
	}
	row("size", fmt.Sprintf("%d bytes", s.bytes))
	row("root type", s.rootType)
	row("max depth", s.maxDepth)
	row("objects", s.objects)
	row("arrays", s.arrays)
	row("object keys", s.keys)
	row("unique keys", len(s.uniqueKeys))
	row("array items", s.arrayItems)
	row("largest array", s.largestArr)
	row("strings", s.strings)
	row("longest string", fmt.Sprintf("%d chars", s.longestStr))
	row("numbers", s.numbers)
	if s.numberMin != nil {
		row("number range", fmt.Sprintf("%g .. %g", *s.numberMin, *s.numberMax))
	}
	row("booleans", s.booleans)
	row("nulls", s.nulls)
	if top := topKeys(s.uniqueKeys, 5); len(top) > 0 {
		b.WriteString("most common keys:\n")
		for _, kv := range top {
			fmt.Fprintf(&b, "  %-16s %d\n", kv.key, kv.count)
		}
	}
	return b.String()
}

type keyCount struct {
	key   string
	count int
}

func topKeys(m map[string]int, n int) []keyCount {
	all := make([]keyCount, 0, len(m))
	for k, c := range m {
		all = append(all, keyCount{k, c})
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].count != all[j].count {
			return all[i].count > all[j].count
		}
		return all[i].key < all[j].key
	})
	// Only show keys that repeat; a list of singletons is noise.
	var repeated []keyCount
	for _, kv := range all {
		if kv.count > 1 {
			repeated = append(repeated, kv)
		}
	}
	if len(repeated) > n {
		repeated = repeated[:n]
	}
	return repeated
}
