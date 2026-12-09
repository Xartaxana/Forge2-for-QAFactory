# Re-review t-9642: spec walk phase 3, fix round of p3a, p3b, p3c (critic, 08.12.2026)

Object: `git diff 0a0e410 d727e90` over `forge/specs/20261208-spec-walk-p3{a,b,c}-draft.md`, against verdict t-9624 (`forge/specs/reviews/20261208-spec-walk-p3-review.md`, R1-R9) and seams U1-U19 (`forge/specs/20261208-spec-walk-p2-4-seams.md`; U1 as W-383 corrects it). Old base `/home/user/wt/merge-20261208` at cd2b6e0 (measured, clean). C4-4 text read from p2b at d727e90.

## Verdict lines

- phase 3 fix round: blocker -- 1 blocking finding (F1); failure_class: capability (U14 was explicit; half of it was applied). F2 is fix before apply. F3-F6 are non-blocking.
- p3a: blocker -- F1 (U14 not applied as written: a replay through the project's own tool is still routed to `record` in P21 and two siblings).
- p3b: fit_with_fixes -- F4 (P26 rewrites part 6's 26.11 Trail), non-blocking, the Lead's call.
- p3c: fit_with_fixes -- F2 (the no-proof mark has no named carrier; one edge left open) fix before apply; F3 (stale R8 note), F5 (P20 cites C4-9 after U2), F6 (R6 residual) non-blocking.
- old quotes: fit -- the 25 Olds on the `+` side of the diff each occur once, on one line, at cd2b6e0 in the draft's target part (p3a 3, p3b 3, p3c 19). The 4 Olds p3b Q2 gives for the phase-5 pass occur once each, in part 3 and the map (`grep -c -F` -> 1).
- sizes: fit -- p3a 39514, p3b 35965, p3c 39777 bytes. Headroom is 486 and 223 bytes, so the F1 and F2 fixes must make room (the fix logs are the obvious place).
- line-number references: fit -- `refs.py check` is green; a `<file>:<n>` / `lines <n>` regex finds 0 in each draft (control: CLAUDE.md 3).
- one road: blocker -- F1 (two roads in the text for one replay run). F6 (non-blocking): a person's word past `follow_up_max` is not told apart from the conductor's.
- VARIETY: fit_with_fixes -- R2 (any positive n read as n) and R3 (whole-script scan) close their unknowns. F2(b): `record` with no evidence plus `repro: not repeatable` is a silent value.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F2(a) (a second carrier for C4-4's `proof: agent_word`), F1 (p3a's text against C4-4's scope of `record`). Grepped `project's own tool|record --replay|own test tool|re-run or probe|counts only with` over the three drafts.
- CODE QUALITY: none found: spec text only.
- tests: fit -- the new rows follow the behaviour (p3a P28/P32 "secret past a foreign byte refused"; p3c P26 `walks:150` read as 150; P11's G5.3 row) and every expected value has its source. F2 names the one row that cannot be reached.
- factory node (`project differs:` / `free agent:`): fit -- the only change is p3c P17's "as C4-4 counts it (U1)", which is right.
- class completeness: R2 (every `1..99`/`100` in part 8: edges, test battery, section 4, all covered). R3 (section 1, P6, P15, P19, P28, P30, P32, section 6). R4 (the report pins in part 5). U1/U14 across the three drafts (F1 found 3 sites in p3a). U13 across p3b and p3c (F3).
- probe: none -- a plan re-review; no code, no runner with `--root`.

## Per finding of t-9624

| R | status | where |
|---|---|---|
| R1 | fixed (residual F2) | p3c P11 (three pairs), section 1 checks and direction, section 3 A28 (d) row, section 6, P17; written per U1 + W-383 |
| R2 | fixed, option (a) | p3c P43 (edges, both Olds), P26 battery, P40, sections 3, 6, 8 |
| R3 | fixed | p3a P19, P30; the class in section 1, P6, P15, P28, P32, section 6. The mapping is S11's verbatim (U+DC80..U+DCFF -> U+F780..U+F7FF) |
| R4 | fixed | p3a P38 (a), P39 (b), P40 (c); section 3 rows 9, 19 |
| R5 | fixed | p3c P41 (`cost`), P42 (`--names` without `tail_by`); the class also in P40 (section 4's "A30 D1") |
| R6 | fixed in part | p3c P8 names `run_stage.py resume`, as at the base (A28 (a): "`resume` with her words reopens (plan V3)"; C4-1 `resume --story`). The check of her word is still missing (F6) |
| R7 | fixed | p3a Forks Q1, P36; p3b Q2 with the four pass texts, P6 head, section 6 |
| R8 | settled by U13 | p3b C4, P16 e8+e9, section 5 (agrees with p2f choice 7 / K8). p3c's leftover note contradicts it (F3) |
| R9 | fixed | p3a trail "part 5 whole" |

## U rulings that name these drafts

- U1 (A28/P11: p3c): applied (F2 aside).
- U6 (p3b; R7 form): applied in p3b. p3a takes the same form.
- U7 (part 6: p3b): applied literally, but to a Trail line (F4).
- U9: applied in all three.
- U12 (p3a Q1; p3c F1, F2): applied; the Lead applies F2's text.
- U13 (p3b): applied in p3b, contradicted in p3c (F3).
- U14 (p3a P21): **not applied as written** (F1).
- U15 names A26 and A28 but leaves the edit to the Lead: n/a. U2-U5, U8, U10, U11, U16-U19 name none of these drafts. U2 has an analog, F5.

## Findings

F1. BLOCKING (p3a P21, and siblings P26, P34; U14, U1, C4-4).
- **The defect.** P21 New keeps "A replay run by the project's own tool is a `run_tests.py record --replay` run". It then adds that "a `record` run counts only with evidence the critic opens".
- **Against C4-4.** C4-4 (p2b, d727e90) scopes `record` to "a run of tests code cannot reach (the project's CI, a remote stand, a device farm)". A run the factory can launch goes through `run --command` with `command_from: agent`, and that run gets the critic's one re-run.
- **Against A34.** U14 asks for "the same change as A34". p4's A34 says "a `record` run is proven only by evidence the critic opens, else kept and shown 'by the agent's word, no proof', ... a suspected bug at G5.P with its steps (W-383)". P21 drops the "else kept" clause, so it reads as "no evidence -> does not count".
- **Concrete input.** The performer replays `replay.py` with the project's local `pytest`. P21 routes this to `record --replay` with a screenshot, so it is proven by evidence and no re-run is owed. C4-4 routes it to `run --replay --command "pytest {file}"`, re-run once by the critic at G4. The critic's re-run is lost.
- **Siblings, the same sentence.** P26 `project differs:` ("a replay run by the project's own tool -> `run_tests.py record --replay` (C4-4)") and P34 section 4 ("`record --replay` for the project's own tool").
- **Smallest fix (P21).** "A replay through the project's own tool is a `run_tests.py run --replay` run with the agent's command (`command_from: agent`: the critic's one re-run), or a `record --replay` run where code cannot reach the tool (proven only by evidence the critic opens, else kept and shown 'by the agent's word, no proof', W-383); a probe replaces neither; the rest is C4-4's one text (U1), cited, never restated."
- **P26 and P34.** "-> `run_tests.py run|record --replay` as C4-4's two roads say".
- **Bytes.** This needs about 250 bytes. Trim p3a's fix log to stay under 40000.

F2. Fix before apply (p3c P11 pairs 2-3, section 1 G5.3 check, section 6; DUPLICATION, VARIETY).
- **(a) The mark has no carrier.** p3c says a no-evidence `record` run counts "marked `by the agent's word, no proof`" and adds the test row "the mark missing -> debt". It names no carrier for the mark. In C4-4, `run_tests.py record` itself writes `proof: agent_word` on the `runs` row whenever no evidence lands. If G5.3 reads that row, "the mark missing" cannot happen and the test row is dead. If it means a mark the performer writes on the `bugs` row, that is a second writer of one fact.
- **(b) A silent edge.** A28 (d) confirms with "repro steps or `repro: not repeatable: <why>`". p3c's "steps held" leaves a no-evidence `record` run with `repro: not repeatable` undecided: met or debt.
- **Smallest fix (a).** "a cited `record` run whose row holds `proof: agent_word` (C4-4) -> met with repro steps, shown with the mark". The row becomes "... with steps -> met; with neither steps nor evidence -> debt".
- **(b).** State the not-repeatable case. I recommend debt, with the suspicion kept as its `findings` row (`outcome: open`), so it is never lost (W-383). The choice is the Lead's.

F3. Non-blocking (p3c section 10 "Note for the Lead (R8, no node)"; U13).
- **Why it is stale.** The note says the explore exit owes no X7 and asks for X7 or an advisory note. U13 settled R8: the explore exit owes X7. p2f wrote it (choice 7; K8 "explore's X7 debt"), and p3b cites it. R8 was never addressed to p3c.
- **The role rule.** A line for the coordinator to pass on is itself a finding.
- **Fix.** Drop the note and the "R8 -> a note" lines in the r1 header and fix log, or replace them with "R8: settled by U13 (p2f A36), nothing here". Dropping them also frees about 300 bytes for F2.

F4. Non-blocking, the Lead's call (p3b P26; U7).
- **What P26 edits.** P26's Old sits in part 6's `## 7. Trail`, the 26.11 author's "Read in part: ... the frame's gate rows X1-X6". X7 landed on 08.12. The New makes that record claim a read of X7, so it rewrites history (p3b r0 itself listed section 7 as untouched).
- **Why U7 does not reach it.** U7's text is about a statement of the rows due at an exit (C3-2's "implied"), and part 6 holds no such line.
- **Smallest fix.** Drop P26 and write in the fix log "U7: part 6's one `X1-X6` is the 26.11 Trail, history, left". If the Lead wants A26's reliance on X7 written down, the place is A26's deps line, not the Trail.

F5. Non-blocking (p3c P20; U2 analog that p3c's own fix log names and leaves).
- **The stale cite.** P20 says the `unprotected` row is written "(C4-9; kinds by p2c's list, T1)". After U2, C4-9 keeps only the `floor_unproven` row, and the kinds file is C3-1's.
- **Fix.** "(the kinds file of C3-1, U2; T1)". This costs no bytes. The Lead can also take it at apply, but it needs an executor and should not stay a tail.

F6. Non-blocking (p3c P8; R6 residual, one road).
- **The gap.** `resume` with "her words" names a road, but nothing tells her word apart from the conductor's. C4-1 `resume --story` carries no answer check. p3a closes the same gate with `--word <answer id>`, which requires a tool-written `ask.py` answer row.
- **Concrete input.** The target stops after 2 follow-ups. The conductor runs `run_stage.py resume --story s` with no answer, and the loop threshold is passed.
- **Fix.** "her answer (a tool-written `ask.py answer` row) reopens it by `run_stage.py resume`". If C4-1's `resume` should check this for every stop, that is a node for C4-1's writer (p2a1). The owner of that node is the Lead.

## Seam and class notes

- **U1 across topics.** p2b C4-4 (b) and p4 A34 L8 carry the W-383 clause; p3c P11 carries it, and p3a P21 lacks it (F1).
- **p3b Q2.** It gives the phase-5 pass its texts. p3a Q1 gives none for C4-8 and leaves it to the pass. Both are within U6.
- **Fix-log wording.** p3a's "U1-U8, U10, U11, U13 -> other drafts'" sits beside its own use of U6's form. This is wording only, not a finding.

## Spot-checks

- **Base.** `rev-parse --short HEAD` -> cd2b6e0; `status --porcelain` empty.
- **S11 mapping.** In p1-seams S11 and part 3 C3-1, the text is equal to p3a P19's mapping.
- **`resume`.** Part 8 A28 (a) has "`resume` with her words reopens (plan V3)"; part 3b C4-1 has `resume --story` (after `stopped`). It is present as P8 says.
- **R2 class.** Part 8's `walks`/`99` hits are the edges, the test battery and section 4, all three handled. F144 (Forks, history) is untouched.
- **A28 (d).** "repro steps or `repro: not repeatable: <why>`" confirms F2(b).
- **p2f choice 7 and K8 ("explore's X7 debt").** This is the U13 premise of F3.

## Trail

- Read: verdict t-9624; seams U1-U19; W-383 (kind `word`, scope factory, the `open` field); the three diffs whole; p2b C4-4 Delivers and "Two roads" at d727e90; p4 A34 L8 and its two other "two roads" hits (Grep); p2f X7/explore hits; part 8 at cd2b6e0 (A28 (a), (d), test row G5.3, the A29 edges and battery, section 4); part 6 headings and its Trail line; part 3b C4-1 `resume`; frame 2a `refusal_relaunch_max` row; p1-seams S11; the map's "not an amendment" lines.
- `wc -c ... && python -B forge/tools/refs.py check` -> 39514 / 35965 / 39777; "refs: green" (3 COORDINATOR "not judged" lines, legacy).
- `python3 -I scratchpad/t-9642-1/olds.py` (every `Old` on the diff's `+` side, counted in its part at cd2b6e0 with `str.count` and per line) -> 25 rows, each `count=1 lines=1`.
- `git show cd2b6e0:<part3|map> | grep -c -F` on p3b Q2's 4 Olds -> 1, 1, 1, 1.
- Line-reference regex over the drafts -> 0, 0, 0 (control: CLAUDE.md 3).
