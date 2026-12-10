Re-review 3, t-10044XPQ, node L-400XPQ, tier re-review of the Lead's fix round. Under fix: forge/specs/reviews/20261210-findings-travel-re-review-2.md (R1, R2). Diff: `git diff 48744cd7..32c65fb4 -- forge/specs/`.

## Verdict lines

- fix round L-400XPQ at 32c65fb4: fit_with_fixes -- 0 blocking, 1 before merge (S1)
- R1: fixed -- frame 2c TRAVEL APPROVED DOCUMENTS: "(G1.P, G3.P; fork Q-a of L-400XPQ, her word W-483XPQ option (b))"
- R2: fixed in C3-5 K14 (CF-4 cut). Partly fixed in C4-2 K12: "both `fixed`, in either order -> closed" is cut, but the CF-2 item keeps the order case and has no row (S1)
- new logic: none -- only deletions and a relabelled cite
- tests (Q5): fit_with_fixes -- K14: each key item has a row, and each row item has its key. K12: CF-2 has no row (S1). No row item lost its key
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- S1 (K12 CF-2 restates C3-1 K18); otherwise none found: grepped `in either order` over forge/specs/20261125-*
- CODE QUALITY: none found: spec only
- one road (Q12): fit -- no branch or exclusion added
- factory node (`project differs:` / `free agent:`): fit -- unchanged
- VARIETY: fit -- no project axis touched
- class completeness: walked -- both keys R2 named, each item against its row; their home C3-1 K18 and its `test_record.py` row; the R1 label beside the W-483XPQ cite
- probe: none -- spec gate, no code behaviour
- failure_class: n/a

## Findings

S1 (fix before merge, not blocking; part3b C4-2 K12 key, CF-2 item). The key still reads "CF-2 about REQ-2, traced by CHK-5 (B) and CHK-8 (A), in both G4 contexts: A's `fixed` landing after B's `to_report` -> still travelling with B's mark, in the G6 context". N3 cut the row item that checked it ("two groups: `fixed` after `to_report` still travelling", at ddccf7e9), and the TRAVEL (K12) row has no two-group item. Scenario: a builder working from the row table writes no CF-2 case in `test_critic.py`, so the key goes untested at its door. Both halves already live in C3-1 K18 ("CF-2 ... -> in A's and B's"; "A's critic `fixed` landing after B's critic `to_report` -> still travelling with B's mark"), and K18's row covers them. Fix, the Lead's choice: (a) cut the CF-2 item from K12; or (b) shorten it to "CF-2 traced by B and A -> in both G4 contexts; while travelling (C3-1 K18) -> in the G6 context" and add the row item "a finding traced by two groups: in both G4 contexts". Critic's share: re-review 2's ellipsis in R2 did not say which words to drop.

## Seam and class notes

- K14 to its row: travels / "travels in `test_plan`"; `fixed` absent / "`fixed` on the way absent"; CF-2 / "re-checked at G4 and G6 with its claim listed"; CF-3 / "G6 `outside_control` listed"; note / "a note under Not critiqued only".
- K12 to its row: by group / "by group at G4"; `fixed` with no round, unfixed to G6 / "`fixed` and `to_report` revises ... no round", "every one left at G6"; performer / "a performer revise refused"; note / "a note absent"; G6.C / "G6 exited-row finding `outside_control`"; CF-3 / "G4 the last critic gate ..."; CF-2 / none.

## Spot-checks

- `git grep -c -i 'in either order' 32c65fb4 -- forge/specs/20261125-*`: no hit. Positive control at 48744cd7: `part3b.md:1`.

## Trail

- Read: ftr4.txt; re-review 2; `--word-diff` of the frame, part3 and part3b across 48744cd7..32c65fb4; the K12 key and row at ddccf7e9, 777601d7 and 32c65fb4; the K14 key and row; the C3-1 K18 key and row.
- Git state: not changed by me. At start the only change was ` M logs/journal/9cc6dd3e-...jsonl` (the Lead's).

## DoD output

Run once after the first write: `python -B forge/tools/refs.py check` and `python -B forge/tools/words.py check`, redirected to scratchpad/t-10044XPQ-1, with exit codes captured separately.
- refs exit=0; tail "legacy rows not judged against a base", "refs: green".
- words exit=0; tail: only `listed:` lines, the last "listed: factory/RULES.md:44: W-235 scope mismatch (record scope: forge), named by the lead: for the owner".
- status after the run: only `?? forge/specs/reviews/20261210-findings-travel-re-review-3.md`.
