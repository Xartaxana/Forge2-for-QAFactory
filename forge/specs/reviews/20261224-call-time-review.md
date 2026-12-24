# Code review: a call written again with no time keeps its time (t-10939IMT, L-609IMT)

Reviewed: a761c4eb (branch w/factory-page). While I read, 49a0fabf landed on top of it: one comment, the harness's name taken out. CI and the probes ran on 49a0fabf; the code is the same.

20261224-call-time code: blocker -- 1 blocking (F1: CI is red on `children`), failure_class: capability; F2 and F3 are fixes of the same round, neither blocks alone

The fix itself is right. On a frozen live session the page's totals are equal before and after, and only subagents' rows moved.

## Empirics

One live session was copied to a home folder of my own (main file 200,861,481 bytes, 214 subagent files) with a copy of the run `live17`. Its package data was replaced by the branch's, because the installed copy did not load. Both binaries read the same frozen files. "Old" is the first parent, 6dd614bd.

| | old | new |
|---|---|---|
| request: rows (caller + subagent) | 570 (407 + 163) | 707 (407 + 300) |
| no ticket: rows (caller + subagent) | 7251 (2196 + 5055) | 7114 (2196 + 4918) |
| all rows | 7821 | 7821 |
| request, USD | 57.4472 | 68.8435 |
| no ticket, USD | 589.0498 | 577.6534 |
| all, USD (exact fraction) | 129299387957/200000000 | the same fraction |
| all tokens: in / out / cache read | 15810 / 9782359 / 1298541555 | the same |
| all tokens: cache write / 1h write | 33227151 / 13976268 | the same |
| tool calls; waits (request, no ticket) | 11735; 65 (9, 56) | the same |
| records with no usable time | 9335 | 0 |
| warnings | 72 | 0 |

- 137 rows moved, all of them subagents' rows, all from `no ticket` to the request. The set of model requests is the same (one hash over all requests), so none is lost or counted twice.
- Independent check of the labels: I removed every record without a time (34,160) from a copy. The OLD binary on that copy gives a page byte for byte equal to the NEW binary's page on the full copy.
- A second effect the commit does not name: the 9335 "records with no time" fell to 0. The page prints that count beside active time and waits, so those cells are cured too. 9335 is exactly the number of repeated calls (1549 in the main file, 7786 in subagent files).

## Do the other records without a time disturb anything?

No. The new binary gives the same page, byte for byte, with those 34,160 records and without them. By number:

- Persons' messages: `api-request-blob` holds messages with the role user, but the reader asks the record's own `type`, which is not `user`. Waits are equal.
- Tool counts and requests: none of the 9795 blobs has a usage field, so none becomes a request or adds a tool name.
- Spawns: ids are kept once per file, and no call id stands in two files (0 of all ids).
- Search by a printed id (`holdsPrinted`): a later copy does overwrite the kept command, and the command text differs in 626 Bash copies. In the main file all 1799 repeated calls stand after their real result, so the answer is already found by then. No effect.
- The other 14 kinds without a time have no `message` field.
- Limit: a line over 16 MiB would count as unread. The longest line today is 1,652,712 bytes.

## Findings

F1. **Blocks. CI fails: `go-cognitive::16 dashboard (*capture).children`, the limit is 15** (`capture.go:440-484`; pull request 165, run 51643987791, job quick-c). The two new `if`s of this commit (`l.untimed`, `untimed > 0`) raised it.
Fix: count in a helper from `got`, which already holds each child's label: `untimedNote(session, got)` in place of the removed `spawnNote`.
Tried in a scratch copy: `children` is 13, dashboard tests green, the page of the frozen session unchanged.

F2. Fix before merge. **The same defect stays in two other places of the reader.** Surface: a value kept by a key and overwritten by a later record that has no time. None of the files on this machine reaches it today (every usage record has a time; 46 Codex files, 1014 calls, no id repeated), so no number is wrong now.
- `transcript.go:382`, `take`: a waiting call gets the request's time even when that is empty. Input: call at T1, then its usage record with no time -> the call's time is "" (should stay T1).
- `transcript.go:542-552`, `keep`: a request written again with no time. Same `out` -> `End` is "" and the answer's length is lost. Larger `out` -> `At` and `End` are both "", so the row goes under `no ticket` with "no date" for a price.
Fix: `ToolAt[c.id] = cmp.Or(q.At, st.read.ToolAt[c.id])` in `take`; in `keep`, after `old := ...`, `q.At, q.End = cmp.Or(q.At, old.At), cmp.Or(q.End, old.End)`.
Tried: all three inputs then keep their time; both packages as before.
- Same place, not covered by those two lines: call at T1, usage T2, the call again with no time, usage T3 -> the call's time becomes T3 (should stay T2). Fix, not tried: `take` remembers the ids it has already given a time and leaves those alone.

F3. Fix before merge. **Two behaviours of the commit have no test; both mutants survived.**
- "The time read first stays" with two different times. With `if at != ""` (the last time wins) `TestTranscript` is green: the new row has only T1. Add a third call, first at T1 and then at T2, to that row, expected T1. Real data has no such call (0 of 9335).
- The warning counts only subagents with no launch time. With every subagent counted `TestPageUntimed` is green, because both children of its world are untimed; a search of the package's tests found no other that would see a false warning. Add a third child with a timed call to that world; the line must still say 2.

Proposed code of F1 and F2 (without the last item of F2): `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10939IMT-1/proposed.diff`

## Edges

- time then none; none then time: time kept (test row; mutant A killed)
- two different times: the first stays (tried); no test, F3
- a call with an empty id: still counted as one record with no time and bounds nothing; `records` and `spawnLabel` unchanged
- spawns: unchanged, one id once
- held calls: unchanged by this commit; F2 is the old gap
- Codex: its call time still comes from the next request; no repeated ids and no records without a time in 46 files
- a nested child: 35 of depth 2 in the session, they follow their parent. The warning counts only the child whose own launch has no time, as before
- several untimed children: one line with a number (test, 2)

## Verdict lines

- fit to the dispatch: fit -- totals equal, only such subagents' rows moved
- tests: fit_with_fixes -- F3; the defect's own row is killed by mutant A
- red before the fix: not attached by the builder; mutant A is the old behaviour and gives a real red, not an import error
- class completeness: fit_with_fixes -- walked: `tools`, `take`, `keep`, `holdsPrinted`, `Spawns`, `said`, `seen`, `got`; open: `take`, `keep` (F2). Forge's own readers are safe: `retro.py` and `trail.py` skip a record with no time (`transcript_rows`), `band.py` keeps the first
- DUPLICATION AND CONSISTENCY: fit -- none found: grep of `ToolAt`, `ReadTranscript`, `Transcripts(`, `addOnce(` over `factory/`; one reader, one consumer; `spawnNote` removed with its only call
- CODE QUALITY: blocker -- F1; `children` is 45 lines
- one road: fit -- the rule asks only whether a time is there. a761c4eb named Claude Code in a comment of the shared reader; 49a0fabf removed it
- a factory node: fit -- a defect fix, no new node: nothing differs by project; works on any harness whose profile gives `at`, with no profile change; the answers stand in the Codex price spec
- architecture: fit -- AR-27 and AR-28 are named; a call that never had a time still reads as unknown and is named on the page
- VARIETY: fit -- an unknown launch time stops nothing: its rows go under `no ticket` and one line says how many
- ratchet raises: none in the diff
- the warning's sentence against its code: fit -- the names of the files are gone from the line; the number replaces them

## Probes

Runner `forge/tools/mutate_once.py`, `--root` on a clean clone of the branch in my scratch folder (the branch's worktree was not to be written); each control green.

- A `transcript.go` `if st.read.ToolAt[id] == ""` -> `if true`: `TestTranscript`, outcome: killed
- B the same line -> `if at != ""`: `TestTranscript`, outcome: survived (F3)
- C `capture.go` `if l.untimed` -> `if true`: `TestPageUntimed`, outcome: survived (F3)

## Trail

- `git show a761c4eb`, `git show 49a0fabf`; `transcript.go` whole; `capture.go` 42-130 and 130-745; `page.go` 278-345; `page_test.go` through the diff; `capture_test.go` 470-510; `data/hosts/claude-code.yaml`, row transcript; the Codex price spec, N1-N3
- `go test -count=1 ./tools/dashboard ./tools/host_adapter` on the clone: `ok factory/tools/dashboard 13.966s`; `host_adapter` fails only in `TestProfileNotRegular` ("A required privilege is not held by the client", the known symlink right)
- `go vet` of both packages: clean
- `gocognit@v1.3.0 -over 12`: before `16 dashboard (*capture).children`, with the proposed fix 13
- `gh run view 51643987791`: headSha 49a0fabf, failed jobs quick-c (go-cognitive only) and all-green
- both trees `git status --porcelain`: empty after the work
- Scratch, with the frozen private session: `C:/Users/i_mas/AppData/Local/Temp/claude/s/851190401379/scratchpad/t-10939IMT-1` (`home`, `home-strip`); it can be deleted after the fix round
