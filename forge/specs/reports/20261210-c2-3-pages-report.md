# C2-3 pages report (task t-10066PKP, builder)

Pages written: factory/craft/check-selection.md, levels.md, automate.md, regression.md. Nonblank lines (`grep -c . <file>`): 95, 20, 36, 17. Code lines of the card: 0 (text only); estimate: none.

## Per page
- check-selection: DONE. Ground the change (A8 rules, W-216, W-220, A31 L16/L17), hypothesis/impact/depth (refs:A8, slices:A23, refs:D4, refs:A12), expected-result rules (A32 L4, A31 L13/L14, A15 ladder, A26 proposed test), techniques (A32 L1 13 bullets + preamble), where bugs hide (A32 L2 14 + A26 L41 15 merged, L43 walks), reuse/norms/disagreement (A32 L6, L10, L13), A29 pointer, self-check (A32 L17, A33 L17).
- levels: DONE (refs:A11, slices:A6, slices:A24, slices:D1; K5 adoption question).
- automate: DONE (refs:A9, refs:A10, refs:A14; A7 mocks; A26 no test before answer; OB-2 no-test-base rule W-126; the contributing-rule permission ask).
- regression: DONE (P24; A32 L10 radius). A25 (replay) deferred: no rule.
- Tests for C2-6 K6 (seeded tasks): NOT DONE by design (C2-6 not built).

## Index rows to hand to the C2-1 writer (id | file | title | stages | statements | critic_criteria)
- check-selection | factory/craft/check-selection.md | Choosing checks: ground the change, a hypothesis per check, techniques, reuse | empty until C3-2 | refs:A8, A12, A15, D4; slices:A23 | suggested: every proposed-test row of "Questions to the team" has a live expectation from it (A26); the author's choice judged: extend vs new, merge vs parametrise, declared deviations (A32 L16)
- levels | factory/craft/levels.md | Levels: check at the lowest level where the behaviour shows | empty | refs:A11; slices:A6, A24, D1 | suggested: a high rung names its risk; the project's level word mapped to a rung
- automate | factory/craft/automate.md | Automate: what earns test code, how many tests, mocks, where tests go | empty | refs:A9, A10, A14 | suggested: each substituted side names a mock under a base and a source (G4.6)
- regression | factory/craft/regression.md | Regression: find it and hand it over | empty | none (P24) | suggested: list holds only existing tests, one command, needs per item
- seeded_set for all four: none yet -- C2-6 not built.

## Questions (each: the rule left out is named)
1. Map conflict, K1 "each id in exactly one page": slices:A23 is on check-selection and also named by the regression row ("states the regression clauses of slices:A20, A23"); slices:A20 is on test-code (C2-4) and on the regression row. I put slices:A23 only on check-selection and wrote the regression clauses of A20/A23 on regression with the tag (P24), no slices token. Recommend: the map says so explicitly (regression carries no slices id).
2. Does pages_check accept a rule tagged only `(P24)` or with no tag (environment per check W-402JGZ, free request, A26 proposed-test is tagged)? Rules with no map id exist by the card (environment, free request, OB-2 no-test-base, mocks tagged A7). Recommend: tag grammar allows `P<n>` and untagged rules named in the card.
3. `impact` (refs:D4): C3-1 gives no enum for `impact` nor home for the damage-class list. The page defines impact as a risk word (low, moderate, severe, unknown, from risk-policy) and points to the damage class "in the factory's data" without listing it. Recommend: name the damage-class list's data file in C3-1; then the page cites it.
4. K5 risk: levels.md describes five execution boundaries in words (isolated code ... user path) with no rung names; this may read as a level list. Recommend: critic confirms; if not wanted, drop the sentence and keep only the boundary rule.
5. Dropped readings: automation-candidacy "Budget -- computed" (sizing cap) not carried (card edge, plan B5); the source's anti-patterns (visible, title, URL, first record) belong to refs:A13 = test-code (C2-4), not here; automation-candidacy impact-class-sets-priority and risk-policy `impact` merged by refs:D4 into one definition; "never raise a question once it is raised" (A32 L1) not carried (A31 L19 home); "regression recommendation only" repeated in four sources stated once (regression); dimension 6 and PA-104/PA-106/PA-112/PA-119 left to their homes (A32 L17 exceptions).
6. Siblings' rules named, not written here: the reuse ladder detail and anti-patterns (test-code, refs:A13); shared mutable resource rule (stand, A29; only a pointer here); level changed at tests is a declared deviation (test-code, A32 L15); case-defect return (test-case, A32 L6 second half); A33 L17 "mocked away" (carried in the self-check here, as A33 L17 sends it to check-selection).
7. Not done: "the default forms C3-5 places on the page" (C2-1 Examples clause): no C3-5 form for these four pages is stated in my given basket, so Examples hold worked pairs only.

## Witness (script attached; not committed; keys quoted from the card map before the run)
Script: /tmp/claude-0/s/677096537136/scratchpad/t-10066PKP-1/witness.py (full text below).
```
import re, sys, shutil, tempfile, os
pages = ["check-selection", "levels", "automate", "regression"]
HEAD = ["Outcome", "Craft", "How checked", "Examples", "Seeded tasks"]
IDS = {
 "check-selection": ["refs:A8", "refs:A12", "refs:A15", "slices:A23", "refs:D4"],
 "levels": ["refs:A11", "slices:A6", "slices:A24", "slices:D1"],
 "automate": ["refs:A9", "refs:A10", "refs:A14"],
 "regression": [],
}
def run(d):
    bad = 0
    txt = {}
    for p in pages:
        t = open(os.path.join(d, p + ".md"), encoding="utf-8").read()
        txt[p] = t
        heads = re.findall(r"^## (.+?)\s*$", t, re.M)
        ok = heads == HEAD
        cyr = [c for c in t if 0x400 <= ord(c) <= 0x4FF]
        print(f"{p}: headings={'ok' if ok else 'BAD ' + str(heads)} cyrillic={len(cyr)}")
        bad += (not ok) + len(cyr)
    for p, ids in IDS.items():
        for i in ids:
            rx = re.compile(r"(?<![\w:])" + re.escape(i) + r"(?!\w)", re.I)
            where = [q for q in pages if rx.search(txt[q])]
            ok = where == [p]
            print(f"  {i}: found in {where} expected [{p}] {'ok' if ok else 'BAD'}")
            bad += (not ok)
    return bad
d = sys.argv[1]
b = run(d)
print("RESULT", "FAIL" if b else "PASS")
sys.exit(1 if b else 0)
```
Run on the pages: all four `headings=ok cyrillic=0`; the 12 ids each found in exactly its page; `RESULT PASS`, exit 0.
Negative control (temp copy, `## Examples` line removed from levels.md): `RESULT FAIL` (levels reported BAD headings), exit 1.
`python -B forge/tools/refs.py check` -> `refs: green`.

## Other lines
- factory/RULES.md pass: read whole before the first edit; not re-read as a second file read before the report (its text stays in context). Sections touched: Universality (forms are defaults: stated in each Outcome; project differs/free agent in the card), Continuity (null outcome: "no regression" with reason), Delivery (a discrepancy road), Text a factory run reads (terse). No code.
- dispatch check: (1) claims: files absent before work (holds, factory/craft did not exist), map rows and amending cards read as named (holds); (2) fit: conflict -- the map names slices:A23 and slices:A20 in two rows (question 1); (3) outside owns: none; (4) mechanism: none printed, none touched.
- similar: grep -c "Generated by pages_check" factory/craft/*.md -> 4, each identical by the Lead's ruling; n/a for code (text-only change: similar: n/a -- no code). Positive control: the same grep finds the line in all four files.
- friction: n/a -- no tool a role calls.
- carry: C2-3 -> skipped by the dispatch (themes carried into A31-A33); the rows PA-398, 443, 114, 326, 153, 152, 417-445 and 26/437 (A32 L13) landed as page rules on check-selection/regression/automate as listed above.
- Read beyond the basket: the source files qa-test-strategist.md, qa-case-designer.md, qa-case-critic.md (agents/), automation-candidacy.md, risk-policy.md, coverage-design.md, tester-manifesto.md, test-code-patterns.md, package-agents ledger sheets (PA rows), PRINCIPLES.md P16-P28, words W-126/216/220/314/402JGZ/495PKP, spec part3 for levels. Source commit b2f70ac5e is not in the local source repo; the working files were read (E4 says 0 diff).
- Loops/processes left running: none.
