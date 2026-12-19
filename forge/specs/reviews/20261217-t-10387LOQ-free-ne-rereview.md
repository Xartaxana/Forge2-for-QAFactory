# Re-review t-10387LOQ: NE fix round (8cef3ff2..cea5aa90, w/t-10387LOQ)

critic: t-10387LOQ, 17.12.2026. Tree: a clone of /home/user/wt/t-10387LOQ at cea5aa90 in scratchpad/t-10387LOQ-2. Checked against: the verdict under re-review (20261217-t-10387LOQ-free-ne-review.md), the Lead's rulings F1-F10/S1 and the dispatch edges. Per the non-goals, nothing outside the fix diff is reviewed unless the fix breaks it.

verdict: blocker -- 1 blocking finding (F11: the F4 fix breaks path_end under a printed session); failure_class: capability

## Verdict lines (fix walk)

- F1 SessionTicket door text: fixed -- caller.go:29 takes the flag. free.go:114 passes `--ticket`, collect.go:124 and record_cli.go:93 pass `--story` (record_cli.go:41 and collect.go:50 do take `--story`). The empty marker text is now only "unset the variable". Row project_test TestInstalledRequest: FACTORY_STORY=QA-1 with `--ticket QA-2` gives exit 1, names `--ticket QA-1` and not `--story`. Probe 1 killed.
- F2 verbs check: fixed -- verbs_test rowVerbProblems is strict over host_unproven and lines, lenient over text, and START spans stay strict. The fixture row (a line naming `factory context --free` gives 1 problem) is in TestUnshippedVerbIsNamed. Traced: with strict=false that row gives 0 and fails.
- F3 ReadRequest: fixed -- removed. `ReadRequest` has 0 hits in factory/ at head (control: 2 hits in the main checkout's older tree). `current` keeps its production caller, commands.go:51 (refile).
- F4 PathEnd by request id: fixed for the two-requests case, but it breaks the printed-session case -- F11. Row TestAnswerSaveClosesItsOwnRequest; probe 2 killed.
- F5 rerun: fixed -- the row asserts no new save_note. journal.go:371 adds `ended()`. TestForgedEmptyPathEndRefused pins safeEnd's read-side clause (journal.go:238). Probe 3 killed (see the F5 ruling).
- F6 one free-row reader: fixed -- free.go:156 freeRow is used at sayFront, next.go:44 and brief.go:307. It checks `> FreeLineUntrusted` (=2, the highest of 0/1/2, rows/assignments.go:62-64), so it covers all three old checks. The other `FindAssignment(..., "free", "")` hits are rows/walk.go:73 (presence only) and tests.
- F8 comments: fixed for journal.go:65 and project_test.go:247. save.go:98-102 is rewritten but claims one thing too much -- F13 (not blocking).
- F10 START.md: fixed -- the path-line bullet names the save and work routes and the answer route's empty end. The manual knowledge bullet is gone (ruling below). A sibling in the same file is left -- F12 (not blocking).
- S1 grant doubles: fixed -- the init() moved to stub_test.go, and prints_test.go drops the host_adapter import.

## Standing lines

- tests (Q5): fit_with_fixes -- the new rows kill (3 of 3 probes). No duplicate row: TestForgedEmptyPathEndRefused forges a different clause from TestUntrustedJournalCannotLeak. F11 has no row (a printed-session PathEnd with a request id); fix F11 adds it.
- F3 ruling (refile read-back rows through the test-local reqOf): keep them. The rows (TestStartRefileAndPath, TestConcurrentNumbersAndReservation, TestUntrustedJournalCannotLeak, TestRefileProvenance) check behaviours of the `refile` door and of the read filter. These are the moved ticket, `ticket_by` provenance, allocation under concurrency and a forged id not found. The `tickets` listing does not print all of them, because printRequests prints no ticket_by (commands.go:333). reqOf is read + current, the package's own fold, which refile itself uses (commands.go:51). It is not a second reader and re-implements nothing. Cutting the rows would leave provenance unchecked.
- F5 ruling (rows green before the fix): keep. The save_note assertion pins what the base already did (openRequest gave "none", so no row and no note), and it now guards the `ended()` road. Probe 3 (drop `|| ended(...)`) is killed by TestWorkLearnedAndAnswerRoute with a second path_end. The journal_test row kills a drop of `!validID(e.Request, "r-") ||` at journal.go:238, traced: the "none" row would be read and `ends` would hold 2.
- F10 ruling (the whole first START bullet removed): right; nothing has to stay. `knowledge add`, `knowledge set ... --area` and `get --area` are manual writes, and the saver writes knowledge by code (A 5 item 7, the 10a drop). "Treat every entry as untrusted evidence" now reaches the agent in-band, because every brief slot opens with the free row's untrusted line (first review, 10a line). The trusted-writer sentence limits only a hand write that is no longer taught. Keeping it is the Lead's call, not a defect.
- DUPLICATION AND CONSISTENCY: fit -- freeRow is one reader, and reqOf reuses read/current. none found: grepped `FindAssignment(` with "free" (5 hits, 1 in production after the fix; control: 14 non-test FindAssignment calls), `PathEnd(` callers (collect.go:266, save.go:104, :232), and `SessionTicket(` callers (3).
- CODE QUALITY: fit_with_fixes -- F13. No new function is over 60 lines and nothing nests past 3 levels (PathEnd is 36 lines; ended, freeRow and rowVerbProblems are under 10 each).
- one road (Q12): fit -- path_end has one writer (journal.PathEnd), and ticket choice has one function with the flag as data. No caller outside them.
- factory node: fit -- the commit carries `project differs: n/a -- package-internal (entry text).` and `free agent: S8F; ...`.
- VARIETY: blocker -- F11. On an unknown session id (a documented state: START.md "Without a session identifier, the journal cannot automatically associate a path with a request"), the new code refuses the journal row instead of writing the printed form. The note names a wrong door.
- architecture: blocker -- F11. The touched producer/reader pair is path_end's `request` field (written by PathEnd, read by safeEnd journal.go:233-245 and by the projection commands.go:130-134). The projection walk is fine: a path_end naming a request that is not the session's open one is ignored, so B stays open (row and probe 2). The safeEnd walk fails: under `printed:` it reads only "unknown: no session id" (journal.go:242), which the new producer no longer writes. The commit names no RULES section or invariant for this change.
- ratchet rows: none -- the diff touches no ratchet file.
- universality: none -- no branch on a language, runner or project name.
- hygiene: fit -- `git diff --check` empty, 0 CR in the diff, and 0 Cyrillic lines in the diff and the commit message (control: forge/COORDINATOR.md 1 line).
- similar/friction: not checked -- no builder report attached, only the notes in the dispatch.
- class completeness: walked (1) every SessionTicket caller and its flag; (2) every PathEnd caller and both forms (file and closing) under a real and a printed session (F11); (3) every free-row reader; (4) stale `context` mentions in Go and START.md (F12; free.go:113 "as `context` did" is history and true); (5) the rerun guard on the file form (S4).

## Findings

F11 (blocks; capability). journal.go:366-369. With a request id given, `target` is that id even when `sess` is `printed:<e-id>` (no host session id, session() journal.go:67-72). safeEnd (journal.go:238-242) accepts a printed path_end only with request "unknown: no session id", so appendEvent refuses it. Input -> wrong output, measured with a witness program against both trees (trail):
- head: Store{Session: ""}, Start, then PathEnd(s, "", "collect/paths/x.json", r.ID) -> `refused: check the session identity and event fields before recording`, and no path_end row.
- base 8cef3ff2: PathEnd(s, "", "collect/paths/x.json") -> `e-6f169998`, a row `{"session":"printed:e-...","request":"unknown: no session id","path_file":"collect/paths/x.json"}`.
- closing form, head: the same refusal. Base: nil, nothing written.

So on a host that gives no session id (FACTORY_HOST_PROFILE unset, or its env variable empty: adapter.go:244-273), every save or work route now loses its journal path end. The path end carries its path file and dates the ticket. Every answer route now writes a save_note whose door ("check the session identity") points the agent at a fault that is not there. save_test.go:28 sets a real session, so no row sees this. Fix (this round): in PathEnd use the caller's id only under a real session, `if target == "" || strings.HasPrefix(sess, "printed:") { target = openRequest(events, sess) }`. Add a journal_test row: with Session "", the file form with a request id writes "unknown: no session id", and the closing form with a request id writes nothing and returns nil.

F12 (not blocking; fix this round). START.md:23 "FACTORY_STORY may name the free request's ticket for context, record and collect". `context` is the command this node removed. The readers of FACTORY_STORY are free start, record and collect (SessionTicket callers). It is a sibling of F10 in the file the fix edited: say "free start, record and collect". The verbs check does not catch it because it is prose, not a span.

F13 (not blocking; fix this round). save.go:100-102 says a request whose save fails "(no steps, ...) stays open, with its save_note". But pathLine with no steps returns nil and writes no note (save.go:223-225). Drop "no steps" from the list, or say that it closes nothing and notes nothing.

## Seam and class notes

S4 (analog, not blocking; proposed node for the Lead, owner: Lead). The `ended()` guard covers only the closing form (journal.go:371). On a takeover rerun of the save or work route, pathLine calls collect.Path and PathEnd(file, rec.ID) again, which writes a second path file and a second path_end. That row now names the request (on the base it named "none"). This is the F5 edge "no second path_end" on its sibling routes. It comes from reading save.go:55-90 and :223-235, without a run, so it is an estimate, not verified. The fix is either in this round (skip PathEnd and collect.Path when `ended(events, rec.ID)`) or a node with an id opened by the Lead.

## Spot-checks

- "free start --ticket B under FACTORY_STORY=A refuses naming --ticket A": the row asserts it, and probe 1 shows the row reads the flag.
- "a second request in the same session stays open": the row reads `journal tickets --ticket QA-1` and wants ` open`. Probe 2 (session lookup restored) gives both requests "ended". This confirms the listing reads `open[session]` (commands.go:329).
- "ReadRequest has no caller": grep at head, 0 hits in factory/. Control: the same grep in the main checkout finds journal.go:272 and journal_test.go:341.
- The DoD's `rc` after `rows walk` and `pages_check` is tail's exit code, not the command's. Their text lines ("shipped checks passed", "pages check: ok") are the witness.

## Trail

- Read: the review under re-review; the fix diff whole (`git diff 8cef3ff2..cea5aa90`, 16 files, +182 -91); journal.go:60-75, 149-173, 215-260, 300-415; commands.go:86-137, 300-340; save.go:30-110, 195-240; free.go:95-120, 150-180; caller.go; verbs_test.go:20-80; adapter.go:244-279; project.go:90-115; START.md; data/hosts session_id_from (claude-code, codex).
- DoD (clone): `go test -count=1 ./tools/... ./cmd/factory/` all ok (free 29.057 s, journal 2.681 s, cmd/factory 0.809 s), rc=0. `rows walk --pilot`: "W1 pilot: shipped checks passed; full W1 is not built". `pages_check`: "pages check: ok".
- Witness (F11): scratchpad/t-10387LOQ-3/{wh,wb}, a go program per tree (replace factory => clone / `git archive 8cef3ff2`), output quoted in F11.
- Probes (forge/tools/mutate_once.py --root clone; `git status --porcelain --untracked-files=all` empty before each and after each; the runner's control run green each time):
  1. caller.go `use %s %s", ticket, flag, ticket)` -> `use --story %s", ticket, ticket)`, cmd/factory TestInstalledRequest: killed ("differing ticket: this session holds ticket QA-1; use --story QA-1").
  2. journal.go `target := request` -> `target := ""`, tools/free TestAnswerSaveClosesItsOwnRequest: killed ("the second request is not open", both listed "ended").
  3. journal.go ` || ended(events, e.Request))` -> `)`, tools/free TestWorkLearnedAndAnswerRoute: killed (a second path_end with the same request).
- F2 probe: none by runner -- mutate_once.py refuses `_test.go` targets (its line 69), and F2's new behaviour lives in verbs_test.go; traced instead (verdict line F2).
