# Re-review 3 t-9602: spec walk phase 1 drafts after fix round 5 (critic, 08.12.2026)

Object: fix diff `7f91769..e781d7f`, read against re-review t-9601 (R1-R11). Beyond the diff: frame 2e, X5, G6.P, part 3 C3-2/C3-3, part 3b C4-3/C4-5, part 4-2 A12.

## Verdict lines

- phase 1 drafts: blocker -- 2 blocking findings (N1, N2); failure_class: spec (the new S1 depends on a hook behaviour that C4-5 rules out). N3 and N4 are fix before apply; N5 is non-blocking.
- R1-R11: 10 fixed, 1 replaced by a rule that blocks (R1 -> N1, N2).
- S1 traced through frame 2e, X5 and the `outward_write` row: blocker -- MR, push and tracker each have a common form the hook does not see (N1). Even where it sees the write, no card makes it show the report (N2). The md-preview case is right.
- seams: S1 is written two ways (N3, N4). S2, S3 and S4 now agree (R4-R7, R3).
- new refusal with no door / fixed template / size limit / right from found text: fit. K11's refusal has the door "ask the person (`ask.py ask --about knowledge:docs_place`)". 65536 is S11's limit. No right is taken from found text.
- one road: blocker -- after the fix, "outward" is judged by two different tests (N4).
- VARIETY: blocker -- an unknown publication command or tool used to be read as outward and asked. Now the hook lets it through: C4-5 "errs GREEN on indirect writes" (N1).
- factory node: not in the fix diff.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N3, N4, N5. Grepped: `no C3-7 row|outward: true|outward write|outward .delivery`, `fork Q|Q2)`, `person_outside_roots`, `C4-5`, `errs green|unproven|indirect`, `door always also`.
- CODE QUALITY: none found: spec text only.
- tests: blocker -- p1c K6 asserts hook behaviour in C3-2's keys (N2).
- old quotes added by the fix: fit -- in part 3, "door always also a `passes` row, frame 2c" occurs 1 time and "| door (besides `passes`) |" 1 time (control: "passes" 14).
- sizes: fit -- p1a 39903, p1b 39765, p1c 39905 bytes (`wc -c`). Only 95-235 bytes are left; any fix that adds text must cut text of the same size.
- class completeness: S1 -- I checked every text of the waiver rule: seams; p1a 1.3, 3.3, 3.4; p1b section 1 P13, the 2.3 note, error direction, C4-1; p1c section 1 axis 9, F3, F7 (frame axis 9), F15, C9, K6. I checked each against decision 1, frame 2e, X5, G6.P, C4-5 and A12.
- probe: none -- a spec-draft gate; there is no code and no runner with `--root`.

## Re-review findings R1-R11

- R1: not fixed -- replaced. S1 now skips a waived G6.P at the report and relies on hook `outward_write` instead (seams S1; p1a 3.3, 3.4; p1b 2.3 note, error direction, C4-1; p1c F15, C9, K6). The new rule blocks: N1, N2.
- R2: fixed in p1a 3.4 Readers (the new S1 text). Residue: N4.
- R3: fixed -- p1c section "C3-3 door text" writes both part 3 lines with "except D1" / "D1 none". The old quotes occur once each.
- R4: fixed -- p1c C33 carries `receipt` with no `sha256`, word for word as in S3.
- R5: fixed -- p1c C7 adds `critic_findings` round rows "only from a `critic.py` launch", as in S3.
- R6: fixed -- p1b section 9 reads "D1 reads the `delivery` row's `path`".
- R7: fixed -- the column gains `person_outside_roots` ("A10 reads all three"), the place rows use it, K11 and the place edge are in 2.3, and A27 reads K1-K12.
- R8: fixed -- the edges line covers "any scalar", and the test row reads "kept as `.bin`; empty refused" with `--link`. Residue: N5.
- R9: fixed -- p1c C4: "each scalar of its rows holding `bytes: <path> sha256:<h>` of that `.bin`, none restored".
- R10: fixed -- p1a 1.3 cites S3, the section 9 item is gone, and p1b Forks reads "none open". `fork Q` in p1a: 3 hits, all outside the body (the DoD grep pattern, the round-2 and round-5 logs); 0 in p1b and p1c.
- R11: fixed -- p1c F3: "a person's word, never the launching model's, passes any gate (`passes`) except D1".

## New findings

N1. BLOCKING (S1; decision 1; frame 2e; C4-5). Every new S1 text says hook `outward_write` "sees every outward write -- tracker, case manager, MR, push, publication (frame 2e)". C4-5 says otherwise: events "before-tool on write/edit/exec tools"; "paths only literal in commands -> errs GREEN on indirect writes, X5 floor at exit is the second net"; K4 "unproven point -> its floor named once in the report"; no profile -> C4-1's agent-led path, no hook. A12 names the residual. X5 runs at exit, after the write has left. Trace, with G6.P waived by `answer:Q-3`:
- MR: a found practice opens it with a project script (`make mr`): an indirect exec, allowed; the MR exists before the person sees the report.
- push: a push from a script or a git alias is not seen either. A literal `git push` is seen only if a C4-5 publication command row lists it.
- tracker: a found tracker reached by the project's CLI is not in the publication rows, so allowed; one reached by a web or MCP tool raises no event. Round-4 S1 asked this case at the report (`accept_target` naming an `outward: true` target); round 5 loses it.
- md preview only: under `work_root`, allowed, not outward, no stop: right (decision 1).
On an UNPROVEN point or a second harness all three go out unseen. p1b's error direction admits it ("any outward write the hook sees"): green, not "toward asking". Smallest fix (option A, the Lead's call): restore the round-4 S1 (a) test at the report, with R1's clause: "G6.P is asked at the report when `accept_target` or a `delivery` row names an `outward: true` target or one with no C3-7 row, or the story plans any write frame 2e counts outward (MR, push, publication: the test plan's 'Where tests go', a found practice or the person's word); unknown -> asked". The hook stays the second net. K6 gets the row "a found MR practice with a waived G6.P -> asked at the report". The same edit fixes N3 and N4. Option B (larger): a C4-5 amend that, while G6.P is skipped, refuses every exec or web call not proven inward, with the waiver void on an UNPROVEN point or the agent-led path.

N2. BLOCKING (S1 carrier; C4-5; tests). The new text gives the hook a new duty: it "stops there and shows the person the critic-seen report with the permission question, a stop never waived". C4-5's verdict is only `{decision: allow|refuse|note, reason, door}`, with the door "permission row from the person" (K2). The S1 writes column names C4-1/C4-3 (p1b) and frame/C3-2 (p1c), but no C4-5 amend. `C4-5` gets 0 hits in the seams, p1a and p1b (control: p1c 4 hits, at C8, C36 and the line on unread hook content). Failure: a permission row for the test repository given earlier in the story applies (C4-3: "An existing clear decision applies within its scope"), so the hook allows the push unseen; without one, the refusal asks for a row and shows no report. p1c K6 ("the MR write is stopped by hook `outward_write` with the report and the permission question") is a key of C3-2. C3-2 owns stages and context, not the hook (C4-5, `test_hooks.py`), so the row has no source at its own door. Smallest fix: option A of N1 (K6 then tests the stop at the report); under option B, a C4-5 amend (the hook raises G6.P via `at_stop`, ignores earlier permission rows) and K6 moved to C4-5.

N3. Fix before apply (S1 written two ways). These texts still hold the old rule, which the new S1 contradicts:
- p1b section 1 P13 lists "G6.P skipped in a story that writes outward" as a breach. p1b's 2.3 note says "a waived G6.P is skipped at the report".
- p1c section 1 axis 9 and F7 (frame axis 9) say "never G6.P in a story with an outward write". F3 says the same and lists "a waived outward stop" as a breach.
- p1a 1.3 says "a `delivery` target with no C3-7 row (counted outward: X5, a waived G6.P still asked)".
- p1c C9's error direction keeps "still stop: ... an outward `delivery` row added after the waiver".
Smallest fix: under option A these stand; else rewrite each.

N4. Fix before apply (one road: two outward tests). p1a 3.4 says target `outward` "is the one outward test", and that a row naming an unknown target "counts as outward". The new S1 judges outward by the hook instead, which uses roots plus publication command rows (C4-5) and does not read `delivery-targets.yaml`. A target `tracker` with `outward: true`, written by an exec the hook does not match, is outward by one test and not by the other. 3.4 Readers also still lists `run_stage.py`, which reads nothing from this table under the new S1. Smallest fix: option A; else drop the sentence and the reader.

N5. Non-blocking (p1b 2.3 edges). The S11 scalar edge is written twice in one line: once in place ("... -> kept as `.bin` (S11)") and once at the end ("..., the row links it (S11)"). `str.count` gives 2. Smallest fix: delete the first copy. That also frees about 120 bytes.

## Seam and class notes

- S2-S5, S7-S12: the R3-R9 texts match the seams word for word.
- Decision 1 is not reopened; its words "остановка перед этим стоит всегда" are N1's measure.

## Spot-checks

- Frame 2e: OUTWARD includes "any publication (tracker, case manager, MR, push)"; `outward_write` is "(closed, floor X5)"; X5's `when` is exit; G6.P is a stop "before MR and any outward write".
- C4-5 quotes, `str.count` on part 3b: "paths only literal in commands -> errs GREEN on indirect writes" 1; "before-tool on write/edit/exec tools" 1; "K4 unproven point -> its floor named once in the report" 1; the agent-led portability sentence 1.
- Negative: `errs green|unproven|indirect` -> 0 hits in the four phase-1 files (control: the same `grep -c -i` on part 3b -> hits at the C4-5 rows).
- Negative: no C4-5 amend in the drafts (control above: p1c 4 hits).
- p1c K6 sits in C3-2: `K5 over-window exit 3` occurs only in part 3, under "### C3-2".

## Trail

- Read: re-review t-9601; the fix diff whole; seams S1-S5; the p1a, p1b, p1c passages named above; frame 2e, X5, G6.P; part 3 C3-2/C3-3; part 3b C4-3, C4-5; part 4-2 A12 edges.
- Commands: `git rev-parse --short HEAD` -> e781d7f; `wc -c` -> 8088 / 39903 / 39765 / 39905; the `grep -c -i` counts above; `python3 -I` `str.count` checks on part 3, part 3b, the frame and p1b.
