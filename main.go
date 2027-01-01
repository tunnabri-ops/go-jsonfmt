// Command jsonfmt formats, validates, queries and inspects JSON from
// files or standard input.
//
// Usage:
//
//	jsonfmt [flags] [file ...]
//
// With no files (or the file "-") it reads from standard input.
// Exit codes: 0 success, 1 invalid JSON or query miss, 2 usage/IO error.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

const version = "1.0.0"

type options struct {
	indent   int
	tabs     bool
	compact  bool
	sortKeys bool
	validate bool
	stats    bool
	keys     bool
	flatten  bool
	query    string
	output   string
	inPlace  bool
	showVer  bool
	quiet    bool
	raw      bool
	ascii    bool
	typeOnly bool
	length   bool
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	var o options
	fs := flag.NewFlagSet("jsonfmt", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.IntVar(&o.indent, "indent", 2, "spaces per indent level (0-8)")
	fs.BoolVar(&o.tabs, "tabs", false, "indent with tabs instead of spaces")
	fs.BoolVar(&o.compact, "compact", false, "minify instead of pretty-printing")
	fs.BoolVar(&o.sortKeys, "sort-keys", false, "sort object keys alphabetically")
	fs.BoolVar(&o.validate, "validate", false, "only check validity, print nothing on success")
	fs.BoolVar(&o.stats, "stats", false, "print structural statistics instead of the document")
	fs.BoolVar(&o.keys, "keys", false, "list every object key path in the document")
	fs.BoolVar(&o.flatten, "flatten", false, "flatten nested objects/arrays into dotted paths")
	fs.StringVar(&o.query, "query", "", "extract a value by path, e.g. user.tags[0]")
	fs.StringVar(&o.output, "o", "", "write output to this file instead of stdout")
	fs.BoolVar(&o.inPlace, "in-place", false, "rewrite each input file with the formatted output")
	fs.BoolVar(&o.length, "length", false, "print length (array items, object keys or string runes; of --query result or document)")
	fs.BoolVar(&o.typeOnly, "type", false, "print the JSON type (of the --query result, or the document)")
	fs.BoolVar(&o.ascii, "ascii", false, "escape non-ASCII characters as \\uXXXX")
	fs.BoolVar(&o.raw, "raw", false, "with --query, print string results without quotes")
	fs.BoolVar(&o.quiet, "quiet", false, "suppress per-file headers when reading several files")
	fs.BoolVar(&o.showVer, "version", false, "print version and exit")
	fs.Usage = func() {
		fmt.Fprintf(stderr, "jsonfmt %s - format, validate, query and inspect JSON\n\n", version)
		fmt.Fprintf(stderr, "Usage: jsonfmt [flags] [file ...]\n\nFlags:\n")
		fs.PrintDefaults()
		fmt.Fprintf(stderr, "\nExamples:\n")
		fmt.Fprintf(stderr, "  jsonfmt data.json\n")
		fmt.Fprintf(stderr, "  cat data.json | jsonfmt --sort-keys --indent 4\n")
		fmt.Fprintf(stderr, "  jsonfmt --query user.name data.json\n")
		fmt.Fprintf(stderr, "  jsonfmt --validate config/*.json\n")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if o.showVer {
		fmt.Fprintf(stdout, "jsonfmt %s\n", version)
		return 0
	}
	if o.indent < 0 || o.indent > 8 {
		fmt.Fprintln(stderr, "jsonfmt: --indent must be between 0 and 8")
		return 2
	}
	modes := 0
	for _, on := range []bool{o.validate, o.stats, o.keys, o.flatten} {
		if on {
			modes++
		}
	}
	if o.query != "" {
		modes++
	}
	if modes > 1 || (o.typeOnly && modes > 1) || ((o.typeOnly || o.length) && (o.validate || o.stats || o.keys || o.flatten)) {
		fmt.Fprintln(stderr, "jsonfmt: choose only one of --validate, --stats, --keys, --flatten, --query")
		return 2
	}
	if o.raw && o.query == "" {
		fmt.Fprintln(stderr, "jsonfmt: --raw only works with --query")
		return 2
	}
	if o.inPlace && (o.output != "" || modes > 0) {
		fmt.Fprintln(stderr, "jsonfmt: --in-place only works for plain formatting")
		return 2
	}

	files := fs.Args()
	if len(files) == 0 {
		files = []string{"-"}
	}
	if o.inPlace {
		for _, f := range files {
			if f == "-" {
				fmt.Fprintln(stderr, "jsonfmt: --in-place needs real files")
				return 2
			}
		}
	}

	var out strings.Builder
	exitCode := 0
	for _, name := range files {
		data, err := readInput(name, stdin)
		if err != nil {
			fmt.Fprintf(stderr, "jsonfmt: %v\n", err)
			exitCode = 2
			continue
		}
		result, code := process(data, &o, stderr, name)
		if code != 0 {
			exitCode = code
			continue
		}
		if o.inPlace {
			if err := os.WriteFile(name, []byte(result), 0o644); err != nil {
				fmt.Fprintf(stderr, "jsonfmt: writing %s: %v\n", name, err)
				exitCode = 2
			}
			continue
		}
		if len(files) > 1 && !o.quiet && !o.validate {
			fmt.Fprintf(&out, "==> %s <==\n", name)
		}
		out.WriteString(result)
	}

	if o.output != "" && !o.inPlace {
		if err := os.WriteFile(o.output, []byte(out.String()), 0o644); err != nil {
			fmt.Fprintf(stderr, "jsonfmt: writing %s: %v\n", o.output, err)
			return 2
		}
		return exitCode
	}
	fmt.Fprint(stdout, out.String())
	return exitCode
}

func readInput(name string, stdin io.Reader) ([]byte, error) {
	if name == "-" {
		return io.ReadAll(stdin)
	}
	data, err := os.ReadFile(name)
	if err != nil {
		return nil, err
	}
	return data, nil
}

// process parses one document and renders the requested view of it.
func process(data []byte, o *options, stderr io.Writer, name string) (string, int) {
	doc, err := parse(data)
	if err != nil {
		fmt.Fprintf(stderr, "jsonfmt: %s: %v\n", name, err)
		return "", 1
	}
	switch {
	case o.validate:
		return "", 0
	case o.stats:
		return renderStats(collectStats(doc, len(data))), 0
	case o.keys:
		return strings.Join(keyPaths(doc), "\n") + "\n", 0
	case o.flatten:
		flat := flatten(doc)
		return encode(flat, o) + "\n", 0
	case o.query != "":
		value, err := query(doc, o.query)
		if err != nil {
			fmt.Fprintf(stderr, "jsonfmt: %s: %v\n", name, err)
			return "", 1
		}
		if o.typeOnly {
			return typeName(value) + "\n", 0
		}
		if o.length {
			return fmt.Sprintf("%d\n", valueLength(value)), 0
		}
		if o.raw {
			if s, ok := value.(string); ok {
				return s + "\n", 0
			}
		}
		return encode(value, o) + "\n", 0
	case o.typeOnly:
		return typeName(doc) + "\n", 0
	case o.length:
		return fmt.Sprintf("%d\n", valueLength(doc)), 0
	default:
		return encode(doc, o) + "\n", 0
	}
}

// valueLength is the item/key/rune count of a value; scalars without a
// natural length (number, boolean, null) report 0.
func valueLength(v any) int {
	switch t := v.(type) {
	case []any:
		return len(t)
	case map[string]any:
		return len(t)
	case string:
		return len([]rune(t))
	default:
		return 0
	}
}
