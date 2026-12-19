# Re-review 2 t-10387LOQ: F11-F13, S4 fix round (cea5aa90..716182c0, w/t-10387LOQ)

critic: t-10387LOQ, 17.12.2026. Tree: a clone of /home/user/wt/t-10387LOQ at 716182c0 in scratchpad/t-10387LOQ-4. Checked against: the verdict under re-review (20261217-t-10387LOQ-free-ne-rereview.md: F11 blocker, F12, F13, S4), the dispatch edges and the builder's claims. Per the non-goals, nothing outside the fix diff (5 files, +32 -6) is reviewed unless the fix breaks it.

verdict: fit_with_fixes -- 0 blocking findings; 1 fix before merge, not blocking (F14, a comment); both builder-named gaps are droppable (rulings below)

## Verdict lines (fix walk)

- F11 PathEnd under a printed session: fixed -- journal.go:368 `if target == "" || strings.HasPrefix(sess, "printed:")` sends a printed session to openRequest, which returns "unknown: no session id" (journal.go:414-417). The file form writes that row again, and safeEnd's printed clause (journal.go:241-243) accepts it. The closing form gets a target that is not an `r-` id, so the guard at journal.go:372 returns nil and writes nothing. The row in TestSessionAndValidation covers both forms with `r.ID` under Session "": the file form's last event says "unknown: no session id", and the closing form returns "" and nil with the journal bytes unchanged. Probe 1 killed it. The witness (trail) matches both edges.
- F12 START.md: fixed -- START.md:23 now says "for free start, record and collect", and those are the three SessionTicket callers (re-review 1 trail).
- F13 closeAnswer comment: fixed -- save.go:101-102 drops "no steps" from the list that stays open with a note, and adds "A path line with no steps closes nothing and notes nothing". That matches save.go:228-230 (`len(steps) == 0` returns nil).
- S4 rerun guard on the file form: fixed under a real session -- save.go:193-195 returns before collect.Path and PathEnd when `journal.Ended(r.s, r.rec.ID)`. The row (save_test.go:121-126) reruns the work route and wants 1 path file and 1 path_end. Probe 3 killed it with two path files (`-1.json`, `-2.json`) and two path_end rows naming the request. That reproduces the builder's red-before. Under a printed session the guard reads false, gap (a), ruled below. The builder's claim that "an unreadable journal is not skipped" holds when traced: Ended returns (false, err) (journal.go:391-394). pathLine ignores the err and goes on. collect.Path writes the file, because storyForFile drops a ResolveTicket error (collect.go:248-252). Then PathEnd fails on read, and save.go:237-238 writes the note "path end not recorded: ...". This is the same output as before the diff.

## Rulings on the builder-named gaps

(a) Printed session: the S4 guard reads false, so a rerun writes a second path file and path_end. Confirmed by a witness (trail): under Session "" both runs write a path_end with request "unknown: no session id". Under Session "real-1" the second run sees `ended: true` and skips. Ruling: droppable, with these reasons.
1. The rerun the guard serves is already gated by run.go's `saved` once-row (run.go:166-176, P-NS5). Every failure inside pathLine ends in a note and returns nil, so `saved` is written. Only a process death or a lost claim between the path writes and the `saved` row reaches the second save.
2. The same crash window stays under a real session too, between collect.Path (save.go:232) and PathEnd (save.go:237). There Ended reads false and a second path file appears. The printed case is a wider window of the same class, not a new road.
3. No exact fix exists inside this node. safeEnd forbids a printed row from naming a request, by design: a printed session cannot attest the request. A marker in the request's own rows written after PathEnd has the same window as the `saved` row it would sit beside. Closing it needs collect.Path to be idempotent per request, which is a change to collect's file form (collect.go:285-298 `create`).

(b) doubt: the window between collect.Doubt and the `doubted` row (run.go:181-206). Ruling: droppable, for the same reasons. doubtOnce's `doubted` row is the once-marker. collect.Doubt's error ends in a note that returns nil (save.go:250-251), so the row is written. Only a death or a lost claim between the doubt file and the row reaches the rerun. The doubt file holds no request id (collect.go:225 `doubtRow{between, why, requestMasked}`), so no reader can tell a rerun apart. The fix would be the same request-keyed name in `create`. Proposed, the Lead's decision: if both windows are to close, one node in collect's zone should make `create` request-keyed for path and doubt files, with the owner the Lead names. Nothing here blocks this round.

## Standing lines (Q1-Q12)

- tests (Q5): fit -- 2 of 2 valid probes killed and 1 was invalid (trail). The expected values cite their source: "re-review t-10387LOQ S4" and "F11". There is one row per behaviour and no duplicate: the S4 row extends the work route's own test, and the F11 closing-form row is new. The file budget is unchanged: no new file. Rewritten row: journal_test.go:563 now passes `r.ID` instead of "". The printed `""` form takes the same branch (journal.go:368, first disjunct). The real-session `""` form is still checked by collect's CLI row (collect_test.go:137, `"path_end"` with the story).
- spec fit and edges: fit -- (1) under a printed session the file form writes "unknown: no session id" and the closing form writes nothing: row and witness; (2) a rerun of the save and work routes writes no second path file or path_end: the row covers the work route, and the save route reaches the same pathLine (save.go:86); (3) a printed-session rerun: the guard reads false, measured, gap (a).
- DUPLICATION AND CONSISTENCY: fit -- Ended reuses `read` and `ended` (journal.go:391-398) and adds no second fold. none found: grepped `PathEnd(|collect.Path(|collect.Doubt(|journal.Ended(` in non-test Go. It has 5 hits: collect.go:266, save.go:104, :193, :232, :237, plus save.go:250. Control: the same grep finds journal.go:352's definition.
- CODE QUALITY: fit_with_fixes -- F14. Ended is 4 lines, the guard adds 3 lines and no nesting.
- one road (Q12): fit -- path_end keeps one writer (journal.PathEnd). The printed choice lives in PathEnd's own target rule, not in a caller.
- factory node: fit -- the commit carries `project differs: n/a -- package-internal (journal rows, entry text).` and `free agent: S8F; a free agent's journal keeps one path end per request.`
- VARIETY: fit -- on an unknown session id the file form records the printed row again, and the closing form writes nothing without refusing (the F11 blocker is gone). A printed rerun duplicates rather than blocks or drops, see gap (a).
- architecture: fit -- the commit names the pair: path_end's request field, producer PathEnd, readers safeEnd and the projection (RULES: Continuity between stages; One action, one way). Walked both ways: the producer now writes only what safeEnd accepts under each session kind (positive control: the real-session run in the witness writes the request id and safeEnd keeps it, since Ended reads it back as true). The new reader Ended reads through `read`, so it sees only safeEvent-filtered rows. A forged path_end cannot fake "ended" beyond what safeEnd already lets through.
- ratchet rows: none -- the diff touches no ratchet file.
- universality: none -- no branch on a language, runner or project name.
- hygiene: fit -- `git diff --check` is empty, the diff has 0 CR and 0 Cyrillic lines, and the commit message has 0 Cyrillic lines (control: forge/COORDINATOR.md, 1 line).
- similar/friction: not checked -- no builder report attached, only the claims in the dispatch, which were verified above.
- class completeness: walked (1) every PathEnd caller (collect CLI `""`, closeAnswer, pathLine) under a real and a printed session; (2) the rerun guards of every collect writer the runner calls (Path through S4/`saved`, Doubt through `doubted`): gaps (a) and (b); (3) the real-session window collect.Path..PathEnd, the same class as (a); (4) comments that claim the rerun behaviour (save.go:99-100 closeAnswer: true under both sessions, because the printed closing form writes nothing; save.go:190 pathLine: F14).

## Findings

F14 (fix before merge, not blocking; code quality). save.go:190-191 says "A takeover rerun finds the request ended and writes no second line or end (S4)" with no condition. Under a printed session the rerun writes a second line and end (witness, gap (a)). Ended's own comment (journal.go:389-390) says so, but the comment on the guarded function claims more than its body does. Fix: "Under a real session a takeover rerun finds ...; a printed session has no row naming the request, so a rerun there writes a second line (droppable, re-review 2 gap (a))."

## Spot-checks

- "red before confirmed (a -2.json and a second path_end)": reproduced by probe 3, with the same output shape.
- "the guard reads false under a printed session": measured by the witness, with a real-session control in the same run.
- "an unreadable journal is not skipped": traced (S4 line). No mutant was run, because the cap was spent.

## Trail

- Read: the re-review under re-review; `git diff cea5aa90..716182c0` whole and the commit message; journal.go:55-100, 215-262, 300-425; save.go:25-110, 185-255; run.go:80-215; state.go:146-160; collect.go:140-160, 215-300.
- Witness: scratchpad/t-10387LOQ-5 (a go program, `replace factory =>` the clone). Under Session "": run 0 `ended: false pathEnd: e-22341285`, run 1 `ended: false pathEnd: e-d830da73`, and two rows `"request":"unknown: no session id"`. Under Session "real-1": run 0 writes, then run 1 `ended: true <nil> -> skip`, one row naming the request.
- Probes (forge/tools/mutate_once.py --root the clone, GOTOOLCHAIN=go1.26.12; `git status --porcelain --untracked-files=all` printed 0 lines before and after each; the runner's control run was green each time):
  1. journal.go `if target == "" || strings.HasPrefix(sess, "printed:") {` -> `if target == "" {`, tools/journal TestSessionAndValidation: killed ("journal_test.go:565: refused: check the session identity and event fields before recording").
  2. journal.go `return err == nil && ended(events, request), err` -> `return false, err`, tools/free TestWorkLearnedAndAnswerRoute: invalid (build failed: "declared and not used: events").
  3. save.go `journal.Ended(r.s, r.rec.ID); done {` -> `...; done && false {`, tools/free TestWorkLearnedAndAnswerRoute: killed ("work route rerun: <nil>, path files [...-1.json ...-2.json]", two path_end rows for r-0ad68229).
- DoD (clone): `go test -count=1 ./tools/... ./cmd/factory/` printed all ok (free 30.035 s, journal 1.702 s, collect 0.312 s, cmd/factory 0.976 s), rc=0. `rows walk --pilot`: "W1 pilot: shipped checks passed; full W1 is not built". `pages_check`: "pages check: ok". The clone's status printed 0 lines after the run.
