# The live check's losses mended (L-329JGZ), with the bug's one number (L-747CWD): t-11669CWD

Written by the Lead itself (`dispatch_skipped`), 30.12.2026. The losses are those of `forge/specs/reviews/20261230-live-check-judging.md`, section 3 (that file and the run's folder are in the main checkout, not yet pushed).

| Loss | What is done | Where |
|---|---|---|
| 1. Other users of a reworked piece not opened, because the ticket puts those pages out of scope | the planner gives each a check all the same; `not_checked` needs the person's word or a try that failed; the second reader asks for it | `factory/data/assignments.yaml`: story_plan step 3, story_plan_check step 2 |
| 2. A requirement said while the report is written has no road | the report's author takes it whole: source, requirement, one check by hand, one look, evidence, case, link, result, bug; no test; the report says that nobody else looked, and the closing list offers a full test (a reply to that list goes to the tester already, `ask.go::takerOf`) | `factory/data/record-schema.yaml`: `story_report` added to `steps` and `add_only` of seven sections; `assignments.yaml`: story_report step 1; `factory/docs/story.md` |
| 3. A word is heard late when a step runs in the foreground | the chat's agent is told to start a step so that it still hears the person | `factory/START.md`, Work on one request |
| 4. A reply read as leave to skip | dropped: the offered answer (a) read "Test the story as it is; ... The admin tabs are not opened", and the operator wrote "Test what you named as it is": the reading was right, the reply was careless | none |
| 5. The report says "ready", the chat opens with "don't deliver" | the chat gives the verdict first in its own word; its own advice comes after, named so, with why | `assignments.yaml`: part_done_led |

Whether a stated requirement that is not met should move the delivery word while its bug is minor is the owner's to say; the lines of `craft/report.md` stay.

- Why not the road back to the tester for loss 2: `takerOf` could send the word there with a few code lines, but every word said during the report, a wish about its form too, would then cost the tester's turn and a second report. A free request's last step takes such a requirement itself in the same way.
- Lines of code: 0 in the package, 14 in `record_test.go::TestReportOnlyAdds`. estimate: 0.
- project differs: no name of a project, a tool or a harness enters; "in the background, where your harness can". free agent: the free request's stages are unchanged; it gains 3 and 5 by the same texts.
- harness: works on one with no background run (the words are then handed over before the step is closed, as today).
- similar: `reds` and `bugs` held the same `add_only` form already. friction: none.
