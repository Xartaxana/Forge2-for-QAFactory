# History taken out of 20261126-forge2-light-factory-spec-part7.md (pass 3, R2 (a), D-57HOU, 09.12.2026)

Moved verbatim; never edited again; answers only "why".

## Revision r1

Fix round t-1969 on verdict t-1965 (findings F1-F16 under A27) with the Architect's decisions of the plan records `26.11 ≈ 01:23` (p.1, p.7), `≈ 01:38` (p.3), `≈ 01:45` (p.1), `≈ 01:58` (sections 1-3); one line per finding in `## Fix round 2026-11-26` at the end. Card A27 rewritten in place; §1 (45 -> 44 rows, checks table), §3 (fork F170), §4, §6, §7 touched; §5 unchanged.


## 7. Trail

- Read whole: spec part 3 (C3-1..C3-8, F41-F43), part 3b (C4-1..C4-8), part 5 (form), the audit digest (K1-K14). Read in part: the plan's «Идея и определение успеха», section 4 (4.1-4.7), «Фазы» with the v1.7 and v1.12 addenda, «Цена», records `26.11 00:54` and `01:00`; frame sections 1, 2a-2g, 3, 4, 5, 6 and forks F5, F6, F8, F9, F23, F30, F51 by Grep; part 2 r1, scope, C0-1..C0-5, C1-2; part 2b C2-6..C2-8; part 4 section 1, A1-A5; part 4-2 A21, A22; part 6 section 1 and headings. Not read: parts 4b-x bodies, part 4-3 bodies, part 6 card bodies, the MyBooks story and layout (`estimate` in F127), nothing under `experiments/**/runs/`.
- `facts:` used (the Lead's): last cards A26, B15, last fork F122; 14 verdict lines in the digest; plan rows 3 and 4; «Да, проход раньше» twice; 8 + 8 phase 3-4 cards; the four measuring cards; `protects` + `origin`; the gate-row count then given as 45 (corrected r1: 39 in the frame, 44 with part 4, budget 45; plan record 26.11 01:58 section 3); C2-8's "floor"; handoff absent.
- Measured by me (Grep, case-sensitive ids): `F12[3-9]|F13[0-9]|A27` over `forge/specs/*spec*.md` -> 6 hits, all recon statement ids (`fr:A27`, `fp:A27`, `slices:A27`), no card or fork; control `F12[0-2]|A26` same tool, path, glob -> 40 hits. Headings Grep `^#{2,3} ` over the same glob -> every card heading read from it.
- Estimates: this file's size -- `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" docs/tasks/specs/20261126-forge2-light-factory-spec-part7.md` (written to stay under 40000 bytes); the MyBooks free arm about 12 minutes (plan «Цена», not measured); the MyBooks test layout (F127).
- DoD: `grep -c -E '^### A27 ' docs/tasks/specs/20261126-forge2-light-factory-spec-part7.md` -> 1 expected.
- Noticed, not in scope: the frame's text counts "section 3: 40" gate rows while my own count of the frame table gave 39; recounted by the Lead and t-1965 (39 -> 44 with part 4, one under F9's 45; plan record 26.11 01:58 section 3); the frame's and part 4's numbers are the Lead's to correct.
- r1 trail (t-1969): read whole this file and verdict `docs/tasks/specs/reviews/t-1965-forge2-plan-a27-a30.md`; plan records from lines 3144, 3237, 3320, 3380 to 3455 only (Read with offset); frame section 3 rows X1, D3, W1 by Grep `^\| (W1|X1|D3) ` (3 hits, lines 166, 203, 204); part 3 C3-3 (lines 56-81: W1 `when: ci (rows.py walk)`, K1 "every frame-3 id has one row") and C3-2 W1 lines by Grep. Facts used (the Lead's): A27 once; 37 200 bytes; plan records at 3144 3237 3320 3380; two lines with "45 (gate )?rows"; 16 findings naming A27; 39 rows (X 6, G 29, D 3, W 1). Not read: part 8 (A28 (d), A30) -- its `no_test` draft and A30 lines are taken from the verdict's quotes (`estimate`); parts 2, 2b, 3b not reopened (nothing in their keys changed beyond the amends by pointer above). Size after the round: `estimate`, the Lead runs `python -B -c "import os,sys;print(os.path.getsize(sys.argv[1]))" docs/tasks/specs/20261126-forge2-light-factory-spec-part7.md` (over 40 000 is expected; the dispatch forbids a split).
- r1 DoD: `grep -c -E '^- t-1965 F[0-9a-z]+: ' docs/tasks/specs/20261126-forge2-light-factory-spec-part7.md` -> 16 expected.


## Fix round 2026-11-26

Verdict t-1965, every finding that names card A27 as its subject (F1-F16); decisions from the plan record 26.11 01:58 section 3 unless named.

- t-1965 F1: fixed at A27 (4) ONE PORTION, DELTAS -- against the last accepted run (thin pair for portion 1), thin spread the noise measure, the last accepted run named for a reverted, reworked or row-dropped portion (decision F1); key K7 rewritten.
- t-1965 F2: fixed at A27 (4) CLASSES -- `not comparable on thin` takes its class only from the portion run's labelled refusals; critic rows from the critic's findings, person rows and D3 from stop answers and `ask.py` refusals; a row with no source -> `no source: <why>` (decision F2); §1 checks table, K7.
- t-1965 F3: fixed at A27 (3) FACTORY SIDE and OUTCOME LINE -- each bar per run, the worse run decides; outcome line per run, pass outcome the worse; portiones only when both runs reach the report; edge "two runs disagree"; K6.
- t-1965 F4: fixed at A27 (4) THIN SPREAD -- `thin_spread_max_share` 0.25 (AT stands, BEYOND one third run, yardstick the two closest; still beyond -> named residual, no portion lands as `no measured change`); K10.
- t-1965 F5: fixed at A27 (2) Arms -- seeded control BEYOND C0-5's spread -> finding to the Lead, ratios against `free-seeded` only, the shift named in `result.md`.
- t-1965 F6: fixed at A27 (2), amends C0-2, K1, F123 status -- MyBooks is the owner's word, the story is hers, asked before the run with the tests root; `LOCAL-1` a fallback; both worlds; what the run waits for; different-story line in `result.md` and (5).
- t-1965 F7: fixed at A27 amends C0-4, (2) Arms, (4), K5, test line -- every run prepares its own clone with the same patch; `seed` and the pre-seed source commit compared; `seeded_head` recorded, never compared; reuse refused (edge).
- t-1965 F8: fixed at A27 (2) seed and §4 -- the patch touches only files HEAD already changes, else a named residual in `result.md` (and in a portion file whose rows read HEAD's hunks).
- t-1965 F9: fixed at A27 (2), (3) NOT REACHED, edges -- the Lead never opens `key.yaml` during A27; a key opened anyway voids the seed for every later page edit; the `unsure` road this needs is fork F170 (card written for its recommendation).
- t-1965 F10: fixed at A27 (3) bars table and LOSS TO THE FREE AGENT -- any bar beyond target -> `result.md` to the Architect before portion 1 (plan record 01:23 p.7); §6 reader; K6.
- t-1965 F11: fixed at A27 amends C4-4, table row C4-4, (4) portion list, amends C4-7 -- A25 leaves `portion:tests` and the C4-4 IN row; lands in the last phase as its own measured portion `portion:replay`; C4-7 never waits for it (decision F11; plan records 01:38 p.3, 01:45 p.1).
- t-1965 F12: fixed at A27 amends C3-3, table row C3-3, §1, K1, K2, edges, §6 -- W1's row (`when: ci`) enters the thin `gate-rules.yaml`; C3-3 K1 unchanged and holds at the last portion, so no C3-3 key changes and no fork.
- t-1965 F13: fixed at A27 (2) COUNTED `wall_minus_tests_s` -- the union of the test-run intervals; K11, test line; A30's twin line meets at part 8 (§6).
- t-1965 F14: fixed at A27 K8 and (2) run folder -- K8 withdrawn and "money keys stripped" removed: no money-in-files check in forge 2, spend is a metric (owner 26.11, plan record 01:58 section 3 last paragraph); A30's `Cost:` line no longer collides.
- t-1965 F15: fixed at A27 (4) CLASSES -- the kept thin records are both records of the yardstick pair; `caught` needs a refusal on both.
- t-1965 F16: fixed at A27 (2) walk and edges, §1 checks table -- a `no_test` draft naming the seed is `caught`, walk trace "red: absent"; a draft naming it in neither form is no catch.

Findings under other cards that mention A27 (not this card's findings; listed so none is silent): (t-1965 F27, A29) A29's WORLDS misdescribe A27's thin `next` -- the fix lands in part 8; here, A27's C4-1 thin node holds `start`, `next`, `resume` and takes a part 8 claim/lease/torn key only if it falls in its IN column (§6, unchanged). (t-1965 F29, A30) the best-run bar -- A27's truth-bug bar already reads ">= the BEST free run" (F129), as decided; no change here. (t-1965 F33, A30) `variant` birth rule -- A27's `seed` already reads absent -> `none`; no change here. (t-1965 F34, A30) one `wall_full_s` -- A27's definition (end at the test_report build; no stop waits in comparison) is the one the decision keeps; part 8 aligns (§6).

Gate-row lines corrected (dispatch): §1 Frame invariants (39 / 44 / budget 45), §6 `size_ratchet.py` line (2 of 44), §7 facts and noticed lines. Gate row X1 in the frame reads "each required leave"; the thin narrowing is a data value of `stages.yaml`, not a change of X1.

