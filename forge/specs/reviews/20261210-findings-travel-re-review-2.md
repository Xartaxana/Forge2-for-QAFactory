Re-review 2, t-10043XPQ, node L-400XPQ, tier re-review: the Lead's fix round. Verdict under fix: forge/specs/reviews/20261210-findings-travel-re-review.md (N1 blocking; N2, N3 before merge). Diff read: `git diff ddccf7e9..777601d7 -- forge/specs/`. Judged as decided: N1 option (a), N2 latest row per group, N3 cuts as prescribed; W-483XPQ (option (b)).

## Verdict lines

- fix round L-400XPQ at 777601d7: fit_with_fixes -- 0 blocking, 2 before merge (R1, R2)
- N1: fixed -- frame 2c TRAVEL APPROVED DOCUMENTS ("taking A3's own road: before `report` a shortfall to the exited `plan` for that row only, the critic on the late row and its fix rounds, `exited` with no stop, then a G4.2 shortfall to `tests`; at `report` no shortfall (A3 edges)"); TRAVEL Cost ("the travel adds no launch; a requirement written new for a fix before `report` costs the launches of A3's late-requirement road"); part3b C4-1 K22 key and its test row (same road, "G3.P not asked again", "at `report` none")
- N2: fixed -- frame 2c WHO CLOSES ("closed when the latest row of that gate written under each such group's critic launch is `fixed` (... the latest per group ...); a group whose latest is `to_report` keeps it travelling"); part3 C3-1 K18 key and its row gain the round-1 `to_report` / round-2 `fixed` case -> closed.
- N3: fixed -- C3-5 K14 row: the two-group item cut; C4-2 K12 row: the "in either order" pair cut; "G4 the last critic gate: a no-group finding never closed, listed" kept. The keys behind those rows were not cut (R2)
- A3's road restated: correct against part4 A3 Delivers (shortfall to exited `plan` for that row only -> critic on the late row -> fix rounds -> `exited` with NO stop, G3.P not asked again; then a G4.2 shortfall to `tests`) and A3 edges (written at `report` -> no shortfall reopens `plan` or `tests`). "Never reopens `plan`" stays true in A3's vocabulary ("`plan` reopens only by her answer"). Only A3's "exit rules" step and "the finding stage goes on" are left out; both are pointed to by "(A3 ...)". Not a defect
- new logic beyond the verdict: none -- every added clause quotes A3 Delivers or A3 edges; the Cost sentence is the one the verdict's option (a) proposed. The added W-483XPQ cite fits her word ("a requirement written new for a fix is asked of her at the fixing stage's exit")
- other passages still claiming "no launch" for a new requirement: none found -- details in Spot-checks; the remaining "no launch" hits are correct (to_report finding; REQ at `report`, K21)
- one road (Q12): fit -- no stage-name branch added; A3's one road is named, not copied into a second form
- factory node (`project differs:` / `free agent:`): fit -- unchanged by this round
- VARIETY: fit -- no project axis touched
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R1 (a stale label beside the new cite), R2 (keys still restate the order rule that now lives only in C3-1); otherwise none found: grepped `history included|chain holds a .fixed` and `no launch (is )?added|adds no launch|stays .exited.` over the tree
- CODE QUALITY: none found: spec only, no code in the diff
- tests (Q5): fit_with_fixes -- K22 row's expected value now follows A3; K18 row covers N2; R2 (a key with no row, at two reader doors)
- class completeness: walked -- the verb "no launch" / "stays exited" / "reopens" over the frame, part3, part3b, part4, factory and .claude; the TRAVEL constant (C3-2) for the requirement road; the reader keys (C4-2 K12, C3-5 K14) beside the rows N3 cut; the fork label beside the new W-483XPQ cite
- probe: none -- plan/spec gate, no code behaviour
- failure_class: n/a (not blocker)

## Findings

R1 (fix before merge, not blocking; frame 2c TRAVEL APPROVED DOCUMENTS heading). The passage still reads "(G1.P, G3.P; fork Q-a of L-400XPQ, the recommended reading until her word)". The same sentence now cites W-483XPQ, which is her word choosing that reading (owner-words.yaml W-483XPQ: "(b) ... (recommended)", words "По рекомендации"). Fix: "(G1.P, G3.P; fork Q-a of L-400XPQ, her word W-483XPQ option (b))". Critic's share: this neighbour came in with this round's cite, and no earlier verdict named it.

R2 (fix before merge, not blocking; tests Q5 and DUPLICATION; part3b C4-2 K12 key, part3 C3-5 K14 key). N3 cut the order-matrix rows at the two reader doors, but the keys they checked still carry the matrix. C4-2 K12: "A's `fixed` landing after B's `to_report` -> still travelling with B's mark, in the G6 context; both `fixed`, in either order -> closed". C3-5 K14: "CF-4 given to groups A and B at G4, A's critic `fixed` landing after B's critic `to_report` -> listed with B's mark". Both keys agree with N2's new rule (latest per group), so nothing is wrong in meaning; it is a second statement of a behaviour that has one home (C3-1 K18). Fix: in K12 keep only "CF-2 ... in both G4 contexts ... still travelling, in the G6 context" as the reader's print of `travelling`'s set, and cut "both `fixed`, in either order -> closed". In K14, either cut CF-4 or keep it as the one reader item ("a finding `travelling` returns with B's mark -> listed with that mark") and give it back its one row. Critic's share: N3 named rows only and did not walk the keys.

## Seam and class notes

- The part3 C3-2 TRAVEL constant ("a requirement you write new for it is asked at your exit") says nothing about launches. It is agent-facing, and the shortfall is `run_stage.py`'s move (A3), not the agent's. Unchanged, and that is right.
- "A travelling finding never opens a fix round or a shortfall by itself and reopens no stage" (frame 2c) stays true: the shortfall comes from the late requirement under A3, not from the finding.
- K22's "then a G4.2 shortfall to `tests`" when B is itself the `tests` group copies A3's wording. It holds when `tests` has exited with only the dependent rows held (frame 2a `shortfall` row: "consumer holds only dependent rows"). That is A3's text, unchanged and out of this node's scope; it is not a finding (estimate, not verified, how C4-1 orders the exit and the shortfall).

## Spot-checks

- N1 premise reread: part4 A3 Delivers and edges, quoted above; frame 2a states table `shortfall` row.
- Negative claim "no other no-launch passage for a new requirement": `git grep -i -E 'no launch (is )?added|adds no launch|stays .exited.' 777601d7 -- .`. The spec hits are only frame 2c ("the travel adds no launch") and part4-3 (explore, unrelated); the rest are archive, drafts and reviews. Positive control: `git grep -c 'the travel adds no launch'` returns 1 in the frame.
- N2: `git grep -i -E 'history included|chain holds a .fixed'` over forge/specs/20261125-* returns no hit. Positive control: the same grep at ddccf7e9 returns 1 hit in the frame (spec.md:1 by `git grep -c`); at 777601d7 none (exit 1).

## Trail

- Read: dispatch ftr3.txt; the verdict under fix; `git diff --word-diff` of part3, part3b and the frame across ddccf7e9..777601d7; part4 A3 in full; owner-words.yaml W-483XPQ; frame 2c TRAVEL; part3 C3-1 `travelling`, K18 and its row, C3-2 constant, C3-5 K14 key and row; part3b C4-1 K22 key and row, C4-2 K12 key and row, K21 row; forge/tools/refs.py docstring.
- Git state: unchanged by me. At start `git status --porcelain` showed only ` M logs/journal/9cc6dd3e-...jsonl` (the Lead's). My one write is this file.

## DoD output

Command, run once after this file was written (the only later edit records this output and the N2 control count):
`python -B forge/tools/refs.py check` and `python -B forge/tools/words.py check`, each redirected to a file in scratchpad/t-10043XPQ-*, exit codes captured separately.
- refs exit=0; tail: "forge/COORDINATOR.md:135: not judged: outside the repository: /F", "legacy rows not judged against a base", "refs: green".
- words exit=0; tail: `listed:` lines only, the last "listed: factory/RULES.md:44: W-235 scope mismatch (record scope: forge), named by the lead: for the owner".
- `git status --porcelain` after: the Lead's journal file and `?? forge/specs/reviews/20261210-findings-travel-re-review-2.md`.
