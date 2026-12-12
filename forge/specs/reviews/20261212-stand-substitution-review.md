# Review: stand-substitution spec r0 (audit fixes plan item 16; plan critic t-10188PKP)

Reviewed: forge/specs/20261212-stand-substitution-spec.md at 3102aa1f (HEAD now afb9a746; `git diff --stat 3102aa1f HEAD` over the spec and its four target files prints nothing). Rulings: page-specs-lead-rulings, "Stand-substitution spec" F1-F7 all (a).

verdict: blocker -- 1 blocking finding (F-1), 9 non-blocking; failure_class: capability (the draft, not the dispatch)

## Verdict lines

- section 1 (scope, nodes, invariants, variety): fit_with_fixes -- F-1 (equality read only at plan), F-5 (busy source claim), F-7 (two RULES headings unanswered), F-8 (no-variant check)
- B stand.md p1-p4: fit_with_fixes -- each OLD hits once, NEW lands, How checked byte-identical, ASCII/LF; p3 third rule gains F-1's "and so is an equal one"
- B A9 a1-a7: fit_with_fixes -- F-1 (a2 counting), F-5 (a6), F-6 (a2 entry revision); a1, a3, a4, a5, a7 fit
- B A29 c1-c7: fit_with_fixes -- F-1 (c2 block line), F-2 (new journal kind), F-3 (c2 several substitutes), F-4 (c6); c1, c3, c4, c5, c7 fit
- D x1: fit -- three insertions land, E part3 key PASS, refs green
- D needs (items 12, 15, Lead item 18): fit -- written as needs, never pairs (S2)
- E keys: fit -- witness PASS on the build, FAIL (53 lines) on HEAD; F-4's NEW changes one part8 key (named there)
- Readers: fit_with_fixes -- F-10 (part5, part6, part10 card mentions unanswered); stale base now measured (below)
- Sizes: fit -- measured: stand.md 5591 -> 7872 B, part4-2 57349 -> 62354 B, part8 92601 -> 95676 B, part3 157849 -> 157861 B
- Form line: fit_with_fixes -- F-9
- F1 (a): fit -- record + counting + take match audit section 4 rows "lake" and "no way round"; F-1 closes the one gap (equality at use)
- F2 (a): fit -- her word over found practice, account her word only (frame Universality precedence; A10 list (3))
- F3 (a): fit -- prose knowledge entry, copied per check; no key field, no new reader
- F4 (a): fit -- built: three back-links, nothing else in the lines moved
- F5 (a): fit -- premise reproduced: craft-pages.yaml stand `read_when` holds `prepare-stand`, whose text is "prepare the stand and its data, or check that the stand is fit"; item 17 (verify-fix, W-528PKP) stays deferred
- F6 (a): fit -- the Lead's sentence; carrier: the landing round of item 16
- F7 (a): fit -- one road through key `stand` (a3)
- one road (Q12): fit -- three exits only: data (`substitutes` per check, key `stand` variants), one role step (the planner lists, the critic judges), her word (`answer:<qid>`); no language, project or case branch; a stand outside the key is declared first (F7)
- factory node (project differs / free agent): fit -- both answered in section 1, a6/a7, c6/c7; F-5 corrects one project-differs clause
- VARIETY (Q10): fit -- unknown allowance -> no substitute, the busy road as before; unknown substitute state -> not taken; no block, no silent default, no hand-off
- architecture: fit_with_fixes -- AR-27/28, AR-29, AR-10 named; F-1 is the AR-28 direction (an unchecked build passes); twins: producer `run_tests.py`/`evidence.py` flags <-> reader `result_per_obligation` and facts, both named; producer A29 `stand_substitute` <-> registry C4-6 not named (F-2)
- DUPLICATION AND CONSISTENCY: fit -- one home (A9 SUBSTITUTE RULE), A29 and the page cite it; counting reuses the build rule and C3-3's "on another environment" message (part3 C3-3 `result_per_obligation`, quoted); undeclared mirrors C3-3 K8; none found as a second implementation: grep `substitut` over forge/specs and factory
- CODE QUALITY: none found: plan gate, no code (Glob factory/**/*.py|go|yaml: 3 data files)
- tests (Q5): fit -- a5 and c5 give one row per behaviour (listed before/after, no `in_place_of`, no `substitutes`, undeclared, blank obstacle, 64 KB obstacle; take, freed, unknown/busy, mixed group, comparison); expected values from audit section 4 and plan row 16; F-1 adds one row each
- class completeness: the defect surface of F-1 is "a reading at a time" (busy, down, equal); walked: busy (c2, re-read at each take: covered), down (a3, probe at use: covered), equal (not re-read: F-1), build (F-1), account (a2: her word: covered), data (performer's words only: critic, P27); neighbour artifacts: C4-6 kinds (F-2), no-variant checks (F-8)
- probe: none -- plan gate, no code
- seams: S1 kept (only N1's owns plus F4's three lines; every diff line inside A9 lines 30-37 and A29 lines 59-84 of the build); S3 kept (OLDs hit on the tree after the definition landing); item 12's How checked untouched (byte compare True)

## Findings

F-1 (blocks; capability). Surface: equality judged once at plan, never at use. Input: plan at seq 10 probes `stage` and `stage2` (both 4.2.1), CHK-1 lists `stage2`. `stage` is redeployed to 4.2.2 while S-2 holds it. A29 takes `stage2`; green on 4.2.1. a2 COUNTING checks V's own build only ("the build rule applies within V"), so CHK-1 is closed though the build under test, 4.2.2, never ran. The audit asks the build compared before the check, and the spec's "Direction of error" says every missing piece errs open; this one errs closed. Fix (all three pairs):
- a2 OLD: `the build rule applies within V;` NEW: `the build rule applies within V, and the row's build equals W's current build when W has a measured one (else not counted, "substitute on another build: <b>, <W> current <c>");`
- c2 OLD: `listed for them: run with --variant <V> --in-place-of <U> --obstacle "<obstacle>"` NEW: `listed for them: probe <U> and <V> (stand.py probe), then run with --variant <V> --in-place-of <U> --obstacle "<obstacle>"`
- p3 OLD: `A busy or down stand is a reading at a time, not a fact: read it again from its source just before you choose,` NEW: `A busy or down stand is a reading at a time, not a fact, and so is an equal one: read it again from its source just before you choose, probe both again at use when the choice was made earlier,`
- a4/a5 and c4/c5: one row each, "`stage` redeployed after the listing -> not counted, substitute on another build". Residual to name: a performer that skips the probe leaves W's current build at its plan reading.

F-2 (fix before landing, not blocking). A29's new journal kind `stand_substitute` has no row in C4-6's kinds list (part3b C4-6 Delivers, `` `stand_unknown`, `stand_reset` (A29)) ``, hit once), the list that names every A29 kind. Fix, under the F4 form (Lead's word on widening S1 by one line): c1 adds `` C4-6 journal kind `stand_substitute`; `` to A29's amends, and a pair on part3b OLD `` `stand_unknown`, `stand_reset` (A29)) `` NEW `` `stand_unknown`, `stand_reset`, `stand_substitute` (A29)) ``; or a `for Lead:` need.

F-3 (not blocking). c2 "the launch takes V in place of U (the first such entry in list order" is silent when checks of one work list different substitutes (CHK-1 [stage2], CHK-2 [stage3]). OLD: `(the first such entry in list order; all or none, as above, in the same L2 hold)` NEW: `(per check its first such entry in list order, so one work may take several units; all or none, as above, in the same L2 hold)`.

F-4 (not blocking). c6 says a busy stand with a listed substitute does not stop comparison/night, but a listed substitute that is busy or `unknown` is not taken and (b)'s BUSY road stops the target. OLD: `a busy or unknown stand with no listed substitute stops the target` NEW: `` a busy or unknown stand with no listed substitute free and `known` at the take stops the target ``; E part8 key becomes `"a busy or unknown stand with no listed substitute free and"`.

F-5 (not blocking). a6 and section 1 "where a stand's busy state is read -> the source the project's knowledge names ..., else the lease (A29)": the A29 take reads only the lease; no code reads that source. OLD (a6): `where a stand's busy state is read -> the source the project's knowledge names, else the lease (A29);` NEW: `` where a stand's busy state is read -> the lease at the take (A29); a source the project's knowledge names (a booking channel) by the performer at use, as the `stand` page says (residual named: a unit booked there and free in the lease is taken); ``. Same words in section 1 `project differs:`.

F-6 (not blocking; errs open). a2 "that entry's revision precedes the row's start (`seq`)": an entry lives inside a `checks` row; a later `revise` of that row for another reason gives the entry a later `seq`, so a green run after the first listing reads "substitute named after the run". OLD: `` and that entry's revision precedes the row's start (`seq`) `` NEW: `` and that entry first appears, unchanged, in a revision along the check row's `supersedes` chain whose `seq` precedes the row's start ``.

F-7 (not blocking). Edge "RULES headings touched answered": section 1 answers Minimal code, Refusals and doors, Identity and evidence, Universality, One action one way, Continuity; two touched headings are not answered. Fix: after OLD `- AR-10 told at entry -> the take's block line tells the performer the flags to use (c2).` add NEW lines `` - RULES Text shown to a person -> the facts line is person text: `allowed by` names her answer or the knowledge entry by its words, not a bare id. `` and `` - RULES Contracts between code and roles -> `substitutes` is emitted by the planner's own `record.py add|revise` of `checks`; `--obstacle` by the performer's own run. `` The a2 FACTS wording follows the first line.

F-8 (not blocking; class neighbour). a2 lets only "a check ... that names a `variant`" list substitutes; A29 takes `default` for a check naming none, and C3-3 K15 (CHK-4) counts it on any declared variant. So a busy `default` never gets a substitute take, and a run elsewhere counts with no obstacle kept. Fix: name it in section 1 Edges: `a check naming no variant counts on any declared variant (C3-3 K15) and lists none; the page still asks the obstacle kept (residual named)`.

F-9 (not blocking). Form line "text between the outer spaces of a double-backtick span": a1-a5 and c1-c4 use double-backtick spans with no outer spaces; a builder applying the stated form fails (measured: my first apply script refused a1 NEW). OLD: `text between the outer spaces of a double-backtick span` NEW: `text between the outer spaces of a double-backtick span when both are there, else between the backticks`.

F-10 (not blocking). Readers: part5 (C2-4 page list), part6 A26 ("C2-4 `exploration.md`, `stand.md`: the rules of STAGE 2 ... `(amend:A26)`") and part10 (E5 craft-set worlds) name stand.md; none answered. They name the page, they do not quote changed text: add `part5, part6 A26, part10 -- name stand.md as a page: unchanged`.

## Seam and class notes

- Stale base: base 3102aa1f is origin/main: no (branch ccr-4f606c08-4bu8ql; afb9a746 has the same five files).
- Universality scanner on the build: "not judged here: python 3.13, basis 3.12" (same on HEAD); CI judges it.
- Sibling: item 17 (bug.md verify-fix, W-528PKP) deferred; F5 (a) leaves the stand row's `read_when` as is.

## Spot-checks

- OLD hits: all 18 pairs hit once on 3102aa1f (apply script, below).
- "on another environment" exists: part3 C3-3 `result_per_obligation`: `"<green or red> on another environment: <v>, check names <w>"`.
- C4-4 amended by names A9: part3b C4-4 `amended by: A9, A25, A27, A29, A35, C4-11`.
- `knowledge:<entry id>` form: part3 C3-1 line `about` (row id, stage, `knowledge:<key>`, `knowledge:<entry id>` ...).
- C3-1 `revise <id> --batch` (new row, `supersedes: <id>`) exists (F-6's chain).
- `stand_reset` (A29)) hits once in part3b (F-2's OLD); positive control of the readers grep: test-data.md found.
- Factory readers of stand.md: 5 pages + craft-pages.yaml (spec: 7 less owner-words.yaml = 6).

## Trail

- Read: the spec whole; stand.md whole; witness.py; rulings sections "Stand-substitution spec", "Audit wave 2 seams"; audit section 4; plan row 16 and actions row; built A9 (part4-2 lines 26-39) and A29 (part8 lines 57-86); part3 C3-1, C3-3 by grep; part3b C4-4, C4-6 by grep; RULES headings and three sections.
- `git archive 3102aa1f | tar -x -C scratchpad/t-10188PKP-1`; `python3 -I scratchpad/t-10188PKP-apply.py t-10188PKP-1 <spec>`: p1-p4, a1-a7, c1-c7 "OLD hits 1"; x1 three lines; "applied".
- `python3 -I td-1/witness.py t-10188PKP-1 <spec>`: `PASS`, exit 0.
- test-data keys: `python3 -I td-1/witness.py t-10188PKP-1 forge/specs/20261211-test-data-page-spec.md stand.md`: `PASS`, exit 0.
- negative control: the same witness over the repo at HEAD: 53 lines, first `factory/craft/stand.md: missing '(and, when it is not the one a check named, why and on whose word)'`.
- stand.md on the build: non-ASCII 0, CR 0; `diff -u` hunks `@@ -1,14 +1,17 @@`, `@@ -34,3 +37,8 @@`; How checked byte-identical: True.
- `python3 -B forge/tools/refs.py --root . check` on the build: `refs: green`, exit 0 (HEAD: `refs: green`).
- diff lines: part3 6, part4-2 14 (lines 30-31, 33-37), part8 14 (59, 63, 69, 80, 82-84).
