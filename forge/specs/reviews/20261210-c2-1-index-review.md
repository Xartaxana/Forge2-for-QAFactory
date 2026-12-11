# C2-1 craft index review (critic t-10084PKP, diff 076fd48..f330d13)

overall: blocker -- 6 blocking findings (1, 2, 3, 4, 6a, 7); failure_class: spec for 1 and 2 (dispatch d-c21 gave A34 alone as the amendment and `seeded_set null`; A26 and A32 amend C2-1 too, C2-1 "amended by: A26, A32, A33, A34"), capability for 3, 4, 6a, 7.

factory/data/craft-pages.yaml: blocker -- A26 `data` column absent, A32 L16/L21 and A26's G3.C cite absent, test-code criteria distort A33 L16 and drop A34 L7/L8 halves, common line 2 lost its note home (findings 1-6)
forge/mechanisms.json row: blocker -- detector and cost answers untrue as written (finding 7)
forge/specs/reports/20261210-c2-1-index-report.md: fit_with_fixes -- no DoD run tails, `similar:` search missed the one built reader (finding 9)
class completeness: walked the four amenders C2-1 names (A26 in part6, A32, A33, A34 in part10) and every spec line naming `craft-pages.yaml` (grep over forge/specs/*.md); neighbours: all 14 rows, `common`, `not_carried`, the mechanisms row, the reader forge/tools/carry.py
tests: none -- data-only diff; pages_check.py and its test wait for factory code (builder dispatch non-goal); no row owed
probe: none -- data-only diff, no new behaviour to mutate; no runner with `--root` (tool: none yet)
duplication and consistency: none found: grep `critic_criteria|craft-pages` over factory/, forge/tools, forge/specs/reports -- no second index; exploration and deep-look share two identical criteria, held by both Outcomes (no finding)
code quality: n/a -- data; JSON loads; ASCII only (witness)
one road: fit -- rows read by keys; no language, runner or project named in the index
factory node: fit -- C2-1 carries `project differs:` (n/a, package-internal) and `free agent:` (no) in its card
variety: fit -- no code reads an unknown value in this diff
architecture: the commit names no AR-n; the index is the one home of page rows (no second form); producer/reader twin carry.py is pointed at a path that never exists (finding 8)
ratchets: no CI run -- branch w/t-10083PKP has no upstream (`git branch -vv`)

## Findings

1. BLOCKING (spec). A26 amends the index (part6, A26 amends line "C2-1 `craft-pages.yaml`: row `deep-look`; new column `data` (data files handed whole with the page: `deep-look` -> `perturbations`; others none)"; confirmed by forge/archive/20261126-forge2-amended-by-map.md). No row has `data`. factory/craft/deep-look.md Craft says `perturbations.yaml` is "handed with this page"; with no column, `context.py` (A26: "after each page the rows of its `data` files whole") has no carrier and deep-look runs without its axes. Fix: in every row after `"seeded_set": null` add `"data": []`; in the `deep-look` row `"data": ["perturbations"]` (factory/data/perturbations.yaml exists).
   1b. Same A26 line: "the critic criteria of `check-selection` and of the `tests` pages: G3.C's questions about assumptions, cited from frame 3". Absent. Fix: append to `critic_criteria` of check-selection, test-code, manual-pass, automate, stand and deep-look (the `tests` set by A33 Delivers plus A26's `tests` + deep-look): `"each live assumption is judged by G3.C's assumption questions (frame 3)"`.
   1c. Non-blocking: A26 sets `red-analysis` `seeded_set: red-grouping` and a deep-look set (F116); both pages say `seeded_set: none yet -- C2-6 not built`, so `null` agrees with the pages today. Owner: the C2-6 builder sets both values and the pages' Seeded tasks in one commit; the Lead adds that line to the C2-6 dispatch.

2. BLOCKING (spec). A32 amends "C2-1 critic criteria (L16, L21; home F212)" and owns "craft-pages.yaml (C2-1, the criteria text of L16, L21)". L21 appears nowhere (grep `placeholder` over the index: 0; the C2-4a report cites L21 as a source of test-code's criteria but no line carries it). L16 is carried in part (check-selection line 2, test-code line 4). Fix: test-code append `"a selector or route reopened where stage 2 saw it, a placeholder-locator test, a side or account the project knows -- judged by their records"` and `"the group's cases and tests against the approved checklist, per obligation, never one test per case: each obligation carried or its departure declared; the red line read as its future reader"`; check-selection line 2 becomes `"the author's choice is judged: level, reuse and the framework's structures used as intended, extend versus new, merge or parametrise, the declared deviations; an existing test is looked for before a new one is accepted"`. Fork for the Lead: "home F212" reads as `common`, C2-1 limits `common` to A34's lines; the page rows are the safer reading and the conflict is the Lead's to rule.

3. BLOCKING. test-code criteria against the lines A33 and A34 name for them (A33: test-code's own + L16, L18; A34: + L7, L8). These rows judge against the amendment lines, not the thin Outcome.
   - Line 2 `"the test was red before the change"` turns L16's question into a demand of a red run and drops its exception. Input: a new product with no earlier build; output: a correct test fails the criterion. It also drops L16's second half. Replace: `"would the test go red on the build before the change (with no such build, that is said and the next question carries the weight); the smallest wrong change of the product line it would miss is named"`.
   - Line 6 mixes L7 with L10's setup/locator words and drops L7's rule for a failure that cannot be placed. Replace: `"a failed probe is read in its run log before it is named: a failure at the mutated line counts; a timeout, a network error or a throw inside the check's own arguments does not; a failure that cannot be placed is rerun alone or recorded impossible with the quoted failure line, never counted failed"`.
   - Parts of L8 are missing. Append: `"a finding names file and line, the problem and the state expected, quoted, and is worded, never fixed by the critic; every test is read before any probe; a green run from key commands is never rerun, except C4-4's agent-run and record-run cases"`.
   Lines 1, 3, 4, 5 keep L18, L8, A32 L22 and A35 L5 (checked).

4. BLOCKING. Common line 2 condenses A34 L3 but drops its HOME ("the not-looked list and the answers: the critic's NOTE ... no fix round") and the examples of a doubt. Line 3 puts only the answers in the note. A critic told "name what you did not look at" with no home may file it as a finding, and that opens a round A34 Delivers forbids. Replace line 2: `"name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely"`.
   Other common lines: 1 = A34 L1, 3 = A34 L3's PA-98 half, 4 = A34 L5's quoted line, 5 = A33 L14, 6 = A35 L12. Each keeps its meaning and none is invented.

5. Non-blocking. Common line 4 drops "(TC-1a)" from A34 L5's quoted line. "the case author's page" has no row and no file among the 14, so the pointer is the only way to resolve it. Replace: `"on check-selection, each self-check line is a criterion for the G3 critic; on test-code and on the case author's page (TC-1a), each self-check line is a criterion for the G4 critic"`. Seam: the `test-case` row lands with TC-1a (A32 owns it).

6. Page criteria checked against their own Outcome (dispatch edge). requirements, questions, report, stand, exploration and deep-look: each line held.
   6a. BLOCKING. `automate`: its one line (mocks) is not in the Outcome, and the Outcome's own promise goes unchecked. Replace with `"test code only for a check that runs many times or is red, observable and deterministic, with an expected result that has a source; every other check walked by hand, handed to a person or set aside, each with a reason"`. `check-selection` line 1 `"... has a live expectation from it"` contradicts the page ("Its expectation stays unresolved until the person's answer"). Replace: `"what nobody stated is asked about, not assumed: a proposed test sits among the questions to the team with its reason, its expectation written from its question and unresolved until the person answers"`.
   6b. Non-blocking. `regression` "one command" is not in the Outcome, and "no regression with the reason" is missing. Replace: `"the list holds only existing tests that defend what the change could break, each with what it needs of a stand, or says no regression with the reason"`. `levels` line 1 "names its risk" against the Outcome's "with a reason where it sits higher". Replace: `"a check above the lowest level that can observe the behaviour gives its reason"`. manual-pass line 5, red-analysis line 4 and bug line 4's second half rest on Craft lines (manual-pass, red-analysis absence control, bug Confirmed), not on the Outcome. Keep them only if the Lead rules that a criterion may rest on Craft; otherwise cut them.

7. BLOCKING. Mechanisms row truth. protects, pays and skip hold. The others:
   - cost: "about 300" lines are 303 nonblank lines (`grep -c .`) and 10472 bytes. The row omits the main cost, which is the common lines printed into every page: 6 lines, 778 bytes of text, x14 pages = 84 lines, about 10.9 KB of How checked. It omits the goal line (139 bytes) in every C3-2 launch. It states context.py as a reader, but factory/tools/ does not exist. Replace: `"303 nonblank lines, 10472 bytes; once pages_check.py --write-how-checked exists (not built) its 6 common lines (778 bytes) print in all 14 pages' How checked (84 lines, about 10.9 KB, carried by every launch that holds the pages); manifesto_goal (139 bytes) in every C3-2 launch by context.py (not built); carry.py reads its presence (read: forge/tools/carry.py::CRAFT)."`
   - detector: "the card witness" is a scratchpad script outside the tree that ran once. "a rule lost in a page is read at calibration" has no carrier (grep -i `craft` forge/calibration.md: 0 hits; control `page`: 1 hit). Replace: `"none -- no calibration row reads the index or the pages (searched: forge/calibration.md); the card witness ran once at build and is not in the tree; pages_check.py (card C2-1) not built."`
   - origin: "the page map of the old package ledger" has no carrier (grep over forge/specs: 0 hits). Replace: `"card C2-1 (statement map, K1: 65 ids each in one place), A26 (data column), A32/A33/A34 (criteria), F212 (commit f330d13)."`

8. Non-blocking, outside owns (analog named with its file). forge/tools/carry.py:53 has `CRAFT = "f/data/craft-pages.yaml"` and checks it with `os.path.isfile(os.path.join(root, CRAFT))` (carry.py:260). `f/` is the spec's abbreviation, and no `f/` folder exists (`ls -d f`: no such file). Once this index lands, carry.py still prints "advice pages not judged: no craft-pages.yaml (C2-1)", and part6's `advice -- <page id>` resolution never starts. Fix: `CRAFT = "factory/data/craft-pages.yaml"` by a sibling builder on carry.py; the Lead opens the node.

9. Non-blocking (report). The report holds no DoD tails (size_ratchet exit, `refs.py check`). The Lead reads them from the hand-back before acceptance; if they are absent there, they are requested, not run by the critic. `similar:` grepped factory/ and reports only and missed forge/tools/carry.py.

## Seam and class notes
- Titles: no title misleads. part3b needs titles that name the page's purpose, and each does. bug is verbatim.
- not_carried: 8 rows, reasons from the map's not-carried line. The A36/A37 split matches the recon titles (A36 onboarding, A37 obligations ledger).
- `common.rule` matches C2-1's sentence. `manifesto_goal` is verbatim.
- The A34 L5 line names a page (TC-1a) that has no row yet. When it lands, pages_check reds a page without a row, so TC-1a must add its row.

## Spot-checks
- Statement ids: 57 on pages + 8 not_carried = 65 = K1. Each page set equals its map line (witness). Regression and exploration are [] by the map. The amend: ids the pages cite (e.g. amend:A26 on 10 pages) are not one-home ids, so [] holds.
- Common lines against A34's amends list "L1, L3, L5's line; A33 L14's and A35 L12's lines": all five carried; condensation judged in 4 and 5.

## Trail
- Read: dispatch r-c21.txt; d-c21.txt (builder dispatch); part2b C2-1; part10 A32 (amends, owns, L16, L21, L23), A33 (amends, L16, L18, L22), A34 whole, A35 L5, L11, L12; part6 A26 amends; frame G3.C, G4.C; 14 pages (H1, Outcome, Seeded tasks; grep of criteria words); C2-3, C2-4a, C2-5 report index rows; forge/tools/carry.py lines 45-60, 620-660; forge/calibration.md grep.
- `git status --porcelain` in the worktree: empty. `git log -1`: names axis 1 n/a, no AR-n.
- `python3 .../c21-1/witness.py /home/user/wt/t-10083PKP`:
```
map ids: 65
ids placed: 65
PASS
```
- `json.load(forge/mechanisms.json)`: 68 rows, 1 for the index, six keys present.
- Counts: `grep -c . craft-pages.yaml` 303; `wc -c` 10472; common criteria 6 lines, 778 chars; goal 139 chars.
