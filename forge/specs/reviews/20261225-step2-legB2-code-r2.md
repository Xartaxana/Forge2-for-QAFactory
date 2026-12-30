reviewed:0ecdc1fe
verdict: fit_with_fixes

Re-review of the fix diff df1e832d..0ecdc1fe. No road to `done` with a problem left appeared, no free print moved, no story is stranded. Two small new fixes, F6 and F7, neither blocks.

## The first verdict's fixes

- F1: done -- `story_test.go::TestStoryRoute`, `refused("report")` over a good `save.json`. With the early read removed (m3) it is red: "next over a damaged record at report: <nil>".
- F2: done -- `story_gate.go::storyLeft`, `ask.go::askText`, `next.go::door`, all through `story.go::named`. Probed: `The step "tests b" stopped` in the question and in `status`; "Stage tests b asked the person".
- F3: done -- `due.go::StoryPredicates` is gone, no caller left. Its name stays in the comment at `exit_check/story_rules.go:25`, which leg B3 takes.
- F4: done -- the comments over `run.go::deadEnd` and `run.go::gate` say what the code does.
- F5: done -- the commit names AR-19 and AR-23 and how each is kept.
- cut 1: done -- `story.go::groupsOf` does both reads; `owed` and `notLed` use it.
- cut 2: done -- one `maker` in `storyLeft`; `part` and `fill` render through the same `RenderBrief`, and the probed `why` is word for word the base's.

## New findings

**F6. The refusal of a row with no group word names no way out, and no test holds it.** `story.go::groupName`. Input: group b's `stage_start` row without `group_name`. `next` prints "free: the rows name no group for group 2 of the stage tests, so its gate cannot judge it", each time. `status` offers only `next` again. After a retry no gate is running, so the words are also wrong there. Mutant m2 (the refusal dropped) leaves the whole `tools/free` package green.
Fix (`story.go::groupName`, not blocking): end the text with `end it: factory free resume --task <id> --choice stop`, as `run.go::newRunner` does, and say "so the step cannot go on". Add one row to `TestStoryDeadEndInAGroup`: take the word out of b's row, expect the refusal with that command, then run it.

**F7. A group word with a line break splits the label.** `story.go::named` puts the word in raw; `notLed` puts the same kind of word through `OneLine` in the same sentence. Input: `check_group` "two\nlines". Output: `The step "tests two` / `lines" stopped`, twice in one question.
Fix (`story.go::named`, not blocking): `ledLabel(r.led, st.ID, knowledge.OneLine(r.s, group))`. The step's row keeps the word as written.

## The new logic

- Can the refusal strand a story? No. Probed with the word missing at the gate and after a retry: `status` works and `resume --choice stop` ends the request in both. The base refused in both places too (after a retry, in the brief). The one changed case is a cut between the `gate` row and its dead end. By reading: the base asked with a bare label, and its `retry` then met the brief's refusal, so `stop` was the only real way there as well.
- The factory cannot write such a row itself: the brief refuses an empty word before `hand` writes the row. Only a damaged or edited rows file has one.
- The comment on `groupName` ("the empty word would read every group's rows") is true of `story_rules.go::sees`. Today's one predicate, `leavesFilled`, compares the group exactly, so m2 gave a return and not a pass.

## The three sibling labels

- `next.go::hand` (ceiling stop): right; `freeRow` carries only the id and the label.
- `run.go::gate` (`changes`): right; the label reaches the question's `blocks` and the debt line.
- `ask.go::openList`: right but idle. A story asks its list only at the last stage, `report`, which has no groups. Optional cut: put `st.Label` back.

## The Lead's ruling on comparison mode

Agreed: the `why` is a reason and should not name the group. But a stopped story leaves the reader without the step: "findings" is missing, of which group is not said. Proposal for leg B3, which edits `state.go`: `view` prints the step through `ledLabel` for a stopped story only.

## Other places with a bare label

Besides `state.go::gateFinds` and `state.go::waitingGate`: `ceiling.go::doneSteps` prints "tests 1" (known, L-648EEQ). `state.go::stepLine` and `entry.go::standsAt` name the group, but raw, as in F7. The dashboard's `factory.go::row` files rows under the stage id alone.

## Verdict lines

- tests: fit_with_fixes -- F6. The rest is not weaker: the damaged record is now checked at two stages.
- F3's two tests: fit -- `checkGateRows` ties `gatePairs` to the shipped rows both ways, so comparing the map with those rows holds what the deleted function held. A second story pair would need a row and break the count of 10.
- class completeness: axes walked: missing word (gate, retry), quotes, `%(task)s`, line break, mode, print site. Leftovers: F6, F7.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- F7. `groupName` is the one reader of the word by number.
- CODE QUALITY: fit -- no long or deeply nested function.
- one road: fit -- no stage id, group word or project name in the code.
- factory node: fit -- `project differs:` and `free agent:` stand in the fix dispatch; nothing names a harness.
- VARIETY: fit -- any word is led and printed; a missing one is refused, never guessed.
- otherwise: missing word -> refused, `stop` works (F6); word with a line break -> led, label split (F7); mode other than live -> `stopped`.
- free request: fit -- `named` returns a free stage unchanged; no free test or golden is in the diff, and all pass.

## Trail

- Read: the dispatch, the first verdict, the fix dispatch, the fix diff whole (byte-equal to `git diff`), `story.go` and `story_gate.go` whole, the touched parts of the other files and the label readers, both story test files in part. Not read: the frame plan and part S2.
- DoD on a plain copy of 0ecdc1fe: build and vet silent; `ok` free 21.750s, pages_check 0.207s, exit_check 0.497s, record 1.414s, rows 0.325s, cmd/factory 0.763s.
- probe: `go test -overlay`, `-run TestStory`; control `ok` 4.651s. m1 (`named` drops the group): killed by `TestStoryBriefs` and `TestStoryDeadEndInAGroup`. m2 (`groupName` never refuses): survived, also over all of `tools/free` (`ok` 18.252s). m3 (early read removed): killed by `TestStoryRoute`.
- Behaviour probes: scratch tests on 0ecdc1fe; the wordless row, label and question ones on df1e832d too.
- Not run: CI, `go_checks.py`.
- `git status --porcelain` of the worktree prints nothing. Scratch: /tmp/claude-0/s/647587854664/scratchpad/t-11039EEQ-1.
