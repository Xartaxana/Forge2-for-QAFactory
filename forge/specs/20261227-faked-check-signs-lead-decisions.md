# Signs of a faked or weakened check: decisions of the track's coordinator

Cloud session c4f4b863, 27.12.2026, record `L-684YTF`, the owner's word `W-846YTF`. Each line is a reversible choice,
"decided by the Lead, until the Architect's check". Spec: `forge/specs/20261227-faked-check-signs-spec.md`; verdicts:
`forge/specs/reviews/t-11181TSQ-faked-check-signs.md` and its re-review beside it; task `t-11181TSQ`.

## The session itself

- D1. The session ran on the Architect-level model, not on the Lead-level model the owner's rule for a cloud Lead
  asks. Its first message said so, with the model's id (the id stands in the chat and in the session's data, not
  here). It went on without waiting, as `forge/CLOUD.md` (Role and acceptance) says, and accepted its workers'
  returns `--by architect`. The builder and the critic ran on their bound models.
- D2. The record was `dropped` in `origin/main`; it is set `in_work` with priority P1 through `worklist.py` in this
  branch, as the task said the Architect did on the owner's computer. No second record was opened.

## The measurement handed over

- D3. Corrected in one place. Sign 1 (a test marked expected-to-fail) IS held by the tests page, under the words
  "known-failure mark" ("Masking is a fail in either direction: a skip or known-failure mark without a reason");
  the search for "expected-to-fail" and "xfail" could not find it. Not held, as handed over: a test taken out of the
  run whole, product code that special-cases a test's input, product code that asks whether a test runs it. The
  searches, their controls and the files hit: the spec, section 1; the critic reran them (its K1).
- D4. So nothing new is written for sign 1 but its false positive, said beside sign 2 (the project's practice on
  an open bug, with the bug it cites), bounded after the critic: no leave to turn off a red of one's own work.

## Where the rules live

- D5. One home for all of it: `factory/craft/test-code.md`, Craft. It is the page the tests critic judges by.
- D6. First decided with no pointer on another page; overturned by the critic's F5, which showed a request ("test
  this merge request", no autotests asked) that never opens the tests page. One pointer sentence now stands on
  `factory/craft/impact-analysis.md`, in the line on what a change is. None on `regression` (run-regression opens
  the tests page) and none on `test-doubles`.
- D7. The product-side signs are looked for only where product code is already read: the change under test and the
  product line a check guards. No sweep of the product's code is asked.
- D8. The critic gets one row of its own in the page index: its list of the tests gone from the run is its own
  comparison, never the author's list. The rest reaches it through the two self-check lines, which the common
  critic row already makes its criteria.

## What is done on a hit

- D9. A test gone from the run with no named home for its asserts, no requirement that went and no reason the critic
  accepts is a finding for the author's round or for the result. It is never a question to the person (`W-649LOQ`).
- D10. A hit on product code changes what the green is said to prove (that value or that mode only, never
  "proven") and is a finding with file and line, a suspected defect of the product. Product code is neither changed
  nor probed.
- D11. Every list in the new lines is open ("for example", "or in any other way"); a removal's reason of a third
  kind is said in its own words and weighed by the critic.

## The process

- D12. No designer: the coordinator wrote the spec (a narrow node; journal line `dispatch_skipped`, designer). The
  critic then returned `blocker` with cause `spec`: three sentences let a masked check pass (F1 a removal counted as
  its own trace, F2 a clause read as leave to skip one's own red, F3 a product flag that switches the checked logic
  off) and the node had no harness answer (F4). All eleven fixes F1 to F11 were taken as worded; none was dropped.
  The re-review returned fit_with_fixes with four wording points, F12 to F15, taken in the same round as worded.
  My reading: the independent drafting context the designer rule asks for would likely have cost less than this
  round; the skip was a mistake of economy, not of result.
- D13. The page search was done by the coordinator itself, not a scout (journal line `dispatch_skipped`, scout): it
  was the task's own re-check of the measurement.
- D14. The fix round went to a fresh builder; the verdict was `blocker`, so the fix diff went back to the critic
  (`re-review: blocker`), not to the coordinator's own check. The last round (F12, F13: two replacements of the
  re-review's exact text) went to a fresh builder too and was checked by the coordinator against that text.
- D15. Examples on the page name a language's own words (a runner's environment read, a settings flag). The page's
  Examples section says a runner and a language there are examples only; no such name stands in a rule or in the
  index row.
- D16. No seeded set and no task with a known outcome were built: it would be code and fixtures, outside a page
  text, and the task said to stop and report if code is needed. It is reported in the pull request.
- D17. The start-load rule (RULES.md, Writing factory code: added text removes at least as much) is not met:
  test-code.md grows from 4103 to 4690 words and impact-analysis.md from 2608 to 2635 (wc -w), and nothing old was cut because the
  existing sentences stay byte for byte. `stage_start_load` is not set, so no threshold is crossed. For the Architect to check.

- D21. Hygiene, the coordinator's own: two scratch scripts that edited the spec and this file were written through
  a quoted heredoc although they hold backslash escapes (CLAUDE.md asks for Write). The results were read back:
  both files are ASCII and the pages equal the spec's section 3 (the accept's witness).

## Acceptance

- D18. How a craft-page change is accepted here: `forge/BOOT.md`, The yardstick (a behaviour change of the factory
  is accepted only by a run on a measured project against the truth table and against the free agent), and
  `factory/RULES.md`, Minimal code (a craft-page line and a check of it on a task with a known outcome).
- D19. Measured in this session: the searches of the pages with their controls; the page checker and the `rows`
  tests after the block's regeneration; the local gates of a push; the CI run of the pull request; the critic's two
  readings of the text.
- D20. Not measured, and not reported as measured: any change of the factory's behaviour. No run on a measured
  project (it needs the owner's computer and the stand); no task with a planted case of each sign and of each false
  positive exists. The record `L-684YTF` therefore stays `in_work` and names the pull request; a merge does not
  close it. The remaining step is the Architect's session's to schedule.
- D22. The record is handed on as `for: architect` with the spec as its `doc`: what is left (the merge, the
  measured run) is not a Lead's to do from a cloud session.
