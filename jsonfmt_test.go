package main

import (
	"strings"
	"testing"
)

func mustParse(t *testing.T, s string) any {
	t.Helper()
	doc, err := parse([]byte(s))
	if err != nil {
		t.Fatalf("parse(%q): %v", s, err)
	}
	return doc
}

func TestPrettyPrint(t *testing.T) {
	doc := mustParse(t, `{"b":1,"a":[true,null,"x"]}`)
	got := encode(doc, &options{indent: 2, sortKeys: true})
	want := "{\n  \"a\": [\n    true,\n    null,\n    \"x\"\n  ],\n  \"b\": 1\n}"
	if got != want {
		t.Errorf("pretty:\ngot  %s\nwant %s", got, want)
	}
}

func TestCompact(t *testing.T) {
	doc := mustParse(t, `{ "a" : [ 1 , 2 ] }`)
	got := encode(doc, &options{compact: true, sortKeys: true})
	if got != `{"a":[1,2]}` {
		t.Errorf("compact: got %s", got)
	}
}

func TestNumberPrecisionPreserved(t *testing.T) {
	doc := mustParse(t, `{"big":12345678901234567890,"price":1.10,"exp":1e6}`)
	got := encode(doc, &options{compact: true, sortKeys: true})
	for _, frag := range []string{"12345678901234567890", "1.10", "1e6"} {
		if !strings.Contains(got, frag) {
			t.Errorf("number %s not preserved in %s", frag, got)
		}
	}
}

func TestEmptyContainers(t *testing.T) {
	doc := mustParse(t, `{"a":{},"b":[]}`)
	got := encode(doc, &options{indent: 2, sortKeys: true})
	want := "{\n  \"a\": {},\n  \"b\": []\n}"
	if got != want {
		t.Errorf("got %s want %s", got, want)
	}
}

func TestInvalidJSONReportsPosition(t *testing.T) {
	_, err := parse([]byte("{\n  \"a\": tru\n}"))
	if err == nil || !strings.Contains(err.Error(), "line 2") {
		t.Errorf("expected line 2 error, got %v", err)
	}
}

func TestTrailingDataRejected(t *testing.T) {
	if _, err := parse([]byte(`{} {}`)); err == nil {
		t.Error("expected trailing-data error")
	}
	if _, err := parse([]byte("   ")); err == nil {
		t.Error("expected empty-input error")
	}
}

func TestQuery(t *testing.T) {
	doc := mustParse(t, `{"user":{"name":"Rahman","tags":["go","json"]},"items":[{"price":10},{"price":20}]}`)
	cases := map[string]string{
		"user.name":      `"Rahman"`,
		"user.tags[1]":   `"json"`,
		"user.tags[-1]":  `"json"`,
		"items[0].price": "10",
		"$.user.name":    `"Rahman"`,
	}
	for path, want := range cases {
		v, err := query(doc, path)
		if err != nil {
			t.Errorf("query(%q): %v", path, err)
			continue
		}
		if got := encode(v, &options{compact: true}); got != want {
			t.Errorf("query(%q) = %s, want %s", path, got, want)
		}
	}
}

func TestQueryErrors(t *testing.T) {
	doc := mustParse(t, `{"a":[1]}`)
	for _, path := range []string{"missing", "a[5]", "a.b", "", "a[", "a[]", "a."} {
		if _, err := query(doc, path); err == nil {
			t.Errorf("query(%q): expected error", path)
		}
	}
}

func TestKeyPathsAndFlatten(t *testing.T) {
	doc := mustParse(t, `{"a":{"b":[1,2]},"c":"x"}`)
	paths := keyPaths(doc)
	want := []string{"a", "a.b", "c"}
	if strings.Join(paths, ",") != strings.Join(want, ",") {
		t.Errorf("keyPaths = %v, want %v", paths, want)
	}
	flat := flatten(doc)
	got := encode(flat, &options{compact: true, sortKeys: true})
	if got != `{"a.b[0]":1,"a.b[1]":2,"c":"x"}` {
		t.Errorf("flatten = %s", got)
	}
}

func TestStats(t *testing.T) {
	doc := mustParse(t, `{"users":[{"id":1,"name":"a"},{"id":2,"name":"bb"}],"active":true,"note":null}`)
	s := collectStats(doc, 42)
	if s.objects != 3 || s.arrays != 1 || s.keys != 7 || s.numbers != 2 ||
		s.strings != 2 || s.booleans != 1 || s.nulls != 1 || s.maxDepth != 4 {
		t.Errorf("unexpected stats: %+v", s)
	}
	if s.uniqueKeys["id"] != 2 {
		t.Errorf("uniqueKeys[id] = %d", s.uniqueKeys["id"])
	}
	out := renderStats(s)
	for _, frag := range []string{"root type:", "object", "most common keys:", "id"} {
		if !strings.Contains(out, frag) {
			t.Errorf("renderStats missing %q:\n%s", frag, out)
		}
	}
}

func TestRunEndToEnd(t *testing.T) {
	var stdout, stderr strings.Builder
	code := run([]string{"--compact"}, strings.NewReader(`{ "a": 1 }`), &stdout, &stderr)
	if code != 0 || stdout.String() != "{\"a\":1}\n" {
		t.Errorf("run compact: code=%d out=%q err=%q", code, stdout.String(), stderr.String())
	}
	stdout.Reset()
	code = run([]string{"--validate"}, strings.NewReader(`{bad`), &stdout, &stderr)
	if code != 1 {
		t.Errorf("run validate invalid: code=%d, want 1", code)
	}
	code = run([]string{"--stats", "--keys"}, strings.NewReader(`{}`), &stdout, &stderr)
	if code != 2 {
		t.Errorf("run conflicting modes: code=%d, want 2", code)
	}
}

func TestTabsIndent(t *testing.T) {
	doc, err := parse([]byte(`{"a":{"b":1}}`))
	if err != nil {
		t.Fatal(err)
	}
	got := encode(doc, &options{indent: 2, tabs: true})
	want := "{\n\t\"a\": {\n\t\t\"b\": 1\n\t}\n}"
	if got != want {
		t.Errorf("tabs indent:\ngot  %q\nwant %q", got, want)
	}
}

func TestRawQueryOutput(t *testing.T) {
	var out, errOut strings.Builder
	code := run([]string{"--query", "user.name", "--raw"}, strings.NewReader(`{"user":{"name":"Rahman"}}`), &out, &errOut)
	if code != 0 || out.String() != "Rahman\n" {
		t.Errorf("raw query: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	// Non-string results keep their JSON form.
	out.Reset()
	code = run([]string{"--query", "n", "--raw"}, strings.NewReader(`{"n":42}`), &out, &errOut)
	if code != 0 || out.String() != "42\n" {
		t.Errorf("raw number: code=%d out=%q", code, out.String())
	}
	// --raw without --query is a usage error.
	if code := run([]string{"--raw"}, strings.NewReader(`{}`), &out, &errOut); code != 2 {
		t.Errorf("raw without query: code=%d, want 2", code)
	}
}

func TestAsciiEscaping(t *testing.T) {
	doc := mustParse(t, "{\"city\":\"ঢাকা\",\"emoji\":\"😀\"}")
	got := encode(doc, &options{compact: true, ascii: true})
	for _, r := range got {
		if r > 0x7E {
			t.Errorf("ascii output has non-ASCII rune %q: %s", r, got)
		}
	}
	if !strings.Contains(got, "\\ud83d\\ude00") {
		t.Errorf("ascii output missing surrogate pair: %s", got)
	}
	// Round trip: escaped form parses back to the same values.
	back := mustParse(t, got)
	if encode(back, &options{compact: true}) != encode(doc, &options{compact: true}) {
		t.Errorf("ascii round trip mismatch: %s", got)
	}
}

func TestTypeMode(t *testing.T) {
	cases := []struct {
		args     []string
		in, want string
	}{
		{[]string{"--type"}, `{"a":1}`, "object\n"},
		{[]string{"--type"}, `[1,2]`, "array\n"},
		{[]string{"--type", "--query", "a"}, `{"a":"x"}`, "string\n"},
		{[]string{"--type", "--query", "a"}, `{"a":null}`, "null\n"},
	}
	for _, c := range cases {
		var out, errOut strings.Builder
		if code := run(c.args, strings.NewReader(c.in), &out, &errOut); code != 0 || out.String() != c.want {
			t.Errorf("run %v on %s: code=%d out=%q, want %q", c.args, c.in, code, out.String(), c.want)
		}
	}
	var out, errOut strings.Builder
	if code := run([]string{"--type", "--stats"}, strings.NewReader(`{}`), &out, &errOut); code != 2 {
		t.Errorf("type+stats: code=%d, want 2", code)
	}
}

func TestLengthMode(t *testing.T) {
	cases := []struct {
		args     []string
		in, want string
	}{
		{[]string{"--length"}, `[1,2,3]`, "3\n"},
		{[]string{"--length"}, `{"a":1,"b":2}`, "2\n"},
		{[]string{"--length", "--query", "city"}, `{"city":"ঢাকা"}`, "4\n"},
		{[]string{"--length"}, `42`, "0\n"},
	}
	for _, c := range cases {
		var out, errOut strings.Builder
		if code := run(c.args, strings.NewReader(c.in), &out, &errOut); code != 0 || out.String() != c.want {
			t.Errorf("run %v on %s: code=%d out=%q, want %q", c.args, c.in, code, out.String(), c.want)
		}
	}
}
