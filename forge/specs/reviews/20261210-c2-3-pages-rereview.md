# C2-3 pages re-review (task t-10077PKP, critic)

Reviewed: the fix diff `git -C /home/user/wt/t-10066PKP diff 9d64abb..97a9357` (5 files, +57 -31: the four pages and the fix report) against the verdict forge/specs/reviews/20261210-c2-3-pages-review.md, F1-F14. Scope as dispatched: does each fix do what its finding prescribes, and does the diff add a new rule. No fresh full review.

## Verdict lines

- overall: blocker -- 1 blocking finding (R1: F3 is only partly fixed; the `test_plan` example leaves out two items of the C3-5 row)
- F1: fixed -- levels L9 drops the five-boundary enumeration and the "module-level" router example, keeps the boundary rule (not directory/language/helper/page object; channel, runtime, framework apart; unknown boundary a named gap) and adds "a boundary no default rung fits is written as other with words". Examples L23 and L26 now say "the matching default rung". `grep -i module-level` -> 0 over the four pages
- F2: fixed -- `control that writes` 1 (check-selection L28), `independent channel` 1 (L34), `runs many times` 1 (automate L11); the control `working base` -> 2, the negative control `zz no such rule` -> 0 (my run, below). The fix report attaches the K1 run for A31/A32/A33 with its negative control
- F3: not fixed (partly) -- see R1
- F4: fixed -- `refs:A15` now sits on the "Every Then is observable and has an oracle" rule; the reference-ladder rule keeps only `amend:A15`
- F5: fixed -- "its own list in the factory's data" and "priority is derived from the damage class" are gone; the kind of harm goes in words inside the hypothesis; "The order of work comes from impact and likelihood, never from a priority typed by hand" (refs:D4, refs:A8). Wording as prescribed
- F6: fixed -- the PA-127 line is the last self-check bullet, tagged amend:A32. It is phrased as an instruction rather than a question, like "Seed the defect" in the same list, so I raise no finding
- F7: fixed -- the "Expected from the implementation" bullet is removed
- F8: fixed -- each of the seven doubles is merged or turned into a one-clause question: the walked path (the Craft copy is dropped, the Techniques rule takes "or an equivalent one", the self-check reads "keep to the walked path"); own-requirement Then (the Craft copy is dropped; Techniques keeps the rule, the self-check asks); time tolerance (the self-check points to the server-written values rule); precondition with a giver (a one-clause question); the text-search sentence of L11 is dropped; the levels L11 "prefer the lowest level" clause is dropped; regression L12 is cut to "no regression with the reason, never an empty list"
- F9: fixed -- the self-check merge line points to the levels page; the invented regression L13 is dropped; "only an approved proposed test gets an autotest" is dropped from check-selection, while automate keeps its no-autotest rule
- F10: fixed -- "if the write follows the response" is restored
- F11: fixed -- automate Mocks cites "the expectation-source file's mock answer sources (a source outside them is written as other with words)"; the copied list is gone; "Nothing that stands on invention, common logic or the product's own code" is kept
- F12: fixed -- the two refs:A12 lines are added after the depth rules; the refs:A8 smoke-check line follows the hypothesis rule; the refs:A14 "A relative result asserts both sides; cancelling actions assert after each action" is carried on automate How many tests; "end-to-end code" is restored
- F13: fixed -- "run one sample test through the factory's test runner", with no script name
- F14: fixed -- the forms are `(W-402JGZ)`, `(W-126)` and `(card:C2-3)`, which is the Lead's ruling; "which replaced W-23" and "no id: the owner's word" are gone (grep -> 0). Every Craft bullet on the four pages ends in a tag: 0 untagged against 73/5/14/4 tagged (awk over `## Craft`, below)
- new rule in the diff: none found -- every added sentence traces to its finding's prescription (F1 "other with words", F5 harm in words and the order of work, F12 source lines) or to the Lead's ruling (the perception pointer to manual-pass, a C2-4 page in the part2b map). The new `test_plan` example states no rule beyond the C3-5 row items
- class completeness: walked every hunk of the diff against its finding and the unchanged neighbours on the same pages for leftovers of the same doubles (walked path, own-requirement Then, precondition, autotest clause, level list). No leftover except R1
- probe: none -- text-only pages, no behaviour code to mutate
- failure_class: capability (R1)

## Findings

R1 (B) check-selection.md `## Examples`, the test plan example (line beginning "A test plan in the story's words"). F3 prescribed "the `test_plan` default-form example from those items", meaning the C3-5 `test_plan` row (part3) plus the A26/A9/A2/A7 amendments. The example carries Goal and depth, levels, checks by level (what, requirement, defect expected, impact, mode), techniques and seams, requirements with no check, non-functional, regression, environment, where tests go, requirements added later, decisions, assumptions and exploration. Two row items are missing:
- "Left open by the critic" (each finding travels; later stages fix it where they can, and the report names what stays);
- "Questions to the team". This is also where check-selection's own proposed-test rule (Craft, "put it as a proposed test with its reason among the questions to the team") sends its output.

Failure: a performer who copies this default form gives the person a plan without the questions she must answer before saying yes, and without the critic's open points. That is the same defect F3 named: the page lacks the full form. Positive control: the same `grep -i "questions to the team"` finds the Craft rule on this page and nothing in the example. Fix: add the two items to the example in the story's words, with no field names (for example, "What the plan critic left open, and where each is fixed or named. Questions to the team, each with the default I go on with.").

## Seam and class notes

- The perception pointer names `manual-pass`. That page is C2-4's (part2b map: "manual-pass (C2-4): refs:A18, A19, A21"), so it is not on disk in this worktree yet. The pointer follows the Lead's ruling and is no finding. The C2-4 page must carry the perception rule, and that is C2-4's seam.
- automate's ladder still reads "(1) an API-level or component test". That text comes from refs:A10 and sits outside F1's named lines (levels L9, L26), and outside this re-review's scope, so I raise no finding. I note it for the Lead as the same rung-word axis as F1 (component is not a `levels` rung in C3-1).

## Spot-checks

- Fix report: each of F1-F14 is marked fixed, with the Lead ruling named. The "not proven: manual-pass existence" line is answered above (it is in the map, not on disk yet).
- The worktree is clean (`git status --porcelain` -> 0 lines); the fix commit touches only the four pages and the report.
- Cyrillic: 0 on all four pages, with a positive control (a string holding one Cyrillic letter counts 1). CR: 0 on all four.

## Trail

Read: dispatch rr-c23.txt; the verdict 20261210-c2-3-pages-review.md; the fix report; the fix diff whole; part3 C3-5 Delivers and the `test_plan` row; part2b map line for manual-pass; the references digest row A11 (forge/archive/recon/20261125-forge2-recon-references.md).
Commands (verbatim results):
- `git log --oneline -4` -> 97a9357 on 9d64abb; `git diff --stat 9d64abb..97a9357` -> 5 files changed, 57 insertions(+), 31 deletions(-)
- untagged Craft bullets per page (awk `/^- / && !/\)$/`) -> none; tagged -> 73, 5, 14, 4
- anchors in check-selection: control that writes 1, independent channel 1, working base 2, zz no such rule 0; automate runs many times 1; levels names its risk 1
- `grep -n -i "module-level|component|no id:|replaced W-23|its own list|text search"` -> only automate L13 ("shared component"), L14 (the refs:A10 ladder), and check-selection L24 ("a component's name")
- `grep -c $'\r'` -> 0 on all four; Cyrillic count -> 0 on all four, control 1
- `grep -n -i "questions to the team|left open" check-selection.md` -> L39 only (the Craft rule); the example line has neither
