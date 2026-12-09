# Slimming pass 2, passages for part4, part4-2, part4-3 and part7 (P2C) -- designer t-9874JGZ, 09.12.2026; fix round r1 t-9882JGZ

revision r1 (t-9882JGZ): verdict forge/specs/reviews/20261209-slim2-part4-7-review.md, seams forge/specs/20261209-slim2-seams.md (rows naming P2C), D-56HOU; one line per finding or seam in section 8 (Fix log) at the end, as the dispatch asks. The file is the whole current draft.

source: forge/specs/20261209-slimming-pass-2-rulings.md (D-54HOU, D-55HOU; sections 1 and 3 are the source of every New); D-56HOU (seams S1, S4); W-419HOU, W-420HOU, W-401JGZ, W-380 in forge/owner-words.yaml; the seams file rows S1-S6, S8, S11; factory/RULES.md read for the node questions.
handoff: this file, whole. A passage draft, not a card: the Lead applies it after one critic pass as a plan. Passage ids P2C-n. No Old here lies in the files of P2A (frame, RULES, part2b, part3), P2B (part3b, part10) or P2D (part8, part5).
files: `part4` = forge/specs/20261125-forge2-light-factory-spec-part4.md; `part4-2` = forge/specs/20261125-forge2-light-factory-spec-part4-2.md; `part4-3` = forge/specs/20261125-forge2-light-factory-spec-part4-3.md; `part7` = forge/specs/20261126-forge2-light-factory-spec-part7.md.
apply rule: each Old is exact and found once in its file at HEAD (Grep, trail); `New: «»` deletes the Old. P2C-33 is a RANGE: the Old runs from its first anchor through its second, both inclusive, the text between them included (a range keeps a line reference out of this draft: refs.py scans forge/specs). Every Old but P2C-8 and P2C-33 starts inside a line; those two start at column 0, as their Old shows.

## 1. Scope, node questions, invariants

- project differs: as the rulings' head -- n/a for the conductor (package-internal: who classes her words and who asks at a dead end). P2-4 (A22): a slow suite pays more wall time per probe; sharing comes back by a measurement, not before one (P2C-38). P2-3: the drift rows were package-internal (A1 said so); nothing of a project's shape is read by them. D-56HOU: a cap she raises at a cut is project knowledge (`caps`, A10's road), so the next story of that project starts under it.
- free agent: no -- as the rulings' head: a free agent reads her words itself and asks her when stuck; after these passages the cards do the same with one launch kind less, and a dead end is one question to her. D-56HOU's reason: a free agent would simply go on after two cuts, so her number gets a road (A10's) instead of a retry under the same cap.
- variety: none -- the passages remove a launch kind (`conductor`), two data rows and a journal kind (drift), the shared-run reading and two stale field or state names (`reset_timeout_s`, `rolled-back`); no axis value of the frame's section 1 is added or narrowed. `mode: comparison|night` gets one outcome at every dead end (`stopped`, named), no new value.
- `factory/`: no file of `factory/` is touched (spec texts only); RULES.md is P2A's. Invariants of the cards touched, each with its change check in the DoD below: A1 "no launch runs unbounded on any host" (W-223) -- kept, the running launch still meets its own caps at the story cap; A1 "the person's time never cuts a story" -- kept, a `dead_end` wait joins the `stop_wait` intervals (P2C-5); A1 "at most 3 cuts per debt set" -> "at most 2 cuts per debt set before her `dead_end` answer" (P2C-10; seams S4: cuts and breaks share this count, so the 2nd break meets the same question); A1 "a cut loses no written row" -- unchanged; A10 "`caps` is set only from a tool-written answer whose `about` names `knowledge:caps`" -- kept, the cut's `dead_end` question names it (P2C-6, D-56HOU); A22 "no probe writes product source" -- unchanged; A36 "a changed file outside the work root is never left behind by a look" (r3 M3) -- kept, the X3/X5 debt goes to the `dead_end` question.
- checks added or altered: none added. Altered: A1's cut counter -- owner data (code), class safety (the loop bound under W-223's fuse): it ends at the 2nd cut in her `dead_end` question in place of a conductor rung and a 3rd-cut `critical`. A1's cut raise -- owner intent (the person, her number), class presence (data): A10's existing check reads the `about` of the cut's `dead_end` question; no new check (D-56HOU). The question form `dead_end` itself and its full text are C4-1's and C4-3's (P2B's passages, seams S7).
- error direction (an existing role takes the conductor's classing, rulings (a); A10's caps road now reached from the cut's `retry`, D-56HOU): the passages only re-point the executor named in A3, A4 and A1 and let a number she writes on a cut's `retry` reach A10's existing road; the error stays on the safe side -- free words never become `allow`, `accept`, a pass or a waiver; G6.4 and every option read count only a tool-written option; a cap moves only by her number on an answer whose `about` names `knowledge:caps`. Adversarial inputs: "yes, sure" on a `new_requirements` question (classed, never a confirmation: G6.4 reads the option id only); "give it more" at a cut with no number (classed by the performer, no raise: code never guesses, P2C-12; the retry runs under the same cap); "retry, 1800" on a `dead_end` that no cut reached (its `about` names no `knowledge:caps`: A10 refuses the key write, the retry runs under the old cap); no `decisions` row after her free words (FIXES done, judged at the stage's exit, never "open", P2C-19).
- DoD: `python -B forge/tools/refs.py check` green after the apply (with the part4-2 legacy token of section 6 removed in the apply commit); a Grep `conductor` (case-insensitive) over the four files finds only the line under part4-3 `## Fix round r3` (M3); a Grep `drift_read_factor|drift_turns|` + "`drift`" finds none in part4 and part4-3; a Grep `shared run` (case-insensitive) finds none in part4-2; a Grep `rolled-back|reset_timeout_s` finds none in part4-2; a Grep `waits for the night-mode card` finds no line that also holds `dead_end` in part4 and part4-2 (the lines left are A1 Raise, A2-A5, A7, A10, A19's runner question and A36: none a dead end); a Grep `дириж` over the four files finds none (positive control: the same Grep form finds `Ж` in part4).

## 2. Passages

### part4

**P2C-1** part4, section 1 (Twins). Old: «`critical` for a cut;» New: «`dead_end` for a cut (A1, C4-1);»

**P2C-2** part4, section 1 (Owners). Old: «the cut: data, after a 2nd cut judgment (conductor), after a 3rd intent (person).» New: «the cut: data, after a 2nd cut intent (the person, by the `dead_end` question; W-419HOU).»

**P2C-3** part4, A1 amends (P2-3). Old: «`cap_raise`, `drift`, `test_run_start`, `test_run_end`);» New: «`cap_raise`, `test_run_start`, `test_run_end`);»

**P2C-4** part4, A1 Delivers (launch kinds). Old: «`fix_round`, `conductor`, `explore` (A36),» New: «`fix_round`, `explore` (A36),»

**P2C-5** part4, A1 MEASURES (`story_wall_s`). Old: «`at_stop`, and a `critical` or conductor question while every remaining row is `held`)» New: «`at_stop`, a `critical` question while every remaining row is `held`, and a `dead_end` question while the story stands `stopped` on it)»

**P2C-6** part4, A1 State `cut` (the ladder and its mode clause). Old: «2nd cut on the same (rule, row) set -> conductor seam (split a group, narrow sections, ask); 3rd -> `ask.py` form `critical`: what was cut, on what, options "give N more" / "narrow to <ids>" / "skip with a named reason" (-> a `passes` row by `ask.py`); `mode: comparison` -> `stopped`, reason in the report (ruling Ж); `mode: night`: waits for the night-mode card.» New: «2nd cut on the same (rule, row) set -> `run_stage.py` moves to `stopped` with one question of form `dead_end`, its text by code as C4-1 writes it (W-419HOU); options `retry`, `go_on_without` where the debt's rule allows a pass (-> a `passes` row by `ask.py`), `stop`. At a dead end reached by cuts its `about` also names `knowledge:caps`, and `retry` reads: retry, with her words, and with her number if she gives one; a number in her answer sets the cap that cut by A10's road (key `caps`, project knowledge, remembered) and the retry runs under it (D-56HOU). Her free words go verbatim to the stage's performer, which classes them (C4-3 DISAGREEMENT, W-401JGZ). `mode: comparison|night` -> `stopped`, named in the report (D-54HOU).»

**P2C-7** part4, A1 State `cut` (story cap; W-380's cap road). Old: «Story cap at 100 % -> the 2nd rung first (owner W-380): the conductor decides whether the running launch finishes (its own caps still bound it) or stops; the person is asked (`critical`) only when the conductor does not decide.» New: «Story cap at 100 % (W-419HOU, the later word over W-380): the running launch finishes or meets its own caps (the fuse of W-223); no new launch starts; then the `dead_end` question with the story cap named, options: raise it by her number (Raise, below), `stop`; `mode: comparison|night` -> `stopped`, named in the report (D-54HOU).»

**P2C-8** part4, A1 drift signs (P2-3). Old: «- Drift signs (rows `drift_read_factor` 3 = bytes read / context bytes, `drift_turns_without_row` 15, temporary): journal `drift` + note; never a refusal or cut. Dashboard:» New: «- Dashboard:»

**P2C-9** part4, A1 edges (story cap during a test run). Old: «the story cap during a test run -> the conductor decides first (W-380); its stop, or the person's, wins, run `status: cut` (A14);» New: «the story cap during a test run -> the launch and its run go on to their end or their own caps (the run bounded by its `--timeout`, A14), no new launch starts, then the `dead_end` question with the story cap named (options: raise it by her number, `stop`; W-419HOU);»

**P2C-10** part4, A1 edges (counter invariant). Old: «(invariant: at most 3 cuts per debt set and,» New: «(invariant: at most 2 cuts per debt set before her `dead_end` answer and,»

**P2C-11** part4, A1 edges (conductor launch cut). Old: «no endless loop); a conductor launch cut -> 3rd rung directly; an `explore`» New: «no endless loop); an `explore`»

**P2C-12** part4, A1 edges (raise words). Old: «raise words with no number -> conductor classifies (V4), code never guesses.» New: «raise words with no number -> classed by the performer of the asking stage (C4-3 DISAGREEMENT, W-401JGZ), code never guesses.»

**P2C-13** part4, A1 keys K2. Old: «K2 third cut on the same debts -> `critical` question (live) / `stopped` (comparison), night: waits for the night-mode card;» New: «K2 second cut on the same debts -> `dead_end` question, its `about` naming `knowledge:caps` (live), a number in her `retry` answer -> key `caps` set by A10's road and the retry runs under it (D-56HOU) / `stopped`, named in the report (comparison, night);»

**P2C-14** part4, A1 keys K11. Old: «K11 the story cap at 100 % -> the conductor's seam first, `critical` only when it does not decide (W-380);» New: «K11 the story cap at 100 % -> the running launch finishes, no new launch starts, then the `dead_end` question naming the cap, options: raise it by her number, `stop` (W-419HOU);»

**P2C-15** part4, A1 project differs (story cap). Old: «at the story cap the conductor decides first (W-380).» New: «at the story cap the running launch finishes, then her `dead_end` question (W-419HOU).»

**P2C-16** part4, A1 project differs (drift rows, P2-3). Old: «Launch kinds, events, `warn_at`, drift rows, rungs:» New: «Launch kinds, events, `warn_at`, rungs:»

**P2C-17** part4, A1 free agent. Old: «the 3rd rung asks what a free agent would not, only when the conductor does not decide (W-380);» New: «the `dead_end` question after a 2nd cut, or at the story cap once the running launch ends (W-419HOU), asks what a free agent would not;»

**P2C-18** part4, A1 test. Old: «`cut` x rung {1, 2, 3, comparison}; story cap {conductor decides, undecided -> `critical`};» New: «`cut` x rung {1, 2 -> `dead_end`, 2 -> `retry` with her number -> `caps` set, comparison|night -> `stopped`}; story cap {running launch finishes, no new launch, then `dead_end` (raise or `stop`); comparison|night -> `stopped`};»

**P2C-19** part4, A3 The question (free words). Old: «free words with no option -> classed by the conductor by C4-3 DISAGREEMENT (W-401JGZ), else the question stays open.» New: «free words with no option -> given verbatim to the performer of the stage whose exit asked it, which classes them by C4-3 DISAGREEMENT (W-401JGZ); no `decisions` row -> FIXES done, judged at the stage's exit (C4-1).»

**P2C-20** part4, A3 error direction. Old: «free words "yes, sure" (conductor class or open, never read by code).» New: «free words "yes, sure" (classed by the asking stage's performer; never read by code).»

**P2C-21** part4, A3 project differs. Old: «free words -> the conductor (V4); how the report shows» New: «free words -> verbatim to the asking stage's performer, which classes them (V4, W-401JGZ); how the report shows»

**P2C-22** part4, A4 project differs. Old: «options -> closed ids, free words -> the conductor; a bug pinned» New: «options -> closed ids, free words -> verbatim to the asking stage's performer, which classes them (W-401JGZ); a bug pinned»

**P2C-23** part4, A6 Delivers (text a role writes). Old: «(a `critical` question's text, the conductor's question)» New: «(a `critical` question's text)»

**P2C-24** part4, A6 Delivers (code-built form). Old: «(A1's cut question -- the 3rd rung `critical` -- and any other launcher-built form» New: «(the `dead_end` question of C4-1, A1's cut and story cap included -- and any other launcher-built form»

**P2C-25** part4, A6 keys (form). Old: «K-new A1's 3rd-rung `critical` with no `templates/ru/`» New: «K-new A1's `dead_end` question with no `templates/ru/`»

**P2C-26** part4, A6 keys (second ask). Old: «a second `critical` in the same story and language» New: «a second `dead_end` question in the same story and language»

### part4-2

**P2C-52** part4-2, A9 amends (D-55HOU: the reset's own timeout leaves). Old: «A29's `sharing`, `reset`, `reset_timeout_s` (A29 LEASE UNIT)» New: «A29's `sharing`, `reset` (A29 LEASE UNIT)»

**P2C-27** part4-2, A11 edges (model unavailable). Old: «-> `no_move` -> conductor -> question, never a config edit; comparison -> stop named in the report; night: waits for the night-mode card.» New: «-> `no_move` -> `stopped` with the `dead_end` question (C4-1), never a config edit; `mode: comparison|night` -> `stopped`, named in the report (D-54HOU).»

**P2C-28** part4-2, A12 Delivers (tools row). Old: «at `plan` and `report` read+write_work+exec; `conductor` read+write_work (runs no commands, frame 2a; its out file under `work_root` is recorded by `run_stage.py`); `explore`» New: «at `plan` and `report` read+write_work+exec; `explore`»

**P2C-29** part4-2, A13 edges (one more round). Old: «(at the next stop, or a `critical` question from the conductor)» New: «(at the next stop, or her answer to a `critical` question)»

**P2C-30** part4-2, A14 Delivers. Old: «-> `run_stage.py` moves to `no_move` (conductor) with both runs: their raw output and results stay recorded, the obligations not reached are named, and the conductor's options include one more run with a longer timeout on the person's word (`test_timeout_s` raised, P13) and going on with the rest.» New: «-> `run_stage.py` moves to `no_move` with both runs: their raw output and results stay recorded, the obligations not reached are named; then `stopped` with the `dead_end` question (C4-1), options `retry` (one more run, her words riding it: a longer timeout is her word, `test_timeout_s` raised, P13), `go_on_without` the obligations not reached where their rule allows a pass, `stop`; `mode: comparison|night` -> `stopped`, named in the report (D-54HOU).»

**P2C-31** part4-2, A14 edges (story cap during a run; W-380's cap road). Old: «the story cap (A1) during a run -> the conductor decides first (A1, W-380); its stop, or the person's, wins, run `status: cut`; same in comparison; night: waits for the night-mode card;» New: «the story cap (A1) during a run -> the run goes on to its end or its own timeout, no new launch starts, then the `dead_end` question with the story cap named (options: raise it by her number, `stop`; A1, W-419HOU); `mode: comparison|night` -> `stopped`, named in the report (D-54HOU);»

**P2C-32** part4-2, A14 project differs. Old: «a suite that cannot be narrowed -> the performer's judgment, else the conductor;» New: «a suite that cannot be narrowed -> the performer's judgment, else the `dead_end` question (C4-1);»

**P2C-53** part4-2, A19 Delivers (P2-7: the state `rolled-back` leaves C4-14). Old: «after `new`, `replaced` or `rolled-back` first» New: «after `new` or `replaced` first»

**P2C-33** part4-2, A22 "Shared runs" line (P2-4), RANGE. Old: from «- Shared runs (plan v1.10 F19): probes of different test functions share one run» through «or no per-test result -> every probe of that run invalid, rerun one per run.» (the whole line) New: «- One probe, one run (D-54HOU): each probe runs alone, as C4-2's probe line says.»

**P2C-34** part4-2, A22 edges (two substitutions). Old: «; two substitutions in one function -> separate runs;» New: «;»

**P2C-35** part4-2, A22 edges (unattributable failure). Old: «step 2 where a mock exists; a shared run with an unattributable failure -> no probe of it counts (invariant: a kill is counted only on its own function's check).» New: «step 2 where a mock exists.»

**P2C-36** part4-2, A22 keys. Old: «`a.xyz` refused; K-new two functions proven by one run; K-new a shared run with a collection error -> every probe rerun alone; K-new an inversion» New: «`a.xyz` refused; K-new an inversion»

**P2C-37** part4-2, A22 test. Old: «product source}, shared run {own failures, collection error, shared helper}, method on the `probes` row;» New: «product source}, method on the `probes` row;»

**P2C-38** part4-2, A22 project differs. Old: «no per-test result -> each probe alone;» New: «each probe in its own run; a slow suite pays more wall time per probe, and sharing comes back by a measurement, not before one (D-54HOU);»

### part4-3

**P2C-39** part4-3, A36 Delivers (X1/X7 debts). Old: «and the route goes on (no conductor, no question: an unfinished look never holds the story;» New: «and the route goes on (no question: an unfinished look never holds the story;»

**P2C-40** part4-3, A36 Delivers (X3/X5 debts). Old: «while an X3 or X5 debt still open goes to the conductor as any refused launch's does (frame 2a;» New: «while an X3 or X5 debt still open goes to `no_move` and the `dead_end` question as any refused launch's does (frame 2a, C4-1;»

**P2C-41** part4-3, A36 keys K6. Old: «an explore change to a tracked product file -> explore's X5 debt, then the conductor (r4);» New: «an explore change to a tracked product file -> explore's X5 debt, then the `dead_end` question (r4);»

**P2C-42** part4-3, A36 test. Old: «X5 change by explore -> explore's debt then the conductor (r4),» New: «X5 change by explore -> explore's debt then the `dead_end` question (r4),»

**P2C-43** part4-3, section 5 Small choices closed (P2-3). Old: «Drift thresholds, tool kinds, the cut's round,» New: «Tool kinds, the cut's round,»

**P2C-44** part4-3, section 5 Small choices closed (r1). Old: «explore is group `explore` of stage `product` (A36); the conductor's out file is recorded by `run_stage.py` (it runs no commands); D4 is a new row» New: «explore is group `explore` of stage `product` (A36); D4 is a new row»

**P2C-45** part4-3, section 6 Readers (journal kinds, P2-3). Old: «journal kinds (`cap_warning`, `cut`, `cap_raise`, `drift`, `test_run_start|end`)» New: «journal kinds (`cap_warning`, `cut`, `cap_raise`, `test_run_start|end`)»

### part7

**P2C-46** part7, A27 amends C4-1 thin node. Old: «`no_move` with `f/craft/conductor.md` absent -> `stopped`, reason `conductor not built: <state> at <stage>` (the frame's absent-page behaviour, never a thin-only branch).» New: «`no_move` -> `stopped`, the debts named in the report (the `mode: comparison` road of every dead end, C4-1; never a thin-only branch).»

**P2C-47** part7, A27 amends C4-3 thin node. Old: «Forms `approve`, `bug_or_not`, `conductor` and the `passes` road wait» New: «Forms `approve`, `bug_or_not`, `dead_end` and the `passes` road wait»

**P2C-48** part7, A27 amends A1. Old: «rung 2 -> conductor seam -> absent -> `stopped` as C4-1 above; rung 3 unchanged for comparison mode (`stopped`).» New: «rung 2 (a 2nd cut) -> `stopped` in comparison mode, as C4-1 above.»

**P2C-49** part7, A27 Delivers (1) table, row C4-1. Old: «`shortfall`, conductor (portiones); K1, K4, K5 | `no_move` -> `stopped` (conductor page absent) |» New: «`shortfall`, the `dead_end` question (portiones); K1, K4, K5 | `no_move` -> `stopped`, debts named in the report (comparison mode, C4-1) |»

**P2C-50** part7, A27 (4) THE PORTIONES. Old: «The conductor seam (C4-1, `conductor.md`) lands with portion 1, whichever it is (AR-25).» New: «The `dead_end` road (C4-1, its form in `questions.yaml`) lands with portion 1, whichever it is (AR-25).»

**P2C-51** part7, A27 edges (run cut at a cap). Old: «rung 2 -> `stopped` (conductor absent) -> `not reached at <stage>: cut`.» New: «rung 2 -> `stopped` (comparison mode, A1) -> `not reached at <stage>: cut`.»

## 3. Rulings item -> passage ids

| rulings item | ids |
|---|---|
| 1 (a) her free words to the asking stage's performer; no `decisions` row = FIXES done (seams S6) | P2C-6, P2C-12, P2C-19, P2C-20, P2C-21, P2C-22 |
| 1 (b) dead ends: `no_move` -> `stopped` + `dead_end` | P2C-1, P2C-5, P2C-27, P2C-30, P2C-32, P2C-40, P2C-41, P2C-42; the code-built form: P2C-23..P2C-26; comparison road: P2C-46, P2C-49, P2C-51 |
| 1 (b) and D-54HOU (2) `mode: comparison|night` -> `stopped`, named, at every dead end (seams S3) | P2C-6, P2C-7, P2C-13, P2C-18, P2C-27, P2C-30, P2C-31 |
| 1 (b) options `retry`, `go_on_without`, `stop`; the cut's `retry` with her number to A10's road (D-56HOU, seams S1) | P2C-6, P2C-13, P2C-18, P2C-30 |
| 1 (c) story cap, W-380's cap road (W-419HOU, W-420HOU): raise or `stop`, no `retry` (seams S2) | P2C-7, P2C-9, P2C-14, P2C-15, P2C-17, P2C-18, P2C-31 |
| 1 (c) A1's ladder loses the conductor rung; 2nd cut and 2nd break meet `dead_end` (seams S4) | P2C-2, P2C-6, P2C-10, P2C-11, P2C-13, P2C-18, P2C-48, P2C-51 |
| 1 (c) launch kind `conductor` leaves (A1 kinds, A12 tools row, r1 small choice) | P2C-4, P2C-28, P2C-44 |
| 1 (c) A27 "conductor page absent" scaffolding goes; form renamed; K5 keeps its id (seams S5) | P2C-46, P2C-47, P2C-49, P2C-50 |
| 1 (c) a `critical` "from the conductor" (A13) | P2C-29 |
| 3 P2-3 A1 drift signs | P2C-3, P2C-8, P2C-16, P2C-43, P2C-45 |
| 3 P2-4 A22 shared probe runs | P2C-33, P2C-34, P2C-35, P2C-36, P2C-37, P2C-38 |
| 3 P2-6 / D-55HOU the reset's own timeout (seams S8, A9) | P2C-52 |
| 3 P2-7 / D-55HOU the state `rolled-back` (seams S8, A19) | P2C-53 |
| left | part4-3 `## Fix round r3`, M3 ("X3/X5 left open go to the conductor"): a dated revision log of a past round; the rulings keep revision logs as history |

Siblings: after the apply the only `conductor` hit in the four files is the part4-3 Fix round r3 M3 line (left, above). Implicit holders with no such word, fixed in the same passages: "`critical` for a cut" (P2C-1), the 3rd-rung `critical` of A6 (P2C-24..P2C-26), "at most 3 cuts" (P2C-10). The night clause, walked at every `waits for the night-mode card` line of the four files: dead ends are A1's cut (P2C-6), K2 (P2C-13), A11 (P2C-27), A14's story cap (P2C-31), and A14's second timeout, which had no mode clause and now carries it (P2C-30); the others are no dead end and stay (A1 Raise: a raise; A2-A5, A7, A10: answers and roots; A19: the runner question; A36 edges: the look's own launch). Russian: «дирижёр» and «дирижер» -- 0 lines in the four files (seams S11; trail).

## 4. Forks (questions for the Architect)

None open. Q1 of the first draft (a fourth option "raise the cut cap by her number") is closed by D-56HOU (seams S1): three options, and the number rides `retry` to A10's road; P2C-6 writes the clause and points to C4-1 for the full question text (seams S7).

No site of the four files showed a gate, security or owner's word the rulings did not name. Read and found covered: W-223 (fuse: kept), P13 (her word raises a cap or a timeout: kept in P2C-6, P2C-30), W-46 (hard caps: its record names the caps as executor, not the drift rows, so P2-3 stands).

## 5. Small choices closed

- The `dead_end` wait joins A1's `stop_wait` intervals (P2C-5): keeps the invariant "the person's time never cuts a story" that the conductor question had.
- The story cap's options (raise it by her number, `stop`) are written at each story-cap site that named an outcome before (P2C-7, P2C-9, P2C-14, P2C-31), so no site leaves `retry` implied (seams S2); the project-differs and free-agent lines (P2C-15, P2C-17) only name the question.
- A14's second timeout takes the mode clause too (P2C-30): seams S3 says every dead end, and it had none.
- A22 keeps one line "One probe, one run" (P2C-33), the rulings' "what stands", pointing to C4-2's probe line, so A22 holds no gap where its run rule was.
- A13: "her answer to a `critical` question" names no asker (any asker; asking is the performer's craft, rulings (b)).
- The `dead_end` road takes the conductor seam's slot in A27's portion 1 (P2C-50).
- P2C-33 is written as a range so this draft holds no line reference.
- The new passages P2C-52 and P2C-53 take the next free ids and stand in file order, so no earlier id moves.

## 6. Readers and coordination

No readers list was attached to the brief. Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, pattern `spec-part4(-2|-3)?\.md|spec-part7\.md|part4-2|part4-3`: 28 hits in 2 files (first draft; positive control: the same call returned them).
- forge/board/plan.json (25 hits: card id, title, source file): unchanged -- no heading or file name changes.
- forge/refs.json (3 legacy rows): CHANGES at the apply -- P2C-33 removes the token `part3b` + `:48` from part4-2 (its only holder there), so the part4-2 legacy row loses that token in the apply commit, else `refs.py check` is red (stale row; the critic measured it). A note for the Lead's apply, not a passage. P2C-52 and P2C-53 remove no legacy token. The tokens of the part4 and part4-3 rows are untouched.
- forge/tools/refs.py (scans forge/specs): unchanged; this draft carries no line token, no plan-key shape, no card heading and no `- owns` line.
- Builders of A1, A3, A4, A6, A9, A11-A14, A19, A22, A27, A36 and of C4-1, C4-3, C4-14 (transitive readers): read the applied text; C4-1's dead end and K5 change in stream P2B (part3b). P2C-49 keeps K5 in part7's C4-1 row: P2B-9 keeps the id with its new meaning (seams S5).
- The cut's `retry` clause (P2C-6) has its full text in C4-1 (P2B, seams S1, S7): P2C-6 holds the clause A1 owns and points there; if P2B's wording of the clause differs, C4-1's wins and the Lead aligns P2C-6 at the apply.
- A9's key list (P2C-52): its twin in part3 C3-6's `stand` row is P2A's (seams S8); A29's LEASE UNIT is P2D's.
- A19's install states (P2C-53): C4-14 is P2B's (P2-7).
- Built paths and names: `f/data/launches.yaml` kind `conductor`, `f/craft/conductor.md`, the form `conductor`, journal kind `drift` -- not built (factory/ holds only RULES.md with the word, 5 lines, P2A's).
- Pinned values: drift thresholds 3 and 15 -- `drift_read_factor` grepped: part4 only among the spec parts, plus the unapplied gate-journal-readers and collector-card drafts (rebased by their appliers, verdict F5) and reviews (records).
- Short stem: "drift" also reads as plain English in part4-3 (A36 free agent) and part7 (a seed "source drifted"): owes nothing.
- part10 A34 row L9 ("shared runs", verdict F5): P2B's (seams S8), not here.
- Stale base: environment check is outside this role's tools -- a tier with Bash is needed (`base 5b0dc8d69fb7 is HEAD` not measured; the Olds were grepped in the working tree).

## 7. Trail

- Read whole: the rulings; part4 (A1-A6, section 1); part4-2 A11-A14 and A22; part4-3 A36 and sections 3-7 and the fix rounds; part7 A27 (card whole, sections 1-2); part3b C4-1 seam, relaunch block and K1-K5, C4-2 probe line; owner-words W-46, W-380, W-401JGZ, W-419HOU, D-54HOU, D-55HOU (status lines read); factory/RULES.md Universality; the plan's cut ladder text that A1 cites; forge/tools/refs.py (check, key_findings, legacy, PLAN_KEY), forge/refs.json (legacy rows of the four files), forge/tools/ratchets.py judge_list.
- r1 read: the verdict whole; the seams file whole (row S1 as updated with D-56HOU); D-56HOU (kind `decision`, scope `factory`, `executed_in` empty, `open` names the Lead at the apply); part4 A1 lines State `cut`, Raise, edges, keys, test; part4-2 card headings, A9 amends, A11 edges, A14 Delivers and edges, A19 Delivers; the part3b and part8-5 verdicts at their S8 findings.
- Greps (case-insensitive where a word): `conductor` in the four files: part4 14, part4-2 6, part4-3 5, part7 6 lines; `drift` in the four files: 10 matches, 7 the signs; `shared run` in part4-2: lines of A22 only; `night` in part4 17 and part4-2 11 matches (each line read for the walk in section 3); `rolled-back|reset_timeout_s|LEASE UNIT` over the four files: part4-2 2 lines (A9, A19) and no other file (positive control: the same call); `дириж[её]р|Дириж[её]р` over the four files: 0 (positive control, same glob: `Ж|1г` 13 in part4, part4-3, part7; same pattern on owner-words.yaml: 4); `(break|3rd|third|rung)` in part4: no "break" in A1 (S4 needs no passage beyond P2C-6, P2C-10, P2C-13).
- Each Old of section 2 and both range anchors: one match each in its file (first draft, Grep -o per file). r1, the escaped full text of each new or widened Old, Grep count mode in its named file, each 1: P2C-6 and P2C-13 in part4; P2C-27, P2C-31, P2C-52, P2C-53 in part4-2. Olds of P2C-9, P2C-14, P2C-19, P2C-20, P2C-30, P2C-49 unchanged.
- Not measured: `refs.py check` (no shell).

## 8. Fix log (revision r1)

- F1 (night at every dead end) and seams S3 -> P2C-6, P2C-13, P2C-27, P2C-31 widened to take the night clause; P2C-30 gains it; the small choice "A1's cut keeps `mode: night`: waits" deleted -> sections 2, 3, 5.
- F2 (K5) and seams S5 -> P2C-49 keeps "K1, K4, K5" -> sections 2, 6.
- F3 (fork Q1) and seams S1 / D-56HOU -> P2C-6: three options; the "raise the cut cap" option dropped; the `retry`-with-her-number clause and `about` naming `knowledge:caps` written, full text pointed to C4-1; P2C-13 and P2C-18 test it -> sections 1, 2, 4.
- F4 (no `decisions` row) and seams S6 -> P2C-19, P2C-20 -> section 2.
- F5 (part10 L9; unapplied drafts' `drift`) -> no passage: P2B's file (seams S8) and the drafts' appliers -> section 6.
- Non-blocking: P2C-13 and P2C-27 fit_with_fixes (F1) -> as F1; seam note "forge/refs.json token" -> stays a note for the Lead's apply (section 6); seam note "P2B-9's K5 without night" -> P2B's.
- Seams S2 (story cap: raise or `stop`, no `retry`) -> P2C-9, P2C-14, P2C-31 name the options; P2C-7 already did -> sections 2, 5.
- Seams S4 (dead_end at the 2nd break) -> P2C-6, P2C-10, P2C-13 already put it at the 2nd cut; A1 holds no break text, so no passage -> section 1.
- Seams S8 -> P2C-52 (part4-2 A9 `reset_timeout_s`), P2C-53 (part4-2 A19 `rolled-back`) -> sections 2, 3, 6.
- Seams S11 (Russian) -> Grep 0 lines in the four files, no passage -> sections 3, 7.
