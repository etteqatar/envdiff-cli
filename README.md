# envdiff-cli

`envdiff` compares two captured environment files and prints the keys that were
added, removed, or changed. It exits non-zero when the files disagree, so it
plugs into a deploy gate without extra glue.

## Quick start

```sh
go build -o envdiff .
./envdiff --left prod.env --right staging.env
```

```
CHANGE   KEY            LEFT    RIGHT
changed  DB_POOL        10      20
added    FEATURE_FLAGS  -       beta
removed  LEGACY_TOKEN   abc123  -
```

Exit code `0` means the files match, `1` means they differ, and `2` signals a
usage or parse error.

## Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--left` | none | Baseline file (required) |
| `--right` | none | Candidate file (required) |
| `--format` | `table` | `table` or `json` |
| `--mask` | `false` | Replace every value with `***` |

## File format

One `KEY=VALUE` per line. Blank lines and `#` comments are skipped, a leading
`export ` is accepted, and matching single or double quotes are stripped from
the value. A key that appears twice keeps its last assignment, mirroring the
shell.

```sh
# prod.env
DB_POOL=10
export REGION="eu-west-1"
```

## Deploy gate

```sh
envdiff --left baseline.env --right candidate.env > /dev/null || {
  echo "environment drift detected" >&2
  exit 1
}
```

## JSON output

`--format json` writes one object with `left`, `right`, `clean`, and a
`changes` array. Each change carries `kind`, `key`, and the sides that exist,
so `added` entries have no `left` field.

## Tests

```sh
go test ./...
```
