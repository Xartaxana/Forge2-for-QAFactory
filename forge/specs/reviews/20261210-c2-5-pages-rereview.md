# Re-review t-10075PKP: C2-5 fix round (red-analysis, bug) ae92660..2724c4e, branch w/t-10069PKP

Scope: I checked only whether each fix does what verdict 20261210-c2-5-pages-review.md prescribes (F1-F12), and whether the diff adds a new rule. This is not a fresh full review.

## Verdict lines

- F1: fixed -- bug.md:14 now reads the verdict's prescribed sentence word for word: when the bug place is a folder under a product root, the bug is written under the story folder until the person says yes to that folder. The page no longer sends a draft into a product root (A2).
- F2: fixed -- bug.md:22: "the expectation it breaks and its source, quoted in their own words; with no source it is an observation or a question". The C3-8 kinds are not copied. The trailing ", not a bug" is the old page's own words, so it is not a new rule.
- F3: fixed -- the red-analysis bullet with two readings and the person's words is gone, and the budget bullet stays (now :79). Both halves still stand at questions.md:42 in t-10065PKP, which I read. Neighbour note: R1.
- F4: fixed -- the bug.md:13 sentence about a contradicting practice is dropped and the template sentence stays. Its home, questions.md:21, still holds it.
- F5: fixed -- the suspicion sentence at bug.md:23 is dropped. The first half stays, as A33 L15 wants. The rule still stands on red-analysis (analyst Techniques).
- F6: fixed -- the shared-cause sentence at bug.md:45 is dropped. "lists each manifestation ..." and the pointer to red-analysis stay. Links are still content of the bug (bug.md:15). The home is red-analysis.md:69, as the verdict recommended.
- F7: fixed -- red-analysis.md:43 now reads "never on a Then having passed".
- F8: fixed -- red-analysis.md:29 now carries `(amend:A31)` only.
- F9: fixed -- red-analysis.md:16 now reads "when you found nothing, say why, and what you tried when you have it" (the verdict's wording). "what was tried" is optional again, and the quoted token is gone.
- F10: fixed -- :33 reads "the red or its green proves nothing". :49 adds "(a test written to the implementation can only pass: its green is no evidence)". The extra clause is the analyst source line the verdict quoted, so it is not new.
- F11: fixed -- :54 and :67 read "a project knowledge entry for red analysis".
- F12: fixed -- forge/specs/reports/20261210-c2-5-fix-report.md names AR-1, AR-2, AR-27, AR-28, AR-29. The verdict allowed "the report or the commit body"; the commit body names none, which is allowed.
- changed beyond: none that counts as a finding. Three changes go past F1-F12, and none adds a rule. (a) `(card C2-5)` became `(card:C2-5)` at bug.md:51, :54, :55. This is the Lead's tag ruling, and the dispatch says it is no finding. (b) bug.md:41 gains the pointer "(the control experiment, red-analysis page)". That is the verdict's Answer 5 recommendation, word for word: a pointer, not a rule. (c) The new fix report file.
- new rule in the diff: none -- I read every + line against the - line it replaces and against the verdict's prescribed text. Every added clause is either prescribed text, the old page's words, the source quoted in the verdict, or the tag form.
- overall: fit_with_fixes -- 0 blocking findings, 1 that does not block (R1). The F1 blocker is cleared.
- class completeness: I walked F3's neighbours in the same artifact: the section heading that held the removed bullet (R1), and red-analysis:24/:25, which still send a silent requirement to the person. I walked F4/F5/F6's homes: questions.md:21 and :42 (t-10065PKP), red-analysis.md:23 and :69. All still hold their rules. Encoding: no Cyrillic and no CRLF in the three changed files.
- probe: none -- docs-only craft pages; no new executable behaviour.

## Findings

R1 (does not block; fix in this round, one line), red-analysis.md:77. The heading "### Where a question goes" now covers one bullet only, at :79: "An analysis you could not finish when the budget runs out is listed by name with why." No question rule is left under it. An executor who looks there for the question path finds a budget rule, so the heading now names the wrong thing. The heading was not touched; the F3 removal emptied it, so this is a neighbour of F3, not a new rule. Fix: rename the heading to fit its one bullet, e.g. "### When the budget runs out". Keeping the old heading would also need a pointer to the questions page, and that is a sentence the verdict told the builder to drop, so renaming is the clean fix. The Lead decides.

## Seam and class notes

- The verdict left node N-1 (tag form) and the mechanism-list home (Answer 1) to the Lead. The fix report says so in its last line. That is correct, and it is not a residual of this round.

## Spot-checks

- Moved rules are still present at their homes. `grep -n -i "person's own words|both readings|contradicts testing logic"` on t-10065PKP questions.md hits :21 and :42. In this tree, the same grep shape over factory/craft hits red-analysis.md:24 ("both readings"), which is the positive control; it does not hit the removed bullet.
- F1 and F9 match the verdict's prescribed sentences word for word; I read them in the diff.
- Cyrillic count 0 and CRLF count 0 on bug.md, red-analysis.md and the fix report. Positive control: owner-words.yaml gives 73903 Cyrillic characters.

## Trail

- Read: dispatch rr-c25.txt; verdict 20261210-c2-5-pages-review.md in full; `git -C /home/user/wt/t-10069PKP diff ae92660..2724c4e` in full, including the fix report; red-analysis.md:70-84.
- Commands:
  - `git status --porcelain` in t-10069PKP: empty output.
  - `git log --oneline -5`: HEAD 2724c4e "C2-5 fix round: apply critic verdict F1-F11 ...", parent ae92660.
  - `git diff --stat`: 3 files, 33 insertions, 17 deletions.
  - `git log -1 --format=%B`: no AR ids in the commit body.
  - grep for `card:C2-5`, the control-experiment pointer, the "Where a question goes" heading and the red-analysis:25 rule: hits at bug.md:41, :51, :54, :55; red-analysis.md:25, :77.
  - The Python Cyrillic/CRLF count above.
  - The grep of t-10065PKP questions.md above.
