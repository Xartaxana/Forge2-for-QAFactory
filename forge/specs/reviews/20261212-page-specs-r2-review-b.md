# Re-review b: page spec r2 drafts (impact-analysis, api-and-contract, page sections), critic t-10165PKP

Judged under forge/specs/20261212-page-specs-lead-rulings.md (R1-R10, given). Base 4427ab47; re-run on HEAD 6a2b0350 (since then only the pointer spec changed among the inputs; results identical).

## Verdict lines

- impact-analysis (t-10148PKP r2): fit_with_fixes -- 0 blocking; witness PASS; fix I1
- api-and-contract (t-10147PKP r2): fit_with_fixes -- 0 blocking; witness PASS; fixes A1-A4
- page sections (t-10151PKP r2): blocker -- 1 blocking (P1: E cannot run under td-1/witness.py, it crashes); failure_class: capability
- tests (Q5): impact fit; api fit; page sections blocker (P1)
- one road / factory node / VARIETY: fit -- unchanged since r1; the r2 texts add no language, project or tool branch
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- A1, A2 (a seam left on the wrong home after R1 order); P1 (N2 "a script over E" re-implements td-1/witness.py)
- CODE QUALITY: none found: no code in the diffs (page text, JSON rows, spec lines)
- ratchets: none raised
- class completeness: one-home and link axes walked over the landed tree (regression, check-selection, levels, test-design, bug, impact-analysis, api-and-contract, test-doubles); the `absent_re` id-form axis over all three specs (I1, A4); R5/R6/R8/R9 walked per spec below
- probe: none -- spec gate, no builder tree; the witness over a cumulative scratch build in R1 order instead (Trail)

## Witness (scratch build in R1 order, then td-1/witness.py over each spec's E)

- impact-analysis, after pointer + test-case + test-data + this: `PASS`. Re-run on the final tree (after api, test-doubles, page sections): `PASS`.
- api-and-contract, after the above + this: `PASS`. Final tree: `PASS`.
- page sections, after the above + test-doubles + this: the witness stops:
```
  File ".../td-1/witness.py", line 30, in <module>
    if len(rows) != k["json"]["pages"]: bad.append(f"{f}: {len(rows)} rows")
KeyError: 'pages'
```
  With the third argument `regression.md,bug.md,test-design.md`: `PASS`; argument `exists`: `exists: missing file`. My own script over its unrunnable keys (`exists`, `section_bullets`, `json.*`, global counts over the landing tree): all hold.
- Every OLD, span, anchor and line start of the three specs hit once on the tree the earlier landings left; nothing logged.

## Sizes (wc -c)

Specs: impact-analysis 38973, api-and-contract 39988, page sections 39281 -- all under 40,000. Built pages: impact-analysis.md 12410, api-and-contract.md 15848, regression.md 8737, bug.md 15341, test-design.md 18597, check-selection.md 16677, requirements.md 21135, levels.md 4208; craft-pages.yaml 25191 (20 pages, 25 actions).

## impact-analysis: r1 findings

1 fixed (`read_when` form, `gone` `"stages"`). 2 fixed (d-a, d-b; pointer keys as readers). 3 fixed (part3 owned, d-c, key). 4 fixed (no count, R5; DoD re-measures `cost`). 5 fixed (g1-g4 exact; each OLD 1 hit after test-case and test-data). 6 fixed (traced example). 7 fixed (criterion and key). 8 fixed by another route: the "no regression" line stays as page sections' anchor and the page links it ("as the `regression` page asks"); one home holds. 9, 10 fixed. 11 fixed (pointer regex, five keys; the knowledge key reworded for R8/R9). 12 fixed; base premise re-run: `git diff --stat ba01a61a HEAD` over factory/, mechanisms.json, part2b, part3, part10 is empty (control: `git cat-file -t ba01a61a` -> `commit`).

New: I1 below. R5: no count key. R6: g1-g4 stay here. R8: "where the work keeps its results (on a flow, the story record)". R9: "a change to the project's own documents waits for the person's approval". Edge: d-a, d-b OLDs exist only after the pointer's N1 (built here from the pointer's E keys); they hit once.

## api-and-contract: r1 findings

1 fixed. 2 fixed (N2 owns part3, two R5 insertions, row, actions and 20+ page keys; both part3 OLDs hit once after test-data). 3, 4, 5, 6, 7 fixed. 8 partly, by R7's route: the bullet keeps the consumer side ("never taken as expected; sameness proves the change compatible, not correct") and links test-design's "An older version as the oracle" for P20's "goes to the person ... stays a gap"; that section lands with page sections (6th), so between landings 4 and 6 the link points at a section not there yet -- the spec says so (K note); no fix asked if both land in one round. 9 fixed (`absent_re` `stage|story record`). 10 fixed. 11 fixed (measured 15848 B). Seams S1-S4 fixed (R7, R6; test-doubles' a3 OLD hits once after this page lands).

New: A1-A4.

## page sections: r1 findings

1 fixed in text (D d1-d5, ORDER as R1, pointer keys as readers, received pairs left with their specs by R6) -- but its keys cannot run (P1). 2, 3, 4 fixed (critic's texts). 5 fixed (retry links `api-and-contract`; count moved; "others" over the landing tree). 6 fixed (person's word first in a3, report from outside, stale bugs). 7, 8 fixed. 9 fixed (`<id>` links; `exists` keys). 10 fixed (criterion; `row_criteria_contains` -- see P1). 11 fixed (INSERT BEFORE `- Work in this order.`; it survives impact's g1). 12 fixed here; the siblings' regexes left as "a node for the Lead" with no id -- see I1, A4.

New: P1. R5: no page/action count; the line counts `daylight saving` 2 and `deny cell` 1 are page-line counts, allowed. R7: refusal links check-selection then test-code; older-version method home here. R8: b4 drops "under the story folder". R9: a3 known-failure lines, b2 tracker changes after approval.

## Findings

P1. page sections E (spec section E, the `exists` key, the `section_bullets` key, the craft-pages `json` key) -- BLOCKING, failure_class capability. Input: td-1/witness.py over E on the landed tree. Output: `KeyError: 'pages'` (its `json` branch needs a row count, which R5 forbids), after a false `exists: missing file` (it reads `exists` as a path); `section_bullets` is ignored without a word, so section 1's "E keys shape" claims more than any runner checks; N2's "a script over E" asks the builder for a second witness (A22). Replacement, run as a control on the built tree (`PASS`) and on a copy with `reproduce-report` removed from the bug row (`missing 'bug.md", ...'`, red):
- delete `exists`; add `"factory/craft/impact-analysis.md": {}`, `"factory/craft/test-doubles.md": {}`, `"factory/craft/api-and-contract.md": {}` (the witness checks the file is there);
- delete `section_bullets`; add to test-design `present` one key per section, `"### <heading lowercased>\n\n- pays"` (six keys);
- replace the craft-pages `json` key with `present`: `"\"id\": \"reproduce-report\",\n      \"text\": \"reproduce a report from outside or re-check stale open bugs\""`; `"bug.md\",\n      \"read_when\": [\n        \"write-bug\",\n        \"verify-fix\",\n        \"reproduce-report\"\n      ]"`; `"red-analysis.md\",\n      \"read_when\": [\n        \"analyse-red\",\n        \"write-bug\",\n        \"run-regression\",\n        \"reproduce-report\"\n      ]"`; `"stand.md\",\n      \"read_when\": [\n        \"first-look\",\n        \"prepare-stand\",\n        \"walk-by-hand\",\n        \"run-regression\"\n      ]"`; and the two criterion strings of `row_criteria_contains` as written;
- N2: "`python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261211-page-sections-spec.md`"; the E legend loses `section_bullets`, `exists`, `json`, `action`, `read_when_has`, `read_when_ordered`, `row_criteria_contains`.
(The landed `read_when` lists in these keys are the pointer's plus d2, d3; test-data changes no `read_when` of these rows.)

A1. api-and-contract spec section A (page "A change others consume", first bullet) -- fix before merge, not blocking. "Finding the places a change reaches is the `regression` page's work" -- after impact-analysis lands (3rd), regression's g1 says that work is "as the `impact-analysis` page says": the link reaches the home only through a second page, the same seam ruled two ways (R7 class). NEW: ``Finding the places a change reaches is the `impact-analysis` page's work;`` and the E key ``is the `impact-analysis` page's work``; the Invariants line names `impact-analysis` beside `regression`.

A2. api-and-contract spec section B (missing pair) -- fix before merge, not blocking. impact-analysis.md (landed 3rd) says "Checking the change against the project's contracts is on the `levels` page."; this spec's b1 moves that rule out of levels to this page. R6: a link lands with the page it points to, so the pair is this spec's. Add pair b3: OLD ``Checking the change against the project's contracts is on the `levels` page.`` NEW ``Checking the change against the project's contracts is on the `api-and-contract` page.`` (1 hit on the built tree); E `present` on impact-analysis.md ``contracts is on the `api-and-contract` page``. impact-analysis's own key `the `levels` page` is then stale after landing 4; its witness is not re-run after its landing (R1), but the Lead should know.

A3. api-and-contract spec section D d1 -- not blocking. The anchor is a single-backtick span that itself contains backticks (`requirements`, `check-selection`, `deep-look`), so it parses as four spans; a script reading it took ", " as the line to insert. NEW: write the anchor in a double-backtick span, as impact-analysis's d1 does.

A4 / I1. `absent_re` of api-and-contract (spec section E, page key) and impact-analysis (spec section E, page key) -- not blocking. Neither matches `t-10139PKP` (lowercase `t`); api's also misses `C2-1`. Page sections carries `\bt-[0-9]{4,}`, `\bP[0-9]+\b`, `\b[A-Z][0-9]+-[0-9]+\b`; the same seam ruled one way in every spec (dispatch siblings). Add those three to both page keys; each matches nothing on the built pages (`grep -nE` over impact-analysis, api-and-contract, regression, bug, test-design: no hit). This closes page sections' "node for the Lead", which r2 left with no id.

## Seam and class notes

- Final map order in part2b C2-1: test-design, impact-analysis, api-and-contract, test-case (test-doubles' d1 not applied here); harmless, as r1 noted.
- test-case's p1 (not under this review) has the same nested-backtick anchor as A3, and its NEW span has a trailing space -- for review a's owner.
- part3 cells after all landings: plan `requirements, impact-analysis, check-selection, test-design, levels, api-and-contract, automate, test-doubles, regression, questions-to-person, stand, test-data`; each spec's part3 key holds.

## Spot-checks

- Positive control for the base claim: `git cat-file -t ba01a61a` -> `commit`; the diff over the owned files is empty.
- check-selection diff after impact's c1-c3 and test-data's b9: only lines of Ground the change, the craft bullet and the manual-check line change; "a contradiction the late code shows" and "The changed branches of the diff" stay.
- regression.md after impact and page sections: "## Craft", the direct-request bullet, "### Find the places at risk and hand them over", "- Work in this order. First work out the places ... as the `impact-analysis` page says"; a3 after the kept "no regression" line.

## Trail

- Read whole: the rulings; the three r2 specs; their r1 reviews; td-1/build.py, witness.py. In part: pointer spec sections 2, d1, E; test-case d1-d3, p1, B; test-data d1-d3, B, x1, x3; test-doubles A, d2, B, C, D; part3 C3-2 rows; regression.md.
- /tmp/claude-0/s/677096537136/scratchpad/t-10165PKP-1/build.py: copies factory/, part2b, part3, part10, mechanisms.json to `tree/`; lands the pointer's d1 from its E keys (15 rows `read_when`, 20 actions), then test-case, test-data, test-doubles leniently (pages, rows, actions, pairs on shared pages), the three reviewed specs strictly; witness after each reviewed landing (output above).
- chk.py: page sections' custom keys -> `PASS (supplementary keys)`; `pages 20 actions 25`.
- ps-variant.md: P1's replacement keys -> `PASS`; control copy -> red as quoted in P1.
- `git diff --stat 4427ab47 HEAD` over the inputs: only the pointer spec changed; rebuild identical.
