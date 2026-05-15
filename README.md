# ftcli

Command-line client for Folketingets Open Data API (https://oda.ft.dk/api/).

The ODA API is an OData v3 endpoint that exposes the data behind every Danish
parliamentary process: bills, resolutions, voting rounds with individual MP
votes, meetings, documents, and the actors (MPs, ministers, parties,
committees) behind them. No authentication is required.

## Install

Via Homebrew (recommended):

```sh
brew install kaspermunck/tap/ftcli
```

From source:

```sh
go install github.com/kaspermunck/ftcli@latest
```

## Claude Code skill

A [Claude Code](https://claude.com/claude-code) skill ships inside the Homebrew formula. After `brew install`, enable it once with the symlink Homebrew prints in its caveats:

```sh
mkdir -p ~/.claude/skills && ln -sfn "$(brew --prefix ftcli)/share/ftcli/skill" ~/.claude/skills/ft
```

Re-run `brew upgrade ftcli` to update both the binary and the skill atomically.

## Commands

### Cases (Sag)

```bash
ftcli case search "klima"                    # title substring
ftcli case search --year 2024 --limit 50
ftcli case search --category "Lovforslag" --status "Vedtaget"
ftcli case get 104247                        # full detail with steps, actors, documents
```

### Actors (Aktør)

Actors include MPs (type Person), ministers (Ministertitel), parties
(Folketingsgruppe), committees (Udvalg), ministries (Ministerium), and more.

```bash
ftcli actor search "frederiksen"
ftcli actor search "frederiksen" --type Person
ftcli actor get 5
```

### Votes (Afstemning + Stemme)

`vote get <id>` prints the full roll call — how every MP voted, plus a tally.

```bash
ftcli vote list --since 2024-01-01 --limit 50
ftcli vote list --case 12345
ftcli vote list --passed yes
ftcli vote get 10567
```

### Meetings (Møde)

```bash
ftcli meeting list --since 2024-09-01
ftcli meeting list --type Folketingsmøde --since 2025-01-01 --limit 100
ftcli meeting get 15760
```

### Documents (Dokument + Fil)

```bash
ftcli doc list --since 2024-09-01 --title "klima"
ftcli doc list --case 104247
ftcli doc get 1203900
ftcli doc get 1203900 --download --out /tmp/ftdocs
```

### Generic OData passthrough

For any entity set not wrapped above (or any combination of filters not
expressible via flags), use the passthrough. Output is the raw JSON the API
returns.

```bash
ftcli odata Sag --filter "year(opdateringsdato) eq 2024" --top 5
ftcli odata Aktør --filter "substringof('Mette',navn)" --top 5
ftcli odata Stemme --filter "afstemningid eq 12345" --expand Aktør,Stemmetype
ftcli odata Fil --id 4711
ftcli odata Sag --filter "substringof('klima',titel)" --count
ftcli odata Møde --top 3 --orderby "dato desc" --url
```

## Output formats

Every data-returning subcommand supports:

- (default) human-readable table
- `--json` parsed Go struct as pretty JSON
- `--raw` raw OData response body as pretty JSON

## Gotchas worth knowing

- **Danish characters in entity names** (`Aktør`, `Møde`, `MødeAktør`,
  `Aktørtype`, `Mødetype`) are accepted verbatim on the command line. ftcli
  handles `%`-encoding for you.
- **OData v3 dates** in filters use `datetime'YYYY-MM-DDTHH:MM:SS'` literals.
  ftcli wraps user-supplied `--since`/`--until` automatically.
- **String literals** in `$filter` use single quotes. To put a literal single
  quote inside, double it: `'O''Brien'`. Use the `ft.EscapeFilterString`
  helper when composing filters programmatically.
- **Navigation properties** with Danish characters (`Møde/dato`, `Aktør/navn`)
  work because OData allows them inside `$filter`/`$orderby` paths; only the
  top-level entity name in the URL path needs escaping, and that's automatic.
- **`$top` cap**: ODA caps individual responses to 100 rows. Use `--skip` for
  paging.

## Reference

- API metadata: https://oda.ft.dk/api/$metadata
- Folketinget Åbent Data: https://www.ft.dk/dokumenter/aabne_data

## Acknowledgements

`ftcli` accesses data from [Folketingets Åbent Data](https://www.ft.dk/dokumenter/aabne_data) via the ODA API at `oda.ft.dk`. The data is published by [Folketinget](https://www.ft.dk) (the Danish Parliament).

`ftcli` is an independent open-source tool and is not affiliated with or endorsed by Folketinget.

When publishing work derived from this data, credit the source:

> Kilde: Folketinget / oda.ft.dk

## License

This software is released under the [MIT License](LICENSE). The parliamentary data is published by Folketinget under their open-data terms (see [ft.dk/dokumenter/aabne_data](https://www.ft.dk/dokumenter/aabne_data)).
