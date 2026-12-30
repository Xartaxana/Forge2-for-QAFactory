reviewed:5032d60e
verdict: fit_with_fixes

Re-review of the fix round 793da737..5032d60e. All six fixes are in and do what their Fix lines say. Two small fixes remain, R1 and R2. Neither blocks the merge; both belong in this round.

## The six fixes

- F1: fixed -- `lead.go::ledTable` gives an empty table, `run.go::newRunner` refuses it. The refusal names the request, the flow and `resume --choice stop`, which works. Probed with the last row a step in flight, a gate, a dead end and a wait: `status`, `status --task`, a plain start, `start --new` and `start --flow story --new` all go on, and stop ends the request.
- F2: fixed, but its new load check has no test of its own (R1) -- the mark stands on every `sha256` and `bytes` of `runs`, `evidence` and `cases`; `SectionForm` and `checkContent` both read it. The record's own `sha256` is safe: `edit.go::append` calls `checkContent` before `attachDigest`, and a load does not apply the mark. A `cases` row was added and reloaded.
- F3: fixed as its line asked; one word of that line was mine and is loose (R2). Probed: a row id, `plan`, `knowledge:`, `plan:`, `onboard:` and `file:` are taken, "the cart page" is refused; `CHK-1.1` and `CHK-1.2` are taken for a `then` of two, `.0`, `.3` and a bare `CHK-1` are refused.
- F4: fixed -- the name comes from `runner.group` alone, the row loop is gone, and a grouped stage with no name is an error naming stage and number.
- F6: fixed -- one `Record.request` with the old message, the index's pages kept on the runner, one `fill`, the dead branch gone.
- F7: fixed -- m5, m6, m7 and m8 are all killed, with no new test function.

## Findings

**R1. The round blinded an old test row, and its own new check is not held.** `rows/schema_test.go:41` ("writer other") replaces every `"writer": "tool"` of the schema, so it now breaks sections and fields together and accepts any error with "writer" in it. With the section check of `schema.go::checkSection` removed, the row stays green; on 793da737 the same mutant was killed. With the new field check of `validField` removed, `rows`, `record` and `free` stay green too. Only removing both is caught.
Fix (`factory/tools/rows/schema_test.go:41`, not blocking): two rows in place of one. Section: `"writer": "tool",\s+"fields"` to `"writer": "other", "fields"`, want "invalid name, prefix, writer". Field: `"writer": "tool", "readers"` to `"writer": "other", "readers"`, want "invalid field". Tried by overlay: green on the tree, and each row kills its own mutant.

**R2. "a stage" reads as the stage's name.** `about` "test plan", the label of `plan`, is refused and the batch is lost; only the id is taken.
Fix (`factory/tools/rows/schema.go`, `SectionForm`, case `about`, not blocking): "a stage's id" for "a stage", and the same words in `story_test.go::TestStoryBriefs`.

## The builder's siblings

1. `groupSlot` prints an empty check list: leg B2's. Names come from the live checks, so only `all` with no check at all (S1-4), or a group whose checks were staled before a retry, gets there. It must not be an error. Fix line for B2: `cmp.Or(strings.Join(ids, ", "), "none")`, with its test of the group `all` without checks.
2. `pageLines` prints an empty Gives: not a defect. All 33 shipped pages have an Outcome section, `pages_check` warns of a missing one, and the brief still names the page's path and title.
3. `save.go::pathLine` reads the index again: not a defect of this leg. It is the free request's older code, it needs the index's actions, which the runner does not keep, and there an unreadable index is a note, not a stop. B2 opens this function for `handed` and may decide then.

## Verdict lines

- tests: fit_with_fixes -- R1. The new record check is held: `checkContent` put back to `key == "sha256"` is killed.
- class completeness: axes walked: last state of a lost flow, each form of `about` and `obligation`, both homes of `writer`, write against load. Leftovers: R1, R2, sibling 1 for B2.
- DUPLICATION AND CONSISTENCY: fit -- the mark is one home; no second literal of `sha256` as writer-owned (grep over `tools`: the other uses write or verify the digest).
- CODE QUALITY: fit -- no long function, no dead branch left by the round.
- one road: fit -- no route, language or project name in the code.
- factory node: fit -- the round adds no step and no harness word.
- VARIETY: fit -- a lost flow stops only its own request.
- otherwise: a lost flow -> its request alone is refused, with a way out; another `writer` word -> refused at load; own words in `about` -> refused, and the brief now says the form; no group name -> error.
- The caller's `bytes`: refused now, though no code writes it yet. By the letter of the dispatch's `otherwise` that is a blocker; I do not raise it, since the Lead ruled it, part P (P2) orders it, and no shipped text asks a caller for it.
- free request: untouched. The round changes no golden or testdata file, and the brief tests pass.
- ratchets, exclusions: no file under `forge/` changed.
- size: 92 lines added, 53 removed (code and schema data: 55 and 48); I found no cut.

## What leg B2 must know

1. Point 1 of the first verdict changes: the group's name goes in by `r.group`, set before `brief`. Reset it on an ungrouped stage: `groupSlot` ignores it there, but a stale name would reach the next grouped brief unseen. `shown` still has no road out.
2. `newRunner` refuses a lost flow, but `walkNotBuilt` answers first today. When B2 deletes it, add `next` on a lost flow to the F1 row of `TestStartFlow`.
3. `gateFinds` calls `newRunner`, so a waiting story of a lost flow may fail in `status --task` where it prints the gate's debts. My waiting probe had no answer recorded and passed.
4. P2 must fill `sha256` and `bytes` after `checkContent`, as `attachDigest` does.

## Trail

- Read: the dispatch, the first verdict, the fix diff (equal to `git diff 793da737..HEAD`), `story_brief.go`, `lead.go`, `fields.go`, `edit.go`, `files.go`; in part `schema.go`, `run.go`, `next.go`, `state.go`, `entry.go`, `save.go`, the tests, parts S1 and P by grep. Not read: the frame plan, `factory/RULES.md`.
- DoD on 5032d60e, also the control run: build and vet silent; `ok` free 15.881s, rows 0.428s, record 1.664s, exit_check 0.610s, pages_check 0.211s, cmd/factory 0.910s, install 0.066s.
- probe: `go test -overlay`, as the dispatch orders. Killed: m5 (`story_test.go:90`), the old refusal put back in `ledTable` (`:86`), m6 and m7 (`:143`), m8 (`TestStartRowExtra`), the `checkContent` mutant (`record_test.go:486`). Survived: the field and the section writer check, each alone. The section mutant on 793da737 ran in a plain copy.
- CI: no remote branch holds 5032d60e, so there is no run; ratchets unknown here.
- `git status --porcelain` of the worktree prints nothing after all runs. Scratch: /tmp/claude-0/s/647587854664/scratchpad/t-11032EEQ-1.
