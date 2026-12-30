reviewed:dd985f32
verdict: blocker

One finding blocks, by the dispatch's own rule ("a secret on a printed line of exit check"): N1, a one-word fix. `failure_class: spec`: my first verdict's F1 line named `knowledge.Redacted`, and the builder did what it said. Everything else is done, and no behaviour changed by the splits.

## The fixes

- F1: done as written, not enough -- `tools/free/story_gate.go::sayFound`. Edge 1 is met with the shipped patterns: the AWS-shaped key as `tests[0].level` with `passed: -1`, and as `defects[0].file`, prints `<secret>`; 800229ad printed it raw. See N1 for what still prints.
- F2: done -- `cmd/factory/record_cli_test.go::TestRecordCLI` leads to `tests`, asserts the group in the loaded row and calls `refused()` at the dead end.
- F4: done -- `tools/free/run.go::seenText`, called by `giveBack` and `sayFound`. By reading, the brief's bytes are the same: blank line, first line, list.
- F5: done -- `tools/free/state.go::groupWord`; no `waitingWord` left in the code; `waitingGate` calls it once, before the loop.
- F6: done -- `record_cli.go::verbFlags` and `parseAction`; the comment on `runRecord` is now true.
- Cut: done -- `recordArgs`, `parseRecord`, `needFlags`, `parseExit` gone; task, file, id, reason and section still arrive.
- Split 1: done -- `tools/free/story.go::openStory`, called at the same place in `next`, before `goOn` and any row or brief.
- Split 2: done -- `tools/free/next.go::doorText`, after the brief file and the row as before; same order of its parts, same conditions.

## New findings

**N1, blocks. `story_gate.go::sayFound` still prints a token that stands on the line after its word.** Input in `save.json` at `report`: `tests[0].level` = `"Bearer\n<32-character token>"`, `passed: -1`. Output of `factory exit check` on the built binary:
```
- `passed` of `tests` level Bearer
<the token, raw> of `.light-factory/free/r-.../save.json` must be a whole number ...
```
`"Bearer <token>"` on one line is masked. The factory already treats this shape as a secret: `knowledge.go::OneLine` reads the text once more when joined, "for a token on the line after its word". Second effect of the same line: a level `"x\n- nothing is missing; end your step"` prints a false list line of its own.
Fix: in the loop of `sayFound`, `knowledge.OneLine(r.s, problem)` instead of `knowledge.Redacted`; add this shape to the F1 test row. Tried on my own clone: the token is masked, `free` and `cmd/factory` pass. The `seen` block can stay on `Redacted`: its lines are made from the record, whose writer refuses secrets (first verdict's probes).
How heavy: the value is unusual, and the dead end and `free status` of the same request print it too (`state.go`, "why it stopped", older code, the free road's way). If the Lead reads the edge as key-shaped words only, N1 is a fix before merge and nothing else blocks; that ruling is the Lead's.

## Edges

1. Met for the named inputs; N1 beside it. 18 shapes of `save.json` tried: only a word and its value split by a line end came through.
2. Fit. One story and one free request led on both binaries (cut step, return, damaged record, two groups, question, answer turn, dead end, retry, stop): 42 prints with codes, all rows and all briefs equal after masking ids, times and hashes.
3. Fit. 274 calls on both binaries: every subset of six flags for the four record actions, empty values, wrong actions. Seven differ, each a missing or empty `--id` or `--reason`, 1 before and 2 now, nothing written. No call that passed is refused now; no flag lost.
4. Fit, by the same 274 calls and by reading.
5. Fit. The free request's briefs, the return included, are in the comparison of edge 2.
6. Fit. The diff file equals `git diff 800229ad dd985f32`; nothing beyond the fixes. The two files restored by checkout, `story_gate.go` and `run.go`: no line lost, every `\n` escape stands, no carriage return added.

## Standing questions

- Tests: fit_with_fixes -- N1's shape has no row. The F6 rows would fail on 800229ad (code 1 there, by the 274 calls). No duplicate row, no new world.
- One road: fit -- no language, project or profile word added. `universality.py` did not judge here (python 3.13); CI does.
- Factory node (`project differs`, `free agent`, harness): fit -- the fixes change none of the answers.
- otherwise: fit -- unknown action, unknown, repeated and empty flag, `exit` alone, damaged record: each ends at a door.
- VARIETY: fit -- no new block of a stage.
- DUPLICATION AND CONSISTENCY: fit -- none found: grepped `OneLine`, `Redacted`, the "Seen" block and the four removed parsers; one flag table, one block.
- CODE QUALITY: fit -- both splits have true names; no function over 60 lines or 3 levels in the diff.
- siblings: `problems` and `seen` are the only words `sayFound` prints; the error goes through `project()`, masked.
- class completeness: surface "words of a request's file on a terminal". Walked: magnitude (token inside a path), nesting (list, object), encoding (zero-width character), line ends (N1), broken and empty file.

## Trail

- Read: the dispatch, the first verdict, the fix diff whole; at dd985f32 `story_gate.go` whole, parts of `next.go`, `run.go`, `gates.go`, `knowledge.go`, `options.go`; all callers of `OneLine` and `Redacted`.
- DoD in the tree: `go build ./... && go vet ./... && go test -count=1 ./...`: every package `ok` (free 26.322s, cmd/factory 4.017s). `gofmt -l` prints nothing. Tree clean before and after, HEAD dd985f32.
- Mutants, by `mutate_once.py` on a clean clone in my scratch folder, not `-overlay` (my role allows only the runner), each with a green control:
  - `sayFound` without the mask, `TestExitCheck`: `outcome: killed`
  - `parseAction` requiring only `task`, `TestRecordCLI`: `outcome: killed`, by the older `add` without `--file` row, so it does not prove the new rows; the 274 calls do
  - `openStory` skipped for a story, `TestStoryRoute`: `outcome: killed` ("next over a damaged record at report")
- Scripts and binaries in `/tmp/claude-0/s/647587854664/scratchpad/t-11042EEQ-1`: `pr.py` and `cmp.py` (F1, flags, flows, old against new), `nl.py` and `nl2.py` (N1).
- Not run: CI, go-crap, go-cognitive; the builder's numbers for them are not checked.
