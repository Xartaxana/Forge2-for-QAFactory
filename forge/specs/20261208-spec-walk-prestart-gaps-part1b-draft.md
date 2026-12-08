# Spec walk: pre-start gaps, part 1b -- the C4-x passages (designer t-9699, r2 split of t-9688's draft, 08.12.2026)

This file holds the part3b passages of part 1, moved whole from `forge/specs/20261208-spec-walk-prestart-gaps-draft.md` in its revision r2 to keep both files under 40,000 bytes (the Lead pre-authorized the split; one writer per passage stays). Same form: target, Old, New in guillemets. Sections 0, 1 (scope, invariants, variety, readers), 3-7 (test lines, siblings, small choices, questions, rulings) are part 1's and cover these passages too; the Revision r2 block there names each change.

- designer: t-9699 (r2). manifest-skip: builder manifest -- a spec-text draft, no builder card; the Lead applies the passages.
- Moved here in r2: PG10-PG20, PG23, PG24, PG26-PG31, PG36, PG37; new in r2: PG40-PG45. PG21 and PG22 are withdrawn (part 1, Revision r2, B1).

## Revision r3 (the Lead, t-9722; the Architect's D-42 on L-156, critic t-9708's verdict `forge/specs/reviews/20261208-spec-walk-prestart-gaps-rereview.md`)

Part 1 has about 1,000 bytes left, so new text lands here (D-42); part 1 changes only PG3, PG6, PG35 and one Revision line.
- 1 (R22 stands) -> `variant` leaves PG14's tool-filled list and K12 (PG16): it comes from the checked `--variant` option, refused when undeclared.
- 2 (no sha256 added) -> PG23 reads the kept output (`output.txt`) and `--report` files as C4-4 keeps them; no hash of the raw output.
- 3 (D-42, correcting R22's "names the run it read") -> PG23: the `revise` row is a `results` row on the run of the pending row it supersedes, so that run's variant and build by A9's build rule; only evidence rows of that run's variant and build are a basis for a green; an evidence row of another build is named in the reading and is no basis.
- 4 -> PG3: a green unequal to its attempt's build or to its variant's current build -> "green on another build: <b>, current <c>"; a row in PG35.
- 5 (D-42) -> `run_tests.py record --build <as the source states>`, written as `stated_build` (PG40), read by the build rule as a supplied row's (PG3); none given -> the row as today; test rows PG6, PG17, PG35.
- 6 -> A9 siblings: the gate row reads each row's build by the build rule (PG51); the no-command edge reads per variant (PG52).
- 7 -> PG6 keeps the measuring rows only; the counting rows stay in PG35 (C3-3, the predicate's door).
- 8 -> C4-2's list of the critic's writes gains the `results` revise (PG53).
- 9 (note) -> the reader stays `context.py` (D-42 confirms).
- screens class (D-42) -> A20 heading, carried line and project differs (PG47-PG49), C3-5 `manual_pass_report` row (PG50). Frame 2d's line "manual fails attach `manual_pass_report`" names no evidence kind: not applicable.
- New Olds counted at HEAD (grep -cF over the spec parts): 1 each; none found in part 2, 2c or R21.

## 2. Passages

### R1 -- build identity has one home, A9 (C4-4, C4-1)

**PG10** part3b, C4-4 opening line. Old: «Link manual trace or action log and reproduction context to each attempt.» New: «Link manual trace or action log and reproduction context to each attempt: the tool-filled context fields of the `evidence` row (below) and the `runs` row's `variant` and `attempt` (A9).»

**PG11** part3b, C4-4 Delivers, `run` options. Old: «[--report <path>]... [--rerun-of <run-id>]`:» New: «[--report <path>]... [--rerun-of <run-id>] [--variant <name>]` (`--variant`: the stand variant run against, by A9's variant rule; recorded on the `runs` row with `attempt`, read from env `FACTORY_ATTEMPT`, frame 2f; outside a launch `none: outside a launch`):»

**PG40** part3b, C4-4 Delivers, `record` options. Old: «[--evidence <path|url>]... [--obligations <ids>]`:» New: «[--evidence <path|url>]... [--obligations <ids>] [--variant <name>] [--build <as the source states>]` (`--variant` and `attempt` as `run` gives them; `--build` written as `stated_build`, stated, never measured, read by A9's build rule as a supplied row's; none given -> the row as today):»

**PG13** part3b, C4-4 `capture` options. Old: «--phase before|after --kind screenshot|text|file|other:<words>`» New: «--phase before|after --kind screenshot|text|file|other:<words> [--variant <name>]`»

**PG14** part3b, C4-4 `capture` row. Old: «writes the `evidence` row (`artifact: <id>`, `obtained_by: evidence.py`, P26)» New: «writes the `evidence` row (`artifact: <id>`, `obtained_by: evidence.py`, P26), its context filled by the tool, never typed by the role: `attempt` (env `FACTORY_ATTEMPT`, the launch's attempt id, frame 2f; outside a launch `none: outside a launch`), `product_build` (the build-identity command of the row's variant, A9, once at capture; else `unmeasured: <why>`), `stand_state` (as `stand.py status` prints it, A29; before A29 or with no key `stand`, `not tracked`; `unknown` -> the row kept and read as A29 reads a run on a stand of unknown state, never green), `account` (the account name of key `stand` through `knowledge.load`, never a secret value; absent -> `not set`), `prep` (ids of the live `assumptions` rows `about:` the check with `precondition:` words, read through `record.py load`, F216 (a); none -> `none recorded`), and `variant` from its checked `--variant` option (A9's variant rule)»

**PG15** part3b, C4-4 `attach`. Old: «`evidence.py attach --file --why` (agent-supplied) -> row `obtained_by: agent`,» New: «`evidence.py attach --file --why [--variant <name>]` (agent-supplied) -> row `obtained_by: agent` with the tool-filled context fields of `capture`,»

**PG12** part3b, C4-4 Delivers, result states. Old: «`results` per linked obligation (`green|red|not_reached|setup_stopped`, plan V19)» New: «`results` per linked obligation (`green|red|not_reached|setup_stopped|pending`, plan V19; `pending` = executed, the verdict owed to a judgment: a run on a manual obligation, edges)»

**PG16** part3b, C4-4 keys. Old: «K11 a content refusal -> artifact kept, one gap `findings` row with the refusal text, no result row, no `bind.yaml`, exit 5.» New: «K11 a content refusal -> artifact kept, one gap `findings` row with the refusal text, no result row, no `bind.yaml`, exit 5; K12 `capture` and `attach` rows carry `attempt`, `product_build`, `stand_state`, `account`, `prep` from the run context, none an option the role types into the row, and `variant` from `--variant`, refused when undeclared; a build command timeout -> `unmeasured: timeout`, the evidence kept; two parallel launches' captures -> two `attempt` values; a relaunch's capture -> the next n; K13 a run linked to a `mode: manual` obligation, exit 0 or a runner form matching "1 passed" -> `pending: judgment owed`, never `green`; exit non-zero -> `red: unknown cause`; the critic's `revise` row closes a pending one.»

**PG17** part3b, C4-4 test. Old: «capture/attach, kind `other:` | P26, Д;» New: «capture/attach, kind `other:`, context fields {measured, timeout, outside a launch, relaunch -> next attempt, no key `stand`, `stand_state: unknown`, no precondition row, two attempts}, variant rule on run, record, capture and attach {undeclared name refused with the list, none given while variants are declared refused, none declared -> `default`}, `record --build` {given -> `stated_build`, none -> as today} | P26, Д, A9; a manual obligation's run {exit 0, a form matching "passed", exit non-zero} -> `pending`, `pending`, `red: unknown cause` | A25, the edges;»

**PG18** part3b, C4-4 project differs. Old: «capture tool and kind -> key `commands.screenshot`, `--kind other:<words>`;» New: «capture tool and kind -> key `commands.screenshot`, `--kind other:<words>`; the product role and data preparation -> the account of key `stand` and the check's `precondition:` rows as recorded (absent -> named, never asked by the tool); stand variants -> `--variant` with the project's names (key `stand` `variants`, found or said; an undeclared name -> refused with the declared list);»

**PG19** part3b, C4-4 free agent. Old: «a manual pass proven by a tool (P26),» New: «a manual pass proven by a tool and bound to its attempt, build and stand (P26, A9),»

**PG41** part3b, C4-4 deps. Old: «C4-2 (the critic's re-run),» New: «C4-1 (the launch env `FACTORY_ATTEMPT`, frame 2f), C4-2 (the critic's re-run),»

**PG26** part3b, C4-1 `stopped`. Old: «If an important input cannot be confirmed, `ask.py` asks the person and records the scope of the answer.» New: «Before any reuse `resume` measures the build of each variant the saved results name by `stand.py probe --variant <v>` (A9; its `runs` row): equal to the saved results' build -> they stand (A9's build rule); another build -> they stay open with their build named and their checks are relaunched; unmeasured -> the stage is relaunched with the unidentified variants named, and its performer first tries every other source it has (the runner's own version output, the project's build files, a version endpoint), each as a build-identity command set `found:<how>` in key `stand` (A9 edges) and measured by `stand.py probe` again; still unmeasured -> nothing is reused, the saved rows stay open named "build not identified", their checks rerun where the stand allows, and the person is asked at the next stop that is due whether the build is the one the saved results name (C4-3: confirmation of a current input); her yes is `person_confirmed`, bound to that build and the rows it names (A9); in `mode: comparison|night`, or while she has not answered, no question: the open rows are rerun or stay open in the report. If any other important input cannot be confirmed, `ask.py` asks the person and records the scope of the answer.»

**PG30** part3b, C4-1 keys. Old: «Resume checks unchanged, partial change, changed goal and human-confirmed freshness.» New: «Resume checks unchanged, partial change, changed goal and human-confirmed freshness; resume with the build measured equal -> reuse; measured other -> the saved greens open with their build, their checks relaunched; unmeasured -> the performer's found build command measured by the probe, else nothing reused, the rows open "build not identified", her word asked at the next due stop; comparison mode -> no question, the rows rerun; a variant with no build source at all -> the same, never a reuse unidentified.»

**PG31** part3b, C4-1 project differs. Old: «supplied material -> the receiving stage, supplier and applicability kept;» New: «supplied material -> the receiving stage, supplier and applicability kept (its build in `stated_build`, compared by A9's build rule); a project with no build source -> at a resume the saved greens rerun, or stay open for her word at the next due stop (A9);»

**PG36** part3b, C4-1 test. Old: «pass binding, its controls, `after_critic` return | C4-3;» New: «pass binding, its controls (a new build, a new variant or an unmeasured build with the rows unchanged lifts nothing; a variant never measured: the rows' `seq` alone), `after_critic` return | C4-3; resume build {equal, other, unmeasured -> a found command measured, still unmeasured -> no reuse and asked at the next stop, comparison -> rerun with no question, no build source at all} | A9;»

**PG43** part3b, C4-1 amended by. Old: «A1, A2, A3, A4, A5, A12, A13, A14, A19,» New: «A1, A2, A3, A4, A5, A9, A12, A13, A14, A19,»

**PG44** part3b, C4-1 Delivers, Launch. Old: «with env `FACTORY_STORY/STAGE/GROUP/AGENT` -> journal event (C4-6;» New: «with env `FACTORY_STORY/STAGE/GROUP/AGENT/ATTEMPT` (`FACTORY_ATTEMPT`: the launch's attempt id, counted by this code and written on its `launch` event, frame 2f) -> journal event (C4-6;»

### R3 -- a pass's input revisions (C4-1)

**PG27** part3b, C4-1 `refused`. Old: «rule, rows and input revisions in the existing refusal trail (A28).» New: «rule, rows and input revisions in the existing refusal trail (A28); input revisions = the named rows' `seq`, plus the set of (stand variant, build) pairs of those rows' runs and evidence (A9's build rule).»

**PG28** part3b, C4-1 `refused`. Old: «no row it names changed after its answer (each `seq` <= the answer's),» New: «no row it names changed after its answer (each `seq` <= the answer's) and its (variant, build) pairs are those journaled with the refusal it references, none `unmeasured` there or at the match unless that variant has no build measured in the story (a new build, a new variant or an unmeasured build voids the pass, derived at the match, never written),»

**PG29** part3b, C4-1 keys K8. Old: «a pass for another rule, row, changed inputs, an answer under a launch env, a revoked pass, a pass naming D1 lift nothing;» New: «a pass for another rule, row, changed inputs (a revised row; or the rows unchanged and a new measured build, another variant, or an unmeasured build at the refusal or the match beside a measured row of its variant), an answer under a launch env, a revoked pass, a pass naming D1 lift nothing;»

**PG45** part3b, C4-1 keys K8 (note 16: per obligation after R4). Old: «K8 G4.2 debts on CHK-7 and CHK-8, a pass for CHK-7: that debt lifted and unproven in the report, CHK-8's stays;» New: «K8 G4.2 debts on CHK-7.1 and CHK-8.1, a pass for CHK-7.1: that debt lifted and unproven in the report, CHK-8.1's stays;»

### R5 -- a run never closes a manual obligation green (item 12; R12, R13)

**PG20** part3b, C4-4 edges (HEAD text, the edge before five-projects P38's Old; disjoint). Old: «exit 0 with failed tests in the summary -> results follow the summary, discrepancy named, the critic judges against the raw output at G4 (ruling Е);» New: «exit 0 with failed tests in the summary -> results follow the summary, discrepancy named, the critic judges against the raw output at G4 (ruling Е); a run linked to an obligation of a check `mode: manual` never closes it green, whatever a runner form matches in its output and whatever its exit code (A25's actions-only rule, applied before A25: until A25's `expects` mark an assertion-bearing replay, A25 K3, every such run counts as actions-only), and this edge stands over the summary and exit-code edges here: passed by its form or exit 0 -> `pending: judgment owed`, open until the G4.C critic judges the evidence a tool kept of what the product showed (screens, text output, API responses; C4-2) or the person does from the report's Not proven list (C3-5); failed by its form or exit non-zero -> `red: unknown cause` (AR-28), classed at `reds`;»

**PG23** part3b, C4-2 Delivers. Old: «for a `record` run it opens the linked evidence that exists (G4.C) and owes no re-run;» New: «for a `record` run it opens the linked evidence that exists (G4.C) and owes no re-run; for a `pending` result (C4-4: a run on a manual obligation) it reads through its context (`context.py`, rows from `record.py load`) only what a tool kept of what the product showed (screens, text output, API responses): the run's kept output (`output.txt`) and `--report` files as C4-4 keeps them and the attempt's `evidence` rows (`evidence.py capture`/`attach`), never what a run showed and did not keep (frame AR-7, P26); it writes its verdict by `record.py revise <pending id>` (a `results` row `green` or `red` on the run of the pending row it supersedes, so that run's variant and build by A9's build rule; its reading in words, the evidence ids read; as the basis of a green it reads only evidence rows of that run's variant and build, an evidence row of another build named in its reading and no basis), or leaves it `pending` with why when that evidence cannot tell;»

**PG24** part3b, C4-2 keys. Old: «a probe counted as neither.» New: «a probe counted as neither; K8 a `pending` result whose captured screen, or a CLI run's kept output, shows the expected value -> the critic's `revise` row `green` supersedes it; evidence that cannot tell -> it stays `pending` with why, in Not proven; a file the run named but no tool kept -> not read.»

**PG37** part3b, C4-2 test. Old: «`record` evidence and its "no proof" mark |» New: «`record` evidence and its "no proof" mark, a `pending` result judged {green, red, cannot tell} from a capture and from a CLI run's kept output |»

**PG42** part3b, C4-2 project differs. Old: «a project lacking the command a probe needs -> `impossible` with why, "not proven" in the report;» New: «a project lacking the command a probe needs -> `impossible` with why, "not proven" in the report; what the product showed on a manual obligation's run -> any kind a tool kept (screens, text output, API responses), judged the same way (C4-4 `pending`);»

**PG47** part4-2, A20 heading. Old: «### A20 Manual-pass report with screenshots» New: «### A20 Manual-pass report with its evidence»

**PG48** part4-2, A20 carried. Old: «screenshots inline or linked in the project's way, still tool-recorded (P26, ruling Е)» New: «what a tool kept of what the product showed (screenshots, text output, API responses; C4-4) inline or linked in the project's way, still tool-recorded (P26, ruling Е)»

**PG49** part4-2, A20 project differs. Old: «the report's form and where screenshots sit» New: «the report's form, the kind of evidence the product gives and where it sits»

**PG50** part3, C3-5 table, row `manual_pass_report`. Old: «screenshots inline (relative paths, before/after)» New: «what a tool kept of what the product showed (screenshots, text output, API responses), inline or linked by relative path, before and after where the check has both»

**PG51** part4-2, A9 gate row. Old: «predicate `result_per_obligation` (reads `product_build`)» New: «predicate `result_per_obligation` (reads each row's build by the build rule)»

**PG52** part4-2, A9 edges. Old: «no build-identity command -> `unmeasured`, greens count and the facts name "build not identified" (C3-5)» New: «no build-identity command -> `unmeasured`; on a variant with no build measured, greens count and the facts name "build not identified" (C3-5)»

**PG53** part3b, C4-2 Delivers, the critic's writes. Old: «the critic writes `critic_findings` (gate, about, round), `probes` and `reason_verdicts` for routed `other` reasons (N7) via `record.py`.» New: «the critic writes `critic_findings` (gate, about, round), `probes`, `reason_verdicts` for routed `other` reasons (N7) and the `results` revise of a `pending` result (below) via `record.py`.»

## 8. Trail

Read at HEAD (working tree; the Lead's base 3035d65): part3b C4-1 (amended by, Launch, `refused`, `stopped`, keys, test, project differs, free agent), C4-2 (Delivers, keys, test, project differs, free agent), C4-4 (opening, Delivers, `capture`, `attach`, deps, keys, edges, test, project differs, free agent), C4-6; part5 A25 (actions-only sentence, K3); frame 2a writer list, 2f; the five-projects draft P38-P41.

Measured (Grep on the working tree, Olds as escaped literals, `-o` content):
- PG10-PG19, PG23, PG24, PG26-PG31, PG36, PG37: their Olds unchanged from r1, counted 1 each by critic t-9694 at 47266e6; spec parts unchanged since (the brief's facts).
- New Olds, part3b, one hit each: PG20 (C4-4 edges), PG40 (C4-4 `record`), PG41 (C4-4 deps), PG42 (C4-2 project differs), PG43 (C4-1 amended by), PG44 (C4-1 Launch), PG45 (C4-1 K8). Each hit is its own positive control.
- Overlap: PG20's Old ends where P38's Old («exit non-zero with no parse ...») begins: disjoint; P26/P40 (C4-4 project differs) do not meet PG18; part 2's PQ10-PQ12 (C4-1) and PQ22-PQ24 (C4-7) Olds do not meet these.
- Grep `FACTORY_ATTEMPT` over the repo: 0 hits; control `FACTORY_STORY`: 3 hits (part3b C4-1, part4-2 A18 edges, a recon table).
- Grep `only from` (-i) over part3: 3 hits (C3-1 writer gates on `passes`, `probes`, `reason_verdicts`, `critic_findings`; the `stops_waived` row; N6), none on `results`: a critic's `record.py revise` of a `results` row meets no writer gate.
- Grep `evidence\.py (list|show|read)|run_tests\.py (show|list|read)` over the spec parts: 0 hits; control: `record.py load` (C3-5) found by the same Grep's third alternative. So PG23 names `context.py` (C4-2's read road) as the critic's reader.
- size: no shell; `estimate, not verified`: about 17,000 B by line lengths; the Lead runs `wc -c`.
