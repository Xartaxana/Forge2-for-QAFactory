# Critic review: fold round 4, group H1 (C0-2, C0-3, C0-4, C0-5, C1-7), draft at 9d9ae54 (t-9969JGZ, node L-203HOU)

verdict: blocker -- failure_class: capability. One passage, P4H1-5, adds a rule that neither C0-4 nor B12 states (F1). It is a one-line fix. Everything else is one home and nothing new; F2-F4 do not block.

## Verdict lines
- P4H1-1 (B13 table form into C0-2): fit -- archived B13's words for C0-2/C0-3 ("repo-relative `path` and `sha256` as a table, parseable by B13") stand once; "repo-relative `path`" 1 (part2).
- P4H1-2 (A27 thin-pass items into C0-2): fit -- `seeds/`, `answers/tests-root.md` (F127 (a)) and the story file (F123) stand once in C0-2. The asking rule stays in A27 (2). See F3 for (2)'s folder clause.
- P4H1-3, -4, -6, -7, -9, -10 (A27 and A30 into C0-4): fit -- each clause of the A27 bullet is checked one by one in the Spot-checks below; every key phrase counts 1.
- P4H1-5 (B12 into C0-4 run row): blocker -- F1.
- P4H1-8 (A27 `unsure` exception): fit_with_fixes -- F2, does not block.
- P4H1-11..-20 (A27 leaves): fit_with_fixes -- F3 and F4, neither blocks.
- P4H1-21..-25 (A30 leaves): fit -- A30 keeps no restatement of the `plain` reading ("absent -> `plain`" 0; "variant: plain" 1, part2). K7 still holds its C2-8 witness.
- P4H1-26 (B1 leaves): fit -- the clause is folded word for word into the C0-4 edge.
- P4H1-27 (B12 leaves): fit_with_fixes -- F1 (b).
- P4H1-28 / Q3 (a) (C0-3 drops "money-checked"): fit -- verified against the archive (Spot-checks).
- Q1 (a) (owns clauses of A27 and A30 leave): fit -- every dropped path lies inside the target's own owns, so no write permission is lost and no clause names the target.
- Q2 (a) (B1 `stand: none` folds as written): fit -- W-245 withdrew B1's use measurement, not the `stand: none` value (B1 Delivers, "Measurement of the page's use: withdrawn"). Dropping the value would be a rule change, not a fold.
- B4, C0-5: fit -- B4's C0-4/C0-5 texts already stand applied ("price per run (B4)" 1; C0-5 K3 1; "money keys stripped|money stripped" 0). No passage is needed.
- C1-7 / B9: fit -- this is the brief's exit (B9 is built; H5 ruling); the line stays until B9 is archived.
- class completeness: I walked every line naming C0-2..C0-5 in part7, part8, part4b, part4b-2 and part4b-4 after the apply (counts per line in the Trail). Leftovers: F3, F4. Section 5 lines are listed in the draft's 3c for the Lead's reader pass. That follows the G2/G5 precedent and is not a finding. part4b-4 section 6 "table form fixed by B13" is a true pointer.
- one road / VARIETY: none -- this is spec text between cards; no language, runner or project axis is involved.
- probe: none -- a spec text review with no new behaviour (header `test: n/a`).

## Findings

**F1 (blocks; P4H1-5 and P4H1-27). P4H1-5 adds a rule.**
- What B12 says (part4b-4, HEAD): `bucket` is "used by every caller that holds per-call usage (B12 here; C0-4 `collect` when its harness output carries per-call usage)". So `collect` uses `bucket` ONLY when the harness output carries per-call usage.
- What P4H1-5 writes: "each model's tokens in its `price.bucket` row (F102 (a); with the prompt size when the harness output carries per-call usage)". `collect` now uses `bucket` ALWAYS, and only the prompt size is conditional.
- Concrete case: a run with no per-call usage. B12 says nothing about it: plain `compute` over model ids. The folded card says the tokens go into a speed-aware bucket row.
- This is what the built code does (`measure/tools/arm.py` `price_fields`: `price.bucket(m, speed, 0, rates)`). But the brief's "the code wins" applies only to an ARCHIVED amendment, and B12 is live.
- The draft's own section 4 says "nothing of the code is added", and the New contradicts it.
- (b) After P4H1-27, B12 reads "every caller that holds per-call usage (B12 here; C0-4 `collect`)". That now claims `collect` always holds per-call usage, while `rate_why` in arm.py says "no per-call usage exists".
- Fix (a), in the draft, P4H1-5 New. Old: «`price.compute` (B4), each model's tokens in its `price.bucket` row (F102 (a); with the prompt size when the harness output carries per-call usage);» New: «`price.compute` (B4), the tokens in their `price.bucket` rows when the harness output carries per-call usage (F102 (a));»
- Fix (b), in the draft, P4H1-27 New. Old: «(B12 here; C0-4 `collect`)» New: «(B12 here; C0-4 `collect`, see its run row)»
- If the Lead wants the code's always-bucket reading in the card, that is a rule change for B12 and outside a fold.

**F2 (does not block; fix before merge; P4H1-8). The seed's second critic now stands in two cards.**
- C0-4 gets "a seed verdict by a second fresh critic instead (F170 (a))".
- A27 (2) keeps "a second fresh critic with the same inputs decides `caught|missed`; still `unsure` -> `missed`". A27's section 1 row 19 also keeps "resolved by a second fresh critic".
- Count of "second fresh critic": part2 1, part7 2. A pointer should restate no rule (round 2 lesson). C0-4 needs only the exception, and A27 holds the rule.
- Fix, in the draft, P4H1-8 New. Old: «resolved by Lead or owner, a seed verdict by a second fresh critic instead (F170 (a)) (a doubt never becomes a score);» New: «resolved by Lead or owner, except a seed verdict (F170 (a)) (a doubt never becomes a score);»

**F3 (does not block; fix before merge; new passage in part7, A27 (2)). A27 still names C0-2 and restates its new item.**
- A27 (2) still says "her story file is committed to C0-2's `story/` folder". C0-2 now lists "the owner's story file in `story/` (F123)".
- Round 3 lesson: an amender that leaves has no clause naming the target left anywhere. The commit step can stay, but the location is C0-2's.
- Fix (new passage P4H1-29, part7, A27 Delivers (2); the Old counts 1 over the live parts). Old: «her story file is committed to C0-2's `story/` folder.» New: «her story file is committed (C0-2).»

**F4 (does not block; fix before merge; P4H1-20 and a neighbour line). A27's section 6 readers lines still present C0-4 reads as A27's.**
- This is the G1 F6 precedent.
- (a) The P4H1-20 New says the runs and `score.py compare` "read the fields `seed` and `seeded_head`". But `seeded_head` is never compared. Use P4H1-25's form instead.
- (b) The neighbour line "`measure/mybooks/seeds/`, `answers/tests-root.md` (C0-2): `arm.py prepare` (patch, answers file), the seed judge (`key.yaml`) -- new readers here" still makes the patch read A27's. After the fold, `prepare --seed` is C0-4's.
- Fix (a), in the draft, P4H1-20 New. Old: «read the fields `seed` and `seeded_head` (C0-4)» New: «(the fields `seed` and `seeded_head`, C0-4)»
- Fix (b) (new passage P4H1-30, part7, section 6; the Old counts 1). Old: «`arm.py prepare` (patch, answers file), the seed judge (`key.yaml`) -- new readers here» New: «`arm.py prepare` (patch, answers file: C0-4 `prepare --seed`), the seed judge (`key.yaml`, here) -- new readers»

## Seam and class notes
- HEAD moved while I reviewed: 9f701ae (carries r4) and 328ec57 (H2) landed after 9d9ae54. The Lead's tree h1-lead-2 is 9d9ae54 + H1. On a fresh `git archive` of 328ec57 the draft still applies 28/28 and `refs.py check` is green (Trail), so the H2 and carries Olds do not collide with H1.
- part4b-2 section 5 now reads "`stand: none` (B1; its eval withdrawn, W-245)" (from P4C-11). It is a section 5 label, so it goes to the reader pass (3c item 2).
- H4 must re-read its Olds in A27 keys/edges/test/section 1/section 6 and A30 amends after H1 (draft 3d). P4H1-21 ends at the `;` before "A27 K8", as the round 3 lesson requires.
- The `amended by:` lines in part2 are untouched in the applied tree. The Lead rewrites them after the apply by 3a: C0-2, C0-3, C0-4 and C0-5 lose their lines; C1-7 keeps B9. The list matches the passages.

## Spot-checks
- Each clause of the A27 bullet against folded C0-4/C0-2. All are present once:
  - `--seed <measure/<project>/seeds/<id>>`, own clone, HEAD fold, no extra commit/dirty file (P4H1-3);
  - no reuse across runs (P4H1-4);
  - `seed` field (sha256 or `none`), compared like any field (Comparable iff all equal);
  - pre-seed commit as the compared commit;
  - `seeded_head` never compared, with its reason (P4H1-6);
  - `key.yaml` never copied (P4H1-3);
  - the `unsure` exception (P4H1-8). Its "still `unsure` -> `missed`" stands in A27 (2): count 1, part7.
  - The C0-2 items (P4H1-2).
- A27's K5, its two Seed edges, the birth reading and its two test rows each appear once, in C0-4.
- In K7, the edge's "refused, no clone left, no run" joins A27's edge ("-> no run") with K5 ("refused, no clone left"). Nothing new.
- Q1: C0-4 owns `arm.py`, `score.py` and `test_score.py`; C0-2 owns `measure/mybooks/` (part2, HEAD). These cover every dropped A27/A30 owns path.
- P4H1-28 / Q3, checked against forge/archive/spec-history:
  - archived part4b B4 amends reads «F15 (part2:147) "money-checked by the Lead" -> removed (plan:1478-1479)»;
  - archived part2 F15 (a) still says "Past filled prompts, money-checked by the Lead, ao3 placeholders restored". That is the source C0-3 Delivers quotes as "(F15 (a))".
  - B4 is the later amending text, so the phrase leaves. "money-checked" is 0 in the live parts after the apply.
  - Sibling: F21 "money stripped" -> "price kept (B4)". The phrase is not quoted in the live part2 (0).
- B13 against the code: `forge/tools/refs.py` `header_cols`/`source_row` read a `path`+`sha256` table, as the draft says.
- B12 against the code: `arm.py` lines 433-457 (`rate_why`, `price_fields`) are the basis of F1.

## Trail
- Read: header c6.hdr; the round 4 brief whole; round 1 "What a fold is"; the round 2/3 Lessons; the draft whole; part2 C0-2..C0-5 at HEAD; word-diffs HEAD vs h1-lead-2 for part2, part4b, part4b-4, part7 and part8 (only these five differ: `diff -rq`); in the applied tree, part7 lines 18, 65, 92, 95, 102, 107, 108, part8 lines 90-99, 123, 147, part4b-2 lines 35, 51, 52 and part4b-4 lines 4, 19, 39; archived B4 whole; the C0-2/C0-3 clause of archived B13; archived F15; B1 Delivers/test (W-245); `measure/price.py` `row_id`/`bucket`; `arm.py` grep `bucket|per-call`.
- Count of C0-[2-5] per line in the applied tree: part7 at 18, 23, 65 (x6), 68, 72, 73, 88, 92, 95 (x3), 96, 102 (x2), 107 (x4), 108. part8 at 52, 95 (x7), 97 (x2), 98, 99, 123, 147 (x3). part4b at 30 only. part4b-2 at 35, 51, 52. part4b-4 at 4, 19, 39.
- Command: `git archive HEAD` (328ec57) into scratchpad/t-9969JGZ-crit-1; `apply2.py <draft> --write`. Output: `passages 28 applied 28 bad []`, `New not present after all: []`, part2 +2153 B, part4b-4 -47 B, part4b -136 B, part7 -2377 B, part8 -272 B. Then `refs.py check`: `refs: green`.
- Key phrases, `grep -o -F -i` over the 18 live parts in crit-1. Each counts 1 in part2:
  - "committer date differs per prepare", "reused across runs", "is never copied";
  - "a seed on other bytes never counts", "a measured fact, not a default";
  - "MISSING precheck still refuses", "variant: plain", "carries per-call usage", "repo-relative `path`".
- Other phrase counts: "two prepares of" 2 (K7 and test row, as A27 had); "absent -> `plain`" 0; "money-checked" 0; "second fresh critic" part2 1 / part7 2 (F2); "committed to C0-2" 1 (F3).
- `stand: none`: part2 1, part4 2 and part8 2 (launch-kind and A29 meanings, unrelated), part4b-2 1 (section 5).
- Positive control for these counts: "fingerprint" 22.
- Fix Olds counted once each over the live parts (crit-1).
