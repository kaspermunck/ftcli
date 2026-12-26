---
name: ft
description: >
  Query Folketingets Open Data (oda.ft.dk) for Danish parliamentary data — cases
  (lovforslag, beslutningsforslag), MPs and ministers, parties, committees, voting
  rounds with individual MP roll calls, meetings, and documents. Trigger when the
  user asks about Folketinget, danske lovforslag, hvordan en MP stemte, et
  beslutningsforslag, ministerier/udvalg, danske parlamentariske dokumenter, or
  anything from oda.ft.dk. Examples: "how did Mette Frederiksen vote on the
  climate bill", "find all lovforslag about skat in 2024", "what bills did the
  Klima- og Energiudvalg discuss last month", "show the roll call for vote 10567",
  "who is the chair of the finansudvalg".
tools: [Bash]
---

# ft — Folketinget Open Data Skill

You help users query Folketingets Open Data API (https://oda.ft.dk/api/) using
the `ftcli` binary. The API is fully public — no auth.

## Prerequisites

- `ftcli` binary in PATH (`brew install kaspermunck/tap/ftcli`, or `go install .` in a checkout).
- Network access to `oda.ft.dk`.

## Entity triage — pick the right command

Map the user's question to one of these top-level commands:

| User has / asks about | Command |
|---|---|
| Bill / lovforslag / beslutningsforslag / case | `ftcli case search …` then `ftcli case get <id>` |
| Numeric `Sag.id` already in hand | `ftcli case get <id>` |
| MP / minister / parti / udvalg / ministerium by name | `ftcli actor search "<name>" [--type Person\|Folketingsgruppe\|Udvalg\|…]` |
| `Aktør.id` already in hand | `ftcli actor get <id>` |
| Voting round / afstemning / who voted how | `ftcli vote list …` then `ftcli vote get <id>` |
| Meeting / Folketingsmøde / Udvalgsmøde | `ftcli meeting list …` then `ftcli meeting get <id>` |
| Document / bilag / svar / spørgsmål / betænkning | `ftcli doc list …` then `ftcli doc get <id>` |
| Anything else (full OData passthrough) | `ftcli odata <EntitySet> --filter '…' [--expand …]` |

When the input is ambiguous (e.g. "Novo Nordisk" — actor name? company name? It's
a company, route to virkcli) verify by trying `actor search` first; if there
are no useful hits, redirect the user.

## Commands

### `case` — parliamentary cases (Sag)

```bash
ftcli case search [query] [--year YYYY] [--status TEXT] [--category TEXT] [--type TEXT] [--limit N] [--orderby CLAUSE]
ftcli case get <id>
```

`search` matches the case title via substring. Optional filters:

- `--year` filters by year of last update (`opdateringsdato`).
- `--status` matches substring against `Sagsstatus.status` (e.g. "Vedtaget",
  "Forkastet", "Bortfaldet", "Stadfæstet", "Igangværende").
- `--category` matches `Sagskategori.kategori` (e.g. "Regeringsforslag",
  "Privatforslag").
- `--type` matches `Sagstype.type` (e.g. "Lovforslag", "Beslutningsforslag",
  "Forespørgsel", "Kommissionsforslag").

`get` shows the full case: title, type, category, status, period, decision,
law number, resumé, vote conclusion, all `Sagstrin` (steps: 1./2./3.
behandling, fremsættelse, betænkning, …), all linked actors (`SagAktør` with
rolleid + actor name), and all linked documents (`SagDokument` with id +
title).

### `actor` — MPs, ministers, parties, committees (Aktør)

```bash
ftcli actor search [name] [--type TEXT] [--limit N]
ftcli actor get <id>
```

`Aktørtype` reference table (id → type):

| id | type |
|----|----|
| 1 | Ministeromrade |
| 2 | Ministertitel |
| 3 | Udvalg |
| 4 | Folketingsgruppe |
| 5 | Person |
| 6 | Gruppe |
| 7 | Anden gruppe |
| 8 | Ministerium |
| 9 | Kommission |
| 10 | Organisation |
| 11 | Parlamentarisk forsamling |
| 12 | Privatperson |
| 13 | Tværpolitisk netværk |

To find a current MP, use `--type Person`. To find a parliamentary group
(party), use `--type Folketingsgruppe`. Committees → `--type Udvalg`.

### `vote` — voting rounds (Afstemning) + roll call (Stemme)

```bash
ftcli vote list [--since YYYY-MM-DD] [--until YYYY-MM-DD] [--case SAGID]
                [--sagstrin SAGSTRINID] [--passed yes|no] [--limit N]
ftcli vote get <id>
```

`get` is the killer feature: it prints the conclusion, a tally
(For/Imod/Hverken/Fravær), and the full roll call — every MP's `Aktør.navn`
with their vote. `Stemmetype` is:

| id | type |
|----|----|
| 1 | For |
| 2 | Imod |
| 3 | Fravær |
| 4 | Hverken for eller imod |

`Afstemningstype`:

| id | type |
|----|----|
| 1 | Endelig vedtagelse |
| 2 | Udvalgsindstilling |
| 3 | Forslag til vedtagelse |
| 4 | Ændringsforslag |

For "how did MP X vote on bill Y?":
1. `ftcli case search "Y"` → get the Sag id.
2. `ftcli vote list --case <sagid>` → list the votes (typically you want
   typeid 1, "Endelig vedtagelse").
3. `ftcli vote get <vote-id>` → grep the roll call for the MP's name (or pass
   `--json` and `jq`).

### `meeting` — Folketingsmøder & udvalgsmøder (Møde)

```bash
ftcli meeting list [--since YYYY-MM-DD] [--until YYYY-MM-DD] [--type TEXT] [--title TEXT] [--limit N]
ftcli meeting get <id>
```

`--type Folketingsmøde` for plenary; `--type Udvalgsmøde` for committee
meetings.

### `doc` — documents (Dokument) + files (Fil)

```bash
ftcli doc list [--since …] [--until …] [--title TEXT] [--type TEXT] [--case SAGID] [--limit N]
ftcli doc get <id> [--download --out DIR]
```

`get` shows document metadata plus every attached `Fil` variant (PDF, HTML,
…) with its `filurl`. Add `--download` to fetch them into `--out` (defaults
to `.`).

### `odata` — generic passthrough

```bash
ftcli odata <EntitySet> [--filter '<OData $filter>']
                        [--top N] [--skip N] [--orderby CLAUSE]
                        [--expand NAV1,NAV2] [--select FIELDS]
                        [--id ID]
                        [--count]                  # print only row count
                        [--url]                    # print URL, don't call
                        [--inline-count]           # add $inlinecount=allpages
```

Use this when no wrapper command fits, or to combine $expand chains. Examples:

```bash
# all SagAktør rows for a Sag, with the actor names
ftcli odata SagAktør --filter "sagid eq 104247" --expand Aktør,SagAktørRolle

# Aktør.id 5's documents
ftcli odata DokumentAktør --filter "aktørid eq 5" --expand Dokument --top 50

# count of all current MPs
ftcli odata Aktør --filter "typeid eq 5 and slutdato eq null" --count
```

## OData filter cheatsheet

- String contains: `substringof('foo', titel)`
- Equality: `id eq 12`, `vedtaget eq true`
- Date range: `dato ge datetime'2024-01-01T00:00:00' and dato lt datetime'2025-01-01T00:00:00'`
- Year function: `year(opdateringsdato) eq 2024`
- Navigation property: `Sagsstatus/status eq 'Vedtaget'`
- Any over collection: `SagDokument/any(sd: sd/sagid eq 12345)`
- Boolean and/or: `... and ...`, `... or ...`, parenthesise with `(...)`
- Escape single quote in literal: double it — `'O''Brien'`

## Gotchas

- **Danish characters in entity names** (`Aktør`, `Møde`, `Aktørtype`,
  `MødeAktør`, `Mødetype`) — ftcli handles URL encoding transparently. Type
  them literally. If you ever build a URL by hand, `ø` → `%C3%B8`.
- **$top is capped at 100** by ODA. For more, paginate with `--skip`.
- **`opdateringsdato` is not the case's filing date** — it's the most recent
  modification. To filter by when a bill was introduced, look at the
  `Sagstrin` with `typeid` for "Fremsættelse" instead, or use the
  `lovnummerdato` for enacted laws.
- **Party abbreviations** in vote conclusions: S, V, SF, M, KF, EL, RV, ALT,
  DF, LA, DD, BP, NB, UFG (uden for grupperne). The voting tally string in
  `Konklusion` already breaks down the per-party counts.
- **No fuzzy search** — substringof is a literal substring match. Spell the
  Danish term correctly (e.g. "klima", "skat", "udlænding", "uddannelse").
- **Big entities don't `$expand` cleanly**: `Sag` has lots of `SagAktør` and
  `SagDokument` rows. Expanding all in one go is fine for one case
  (`case get`) but slow for a list. The list commands deliberately skip those
  expansions.

## Common workflows

**1. How did MP X vote on bill Y?**
```bash
ftcli case search "<keywords from Y>" --type Lovforslag    # → Sag.id
ftcli vote list --case <sagid>                              # → vote ids; pick "Endelig vedtagelse"
ftcli vote get <vote-id> --json | jq '.Stemme[] | select(.Aktør.navn | contains("X"))'
```

**2. All bills introduced by a specific minister this year.**
```bash
ftcli actor search "<minister name>" --type Person          # → Aktør.id
ftcli odata SagAktør --filter "aktørid eq <id>" --expand Sag --top 100
```

**3. Read the actual text of a bill.**
```bash
ftcli case get <sagid>                                      # → list of SagDokument ids; pick "Lovforslag som fremsat"
ftcli doc get <dokid>                                       # → Fil URLs
ftcli doc get <dokid> --download --out /tmp/bill            # download PDFs
```

**4. Recent activity of a committee.**
```bash
ftcli meeting list --type Udvalgsmøde --title "<committee name>" --since 2024-09-01
```

**5. Did this bill pass?**
```bash
ftcli case get <sagid>     # look at Status (Vedtaget/Forkastet/Stadfæstet/Bortfaldet)
                            # and the Vote conclusion section
```

## Presenting results

- For a list (search hits, vote rolls, meeting list): render the rows as a
  markdown table in your reply and note the row count.
- For a vote roll call: lead with the conclusion ("Vedtaget med 87 for, 23
  imod"), then a tally by group if the user asked, then optionally the full
  table.
- For a single case: lead with a one-sentence summary, then the key metadata
  (status, type, period, law number if any) and resumé.
- Always cite the source: Folketinget / oda.ft.dk.

## Error recovery

**"ODA API error 400"** — usually a malformed `$filter`. Re-run with `--url`
on the `odata` command to inspect the URL ftcli built, or remove filters one
by one. Common cause: forgetting to quote a string literal or mis-escaping
Danish characters in a hand-crafted filter.

**"ODA API error 404"** — entity name typo or numeric id doesn't exist.
Confirm via the `$metadata` URL or a broader search.

**Empty result set** — try a broader filter, or check spelling (Danish
substring match is exact). For year filters, remember `opdateringsdato`
captures the most recent edit — the case may have been filed earlier.

**`vote get <id>` shows fewer than 179 MPs** — `Stemme` only records votes
from MPs who were present. The "Fravær" (absent) rows are still included,
so the total typically does equal 179 for a final-adoption plenary vote,
but committee votes have many fewer participants by design.
