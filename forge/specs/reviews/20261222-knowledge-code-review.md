# Review t-10772IMT: project knowledge code against the idea and factory/RULES.md

Critic, main checkout at fbd147ce. Scope: factory/tools/knowledge (1,461 code lines: knowledge.go 954, keys.go 262, cli.go 205, patterns.go 40; counter in the trail), factory/data/knowledge-keys.yaml, and its callers. Hook keys that node R1 removes are left out. Removal is the owner's call, so each finding offers options.

## Verdicts
- idea (area 1): blocker -- "rights rows always come" never holds: rights are person-source keys, but every instruction says to write a permission as a text row. `stale` reaches no executor. 18 of the 28 keys have neither a value reader in Go nor an instruction that writes them (hook keys aside; finding 6).
- inconsistency (area 2): blocker -- T1 tells the planner that a key-row id taken from its own index is "not a row of the knowledge index". The store has two readers, there are two printer formats, and the scope-membership check is written twice.
- good code by RULES (area 3): fit_with_fixes -- the package checks its own table at request time; key-name branches sit in code; a release that narrows a key's fields bricks every existing store.
- less code (area 4): fit_with_fixes -- about 330 to 450 code lines can go or merge (findings 1-12) with no loss to any request a person makes.
- overall: blocker -- failure_class: capability (findings 1, 2, 3 and 6 have concrete wrong outputs).
- tests: probe: none -- a code review with no new behaviour; `go test ./tools/knowledge/` green (trail).
- class completeness: the walk covered every key in the table, every exported symbol against its callers in free, cmd, rows, install, dashboard and hook, and every verb against START, craft and assignments. No findings outside knowledge and its free seams.

## Findings

1. **No rights row ever reaches a stage.** `knowledge.go::handedTo` always hands a key row only when `d.rules.lookup(e.Key).Source == "person"`. But craft/onboarding.md (Recording), assignments.yaml rows 89/99/294 and the answer turn all say "anything else, a permission included, is a text row". Key rows are allowed only for stand.name, commands.*, areas and keys already in the brief. So access_scope, access_denials, verified_targets, raise_permission, stops_waived and who_answers have no producer. A permission the person gives is stored as a note, and the planner may leave it out of the request. That breaks FACTORY §7 ("Строки о правах приходят всегда"). Cost: handedTo's rights clause (1 line) plus 6 dead table rows. Fix (pick one): (a) let a note row carry `rights: true` set from an answer source, and hand those rows always; (b) let the instructions write the permission keys as key rows. With (a), the six rows and the rights clause go.

2. **The planner's key-row id is refused as unknown.** `knowledge.go::ContextWithIDs` appends ids only for notes (the `if e.Key != "" {...; continue}` branch), but `index` lists project key rows (`- KN-3: commands.test: ...`). `free/run.go::problems` passes those ids as `live` to `free/gates.go::droppedKnowledge`. Concrete case: the planner names KN-3, gets back "`knowledge` names 'KN-3', which is not a row of the knowledge index", loses one gate return, and the id is recorded as dropped, while `Selected` still hands the row. Fix: return every live id from one `ids(d)` and use it in both places. This was traced, not run.

3. **A narrowed key table bricks existing stores.** `keys.go::checkSet` runs `permits` against the current release's table on every read. Concrete case: a release drops `screenshot` from `commands.observed_fields`, or turns a key from `any` to `person`. A stored `commands.screenshot` row then hits `fileDoor` at every command. Knowledge becomes unavailable to every stage and every save is refused. The only door, `startOver`, throws away every stored answer. Meanwhile a removed key is merely `skipped`. Install's `CheckWork` runs `parse` only, so install does not catch it either. This breaks RULES Universality: "a project onboarded on an older version runs without re-onboarding". Cost: checkSet is 9 lines. Fix: treat a row the table no longer permits the way a removed key is treated (`skipped`, named in the context), and keep refusals for the write.

4. **`stale` reaches no executor.** FACTORY §7 says outdated knowledge is marked stale with a reason. The only road is `factory knowledge stale`, which no START, craft or assignment line names. The closing file has no stale form, and a note on the agent road can never be superseded (save.go `Add` sets no Supersedes). Cost of the stale road: `stale` 21 + `staleTarget` 23 + `runStale` 11 + `validateStale` 6 + `canSupersede` 12 + branches about 6 = about 79 lines. Fix (pick one): (a) add a `stale: KN-n, why` row to the closing-file form and teach it in one craft line; (b) drop the stale/supersede road and keep only automatic key supersession.

5. **Key-table columns with no reader.** `asked_when` and `since` are read only by `keyRule.valid` (non-empty, ==1). No role sees them, so "the rest asked once when first needed" lives in craft/onboarding.md alone, and the column only looks like it carries it. `readers` feeds only `PackageReaders`, whose walk (`rows/walk_data.go::walkPending`) checks pending marks and never whether a named reader reads the key. Examples: access_scope names `free` and `host_adapter`, and neither reads it; ticket_prefix names `journal`, which reads only the package default. `pending_readers` lists 11 cards and none of them is built. Cost: `PackageReaders` 14, `valid` 6, `walkPending` about 15, plus 2 call sites in rows. Fix: drop `asked_when`, `since`, `readers` and `pending_readers`, keep `default` and `absent_means` (a craft line can say what to ask), and remove the walk.

6. **Keys whose value nothing reads, or nothing can produce.** Non-test Go reads the value of secret_patterns, areas, stand.name, stand.variants.*, doc_language (dashboard) and docs_place/evidence_place (the hook; these lose their reader after R1). That is all. `ticket_prefix`: `Prefix` reads the whole store and then returns `DefaultPrefix`, so the project's value is never used (keys.go, knowledge.go::Prefix; cmd/factory/project.go 128-141). `doc_language` is person-only and never asked, and craft says "Never ask for the documentation language", so the dashboard's `language` reader prints `lang_absent` for every project. `work_root` exists only to be refused (`errWorkRoot`, used twice). `accept_target` is the only user of `place_prefix`/`placeValue`. Code cost: Prefix/DefaultPrefix 13 + project.go about 12 + errWorkRoot about 5 + placeValue with its keyRefusal branch about 8 = about 38. Fix: delete these rows and the code that serves them, or give each one a producer and a reader in the same commit (RULES Every config key has a default).

7. **Two readers of knowledge.yaml.** `read` (Store.ReadBounded) and `CheckWork` (local.RegularFile through *os.Root) are separate readers with their own size and regular-file errors. Install refuses to install a package when the store is broken (install/swap.go::install), which blocks a fixed release over a project file. Cost: 15 lines plus 2 install sites. Fix: drop the install check. The first command after install reports it anyway.

8. **Two printers, two formats.** `ContextWithIDs` prints notes as `rank: found {json}` and keys as `KN-n key: "v" (source: ...)`. `index`, `Rows` and `Selected` print through `rowText`/`wholeRows` (`- KN-n: key: v`). The "rank: found" label is wrong for a note that cites the person's answer, since the idea's precedence puts an answer above found practice. `knowledge_given:` (`fenced`) goes into every brief and nothing reads it. Cost: ContextWithIDs 32 + areaLine 12 + fenced's ids line 3. Fix: print Context through `wholeRows` over all scopes and drop the rank and knowledge_given lines.

9. **The scope-membership check is written twice.** `knowledge.go::knownScope` (store write) and `free/run.go::unknownScopes` (T1) check the same thing with different texts and quoting (`inline` against `free/gates.go::pyq`). Cost: 15 lines in free. Fix: export one `ScopeKnown(s, w) error` and call it from both.

10. **One input, two outcomes, and dead flags.** `set(..., strict)`: the CLI refuses a field the key does not take, while the saver stores the same input as text. `--by` and `--applies` each accept one value (`defaults`, three "writer must be session" checks, validateNew's applies case). `Entry.Link`/`--link` is stored, never checked as a place, and printed only by `list`. The saver never sets it, so the "read fresh" idea runs on `found:` alone. `Area` and `personRow` exist only for "old rows" of a store format that has no earlier release. `applicable` is `list` under a second name, yet state.go:534 tells the person to "judge each: factory knowledge applicable". Cost: about 35 lines. Fix: one set behaviour (store as text), drop `--by`, `--applies`, `--link`, `applicable`, `Area` and `personRow`, and point state.go at `list`.

11. **The package checks its own data at request time.** `loadTable` re-validates the digest-pinned table: row validity, duplicates, the `ticket_prefix` row by name, pending cards and guidance lines. It runs on every read that holds a set event, every `fenced`, every `Set`, and every command that opens a store through `DefaultPrefix`. `rows/rows.go::checkPlanData` also calls `PackageReaders` at story load. Cost: about 22 lines. Fix: keep one decode and move these checks to the CI walk.

12. **Near-duplicates.** Each of these pairs repeats one shape:
    - `exact`, `staleTarget`, `canSupersede` and `Line` all loop `live(d)` for an id or a key and scope.
    - `stands` and `areas` build the same sorted set.
    - `SecretPatterns` and `areaLine` sort by hand where the package already uses `slices.Sorted(maps.Keys)` elsewhere.
    - `ended` and `live` walk the same events.
    - `fileDoor`, `wholeFile` and `unreadable` are three builders of one refusal.
    - `quoted`, `Quoted`, `field`, `inline` and `flat` are five views of one string.
    - `Context` wraps `ContextWithIDs`, and `Add` wraps `add`.
    - Against free, `free/onboard.go::onboardRefs` uses `Texts` as a readability probe and `Line` as a liveness probe, which costs N+1 full reads and validations.

    The 90 lines of outside-text fencing (`view`...`dataFence`, `markers`, `DataLabel`, `RowLine`) serve free's ask, brief and state as much as knowledge. Their home is `local`, next to `RedactText`. Fix: one `find(d, id, key, w)`, one `names(d, pred)`, one refusal builder, and the fence moved to local. Saves about 45 lines.

## RULES.md, heading by heading
- Minimal code: findings 5, 6 and 10. Columns and keys were built for readers that do not exist (11 pending cards).
- Refusals and doors: the door `startOver` throws away every answer (finding 3). The `applicable` door does not do what it says (finding 10). Every other refusal names a reachable command.
- Text shown to a person: state.go:534 shows a command for a judgement the command does not make (finding 10).
- Contracts between code and roles: the rights contract has no role producer (finding 1). The `knowledge_given` output has no reader (finding 8).
- Identity and evidence: KN ids are made by the writer at store time, which is fine. Stale is a state that no role can reach (finding 4).
- Delivery and reporting: `placed` stores paths relative to the project root, which is fine.
- Measurement and money: not applicable, no measurer here.
- Writing factory code: Go standard library only, a regex (`answerRe`) is tested, no function is over 60 lines (largest 36). Fine.
- Universality: key names are branched in code (`secretPatternKey`, the `ticket_prefix` row check, `stand.name`/`stand.variants.` in `stands`, `areas`, `work_root`), so closed variety sits in code rather than data. The migration rule is broken (finding 3).
- One action, one way: findings 2, 7, 8, 9 and 10.
- Continuity between stages: findings 1, 5, 6 and 8 (read with no producer, produced with no reader).
- Changing the factory: not applicable, this is a review.

## Battery (knowledge.yaml and the knowledge verbs)
Record file:
- An absent file reads as an empty store.
- Empty, wrong type, duplicate key, unknown extra key (DisallowUnknownFields) and a null event each refuse the whole file with the startOver door, so they are handled, but harshly.
- A file over 1 MiB is refused on read and on write.
- Out-of-range values: a stored text over MaxText is accepted on read (validateEntry does not check it). This is minor and not a battery row.
- A new key read through an old reader: this is finding 3. Row to add to forge/batteries.json, record-file: "a row valid under the old table that a new release no longer permits".

CLI args:
- Quotes, spaces, non-ASCII and command-shaped values are stored as inert, fenced text; non-UTF-8 is refused with a door.
- An empty argument is refused (`nothing`), and a flag given twice is refused (`pairs`).

## Seam and class notes
Free reaches the package through 30 exported names. For every removal in findings 6, 8, 10 and 12, the builder must walk free/brief.go, run.go, save.go, state.go and onboard.go, plus dashboard/page.go and cmd/factory/project.go.

## Spot-checks
- Key readers: one Grep loop over the 25 key names in non-test Go. Positive control: `secret_patterns` gave 8 hits and `doc_language` gave 3. `access_scope`, `raise_permission`, `who_answers`, `stops_waived`, `caps` and `mock_base` gave 0.
- The verbs in instructions: a Grep for `factory knowledge|knowledge (add|set|get|stale|list|applicable)` over craft, START and data. Positive control: assignments.yaml:84 matched. No teaching line was found. The verb is named only in refusals (save.go:257, state.go:534, knownScope, JoinSecretPatterns, startOver).
- `asked_when|Since|Asked` in Go: hit only in keys.go (struct and valid). Positive control: `absent_means` was found in page.go.

## Trail
- Read whole: knowledge.go, keys.go, cli.go, patterns.go, knowledge-keys.yaml, factory/RULES.md, FACTORY.md §7 (lines 257-269), craft/onboarding.md lines 20-32.
- Read in part: free/gates.go 355-380, 435-483, 685-730; free/save.go 240-285, 420-495; free/run.go 694-752; free/brief.go 340-390; free/state.go 655-675; free/onboard.go 105-175, 295-325; rows/walk.go 55-90; rows/walk_data.go 40-80; rows/rows.go 55-130; rows/package.go 100-125; cmd/factory/project.go 120-141; install/swap.go 105-125; install/state.go 165-178; dashboard/page.go 322-340; hook/hook.go 255-280; local/json.go 17-34; the exit check draft (Grep knowledge).
- Traced: finding 2 (index → droppedKnowledge), finding 3 (read → checkKeys → checkSet → permits → fileDoor), finding 1 (handedTo against the instruction texts).
- Ran: the per-function counter `python -B scratchpad/t-10772IMT-loc.py` printed `total 1461`. `go test ./tools/knowledge/` printed `ok factory/tools/knowledge 4.624s`.
