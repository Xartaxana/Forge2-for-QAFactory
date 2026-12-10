# Review t-10072PKP: C2-4 second half (exploration, stand, deep-look, perturbations.yaml; A26)

Reviewed: branch w/t-10068PKP at 2993b44, worktree /home/user/wt/t-10068PKP. Critic, read-only; no git state changed.

## Verdict lines
- overall: blocker -- F1 (failure_class: capability: factory/RULES.md, Writing factory code, says "data files in JSON syntax", and the report says RULES.md was read whole); 1 blocker, 3 medium (block merge), 9 low
- factory/data/perturbations.yaml: blocker -- YAML syntax where the frame demands JSON (F1); kind texts carry the old tool's form (F8, F9)
- factory/craft/deep-look.md: fit_with_fixes -- written as obligations where A26 says advice (F3); an example oracle taken from a silent requirement (F4); F10, F13
- factory/craft/stand.md: fit_with_fixes -- A35 anchor missing (F2); F5, F6, F11, F12
- factory/craft/exploration.md: fit_with_fixes -- F7
- tests: probe: none -- text and data only, no new behaviour code; test: none by the card (C2-4 "as C2-2")
- one road: fit -- a project's axes reach the page only as knowledge entries (perturbations.yaml header, deep-look.md:12; A26 PROJECT AXES); stand, parallel_max, accounts, data strategy and exploration practice are "the project's word or practice, else the default"
- factory node: fit -- report carries `project differs:` and `free agent: no` with reasons
- VARIETY: fit -- no stand found -> "no environment" plus attempt (stand.md:8, exploration.md:17); no safe mark -> unsafe (safe default); unknown build -> asked (stand.md:22)
- DUPLICATION AND CONSISTENCY: F6, F10, F12; card-mandated twins named under Seam notes
- CODE QUALITY: none found: no code in the diff (git show --stat 2993b44: 3 .md, 1 .yaml, 1 report)
- class completeness: walked every C/D carry line of A26 homed in exploration/deep-look/perturbations (L13-L38, L41, L42, L55, L64); A33 L1, L3, L20, L21; A35 L4, L5; A29 stand rule; A28 (d); A9 edges; the five C2-1 ids of stand; the sibling pages in t-10065PKP, t-10066PKP, t-10067PKP, t-10069PKP for duplicates. Sibling axis of F1: secret-patterns.yaml (control) is JSON; no other data file in the diff.

## Findings
F1 (blocker; blocks merge) factory/data/perturbations.yaml:1-44. Rule: frame spec, "Tool names and data syntax (D-40)": "A `.yaml` data file holds JSON syntax read with `encoding/json`, its name unchanged (W-387)"; factory/RULES.md: "data files in JSON syntax". The file is YAML with `#` comments. Input -> wrong output: `json.load` -> `JSONDecodeError Expecting value: line 1 column 1` (control: secret-patterns.yaml in the same tree loads). Every reader the spec names (part3 `rows.py load()` of every `factory/data/*.yaml`; context's `data` column, A26) refuses the launch on an unreadable named file. Fix: rewrite as JSON (`{"schema": "perturbations/1", "axes": [...]}`, two-space indent as secret-patterns.yaml); the header comments either go into a `note` string or drop (the oracle rule already stands on deep-look.md:11; the growth rule is A26 L55's, for builders).

F2 (medium; blocks merge) stand.md:22. A35 L4 anchor `never switch a branch` (part10 KEYS common K1, case-insensitive) is absent: the page says "Never switch the branch". The builder's witness ran no K1 anchor check for A33/A35 (anchors `second route`, `generated name` present). Fix: "Never switch a branch of a product or tests repository"; add the K1 anchor run (A33, A35 anchors with the `zz no such rule` control) to the witness.

F3 (medium; blocks merge) deep-look.md:7-35. A26 STAGE 5 calls this page "ADVICE the performer picks from"; L21 "deep-look advice; never asked at exit"; L31 "no brief: the performer chooses"; NOT ASKED; PROJECT AXES "the performer judges which axis fits the surface". The page states every technique as an obligation, and line 12 "Take every request of the flow and every input field you meet" carries the old matrix mandate (explore-charter.md:49-50 "Take every request cell; ... every input field ... with every kind"), which A26 replaced. The critic judges output by this page, so a look that skips a field becomes a finding the spec forbids. Fix: one Outcome sentence that the Craft is a set of techniques chosen by the surface and the story's risk, none owed by count; line 12 "For each request and field you take, judge which axis fits the surface".

F4 (medium; blocks merge) deep-look.md:43 example. The oracle "requirement 'a booking holds at most 4 seats', so 5 must be refused in words" takes clamp-versus-refusal from a requirement that does not decide it, against the page's own line 13 ("the requirement decides") and A26 ASSUME OR ASK (limits are this business's decisions: no source -> a question). Fix: a requirement that names the refusal ("more than 4 seats is refused with a message"), or end the hypothesis "requirement silent on clamp or refusal -> asked".

F5 (low) stand.md:15-17. A33 L20 lists "a defect of the check apart from the product's, by a control (A26 L4)" (PA-266/PA-535: "told apart with a control block and the requirement quote"); absent. Stand is read at `tests`, where red-analysis is not. Fix: one line "a defect of the check is told from a defect of the product by a control and the requirement quote" `(amend:A33)`, no retelling of red-analysis's control experiment.

F6 (low) stand.md:17 last sentence ("The stand is wrong" ...) is qa-failure-analyst.md:40, PA-274, homed in red-analysis by A26 L3; red-analysis.md:26 (t-10069PKP) holds it. Not in any stand row (A33 L20 PAs are 22, 34, 200, 266, 366). Fix: drop from stand.

F7 (low) exploration.md:18. (a) "After a cut do not resume it: close each open place as not done, reason 'stopped at a cap'" is the relaunch block's text (A26 edges, K16), printed with the ids when it applies; the report's Q7 keeps block text off the pages, this line does the opposite; at the explore launch a cut has no relaunch and places stay `left open` (A26 L13). (b) "A place that needs depth is left open" contradicts line 14 and the Outcome ("answered before you return"). Fix: drop the cut sentence; "A place that needs depth is handed or asked with what you saw, never dug into here."

F8 (low) perturbations.yaml:12,14. "(a status from 400 to 599, an empty body)" and "(the request is dropped at once, not a slow answer)" are the old `fail_request` form (perturbations.json note; manual_capture.py:2193, 2212-2214), which A26 says is not carried; "an empty body" also misstates the old tool, which answered `{}`. Fix: the json's own words ("the dependency answers an error: a fetch does not throw..." per F9, "the dependency never answers: the call rejects ...").

F9 (low) perturbations.yaml:12 "a fetch does not throw on it": `fetch` is one platform's client API in a data row, outside Examples (AR-1, AR-2). Fix: "a client call may not fail on an error status, so the page must look at the status".

F10 (low) deep-look.md:21 "as the `manual-pass` page says, reading the value and the focus after each": manual-pass is not in the `reds` or `explore` sets (A26 C3-2 line), and the clause retells manual-pass.md:12 (t-10067PKP); the report's Q6 says deep-look "does not retell it". Fix: drop the pointer; keep runner line 31's words as the place (L19 carries the runner's places whole).

F11 (low) stand.md:8, :22 tag `amend:A9`. A9's `amends:` names no page and C2-4's "amended by" omits A9; the text is sourced (A9 edges "a found account is a proposal", "no environment"; A9 opening on build identity). Fix: line 22 keeps `amend:A35` alone (A35 L4 brings the build rule); line 8: the Lead rules which id cites A9 edges (see Q3).

F12 (low) stand.md:18 last sentence (run-unique tag) is PA-29, qa-automator.md:54, homed in `test-code` by A33 L9; tagged here `refs:A30, slices:A9`, whose sources (common-rules.md:39-56, environments.md:68-74) do not hold it; test-code.md:23 (t-10067PKP) lacks it. Fix: tag `amend:A33` and tell the test-code owner, or move it there.

F13 (low) deep-look.md:15 "not in an excerpt": the old recorder's output word (explore-charter.md:66-68; A26 L36 tools not carried). Fix: "are in the page itself, not in a summary of it".

## Seam and class notes
- Card-mandated twins, not findings: vary the start (deep-look.md:17, manual-pass.md:15; A33 L1); credentials (stand.md:10, test-code.md:34; A35 L5); the strategist's look places (deep-look.md:26-32, check-selection.md:70-78; A26 L41 "also cited by deep-look", needed because `explore` holds no check-selection); the exploratory box (deep-look.md:34, check-selection.md:27; L42 and STAGE 5).
- C2-3 sibling (t-10066PKP check-selection.md): A29 asks one line pointing to the stand `check_group` rule; a grep for `check_group` finds none there. For the C2-3 critic.
- Page headers: `<!-- card: C2-4 -->` on these three pages; sibling pages carry none. Pages_check reads the index, so align with siblings (non-blocking).

## Spot-checks
- stand.md:8-11 against environments.md:12-16, 40-56, 76-95: present, names-only remedy kept; "closed with the reason that she decided not to check" = frame reason "person decided not to check".
- stand.md:16 timeout and fixture: qa-automator.md:41 verbatim. stand.md:21 who provides: case-designer artifact-contract.md:81-93 (`case_seeds`, `stand_account`, `none`).
- deep-look places against qa-runner.md:30-37: 7 of 8, PA-356 to manual-pass by A33 L1; state transitions merged (qa-runner.md:48 into :24-25).
- exploration.md against A26 STAGE 2 list: every item present; no deep technique (A26 K10).
- perturbations rows against perturbations.json: four axes, ids, applies_to, oracles verbatim; step values as words (enter 12, select and erase, paste 12, limit plus one, 0, -1; same address). The yaml.safe_load parse in the report is the wrong parser for this frame (F1).

## Builder's questions
1. `subject` of request_failure: fit -- "every request the flow sends" rests on explore-charter.md:49-50 ("every request cell"); confirm.
2. Kind ids "500", timeout: fit; but their `why` must drop the fail_request form (F8).
3. Rules without an id: the stand questions pointer and parallel_max come from the C2-4 card body, for which C2-1 has no id form: leave without id, not a finding; the Lead decides with C2-1's owner whether a card-body id is added. The deep-look box rule is A26 STAGE 5 text, so `amend:A26` is right: the report errs calling it card text without an id.
4. refs:A20 to deep-look, exploration without an id: fit -- A26 HOMES amends the C2-1 map; pages_check counts ids, it does not require one per page.
5. "Where your stage writes no bugs, ask or hand it": fit, true before and after A28 (d).
6. Manual-pass holds the first-Then and one-key rules: fit; deep-look still retells (F10).
7. Not carried by choice: fit for A29 lease, A9 probe layout, A28 limits; exploration.md:18 breaks the same rule (F7).
8. Merges: fit; ids kept, no reading lost.
9. No C3-5 default form on these pages: fit by A26's C3-5 line (the exploration goal is a test_plan item); not checked against C3-5 itself.

## Trail
- Read: dispatch r-c24b.txt; the four files and the report (whole); part2b C2-1, C2-4 (with C2-2 keys/edges); part6 A26 lines 29-67 and carry L1-L65; part10 KEYS/EDGES common, A32 amends, A33 (amends, L1, L3, L20, L21), A35 (L4, L5); part8 A28 (d), A29 amends; part4-2 A9; part3 C3-2 table (product set); frame spec D-40 paragraph; factory/RULES.md sections Writing factory code, Universality, One action, Continuity, Changing.
- Sources: perturbations.json; explore-charter.md:8-95; environments.md:10-100; common-rules.md:36-60; qa-runner.md:28-57; qa-automator.md:41, 54, 59; qa-failure-analyst.md:25, 40, 53-55; case-designer artifact-contract.md:74-93; manual_capture.py:2192-2217; package-agents ledger rows PA-22, 29, 34, 47, 200, 266, 274, 366, 367, 452, 455, 535, 562; recon digests A20, A29, A30, slices A9, A22, A25; owner-words W-405JGZ, W-406JGZ, W-495PKP.
- Commands: `git status --porcelain` (empty), `git show --stat 2993b44`; `git ls-files --eol` (LF, as secret-patterns.yaml); `file` (ASCII: no Cyrillic); `grep -i -c` anchors in stand.md: `never switch a branch` 0, `second route` 1, `generated name` 1; sibling greps across t-10065..t-10069 craft pages; verification run:
```
json: JSONDecodeError Expecting value: line 1 column 1 (char 0)
control secret-patterns.yaml json: ok
```
