# Plan review: emergency stop r4, part B, nodes N2 and N3 (t-10961XKW)

Reviewed: `forge/specs/20261224-emergency-stop-spec-r4-n23.md` at 202313df ("the draft"). Code: `factory/` = c6b645a (`git diff --stat c6b645a -- factory` empty). Paths without a root are under `factory/tools/`.

## Verdict lines

- nodes N2 and N3, the draft as a whole: fit_with_fixes -- 5 major, 6 minor, 0 blockers; every fix is a text edit
- 1, the road of `pastCeilings`: fit -- built on a scratch copy and run: 24 walks with ceilings give the same rows as the walks with none; the unfiltered control fails
- 2, the look in `hand`, the five callers, `errStop`: fit -- traced and run; `next` reads the rows again and prints `view` with the question
- 3, modes and the clock: fit_with_fixes -- the mode table and rows 7, 8, 9, 15 follow from the text; rows 3, 6 and 10 are not stable as written (finding 2)
- 4, readers of the choice: fit_with_fixes -- `ask.go::askingStage` answers wrongly at a ceiling (finding 3), `saidNext` (finding 4); the "stay green" tests stay green
- 5, `table`, `freeData`, `opened.go::Read`: fit -- `assignments` keeps refusing `ceilings`; one decoder (each caller reads the file anew, as today); `Read` keeps rows, count and errors
- 6, order Y, Z1, Z2: fit_with_fixes -- Y and Z1 compile alone as read; Z2 does not compile its tests (finding 1)
- 7, seams with part A: fit_with_fixes -- the clock line makes part A's row 13 unstable (finding 5); START.md, `mechanisms.json`, `status` order are disjoint. No text lacks a word on the flag: T8 stands above the stored question, A's START.md item stands before B's
- 8, `part_ceiling_end`: fit -- one question in plain words, the agent forbidden to answer or to change a number; the gap is in `saidNext` (finding 4)
- 9, readers outside `free`: fit -- the break of `overruled` is real; no other reader breaks
- 10, estimates and rows: fit_with_fixes -- finding 10; no code beyond the behaviour
- tests: fit_with_fixes -- findings 1, 2, 6, 7, 8, 10
- one road: fit -- no language, harness, project or case is named; `comparison` is an existing mode word, any other mode keeps the question
- factory node: fit -- `project differs:`, `free agent:` and the harness answer present; numbers are defaults the person's word replaces
- otherwise: fit_with_fixes -- cases tried: unknown mode (question kept), unknown counter (shown, not compared), `max` as a string in a file (skipped, said, except on a stop: finding 11), unknown row kind (a point), any value of `ceiling` (a stop), a worker's question at a ceiling (finding 3), `nope=ten` (refused)
- VARIETY: fit -- no axis value is read; an unknown stops no stage
- DUPLICATION AND CONSISTENCY: fit -- none found: `rows` and `opened` are split, not copied; grep of the new package-level names over `rows`, `opened`, `free` gave one hit, finding 1
- CODE QUALITY: fit -- `hand` measured 13 of 15 with the look in it (12 without), `lead` 10; no long function prescribed
- class completeness: walked every caller of `refusal`, `lastState`, `mayWrite`, `stopsHere`, `stepOut`, `saidNext`; every state row; all seven stub roads; the `dead_end` readers in `dashboard`; left: `overruled` (L-641XKW, owned)
- probe: none -- a plan gate, no diff

## Findings

Major = fix before the dispatch it names. Minor = same round.

**1. Major, Z2. N3 item 6: `type asking struct` does not compile with the tests.** `free/ask_test.go:61` declares `func asking(t *testing.T, s local.Store, deadFirst bool)` in the same package, and that file is not in Z2's owns. Result: `asking redeclared`, the whole test package fails to build.
Fix: rename the type to `deadAsk` in item 6 (three places: the signature, the type, `asking{kind: "part_dead_end"}`).

**2. Major, Z2. N3 tests 3, 6 (seconds) and 10 (second half): the expected value depends on how fast the machine is.** `(*runner).ceiling` reads the real clock, and the last interval runs to `now`. With 99 s before `next`, a run slower than one second reads 100 and stops; 79 becomes 80 likewise. In row 10, after `go_on` one brief is handed and the next call comes within milliseconds: `used` is 0, below `work_s=1`, so it does not ask again.
Fix, in place of "The clock is set by rows with their own `at`.": "Rows 7, 8, 9, 15 call the counter with `counted.now` set. Rows 3, 6 and 10 go through `next`: the test appends a point row (`{"kind":"point","at":...}`) whose `at` is the wanted number of seconds after the first row of the portion and ahead of the real clock; what follows is negative and counts 0, so the sum is exact." In row 10 add: "a point row 2 s after `go_on` stands before the second `next`".
To cut: row 20 to `| 20 | dropped: L-641XKW | |`.

**3. Major, Z2. N3 item 8 and Readers ("`askingStage` refuses a question there, as today"): the refusal sends a live worker to a wrong door.** An ordinary dead end follows a gate, so no worker is out. A ceiling at a cut hand-out stops with the step in flight, and `part_cut_door` itself says its worker may be alive. That worker runs `free ask` and gets (`ask.go:346`): "the request is dead_end, so no question can be recorded; a new request: factory free start --request-file <file>". The request is not over, and the named door starts another request with a fresh ceiling (Limits (4)).
Fix: add to the list of item 8: "`ask.go::askingStage`: at a `dead_end` row that holds `ceiling` it returns `refusal(row, id)`; every other state keeps its words." Add `free ask` to test 16: refused with the ceiling words, no question file. In Readers replace the quoted sentence with "`askingStage`: item 8". Add `::askingStage` to "Where".

**4. Major, Z2. N3 item 8, `saidNext`: the print gives the agent the person's answer ready to run.** `recorded; factory free resume --task <id> --choice go_on hands it to the stage when it runs again` comes just after the person's words on another question, with nothing saying the choice is theirs. Input: at a ceiling stop the person adds words to question 1. Output: a command that lifts the ceiling, as the way on. This contradicts the text of `part_ceiling_end` and F2.
Fix: "an ordinary dead end keeps its line; at a ceiling the line is `recorded; the request stands at its ceiling and waits for the person's choice: factory free status --task <id> shows the question; the stage gets these words after go_on`". Delete "and names the first choice: ...". Test 16 stays ("the line naming `go_on`"); add "and no `--choice`".

**5. Major, seam, part A's text. Z2 makes X's test row 13 unstable.** `readonly_test.go::TestStatusUnderAStop` wants "exactly the print without the flag" from two `status --task` calls. After Z2 each prints `ceiling: time at work: <n>s of ...` up to `now`; when a second passes between the calls the prints differ. The test is X's file, not in Z2's owns.
Fix, part A row 13: "the request with `--task` stands at a `waiting` row, so nothing in the print moves with the clock". The factory rests there (N3 item 3), and X needs no other change. If X is already built, put `free/readonly_test.go` in Z2's owns for that line.

**6. Minor, Z2. Test 13 puts a function into the package variable `counters`.** Most tests here run in parallel (106 `t.Parallel` calls); a write to a map that others read stops the process.
Fix: "`why` comes from a record with no time in any row (as in row 9); the unknown counter comes from the test's own `free-stages.yaml`. Nothing is put into `counters`."

**7. Minor, Z2. Test 4 names no stub, and the default one cannot do it.** `happy.json` gives each checker one page; the "second checker page" of the probe is checker 2.
Fix: add "stubs: `pages3` (three pages), `question` (answer turn), `planbad` (`retry`)"; in test 17 `handedOnly(t, "free_plan", 0, 0)`; in N2 test 9 "the `stage_start` row holds a `brief`" (without it `refuseRunnerLed` refuses).

**8. Minor, Z2. N3 item 7: joiners unsaid, `doneSteps` untested.** `spent` is joined by `; `; `names` (both texts) and `done` have no joiner. No row fails when `doneSteps` counts a failed plan as done.
Fix: "`names` and `done` are joined by `, `". Test 2: "`Done so far: planning, doing the work`". Test 4, after `retry`: "`Done so far: no step yet`".

**9. Minor, Z2. Texts of N3: section 5 of `forge/FACTORY.md` is described, not written.** The builder would have to compose the owner's document.
Fix, replace the paragraph's description by the text. Item after "**Тупик**": `- **Потолок.** Когда запрос потратил своё время работы или число шагов, он останавливается перед следующим шагом и спрашивает: «дальше / стоп». «Дальше» продолжает с того же места, и счёт начинается заново. Числа в разделе 11.` Row after "Тупик": `| Потолок запроса | Вопрос человеку | Не спрашивают: остановлено и названо | Вопрос сохранён и ждёт утра |`. To cut: "Brief items" to one line, "all settled; 12 differs (N3 item 5)".

**10. Minor. Rows that repeat another, weakest first.**
- N2 row 8 (Z1): byte-order mark and CRLF are proved by row 13 (Y) in the shared `Lines`, and row 6 proves that `ceiling.go` reads through it. Drop.
- N2 row 4: the kept bounds belong in row 3 as two inputs. Merge.
- N2 row 10: "`free next` still refused naming `go_on`" is N3 row 16. Drop the clause, keep the rest.

**11. Minor, Z2. N3 item 5: on a stop the notes are lost.** `ceiling` returns only `err` then, so a person whose mistyped number was skipped sees the question with another number and no reason; `otherwise` promises "holds nothing and is said".
Fix: add to the second bullet: "the notes are not printed on a stop; `free status --task` shows them", and in `otherwise`: "said at the next hand-out and by `free status`".

## Seam and class notes

- `retry` before a ceiling is the one road that needs the filter. Everything `lead` reads again from the file (`leadOn`, `overGate`, `left`, `hand`, `reopened`, `returnKept`, `doubtOnce`, `park`) looks at `gate`, `stage_start`, `gate_return`, `debt`, `doubted`, or at a `waiting` that a ceiling cannot follow without a `resumed`. No other road changes.
- `closeList`: the claim holds; `listClosed` sets `returned`, so neither `handCut` nor `giveBack` hands anything.
- `overruled`: gate of checker 1 with a problem, then `dead_end` with stage `free_check`, no `stage_start` between: line 93 answers true and the gap leaves the page; its `debt` row does not save it, because `holds` finds the text in the gate row. The same with `stopped` in comparison. The one-condition fix in item 13 covers both.
- Outside `free`: `windows` ends the window; `closed`, `state` read the last state row; `row` lists each ceiling stop as a stop with its `why`, as it does an answered dead end; `arm.py` wants `done` or `stopped`. None breaks.
- No input found on which a request passes its ceiling at a hand-out without a stop, or stands at one with no way on.

## Buildable without a question

- N2 items 1, 2, 3, 4, 5, 6: yes.
- N2 tests 1, 2, 3, 5, 6, 7, 11, 12, 13, 14: yes. 9: after finding 7. 4, 8, 10: after finding 10.
- N3 items 1, 2, 3, 4, 9, 10, 11, 12: yes. 5: after 11. 6: after 1. 7: after 8. 8: after 3 and 4. 13: nothing to build.
- N3 tests 1, 5, 7, 8, 9, 11, 12, 14, 15, 18, 19: yes (12: `setupAs` with another first row for "no `start` row"). 2: after 8. 3, 6, 10: after 2. 4, 17: after 7. 13: after 6. 16: after 3 and 4. 20: dropped.

By hand: row 7 = 60 + 60 = 120, twice; an open `waiting` adds 0. Row 15 = 14399, 14400, 14400, 14400; 2 x 14400 = 28800 >= 20100; 14400 >= 7200. Row 8 = 0. Row 9: the interval over an untimed `waiting` counts 0, with an untimed `resumed` too. Row 3: 99 < 100, 100 and 101 stop, given finding 2.

## Spot-checks

- Scratch copy with a minimal look, filter, `deadEnd` and choices (steps only): stubs `happy`, `pages3`, `planbad`, `question`, `nowork`, `finalask`, `answer`, and `happy` with silent stages; ceilings 1, 2, 3; `go_on` at every stop, `retry` at the first ordinary dead end. Kinds, stages, groups, pages, attempts, `returned`, `cut`, answers, brief names and the last `why` equal the walk with no ceiling in all 24. Night mode: question, `go_on`, `done`. Control, filter off: `planbad` and silent `happy` differ.
- On that copy, no ceiling set, `ok factory/tools/free 31.354s`: the "stay green" list holds with the changed `refusal`, `offeredAt`, `deadEnd`. Not covered there: the new `timing` and `saidNext`; `TestTimingUnknown` uses only `waiting` and stays by reading.
- `gocognit` v1.3.0 on the copy: `said` 14, `hand` 13, `lead` 10.
- Verb tests read: `free ceiling` is in `Usage` from Z1, so `TestNamedVerbsAreShipped` accepts START.md and the rows.
- `"choice"` in `dashboard`, `collect`, `journal`: 0 hits; control `"waiting"`: hits in `dashboard`, `journal`.
- The clause of RULES.md, the `questions_max` row of FACTORY.md section 11 and the `craft-pages.yaml` step stand as quoted.

## Trail

Read whole: the draft, the brief; `free/next.go`, `run.go`, `state.go`, `free.go`, `entry.go`, `changes.go`, `feed.go`, `mode.go`, `stub_test.go`; `rows/rows.go`, `free_stages.go`, `free_stages_test.go`, `assignments.go`, `brief.go`, `brief_test.go`; `opened/opened.go`; `local/json.go`, `package_data.go`; `cmd/factory/verbs_test.go`; `free-stages.yaml`; `common.command_text`. In part: r3 (sections 1, 2, 5, 6, 9 to 12), part A (sections 1, 2 item 7, 3, 4), the probe (plan, execute, checker), digests (list C by grep), `factory/RULES.md` (by grep: Universality, Refusals; not whole), `free/ask.go` (25 to 713), `next_test.go`, `run_test.go`, `state_test.go`, `ask_test.go`, `dashboard/factory.go`, `capture.go`, `archive.go`, `testing.go`, `assignments.yaml`, `forge/FACTORY.md` sections 5 and 11, `arm.py`. Not read: the intent plan.
Run in the repository: one narrow test set (`TestTimingUnknown|TestStatusWritesNothing|TestCutStep|TestRunnerLed|TestResumeRefusals|TestStopAtEvery`): ok. Run on the scratch copy (`scratchpad/t-10961XKW-1`): the walks, and once the whole `./tools/free` package, wider than the dispatch allows. `forge/tools/universality.py` did not judge here (python 3.13, wants 3.12). A last scratch test for finding 3 did not build; that finding rests on `ask.go::askingStage` as read. Finding 1 rests on the grep hit and Go's one-name rule.
