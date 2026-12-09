# Review t-9977JGZ (critic): citations and night-list draft, P4L-5..P4L-48 (09.12.2026)

Draft: forge/specs/drafts/20261209-citations-nightlist-draft.md at eeec41d. Node L-203HOU.

## Verdict lines
- draft as a whole: blocker -- failure_class: recon (F1: the scout's "W-437JGZ = Q8 verbatim" is false, and P4L-11 cites W-437JGZ for exactly the words that record leaves out)
- P4L-5, 6, 7, 8, 9, 10: fit -- each id holds the answer quoted (Q3 = W-453JGZ, Q1 = W-451JGZ, 20:56 = W-81); Old counts 1
- P4L-11: blocker -- F1
- P4L-12: fit_with_fixes -- the header ids are exact for part4/4-2/4-3 (Q4 and Q5 are cited nowhere in part4*, 0 hits); the W-437JGZ in the list follows F1
- P4L-13, 14: fit
- P4L-15, 16: fit_with_fixes -- W-437JGZ's words do hold "not approved again"; the id changes only if F1 takes option 1 (a superseded id is never cited)
- P4L-17 .. P4L-33: fit -- ids opened against the words and the archive heading (spot-checks); P4L-22 and P4L-25 also checked against W-381 ("her word of 25.11")
- P4L-34: fit_with_fixes -- F3 (W-81 named with no live part4b reliance; W-82 (21:38), which part4b cites 7 times, left out)
- P4L-35, 36, 37, 39: fit (P4L-39: live COORDINATOR.md's tempo case already cites W-248)
- P4L-38, P4L-48: fit_with_fixes -- F6 (a two-step rewrite of one string)
- P4L-40: fit_with_fixes -- F4, does not block
- P4L-41 .. P4L-45 (option a): fit -- no card loses its own consequence (Q1 below)
- P4L-46, 47: fit -- W-464JGZ's words hold "Автотест на асампшены не пишится" and "тест на ... правило которое явно не звучало ... спрашивает с причиной"; verbatim in the archive's 21:13 block (checked)
- For the Lead, expected counts: fit_with_fixes -- F5 (stale after the Lead's rulings)
- class completeness: fit_with_fixes -- F2 (part9 B17, `owner's question 01:58`, missed by the walk)
- DUPLICATION AND CONSISTENCY: none found beyond F4: grepped the night-list phrases over the 18 parts before and after the apply (`no extra rewrite` 5 -> 1, `option id only` 7 -> 4, `never the person's word` 8 -> 4); the pointers in A3, A26, A28 (part8), A37 (part10) and C4-12 already name C4-3 and carry D-58HOU inline
- CODE QUALITY: n/a -- spec text only, no code
- one road: fit -- no shared mechanism, row or branch is touched
- factory node: n/a -- no new node; the cards' `project differs:` and `free agent:` lines keep their meaning (P4L-19, 22, 23 swap only the citation)
- VARIETY: fit -- no unknown value gets handled anywhere; the night rule's refusal direction is kept word for word in the home
- tests: n/a -- the apply run (Trail) is the test
- probe: none -- a docs-only gate with no new behaviour; the narrow check is the apply plus `refs.py check`

## Findings
**F1 (blocks; P4L-11; also P4L-12, 15, 16).** In the archive, Q8 reads «точно не утверждать заново, но все новые требования должны быть подтверждены человеком (баг или нет, правильное ожидание или нет, в коде так  намеренно или нет и т.д.)». W-437JGZ's words stop after «человеком», and its carrier is the plan's 1д heading, not the 20:50 block. C4-3 quotes the part W-437JGZ leaves out: "(owner 20:50 Q8: bug or not, right expectation or not, intended in the code or not -- the body carries those words per row)". A reader who opens W-437JGZ does not find those words. No record holds the parenthesis (registry scan: 0 hits for `правильное ожидание`; control: W-437JGZ found by `точно не утверждать`). Fix, the Lead's choice:
- (1) [recommended] `words.py add` a record W-<new>: the full Q8 words, carrier the 20:50 heading, `supersedes` W-437JGZ. Then: P4L-11 New «(owner W-<new>:»; P4L-15 New «late requirement (owner W-<new>)»; P4L-16 New «owner W-<new>; plan v1.10 F6»; in P4L-12 New, «W-437JGZ and W-456JGZ (20:50» becomes «W-<new> and W-456JGZ (20:50». Counts: W-437JGZ 0 -> 0, W-<new> 0 -> 4.
- (2) Drop P4L-11: it stays `owner 20:50 Q8`, with the reason "W-437JGZ lacks the parenthesis". `20:50` then ends at 3, not 2.

**F2 (fix in this round; does not block the rest; class).** part9 B17 holds two dated owner citations. The walk missed them because the designer's grep of bare times named only the 25.11 evening times. Both are ambiguous: the archive has a `≈ 01:58` on both 25.11 and 26.11. The second matches W-443JGZ («теперь они опять будут копится у меня на компе?», date 2026-11-26~01:58). New passage: **P4L-49** part9, B17 Sweep. Old: «worktrees no longer pile up on her machine (owner's question 01:58)» New: «worktrees no longer pile up on her machine (owner's question W-443JGZ)» (Old counts 1). The first, «old processes no longer pile up unseen (owner's question 01:58)», answers her first 26.11 01:58 question («Уборщик зависших ожиданий...»). No record holds it (0 hits; control W-443JGZ found). It stays dated with that reason, or the Lead enters it the way W-464JGZ was entered.

**F3 (fix in this round; P4L-34).** The edge says a header names exactly the blocks its card leans on. Since fold round 4, part4b's live text has no 20:56 reliance: TOLD AT ENTRY is in spec-history part4b, and part4b* has 0 hits for `told at entry|AR-10|FR-38`, while the same grep finds `told` in part4b-3. The draft's own For the Lead says that card was archived. Yet part4b.md and part4b-2.md cite W-82 (21:38, retro accepted, B9) 7 times. New: «the owner's words W-181, W-183, W-46 and W-185 (19:20), W-179 (20:50), W-457JGZ (21:22) and W-82 (21:38)». Counts: W-81 0 -> 4, W-82 7 -> 8.

**F4 (does not block; P4L-40).** The five pointers read "(the night answer rule: C4-3 Modes)", but the home never uses that name. Its closed list "C4-1, A1, A2, A7 and A36 each name only their own consequence" also leaves out A3, A26, A28, A37 and C4-12, which point to C4-3 as well. In P4L-40 New, replace «`night`, the one rule the other cards point to (D-58HOU (1)):» with «`night`, the night answer rule every pointing card cites (D-58HOU (1)):», and replace «C4-1, A1, A2, A7 and A36 each name only their own consequence.» with «each card that points here names only its own consequence.»

**F5 (does not block; For the Lead).** The counts were not updated for P4L-46..48. Measured after the apply: `~21:13` 6 -> 0 (the draft says 3); W-436JGZ 0 -> 4 (the draft says 3); W-464JGZ 0 -> 3 (missing from the list); test `passages 44 applied 44` (the draft says 41). The Siblings line "Staying: part6 A26 NOT ONLY WHAT FAILED ... and the G3.1 line ... (no record, Q2)" and the P4L-38 head "~21:13 stays dated here" now describe P4L-46..48. F1..F3 and F6 shift these counts again.

**F6 (does not block; P4L-38, P4L-48).** P4L-48's Old counts 0 at eeec41d and exists only after P4L-38. The apply prints `New not present after all: ['P4L-38']`. Fix: set P4L-38 New to «owner W-456JGZ, W-436JGZ, W-464JGZ» and drop P4L-48. Both 21:13 answers fit the row: approve all, or strike one (W-436JGZ); no expectation from an assumption (W-464JGZ).

**F7 (does not block; disagreement with the ruling that dropped C2).** The ruling's reason was "dated 24.11, the date of the Architect's words it answers". The Lead's own W-464JGZ answers words from the same 24.11 answers in the same 21:13 block, and it is dated 2026-11-25. One block now carries two dates. P4L-12 lists W-436JGZ under "(21:13)". Proposed: date W-436JGZ 2026-11-25~21:13 through a superseding record, or accept the mismatch with a better reason. Executor: Lead.

## Q1: option (a) judged; would (c) break anything
(a) changes no meaning. Each kept consequence matches D-58HOU (1)'s parentheses: A1 and A36 raise no cap; A2 writes no knowledge row and opens no root; A7 never sets `mock_base` by the answer; A5 keeps the language already recorded (C4-1, plus its own `chat-language` move). The full list stands once, in C4-3 Modes. The Architect's open point remains whether "each of the six lines says this" requires the full list.
(c) leaves nothing broken. At eeec41d the five restatements agree with each other and with D-58HOU, and every other card's "(C4-3)" pointer carries D-58HOU inline. What (c) keeps is cost, not a defect: five copies to edit on any change, and C4-3, the card those pointers name, never states "never the person's word". If (c) is taken, P4L-40..45 drop and the test becomes 38 passages (44 - 6; F6 and F2 adjust).

## Seam and class notes
- Dated citations after the apply: the only ones left are part3 C3-8 and part3b C4-13 (x2) `owner 24.11` and frame axis 13 `owner 25.11`. Their reasons (the Lead's rulings) hold. The registry has two 2026-11-24 records, W-435JGZ and W-436JGZ, and neither is answer 3 or a hooks-plan word. Also left: part9 01:58 x2 (F2), plus the dates and the Lead's decision the draft names, which are not citations.
- Superseded ids: W-41, W-43, W-44, W-49 and W-247 each have 0 live hits after the apply. Every pair is cited by its live id.

## Spot-checks
- Every Old of P4L-5..47 was counted across all 18 parts at eeec41d: 1 in its own part, 0 elsewhere. P4L-48 counts 0 (F6).
- 20:50 answers against the registry, whitespace normalised: Q1, Q3, Q6, Q9 match W-451/453/454/456JGZ exactly; Q2 = W-452JGZ «да»; Q7 = W-455JGZ «вариант а» (the same words in W-24/W-127 belong to other questions); Q5 = W-179; Q8 is only partial (F1).
- Header blocks: the plan's 19:20 "Исполнено" lines give 1г (W-46), 1д (W-182), п.10 (W-183), п.9 (W-185) and п.11-12 (W-181) -- this matches P4L-12 and P4L-34.
- The readers claims reproduce: report-reopen draft has `C4-3 Modes` with 11 `C4-3` hits; FACTORY.md has the night line at its line 137.

## Trail
- Read: the draft whole; the scout file; the H2 review N1; archive plan lines 2200-2349 and 3445-3470; registry records W-24, W-41..49, W-81, W-82, W-84, W-179, W-181..185, W-247, W-248, W-381, W-433JGZ..W-438JGZ, W-443JGZ, W-451..458JGZ, W-464JGZ, D-58HOU; the cards' full lines for P4L-40..45; part9 lines 44, 114, 120; part4b* headings, section 5 and the W-id survey.
- Scratch tree /tmp/claude-0/s/162320899550/scratchpad/t-9977JGZ-c1 (git archive eeec41d; owner-words.yaml identical, cmp). `python3 .../apply-7/apply2.py <draft> --write` -> `passages 44 applied 44 bad []`, `New not present after all: ['P4L-38']`, written; `python -B forge/tools/refs.py check` -> `refs: green`.
- Counts after the apply (counter /tmp/claude-0/s/162320899550/scratchpad/t-9977JGZ-c0/counts.py, over the 18 parts): `20:50`=2 `25.11`=3 `24.11`=3 `26.11.2026`=1 `~21:13`=0 `D-58HOU`=46 `no extra rewrite`=1; W-453JGZ 10, W-451JGZ 6, W-456JGZ 6, W-433JGZ 6, W-81 5, W-437JGZ 4, W-436JGZ 4, W-454JGZ 3, W-183 3, W-464JGZ 3, W-452JGZ 2, W-455JGZ 2, W-46 2, W-182/181/185/179/457JGZ/248 1 each, W-438JGZ 4, W-458JGZ 0. Positive control: W-433JGZ counted 4 before the apply, as the draft says.
