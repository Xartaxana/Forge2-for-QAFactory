# Critic review: test-case page spec r0 (t-10154PKP)

Reviewed: forge/specs/20261211-test-case-page-spec.md (t-10150PKP r0), judged under the Lead's rulings forge/specs/20261212-page-specs-lead-rulings.md (R1-R4; F1-F4, F6-F8 (a), F5 by R1). Base: HEAD 0a5ce526; `git merge-base --is-ancestor origin/main HEAD` exit 0 (origin/main b4b75cff is an ancestor: yes). The spec, craft-pages.yaml and the pointer are unchanged since the dispatch's 809951e4 (pointer not landed: 15 `"stages"` rows still in the index).

## Verdict lines

- overall: blocker -- 3 blocking findings (1, 2, 3); failure_class: spec (R1 and P32 postdate the draft; the example defect is the draft's)
- section 1 scope, nodes, invariants: fit_with_fixes -- N1 owns lack forge/mechanisms.json, which R1 requires (finding 1); K4 stale (finding 8)
- section 1 variety walk: fit_with_fixes -- no free-path line (P32, R4) (finding 4)
- project differs / free agent: fit -- every axis answered; the retire and update roads now need the hand-over wording (findings 2, 4)
- statement map: fit -- every A32 L6, L15, L16, L23, L24 clause has a page line or an n/a with its owner
- A d1 page: blocker -- example invents expectations (finding 3); update rule lacks the write right (finding 2) and the supplied-case carve-out (finding 5)
- A d2 row: blocker -- `stages` branch dead under R1, `read_when` unpinned (finding 1)
- A d3 read-when: fit -- write-case, write-test, walk-by-hand exist as action rows in the pointer's d1; no new action row owed (R2)
- B (no pairs): fit -- no existing page changes; no OLD text on a page to check
- D p1: fit -- anchor hits 1 in part2b; the pointer's part2b OLDs (c1-c7) do not touch the map lines
- E keys: fit_with_fixes -- witness PASS on a built tree; gaps in finding 1 and 6
- readers: fit_with_fixes -- mechanisms.json answered "F5" but not owned (finding 1); pointer pin stale (finding 8)
- F1 (a): fit -- the digest's tension (a) is answered on the page with its reason ("a Then that reads only the screen misses what was stored")
- F2 (a): fit_with_fixes -- "decides at delivery" has no carrier on a free path (finding 4)
- F3 (a): fit
- F4 (a): fit -- cost noted: the page is 13,855 bytes, read on three actions (finding 9)
- F5 by R1: blocker -- see finding 1
- F6 (a): fit -- reconciles A32 L23 with C3-5; one-home holds
- F7 (a): fit
- F8 (a): blocker -- the ruled clause "lands in the project's store only at delivery with her permission" is absent from d1 (finding 2)
- one road (Q12): fit -- the case form road is the common rule's (person, project practice, default) with no per-project branch
- VARIETY: fit_with_fixes -- an unknown form falls to the default, never a block; the free path is the open axis (finding 4)
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- two restatements without a link (finding 7)
- CODE QUALITY: none found: no code in the spec (data row and prose only)
- probe: none -- plan gate (a spec draft, no builder tree)

class completeness: walked one home per rule across check-selection, test-design, test-code, manual-pass, stand, requirements, red-analysis (every "as the X page says" claim read at its carrier); the same seam in sibling specs: "Your work at this stage" occurs only in this spec (Grep over forge/specs/20261211-*-spec.md), `"stages": []` occurs in test-data (1) and impact-analysis (2) as well, so finding 1 is a class the sibling critics own; the example's own rules walked step by step (finding 3).

## Findings

1. **R1 not carried: row form, owns, E (blocks: yes).** spec d2 (`"stages": [],` and the F5 (a) conditional), Nodes N1, F5, Readers line for craft-pages.yaml. R1: the row is `read_when` only, the cost in forge/mechanisms.json is re-measured by this landing. N1 owns no forge/mechanisms.json, so the builder cannot re-measure; E's `json` row leaves `read_when` out, so a row with `"stages": []` passes the witness while the pointer's K7 goes red on it. Replace d2's row head with `"file": "factory/craft/test-case.md",` then `"read_when": ["write-case", "write-test", "walk-by-hand"],` (2-space multi-line form) and no `stages`; delete the F5 (a) conditional sentence. N1 owns: add `forge/mechanisms.json (the craft-pages cost, re-measured)`. E: in the yaml key's `row` add `"read_when": ["write-case", "write-test", "walk-by-hand"]`, and add `"gone": ["\"stages\""]`; add `"forge/mechanisms.json": {"present": ["16 pages"]}` (or the form the pointer's re-measure leaves). Section 1 adds: `actions rows: none owed (write-case, write-test, walk-by-hand exist); C3-2 cells: none owed (tests and reds name test-case, part3 C3-2 table)`.

2. **F8 (a) and the write right missing from the update rule (blocks: yes).** d1 "Keeping cases current", bullet 1 says "update it rather than add a second beside it" with no bound on where the update is written. Input: a free agent holding a test management tool finds the live case and edits it in the project's store. RULES (Refusals and doors) and F8 (a) say the new version reaches the store only at hand-over with her yes. Replace "One found: update it rather than add a second beside it, its id and title kept where they still hold, what changed said." with "One found: update it rather than add a second beside it, its id and title kept where they still hold, what changed said; the new version is written with your cases and reaches the project's store only when the person approves the hand-over." E present: add "reaches the project's store only when the person approves the hand-over".

3. **The default example invents expectations, against its own rule (blocks: yes).** d1 Examples, the default case. (a) Step 2 expects "a message that names the limit of 8 (requirement 3)", but requirement 3 is quoted as "A booking holds 1 to 8 seats." -- it says nothing of a message; the weak/good line "Invented expected result" then shows that same invention as Good. (b) Step 1 "no message yet": no source gives it; a product that validates on leaving the field fails a correct case. (c) Step 3 "Open My bookings and reload": two actions, the page's own smell. Replace the Check line's quote with `Requirement 3: "A booking holds 1 to 8 seats; a larger booking is refused with a message naming the limit."`, step 1 with `1. Enter the seats value. Expected: the field shows 9.`, step 3 with `3. Open My bookings. Expected: no booking for "Spring concert".`

4. **P32 / R4: the free path (blocks: no, fix in r2).** The page must serve an agent writing cases with no stage. Stage-bound words with no carrier there: heading "### Your work at this stage"; "each check of your group"; "the person decides at delivery". Replace the heading with "### Supplied cases, new cases and returns"; "each check of your group marked" with "each check you are given marked"; "never deleted, and the person decides at delivery" with "never deleted, and the person decides when the cases are handed over" (E key changed to match). Section 1 Edges and Variety add: "a free path with no stage -> the same page through write-case, write-test, walk-by-hand; the record, the group and the hand-over are whatever the path keeps (P32)".

5. **Supplied case vs update (blocks: no).** d1 says a supplied case is "kept word for word" and, in Keeping cases current, "One found: update it" with no carve-out; red-analysis (Craft: "A supplied case is never reworked: add your own beside it") and d2 criterion 2 ("a supplied case was reworded") make an author who follows the update bullet on a supplied case a finding. Add after the bullet-1 text of finding 2: "A supplied case is never reworded: a new case beside it names the supplied one and the departure."

6. **E misses load-bearing lines (blocks: no).** The five self-check questions become tests-critic criteria through `common`, yet only "as the critic will" is pinned; also unpinned: concrete values, one name for one thing, shared steps, a regression case able to fail. Add present keys: "could someone who did not write the case follow it from its start alone", "is any expected result filled in that no source gives?", "smells: a precondition written as a step", "write concrete values wherever the check fixes them", "one name for one thing", "reuse them instead of copying", "must still be able to fail when its area breaks".

7. **One home per rule (blocks: no).** (a) "Cases one branch apart with the same steps are one case with a table of values" restates test-design (Equivalence classes: "one check with a table of values") with no link: append ", as the `test-design` page says of a check". (b) "A kept case is automated as written ... the disagreement is left for the critic" restates test-code's last return sentence: write "A kept case is automated as written, as the `test-code` page says, and never returned again." and pin "the `test-code` page". (c) "an order that cannot be avoided is named in both cases, as the `check-selection` page asks" -- check-selection asks only the later check to name the earlier: drop the "as" clause. (d) Checklist bullet claims test-design says "each item a question someone can check on its own"; it does not: "A checklist the project keeps is its case form, followed as the `test-design` page says; each item is a question someone can check on its own. Why: an item that bundles two checks cannot be failed alone." (e) Branch example: "an obstacle the stand shows" -> "the start says it was accepted; one that still shows is an obstacle the walker clears, as the `stand` page says" (stand: "An obstacle the screen shows is cleared").

8. **Stale premises (blocks: no).** K4, Readers and F5 cite the pointer r0 pinning `"pages": 15`; pointer r1 (Revision r1) dropped the pin ("page specs after N1 (Lead) -> no count pinned"). Replace with "pointer r1 pins no count; R1 orders the landing".

9. **Sizes and reasons (blocks: no).** Sizes says "about 12 KB"; the built page is 13,855 bytes (scratch build, below) and is read on three actions: write the measured number. Bullet "A check that supersedes one a live case names" has no reason: add "Why: two live versions of one check drift, and the history shows what was checked before." Mode word: the page says "for a person", the pointer's case-author assignment says "by a person": use one ("by a person"), the page's own one-name rule.

## Seam and class notes

- Pointer seam: write-case already lists test-design; index order puts test-case after regression, before test-code (S1), so the write-case line reads test-design, test-case. Holds.
- The `"stages": []` fallback appears in the test-data and impact-analysis drafts too: same R1 class, their critics' zone.
- Existing double home stand/check-selection for the precondition giver is the spec's `similar:` line; this page links both and adds none.

## Spot-checks

- p1 anchor: `grep -c` = 1; control: the next map line `stand (C2-4, F22)` = 1.
- Global-count terms over factory/craft: 0 files; control `walked path|deviation:` 3 files.
- Every E present key occurs in the built page (3 keys twice: "observed by a then, not only linked", "the `stand` page", "the `test-design` page"; harmless for `present`).
- C3-2 `tests` and `reds` cells name test-case (part3 table rows `| tests |`, `| reds |`).
- Linked claims read at carriers: manual-pass start (build, account, data, screen) yes; check-selection walked path, giver, read-back, disagreement yes; order between checks one-sided (7c); test-design checklist partial (7d); stand masking and case needs yes; requirements "found at a later stage" is about source items (tolerable).
- Witness, ASCII, CR, `[A-Z]+-[0-9]+`, `forge/`: PASS on the built tree.

## Trail

Read: the spec whole; rulings whole; recon digest whole; check-selection.md, test-code.md, stand.md whole; Grep in test-design, manual-pass, requirements, red-analysis, automate; pointer spec lines 12-52, its E action rows, assignment texts; P32; part2b map lines; part3 `test-case`; mechanisms.json cost; td-1/witness.py.
Commands (scratch t-10154PKP-1): `python3 -I build.py <repo> root` -> `p1 anchor hits: 1`, `page bytes: 13855 lines: 111 yaml bytes: 15850`; json load -> 16 rows, test-case before test-code; `python3 -I ../td-1/witness.py root <spec>` -> `PASS`, exit 0; `cover.py` -> key counts and unpinned lines as in finding 6; `git merge-base --is-ancestor origin/main HEAD` -> exit 0.
