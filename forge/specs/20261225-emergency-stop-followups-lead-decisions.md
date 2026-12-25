# Emergency stop, phase 1, the two follow-ups (L-641XKW, L-643XKW): what the Lead decided while the owner was away

Each item is reversible and stands "decided by the Lead, until the owner's word". Cloud session 428b2ba2 of 25.12.2026 led the track on the Architect's model; the owner was away for the whole of it. Where an item was ruled earlier, its home is named and this file only lists it. By her word of 25.12.2026 to the Architect session, a list like this one is read by the Architect first; to her goes only what the Architect cannot decide.

## What a person sees

- D1. **Words do not choose at a ceiling.** `go_on` lets the factory spend up to the same amount once more, so the person's own words go with `go_on` only when the reply names it: the word, or a plain "go on" in any language. A reply in their own words that names neither `go_on` nor `stop` runs no `resume`: the two words are shown once more, and what was said is kept and goes with the `go_on` when it comes. An ordinary dead end differs on purpose: there own words alone mean `retry`. Home: `forge/specs/20261225-ceiling-words-brief.md`, K4; the reading of "names go_on" is finding 2 of `forge/specs/reviews/20261225-ceiling-words-spec-review.md`. To undo: one sentence of the row `part_ceiling_end`.
- D2. **Who gets the words.** Every step handed out after that `go_on`, to the end of the request: later stages, checkers, pages, returns, answer turns, a step handed again after a cut. A retry's words keep going to their own stage alone. Home: the brief, K2 and K3.
- D3. **The text a step reads** tells it that what the person left out is no missing work: not done, not asked for, no step returned for it, and named in the final answer as left out by the person. Home: `forge/specs/20261225-ceiling-words-spec.md`, section 4.
- D4. **`stop` takes no words**, at a ceiling as elsewhere: there is no later step to read them. `--file` with `stop` or `without` stays refused. Home: the brief, K5.
- D5. **A number is not words.** "Make it 200 steps" is kept at once by `factory free ceiling`, before any `go_on`; the words file is never read for a number or a choice. Home: the brief, K6; finding 1 of the plan review.
- D6. **Words too long for the record are refused, at a ceiling and at an ordinary dead end alike.** Measured on today's code: a words file of 1 MiB given with `retry` is written, and after it the request can be neither read, continued nor stopped (`forge/specs/recon/20261225-ceiling-words-probe.md`). Now the words may take at most half of the room the request's record has left; the refusal names the way on (the long text into a file of the project, its substance in fewer words). This changes the present `retry` door for words of about half a megabyte and more. Home: the spec, item 5 and question Q1; finding 4 of the plan review.
- D7. **A refused answer leaves no trace.** Before, a refused `free resume` still wrote this chat's line for the Cost page; now nothing is written until the answer is taken. Home: the spec, item 6; finding 3 of the plan review.
- D8. **`free status` does not show the words**: it does not show a retry's words either; a step reads them in its brief and the record keeps them. Home: the spec, item 8.
- D9. **The Factory page after a ceiling stop** (L-641XKW): a checker's gap stays on the page whether the person then goes on, stops at the ceiling question, or the request ends there in comparison. The record named "a row that holds the key `ceiling`"; the Lead narrowed it to a stop row (`dead_end` or `stopped`) that holds the key, so a row of an unknown kind changes nothing, as on the rest of the page. An ordinary stop right after a gate still takes that gate's gap off the page, as before: not this record.

## How the work was done

- D10. **One pull request, not two.** The cloud session may push one branch only (`claude/clever-edison-bc0652`); the task allowed one pull request where the second change builds on the first. The two changes are separate commits on disjoint paths, so either can be reverted alone.
- D11. **No code critic for L-641XKW.** The dispatch named five test rows with their expected values; the Lead ran the four that must fail against the old reader (all four red) and the whole package against the new one. A critic is owed only where a named edge has no such check (`forge/COORDINATOR.md`, Acceptance).
- D12. **No second pass of the plan critic.** Its verdict on the spec was a blocker by one shipped text, with replacement text for all six findings; the design stood. The Lead wrote them in word for word; the fixes change texts and one measure, no architecture (`forge/COORDINATOR.md`, Critic gate).
- D13. **Questions of the designer ruled by the Lead**: Q1 (refuse over-long words on both doors) after the probe; Q2 (keep every test row although tests outgrow the code).
- D14. Accepts are written `--by architect`: the session ran on the Architect's model (`claude-fable-5-2` by the host's session data).
- D15. One probe test of 20 lines was written and run by the Lead on a scratch copy and committed nowhere (journal line `dispatch_skipped` under t-11018GJT).

- D16. **The fix round of the code review was checked by the Lead, not sent to the critic again.** The verdict (`forge/specs/reviews/20261225-ceiling-words-code-review.md`) was fit with three fixes, each without new logic; the fix commit f8f677a6 holds the review's replacement text letter for letter in three files and adds no function, branch, state or write path (border 0 against the reviewed head d89848e7). The walk is the section below.
- D17. **The code is larger than the estimate said, and stays.** The estimate was 45 lines; the first commit added 72 lines gross. The critic counted like against like (net of the lines removed: 54) and named nine lines to cut; after the cut the net is 45. Tests are 186 lines against about 110 expected: every row is an edge of the spec, none was cut (Q2).
- D18. **Two snags of the builders were dropped, not parked.** The test-line number against "every row of the spec": the rows win, the estimate was low (the critic's point 9). The names `go-cognitive` and `go-errcheck` refused by `go_checks.py`: the Lead's own paraphrase in the fix dispatch, the dispatch tool prints the right command.

## The fix round, walked by the Lead (border 0)

Fix diff: `git diff d89848e7 f8f677a6`, three files, 12 lines added, 16 removed.

- fixed: finding 1, `ceiling_test.go::TestCeilingWordsRefused` -- the session is `chat-c` before the taken `go_on`, the last mark must be `free_on` of `chat-c`. Run by the Lead with the `goOn` line of `answerAt` taken out by a Go overlay: `--- FAIL: TestCeilingWordsRefused ... a taken answer counts no chat`; with the line in, the package is green.
- fixed: finding 2, `run.go::withWords` and `free.go::wordsFit` -- the review's six and four lines; the guard and the switch became one `if`, the two error checks one `cmp.Or`.
- fixed: finding 3, `free.go::answerAt` -- the comment.
- tests: the one new assertion fails on the named mutant; no other test line changed.
- one road: still one writer (`answerAt`) and one reader (`withWords`) of the words.
- factory node: `project differs:` and `free agent:` of the spec are untouched by the fix.
- otherwise: a row of another kind, an unknown choice or words that are no text is still skipped by the one `else if`.
- VARIETY: nothing is read that was not read before.
- architecture: no producer or reader added.
- DUPLICATION AND CONSISTENCY: the fix removes a repeated guard; none added.
- CODE QUALITY: both functions got shorter; the comment is true again.
- siblings: `TestRetryWithTheirWords` and `TestNeedSaved` are in the green package run, unedited.
- class completeness: the untested taken side was the one place the mutant survived; the refused side had its rows.
- ratchets, exclusions, `remains:` doors: none touched.
- probe: one mutant, by the Lead, killed.

## What was left out, and where it waits

Nothing new is opened by this track but the one record that carries this list to the owner (L-646GJT); the two records it took (L-641XKW, L-643XKW) are closed. Seen on the way and not this track's: an ordinary stop while a request runs, right after a gate that let something through, still drops that gate's gap from the Factory page (the page's own spec asks for it; test row "stopped while it ran after a gate of its stage").
