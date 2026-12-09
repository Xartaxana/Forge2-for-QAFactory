Frame spec: forge 2 and the light QA factory, phases 0-4 (t-1913, F19; r1 = t-1916, r2 = t-1920, 25.11.2026). Plan: `docs/tasks/specs/20261125-forge2-light-factory-plan.md` v1.4. Review: `docs/tasks/specs/reviews/t-1915-forge2-plan-critic.md`, `docs/tasks/specs/reviews/t-1919-forge2-frame-r1-rereview.md`. Card bodies: parts 2, 2b (phases 0-2), 3, 3b (phases 3-4).

Amended by cards A, B (parts 4, 4b): see their `amends:` lines.

## Revisions
- r1 (t-1916): 22 fixes of t-1915, card bodies moved out -- see commit 12a00c2c8
- r2 fix 1 -> due at first `exit`; debtor leaves the missing part; `group`; D2 G1-only -> 2a, 2b, 2c, 3
- r2 fix 2 -> section `expectations` keyed by requirement id; ids kept -> 2a, 2b, 3
- r2 fix 3 -> preview before the critic; D1, G6.1 `after_critic` -> 2c, 3
- r2 fix 4 -> moves: `after_critic` debts, G4.5, conductor target, no-critic fixes; F60 -> 2a, 3, 7
- r2 fix 5 -> `passes` only by `ask.py`, `probes` only by `critic.py` -> 2a, 2c
- r2 fix 6 -> section `reason_verdicts` for X6, `dashboard.py` -> 2a, 2c, 2f, 3
- r2 fix 7 -> named reason "executed by agent, no evidence" -> 1, 2c
- r2 fix 8 -> comparison|night roots only from launch-time knowledge -> 2e
- Lead at r2 acceptance -> part forks F41 (`when` values), F42 (`check_group`), F43 (`decisions`), F60: option (a); bodies in P2b, P3b -> 2a, 2c, 4, 7

## 1. Frame and invariants

**Layout of `C:/QAFactory/forge2-repo`.** The SHIPPED FACTORY is `factory/` only; the rest is FORGE 2. Files inside are named by the owning card (section 4).

| Path | Part | What (card) |
|---|---|---|
| `README.md` | forge | rewritten by C0-1 |
| `CLAUDE.md` | forge | the ONE worker rules file (C1-1) |
| `forge/` | forge | rules, budgets, baselines, calibration, specs, `tools/`, `tests/`, `hooks/` (C0-1, C1-*) |
| `.claude/settings.json` | forge | hook registration, placed by the Lead (C1-5) |
| `.claude/agents/` | forge | thin role files: tools, model, pointer into `CLAUDE.md` (C1-1, F16) |
| `.github/workflows/ci.yml` | forge | CI (C1-6) |
| `logs/journal/` | forge | written only by `forge/tools/journal.py` (C1-4) |
| `measure/` | forge | `mybooks/`, `ao3-wrapper/`, `tools/`, `runs/`, `seeded/` (C0-*, C2-6..8, C4-7) |
| `factory/` | FACTORY | `craft/`, `data/`, `templates/`, `tools/`, `hooks/`, `skills/` (C4-9), `tests/`; English only |

In a project the package is installed at `<work_root>/factory/` by `factory install` (C4-14), and the factory writes its own record under `<work_root>/` (2a, 2f, 2g); documents and evidence a person reads go to the places of keys `docs_place` and `evidence_place` (C3-6; default under the story folder; ruling А); test code goes where the project keeps its tests: the performer finds the place and proposes it in the test plan, the person confirms it as a root of key `repositories` (2e; ruling Г).

**Tool names and data syntax (D-40).** A tool name in this spec (`record.py`, `run_stage.py`) is a command name: its extension names no language and the names stay (W-387). Factory code is Go on the standard library (`factory/RULES.md`, Writing factory code); every tool and hook is a subcommand of one executable, invoked `factory <tool> ...` with the extension dropped (`factory record add ...`), `factory` being the executable for the host's system (C1-8); a card's `python -B factory/tools/<x>.py` reads so. A code path a card owns (`f/tools/<x>.py`, `f/hooks/<x>.py`) names the Go package of that subcommand, `factory/tools/<x>/` or `factory/hooks/<x>/`, with `main` in `factory/cmd/factory/`; its test file (`f/tests/test_<x>.py`) is `<x>_test.go` beside the package (Go practice, W-387). A `.yaml` data file holds JSON syntax read with `encoding/json`, its name unchanged (W-387): where a card says YAML (rows as a YAML list, the YAML reader, broken YAML, YAML on stdout) read JSON; S11's `surrogateescape` reads: each byte that is not UTF-8 maps to U+F700 plus the byte before the JSON reader and back per scalar. A Python mechanism a card names (an `ast` import list, `python -B`, `-u`) reads as its Go counterpart with the same outcome; one with no counterpart is a question to the Lead at build.

**Invariants kept** (how -> what shows it broken).
- AR-7, P1, FR-47: no tool is the only road but each store's writer (AR-14); a run by another road counts with `obtained_by`; manual "passed" evidence is tool-recorded (P26), else reason "executed by agent, no evidence" (why; 2c) -> a run refused for its road; agent-written proof.
- AR-6, P5: use any sufficient authorized read route. Record the original material with provenance -> a summary standing in for the source.
- AR-8, W-353: `context.py` hands the stage its sections, pages and commands and never forbids gathering more; rows past the host window go by reference, never cut, never a launch refusal -> a performer searching the package; a launch refused for size.
- AR-9, P15, FR-1, FR-2: a refusal names the expectation and a door the refused party has; a person's word passes it -> a doorless refusal.
- AR-10, FR-38: every check is in the stage's page before work (F12) -> a debt the page never named.
- AR-11: stage start load one number under F9 -> an unreported overrun.
- AR-12, P11, FR-55: friction measured each run (C4-6) -> a dearer stage, unreported.
- AR-13, AR-14: `record.py` one reader/writer -> another writer.
- AR-15: one secret table (`secret-patterns.yaml`) for both hooks -> a second table.
- AR-16, FR-6..10: every text to the person via `ask.py` -> a stop message built elsewhere.
- AR-18: `exit_check.py` one output shape -> a second refusal format.
- AR-20: forge ratchets only shrink, raises named -> a silent raise.
- AR-21, P4: findings whole; context by code -> a retold handoff.
- AR-22: W1 walks sections and typed fields -> CI red.
- AR-23: every required section has an empty outcome -> a pass on silence.
- AR-24, FR-8, FR-9: answers verbatim, with executor -> an answer with none.
- AR-25, AR-17, P3, P22: every stage state has a move (2a); the unknown goes to one conductor seam -> a dead end.
- AR-19 (narrowed): one exit check, one handoff form -> a check outside `gate-rules.yaml`.
- AR-26, P23: a live requirement carries traceability to delivery -> a check with no live requirement (G4.1, A23).
- AR-27, AR-28, FR-59, P21: an unknown never passes, is reported by name; three outcomes -> `0` or green for an unmeasured fact.
- AR-29, P27: code judges shape, joins, presence; meaning by critic or person; unlisted reasons routed up -> code judging meaning or wording.
- P13, FR-4: a person's word, never the launching model's, passes any gate (`passes`) except D1, whose door is the critic's read of the file as it is (frame 2c); a person's standing word (key `stops_waived`, source `answer:<qid>` only; C3-6) waives the stops with a `waived` row, never G6.P, never a question asked as `critical` (decision 1, D-38) -> an unpassable gate; a pass in a comparison run; a waiver from a found entry; a skipped G6.P.
- Universality (`factory/RULES.md`): every form is a default; precedence: the person's word -> the project's practice found by the performer -> the factory's default (plan decision 3); a practice never widens rights (roots, outward writes, secrets, raised ceilings, waived stops stay the person's word) -> a project's form refused; a default taken silently.
- P20, FR-58: expectation never from code -> an expectation sourced from the implementation.
- P16, P17, P19, P28, P29: pyramid, WHAT in cases, many-to-many links, automate what reruns -> G3.C finding on the checklist, G4.C finding on the group's cases and autotests (W-415JGZ); conformance to the approved checklist is per obligation, never one test per case (P17).
- P24 and W-224 in the default story pass: execute checks for the story, determine blast radius and hand over the affected existing regression with its commands and stand requirements. A separate run request uses permitted tools in the agreed scope and returns actual results and gaps.
- P26, P30: code records evidence; the critic's probe breaks the value (G4.C) -> agent-written evidence.
- P31: one launcher, one record writer, one arm launcher -> a second road.
- P7, FR-52: the free agent's model in comparisons -> model mismatch in the journal.
- P8, FR-53: comparison runs leave no trace (clone, hook, no permission) -> an outward write.
- P18: tokens and time in files, money at display (F7); two-source equality phase 8 -> money in a file.
- FR-33: behaviour change accepted by a live comparison run -> merged on unit tests alone. FR-12: no phrase list over wording (F13).

**Variety walk** (`architecture.md` § A forms):
- axis 1: held by key -- commands, `repositories` (C3-6); unknown value -> performer finds and records the command; no code reads the language.
- axis 2: held by entry|role -- surface kind is an open knowledge entry (2g), no code reads it; unknown value -> performer judges; reason "no tool for this surface".
- axis 3: held by key|role -- test command, test roots (found by the performer, proposed in the test plan, confirmed by the person), `test_timeout_s` (a default); the runner-form table (C4-4) is a helper, never a condition of writing or counting a run; unknown value -> raw output kept, summary `unknown`, the critic judges the result against its evidence at G4.
- axis 4: held by table|role -- `readiness`; unknown value -> performer judges as assumption; reason "code not written yet".
- axis 5: held by role -- every source route; the person's standing instructions on where sources live (W-359, knowledge) are read first; unknown value -> attempt recorded, else "source unavailable".
- axis 6: held by key|table -- destination and form per result kind (cases, bugs, report, person documents): key `accept_target` (C3-6: the person's word, or the project's own way found by the performer -- its case manager, tracker, report folder) and key `docs_place` for documents -> the default `md` row (C3-7) and default forms (C3-5); the run names, per result kind, which it took. Cases (W-415JGZ, R12): the form is taken at stage 4 by the case author, or at stage 5 by the analyst on the same road (her word -> the project's form found -> `export-cases.md`; the group's cases' `form`, when they exist, is that road's result; A26 STAGE 5, W-416JGZ) (C3-2, each `cases` row's `form`), the destination at delivery; mapping a case's parts onto the destination's fields, or re-laying them in a form word given after stage 4, writes no content (C3-7). Unknown target -> keep the `md` preview and use any authorized project tool; a target row with `outward: true` (C3-7), a place outside the granted roots or any publication -> the 2e road and X5 (a project folder inside them is a project place, A2) (a person's permission; never in comparison or night); the `md` preview is not outward. Name what was actually delivered, where.
- axis 7: held by key|role -- stand keys, raise permission; unknown value -> "no environment" with the attempt.
- axis 8: held by table|role -- host profile (C4-5): shipped for a known harness; for an unknown one assembled at the profile step by the session from the harness's documentation (AR-2), accepted point by point by the probe (AR-29), bound to the profile, harness version and registration (C4-13); unknown value -> unproven point, floor at stage exit; launch unproven or stale -> the agent-led path (C4-1).
- axis 8: the automated runner is the factory executable for the host's system (C1-8, A19 r2); where none runs (no binary for the system, blocked by its protection), ask once and keep an agent-led path with the available craft and tools, the agent following the route's stages, craft pages and critic step by its own discipline, less reliable, said once (C4-1, W-403JGZ).
- axis 9: held by table|key -- stops in stage rows, question forms, key "who answers"; key `stops_waived` (C3-6) waives the stops with a `waived` row, never G6.P, never a `critical` question (decision 1, D-38; 2a `at_stop`); unknown value -> answer verbatim, conductor.
- axis 10: held by key -- person-doc language (F4); package text English.
- axis 11: held by table|role -- stage 4 by requirement group; checks sharing a mutable resource (an account, a data set, a results folder) without proven isolation in one group (2a `check_group`; role judgment, G3.C); context over the window -> rows by reference (C3-2), the conductor may split a group; unknown value -> one group; key `parallel_max` a default (2b).
- axis 12: held by role -- start with functional craft; later craft follows project risk or an explicit request (plan phases 11–15).
- axis 13: held by key -- first story without onboarding; no state from the old factory (owner 25.11).
- Thresholds (ruling К): the factory's own loops (fix rounds, relaunches, follow-up questions, rewrites) stay data rows; when one fires the work is kept, the rest named, a person's word continues. The project's testing-policy thresholds (reruns before `flaky`, parallel groups, test timeout) are defaults its practice or the person's word replaces.
- AR-1: closed variety of the factory's own record language (routes, reasons, expectation kinds, red causes, rungs, gate rules, empty outcomes, states) is rows, one loader `rows.py`; reasons, kinds, causes and rungs each carry `other` (own words), never refused, provisional (X6; ruling Д). A project's vocabularies (levels, severities, splits by environment) are default rows its words replace with no factory change -> a value list in code; a project word refused.
- AR-2: performer judges open variety; debt with a door at exit only; unlisted reasons routed up -> a mid-stage refusal, silent default, dead end.
- AR-3: keys have `default`, `absent_means` -> a key with no row. AR-4: a stored or printed path is relative to the project root (under a root she granted outside it: that root's literal plus `/`-segments), made and read only by the one path resolver, whose one project-marker walk finds the root (C4-15); `record.py check` names any other -> an absolute path stored outside her word, or a path joined, split or found by hand. AR-5: one `host_adapter.py` -> a harness name in code (C1-2).

## 2. Shared contracts

### 2a Story record (`<work_root>/stories/<id>/record.yaml`, beside `docs/`, `evidence/`, `runs/`; schema `factory/data/record-schema.yaml`)
- Header: `story`, `route`, `follows` (optional; route `none` only: the `routes.yaml` id the agent-led session follows, else absent; C4-1), `schema`, `seq`, `mode` (`live|comparison|night`, set at init by the launcher), `stages` (state below + since, and how its stop closed: `stop_closed: answered|waived` and `stop_answer: <answer id>`, written by `run_stage.py` only on the move out of `at_stop` to `exited`; any other move to `exited` leaves them as they are; a stage with no stop asked has neither; a stop re-asked after a reopen overwrites both), `approved_plan_seq` (`null` before approval and after "intent changed").
- Places: `docs/` and `evidence/` beside the record are the defaults of keys `docs_place` and `evidence_place` (C3-6: inside roots the person granted `any`, a found project folder there a project place (A2: under a `product` root it waits for her yes at G6.P); outside them person only, decision 8); the record, `runs/` and the journal stay internal (ruling И).
- Sections: `sources`, `understanding`, `requirements`, `expectations`, `checks`, `cases`, `tests`, `links`, `runs`, `results`, `evidence`, `probes`, `reds`, `bugs`, `questions`, `passes`, `permissions`, `reason_verdicts`, `decisions`, `findings`, `critic_findings`, `factory_findings`, `assumptions`, `unknowns`, `knowledge_writes`, `launches`, `exits`, `shortfalls`, `delivery`, `outward_writes`.
- Row: `id` (`<PREFIX>-<n>`), `seq` (global, monotonic), `stage`, `by` (agent + role), `from`, `supersedes` (optional), `state` (`live|stale`), `obtained_by`, `group` (`record.py` sets it from the launch); typed fields:
  - requirement: `text`, `source` (stage 1); id kept (AR-26). expectation (stage 3, `from` its requirement; one live each, else `revise`): `requirement`, kind (C3-8 or `none`), `readiness`, `check_group` (optional label by the stage-3 performer: the stage-4 group that checks it; none -> one group; expectations whose checks share a mutable resource -- an account, a data set, a results folder -- without isolation the performer can show take one `check_group`, the group running them in the order of its check list as that list reaches the stage-4 group's context, in record order (C3-2 `context.py`; no order field) (C2-4 `stand.md`, A29; judged at G3.C); F42; readers `context.py`, `run_stage.py`, `exit_check.py` D1 and stage-4 scope, `docs_build.py` facts `--group`, `critic.py` G4 checklist; the group of a check is read through one function, `record.group_checks(story, group)`, the stage-4 groups through one, `record.stage_groups(story)` (C3-1)).
  - check: `requirement`, `level` (the project's level word, any word, never refused), `rung` (the pyramid rung the performer maps it to: a row of C3-1 `levels` or `other: <words>`, provisional per X6; P16, P19), `mode` (auto|manual|person|none; internal), `variant` (optional: the project environment the check runs on -- test, dev, stage, a mock stand -- a name key `stand` `variants` declares (A9), else refused with the declared list; absent -> any declared variant for evidence, unit `default` for the lease (A29); W-402JGZ), `executable_where`, `then`. OBLIGATION = one Then of a check (plan V19), id `<CHK-n>.<k>`; `links` (many-to-many) and `results` key on obligations. case (section `cases`, written at `tests` by its case author, its one writer there, who lands a supplied case first, C3-2; W-415JGZ; and after G4.C added or reworked at `reds` by the analyst, the `reds` performer, its one writer there, A26 STAGE 5; W-416JGZ): `checks` (the check ids it expands: one by default, more where the project's practice groups), `path` (the file holding its text in the form taken; default under `<story>/cases/`), `place` (optional: its id or heading in that file), `form` (`word:<answer id>|project:<path or place>|default`), `sha256` (of its file, by `record.py` at add and revise; compared at G4.C's context and at delivery); `from` its first check, so a revised check stales it; a change is a `revise`; its text (start state, preconditions, data, steps each with its expected result, the requirement covered) lives in the file, read by roles, never by code (AR-29); a case written or revised by a later stage keeps that stage in `stage`; a rework from a later stage saves its file at a new `path`, so the row it supersedes keeps the judged file at its `path` with its `sha256`; the mark is derived from `stage` and `supersedes` (C3-5 facts), never written: a live row with `stage: reds` is the analyst's, created when its chain holds no `tests` row, else reworked, its judged version the chain's latest `tests` row; a live row of any other stage is listed by its stage, no analyst mark.
  - probe (critic only): `test`, what broken, `failed|survived|impossible`. question: `form`, `text`, `holds` (ids its answer gates; performer judgment), `answer` verbatim, `executor`, `permits` (optional: the literal scope a leave question asks, C4-3; readers `ask.py`, the critic), `closed` (`shown` on a `notice` only, written by `ask.py`; reader C3-5 Open questions). pass: `rule`, `rows`, `words`, `speaker`, `stop`. permission (writer `ask.py` only, from a trusted live answer, C4-3): `action` (`write|publish|branch_switch|secret_write`), `paths` (literal paths in the resolver's one stored form, `..` and links resolved, written by `ask.py` and read by `permitted` alike, C4-15; an entry ending in `/` holds the paths under it) or `target` (`publish`: the `delivery` row's `target`, a `delivery-targets.yaml` row id, C3-7; `branch_switch`: a named working tree and branch; `secret_write`, SD-1: the id of the secret row `hits` named, held together with `paths`, the one file on which it opens that row, never the value), `opens` (`publish` only: absent by default, the one delivery launch after G6.P; `story` opens the write in the story's launches and its session, C4-3, C4-5, W-400JGZ), `story`, `question` (the answer it came from), `words` (verbatim), `speaker`; the scope is the performer's judgment in the question (`permits`), never derived from words by code (AR-29); revoked like a pass, history kept (C4-3); read only through `record.permitted` (C3-1). outward write (section `outward_writes`, prefix `OWR`; writer the `outward_write` hook alone, through `record.note_write`, C3-1, C4-5): `path` (the event path as the one string `host_adapter` gives through C4-15 `Rel`, the one `observe.py` writes to world's observe log (C3-4): the stored form under a granted root, `outside: <resolved>` under none, C4-5). One row per path of an event the hook allows because `permitted` held each of its outward paths; none for a write the roots allow without a permission (A2: under `work_root` or a `tests` root, a `test_form` match, a new file of the story in a project place), a refusal, a publication, a `secret_write`, or in `mode: comparison|night`. The row's own `seq` is the allow's moment, the `at` X5 reads (C3-3); a row is the allow, not proof the write landed. `stage` outside a launch: `none: outside a launch` (C4-4's form for `attempt`). Never revised or staled; not required (no `empty:` row). The allow's journal line stays a measurement (2f, D-41). shortfall: what, `producer`, open|closed. critic finding: `gate`, `about`, `round`, open|fixed|to_report (`findings` = performer observations, F1). reason verdict: `about` (the `other` row), `accepted|returned`, `by`; latest live decides; `returned` -> shortfall on its stage. launch (section `launches`, prefix `LCH`; writer `record.note_launch` alone, called by the code that starts the launch: `run_stage.py`, and `critic.py` for a critic launch, C3-1, C4-1, C4-2): `kind` (A1's launch kind), `agent` and `role` (as the launch's env and line give them, so `<agent>:<role>` is the `by` of rows written under it), `knowledge_given` (the ids `context.py` printed, `[]` when none; absent on a critic's and the conductor's launch); `stage` and `group` the launch's. One row per launch, written before its launch line starts, in every mode; never revised or staled; not required, so no `empty:` row is owed. A gate reads a launch only here, through `record.launched` (C3-1), never the journal (2f, D-41).
- Derived, never stored (AR-10): after approval = `seq > approved_plan_seq` (none while `null`); late = after approval, or a requirement or expectation written by a stage after `plan` on the route while the record holds no `exits` row of `plan` (C4-1 direct entry: a skipped stage stays unentered; a waived G3.P exits `plan`, so there none is late while `null`); superseded = a live row names it in `supersedes` -> out of the live set, its `from` dependents stale; `supersedes` never propagates stale.
- Field readers (AR-22): the schema lists `readers` per typed field (W1). expectation `readiness` -> `run_stage.py` (not-implemented: written, not run), `docs_build.py` "Left to you"; `executable_where` -> `run_tests.py`, `docs_build.py` "Left to you"; check `variant` -> `exit_check.py` (G4.2, G6.2), `docs_build.py` (checks by environment), `record.py` (variant rule), `run_stage.py` (A29 unit).
- Empty outcome: `empty: <kind>` from `factory/data/empty-outcomes.yaml`.
- ONE writer `factory/tools/record.py`: `init`; `add` (a batch per call, all or nothing: a bad row refuses the batch, every bad row named); `revise` (new row, `supersedes`; meaning changed); `stale` (over `from`); `empty`; `check`. Content is the performer's; groups F11. It takes `permissions` only from `ask.py` (a trusted live human answer choosing its question's `allow` option; C4-3), `passes` only from `ask.py` (its `stop` names a question with a trusted live human answer scoped to that gate and holding the verbatim `words`; C4-3), `probes` only from a `critic.py` launch, `reason_verdicts` only from `critic.py`, `ask.py` or the conductor; `critic_findings` round rows (with `doc_sha256`, one per document read, with a finding or none) only from a `critic.py` launch; a performer's `add` there: refused, door a question row. `outward_writes` only through `note_write` (the `outward_write` hook's allow, C4-5); an `add`, `revise` or `stale` of it is refused, door "make the write under her live `permissions` row (a write tool in a launch; outside one a command naming `FACTORY_STORY=<id>`, C4-5 K2): the hook records it". `launches` only through `note_launch`; an `add`, `revise` or `stale` of it is refused, door "a launch is recorded by the code that starts it: start the work through `run_stage.py`". In `mode: comparison|night` it refuses `passes` and `permissions` rows, door "stop named in the report; the gate stays". (Ruling Ж.) Content is never refused for size or encoding (ruling Л, S11): a scalar that is not UTF-8, or is over 65536 bytes, is kept byte for byte in a `.bin` beside the record with its sha256, the row holding the link; only a structural YAML error refuses a batch.
- Readers: `context.py`, `exit_check.py`, `world.py`, `docs_build.py`, `run_stage.py`, `critic.py`, `ask.py`, `dashboard.py`; the `outward_write` and `secrets` hooks and `evidence.py replay` through `permitted` (C4-5, A25), the `outward_write` hook writing only through `note_write` (C3-1).
- Plan 1b needed: N1 W1; N2 X1; N3 `context.py`; N4 G4.1, G4.3, after-approval; N5 `shortfall`. Found: F1 `findings`/`assumptions` + `about`; F2 tool-written runs, evidence, probes, answers; F3 X3; F4 X2; F5 critic gates + late rows (2c).
- Absent: stage 1 not started; other readers refuse, door `record.py init`. Unreadable: error with door `record.py check`; never empty (AR-28).

**Stage states** (`run_stage.py` takes every move):

| State | When | Move |
|---|---|---|
| `waiting` | required inputs in scope pending | launch when applicable prior or supplied inputs are ready |
| `open` | launched | performer works, may call `exit_check.py`, asks exit |
| `refused` | exit or `after_critic` with open debts | apply a trusted live pass bound to the same step (stage, group, rule) and the same rows, no row it names changed since its answer and its (stand variant, build) pairs unchanged and measured where their variant has a measured build (C4-1): it lifts that debt only, the step is re-checked (C4-1), the result stays unproven; a pass for another rule, row or changed inputs, or one revoked by the person's later answer through `ask.py` (C4-3; history kept), lifts nothing; relaunch for remaining debts (never for an X5 debt on a `delivery` row with an attempt: a write already made, put to the person once as a pass over X5, never a permission row; left open, or in `mode: comparison|night`, the target stops with the debt named in the report; at the G6.P delivery launch's return the report is revised after her answer and given to her, naming it; C4-1, D-49HOU); after `refusal_relaunch_max` (2, a loop threshold) relaunches of the same set, its next refusal -> conductor: the written rows stay, the open debts are named, a person's word relaunches past the threshold |
| `in_critic` | `exit` rules met, the stage's due document written (due as C3-5 `required` says, at `tests` per group; none due -> met: no facts, the critic reads the rows) and its facts given, stage has a critic; `exit` rules met and a due document unwritten -> `refused`, debt D1 presence (frame 3), door: write it and record its `delivery` row (never `passes`), never `no_move` as a state the data lacks (a repeated refusal as C4-1 K2) | `critic.py`, fresh, same page; findings -> `fix_round`; none -> `after_critic` rules: G4.5 unmet -> `critic.py` for unprobed tests; other unmet -> `refused`; met -> stop or `exited` |
| `fix_round` | open critic findings, round n (F8) | relaunch fresh with findings and the sections they name; critic re-checks those; rounds spent -> `to_report`, go on; no critic: relaunch with the person's words, the performer revises the document -> `at_stop` |
| `at_stop` | rules met (D1 incl.), the stage's due document written (as `in_critic`; none due -> met), stage has a stop; a due document unwritten is D1's presence debt -> `refused`, door as `in_critic` | `ask.py` (at G1.P first the `sources_check` step, C4-3: `agree` -> the understanding's `approve` next; `change` -> `sources` relaunched with her words, then exit rules, facts, after_critic (D1, G1.5), then the `approve`; the step is asked unless a `sources_check` holds a tool-written answer with `seq` above the answer stage `sources`'s `stop_answer` names (none: any counts; derived, AR-10), so not again after `change`, both steps after a reopen of an exited `sources`; W-395JGZ); by answer (V4; free words and new instructions at any question: C4-3 DISAGREEMENT, W-401JGZ): approved -> `exited` with `stop_closed: answered` and the answer id (stage 3 sets `approved_plan_seq`; at G6.P with an outward item, first one delivery launch of the `report` performer, C4-1, under the `publish` rows her G6.P message wrote or her earlier `opens: story` rows, C4-3: X5 at its return over the new `delivery` rows, a cut -> a relaunch re-checking `unknown` rows first, C3-7, the item states told through `ask.py` by the delivering performer before its return -- a `notice`, or a `delivery_blocked` entry per `refused` item, which holds the stage `held` until answered, `retry` relaunching the delivery for those items); fixes -> `fix_round` with the words; partial -> returned rows staled, `open`; intent changed -> `approved_plan_seq` `null`, old-intent rows staled, stage 1 or 3 reopened, next approval sets it; stop -> `stopped`. A stop with a `waived` row in key `stops_waived` (C3-6; source `answer:<qid>` only) is not waited on: `run_stage.py` moves the state as on approved (writing `stop_closed: waived` with the answer id of the waiver, never `answered`), journals it, and confirms nothing and asks nothing: what the stop would confirm (sources, understanding and assumptions at G1.P; the test plan, its late REQs and proposed tests at G3.P; every bug draft awaiting G5.P; a root: 2e; a mock base: A7 (F75, at first need)) runs no approval move, stays unconfirmed, is listed in the report facts as "awaiting your word" (C3-5), and her answer at G6.P confirms it, while an answer she gives to a question (`answer:<qid>`) is her word, written at once; the report says "stop waived by your word <answer id>"; the document still reaches the person, critic-seen (2c). Never waived: G6.P (D-38, S1; the report stop's line reads "G6.P is never waived (W-374); your word <answer id> waived <ids>"; the X5 permission per write is unchanged); a question asked as `critical` -- a question, not a stop (decision 1). A new answer revokes the waiver from the next stop on |
| `held` | all remaining rows held by open questions | others go on; answer -> `open`, or the original refused step for a scoped pass |
| `stopped` | the person said stop | record kept; on resume verify changes to requirements, answers, code and build before using saved results (V3) |
| `exited` | exit met | later stage stales its rows -> `stale`; shortfall names it -> `shortfall` |
| `stale` | rows of an exited stage staled (rule 7) | relaunch with stale rows only; met rows stay met |
| `shortfall` | open shortfall names an exited producer | relaunch the producer with those rows only; consumer holds only dependent rows |
| `no_move` | repeated refusal, a state the data lacks, launch error | conductor seam. A trusted pass for the triggering debt resumes its original refused step. |

Conductor seam, one entry in `run_stage.py`. In: state, evidence (row ids, refusal text, journal events), options from `conductor.md` (split a group, sections by pointer, ask). Out: `decisions` rows (decision, reason, option, target state, `target_stage`: the stage the move relaunches, absent -> the input's; F43, W-401JGZ) or a question via `ask.py`; runs no commands, never cuts a context.

### 2b Stage row (`factory/data/stages.yaml`), route row (`routes.yaml`), loader
- Stage: `id`, `name`, `outcome` (short instruction stating the stage's contribution), `reads`, optional `supplied` (subset of `reads` eligible for grounded supplied input), `leaves` (`required|optional`), `craft`, `exit` (rule ids; due from the first, 2c), `critic` (`none`|page), `stop` (`none`|doc id|form), `grouped`, `parallel_max`, optional `questions_max` (the most questions the stage's performer launches ask in one record; reader `ask.py`, C4-3; absent -> no cap; C4-12). Route: `id`, `stages`; `story`, `onboarding` (C4-12), and `none` (no stage: the agent-led path, C4-1). Stage 1 leaves `sources`, `understanding`, `requirements`, `questions`; stage 3 leaves `expectations`.
- Defaults in the shipped rows: `parallel_max` is the default of key `parallel_max` (C3-6, any; reader `run_stage.py`); the project's stand practice or the person's word replaces it (ruling К). The route and stage order stay one for every project (P31); a project's own order of work inside a stage (cases before automation, a design tool for story templates; W-359) is a knowledge entry the stage follows. A `stop` is waived only as 2a `at_stop` says.
- Writer C3-2 (a change is a behaviour change, comparison run). Readers: `rows.py`, `run_stage.py`, `context.py`, `exit_check.py`, `record.py` (`init --follows`, through `rows.py`), W1.
- `rows.py` loads every `factory/data/*.yaml`: absent or unreadable -> launch refused naming the file and its card; never an empty list (AR-28).
- No `reads`: the first stage of a route only (`sources` on `story`, `onboard` on `onboarding`). A request outside a configured route uses the needed craft, available inputs and permitted tools. Missing page: W1 names it for the configured stage. Context over the window: the rows that do not fit are handed by reference (the record path as the resolver prints it, opening from the launch's working folder, the project root, C4-15; row ids; the read command), never cut and never refusing the launch; the role reads more at will (W-353); the conductor may split a group when the role reports it cannot work so.

### 2c Gate rule row (`factory/data/gate-rules.yaml`), reasons (`reasons.yaml`)
- Fields: `id`, `over` (sections), `when` (`exit|after_critic|critic|stop|ask|ci`: every section-3 id is a row, `exit_check.py` runs the first two; F41), `checks` (a predicate of `exit_check.py`), `owner` (`data|judgment|intent`), `class`, `debt` (what is open, what closes it), `door` (tool, field or reason, each worded as a move of the party the row's `when` refuses, C3-3 K1 naming the move words: at `exit` and `after_critic` the performer's -- a `record.py` write (row, field, `empty:` row, reason by its `reasons.yaml` id), a tool call (`evidence.py`, `run_tests.py`, `knowledge.py`), the document revised at its `delivery` row's `path` and that row recorded again, or an `ask.py ask` call -- save G4.5, the launcher's `critic.py` act, and G6.3, the doors of the debts it names; at `critic` a fix round; at `stop` her answer; at `ask` the field the call lacks; at `ci` the factory developer's edit of the stage row or schema; in `mode: live` always also a `passes` row (frame 2a: none in comparison|night), which the performer reaches only by `ask.py ask --form critical` naming the debt's rule, its rows in the question's `holds` (C4-3), with `--cause <id>` (`factory_refusal` when it judges the debt wrong, else the gap owner's cause or `other`) and `--tried` per that cause's ways (A28 (b)), the pass written by `ask.py` from her answer (C4-3), except D1, whose door is the critic's read of the file as it is: the 2c invariant; W-407JGZ), `protects` + `origin` (plan 4.3), `on_unknown` (`ask`|`default: <v>`, printed).
- SCOPE BY SECTION: a rule falls DUE at its declared stage, then runs at later exits over live rows. On direct entry, apply shared guards, entered-stage gates and applicable approvals; validate supplied prerequisites at entry (C4-1). Debtor = the stage leaving the missing part: a row's own fields -> its `stage`; "each X has a Y" -> the stage leaving Y, never X's author, unless the stage leaving Y is unentered (no `exits` row of it at a later stage's exit; C4-1 direct entry); then the stage that wrote X owes it, as a supplied row's debts fall on its receiving stage (C3-3); else the exiting stage. Debtor exiting -> `refused`; exited -> shortfall. Stage-4 rules see the exiting group's rows (a check and its obligations are a group's through `record.group_checks`, C3-1); other groups' at their own exit and the stage's last exit. Invariant (fix 5 vs rule 7): verdicts are per row and a met row stays met, so only new, revised or stale rows yield debts.
- Late rows (`seq` above what the section's critic saw) go to the next critic gate by name; after G6.C to its re-check, else the report "not critiqued".
- ORDER at G3, G4, G6: `exit` rules (the stage's document is written by then) -> `docs_build.py facts` (none without a document) -> critic, reading the document file and its facts; its round row holds that file's sha256 (`doc_sha256`) -> fix rounds (the performer revises the document, facts are rewritten, the critic re-reads) -> `after_critic` rules incl. D1, G6.1 on the file as it is at the check -> person stop; a failure there: fix round + re-read, never a silent rewrite. Critic-less stop (stages 1, 2, 5): `exit` rules -> facts -> `after_critic` (D1, presence) -> stop. Invariant: the person never sees a document the critic has not seen. A stop waived by key `stops_waived` (2a `at_stop`) keeps this ORDER: the critic reads the document and the person receives it; only the wait is skipped (S1).
- Reasons: "stand unavailable" (attempt), "no reliable expectation source", "source unavailable", "person decided not to check" (`said_in`: her answer id or the request file, A37 L8's field; `words`: her words verbatim and what stays unverified; S1), "code not written yet", "no tool for this surface", "executed by agent, no evidence" (why), "not executable here" (`where`: the check's `executable_where`; closes G4.2 and G6.2 for that check's obligations, never G3.2, which the check meets; S4, C4-4), `other` (own words + attempt). A named row closes the debt; `other` is never refused: a provisional pass routed up (next critic gate, else the person at the next stop, else the conductor), accepted or returned in `reason_verdicts` (-> shortfall). Every reason is in the report by name.
- Red causes (`red-causes.yaml`, C3-3), expectation kinds (C3-8) and rungs (C3-1 `levels`) follow the same rule: closed rows of the record's own language, each with `other` (own words + what supports it), never refused; an `other` row is provisional and routed up as an `other` reason is (X6), accepted or returned in `reason_verdicts` (ruling Д).
- A `passes` row (writer `ask.py`, 2a) lets the named work continue (P13). It leaves the underlying result status and missing evidence visible. Over an `owner: data` rule it also writes `factory_findings` (FR-4); `score.py` counts passes.
- Refusal: all debts at once, each with its door; never "wrong form". Rule 10 label by the acceptor (measuring runs: F30); unlabelled = `unknown`.
- Writer C3-3. Readers: `exit_check.py` (any time; launcher at exit and after critic), page "how checked" (F12), `critic.py`, `dashboard.py`.

### 2d Person documents (`factory/data/person-docs.yaml`), question forms (`questions.yaml`)
- Documents shown at stops (which document at which stop is fixed by the stage rows -- the `manual_pass_report`, written at `tests` per group (C3-5 `when`), by F2 (a): beside the `bug_or_not` body at G5.P when a manual case failed, else through the `test_report` at G6.P; the form is not): `understanding`, `test_plan`, `manual_pass_report`, `test_report` (no `retro`: W-239 closes F3). No person document holds a factory problem (W-235): they are `factory_findings` rows, shown by the dashboard view `factory_problems` (C4-9). Fields: `id`, `when`, `from`, `default_form` (`factory/templates/<id>.md`), `language` (F4), `required`. `understanding` places every requirement in checking / not checking (D2). Every form is a default, never a requirement on the project (factory/RULES.md, Universality across projects): no form is filled by code; no document or form has a line, row or byte limit; counts are always shown and a row awaiting the person's decision is never hidden (W-353).
- Question forms, not documents: `critical`, `approve`, `sources_check` (G1.P step one: every `sources` row with its outcome words, whole, written by the `sources` performer after the understanding; default form `q-sources.md`; C4-3), `bug_or_not`, `conductor`, `collect` (C4-9, project scope). `bug_or_not` body: written by the `reds` performer from the bug-draft rows, every draft awaiting G5.P whole; default form `q-bug-or-not.md`; manual fails attach `manual_pass_report` (F2).
- Each document is written by its stage performer in the form and place C3-5 orders (the person's word -> a project form found -> the default; place key `docs_place`); the form taken is recorded in its `delivery` row (C3-1), never as a line in the document. `docs_build.py facts` gives numbers, links and whole lists from the record; the critic judges the document agrees with them (P27); D1 checks presence and that the file shown is the one the critic last read. Every text to the person via `ask.py`, citing only document and form ids (D3). Writers C3-5, C4-3 (forms). Empty section: own words, never omitted; absent record section: "not recorded: <section>".

### 2e Hook points (pointer: `forge/specs/recon/host-profile/20261124-host-profile-hooks-plan.md` §3, §8-§10)
- As designed there: points as data; one neutral event and verdict; profile translates; live probe accepts; unproven -> floor at stage exit.
- `factory/data/hook-points.yaml`: `outward_write` (closed, floor X5), `secrets` (closed, floor X5, `secret-patterns.yaml`), `stage_context`, `observe` (open, floor X3; carries `agent`, `group`), `person_address` (open, floor D3); capability rows (`kind: capability`, C4-13) `launch` (fallback: the agent-led path, C4-1), `usage` (fallback `unmeasured`, A1), `restrict_tools` (fallback: unrestricted, said once, A12), probed like hook points, no `floor`. Writer C4-5 (capability rows C4-13); readers `factory/hooks/*`, `host_adapter.py`, `exit_check.py`.
- OUTWARD = a write outside the roots of key `repositories` (product and test repositories; `work_root` inside) plus any publication (tracker, case manager, MR, push). An unknown root is asked once at first need and stored (the test roots the performer found are proposed in the test plan; the person's confirmation there is that ask, ruling Г; a waived plan stop never confirms a root); that write waits, other work goes on. In `mode: comparison|night` roots are only the launch-time ones: an unknown root -> write refused, named in the report, other work goes on; `knowledge.py` adds no root there, whoever answers. Permission: a live `permissions` row (2a), written by `ask.py` from her answer, never in `mode: comparison|night`; a publication is opened by its `publish` row inside the one delivery launch after G6.P (C4-5; 2a `at_stop`), and outside it only by a row with `opens: story` (C4-3), a command outside a launch naming its story by `FACTORY_STORY=<id>` on its line (C4-5). All the project knows about itself (test places, commands, stand) is written into knowledge before a comparison launch, the same for both arms, by C0-4 `arm.py prepare` (decision 10); roots come from the measuring card, never from findings. Night mode: its rows wait for the night-mode card (plan phase 8). Content the code could not read (a `.bin` of 2a) is unknown for `secrets` and `outward_write`: refused at the outward exit, never at intake (ruling Л), door "the performer's decoded copy checked, or a live `permissions` row naming the file (`ask.py ask` with `permits`, C4-3)"; in `mode: comparison|night` no permission is asked: the write stays refused, named in the report, other work goes on, as for an unknown root above.

### 2f Run measurements (`<work_root>/stories/<id>/runs/journal.jsonl`; rows `factory/data/dashboard.yaml`)
- Event: `story`, `stage`, `group`, `agent`, `attempt` (on `launch`: `<stage>/<group>/<n>`, n = 1 + the earlier `launches` rows of the same story, stage and group (2a, counted before this launch's own row, through `record.launched(story, None, ANY, stage, group, count=True)`, C3-1; never the journal, D-41), so a relaunch takes the next n; written by the launch code, C4-1, and passed to the launch as env `FACTORY_ATTEMPT`), `role`, `model`, `mode`, `start`, `end`, `turns`, `tokens` (in, out, cache read/write), `factory_tool_calls` (`record.py` apart), `refusals` (rule + label), `critic_findings`, `fix_round`, `stop_wait`, `docs_given` (id, bytes; `ask.py`).
- From the record (`dashboard.py`): shortfalls per stage, unpaired rows, passes, provisional reasons (no `accepted` verdict).
- Acceptor labels (judgment, FR-12; `label` events): `needed_not_done|gate_defect`; `refound` (found anew by the next stage); `working_file_opened` (factory defect, 1v issue rule 4). Labeller in measuring runs: F30.
- No reader at a gate (D-41): a gate reads a launch from its `launches` row (2a) and the paths an agent touched from world's own observe log (C3-4); the `launch` and `docs_given` events stay measurements, and no `observe` event is written. ONE writer `factory/tools/journal.py`. Reader `dashboard.py`: per agent and story (marathoners over `marathon_minutes`), rework after critic, time per story and stage; money F7.
- No carrier -> `unmeasured: <why>`, never 0. Absent journal: "no journal for story X".

### 2g Knowledge (`.light-factory/knowledge.yaml` under the project root: the project marker, read before key `work_root`, which moves every other store, C4-15; keys `factory/data/knowledge-keys.yaml`)
- Two parts, one file, ONE writer `knowledge.py` (AR-14). KEYS: a fact some factory tool or hook reads (`factory/data/knowledge-keys.yaml` row: `key`, `default`, `absent_means`, `asked_when`, `source_must_be`, `since`, `readers`; AR-3); value row: `key`, `value`, `by`, `source`, `seq`, optional `supersedes`. ENTRIES: anything else the project knows or wants -- open, never refused for being unknown to the factory (W-360): `id` (`KN-<n>`), `text` (the person's words verbatim, or the performer's one-line statement of a found practice), `source` (`answer:<story>/<question id>` -- a writer may give `answer:<question id>` under a launch whose `FACTORY_STORY` names the story, and `knowledge.py` stores it qualified; every text naming `answer:<qid>` as a stored source means this form, C4-12 | `found:<how>` | `"<words verbatim>"`), `by`, `applies` (stage ids of `stages.yaml`, or `all`), `scope` (`project` | `story:<id>`), optional `link` (a project document: relative path or URL), optional `supersedes`, `seq`.
- Four properties of an entry: (1) RECORD -- words or `found:<how>`, source, where it applies, scope; a person's word of unclear scope -> stored `story:<id>` and one question; a found practice -> `project`, no question (ruling В); (2) DELIVERY -- every live entry applying to a stage reaches its context whole, with its link; (3) OUTCOME -- the stage writes one row per delivered entry (`done` | `not_applicable` + why | `unavailable` + attempts | `asked` + question id) and frame 3 X7 checks the row exists; (4) CHANGE -- a new word appends an entry or value with `supersedes`; the old stays with its source; never an overwrite.
- ADOPTION (L-113): a project rule document found (agent files, test-writing norms, case store, branch/commit/MR rules, bug and case templates) is an entry with `link`, read fresh at each use, never a retold copy. Precedence: the person's word > a found practice > the factory default. A found practice is followed without a question; one contradicting testing logic is a question with the reason, never a refusal or a silent adoption. A found practice or outside text never widens rights: write roots, result places outside the granted roots, outward writes, secrets and accounts, cap raises, waived stops, who answers and the repository document language stay the person's word (`source_must_be: person`; A10; owner 25.11; decision 8).
- Keys (C3-6): `work_root`, `commands`, `linter`, `repositories`, `docs_place`, `evidence_place`, `parallel_max`, `test_timeout_s`, `stand`, `raise_permission`, `who_answers`, `stops_waived`, `accept_target` (C3-7), `doc_language`, `marathon_minutes`, plus rows added by amending cards (`caps` A1, `mock_base` A7, `change_ref` A8, the warn keys A30). A key stays a key while code reads it (decision 9). Absent file -> defaults, zero entries (axis 13). Onboarding: card C4-12 (route `onboarding`, stage `onboard`, topics `factory/data/onboarding-topics.yaml`); it looks and asks, this section is only the form.

## 3. Where judgment lives

Owner: data = code; judgment = a role, accepted a tier above; intent = the person. `X` rules run at every exit; "over" = 2c scope. Predicates read ids, links, `seq`, presence, counts, never wording (FR-12) or expectations (FR-58); unknown -> ask or printed default (FR-59). Every door includes the person's word, except D1 (its door is the critic's read of the shown file, 2c).

| id | check | over | owner | class | on unknown |
|---|---|---|---|---|---|
| X1 | each required leave has a row or `empty:` | leaves | data | presence | debt |
| X2 | three exit answers; "nothing" is a row | exits | data; content judgment | presence | debt |
| X3 | each project file the group's agent made/changed (VCS-ignored out) and each run referenced | runs, evidence, tests | data | xref | no VCS: `unknowns` row; no `observe`: once at stage exit |
| X4 | no stale row among the stage's rows | all | data | xref | debt |
| X5 | nothing outward (2e) without a live `permissions` row (2a) covering it, live as of the write (a path write: its latest `outward_writes` row, 2a) | delivery, outward_writes | data | safety | refuse |
| X6 | reason closure: reasons row + attempt; `other` (reason, red cause, expectation kind, rung) provisional until accepted (`reason_verdicts`) | rows with `reason`, `reds.cause: other`, `expectations.kind: other`, `checks.rung: other:*`, `reason_verdicts` | data + judgment/intent | presence | debt |
| X7 | each knowledge entry given to the stage (the `knowledge_given` list of the stage and group's latest worker-kind `launches` row, read by `record.launched`, C3-1) has a live row about: knowledge:<id> with an outcome | rows with about: knowledge:* | data | presence | no such row, or one with no `knowledge_given` field (an empty list owes nothing): the set of knowledge.py applicable at exit (errs toward a debt) |
| G1.1 | each `sources` row (any stage): a `source_outcome` and the fields its `source-outcomes.yaml` row needs (A37) | sources | data | presence | debt |
| G1.2 | understanding recorded | understanding | data | presence | debt |
| G1.3 | questions recorded; critical ones asked | questions | data | presence | debt |
| G1.4 | each requirement: text and source | requirements | data | shape | debt |
| G1.5 | the live `delivery` row of `understanding` is later (`seq`) than every live `sources` and `requirements` row of stage `sources`: the understanding shown at G1.P is never older than its sources (W-395JGZ); due at `sources`, later only over new rows of stage `sources` (2c SCOPE BY SECTION; a reopened `sources` owes it again); a later stage's row is outside it, by that stage's road: a source -> Found late of the next document (A37 L12), a REQ at `plan` -> G3.2 and the test plan (N1), after `plan` -> A3's `new_requirements`, a changed meaning -> V4 `intent changed` | sources, requirements, delivery | data | xref | debt |
| G1.P | one stop, two steps (W-395JGZ): the sources list in chat (form `sources_check`) while the understanding is already written, then, on her `agree`, the understanding with requirements confirmed (`approve`) | - | intent | - | waits; launching model answers |
| G2.1 | product run + smoke, or "no environment" with attempt | runs, evidence | data | presence | debt |
| G2.2 | environment facts in knowledge, or "nothing new" | knowledge_writes, exits | data | presence | debt |
| G2.P | only a critical question | - | intent | - | waits |
| G3.1 | each requirement: an `expectations` row, kind or `none` | requirements, expectations | data | xref | debt |
| G3.2 | each requirement: a check or reason | requirements, checks | data | xref | debt |
| G3.3 | each check: requirement, level, `rung` (a `levels` row or `other:`; P16, P19), mode, an obligation | checks | data | shape | debt |
| G3.4 | each source: requirements or "none" | sources, requirements | data | xref | debt |
| G3.C | requirements vs sources; checks meaningful; pyramid (her word on what is automated -- all, none or which -- or a found practice of no autotests is the plan's given: a pyramid concern against it is a note to the report, never a finding that opens a fix round; W-397JGZ, S5, S6); not one-to-one (advice: link ratio); checks sharing a mutable resource without proven isolation in one `check_group` (2a) | requirements, checks | judgment (critic) | - | finding |
| G3.P | test plan approved, separate answer | - | intent | - | waits |
| G4.1 | each check/test links a live requirement, including a sourced explicit effect under C3-2 (A23) | checks, tests, requirements | data | xref | debt (defect) |
| G4.2 | each planned obligation: applicable run or tool evidence for the case, build and conditions (A9's build rule; the stand variant a run field; a check naming a `variant` takes runs and evidence of that variant only, W-402JGZ), or reason (C4-4) | checks, runs, evidence | data | presence | debt |
| G4.3 | links whole both ways | links, tests, evidence | data | xref | debt |
| G4.4 | linter passes on the stage's test files, if key `linter` and the stage wrote a test file (none, as with zero autotests: `n/a`) | tests | data | presence | `n/a` row |
| G4.C | test checks its claim (probe, P30, rows via `record.py`); evidence shows it; the group's cases and autotests against the approved checklist, per obligation (P17), and by their pages' quality lines (A32 L16; A34 L5) | tests, evidence, checks, requirements, assumptions, findings, the group's cases (TC-1a) | judgment (critic) | - | not proven |
| G4.5 | after critic: each autotest has a probe and each run with `command_from: agent` under a performer launch of its stage and group a counted critic re-run (probes, re-runs off; C4-4 two roads; missing: `critic.py` for those only, F8); `survived` = finding, a differing re-run the critic's finding; a `record` run without evidence: marked, no relaunch (C4-4); `impossible` or rounds spent = "not proven" to the report | probes, runs | data | presence | not proven |
| G5.1 | each red: cause from `red-causes.yaml`, its root cause in words (`root_cause`, or `not established: <why>`, provisional X6), the evidence that tells the readings apart (`tells_apart`: run or evidence ids, each with the reading it rules out), actor; a red of cause `product_bug` carries `bug` (a live `bugs` row whose `manifestations` name the red back) or `known_bug` (a bug already filed for that root cause) | reds, bugs | data; cause, root cause and grouping judgment | presence, xref | debt |
| G5.2 | red with cause `test` has a later run | reds, runs | data | xref | debt |
| G5.3 | each bug row: steps, expectation + source, fact, evidence, repro present, `manifestations` (one or more, each `input`, `steps`, `test` id or `none: <why>`), `duplicates` (the search named with its result, or `not searched: <why>`), each `linked` id a live `bugs` row, each `from` a red or `findings` row whose `bug` names this row back, and each `findings` row whose `bug` names this row named in a `from`, and links to the requirement or check it breaks; at `reds` also (debtor `reds`, A28 (d) G5.3 READING): every live draft awaiting G5.P has `around` (live `findings` rows `kind: beyond` written at `reds`) or `around_none: <why>`; its written-out form is the project's or the C2-5 default, judged by the person at G5.P and the critic at G6.C | bugs, findings, reds | data; form, grouping and search judgment | presence, xref | debt |
| G5.P | bug or not (form `bug_or_not`) | - | intent | - | waits |
| G6.1 | D1 for `test_report`; `after_critic` | delivery | data | presence | debt |
| G6.2 | each requirement: result per obligation, or reason (a check naming a `variant` counts results of that variant only, as G4.2; W-402JGZ) | requirements, results | data | xref | debt |
| G6.3 | no open gate debt (critic findings: report, not debt) | all | data | presence | debt |
| G6.C | ask checked; conclusions match evidence; author wording (F13; advice: factory ids) | record, report and its facts | judgment (critic) | - | finding |
| G6.P | before MR and any outward write | - | intent | - | waits |
| OB.1 | each `onboarding-topics.yaml` row: a live `findings` row `about: onboard:<topic>` with an `outcome` and its `needs`; an `ask: always` topic `asked` with its question id, or `done` / `not_applicable` naming an answer id (`knowledge_outcome`, C4-12) | findings | data | presence | debt |
| D1 | each due document or form present: a live `delivery` row `target: person` for it and its file at `path`; at G3, G4, G6 also, for each due document whose `when` stage has a critic (C3-5 `when`; C3-2 `critic` not `none`), the sha256 of the file at the check equals the `doc_sha256` of the critic's last round on that document, no such round row -> debt, never presence alone; a document whose `when` stage has no critic (`understanding`): presence only; due as C3-5 `required` says; at a `tests` group exit it sees the group's `manual_pass_report` row (by `group`) and the ungrouped documents whole; `after_critic` (2c ORDER) | docs | data | presence, xref | debt |
| D2 | each requirement in checking or not checking; G1 only (later: G3.2, test plan) | understanding, requirements | data | xref | debt |
| D3 | stop message cites only document/form ids (`ask.py` field); a working-file request returns to the performer (1v issue rule 3) | questions | data | xref | refuse |
| W1 | each read and typed-field reader has a producer, each leave a reader (CI) | stage rows, schema | data | xref | CI red |

Gate rows amended by pointer: X1 by A24; X2, X6 by A36; X4 by A24, A26, A28, A36; X3, X5 by none; G1.1 by A37 (cards whose `amends:` line names the row; read them with it; map t-1980).

The critic sits only in G3, G4, G6 (stage row column). A red cause, its root cause and the evidence that tells the readings apart, the grouping of reds into one bug per root cause, a duplicate verdict, a reason, critical mark or `holds` is the performer's judgment: code checks presence and row-set membership (AR-29); critic, person or conductor accepts it (at `reds`, which has no critic (W-410JGZ), the person at G5.P, and the G6 critic reads the drafts at G6.C; a red explained by a filed bug (`known_bug`) raises no stop on its own: beside drafts the `bug_or_not` body lists it, with none she reads it in the report's Product bugs at G6.P, before anything goes outward).

## 4. Cards

All cards of phases 0-4. Owns under `C:/QAFactory/forge2-repo/` (absolute in bodies); `f/` = `factory/`. P2, P2b, P3, P3b = `docs/tasks/specs/20261125-forge2-light-factory-spec-part2.md`, `...-part2b.md`, `...-part3.md`, `...-part3b.md`. Part 2 forks F16, F19, F21, F22: option (a), rows widened.

| Card | Name | Ph | Owns | Body |
|---|---|---|---|---|
| C0-1 | Place: plan + spec copies, README | 0 | `README.md`, `forge/specs/` | P2 |
| C0-2 | MyBooks measuring project | 0 | `measure/mybooks/` | P2 |
| C0-3 | ao3-wrapper measuring project; truth table frozen before any page or seeded set (F5) | 0 | `measure/ao3-wrapper/` | P2 |
| C0-4 | The one arm launcher; scorer (counts passes) | 0 | `measure/tools/arm.py`, `measure/tools/score.py`, `forge/tests/test_score.py` | P2 |
| C0-5 | Free-agent baseline (F6), MEASURING RUN | 0 | `measure/runs/baseline/` | P2 |
| C1-1 | Forge rules, budgeted (F9); role files (F16) | 1 | `CLAUDE.md`, `forge/COORDINATOR.md`, `.claude/agents/` | P2 |
| C1-2 | Size ratchet, universality counter, English check | 1 | `forge/budgets.json`, `forge/universality-names.json`, `forge/tools/{size_ratchet,universality}.py`, tests | P2 |
| C1-3 | CRAP, lint, clone ratchets at zero | 1 | `forge/tools/{crap,lint,clone}_ratchet.py`, `forge/baselines/`, tests | P2 |
| C1-4 | Token tools | 1 | `forge/tools/{journal,dispatch,trim,snapshot}.py`, `logs/journal/`, tests | P2 |
| C1-5 | Forge hooks; the ONE secret table | 1 | `forge/hooks/`, `f/data/secret-patterns.yaml`, tests | P2 |
| C1-6 | CI, test rule (F14); one job list for `ci.yml` and the local step | 1 | `forge/TESTING.md`, `.github/workflows/ci.yml`, `forge/ci-jobs.json`, `forge/tools/ci.py` | P2 |
| C1-7 | Calibration carry list, symmetry map | 1 | `forge/calibration.md`, `forge/siblings.md` | P2 |
| C1-8 | Factory executables: cross-build, committed per system at a release, a host build between releases, a stale binary caught (D-40) | 1 | `forge/factory-build.json`, `forge/tools/factory_build.py`, `factory/cmd/factory/version.go`, `.gitattributes`, `.gitignore`, `.github/workflows/release.yml`, `factory/bin/` at a release, tests | P2 |
| C1-9 | Go quality rows, the suppression ratchet, vulture (W-388) | 1 | `forge/tools/{go_checks,suppress_ratchet,vulture_ratchet}.py`, `forge/baselines/{suppress,vulture}.json`, tests | P2 |
| C2-1 | Craft page form, index, check | 2 | `f/data/craft-pages.yaml`, `f/tools/pages_check.py`, test | P2b |
| C2-2 | Pages: requirements, questions, report | 2 | `f/craft/` those files | P2b |
| C2-3 | Pages: checks, techniques, levels, automate, regression | 2 | same | P2b |
| C2-4 | Pages: test code, manual pass, exploration, stand (F22) | 2 | same | P2b |
| C2-5 | Pages: red analysis, bug | 2 | same | P2b |
| C2-6 | Seeded sets, runner; `seeded.py` calls `arm.py`; ao3 truth bugs never seeds (F5) | 2 | `measure/seeded/`, `measure/tools/seeded.py`, test | P2b |
| C2-7 | Pages vs no pages, MEASURING RUN | 2 | `measure/runs/craft-pages/` | P2b |
| C2-8 | Stage-chain cost spike: six fresh stages by hand on a stub record vs "within 2x" | 2 | `measure/runs/stage-chain-spike.md` | P2b |
| C3-1 | Story record (2a) | 3 | `f/data/{record-schema,empty-outcomes,factory-problem-kinds}.yaml`, `f/tools/record.py`, `f/tests/test_record.py` | P3 |
| C3-2 | Stages, routes, loader, W1, context (2b) | 3 | `f/data/{stages,routes}.yaml`, `f/tools/{rows,context}.py`, `f/tests/test_rows.py` | P3 |
| C3-3 | Gate rules, reasons, red causes, exit check | 3 | `f/data/{gate-rules,reasons,red-causes}.yaml`, `f/tools/exit_check.py`, `f/tests/test_exit_check.py` | P3 |
| C3-4 | World diff per group (X3) | 3 | `f/tools/world.py`, `f/tests/test_world.py` | P3 |
| C3-5 | Person documents; templates: default forms incl. `q-bug-or-not.md`, `export-cases.md`, `export-bugs.md` | 3 | `f/data/person-docs.yaml`, `f/templates/`, `f/tools/docs_build.py`, `f/tests/test_docs_build.py` | P3 |
| C3-6 | Project knowledge (2g) | 3 | `f/data/knowledge-keys.yaml`, `f/tools/knowledge.py`, `f/tests/test_knowledge.py` | P3 |
| C3-7 | Delivery targets (default `md`; tested in C3-2's file) | 3 | `f/data/delivery-targets.yaml` | P3 |
| C3-8 | Expectation-source kinds (tested by G3.1 rows) | 3 | `f/data/expectation-sources.yaml` | P3 |
| C4-1 | Launcher, states, conductor seam | 4 | `f/tools/run_stage.py`, `f/craft/conductor.md`, `f/tests/test_run_stage.py` | P3b |
| C4-2 | Critic, probes, fix rounds | 4 | `f/tools/critic.py`, `f/tests/test_critic.py` | P3b |
| C4-3 | Stops, question forms, `ask.py` | 4 | `f/data/questions.yaml`, `f/tools/ask.py`, `f/tests/test_ask.py` | P3b |
| C4-4 | Test runner, evidence recorder | 4 | `f/tools/{run_tests,evidence}.py`, `f/data/runner-forms.yaml`, `f/tests/test_run_tests.py` | P3b |
| C4-5 | Hooks, first host profile; `secrets` reads C1-5's table | 4 | `f/data/hook-points.yaml`, `f/data/hosts/`, `f/tools/host_adapter.py`, `f/hooks/`, `f/tests/test_hooks.py` | P3b |
| C4-13 | Unknown harness: profile assembled at the profile step, accepted by a probe | onboarding (W-404JGZ) | `f/craft/host-profile.md`; rows in `hook-points.yaml`, `knowledge-keys.yaml`, `craft-pages.yaml`; clauses in `host_adapter.py`, `run_stage.py`, `outward_write.py`, `secrets.py`, `START.md`; test rows | P3b |
| C4-6 | Run journal, dashboard (2f) | 4 | `f/tools/{journal,dashboard}.py`, `f/data/dashboard.yaml`, `f/tests/test_dashboard.py` | P3b |
| C4-7 | Main measurement, closes phase 4 | 4 | `measure/runs/phase4/` | P3b |
| C4-9 | Collector: the person's words about the factory, one command, the factory problems view | 4 | `f/skills/collect/`, `f/tools/collect.py`, `f/data/{collect-sets,collect-loops,collect-redaction}.yaml`, `f/tests/test_collect.py`, `run_stage.py`, `f/tests/test_run_stage.py` (one row each) | P3b |
| C4-10 | The secret table revised: the old collector's secret classes, the forge hook switched to the one parser | 3 | `f/data/secret-patterns.yaml` (rows), `forge/hooks/secret_scan.py` (as `.next`), `forge/tests/test_hooks.py` (rows) | P3b |
| C4-11 | The secret table's one parser | 3 | `f/tools/secret_rows.py`, `f/tests/test_secret_rows.py` | P3b |
| C4-14 | Install: the package copied into the project, one sentence to follow START.md | onboarding (L-174JGZ) | `f/tools/install.py`, `f/tests/test_install.py`; clauses in `START.md`, `outward_write.py`; test rows | P3b |
| C4-15 | Paths: one resolver for every stored or printed path, one project-marker walk | a leaf, built before its first caller (L-186JGZ) | `f/tools/paths/`; rows in the C4-5 profile file and the callers' test files | P3b |
| C4-8 | Delivery contract of cases and bugs | 4 | none -- contract card (C3-1 `delivery`, C3-5 forms, C3-7) | P3b |
| C4-12 | Onboarding: route, stage, topics, the look and at most ten questions | t-9776JGZ | `f/data/onboarding-topics.yaml`, `f/craft/onboarding.md`; rows in `routes.yaml`, `stages.yaml`, `gate-rules.yaml`, `record-schema.yaml`, `craft-pages.yaml`, `questions.yaml`; one clause each in `exit_check.py`, `ask.py`, `knowledge.py`, `rows.py`, `START.md`; test rows | P3b |

Order: phase 0; phases 1, 2 in parallel; C2-8 before phase 3; 3 after 1; 4 after 2 and 3; C4-11 first in phase 3 (no deps; before C3-2, C3-6, C4-4, C4-5), C4-10 after C1-5 and C4-11, C4-9 after C4-10 and the cards it amends. Bodies: tests per `forge/TESTING.md`; external input gets the battery (magnitude, nesting, encoding, empty/broken, AT and BEYOND each limit).

## 5. Traceability

| Plan statement | Cards |
|---|---|
| 1.1 stages, fresh context, one record, code launches | C3-2, C4-1 |
| 1.1 requirements from stage 1, completed at stage 3 | C3-1, C3-2, C3-3 (G1.4, G3) |
| 1.2 craft pages, one home, "how checked" | C2-1..C2-5 |
| 1.3 typed record, one writer | C3-1 |
| 1.4 gates at stage exit | C3-3, C3-4 |
| 1.5 critic in three gates, order, probe | C3-2, C3-3 (G4.5), C4-2 |
| 1.6 project knowledge | C3-6; onboarding: C4-12 |
| 1.7 person on intent, named stops, verbatim | C4-3 |
| 1.7 launching model answers stops and what the run's `answers/` file scripts, never a pass | C3-1 (`mode`), C4-3, C0-4 |
| 1.7 person's word passes a gate: recorded, counted | C3-1, C3-3, C4-3, C0-4 |
| 1.8 tools, few hooks, harness-neutral | C4-4, C4-5, C1-2 |
| 1.8 export of cases | C4-8 |
| 1.9 routes as rows, one road, conductor | C3-2, C4-1; other routes: phase 6 |
| 1a rules 1, 2, 5: exit only, outcome not path, all debts any time | C3-3, C4-1 |
| 1a rules 3, 4: code sees what it can, no "wrong form" | C3-1, C3-3, C3-4, C4-4 |
| 1a rule 6 named reasons, open row routed up | C3-3 (X6), C4-1 |
| 1a rule 7 going back is legal | C3-1 (`stale`, `revise`), C3-3 (scope), C4-1 |
| 1a rules 8, 9: hold only dependents; unknown to conductor | C3-1 (`holds`), C4-1 |
| 1a rule 10 gate measured | C4-6, C2-6; F30 |
| gate rows 1-6 | C3-3 (G1-G6, D2); C3-5 (1, 5, 6); C4-3 (1, 3, 5); C3-6 (2); C4-2 (3, 4, 6); C4-4 (4); C4-5 (6) |
| 1b needed 1-5 | C3-2 (1, 3), C3-3 (2), C3-1 + C3-3 (4), C4-1 (5) |
| 1b found 1-5 | C3-1 (1), C4-4 (2), C3-4 + C3-3 (3, 4), C4-2 (5) |
| 1b measured by: truth-table facts reach the report | C0-2, C0-3, C0-4, C4-7 |
| 1b measured by: shortfalls, unpaired rows, re-found findings | C4-6 (2f), F30 |
| 1v understanding, test plan | C3-5, C4-3 |
| 1v manual-pass report | C3-5, C4-4; F2 |
| 1v test report | C3-5 |
| 1v retro | none (W-239); factory problems -> C4-9 |
| 1v common rules 1-5 | C3-5, C3-6, F13, F4 |
| 1v issue rules 1-3 | C3-5, C4-3 (D3), C4-5 (`person_address`) |
| 1v issue rule 4: documents, sizes, working file opened | C4-6, C4-3 |
| "bug or not" a question, not a document | C3-5, C4-3 |
| owner: universal across projects | C1-2, section 1 walk; unknown projects: phase 9 |
| owner: tests by pyramid levels | C2-3, C3-3 (G3.C) |
| owner: case and autotest not one-to-one | C3-1 (`links`), C3-3 (G3.C) |
| owner: code quality not worsened | C1-3, C1-6 |
| owner: not less than a free agent | C0-4, C0-5, C2-8, C4-7 |
| owner: code launches tests, no hard restriction | C4-4, C3-3 (rule 2) |
| owner: token tools, dashboard at once | C1-4, C4-6 |
| owner: everything to `.md` by default | C3-7, C4-8, C3-5; adapters: phase 7 |
| owner: two runs before release | C4-7, F6 |
| owner: dry story later, data from live runs | C4-7; phase 10 |

## 6. Worlds before and after

| Artifact | Created by | Reader behaviour while absent |
|---|---|---|
| forge 2 skeleton | C1-1..C1-6 | phase 0 follows the old forge's `CLAUDE.md`, `docs/TESTING.md`; factory code waits for C1-3, C1-6 and plan 8 |
| truth tables, baseline | C0-2..C0-5 | no behaviour change accepted; unit tests only |
| ao3 truth table | C0-3 | no craft page or seeded set written (F5) |
| stage-chain spike | C2-8 | phase 3 not dispatched |
| craft pages | C2-2..C2-5 | W1 names the page; stage not launchable; phase 3 uses fixture pages |
| `record.yaml` | `record.py init` | readers refuse, door `record.py init` |
| any `factory/data/*.yaml` | its card | `rows.py` refuses the launch by name; a file of a card not yet built is not expected: one `not built: <file> (<card>)` operator line at `run_stage.py start` (A27, PL12) |
| `secret-patterns.yaml` | C1-5 | both secret hooks fail closed |
| installed package `<work_root>/factory/` | `factory install` (C4-14) | the session reads START.md where it lies; its install step copies it; no runner -> the agent-led path reads that copy (A19); hooks registered in it are missing while no package place exists: the harness's own behaviour, net X5 at exit and the install step before any launch (C4-14 edges) |
| `knowledge.yaml` | first `knowledge.py` write | defaults with `absent_means`; performer finds facts; asks at first need |
| `repositories` key | first answer or find | each root outside `work_root` asked once (2e) |
| host profile, hook points | C4-5 | fixture launch line; every check as its floor at stage exit |
| hook point a harness lacks | - | floor at stage exit, named once |
| run journal | first launch | "no journal" |
| doc language key | C3-6 | English, printed as default (F4) |
| seams, phases 6-10 | - | 6: configurable routes and agent-led work; 7: independent target and receipt per result kind, with X5 permission; 8: same launcher, `mode: night`; 9: no profile -> available tools and floors, with gaps named; 10: C4-7 keeps record, journal, host answers |

## 7. Forks

Status: F1-F4 open for the owner; F5, F6, F7, F13 taken by the Lead by the recommendation until the owner's word (plan "Reshila sama"); F8, F9, F11, F12, F14, F30 by recommendation; F10 decided by D-40 (W-386, W-387); F31 moot under D-40 (A19 r2). Forks of the parts (F15-F23, F41-F43, F50-F52) and F60: option (a) by the Lead; texts in parts 2 and 3.

**F1** (owner question 1): sources overview and understanding: (a) one document, one stop; (b) two, one more wait. Rec (a). C3-5, C4-3.

**F2** (question 2): manual-pass report with "bug or not" when cases failed, else with the test report: (a) so; (b) own stop. Rec (a). C3-5, C4-3.

**F3** (question 3): retro: (a) none in phase 4, numbers on the dashboard; (b) optional. Rec (a) until phase 8. C3-5. Closed by W-239: no retro in any phase.

**F4** (question 4): document language: (a) knowledge key, default English; (b) always English. Rec (a) (axis 10). C3-5, C3-6.

**F5** (plan phase 0 vs `experiments/ao3-wrapper/factory-vs-free-agent/RUN-INSTRUCTIONS.md:37`, no ao3 truth): (a) phase 0 builds the ao3 truth table from the 24.11 hand-verified claims, owner confirms disputed rows; it is FROZEN before any craft page or seeded set is written and its bugs are never seeds; (b) hand verification after each run; (c) ao3 measures traceability only. Rec (a). C0-3, C0-5, C2-6, C4-7.

**F6** (runs per measurement; answer "two"): (a) two factory + one free per project, baseline two free; (b) three + one. Rec (a). C0-5, C4-7.

**F7** (P18 vs "price per agent and story"): (a) files hold tokens by model and time, money at display from a rate row; (b) money column -- breaks P18. Rec (a). C4-6.

**F8** (finite fix rounds): (a) one critic call per gate (per group at G4), two rounds; a round = fresh performer with the findings and their sections, then the critic re-checks those only; rest to the report; (b) three. Rec (a). C4-2.

**F9** (budgets): `CLAUDE.md` 12 KB, `forge/COORDINATOR.md` 20 KB (now 85 KB in 5 files), factory code 6,000 lines, gate rules 50 since W-409JGZ, raised from 45 (section 3: 40 with X7; with part 4-3's five rows: 45; with the accepted drafts' OB.1 (OB-1) and G1.5 (SF-1): 47), start load at first run; or tighter; or none. Rec these. C1-1, C1-2.

**F10** (runtime): decided by D-40 (W-386, W-387): Go on the standard library alone, one executable with subcommands, data in JSON syntax read by `encoding/json`, no YAML library (section 1, Tool names and data syntax); the forge stays in Python. The options were: (a) Python 3 + pure-Python PyYAML (then recommended, host precondition F31); (b) JSON, stdlib; (c) other. C1-3, C1-8, C1-9, C3-1.

**F11** (one file vs parallel groups): (a) one file, `record.py` lock + retry; (b) fragments merged. Rec (a); X3 per group. C3-1.

**F12** ("how checked" in page vs gate rows): (a) generated from the rules over every section the stage writes, plus critic criteria; (b) authored, rows cite it. Rec (a). C2-1, C3-3.

**F13** (1v common rule 1 vs FR-12): (a) templates carry no internal names (template test); wording by G6.C with code advice; D3 refuses by id only; (b) refusal on name tokens -- a phrase list. Rec (a). C3-5, C4-2, C4-3.

**F14** ("for now local" vs CI): (a) Actions once pushed; until then `ci.py` runs `forge/ci-jobs.json` pre-push; (b) local only. Rec (a); push by the owner's word. C1-6.

**F30** (fix 16; plan 1а rule 10 silent on who labels refusals, `refound`, `working_file_opened` in a measuring run): (a) the Lead, from record and journal, before scoring -- Lead time per run; (b) a fresh critic, the Lead samples -- one more agent call; (c) left `unknown` -- rule 10 unmeasured. Rec (a). C4-6, C0-4, C4-7.

**F31** (fix 20; was `axis 8: narrows`): a host without Python 3 -- moot under D-40: the factory needs no runtime on the host, its executable ships per system at a release (C1-8). What stays: a system with no shipped binary, or one whose protection blocks an unsigned binary (not measured, D-40), gets one question and the agent-led path (A19 r2). The options were: (a) a declared precondition with door "install Python 3" (then recommended; A19 r1 on the owner's 20:50 Q6); (b) a second writer in another runtime (AR-14, P31); (c) a packaged binary, "does not load here, untestable" -- D-40 took (c) after the probe ran it on clean Windows and macOS machines (`measure/runs/20261208-language-probe/result.md`). A19, C1-8.

**F60** (r2 fix 4; F8 vs the re-check after an `after_critic` refusal): (a) in the F8 count, spent -> conductor; (b) outside F8, up to `refusal_relaunch_max`. Rec (a); taken. C4-1, C4-2.

## 8. Small choices closed
- Only `factory/` ships, copied into a project's `<work_root>/factory/` by `factory install` (C4-14), the same for every harness; first harness Claude Code (Codex phase 9). Ids `<PREFIX>-<n>`, obligations `<CHK-n>.<k>`; global `seq`.
- `work_root` default `.light-factory`, out of X3; G4.4 on the stage's files only.
- Data rows: `marathon_minutes` 20, `refusal_relaunch_max` 2, `case_returns_max` 2 (author launches naming a case chain, never `returns` rows; a return of a spent chain is not open, C4-1 `open`; W-415JGZ, R18).
- Secret table owned by C1-5 (first reader in phase 1); `ci.yml` runs `ci.py <job>` per `ci-jobs.json` entry.
- `q-bug-or-not.md`, `export-cases.md`, `export-bugs.md` and one per document: default forms in `factory/templates/` (C3-5), never filled by code.
- Forge documents may be Russian; `factory/` English-only (C1-2). 37 cards vs about 45 plan nodes.

## 9. Trail
- r1 read: verdict whole; r0 whole; plan v1.2 523-900, 1076-1092, 1224-1283, 1337-1563; `architecture.md` 66-72, AR-6/8/9/11/15/16/18/20/22 (Grep -A3), 176, 191; P5, P15, P18 (Grep); part 2 headings, F15-F23, 182-197.
- `facts:` used: r0 39683 bytes (8cc6b5192); 22 fixes; plan 479074d60; part 2 forks from F15 -> mine from F30.
- Size: measured by the Lead at each acceptance (journal `accepted` lines of t-1916, t-1920).
- Not read: the original plan's established-facts sections and the unread transition into its caps section.
- r2 read: t-1919, r1 whole. Closed small: one live `expectations` row per requirement; latest verdict decides.
