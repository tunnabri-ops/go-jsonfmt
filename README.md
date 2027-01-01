# go-jsonfmt

A small, dependency-free JSON command-line tool written in Go: format,
minify, validate, query, flatten and inspect JSON from files or stdin.
Number precision is preserved exactly (`12345678901234567890` and `1.10`
come back byte-for-byte), and validation errors report line and column.

## Install

```sh
go install github.com/tunnabri-ops/go-jsonfmt@latest
```

Or build from source:

```sh
git clone https://github.com/tunnabri-ops/go-jsonfmt
cd go-jsonfmt
go build -o jsonfmt .
```

## Usage

```sh
jsonfmt data.json                      # pretty-print (2-space indent)
jsonfmt --indent 4 --sort-keys data.json
jsonfmt --tabs data.json               # indent with tabs
jsonfmt --compact data.json            # minify
cat data.json | jsonfmt                # read from stdin
jsonfmt --validate config/*.json       # exit 1 if any file is invalid
jsonfmt --query user.name --raw data.json  # unquoted string, for scripts
jsonfmt --in-place data.json           # reformat a file in place
jsonfmt -o out.json data.json          # write to a file
```

### Query

Extract a value with a dotted path; negative indexes count from the end.

```sh
$ echo '{"user":{"name":"Rahman","tags":["go","json"]}}' | jsonfmt --query user.tags[-1]
"json"
```

### Inspect

```sh
$ jsonfmt --stats data.json
size:              128 bytes
root type:         object
max depth:         4
objects:           3
...

$ jsonfmt --keys data.json     # every object key path
user
user.name
user.tags

$ jsonfmt --flatten data.json  # nested -> dotted paths
{
  "user.name": "Rahman",
  "user.tags[0]": "go"
}
```

## Flags

| Flag | Meaning |
|---|---|
| `--indent N` | spaces per level, 0-8 (default 2) |
| `--tabs` | indent with tabs instead of spaces |
| `--compact` | minify instead of pretty-printing |
| `--sort-keys` | sort object keys alphabetically |
| `--validate` | only check validity |
| `--stats` | structural statistics (depth, counts, key frequency) |
| `--keys` | list every object key path |
| `--flatten` | flatten to dotted paths |
| `--query PATH` | extract a value, e.g. `items[2].price` |
| `--length` | print length (items, keys or string runes) |
| `--type` | print the JSON type (of the `--query` result or document) |
| `--ascii` | escape non-ASCII characters as `\uXXXX` |
| `--raw` | with `--query`, print strings without quotes |
| `-o FILE` | write output to a file |
| `--in-place` | rewrite input files with formatted output |
| `--quiet` | no per-file headers with several files |
| `--version` | print version |

Exit codes: `0` success, `1` invalid JSON or query miss, `2` usage/IO error,
so `--validate` drops straight into CI scripts.

## Development

```sh
go vet ./...
go test ./...
```

## License

MIT
