# Review t-10383LOQ -- NS savers (diff gate)

Critic, 16.12.2026. Diff 6e8b4b76..ad0598ce on `w/t-10383LOQ` (one commit). Tree: clone `scratchpad/t-10383LOQ-1/repo` at ad0598ce; `git status --porcelain` empty before the probes and after each. Spec: part B NS card + Common; part C NS delta, A 1 `free_final`, A 5 item 7; part A 5 items 7-8.

verdict: blocker -- 6 findings block the merge (F1-F4, F6, F7); failure_class: capability (F1-F4, F6, F7), spec (F5, F10)

## Verdict lines

- save.go (doubt F1, work-route line F2, PathEnd F6, gapWords F7): blocker; run.go wiring: blocker -- F4
- knowledge.go: read bound blocker -- F3 (writer); index fold (P-NB1), Add, Texts: fit
- save_note rows: fit_with_fixes -- F5 (proposed node P-NS1); reasons: fit_with_fixes -- F8
- tests (Q5): blocker -- F4; F9; expected values traced (Spot-checks)
- DUPLICATION AND CONSISTENCY: F7; `Texts` reuses `read`/`live`; `maxStore` beside `collect.maxInput` and free `maxRecord` follows the existing pattern, no finding
- CODE QUALITY: F1; pathLine is 60 lines (save.go:135-194), at the bound -- F2's fix must split it; nesting 3, fine
- one road: F1 (a CLI entry driven by a fake stdin instead of the writer's door); else every write goes through `appendRow`, `knowledge.Add`, `collect.Path`
- factory node (`project differs:` / `free agent:`): fit_with_fixes -- F11
- VARIETY: unknown gap -> empty, unknown area -> not written, unknown action -> `other: not in the index`: no block, no silent default, but "named" lands in a row nobody prints (F5)
- architecture: AR producer/reader -- F3 (writer past the reader's bound), F5 (row without reader), F6 (`path_end` producer gone, reader stays)
- class completeness: walked (a) readers of store/work files in `factory/tools` for a bound; (b) production `os.Stdin` users; (c) the closed gap set; (d) the CLI and code writers into `knowledge.yaml`. Analogs outside owns in Seam notes.
- probe: 3 runs, 2 killed, 1 survived (Trail)

## Findings

F1 (blocks merge). save.go::doubt:198-216 swaps the process-global `os.Stdin` for a pipe and calls `collect.Run(s, ["doubt"], ...)` because `collect.doubt` is unexported. Ruling: the swap goes; the Lead's recommendation holds. Why: (a) a process-global mutation in production code: any other reader of `os.Stdin` in the same process during the call reads the planner's payload (a parallel test in the `free` binary; N4c's `next` will run the savers inside the person's CLI process); (b) it drives a CLI entry as a library through a JSON round trip, the workaround RULES "Refusals and doors" (a ban is never passed by a workaround) and "One action, one way" forbid -- the door exists one level down (`doubt(s, in, out)`, collect.go:194); (c) NC's own `Path` set the pattern (part B "similar:": an unexported writer exported once). Fix: collect.go joins owns; export `collect.Doubt(s, between, why, requestMasked string) (string, error)` holding today's body after the parse (mask, redact, `Check`, `create`), `doubt(s, in, out)` parses and calls it; save.go calls it directly; `os`, the pipe, the goroutine and `json.Marshal` go.

F2 (blocks merge). save.go::save:70 returns before `pathLine` unless the route ran `save_form`, so route `work` writes no collect line. Spec: A 5 item 8 "one `collect path` line per request ... `answer`: no path line, declared empty"; B NS "one `collect.Path` call per request ... `answer` route: no line". Only `answer` is exempt. Input: plan route `work`, `executor_pages: ["report"]` -> today no file in `collect/paths`; owed: a line with each plan action (its id when an index id, else `other: not in the index`; its `pages` that were handed) and `other: across the request` holding `report`. The builder's report names this deviation; it is not allowed by B or C. Fix: build the work-route steps from `r.plan.Actions` (no `save.json`), share the handed/rest/Path tail with the save route; split pathLine (60 lines now). Test row: route `work` -> one path file, `report` on `other: across the request`.

F3 (blocks merge). knowledge.go::read:66 bounds the read at 1 MiB, but knowledge.go::save:235-250 writes the marshalled document with no bound. Input: a store of 1,048,000 bytes, then `factory knowledge add --text -` with 600 bytes on stdin (cli.go:157 reads stdin unbounded) or the saver's `knowledge.Add` of a 2000-byte row -> the write succeeds; every later read (Index, Context, Selected, `list`, the next add, every brief's knowledge slot) refuses with "move knowledge.yaml aside to start it empty". A valid write now bricks the project's store and the door says discard it; before the diff it stayed readable. The store is an append-only event log (`stale` adds an event), so it only grows. Fix: in `save`, refuse when `len(b) > maxStore`, nothing written, with a door the person can take; test: a store 100 bytes under the bound plus a row that crosses it -> refused, store unchanged and still readable.

F4 (blocks merge). run.go:119-129 (the calls to `doubt` and `save`) has no test. Probe 2 removed `r.save()` from `stages()`: TestStartRunsStages survived. A grep for `knowledge_written|knowledge_not_written|collect|save_note` over run_test.go, state_test.go, stub_test.go: 0 each (control `knowledge_dropped` in run_test.go: 2). save_test.go calls `r.save()`/`r.doubt()` directly, so the door the card names ("run.go: calls the three at their points") is unguarded. Fix: in TestStartRunsStages assert one `knowledge_not_written` row before `done` (the happy fixture's save.json has area `login`, which the empty store lacks); add `route_doubt` to one stub plan and assert one `collect/doubt` file. No new world.

F5 (fit_with_fixes; residual -> proposed node). save.go::note:39 writes a new row kind `save_note` (unknown gap, refused doubt, unreadable craft index, collect refusal). The spec names none (grep `save_note` in parts A, B, C: 0; control `knowledge_not_written` in part B: 4). N4b's end print reads `knowledge_written` and `knowledge_not_written` only, so "named" reaches no person: a row produced, no reader (RULES Continuity: every field produced has a reader). Builder fix: none. Proposed node P-NS1, owner the Lead, executor N4b: `wait`/`status` end print lists `save_note` rows (what, reason). Also save.go:57,64,136: an unreadable `save.json`/`work.json` after its gate is skipped with no row, while run.go::readPlan errors for the same case -- write one `save_note` so it is named.

F6 (blocks merge). save.go::pathLine:190 calls `collect.Path` and no `journal.PathEnd`; the CLI pair (collect.go::finish:254) records `path_end`, which closes the request in the journal: commands.go:329 prints status `open` until it. A 10a drops the agent's `collect path` line (NE), so after the squash nothing closes a code-run free request: every one reads `open` in the requests listing. Producer removed, reader stays. The runner carries the harness session (project.go:98-102), so the call works there. Fix: after a written line, `journal.PathEnd(s, story, file)`; a failure -> `save_note` "path end not recorded", not an error. Against the spec too: NS is silent on `path_end`; the answer route (no line, declared empty) never closes its request either -- the Lead's question for the designer.

F7 (blocks merge). save.go:21 `gapWords` is a second copy of the closed set in collect.go::validGap:332-338 (and its refusal text). RULES Closed variety, One action one way. A gap added to collect is silently emptied by the saver. Fix (collect.go is in owns via F1): export `collect.ValidGap` and call it; keep `"none"` as the saver's own word.

F8 (not blocking). save.go:85,89,115: "the knowledge store cannot be read" and "the knowledge store refused it" drop the store's error, which carries the door (`startOver`) or the reason (`nothing to record`, `secret detected`); none of those errors quotes the row text (valid, validateNew, wholeFile, unreadable traced). The person gets a refusal with no move (RULES Refusals and doors). Fix: append `r.s.RedactText(err.Error())`, the way brief.go::knowledge's `unavailable` already renders the same error.

F9 (not blocking). save_test.go:60-94 never reads the stored source of a `save.knowledge` row: `knowledge.Rows` renders text and area only (knowledge.go::rowText:476). A mutant `Source: f.source` passes `sessionObservation` (non-empty, not `answer:`) and the test. Traced, not probed (cap 3). Fix: read `knowledge.yaml` and check `"found:ticket QA-1"`, as TestWorkLearnedAndAnswerRoute:107 does for the work route.

F10 (against the spec, no builder fix). Values the spec left silent and the builder picked: `between` joined " / " (pinned in TestDoubtMaskedAgain:161); `save_note`'s shape; the 1 MiB store bound (Common's bound is for record files and stdin; L-476LOQ asked a bound, not its value); ticket from the `start` row. Each is reasonable; the designer names them.

F11 (not blocking). The commit names `free agent: S8F` instead of carrying S8F whole (part B Common; part C section 1 rewrites its text). The Lead's precedent (t-10375LOQ accept: S8F in the NX squash) covers it if that is the ruling here too. The `project differs:` clause and the invariants line are present and true.

## Deviations in the builder report, ruled

- os.Stdin pipe: F1. - `save_note`: F5, F10. - unreadable store -> one row, `row: -1`: allowed (the saver errs toward not writing, part C "Direction of error"), but F8. - path line only with `save_form`: F2. - no `journal.PathEnd`: F6. - `between` " / ": F10. - ticket from the start row: allowed. - generic store reason: F8. - 1 MiB bound: allowed by L-476LOQ and the dispatch edges; writer side F3. - index folds \r\n, \n, \r: fit (TestIndexFoldsLineBreaks; P-NB1 input from the NB review F3). - 213 code lines vs 140: verified (git diff -U0 non-test .go, nonblank, comment lines out: 213), 1.52x, under 2x.

## Seam and class notes

- N4c (`next`) must call `save()` and `doubt()` at the same points with claim "", or code saves nothing on the agent-led road S8F promises.
- N4b: a takeover after `save()` and before `done` reruns it; duplicates are refused, but `collect.Path` writes a second line (no row records a written line). N4b's takeover keys on the last gate row; name it there.
- free/brief.go:27-29 `remains:` says "counted twice until NS folds the line breaks": stale after this diff. Next writer of brief.go is NQ (part C shared-file list).
- Analogs outside owns (unbounded reads): journal/journal.go:76 `s.Read(journalPath)` (an append-only log: bounding it later needs the same writer bound as F3); host_adapter/adapter.go:204, 304, 332, 356, 464 `s.Read`; knowledge/cli.go:157 `io.ReadAll(os.Stdin)` (cli.go not owned, N7). Production `os.Stdin` users: collect.go:74-79 and cli.go:157 (CLI entries), cmd/factory/record_cli.go:96 (bounded at record_cli.go:157); save.go is the only swap outside tests (test swaps: collect_test.go:282, knowledge_test.go:384).

## Spot-checks

- RULES pass: the builder's per-heading pass was not attached (the dispatch gave the report's claims only); walked here: Refusals and doors (F1, F8), Universality (no language or project name in the diff; areas from the store; F11), One action one way (F1, F7), Continuity (F5, F6), Changing the factory (invariants named in the commit). Builder's negatives: "spec names none" for the row kind -- reproduced (0, control 4); "spec says only collect.Path" -- part B mentions `path_end` only under NJ's existing events (grep `PathEnd|path_end`: nodes 1, part A 1).
- Expected values: TestKnowledgeSavedOrRefused <- B NS adversarial rows + C NS area/duplicate (reason prefixes, indices 0-4); TestWorkLearnedAndAnswerRoute <- A 5 item 7, B NS; TestPathLine <- ruling 1, A 5 item 8 (the spec's input is the plan action `what`; the saver reads only ids, so the save.path input reaches the same property); TestStoreReadBound <- L-476LOQ; TestIndexFoldsLineBreaks <- P-NB1; TestDoubtMaskedAgain <- E9 (" / " builder's, F10). Deleted TestIndexReadUnboundedKnownGapL476LOQ: behaviour removed by L-476LOQ.
- Edges: 1 MiB / +1 (test); empty, non-string -> "no text" (traced); secret, 10 KB, no source, duplicate, unknown area (rows 0-4); unknown gap (`weird`); answer route (probe 3); work.learned source (:107).

## Trail

- Read: parts B (Common, Build order, NC, N4a, NS, N4b, Questions, Small choices, Readers), C (section 1, NS delta, order), A 5 items 7-8 and nodes owe; factory/RULES.md whole; the diff whole; save.go, save_test.go whole; collect.go 120-232, 290-370; knowledge.go 235-350, 476-590; gates.go 40-70, 140-300, 394-430; run.go 80-160; brief.go 20-30, 290-345; journal.go 72-80, 245-262, 356-408; commands.go 115-135, 308-340; project.go 92-104; local/store.go 32-50, 165-216; free-stages.yaml; worklist L-476LOQ.
- DoD in the clone, before the probes: `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/knowledge/ ./tools/collect/ ./cmd/factory/`
```
ok  	factory/tools/free	9.960s
ok  	factory/tools/knowledge	0.211s
ok  	factory/tools/collect	0.198s
ok  	factory/cmd/factory	0.636s
```
- Probes (`python -B forge/tools/mutate_once.py --root <clone>`, control run green in each):
  1. save.go `case slices.Contains(liveText, f.text):` -> `case false && ...`, TestKnowledgeSavedOrRefused: `outcome: killed` (save_test.go:84 "not written [... shop i@4], want [... the sa@3 ...]").
  2. run.go `if err := r.save(); err != nil {` -> `if err := error(nil); err != nil {`, TestStartRunsStages: `outcome: survived` (F4).
  3. save.go `err != nil || !saved {` -> `err != nil {`, TestWorkLearnedAndAnswerRoute: `outcome: killed` (save_test.go:118 "answer route wrote a path line").
- Greps: `os\.Stdin` over factory (16 lines); `ReadBounded|s.Read(|io.ReadAll` over factory/tools non-test; `path_end` over factory, measure, forge/tools; `save_note`, `PathEnd|path_end` -i in parts A, B, C with controls above.
