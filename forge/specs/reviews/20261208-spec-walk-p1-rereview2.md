# Re-review 2 t-9601: spec walk phase 1 drafts after fix rounds 3-4 (critic, 08.12.2026)

Object: fix diff `8dd7168..7f91769` (seams file and the three drafts, +60 -44), checked against re-reviews t-9598 (p1a), t-9599 (p1b) and t-9600 (p1c). I read beyond the diff only where a seam needed it.

## Verdict lines

- phase 1 drafts: blocker -- 1 blocking finding (R1); failure_class: spec (S1's outward test reads only result destinations). R2-R9 are fix before apply; R10 and R11 are non-blocking.
- re-review findings: 17 checked. 11 fixed, 5 partly fixed (residues R2, R3, R5-R8), 1 not fixed in its carrier (R4).
- seams: S1-S4 are written two ways (R1-R7); S5-S12 agree.
- new refusal / fixed template / size limit / right from found text: fit. K4's and C33's refusals are gone. K-places' refusal comes from S2 and has a door. 65536 is S11's limit. No right is taken from found text.
- stop waivable against decision 1: blocker -- R1.
- one road: fit_with_fixes -- the outward test reads the same in 6 places; p1a 3.4 keeps an older seventh text (R2).
- VARIETY: fit_with_fixes -- an unknown target is read as outward (K4, S1); the `source_must_be` column has no value for the place rule (R7).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R2, R3, R5 and R6 are second texts of a seam. Grepped: `outward: true`, `no C3-7 row`, `except D1|always also|besides .passes`, `critic_findings|reason_verdicts|receipt`, `exit_check`, `F780|10FC00|surrogateescape`, `fork Q`.
- CODE QUALITY: none found: spec text only.
- tests: fit_with_fixes -- R7, R8.
- old quotes added by the fix round: fit -- each of p1a 3.5b's 3 quotes occurs exactly once in the frame file (control: "passes" occurs 15 times).
- sizes: fit -- p1a 39741, p1b 39186, p1c 39682 bytes (`wc -c`).
- class completeness: S1 -- every outward-test text (p1a 1.3, 3.3, 3.4; p1b 2.3, C4-1; p1c F15, C9, K6; seams) checked against decision 1 and frame 2e's outward lists. S4 -- every "door" sentence N2 listed. S3 -- every list of gated writers (frame 2a, p1c C7). S2 -- every `docs_place` readers line. Stale fork notes in all three drafts.
- probe: none -- this is a spec-draft gate; there is no code and no runner with `--root`.

## Re-review findings, one line each

- p1a N1: partly fixed -- p1a 3.3, p1b 2.3 note and C4-1, p1c F15, C9, K6 and S1 read `accept_target` or a `delivery` row. Still open: p1a 3.4 (R2) and the MR case (R1).
- p1a N2: partly fixed -- fixed in the frame 2c `door` field and frame 3 header (p1a 3.5b), and in p1c F3 and C35. Not fixed: part 3 C3-3 Delivers and its table header (R3).
- p1a N3: fixed -- K4 now reads "read as `outward: true` (asked, X5) and named by W1". `refused at load` -> 0 hits.
- p1a N4: fixed -- p1c C15 hashes the file at the check; S5 is refined.
- p1a N5: fixed -- frame 2a gets the gate (p1a 3.5b). p1c C7 is a second list that leaves it out (R5).
- p1a N6: fixed -- in the p1b row and in S2. p1b section 9 still names the old reader (R6).
- p1a N7: not fixed in carrier -- S3 adds `receipt`, but p1c C33 (the C3-1 text, by S3's writes column) lacks it (R4).
- p1a N8: fixed -- S7 and p1c C38 print the default form's path.
- p1b N1: fixed -- the 2.3 note and C4-1 carry refined S1 (but see R1).
- p1b N2: partly fixed -- the rows, note, 2.1, the A10 line, universality, project differs and A10 (3) follow S2. Still open: the column definition, and the K row and edge sit in the log (R7).
- p1b N3: partly fixed -- the CLI bullet and project differs are fixed; the 2.3 edges line and the test row are not (R8).
- p1c N1: fixed -- C4 carries S11's range. `10FC00` -> 0 hits (control: same grep at 8dd7168 -> 1). Q1 and section 0 item 1 are gone.
- p1c N2: fixed -- C15 is D1's text, and K12 now agrees with it.
- p1c N3: fixed -- C33 and sections 1 and 8 say `sha256: none`, a D1 debt.
- p1c N4: fixed -- in S11 and C4; one point is still open (R9).
- p1c N5: fixed -- item 2 dropped.
- p1c N6: fixed -- p1b's rows follow S2 (the column is R7).

## Seams S1-S12

- S1: two ways -- R1, R2.
- S2: two ways -- R6, R7.
- S3: two ways -- R4, R5.
- S4: two ways -- R3.
- S5: agrees (p1c C15, C34, C35, third question of `exit_check.py`).
- S6: not in the fix diff; it matched at the re-reviews.
- S7: agrees (p1c C38 = p1a 3.3 deps).
- S8: agrees (p1b `accept_target` readers = p1a 3.4 = S8).
- S9, S10, S12: unchanged and matching (p1b A8, A9, A10 (3), the RULES producer line; p1c section 5).
- S11: agrees (p1c C4; p1b's CLI bullet points to C3-1); R9 is open.

## New findings

R1. BLOCKING (decision 1; S1, carried by p1a 3.3, p1b 2.3 and C4-1, p1c F15, C9, K6). Decision 1 says: "Если стори пишет наружу (MR, трекер, любая чужая система) — остановка перед этим стоит всегда". Frame G6.P is "before MR and any outward write", and frame 2e counts "tracker, case manager, MR, push" as outward. S1 reads only `accept_target` (per result kind: cases, bugs, report) and `delivery` rows (one per result). An MR or push of test code is neither. The seams file has no hit for `MR|push|publication` (control: `outward` hits S1). Input: a found branch/MR practice says tests go up as an MR, `accept_target` is absent (`md`), and `stops_waived: [G6.P]` comes from `answer:Q-3`. Then G6.P is skipped and the push asks X5 alone, which is the first case decision 1 names. Smallest fix (the Lead, S1): add "...or the story plans any write frame 2e counts outward (MR, push, publication: the test plan's 'Where tests go', a found practice or the person's word); unknown -> asked". The six carriers take the clause, and K6 gains an MR row.

R2. Fix before apply (S1, p1a 3.4 Readers). It still reads "`run_stage.py` (a waived G6.P is still asked in a story with an `outward: true` delivery, C4-1 amend by p1b)". Smallest fix: "(S1's outward test: `accept_target` or a `delivery` row naming an `outward: true` or unknown target; C4-1 amend by p1b)".

R3. Fix before apply (S4). Part 3 C3-3 Delivers keeps "door always also a `passes` row, frame 2c", and its table header keeps "door (besides `passes`)". `door always also` -> 0 hits in the drafts (control: part 3 -> 1). S4 says the C3-3 door text says "except D1", but only the C35 cell does. Smallest fix: a p1c passage writing "door always also a `passes` row except D1, frame 2c" and the header "door (besides `passes`; D1 none)".

R4. Fix before apply (S3; p1a N7). p1c C33 has no `receipt` (`receipt`: p1c 0 hits, p1a 3). The C3-1 text then gives a tracker delivery no place for its receipt, and "what went where" is lost. Smallest fix: C33 adds "a target outside the roots: `receipt` in place of `path`, no `sha256` (S3)".

R5. Fix before apply (S3 writer gate, p1c C7). C7 reads "third question: `record.py` -- ... for `passes`, `probes`, `reason_verdicts`, a gate on writers". It lacks `critic_findings` round rows (`critic_findings`: p1c 0 hits, p1a 3). Smallest fix: add them to C7.

R6. Fix before apply (S2, p1b section 9). It still reads "`exit_check.py` changes (X7 p1c's; `docs_place` for D1, G6.1, p1a)". Smallest fix: "(X7 p1c's; D1 reads the `delivery` row's `path`, p1a)".

R7. Fix before apply (S2; p1b N2). (a) The 2.3 column still reads "`source_must_be` (`any` | `person`, A10)". The place rows hold a third, conditional value, and A10's check has no data form for it. (b) "K-places" and the place edge exist only in the "Fix round 3" log: 2.3 keys stop at K10, and 2.3 edges has no place edge, so the applier never sees them. Smallest fix: give the column a value (e.g. `person_outside_roots`) that A10 reads; move the row into 2.3 as K11 with its edge; change A27 to "K1-K11".

R8. Fix before apply (S11; p1b N3). The 2.3 edges line keeps "a key value or entry text over 65536 bytes or not UTF-8 -> kept as `.bin`". The `test:` row keeps "kept as `.bin` or refused", an expected value with no source. The `--source` battery row exists only in the log. Smallest fix: the edges line gets "any scalar (key value, entry text, verbatim source words, link)"; the test row gets "kept as `.bin`; empty refused", with `--source` and `--link` in its battery.

R9. Fix before apply (S11, p1c C4). "kept whole as one `.bin`, each of its rows linking it" does not say what the rows' scalars hold. If the mapping restores them, the collision scalar changes silently: N4 again. Smallest fix: "each scalar of those rows holds `bytes: <path> sha256:<h>` of that `.bin`, none restored".

R10. Non-blocking (stale notes). p1a 1.3 still says "(only via `critic.py`; fork Q2)". p1a section 9 still says "S3 places `doc_sha256` on a round row a no-finding round lacks (fork Q2)". The p1b "Forks" heading is empty. Smallest fix: cite S3, drop the section 9 item, and write "none open".

R11. Non-blocking (p1c F3). In "passes any gate (`passes`) except D1, whose door is the critic's read ... (frame 2c), never the launching model's", the "never" now attaches to D1. Smallest fix: "a person's word, never the launching model's, passes any gate (`passes`) except D1 (...)".

## Spot-checks

- p1a 3.5b old quotes, `str.count` on the frame file: the `door` field 1, "Every door includes the person's word." 1, the `reason_verdicts` clause 1. Part 3: 0 each.
- Frame 2a writer bullet read whole: the new clause inherits "a performer's `add` there: refused, door a question row", so the new gate has a door.
- p1a D1 ranges over `target: person` rows, so R4 starves no gate.
- S11 premise re-run (`python3 -I`, PyYAML, scratchpad `t-9601-1`): `caf\xe9` -> `'caf'` -> `b'caf\xe9'`, True. Unmapped input -> `ReaderError`. Control `- a: ok` -> `[{'a': 'ok'}]`.

## Trail

- Read: the fix diff whole; the three re-reviews; frame line 99, rows G6.P and D1; part 3 lines 64 and 66; p1b 2.3 lines 79 and 125-127, and section 9; p1a and p1c at the seam hits; plan decision 1.
- Commands: `git rev-parse --short HEAD` -> 7f91769; `git diff --stat` -> +60 -44; the `grep -c -i` counts above; the old-quote count; the PyYAML re-run; `wc -c`.
