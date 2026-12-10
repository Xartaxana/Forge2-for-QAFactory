# C2-3 pages: re-review 3 (fix round 4)

Task t-10082PKP, critic. Fix diff: `git -C /home/user/wt/t-10066PKP diff d3a5ed6..ce96151` (branch w/t-10066PKP, commit ce96151 on d3a5ed6). The diff touches three files: automate.md (1+/1-), check-selection.md (1+/1-) and the 6-line fix4 report. Scope: F1 and F2 of forge/specs/reviews/20261210-c2-3-pages-rereview2.md, and whether the diff adds a new rule. This is not a fresh full review.

## Verdict

- overall: fit -- 0 blocking findings, 0 non-blocking findings
- F1: fixed -- automate.md, Craft, ladder line: rung (1) now reads "(1) a unit or API-level test, if it can observe the behaviour". This is the exact text F1 prescribed. `integration` is gone and was not re-added. `(refs:A10)` is kept, and rungs (2) to (5) and the tail sentences are byte-identical (word-diff shows only `-an API-level` `+a unit`, `-integration` `+API-level`).
  - Against C3-1: part3's `levels` delivery lists the rungs bottom up, `levels: [unit, api, integration, e2e_ui, manual, exploratory]`. Rung (1) now covers the two lowest rows, `unit` and `api`, and stops below `integration`.
  - Against P19 (forge/PRINCIPLES.md): rung (1) "an API-level or component autotest, if possible". "unit" stands for "component" and "API-level" for "API-level", the mapping F1 asked for.
  - Against levels.md in the same worktree: the line ending `(slices:D1, amend:A32)` says "Check at the lowest rung where the behaviour shows, higher only when nothing lower sees it". The page title says "check at the lowest level where the behaviour shows". With `unit` in rung (1), automate's ladder and the levels page no longer give opposite answers for a unit-observable check, such as check-selection's "fee rounding at the lowest level".
- F2: fixed -- check-selection.md, Craft, the line ending `(amend:A29)`: "... by the rule on the stand page, which you and the plan's critic read for it." This is the exact text F2 prescribed. It addresses the performer as "you", as the rest of the page does, and it no longer names "the person" (the human) as a reader. "plan's critic" matches the page's other critic wording (the test plan example's "the plan critic").
- changed beyond: none -- word-diff over `factory/` shows only the four word swaps above. The fix4 report is a forge report, not a factory page, and states no rule.
- new rule in the diff: none. F1's text narrows a paraphrase back onto the owner's word. F2 renames a reader. Neither adds an obligation, a field or a condition. The "if it can observe the behaviour" clause (P19: "if possible") and "test" (P19: "autotest") were already in the line at d3a5ed6 and are not part of this diff.
- tests: none -- the diff is docs-only (two craft pages and a report), so it has no door and owes no row.
- class completeness: walked the neighbours of both items on their axes. For F1: automate.md "component" and "integration" now occur only in the line-13 risk signal "a shared component", which is not a rung and is correctly left alone. levels.md "lowest" lines L1, L5 and L10 agree with the new rung (1). For F2: the page's critic-reader wording (2 hits for "plan's critic|plan critic", case-insensitive) and its use of "the person" (the human) were checked. No sibling is left.
- one road / factory node: no new mechanism, branch or table. The diff rewords two sentences of existing pages. Nothing new to answer.
- duplication and consistency: none found. Grepped automate.md for `component|integration` and check-selection.md for `plan's critic|plan critic`. Re-review 2 already searched `factory/` for other ladder copies (0 hits).
- code quality: none found -- no code in the diff.
- hygiene: line endings unchanged. CR count is 0 in both pages at d3a5ed6 and at ce96151, and the non-ASCII count is 0 in both pages.
- probe: none -- docs-only gate, no new behaviour in code
- failure_class: n/a (no blocker)

## Findings

None.

## Seam and class notes

- P19 itself keeps the owner's word "component". Only the factory paraphrase maps it onto the C3-1 rung `unit`, which is what refs:A10 asks of a page. No seam with another node is touched.
- Lead's tags (`refs:A10`, `amend:A29`) were left as they were and are no findings.

## Spot-checks

- Fix4 report claim "rung (1) reads ...; `(refs:A10)` and the rest of the ladder unchanged": reproduced by the diff and the word-diff (4 changed tokens in total, all inside the two prescribed spans).
- Fix4 report claim "levels.md L10 'Check at the lowest rung where the behaviour shows' agrees (read, not edited)": reproduced by `grep -n -i lowest factory/craft/levels.md` (hits L1, L5, L10). levels.md is not in the diff's --stat.
- C3-1 rung order: `grep -n "levels: \["` over part3 found the `levels` delivery line with `[unit, api, integration, e2e_ui, manual, exploratory]`. That hit is its own positive control.
- P19 text: `grep -n P19` over forge/PRINCIPLES.md found the P19 line with "(1) an API-level or component autotest, if possible".
- Negative "no other component/integration rung word in automate.md": the same grep hit L13 ("a shared component"), which is the positive control that the pattern fires.

## Trail

- Read: dispatch header rr3-c23.txt L1-17; forge/specs/reviews/20261210-c2-3-pages-rereview2.md (whole); the fix diff d3a5ed6..ce96151 (whole, including the fix4 report).
- Commands (in /home/user/wt/t-10066PKP): `git diff d3a5ed6..ce96151 --stat`; `git diff d3a5ed6..ce96151`; `git status --porcelain` printed nothing; `git log --oneline -3` gave ce96151, d3a5ed6, 97a9357.
- More commands: `grep -n -i lowest factory/craft/levels.md` gave L1, L5, L10; `grep -n -i "levels: \["` over part3 gave 1 hit; `grep -n -A4 P19` over forge/PRINCIPLES.md; `grep -n -i "component\|integration" factory/craft/automate.md` gave L13 only; `grep -c -i "plan's critic\|plan critic" check-selection.md` gave 2.
- Last commands: `git diff d3a5ed6..ce96151 --word-diff=porcelain -- factory` gave 4 removed and 4 added tokens; CR counts over both pages (now and at d3a5ed6) were 0/0 and 0/0; `grep -c -P '[^\x00-\x7F]'` over both pages gave 0 and 0.
- Not done: no probe (docs-only). No ratchet or CI read (no code).
- Handoff path note: the dispatch's owns names /home/user/wt/t-10082PKP/..., and the Lead's message says there is no critic worktree. This file is written at the main-checkout path the Lead's message names.
