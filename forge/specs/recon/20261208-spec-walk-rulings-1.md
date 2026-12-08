# Spec walk phase 5: rulings 1 -- inventory t-9211 (frame, C0-C3), at d860a4a (t-9662)

rows: 74 (inventory table rows; count line equals the "- " lines of its TABLE section)
present: 53 (quote found in forge/specs spec files or factory/RULES.md, whitespace and backticks folded, case-insensitive)
gone: 17 (quoted text no longer occurs)
no quote: 4 (row 34, 59, 70, 74 carry no checkable quote)
control: known-present sentence found = True; made-up sentence found = False (expected True, False)
verdicts: changed 22, default-with-door 17, kept-hard 29, not-applicable 6; open 0
Script: /tmp/claude-0/s/162320899550/scratchpad/t-9662-1/chk.py (presence), gen.py (this file). "present" says only that the quoted words still occur; a ruling is read from the card text, not from presence.

| # | inventory row | quote | verdict | target / door / reason (New words quoted, 15 words at most) |
|---|---|---|---|---|
| 1 | Frame 1 layout | gone | changed | frame 1 layout; "documents and evidence a person reads go to the places of keys `docs_place` and `evidence_place`" |
| 2 | Frame 2a record path | present | changed | frame 2a; record path kept (I); evidence/docs folders now the defaults of keys `docs_place`, `evidence_place` (C3-6) |
| 3 | Frame 8 / C3-6 `work_root` | present | default-with-door | C3-6 `work_root` row: asked_when "a project folder found -> one question", person's word replaces; frame 8 line unchanged |
| 4 | Frame 2a header `mode` | present | kept-hard | class I: `mode` enum set by the launcher is the factory's own record language |
| 5 | Frame 2a check `mode` and `level` | present | changed | C3-1 K8 "a level word outside `levels` accepted"; field `level` takes the project's word, mapped to a rung (P16, P19) |
| 6 | Frame 2a row ids | present | kept-hard | class I: factory-own row ids; supplied cases keep their original id (C3-2) |
| 7 | Frame 2a / F10 format | present | default-with-door | F10/F31 + axis 8: "offer installation once and keep an agent-led path" |
| 8 | Frame 2a stages and states | gone | kept-hard | class K loop threshold; frame 2a refused row now "(2, a loop threshold) ... a person's word relaunches past the threshold" |
| 9 | Frame 2a closed row enums | present | kept-hard | class I: closed row enums of the record |
| 10 | Frame 2b route | gone | kept-hard | table row 1 (route and stage order one for all, P31); frame 2b "The route and stage order stay one for every project" |
| 11 | Frame 2c ORDER | present | kept-hard | table row 3 (critic before person; positions 4, 5) |
| 12 | Frame 2c reasons | present | default-with-door | door: `other` row of reasons, never refused (frame 2c, unchanged) |
| 13 | Frame 2c debts | present | kept-hard | table row 3 (gates); door: each debt has its `passes` row |
| 14 | Frame 2d documents | gone | changed | frame 2d; "Documents shown at stops (which document ... is fixed by the stage rows; the form is not)"; `retro` gone (W-239) |
| 15 | Frame 2d templates | gone | changed | frame 2d `default_form`; "Every form is a default, never a requirement on the project" |
| 16 | Frame 2d budgets | gone | changed | frame 2d; "no document or form has a line, row or byte limit (W-353)" |
| 17 | Frame 2d forms | present | kept-hard | table row 2 (stops) + class I (form ids); `bug_or_not` body is written by the performer, default form `q-bug-or-not.md` |
| 18 | Frame 2e outward | present | kept-hard | table row 4 (safety); door: unknown root asked once, found test roots proposed in the test plan (ruling Г) |
| 19 | Frame 2e `mode` comparison or night | present | kept-hard | class Zh (comparison/night); table row 10; unchanged |
| 20 | Frame 2e hook points | present | kept-hard | table row 4 (safety): `outward_write` and `secrets` floor X5 |
| 21 | Frame 2f journal | present | kept-hard | class I: run journal path |
| 22 | Frame 2g knowledge | gone | changed | frame 2g; "KEYS: a fact some factory tool or hook reads ... ENTRIES: anything else ... open, never refused" |
| 23 | Frame 3 X3 | present | kept-hard | gate X3 (table row 3); door: `unknowns` row when no VCS |
| 24 | Frame 3 X5 | present | kept-hard | table row 4 (nothing outward without a permission row) |
| 25 | Frame 3 G4.2 | present | kept-hard | gate G4.2 (table row 3); door: a reason row or `passes`; run provenance now by C4-4 (`command_from`) |
| 26 | Frame 3 G4.4 | present | default-with-door | `linter` key row: absent means G4.4 `n/a` |
| 27 | Frame 3 G5.1 | present | default-with-door | door: `other` cause (C3-3 `red-causes.yaml`) |
| 28 | Frame 3 G5.3 | gone | changed | frame 3 G5.3; "its written-out form is the project's or the C2-5 default, judged by the person at G5.P" |
| 29 | Frame 3 G6.1 / G6.P | present | changed | G6.1 now "D1 for `test_report`; `after_critic`"; G6.P kept-hard (table row 2, never waived) |
| 30 | Frame 3 G3.C | present | kept-hard | table row 3: gate G3.C is critic judgment, unchanged |
| 31 | Frame 3 D3 | present | kept-hard | gate D3 (P9: no internal names to the person; table row "content that must be in a result") |
| 32 | Frame 1 P24 | present | not-applicable | P24 hands over the project's own regression with its commands; no project-varying form fixed |
| 33 | Frame 1 axis 6 | gone | changed | frame 1 axis 6; "key `accept_target` ... and key `docs_place` ... -> the default `md` row"; unknown target keeps the `md` preview |
| 34 | C0-1..C0-5, C1-1..C1-7, C2-6..C2-8 | noquote | not-applicable | forge-side and measuring cards (C0, C1, C2-6..C2-8): no customer project sees them |
| 35 | C1-5 secret table | present | kept-hard | table row 4 (secrets); door: rows of `secret-patterns.yaml` |
| 36 | C2-1 page form | present | kept-hard | class I: craft page file form is package-internal ("n/a -- package-internal (ruling И)"); pages state forms as defaults |
| 37 | C2-1 `manifesto_goal` | present | kept-hard | class I: `manifesto_goal` is package-internal |
| 38 | C2-2 requirements/questions/report pages | present | default-with-door | C2 page edges: "example row or performer judgment" |
| 39 | C2-3 levels | present | changed | C2-3 K5; `levels.md` "cites the default rungs ... the performer maps the project's level words onto them" |
| 40 | C2-4 stand page | present | not-applicable | stage and stand page scope line; names no project-varying form |
| 41 | C2-4 runner | present | default-with-door | C2-4 edges: "a runner named -> example only" |
| 42 | C2-5 red analysis / bug | present | changed | C2-5 `bug`; "written in the project's bug form and place when it keeps one"; cause list stays, `other` with own words |
| 43 | C3-1 `levels` | gone | changed | C3-1 `levels`; "the one default level list ... field `level` takes the project's own level word, never refused" |
| 44 | C3-1 `add` | present | kept-hard | table row 5 (record owns its form; AR-4 path rule); door: roots from `repositories` |
| 45 | C3-1 `check` | present | kept-hard | table row 5 and safety: paths relative, under the story folder or a root |
| 46 | C3-1 batch size | gone | kept-hard | class K/Л limit on the factory's own write: now data `record_batch_max` (500), door "split the batch"; never on content |
| 47 | C3-1 mode | present | kept-hard | class Zh: no `passes` in comparison and night |
| 48 | C3-2 routes | present | kept-hard | table row 1: `routes.yaml` one route, P31; unknown request gets the craft, inputs and tools (A request outside a configured route) |
| 49 | C3-2 stage table | present | kept-hard | table row 2 (stops); door: `stops_waived` per stop by the person's word, G6.P never |
| 50 | C3-2 stages | present | default-with-door | key `parallel_max` in C3-6 (ruling К, class K policy); the project's stand practice replaces it |
| 51 | C3-2 `context.py` | present | changed | C3-2 `context.py`; "never cut; exit 0, journal line `over window`; no `no_move` from size alone" |
| 52 | C3-2 supplied inputs | present | not-applicable | supplied cases already keep the project's own id and source; nothing factory-fixed |
| 53 | C3-3 predicates | present | kept-hard | class I: closed predicate list, unknown predicate is a CI red at factory build, not in a project |
| 54 | C3-3 red causes | present | default-with-door | `other` cause, never refused, provisional through X6 (class Д); reruns before `flaky` a default (К) |
| 55 | C3-3 reasons | present | default-with-door | door: `other` reason; plus `executed by agent, no evidence` (class Д) |
| 56 | C3-3 exit output | present | kept-hard | class I: exit output form is the factory's own record language |
| 57 | C3-4 `world.py` | present | kept-hard | class З helper of gate X3; door: `unknown: no VCS` |
| 58 | C3-4 grouping | present | not-applicable | C3-4 project differs: "the 50-file grouping -> n/a -- package-internal output shape" |
| 59 | C3-5 templates | noquote | changed | C3-5; "one DEFAULT FORM per document ... never filled by code, never a requirement on the project" |
| 60 | C3-5 manual_pass_report | present | default-with-door | C3-5 "The items are content, not a layout: the form taken orders, names and merges them" |
| 61 | C3-5 trace outcomes | present | default-with-door | record enum is class I; document may use the project's outcome words, "facts keep the factory's" (C3-5) |
| 62 | C3-5 bug form | present | default-with-door | C3-5 bug form: the project's template, else the default; record `bugs` fields stay |
| 63 | C3-5 budgets | gone | changed | C3-5; "any length -> never cut, never a debt"; no D1 budget debt |
| 64 | C3-5 language | gone | changed | C3-5 `doc_language`: "default English ... written in it, default headings translated by the performer"; language by word only (table row 12). Residual: part 3 small-choices line still says "language fallback to the English template" |
| 65 | C3-5 export | gone | changed | C3-5/C3-7; "The performer writes each result itself in the form taken (no export tool)" |
| 66 | C3-6 keys | present | changed | C3-6; `surface_kind` -> entry (frame axis 2); `work_root` asked_when "a project folder found -> one question"; `linter`, `who_answers`, `doc_language`, `marathon_minutes` stay keys (code reads them) |
| 67 | C3-6 `repositories` | present | changed | C3-6 `repositories`; tests roots "found and proposed in the test plan, written by the approval move" |
| 68 | C3-6 `accept_target` | present | default-with-door | key `accept_target`; "the person's word, or the project's own way found by the performer" |
| 69 | C3-6 closed list | gone | changed | C3-6 K3; "an unknown key -> stored as an entry, printed, never refused" |
| 70 | C3-6 absent keys | noquote | changed | C3-6; "closed key list: gone; anything the project knows is an entry" (tracker, case manager, naming now entries) |
| 71 | C3-7 `md` target | present | default-with-door | C3-7; "an unbundled target can be reached by the project's authorized tool ... with a local `md` preview" |
| 72 | C3-8 kinds | gone | default-with-door | C3-8 `other` row: own words, never refused, provisional through X6 (class Д) |
| 73 | C3-2 / small choices | gone | default-with-door | C3-6 key `test_timeout_s` 1800, "the project's run timeouts or the person's word replace it" (К); the 20-line summary kept as internal |
| 74 | C4-1..C4-8 | noquote | not-applicable | row names no quote; C4-1..C4-8 bodies are outside this inventory's files and were ruled in their own apply |

## Open list

none. Every row has a verdict from applied text. Notes that are not open rows:
- row 64: part 3 section 4 "Small choices closed" line still names "language fallback to the English template (C3-5)", which C3-5 no longer carries; a stale clause, for the fix round of t-9659/t-9660 to see.
- rows 25, 32: ruled from unchanged text; no draft addressed them by name (kept-hard gate; not-applicable). If the Lead reads P24 as content the kept-hard table should list, it is open.
