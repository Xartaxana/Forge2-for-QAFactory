# Review: fold round 1, group F4 (C2-6, C2-7, C2-8) -- critic t-9947JGZ, 09.12.2026

Gate: the one check (rulings 2 (c), dispatch edges). Draft: forge/specs/drafts/20261209-fold1-F4-draft.md (r0). Applied with apply2.py into a byte copy of the scratch tree's spec parts (scratchpad/t-9947JGZ-crit-1, not the shared tree fold-1/r): `passages 11 applied 11 bad []`, `New not present after all: []`.

## Verdict lines
- F4 draft: fit_with_fixes -- every rule of C2-6..C2-8's amendments traced once (table below), nothing new found; one non-blocking fix (finding 1); 0 blocking findings.
- F4-1 (C2-6, A27 sentence folded): fit_with_fixes -- the rule matches A27's text, but "keyed as K3-K5" drops A27's "C2-6" qualifier right after "an A27 story seed" (finding 1).
- F4-2 (part7 A27, C2-6 sentence out): fit -- the sentence names only C2-6; after the apply the A27 amends block holds no C2-6 (base 2 hits, folded 0); C0-4 and C0-2 text in the same bullet is byte-unchanged.
- F4-3 (C2-6, A29 pointer): fit -- A29 amends "C2-6 the seeded set `measure/seeded/stand/shared-resource/` (K13's witness)"; the set and K13 stay in A29 (whole mechanism by rulings 2 (c)), the card keeps one pointer.
- F4-4 (C2-6 score, B4): fit -- B4 "C2-6 ... 'no money key' -> 'price from the arm's run row'"; New "tokens, wall and price from the arm's run row" carries exactly that; matches seeded.py:840 (`price`, `agree`, `rate_rows` copied from the run row).
- F4-5 (C2-6 test, B4): fit -- B4 "'score without money' -> 'price from the arm's run row'".
- F4-6 (C2-7 run folder, B4): fit -- B4 "'money keys stripped' -> 'price per run'", word for word.
- F4-7 (C2-7 Acceptance -> A30 (d)): fit -- each old clause stands in A30 (d) once (draft section 3 table re-read against A30 (d)); the old "worse run on every countable row" was already overruled by A30 (d)'s BETTER run for truth bugs (amendment is later and wins, brief); "(F23 (a))" kept.
- F4-8 (C2-7 K4, B4): fit -- B4 "K4 -> 'price per arm with tariff date'".
- F4-9 (C2-8 walk -> A30 (d) variants): fit -- A30 amends "C2-8 Delivers, keys"; the three variants, their scoring and K7 stay in A30 (d), one pointer in Delivers.
- F4-10 (C2-8 run file, B4): fit -- B4 "'No money figure.' -> 'price per context and in total with tariff date; the price ratio beside the token ratio (a figure, not a gate)'", word for word.
- F4-11 (C2-8 K4, B4): fit -- B4 "K4 -> 'every context: price or `unmeasured: <why>`'", word for word.
- Lead's fork rulings vs carriers: fit -- B4 lines match forge/archive/spec-history/20261125-forge2-light-factory-spec-part4b.md B4 amends bullets for C2-6/C2-7/C2-8; W-432JGZ (forge/owner-words.yaml: "spend figures are a metric in forge 2 and may stand in files") agrees; A30 kept whole with pointers; A27 sentence folded.
- Section 3 (ids leaving `amended by:`): fit -- C2-6 leaves A27, B4, keeps A26, A29, A37; C2-7 and C2-8 leave B4, keep A30. Reasons checked (S1-S4 found in A26/A37; A29, A30 whole).
- one road: fit -- a text fold; no language, project or case gains or loses a road.
- factory node: fit -- n/a, forge measuring cards; no `factory/` file touched.
- VARIETY / architecture: fit -- no invariant's producer or reader changes; text now agrees with built seeded.py.
- tests: fit -- n/a, spec text only; the dispatch's test (key phrase counts 1) run, below.
- DUPLICATION AND CONSISTENCY: fit -- none found: each of the 12 key phrases counts 1 in folded part2b; each removed money phrase counts 0; the A27 sentence counts 0 in folded part7.
- CODE QUALITY: fit -- n/a, no code.
- class completeness: the B4 money axis walked over the pile: the same unapplied B4 lines stand in part2 C0-4 ("are dropped before any repo write" 1, "money keys dropped" 1, "no money key" 1), C0-5 ("money keys stripped" 1) and Common ("no money figure in any file" 1) -- named by the draft with their files as an analog for the Lead (C0-4/C0-5 are no fold group this round); neighbours in part2b: no other money line in C2-1..C2-5 that B4 amends (part2b:37 "no money in files (P18)" is the factory report page, F7 side, stands).
- probe: none -- docs-only gate, no new behaviour.

## Findings
1. Non-blocking (blocks merge: no). Draft line 23 (F4-1 New) and line 99; folded part2b C2-6 Delivers. "an A27 story seed under `measure/<project>/seeds/`, keyed as K3-K5" -- A27 has its own K3-K5 (K5: "`arm.py prepare --seed` -> the run's own clone's HEAD holds the patch ...", a seed key), and the bare "K3-K5" stands right after "A27", so a builder can read A27's K3-K5 instead of C2-6's (key commit first, no key byte in input, nearest truth card named). A27 wrote "C2-6 K3-K5". Fix: New «... keyed as C2-6 K3-K5, written after ...» (the amendment's own words; nothing new). Surface: an unqualified key id beside a foreign card id; neighbours walked: F4-3 "(A29)", F4-7/F4-9 "A30 (d)" carry their ids; C2-8's own "C2-6 K3, K4" already qualifies -- no other instance.

## Seam and class notes
- C2-8 Delivers keeps "fix rounds and refusal relaunches named as not walked (the ratio is a floor)" beside the new pointer "in the three variants of A30 (d)", whose `return` variant walks them and "replaces the floor". Not a fold defect (the A30 rule stands once, in A30; the later text wins by the brief); F4-7 removed overruled card text while F4-9 leaves it. Optional for the Lead: append A30's own words, e.g. "(A30 (d) `return` walks them)".
- Judged not amendment text of the three cards, read and left: part4b-2 section 6 "C2-6 change: they read the token total as the sum over models" (package readers prose, not B4's amends list; seeded.py:839 copies `tokens` as given); B4 number contract N4 "`seeded.py::append` (C2-6) is fixed in this round" (a fix-round instruction, built: seeded.py:578); A27 amends "C2-8, C4-7: unchanged (F128 (a))" (no rule; A27 not on C2-8's line -- the Lead's amended-by rewrite); A37 "read at C2-7 as tokens and wall of `sources`" (A37's cost note; A37 not on C2-7's line); B16 on C2-8 (draft's own note).
- C2-8 K2/K3 "both ratios" still means wall and tokens: B4's "(a figure, not a gate)" keeps the price ratio out of the outcome rule.
- shared: lines S1-S4 verified present: A26 C2-4 bullet names "a C2-6 set holding the three MyBooks cart bugs"; A26 "C2-6 builds `measure/seeded/red-grouping/`" and "K22 (C2-6 `red-grouping`"; A37 "Seeded rows, `requirements` set (C2-6 form".

## Spot-checks
- Old uniqueness: apply2 applied 11/11, bad [] (each Old found once).
- Readers negative "factory/, .claude/: 0 hits for `C2-[678]|\bA27\b`": reproduced 0 and 0 (Grep -i); positive control same tool `C1-2|AR-` -i in factory/: 1 (factory/RULES.md).
- Analog claim (part2 B4 lines unapplied): reproduced, counts above; positive control: the same grep counts "no money key" 1 in base part2b and 0 in folded part2b.
- B4 headings only in the archive: B4 card read at forge/archive/spec-history/20261125-forge2-light-factory-spec-part4b.md "### B4 Price is a forge metric"; B12 (its amender) names no C2 card.

## Trail
- Read: CLAUDE.md; .claude/agents/critic.md; header scratchpad/tq1-1/t19.hdr; brief forge/specs/20261209-fold-round1-brief.md; the draft whole; part2b C2-6..C2-8 (base and folded diff); part7 A27 header, amends block, keys, section 5; part8 A29 amends, test; A30 whole (amends, (d), keys K6/K7); part6 A26 C2-6 hits; part10 A37 C2-6/C2-7 hits; archive part4b B4 whole; part4b-4 B12 header; part4b-2 sections 5, 6; forge/owner-words.yaml W-432JGZ; measure/tools/seeded.py 576-580, 839-840.
- Commands: cp of scratch tree spec parts to scratchpad/t-9947JGZ-crit-1 (+ base-specs copy); `python3 .../apply-7/apply2.py <draft> --write` there -> "passages 11 applied 11 bad []", "New not present after all: []", part2b +163 B, part7 -184 B; `diff -r base-specs forge/specs` -> part2b lines 83, 89, 93, 96, 102, 106 and part7 line 43 only.
- Key-phrase counts in folded part2b (folded / base): 'except an A27 story seed' 1/0; 'keyed as K3-K5' 1/0; 'stand shared-resource set (A29)' 1/0; 'tokens, wall and price from the arm' 1/0; 'score with the price from the arm' 1/0; 'price per run' 1/0; 'the bars of A30 (d)' 1/0; 'price per arm with tariff date' 1/0; 'in the three variants of A30 (d)' 1/0; 'price per context and in total with tariff date' 1/0; 'price ratio beside the token ratio' 1/0; 'every context: price or' 1/0. Removed: 'no money key' 0/1; 'score without money' 0/1; 'money keys stripped' 0/1; 'no money figure' 0/2; 'money grep' 0/1; 'within 5x baseline' 0/1. part7 'except an A27 story seed' 0; part7 amends block C2-6: base 2, folded 0.
