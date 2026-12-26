# ftcli

A CLI for querying Folketingets Open Data API (https://oda.ft.dk/api/).

## Stack

- Go, structured as a cobra CLI
- `ft/` package: HTTP client + types + table/csv formatting for the ODA OData v3 endpoint
- `cmd/` package: cobra subcommands, one file per top-level command
- No authentication required — the ODA API is fully public

## CLI commands

```
ftcli case search [query] [--year --status --category --type --limit --orderby]
ftcli case get <id>

ftcli actor search [name] [--type --limit]
ftcli actor get <id>

ftcli vote list [--since --until --case --sagstrin --passed --limit --orderby]
ftcli vote get <id>                    # full roll call with per-MP Stemme rows

ftcli meeting list [--since --until --type --title --limit --orderby]
ftcli meeting get <id>

ftcli doc list [--since --until --title --type --case --limit --orderby]
ftcli doc get <id> [--download --out DIR]   # --download fetches every Fil

ftcli odata <EntitySet> [--filter --top --skip --orderby --expand --select
                        --id --count --url --inline-count]
```

Every data-returning command supports `--raw` (raw OData response body, pretty
JSON) and `--json` (parsed struct, pretty JSON). Default output is a
human-readable table.

## API endpoints

- Base URL: `https://oda.ft.dk/api/`
- Service metadata: `https://oda.ft.dk/api/$metadata`
- OData v3. Query params: `$filter`, `$top`, `$skip`, `$orderby`, `$expand`,
  `$select`, `$inlinecount=allpages`, `$format=json`.
- Entity names with Danish characters (Aktør, Møde, MødeAktør, Aktørtype,
  Mødetype) are URL-encoded transparently by `ft.Client.URL` via
  `url.PathEscape`. Users type "Aktør" literally on the command line.

## Build

```bash
go build -o ftcli .          # binary in the repo
go install .                 # to ~/go/bin
```

Module path: `github.com/kaspermunck/ftcli`. Requires Go 1.25+ (toolchain).

## Skill

A Claude Code skill exposes this CLI to the model, shipped at
`.claude/skills/ft/SKILL.md`. See the README for install instructions.

## Releasing

To publish a version, change the number in `VERSION` and merge it to `main`. The release workflow
tests, tags, publishes the binaries and updates the Homebrew formula. Don't create tags or GitHub
releases by hand. If the run fails, re-run its failed jobs. Never reuse a published number.

## This repository is public

`ftcli` is a standalone tool. Nothing personal or private may enter code, comments, tests, docs,
branch names, commit messages, pull requests or release notes. Use invented or generic examples.
