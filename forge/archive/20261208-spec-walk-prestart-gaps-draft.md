# Spec walk: factory gaps of the pre-start checks walk and the managed-autonomy walk -- designer draft (t-9688, 08.12.2026; r2 t-9699)

## Revision r3 (the Lead, t-9722, D-42): its block is in part 1b; here PG3, PG6, PG35 change. r3 fixes (verdict t-9723 findings 1-6, PG8 note): PG2, PG3, PG6, PG7, PG8, PG35, section 1, readers.

## Revision r2 (t-9699; verdict forge/specs/reviews/20261208-spec-walk-prestart-gaps-review.md, critic t-9694; rulings R7-R13)

- split -> PG10-PG20, PG23, PG24, PG26-PG31, PG36, PG37 moved whole, with new PG40-PG45, to forge/specs/20261208-spec-walk-prestart-gaps-part1b-draft.md (size) -> header, 2
- 1 (R12) -> PG20 re-keyed to HEAD (C4-4 edges): no form, no exit code makes a manual obligation green; PG21, PG22 withdrawn (PG16 K13, PG17 carry them) -> 1b R5; 0, 1 (axis 3, narrows)
- 2 (R9) -> variant on every row kind: rule in A9 (PG3a), `probe` (PG3b), `record` (PG40), supplied row (PG1, PG2), resume per variant (PG26) -> 1, 2
- 3 (R7) -> PG3 one comparator (its attempt's build AND its variant's latest measured); PG1 points to A9; `stated_build` one carrier -> 2
- 4 (R8) -> per variant in PG3-PG9, PG35, axis 13; an evidence row with no build -> `unmeasured: not recorded` (PG3) -> 1, 2
- 5 (R9) -> undeclared variant refused with the list (PG3a, PG5 K10, PG17); a row of an undeclared variant not counted (PG3) -> 2
- 6 (R10) -> attempt `<stage>/<group>/<n>` by the launch code: PG39, PG44, PG11, PG14, PG16; no journal reader -> 2, 5
- 7 (R13) -> critic reads via `context.py` only tool-kept evidence, writes `record.py revise`; AR-7 named -> PG23-PG25, 1
- 8 (R13) -> "what the product showed (screens, text output, API responses)" in PG20, PG23; C4-2 `project differs:` PG42 -> 2
- 9 (R11) -> resume: probe, the performer's other sources, then no reuse and her word at a due stop, none in comparison -> PG26, PG30, PG31, PG36; axis 9; C4-1 `free agent:` argued -> 1, 2
- 10 -> (variant, build) pairs; unmeasured voids beside a measured row; a never-measured variant reads `seq` alone (R8, else every pass dies with no build command) -> PG27-PG29, PG33, PG34
- 11 -> C4-1 `amended by:` + A9 (PG43); C4-4 `deps:` + C4-1 for `FACTORY_ATTEMPT` (PG41), not C4-6 (R10) -> 2
- 12 (R8) -> "build not confirmed" withdrawn, one name "build not identified" -> PG3, PG4, PG5, PG9
- 13 -> rows G4.2 per obligation (PG35); `stand_state: unknown`, relaunch, variant rule (PG17); undeclared variant (PG6); resume, no source (PG30, PG36)
- 14 (R9) -> key `stand` `variants`: default, `absent_means`, `since: 1`, `source_must_be: any`, found road -> PG2
- 15 -> C3-5 Not proven names the G6.2 reasons, `pending` there only (PG38, PG46); estimate withdrawn -> 1, 2
- 16 -> K13 kept once; no `critical` class (R11, C4-3 "current input"); C4-1 K8 by obligation ids (PG45) -> 1, 2
- 17 -> part 2 seams named (PG30, PG31, PG35; the A25 twin for its Q10) -> 4
- 18 -> PG20 on HEAD; P38, P39, P41 apply unchanged -> 1 readers, 4
- 19 -> Q1: the existing A9 edge, no new break of AR-27 -> 6

Closes the factory items of two manual walks as spec passages (target, Old, New in guillemets; the form of `forge/specs/20261208-spec-walk-five-projects-fix-draft.md`): `forge/specs/reviews/20261208-spec-walk-prestart-checks-walk.md` (critic t-9681; items 1, 2, 7, 8, 9, 10, 11, 12, 13; forge items 3-6 are builder t-9686's) and `forge/specs/reviews/20261208-spec-walk-managed-autonomy-walk.md` (critic t-9682, L-11; N1-N4, M1-M5). Passages carry rulings R1-R13 (section 7). The part3b passages are in part 1b. No card, heading or gate row is added. A New holds no draft pointer.

- designer: this file (t-9688; r2 t-9699) and part 1b. manifest-skip: builder manifest -- a spec-text draft, no builder card; the Lead applies the passages.
- base: the Lead's 3035d65 (r2 dispatch). Every Old was found exactly once by Grep on the working tree (trail); whether the tree equals 3035d65: environment check is outside this role's tools -- a tier with Bash is needed.

## 0. Contradictions in the brief, answered here

1. R1's "unknown build stays open" against A9 edges and A30 (c) ("counted, named"): read literally, no project without a build command gets a green, and `free agent:` turns "worse". Drafted (R6, R8): unknown = unmeasured beside a measured build of its variant; a variant with none measured counts greens, named "build not identified"; at a resume nothing unidentified is reused (R11). Q1, taken.
2. R1 asks for "the role" on an evidence row. The manual review (section "Параллельные прогоны", item 2) means the product user role (the account), while R1's "never typed by the role" means the agent. Drafted: field `account` = the account of key `stand`. The agent stays in `by`. (Small choice 2.)
3. The cards C2-4, C2-7, C2-8, C4-7, A3, A25, A29 and the frame row `check_group` are named in the brief, but every gap in them is an open fork (N3, M1-M5, items 8, 9, 10, 13): questions, drafted in part 2. A25's actions-only rule is not changed: PG20 applies it whole, earlier (R12).
4. The base: the Lead's 3035d65 (base line).

## 1. Scope, invariants, checks, variety

**The build rule (R1, R2, R7, R8)** stands once, in A9 (PG3): a row counts green only when its build equals the build measured in its attempt on its variant AND its variant's latest measured build. **The variant rule (R9)** stands once, in A9 (PG3a). C3-2 (PG1), C3-3 (PG25), C4-1 (PG26, PG28), C4-4 and A30 (c) (PG9) cite them.
Also: the evidence context is tool-filled (PG14); the attempt id comes from the launch code (PG39, PG44); a pass's inputs include (variant, build) pairs (PG27); G4.2 is per obligation (PG32); a run on a manual obligation gives at most `pending` (PG20); C3-5 Not proven names the reasons (PG38).

Variety walk (frame section 1 axes):
- axis 3: touched (R5, R12): a run linked to a `mode: manual` obligation never closes it green, whatever runner form matches and whatever its exit code: a pass gives `pending`, a failure `red: unknown cause`. Runs on other obligations are unchanged.
- axis 7: touched (R1, R2, R9): stand variants are key `stand` field `variants` (absent -> one `default`); an undeclared name, or none while variants are declared, is refused with the declared list (a door, not a block). A variant with no build source counts its greens, named.
- axis 9: touched (R11): no new question class; a build unidentified at a resume is asked at the next stop due (C4-3 "confirmation of a current input"), after the performer's other sources; comparison or night: no question, the rows rerun or stay open.
- axis 13: held: on a first story with no key `stand` the fields read `stand_state: not tracked`, `account: not set`, `variant: default`; the build is `unmeasured` on a variant with none measured, and greens count and are named. Nothing blocks. Rows written before these fields read `variant: default`, `attempt: none: not recorded`, `product_build: unmeasured: not recorded`.
- axes 1, 2, 4, 5, 6, 8, 10, 12: variety: none -- no language, surface, readiness, source route, destination, host, language key or craft axis is read. axis 11: variety: none here -- grouping by resource is part 2 (Q11).
- narrows (ruled, not forks): R12 narrows a form-matched or exit-0 green to `pending` on every run linked to a manual obligation until A25's `expects` exist; R9 refuses an undeclared variant name. The no-build road per variant is kept (R8).

Invariants touched and their change checks (DoD):
- RULES Continuity, "A gate does not decide on an unknown ... never a pass", frame AR-27/AR-28 -- check: no New makes an `unmeasured`, stated, stale or undeclared-variant build green beside a measured row of its variant (PG3, PG4); no form or exit code makes a manual obligation green (PG20).
- RULES Continuity, first bullet ("ask the person ... when other sources cannot establish freshness") -- check: a resume tries the probe and the performer's sources first, reuses nothing unidentified, asks only at a due stop, none in comparison (PG26, PG30).
- RULES Continuity, "a person's word ... void once they move" -- check: the pass match reads (variant, build) pairs (PG27-PG29, PG33, PG34).
- RULES Identity and evidence, "Evidence of execution is not evidence of coverage" -- check: `pending` is distinct from `green` in the row, the print and Not proven (PG12, PG16, PG38).
- P26, frame AR-7 and RULES Contracts ("a field required from a role is emitted by a command in its permitted set") -- check: the context fields are written by `evidence.py`; the critic's verdict by `record.py revise` from its launch, over tool-kept evidence only (PG14, PG23).
- RULES Continuity, "Every field read has a producer" -- check: `attempt` is produced by the launch code (C4-1, frame 2f) and read by `run_tests.py`, `evidence.py`; `variant` by those tools, `stand.py probe` and, on a supplied row, `record.py add`; `stated_build` by the receiving performer through `record.py` and by `run_tests.py record --build`; `pending` by `run_tests.py`; its closing row by `record.py revise` from a `critic.py` launch. Readers: `exit_check.py` G6.2, `docs_build.py facts` Not proven (PG38).
- RULES One action, "a fact with a reader function is read only through it" -- check: the account through `knowledge.load`, the stand state through `stand.py status`, `prep` through `record.py load`, the attempt from the launch env (PG14).
- RULES Universality, the two questions -- check: changed answers carry new text: A9 (PG7, PG8), C4-4 (PG18, PG19), C4-1 (PG31), C4-2 (PG42). Unchanged and still true: C4-1 `free agent:` (a free agent resuming also reruns what it cannot tie to the current build; the card adds the measured comparison and asks only at a stop already due), C4-2 `free agent:` (a fresh critic reading kept evidence is the same gate), C3-5 (Not proven's form is the form taken), C4-4 `free agent:` (PG19 adds), C3-3, C3-2, A28, A30.
- `python -B forge/tools/refs.py check` green after apply (no `### <id> ` heading changes).

Checks added or altered (owner, class):
- G6.2 build rule per (build, variant), attempt and latest: data (code), xref. A supplied build equal to both: data, xref. Her confirmation: intent.
- variant rule (refusal with the declared list as its door): data, shape.
- G4.2 per obligation: data, presence.
- evidence context fields and `attempt`: data (tools write them), presence; no new gate.
- resume identification before reuse: data (`run_stage.py`, `stand.py probe`), xref; the performer's found command: judgment (the role, read by the critic); the build question: intent.
- pass match on (variant, build) pairs: data, xref.
- `pending` on a manual obligation's run: data, shape. Its closing verdict: judgment (G4.C critic; the person reads Not proven at G6.P), P27.

Direction of error and adversarial inputs (A9's identification now gates reuse, supplied rows and passes; neither exit code nor form decides a manual obligation):
- Build rule: errs toward open. Inputs: a supplied row stating the current build over evidence of an older one -> counted by code, and the G4.C critic opens the evidence (residual: judgment). A redeploy after the last measured row, or one whose identification timed out -> caught only by a later measured row (residual: G6.2 reads rows, not the live stand). A forged `FACTORY_ATTEMPT` or a performer's `record.py add` of an `evidence` row with typed context fields -> as C3-1's error direction (residual, the critic reads).
- Variant rule: errs toward refusing. Cost: a re-call naming the variant.
- Resume: errs toward rerun. Cost: on a project with no build source each resume reruns its saved checks or leaves them open until her word at a due stop.
- `pending`: errs toward open. An assertion-bearing script on a manual obligation also gives `pending` until A25 (cost: a critic read).
- Pass match: errs toward lifting nothing. A redeploy with no product change voids the pass (cost: one question again).

Readers (Lead-measured: each spec part's readers are `forge/board/plan.json` and `forge/refs.json` only, by `dispatch.py context --all --owns`):
- `forge/board/plan.json` -- card A20's title follows PG47 at apply (it names screenshots). `forge/refs.json` -- unchanged (ids and files). `forge/tools/refs.py` -- unchanged (reads `### <id> `).
- blind spots of `critic.md`'s readers line: Grep `forge2-light-factory-spec` (-i) over READER_ROOTS less RECORDS -> `forge/board/plan.json` 97 lines (102 hits, critic t-9694), `forge/refs.json` 14 (the same Grep over the repo: 408 hits in 91 files, its positive control). Outside: `README.md` 1. Transitive: `dispatch.py context` and `check_coverage.py` read plan.json ids only. Built path: none. Pinned values: "build not identified" (part4-2 2, part8 3; PG3 now names both of its G6.2 states by it, as A30 (c) does), "green on another build" (part4-2 1), "input revisions" (part3b 1, part8 2), each in a passage or held. Prose: drafts and reviews are history. Stale base: the base line.
- card `amended by:` and `deps:` lines (PG41, PG43): Grep `amended by|amends:|deps:` (-i) over `forge/tools` -> refs.py 2 (docstring, a comment), words.py 1, worklist.py 1 (docstrings): no tool parses them; builders read them.
- the five-projects draft (frozen, L-153): unchanged. PG20 targets HEAD text beside P38's Old; P38, P39 and P41 apply unchanged, PG20 standing over them on manual obligations.
- future factory files (Glob `factory/**`: only `RULES.md` and `data/secret-patterns.yaml`, so no code reader yet): env `FACTORY_ATTEMPT` and the 2f `launch` field `attempt` (Grep: 0 hits; control `FACTORY_STORY` 3) -- writer the launch code (C4-1 build), readers `run_tests.py`, `evidence.py` (C4-4 build); `journal.py` and `dashboard.py` unchanged (a field carried, not grouped); A18's hook reads `FACTORY_STORY` only and `ask.py` refuses any `FACTORY_*` env: unchanged. `record-schema.yaml` gains `attempt`, `variant`, the `evidence` context fields, `stated_build` and result `pending` -- readers `exit_check.py`, `docs_build.py` change in the C3-1, C3-3, C3-5 builds. `knowledge-keys.yaml` `stand.variants` -- readers `stand.py`, `run_tests.py`, `evidence.py`, `record.py` change in the A9 and C4-4 builds. `run_stage.py` resume and pass match (C4-1 build). `critic.py` `pending` verdict by `record.py revise` (C4-2 build; no writer gate meets it: part 1b trail). `docs_build.py facts` Not proven (C3-5 build, PG38).

## 2. Passages (part3, part4-2, part8, frame; the part3b passages are in part 1b)

### R1 -- build identity has one home, A9 (N1, items 1, 7, 11; R7, R8)

**PG1** part3, C3-2 Supplied `tests` inputs. Old: «the build, environment or version the material states stays in the row as its applicability, judged at use (C4-4 evidence rules for old-build evidence)» New: «the build, environment or version the material states stays in the row as its applicability -- its build in the field `stated_build`, its stand variant in `variant` -- judged at use by A9's build rule»

**PG2** part4-2, A9 amends. Old: «C3-3 G6.2 predicate `result_per_obligation` reads the build.» New: «C3-3 G6.2 predicate `result_per_obligation` reads each row's build by the build rule below; C3-1 `runs` and `evidence` fields `attempt` (from env `FACTORY_ATTEMPT`, frame 2f) and `variant` (the variant rule below), `evidence` fields `product_build`, `stand_state`, `account`, `prep` (written by `evidence.py`, C4-4, never by the role), a supplied row's `stated_build` (the build the material states, as said), `runs` field `stated_build` (`run_tests.py record --build`, C4-4) and `variant` (`record.py add` refuses an undeclared one by the variant rule); C3-6 key `stand` field `variants` (names, each with an optional address and build-identity command; default none, `absent_means` one variant `default`; `source_must_be: any`: found by the `product` performer as the address is (edges) and set `found:<how>`, or the person's word; `since: 1`; a variant's account is the key's `account`, person-only, S10); C4-1 `resume` identifies the build before any reuse, and the pass match reads (variant, build) pairs.»

**PG3a** part4-2, A9 Delivers. Old: «Every `run_tests.py` run runs the build-identity command of key `stand` once at its start» New: «Every `run_tests.py` run and record, `stand.py probe` and `evidence.py` capture or attach names its stand variant (`--variant <name>`; VARIANT RULE: a name key `stand` `variants` does not declare -> refused, the declared list printed; variants declared and none given -> refused; none declared -> `default`; written on its row as `variant`); every `run_tests.py` run and every `evidence.py` capture or attach runs the build-identity command of key `stand` (the variant's own when `variants` gives one) once at its start»

**PG3b** part4-2, A9 Delivers. Old: «`stand.py probe --story` prints one block:» New: «`stand.py probe --story [--variant <name>]` prints one block for that variant (its address and build-identity command when `variants` gives them):»

**PG3** part4-2, A9 Delivers. Old: «G6.2: a green whose measured build differs from the latest measured build among the story's runs and probes -> not counted, "green on another build".» New: «BUILD RULE (the one home of build identity): a row's build is a `run_tests.py` run's or `stand.py probe` row's `product_build`, an `evidence.py` row's measured at capture or attach, or a supplied row's or a `run_tests.py record` run's `stated_build` (stated, never measured); an `evidence` row with none (a performer's `record.py add`) reads `unmeasured: not recorded`. A variant's current build is the measured build of its latest measured row by start among the story's runs, probes and evidence; an attempt's build on a variant is its latest measured row there (a supplied row: its receiving attempt's; an attempt with no measured row on the variant: the variant's current). G6.2 counts a green only when its build equals, byte for byte after trimming, both its attempt's build and its variant's current build; a measured green unequal to its attempt's or to its variant's current -> not counted, "green on another build: <b>, current <c>"; a supplied green, or a `record` green with `--build`, unequal to either, or a supplied one with no `stated_build` -> not counted, "supplied build <s>, current <c>"; a green whose build is unmeasured while its variant has a measured row -> not counted, "build not identified"; a row whose variant the key does not declare -> not counted, "variant <v> not declared". A variant with no build measured in the story counts its greens, named "build not identified" in the facts (an unknown build cannot prove a difference); another variant's measured build changes nothing for it. A row not counted stays open with its builds named in the facts' Not proven list (C3-5), never green; door: a run on the current build, or her word confirming that build for that row (`person_confirmed`, scope and basis stored, as the opening paragraph says). C3-2, C3-3, C4-1, C4-4 and A30 cite this rule and restate none of it.»

**PG4** part4-2, A9 edges. Old: «a green on an unmeasured build -> counted, named "build not identified" (an unknown build cannot prove a difference)» New: «on a variant with no build measured in the story (no command, none found, every identification failed), a green on an unmeasured build -> counted, named "build not identified" (an unknown build cannot prove a difference); beside a measured row of its variant -> not counted, the same name (the build rule); on resume nothing unidentified is reused (C4-1 `stopped`)»

**PG5** part4-2, A9 keys. Old: «K4 a 45 s build-identity command with `build_identity_timeout_s: 60` -> measured; with the default -> `unmeasured: timeout`, the run goes on.» New: «K4 a 45 s build-identity command with `build_identity_timeout_s: 60` -> measured; with the default -> `unmeasured: timeout`, the run goes on. K5 variant `clean`: R-1 green on 42, a later run `unmeasured: timeout` -> R-1 counted (42 the latest measured), the later green not counted, "build not identified"; an attempt measured 42, a later group 43 -> its green on 42 not counted, "green on another build". K6 a supplied green stating `42`, its attempt and the current measured `42` -> counted; stating `41` or nothing -> open, both builds named; her confirmation -> counted, `person_confirmed`. K7 variants `defective` and `clean` with different builds -> each green compared within its variant, neither "on another build". K8 a capture on 42 does not close its obligation once the current build is 43. K9 variant `api` with no build source, `web` measured -> `api`'s greens counted, "build not identified". K10 `--variant clen`, or none while `variants` is declared -> refused with the declared list; none declared -> `default`.»

**PG6** part4-2, A9 test. Old: «build per run {measured, redeployed, timeout} and other-build green» New: «build per run {measured, redeployed, timeout} and other-build green, build per evidence row {capture, attach, timeout, none recorded}, probe per variant (the counting rows are C3-3's, PG35)»

**PG7** part4-2, A9 project differs. Old: «build identity -> the project's command, else `unmeasured`, named;» New: «build identity -> the project's command (per variant when `variants` gives one), else `unmeasured`, named (a variant with no build measured: greens count, named; beside a measured row of its variant an unmeasured one is not counted; at a resume, the performer's other sources, then her word at a due stop); a supplied or recorded build -> as its source states it (`stated_build`), compared by the build rule; stand variants -> key `stand` `variants` (found or said), the project's names, else one `default`;»

**PG8** part4-2, A9 free agent. Old: «free agent: no -- it checks stand and build by hand; the card does it once per run, masks secrets, and never counts a green from another build.» New: «free agent: no -- it checks stand and build by hand; the card does it once per run and per captured evidence on each stand variant, masks secrets, and never counts a green from another or an older build, a stated build unequal to the measured one, or a saved green unidentified after a resume; on a variant with no build source it counts greens as a free agent would, named "build not identified".»

**PG9** part8, A30 (c), last sentence but one. Old: «A9's ordinary greens on an unmeasured build stay counted with "build not identified" -- only the closing of a red changes.» New: «A9's greens on an unmeasured build stay counted with "build not identified" when their variant has no build measured in the story; beside a measured row of their variant they are not counted, under the same name (A9's build rule) -- here only the closing of a red changes.» (A30's amends quote «A9 edge "a green on an unmeasured build -> counted"» stays true: PG4 keeps those words.)

**PG25** part3, C3-3 predicate list. Old: «`result_per_obligation` (a `record` run is proven only when» New: «`result_per_obligation` (each row's build read by A9's build rule; a `pending` result (C4-4) is no result, and a `results` row superseding it counts only when its `by` matches a `critic.py` launch event (N6; C4-2's `record.py revise`) or it rests on its own tool evidence (C4-4 `capture`); a `record` run is proven only when»

**PG35** part3, C3-3 test. Old: «G4.1 live link, supplied and stale inputs | A23, C3-2;» New: «G4.1 live link, supplied and stale inputs | A23, C3-2; G6.2 build rule {equal, another build, unequal to its attempt's build, older than the variant's latest in its attempt, a `record` green with a stated build equal and other, unmeasured beside measured, a variant with none measured, supplied equal, other, none and confirmed, two variants, a variant no longer declared} and `pending` {no result, closed by a critic-launch revise, a performer row not counted}; G4.2 per obligation {evidence on CHK-1.1 does not close CHK-1.2} | A9, C4-4, frame 3;»

**PG38** part3, C3-5 facts lists. Old: «and these lists, each whole: Not proven;» New: «and these lists, each whole: Not proven (each obligation `result_per_obligation` leaves uncounted, with the reason G6.2 names, A9's build strings and `pending: judgment owed` (C4-4) among them; a `pending` result is listed here only, never in Left to you);»

**PG46** part3, C3-5 test. Old: «lists whole at 300 rows | W-353;» New: «lists whole at 300 rows | W-353; Not proven holds each G6.2-uncounted obligation with its reason (an A9 build string, `pending: judgment owed`), a `pending` one absent from Left to you | A9, C4-4;»

**PG39** frame 2f, Event. Old: «- Event: `story`, `stage`, `group`, `agent`, `role`,» New: «- Event: `story`, `stage`, `group`, `agent`, `attempt` (on `launch`: `<stage>/<group>/<n>`, n = 1 + the earlier `launch` events of the same story, stage and group, so a relaunch takes the next n; written by the launch code, C4-1, and passed to the launch as env `FACTORY_ATTEMPT`), `role`,»

The C4-4 and C4-1 passages of R1 (PG10-PG19, PG26, PG30, PG31, PG36, PG40, PG41, PG43, PG44): part 1b.

### R2 -- a stand variant is a run field (N2; R9)

Carried by PG1, PG2, PG3a, PG3b, PG3, PG5 (K7, K10); part 1b PG11, PG13, PG15, PG40.

### R3 -- a pass's input revisions (N4)

**PG33** frame 2a, stage-state row `refused`. Old: «and the same rows, no row it names changed since its answer:» New: «and the same rows, no row it names changed since its answer and its (stand variant, build) pairs unchanged and measured where their variant has a measured build (C4-1):»

**PG34** part8, A28 (c). Old: «match the input revisions and scope named by the answer as well as the ids.» New: «match the input revisions (the named rows' `seq` and their (stand variant, build) pairs: C4-1 `refused`) and scope named by the answer as well as the ids.»

PG27-PG29, PG45 (C4-1): part 1b.

### R4 -- G4.2 per obligation (item 2)

**PG32** frame 3, row G4.2. Old: «| G4.2 | each planned check: applicable run or tool evidence for the case, build and conditions, or reason (C4-4) |» New: «| G4.2 | each planned obligation: applicable run or tool evidence for the case, build and conditions (A9's build rule; the stand variant a run field), or reason (C4-4) |»

### R5 -- a run never closes a manual obligation green (item 12; R12, R13)

PG20, PG23, PG24, PG37, PG42 (C4-4, C4-2): part 1b. PG12 and PG16 K13 (C4-4) carry the state and its key. PG21, PG22: withdrawn.

## 3. Test lines per changed card (strongest first; each is the card's own `test:` passage)

A9 PG6; C3-3 PG35; C3-5 PG46; C4-1 PG36; C4-4 PG17; C4-2 PG37. The frame, C3-2, A28 and A30 have no test line of their own: their readers are the cards above.

## 4. Siblings

- five-projects draft (t-9679; frozen, L-153): P38, P39, P41 apply unchanged; PG20 sits on the edge before P38's Old (disjoint) and stands over P38 on manual obligations. P55 (empty output -> `not_reached`) agrees. P26, P40 (C4-4 `project differs:`) and PG18, P15 and PG38 (C3-5 facts) use disjoint substrings.
- L-14 draft (t-9687; frozen, L-152): F1-a (C4-1 conductor outline) is a bullet PG26-PG31 do not touch. A29 (b), (c), K4 (F2-a..c) are cited, not edited. PG14 reads A29's stand state and its invariant "no green on a stand of unknown state".
- part 2 (t-9695): its C4-1 passages (PQ10-PQ12) and C3-3 test (PQ4) use substrings disjoint from PG30, PG31, PG35, PG36 (its own seam list); a later clause there keys to these News ("applies after part 1 PGn", seams file). A25's "its manual verdict stays the performer's" against PG23's critic closer is named for part 2's Q10 A25 passage, not edited here. Part 2 cites `attempt` and `variant` by these names (R9, R10).
- O3 (manual review): the pass binding gains (variant, build) pairs (R3). O4: the `bind.yaml` "batch tried" carries the new evidence fields unchanged. C3-1 `bind`'s "build identity equal to the live one when recorded" agrees with the build rule.
- C2-7 and C2-8/C4-7 share the comparison key: part 2. The control pair K2 (evidence with another build) needs PG14's `product_build` on evidence.
- No sibling passage targets part4-2 A9, part8 A28 (c) or A30 (c), C3-3's predicate line, C3-5's Not proven, C4-2, the frame G4.2 row, 2a `refused` or 2f. Grep of both frozen drafts for `\bA9\b|\bA28\b|\bA30\b|\bC4-2\b|G4\.2|result_per_obligation` -> L-14 26 hits, five-projects 7, all citations (r1).

## 5. Small choices closed

1. `attempt` (R10) travels as env `FACTORY_ATTEMPT`; outside a launch `none: outside a launch`. It lands on every `runs` and `evidence` row: R10 names `evidence.py` and `record`, and the build rule compares every row.
2. "role" = the product account of key `stand` (`account`); data preparation = the check's `precondition:` assumptions rows (F216 (a)). Both are tool-filled. The agent stays in `by`.
3. The variant is the role's target argument `--variant` on its own tools (like `--command`), refused when undeclared (R9). Key `stand` `variants` holds the names and optional per-variant address and build command.
4. A variant's current build = the build of its latest measured row by start (R7: "the latest build measured"); an unmeasured later row does not displace it.
5. A stated build is compared byte for byte after trimming. A different spelling -> her word or a rerun (Q2).
6. `pending` is a fifth result state. It closes by the critic's `record.py revise` or by a new manual pass with its own tool evidence; otherwise it is listed in Not proven only.
7. Resume identifies the build through `stand.py probe --variant` (its existing `runs` row); the performer's other sources enter as a found build-identity command, so the build stays tool-measured.
8. A pass on an earlier build is stale by derivation at the match (frame 2a "Derived, never stored"). No row is written.
9. The critic's reader is `context.py` (C4-2's road over `record.py load`): no `run_tests.py` or `evidence.py` listing exists at HEAD (part 1b trail); R13 lets the card name it.
10. A variant never measured keeps passes on the rows' `seq` alone (R8), so a project with no build command keeps her passes.

## 6. Questions (forks beyond R1-R5, each with a recommendation; all taken by R6)

- **Q1** (R1 reading; section 0 item 1). (a) Drafted: unknown beside a measured build of its variant -> open; a variant with no build -> counted and named (R8); resume reruns or asks at a due stop (R11). This is the existing A9 edge ("an unknown build cannot prove a difference", named), no new break of AR-27. (b) Literal: every unmeasured green open, and A30 (c)'s "ordinary greens stay counted" withdrawn. Cost of (b): a project with no build command gets no green without her word, and `free agent:` turns "worse". Rec (a).
- **Q2** (supplied build equivalence). (a) Byte-equal after trimming, else her word or a rerun (drafted). (b) The performer links the stated build to the measured one and the G4.C critic accepts it. Cost of (a): one rerun or one question when the case store spells the build differently. Cost of (b): a green resting on a role's typed identity, against R1. Rec (a).
- **Q3 / N3** (direct entry debtor). (a) With `plan` unentered, a requirement or expectation the receiving performer writes owes G3.1/G3.2 to the receiving stage (2c's "else the exiting stage"). It is asked in A3's `new_requirements` question at that stage's exit, with A3's late test read as true while `approved_plan_seq` is `null` on a route whose `plan` is unentered, and it stays `unconfirmed` until her `is_requirement`. Passages: C3-3 debtor table, A3 question line, C4-1 direct entry. (b) The performer writes no requirement on direct entry, and the conclusion stays open by "no reliable expectation source". Cost: a found expectation is lost. (c) Enter `plan` implicitly. Cost: it synthesizes an earlier exit, which C3-2 forbids. Rec (a).
- **Q4 / M1** (blind key). (a) `measure/autonomy/key.yaml` in C2-6 key form. The Lead authors it from the design's scenario: per case the expected result and the admissible evidence (any authorized tool; the old-build control "open, source kept"). Its commit precedes the first run row (C2-6 K3). C4-7 reuses it unchanged. (b) MyBooks `truth.yaml`. Cost: it lacks the three-case scenario. Rec (a).
- **Q5 / M2** (fixture owner). (a) C2-8 owns `measure/autonomy/fixture/` in C2-6 input form: the evidence, the alternative-tool access, two stand variants, the planted stand loss and the three controls. Its edge tells a planted loss (scored as case 3) from an infrastructure failure (`unmeasured`). (b) A new card. Cost: one more node for one fixture. Rec (a).
- **Q6 / M3** (same fingerprint fields, metrics). (a) C2-8 key K5: the arms are equal in every `compare` field but the prompt (chain against a single executor, not the baseline), with at least 2 fresh runs per arm. Metrics per arm: meaningful findings, false conclusions, open risks, wall, tokens, launches, questions. Decision line: an equal key score at lower cost -> the shorter route. (b) K2 as is. Cost: the design's comparison stays unmeasured. Rec (a).
- **Q7 / M4** (gate-pass and revoke variants). (a) One line in C2-8 and C4-7: measured as live-mode witnesses outside the pair (C4-1 K8, C4-3 K7, the managed-autonomy walk), never scored there. (b) A live-mode third arm. Cost: a measuring run outside comparison mode, against P8. Rec (a).
- **Q8 / M5** (scripted answers). (a) C2-8 names the case-3 branches it runs (postpone in run 1, another stand in run 2) and their `answers/` entries, the same file for both arms. A free-words entry is classed by the conductor (`go_on_without` once the L-14 draft lands). (b) Stop questions only. Cost: case 3's question goes unscripted and the arms diverge. Rec (a).
- **Q9 / items 8, 9** (control pairs, both orders). (a) C2-7 Delivers: the two control pairs (twins -> tie; evidence of another build -> the correct one wins) and each comparison are judged in both orders by fresh critics with one key. An order-dependent winner or a failed control -> `unmeasured`, named, no advantage claimed. C2-8 "as C2-7"; C4-7 inherits by "Repeat in C4-7". (b) One order. Cost: position bias goes unmeasured. Cost of (a): twice the judging spend. Rec (a).
- **Q10 / item 13** (replay timing). (a) A25 key: the replay wall (its `runs`) against an agent relaunch wall (A1 launches) in the report facts. Test rows: build with the defect -> red, fixed build -> green, visual check -> `pending`. It lands with A25 (deferred). (b) Measured in C4-7. Cost: no replay exists before A25. Rec (a).
- **Q11 / item 10** (groups by a mutable resource). (a) A `stand.md` rule (`amend:A29`) and the frame `check_group` reading: checks that share a mutable resource (account, data set, results folder) without proven isolation get one `check_group` or an order, judged by the G3.C critic. Key `stand` `sharing` stays whole-stand. (b) Per-resource leases in key `stand` `resources`. Cost: new lease machinery and a closed resource list in data. Rec (a).

## 7. Lead rulings (08.12.2026; decided by the Lead, the owner may cancel)

- R1 (N1, items 1, 7, 11): build identity has one home, A9; C3-2's pointer goes to A9; a result or a supplied row counts as green only on the measured build of the attempt it belongs to; a row on another or unknown build stays open with its build named (never "build not identified" silently, never green); on resume the build is identified again before any reuse, and a failed identification asks the person (C4-1) instead of reusing; an `evidence` row written by `evidence.py capture` or `attach` carries the attempt id, the build, the stand state, the role and the data preparation, filled by the tool from the run context, never typed by the role. Applied: PG1-PG10, PG14-PG19, PG25, PG26, PG30, PG31, PG35, PG36; reading Q1.
- R2 (N2): a stand variant is a run field; build comparison in G6.2 is per (build, variant). Applied: PG2, PG3a, PG3, PG5, PG11, PG13, PG15.
- R3 (N4): a pass's input revisions are the named rows' revisions plus the build identity and the stand variant; a new build stales the pass. Applied: PG27-PG29, PG33, PG34, PG36.
- R4 (item 2): frame G4.2 "each planned check" -> "each planned obligation". Applied: PG32.
- R5 (item 12): an action-only replay (no automatic expectation) with exit 0 never closes a manual obligation as green: it stays open until a person or the critic judges the shown screens; keyed to the five-projects draft's P38 New. Applied: PG12, PG16, PG20, PG23, PG24, PG37 (r2: PG20 re-keyed to HEAD by R12; PG21, PG22 withdrawn).

- R6 (forks Q1-Q11, the Lead 08.12): each taken as its recommendation (a). Q1 (a) is drafted here: an unknown build beside a measured one -> open; no build anywhere -> counted and named (A9, A30 (c) kept), resume asks. Q2 (a) drafted. Q3-Q11 (a) are not drafted in this file: their passages (C3-3, A3, C4-1 direct entry; C2-6/C2-7/C2-8/C4-7 key, fixture, fingerprint, live-mode witnesses, scripted answers, control pairs in both orders; A25 replay timing; `stand.md` and frame `check_group` mutable resources) go to a second draft, one writer per passage.
- R7-R13: forge/specs/20261208-spec-walk-prestart-gaps-seams.md

## 8. Trail

Read (r1): factory/RULES.md whole; `factory-design.md` up to "Что проверить до реализации" and "Управляемая автономность"; frame section 1 (variety), 2a, 3; manual review "Сценарии для следующего ручного прогона" and "Открытые стыки"; both walks; part2b C2-4, C2-6..C2-8; part3 C3-1, C3-2 (supplied), C3-3; part3b C4-1..C4-7; part4 A3; part4-2 A9; part5 A25; part8 A28 (c) line, A29, A30; the five-projects draft (sections 1, 3-7, P38-P41); the L-14 draft passage list; the p2a1 draft's header (history); `dispatch.py` READER_ROOTS, RECORDS.
Read (r2): the verdict and the seams file whole; RULES Universality, One action, Continuity; part4-2 A9 whole; part3 C3-2 supplied line, C3-5 facts and test; part8 A30 (c); part5 A25 Delivers and keys; frame 1 AR-7, 2a (record writer, states), 2f; part3b C4-1, C4-2, C4-4, C4-6; the five-projects P15, P26, P38-P41; part 2's passage list and seams; `forge/tools` for `amended by`.

Measured (Grep on the working tree, `-o` content, Olds as escaped literals; each hit is its own positive control):
- Olds kept from r1 (critic t-9694: 38/38 once at 47266e6; spec parts unchanged since, the brief's facts): PG2-PG9, PG25, PG32-PG35 here; the rest in part 1b.
- New or re-quoted Olds, one hit each: PG1 (part3, longer span), PG38 and PG46 (part3), PG3b (part4-2), PG39 (frame); the part 1b ones in its trail.
- Overlap: PG1's span holds no five-projects, L-14 or part 2 Old (Grep `applicability|material states` over the 08.12 drafts: only older drafts, history); PG38 vs P15 disjoint; PG39 vs part 2's PQ1, PQ29-PQ31 disjoint.
- `latest measured|input revisions|build not identified|green on another build` (-i) over the spec parts: part4-2 A9, part8 A28 (c) and A30, part3b C4-1 `refused` -- each passaged or held (r1).
- `forge2-light-factory-spec` (-i), repo-wide: 408 hits in 91 files; inside READER_ROOTS less RECORDS: plan.json 97 lines, refs.json 14 (r1).
- `amended by|amends:|deps:` (-i) over `forge/tools`: refs.py 2, words.py 1, worklist.py 1.
- Glob `factory/**`: `factory/RULES.md`, `factory/data/secret-patterns.yaml`.
- size: no shell; `estimate, not verified`: about 38,000 B by line lengths; the Lead runs `wc -c` on both files.
