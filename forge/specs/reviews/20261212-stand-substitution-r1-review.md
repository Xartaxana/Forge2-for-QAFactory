# Review: stand-substitution spec r1 (fix round t-10191PKP; plan critic re-review t-10195PKP)

Reviewed: forge/specs/20261212-stand-substitution-spec.md at 729e7c12 (r1), the fix diff 3102aa1f -> 729e7c12 (the given st-r1.diff; `git diff 3102aa1f 729e7c12 -- <spec>` is byte-equal to it) against the r0 verdict (forge/specs/reviews/20261212-stand-substitution-review.md, F-1..F-10). Rulings: page-specs-lead-rulings, "Stand-substitution spec" F1-F7 all (a); "Audit wave 2 seams" S1-S4. Target files (stand.md, part3, part3b, part4-2, part8) unchanged 3102aa1f -> 729e7c12 (diff stat names none of them).

## Verdict lines

- F-1 (blocking in r0): fixed -- a2 NEW holds r0's text whole (`the build rule applies within V, and the row's build equals W's current build when W has a measured one (else not counted, "substitute on another build: <b>, <W> current <c>");`); c2 block `probe <U> and <V> (stand.py probe), then run with ...`; p3 `and so is an equal one: ... probe both again at use when the choice was made earlier,`; rows in a4, a5, c4, c5; residual in Direction of error; Checks line and Edges updated; E keys added (each FAILs on HEAD, PASS on the build). Follow-on R-2 (not blocking).
- F-2: fixed -- c1 adds `C4-6 journal kind `stand_substitute`;` (fits A29's amends form `<card> <passage>;`); Edit y1 OLD `` `stand_unknown`, `stand_reset` (A29)) `` hits once in part3b at HEAD (C4-6 Delivers kinds list), NEW lands, +20 B, only that line changes; N1 owns names part3b (one line); Readers and Sizes answered; E key added. Seam note 1.
- F-3: fixed -- c2 OLD/NEW as r0 wrote it (`per check its first such entry in list order, so one work may take several units; ...`); E key added. Follow-on R-1 (not blocking).
- F-4: fixed -- c6 NEW `... with no listed substitute free and `known` at the take stops the target`; E key `"a busy or unknown stand with no listed substitute free and"`; the part8 `gone` key still holds. Form note R-3.
- F-5: fixed -- a6 and section 1 `project differs:` both read `the lease at the take (A29); a source the project's knowledge names (a booking channel) by the performer at use, ... (residual named: a unit booked there and free in the lease is taken)`; E key added.
- F-6: fixed -- a2 `that entry first appears, unchanged, in a revision along the check row's `supersedes` chain whose `seq` precedes the row's start`; E key replaced.
- F-7: fixed -- both RULES lines added in section 1 after the AR-10 line, verbatim; a2 FACTS adds `` `allowed by` naming her answer or the knowledge entry by its words, not a bare id (person text) ``; a4 `Q-3 by its words`; E key extended.
- F-8: fixed -- section 1 Edges ends `a check naming no variant counts on any declared variant (C3-3 K15) and lists none; the page still asks the obstacle kept (residual named).`
- F-9: fixed -- Form `... when both are there, else between the backticks`; my apply script (r0's, extended by y1) reads every pair under it, all OLDs hit once.
- F-10: fixed -- Readers stand.md line ends `part5, part6 A26, part10 -- name stand.md as a page: unchanged.`
- one road (Q12), on the fix diff: fit -- the added steps are one role step (probe both at use, the performer) and data (`substitutes`, the lease); F-5 narrows the code reader to the lease, the booking channel stays the performer's; no language, project or case branch.
- factory node (project differs / free agent): fit -- F-5 corrects the clause in section 1 and a6 alike; free agent unchanged.
- VARIETY (Q10): fit -- W with no measured build: the clause does not apply (the build rule's "an unknown build cannot prove a difference"), no block, no silent default.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the new build comparison reuses the build rule's "current build" (A9 BUILD RULE: `A variant's current build is the measured build of its latest measured row ...`) and its message form (`green on another build: <b>, current <c>`); R-2 (one sentence of the BUILD RULE now reads against it).
- CODE QUALITY: none found: plan gate, no code (the r1 diff adds no tool file).
- tests (Q5): fit_with_fixes -- F-1 rows land in a5 and c5, one per behaviour, no duplicate; F-3's several-units behaviour has no row (R-1).
- class completeness: walked F-1's surface (a reading at a time: busy, down, equal, build) across p3, a2, c2 and the BUILD RULE neighbour (R-2); F-2's neighbours: every list of stand journal kinds (`stand_takeover` grep: part3b, part8 only outside archive; both carry the new kind on the build); F-3's neighbours in c2: the journal row and the block line (R-1).
- probe: none -- plan gate, no code.
- overall line below.

- overall: fit_with_fixes -- all ten r0 findings fixed as written (F-1's blocker closed); witness PASS on the scratch build, negative control FAIL (60 lines) on HEAD, refs green; three non-blocking follow-ons (R-1..R-3), none blocks landing.

## Findings

R-1 (not blocking; fix before landing; F-3 follow-on). Surface: one take, several substitutes. c2 now lets one work take several units for one busy U (CHK-1 lists `stage2`, CHK-2 lists `stage3`), yet the same sentence journals `stand_substitute` {U, V, checks, ...} and the block says `checks <ids> run on <V>`: one V per row. Input: CHK-1 [stage2], CHK-2 [stage3], both free -> the builder has no rule whether one row carries two V (shape break) or two rows are written; no row in c4/c5 pins it. Fix (spec, pair c2 NEW): `journals `stand_substitute` {U, V, checks,` -> `journals one `stand_substitute` per V taken {U, V, its checks,`; c5 NEW adds `two checks listing different free substitutes -> both taken in one hold, one `stand_substitute` each`. Not blocking.

R-2 (not blocking; fix before landing; F-1 follow-on). Surface: build identity, one home. A9's BUILD RULE (part4-2, A9, untouched by any pair) ends `another variant's measured build changes nothing for it.` (hits 1 on HEAD and on the build); a2 now makes W's measured build decide V's row. A builder who takes the BUILD RULE as the one home reads the two as conflicting, and the conflict resolved toward the BUILD RULE brings back F-1's closed-on-a-stale-build error (a5's new row would catch it, hence not blocking). Fix: a pair a8 in A9 (inside N1's owns): OLD `another variant's measured build changes nothing for it.` NEW `another variant's measured build changes nothing for it, save the named variant's for a row run in place of it (SUBSTITUTE RULE).`

R-3 (not blocking). c6 NEW is a single-backtick span that holds `` `known` `` in backticks: under the Form's "else between the backticks" it applies only when read first-to-last backtick (my script did); a Markdown reader splits it in three. Fix: write c6 NEW as a double-backtick span with outer spaces, as a3-a6 do. The only such span in the spec (awk over `^NEW: `/`^OLD: ` single-backtick lines with more than two backticks: c6 alone).

## Seam and class notes

1. S1 widening: y1 writes part3b C4-6's kinds list. The rulings record F4 (a) as "S1 widened by those three lines only"; no ruling line carries y1's one line (the dispatch's note names it). No other item owns C4-6 (S1: item 15 owns C4-7 in part3b; light-security names C4-6 for tool builds, no pair on that line), so no collision. Proposed for the Lead: a rulings line widening S1 by y1; the decision is the Lead's.
2. S3 kept: every OLD hits on HEAD; the definition landing precedes, its builder re-reads.
3. S2 kept: Needs for items 12 and 15 untouched; item 12's How checked untouched (p-pairs outside it, as r0 measured).
4. Stale base: base 729e7c12 is origin/main: no (origin/main 2751d66f; branch ccr-4f606c08-4bu8ql); the five target files are byte-unchanged from 3102aa1f.
5. Draft size: the spec holds r0 and r1 at 41739 B, kept whole by the Lead (cap per draft); the r1 delta is small.

## Spot-checks

- "W's current build" exists: A9 BUILD RULE `A variant's current build is the measured build of its latest measured row by start among the story's runs, probes and evidence` (positive control for F-1's NEW).
- Journal kind lists: `grep -rn stand_takeover --include=*.md` outside logs/archive/reviews: part3b line of C4-6 and part8 A29 only; build: `stand_substitute` in part3b 1, part8 5.
- c6 on the build: the full NEW sentence hits 1 in part8.
- part3b head 297353 -> build 297373 B (+20, as Sizes says); `diff` prints one changed line (C4-6 Delivers).
- Sizes on the build: stand.md 5591 -> 7954 B, part4-2 57349 -> 62992 B, part8 92601 -> 96061 B; CR 0 in all four.

## Trail

- Read: r0 review whole; st-r1.diff whole; rulings "Stand-substitution spec", "Audit wave 2 seams"; witness.py; r0 apply script; A9 BUILD RULE by grep; part8 A29 amends line (built); part3b C4-6 kinds (built).
- `git diff 3102aa1f 729e7c12 -- <spec> | diff - st-r1.diff` -> `SAME_DIFF`; `git diff --stat 3102aa1f 729e7c12`: no target file listed.
- `git archive 729e7c12 | tar -x` into scratchpad/t-10195PKP-1/build and /head; `python3 -I scratchpad/t-10195PKP-1/apply.py <build> <spec>` (r0's script plus y1): p1-p4, a1-a7, c1-c7 `OLD hits 1`; x1 three lines; `applied`; `y1: OLD '`stand_unknown`, `stand_reset` (A29))' hits 1; NEW hits before 0`; `y1 applied`.
- `python3 -I td-1/witness.py <build> forge/specs/20261212-stand-substitution-spec.md` -> `PASS`, exit 0.
- negative control, same witness over /head: exit 1, 60 lines (r0: 53, +7 r1 keys), first `factory/craft/stand.md: missing '(and, when it is not the one a check named, why and on whose word)'`; each r1 key among them (lines 11, 12, 23, 24, 36, 43, 44, 45, 50, 57).
- test-data keys on the build: `witness.py <build> forge/specs/20261211-test-data-page-spec.md stand.md` -> `PASS`, exit 0.
- `python3 -B forge/tools/refs.py --root . check` in the build -> `refs: green`, exit 0.
