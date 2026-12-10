# C2-5 pages report: red-analysis, bug (task t-10069PKP)

dispatch check: (1) claims: "readers: 10/9 outside owns" -> holds (all under forge/archive, records, no reader of a new file); "no seeded set / no table reading" -> holds, I read no measure/ file; sibling pages absent in worktree -> holds (ls factory/craft none before my write). (2) fit: test rows none, judgment text; no conflict. One tension, not a conflict: C2-2 says "no field, script or old stage name" while A26 and A28 name record fields; I wrote plain words. (3) outside owns: none. (4) mechanism: none (dispatch `mechanism: none`); no other mechanism path touched.

## Per page

- factory/craft/red-analysis.md: DONE. Ids: refs:A31, slices:A11, A15, A16. amend: A16, A26, A31, A33, A35 (A28 (d) lands on bug).
- factory/craft/bug.md: DONE. Ids: refs:A32, slices:A17. amend: A26, A28, A33, A35.
- A25 (replay of a manual pass): NOT WRITTEN, deferred by W-438JGZ (card A25 STATUS).

## Index rows to hand to the C2-1 writer (craft-pages.yaml not edited)

- id red-analysis; file factory/craft/red-analysis.md; title "Red analysis: root cause, look around, one bug per cause" (proposal, the card gives none); stages reds (A31, A33 Delivers; stand also read there); statements refs:A31, slices:A11, slices:A15, slices:A16; critic_criteria: (1) a root cause names the readings weighed and the run, capture or control that rules each out; (2) a changed test file after a red has an entry with a ground (A16: "expectation changed without a ground"); (3) reds with one cause are one bug, a merged bug its cause does not explain is regrouped (A26, A35); (4) an absence claim names its control (A31). seeded_set red-grouping (A26 names it; C2-6 not built).
- id bug; file factory/craft/bug.md; title "Bug: write one; verify a filed bug's fix" (verbatim from the card); stages reds whole, product and tests by pointer line (A28); statements refs:A32, slices:A17; critic_criteria: (1) steps, expectation and source, fact, evidence, repro present (G5.3, K6 of A35); (2) origin stated and rests on a run or record or says cannot be established; (3) damage said as who loses what, no "may"; (4) a confirmed verdict has both runs and the touched behaviour's checks. seeded_set: the C2-6 "one bug with two manifestations" set (id not named in the cards).

## Questions (a gap needing a design decision; that part left as written or out)

1. Mechanism list for a flaky red (isolation, race, timing, shared_state, teardown, environment, unknown) and the bug confirmation levels: no card names a data file home. red-causes.yaml (C3-3) holds causes only. I did not copy the mechanism list (page says "name the mechanism"); the four confirmation phrases stand in plain words in bug.md. Recommendation: mechanism list into red-causes.yaml as a second list; confirmation levels into record-schema.yaml (C3-1).
2. Cause names (`test_error`, `expectation_stricter_than_requirement`, `flaky`) appear in A16, A25, A33; I used plain words instead so no list copy and no unbuilt name is relied on. Recommendation: keep so.
3. Map-id attribution: the analyst's "Where bugs hide" and Techniques have no map id of their own; A26 homes them under slices:A16 (techniques) and slices:A15 (flaky), so I tagged them so. If the owner wants each slice id on its own source line, say so.
4. Page refers to a `test-case` page (A26/A32 TC-1a); it is not in the C2 pages list. Left as a named pointer.
5. The "origin rests on a named run or record" rule is my reading of W-174 plus the source's "say how far you got"; the cards give the four words but not how to establish them. Marked card-only (W-174). Say if it should come out.

## Dropped readings (sources disagree)

- Old digest says confirmation `reproduced_by_factory` is derived by code; page states it as "a tool's record, never your claim" (outcome form, no field).
- Old source: three isolated reruns fixed; A26 makes it a default the project's policy replaces; page follows A26.
- Old source files bugs only after gate B; A28 (d) lets a no-test bug draft exist before it; page follows A28, still "draft until a person decides".

## Siblings

C2-2/C2-3/C2-4 rules not written here: questions page owns "question with both readings" (A31 L18, A33 L5 second half) -- I kept only the first-sentence rule and a short pointer-free line; stand page owns stand and credentials; manual-pass owns the manual walk; report owns Left to you and the flaky "Not proven" print (A33 L10 added half: I wrote only the red-analysis side).

## Witness (attached, not committed; temp copy, scratchpad witness.py)

Script (full): reads each page; headings `^## ` must equal [Outcome, Craft, How checked, Examples, Seeded tasks]; ids [refs:A31, slices:A11, slices:A15, slices:A16, refs:A32, slices:A17] each in exactly one page (regex with a digit guard); no char U+0400-U+04FF; prints RESULT PASS|FAIL.

Output tail, real pages:
```
red-analysis.md headings [Outcome, Craft, How checked, Examples, Seeded tasks] OK ; cyrillic: 0
bug.md headings [same] OK ; cyrillic: 0
refs:A31 [red-analysis.md] OK ; slices:A11 OK ; slices:A15 OK ; slices:A16 OK
refs:A32 [bug.md] OK ; slices:A17 [bug.md] OK
RESULT PASS
```
Negative control (temp copy, `## Examples` removed from bug.md): RESULT FAIL. `python -B forge/tools/refs.py check` -> `refs: green`.
Unproven: that the rules match the sources line by line (the critic's K2), that the owner finds them plain (K3), that the seeded run shows an effect (K4).

## factory/RULES.md

Read whole before the edit, walked again before this report: Minimal code (no code added; pages only, a craft-page line is the move); Refusals and doors (no refusal added); Delivery and reporting (bug default form under story folder, outward write waits for the person, comparison run to Markdown/chat -- stated in bug.md); Universality (every form is a default: person's word, project practice, default; severity words default only; practice contradicting testing logic is asked, not refused); Changing the factory (invariants: pages are text, no field/script/old stage name, no tracker or runner as a branch). project differs: bug template and place, severity scale, duplicate-search route, flaky policy, look-around depth -> the project's, found or by word. free agent: no (A26 K: the page asks root cause, one bug per cause, look around). Code lines: 0 (command `grep -c .` over code files: none created); estimate: none.

## Hygiene

No example uses a measuring project's product (room-booking form). I read no measure/ file. No Cyrillic in pages (witness). Report prose is under about 500 words except the tables of ids.

similar: `grep -rli "red-analysis\|one bug per" /home/user/wt/t-10069PKP/factory` -> only my two pages (positive control: the same grep matches red-analysis.md); each: n/a, no code and no sibling page yet; sibling worktrees t-10064..68 hold no factory/craft files (ls).
friction: Read/Grep/Bash about 20 calls, 0 refusals; not measured: no factory tool a role calls was changed.
carry: C2-5 -> skipped per dispatch (package-agents rows ride A31-A35, A37 by theme); the role-definition rows FR-19, FO-1004..FO-1078, FR-39 and the rest of the builder carry list -> not done -- they are builder-role file rows, not content of these two pages.
