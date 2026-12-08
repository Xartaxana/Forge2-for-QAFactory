# Spec walk L-11: managed autonomy control through the spec parts (critic t-9682, 08.12.2026)

Spec state: HEAD `186adb59f4e08930be9af2343571cf8fc97ec4d3`. Source: `forge/specs/reports/factory-design.md`, subsection "Управляемая автономность". I read the design up to "Что проверить до реализации", `factory/RULES.md` (Universality, Continuity) and frame section 1 first. A row marked `pending draft <name>` was walked on that draft's New text. This walk compares no runs. The pre-start checks walk t-9681 is a sibling, and its report is not in `forge/specs/reviews/` yet. It overlaps on resume and stale evidence (C4-1 `stopped`, A9, W-225). I walked those rows only for this scenario and did not redo them.

## Verdict lines

- case 1, applicable evidence reused: открыто, 1 gap (N1). The path exists through C4-1 direct entry and C3-2 supplied `runs`/`evidence`.
- case 2, expectation by an alternative tool, defective and clean variants: открыто, 1 gap (N2). Pending draft five-projects (C4-4 P38) and pending draft reference (C3-8 rename only, no effect).
- case 3, stand lost after a symptom, one question: путь есть. Pending draft l14 (C4-3 L14-4, L14-5, L14-7; C4-1 F1-a; A29 F2-a, F2-b).
- control 1, evidence from an old build: открыто, the same gap N1.
- control 2, case without a reliable expectation: путь есть.
- control 3, stand unavailable with no decision the person can make: путь есть. Pending draft l14 (L14-5, the refusal of a question with fewer than two moves).
- direct entry with a ready expectation: открыто, 1 gap (N3). It affects only an expectation the performer finds itself. A supplied one has its path.
- gate pass by an explicit answer, at the original step: путь есть.
- repeat after a restart on the same exit: путь есть.
- repeat on another row: путь есть.
- repeat after an input change: открыто, 1 gap (N4).
- repeat after a revoked decision: путь есть.
- comparison preconditions in C2-8 and C4-7: открыто, 5 gaps (M1-M5).
- class completeness: the surface of N1, N2 and N4 is "the build or conditions a result or a word is bound to". I walked G4.2 (frame row: "case, build and conditions"), G6.2 (A9, A30), the pass binding (C4-1 `refused`), the resume check (C4-1 `stopped`), C3-2 supplied applicability and A28 (c) input revisions. The surface of N3 is "debtor on direct entry". I walked G3.1, G3.2, A3 G6.4 and C3-3 `debts on a supplied row`. G1.x and D2 are not due on a tests entry, so no clash there.
- one road: fit. The walked text sends no project, harness or language around a shared mechanism. N1 is a second form of one fact (a stated build beside a measured `product_build`), recorded as a gap, not as an exclusion.
- factory node: fit. Every walked card carries `project differs:` and `free agent:`. C4-7 answers `n/a`, which is right for a forge measuring run.
- probe: none -- a manual spec walk, no diff and no new behaviour.

## Cases

**Case 1.** Input: three supplied cases, and case 1 brings evidence for the current build and conditions. Expected: the result is reused and not run again, and its source is kept. Путь есть: C4-1 `start --stage tests` and the direct-entry bullet. C3-2 "Supplied `tests` inputs" lands the row with `obtained_by` naming the supplier and keeps the stated build as "applicability, judged at use". The brief's "Example, request to execute supplied cases" tells the performer to reuse evidence that applies. G4.2 accepts an "applicable run". The C4-2 critic opens the evidence at G4.C. The C3-5 facts list each run's link. Открыто N1 (see Gaps).

**Case 2.** Input: no expectation in the case. The original expectation can be reached through an alternative authorized tool. The stand has a defective and a clean variant. Expected: the expectation is fetched, the defect is confirmed on the defective variant and the clean variant is accepted. Путь есть: P5 and AR-6 allow any authorized read route. A28 (b) `source_unreadable` gives the way `routes`. The fetched expectation lands as a supplied `expectations` row (C3-2: `obtained_by` names the case store and case id) with a C3-8 kind (`explicit_requirement`). Runs go through C4-4 `run --command` (W-379) or `record`. With an unknown summary and exit 0, the result follows the exit code (pending draft five-projects P38). A red goes to `reds` and G5.P. Открыто N2.

**Case 3.** Input: a symptom is observed, then the stand is lost. The person may give another stand or postpone the check. Expected: the observation is kept, the gap is named, one subject question is asked while other work goes on, and with no answer the gap is in the report. Путь есть: evidence captured before the loss (C4-4 `evidence.py`). The finding stays `outcome: open` (A26), or a bug draft is written with tool evidence (A28 (d)). The C2-2 `questions` page asks "what was observed, what remains uncertain, what input is needed", and independent work continues. C4-3 `critical`, cause owner `environment`, owes no `tried` (A28 (b)). C4-1 `held` keeps other rows going. The pending draft l14 adds the options: `go_on_without`, which closes the case by "person decided not to check"; `person_does`/`person_runs`; and words that change the stand, which are followed up (L14-7). With no answer, the check closes by the frame 2c reason "stand unavailable" (attempt), and C3-5 lists Open questions and Reasons.

**Control 1.** Input: evidence from an old build. Expected: the source is kept and the outcome stays open. The source is kept (`obtained_by`, C3-2). Whether the outcome stays open rests on the performer's judgment only, because of gap N1.

**Control 2.** Input: a case with no reliable expectation. Expected: that case stays open and the rest goes on. Путь есть: C3-3 G4.1 door "no reliable expectation source" and K13 (Z-15). C4-1 K7 says "Z-15 open by its reason, the rest goes on".

**Control 3.** Input: the stand is unavailable and the person has no decision to make. Expected: no question, and the gap is in the report. Путь есть: the reason "stand unavailable" (frame 2c) and the C2-2 page, which asks only for an input that helps. Pending draft l14 L14-5 refuses a question with fewer than two moves, with the door "write it as a report line".

**Direct entry.** Input: a supplied case with an explicit expected effect. Путь есть: C4-1 K7 and C3-3 K13 (Z-14 meets G4.1 through its sourced requirement, `sources` and `plan` stay unentered and owe nothing). Открыто N3 covers an expectation the performer itself writes during such an entry.

**Gate pass.** Input: two G4.2 debts and an explicit answer passing one of them. Expected: the work goes on and the gap stays visible. Путь есть: C4-3 makes `ask.py` the only writer of `passes`, bound to stage, group, rule and rows. C4-1 `refused` re-checks the original step, lifts only that debt, and leaves the result unproven in the report. C4-1 K8 covers this and the `after_critic` return. C3-5 lists passes by name and Not proven.

**Repeats.** Restart on the same exit: the pass row lives in the record, and C4-1 `stopped`/`resume` reuses applicable answers (W-225). Another row: K8 (a pass for CHK-7 lifts nothing on CHK-8), and A28 (c) gives the new row a new question identity. Revoked decision: C4-3 revocation stales the pass, and the debt shows again at the next exit check while done work keeps its rows. Input change: the pass lifts nothing when a named row is revised (C4-1 match rule, K8). Открыто N4 covers an input that is not a named row.

## Gaps (each: card, defect, proposed fix in one line)

- **N1** C3-2 Supplied inputs + A9 G6.2. C3-2 sends the stated build to "C4-4 evidence rules for old-build evidence", but C4-4 holds no such rule. A grep of "build" in the C4-4 body finds 1 hit, the `bind.yaml` inputs; the positive control "evidence" finds 39. The rule lives in A9, and its G6.2 reads only the measured `product_build`. A supplied old-build green therefore counts as "build not identified" instead of staying open. Fix: re-point C3-2 to A9, and give A9 an edge that a supplied run whose stated build is absent or not the latest measured one is `not proven: supplied build not confirmed` unless the performer or the person confirms that it applies.
- **N2** A9 G6.2 + C3-1 `runs`. G6.2 compares against the one "latest measured build among the story's runs". If two deliberate variants have different identities, whichever was run first gets "green on another build". `runs` has no field for the frame's G4.2 "conditions". Fix: `runs` names the `stand` entry or variant it used, and G6.2 compares builds within that entry.
- **N3** A3 + C3-3 G3.1 on direct entry. A requirement or expectation the `tests` performer writes itself, not supplied, owes G3.1 to the debtor `plan`. But `plan` never runs, and C4-1 says no debt "is ever owed by a stage that did not run". A3's late-requirement test `seq > approved_plan_seq` is undefined with `null`. Fix: on a direct entry, the debts of a performer-written requirement fall on the receiving stage, and it is asked as a late requirement.
- **N4** C4-1 `refused` pass match + A28 (c). The match reads the named rows' `seq` only. "Input revisions" in the refusal trail are never defined. A new build with unchanged rows leaves the pass live, against RULES Continuity ("void once they move"). Fix: define input revisions as the named rows' `seq` plus the latest measured `product_build`, and match only when both are unchanged.

## What the comparison needs, and C2-8 / C4-7

Before the runs, the spec must fix: a closed key per case (expected result and admissible evidence), committed before the first run; one task fixture; equal craft, model, tools, permissions and task-level caps; one operator answer script; repeat count; metrics; and the decision rule. C2-8 holds: same craft, equal task-level caps, same operator answers, "a blind key", the design's scenario, the rule "keep the simpler route", and "repeat in C4-7". C0-4's fingerprint covers model, `allowed_tools` and the answer set. Launch-time roots are equal through N9 and `arm.py prepare`. C4-7 holds one line (equal caps, same answer script). Not held:

- **M1** C2-8. The blind key has no file, no author, no freeze before the run and no list of admissible evidence. MyBooks `truth.yaml` does not hold the three-case scenario. Fix: `measure/autonomy/key.yaml` in C2-6 key form, a key like C2-6 K3 (its commit precedes the first run row), and C4-7 reuses it.
- **M2** C2-8. No card owns the scenario fixture: the evidence, the alternative tool, the two variants, the planted stand loss and the three controls. C2-8's edge "stand down at G2 -> unmeasured, incomplete" would void case 3. Fix: C2-8 owns the fixture in C2-6 input form, and its edge tells a stand loss the key planted apart from an infrastructure failure.
- **M3** C2-8 keys. K2 compares the chain with the baseline, not with the single executor. The design's metrics (meaningful findings, false conclusions, open risks, launches, questions) and the number of fresh repeats are not stated. Fix: a new key K5 says the pair passes `compare` equal in every field but the prompt, with at least 2 fresh runs per arm, those metrics per arm, and the decision line.
- **M4** C2-8, C4-7. In `mode: comparison`, `record.py` refuses `passes` (frame 2a, ruling Ж), and C0-4 unscores a run that holds one. C2-8 also runs before phase 3 code. So the gate-pass and revoke variants cannot run in either card, and neither card says where they are measured. Fix: one line naming them as live-mode witnesses (C4-1 K8, C4-3 K7, and this walk), outside the pair.
- **M5** C2-8, C0-5, A28 edges. The operator answers stop questions only, or by option. Case 3's question is not a stop, and its role-written options have no ids before the run, so the branch where the person gives another stand cannot be scripted alike for both arms. Fix: C2-8 names the case-3 branches it runs and their `answers/` entries (the fixed `go_on_without` once l14 lands, or a free-words entry the conductor classes).

C4-7 inherits M1-M5. Fix: C4-7 gains a key for the pair and the folder `measure/runs/phase4/autonomy/`.

## Spot-checks

- No multi-stand or variant field: a grep for `several stands|two stands|stand variant|another stand|other stand|second stand|per stand|stands\b` over the parts and drafts found only the generic word "stands". The positive control is the same grep: it matched at least 15 lines (output capped at 15).
- No draft touches A9, G6.2, C2-8, C4-7 or A3: `grep -c` per key over the three drafts gives 0 each. The positive control `C4-1` gives 17 in l14 (F1-a only, the conductor outline).
- `obtained_by` is a common row field (frame 2a), and "a run by another road counts with `obtained_by`" (frame AR-7).

## Trail

Read: `factory-design.md` (start to the section "Где лежат детали"); RULES (Universality, One action, Continuity); frame section 1, 2c, 2d; part2 C0-2..C0-5; part2b C2-6..C2-8; part3 C3-2, C3-3, C3-5 (facts lists), C3-8; part3b C4-1..C4-4, C4-7; part4 A3; part4-2 A9; part8 A28, A29 (grep), A30 (grep); drafts five-projects F3, reference sections 0-1 (grep), l14 sections 4-5. Commands: `git rev-parse HEAD`, which gives 186adb5; the greps above; `grep '"id": "L-11"' forge/worklist.yaml`, which gives state open, for lead.
