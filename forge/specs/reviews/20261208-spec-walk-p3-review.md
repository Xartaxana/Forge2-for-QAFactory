# Review t-9624: spec walk phase 3 drafts p3a, p3b, p3c (critic, 08.12.2026)

Object: `forge/specs/20261208-spec-walk-p3a-draft.md` (A24, A25), `-p3b-draft.md` (A26), `-p3c-draft.md` (A28-A30) at 0a0e410; Old base `/home/user/wt/merge-20261208` at cd2b6e0 (measured, clean). Rules: brief sections 1-4, plan rulings А-Л, seams S1-S12; siblings read at the seams only.

## Verdict lines

- phase 3 drafts: blocker -- 1 blocking finding (R1); failure_class: spec (brief T5 names A25 and A34 as citers, not A28 (d), and the L-114 08:33 note went to C4-4 alone). R2-R5 are fix before apply. R6-R9 are non-blocking.
- p3a: fit_with_fixes -- R3, R4 fix before apply; R9 non-blocking.
- p3b: fit_with_fixes -- R7 (the form of fork Q2) non-blocking; R8 is a residual at A36, not p3b's to write.
- p3c: blocker -- R1; R2, R5 fix before apply; R6 non-blocking.
- old quotes: fit -- p3a 37, p3b 36, p3c 50 quotes and the 4 two-end anchors of P33/P35: each exactly once, on one line, at cd2b6e0. Parts 3, 5, 6, 8 are sha256-equal at cd2b6e0 and HEAD.
- sizes: fit -- p3a 38024, p3b 32375, p3c 35752 bytes (`wc -c`).
- headings: fit -- no heading in the three drafts starts with a card id. Grep of `^#+ *[ABCDFGWX][0-9]` gives 0. Control: `^#` gives 17, 12, 13.
- line-number references: fit_with_fixes -- `refs.py check` flags none in these drafts. p3a's trail has "part 5 lines 1-166" (R9).
- light-factory questions: fit -- all six cards get `project differs:`, `free agent:` ("no", with why) and `third question:` per extended tool (p3a P10, P26; p3b P17; p3c P17, P28, P39). The parts hold none at the base (0 each).
- every form a default / practice adopted / minimum code: fit_with_fixes -- replay size/encoding refusals gone (Л), `other` cause, flaky policy, `parallel_max` and `reset_timeout_s` defaults; R2.
- seams T1-T7: T1 agrees. T2, T6: n/a. T3: partly (R4, R5). T4 agrees. T5: two ways (R1). T7: agrees with the forks below, R2 aside.
- one road: fit_with_fixes -- a person's word past a loop threshold has a road in p3a (`--word <answer id>`, a tool-written `ask.py` answer row) and in frame 2a. p3c's `follow_up_max` door has none (R6).
- VARIETY: fit_with_fixes -- R2 (a sharing value of 100 or more falls to the most restrictive `one`) and R3 (an unscanned tail of an undecodable script).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R1 (a second T5 text), R7 (new `amended by` forms beside the map's). Grepped: `executed by agent|run_tests.py record|obtained_by` (p2b); `factory_cause_passed|unprotected` (p2c); `PL24` (p2a); `flaky_reruns|reruns? before .?flaky` over p2*/p3a/p3c/p4 (0; control p3b 14); `not an amendment` (map).
- CODE QUALITY: none found: spec text only.
- tests: fit -- the test rows follow the behaviour (P13, P32, P33; p3b P18, P19; p3c P26, P37). Each expected value has its source in the card text (262144/262145, 7200/7201, 0/-1/x -> 600).
- gate rows: fit -- frame X 7, G 29, D 3, W 1 = 40 (base and HEAD), part 4-3's five, `gate_rules` ceiling 45; no draft adds a row.
- class completeness: every "report prints/lists/line" and pinned count in A24-A30 and sections 1, 4-6 of parts 5, 6, 8 (R4, R5); every loop-threshold door (frame 2a, p2a, p3a, p3c); S11 wording in p3a, p3b; the map's `amended by`.
- probe: none -- a spec-draft gate; no code, no runner with `--root`.

## Findings

R1. BLOCKING (seam T5; L-114 note 08:33; p3c P11, A28 (d)). P11 adds to no-test-bug tool evidence "a run by the project's own tool included, recorded with `obtained_by` ... T5, C4-4". T5's one text (p2b) says such a run "rests on the agent's word", is re-run by the critic only at G4, and "no counted re-run after the critic's last G4 round -> ... 'not proven: recorded, not re-run by the critic'". A28 (d) confirms breaches at `reds`, after G4. Input: at `reds` the performer runs `run_tests.py record --output out.txt --command "npm test" --obtained-by "own runner"` and cites that `runs` row for a `no_test` bug: C4-4 calls it not proven, A28 (d) calls it tool evidence, and the bug reaches G5.P on the agent's word alone -- the case L-114 08:33 sends to the owner as a fork. Smallest fix (P11 New): "evidence obtained by a tool (an `evidence` row `obtained_by: evidence.py`, or a `runs` row `obtained_by: run_tests.py`); a `record` run counts only as C4-4 gives it (T5): matched by the critic's re-run, else shown in the draft as `recorded, not re-run by the critic`". If the Lead wants such runs to confirm a bug unchecked, that is the owner's fork (L-114 08:33), not this draft's.

R2. Fix before apply (p3c P40 and ruling row "A29 n 1..99"; К, T7). Both say 100 or more walks "is `free` in effect". A29 edges say: "`walks:100` ... -> read as `one` ... (n legal 1..99; AT 99 read, 100 unreadable)". Input: `sharing: walks:150` -> every walk serialised (`one`), the reverse of the draft's claim. Smallest fix: a passage on A29 edges, "`walks:<n>`, n any positive integer, read as n", with P40 "walks: any positive integer (the project's sharing policy, ruling К)" and the ruling row changed to match. Option (b): keep the bound and write the true effect, "100 and over read as `one`, printed", with the why. Rec the first: how many walks share the project's stand is the project's policy.

R3. Fix before apply (p3a P19, P30, section 6; AR-15). "The secret scan reads what decodes", beside `undecoded_at` = "offset of the first byte that is not UTF-8", reads as the prefix: a Latin-1 script `# café` then a secret-table token is stored unscanned past the `é`, and section 6's "no secret value in a stored replay" claims more than is checked. Smallest fix in P19 and P30: "the secret scan reads the script decoded as S11 decodes (`surrogateescape`): every byte but the escaped ones".

R4. Fix before apply (T3 class, p3a). Three pins of part 5 stay. (a) The A24 goal-row bullet says "and the report prints the row as the goal". (b) A25 K7 says "test_report lists each live replay under 'Replays to keep as regression' with command and env names". P11 and P27/P28 rewrote K7 of A24 and K5/K8 of A25, but not these. (c) The section 5 entry "C4-4 (`evidence.py replay`, `run_tests.py --replay`)" lacks P16's `record --replay`. Smallest fix: (a) "the facts list the row as the goal"; (b) "the `test_report` facts list each live replay under 'Replays to keep as regression' with command and env names; the default form holds the item"; (c) "`run_tests.py run|record --replay`".

R5. Fix before apply (T3 class and A30 leftovers, p3c; F1 scope). Two lines of part 8 that restate A30 stay. Section 5's A1 entry reads "the test-time line -> `Cost`". Section 6's Lead command reads `--names follow_up_max,claim,stand_wait_s,tail_by,...`, and `tail_by` leaves by P29/P42. Smallest fix: "the test-time line -> facts item `cost` (A30)", and drop `tail_by` from `--names`.

R6. Non-blocking (one road; p3c P8). The door says "her words reopen it" but names no road. Frame 2a says "a person's word relaunches past the threshold". p3a names `--word <answer id>`, a tool-written `ask.py` answer row. Smallest fix: "her answer to the stopped target's question (`ask.py answer`, checked as frame 2a checks a person's word) reopens it through C4-1's answer move".

R7. Non-blocking (forks p3a Q1, p3b Q2: the form). Outcomes right (C4-8 drops A25, C3-6 drops A26), but p3a Q1 (a) puts prose in the id list and a new map note; the map already has "not an amendment: <id> -- <entry>", and its rule skips entries naming a card unchanged (P6) or in a parenthesis (P18). p2b already says "the phase-5 map update strikes it". Counter-proposal for both: in the phase-5 amended-by pass, strike the id from the card's `amended by:` line with no prose, and add the map's existing "not an amendment:" line.

R8. Non-blocking residual (p3b C4; X7; A36 r1). The explore launch gets axis entries (K7), its exit set is "X1, X3, X5, X4", and `reds` owes X7 only for its own `docs_given`: an unanswered entry at explore is checked by nobody. p3b rightly does not write A36. Proposed node (owner: the Lead; writer of A36: p2f): either the explore exit owes X7 for its own `docs_given`, or frame X7 names the explore launch as advisory with the why.

R9. Non-blocking (p3a trail). "part 5 lines 1-166 at the worktree" is a line-number reference. Smallest fix: "part 5 whole, to the Fix round".

## Forks

- p3a Q1: agree on the outcome (C4-8 no longer lists A25); the form is per R7.
- p3b Q1: agree with the Lead, (a) an entry: decision 9 keeps a key only where code reads it; frame section 1 and part 3 C3-3 already say "a default"; no other draft cites a rerun key (grep above). Brief T7's "default key" for reruns then needs the Lead's one-line note.
- p3b Q2: agree on the outcome (a); the form is per R7.
- p3c F1: agree (a). p3a (section 9) and p3b (C1) took the same choice without a fork, so one Lead line closes it for all three.
- p3c F2: agree (a). Its three anchors in part 3 C3-5 each occur once at the base. It should be applied with A30, so that the facts list and its source are one text.
- Owner forks: none opened by these drafts. F108 (c) "the owner's word raising the ceiling" (p3a P3) is untouched.

## Seam and class notes

- T1: p3c P10 and P20 name `factory_cause_passed` (writer `ask.py`) and `unprotected` (writer `run_stage.py`) exactly as p2c's C3-1 kinds list does. PL24 and PL14 are verbatim against `20261130-factory-problems-apart-draft.md`. p2a C4-3 cites PL24 "written there".
- p3c P20 (PL14 over p1a's "facts item") and p4 Q3 both hang on C3-5's "Factory defects" facts item leaving. That item is still present in applied C3-5, in p2c's zone. Route them together.
- T5 for p3a holds: P21, P22 cite C4-4 and restate nothing; the G4 re-run covers a `record --replay` at `tests`.
- Analog outside these drafts: part 10 carry row L11 still says "three isolated runs (A26 OLD LIMITS)" (`forge/specs/20261126-forge2-light-factory-spec-part10.md`, p4's file). It stays true as a pointer to the default. Named only.
- DoD red is a sibling's: all 6 `refs.py` findings are line references in `forge/specs/20261208-spec-walk-p2e-draft.md` (`SKILL.md:11-12`, `part3:34`, ...).

## Spot-checks

- Base `rev-parse` -> cd2b6e0, tree clean. Present as the drafts use them: `evidence_place` (C3-6, S2); `knowledge.py add --text --source --by --applies --scope [--link]` (C3-6); `stand` "A29 fields: any"; `dashboard.py --story <id> --out` (part 7, B16); the S11 `.bin` wording (C3-6). Frame section 8 holds only `marathon_minutes` and `refusal_relaunch_max`.

## Trail

- Read: brief; the three drafts; seams S2, S10-S12; plan К, decision 9; RULES Universality; frame 8, thresholds, `refused` row, X7, `.bin` lines; parts 5, 6, 8 at the pins; part 3 C3-5, C3-6; p2b T5 and handed-off items; p2c kinds; p2a PL24; p4 Q3; the map; t-9214 A28 (b), A29.
- Commands: `scratchpad/t-9624-1/olds.py` (`python3 -I`): every Old counted in its part at the base -> 123 quotes, each 1. The four two-end anchors via `grep -F -c` -> 1 each, no newline inside the spans. sha256 of parts 3, 5, 6, 8: base = HEAD. `grep -c -E '^\| (X|G|D|W)[0-9]'` on the frame -> 40 at the base and at HEAD. `wc -c` as above. `python -B forge/tools/refs.py check` -> "refs: red, 6 findings", all in p2e, exit 1.
