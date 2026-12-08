# Spec walk: factory gaps of the pre-start checks walk and the managed-autonomy walk -- designer draft (t-9688, 08.12.2026)

Closes the factory items of two manual walks as spec passages (target, Old, New in guillemets; the form of `forge/specs/20261208-spec-walk-five-projects-fix-draft.md`): `forge/specs/reviews/20261208-spec-walk-prestart-checks-walk.md` (critic t-9681; items 1, 2, 7, 8, 9, 10, 11, 12, 13; forge items 3-6 are builder t-9686's) and `forge/specs/reviews/20261208-spec-walk-managed-autonomy-walk.md` (critic t-9682, L-11; N1-N4, M1-M5). Passages carry rulings R1-R5 (section 7). Every other open item is a question (section 6). No card, heading or gate row is added. A New holds no draft pointer.

- designer: this file (t-9688). manifest-skip: builder manifest -- a spec-text draft, no builder card; the Lead applies the passages.
- base: the brief's HEAD `00dcf4c` (the Lead's `git rev-parse --short HEAD`); this worktree's branch ref (`.git/refs/heads/ccr-8f3f01ea-yyf9dt`) reads `5e5b4b8e`. Whether the spec parts differ between the two: environment check is outside this role's tools -- a tier with Bash is needed (`git diff --stat 00dcf4c 5e5b4b8 -- forge/specs/2026112*-spec*.md`). Every Old below was found exactly once by Grep on the working tree (trail).

## 0. Contradictions in the brief, answered here

1. R1 says a row on an "unknown build" stays open, never green. A9 edges ("a green on an unmeasured build -> counted, named") and A30 (c) ("A9's ordinary greens on an unmeasured build stay counted") say the opposite, and the walk's item 7 proposed keeping A9's rule for ordinary runs. Read literally, R1 leaves every green open on a project with no build-identity command. Then `free agent:` becomes "worse", which RULES (Universality) does not accept. Drafted reading: "unknown" means unknown beside a measured build. An `unmeasured` row or current build counts as unknown when its variant has a measured row elsewhere, and a supplied row's build is always unknown because it is stated, not measured. With no build measured anywhere in the story, greens count and are named "build not identified" (the existing rule, never silent). On resume, a failed identification asks the person, as R1 says. This is question Q1.
2. R1 asks for "the role" on an evidence row. The manual review (section "Параллельные прогоны", item 2) means the product user role (the account), while R1's "never typed by the role" means the agent. Drafted: field `account` = the account of key `stand`. The agent stays in `by`. (Small choice 2.)
3. The cards C2-4, C2-7, C2-8, C4-7, A3, A25, A29 and the frame row `check_group` are named in the brief, but every gap in them is an open fork (N3, M1-M5, items 8, 9, 10, 13). They get questions, not passages. A25's actions-only rule is not changed: R5 applies it earlier (PG20).
4. "Every Old found once at HEAD 00dcf4c": this tree's ref differs, so the Olds were checked on this tree (base line).

## 1. Scope, invariants, checks, variety

**The build rule (R1, R2)** stands once, in A9 (PG3): a result, run or evidence row counts as green only on the measured build of the attempt it belongs to, compared per (build, variant). A supplied row's stated build is never a measured build. An `unmeasured` row beside a measured one is not confirmed. A row not counted stays open with its build named. C3-2 (PG1), C3-3 (PG25), C4-1 resume (PG26) and A30 (c) (PG9) point to it.
Also: the evidence context is tool-filled (PG14); a pass's inputs include build and variant (PG27); G4.2 is per obligation (PG32); an action-only exit 0 gives `pending` (PG20).

Variety walk (frame section 1 axes):
- axis 3: touched (R5): on a `mode: manual` obligation, a run that no runner form matches gives `pending` on exit 0 and stays `red: unknown cause` on non-zero. Runs on other obligations are unchanged. A form match still follows the summary (C4-4).
- axis 7: touched (R1, R2): stand variants are key `stand` field `variants`, absent -> one `default`. A variant name the key lacks is kept as said and named. With no build source the greens count and are named. On resume with greens to reuse, one question is asked.
- axis 9: touched: one `critical` question class at resume (the current build's identity). It is person-owned: only she can say the stand did not change when no tool can.
- axis 13: held: on a first story with no key `stand` the fields read `stand_state: not tracked` and `account: not set`, the build is `unmeasured`, and greens count and are named. Nothing blocks.
- axes 1, 2, 4, 5, 6, 8, 10, 12: variety: none -- no language, surface, readiness, source route, destination, host, language key or craft axis is read. axis 11: variety: none here -- grouping by resource is item 10, question Q11.
- narrows: none (R1 as drafted keeps the no-build-source road; R5 narrows a green to `pending` only on manual obligations).

Invariants touched and their change checks (DoD):
- RULES Continuity, "A gate does not decide on an unknown ... never a pass" and frame AR-27/AR-28 -- check: no New makes an `unmeasured` or stated build green beside a measured row of its variant (PG3, PG4, PG25). An action-only exit 0 is never green on a manual obligation (PG20-PG22).
- RULES Continuity, first bullet ("On resume, reuse applicable results ... ask the person to confirm an important input") -- check: a resume whose identification fails reuses nothing before her answer (PG26, PG30).
- RULES Continuity, "a person's word ... bound to the facts it was given for ... void once they move" -- check: the pass match reads build and variant (PG27-PG29, PG33, PG34).
- RULES Identity and evidence, "Evidence of execution is not evidence of coverage" -- check: `pending` is distinct from `green` in the row and the print (PG12, PG16).
- P26 and RULES Contracts ("a field required from a role is emitted by a command in its permitted set") -- check: the context fields are written by `evidence.py`, and `--variant` is the role's own option on its own tools (PG11, PG13-PG15).
- RULES Continuity, "Every field read has a producer" -- check: `attempt`, `variant`, `stand_state`, `account`, `prep` are produced by `evidence.py`; `variant` on runs by `run_tests.py`; `stated_build` by the receiving performer copying the supplier's words through `record.py`; `pending` by `run_tests.py`; its closing row by a `critic.py` launch. Each has a reader: `exit_check.py` G6.2, `docs_build.py facts`.
- RULES One action, "a fact with a reader function is read only through it" -- check: the journal is read through `journal.py`'s reader, knowledge through `knowledge.load`, the stand state through `stand.py status` (PG14).
- RULES Universality, the two questions -- check: changed answers carry new text: A9 (PG7, PG8), C4-4 (PG18, PG19), C4-1 (PG31). Unchanged and still true: C4-1 free agent, C4-2, C3-3, C3-2, A28, A30.
- `python -B forge/tools/refs.py check` green after apply (no `### <id> ` heading changes).

Checks added or altered (owner, class):
- G6.2 build rule per (build, variant): data (code), xref. A supplied build equal to the current one: data, xref. Her confirmation: intent.
- G4.2 per obligation: data, presence.
- evidence context fields: data (the tool writes them), presence; no new gate.
- resume identification before reuse: data (`run_stage.py`), xref. The build question: intent.
- pass match on build and variant: data, xref.
- `pending` from an action-only exit 0: data, shape. Its closing verdict: judgment (G4.C critic; the person reads the report at G6.P), judgment (P27).

Direction of error and adversarial inputs (A9's identification now gates reuse, supplied rows and passes; the exit code no longer decides a manual obligation):
- Build rule: errs toward open. Inputs: a supplied row stating the current build over evidence of an older one -> counted by code, and the G4.C critic opens the evidence (residual: judgment). A stand redeployed after the last measured row -> caught only by a later row (residual: G6.2 reads rows, not the live stand). A performer's `record.py add` of an `evidence` row with typed context fields -> the launch env and rows can be forged as in C3-1's error direction (residual, the critic reads). One timeout among measured runs -> the greens before it are not confirmed (cost: one run or her word).
- Resume: errs toward asking. Cost: one question per failed identification, and on a project with no build source one per resume with greens to reuse.
- `pending`: errs toward open. An assertion-bearing script with no runner form on a manual obligation also gives `pending` (cost: a critic read; A25's `expects` separates the two later).
- Pass match: errs toward lifting nothing. A redeploy with no product change voids the pass (cost: one question again).

Readers (Lead-measured: each spec part's readers are `forge/board/plan.json` and `forge/refs.json` only, by `dispatch.py context --all --owns`):
- `forge/board/plan.json` -- unchanged (no title or id changes). `forge/refs.json` -- unchanged (ids and files). `forge/tools/refs.py` -- unchanged (reads `### <id> `).
- blind spots of `critic.md`'s readers line: Grep `forge2-light-factory-spec` (-i) over READER_ROOTS less RECORDS -> `forge/board/plan.json` 97, `forge/refs.json` 14 (the same Grep over the repo: 408 hits in 91 files, its positive control). Outside: `README.md` 1. Transitive: `dispatch.py context` and `check_coverage.py` read plan.json ids only. Built path: none. Pinned values: "build not identified" (part4-2 2, part8 3), "green on another build" (part4-2 1), "input revisions" (part3b 1, part8 2), each in a passage or held (part8 A30 edge `fix accepted on your word, build not identified`: still true). Prose: drafts and reviews are history. Stale base: the base line.
- the five-projects draft (PG20-PG22): read by the Lead at apply. Those passages change its P38, P39 and P41 New text after those are applied.
- future factory files (Glob `factory/**`: only `RULES.md` and `data/secret-patterns.yaml`, so no code reader yet): `record-schema.yaml` gains `evidence` fields, `runs.variant`, `stated_build` and result `pending` -- readers `exit_check.py`, `docs_build.py` change in the C3-1 and C3-3 builds. `knowledge-keys.yaml` `stand.variants` -- readers `stand.py`, `run_tests.py`, `evidence.py` change in the A9 and C4-4 builds. `evidence.py` newly reads `journal.py`'s reader, `stand.py status` and `knowledge.load` (C4-4 build). `run_stage.py` resume and pass match (C4-1 build). `critic.py` `pending` verdict (C4-2 build). `docs_build.py facts` Not proven: unchanged as a reader that lists open obligations, now with more of them (`estimate, not verified`: whether C3-5's Not proven reads every G6.2-open obligation by its reason; check C3-5's facts list at build).

## 2. Passages

### R1 -- build identity has one home, A9 (N1, items 1, 7, 11)

**PG1** part3, C3-2 Supplied `tests` inputs. Old: «judged at use (C4-4 evidence rules for old-build evidence)» New: «judged at use by A9's build rule (a supplied green counts only when its stated build equals the build measured in this attempt; another stated build or none -> the obligation stays open, both builds named)»

**PG2** part4-2, A9 amends. Old: «C3-3 G6.2 predicate `result_per_obligation` reads the build.» New: «C3-3 G6.2 predicate `result_per_obligation` reads each row's build by the build rule below; C3-1 `runs` and `evidence` field `variant` (the stand variant used; absent -> `default`), `evidence` fields `attempt`, `product_build`, `stand_state`, `account`, `prep` (written by `evidence.py`, C4-4, never by the role), a supplied row's `stated_build` (the build the material states, as said); C3-6 key `stand` field `variants` (names, each with an optional address and build-identity command; absent -> one variant `default`); C4-1 `resume` identifies the build before any reuse, and the pass match reads build and variant.»

**PG3a** part4-2, A9 Delivers. Old: «Every `run_tests.py` run runs the build-identity command of key `stand` once at its start» New: «Every `run_tests.py` run and every `evidence.py` capture or attach runs the build-identity command of key `stand` (the variant's own when `variants` names one) once at its start»

**PG3** part4-2, A9 Delivers. Old: «G6.2: a green whose measured build differs from the latest measured build among the story's runs and probes -> not counted, "green on another build".» New: «BUILD RULE (the one home of build identity): a result, run or evidence row counts as green only on the measured build of the attempt it belongs to -- a `run_tests.py` run's `product_build`, an `evidence.py` row's measured at capture, a `stand.py probe` row's; a supplied row's `stated_build` is never a measured build. G6.2 compares per (build, variant): a variant's current build is the `product_build` of its latest row by start among the story's runs, probes and evidence. A green on a measured build equal to its variant's current build -> counted; on another measured build -> not counted, "green on another build: <b>, current <c>"; the green's or the current build `unmeasured` while the variant has a measured row -> not counted, "build not confirmed: <row>"; a supplied green -> counted only when its `stated_build` equals the current measured build byte for byte after trimming, else not counted, "supplied build <s>, current <c>". A row not counted stays open with its build named in the facts' Not proven list (C3-5), never green; door: a run on the current build, or her word confirming that build for that row (`person_confirmed`, scope and basis stored, as the opening paragraph says).»

**PG4** part4-2, A9 edges. Old: «a green on an unmeasured build -> counted, named "build not identified" (an unknown build cannot prove a difference)» New: «with no build measured anywhere in the story (no command, none found, every identification failed), a green on an unmeasured build -> counted, named "build not identified" in the facts (an unknown build cannot prove a difference); beside a measured row of its variant -> the build rule (not counted, "build not confirmed"); on resume a failed identification asks the person before any reuse (C4-1 `stopped`)»

**PG5** part4-2, A9 keys. Old: «K4 a 45 s build-identity command with `build_identity_timeout_s: 60` -> measured; with the default -> `unmeasured: timeout`, the run goes on.» New: «K4 a 45 s build-identity command with `build_identity_timeout_s: 60` -> measured; with the default -> `unmeasured: timeout`, the run goes on. K5 R-1 green on 42, a later run of the same variant `unmeasured: timeout` -> R-1 not counted, "build not confirmed". K6 a supplied green stating `42`, current measured `42` -> counted; stating `41` or nothing -> open, both builds named; her confirmation -> counted, `person_confirmed`. K7 variants `defective` and `clean` with different builds -> each green compared within its variant, neither "on another build". K8 a capture on 42 does not close its obligation once the current build is 43. K9 no build measured anywhere -> greens counted, "build not identified".»

**PG6** part4-2, A9 test. Old: «build per run {measured, redeployed, timeout} and other-build green» New: «build per run {measured, redeployed, timeout} and other-build green, build per evidence row {capture, attach, timeout}, unmeasured after measured, supplied {equal, other, none, confirmed}, two variants, no build anywhere -> counted and named»

**PG7** part4-2, A9 project differs. Old: «build identity -> the project's command, else `unmeasured`, named;» New: «build identity -> the project's command, else `unmeasured`, named (no build measured anywhere: greens count, named; beside a measured row an unmeasured one is not confirmed; at a resume, her answer); a supplied build -> as the material states it, compared with the measured one; stand variants -> key `stand` `variants`, the project's names, else one `default`;»

**PG8** part4-2, A9 free agent. Old: «free agent: no -- it checks stand and build by hand; the card does it once per run, masks secrets, and never counts a green from another build.» New: «free agent: no -- it checks stand and build by hand; the card does it once per run and per captured evidence, masks secrets, and never counts a green from another build, a build stated but not measured, or a saved build unconfirmed after a resume; with no build source at all it counts greens as a free agent would, named "build not identified".»

**PG9** part8, A30 (c), last sentence but one. Old: «A9's ordinary greens on an unmeasured build stay counted with "build not identified" -- only the closing of a red changes.» New: «A9's greens on an unmeasured build in a story with no measured build stay counted with "build not identified"; beside a measured row of their variant they are not confirmed (A9's build rule) -- here only the closing of a red changes.» (A30's amends quote «A9 edge "a green on an unmeasured build -> counted"» stays true: PG4 keeps those words.)

**PG10** part3b, C4-4 opening line. Old: «Link manual trace or action log and reproduction context to each attempt.» New: «Link manual trace or action log and reproduction context to each attempt: the tool-filled context fields of the `evidence` row (below) and the `runs` row's `variant` (A9).»

**PG11** part3b, C4-4 Delivers, `run` options. Old: «[--report <path>]... [--rerun-of <run-id>]`:» New: «[--report <path>]... [--rerun-of <run-id>] [--variant <name>]` (`--variant`: the stand variant run against, key `stand` `variants`, default `default`; a name the key lacks is kept as said and named; recorded on the `runs` row, A9):»

**PG12** part3b, C4-4 Delivers, result states. Old: «`results` per linked obligation (`green|red|not_reached|setup_stopped`, plan V19)» New: «`results` per linked obligation (`green|red|not_reached|setup_stopped|pending`, plan V19; `pending` = executed, the verdict owed to a judgment: a manual obligation's action-only run, edges)»

**PG13** part3b, C4-4 `capture` options. Old: «--phase before|after --kind screenshot|text|file|other:<words>`» New: «--phase before|after --kind screenshot|text|file|other:<words> [--variant <name>]`»

**PG14** part3b, C4-4 `capture` row. Old: «writes the `evidence` row (`artifact: <id>`, `obtained_by: evidence.py`, P26)» New: «writes the `evidence` row (`artifact: <id>`, `obtained_by: evidence.py`, P26), its context filled by the tool from the run context, never typed by the role: `attempt` (the id of the `launch` journal event whose story, stage, group and agent equal the launch env's, read through `journal.py`'s reader, C4-6; outside a launch `none: outside a launch`), `product_build` (A9's build-identity command, once at capture; else `unmeasured: <why>`), `variant`, `stand_state` (as `stand.py status` prints it, A29; before A29 or with no key `stand`, `not tracked`; `unknown` -> the row kept and read as A29 reads a run on a stand of unknown state, never green), `account` (the account name of key `stand`, never a secret value; absent -> `not set`), `prep` (ids of the live `assumptions` rows `about:` the check with `precondition:` words, F216 (a); none -> `none recorded`)»

**PG15** part3b, C4-4 `attach`. Old: «`evidence.py attach --file --why` (agent-supplied) -> row `obtained_by: agent`,» New: «`evidence.py attach --file --why [--variant <name>]` (agent-supplied) -> row `obtained_by: agent` with the tool-filled context fields of `capture`,»

**PG16** part3b, C4-4 keys. Old: «K11 a content refusal -> artifact kept, one gap `findings` row with the refusal text, no result row, no `bind.yaml`, exit 5.» New: «K11 a content refusal -> artifact kept, one gap `findings` row with the refusal text, no result row, no `bind.yaml`, exit 5; K12 `capture` and `attach` rows carry `attempt`, `product_build`, `variant`, `stand_state`, `account`, `prep` from the run context, none an option the role types; a build command timeout -> `unmeasured: timeout`, the evidence kept; two parallel launches' captures -> two `attempt` values; K13 a run linked to a `mode: manual` obligation, no runner form matched, exit 0 -> `pending: judgment owed`, never `green`; the critic's verdict row closes it.»

**PG17** part3b, C4-4 test. Old: «capture/attach, kind `other:` | P26, Д;» New: «capture/attach, kind `other:`, context fields {measured, timeout, outside a launch, no key `stand`, no precondition row, two attempts} | P26, Д, A9; a manual obligation's action-only run, exit 0 -> `pending` | the edges' exit-code rule;»

**PG18** part3b, C4-4 project differs. Old: «capture tool and kind -> key `commands.screenshot`, `--kind other:<words>`;» New: «capture tool and kind -> key `commands.screenshot`, `--kind other:<words>`; the product role and data preparation -> the account of key `stand` and the check's `precondition:` rows as recorded (absent -> named, never asked by the tool); stand variants -> `--variant` with the project's names (key `stand` `variants`);»

**PG19** part3b, C4-4 free agent. Old: «a manual pass proven by a tool (P26),» New: «a manual pass proven by a tool and bound to its attempt, build and stand (P26, A9),»

**PG25** part3, C3-3 predicate list. Old: «`result_per_obligation` (a `record` run is proven only when» New: «`result_per_obligation` (each row's build read by A9's build rule, per (build, variant); a `pending` result (C4-4) is no result, and a later result on its obligation counts only when its `by` matches a `critic.py` launch event (N6) or it rests on its own tool evidence (C4-4 `capture`); a `record` run is proven only when»

**PG35** part3, C3-3 test. Old: «G4.1 live link, supplied and stale inputs | A23, C3-2;» New: «G4.1 live link, supplied and stale inputs | A23, C3-2; G6.2 build rule {equal, another build, unmeasured beside measured, none measured anywhere, supplied equal and other, two variants} and `pending` {no result, closed by a critic-launch row, a performer row not counted} | A9, C4-4;»

**PG26** part3b, C4-1 `stopped`. Old: «If an important input cannot be confirmed, `ask.py` asks the person and records the scope of the answer.» New: «Before any reuse `resume` identifies the build again by `stand.py probe` (A9's command; its `runs` row): equal to the saved results' build -> they stand; another build -> they stay open with their build named and their checks are relaunched (A9's build rule); the identification fails, or no source exists while saved greens wait for reuse -> `ask.py` asks the person (`critical`, class: the current build's identity) whether the build is the one the saved results name, and nothing is reused before her answer; her yes is `person_confirmed`, bound to that build and the rows it names (A9). If any other important input cannot be confirmed, `ask.py` asks the person and records the scope of the answer.»

**PG30** part3b, C4-1 keys. Old: «Resume checks unchanged, partial change, changed goal and human-confirmed freshness.» New: «Resume checks unchanged, partial change, changed goal and human-confirmed freshness; resume with the build measured equal -> reuse; measured other -> the saved greens open with their build, their checks relaunched; identification timeout -> one `critical` question, nothing reused before her answer.»

**PG31** part3b, C4-1 project differs. Old: «supplied material -> the receiving stage, supplier and applicability kept;» New: «supplied material -> the receiving stage, supplier and applicability kept (its stated build compared by A9's build rule); a project with no build source -> one question about the build at a resume with greens to reuse, then reuse in her answer's scope;»

**PG36** part3b, C4-1 test. Old: «pass binding, its controls, `after_critic` return | C4-3;» New: «pass binding, its controls (a new build or variant with the rows unchanged lifts nothing), `after_critic` return | C4-3; resume build {equal, other, timeout -> question, no reuse} | A9;»

### R2 -- a stand variant is a run field (N2)

Carried by PG2, PG3a, PG3, PG5 (K7), PG11, PG13, PG15.

### R3 -- a pass's input revisions (N4)

**PG27** part3b, C4-1 `refused`. Old: «rule, rows and input revisions in the existing refusal trail (A28).» New: «rule, rows and input revisions in the existing refusal trail (A28); input revisions = the named rows' `seq`, plus the current build and stand variant of those rows (A9's build rule).»

**PG28** part3b, C4-1 `refused`. Old: «no row it names changed after its answer (each `seq` <= the answer's),» New: «no row it names changed after its answer (each `seq` <= the answer's) and the current build and variant are those journaled with the refusal it references (a new build stales the pass, derived at the match, never written),»

**PG29** part3b, C4-1 keys K8. Old: «a pass for another rule, row, changed inputs, an answer under a launch env, a revoked pass, a pass naming D1 lift nothing;» New: «a pass for another rule, row, changed inputs (a revised row; or the rows unchanged and a new measured build or another variant), an answer under a launch env, a revoked pass, a pass naming D1 lift nothing;»

**PG33** frame 2a, stage-state row `refused`. Old: «and the same rows, no row it names changed since its answer:» New: «and the same rows, no row it names changed since its answer and the build and stand variant unchanged (C4-1):»

**PG34** part8, A28 (c). Old: «match the input revisions and scope named by the answer as well as the ids.» New: «match the input revisions (the named rows' `seq`, the build and the stand variant: C4-1 `refused`) and scope named by the answer as well as the ids.»

### R4 -- G4.2 per obligation (item 2)

**PG32** frame 3, row G4.2. Old: «| G4.2 | each planned check: applicable run or tool evidence for the case, build and conditions, or reason (C4-4) |» New: «| G4.2 | each planned obligation: applicable run or tool evidence for the case, build and conditions (A9's build rule; the stand variant a run field), or reason (C4-4) |»

### R5 -- an action-only run never closes a manual obligation green (item 12)

**PG20** applies after five-projects draft P38 (part3b, C4-4 edges; Old = P38's New). Old: «each linked obligation's result follows the exit code (`green`)» New: «each linked obligation's result follows the exit code (`green`), except an obligation of a check `mode: manual`: an action-only run on it never closes it green -- exit 0 gives `pending: judgment owed`, open until the G4.C critic judges the screens the run showed or saved (C4-2) or the person does (the report's Not proven and Left to you lists); exit non-zero stays `red: unknown cause`»

**PG21** applies after five-projects draft P39 (part3b, C4-4 keys K1). Old: «with exit 0 the results `green` marked `summary: unknown: result by exit code`» New: «with exit 0 the results `green` marked `summary: unknown: result by exit code`, a `mode: manual` obligation's `pending: judgment owed`»

**PG22** applies after five-projects draft P41 (part3b, C4-4 test). Old: «exit 0 green marked» New: «exit 0 green marked, a manual obligation `pending`»

**PG23** part3b, C4-2 Delivers. Old: «for a `record` run it opens the linked evidence that exists (G4.C) and owes no re-run;» New: «for a `record` run it opens the linked evidence that exists (G4.C) and owes no re-run; for a `pending` result (C4-4: a manual obligation's action-only run) it opens the screens the run showed or saved and writes its verdict as a `results` row superseding the pending one (`green` or `red`, its reading in words, the run named), or leaves it `pending` with why when the screens cannot tell;»

**PG24** part3b, C4-2 keys. Old: «a probe counted as neither.» New: «a probe counted as neither; K8 a `pending` result whose saved screen shows the expected value -> the critic's `green` row supersedes it; screens that cannot tell -> it stays `pending` with why, in Not proven.»

**PG37** part3b, C4-2 test. Old: «`record` evidence and its "no proof" mark |» New: «`record` evidence and its "no proof" mark, a `pending` result judged {green, red, cannot tell} |»

## 3. Test lines per changed card (strongest first; each is the card's own `test:` passage)

A9 PG6; C3-3 PG35; C4-1 PG36; C4-4 PG17, PG22 (after P41); C4-2 PG37. The frame, C3-2, A28 and A30 have no test line of their own: their readers are the cards above.

## 4. Siblings

- five-projects draft (t-9679): P38, P39, P41 get PG20-PG22, keyed to their New. P55 (empty output -> `not_reached`) agrees. P26 and P40 share C4-4's `project differs:` line with PG18 but use other substrings (Grep: disjoint). P15 (C3-5 facts) is untouched: `pending` reaches Not proven by C3-5's existing list.
- L-14 draft (t-9687): F1-a (C4-1 conductor outline) is a bullet PG26-PG31 do not touch. A29 (b), (c), K4 (F2-a..c) are cited, not edited. PG14 reads A29's stand state and its invariant "no green on a stand of unknown state".
- O3 (manual review): the pass binding gains build and variant (R3). O4: the `bind.yaml` "batch tried" carries the new evidence fields unchanged. C3-1 `bind`'s "build identity equal to the live one when recorded" agrees with the build rule.
- C2-7 and C2-8/C4-7 share the comparison key: questions Q4-Q9 answer them together. The control pair K2 (evidence with another build) needs PG14's `product_build` on evidence.
- No sibling passage targets part4-2 A9, part8 A28 (c) or A30 (c), C3-3's predicate line, C4-2, the frame G4.2 row or the 2a `refused` row. Grep of both drafts for `\bA9\b|\bA28\b|\bA30\b|\bC4-2\b|G4\.2|result_per_obligation` -> L-14 26 hits (A28 and A30 cited inside C4-3 and A29 passages, C4-2 in its trail), five-projects 7 (A30 cited in P15, C4-2 cited in the A22 passages P31, P33); no Old of theirs lies in those cards' text.

## 5. Small choices closed

1. `attempt` = the id of the matching `launch` journal event, read through `journal.py`'s reader. No new env variable; outside a launch -> `none: outside a launch`.
2. "role" = the product account of key `stand` (`account`); data preparation = the check's `precondition:` assumptions rows (F216 (a)). Both are tool-filled. The agent stays in `by`.
3. The variant is the role's target argument `--variant` on its own two tools (like `--command`), default `default`. Key `stand` `variants` holds the names and optional per-variant address and build command.
4. The current build of a variant = the `product_build` of its latest row by start time.
5. A stated build is compared byte for byte after trimming. A different spelling -> her word or a rerun (question Q2 holds the alternative).
6. `pending` is a fifth result state. It closes by a critic-launch row or by a new manual pass with its own tool evidence; otherwise it is reported in Not proven and Left to you.
7. Resume identifies the build through `stand.py probe` (its existing `runs` row), not a second command road.
8. A pass on an earlier build is stale by derivation at the match (frame 2a "Derived, never stored"). No row is written.

## 6. Questions (forks beyond R1-R5, each with a recommendation)

- **Q1** (R1 reading; section 0 item 1). (a) Drafted: unknown beside a measured build -> open; no build anywhere -> counted and named; resume asks. (b) Literal: every unmeasured green open, and A30 (c)'s "ordinary greens stay counted" withdrawn. Cost of (b): a project with no build command gets no green without her word, and `free agent:` turns "worse". Rec (a).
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
- R5 (item 12): an action-only replay (no automatic expectation) with exit 0 never closes a manual obligation as green: it stays open until a person or the critic judges the shown screens; keyed to the five-projects draft's P38 New. Applied: PG12, PG16, PG20-PG24, PG37.

- R6 (forks Q1-Q11, the Lead 08.12): each taken as its recommendation (a). Q1 (a) is drafted here: an unknown build beside a measured one -> open; no build anywhere -> counted and named (A9, A30 (c) kept), resume asks. Q2 (a) drafted. Q3-Q11 (a) are not drafted in this file: their passages (C3-3, A3, C4-1 direct entry; C2-6/C2-7/C2-8/C4-7 key, fixture, fingerprint, live-mode witnesses, scripted answers, control pairs in both orders; A25 replay timing; `stand.md` and frame `check_group` mutable resources) go to a second draft, one writer per passage.

## 8. Trail

Read: factory/RULES.md whole; `factory-design.md` up to "Что проверить до реализации" and "Управляемая автономность"; frame section 1 (variety), 2a, 3; manual review "Сценарии для следующего ручного прогона" and "Открытые стыки"; both walks; part2b C2-4, C2-6..C2-8; part3 C3-1, C3-2 (supplied), C3-3; part3b C4-1..C4-7; part4 A3; part4-2 A9; part5 A25; part8 A28 (c) line, A29, A30; the five-projects draft (sections 1, 3-7, P38-P41); the L-14 draft passage list; the p2a1 draft's header (its C3-2.2 holds the old pointer: history); `dispatch.py` READER_ROOTS, RECORDS; `.git/HEAD` and its ref.

Measured (Grep on the working tree, `-o` content, Olds as escaped alternatives; each hit is its own positive control):
- part3 2/2 (PG1, PG25), plus PG35 1; part4-2 7/7 (PG2-PG8) plus PG3a 1; part3b 18/18 (PG10-PG19, PG23, PG24, PG26-PG31) plus PG36, PG37 1 each; frame 2/2 (PG32, PG33); part8 2/2 (PG9, PG34); five-projects draft 3/3 (PG20-PG22 Olds, lines of P38, P39, P41).
- `latest measured|input revisions|build not identified|green on another build` (-i) over the spec parts: part4-2 A9, part8 A28 (c) and A30, part3b C4-1 `refused` -- each passaged or held.
- `C4-4 evidence rules for old-build evidence`: part3 1, the p2a1 draft 1 (history), the walk 1.
- `forge2-light-factory-spec` (-i), repo-wide: 408 hits in 91 files; inside READER_ROOTS less RECORDS: plan.json 97, refs.json 14.
- Glob `factory/**`: `factory/RULES.md`, `factory/data/secret-patterns.yaml`.
- Sibling Grep (section 4): L-14 26, five-projects 7, all citations.
- The siblings' seams were read from their passage lists (five-projects sections 2-3: C4-4 P26, P38-P41, P55; L-14 sections 4-5: C4-1 F1-a, A29 F2-a..c). No shared Old.
- size: no shell; `estimate, not verified`: under 40,000 B by section lengths; the Lead runs `wc -c`.
