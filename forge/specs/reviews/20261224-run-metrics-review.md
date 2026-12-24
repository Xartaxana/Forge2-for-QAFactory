# Review: the run metrics of the Testing page (t-10914IMT, L-626IMT)

Reviewed: `git diff w/t-10913IMT 5d29c854`.

verdict: blocker -- 3 blocking findings (1, 2, 3), each a line or two to fix
failure_class: spec

runRates and cards (question 1): fit_with_fixes -- R2 holds as written; a named flaky test can vanish behind "0 %" (1), an unknown `why` counts as a duplicate (4)
part_runs (question 2): blocker -- a later stage and a runner with retries leave it to guess (1, 2)
other readers of the record folder (question 3): fit -- none reacts
size of the code (question 4): fit -- a shorter form saves 4 lines of 67
tests: fit_with_fixes -- `first` <= `ran` has no row (9)
one road: fit -- no runner, language or project named; one row for three stages
factory node: blocker -- no harness answer in the spec or the report (3)
VARIETY: fit -- nothing blocks or asks a person
DUPLICATION AND CONSISTENCY: fit -- none found: grep of `Split(Seq)?(string(`, `ReadBounded`; `StageRows` stops at the first bad line; `Count`, `percent`, `why` reused
CODE QUALITY: fit_with_fixes -- fields nobody reads (4); no function over 60 lines
RATCHET: fit -- no raise; `mechanisms.json` says 61261 bytes, `wc -c` the same
class completeness: walked type, sign, size, encoding, line ends, torn and joined lines, null per field, name spelling, stages at once

## Findings

**1. Blocking. A later stage cannot know `first` and `again`, and its flaky test is then lost (`assignments.yaml`, `part_runs`; `testing.go`, `runRates`).** A line holds no test names, and the row does not say where the earlier runs can be seen. An honest checker writes `first: null`.
Input: the doer's line 10/10/9, then `{"why":"repeat on purpose","ran":10,"first":null,"first_passed":null,"again":10,"both":["a::x"]}`.
Shown: "Flaky evidence rate 0 %, 0 of 10 tests, 1 of 2 launches not counted".
Fix: (a) in the row: "What this request ran before, and with what result, is in the earlier lines and in the files their `run` names". (b) In `runRates` take the names whenever `both` is a list, and add to the divisor only when `first` holds; R2 gets the same clause.

**2. Blocking. Retries inside one launch are not covered (`part_runs`).** Many runners repeat a failed test themselves and report it passed or "flaky". The agent must guess `ran`, `first_passed` and `both`. `test-code.md:36` says fail-then-pass is never a pass.
Fix, one sentence: "A test the runner itself repeated in the launch counts once, by its first try, and stands in `both` when a later try differed."

**3. Blocking (one line). The node has no harness answer.** Nobody says how the line is written on an unknown harness, and it matters:
- An agent with only an edit tool rewrites the file, so of two checkers at once one line can be lost.
- Windows PowerShell 5.1 `>>` writes UTF-16, and its UTF-8 option writes a BOM. Driven: a file with one good line behind a BOM shows "not recorded" on all three cards. `free/ask.go:464` already strips that BOM.

Fix: in the row "append it as UTF-8, never rewrite the file"; in `runRates` trim a leading `\uFEFF`; the harness answer goes in the commit or the report.

**4. Fix before merge. `by` and three of the four words of `why` are read by nobody, and `why` is ambiguous.**
- `by` is `free_check` for both checkers.
- A launch of 3 new tests and 10 old ones after a fix is "first" and "after a change" at once.
- `"why": null` with `again: 10` shows "100 %, 10 of 10 test runs": the row says unknown is null, the card takes it for a duplicate. "Repeat on purpose" with a capital, or "repeat on purpose: flaky?", gives the same.

Fix: drop `by`; replace `why` by `"on_purpose": true | false`; a value that is no boolean does not count for Duplicate. `brief.go` loses the `stage` slot.

**5. Fix before merge. The checker's brief contradicts itself.** `part_runs` allows the file, but the last sentence of `free_check` is later and closed: "You write nothing outside `%(task)s/checks/` but the file of a question for the person".
Fix: there, "but the file of a question for the person and your lines in `%(task)s/runs.jsonl`"; then the clause "this file is yours to add to also where ..." leaves `part_runs`.

**6. Fix before merge. The final suite run is not placed.** Ten tests run, one fixed and run, then the suite whole before handing over: `repeat` gives "47.62 %, 10 of 21 test runs", `repeat on purpose` gives 0 %. The old formula excluded only diagnostic runs and red proofs, so the first is right.
Fix, in the row: "a suite run again to be sure before handing over is not on purpose".

**7. Fix before merge. One test under several names.** `both` of `t.spec.ts > a`, `t.spec.ts: a` and `a` over 3 tests shows "100 %, 3 of 3 tests".
Fix: "`both`: names as the runner prints them".

**8. Fix before merge, or the Lead's word. A request only to write autotests is never shown.** `free_plan` sets `tests_product` false for it, and `testing.go:189` gives such a request no tab.
Fix: a line in the spec's "Not done" saying so, or fill the slot only when the plan's `tests_product` is true. The live proof needs `tests_product` true.

**9. Not blocking. Tests.** By reading, no row has `first` above `ran`, so removing `n <= ran` would stay green. Fix: one number in "torn, impossible and unknown".

## Driven (30 files)

- One test fails by its own fault, fixed, passes: First 0 %, Duplicate 0 %. An existing suite once: 100 %, 0 %. The formulas come out right.
- Over the bound: "cannot be read: work file exceeds read limit". 8000 lines, 1e9, CRLF: counted.
- Above 1e9, negative, fraction, text for a number, torn, array, two lines joined: not counted, and said so. Empty: "not recorded".

## Questions 3 and 4

- `free/changes.go:103` leaves out everything under the work root; gates, `next` and the end open named files only; the cost page reads `stages.jsonl`. A search for `free/`, `ReadBounded`, folder walks finds `testing.go:515` and no other reader.
- A shorter `runRates` I wrote: 67 to 63 nonblank lines, same output. Not worth a round.

## Seam and class notes

- During the review another writer changed the worktree (`free_final`, golden, `mechanisms.json`: uncommitted). Not in this verdict.
- The branch is not on origin (`git ls-remote`), so no CI run. Request: a draft PR before the merge.

## Probe

probe: none -- the named tree became dirty (above); the runner answered `the review tree must be clean`, `outcome: invalid`, three times. The `foreign_write` hook refused a clean checkout elsewhere. To close, on a clean tree: `"repeat on purpose"`, `n <= ran`, `if ok && listed`.

## Trail

Read: spec, report, diff; `testing.go` 70-235, 420-640; `brief.go`, `changes.go`, `journal.go` in part; the free rows; old `metrics/automation.md` A01, A03, A09; `RULES.md` Universality.
Run in the worktree, before it was dirty: `go test ./tools/dashboard -run TestTestingRunMetrics`: ok, 1.548s.
Run in my folder, on a `git archive` copy of 5d29c854: a scratch test building the page over 30 files: ok.
Not checked: the live run; whether the answers' round prints the row again; `tools/free` whole.
