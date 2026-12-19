# Re-review t-10383LOQ -- NS savers, fix round (diff gate)

Critic, 16.12.2026. Fix diff ad0598ce..51fbd843 on `w/t-10383LOQ` (one commit). Under re-review: `20261216-t-10383LOQ-free-ns-review.md` (F1-F11). Tree: clone `scratchpad/t-10383LOQ-2/repo` at 51fbd843; `git status --porcelain` empty before the probes and after each. Out of this round by the dispatch: F5's reader (N4b), F10, F11, the old seam notes.

verdict: blocker -- 1 finding blocks the merge (N1, a code-quality finding: the card allows no queue severity); failure_class: capability. Every finding F1-F9 and the F5 sub-item is fixed; N1 is about 10 lines in collect.go and needs no new test row.

## Verdict lines

- F1: fixed: collect.go:220 `Doubt(s, between, why, requestMasked)` holds the body after the parse; `doubt` (collect.go:194) parses, then calls it; save.go:225 calls `collect.Doubt`; `os`, the pipe, the goroutine and `json.Marshal` are gone (grep `os\.Stdin|os\.Pipe` over tools/free non-test: 0; control over tools/collect: 3)
- F2: fixed: save.go:65-69 builds the work route's steps from `r.plan.Actions` (id, pages); save.go:80 lets only a route with neither form (answer) skip the line; save.go:166 `pathLine(raw)` is the shared handed/rest/Path tail (51 lines, it was 60); test save_test.go:113-117 (one file, `report` on `other: across the request`); answer still no line (save_test.go:126). Probe 1 killed.
- F3: fixed: knowledge.go:249-251 refuses `len(b) > maxStore` before `s.Write`, nothing written, door `startOver`; the reader (local/store.go:177-178) refuses only `len > limit`, so a store of exactly 1 MiB is written and read alike. Test TestWriteRefusedPastReadBound (refused, bytes unchanged, `Index` still reads). knowledge.go:252 is the only writer of knowledge.yaml (sibling walk below).
- F4: fixed: run_test.go:85-91 asserts one `knowledge_not_written` before `done` (fixture area `login`, gates/ok/rec/save.json, route work_checked runs T4 save_form) and one collect/doubt file (`route_doubt` in testdata/stub/happy.json). Probe 2, the round-1 survivor re-run: killed.
- F5 sub-item: fixed: save.go:55-57 (unreadable save.json -> one `save_note`, tested save_test.go:186-192), save.go:70-75 (unreadable work.json -> one `save_note`, the line still written); the work.json branch has no row: N2. The pathLine re-read of save.json (round-1 save.go:136) is gone.
- F6: fixed: save.go:207-214 calls `journal.PathEnd(r.s, story, file)` after a written line, the same arguments as the CLI pair (collect.go::finish:266); a failure -> `save_note` "path end not recorded: ...", return nil. Tests: TestPathLine asserts `path_end` and `collect/paths/` in the journal; TestSaverNamesWhatItCouldNotDo makes the journal a directory -> one note, one path file, no error.
- F7: fixed: collect.go:343-344 `ValidGap` exported, collect.go:316 and save.go:95 call it; `gapWords` gone (one grep `ValidGap|collect.Doubt|validGap|gapWords` over factory *.go: 5 lines, none `gapWords` or lower-case `validGap`; the `ValidGap` lines of the same grep are the control). `"none"` stays the saver's word (save.go:94).
- F8: fixed: save.go:116, 120, 146 append `err.Error()`; save.go:160 redacts the whole reason. Never the row text: traced every error `knowledge.Add` and `Areas`/`Texts` can return (knowledge.go:110, 114, 118, the new 250, `valid`): none formats the entry text (the only `%s` of a value, knowledge.go:380, is a supersedes id, not on the Add path). Tested: `move knowledge.yaml aside` in the reason (save_test.go:180-182).
- F9: fixed: save_test.go:94-96 reads knowledge.yaml for `"found:ticket QA-1"`; the round-1 mutant `Source: f.source` stores `"ticket QA-1"` and fails it (traced, cap kept for the probes below).
- tests (Q5): fit_with_fixes -- N2; probes 2 run, 2 killed; expected values: TestWriteRefusedPastReadBound <- F3 (fixture measured to maxStore-100 and asserted, :801); work-route row <- A 5 item 8 (its comment quotes part B "work: one path line from the plan's actions", which is the review's F2 wording, not a part B quote -- harmless, the source holds); no duplicate row (grep `path_end` in save_test.go: 1 row; collect_test.go keeps the CLI's own).
- DUPLICATION AND CONSISTENCY: N1 (the doubt row's struct twice in collect.go); else none found: grepped `os\.Stdin`, `gapWords|validGap|ValidGap`, `PathEnd` over factory; the refusal text at collect.go:317 still spells the seven words (round 1, not this diff).
- CODE QUALITY: N1; save() 45-84 is 40 lines, nesting 3 at save.go:70-73 (at the bound, not over); saveSteps 88-105; pathLine 166-216 (51 lines).
- one road: fit -- the runner now reaches collect's writer through its door (`Doubt`, `Path`, `ValidGap`) and the journal through `PathEnd`, the CLI's own calls; no language, project or case branch added.
- factory node (`project differs:` / `free agent:`): unchanged by the fix diff; F11 is out of this round.
- VARIETY: unknown gap -> empty and named (save.go:97-99); unreadable save.json / work.json / journal -> named, no block, no silent default.
- architecture: N3 (the fix commit names no invariant; it changes two of round 1's named ones).
- snag (Doubt skips the empty `request_masked` refusal): ruling fix now in Doubt -- N1.
- class completeness: callers of `collect.Doubt` (collect.go:210, save.go:225) and `collect.ValidGap` (collect.go:316, save.go:95), with controls; writers of knowledge.yaml: `s.Write(file` only at knowledge.go:252 (install/state.go only reads through `CheckWork`); the other route forms (answer, work, work_checked) walked for the path line.
- probe: 2 runs, 2 killed (Trail)

## Findings

N1 (blocks merge; capability; the snag ruled). collect.go:199-203 and collect.go:221-225 declare the same anonymous struct (`between`, `why`, `request_masked` with their json tags) twice: the CLI's input shape and the doubt file's shape, copied. And the required-field rule sits only in the CLI parse (collect.go:207-209), so the exported writer accepts what its own CLI refuses. Input: `collect.Doubt(s, "a", "b", " ")` -> a doubt file with an empty `request_masked` is written; `collect doubt` with the same row refuses it (collect_test.go:467). No input reaches it today: the plan gate refuses an empty `route_doubt.request_masked` (gates.go:230-231), so this is no live defect, but `Doubt` was exported as the one writer (its own comment, collect.go:218-219) and N4c's `next` is its next caller. Ruling on the snag: fix now, do not drop -- one writer holds its own rule (RULES One action, one way). Fix: one named type (e.g. `doubtRow`) used by both the parse and the marshal; the `TrimSpace(requestMasked) == ""` refusal moves into `Doubt` with today's text; `doubt` keeps only the parse. The existing row collect_test.go:467 (`" "` and a missing key) still guards it through the CLI; no new row needed.

N2 (does not block; fix in this round). save.go:70-75 (unreadable work.json -> one `save_note`, the line still written) has no row; the builder says so. A mutant dropping the note survives every test (traced: TestSaverNamesWhatItCouldNotDo calls only the save.json case). Fix: in TestSaverNamesWhatItCouldNotDo, one more `saver` call with route `work` and `work.json: "not json"` -> one `save_note` naming work.json and one path file. No new world.

N3 (does not block; at the squash). The fix commit carries no invariants line, while it changes two of those round 1 named: "collect files through collect.Path/Run" is now `collect.Path`/`collect.Doubt`, and it adds a producer (`path_end` from the runner) and a writer bound paired with the reader's. Fix: the squashed message's invariants line names them.

## Seam and class notes

- Analog outside owns, not from this diff: knowledge.go::CheckWork:96 reads knowledge.yaml with `root.ReadFile`, unbounded, while `read` refuses over 1 MiB -- the install check passes a store every other reader refuses. Now that the writer cannot pass the bound, only a store already over it (written before ad0598ce) shows the difference. Proposed node: bound CheckWork with the same maxStore (owner: the Lead; executor: the next writer of knowledge.go, N7 per the round-1 notes).
- A save route with an unreadable save.json writes no path line (save.go:55-57 returns before pathLine). Round 1 did the same (its pathLine returned nil), and the note names it. No finding.
- Size: by the round-1 method (git diff -U0 6e8b4b76..51fbd843, non-test .go, nonblank, comment lines out) 246 lines, 1.76x of 140; with comments 272. Neither is the builder's 264. Under 2x either way.

## Spot-checks

- Builder's claims: F1-F9 reproduced as above; "a probe removing r.save() failed the test" reproduced (probe 2); "work.json branch untested" confirmed (N2); "the empty request_masked refusal stays in the CLI parse" confirmed (collect.go:207).
- F6 runner env: `journal.PathEnd` is a no-op under a launch field (journal.go:358, 66); the runner sets launch fields only on its children (run.go:390 `Granted(..., FACTORY_KIND=...)`; grep `Setenv` over tools/free non-test: 0, control `FACTORY_KIND|FACTORY_STAGE|LaunchField` non-test: 10 lines), so the runner's own call writes.
- F3 edge, at the bound: writer `>` (knowledge.go:249) vs reader `len > limit` (store.go:178): equal bounds, so no write passes the read. A `>=` mutant would survive (no row at exactly 1 MiB) but still keeps the guarded property (no unreadable write); not a finding.
- F2 edge: exactly one line per request -- `pathLine` is called once from save.go:83; answer route (free_plan only, data/free-stages.yaml) runs neither form and returns at :80.

## Trail

- Read: the round-1 review whole; factory/RULES.md (given); `git diff ad0598ce 51fbd843` whole; save.go whole at 51fbd843; collect.go 185-300, 310-350; knowledge.go 22-23, 55-118, 236-256; local/store.go 167-216; journal.go 63-100, 357-408; local/caller.go 44-51; gates.go 60-63, 171, 230-231; run.go 118-128; data/free-stages.yaml; testdata/stub/happy.json ops; commit messages 6e8b4b76..51fbd843.
- DoD in the clone, before the probes and again after them (same result): `cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/knowledge/ ./tools/collect/ ./cmd/factory/`
```
ok  	factory/tools/free	9.641s
ok  	factory/tools/knowledge	0.225s
ok  	factory/tools/collect	0.135s
ok  	factory/cmd/factory	0.583s
```
- Probes (`GOTOOLCHAIN=go1.26.12 python -B forge/tools/mutate_once.py --root <clone>`, control green in each):
  1. save.go `err != nil || !saved && !worked {` -> `err != nil || !saved {` (round 1's F2 behaviour), TestWorkLearnedAndAnswerRoute: control PASS; `outcome: killed` (save_test.go:116 "work route path files []").
  2. run.go `if err := r.save(); err != nil {` -> `if err := error(nil); err != nil {`, TestStartRunsStages: control PASS; `outcome: killed` (run_test.go:87 "save did not run before done: [... gate done]").
- Greps: `os\.Stdin|os\.Pipe` tools/free non-test (0; control tools/collect 3); `ValidGap|collect.Doubt|validGap|gapWords` *.go (5 lines, all named above); `RequestMasked|request_masked` tools/free, pages_check; `FACTORY_KIND|FACTORY_STAGE|LaunchField` non-test; `Setenv` tools/free non-test (0); `s.Write(file|Write(file` tools/knowledge; `knowledge` + `.Write(|WriteFile` over cmd, tools (install/state.go: reads only, :175); `Errorf|errors.New` in knowledge.go for a formatted value.
