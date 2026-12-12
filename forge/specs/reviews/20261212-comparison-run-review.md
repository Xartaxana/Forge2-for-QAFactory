# Plan review: comparison-run spec r0 (audit fixes plan item 15, t-10184PKP), critic t-10187PKP

Spec: forge/specs/20261212-comparison-run-spec.md, read on the working tree (sha256 `ec6e16cf...`). It differs from 885d4097 by one line: the section-6 refs.json reader line no longer says "token A38". That is the Lead's edit (his note) and is not a finding. The scratch build is `git archive 885d4097` with that one spec line copied in, at scratchpad/t-10187PKP-1/tree, plus a control copy `ctl`. The checkout HEAD has moved on to afb9a746. part2, part2b, part3b and the spec are equal between 885d4097 and that HEAD, apart from the Lead's line.

## Verdict lines

- overall: blocker -- 2 blocking findings (B1, B2), failure_class: spec; 7 non-blocking fixes (N1-N7)
- section 1 scope, invariants: fit_with_fixes -- the yardstick is kept. The build only inserts text: on every changed line the edits are pure inserts, the line counts are unchanged (121 and 308) and there is no CR. So K1, the `free` arm, truth.yaml and the 5x ceiling all stand. N1 applies here.
- section 2 arms: fit -- each audit variant is an `arm`, never the fingerprint `variant` (C0-4 fingerprint field `variant` = A30). Every flow arm is the story flow (W-528PKP).
- section 3 runs (S4): fit_with_fixes -- every run has a moment and a carrier. The cr-1..cr-5 moments leave out the L-428PKP build (N1). cr-9 cites "(Q8)" (N3).
- section 4 matrix vs audit section 8: fit_with_fixes -- 14 rows, one per audit row. The observables match the audit wording, rows 09-12 run in three modes on training data with a state check, and no row assumes a flow other than the story flow. Rows 09-12 now have a second definition, from a landing after the base (N6).
- section 5 pairs: blocker -- B1 (the UNFAMILIAR bar has no scoring input) and B2 (NO FLOWS run count against K6). Each of the ten OLDs greps once at 885d4097.
- E keys / witness: fit -- PASS on the build, exit 0. The negative control (unbuilt copy) FAILs with 22 lines, keys from both files firing, plus the `gone` key.
- section 6 readers: fit -- the premise re-run reproduces (trail). Stale-base line, answered: base 885d4097 is origin/main: no (origin/main b4b75cff; PR #90 is merged into HEAD after the base -> N6).
- Q1 (a): fit_with_fixes -- the ruling's content (MyBooks outside LOCAL-1, and the `generality not measured` line stays) is not in m1 (N2).
- Q2 (a): blocker through B2.
- Q3 (a): fit_with_fixes -- L-428PKP is open and its text lists the four arms of m3. The spec never names L-428PKP (N1).
- Q4 (a): fit -- C0-4 holds "never an arm on the agent-led path (C4-13; a row of `forge/tests/test_score.py`)". L-428PKP has to turn that guard; N1 asks for this to be written.
- Q5 (a): fit_with_fixes -- m5 also lets phase 4 close without row 13, which no ruling covers (N4). The item 13 premise is stale (N6).
- Q6 (a): fit -- premise at HEAD after the definition landed: FACTORY section 14 item 2 ("два прогона фабрики и один прогон свободного агента") and section 15 item 10 are both present.
- Q7 (a): fit_with_fixes -- N3.
- W-528PKP: fit -- a bug-fix request appears only in free arms. Every flow arm and every matrix mode is the story flow.
- class completeness: walked the twin of c3 (C2-8 K7) in C4-7's repeat of the autonomy pair (N5); K numbering (C2-8 K1-K6, so K7 is new; C4-7 K1-K5, so K6 is new); the sibling specs on the same files (self-check: "for item 15: no need"; stand-substitution: A9/A29 only); and the light-security docs (N6).
- one road: fit -- every arm is prepared and launched by `arm.py`, no hand launch is scored, and Q3 (c) is refused. The rest rides L-428PKP.
- factory node: fit -- `project differs: n/a` and `free agent:` are both answered. The spec is a forge-internal measurement.
- VARIETY: fit -- the walk covers axes 1-13. No unknown value blocks or defaults: an unknown becomes `not run` or `unmeasured`.
- tests: fit -- witness first, refs second. No duplicate key. Every NEW has a `present` key, and m7 also has a `gone` key.
- ratchet raises: none -- refs.json is unchanged and its part2b legacy row stays `A38`.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- matrix rows 09-12 and forge/specs/20261212-light-security-acceptance.md rows 9-12 (N6). Grepped `C4-7|09-12|item 13|L-120` over the 20261212 specs.
- CODE QUALITY: none found: texts-only spec, no code
- probe: none -- plan gate; no new behaviour in code. The witness negative control and the refs positive control stand in.

## Findings

B1 (blocks; m1, E). The UNFAMILIAR bar cannot be computed. C0-4's cell takes `truth.yaml` as input: "Cell: input = `truth.yaml` + a judgment file per run". Task U's key is `measure/free-path/U/key.yaml` in C2-6 key form, which is scored per defect id caught or missed. m5 even voids a U key row that equals a truth card. Example: cr-1 runs `free` and `free+factory` on U and judges both against key.yaml. "Not worse on any row of C0-4's table" then has no rows. Success 2 of the plan can only come out `unmeasured`, or the table rows are read against the wrong input.
OLD ``Bar (audit fixes plan, success 2): `free+factory` not worse than `free` on any row of C0-4's table on the same task``
NEW (recommended) ``Bar (audit fixes plan, success 2): `free+factory` not worse than `free` on the same task -- on task U on every row of its key (per key row `found | missed`, false conclusions, judged by the key as C2-8 K5), on the story on any row of C0-4's table``. The E key changes to the same text.
Alternative: U's key is written in `truth.yaml` card form with its own truth version. The choice is the Lead's.

B2 (blocks; m1 against m4 K6). NO FLOWS is scored "against this card's `free` and `factory` rows". K1 gives `free` one run per project (C4-7 Delivers, F6 (a); FACTORY section 14 item 2 says the same). m1 says "at least 2 fresh runs per arm, outside K1's six runs", and m4 K6 says "per comparison at least 2 measured runs per arm". Example: on MyBooks, NO FLOWS's `free` arm has 1 run, and those runs sit inside K1. K6 is red as written, or gets read loosely.
OLD ``on the story, against this card's `free` and `factory` rows`` (greps once on the build)
NEW (recommended) ``on the story, against `free` and `factory` arms of its own (2 fresh runs each, outside K1's six; K1's rows shown beside)``
Cheaper alternative: K6 gets "(NO FLOWS: its new arm; `free` and `factory` are K1's rows)". That puts a carve-out in Q2 (a), so it is the Lead's ruling.

N1 (does not block; section 1 Needs, m3, section 3). The spec never names L-428PKP. Grep `L-428PKP` over the spec gives 0; the worklist has it, state open.
Section 1 OLD ``the arms of section 2 -- Q3;`` NEW ``the arms of section 2 -- Q3 (a), node L-428PKP, landing before C4-7 runs; it also turns C0-4's `never an arm on the agent-led path` guard and its `test_score.py` row for `factory-led` (Q4 (a));``.
m3 OLD ``and `skills: none`;`` NEW ``and `skills: none` (L-428PKP);``.
cr-1 moment: add ``and L-428PKP's arms built``.
DoD id list: add L-428PKP.

N2 (does not block; m1). OLD ``on task U, a request that matches no whole flow,`` NEW ``on task U, a new free request on MyBooks outside LOCAL-1 (Q1 (a); A30 (d)'s `generality not measured` line stays) that matches no whole flow,``. Also name the project or projects behind "on the story" in KNOWLEDGE and NO FLOWS.

N3 (does not block; section 3 cr-9). OLD ``three training packs (Q8)`` NEW ``three training packs (Q7)``. The spec has no Q8.

N4 (does not block; m5). "row 13: the forge-side pack reading of L-422PKP" lets phase 4 close without row 13. Q5 (a) covers rows 09-12 only. This is the designer's widening of a ruling, and it goes the permissive way. Proposal: the Lead rules on it (as part of Q5 or as a new fork), or the clause is dropped.

N5 (does not block; class; C4-7 keys). c3 adds C2-8 K7, but C4-7's repeat of the autonomy pair keeps "as C2-8 K5 and K6". So the audit's question for D, "what each added stage caught or saved", is asked only of the walk by hand and never of the real chain. New pair: OLD ``K5 the autonomy pair as C2-8 K5 and K6 with the same key bytes`` (greps once) NEW ``K5 the autonomy pair as C2-8 K5, K6 and K7 (its `caught or saved:` lines in `measure/runs/phase4/autonomy/result.md`) with the same key bytes``, with an E key.

N6 (does not block; stale base; section 4, cr-8, Q5). afb9a746 (after the base) points audit plan items 13-14 to forge/specs/20261212-light-security-plan.md and -spec.md (PR #90). Their acceptance file defines scenarios 9-12 with concrete setups and state checks. Its spec row "6 · C4-7" claims "Вариант C, сценарии 09-12" as a trial in addition to C4-7. That makes two forms of the same rows. Fix in r1: the rows 09-12 `observable` and `state_check` in `matrix.yaml` cite light-security-acceptance rows 9-12 as their source. In cr-8 and rows 09-12, OLD ``item 13's node (L-120)`` NEW ``item 13's node (L-120; light-security spec, PR #90)``. The Q5 premise "item 13 is the next session's idea" is rewritten to match.

N7 (does not block; m5, E). OLD ``-> `waits: second flow (W-528PKP)`, no moment.`` NEW ``-> `waits: second flow (W-528PKP)`, moment: after the story flow is run in (W-528PKP).``. A row with "no moment" goes against S4 and W-526PKP. The owner's word itself gives the moment.

## Seam and class notes

Seam S1: the build changes only part2b (C2-7, C2-8) and part3b (C4-7). The diff shows two files. N5 stays inside C4-7, which this spec owns. N6 is inside this spec's own matrix; the light-security docs are not edited (the plan's Actions row 13-14 says "здесь не трогаем").

## Spot-checks

- Every OLD at 885d4097 greps once (count and line count both 1), and every NEW greps 0 before and 1 after.
- Premises hold, each with its carrier: `context.py --free` (part3, part3b), `collect.py path` (part3b), `--follows story` (part3b), and C0-4's agent-led guard (part2 C0-4 edges).
- L-428PKP, L-426PKP, L-120, L-420PKP and L-422PKP are open in the worklist.
- The readers premise (section 6, third pattern) reproduces on `ctl`. The negative gives 1 file, forge/worklist.yaml, which is a RECORD and holds the L-428PKP text written after the draft. The positive control gives 9 files and 58 lines, against the spec's 57; the extra line is the same worklist growth.
- refs positive control: an unresolved id (`C4-99`, `L-999999PKP`) put into part3b of a copy turns refs red with 1 finding, exit 1.

## Trail

Read: the spec (whole), witness.py, rulings ("Audit wave 2 seams", "Comparison spec"), W-526..W-529PKP, audit section 8, plan success and Actions rows 13-15, part2b C2-6..C2-8, part3b C4-7 (all lines), part2 C0-4 (Delivers, fingerprint, Cell), FACTORY sections 14-15, refs.py scan_findings/check, the light-security acceptance and spec rows.

Ran (in scratchpad/t-10187PKP-1):
- `git archive 885d4097 | tar -x -C tree`
- `bin/apply.py tree <spec> dry` -> `pairs: 10`, each `OLD count 1 lines 1; NEW count before 0`
- `cp -r tree ctl`
- `witness.py ctl <spec>` -> 22 `missing`/`still there` lines, `exit 1`
- `bin/apply.py tree <spec>` -> c3, m3, m5, m6, m7: OLD 0 NEW 1; the other five keep their OLD as a prefix: OLD 1 NEW 1
- `witness.py tree <spec>` -> `PASS`, `exit 0`
- `diff -rq ctl tree` -> part2b and part3b only
- `refs.py check` in ctl and in tree -> `refs: green`, exit 0 each
- positive copy `pos` -> `refs: red, 1 findings`, exit 1
- pure-insert check (difflib) -> every edit `pure-insert`, CR False
- `git merge-base --is-ancestor 34de33b1 885d4097` -> NOT in; in HEAD
- spec bytes: 34590, non-ASCII 0, CR 0
