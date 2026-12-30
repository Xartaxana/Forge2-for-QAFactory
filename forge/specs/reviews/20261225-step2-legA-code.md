reviewed:e2baf26b
verdict: fit_with_fixes

Task t-11018EEQ, critic. Diff 315c64da..e2baf26b (story flow step 2, leg A). No defect found in the shipped behaviour of the table or the check. Findings: 0 blocking, 3 major (tests that prove less than they did, or less than the spec asks), 5 minor. All belong in one fix round, before leg B builds on these files.

## Findings

1. **Major, does not block. `exit_check/predicates_test.go::TestLeavesFilled`: four checks with a live subject were dropped.** The old `TestRowOrEmpty` had the rows "explicit", "wrong empty", "stale", "no resurrection". The new table has none of them. In `leavesFilled` and `Check` these mutants survive all five packages:
   - `counts[section] == 0 || empty[section]`: a declared empty word never pays, so an honest stage with `no_understanding` would be refused
   - the `EmptyAllowed` call dropped
   - `Story.Rows` in place of `Live("")`: a withdrawn row pays the debt

   The five `gate:G1`..`gate:G5` rows of `forge/mechanisms.json` say the exit tests "accept a declared empty outcome"; no test does.
   Fix: add four rows at stage `sources`, gate G1, with `sources` and `requirements` filled:
   - `understanding` only as `emptyItem(..., "no_understanding")` -> met
   - the same with the word `no_questions` -> refused, `understanding`
   - an `understanding` row with `State: "stale"` -> refused
   - a live `U` plus a stale `U2` with `Supersedes: "U"` -> refused

   Either assert that no `Debts[].What` holds `private`, as the old test did, or drop the fixture text "private material", which nothing reads now.

2. **Major, does not block. `exit_check/story_rules.go::sees`: its group branch has no killing test.** These survive: `sees` always true; `sees` without `row.Group == ""`; `coverage` (trace.go) put back to `row.Group != r.Group`. Group debts hold only because `leavesFilled` compares the group itself. Every later predicate reads `Input.Rows`, which only `sees` guards. `TestRedsSeesBothGroups` covers `priorResults`, not `coverage`.
   Fix: one test through `Check`. Rows: a requirement `R`; check `CHK-1` at `plan`, no group; check `CHK-2` at `tests`, group 2; both with `requirement` R and `then` ["a"]; cases `CAS-1` -> CHK-1 and `CAS-2` -> CHK-2, both at `tests`, group 1.
   - at `tests`, group 1, the diagnostics are exactly `CAS-2`
   - at `reds`, no group, exactly `CHK-1.1`, `CHK-2.1`

3. **Major, does not block. `exit_check/check.go::apply`: the branch `if unknown != ""` is untested.** With it removed, a predicate that answers "I cannot tell" is met, and all tests pass. This is edge 4's invariant. The present unknown cases (no rows, T4, unknown stage) go by other branches.
   Fix: in the test set `predicates["probe"]` to a function returning `nil, "cannot tell", nil` (delete it after); call `Check` with one rule `{ID: "P", Predicate: "probe"}` at `report`; want verdict `unknown` and one unknown of rule `P`.

   I ran the tests of findings 1 to 3 as one scratch test: green on e2baf26b, and it kills all seven survivors.

4. **Minor. `exit_check/check.go::Check` and `Input`: a part of N1 is missing.** S2 N1 says that until C7 and C8 `NoChange` says "not compared" and `Hash` answers an error. Here both are zero. The report hands this to every caller, so a forgetful caller gives a predicate "no changes, no reason", or a nil call that panics.
   Fix: in `Check`, beside the line that fills `Rows`: if `Changed` is nil and `NoChange` is "", set `NoChange = "not compared"`; if `Hash` is nil, set a function returning an error with the same words. Say so in the field comments.

5. **Minor. `data/record-schema.yaml`: readers that do not read.** S1-6 and Q20 give a field that is no reference `["record"]`. `exit_check` has no reader of `findings`, nor of `expectations.kind` (grep of its Go files: no "findings"; positive control: "variant" and "requirement" are found). X7, the declared reader of findings, left in this diff.
   Fix: `findings.outcome`, `findings.why`, `expectations.kind` -> `["record"]`; drop `exit_check` from `findings.about` and `findings.attempts`. Keep it on `variant`, `then` and `results.result`, which `trace.go` reads.

6. **Minor. `pages_check/due.go::checkGateRows`: the refusal says the wrong rule.** With no S2.1 row it prints "need exactly one S2.1 rule at exit, found 0", while two or more are right. `TestGateRules` pins the wrong sentence.
   Fix: for a predicate outside `FreeForms` print "need at least one %s rule at %s, found 0"; change the expected text of the row "no row for a story pair". The free forms' text stays.

7. **Minor. `forge/FACTORY.md`, the paragraph on routes, still calls a route a row of `routes.yaml`.** The file is gone.
   Fix: name the `runs_on` words of `stages.yaml`. The file is outside the builder's owns: the Lead adds it to the fix round.

8. **Minor. The report and the commits name no AR invariant.** The diff touches AR-18 (the one exit output) and AR-1 (variety is rows).
   Fix: name both in the fix commit.

## The eleven edges

1. Correct. An empty list before the last stage and an absent key on the last are refused; `Check` tests nil. Mutants killed: 3.
2. Correct. All listed cells are refused with file, row, field and word; I also ran an empty `runs_on`, two ids in `exit`, and an absent `critic`. One text is loose: a bad word in row 1 itself reads "outside the first row's list". The free table prints the same, and its texts are frozen here, so it stays.
3. Correct. Killed: no dotted rows, prefix without the dot, any `when`. A T predicate still needs exactly one row.
4. Correct in code; one branch untested (finding 3).
5. Correct in code; tests are weak (finding 2).
6. Correct; killed.
7. Correct. Add, Revise and the load all go through `fields.go::body`; the mutant dropping the requirement is killed.
8. Correct; the mutant "last stage of the route" is killed by two tests.
9. Correct; `TestUnreadableChange` takes the kind and refuses an unknown one.
10. Correct; T4 on `reds` gives both findings.
11. Correct. No verb, usage or stop row of `exit_check` is left.

## Rulings

- Q34: not done and named. The reason holds: `cmd/factory/tickets_test.go`, outside owns, calls `Init`. Leg B owes it, with that file in its owns.
- Q35: done, the id as given. It cannot collide with the free request's own lock, `free-<id>-rows`.
- Q41: done. `cellProblem` and `routeWordProblem` serve both tables.

## The builder's choices

1. A repeated `runs_on` word is taken once: correct; the free table accepts it too.
2. An `exit` with only dotted rows is accepted: correct by the family rule; no gate is skipped.
3. A row whose `checks` no code judges is a named unknown: correct, never met.
4. `TestShippedVerbsAreNamed` skips `exit_check` strings: acceptable. Fewer texts can name a verb, so the test gets stricter. Leg B must remove the skip with the allow row.
5. The sha256 pin removed: correct; it pinned bytes this leg must change, and `TestLoadShippedStory` checks the content.
6. No `delivery` row in `TestEveryFieldIsKept`: correct by Q1.

## Lines asked for

- items 1 to 6, Q35, Q41: fit_with_fixes -- findings 1 to 8
- tests: fit_with_fixes -- findings 1 to 3. Other removals lost nothing: `contract_test.go`'s absent table is held by `TestMissingTables`, its partial tables by `TestGateRules`; `Unreadable`, `ExitCode`, the JSON print and the old verb are gone. No row to cut. The report admits there was no red-before run; the mutants here stand in for it.
- free request unchanged: fit -- the claim holds. `freeRowProblem` runs the same five cases, then the same three steps, with the same order and texts as at 315c64da. Nothing under `tools/free` changed and its tests pass. T1 to T5 lost only `implied`.
- one road: fit -- no language, project or case reaches the mechanism.
- DUPLICATION AND CONSISTENCY: fit -- no unreasoned second way in this diff. The two table readers are ruled (F2, Q33 row 7). The one second reader of a gate id, `free/run.go::predicate`, is leg B's by spec.
- CODE QUALITY: fit -- no function over 60 lines or 3 levels; finding 6 is the one untrue sentence.
- factory node answers: fit -- they stand in the parts (S1 section 10, S2 section 6); the code reads no harness or profile.
- otherwise: fit -- tried `exit` G9, `critic` report, `stop` approve, route words `Story` and `other`, an unjudged predicate, an undeclared empty kind. Each is refused or a named unknown; none passes.
- VARIETY: fit -- an unknown never becomes met and stops no stage in silence.
- ratchets: no raised row found; size and universality end clean. The three `default:` lines name `entry:team_rules` in the schema's word lists and are not this diff's.
- class completeness: axes walked -- group, live or stale, empty or filled, nil or empty list, id prefix; neighbours -- `priorResults`, `coverage`, the index, the free table.

## What the later legs must know

- **Two groups and empty words.** I ran it: after group 1 writes `runs: no_runs`, group 2's `no_runs` is refused with "revise the empty outcome or stale the existing rows first", which points the executor at group 1's row. The fix is planned for step 3 (`history.go::liveSet`). Until then a two-group story with an empty section cannot close: leg B must not test or try one, or the key gains the group earlier.
- **A family can mix.** A row `T4.1` with `S2.1` is accepted beside T4. `free/run.go` must split a family by predicate, never by its first row; `Check` given T4 answers unknown.
- **T4's `debt` and `door` are no longer checked** (by spec), while the story's report brief prints them. S1-5 should refuse an empty slot.
- `Routes` accepts T1 on a middle stage; only the package walk refuses it. At run time `Check` answers unknown, never met.
- `Check` fills `Rows` and overwrites the caller's. At a grouped stage pass the group: with "" every required section is a debt.
- Diagnostics never change the verdict; met can carry them.

## Trail

- Read: the dispatch and report files; seams sections 3, 4, 9, 11; S1-1, S1-2, S1-6 (its line on readers); S2 N1, the verb, N3, section 4; the whole diff; `rows.go`, `free_stages.go`, `due.go`, `exit_check/*.go`, `record/story.go`; the functions concerned of `record/history.go`, `free/run.go`, `free/state.go`.
- DoD on e2baf26b, clean tree, `-count=1`: `ok` for rows, pages_check, exit_check, record, cmd/factory, free (17.0 s). `go vet` prints nothing.
- probe: `mutate_once.py` answered `outcome: invalid` (it needs a git tree; a hook refused my `git add -A` for a scratch repository, and I made none). The mutants ran instead with `go test -overlay` over a plain copy, no source file edited, over rows, pages_check, exit_check, record and cmd/factory. Unmutated control green before and after each series.
- Dispatch's four: empty `required` on a middle stage -- killed by `TestLoadRefusesBrokenStory`; `sees` with another group's row -- **survived** alone, killed by `TestLeavesFilled` only together with the group test of `leavesFilled` removed; met with an unknown -- killed by `TestLeavesFilled` (the count), **survived** at `apply`; family without dotted rows -- killed by `TestGateRules`.
- All 28 mutants: 19 killed, 9 survived. Seven survivors are findings 1 to 3. Two are equivalent: the group test of `leavesFilled` alone (`Rows` is already filtered), and one form of "group not required" (`present("")` still refuses; the full form is killed by `TestOneBadRowAndGroups`).
- Scratch probes of ten broken tables and of two groups' empty words, then removed; the copy ends equal to the tree. The builder's tree was not written.
- Not checked: go-crap, go-cognitive, go-errcheck, go-dead, go-windows (CI only; I saw no CI run of this commit).
