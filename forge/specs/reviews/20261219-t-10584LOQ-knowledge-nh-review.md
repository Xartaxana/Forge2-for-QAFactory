# Plan review: knowledge answer rows draft r3, node NH and the A-I round (L-509LOQ; draft t-10584LOQ; critic t-10591LOQ, 19.12.2026)

Draft: `forge/specs/20261219-knowledge-answer-rows-draft.md` r3, commit b922ffae (r2 -> r3: 170 insertions, 152 deletions). Scope from the brief: (1) are A-I applied as critic t-10530LOQ wrote them; (2) NH read as a plan. N1 and N3 stand (Architect ruling) and get no third review.
Overall: blocker, 1 blocking finding (1), failure_class: spec. The fix is one sentence in NH item 1 plus one test row. The Lead decides; the critic proposes.

## Verdict lines
- verdict: blocker
- A (N1 owns `run_test.go`, both pins, KN-2/KN-3, section 3 pinned values): fit -- N1 owns, test line and section 3 "pinned values" carry it; the pins exist (`run_test.go` TestStartRunsStages `!= 2`, KN-3 and KN-4 rows).
- B (N1 appended sentence): fit -- N1 item 4 takes the critic's first option verbatim; the craft line says "the stage it names".
- C (one reader of plan.json): fit -- `Plan.Learned`/`LearnedOK`, `problems` reads `pl.Learned`, the saver `r.plan.Learned`, section 3 "`readPlan` -- N3 (one field)", and an N3 DoD Grep `doc\["learned"\]` = 0.
- D (asker rule): fit -- "the first list of stage asked[n] that cites n" in N1 item 3, N3 item 3, axis 11 and S1; the "asking group's list owns" claim is gone.
- E (`blockAccount` signature): fit -- N3 item 2, section 3.
- F (checker gone `without`): fit -- the N3 edge names it, takes "read, each row judged alone", and names the alternative with its cost.
- G (found row on route `answer`): fit -- the N3 edge carries the exception.
- H (takeover count row): fit -- one row in `TestTakeoverAtAKnowledgeOnlyGate`'s world, no new test.
- I (Q1 and the parity node): fit -- Q1 is marked decided. The owner chose (c) (W-659LOQ), so the parity node of H (b) is moot, and NH carries the led-road fix with an executor (the NH builder). Section 6 item 8 says so.
- NH premise on the code: fit -- every code fact is reproduced (Spot-checks).
- NH predicate (direction of error): blocker -- finding 1. The guard "a `without` claim after the stage's last `stage_start`" is also true for a `without` given at a `waiting` final that then passes T4.
- NH awkward inputs: fit_with_fixes -- finding 2 (half-written or absent save.json), finding 3 (not-saved rows cannot be found by her). Covered and right: another request's answer; `stop` vs `without` (F2, section 6 item 11); no answers at all; a dead final citing an earlier owner's answer; a takeover before and after `saved`.
- NH every road: fit -- launched (`answerAt` -> `launch` -> `entry` -> `afterDeadEnd`), takeover (`afterClaim` -> `carrier` -> `entry(rs[:c])`), led and solo (`next.go::lead` -> `afterDeadEnd` -> `stages`) all reach `goneWithout` -> `stages` past the table -> `saveOnce` -> `done`. `stop` stays on `endRequest` on every road.
- NH `part_without` text vs W-659LOQ: fit -- "it keeps as knowledge the rows written from your answers in this request; what the stages found is not saved" restates (c): "code writes into knowledge the rows that came from her answers of this request, found facts are not saved ... and are named as not saved". The "The factory / You / The result" frame is kept. FACTORY 5 is left to the Lead, as W-659LOQ's `open` asks.
- NH order after N3 and N6: fit -- serial by shared `save.go`, `run.go`, `run_test.go`, `save_test.go`, `assignments.yaml`. N6 (t-10582LOQ, owns read from journal prepare row) shares `assignments.yaml` only with NH. NH needs no `golden.json` (0 hits for the old text). Cross-spec seams are in the Seam notes.
- Tests (Q5) for NH: fit_with_fixes -- four rows at doors, red-before stated for each. The guard row of finding 1 is missing.
- One road: fit -- one predicate read by the saver and `view`; lists and the last stage found by exit predicate (AR-1). No road keeps an error.
- Factory node (`project differs:` / `free agent:`): fit -- NH answers both. The "add by hand" half of the free-agent line is weak until finding 3 is fixed.
- VARIETY: fit -- an unknown stage in a claim is `r.at`'s existing error; an unreadable dead save.json becomes a note, not a block (with finding 2's fix).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- NH reuses `readObject` and `closingFacts`, so there is no second parser. The predicate is a third reading of "which state row a claim answers", beside `next.go::lead` ("the dead end this `resumed` answers is the state row just before it") and `run.go::afterClaim` (`before`). Finding 1's fix should take that one reading. Grepped: `lastKind(rs[:` in the free package, non-test code.
- CODE QUALITY: fit_with_fixes -- plan gate with no code. NH's own size (about 30 lines) is fine. Finding 4: a lying comment outside NH's named functions.
- class completeness: walked the defect surface "which claim makes the final count as dead". Its neighbours: dead_end then without (true, right); waiting then without (true, wrong: finding 1); retry then dead again then without (true, right); a takeover chain (true via `carrier`, right); a hand-edited claim on another stage (the error, right); led `resumed` (same as launched). The save.json input surface: absent, empty, truncated, not an object, `knowledge` not a list, a non-object row (finding 2).
- probe: none -- plan gate, no new behaviour in a diff; findings are backed by code traces.

## Findings
1. NH item 1 (the predicate) and section 1 "Direction of error", NH's line. Blocks. NH defines the dead final as "after its last `stage_start` a claim row (`running` or `resumed`) with `choice` `without` and that `stage`". The final may ask (`ask.go::askingStage` takes any open `stage_start`; NH's own test has "S (answer 4, SaveForm asked)"). A `waiting` row offers `without` (`free.go::offeredAt`).

   Trace (launched; led is the same with `resumed`). The final asks, and the runner parks `waiting` {stage free_final}. She answers `resume --choice without`, and `answerAt` claims `running` {choice without, stage free_final} after `unattended`. The runner's `entry` -> `afterWaiting` sets `r.back`, and `pass` makes no launch, so no `stage_start` is written. `asked` -> `carry` writes the `carried` row. Then `gate` T4 runs over the final's save.json. On a pass, `saveOnce` -> `save`. This path is today's `TestWithoutOnAWaitingLaunchedRequest` (`ask_test.go`), which ends `done`.

   Under NH the predicate is true here. The final's judged found rows are refused "not saved ... the last stage ... was gone without". save.json is read without its path steps. `view` (item 4) prints no `answer` and no `questions_open` for a final that ran and passed its gate. The person loses the answer line of a finished request.

   The draft says "wrong true -> a live final's finds named not saved" is guarded by "the claim row after the stage's last `stage_start`". This input breaks that guard.

   Fix: the claim must answer a `dead_end` of the SaveForm stage. The state row before the `without` claim (`lastKind(rs[:c], stateKinds...)`) must be that stage's `dead_end`. This is the same reading `next.go::lead` and `afterClaim` use, and it holds over a takeover chain through `carrier`. Add one test row to NH: a final `waiting` -> `without` -> T4 passes -> found rows written and `answer:` printed. Red on a build of r3's predicate.
2. NH item 3 and the edge "a half save.json that is not an object". Not blocking; fix in the draft. "absent -> empty, no note; not an object -> one `save_note`" has no reader to tell absent from the rest. `readObject` returns one problem string (`fault`: "is missing"). A builder must either match that wording (RULES Contracts: a detector never reads wording) or add a second read of the file. The half-written file the brief asks about is truncated JSON, so the problem is "is not JSON", not "not an object". An empty file gives "is empty". A save.json that is an object but whose `knowledge` is not a list is read as empty by `list()`: her rows from the final's own question vanish with no line.

   Fix: every `readObject` problem, "is missing" included, gives one `save_note` "... cannot be read, so none of its rows was saved: <problem>". A `knowledge` that is not a list gives the same note. NH's "with no save.json" test row then expects one note.
3. NH item 3's reason text vs S12 and the free-agent line. Not blocking. S12 says the not-saved rows are "named by list and index". The reason text "not saved: <list's stage label> found it, ..." names only the stage. `endNotes` prints only `reason`, and the row's `row` is the index over all lists, not a place in a file. With three found rows in work.json and two in save.json, she gets five identical lines per stage and cannot do "add by hand (`factory knowledge add`)". Fix: the reason names the file, the field and the row's number in it (e.g. "work.json `learned` row 2"), never the text.
4. Owns vs comments (code quality, a lying name). Not blocking. `free.go::resume`'s doc comment says "(`without` on a save_form stage ends it)". It is outside NH's named functions (`answerAt`, `endRequest`, `endRow`) and becomes false. `endRow`'s `done` branch becomes dead once only `stop` reaches it, and NH says "keep the stop alone". Fix: NH's owns add `resume`'s comment, and item 2 says the `done` branch of `endRow` is removed.

## Seam and class notes
- Other drafts own the same functions. `20261219-free-road-safety-draft.md` (a node owning `run.go`, `next.go` `hand`, `state.go` `endNotes`) and `20261219-dashboard-free-cut-draft-b.md` NM (`run.go`, `run_test.go`) are not ordered against NH. The Lead orders them when dispatching (S6 holds only inside this spec).
- N3 -> NH seam: NH must keep N3's list order (plan, work, check groups, save) and N1's owner function. Only "the last list" gains the dead save.json under the predicate.
- Stale base: no `origin/main` ref in this clone (`git rev-parse origin/main` fails), so it is not measured.

## Spot-checks
- `ended` has one caller, `free.go::answerAt` (`!ended(s, stage)`). `afterDeadEnd` has callers `run.go::entry` and `next.go::lead`. `goneWithout` errs "free: only a checker is gone without" when `k < 1`. `lead` -> `afterDeadEnd` -> `r.stages(from)`. `stages` runs `saveOnce` then `done` after the table. `planBefore` reads the plan when `from.idx > 0`.
- `endRequest` -> `closeEnded` writes the note "the request ended before its savers" (pinned in `TestEndingBeforeTheSavers`, row `{free_final, without, done}`).
- `view` reads save.json for `answer` and `questions_open` and calls `leftNotes` when `doc == nil`. `existingNotes` falls to work.json when save.json has no `existing`.
- `part_without` `free_final` text: Grep case-insensitive `nothing is saved as knowledge` over `factory/`: 1 hit (`assignments.yaml`). Positive control `Go on without this checker`: 1. golden.json: 0. This confirms the draft's count.
- `TestStartRunsStages` pins `knowledge_written` count 2. `TestEndPrintAndSaversRunOnce` hand-writes KN-3 and KN-4. Both match finding A's fix.
- route `work_checked` requires `actions` (`gates.go` "route %s needs `actions`"), so `planSteps` is not empty on the only route with a final.
- W-659LOQ (`owner-words.yaml`): words "Ок, (в) код дописывает в знания"; `open` names "after N1 and N3; the led road's error ... fixed in the same node; the `without` text ... and FACTORY 5's line change with it". NH meets each clause.

## Trail
- Read: brief `pk-1/cr-509.brief.md`; draft r3 whole; re-review t-10530LOQ whole; ruling `architect-queue-2.md` section L-509LOQ; W-659LOQ row; journal prepare row of t-10582LOQ (owns).
- Code read: `free.go` 370-499 (`offeredAt`, `resume`, `unattendedFirst`, `endRow`, `answerAt`, `endRequest`); `state.go` 34, 383-600 (`ended`, `view`, `endNotes`, `leftNotes`, `existingNotes`); `run.go` 160-235, 273-380, 465-545, 575-640 (`stages`, `saveOnce`, `entry`, `afterClaim`, `afterWaiting`, `takeover`, `afterDeadEnd`, `goneWithout`, `stage`, `pass`); `next.go` 60-148 (`lead`, `leadOn`); `save.go` 17-224, 306-331; `ask.go` 95-110, 223-243, 281-290, 366-420; `gates.go` 115-150; `record.go::fault`; `run_test.go` 753-789; `ask_test.go` 296-311; `free-stages.yaml`; `assignments.yaml` `part_without` rows.
- Commands: `git diff 0d8c46da..b922ffae --stat` (DoD; the draft file: 170 insertions, 152 deletions); Greps `ended\(s,|goneWithout\(`, `part_without`, `nothing is saved as knowledge` with control, `"without"` in tests, the `KN-3|KN-4` and `knowledge_written` pins, owns lines of the other 20261219 drafts; `git rev-parse origin/main` (no such ref).
- Tree state at start: `git status --porcelain` showed two files modified by other sessions (`package-assembler-draft.md`, the journal). Nothing of this review touches them.
