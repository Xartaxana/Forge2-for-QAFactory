# Review t-10541LOQ: free request quality draft (t-10539LOQ, L-432ROH..L-435ROH) -- plan gate

critic: t-10541LOQ, 19.12.2026. Reviewed: `forge/specs/20261219-free-request-quality-draft.md` at 326935e3 (unchanged at HEAD e8c91a11). Judged under the Lead's calls F1 (a), F2 (a), F3 (a), F4 (b), F5 (a).

## Verdict lines

- Q1: blocker -- the door placed in `where` ends every `wait` on its first poll (F1); the class of the watch-door literal is three sites short (F3).
- Q2: fit_with_fixes -- its test pins a page phrase (F9).
- Q3: fit -- R2 reasoning examples, T1 unchanged, golden `Want` is the existing row; no finding.
- Q4: fit_with_fixes -- "never repeated unchanged" contradicts `stand` page's second attempt and a project's rerun practice (F7).
- Q5: fit_with_fixes -- a second form of the `report` page's split (F5); sign-off against the delivery verdict, and an unconditional ending (F6); test file outside owns (F9).
- Q6: fit_with_fixes -- start load of the front agent not in F4 (F8); a reader of the golden missing (F12).
- Q7: blocker -- the save_note "after the ending row" is refused by `mayWrite`; the placement the spec leaves open decides a race (F2).
- Q8: fit_with_fixes -- the status-print half duplicates an existing row (F9).
- Q9: fit -- premise reproduced (43473 bytes, 71 kinds, 368 nonblank lines).
- Series S: fit_with_fixes -- Q1 has no read; Accept lacks BOOT's 5x ceiling and the free arm on the reads; (f) leaves Q5's sign-off and withdrawal unmeasured (F11).
- Key map: fit_with_fixes -- A50 K1 conversion and A47 K1's A19 / no-package parts have no node and no stated supersession (F4).
- Moved keys: A47 K1 -> status door: the gap is real (`state.go:295-310` returns no door on `launched` + fresh `running`), the node's place is wrong (F1). A50 K1 -> stop/without endings: verified (`gates.go:401-406` refuses a later route with no actions; `free.go:448-487` ends with no `save()`).
- Forks: fit_with_fixes -- consistent with the evidence; F4 omits Q6 (F8).
- Plan gate, edges both worlds: blocker -- the `wait` world of Q1 and the concurrent-retry world of Q7 are not walked (F1, F2).
- Plan gate, meaning of changed fields restated: fit -- no field changes; placeholders `risks`, `why` restated.
- Plan gate, premises: fit -- C2, C3, C6 re-run and reproduced (spot-checks).
- Plan gate, readers: fit_with_fixes -- (F12).
- class completeness: fit_with_fixes -- watch-door literal walked over factory Go and data (F3); journal writers and the stages.jsonl writer walked (F2); craft homes of each habit walked (F5, F7).
- tests: fit_with_fixes -- (F9); every behaviour node has a red-before; Q1 (3) and Q8 reds by mutation are legitimate for unchanged behaviour.
- one road: fit -- no language, project or case leaves a shared mechanism; Q2 reaches story stages through the page; no exclusion row added.
- factory node: fit_with_fixes -- each node carries `project differs:` and `free agent:`; Q4's `n/a` is wrong (F7).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- Q5's split restates `report.md:27-30` (F5); Q7 reuses `closeAnswer`'s call (`save.go:169-176`) and must reuse `runner.story` (`save.go:153-163`), not a second ticket reader; Q1's row is one door, its siblings left (F3).
- CODE QUALITY: none found: plan gate; `answerAt` (`free.go:448-487`, 40 lines) has room for Q7 under the 60-line bound if the placement of F2 stays in the `ending` closure.
- architecture: fit_with_fixes -- no AR-n named (Grep `AR-` 0 in the draft; control: frame spec 16+ hits); touched: AR-11 (start load, Q3-Q6), AR-9 (a refusal names its door, Q1 `agentLed`), AR-14 (one writer: stages.jsonl and the journal, Q7).
- VARIETY: fit -- an unknown road keeps its line (Q1), stop on an unknown road still ends (Q7); item 11 misstates the journal (F12).
- probe: none -- plan gate, no diff.
- failure_class: capability (design of Q1 and Q7).

## Findings

F1 (blocks Q1). `where` is `wait`'s exit test: `free.go:335` returns `view` when `door != ""`; `state.go:292` says so ("the door `wait` returns at once with"). Q1 makes `where` return `part_runner_watch` on `launched` + `running` + not stale. Input: `free wait --task r-1 --cap 600` on a fresh launched request -> returns on the first poll with "state: running / watch it: factory free wait ..." -> the front agent calls `wait` again every second instead of waiting 600 s. Q1's test (1) and the `fresh` row of `run_test.go:803` (cap 1) do not see it. Fix (draft Q1 change and test): leave `where` unchanged; `view` (`state.go:380`) prints the row when the word is `running`, the door empty and the road `launched` -- one print for `status` and `wait` at its cap; add a row: `wait --cap 2` on a fresh launched request returns no earlier than the cap.

F2 (blocks Q7). Q7 writes "after the ending row ... is claimed ... a `save_note`". `appendRow` refuses every write after `stopped`/`done` (`state.go:161-167`, `mayWrite`: "no writer writes after the request ended"). Input: `resume --choice stop` at a dead end on `led` -> `stopped` claimed -> note refused -> test (1) red with no buildable road in the spec. The two roads a builder will take are each a defect: `writeRow` from `free.go` is a second writer of stages.jsonl (`state.go:170`, AR-14); `PathEnd` before the claim, outside the lock, races a `retry` answered at the same instant: `stillAt` refuses the ending, the request runs on, and the runner's `pathLine` finds `Ended` (`save.go:280`) and writes no path line, silently. Fix: the spec names the placement -- the `Ended` read and `PathEnd` inside the `ending` closure after `again` (`free.go:476`, as `writeOwed` does), the note as a `before` row of the same claim -- and what a failed `PathEnd` does there (refuse the ending whole like `writeOwed`, or a claim whose `pre` may add rows), with a test row for it. Also name the window where a stop lands inside a runner's `save()` between `save.go:280` and `collect.Path`: a path file with no `path_end` (pdca R10 asks it said separately).

F3 (fix before Q1 dispatch, class). The watch door is a literal at three more sites: `entry.go:65` ("wait for it: `factory free wait --task %s --cap 600`"), `state.go:332` ("see factory free wait --task %s"), `ask.go:155` ("next: factory free wait --task %s --cap 600 --seen %d"). Q1's test (4) greps `watch it: factory free wait` and passes with all three left. Either they render the row (owns gain `entry.go`, `ask.go`) or the spec says per site why it stays (`--seen` is NQ's own form).

F4 (non-blocking, key map). Grep -i `conver`, `A19`, `no package` in the draft: 0 (control `flow`: 2). The digest's A50 K1 conversion ("has no producer (the build runs no flow)") and A47 K1's "with no executable, A19 ...; with no package, report missing coverage" need a line in "Landed or superseded" with the carrier (free row `FreeLineNoFlow`; plan rev. 7 C7) and what reopens them; A47 K2 "choose listed pages per action" (landed: `free_plan` actions carry `pages`) is also unstated.

F5 (fix before Q5 dispatch, one home). Q5 cites the `report` page and then states its own split "shown with evidence / expected or suspected / planned and not done"; the page's is "proven / reviewed only / not proven" (`report.md:30`) and three outcomes (`report.md:27`). Two forms of one habit; the brief already says "named in the answer as not checked" (step 1) and "said to be unconfirmed" (step 2). Fix: cite only; if "planned and not done" is the new part (pdca R4 "separate plan from done"), it goes to `report.md` like Q2's page edit.

F6 (fix before Q5 dispatch). Request "check the payment fix and say whether it can be released": step 2 keeps "A verdict ... is given once", the new sentence "a sign-off ... is not given here". BOOT's success is "one delivery verdict" (BOOT yardstick); fix: the verdict on the evidence is given, only the authorization stays with whoever signs. "The answer ends with what is left open and the first step" is unconditional, against variety 6 (the request's form first): add "where the request's form leaves room", or put it in the page's default.

F7 (fix before Q4 dispatch). "An attempt that failed is never repeated unchanged" contradicts `stand.md:22` ("A step that fails twice with nothing in its way is inconclusive": the second unchanged run tells a flake) and a project's rerun practice. Fix: "not repeated unchanged in a loop: past the one repeat the `stand` page asks, try another way or put it in not_done"; `project differs:` names a project's rerun practice, not `n/a`.

F8 (fix before Q6 dispatch, F4 scope). Q6 adds about 130 bytes to `command_text`, the front agent's start load (RULES Writing factory code); F4 lists Q3-Q5 and plan rev. 7 C6 covers stage briefs. Name Q6 in F4 so the owner's answer covers it.

F9 (tests). Q2's row pins a page phrase (role text); the copy is `record_test.go:56` (`TestOpenWritesRecord`) and `TestShippedIndex`'s; cut it, S read (e) accepts. Q8's "`status` prints not saved (path)" duplicates `run_test.go:981`; Q8's row goes into `TestSaverNamesWhatItCouldNotDo` (`save_test.go:342`, the same saver world). Q5's record test needs `record_test.go` in its owns (shared with Q2: one writer at a time).

F10 (non-blocking). Build order: "disjoint owns except `assignments.yaml` and `amend-rows.txt` for Q1, Q7" -- Q1 and Q7 share `free.go`; Q7 owns neither named file; Q1 shares `assignments.yaml` with Q3-Q5.

F11 (fix before S). Q1 has no read and no accept line in S. Accept omits BOOT's "over five times its time and cost: not accepted" and "not worse than the free agent on any row": reads (a) and (e) can be read on the free arm's answer. (f) `not exercised` leaves Q5's sign-off and withdrawal unmeasured: proposed node, owner the Lead: a U3 request variant asking a release verdict and a seeded wrong claim, or the Lead's stated acceptance without a run. "(else the text changed nothing: said)" names no decision: keep or revert.

F12 (non-blocking, readers). Missing: `forge/tests/test_score.py:472` reads `register-claude-code.golden` (REG) -- unchanged: it splits the entry line and the command block, not step 6; the callers of `where` (`free.go:335`, `state.go:323`, `state.go:385`) -- F1. Variety item 11 says "no node writes shared data" and "Q7 writes the journal": the journal is shared; restate. Stale base: `base 326935e3 is origin/main: no` (origin/main e0075255 is not an ancestor; 29 factory files differ, `free.go`, `ask.go`, `run.go` among them): builders branch from this line.

## Seam and class notes

Q1 and Q7 both edit `free.go` (`launch`, `answerAt`): one writer at a time. `view` gains a line in Q1 and Q7's note prints through `endNotes`: tests that match whole prints (`run_test.go:795-812`) rerun after each.

## Spot-checks

- C2: `brief.go:126` is the only call of `f.knowledge`, which calls `knowledgePrefix` (`brief.go:346`): every brief carries the prefix. Reproduced.
- C3: `answerAt` claims `stopped`/`done` and prints `view`, no saver. Reproduced.
- C4: Grep `collect refused` in free `*.go`: `save.go:298`, `save.go:345` only; 0 in tests. Reproduced.
- C6: `wc -c` 43473; `grep -c '"kind": "'` 71; `grep -cv '^\s*$'` 368. Reproduced.
- No new gate, hook, store or model call: read per node; Q7 uses the existing journal writer.

## Trail

Read: the draft (whole), digest, cards, pdca spec sections 2-5, `state.go:136-235,260-460`, `free.go:225-320,395-487`, `next.go:78-98`, `save.go` (whole), `run.go:160-240`, `brief.go:110-130`, `prints_test.go`, `save_test.go:336-384`, `record_test.go:86-118`, `brief_test.go:74-101`, `journal.go:356-408`, `commands.go:335-360`, `gates.go:382-407`, `assignments.yaml:76-101,217-226,337-366`, `craft-pages.yaml:16-24`, `report.md:11-32`, `stand.md:22`, BOOT yardstick, RULES start load.
Commands: `grep -rn "free wait" --include=*.go factory` (6 hits non-test: next.go:86, ask.go:155, state.go:332, free.go:27, free.go:311, entry.go:65); `grep -n "where(" factory/tools/free/*.go` (free.go:335, state.go:323, state.go:385); `wc -c`/`grep -c` on assignments.yaml (43473 / 71 / 368); `grep -rln register-claude-code` (test_score.py among them); `git rev-parse` HEAD e8c91a11, origin/main e0075255, `merge-base --is-ancestor` exit 1.
