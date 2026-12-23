# Code review: Testing page, nodes N0 and N1 (t-10901IMT, L-608IMT)

N0 `51bd1ea2`: fit -- a pure move.
N1 `4b27898f`: blocker -- the default tab is blank when the journal is absent or unreadable, and unknown bugs are shown as 0.
failure_class: capability

Diff `98e45cd2..4b27898f`. T = `factory/tools/dashboard/testing.go`. Records were built by hand and read in the HTML of a binary built from `4b27898f`; scripts and clone: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10901IMT-1/` (a.py to g.py).

## Findings

### Blocking

**1. A blank Testing tab when there is no journal (T:162).** `all.Notes, v.Tabs = b.cap.Warnings, []tab{all}`: Go evaluates the right side first, so the tab is copied before its notes are set. Run e.py, no journal file, and again with one broken line: the "All" tab is `<div class="panel"></div>`, empty; "no request journal" stands only under Cost. This is the first thing a person sees in a new project. The report says "the warnings stand instead of counts of 0"; no test looks.
Fix: set `all.Notes` on its own line first. Add one row to the test. Also, when some lines are invalid but requests exist, the warning is not on this tab although its counts are short: start `all.Notes` from the warnings always.

**2. Unknown bugs are shown as 0 (T:183-190, `bugTable`).**
- One request still running, no `save.json` (a.py): card "Bugs of the project 0", table "none recorded".
- `save.json` not JSON, null list, over the bound: the same 0. One readable and one broken request: "1", with no word that the second is unknown.
- Both bug files gone: "0", "none recorded", then "2 more: the file is gone".

The spec's rule is "never 0".
Fix: count the listed requests whose `defects` gave no list. With any, the card says "N, unknown for M requests" (with N = 0: "not recorded") and the table gets the same note. "none recorded" stands only when every list was read and nothing is gone.

### Should fix

**3. A normal state reads as damage.** A running request shows "cannot be read: the file is missing" five times in its row and again in every part. A *finished* request on route `work` shows it for ever: that route has no last stage (`data/free-stages.yaml`), and `gates.go::testingProblems` accepts `tests_product` true there (f.py: state "finished", five such cells). The spec's rule asks for these words, so the Lead decides.
Proposed: a missing `save.json`, `work.json` or `checks/<n>.md` is "not recorded"; "cannot be read" stays for a file that is there. It also removes one of the word comparisons of finding 9.

**4. Bugs in one file under different anchors are lost, and finders are mixed (T:454, 460).** `paths.Place` drops `#...`, and T4 accepts `out/report.md#bug-2` (`gates.go::isFile` uses the same `Place`). d.py: request 1 names `#bug-1..3`, found by checkers 1, 2, 3; request 2 names only `#bug-2`. The page shows 1 bug, "found by checker 1, checker 2, checker 3". a.py: 3 + 3 different anchors give 3 bugs, not 6, each "executor, checker 1".
Fix: the join key is the place plus its anchor. For a file with no anchor the spec's rule stays.

**5. One file, two bugs (T:466, `byFile[p]`).** `out/BUG-1.md` and `Out/bug-1.md` on Windows: 2 bugs. An absolute path with `..` against the relative one: 2 bugs. `paths.Rel` already cleans and `paths.Same` already folds case; the map key goes round both.
Fix: keep `Rel(project, p)` in `bug` and find it with `paths.Same`; the map goes.

**6. A look is hidden (T:380).** `looks` takes a tester's first entry for a target; `free/gates.go::accounted` accepts any. f.py: `{"target":"t1","not_looked":"stand down"}`, then `{"target":"t1","looks":9}`: the gate passes, the page says `-`.
Fix: take the first entry that `journal.Looked` accepts, else the first.

**7. The traffic light can be all green with failed tests (T:304).** b.py: 10000 passed, 2 failed: the red arc is `0.0 100.0`; below 1 test in 2000 it vanishes. The pyramid has the same: a level of 1 test beside 10002 is `width:0.0%`, though that one failed.
Fix: a non-zero part is at least 1.0; `.bar{min-width:14px}` and `min-width:3px` on a segment above 0.

**8. A broken plan list is silent (T:361, 398).** `targets` is `"x"` and a tester names one: the row is "added", and "targets is not a list" is not shown, because `instead` is used only with no rows. `checks: "y"` gives no checker column and no word.
Fix: append `instead` to the notes whenever it is a "cannot be read".

**9. Printed words used as logic, three places** (T:217, 228, 422): `instead == b.t.f("not_recorded")` and `last.why == b.t.f("cannot_read", ...)`. Rewording two labels alike in `dashboard.yaml` changes which file the questions come from.
Fix: `jsonFile` holds the error; `list` returns absent / bad / empty as a value.

**10. Tests leave these doors open.** No row for findings 1, 2, 4, 5, 6. By reading, no row has a null count followed by a number: `known[i] = ok` in place of `known[i] && ok` would show a partial sum as the whole and stay green. The behaviour itself is right (f.py: null, then 4: "not recorded", no picture).
Fix: give the null row of "a count nobody recorded" a second entry with numbers, and add the five rows. Paid for by cutting "save null" or "save a list" (`testing_test.go:138-139`, one branch), and by making the one-element loop at `page_test.go:563` an `if`.

### Small

- 11. A folder, or a file that cannot be opened, is "the file is gone" (T:489). Only `fs.ErrNotExist` is gone.
- 12. A verdict word over 200 characters is cut in its tab and its title is dropped (T:201). The card proposed under (a) keeps it.
- 13. An object where text belongs is shown escaped: `{"k":"a\u0026b\u003cc\u003e"}` (T:104). `fmt.Sprint(x)` replaces five lines, one of them an error branch that cannot be reached: the value came from JSON.
- 14. "1 requests did not test the product".

## Your points (a) to (e): the smallest fix

- (a) `t.Cards` is already drawn in every tab: a verdict card (word, then `why`) and a questions card. The note, `verdict_line` and most of `verdict()` go.
- (b) Wrap both pictures in the existing `.beside`, the bars in a `.wrap` (it has `flex:1 1 300px`): no new CSS.
- (c) `slices.Backward(levels)` in the second loop of `draw`.
- (d) `free/entry.go::firstWords` (on main) already does it, redacting before the cut. Move it beside `journal.StageRows`; no second one.
- (e) Print the line only when the three add up to more than 0, or name only the non-zero ones; that also cures 14.

## Size

455 lines are mostly six real parts; 230 was too low. What can go (estimates, not measured): `verdict()` to a card 8; the marshal branch 6; `labels`, used once, 5; the early return of `testing()` 4; the word comparisons 10; `byLevel` + `levels` + `total` as one slice of levels 12; `defectFile`, `fileGone` and the map, one resolve per defect, 8. About 50 lines before the fixes above add some back. No whole part is without a rule that asks for it. No function is over 60 lines or 3 levels.

## Checked and right

- N0: `NamedBlock` is byte-equal but for its name; `SameTarget`, `Looked`, `AccountEntries`, `StateKinds` have the same bodies, and every call was only renamed. What `free` accepts did not change.
- Cost: base and new binary on copies of story-1b and story-2 give the same Cost section once `rq` is renamed to `by_request`. With 50 requests: no repeated id, every label has its target, three separate groups, each with its own `checked`.
- 30 targets; 0, 1 and 3 checkers; a checker with a broken block (named in a note); an 80-character level; `unit` and `UNIT` apart; null and `[]` for every list; wrong types: right except as listed.
- Counts 2000000000, 1.5, 1e300: shown as written, sums "not recorded". `1e400`: "not JSON".
- U+200B inside a secret, a secret inside an object: `<secret>`. `<script>`, `&`, quotes, `%s`: plain text, no tag in the page.
- BOM: "not JSON", the same answer `free/gates.go::readObject` gives. Duplicate keys: the last wins.
- A junction out of the project: the file is only looked for, nothing of it is read or shown; joined once.
- 50 requests: 3.5 s, 264 KB.

## Verdict lines

- Fit to the spec: blocker -- 1, 2.
- Silent points: fit_with_fixes -- "a warning instead of 0" was the safe choice, but does not work (1).
- Tests (Q5): fit_with_fixes -- 10. Expected values come from the spec; the red-before, by the report, was an assertion, not an import error. Dropped rows were reported honestly.
- Duplication and consistency: fit_with_fixes -- 5 goes round `paths.Same`; `field` repeats `free`'s `obj` in one line, not worth sharing.
- Code quality: fit_with_fixes -- 9, 13.
- Judgment in code, new text for a role (Q11): fit -- none; the page only shows data.
- One road (Q12): fit -- no language, project or case name in a branch; levels and severities as written.
- Factory node: fit -- `project differs`, `free agent` and the spec's harness line are there; the page reads the journal and the record only.
- Architecture and VARIETY (Q10): fit_with_fixes -- nothing blocks a run; the unknown becomes 0 in 2. One reader of the account, both sides use it.
- Siblings (tabs and donut templates): fit -- `by_request` and the token ring unchanged.
- Ratchets: not judged -- the branch is not on origin, so no CI run exists; crap is unproven, as the report says.
- class completeness: axes walked: absent, null, empty, wrong type, huge, encoding, case, path form, link, repeated entry; over the All tab, the request tab, both pictures, Cost. Left to the round: 4, 5, 6 and 11 share one surface, `bugList.add` and `looks`; fix together.

## Probe

probe: none -- three runs of `mutate_once.py` in my clone, all `outcome: invalid`: I gave `--package factory/tools/dashboard` where it wants `tools/dashboard`. No mutant was applied, the tree stayed clean, and my cap of three counts invalid runs, so I stopped. Control: `go test ./tools/dashboard -run 'TestTesting|TestPageTabs|TestPageStages'` ok, 2.4 s.
The three mutants for the re-review: `known[i] = known[i] && ok` to `known[i] = ok` (TestTestingRecords; by reading it survives, finding 10); `append(x.requests, id), nil` to `append(x.requests, id), x.finders` (TestTestingRunShapes; by reading it is killed); `len(x.requests) == 1` to `>= 1` (TestTestingCellsAndJoin; by reading it is killed).

## Trail

Read: the spec, the builder's report, the whole diff, `testing.go`, `testing_test.go`, `account.go`, the template in `page.go`; in part `capture.go`, `gates.go`, `state.go`, `paths.go`, `store.go`, `free-stages.yaml`, the briefs in `assignments.yaml`, `entry.go` on main. Run: a.py to f.py (records), g.py (Cost, old against new). The worktree and the runs' folders were only read. Not done: `free`'s tests, a browser, the two pictures at 375 px.
