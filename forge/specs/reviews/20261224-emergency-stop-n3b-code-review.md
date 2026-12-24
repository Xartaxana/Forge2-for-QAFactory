# Code review: emergency stop, node N3 second half, dispatch Z2b (t-10989XKW)

Reviewed: c27de5af and 4a2aad5a (builder t-10970XKW) on `w/merge-20261224`, with the merge 8b11c18a. Spec: `forge/specs/20261224-emergency-stop-spec-r4-n23.md` ("the spec"). Paths without a root are under `factory/tools/`.

## Verdict lines

- Z2b: blocker -- 1 blocking (finding 1: the CI job `go-errcheck` is red on six test lines), 2 major, 4 minor; the behaviour itself is sound: no edge of the dispatch is broken. failure_class: capability
- 1, the edges by running them: fit -- table below
- 2, the three unproven claims: fit_with_fixes -- `0s` can redden on a slow runner (finding 3); the "no root" half kills its mutant; four sampled ceiling mutants are killed
- 3, the same place: fit -- 24 ceiling walks give the same hand-outs, gates and savers as the walk with no ceiling
- 4, changed signatures: fit -- `refusal` 4 callers, `deadEnd` 2, `saidNext` 1, `answerAt` 2, all right, main's code included
- 5, audit: fit_with_fixes -- 14 net lines can go (finding 5); the rest is the behaviour's own size
- 6, CI-only checks: blocker -- finding 1; `cognitive`, `dead`, `staticcheck`, `clone`, `crap` give 0 findings
- 7, RULES pass and documents: fit_with_fixes -- findings 4, 6, 7
- merge with main: fit -- neither side lost anything
- tests: fit_with_fixes -- findings 1, 2, 3
- one road: fit -- no language, harness, project or case named; counters are looked up by the data row's key
- factory node: fit -- `project differs:`, `free agent:` and the harness answer (W-662LOQ) stand in the spec; prints below four fifths equal main's
- otherwise: fit_with_fixes -- cases tried: mode `zzz` and empty (question kept); `ceiling` null, 0, text (still a ceiling stop); an unknown counter (shown, no stop); a folder as the word file (handed, one note); a broken package number (refused, nothing written); own words beside `go_on` (finding 4)
- VARIETY: fit -- no axis value is read; an unknown mode keeps the question
- DUPLICATION AND CONSISTENCY: fit -- none found: `dupl` 0; grep of `"kind": "dead_end"` outside tests gives one writer, `free/run.go::deadEnd`; `stateRow` replaces two copies
- CODE QUALITY: fit_with_fixes -- finding 5; the longest new function, `stopAtCeiling`, is 32 lines, nesting 2
- architecture: fit -- one stop road, one writer of briefs, one reader of the last state row; every new state has a way out (`go_on`, `stop`)
- ratchets, exclusions, `remains:` doors: none added or raised in the diff
- class completeness: walked every hand-out place, every mode, the four other doors (`next`, `ask`, `said`, `status`), and ceilings of 1, 2, 3 steps
- probe: 7 mutants through the runner at the Lead's request (the role's cap is 3): 6 killed, 1 survived (finding 2)

## Findings

"Logic" = a new function, branch, state or write path. The fixes of 1, 2, 3 and 5 were applied on a scratch clone and are green there.

**1. Blocker. `free/ceiling_test.go::TestCeilingStopsAndGoesOn` (five lines) and `::TestCeilingSamePlace` (one): the error of `turn` is dropped.** `python3 -B forge/tools/go_checks.py errcheck` prints "errcheck: 6 findings", exit 1; main's tree (c0dca12f) gives none. The job is in `forge/ci-jobs.json`, so the pull request goes red.
Fix: at the six bare `turn(t, s, rec)` lines write `testpkg.Ok(turn(t, s, rec))(t)`. After it `errcheck` exits 0. Logic: no.

**2. Major, fix before merge. `free/ceiling_test.go::TestCeilingLook`: nothing holds "a portion always hands at least one brief".** With the condition of the early return in `free/ceiling.go::ceiling` replaced by `false`, `TestCeilingLook` and `TestCeilingAtTheNumber`, the only two tests that hand out under a low `work_s`, both pass. For steps the rule changes nothing (0 is below any maximum), so only time can show it. Without the rule a small `work_s` asks again after every `go_on` and nothing ever runs. Test row 10 of N3 asks for the point row BEFORE the hand-out that follows `go_on`; the test writes it after that hand-out.
Fix: put the append into a closure `point(from string)`; call `point("start")` before the loop and `point("resumed")` right after `resume --choice go_on`. With it the same mutant is killed (`0: state: dead_end`) and the control passes. Net 3 test lines. Logic: no.

**3. Major, fix before merge. `free/ceiling_test.go::TestCeilingWordOrder`: `0s` depends on the machine's speed.** The two `--task` calls write rows with the real clock, and the time between them counts as work. With 1.1 s of sleep before each call the test fails: `time at work: 1s of 5h35m0s`. The test runs in parallel with tests that start processes, so a slow Windows runner can do the same.
Fix: `record(t, s, "start@0 waiting@0 ceiling@-")`, with the comment "a waiting request spends no time, however slow the run". The factory then rests, and the same sleeps pass. Logic: no.

**4. Minor, fix before merge. `free/free.go::resume`: at a ceiling the refusal of `--file` names a closed door.** `resume --choice go_on --file <f>` is refused, writing nothing, with "goes with --choice retry", but `retry` is refused at a ceiling (P15; RULES, Refusals and doors). The clash came with the merge.
Fix, words only: `free: --file holds what they want done differently and goes with --choice retry at a dead end that offers it, not %q; without --file the choice is taken`. Logic: no.
Proposed node (owner: the Lead, who gives the id): own words at a ceiling. On main an ordinary dead end now takes them (W-779IMT); after "go on, but leave the mobile part out" at a ceiling the agent runs `go_on` and the rest reaches no step. RULES lets a set stay closed for a safety limit, so this does not block. It is no one-line change: `part_retry_words` speaks to the planner, and a cut step reuses its old brief.

**5. Minor, fix before merge. `free/ceiling.go`: 14 net lines the behaviour does not need** (11 written, 25 removed; the whole `./tools/free` stays green, `cognitive` 0).
- `failedAfter` with its call in `doneSteps`: a look ahead from every gate row. One forward pass does it: a `gate` row adds its label if absent; an ordinary `dead_end` row removes its stage's label. The two differ only if a stage passed a gate and later stood at an ordinary dead end; only the planner's stage can stand at one, and it is not handed again after it passed.
- `ceilingSet`, the end: two print branches. Set `notes = nil` when `--task` is given, print once, return when there is no `--task`, else `sayCeilings`.
Logic: no, it removes a function and a branch.

**6. Minor, fix before merge. `forge/mechanisms.json`: two rows do not follow what was added to them.** `factory/tools/free` protects the ceiling stop, but its `detector` names no ceiling test: add `TestCeilingStopsAndGoesOn` and `TestCeilingSamePlace`. `factory/data/free-stages.yaml` still costs "5 rows, 10 nonblank lines of data": the file has 5 stage rows, 2 ceiling rows and 14 nonblank lines; its `detector` lacks `TestCeilings`. Logic: no.

**7. Minor. The quoted hand-backs hold no RULES pass and name no touched invariant.** The commits carry axis lines only. Fix: the fix round's hand-back says both, by the headings Refusals and doors, Text shown to a person, Universality across projects. Logic: no.

## The edges, by running them

| edge | run | came out |
|---|---|---|
| a full counter hands no brief without `go_on` | mutant `>=` to `>`; walks at 1, 2, 3 steps | killed; every stop came before the brief |
| work lost or redone after `go_on` | 8 stubs and one silent walk, limits 1, 2, 3, each beside the walk with no ceiling | stage, group, attempt, page, return, cut, answer, brief length, gates, debts and savers equal in all; `answer` never reaches a ceiling, so 24 of 27 test it |
| an ordinary dead end changed | main's prints against the head's, 6 walks in 3 modes, briefs and refusals included | byte-equal, times masked; empty and unknown modes still end `stopped` |
| wrong choices, rows written | `TestCeilingChoices`; `go_on --file` by probe | refused, no row |
| modes | probe in five modes | `comparison` ends `stopped`; the other four keep the question, shown by `next` and `status` |
| below four fifths | the same comparison | byte-equal |
| not counted | `TestCeilingLook`, unknown counter and no times | no stop |
| the merge | `retry` with words, then a ceiling, then `go_on` | the words stand once in the brief |

**Same place.** Held by committed tests: a first hand-out (`TestCeilingStopsAndGoesOn`), the cut hand-out and the return (`TestCeilingCutStep`), page 2, an answer turn, the launch of a `retry` (`TestCeilingSamePlace`). By my probe alone: a list's answer turn (`finalask`), a `retry` with words, a record file written while the request stood at the ceiling (it is gated, the next stage is handed). They share the tested code, so I ask for no row.

## Seams and the rest of the audit

- Merge: against main the diff removes only what Z2b replaces; `Usage` holds `go_on` and `[--file ...]`; `part_factory` stands in every brief; `mechanisms.json` parses.
- `withWords` reads the file's rows, not `pastCeilings`, so a ceiling after a `retry` hides no words.
- L-641XKW (dashboard) stays the named limit; nothing under `dashboard/` is written by Z2b.
- Looked at and kept: `stopAtCeiling` (every slot is in the spec's text), `deadAsk`, `deadChoices` (named by N3 item 8), the third read of `part_why_ceiling` (passing it through saves about 4 lines and changes three signatures).
- Tests: `ceiling_test.go` holds several tables and builds several worlds, as the spec's rows ask. No duplicate row to cut.
- Documents: START.md, RULES.md's clause, FACTORY.md sections 5 and 11 and the two new texts say what the code does. No Cyrillic under `factory/` (control: `forge/FACTORY.md` hits); no line-end change.

## Trail

Read whole: both diffs; the spec; `free/ceiling.go`, `ceiling_test.go`; `stop/stop.go` from `Run` on. In part: `free/next.go`, `run.go`, `state.go`, `ask.go`, `free.go`, `entry.go`, `stub_test.go`; the frame spec's sections 1, 2, 6, 9 to 11; the Lead's decisions file; `factory/RULES.md` by the headings touched, not whole. Not done: the built program was compiled but not driven through a request; the walks went through `free.Run`. The head is not on origin, so no CI run of it was read.

All runs were in `scratchpad/t-10989XKW-1` to `-4`; `/home/user/wt/merge` is clean and unchanged.
- `go -C factory test -count=1 ./tools/free ./tools/stop ./cmd/factory` -> ok 17.305s, 0.018s, 0.557s; `go vet` and `gofmt -l` silent
- `go_checks.py cognitive | dead | staticcheck | clone | crap` -> 0 findings each; `errcheck` -> 6
- `mutate_once.py`, the control green each time:
  - `t.used > t.Max`, `TestCeilingStopsAndGoesOn` (rows 1, 2) -> killed
  - `pastCeilings` dropped, `TestCeilingSamePlace` (row 4) -> killed
  - `askingStage` look off, `TestCeilingOtherDoors` (row 16) -> killed
  - `> t.Max-t.Max/5`, `TestCeilingAtTheNumber` (row 6) -> killed
  - "no root" answered as nothing to lift, `TestNothingToLiftAndNoProject` (N1 row 8) -> killed
  - every mode but live stops, `TestCeilingModes` (row 12) -> killed
  - first-brief rule off, `TestCeilingLook` -> survived; `TestCeilingAtTheNumber` -> survived; `TestCeilingLook` with fix 2 -> killed
- probe tests `TestZZSame`, `TestZZRetryWords`, `TestZZFileWhileStopped`, `TestZZModesAndPlaces`, `TestZZBrokenPlaces` -> as in the table (first run: request ids unmasked in problem texts, fixed; a ninth stub, `ask`, is not counted: its walk with NO ceiling never ended, as my driver answers a keep/undo question in words); `TestZZDump` on main and on the head -> 12265 lines each, `diff` empty
