# Review: RD-1 draft r0 (stage 5 red analysis) -- critic t-9797JGZ (08.12.2026)

Reviewed: `forge/specs/20261208-red-analysis-draft.md` at 960aa5b (39,099 bytes, `wc -c`). HEAD moved to 189bfc4 during the review; `git diff --stat 960aa5b HEAD` over the draft and the six spec parts is empty, so the verdict holds for both. Plan gate; no code.

## Verdict lines

- W-406JGZ (root cause with evidence that tells readings apart; one bug per root cause, every manifestation and input; short look around; duplicate search named): fit_with_fixes -- RD1, RD2, RD10, RD13, RD27, RD28 carry all four; fixes 6, 7, 10 (non-blocking).
- scout losses PA-674, PA-675, PA-683, PA-262, PA-534 in card text: fit_with_fixes -- 674 (RD13, RD28), 683 (RD13, RD28, RD10), 262 (RD1, RD13), 534 (RD13, RD26, RD25) restored; PA-675's "or carry distinct_defect" half has no named carrier (finding 10); sibling PA-73/467 on A35 L8 (finding 4).
- code checks presence and links only, judgment with performer and person: blocker -- a `known_bug` verdict reaches neither the G5.P body nor any stop when no draft exists, while RD3 and section 1 say the person accepts it at G5.P (finding 2); predicate premise unverified (finding 3).
- F-RD1 critic at reds, both options judged: blocker -- (a) is sound and is now the owner's word W-410JGZ ("Без критика (Рек.)", 189bfc4); (b)'s cost and RD11's New text rest on `gate_rules` 45, which no longer holds (ceiling 50, W-409JGZ) (finding 1).
- F-RD2 (a) PA-239 at G5.P and G6.P: fit_with_fixes -- RD13 (regroup before G5.P) and RD29 (report finding `about` the draft via A35 L16, shown at G6.P); the label "(only under F-RD2 (a))" is now stale (finding 9).
- F-RD3 (a) look around as a G5.3 presence clause: fit -- RD2 clause, debtor `reds`, RD23 exception told at entry, K20, door in RD11.
- F-RD4 ledger rows by the Lead via carry.py after apply: fit -- section 7 offers exactly that; no ledger in the draft's owns.
- size: fit -- 39,099 <= 40,000 bytes.
- W-405JGZ no per-case machinery: fit -- no tracker adapter, one free-text `duplicates` field with prefix words read by no code, no road per answer.
- every refusal names a usable door: fit -- RD11 doors use `record.py revise` (part3 C3-1 `revise` subcommand) or a field, each also a `passes` row; dangling ids refused by `add` under C3-1 edges.
- Olds once each: fit -- 29/29 Olds found exactly once in their target part, in no other part.
- no overlap with other 20261208-*-draft.md files: fit -- overlaps only with applied text: p1c (RD2, RD5-RD7; applied 73f5a70, d711426), p3b (RD11, RD19-RD21; accepted f3bd38e, applied 173b9af), prestart-gaps-part2 PQ55 (RD8 anchor; already applied, C2-6 reads "A27, A29, A37, B4").
- RULES headings answered: fit_with_fixes -- section 3 answers 3 of 10 headings (finding 8).
- project differs and free agent per passage group: fit -- section 5 plus RD6, RD7, RD20, RD21; each `free agent` starts "no".
- test traces (dispatch `test:`): fit_with_fixes -- all four traces meet (Spot-checks); K18 wording contradicts `linked` (finding 6).
- one road (Q12): fit -- one bug field set and one search record at every stage that writes `bugs` (G5.3 at product, tests, reds); `known_bug` (a red with no draft) and `extends <ref>` (a draft) carry different facts, not two forms of one.
- factory node (`project differs:` / `free agent:`): fit.
- VARIETY: fit -- axis 6 widens by a read only; unreachable tracker -> `duplicates: not searched: <why>`, no block, no silent default; a project template without places -> its own way (ruling A, A35 edges).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- two spellings of the no-search value (finding 5); none found otherwise: grepped `duplicate_of|possibly_same_cause|distinct_defect|known_bug|duplicates not searched` over the spec parts (1 hit, part10 A35 edges).
- class completeness: walked G5.1-G5.4, X1 at reds, A35 L8/L10/L14/L16 and edges, A28 (d) READING and edges, A26 amends/owns/keys/edges, A33 L5, C2-5 Delivers, the report's bug list, the `gate_rules` 45 value across parts; leftovers: findings 1 (spec-wide 45), 4, 5, 11.
- probe: none -- plan gate, no new behaviour in code.

Overall: blocker, 2 blocking findings (1: failure_class spec -- the base moved, W-409JGZ landed in 6255a5f, the commit that carried the draft; 2: failure_class capability).

## Findings

1. BLOCKING. Stale `gate_rules` 45. RD11 New writes "(`forge/budgets.json` `gate_rules` 45, F113 (b))" into A26; section 2 item 2, the section 3 invariant line and F-RD1 (b) ("46th or later, over ... 45 (the owner's word on the ratchet)") rest on it. `forge/budgets.json` reads `"ceiling": 50` (6255a5f, W-409JGZ). Applied as is, the spec states a ceiling the file contradicts. Fix: RD11 drops the number ("widen in place, no new row") or says 50; section 7 F-RD1 becomes "closed (a), W-410JGZ"; RD16 cites W-410JGZ beside F-RD1 (a). Judgment of both options: (a) keeps the judgment with the analyst and the person, adds no row, and carries a measured revisit trigger (C2-6 `red-grouping`); (b) would now fit under 50 with no ratchet word but still rewrites frame 2c "Critic-less stop (stages 1, 2, 5)" and adds a launch per story; (a) holds, the owner chose it. Siblings outside this node (stale 45, same value): part5 (lines carrying "F9's ceiling ... 45"), part6 A26 head and F113 (c) text, part8 A28 head, part10 head -- proposed node: the W-409JGZ sweep, owner Lead (its record has `executed_in: []`).

2. BLOCKING. `known_bug` escapes the person. Section 1 step 9 and RD3 say the duplicate verdict is accepted by the person at G5.P and G5.P shows "the reds explained by filed bugs"; RD28 keeps "the person decides at G5.P". But RD12 adds the list only to `docs_build.py facts` and the report, not to `q-bug-or-not.md`, and C4-3 keeps "no drafts -> not asked" (part8 A28 (d) quotes it). Input: RED-1 `product_bug`, `known_bug: PROJ-12`, no other red -> G5.1 met, no `bug_or_not`, the citation first reaches her in the report at G6.P; with a second red drafted, the G5.P body shows only BUG-1. A free-text tracker key written from the author's spelling (RULES Identity and evidence) thus suppresses a draft with no reader before G6. Fix (the choice is the Lead's): RD12 adds the item "Reds explained by bugs already filed" (per red: key, root cause, why the same cause) to `q-bug-or-not.md`; and either a red with `known_bug` raises `bug_or_not` (a C4-3 seam, SF-1/C4-3 owner) or RD16/RD19 name the residual "no draft -> no stop; read in the report at G6.P and by the G6 critic" and section 1 step 9 and RD3 say so. Name `test_report.md`'s bug-list item as the report carrier. Sibling: `forge/specs/reports/20261208-factory-architecture.md` section 3 step 6 (189bfc4) repeats the G5.P claim -- the Lead's file, same fix round.

3. Not blocking (fix before apply). Section 8 and RD11 claim `fields_present`, `xref_both_ways`, `live_ref` express the new clauses, "closed list unchanged". `xref_both_ways` occurs once in all spec parts (part3 C3-3 predicate list), undefined; G5.1's "exactly one bug's `manifestations[].from`" is a count over a nested field, and G5.3's look-around is a filtered inbound `about`, one hop through `from`, or a field. No premise quoted. Fix: map each clause to its predicate with its reading, or say C3-3 adds one. Also scope the juxtaposed ruling K clause "G5.1 reads presence, never counts" to reruns, since RD1 now counts bugs per red.

4. Not blocking. Sibling of RD25 in the same artifact: A35 L8 ids column lists PA-73 (ledger: dropped as PA-467's duplicate) and not PA-467 (carried, home "A35 L8"). RD27 cites both in text but leaves the column. Fix: RD27 also swaps 73 -> 467 in the L8 ids, as RD25 does for L5.

5. Not blocking. A35 edges (part10) say the draft writes `duplicates not searched: <why>`; RD6, RD10, RD19, K19 make it the field `duplicates` with value `not searched: <why>`. One value, two spellings. Fix: a passage aligning A35 edges to `duplicates: not searched: <why>`.

6. Not blocking. RD18 K18 "two reds of two causes -> two bugs `linked` with why" contradicts RD10/RD13 (`linked` = a suspected shared cause). Fix: "two reds whose shared cause is suspected, not confirmed -> two bugs `linked` with why".

7. Not blocking. `root_cause` and `tells_apart` become required on every red with no declared empty outcome (RULES Continuity: every required field declares it). A red whose cause cannot be established (stand gone, unreproducible) has no named value. Fix: RD10/RD19 declare e.g. `root_cause: not established: <why>` with its cause and X6 reading.

8. Not blocking. RULES headings: section 3 answers Refusals and doors, Delivery and reporting, Universality. Unanswered: Identity and evidence (`known_bug`/`extends <ref>` keys from the author's spelling -- finding 2), Text shown to a person (finding 11), Continuity (finding 7), Contracts between code and roles (each new field emitted by `record.py add/revise` -- holds, say so), One action one way (holds, say so), the rest n/a lines.

9. Not blocking. Rulings now taken: RD29 header and section 3 "(only under F-RD2 (a))", section 7 F-RD2..F-RD4 phrased as open. Fix in r1: state the Lead's rulings and W-410JGZ.

10. Not blocking. PA-675 "merge or carry distinct_defect": RD13 regroups drafts sharing a code line or value "with no reason to differ", but no field carries the reason when they do differ (`distinct_from` is written for tracker look-alikes). Fix: RD13/RD10 let `duplicates: distinct_from <ref>: <why>` name a story draft too.

11. Not blocking. RD12 says the default forms show `linked`, `test` ids, `none: <why>` and `around_none`; C3-5 K3: "a default form holds no factory field, file, tool or row id". Fix: rendered in the story's words, linked drafts by title or tracker key. Neighbours: C2-5 Delivers "carries steps, expectation and source, fact, evidence and repro (G5.3)" now under-states G5.3 -- add "as amended by A26"; RD17 owns the whole `factory/templates/` where two files change -- name them.

12. Not blocking. Readers blind spots lack the base line: `base 960aa5b is origin/main: no` (origin/main d19be45e, 225 commits behind); prose out of scope: the architecture report (finding 2).

## Seam and class notes

- RD23 makes the one stated exception to A28 (d) READING; the debtor is `reds`, told at entry (RD14). Product/tests drafts owe `manifestations` and `duplicates` at their own exit through G5.3; told via `bug.md` (RD27, RD28) and How checked (GK-1 regenerates from RD1, RD2).
- RD24 has `reds` revise a `product` draft; no rule found restricting `revise` to the writing stage (part3 C3-1 `revise`: "new row, `supersedes`").
- SF-1 owns G5.P texts; finding 2's stop choice touches C4-3 -- the Lead routes it.

## Spot-checks

- Olds: script counting each Old in its target part and all six parts; positive control `| G5.1 |` in the frame = 1. All 29 = 1.
- Overlap: every quoted string of 25+ chars in the other drafts located in the parts and intersected with RD Old spans: 7 hits, all in p1c, p3b, PQ55 -- applied.
- Readers premise reproduced: rg -i over READER_ROOTS less RECORDS -> `forge/budgets.json:1`, `forge/tools/size_ratchet.py:1`, `forge/tests/test_budgets.py:7`; control over `forge/specs` -> 91 files. `factory/` = RULES.md, data/secret-patterns.yaml.
- Premise `gate_rules` 45: not reproduced (budgets.json ceiling 50).
- Traces: (1) RED-1..3 `product_bug`, BUG-1 with three manifestations `from` each -> G5.1 met (one bug each), G5.3 met with a look row or `around_none` (K17); (2) two reds, suspected shared cause, BUG-1/BUG-2 `linked` live -> met (K18); (3) `known_bug: PROJ-12`, no draft -> G5.1 met, no stop (K19; finding 2); (4) a `reds` findings row `about` RED-1, `outcome: bug`, `bug: BUG-1`, named in BUG-1 `manifestations` -> G5.3 met, X1 filter met (K20).
- Scout ledger rows read: PA-73, 239, 262, 264, 467, 534, 664, 674, 675, 680, 683 (package-agents.1/.4).

## Trail

- Read: the draft whole; scout digest; owner-words W-405JGZ, W-406JGZ, W-409JGZ, W-410JGZ; factory/RULES.md headings 7-100; frame section 3 header and G5 rows, 2c "Critic-less stop"; part2b C2-5, C2-6; part3 C3-3 predicate line, C3-5 K3, C3-1 `revise`; part6 A26 amends/owns/head; part8 A28 edges and G5.3 READING; part10 A33 L5, A35 L8, L14, L16, edges (Read tool, line 222); architecture report section 3 step 6 (git show 189bfc4).
- Commands: `git rev-parse HEAD` -> 960aa5b..., later 189bfc4; `wc -c` drafts; olds.py and overlap.py (scratchpad t-9797JGZ-1) outputs as above; `git log` for p1c/p3b/PQ55 applies; `rg -c` predicates (`xref_both_ways` 1 hit in parts); `git rev-list --count origin/main..960aa5b` -> 225.
