# Spec walk: pre-start gaps, part 2 -- forks Q3-Q11 as passages (designer draft t-9695, 08.12.2026)

## Revision r3 (the Lead, last round; verdict t-9712)
- verdict t-9716 (A): PQ30 "in record order"; section 5 lines renumbered and the late line corrected; PQ22's ", R22" cut (no pointer in applied text).
- PQ22 (2c) -> variant by A9's rule, R22; PQ10, PQ11 -> "supplied or not" (A3 r2); note 2 -> PQ19 (2c) one rerun, then to the Lead; note 5 -> trail size line. Notes 1 ("late" in 2a and 2c "Late rows"), 3 (R19 read within the rejudge round: confirmed by the Lead), 4 (context.py row order) -> section 5 siblings note below; R21 is its own draft.

## Revision r2 (t-9706; verdict t-9700; Lead rulings R17-R20)
- 1 (blocker) -> "late" defined once in frame 2a (PQ47, R17); PQ6 and C3-5 (PQ48, PQ49) read it; A3's context line and "owes nothing" sentence (PQ50); PQ7-PQ9 drop the supplied exception (a supplied REQ is late and asked, A3 r4) -> sections 1, 2, 5, 6
- 2 -> told-at-entry `context.py` line in the `tests` context while `plan` has no `exits` row (PQ50; amends PQ5b); AR-10 named -> sections 1, 2
- 3 -> the fixture declares key `stand` `variants`; C4-7 rows carry `variant` and `attempt`, part 1's fields (PQ17, PQ22, PQ23) -> sections 2, 4
- 4 -> replay wall = `wall_s` written by `run_tests.py` on A25's `runs` row (PQ26b), launch wall = A1's `wall_s` (PQ26-PQ28b, R18); small choice 7 -> sections 1, 2, 6
- 5 -> class closed: C0-4 the one home (PQ25); frame row 1.7 (PQ51), A37 edge (PQ52), C4-7 Delivers (PQ53), A28 edge (PQ54); C0-5, C2-8's spike line, C3-3's stop cell unchanged with why -> sections 1, 2, 5
- 6 -> one rejudge, then `unmeasured` (PQ13-PQ15, R19); small choice 9 -> section 2
- 7 -> order = the group's check list as it reaches the stage-4 context (PQ30, PQ32, PQ34, R20) -> sections 0, 2
- 8 -> PQ19 names mixed outcomes -> no decision, rows to the Lead
- 9 -> PQ17 keys case 3 per branch; the conductor a fresh chain-arm context counted in `launches` (PQ17, PQ19)
- 10 -> the planted trigger in `fixture/`, the key row names it, the scorer alone reads it (PQ17, PQ20; small choice 4)
- 11 -> PQ9 drops its `run_stage.py` clause; PQ12 keeps the ask only (the debtor stays PQ4's)
- 12 -> "unentered" by the record: no `exits` row at a later stage's exit (PQ1, PQ2, PQ47)
- 13 -> K13 witness = seeded set `measure/seeded/stand/shared-resource/` under C2-6 (PQ35; PQ32 amends; PQ55)
- 14 -> PQ5: leaves for the REQs `tests` writes or receives supplied
- 15 -> PQ27, PQ28: actions-only -> `pending` whatever form or exit code; "what the product showed (screens, text output, API responses)"
- 16 -> PQ25, PQ17: matched by the case id the key names
- 17 -> PQ22: the folder named outside C4-7's `<project>/<run>/` pattern
- housekeeping -> base line; Q12-Q14 closed by R14-R16 (section 7); the gate-pass/revoke witnesses called "scenarios" beside stand `variants` (small choice 8); analog Q15 (section 7)
- SIZE -> `estimate, not verified`: about 48,000 B (line-length bins by Grep count), over the 40,000 B cap. decomposable, by disjoint passages: part 2 (this file) = PQ1-PQ12, PQ26-PQ37, PQ26b, PQ47-PQ50, PQ55 (factory cards; findings 1, 2, 4, 7, 11-15); part 2c (a new file, its own owns) = PQ13-PQ25, PQ51-PQ54 (measuring cards and the operator class; findings 3, 5, 6, 8-10, 16, 17); sections 1 and 3-8 split by the passages they name. The whole r2 text stands here, so the split is a move, not a rewrite.

Part 2 of `forge/specs/20261208-spec-walk-prestart-gaps-draft.md` (part 1, t-9688). It turns forks Q3-Q11 of part 1 section 6 into spec passages. Each passage takes recommendation (a), as the Lead ruled in part 1 section 7 R6 (decided by the Lead, the owner may cancel). The form is part 1's: target, Old, New in guillemets. No card, heading or gate row is added. No New holds a draft pointer. Part 1, the five-projects draft and the L-14 draft are not edited (section 4 names the seams).

- designer: this file (t-9695; r2 t-9706). manifest-skip: builder manifest -- this is a spec-text draft with no builder card; the Lead applies the passages.
- base: HEAD `ca20270` (the Lead's `git rev-parse --short HEAD`; spec parts since 47266e6: 1 changed frame line, the 2e pointer, by the Lead's `git diff --stat`). Every Old below was found exactly once by Grep on this working tree (trail).

## 0. Contradictions in the brief, answered here

1. Q11 (a) puts the shared-resource rule in `stand.md`. But `check_group` is written by the `plan` performer, and the `plan` craft column is `requirements, check-selection, levels, automate, regression` (part3 C3-2 stage table). Its G3.C critic reads the same pages (C4-2, F12). So `stand.md` reaches neither of them, and AR-10 asks for every check to be in the stage's page before work. Drafted: the rule stands once in `stand.md`, and `check-selection.md` carries one line pointing to it (A29 amends C2-3: PQ32, PQ33). Ruled (a) (R14).
2. Q11 (a) says "one `check_group` or an order". No row field carries an order between groups: frame 2a has only the label, and C4-1 launches groups up to `parallel_max`. A cross-group order would need a new field with a producer and a reader, and R6 named none. Drafted: the order lives inside one group (the group runs its checks in the order of its check list as it reaches the stage-4 context). Across groups, isolation is shown or the checks share one group. Ruled (a) (R15, R20).
3. Q3 (a) makes the receiving stage owe G3.1/G3.2. But `tests` leaves neither `expectations` nor `checks` (C3-2 stage table), so it could pay only by a reason or a pass. Drafted: while `plan` is unentered, `tests` gains the optional leaves `expectations` and `checks` for its own REQs. A3's amends line already adds `tests` + requirements (PQ5). Frame 2c also says "never X's author", and on direct entry the receiving stage is X's author. That sentence gets the exception (PQ1).
4. Q8 (a) has the operator answer case 3's question. But C0-4, C0-5, C2-8, C4-7, A37 and frame row 1.7 say the operator answers stop questions only, and case 3's question is `critical`, not a stop. Drafted: C0-4 is the one home of what the operator answers -- stops and what the run's `answers/` file scripts (PQ25) -- and row 1.7, A37, C4-7 and A28 cite it (PQ51-PQ54). C0-4 is not in the brief's card list. It is named here because it is in this draft's reach (Fix the class).

## 1. Scope, variety, invariants, checks, readers

Variety walk (frame section 1 axes):
- axis 9: touched. On a direct entry with `plan` unentered, one non-blocking `new_requirements` question is asked at the receiving stage's exit (A3) for every late REQ it wrote (frame 2a, PQ47). Comparison runs: the operator answers stops and what the run's `answers/` file scripts, case 3's question among them (C0-4, C2-8).
- axis 11: touched (held by role). Checks that share a mutable resource without isolation the performer can show go in one group. The G3.C critic judges this. An unknown resource is stated in the test plan, and code never reads it.
- axis 13: held. A first story with no `check_group` runs one group. A first direct entry asks as above.
- axes 1-8, 10, 12: variety: none -- no language, surface, runner, readiness, source route, destination, stand key or host is read. Key `stand` `sharing` stays whole-stand. The fixture's stand variants exist only in the forge measuring fixture.
- narrows: none. PQ1 narrows "never X's author" only where the stage leaving Y never runs. Before, such a debt had no payer.

Invariants touched and their change checks (DoD):
- frame 2c debtor ("never X's author") and C4-1 ("no debt ... owed by a stage that did not run"). Check: no New gives a debt to an unentered stage. The exception fires only when the stage leaving Y has no `exits` row at a later stage's exit (PQ1, PQ2, PQ10).
- frame 2a "Derived, never stored (AR-10)": "late" gains the direct-entry clause in that one place (PQ47); A3, G6.4 and C3-5 read it and restate nothing. Check: after apply `seq > approved_plan_seq` stands in frame 2a only (now frame 1, part3 2, part4 1: Grep count); a normal route is unchanged (a stage after `plan` waits for `plan`'s exit, C4-1 `waiting`); a waived G3.P exits `plan` and keeps "none while `null`".
- AR-10 ("every check is in the stage's page before work"): the debts `tests` newly owes on a direct entry (G3.1-G3.3) are told at entry by one `context.py` line naming the `requirements`, `check-selection` and `levels` pages (PQ50, PQ5b). Check: A3's `test_rows.py` row (PQ9).
- RULES Continuity ("Requirements ... an unconfirmed one ... reported as a gap") and A3's invariant "no late requirement is counted proven without ... `is_requirement`". Check: a REQ `tests` writes on a direct entry, supplied or not, is late, asked, and G6.4 and "Added after approval" show it `unconfirmed` until her option (PQ6-PQ9, PQ47-PQ50).
- RULES Continuity ("Every field read has a producer"). Check: `key.yaml`, `fixture/` and `answers/case-3.md` are produced by the Lead under C2-8's owns, and read by C2-8, C4-7, `arm.py` and the critics. `check_group` keeps its producer, the stage-3 performer. A replay's `wall_s` is written by `run_tests.py` from its own clock (A25, PQ26b); the launch wall is A1's measure from the journal; `variant`, key `stand` `variants` and `attempt` come from part 1's producers (A9's tools, frame 2f's launch code); `measure/seeded/stand/shared-resource/` is authored by the Lead under C2-6's owns.
- frame AR-27/AR-28 and RULES Measurement ("An unknown is never reported as a fact"). Check: an order-dependent winner or a failed control after the one rejudge, or an unplanted stand loss, gives `unmeasured`, never a win (PQ13-PQ15, PQ20). A launch with no measure gives `unknown` (PQ26).
- P8 and ruling Ж ("no pass in a comparison run"). Check: the gate-pass and revoke scenarios are never run inside the pair (PQ17, PQ22).
- frame section 5 row 1.7 and P13 ("a person's word, never the launching model's, passes any gate"). Check: the operator answers stops and what the run's `answers/` file scripts, one home C0-4 (PQ25, PQ51-PQ54); no New lets it write a `passes` row, outward permission, or an answer the file does not script.
- RULES Universality, the two questions. Check: A29's answers change (PQ36, PQ37). Unchanged and still true: C3-3, A3, C4-1, A25 (the walls are package-internal facts), A28 (its comparison line stands) and C2-3. C2-6, C2-7, C2-8 and C0-4 own no `factory/` path (forge measuring cards with no such lines). C4-7's `n/a` stands. A37: one comparison edge, no project form.
- `python -B forge/tools/refs.py check` green after apply (no `### <id> ` heading changes).

Checks added or altered (owner, class):
- direct-entry debtor: data (code), xref. "Late" on direct entry (frame 2a), the ask, `late_confirmed`: data, presence. The plan-unentered context line: data, presence (told at entry). Her option: intent.
- G3.C shared resource: judgment (the G3.C critic, accepted at G3.P by the person), judgment (P27).
- both-order judging and control pairs: judgment (fresh critics). The order comparison, the one rejudge and the `unmeasured` verdict: data (the Lead's compare of the judgment files), xref.
- key before runs (C2-6 K3, K4): data, xref. Planted loss vs infrastructure failure: data (the key row naming the fixture's trigger, read by the scorer). Where it is unclear -> `unmeasured`.
- operator answers (C0-4): the answers file is the Lead's, written before runs; the launching model's match by case is its judgment, no code check, and opens no gate.
- replay wall: data, presence (`run_tests.py`'s clock; the facts set it beside A1's measure).

Direction of error and adversarial inputs (A3's question and debtor now gate direct entries; the critic's G3.C reading now gates grouping):
- Direct entry: errs toward a debt and a question. Cost: `tests` writes the expectation and the check, or a reason, plus one non-blocking question. Adversarial input: a performer marks its REQ supplied (`obtained_by` naming a supplier). Residual: none for the ask (a supplied REQ is late and asked alike); the G4.C critic opens the source.
- G3.C: errs toward a finding. Cost: one group runs slower than two. Adversarial input: a plan that claims isolation it does not have. Residual: the critic's judgment, plus A29 K8 at run time on a broken lease.
- Judging: errs toward `unmeasured`. Cost: the judging spend doubles, one rejudge more on a split, and no advantage is claimed on a split.
- Planted loss: errs toward `unmeasured`. Cost: a rerun when a real outage coincides with the planted one.
- Operator answers: errs toward open. A question the file does not script stays open, never answered in the launching model's own words.

Readers (Lead-measured: each spec part's readers are `forge/board/plan.json` and `forge/refs.json` only, by `dispatch.py context --all --owns`):
- `forge/board/plan.json` -- unchanged (no title or id changes). `forge/refs.json` -- unchanged (ids and files). `forge/tools/refs.py` -- unchanged (it reads `### <id> `).
- blind spots of `critic.md`'s readers line: Grep `forge2-light-factory-spec` (-i) over READER_ROOTS less RECORDS -> `forge/board/plan.json` 97, `forge/refs.json` 14; `factory/` 0, `.claude/` 0, `measure/tools/`+`.github/`+`CLAUDE.md`+`AGENTS.md` 0 (same glob, positive control `worker duties` -> `CLAUDE.md` 2); `forge/owner-words.yaml` 14 is RECORDS. Transitive: `dispatch.py context` and `check_coverage.py` read plan.json ids only. Built path: `measure/autonomy/` and `measure/runs/autonomy/` do not exist (Glob `measure/{tools,autonomy,mybooks}/*` -> `arm.py`, `chat_gateway.py`, `seeded.py`, `price.py`). Pinned values: `measure/autonomy|autonomy/key|check_group|stage-chain-spike` (-i), repo-wide -> 16 hits in 8 files, all under `forge/specs/` (records). Short stem: none. Prose: drafts and reviews are history. Stale base: the base line.
- `measure/tools/arm.py` (C0-4): `answer` 0 hits (positive control `def ` 47). The `answer` subcommand is not built, so the reader is unchanged now and changes in the C0-4 build (PQ25 states the operator's practice, which no code filters).
- future files (Glob `factory/**` -> `factory/RULES.md`, `factory/data/secret-patterns.yaml`; no code reader yet): `gate-rules.yaml` debtor -> `exit_check.py` changes in the C3-3 build. `run_stage.py` direct-entry ask -> the C4-1/A3 build. `critic.py` G3.C reads frame 3's row text -> the C4-2 build. `check-selection.md`, `stand.md` -> `context.py` (the plan and tests contexts) and `critic.py`, unchanged as code. `docs_build.py facts` replay wall -> the A25 build (deferred). `context.py`, `run_stage.py` as `check_group` readers -> unchanged (the label's meaning holds; the grouping is the performer's).
- r2 readers: "late" (PQ47) -> `exit_check.py` (`late_confirmed`; it reads `plan`'s `exits` row and the route order), `context.py`, `docs_build.py facts`: change in the A3 build. `context.py` plan-unentered line (PQ50) -> changes in the C3-2/A3 build. `run_tests.py` writes `wall_s` on a replay `runs` row and `docs_build.py facts` reads A1's launch measure (PQ26b, PQ26): the A25 build; whether `facts` reads the journal today: `estimate, not verified`. `seeded.py` reads `measure/seeded/stand/shared-resource/` in C2-6's set form: unchanged code. `ask.py answer`, `arm.py answer`: unchanged (the operator's match is practice, PQ25).
- part 1, the five-projects draft and the L-14 draft: read by the Lead at apply (section 4). This file's Olds avoid their Olds.

## 2. Passages

### Q3 / N3 -- the direct-entry debtor

**PQ1** frame 2c, SCOPE BY SECTION. Old: «"each X has a Y" -> the stage leaving Y, never X's author; else the exiting stage.» New: «"each X has a Y" -> the stage leaving Y, never X's author, unless the stage leaving Y is unentered (no `exits` row of it at a later stage's exit; C4-1 direct entry); then the stage that wrote X owes it, as a supplied row's debts fall on its receiving stage (C3-3); else the exiting stage.»

**PQ47** frame 2a, Derived, never stored. Old: «after approval = `seq > approved_plan_seq` (none while `null`);» New: «after approval = `seq > approved_plan_seq` (none while `null`); late = after approval, or a requirement or expectation written by a stage after `plan` on the route while the record holds no `exits` row of `plan` (C4-1 direct entry: a skipped stage stays unentered; a waived G3.P exits `plan`, so there none is late while `null`);»

**PQ2** part3, C3-3 Delivers, DEBTOR. Old: «G4.2, G6.2 -> `tests`); otherwise the exiting stage, never the author of X; debtor exited -> shortfall:» New: «G4.2, G6.2 -> `tests`); otherwise the exiting stage, never the author of X; the stage leaving Y unentered (no `exits` row of it at a later stage's exit; C4-1: a skipped stage stays unentered) -> the stage that wrote X owes it at its own exit (a REQ `tests` writes or receives supplied on a direct `tests` entry owes G3.1 and G3.2 to `tests`, never to `plan`, and its checks owe G3.3 to `tests`; A3 tells it at entry and asks the REQ); debtor exited -> shortfall:»

**PQ3** part3, C3-3 keys K13. Old: «no G4.1 debt on an invented row.» New: «no G4.1 debt on an invented row; a REQ the `tests` performer writes on that entry with no expectation or check -> G3.1 and G3.2 debts owed by `tests`, never a shortfall of `plan`; with its expectation and check written by `tests` -> met.»

**PQ4** part3, C3-3 test. Old: «X6 provisional | 2c, fix 1;» New: «X6 provisional | 2c, fix 1; direct-entry debtor {performer-written REQ -> `tests` owes G3.1/G3.2, `plan` owes nothing; supplied REQ -> its receiving stage} | frame 2c, A3, C4-1;»

**PQ48** part3, C3-5 `test_report` default form items. Old: «What you decided (verbatim); Added after approval (`seq > approved_plan_seq`);» New: «What you decided (verbatim); Added after approval (late by frame 2a);»

**PQ49** part3, C3-5 facts lists. Old: «Not critiqued (late rows, frame 2c); Added after approval (`seq > approved_plan_seq`);» New: «Not critiqued (late rows, frame 2c); Added after approval (late by frame 2a);»

**PQ5** part4, A3 amends. Old: «`tests` + requirements;» New: «`tests` + requirements (and, while `plan` has no `exits` row (direct entry, C4-1), + expectations, checks for the REQs it writes or receives supplied);»

**PQ5b** part4, A3 amends. Old: «C3-2 exit column `report` + G6.4;» New: «C3-2 exit column `report` + G6.4; C3-2 `context.py` + the plan-unentered line (G6.4 paragraph);»

**PQ6** part4, A3 The question. Old: «at the EXIT of the stage that wrote a late REQ (`seq > approved_plan_seq`)» New: «at the EXIT of the stage that wrote a late REQ (frame 2a derives "late")»

**PQ50** part4, A3 G6.4 paragraph. Old: «the finding stage owes nothing for its late REQ at its own exit (the launcher asks), and `context.py` adds to every context after approval "a requirement found now: `record.py add` with `found_while`; the person is asked at your exit".» New: «the finding stage owes no option for its late REQ at its own exit (the launcher asks; with `plan` unentered it owes G3.1-G3.3 for it, C3-3 debtor), and `context.py` adds to every context where a REQ written now is late (frame 2a) "a requirement found now: `record.py add` with `found_while`; the person is asked at your exit"; while the record holds no `exits` row of `plan` it adds to each `tests` context, so the debt is in the stage's page before work (AR-10): "plan did not run: a requirement you write or receive supplied owes here its expectation (G3.1) and a check or reason (G3.2), each check its requirement, level, `rung`, mode and an obligation (G3.3); pages factory/craft/requirements.md, check-selection.md, levels.md -- read them before your first such row" (paths named, not loaded, as A28's `craft_ref` line).»

**PQ7** part4, A3 edges. Old: «comparison -> the launching model answers from `answers/` by option id, never a pass;» New: «direct entry with `plan` unentered: a REQ the receiving stage writes, supplied or not, is late (frame 2a) -> owed by that stage (C3-3 debtor), asked at its exit, `unconfirmed` until `is_requirement` (invariant: no debt falls on an unentered stage, and no such REQ is counted proven unasked); comparison -> the launching model answers from `answers/` by option id, never a pass;»

**PQ8** part4, A3 keys. Old: «a performer-written `is_requirement` -> `unconfirmed`;» New: «a performer-written `is_requirement` -> `unconfirmed`; direct `tests` entry: a REQ `tests` writes, supplied or not -> one `new_requirements` question at the `tests` exit, G6.4 `unconfirmed` until `is_requirement`, the `tests` context holding the plan-unentered line;»

**PQ9** part4, A3 test. Old: «and K4' x stage;» New: «and K4' x stage, and "late" {a REQ `tests` writes while `plan` has no `exits` row -> late, supplied or not; after a waived G3.P (`plan` exited, `approved_plan_seq` `null`) -> not late}; `f/tests/test_rows.py` row context {the plan-unentered line in the `tests` context while `plan` has no `exits` row, absent once it has one}; `f/tests/test_docs_build.py` row `facts` {Added after approval lists a direct-entry REQ with its status};»

**PQ10** part3b, C4-1 Move per state, direct entry. Old: «no debt or shortfall is ever owed by a stage that did not run.» New: «no debt or shortfall is ever owed by a stage that did not run: a requirement the receiving performer writes, supplied or not, is owed by the receiving stage (G3.1, G3.2; C3-3 debtor), its expectation and check are written there, and it is asked as a late requirement at that stage's exit (A3).»

**PQ11** part3b, C4-1 keys K7. Old: «Z-15 open by its reason, the rest goes on.» New: «Z-15 open by its reason, the rest goes on; a REQ the `tests` performer writes, supplied or not (Z-14 included) -> G3.1/G3.2 owed by `tests`, one `new_requirements` question at its exit (A3), no shortfall of `plan`.»

**PQ12** part3b, C4-1 test. Old: «supplied case with and without effect | C3-2;» New: «supplied case with and without effect | C3-2; a REQ written on a direct `tests` entry -> one `new_requirements` ask at the `tests` exit, the stage not held | A3;»

### Q4-Q9 / M1-M5, items 8, 9 -- PQ13-PQ25, PQ51-PQ54

In part 2c, `forge/specs/20261208-spec-walk-prestart-gaps-part2c-draft.md` (split by the Lead from r2, decomposable t-9706).

### Q10 / item 13 -- replay timing (lands with A25)

**PQ26b** part5, A25 amends. Old: «`runs` + `replay_of: <evidence id>`;» New: «`runs` + `replay_of: <evidence id>` and, on a replay run, `wall_s` (its wall seconds, written by `run_tests.py` from its own clock);»

**PQ26** part5, A25 Delivers, HANDOVER. Old: «per live replay its path (copy or reference), the command, the `needs_env` names, obligation and requirement, last result;» New: «per live replay its path (copy or reference), the command, the `needs_env` names, obligation and requirement, last result, and its replay wall (`wall_s` of its latest replay `runs` row) beside the agent relaunch wall it stands in for (A1's `wall_s` of the launch the manual evidence row's `attempt` names, read from the journal; none -> `unknown`, never 0);»

**PQ27** part5, A25 keys, after K9. Old: «the row's path relative to the project root.» New: «the row's path relative to the project root; K10 a replay run's `runs` row carries `wall_s` from `run_tests.py`'s clock, and the `test_report` facts carry it per live replay beside the A1 `wall_s` of the launch that made the manual pass (none -> `unknown`); on the project's scenario an assertion-bearing replay on the build with the known defect -> red, on the fixed build -> green; an actions-only replay -> `pending` whatever a runner form matches or its exit code, its verdict judged from what the product showed (screens, text output, API responses).»

**PQ28** part5, A25 test, the replay-run row. Old: «actions-only with or without a matching form leaves the verdict pending, missing env -> `setup_stopped`}» New: «actions-only with or without a matching form leaves the verdict pending, missing env -> `setup_stopped`, actions-only exit 0 or 1 -> still `pending`, an assertion-bearing replay on the build with the known defect -> red and on the fixed build -> green, the replay row's `wall_s`}»

**PQ28b** part5, A25 test, the `docs_build` row. Old: «{replays in Left to you,» New: «{replays in Left to you with replay wall and launch wall (`unknown` when the launch has no measure),»

### Q11 / item 10 -- checks sharing a mutable resource

**PQ29** frame section 1, variety walk. Old: «- axis 11: held by table|role -- stage 4 by requirement group;» New: «- axis 11: held by table|role -- stage 4 by requirement group; checks sharing a mutable resource (an account, a data set, a results folder) without proven isolation in one group (2a `check_group`; role judgment, G3.C);»

**PQ30** frame 2a, expectation field. Old: «`check_group` (optional label by the stage-3 performer: the stage-4 group that checks it; none -> one group; F42; readers `context.py`, `run_stage.py`)» New: «`check_group` (optional label by the stage-3 performer: the stage-4 group that checks it; none -> one group; expectations whose checks share a mutable resource -- an account, a data set, a results folder -- without isolation the performer can show take one `check_group`, the group running them in the order of its check list as that list reaches the stage-4 group's context, in record order (C3-2 `context.py`; no order field) (C2-4 `stand.md`, A29; judged at G3.C); F42; readers `context.py`, `run_stage.py`)»

**PQ31** frame 3, row G3.C. Old: «| G3.C | requirements vs sources; checks meaningful; pyramid; not one-to-one (advice: link ratio) |» New: «| G3.C | requirements vs sources; checks meaningful; pyramid; not one-to-one (advice: link ratio); checks sharing a mutable resource without proven isolation in one `check_group` (2a) |»

**PQ32** part8, A29 amends. Old: «C2-4 `stand.md` rule (`amend:A29`);» New: «C2-4 `stand.md` rule (`amend:A29`), including: checks that share a mutable resource (an account, a data set, a results folder) without proven isolation get one `check_group`, run in the order of its check list (frame 2a), judged by the G3.C critic; key `stand` `sharing` stays whole-stand; C2-3 `check-selection.md` one line pointing the stage-3 performer and its critic to that rule (`amend:A29`, AR-10); C2-6 the seeded set `measure/seeded/stand/shared-resource/` (K13's witness);»

**PQ33** part2b, C2-3 amended by. Old: «amended by: A4, A7, A8, A15, A25, A26, A31, A32, A33 (» New: «amended by: A4, A7, A8, A15, A25, A26, A29, A31, A32, A33 (»

**PQ55** part2b, C2-6 amended by. Old: «amended by: A27, A37, B4 (» New: «amended by: A27, A29, A37, B4 (»

**PQ34** part8, A29 keys, after K12. Old: «L1 busy at S7 -> the state recorded, nothing launched.» New: «L1 busy at S7 -> the state recorded, nothing launched; K13 two groups whose checks change one account's settings, no isolation shown, on a `free` stand -> a G3.C finding; in one `check_group` with its check list in the needed order, or with isolation shown -> no finding (judgment, P27).»

**PQ35** part8, A29 test. Old: «`f/tests/test_run_tests.py` rows {timeout -> unknown marked, state printed at start} | row 4.» New: «`f/tests/test_run_tests.py` rows {timeout -> unknown marked, state printed at start} | row 4; K13 is judgment, with no code row: witness the seeded set `measure/seeded/stand/shared-resource/` (C2-6 form and owns: a stage-3 task, a test plan with two groups on one account, key `judged_by: critic`), caught by the G3.C critic | frame 2a `check_group`, G3.C.»

**PQ36** part8, A29 project differs. Old: «how many groups run at once -> key `parallel_max` (К);» New: «how many groups run at once -> key `parallel_max` (К); which accounts, data sets or folders the checks share and whether they are isolated -> the performer finds it in the project and states it in the test plan, and the G3.C critic judges (no key, no closed resource list);»

**PQ37** part8, A29 free agent. Old: «the default `one` is that pace.» New: «the default `one` is that pace, and putting checks on one shared account in one group keeps that pace on a `free` stand.»

## 3. Test lines per changed card (each is the card's own `test:` passage)

C3-3 PQ4; A3 PQ9; C4-1 PQ12; C2-7 PQ16; C2-8 PQ21; C4-7 PQ24; A25 PQ28, PQ28b; A29 PQ35. No row of their own, with why: C0-4 (PQ25), A37 (PQ52), A28 (PQ54) and frame row 1.7 (PQ51) state which questions the operator answers, a practice no code filters (`arm.py answer` and `ask.py answer` take a file or an option either way); their witness is C2-8's answers file and run rows. C3-5 (PQ48, PQ49) only points to frame 2a; its reader row is A3's `test_docs_build.py` row (PQ9). The frame (PQ1, PQ29-PQ31, PQ47), C2-3 and C2-6 (amended-by only) have no test line of their own; the cards above are their readers.

## 4. Seams (one writer per passage)

- part 1, C3-3: PG25 (predicate list) and PG35 (test, Old «G4.1 live link, supplied and stale inputs | A23, C3-2;»). Here PQ2 (DEBTOR), PQ3 (K13) and PQ4 (the same test line, Old «X6 provisional | 2c, fix 1;»). The substrings are disjoint, so either order applies.
- part 1, C4-1: PG26 (`stopped`), PG27/PG28 (`refused`), PG29 (K8) and PG30 (the keys sentence; both on the line that holds K7), PG31 (project differs), PG36 (test, Old «pass binding, its controls, `after_critic` return | C4-3;»), PG43 (amended by), PG44 (Launch). Here PQ10 (direct-entry bullet), PQ11 (K7) and PQ12 (test, another substring). All disjoint.
- part 1, frame: PG32 (G4.2 row), PG33 (2a `refused` row) and PG39 (2f Event). Here PQ1 (2c), PQ29 (section 1), PQ30 (2a field line), PQ31 (G3.C row), PQ47 (2a derivation line, not PG33's state row) and PQ51 (section 5 row 1.7). All disjoint.
- part 1, C3-5: PG38 (facts lists, Old «and these lists, each whole: Not proven;») and PG46 (test). Here PQ49 on the same line, Old «Not critiqued (late rows, frame 2c); Added after approval ...», and PQ48 on the form table. Disjoint.
- part 1, A28: PG34 ((c)). Here PQ54 (edges). Disjoint.
- part 1 PG2, PG3a and PG39 (`variant`, key `stand` `variants`, `attempt`, env `FACTORY_ATTEMPT`) define the fields PQ17, PQ22, PQ23 and PQ26 read: these apply after part 1 PG2, PG3a, PG39 in meaning (no shared Old); no field is defined here.
- part 1 PG14 (`product_build` on evidence) is a meaning prerequisite of PQ13's control pair 2. With part 1 not yet applied, that pair compares the builds the evidence states.
- part 1 PG12 (`pending` as a C4-4 result state): PQ27/PQ28 use A25's existing "pending" and agree with it.
- part 1 is under its own fix round (t-9699): the seams above are computed on its files as read in this round; the Lead re-runs the overlap after both land.
- five-projects draft (frozen, L-153): P58-P60 sit in A25 Delivers (evidence folder), project differs and K9's head. PQ27's Old is K9's tail after P60's Old, and PQ26/PQ26b/PQ28/PQ28b use other substrings. All disjoint, so no applies-after passage is needed.
- L-14 draft (frozen, L-152): F2-a (A29 (b)), F2-b (A29 (c)) and F2-c (K4) are disjoint from PQ32-PQ37. Once L14-7 lands, PQ17's conductor class for a free-words entry is its `go_on_without`, and no text here changes.
- No passage of part 1 or of a frozen draft holds a gap these forks close, so no "applies after" text passage was needed.

## 5. Siblings

- Frame 2c "Late rows" (a row above the `seq` its critic saw) is another sense than PQ47's late requirement; a reader takes the term with its noun ("late requirement" vs "late rows"), and A3's "critic on the late row (2c)" reads the 2c sense (t-9712 note 3).
- R19 is read within the rejudge round (small choice 9): confirmed by the Lead. R20's order: record order, carried by PQ30 (t-9712 notes 5, 6).
- The C2-6 key form is shared by C2-8 (PQ17, PQ19) and C4-7 (PQ22, PQ23, same key bytes). C2-7 keeps LR2-1's key and gains both orders (PQ13). C2-6 itself gains only A29's seeded set (PQ55); its K3 and K4 are cited.
- A29 `stand.md` and the frame `check_group`: PQ29-PQ37 go together. C2-4's body is unchanged, since A29's amends line carries the rule, as for its other page rules.
- Both-order judging, analog outside the brief: B1/B2 (part4b, F3) judge by lot in one order -- settled as L-155 (R16), not drafted.
- The operator-answers class: C0-4 the home (PQ25); frame row 1.7 (PQ51), A37 edge (PQ52), C4-7 Delivers (PQ53), A28 edge (PQ54), C2-8 autonomy (PQ17), C4-7 pair (PQ22). Unchanged, with why: C0-5 (a free run raises no A3 or A28 question; its answers file scripts stops, inside C0-4's rule); C2-8's spike-walk line (its answers are C0-5's); C3-3's stop-row cell "comparison/night: launching model, stops only" (it names the door of a stop, not which questions the model answers); part4-2's refusal of a launching-model answer to a key question and part7's "answers from `answers/` only": they agree.
- The "late" class: frame 2a the one home (PQ47); A3 (PQ6, PQ50), G6.4 (reads "late", unchanged), C3-5 (PQ48, PQ49), A3's context line (PQ50).
- Debtor class: frame 2c (PQ1), C3-3 DEBTOR (PQ2) and its supplied-row cell (already "never on an unentered one", unchanged), C4-1 (PQ10), A3 (PQ5-PQ9, PQ50). G4.2 and G6.2 owed by `tests` are unchanged (`tests` is the receiving stage). Analog: a REQ written at `reds` or `report` on a direct entry -> Q15.

## 6. Small choices closed

1. The autonomy results live in `measure/runs/autonomy/` (C2-8) and `measure/runs/phase4/autonomy/` (C4-7, inside its owns), beside the existing run folders.
2. Arm `single` = C0-5's prompt + the accepted pages (C2-7's `free+pages`), so both arms share the craft. The only difference is the prompt.
3. A fresh run = a new clone and context, with no reused run row (C2-6's reuse rule is not borrowed).
4. The planted loss's trigger lives in `fixture/`; the key row `planted: stand_loss` names it and only the scorer reads it. Any other loss counts as infrastructure.
5. The case-3 branches are split across runs (run 1 postpone, run 2 another stand), so 2 runs per arm cover both.
6. "Late" is defined once, in frame 2a (PQ47); A3, G6.4 and C3-5 read it. A supplied REQ on a direct entry is late and asked like any performer-written REQ (A3 r4: only `ask.py`'s own REQ stands confirmed unasked).
7. The replay's relaunch wall = A1's `wall_s` of the launch the manual evidence row's `attempt` names (test intervals excluded, as A1 measures).
8. Beside stand `variants`, the gate-pass and revoke witnesses are called "scenarios".
9. "Still order-dependent" is read within the rejudge round: a winner counts when both orders of that round name it and both its controls hold; every round is kept and named.
10. The told-at-entry carrier is a conditional `context.py` line, not a `tests` page How checked line: the debt exists only while `plan` has no `exits` row, and a page line would reach every route.

## 7. Questions (each with a recommendation; drafted as recommended)

- **Q12**, **Q13**, **Q14**: closed by the Lead (R14 (a); R15 (a) with R20; R16: L-155, not drafted).
- **Q15** (analog met in this round: a REQ written at `reds` or `report` on a direct entry with `plan` unentered). By the debtor (PQ2) that stage owes G3.1/G3.2, but only `tests` gains the `expectations`/`checks` leaves and the context line (PQ5, PQ50), so `reds`/`report` closes G3.1 only by a pass (G3.2 by a reason). (a) The same conditional leaves and line for every stage after `plan` that may write requirements. Cost: two leaves and one line per stage, test rows. (b) Leave it; such a REQ is shown `unconfirmed` and its G3.1 debt meets the pass door. Rec (a). Not drafted: beyond this round's findings.

## 8. Trail

Read: part 1 whole; `factory/RULES.md` whole; `factory-design.md` up to "Где лежат детали" (including "Что проверить до реализации" and "Управляемая автономность"); both walks whole; frame section 1 (invariants, variety), 2a, 2c, 3 (G3.1, G3.2, G3.C, G4.1); part2 C0-4, C0-5; part2b C2-3 (head), C2-4, C2-6, C2-7, C2-8; part3 C3-2 stage table, C3-3; part3b C4-1, C4-2 keys (K7), C4-3 keys, C4-7; part4 A1 (head, MEASURES), A3; part5 A25; part8 A29 and its section 4/5 lists; the L-14 draft's passage list (sections 3-5); the five-projects draft's passage list; `dispatch.py` READER_ROOTS, RECORDS; `critic.md` readers lines; `.git/HEAD` and its ref.

Measured (Grep on the working tree, `-o` content, Olds as escaped alternatives; each hit is its own positive control):
- frame 4/4 (PQ1, PQ29, PQ30, PQ31); part3 3/3 (PQ2-PQ4); part4 4/4 (PQ6-PQ9) plus PQ5 1; part3b 6/6 (PQ10-PQ12, PQ22-PQ24); part2b 9/9 (PQ14-PQ21 Olds, PQ13 Old) plus PQ33 1; part2 1/1 (PQ25); part5 3/3 (PQ26-PQ28) plus PQ28b 1; part8 5/5 (PQ32, PQ34-PQ37). Each was found once, at one line.
- `K\d+[^K]{0,60}revoc` over part3b -> 0. The positive control `revoc|revok` -> 14 hits. Reading line 58 found C4-3 K7's "a revocation stales the pass" (PQ17's witness).
- `by lot` (-o) over the spec parts -> part2b C2-7, part4b-2 F3 (B1, B2), part4b F3 (Q14).
- `leaves[^.]{0,160}(refus|record\.py)` over part3 -> 1 unrelated hit; `stage's \`leaves\`` -> C4-2's critic context only. Whether `record.py` refuses a row outside a stage's leaves: `estimate, not verified`. PQ5 adds the leaves either way.
- READER_ROOTS Greps and the pinned-value Grep as in section 1 readers. `arm.py`: `answer` 0, `def ` 47.
- Glob `factory/**` -> 2 files; Glob `measure/{tools,autonomy,mybooks}/*` -> 4 files in `measure/tools/`.

r2 (t-9706). Read: the r1 draft whole; verdict t-9700 whole; the seams file whole (R7-R20); frame 2a (header, rows, derivation, stage states), section 1 AR list, section 3 G3 rows, section 5 rows 1.1-1.9; part2 C0-4, C0-5; part2b C2-6, C2-7, C2-8; part3 C3-2 stage table and the supplied-inputs sentence, C3-5 form table and facts line; part3b C4-1 head and direct entry, C4-7; part4 A1 `wall_s`, A3 whole; part5 A25 whole; part8 A28 whole, A29 head; part10 A37 edges; part 1's passage lists (both files, as they stood in this round).
Measured (Grep, `-o` content over `2026112*-spec*.md`, escaped Olds as alternatives; each hit its own positive control; one hit each across all spec parts):
- frame 4/4 (PQ1, PQ30, PQ47, PQ51); part3 3/3 (PQ2, PQ48, PQ49); part4 7/7 (PQ5, PQ5b, PQ6, PQ50, PQ7, PQ8, PQ9); part3b 4/4 (PQ12, PQ22, PQ53, PQ23); part2b 7/7 and part2 1/1 (PQ55, PQ13, PQ14, PQ15, PQ17, PQ19, PQ20; PQ25); part5 5/5, part10 1/1, part8 4/4 (PQ26b, PQ26, PQ27, PQ28, PQ28b; PQ52; PQ54, PQ32, PQ34, PQ35).
- `seq > approved_plan_seq` count -> frame 1, part3 2, part4 1 (PQ47-PQ49 and PQ6 leave frame 2a's alone).
- `stops only|stop questions only|launching model` (-o, 160-char context) -> 15 hits in 9 files: part2 C0-4 (2), C0-5; part2b C2-8; part3 C3-3 stop cell; part3b C4-3, C4-7; part4-2 key refusal; part4 A3; frame P13, G1.P, row 1.7; part10 A37; part7 (2). Each answered in section 5.
- page paths `factory/craft/(requirements|check-selection|levels)\.md` -> part2b 5 hits (C2-2, C2-3 owns).
- `wall_s` in part4 -> A1 `launches.yaml` and its measure definition.
- part 1 PG targets (`^\*\*PG\w+\*\* ...`, both files) -> no passage on part2, part2b, part4 A3, part5, part10; frame PG32, PG33, PG39; part8 PG9, PG34; part3 PG1, PG25, PG35, PG38, PG46.
- size: the Lead's `wc -c`: r2 47985 B unsplit; after the split part 2 38352 B, part 2c 10309 B.
