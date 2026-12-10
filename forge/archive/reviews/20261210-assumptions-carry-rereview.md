# Plan re-review t-10059PKP: assumptions carry draft r1 (fix round t-10058PKP, commit 5bba4f1)

critic: t-10059PKP. Gate: plan (draft not applied). The first review is t-10057PKP, of commit 23fa429, with 12 findings. Decisions that stand: D-63PKP (F-1..F-4 all (a), read with `words.py show`), W-489PKP, W-490PKP, W-491PKP, W-456JGZ, W-464JGZ, and the Architect's answer to finding 10. Only what r1 changed is judged here.

## Verdict lines
- findings of t-10057PKP: fit -- all 12 closed (list below).
- OLD texts: fit -- I recounted all 31 OLD blocks with a script. Each occurs exactly once in its named file (trail T1). The two adjacent C3-8 Delivers OLDs (`person_word`/`common_logic` and `other`) do not overlap.
- item 2 (ASSUME OR ASK, r1 sentence): fit_with_fixes -- the sentence claims more than X6 checks, and it uses a different state name from G3.C/G4.C (finding N2).
- item 5 (correction, r1): fit -- `explicit_requirement` on the answer-sourced REQ. C3-8 Delivers puts no `needs` on that kind (part3 Delivers line). A26's accepting-option list does not include `fixes`, so `person_word` was impossible here.
- item 7 (measure, r1): fit_with_fixes -- the earlier-run base does not pin the truth version (finding N1). The acceptance exception and FACTORY item 11 match W-490PKP and D-63PKP F-4.
- tests (Q5): fit -- K35 and the A5 correction row are cut. K34 is cut down to its G6.P half and does not duplicate K15. The C3-1 test line gains its row. Behaviour still checked: the facts side by C3-5 K15 (ASM-2 `corrected` with REQ-9). The code side (`fixes` revises nothing; the stop is asked again) by the existing V4 and A26 rows, as the first review said.
- one road (Q12): fit -- the corrected value now has one form: a requirement row with an `explicit_requirement` expectation, like any requirement. No language, project or case reaches a shared mechanism outside its exits.
- factory node (project differs / free agent): fit -- every card r1 touched still carries both answers. Item 7's FACTORY sentence is words only.
- VARIETY: fit -- the new axis 13 line (`no earlier run`, never a zero) matches frame axis 13 ("first story without onboarding"). No silent default and no block.
- DUPLICATION AND CONSISTENCY: finding N2 (one state, two names: "unshown" vs "not written as one"). Otherwise none found. Grepped: `common_logic` over the spec files (kept only inside the C3-8 spans r1 replaces, plus A26 F73), `explicit_requirement` (C3-8 Delivers only), `human_count` and draft-local ids in NEW texts (none).
- CODE QUALITY: none found -- plan gate, no code.
- edges: fit_with_fixes -- (1) first-review findings not closed: none. (2) A new contradiction from the fix: N2. (3) An autotest reachable on an unconfirmed assumption: none -- I walked the `other`/X6 path, an unshown or revised row, a waived G3.P, rows shown at G6.P, and an expectation from a beyond/proposed-test finding (A26 guard: `none` or `person_word` only). (4) A corrected value lost: no (an `explicit_requirement` on the REQ). Doubled: no ("never revised with her value"; K15 counts 6 = 2+1+1+2).
- class completeness: walked A5 (Agent's assumptions, edges, free agent), A26 (QUESTIONS, amends line, NOT ONLY WHAT FAILED, K26/K34, test line, F73, the exit guard on `person_word`/`other`), C3-1 (kind, test line), C3-5 (facts, Order after G6.P with its X5 rewrite, K15), C3-8 (Delivers, `other`, edges), C4-7 (Acceptance, Compared), the frame X6 row, frame axis 13, and FACTORY.md item 11 (section 15) and section 9. Sibling left: the FACTORY section 9 twin of N1, fixed in N1's words.
- probe: none -- plan gate, no new behaviour in a tree.
- verdict: fit_with_fixes, 0 blocking findings, 2 to fix before apply (N1, N2).

## The 12 findings of t-10057PKP
1. closed -- C3-8 edges NEW and A5 NEW: "the new expectation rests on the requirement her answer wrote (kind `explicit_requirement` ...)". No approve answer is needed.
2. closed -- ASSUME OR ASK gains the common-logic sentence. G3.C and G4.C NEW gain "an expectation whose ground is an assumption not written as one". C3-8 `other` NEW cites the rule. (The wording residual is N2, a new finding.)
3. closed -- the acceptance NEW excepts the human count. `human_count` no longer appears in any NEW.
4. closed -- the facts name the stop by A26 SHOWN AT THE NEXT STOP, "(never G5.P)". This matches A26's own list.
5. closed -- K34 now reads "no expectation upgraded, no test written, no facts rewrite; the approve answer id is the record's confirmation". C3-5 Order rewrites facts after G6.P only on an X5 delivery debt, which is not this fixture's case.
6. closed -- an OLD/NEW sits at the FACTORY anchor, counted once. It is line 352 of section 15, inside list item 11 «Польза оправдывает стоимость», not section 11.
7. closed -- one composed amends-line NEW. The "questions about assumptions" wording (designer section 4) is accepted: G3.C now holds more than three questions.
8. closed -- the A5 row and K35 are cut, and K34 is reduced. The A26 test line names K34. K26 stays.
9. closed -- A5 NEW: "never revised with her value (her value lives only in the requirement)".
10. closed -- the Architect's decision is applied: two bases, and `no earlier run` when there is none. The human count is shown beside and is not a row. (The truth-version gap is N1, a new finding.)
11. closed -- C3-8 Delivers is one composed OLD/NEW with the F73 `person_word` clause, and `common_logic` is removed.
12. closed -- "F-1", "(F-3)" and "(item 5)" are gone from the NEW texts. "D-63PKP F-2" resolves because D-63PKP's text names "F-2 (a)". The C3-1 test line has the `common_logic` row.
S1 (seam note): applied in the G3.C NEW.

## Findings of the fix itself
N1. Non-blocking (fix before apply), item 7 C4-7 NEW and FACTORY section 9 NEW: the earlier-run base. Scenario: the factory's earlier MyBooks run was judged against `truth.yaml` `v2026-11-05-owner`, and the current run against `v2026-11-25-hand` (part2 C0-2 names both versions; K2 "24 cards per version"). The before/after `missed` cells then count different cards. That is a comparison across two metrics (CLAUDE.md: a comparison stays inside one metric). Also, with several earlier runs, "earlier run" names none of them. Smallest fix, in C4-7 NEW, replace `the factory's own earlier run on the same project and story (before and after: her "become fewer"); when no earlier run exists` with `the factory's latest earlier run on the same project and story judged against the same \`truth.yaml\` version (before and after: her "become fewer"); when no such run exists`. In FACTORY section 9 NEW, replace `против прошлого прогона фабрики на том же проекте и истории` with `против прошлого прогона фабрики на том же проекте, истории и версии ключа`. The variety axis 13 line can stay as it is.
N2. Non-blocking (fix before apply), item 2, the A26 QUESTIONS NEW last sentence. The wording came in with r1 and is the first review's own suggested text. "an `other` (or any kind) whose ground is common logic is not accepted at X6" claims more than X6 checks: the frame X6 row covers only `expectations.kind: other` (and reasons, red causes, rungs). "returned ... as an unshown assumption" names a legitimate state: a written row not yet shown, which A26 SHOWN AT THE NEXT STOP keeps at `none`. The G3.C and G4.C lines that do the returning say "not written as one". A critic reading "unshown" could return a correctly written, not-yet-shown row. Smallest fix: replace `an \`other\` (or any kind) whose ground is common logic is not accepted at X6 and is returned at G3.C/G4.C as an unshown assumption` with `an \`other\` whose ground is common logic is not accepted at X6, and an expectation of any kind whose ground is common logic is returned at G3.C/G4.C as an unwritten assumption`. In the section 1 checks table, replace `an \`other\` (any kind) reason whose ground is common logic is not accepted` with `an \`other\` reason whose ground is common logic is not accepted`.

## Seam and class notes
- The C3-5 Order X5 rewrite after G6.P recomputes facts. A G6.P-shown row then reads `confirmed` under the facts' own rule ("live at an `approved` answer of that stop"). This agrees with the report's "confirmed if you approve this report". No finding.
- The C4-7 NEW states the human-count exception twice (in the acceptance parenthesis and at the end of the measure sentence). The two agree, so this is style and not a finding.

## Spot-checks
- D-63PKP read whole (`words.py show`): F-2 "an expectation still rests only on her answer". The corrected value's `explicit_requirement` rests on a REQ whose `source` is her answer, so the two agree.
- A26 exit guard (part6): `person_word` needs an accepting option (`approved`, `should_be_so`, `bug`, `write`, `is_requirement`), and `fixes` is not one. This confirms why finding 1's fix had to be `explicit_requirement`.
- Frame X6 row: "`other` (reason, red cause, expectation kind, rung) provisional until accepted (`reason_verdicts`)". This is the carrier of N2.
- `common_logic` over the spec files: part3 lines 218 and 222 (both inside the r1-replaced spans) and part6 A26 lines 40 and 199 (F73 history). Positive control of the same grep: `explicit_requirement` 1 hit in part3.
- NEW-text scan for `F-\d`, `(item`, `item \d`, `K35`, `human_count`: only "D-63PKP F-2" (it resolves). Positive control: the same scan hit `findings` in the G4.C NEW.
- "product-stage one shown" in the A26 test line was already in 23fa429 and is untouched by the fix, so it is not re-reviewed (non-goal).

## Trail
- T1 `scratchpad/t-10059PKP-1/count.py` parses every OLD of the r1 draft (backtick-unescaped) and counts it in frame, part3, part3b, part4, part6 and FACTORY.md. Output: 31 OLDs, each `{file: 1}` in its named file. The draft is 42675 bytes (`wc -c`).
- `git diff --word-diff 23fa429 5bba4f1` on the draft (trimmed); `git show 23fa429:<draft>` grep for K34/K35/product-stage/What we check.
- Windows read: review t-10057PKP whole; draft r1 whole; frame X6 row and variety walk axes 1-13; part3 C3-5 Order (line 141), C3-8 Delivers/edges (lines 218, 222); part6 A26 lines 40, 45-48; part2 C0-2 truth versions; FACTORY.md headings and item 11 (line 352).
- `python -B forge/tools/refs.py check`: `refs: green`, exit 0 (run before writing).
- `git status --porcelain` before writing: only ` M logs/journal/a7f77d62-...jsonl` (the Lead's journal, not mine). I changed no git state.
