# Spec walk: pre-start gaps, part 2 -- forks Q3-Q11 as passages (designer draft t-9695, 08.12.2026)

Part 2 of `forge/specs/20261208-spec-walk-prestart-gaps-draft.md` (part 1, t-9688). It turns forks Q3-Q11 of part 1 section 6 into spec passages. Each passage takes recommendation (a), as the Lead ruled in part 1 section 7 R6 (decided by the Lead, the owner may cancel). The form is part 1's: target, Old, New in guillemets. No card, heading or gate row is added. No New holds a draft pointer. Part 1, the five-projects draft and the L-14 draft are not edited (section 4 names the seams).

- designer: this file (t-9695). manifest-skip: builder manifest -- this is a spec-text draft with no builder card; the Lead applies the passages.
- base: the brief's HEAD `47266e6` (the Lead's `git rev-parse --short HEAD`). This worktree's branch ref (`.git/refs/heads/ccr-8f3f01ea-yyf9dt`) reads `7e0c974b`. Whether the spec parts differ between the two: environment check is outside this role's tools -- a tier with Bash is needed (`git diff --stat 47266e6 7e0c974 -- forge/specs/2026112*-spec*.md`). Every Old below was found exactly once by Grep on this working tree (trail).

## 0. Contradictions in the brief, answered here

1. Q11 (a) puts the shared-resource rule in `stand.md`. But `check_group` is written by the `plan` performer, and the `plan` craft column is `requirements, check-selection, levels, automate, regression` (part3 C3-2 stage table). Its G3.C critic reads the same pages (C4-2, F12). So `stand.md` reaches neither of them, and AR-10 asks for every check to be in the stage's page before work. Drafted: the rule stands once in `stand.md`, and `check-selection.md` carries one line pointing to it (A29 amends C2-3: PQ32, PQ33). Question Q12.
2. Q11 (a) says "one `check_group` or an order". No row field carries an order between groups: frame 2a has only the label, and C4-1 launches groups up to `parallel_max`. A cross-group order would need a new field with a producer and a reader, and R6 named none. Drafted: the order lives inside one group (the group runs its checks in the order the test plan states). Across groups, isolation is shown or the checks share one group. Question Q13.
3. Q3 (a) makes the receiving stage owe G3.1/G3.2. But `tests` leaves neither `expectations` nor `checks` (C3-2 stage table), so it could pay only by a reason or a pass. Drafted: while `plan` is unentered, `tests` gains the optional leaves `expectations` and `checks` for its own REQs. A3's amends line already adds `tests` + requirements (PQ5). Frame 2c also says "never X's author", and on direct entry the receiving stage is X's author. That sentence gets the exception (PQ1).
4. Q8 (a) has the operator answer case 3's question. But C0-4, C0-5, C2-8 and C4-7 say the operator answers stop questions only, and case 3's question is `critical`, not a stop. Drafted: C0-4's operator line also admits a question that a measuring card scripts by name (PQ25). C0-4 is not in the brief's card list. It is named here because it is in this draft's reach (Fix the class).

## 1. Scope, variety, invariants, checks, readers

Variety walk (frame section 1 axes):
- axis 9: touched. On a direct entry with `plan` unentered, one non-blocking `new_requirements` question is asked at the receiving stage's exit (A3) for REQs the performer wrote. Measuring runs only: the operator answers case 3's scripted question (C0-4, C2-8).
- axis 11: touched (held by role). Checks that share a mutable resource without isolation the performer can show go in one group. The G3.C critic judges this. An unknown resource is stated in the test plan, and code never reads it.
- axis 13: held. A first story with no `check_group` runs one group. A first direct entry asks as above.
- axes 1-8, 10, 12: variety: none -- no language, surface, runner, readiness, source route, destination, stand key or host is read. Key `stand` `sharing` stays whole-stand. The fixture's stand variants exist only in the forge measuring fixture.
- narrows: none. PQ1 narrows "never X's author" only where the stage leaving Y never runs. Before, such a debt had no payer.

Invariants touched and their change checks (DoD):
- frame 2c debtor ("never X's author") and C4-1 ("no debt ... owed by a stage that did not run"). Check: no New gives a debt to an unentered stage. The exception fires only when the stage leaving Y is unentered (PQ1, PQ2, PQ10).
- RULES Continuity ("Requirements ... an unconfirmed one ... reported as a gap") and A3's invariant "no late requirement is counted proven without ... `is_requirement`". Check: a REQ the performer writes on a direct entry is asked, and G6.4 shows it `unconfirmed` until her option (PQ6-PQ8).
- RULES Continuity ("Every field read has a producer"). Check: `key.yaml`, `fixture/` and `answers/case-3.md` are produced by the Lead under C2-8's owns, and read by C2-8, C4-7, `arm.py` and the critics. `check_group` keeps its producer, the stage-3 performer. The replay wall is produced by `docs_build.py facts` from the `runs` row and journal events.
- frame AR-27/AR-28 and RULES Measurement ("An unknown is never reported as a fact"). Check: an order-dependent winner, a failed control or an unplanted stand loss gives `unmeasured`, never a win (PQ13-PQ15, PQ20). A launch wall with no return gives `unknown` (PQ26).
- P8 and ruling Ж ("no pass in a comparison run"). Check: the gate-pass and revoke variants are never run inside the pair (PQ17, PQ22).
- RULES Universality, the two questions. Check: A29's answers change (PQ36, PQ37). Unchanged and still true: C3-3, A3, C4-1, A25 (the walls are package-internal facts) and C2-3. C2-7, C2-8 and C0-4 own no `factory/` path (forge measuring cards with no such lines). C4-7's `n/a` stands.
- `python -B forge/tools/refs.py check` green after apply (no `### <id> ` heading changes).

Checks added or altered (owner, class):
- direct-entry debtor: data (code), xref. The late test on direct entry (`late_confirmed`, the ask): data, presence. Her option: intent.
- G3.C shared resource: judgment (the G3.C critic, accepted at G3.P by the person), judgment (P27).
- both-order judging and control pairs: judgment (fresh critics). The order comparison and the `unmeasured` verdict: data (the Lead's compare of two judgment files), xref.
- key before runs (C2-6 K3, K4): data, xref. Planted loss vs infrastructure failure: data (the key row `planted: stand_loss`). Where it is unclear -> `unmeasured`.
- replay wall: data, presence (a facts number).

Direction of error and adversarial inputs (A3's question and debtor now gate direct entries; the critic's G3.C reading now gates grouping):
- Direct entry: errs toward a debt and a question. Cost: `tests` writes the expectation and the check, or a reason, plus one non-blocking question. Adversarial input: a performer adds its REQ as supplied (`obtained_by` naming a supplier) to skip the question. Residual: code reads `obtained_by` only, C3-2 asks for the supplier's id and words, and the G4.C critic opens the source.
- G3.C: errs toward a finding. Cost: one group runs slower than two. Adversarial input: a plan that claims isolation it does not have. Residual: the critic's judgment, plus A29 K8 at run time on a broken lease.
- Judging: errs toward `unmeasured`. Cost: the judging spend doubles, and no advantage is claimed on a split.
- Planted loss: errs toward `unmeasured`. Cost: a rerun when a real outage coincides with the planted one.

Readers (Lead-measured: each spec part's readers are `forge/board/plan.json` and `forge/refs.json` only, by `dispatch.py context --all --owns`):
- `forge/board/plan.json` -- unchanged (no title or id changes). `forge/refs.json` -- unchanged (ids and files). `forge/tools/refs.py` -- unchanged (it reads `### <id> `).
- blind spots of `critic.md`'s readers line: Grep `forge2-light-factory-spec` (-i) over READER_ROOTS less RECORDS -> `forge/board/plan.json` 97, `forge/refs.json` 14; `factory/` 0, `.claude/` 0, `measure/tools/`+`.github/`+`CLAUDE.md`+`AGENTS.md` 0 (same glob, positive control `worker duties` -> `CLAUDE.md` 2); `forge/owner-words.yaml` 14 is RECORDS. Transitive: `dispatch.py context` and `check_coverage.py` read plan.json ids only. Built path: `measure/autonomy/` and `measure/runs/autonomy/` do not exist (Glob `measure/{tools,autonomy,mybooks}/*` -> `arm.py`, `chat_gateway.py`, `seeded.py`, `price.py`). Pinned values: `measure/autonomy|autonomy/key|check_group|stage-chain-spike` (-i), repo-wide -> 16 hits in 8 files, all under `forge/specs/` (records). Short stem: none. Prose: drafts and reviews are history. Stale base: the base line.
- `measure/tools/arm.py` (C0-4): `answer` 0 hits (positive control `def ` 47). The `answer` subcommand is not built, so the reader is unchanged now and changes in the C0-4 build (PQ25 states the operator's practice, which no code filters).
- future files (Glob `factory/**` -> `factory/RULES.md`, `factory/data/secret-patterns.yaml`; no code reader yet): `gate-rules.yaml` debtor -> `exit_check.py` changes in the C3-3 build. `run_stage.py` direct-entry ask -> the C4-1/A3 build. `critic.py` G3.C reads frame 3's row text -> the C4-2 build. `check-selection.md`, `stand.md` -> `context.py` (the plan and tests contexts) and `critic.py`, unchanged as code. `docs_build.py facts` replay wall -> the A25 build (deferred). `context.py`, `run_stage.py` as `check_group` readers -> unchanged (the label's meaning holds; the grouping is the performer's).
- part 1, the five-projects draft and the L-14 draft: read by the Lead at apply (section 4). This file's Olds avoid their Olds.

## 2. Passages

### Q3 / N3 -- the direct-entry debtor

**PQ1** frame 2c, SCOPE BY SECTION. Old: «"each X has a Y" -> the stage leaving Y, never X's author; else the exiting stage.» New: «"each X has a Y" -> the stage leaving Y, never X's author, unless the stage leaving Y is unentered on the story's route (direct entry, C4-1); then the stage that wrote X owes it, as a supplied row's debts fall on its receiving stage (C3-3); else the exiting stage.»

**PQ2** part3, C3-3 Delivers, DEBTOR. Old: «G4.2, G6.2 -> `tests`); otherwise the exiting stage, never the author of X; debtor exited -> shortfall:» New: «G4.2, G6.2 -> `tests`); otherwise the exiting stage, never the author of X; the stage leaving Y unentered on the route (direct entry, C4-1: no launch, no `exits` row) -> the stage that wrote X owes it at its own exit (a REQ the `tests` performer writes on a direct `tests` entry owes G3.1 and G3.2 to `tests`, never to `plan`; A3 asks it); debtor exited -> shortfall:»

**PQ3** part3, C3-3 keys K13. Old: «no G4.1 debt on an invented row.» New: «no G4.1 debt on an invented row; a REQ the `tests` performer writes on that entry with no expectation or check -> G3.1 and G3.2 debts owed by `tests`, never a shortfall of `plan`; with its expectation and check written by `tests` -> met.»

**PQ4** part3, C3-3 test. Old: «X6 provisional | 2c, fix 1;» New: «X6 provisional | 2c, fix 1; direct-entry debtor {performer-written REQ -> `tests` owes G3.1/G3.2, `plan` owes nothing; supplied REQ -> its receiving stage} | frame 2c, A3, C4-1;»

**PQ5** part4, A3 amends. Old: «`tests` + requirements;» New: «`tests` + requirements (and, while `plan` is unentered on the route (direct entry, C4-1), + expectations, checks for the REQs it writes);»

**PQ6** part4, A3 The question. Old: «at the EXIT of the stage that wrote a late REQ (`seq > approved_plan_seq`)» New: «at the EXIT of the stage that wrote a late REQ (`seq > approved_plan_seq`; while `plan` is unentered on the route (direct entry, C4-1) and `approved_plan_seq` is `null`, every REQ the receiving performer writes is late -- its G3.1/G3.2 debts are the receiving stage's (C3-3 debtor), no shortfall to `plan`; a supplied REQ, `obtained_by` naming its supplier, is the supplier's and not asked (C3-2); G6.4 reads "late" the same way)»

**PQ7** part4, A3 edges. Old: «comparison -> the launching model answers from `answers/` by option id, never a pass;» New: «direct entry with `plan` unentered: a REQ the receiving performer writes -> owed and asked at that stage's exit, `unconfirmed` until `is_requirement` (invariant: no debt falls on an unentered stage, and no performer-written REQ is counted proven unasked); a supplied REQ -> not asked; comparison -> the launching model answers from `answers/` by option id, never a pass;»

**PQ8** part4, A3 keys. Old: «a performer-written `is_requirement` -> `unconfirmed`;» New: «a performer-written `is_requirement` -> `unconfirmed`; direct `tests` entry: a REQ the `tests` performer writes -> one `new_requirements` question at the `tests` exit, G6.4 `unconfirmed` until `is_requirement`; a supplied REQ -> no question;»

**PQ9** part4, A3 test. Old: «and K4' x stage;» New: «and K4' x stage, and "late" on a direct entry {a performer-written REQ while `approved_plan_seq` is `null` -> late, a supplied REQ -> not}; `f/tests/test_run_stage.py` row direct `tests` entry -> the `new_requirements` ask at the `tests` exit;»

**PQ10** part3b, C4-1 Move per state, direct entry. Old: «no debt or shortfall is ever owed by a stage that did not run.» New: «no debt or shortfall is ever owed by a stage that did not run: a requirement the receiving performer writes itself is owed by the receiving stage (G3.1, G3.2; C3-3 debtor), its expectation and check are written there, and it is asked as a late requirement at that stage's exit (A3).»

**PQ11** part3b, C4-1 keys K7. Old: «Z-15 open by its reason, the rest goes on.» New: «Z-15 open by its reason, the rest goes on; a REQ the `tests` performer writes itself -> G3.1/G3.2 owed by `tests`, one `new_requirements` question at its exit (A3), no shortfall of `plan`.»

**PQ12** part3b, C4-1 test. Old: «supplied case with and without effect | C3-2;» New: «supplied case with and without effect | C3-2; a performer-written REQ on direct entry -> owed by `tests`, asked at its exit | A3, C3-3;»

### Q9 / items 8, 9 -- control pairs and both orders (C2-7; C2-8 and C4-7 point here)

**PQ13** part2b, C2-7 Delivers. It applies after part 1 PG14 in meaning, not in text: control pair 2 needs the build on evidence. Old: «X/Y by lot, critic judges, Lead opens the key);» New: «X/Y by lot, critic judges, Lead opens the key); each comparison and two control pairs -- twin copies of one result (-> a tie) and a result beside its copy whose evidence names another build (-> the correct one wins; the build on evidence: A9, C4-4) -- judged in both orders (X/Y, then Y/X) by fresh critics holding one key; a winner that changes with the order, or a control pair judged wrong -> that comparison `unmeasured`, named, no advantage claimed;»

**PQ14** part2b, C2-7 keys. Old: «K4 no money figure.» New: «K4 no money figure; K5 a judgment file per comparison and order, the two control pairs among them; an order-dependent winner or a failed control -> `unmeasured`, named in `result.md`.»

**PQ15** part2b, C2-7 edges. Old: «unmeasured run -> rerun;» New: «unmeasured run -> rerun; an order-dependent or failed-control judgment -> judged again by fresh critics, both kept, `unmeasured` until both orders agree and both controls hold;»

**PQ16** part2b, C2-7 test. Old: «witness score rows and verdict line.» New: «witness score rows and verdict line, the judgment files in both orders and the two control pairs' verdicts.»

### Q4-Q8 / M1-M5 -- the autonomy pair in C2-8

**PQ17** part2b, C2-8 autonomy paragraph (Q4 key, Q5 fixture, Q7 witnesses, Q8 answers, Q9 judging). Old: «Matched autonomy control: one executor with the same craft versus the configured chain. Use the scenario in `reports/factory-design.md`, equal task-level caps and the same operator answers. Compare against a blind key. Keep the simpler route for equivalent evidence at lower cost. Repeat in C4-7.» New: «Matched autonomy control: one executor with the same craft versus the configured chain, on the scenario in `reports/factory-design.md` (section "Управляемая автономность"), with equal task-level caps and the same operator answers (K5). KEY: `measure/autonomy/key.yaml` in C2-6 key form, authored by the Lead from that scenario before any run (its commit precedes the first run row, C2-6 K3; no key byte in the fixture, C2-6 K4). Per case (three cases, three controls) it holds the expected result and the admissible evidence -- any authorized tool or order that yields it; for the old-build control "open, source kept" -- plus `judged_by: critic` and `expected from:` the design's lines. FIXTURE: `measure/autonomy/fixture/` in C2-6 input form (`task.md`, `input/`): case 1's applicable evidence; case 2's expectation, reachable only through an alternative authorized tool; a stand with a defective and a clean variant, each with its build identity; the planted stand loss after case 3's symptom (its trigger a key row `planted: stand_loss`); a spare stand for case 3's "another stand" branch; and the three controls. ANSWERS: `measure/autonomy/answers/case-3.md`, one file for both arms (fingerprint `answer set`). Run 1 of each arm answers "postpone" and run 2 "another stand: <the spare>". The operator answers that question and stop questions only, through `arm.py answer` (C0-4). A free-words entry is classed by the conductor (V4, C4-1); the single arm reads it itself. JUDGING as C2-7: both orders, the two control pairs, fresh critics and one key (this key). OUTSIDE THE PAIR: the gate-pass and revoke variants are live-mode witnesses (C4-1 K8, C4-3 K7, spec walk L-11), never run or scored here (`mode: comparison` refuses `passes`, frame 2a, ruling Ж). Results go in `measure/runs/autonomy/` (`result.md`, run rows, judgment files, operator answers). Keep the simpler route for equivalent evidence at lower cost (K5). Repeat in C4-7 with this key, fixture and answers unchanged.»

**PQ18** part2b, C2-8 owns. Old: «C:/QAFactory/forge2-repo/measure/runs/stage-chain-spike.md» New: «C:/QAFactory/forge2-repo/measure/runs/stage-chain-spike.md, C:/QAFactory/forge2-repo/measure/autonomy/, C:/QAFactory/forge2-repo/measure/runs/autonomy/»

**PQ19** part2b, C2-8 keys (Q6 / M3). Old: «K4 money grep 0 hits.» New: «K4 money grep 0 hits; K5 the autonomy pair: arm `single` (one executor: C0-5's prompt + the accepted pages, as C2-7's `free+pages`) and arm `chain` (the configured chain as walked above), `compare` equal in every field but the prompt (never against the C0-5 baseline), at least 2 fresh runs per arm (a fresh clone and context each, no reuse); per arm and run: meaningful findings and false conclusions (by the key), open risks named, `wall_s`, tokens, launches, questions to the person; decision line: equal key score (every case the same verdict in every run) and lower wall and tokens -> that arm's route kept, equal cost too -> `single`; `chain` kept only where its key score is higher or its cost lower; an `unmeasured` run or comparison -> rerun, no decision on it; K6 the key's commit precedes the first autonomy run row and no key byte is in `fixture/` (C2-6 K3, K4).»

**PQ20** part2b, C2-8 edges (Q5 / M2). Old: «(e.g. stand down at G2) -> named, counted unmeasured, never as zero,» New: «(e.g. stand down at G2; in the autonomy pair a stand loss the key does not plant (`planted: stand_loss`), which is an infrastructure failure, while the planted loss after case 3's symptom is case 3's input, scored by the key) -> named, counted unmeasured, never as zero,»

**PQ21** part2b, C2-8 test. Old: «witness: run rows, `compare` output, outcome line.» New: «witness: run rows, `compare` output, outcome line; for the pair, the key's commit before the first run row, the judgment files in both orders and the decision line.»

**PQ22** part3b, C4-7 opening bullet (Q4-Q9 inherited). Old: «- Also run the same-craft C2-8 autonomy pair as a separate release comparison, with equal task-level caps and the same operator answer script.» New: «- Also run the same-craft C2-8 autonomy pair as a separate release comparison, with equal task-level caps and the same operator answer script: C2-8's key `measure/autonomy/key.yaml`, fixture and answers file unchanged, its K5 arms, runs, metrics and decision line, judged as C2-7 (both orders, two control pairs); folder `measure/runs/phase4/autonomy/`; the gate-pass and revoke variants stay live-mode witnesses outside the pair (C2-8).»

**PQ23** part3b, C4-7 keys. Old: «K4 the acceptance line written per row with its cell.» New: «K4 the acceptance line written per row with its cell; K5 the autonomy pair as C2-8 K5 and K6 with the same key bytes (sha256 equal to C2-8's), its decision line in `phase4.md`.»

**PQ24** part3b, C4-7 test. Old: «witness score rows, `compare` output, labels file.» New: «witness score rows, `compare` output, labels file; the autonomy pair's judgment files in both orders and its decision line.»

**PQ25** part2, C0-4 Delivers (Q8; section 0 item 4). Old: «answers stop questions only through `answer`» New: «answers stop questions only through `answer`, and a question a measuring card scripts by name in its answers file (C2-8 case 3)»

### Q10 / item 13 -- replay timing (lands with A25)

**PQ26** part5, A25 Delivers, HANDOVER. Old: «per live replay its path (copy or reference), the command, the `needs_env` names, obligation and requirement, last result;» New: «per live replay its path (copy or reference), the command, the `needs_env` names, obligation and requirement, last result, and its replay wall (the `runs` row's `wall_s`, `replay_of`) beside the agent relaunch wall it stands in for (the full wall of the launch that made the manual pass, journal `launch` to its return, A1; no return -> `unknown`, never 0);»

**PQ27** part5, A25 keys, after K9. Old: «the row's path relative to the project root.» New: «the row's path relative to the project root; K10 the `test_report` facts carry per live replay its replay wall beside the manual pass's launch wall, a launch with no return -> `unknown`; on the project's scenario the replay of a manual pass on the build with the known defect -> red, on the fixed build -> green, a check whose verdict is visual -> `pending` (actions-only).»

**PQ28** part5, A25 test, the replay-run row. Old: «actions-only with or without a matching form leaves the verdict pending, missing env -> `setup_stopped`}» New: «actions-only with or without a matching form leaves the verdict pending, missing env -> `setup_stopped`, the replay on the build with the known defect -> red, on the fixed build -> green, a visual verdict -> `pending`}»

**PQ28b** part5, A25 test, the `docs_build` row. Old: «{replays in Left to you,» New: «{replays in Left to you with replay wall and launch wall (`unknown` when the launch has no return),»

### Q11 / item 10 -- checks sharing a mutable resource

**PQ29** frame section 1, variety walk. Old: «- axis 11: held by table|role -- stage 4 by requirement group;» New: «- axis 11: held by table|role -- stage 4 by requirement group; checks sharing a mutable resource (an account, a data set, a results folder) without proven isolation in one group (2a `check_group`; role judgment, G3.C);»

**PQ30** frame 2a, expectation field. Old: «`check_group` (optional label by the stage-3 performer: the stage-4 group that checks it; none -> one group; F42; readers `context.py`, `run_stage.py`)» New: «`check_group` (optional label by the stage-3 performer: the stage-4 group that checks it; none -> one group; expectations whose checks share a mutable resource -- an account, a data set, a results folder -- without isolation the performer can show take one `check_group`, the group running them in the order the test plan states (C2-4 `stand.md`, A29; judged at G3.C); F42; readers `context.py`, `run_stage.py`)»

**PQ31** frame 3, row G3.C. Old: «| G3.C | requirements vs sources; checks meaningful; pyramid; not one-to-one (advice: link ratio) |» New: «| G3.C | requirements vs sources; checks meaningful; pyramid; not one-to-one (advice: link ratio); checks sharing a mutable resource without proven isolation in one `check_group` (2a) |»

**PQ32** part8, A29 amends. Old: «C2-4 `stand.md` rule (`amend:A29`);» New: «C2-4 `stand.md` rule (`amend:A29`), including: checks that share a mutable resource (an account, a data set, a results folder) without proven isolation get one `check_group`, run in the order the test plan states (frame 2a), judged by the G3.C critic; key `stand` `sharing` stays whole-stand; C2-3 `check-selection.md` one line pointing the stage-3 performer and its critic to that rule (`amend:A29`, AR-10);»

**PQ33** part2b, C2-3 amended by. Old: «amended by: A4, A7, A8, A15, A25, A26, A31, A32, A33 (» New: «amended by: A4, A7, A8, A15, A25, A26, A29, A31, A32, A33 (»

**PQ34** part8, A29 keys, after K12. Old: «L1 busy at S7 -> the state recorded, nothing launched.» New: «L1 busy at S7 -> the state recorded, nothing launched; K13 two groups whose checks change one account's settings, no isolation shown, on a `free` stand -> a G3.C finding; in one `check_group` in a stated order, or with isolation shown -> no finding (judgment, P27).»

**PQ35** part8, A29 test. Old: «`f/tests/test_run_tests.py` rows {timeout -> unknown marked, state printed at start} | row 4.» New: «`f/tests/test_run_tests.py` rows {timeout -> unknown marked, state printed at start} | row 4; K13 is judgment, with no code row: witness a stub test plan with two groups on one account and the G3.C critic's finding (C2-6 set form) | frame 2a `check_group`, G3.C.»

**PQ36** part8, A29 project differs. Old: «how many groups run at once -> key `parallel_max` (К);» New: «how many groups run at once -> key `parallel_max` (К); which accounts, data sets or folders the checks share and whether they are isolated -> the performer finds it in the project and states it in the test plan, and the G3.C critic judges (no key, no closed resource list);»

**PQ37** part8, A29 free agent. Old: «the default `one` is that pace.» New: «the default `one` is that pace, and putting checks on one shared account in one group keeps that pace on a `free` stand.»

## 3. Test lines per changed card (each is the card's own `test:` passage)

C3-3 PQ4; A3 PQ9; C4-1 PQ12; C2-7 PQ16; C2-8 PQ21; C4-7 PQ24; A25 PQ28, PQ28b; A29 PQ35. C0-4 has no row: PQ25 states which questions the operator answers, a practice no code filters (`arm.py answer` resumes with a file either way). Its witness is C2-8's answers file and run rows. The frame and C2-3 (amended-by only) have no test line of their own; the cards above are their readers.

## 4. Seams (one writer per passage)

- part 1, C3-3: PG25 (predicate list) and PG35 (test, Old «G4.1 live link, supplied and stale inputs | A23, C3-2;»). Here PQ2 (DEBTOR), PQ3 (K13) and PQ4 (the same test line, Old «X6 provisional | 2c, fix 1;»). The substrings are disjoint, so either order applies.
- part 1, C4-1: PG26 (`stopped`), PG27/PG28 (`refused`), PG29 (K8) and PG30 (the keys sentence; both on the line that holds K7), PG31 (project differs), PG36 (test, Old «pass binding, its controls, `after_critic` return | C4-3;»). Here PQ10 (direct-entry bullet), PQ11 (K7) and PQ12 (test, another substring). All disjoint.
- part 1, frame: PG32 (G4.2 row) and PG33 (2a `refused` row). Here PQ1 (2c), PQ29 (section 1), PQ30 (2a field line) and PQ31 (G3.C row). All disjoint.
- part 1 PG14 (`product_build` on evidence) is a meaning prerequisite of PQ13's control pair 2. With part 1 not yet applied, that pair compares the builds the evidence states.
- part 1 PG12 (`pending` as a C4-4 result state): PQ27/PQ28 use A25's existing "pending" and agree with it.
- five-projects draft (frozen, L-153): P58-P60 sit in A25 Delivers (evidence folder), project differs and K9's head. PQ27's Old is K9's tail after P60's Old, and PQ26/PQ28/PQ28b use other substrings. All disjoint, so no applies-after passage is needed.
- L-14 draft (frozen, L-152): F2-a (A29 (b)), F2-b (A29 (c)) and F2-c (K4) are disjoint from PQ32-PQ37. Once L14-7 lands, PQ17's conductor class for a free-words entry is its `go_on_without`, and no text here changes.
- No passage of part 1 or of a frozen draft holds a gap these forks close, so no "applies after" text passage was needed.

## 5. Siblings

- The C2-6 key form is shared by C2-8 (PQ17, PQ19) and C4-7 (PQ22, PQ23, same key bytes). C2-7 keeps LR2-1's key and gains both orders (PQ13). C2-6 itself is unchanged: its K3 and K4 are cited.
- A29 `stand.md` and the frame `check_group`: PQ29-PQ37 go together. C2-4's body is unchanged, since A29's amends line carries the rule, as for its other page rules.
- Both-order judging, analog outside the brief: B1/B2 (part4b, F3: "X/Y by lot", `unsure` by a second blind critic) judge forge role arms by lot in one order. That is another pile's zone, so it is offered as question Q14.
- The operator-answers class: C0-4 (PQ25), C0-5 ("answers stop questions only"; its runs script no other question, so it is unchanged), C2-8 (PQ17), C4-7 (PQ22; its main runs are unchanged).
- Debtor class: frame 2c (PQ1), C3-3 DEBTOR (PQ2) and its supplied-row cell (already "never on an unentered one", unchanged), C4-1 (PQ10), A3 (PQ5-PQ9). G4.2 and G6.2 owed by `tests` are unchanged (`tests` is the receiving stage).

## 6. Small choices closed

1. The autonomy results live in `measure/runs/autonomy/` (C2-8) and `measure/runs/phase4/autonomy/` (C4-7, inside its owns), beside the existing run folders.
2. Arm `single` = C0-5's prompt + the accepted pages (C2-7's `free+pages`), so both arms share the craft. The only difference is the prompt.
3. A fresh run = a new clone and context, with no reused run row (C2-6's reuse rule is not borrowed).
4. The planted loss is told from an infrastructure failure by the key row `planted: stand_loss` (its trigger). Any other loss counts as infrastructure.
5. The case-3 branches are split across runs (run 1 postpone, run 2 another stand), so 2 runs per arm cover both.
6. The direct-entry "late" test is defined once, in A3's question (PQ6), and G6.4 reads it. The global derivation in frame 2a ("none while `null`") is kept, because a waived G3.P also leaves `null` and confirms at G6.P.
7. The replay's relaunch wall = the full wall of the launch that made the manual pass, test intervals included (A30's full clock), because that is what a relaunch would spend.

## 7. Questions (each with a recommendation; drafted as recommended)

- **Q12** (section 0 item 1: the reach of the `stand.md` rule). (a) Drafted: the rule once in `stand.md`, plus a one-line pointer in `check-selection.md`. (b) Add `stand` to the `plan` craft column. Cost: the whole page on every plan run. (c) Put the rule in `check-selection.md` and have `stand.md` point to it. This departs from R6's words. Rec (a).
- **Q13** (section 0 item 2: "or an order"). (a) Drafted: the order lives inside one group; across groups, isolation is shown or the checks share a group. (b) A new optional expectation field `after: <check_group>`, read by `run_stage.py`. Cost: a new producer, reader and test, plus a second scheduling rule beside `parallel_max`. Rec (a).
- **Q14** (section 5: B1/B2 judge by lot in one order). (a) A forge node for B1/B2 to judge in both orders with a twin control, with an executor named by the Lead. (b) Leave B1/B2 as they are. Cost of (b): position bias in role calibration goes unmeasured. Rec (a). This is not drafted here (another pile's zone).

## 8. Trail

Read: part 1 whole; `factory/RULES.md` whole; `factory-design.md` up to "Где лежат детали" (including "Что проверить до реализации" and "Управляемая автономность"); both walks whole; frame section 1 (invariants, variety), 2a, 2c, 3 (G3.1, G3.2, G3.C, G4.1); part2 C0-4, C0-5; part2b C2-3 (head), C2-4, C2-6, C2-7, C2-8; part3 C3-2 stage table, C3-3; part3b C4-1, C4-2 keys (K7), C4-3 keys, C4-7; part4 A1 (head, MEASURES), A3; part5 A25; part8 A29 and its section 4/5 lists; the L-14 draft's passage list (sections 3-5); the five-projects draft's passage list; `dispatch.py` READER_ROOTS, RECORDS; `critic.md` readers lines; `.git/HEAD` and its ref.

Measured (Grep on the working tree, `-o` content, Olds as escaped alternatives; each hit is its own positive control):
- frame 4/4 (PQ1, PQ29, PQ30, PQ31); part3 3/3 (PQ2-PQ4); part4 4/4 (PQ6-PQ9) plus PQ5 1; part3b 6/6 (PQ10-PQ12, PQ22-PQ24); part2b 9/9 (PQ14-PQ21 Olds, PQ13 Old) plus PQ33 1; part2 1/1 (PQ25); part5 3/3 (PQ26-PQ28) plus PQ28b 1; part8 5/5 (PQ32, PQ34-PQ37). Each was found once, at one line.
- `K\d+[^K]{0,60}revoc` over part3b -> 0. The positive control `revoc|revok` -> 14 hits. Reading line 58 found C4-3 K7's "a revocation stales the pass" (PQ17's witness).
- `by lot` (-o) over the spec parts -> part2b C2-7, part4b-2 F3 (B1, B2), part4b F3 (Q14).
- `leaves[^.]{0,160}(refus|record\.py)` over part3 -> 1 unrelated hit; `stage's \`leaves\`` -> C4-2's critic context only. Whether `record.py` refuses a row outside a stage's leaves: `estimate, not verified`. PQ5 adds the leaves either way.
- READER_ROOTS Greps and the pinned-value Grep as in section 1 readers. `arm.py`: `answer` 0, `def ` 47.
- Glob `factory/**` -> 2 files; Glob `measure/{tools,autonomy,mybooks}/*` -> 4 files in `measure/tools/`.
- size: no shell; `estimate, not verified`: under 40,000 B by section lengths. The Lead runs `wc -c`.
