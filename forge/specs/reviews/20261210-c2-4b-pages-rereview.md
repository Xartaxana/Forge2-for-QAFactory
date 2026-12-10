# Re-review t-10078PKP: C2-4 second half fix round (verdict 20261210-c2-4b-pages-review.md, F1-F13)

Reviewed: `git -C /home/user/wt/t-10068PKP diff 2993b44..a76c79d` (factory/craft/deep-look.md, exploration.md, stand.md, factory/data/perturbations.yaml, the fix report). Critic, read-only; no git state changed. Scope per dispatch: does each fix do what its finding prescribes, and does the diff add a new rule. The Lead's rulings (JSON syntax under the .yaml name; tags `(card:C2-4)`, `(W-<n>)`, `amend:A<n>`) are not findings.

## Verdict lines
- overall: fit_with_fixes -- F1-F10, F12 (branch taken), F13 fixed; F11 changed beyond (R3); 0 blocking findings, 3 low (R1-R3), none blocks the merge
- F1: fixed -- perturbations.yaml is JSON (`schema`, `note`, `axes`), two-space indent, LF, ASCII; `json.load` ok, 4 axes each with `subject` (part6 K6); comments became one `note` string (the old header's one-road sentence, not a new rule); the oracle and growth sentences dropped as F1 allowed (oracle rule stands at deep-look.md:12)
- F2: fixed -- stand.md:23 "Never switch a branch of a product or tests repository"; my K1 grep -i -c: `never switch a branch` 1, `second route` 1, `generated name` 1, control `zz no such rule` 0; the report's witness names the same run
- F3: fixed -- deep-look.md:8 "The Craft is a set of techniques you choose by the surface and the story's risk; none is owed by count. (amend:A26)"; :13 "For each request and field you take, judge which axis fits the surface." verbatim. The sentence sits as the Craft's lead line, not in Outcome as prescribed: same effect, and it carries its id as C2-1 asks of a Craft rule; not a finding. Class residual: R1
- F4: fixed -- deep-look.md Examples: "requirement 'more than 4 seats is refused with a message'", the first prescribed branch; the oracle now follows from the quote
- F5: fixed -- stand.md:16 the prescribed line verbatim, `(amend:A33)`, no retelling of red-analysis
- F6: fixed -- "The stand is wrong" sentence gone from stand.md:18
- F7: fixed -- exploration.md:18 cut sentence dropped; "A place that needs depth is handed or asked with what you saw, never dug into here." verbatim
- F8: fixed -- request_failure kinds: "the dependency answers an error: ..." and "the dependency never answers: the call rejects and the page must leave its loading state"; the 400-599 range, "empty body" and "dropped at once" are gone
- F9: fixed -- "a client call may not fail on an error status, so the page must look at the status" verbatim; no `fetch` left (grep)
- F10: fixed -- deep-look.md:22 "as the `manual-pass` page says" dropped; the runner's place stays whole
- F11: changed beyond -- line 23 keeps `amend:A35` alone (as prescribed); but line 8's `amend:A9` was dropped before the Lead's ruling the finding reserved (see R3, Q3)
- F12: fixed (branch "tag amend:A33") -- stand.md:19 run-unique sentence now ends `(amend:A33)`, split from `(refs:A30, slices:A9)`; the "tell the test-code owner" half is superseded: test-code.md:23 on main already holds the sentence (R2)
- F13: fixed -- "are in the page itself, not in a summary of it" verbatim
- new rule in the diff: none found -- every added sentence is a prescribed text (F3, F5, F7, F8, F9, F13) or a moved tag (F11, F12, the `(card:C2-4)` ruling); read of every `+` line of the diff against the verdict's Fix clauses
- tests: probe: none -- text and data only, no behaviour code; test: none by the card
- one road: fit -- unchanged by the fix; the `note` keeps "a project's own axes are knowledge entries beside these rows"
- VARIETY: fit -- "no environment" with the attempt kept (stand.md:8); no unknown turned into a pass
- DUPLICATION AND CONSISTENCY: R2 (stand.md:19 twin of test-code.md:23 in the one `tests` context); else none found: grep of `manual-pass`, `excerpt`, `fetch`, `The stand is wrong` over the three pages
- CODE QUALITY: none found: no code in the diff (diff --stat: 3 .md, 1 .yaml, 1 report)
- class completeness: F3's axis walked over every Craft line of deep-look.md for a count mandate (R1 found); F1's sibling data file secret-patterns.yaml loads (control); F12's home walked on main (test-code.md:23, R2); F11's tag source walked against refs:A29's sources (R3)

## Findings
R1 (low; does not block) factory/craft/deep-look.md:14 "Boundary values and classes on every field you meet". The new lead line :8 says no technique is owed by count; this line still owes one per field, the same mandate F3 removed from :13. Its carry row PA-364 (package-agents.5.md) reads "advice -- exploration". Scenario: a deep look that takes three fields of ten is judged short by a critic reading :14 literally, which A26 NOT ASKED forbids. My first verdict named only :13 for this class; the miss is mine. Fix: "Boundary values and classes on a field you take: ...".

R2 (low; does not block) factory/craft/stand.md:19 last sentence "Where the stand cannot be cleaned, tag your data with a run-unique tag and filter on it in every query. (amend:A33)". F12's premise "test-code.md:23 lacks it" no longer holds: main's test-code.md:23 (commit 30ebae0, accepted in 578099f) reads "own data, unique per run (a run-unique tag where the stand cannot be cleaned), ... (amend:A33, owner W-221)", PA-29's home by A33 L9. Both pages are in the `tests` craft set (part3 C3-2 table: "test-case, test-code, manual-pass, exploration, automate, questions, stand"), so one context carries the rule twice against C2-1 "each rule once". Fix: drop that sentence from stand.md:19 (F12's "or move it there" branch, now already done on main); the report's "Tell the test-code owner" line then falls away, so no message is owed to anyone.

R3 (low; does not block) factory/craft/stand.md:8. F11 left line 8 to the Lead (Q3); the builder dropped `amend:A9`, leaving `(refs:A29)` alone. refs:A29's sources (recon-references.md row A29: environments.md:12-16,40-52,76-95) do not hold "a found account is a proposal, never a right" or "no environment": grep -i -c of `proposal|no environment|never a right` in environments.md = 0, positive control `absence means unsafe` = 1. Both sentences come from A9's edges ("key `stand` absent -> ... a found account is a proposal, never a right, A10 list (3); none found -> 'no environment' with attempt (G2.1)"). So two sourced sentences now carry no id of their source. Fix: restore `(refs:A29, amend:A9)` until the Lead rules Q3 (recommendation below).

## Q3 of the first verdict (which id cites A9 edges): recommendation
Both sentences are one edge of A9 (part4-2 A9 "edges", stand absent). A9's `amends:` names C4-4 and stand.py, and C2-4's "Page rules in their own cards" list omits A9, which is why the tag looked unanchored. Recommendation: keep `amend:A9` on stand.md:8 and make the spec agree by one Lead edit, adding "a stand absent (A9 edges: `stand`)" to C2-4's "Page rules in their own cards" list and `C2-4 stand` to A9's `amends:`. The weaker alternative, `amend:A10` (the list (3) A9 cites), covers only the proposal sentence and leaves "no environment" untagged. This proposes; the decision is the Lead's.

## Seam and class notes
- The `card: C2-4` header comment of perturbations.yaml went with F1 (JSON has no comments); the pages keep `<!-- card: C2-4 -->`, the non-blocking header note of the first verdict stands as it was.
- The report asks integration for a forge/mechanisms.json row; outside this re-review's scope, named for the Lead.

## Spot-checks
- json.load of perturbations.yaml: ok, keys schema, note, axes; 4 axes; control secret-patterns.yaml: ok.
- K6 (part6 A26): four axes, each with `subject`: request_failure, keyboard_input, reload_mid_operation, session_transition.
- Hygiene: `git ls-files --eol` i/lf w/lf on all four files; non-ASCII count 0 on all four; file ends with a newline.
- F2 anchors: negative `zz no such rule` 0 beside positives 1, 1, 1 (same grep -i -c shape).
- R3 negative (`proposal|no environment|never a right` 0 in environments.md) carries its positive control (`absence means unsafe` 1, same file and command).

## Trail
- Read: dispatch rr-c24b.txt; first verdict 20261210-c2-4b-pages-review.md (whole); fix report 20261210-c2-4b-fix-report.md (whole); the fix diff (whole); deep-look.md:1-12; stand.md:1-30; exploration.md:1-18; part2b C2-1 and C2-4 lines; part3 C3-2 `tests` row; part4-2 A9 (opening, amends, edges); part6 A26 K6, rows.py refusal line; recon-references.md rows A29, A30; recon-role-slices.md A9; package-agents.1.md PA-29; package-agents.5.md PA-364; main factory/craft/test-code.md:23; old package references/environments.md:10-18, 40-52.
- Commands: `git status --porcelain` in the worktree (empty); `git log --oneline -4`; `git diff --stat` and `git diff 2993b44..a76c79d -- factory/`; `git log -S"run-unique tag where the stand" -- factory/craft/test-code.md` -> 30ebae0; `git merge-base --is-ancestor 30ebae0 7f8b91e` -> not in base; grep -i -c anchors as above; verification run (final, after this file was written) in the hand-back.
