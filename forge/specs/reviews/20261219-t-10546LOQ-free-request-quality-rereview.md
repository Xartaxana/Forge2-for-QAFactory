# Re-review t-10550LOQ: free request quality draft r2 (t-10546LOQ, L-432ROH..L-435ROH) -- plan gate

critic: t-10550LOQ, 19.12.2026. Reviewed: `forge/specs/20261219-free-request-quality-draft.md` at 3321f727 (unchanged at HEAD 988fb27a: `git diff 3321f727 HEAD` touches neither the draft nor `factory/`). Against review t-10541LOQ (Q1, Q7 blockers, F3-F12) and the Lead's calls F1 (a), F2 (a), F3 (a), F4 (b), F5 (a), F6 (a), F7 (a).

## Verdict lines

- verdict: fit_with_fixes -- 0 blocking the spec; R1 before Q7's dispatch, R4 before S, R5-R7 before their nodes.
- F1: fit -- `where` untouched (`state.go:295-311`), the row goes into `view`; Q1 test (1) holds `wait --cap 2` to its cap.
- F2: fit_with_fixes -- placement in the `ending` closure after `again` and `writeOwed`, rows through `claimRows` in the claim's locked step; the window named; new edges R1, R2, R3.
- F3: fit -- five sites measured (5 hits of `factory free wait` in non-test Go: `next.go:86`, `ask.go:155`, `state.go:332`, `free.go:311`, `entry.go:65`); `ask.go`, `Usage`, the free row each with a reason.
- F4: fit -- "Landed or superseded" carries conversion, no executable / no package, pages per action, with carriers (verified: `entry_line` 1 hit, path-blocks spec A19, `rows.FreeLineNoFlow`) and reopeners.
- F5: fit_with_fixes -- the split is cited, not restated; the sign-off sentence attributes to the page what the page does not say (R6).
- F6: fit -- verdict given, the decision left open; the closing sentence conditioned.
- F7: fit -- Q4 text and `project differs:` name the page's repeat and the project's practice (`stand.md:18,22`).
- F8: fit -- Forks F4 names Q6.
- F9: fit_with_fixes -- Q2 pin cut, Q8 row placed, Q5 owns `record_test.go`; Q5's new row has no killing power (R5).
- F10: fit -- build order by shared files matches the owns.
- F11: fit_with_fixes -- per-node accept lines, the five-times ceiling and the free arm present; the arms name no build, so before and after can run one package (R4).
- F12: fit_with_fixes -- `test_score.py`, the callers of `where`, item 11 fixed; the base line is stale and fixes a base the Lead owns (R9).
- Q1: fit_with_fixes -- R10 (test (4) is a DoD grep; (3)'s red-before names the wrong sub-rows).
- Q2: fit.
- Q3: fit.
- Q4: fit.
- Q5: fit_with_fixes -- R5, R6.
- Q6: fit_with_fixes -- R7 (its MECH row), R8 (`test_score.py` in owns).
- Q7: fit_with_fixes -- R1 (before dispatch), R2, R3.
- Q8: fit.
- Q9: fit_with_fixes -- R7.
- Series S: fit_with_fixes -- R4.
- one writer / no write before the claim: fit -- `claimRows` keeps the two writers `appendRow` and `claim` (`state.go:170`), both through `writeRow` under `rec.lock()`; `pre`'s rows go in the same locked step after `pre` held (`state.go:215-229`); the journal is written inside `pre`, as `writeOwed` is today (R2 names what that leaves).
- new silent edges: fit_with_fixes -- R1 (listing), R2 (journal ended, request live), R4 (one package in both arms).
- size: fit -- `wc -c` 38452 < 40000.
- Plan gate, edges both worlds: fit_with_fixes -- R1 (a second session), R2.
- Plan gate, meaning of changed fields restated: fit -- no field changes; `risks`, `why`, step 6 restated.
- Plan gate, premises: fit -- C2, C4, C6 re-run and reproduced (spot-checks).
- Plan gate, readers: fit_with_fixes -- R8.
- class completeness: fit_with_fixes -- path_end writers walked (`closeAnswer`, `pathLine`, Q7) against the projection's session key (R1); MECH cost rows of the data files the nodes touch (R7); the "path end not recorded" literal (R3); craft homes of Q4, Q5 (R6).
- tests: fit_with_fixes -- R5, R10; every behaviour node has a red-before; Q7 (2), (5) and Q8 reds by mutation on a copy are legitimate for guards.
- one road: fit -- no language, project or case leaves a shared mechanism; Q2 reaches every asking stage through the page; Q7 ends on every road `stop` reaches (`free.go:462` lets an unknown road's stop through).
- factory node: fit -- every node carries `project differs:` and `free agent:`; Q4's is now a project's rerun practice.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- `storyOf` makes one ticket reader; "path end not recorded: " becomes a third literal (R3); Q5 restates the page's holder of the decision (R6).
- CODE QUALITY: none found: plan gate; `answerAt` (`free.go:448-487`, 40 lines) grows by about 2 lines with `claimRows` and `closeEnded` outside it.
- architecture: fit -- AR-9, AR-11, AR-14 named and matching the frame spec rows.
- VARIETY: fit -- an unknown road keeps its line (Q1 prints only on `launched`), stop on an unknown road still ends (Q7); item 11 restated.
- probe: none -- plan gate, no diff.

## Findings

R1 (fix before Q7 dispatch). The listing keys `open` by the starting session: `printRequests` reads `open` when `h.open[e.Session] == e.Request` for the `free_start`'s session (`journal/commands.go:350`), and a `path_end` closes only when its own session holds the request (`commands.go:131-134`). The session is the host's env value (`host_adapter/adapter.go:376`), one per chat. Input: session A `free start` (road `led`), a dead end, the chat closes; session B `free resume --task r --choice stop` -> Q7 writes `path_end{Session: B, Request: r}` -> `journal.Ended(r)` true but `journal tickets --ticket <t>` still prints r `open`. Q7's "a stopped request no longer reads `open`" (Q7 free agent, C3) holds only in the starting session, and test (1) runs one session. The resume after a new chat is the A47 K1 case this spec is about. The class: the runner's `pathLine` and `closeAnswer` after a `retry` from another session miss it the same way. Fix: either widen Q7 by `commands.go::apply` (a `path_end` with a valid request id closes the session entry that holds that id) with a row in `journal_test.go` (start in "a", end in "b": `ended`), or restate the claim to "in the session that started it" and propose the projection as a node (owner: the Lead).

R2 (non-blocking, Q7 window). `PathEnd` runs inside `pre`, before `writeRow` writes the note and `stopped`. If `writeRow` then fails (`state.go:144`, an append error), the journal is ended and the request is not: a later `retry` runs, and its `pathLine` finds `Ended` and returns nil with no note (`save.go:280-282`). The draft's window paragraph names only the stop-inside-save window. Fix: name this window too (pdca R10), with its direction (toward ended) accepted or a note from `pathLine`'s `Ended` skip when the rows hold no ending.

R3 (non-blocking, Q7). Fork F6 (a) says "the note says the request still reads open"; Q7's text is "path end not recorded: <error>", which says nothing of the listing. Pick one wording in both places. That literal already appears at `save.go:171` and `save.go:302`, so `closeEnded` would be the third site: one helper or constant for the three.

R4 (fix before S). `measure/free-path/U3/card.yaml` pins `factory: /home/user/wt/t-10353PGG/...`, and `arm.py` installs the package from `card["factory"]` (`measure/tools/arm.py:754-760`). Section 4 names the commits of the arms ("at the merge of Q1-Q6", "the commit before Q1") but not the build each arm installs. Run as the card stands, before and after install one package, every read "holds as often before as after", and section 4's rule reverts every node. Fix: one card per arm whose `factory` is a build of its named commit, and read the record's `package` cell (`arm.py:762`) differing between arms as a precondition of every comparison.

R5 (fix before Q5 dispatch, tests). Q5's new row, "every index page's `pages/<id>.md` exists in the opened record", cannot fail while `Open` succeeds: `craftFiles` returns an error on any index page it cannot read (`record.go:74-82`), and the copy is already pinned (`record_test.go:70`, `pages/p2.md`). The mutant "`craftFiles` skips `report`" is not a defect any change would make. The real risk, a brief naming `%(task)s/pages/<id>.md` for an id the index no longer holds (`report`, `stand`, the existing `red-analysis` at the executor row), is not checked. Fix: replace the row with one table row over `assignments.yaml`: every `%(task)s/pages/<id>.md` literal is an index id (owns: the test file that reads both, e.g. `rows/brief_test.go`), or drop the row.

R6 (fix before Q5 dispatch, one home). Q5: "the decision itself stays with whoever the request or the project names, as the page's delivery word says". The page says "the release decision stays with the person" (`report.md:38`). The brief cites the page for a widening the page does not hold, which is F5's class. Fix: "stays with the person, as the page's delivery word says", or put Fork F1 (a)'s "or whoever the request or project names" into `report.md` (owns gain it) and cite it.

R7 (fix before Q9 dispatch, class). The `factory/data/craft-pages.yaml` row of `forge/mechanisms.json` reads "586 nonblank lines, 27102 bytes". Measured: 617 nonblank lines (`grep -cv '^\s*$'`), 30581 bytes (`wc -c`). Q6 changes that file, and `dispatch.py context` lists it as MECH. Q9 takes both rows (after Q6 merges), with the same three-number DoD.

R8 (non-blocking, readers). `dispatch.py context --all --owns <the 17 owned files>` against section 3. Answered there, or by a stronger search: every non-archive reader of `assignments.yaml` (11), `golden.json`, `amend-rows.txt` and the register golden. Unanswered, each unchanged as read: `pages_check/pages_check_test.go` (reads `craft-pages.yaml`; it mutates `command_text` step 1 only, line 81), `forge/tests/test_budgets.py` (`mechanisms.json`; synthetic rows), `knowledge/knowledge.go`, `free/run.go` and `free/ask_test.go` (comment mentions of `free.go`, `next.go`, `run_test.go`). `forge/tests/test_score.py` is in Q6's owns only to rerun it, but its readers (`host_adapter/launch_test.go`, `project_test.go`, `forge/baselines/suppress.json`) go unanswered: drop it from owns (a rerun is no write) or answer them. The tool finds 0 readers of `questions-to-person.md` (it matches path shapes); the draft's 11 by id is the stronger search.

R9 (non-blocking, base). The line "branch ref reads 86692e62" is stale: the draft was committed at 3321f727, and HEAD is now 988fb27a. The line also says "Builders branch from origin/main". origin/main lacks 1001 commits of this line (`git log origin/main..HEAD | wc -l`), the onboarding code in `free.go`/`run.go` among them, and COORDINATOR Parallel writers (3) gives pushed main or the accepted-work branch: the Lead's choice. Measured: `state.go`, `save.go`, `next.go`, `entry.go` and `journal/` are identical on both (`git diff HEAD origin/main` 0 lines), and every named test exists on both, so the nodes build from either. Fix: "builders branch from the Lead's base". My F12's "this line" was the ambiguity.

R10 (non-blocking, Q1 tests). Test (4) greps Go source, a pin on script source. Keep it as a DoD line, not a test row. For (3)'s red-before: today `next` on `launched` (`next.go:86`) and `launch` (`free.go:311`) already print the row's exact text, so their red is only the missing row (render fails); the behaviour reds are `entry.go:65` and `state.go:332`. Say so.

## Seam and class notes

Q1 then Q7 on `free.go`, `state.go` and `run_test.go`: one writer at a time. Q1 changes the `fresh` row of `TestWaitStatusRunAreReadOnly`, whose `no` is today `"factory free"` (`run_test.go:794`). Q7's rows go into the same file after it. Q7 (4) uses `TestSaverNamesWhatItCouldNotDo`'s fixture from `save_test.go` (Q8's file) by reading it only. The `ending` closure keeps its order: `again`, `writeOwed`, then `closeEnded`. The lock order stays stages then journal, as `writeOwed` takes them (`free.go:476-481`, `run.go:928`).

## Spot-checks

- One writer: `claim` (`state.go:200-234`) already writes `before` rows in its locked step after `pre`. `claimRows` adds `pre`'s rows there, and no third writer appears. The second `path_end` of the window is accepted: `PathEnd` skips only a fileless end on an ended request (`journal.go:382-385`). The projection ignores it (`commands.go:131`), and no Python reader of `path_end` exists (grep over the repo less specs/archive/logs: journal, collect and free only).
- `PathEnd` returns `""` with no error under a launch, under a printed session (`openRequest` -> "unknown: no session id") and on an ended request, so `closeEnded`'s "none" case holds for each (`journal.go:362-385, 424-427`).
- Test (4)'s fixture on road `led`: `owed` returns none for a stage with `brief` (`run.go:907`), so `writeOwed` does not refuse first. Reproduced by reading.
- C4: `collect refused` in `save_test.go` 0 (control `unknown gap` 1). C6: 43473 bytes, 71 kinds, 368 nonblank. The watch door: 5 non-test hits. Reproduced.
- U3 asks a verdict (`prompt.md:42`), and its card gives a knowledge store (`knowledge_store: ../onboard/knowledge.yaml`), so reads (e) and (f) can fire.

## Trail

Read: the draft whole; review t-10541LOQ; `state.go:130-470`; `free.go:225-488`; `run.go:895-935`; `save.go:145-185, 270-315`; `journal.go:115-200, 240-280, 340-432`; `commands.go:80-145, 325-360`; `adapter.go:354-389`; `entry.go:50-75`; `next.go:70-98`; `ask.go:140-160`; `run_test.go:770-819`; `record_test.go:88-113`; `record.go:62-82`; `journal_test.go:40-75`; `report.md` (grep proven/delivery), `stand.md:17-22`, `questions-to-person.md:17`; U3 `card.yaml`, `prompt.md:42`; `arm.py:752-775`.
Commands (output in short): `git rev-parse HEAD origin/main` -> 3321f727 then 988fb27a / e0075255; `merge-base --is-ancestor` both ways exit 1; `git diff --stat HEAD origin/main -- factory` 29 files; `git diff HEAD origin/main -- state.go save.go next.go entry.go journal | wc -l` 0; named tests on both (10 of 10); `grep -rn "free wait" --include=*.go factory | grep -v _test` 6 lines (5 `factory free wait` + `Usage`); `python -B forge/tools/dispatch.py context --all --owns <17 files>` exit 0, 37 lines (readers as in R8; mechanism: assignments.yaml, craft-pages.yaml, mechanisms.json); mechanisms.json cost rows read by `python3 -c json`; `wc -c` 43473 / 30581; `grep -cv '^\s*$'` 368 / 617; `grep -c '"kind": "'` 71; `grep -c "collect refused"` save_test.go 0, `unknown gap` 1; path_end readers `grep -rln path_end` (journal, collect, free, worklist, binary); `git status --porcelain` before writing: one untracked snapshot (not mine).
