# C2-1 craft index re-review (critic t-10085PKP, fix diff f330d13..4ed90ef)

overall: fit_with_fixes -- 0 blocking findings; every blocking finding of 20261210-c2-1-index-review.md (1, 2, 3, 4, 6a, 7) is fixed as prescribed; 3 non-blocking fixes below (A, B, C), each a residual of the first verdict's own prescription, not a defect the builder added.

## Per finding of the first verdict

1: fixed -- all 14 rows end `"seeded_set": null, "data": []`; deep-look `"data": ["perturbations"]` (craft-pages.yaml:229-231); factory/data/perturbations.yaml exists. No new criterion.
1b: fixed as prescribed -- the A26 G3.C line is appended verbatim to check-selection, automate, test-code, manual-pass, deep-look, stand. The prescribed set was short by two rows (finding A).
1c: not fixed, ruled -- seeded_set stays null until C2-6 (Lead's ruling); both pages say `none yet -- C2-6 not built`.
2: fixed -- test-code gets the L21 line and the L16 G4 half verbatim (craft-pages.yaml:170-171); check-selection line 2 is replaced verbatim (:95). Q1 as ruled: page rows, not `common` (part10 A32 amends line: "L16 on `check-selection` and `test-code`, L21 on `test-code` -- never the `common` entry"). L16's first half is still partly missing on test-code (finding B).
3: fixed -- test-code line 2 (:165), line 6 (:168) and the L8 append (:169) are verbatim. Each traces to its source row: A33 L16 ("with no such build -- a new product, no history -- that is said"), A34 L7 (PA-205/222 source words), A34 L8 ("a finding names file and line ... read every test first, then probe; never rerun a green ... a finding is worded, never fixed by the critic").
4: fixed -- common line 2 is verbatim and matches A34 L3 (HOME: the critic's NOTE, examples of a doubt).
5: fixed -- common line 4 now reads "(TC-1a)", the A34 L5 wording.
6a: fixed -- the automate Outcome line (:129) and check-selection line 1 (:94) are verbatim; both are held by their page (automate Outcome; check-selection.md Craft "Its expectation stays unresolved until the person's answer"). Under the later 6b ruling, the cut mock line had a home in automate's Craft (finding C).
6b: fixed -- regression (:142) and levels line 1 (:112) are verbatim and held by their Outcomes. The kept lines stand by the 6b ruling, because each page's Craft holds them: manual-pass line 5 <- manual-pass.md Craft "A step impossible in the product is never worked around..." (amend:A33) and "real personal data is masked" (amend:A35); red-analysis line 4 <- red-analysis.md Craft "A claim that something is absent ... counts only after the same search ... finds a thing known to be there. Name that control" (amend:A31); bug line 4's second half <- bug.md Craft "Confirmed: ... both runs with their evidence ids, and the checks of the behaviour the fix touched". All three lines sit inside `## Craft`.
7: fixed -- origin and detector are verbatim. Cost was recounted against the post-edit file and holds: 328 nonblank lines, 12877 bytes, 6 common lines of 881 bytes (ASCII, so chars = bytes), x14 = 84 lines and 12334 bytes ("about 12.3 KB"), goal 139. protects/pays/skip are untouched. After fixes A-C the first two numbers change again (see A).
8: not fixed, ruled -- carry.py is outside owns (record L-407PKP, Lead's ruling).
9: fixed as far as the tree shows -- `similar:` now covers forge/tools with a control; it reproduces (carry.py:53 hit). The DoD tails are claimed for the hand-back, which is not in the tree: the Lead reads them there.

changed beyond: none -- the yaml and mechanisms.json hunks are exactly the prescribed texts; mechanisms.json changes one line; no new criterion without a source (each added line is traced above to A26, A32 L16/L21, A33 L16, A34 L3/L5/L7/L8, or its page's Outcome).
class completeness: walked the A26 G3.C set against C3-2's `tests` craft-set row (part3 C3-2 Delivers table: "test-case, test-code, manual-pass, exploration, automate, questions, stand") plus A26 F111 `tests` + deep-look -> A; walked A32 L16's two homes -> B; re-read every line that 6a removed against its page under the 6b ruling -> C; the other 13 rows' `data` and `seeded_set` -> held.
tests: none -- data-only diff; no row owed.
probe: none -- data-only diff, no new behaviour to mutate; no runner with `--root` (tool: none yet).
duplication and consistency: none found: grep `craft-pages` over factory, forge/tools, forge/specs/reports -- no second index. The G3.C line repeats on six rows by A26's own wording (one row per page), not a copy.
code quality: n/a -- data; both files json.load; 0 CR and 0 non-ASCII in the three changed files.
one road: fit -- no language, runner or project named in the hunks.
variety: fit -- no code reads a value in this diff.
ratchets: no CI run -- w/t-10083PKP has no upstream (`git branch -vv`).

## Findings

A. Non-blocking, fix this round (failure_class: spec -- the first verdict's 1b set). A26 asks for G3.C's assumption questions on "the critic criteria of `check-selection` and of the `tests` pages". C3-2's `tests` row holds exploration and questions too, and stand, which got the line, has the same landing status as questions (part3: "The `questions` and `stand` craft-set cells land in the order part10 E5 gives"). The questions and exploration rows lack the line. Impact today: none at a gate. Every stage that reads either page also reads a page that carries the line (tests: test-code; reds and explore: deep-look; product: stand; plan: check-selection). The pages' own How checked still drops an A26 criterion. Fix: at craft-pages.yaml:56 (questions) and :210 (exploration), make the last line end with a comma and append
`"each live assumption is judged by G3.C's assumption questions (frame 3)"`.

B. Non-blocking, fix this round (failure_class: spec -- the first verdict's finding 2 prescribed only L16's G4 half for test-code). A32's amends line homes L16 on check-selection AND test-code. test-code line 4 (craft-pages.yaml:167) carries "extend versus new, structures ..., deviations declared" (A32 L22). It omits L16's "merge or parametrise" and "look for an existing test before accepting a new one". check-selection is not in the `tests` set, so the G4 critic does not see those words. Input: a group adds three copies of one test where one parametrised test serves. Output: no test-code criterion names it. Fix: replace :167 with
`"extend versus new, merge or parametrise, structures used as the framework intends, deviations declared; an existing test is looked for before a new one is accepted"`.

C. Non-blocking, fork for the Lead (failure_class: spec -- the 6b ruling came after 6a). 6a cut `"each substituted side names a mock under a base and a source"` from automate because it was "not in the Outcome". automate.md `## Craft` `### Mocks` holds it: "A mock outside a base is never written" and "Every answer a mock gives has a named source" (amend:A7). By the same ruling that keeps manual-pass 5, red-analysis 4 and bug 4, the line has a home. Cutting it is inconsistent with that ruling, and automate's How checked loses its only mock criterion. Safe reading: restore it. Fix: in automate after :129 insert
`"each substituted side names a mock under a base and a source",`
The decision is the Lead's. The 6b ruling only says a criterion "may" rest on Craft.

After A-C, recount the mechanisms row's cost numbers (`grep -c .` and `wc -c` of craft-pages.yaml). The common-line numbers (6 lines, 881 bytes, 84 lines, about 12.3 KB) and the goal (139 bytes) do not change.

## Seam and class notes
- 1c's residual is the Lead's line in the C2-6 dispatch (red-analysis `seeded_set: red-grouping`, the deep-look set, and both pages' Seeded tasks in one commit). No node is opened here.
- 8's residual is record L-407PKP. Until carry.py reads factory/data/craft-pages.yaml, part6 `advice -- <page id>` stays unjudged.
- TC-1a must add the `test-case` row; that row also owes the G3.C line (A, C3-2 `tests` set) and the A32 L23 self-check.

## Spot-checks
- Witness: 65 map ids, 65 placed, PASS (output below).
- Source traces: part10 A32 L16 and L21 rows, A33 L16 and L18, A34 L1/L3/L5/L7/L8 read whole; part6 A26 C2-1 line and C3-2 sets line (F111 `tests` + deep-look); part3 C3-2 `tests` row.
- Negative "no G3.C line on questions/exploration": `grep -n "each live assumption"` gives 6 hits, at :96 (check-selection), :130, :173, :196, :227 and :250. Positive control: same grep finds all 6 prescribed rows.

## Trail
- Read: dispatch rr-c21.txt; first verdict 20261210-c2-1-index-review.md; fix report 20261210-c2-1-index-fix-report.md; `git diff f330d13..4ed90ef` whole; part10 lines of A32/A33/A34 amends and rows; part6 A26 lines 32-34; part3 C3-2 `tests` row; Outcome of automate, regression, levels; Craft greps of manual-pass, red-analysis, bug, automate, check-selection.
- `git status --porcelain` in /home/user/wt/t-10083PKP: empty.
- `python3 /tmp/claude-0/s/677096537136/scratchpad/c21-1/witness.py /home/user/wt/t-10083PKP`:
```
map ids: 65
ids placed: 65
PASS
exit 0
```
- Recount: `grep -c . craft-pages.yaml` 328; `wc -c` 12877; json: 14 pages each with `data`, deep-look ['perturbations']; common 6 lines, 881 chars, 881 utf8 bytes; x14 = 84 lines, 12334 bytes; goal 139.
- `json.load(forge/mechanisms.json)`: ok. CR count 0 in all three changed files (0 at f330d13 for mechanisms.json); non-ASCII 0.
- `git branch -vv`: w/t-10083PKP 4ed90ef, no upstream.
