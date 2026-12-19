# Code re-review t-10477LOQ: node N4 fix round (r4 F1-F8), 93d98d89..07aa8a2b

verdict: fit_with_fixes -- F1-F8 are fixed as r4 rules; 0 blocking findings; R1 is a fix that does not block; R2 is a proposed node
N4 items 1-6, 8 after the fix: fit -- each r4 ruling is traced on 07aa8a2b below
tests (Q5): fit_with_fixes -- 3/3 probes killed; the dispatch's mutant (save() back to one file per route) is killed by TestAnsweredFactSaved; R1
one road: fit -- the executor writes work.json `learned`, the final writes save.json `knowledge`, and any other stage names the answer in its reply. The final turns each answered question into a row. The saver reads both files on every route that ran T2
factory node: fit -- unchanged since the first review; F1 no longer weakens the free-agent answer
VARIETY: fit -- an unknown key is stored as text and now named at the end (`as_text`). If save.json cannot be read after its gate, a note is written and work.json's rows are still kept. An absolute place outside the root stays as written
DUPLICATION AND CONSISTENCY: fit -- `paths.same` is now the one name comparison, shared by `rel` and `isMarker`. `placed` resolves through `paths.Place` and `paths.Rel` and adds no second resolver. Grep `paths.Marker` over tools: the other comparison is knowledge.go `read` (`rel != paths.Marker`, the store root). It refuses on a mismatch and is outside the source rule. Grep `"row"` readers outside tests: none, so the combined list index starves nobody
CODE QUALITY: fit -- save() is 33 lines; saveFile, live, placed, writtenNotes and IsMarker are each under 20 lines with at most 2 levels; no dead branch (`unknownScopes` is still called at run.go `plan` checks)
class completeness: I walked the marker surface for case, trailing dot and space, `..`, absolute paths and a sibling repository. 8.3 short names and symlinks are left (R2). The save-list surface was walked over both files, the answer route, an unreadable save.json and a duplicate across files. The stored-source surface was walked for suffixes `#`, `::`, `:n`, an uncleaned absolute path, the root itself and a sibling repository
siblings (dispatch): none found -- the fix adds no second statement of the source rule (PlaceProblem/SourceForm stay its one home; `placed` only rewrites what passed) or of the rights rule (keyRefusal unchanged). The stage texts still hold three statements of the key-row rule, the same three as before, reworded as r4 F2 orders
probe: 3 runs with mutate_once.py, `--root` a scratch git copy of 07aa8a2b (`scratchpad/t-10477LOQ-rr-1`). Each run had a control pass, then a kill, then a byte restore; the copy's status shows 0 lines afterwards

## Findings

F1 (was blocking): fixed. save.go `save` reads `workFacts` when `worked`, then `saveFile` when `saved`, into one list, so the duplicate check covers both files. When neither file ran, nothing is written (`!saved && !worked`). The part_answer text names both fields and the "any other stage" road, quoting r4 verbatim. free_final gains the sentence with `answer:%(task_id)s/<n>`, and brief.go `final` gives `task_id` (golden slot `r-1`). The final's "What you have" lists work.json, so "has no row yet" can be decided. TestAnsweredFactSaved now matches the spec row: work.json learned on `checked` gives `knowledge_written`, question 9 is refused, and a repeat in save.json is refused as a live row.

F2: fixed. The three texts say "only for stand.name, commands.<name>, or a key a knowledge row of this brief already carries; anything else, a permission included, is a text row". A grep for `index lists|marks as hers` over factory/data and factory/craft gives 0 hits; the control `a key a knowledge row` gives 3.

F3: fixed. writeFact sets `as_text`, and state.go `writtenNotes` reads it and prints "kept as text: no factory tool reads <key>". TestKeyRowsFirst asserts the line for deploy.env, and that stand.name gets none.

F4: fixed. PlaceProblem checks segments with `paths.IsMarker`, which uses Rel's fold (`folds`, one variable) after trimming trailing dots and spaces. TestPlaceProblem has rows for the dot, the space and `.LIGHT-FACTORY/x`; the last expects "records" on windows/darwin and runs on the go-windows job (`go test ./...`). On Linux the trim also refuses `.light-factory./x`, which is safe because it refuses.

F5: fixed. `fact.live()` gives `key: value` for both the check and the append. In TestKeyRowsFirst, store row KN-1 `deploy.cmd: make deploy` makes row 2 refused with "the same text". A known key's live text is its bare value, so it never matches by mistake, and keyedRow supersedes it.

F6: fixed. (a) TestScopeRowsByStand is cut. (b) The row asserts "factory's records". (c) TestRenamedStandReturnsAtT1 drives a live run. Its second launch is free_plan, with stdin "... 'stand:old', which is not a stand or area of this project (known: stand:new)". TestUnknownScopes is cut.

F7: fixed. The craft line carries the r4 sentence verbatim.

F8: fixed. knowledge.go `placed` (`add`, so it runs for Set, Add and the CLI) stores an absolute place inside the root as Rel names it, with forward slashes (`strings.Join(..., "/")`). The suffix is kept. A sibling place, a relative place and an answer source are left as written. TestAbsoluteSourceStoredRelative covers both cases. I traced `/root/sub/../a.go`: Rel cleans it through `filepath.Abs`, so `rel` is `a.go` and the suffix is empty. The root itself gives `found:.`.

The builder's four decisions:
- save.json unreadable: work.json rows are kept, the save_note is written, and the function returns before the path line. Those rows passed T2 on their own, so this is the safe direction. The branch has no test row; it is defensive I/O after a gate, so I do not raise a finding.
- F8 keeps suffixes: right. Readers resolve through Place, which cuts them, and the anchor stays.
- Two rows on the checked stub: the stub's learned row and its knowledge row differ in text, so 2 `knowledge_written` is the correct count. The KN ids in TestEndPrintAndSaversRunOnce are renumbered to match.
- The saver helper's default work.json `{"done":[]}`: every route that runs T2 has the file, and the answer route never reads it. Right.

R1 (Q5, duplicate row; does not block; fix before merge if the round reopens): paths_test.go `TestIsMarker` (from line 119) tests the unexported `isMarker`. Each of its cases is also a door row of knowledge_test.go `TestPlaceProblem`: `.light-factory./x`, `.light-factory /x`, `.LIGHT-FACTORY/x` (folded on go-windows). This is the same class as the earlier F6(c). Cut it; it is the weakest of the two.

R2 (residual of the F4 surface; does not block; proposed node N4-src-samefile, owner: the Lead): a spelling of the records folder that Windows resolves can still pass PlaceProblem. Input on NTFS with 8.3 names on: `found:LIGHT-~1/<id>/work.json`. Stat finds the file, no segment is the marker, the result is "" and the row is accepted. A symlink inside the project that points at the records passes the same way. Smallest fix: refuse a place that has an ancestor `os.SameFile` with `s.Work`. That one test covers case, dots, short names and links. r4 F4 named only case and trailing dot/space, and this fix covers both.

## Seam and class notes
- N3 calls `knowledgeRowProblems` and `r.knowledge(facts)` with the same signatures. `r.knowledge` keeps key rows first across the combined list, and the onboarding saver can pass one list as before.
- The commit now names its RULES lines (One action one way, Delivery, Refusals and doors, Continuity), which closes the earlier seam note.
- Backslash bytes: I read save_test.go line 161 with Read: `"kept as text: no factory tool reads deploy.env\n"` is a Go escape (backslash, n) inside one line, and the package compiles and passes. I decoded golden.json with json.load: its only escapes are `\"` and `\n`, with 0 tabs and 0 CR. Its decoded strings differ from the base only by the r4 texts and the `task_id` slot. Both are right.
- Hygiene: Cyrillic in added lines 0 (control: part2 spec, 7 lines). CR counts are 0 at base and head for all 13 files.

## Spot-checks
- Mechanical layer: the Lead's run on 07aa8a2b (errcheck, dead, crap 0 findings, coverage 89.43%, cognitive only the environment warnings) is read and not re-run.
- r4 F1 "check the slot": `task_id` was absent from final's fill at base and is added (the golden slot is new).

## Trail
- Read: the earlier verdict F1-F8; spec part2 r4 lines F1-F8 and item 1; the whole Go and text diff; save.go ran/note/workFacts; paths.go Place/rel/segments; knowledge.go PlaceProblem/add; final's "What you have"; ci.yml and go_checks.py `windows`.
- Probes (`python -B forge/tools/mutate_once.py --root scratchpad/t-10477LOQ-rr-1 ...`):
  1. save.go `if worked {` -> `if worked && !saved {` (one file per route), TestAnsweredFactSaved: control PASS; `save_test.go:137: written [... KN-1 ...], refused []` FAIL; `outcome: killed`.
  2. save.go `case slices.Contains(liveText, f.live()):` -> `case f.key == "" && ...`, TestKeyRowsFirst: control PASS; `save_test.go:157: key row first, live key text refused: [... KN-5 ...] []` FAIL; `outcome: killed`.
  3. paths.go `same(strings.TrimRight(segment, ". "), Marker, fold)` -> `same(segment, Marker, fold)`, TestPlaceProblem: control PASS; `knowledge_test.go:1173: PlaceProblem(".light-factory./x") = "is not a file or folder here", want "records"` FAIL; `outcome: killed`.
- DoD run in the worktree: `go test -count=1 ./tools/paths/ ./tools/knowledge/ ./tools/free/ ./tools/rows/ ./cmd/factory/` printed `ok factory/tools/paths 0.006s`, `ok factory/tools/knowledge 0.700s`, `ok factory/tools/free 45.364s`, `ok factory/tools/rows 0.851s`, `ok factory/cmd/factory 1.187s`.
