# C2-3 pages: re-review 2 (fix round 3)

Task t-10080PKP, critic. Fix diff: `git -C /home/user/wt/t-10066PKP diff 97a9357..d3a5ed6` (branch w/t-10066PKP; check-selection.md, automate.md, the fix3 report). Scope: the three items the dispatch names, and whether the diff adds a new rule. No fresh full review.

## Verdict

- overall: blocker -- 1 blocking finding (F1: the rung word maps P19's "component" to the wrong C3-1 rung)
- R1 (test_plan example items): fixed -- check-selection `## Examples`, the test plan example now opens with "Left open by the critic: each point the plan critic did not close, fixed by a later stage where it can be, and the report names what stays." and closes with "Questions to the team, each with the default I go on with, and each proposed test with its reason." Both sit where the C3-5 `test_plan` row puts them (first and last), in the story's words, with no field names. The two tails point to rules the page already has (the proposed-test rule in Craft, `(amend:A26)`; the self-check line "Was a doubt ... covered with a default?" `(amend:A32)`), so they add no rule. `(card:C3-5)` is the Lead's tag, no finding.
- check_group pointer: fixed -- the existing A29 line was reworded in place, so the page still has one pointer, and it now carries the word: "... without proven isolation share one `check_group` by the rule on the stand page, which the person planning and the critic read for it. (amend:A29)". It is one sentence, it names the stand page as the rule's carrier, and its outcome agrees with stand.md (t-10068PKP stand.md, the A29 line: "get one `check_group` and run in the order of its check list. The plan's critic judges this."). One non-blocking fix (F2) on the reader's name.
- rung word: not fixed -- "component" was replaced with `integration`. The rung it should map to is `unit`. See F1.
- new rule in the diff: F1 only. Replacing the owner's word changes what P19's rung (1) covers. No other new rule.
- tests: none -- docs-only diff (two craft pages and a report); no door, no row owed.
- class completeness: walked every hunk against its item. Then walked the neighbours of the rung word on the same axis: automate L13 "shared component" is a risk signal, not a rung, and is correctly left alone. levels L1, L5 and L10 ("the lowest level/rung that can observe the behaviour"). check-selection's test plan example "the fee rounding at the lowest level". check-selection L88 "one check at the lowest level". Search over `factory/` for other "component test" ladder copies: 0 (control below). The reader name in the A29 sentence was checked against A29's wording and the page's own use of "the person" (F2).
- failure_class: capability (F1)
- probe: none -- docs-only gate, no new behaviour in code

## Findings

F1 (B, blocks the merge) automate.md, Craft, the ladder line "(1) an API-level or integration test, if it can observe the behaviour" (the line ending `(refs:A10)`). The C3-1 rung P19's "component" maps to is `unit`, not `integration`. Evidence:
- C3-1 (part3, the `levels` delivery) lists the rungs bottom up: `levels: [unit, api, integration, e2e_ui, manual, exploratory]`. P19 opens "decided bottom-up through the pyramid" and puts "API-level or component" in rung (1), with e2e as rung (2). The only C3-1 rung below `api` is `unit`. `integration` sits above `api`. The new text leaves the bottom rung of the pyramid out of rung (1) and puts the next rung up in its place.
- In the standard testing vocabulary (ISTQB glossary), "component testing" is a synonym of unit (module) testing. This is from memory of the glossary, not fetched in this session: estimate, not verified. The C3-1 order argument above stands without it.
- Concrete failure: check-selection's own example puts "the fee rounding at the lowest level", which is a unit test. A performer that follows automate's ladder finds no unit test in rung (1). It reaches for an API-level or integration test, or it falls to rung (2), end to end. levels L10 tells the same performer "Check at the lowest rung". After the diff, two pages give opposite answers for the most common case, and the page that drifted is the one paraphrasing an owner principle (P19, refs:A10). Before the diff, "component" read as `unit` and the pages agreed.
- The builder labelled this mapping as not proven (report, "Not proven" and "Deviations": "If the Lead prefers `unit`, it is a one-word change"). The claim is answered here: `unit`.
Fix: automate.md ladder line, rung (1): "(1) a unit or API-level test, if it can observe the behaviour". Here "unit" stands for P19's "component" and "API-level" for its "API-level". Do not add `integration`, since P19 does not name it and adding it would be a reading of the owner's word. A check that only an integration test can observe stays on the levels page's "lowest rung that can observe the behaviour". Keep `(refs:A10)` and the rest of the ladder unchanged.

F2 (non-blocking, fix before merge if the round is open anyway) check-selection.md, the A29 line (Craft, the line ending `(amend:A29)`): "which the person planning and the critic read for it". A29 (spec-walk draft PQ32) words the readers as "the stage-3 performer and its critic". On this page "the person" is the human everywhere else ("ask the person", "the person's answer", "one the person tells you how to run"), and the page addresses its performer as "you". Failure: a performer reads that a human must read the stand page for the sharing rule, so it does not apply the rule itself. Fix: "... by the rule on the stand page, which you and the plan's critic read for it. (amend:A29)". The wording was already there before the diff (97a9357 has the same phrase); it is raised because the item rewrote this sentence "as A29 words it".

## Seam and class notes

- The A29 pointer leaves out stand.md's "run in the order of its check list" on purpose: the line points and does not copy, so the order stays on the stand page alone. This is right and is no finding.
- F1's fix touches only the paraphrase. P19 itself (forge/PRINCIPLES.md) keeps the owner's word "component". The factory page maps it onto C3-1, which is what refs:A10 asks of a page.

## Spot-checks

- The fix report's witness claims "questions to the team" at check-selection L39 and L124 and "left open by the critic" at L124. Reproduced: my grep of the page shows L39 (Craft) and L124 (Examples) for the first phrase, and the example line at L124 for the second.
- The report's similar-line claim "no other component-test ladder in `factory/`" was checked with my own search: `grep -rn -i -o ".{120}component (auto)?test.{120}" --include=*.md` over the repo outside worktrees gave 1 hit, forge-rules.1.md (the FR-222 carry row of P19). That hit is also the positive control that the pattern fires. No hit in `factory/`.
- The worktree is clean (`git status --porcelain` printed nothing) and d3a5ed6 sits on 97a9357. The diff touches 3 files: 2 pages, 3+/3-, plus the 36-line report.

## Trail

- Read: dispatch header rr2-c23.txt L1-20; forge/specs/reviews/20261210-c2-3-pages-rereview.md (Verdict, R1, Seam notes); 20261210-c2-4b-pages-review.md (C2-3 sibling note: "A29 asks one line pointing to the stand `check_group` rule"); part3 C3-5 `test_plan` row and the C3-1 `levels` delivery; part2b A29 map line; spec-walk prestart draft PQ32 (A29 new wording); forge/PRINCIPLES.md P19, P28; t-10068PKP factory/craft/stand.md (A29 line, shared-resource example); t-10066PKP check-selection.md (greps for default, questions, critic, person), levels.md (unit/lowest greps); the fix3 report.
- Commands: `git log --oneline -3; git status --porcelain; git diff --stat 97a9357..d3a5ed6; git diff 97a9357..d3a5ed6`; `git show 97a9357:factory/craft/check-selection.md | grep -n A29` (the pre-fix A29 line, with the same "the person planning"); `grep -c -i "\byou\b" check-selection.md` -> 9; the component-test grep above.
- Not done: no probe (docs-only); no ratchet or CI read (no code).
- Handoff path note: the dispatch's owns names /home/user/wt/t-10080PKP/...; that worktree does not exist (`ls` -> no such file). This file is written at the path the Lead's message names, the main checkout's forge/specs/reviews/.
