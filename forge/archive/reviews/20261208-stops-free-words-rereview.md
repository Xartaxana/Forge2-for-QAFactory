SF-1 draft r2 (forge/specs/20261208-stops-free-words-draft.md, t-9777JGZ at f2ac74f, 39,706 bytes), re-review t-9795JGZ against r1 verdict t-9780JGZ: blocker -- 2 blocking findings (N1, N2), 1 non-blocking (N3); r1 findings 1-14 all fixed; failure_class: spec (N1: owner word W-405JGZ came after the r2 dispatch), recon (N2: the overlap grep missed PN-2)

## r1 findings
1. fixed: SF2, SF7, SF6 and K16 bound G1.5 to rows of stage `sources`. Re-trace: delivery seq 40, G1.P approved, `plan` writes REQ-4 at seq 55 (`stage: plan`). `doc_after_rows` does not read it, so there is no debt and no `sources` relaunch. A reopened `sources` owes G1.5 again.
2. fixed: A10 (3) (SF34), the C3-6 column (SF29) and K10 (SF35) now name `stand.variants.<v>.account|secret_names`. Re-trace: `set stand.variants.stage.account --source found:README` is refused by list (3) with the C3-6 door. SF34's road for the confirming question falls under N1.
3. fixed: SF36a-h give each LEASE UNIT its own lease, state, `reset` and `sharing`. Re-trace with A29 K16: a torn run on `mock` marks `<name>/mock` `unknown`, and a green on `stage` still counts. All units are taken in one L2 hold in name order, so there is no deadlock. A run on an unheld unit is tried alone. The residual is gone.
4. fixed: G6.2 reads `variant` (SF37, SF38, SF40, SF39, K15). Re-trace: CHK-3 `variant: stage` with a green R-5 on `test` is not counted at G6.2 and appears under Not proven. Her pass over G4.2 leaves it Not proven.
5. fixed: SF11b, SF41-SF43, SF33 and SF24 put the `decisions` row on F43's fields (`from` is a common row field, frame 2a). They add `target_stage` (`enum_from: stages.yaml`, refused naming the ids), and `run_stage.py` is its reader.
6. fixed: SF11b, SF12 and SF10 now agree: intent changed = REOPEN at `sources` or at `plan`, picked by `target_stage`.
7. fixed: SF11b (2) and SF10: a `critical` or `conductor` question is closed by her words and not asked again.
8. fixed: SF3 derives the step from `stop_answer`. Frame 2a: `stop_answer` is written on the move to `exited` and overwritten only when the stop is re-asked. Trace: after `change`, `stop_answer` is none, so any answer counts and the step is not asked again. After a reopen of an exited `sources`, the old answer (seq 50) is below `stop_answer` (seq 80), so both steps are asked.
9. fixed: SF11b (3) says a performer's new REQ goes to `new_requirements` (A3 r4).
10. fixed: SF11b is its own bullet. Its After anchor is C4-3 Delivers, part3b line holding "Never asked in `mode: comparison|night`." SF11 fixes "code. Words".
11. fixed: section 1 names AR-1, AR-15, AR-23 and AR-10.
12. fixed: SF10 is now `decisions` row x move.
13. fixed: SF8b puts the questions due by G1.P into the sources-step message.
14. fixed: SF11b puts `collect` and `notice` outside. Section 4 lists A28 (a), C2-8, `prove_by_run` and A3 as unchanged, with the reason. Control re-run: 2 files.

## Verdict lines
- Olds once in target: fit -- 58 anchors (54 Old, 4 After) found exactly once each, no self-overlap (script, trail).
- no Old overlaps the other 20261208 drafts: blocker -- SF15 shares PN-2's PN2l anchor and its K23 (N2). OB-1 (OB-P9b and SF34 are different sentences of A10 (3); OB-P12 and SF8b are different sentences), OB-2, HP-1, GK-1 and RD-1: none. SF31, SF38 and SF40 anchors sit inside the News of applied drafts (PQ31, RF8e, part1b) and are found once.
- W-405JGZ no road per answer: blocker -- 8 passages (N1).
- re-trace of r1 1-5: fit -- see above.
- W-405JGZ case (at G3.P: "run CHK-3 on stage, here is its address"): fit by general rules. The conductor classes it (2) FIXES and `plan` is relaunched with her words. The performer runs `knowledge.py set stand.variants.stage.address --source answer:<qid>`, an `any` field, so A10's `about` check does not apply. It revises CHK-3 with `variant: stage`, which C3-1 K8 finds declared, and G3.P is asked again after ORDER. At stage 4 the group takes unit `<name>/stage`, and G4.2 and G6.2 count only `stage` runs. An account in the same words is refused under the G3.P `about`, with C3-6's existing door (`ask.py ask --form critical --about knowledge:stand`), and is then stored. No step needed SF11b's environment case, SF25's her-word clause or SF34's road. That shows they are per-answer roads.
- closed choices of section 1: fit. LEASE UNIT = a variant with its own address keeps `defective`/`clean` serialised on one stand. `target_stage` is right: the row's `stage` is the conductor's input (AR-22), and code cannot derive the stage from her words. The sources step derived from `stop_answer` traces correctly (item 8).
- free words by the conductor, never code: fit -- SF11, SF11b, SF13, SF14, K23. `agree` is taken only from `--option` or its label alone.
- refusals name a usable door: fit -- undeclared `variant` (SF24), `target_stage` (printed ids), busy unit (SF36c), G1.5 (re-deliver or a pass), reason xref (SF18), found variant account (C3-6 door).
- one road (Q12): blocker -- the knowledge write from her answer is stated per key in SF11b and SF25, besides GK-1's general CALLERS sentence (GK-P12). That makes a second and third statement of one rule (N1).
- factory node (`project differs:`, `free agent:`): fit -- section 3 answers per group; no `not said`.
- VARIETY: fit -- unknown variant -> refused with the list and a door; no `variant` -> any declared for evidence, `default` for the lease; unreachable variant -> `env_missing`. Nothing defaults silently.
- duplication and consistency (Q4): fit_with_fixes -- N1 (rule stated thrice), N3 (writer side effect where a data reading does). Grepped `her word|new environment|free words` in the draft and `knowledge.py set|answer:` in part3 C3-6 and part4-2 A10.
- code quality (Q6): n/a -- no code.
- tests (Q5): fit -- K14-K17, K23, A9 K11, A29 K16 and C3-6 K10 are code-level. SF10 is cut to row x move.
- readers: fit -- section 4's new-name premise re-ran as 2 files, both RECORDS (the session `logs/journal/*.jsonl` and a new `logs/journal/snapshots/` file). Control `bug_or_not`: 2 files. base f2ac74f is origin/main: no (no origin/main ref).
- class completeness: axes walked -- per-answer roads over every SF passage (N1); knowledge-write statements (SF11b, SF25, SF34, section 0 item 4, GK-P5, GK-P12); key numbers in C4-3 against open drafts (N2); variant readers (G4.2, G6.2, docs_build, `record.py`, `run_stage.py`, `stand.py`); A10 (3) seams (OB-P9b).
- probe: none -- plan gate.

## New findings
N1. BLOCKING -- W-405JGZ: "the spec writes no road per possible answer of the person". Her new instruction is written into knowledge by the agent through the usual tool. GK-1 r0 already writes the one general sentence: GK-P12, C3-6 CLI bullet CALLERS: "After an answer -- one to `ask.py ask --about knowledge:<key>`, or any answer bringing a new instruction (an environment and its address, a rule) -- the `set` or `add` is made by the performer that receives the answer verbatim". C3-2's common knowledge line (GK-P5) goes with it. GK-1 N3 names SF-1's fix round as the executor of the cut. Passages that write a per-answer road, each to be replaced by a pointer to GK-P12/GK-P5 or simply cut:
  (a) SF11b Cases "a new environment -> a `stand` variant written by the relaunched performer (A9; an account takes A10's question), then named by the check" -> cut. GK-P12 plus (2)/(3) cover it.
  (b) SF11b Cases "a whole-plan reject (S8): about the plan -> (2), about the goal -> (3) at `sources`, no reason -> one follow-up (A28 (c)): redo the plan / the understanding is wrong / stop" -> cut. (1)-(4) and "a doubt between classes -> one follow-up naming both; no class -> a REMARK or a follow-up" already decide it. S8 re-traces to SF11b's general rule.
  (c) SF11b Cases "a dropped check leaving its REQ with none -> 'person decided not to check', `said_in` her answer" -> cut. Frame 2c's reason rule (SF16) and (3) cover it.
  (d) SF25 "or her word at any question (C4-3 DISAGREEMENT), written `--source answer:<qid>` by the relaunched performer; an account in her free words takes A10's question" -> "or her word (C3-6 CALLERS)".
  (e) SF34's parenthesis "one she gives in free words at another question, as a new environment at G3.P, is confirmed by one question `ask.py ask --form critical --about knowledge:stand` restating variant and name, its `holds` the checks of that variant, as a free-words grant is (edges)" -> cut. Keep only the two field names. A10's existing `about: knowledge:<key>` check and C3-6's door serve any person-only value said anywhere.
  (f) SF30a "one she added named with her answer" -> cut. "with its address and source" shows `answer:<qid>`.
  (g) SF30c "or her word names one" -> "when the project declares several".
  (h) section 0 item 4 and SF11b (3)'s A3 clause -> one pointer each: GK-P12, and "revised rows take their stage's roads (A3)".
  Carriers that stay because code needs them:
  - A9 `stand` `variants` as data (SF25 data part, SF26, SF27, SF27b, SF28).
  - check `variant` and its refusal (SF21, SF22, SF24).
  - its readers G4.2 and G6.2 (SF23, SF37, SF38, SF40, SF39, K15).
  - A29 lease per unit (SF36a-h).
  - person-only field names in A10 (3), the C3-6 column and K10 (SF29, SF34 names, SF35).
  - `decisions` `target_stage` (SF41-SF43, SF33).
  - the G1.P two steps (SF1-SF9, owner word W-395JGZ; `change` is an offered option, not a free answer).
  The cut also shrinks the draft, which sits 294 bytes under the cap. Dependency note: GK-1 lands first, or SF-1 carries the pointer with "after GK-1".
N2. BLOCKING -- SF15 vs PN-2 PN2l (forge/specs/20261208-agent-path-publish-draft.md, committed 93d5e30, an ancestor of f2ac74f). Both use Old «comparison -> never raised.» in C4-3 keys, and both write "K23". Applied in either order, the anchor survives as a prefix, so both land and C4-3 gets two K23 keys. Section 4's negative "No Old is OB-2's, PN-2's or HP-1's" does not reproduce (script, trail). Fix: number SF15's key K24 with a dependency note "after PN2l" (or agree the order with PN-2's fix round), and correct section 4.
N3. non-blocking, fix in round -- SF25 "The first variant written to a key with none also writes `default` with the key's address and commands" and SF27b. No writer is named. Read literally, it makes `knowledge.py` branch on key `stand`, a key-name branch in the generic writer. Otherwise it is a second write the performer must remember. If that write is missed, earlier `default` runs stop being declared, and a no-variant check loses them. Fix: one data reading in A9 and `stand.py`'s one resolver (C4-11): "`default` (the key's own address and commands) is always a declared variant". There is then no write and no ordering, and K11's last clause reads "`default` still declared after the first variant".

## Seam and class notes
- GK-1 N3 and N1 here are the same cut, owned by SF-1's fix round. GK-P9 and SF38 touch different C3-3 sentences.
- A29 residual (not a finding): two variants with their own addresses on one backend can only be serialised by omitting one address. A `sharing`/unit field is data if a project needs it.

## Spot-checks
- W-405JGZ: grep in forge/owner-words.yaml. Kind `word`, scope factory; its `open` names SF-1's environment passages and executor lead.
- `stop_answer` semantics: frame 2a `stages` row, quoted in item 8.
- A10 (3) `about` check applies to `source_must_be: person` fields only (part4-2 A10 Delivers). So an address from a G3.P answer is stored, an account refused.
- `from` is a common row field: frame 2a ("`by` (agent + role), `from`, `supersedes`").
- Key collision: part3b has 0 "K23" today, so the collision is between the two drafts only.

## Trail
- Read: r1 review; r2 draft whole; owner-words W-405JGZ; frame 2a (`stages`, conductor seam, common fields); part3 C3-6 (source rules, door), F43; part3b C4-3 structure (lines 49-60), One message per stop, `env_missing`; part4-2 A10 Delivers (3); GK-1 draft (header, GK-P5, GK-P12, notes N1-N4); PN-2 PN2l; OB-1 OB-P9b, OB-P12; draft headers of all 20261208 drafts.
- scratchpad/t-9795JGZ-1/olds.py: 58 lines count 1; "anchors: 58 Old: 55 After: 5" (the header line 19 holds one of each); OVERLAP SF31 prestart-gaps-part2 (applied PQ31), OVERLAP SF15 agent-path-publish (PN2l, unapplied), PARTIAL SF40 prestart-gaps-part1b (applied), OVERLAP SF38 rewalk-fixes (applied RF8e). The re-run after red-analysis-draft.md appeared gave the same 4 lines.
- `git merge-base --is-ancestor 93d5e30 f2ac74f` -> "PN-2 r0 before SF-1 r2"; `grep -c K23` part3b -> 0.
- `grep -rilE "sources_check|q-sources|G1\.5|target_stage|lease unit"` less specs/.git -> 2 journal files; control `bug_or_not` -> forge/worklist.yaml, forge/owner-words.yaml.
