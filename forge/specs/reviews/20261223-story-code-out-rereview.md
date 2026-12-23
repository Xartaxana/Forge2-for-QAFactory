# t-10908IMT: re-review of the fixes to the story code's removal (L-623IMT), head 8fb70d80

**Verdict: fit_with_fixes** (0 blocking, 0 should fix, 1 small; the fix is in a record, not in the code)

## Findings

Small

1. `forge/specs/reviews/20261223-story-code-out-report.md:3, 11, 35, 41` and the first review name 943cbf12 and ae7b6960. After the fold neither is on any branch, so the revert command written there will stop working. Fix: one line at the top of the report: "history folded: the removal is df0f884f, the texts ae41e7ff". Not blocking.

Not a finding, a step still to do: `free/mode.go:13`, `verbs_test.go:158` and `forge/FACTORY.md:309` point to the branch `w/story-flow`. No such branch exists yet, local or in the fetched remotes. Create it when this lands.

## 1. The first review's findings

- 1: fixed: `factory/START.md:26`, names only `factory free start`.
- 2: fixed: `journal/tickets.go:114, 123`, `journal_test.go:448`, `local/caller.go:20`.
- 3: fixed: rows `gate:X1` and `gate:X7` are gone, inside df0f884f; the revert restores them.
- 4: fixed: the comment over `ApprovedDigest` is gone; `store.go:163` and `journal_test.go:119` no longer say "story folder".
- 5: fixed: 51 rows, 57260 bytes, 308 lines, measured again. T1-T5 say 11 lines, which is right. The install row lost "the story records".
- 6: differs, and is right: the fields are cut, not only the words in the row. At ae7b6960 their only use was the blank check in `due.go:114`. Control: the same search at 2e2d66c3 finds `exit_check/result.go:101`.

## 2. The two fields

**No stage or person is told anything different at T1-T5.** `free/run.go::predicate` is the only caller of `ReadGateRules` and takes only `ID` and `Predicate`; the refusal texts stand in `tools/free`, which has no difference between ae7b6960 and this head. The gate tests of `tools/free` pass.

**Upgrade works.** I built this head's package and installed it over 1.0.0, 1.1.0 and ae7b6960, each with an onboarding request open. The table is replaced, the request is listed, and `free next` goes on twice. With an old table planted by hand under the new program, `free next` refuses, exit 1: `unknown field "debt"` (`"implied"` for 1.0.0 and 1.1.0). Install does not leave that state.

## 3. The revert

`git revert df0f884f` on 8fb70d80: no conflict. `go vet ./...` is clean; the five packages pass. Against 2e2d66c3 the result differs only by ae41e7ff's five files and what main brought.

## 4. Texts left

None in `factory/` tells anyone of `factory record`, `factory exit_check` or `--story`. Three hits remain, all tests that such a call is refused or not printed (`project_test.go:231, 323`, `collect_test.go:115`). Control: the same search at 2e2d66c3 gives 76 lines. Outside `factory/`, leaving out specs, archive, logs, measure, the work list and owner words: one hit, a made-up row in `test_budgets.py:452`.

## Role lines

- Tests: fit. "two-line origin" replaces "two-line debt" and guards the same rule.
- DUPLICATION AND CONSISTENCY: none found: grepped `ReadGateRules`, `GateRule`, `.Debt`, `.Door`.
- CODE QUALITY: fit; only removals and wording.
- One road, factory node, VARIETY: fit; no new branch, default or block.
- Architecture: the two fields left together with their one reader.
- Ratchets: no raise seen; there is no CI run, the branch is not pushed.
- class completeness: walked Go fields, data rows, comments, agent texts, mechanism rows, tests, old packages.

## Trail

- Tests on this head: vet; rows, pages_check, journal, local, cmd/factory; `free -run 'Gate|Omi'`: all pass.
- Probe 1: `due.go`, `r.Origin` dropped from the blank check, `TestGateRules`: control pass, outcome: killed.
- Probe 2: `tickets.go`, `--ticket` back to `--story`, `TestTicketNumbersAtLimit`: control pass, outcome: killed.
- Not run: a real request through T2-T4 on two programs; the whole suite (the Lead's run).
- Script: C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10908IMT-1/up2.py

story-code-out: fit_with_fixes -- all six findings are answered; one report still names commits that are on no branch
