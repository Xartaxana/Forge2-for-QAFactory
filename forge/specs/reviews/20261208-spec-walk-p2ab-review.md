# Review t-9621: spec walk p2a (C4-1..C4-3, О1, О3) and p2b (C4-4, C4-8, О2, О4) drafts at 0a0e410 (critic, 08.12.2026)

Object: `forge/specs/20261208-spec-walk-p2a-draft.md` and `-p2b-draft.md`, read in the working tree (committed at 0a0e410). Old quotes were checked against the base worktree `/home/user/wt/merge-20261208` at cd2b6e0. Sibling drafts were read only at the seams T1-T7.

## Verdict lines

- p2a draft: fit_with_fixes -- 0 blocking. N1, N2, N8, N9 and N14 are fix before apply. N10 is non-blocking.
- p2b draft: fit_with_fixes -- 0 blocking. N3, N4, N5 and N6 are fix before apply.
- seams at siblings: N7 (p4) is fix before apply. N11 (p2d), N12 (p3a/p2b) and N13 (p3c) are non-blocking.
- old quotes: fit -- every Old occurs exactly once in its base file: p2a 39/39, p2b 20/20 (P1-P15, head and tail separately). Each head and tail pair sits on its own base line, or on the span P7 names (part 3b C4-8 Delivers..test).
- sizes: fit -- p2a 38459 bytes, p2b 37340 bytes (`wc -c`).
- headings: fit -- no heading in either draft starts with a card id (`grep '^#'`).
- line references: fit -- refs.py reports none in p2a or p2b. "08:33" and "08:37" are clock times.
- refs.py check (DoD): red -- 6 findings, all in `forge/specs/20261208-spec-walk-p2e-draft.md` (line references `SKILL.md:11-12`, `part3:34`, ...). None come from p2a or p2b. p2e's writer owns the fix.
- three questions per card: fit -- C4-1, C4-2, C4-3, C4-4 and C4-8 each carry `project differs:`, `free agent:` and `third question:`. The tools covered are `run_stage.py`, `critic.py`, `ask.py`, `run_tests.py`, `evidence.py`, `runner-forms.yaml` and `export_md.py` (leaves).
- light questions (every form a default, practice adopted, minimum code): fit_with_fixes -- N6 (`run_tests.py` grows where plan З says it shrinks).
- one road: fit -- supplied material and the agent path both land through `record.py`. No language, project or runner branch was added.
- VARIETY: fit_with_fixes -- an unknown runner output goes to the critic, and an unknown delivery outcome is named `unknown`. A `delivery` row with no `state` has no value (N4 b).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N4 a (`item: doc:<id>` duplicates `doc`) and N7 (T5 restated in p4). Grepped: `doc:<id>|doc\``, `re-runs or probes|re-run`, the kinds lists, `bind`, and the Old prefixes of both drafts across the 8 sibling drafts (no shared Old).
- CODE QUALITY: none found: spec text only.
- tests: fit_with_fixes -- every new behaviour has a K row. N3's content refusal has none. N14 is a count that disagrees with K2.
- forks: p2a P2A-1 (a) agree; P2A-2 (a) agree; P2A-3 (a) agree; P2A-4 (b) agree at a lower cost (spot-check 3). p2b F1 is the owner's and is left untouched. F2 agree, but only if F1 is (a) or (b); under (c) none of it applies. F3 agree. F4 (a) agree.
- class completeness: walked every `preview|build` in C4-1..C4-3; every `stops_waived` writer and reader (C3-6, frame 2a `at_stop`, C4-1.10, C4-3.2); every T5 text (p2b P1, p3a P21, p3c P11, p4 P32 and its two summary lines); every refusal door in the New texts (N3); and the `delivery` field lists in P7, P9 and P14 (N4).
- probe: none -- spec-draft gate; there is no code and no runner with `--root`.

## Seams T1-T7

- T1: agrees -- p2a's `conductor_fallback` and `person_words` (writer: the conductor) and `template_missing` (`ask.py`) match p2c's C3-1 kinds list. p2b names no kind.
- T2: agrees as to writers (C4-1 carries the move, C4-3 the choice). Residues: N1 and N10.
- T3: agrees -- every preview and build in C4-1/C4-2 and the `bug_or_not` body in C4-3 are replaced. C4-8 is now a contract card.
- T4: agrees -- p2b writes the text; p3c A28 cites C3-7. Residue: N4.
- T5: written two ways -- N2 (p2a relies on a rule that does not cover its case) and N7 (p4 restates the text). p3a P21 and p3c P11 cite by pointer.
- T6: half -- p2a writes its part; p2d A3 does not cite it (N11).
- T7: agrees -- `parallel_max` and `test_timeout_s` are keys; `refusal_relaunch_max` and F8 are data rows with doors. Residue: N14.

## Findings

N1. Fix before apply (p2a C4-3.2; S1, C3-6; failure_class: spec -- the p1b amend line as given). `knowledge.py set stops_waived --value <stop id>` replaces the list: C3-6 `set` writes a value row.
- Failure: the person waives G1.P by Q-1, then G3.P by Q-5. The live value becomes `G3.P`, so G1.P is asked again, against her word.
- One `--source answer:<qid>` cannot name both answers, so the report line "stop waived by your word <answer id>" cites Q-5 for G1.P.
- Smallest fix (a fork for the Lead, since C3-6 is phase 1's): `knowledge.py set stops_waived.<stop id> --value waived --source answer:<qid>` (C3-6 `set` already takes `<key>.<field>`). C3-6 "a list of stop ids" becomes "a map stop id -> waived, each with its own answer". C4-1.10 then reads each stop's own source.

N2. Fix before apply (p2a C4-1.11 and K6 against p2b P2; T5, О1). The agent path's output is to be "bound later by C4-4's rule". That rule covers only artifacts that `run_tests.py`/`evidence.py` keep with a `bind.yaml`, and it holds them only through X3 at a stage exit. Route `none` enters and exits no stage, so X3 never runs and nothing calls `bind`.
- Failure: `--route none` with the record busy. The agent's `run_tests.py run` exits 3 and leaves a `bind.yaml`, then the agent finishes. The run is never bound and never named.
- Smallest fix (C4-1.11 and K6): "the brief's last step is `record.py bind --all`; anything still unbound, and any file the agent made without a tool, is named in its closing print and in the `agent_path` decisions row".

N3. Fix before apply (p2b P2, P5, P10; О4, AR-9). `bind` re-adds the kept batch unchanged, and `add` is all or nothing ("a bad row refuses the batch", C3-1). So a refusal of the batch's content (a field the schema refuses, a writer gate) comes back at every `bind`.
- Each time it exits 3 with the door `record.py bind`, a door that never opens, while X3 holds the stage.
- P10's "inputs still apply" test covers only live ids and the build.
- Smallest fix: exit 3 with `bind.yaml` only when the record is busy or unreadable. Any other refusal takes P10's gap road: one `findings` row with the refusal text, the artifact kept, the debt left standing. Add a K row for it.

N4. Fix before apply (p2b P9, C3-1 `delivery`).
- (a) `item: doc:<id>` is a second form of the existing field `doc`.
- (b) The S3 document rows that phase-1 writers produce have no `state` value when it is absent; the draft is silent on this.
- Smallest fix: "`item` names a record row; a document keeps `doc`" and "`state` absent -> `written` with a `path`, `confirmed` with a `receipt`".

N5. Fix before apply (p2b F1 option text and P1; the owner's fork itself is left untouched). P1 puts on the re-run list every `run` whose `command_from` is `agent`. That is the default in a project with no key `commands.test` (axis 13), so every run of a first story is on the list. The L-114 note names only runs recorded `obtained_by`.
- F1 (a) still gives its cost as "one test run per recorded run".
- Smallest fix: F1 states the scope and cost of each option for both roads (`record`, `run --command`).
- Also mark the P1 second line, the tail of K3, K8, `command_from`/`rerun_of` and the re-run cells of the test row as "pending F1", so the applier knows what option (c) drops.

N6. Fix before apply (p2b P1 and K8; plan З says `run_tests.py` "shrinks"; minimum code). `--rerun-of` prints `same|differs|unknown` per test from the two summaries. With no runner form, both summaries are `unknown`, so the compare helps only where the optional parse already worked. The critic reads both raw outputs anyway (P27, ruling Е).
- Counter-proposal: `--rerun-of` only writes `rerun_of`. K8 becomes "writes `rerun_of`", and the "`--rerun-of` prints" sentence goes.

N7. Fix before apply (T5, sibling `forge/specs/20261208-spec-walk-p4-draft.md`: P32, the A34 line in section 1 and its edge line). p4 restates T5 as "the critic re-runs or probes at least one test" for runs "`obtained_by` another tool or the agent". p2b P1 says "a probe does not replace the re-run" and adds `command_from: agent`. That is two texts of one seam, and F1's answer would then have to land in two places.
- Smallest fix (p4's writer): "-> the critic's re-run of C4-4 (T5)", with no verb or scope of its own. The same goes for the two summary lines.

N8. Fix before apply (p2a C4-3.2 and C4-3.3; C4-9). `--scope project` names no place for the question row or its answer, since no record exists. C4-9 stores answers by `ask.py answer` under `<work_root>/collect/words/<stamp>-problems.txt`, but the `answer` CLI here is unchanged.
- Smallest fix (C4-3.3): "`--scope project`: the question and its answer as files under `<work_root>/collect/words/` (C4-9), no record row; `answer` takes the same scope".

N9. Fix before apply (p2a C4-3.5). The refusal "under a performer's launch env" leaves the conductor's launch open: C4-1 launches it with the same `FACTORY_*` env, and C4-3 Live decisions says it "relays the person's verbatim reply to this writer".
- If the conductor counts as a performer, the relay is refused. If it does not, a forged conductor env can answer.
- Smallest fix: "under any launch env (performer, critic, conductor); the session, the trusted ingress, writes the person's reply; the conductor only classes it". Change the Live decisions sentence to match.

N10. Non-blocking (p2a C4-1.10 against p2d F1). "Moves as on approved" says nothing about what a waived stop confirms. Agree with p2d F1 (a): a waived stop confirms no content.
- Addition: C4-1.10 should say whether a waived G3.P sets `approved_plan_seq`, which the move needs, with the waiver answer as its source. The Lead routes.

N11. Non-blocking (T6, sibling `forge/specs/20261208-spec-walk-p2d-draft.md` A3). `T6|О1` gets 0 hits in p2d (control: `О1` gets 18 in p2a), yet the brief says "A3 (p2d) cites".
- Smallest fix (A3 Delivers): "a supplied case's stated effect grounds its requirement at the receiving stage (C3-3 G4.1, T6)".

N12. Non-blocking (p3a Q1 against p2b section 7). C4-8's `amended by: A25`: p2b leaves it as is, while p3a recommends that p2b change it.
- Agree with p3a Q1 (a). The Lead names one writer: p2b P7 when p3a P18/P24 apply, else the phase-5 map.

N13. Non-blocking (sibling `forge/specs/20261208-spec-walk-p3c-draft.md` ruling table, "A29 (b) torn mark -- left to C4-4 (p2b)"). p2b has no such row (`torn` 0 hits; control: `stand` 4). The text is A29's, so p3c rules it (kept, AR-27).

N14. Fix before apply (p2a C4-1.6; the same wording is in frame 2a, F14). "The same set refused `refusal_relaunch_max` (2) times -> `no_move`" disagrees with the card's own K2, "the third identical refusal goes to `no_move`".
- Failure: two refusals reach `no_move` by .6 but not by K2.
- Smallest fix: ".6: after `refusal_relaunch_max` relaunches, the next identical refusal -> `no_move`". The frame line goes to the Lead as a fork.

## Spot-checks

1. Old quotes: Python `str.count` and `grep -F -c` on each base file give 1 and 1 for all 39 p2a Olds and all 20 p2b quote parts. P8's frame row also gives 1.
2. refs.py: all 6 findings are in p2e. None names p2a or p2b.
3. P2A-4: the collector card's Q21 row says "`collect/words/*` stays taken", so option (b) needs no new set row, only one K row.
4. `record_lock_wait_s` exists at base (part 3 C3-1 lock: data, 10). `revise` exists ("new row, `supersedes`").
5. p2b's claim that the X5 row is unchanged: frame X5 reads "nothing outward (2e) without a person's permission row | delivery". The per-item `permission` field is a join and does not change the meaning.
6. The S3 line in C4-2.2 matches the p1a C4-2 row verbatim.

## Trail

- Read: the brief whole; the p1-rereview2 shape; both drafts whole; base part 3b C4-1..C4-4 and C4-8; frame rows `refused`, `at_stop`, X3, X5 and P13; C3-1 sections and CLI; C3-6 Delivers and the `stops_waived` note; the manual review's "Открытые стыки" and its architecture section; plan v6 "Идея", "Что меняется" and the З table; p1b C4-1/C4-3 bullets; the p1a C4-2 row; sibling drafts at the seam hits (p2c C3-1 kinds and C4-9 lines, p2d F1-F4, p3a P21 and Q1, p3c P11 and the A29 rows, p4 P32); collector card Delivers and Q21.
- Commands: `git rev-parse` (0a0e410, base cd2b6e0); `scratchpad/t-9621-1/olds.py` (counts above); `overlap.py` (54 Olds against 8 drafts, 0 shared); `wc -c`; `python -B forge/tools/refs.py check` -> "refs: red, 6 findings" (p2e only); the grep counts named in the findings.
