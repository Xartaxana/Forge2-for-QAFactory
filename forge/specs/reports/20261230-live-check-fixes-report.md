# The live check's losses mended (L-329JGZ), with the bug's one number (L-747CWD): t-11669CWD

Written by the Lead itself (`dispatch_skipped`), 30.12.2026. The losses are those of `forge/specs/reviews/20261230-live-check-judging.md`, section 3 (that file and the run's folder are in the main checkout, not yet pushed).

| Loss | What is done | Where |
|---|---|---|
| 1. Other users of a reworked piece not opened, because the ticket puts those pages out of scope | the planner gives each a check all the same; `not_checked` needs the person's word on those very places; many alike are one check; the second reader asks for it | `factory/data/assignments.yaml`: story_plan step 3, story_plan_check step 2 |
| 2. A requirement said while the report is written has no road | the report's author takes it whole: source, requirement, one check by hand, one look, evidence, case, result, bug; no test; the report says that nobody else looked, and the closing list offers a full test (a reply to that list goes to the tester already, `ask.go::takerOf`) | `factory/data/record-schema.yaml`: `story_report` added to `steps` and `add_only` of six sections; `assignments.yaml`: story_report step 1; `factory/docs/story.md` |
| 3. A word is heard late when a step runs in the foreground | the chat's agent is told to start a step so that it still hears the person | `factory/START.md`, Work on one request |
| 4. A reply read as leave to skip | dropped: the offered answer (a) read "Test the story as it is; ... The admin tabs are not opened", and the operator wrote "Test what you named as it is": the reading was right, the reply was careless | none |
| 5. The report says "ready", the chat opens with "don't deliver" | the chat gives the verdict first in its own word; its own advice comes after, named so, with why | `assignments.yaml`: part_done_led |

The delivery word (the owner, 30.12.2026, W-985CWD and W-986CWD): when something asked for does not hold by a bug no graver than medium, the report no longer says ready: what is left with the person is to accept that risk. No fifth word (built in 9bf5d14ce, taken out on the second word): the third line of `craft/report.md` now reads "once you finish what is left with you", a check or a risk; "left with you" gains a sixth kind; the recorded word stays `ready after your checks`, and the free request's last brief says what it covers. No code.

- Why not the road back to the tester for loss 2: `takerOf` could send the word there with a few code lines, but every word said during the report, a wish about its form too, would then cost the tester's turn and a second report. A free request's last step takes such a requirement itself in the same way.
- Lines of code: 0 in the package, 14 in `record_test.go::TestReportOnlyAdds`. estimate: 0.
- project differs: no name of a project, a tool or a harness enters; "in the background, where your harness can". free agent: the free request's stages are unchanged; it gains 3 and 5 by the same texts, and 1 by one sentence of `factory/craft/impact-analysis.md`.
- harness: works on one with no background run (the words are then handed over before the step is closed, as today).
- Invariants touched, by name: AR-1 (who may write a section is a data row), AR-10 (what the report step is asked it is told at entry), AR-14 (one writer per row: `add_only`). The record's data rows name who may write a section (its readers: the gate, the trace, the chain, the count of added requirements; walked with the live record). No code, no new branch.
- otherwise: a late word that changes and does not add -> the older row stays and the report says the later word took its place; a harness that does not wake its chat -> the step runs in the foreground; a request with no verdict -> nothing is said of one; the project's own bug number -> kept; a risk refused -> "not ready" (the Lead's reading of the owner's word); accepted in part -> each risk by itself; left unanswered -> the word stays, the question stays open.
- After the review `forge/specs/reviews/20261230-live-check-fixes-review.md` (blocker, two blocking): its texts R1 to R16 are put in as written; after the second, `forge/specs/reviews/20261230-live-check-fixes-review-2.md` (blocker, one blocking in each part), R17 to R28.
- similar: `reds` and `bugs` held the same `add_only` form already. friction: none.
