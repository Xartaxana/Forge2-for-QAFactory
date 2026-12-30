# t-10910IMT: review of L-615IMT (A: `8d4f03f0..ca8e6c56`) and two texts (B: `b4ed55ec..683bd112`)

Verdict: fit_with_fixes

- A, journal event `free_on`: fit_with_fixes -- the real run's money is exact; F1 is wrong money after a request's end
- B, question head: fit_with_fixes -- F2
- B, `craft/manual-pass.md`: fit_with_fixes -- F3
- B, `craft/bug.md`: fit -- true, and clear alone
- `factory/START.md` item 2: fit -- F7 is small

## Findings

Blocking: none.

Should fix, in this round (none blocks the merge):

**F1. Work done in a chat after another chat ended the request is counted for the ended request.** `dashboard/capture.go:308` (`callerUnit`): a unit sees only its own marks, so chat B's `free_on` has no end when chat C writes the `path_end`.
Run: A begins, B goes on, C ends at 10:03. B's requests at 12:00 and 13:00, each after a new message, land in the request "ended 10:03". Before the diff B was not read at all. The beginning chat A already has this fault on the base; the diff extends it to every chat that goes on.
Fix, tried in a clone: after the sort, for each start bound whose request has `c.acc.Ends[id]` at or after it and before the next bound, add `bound{Ends[id], id, false}` and sort again. The later work of A, B and C then goes to `no ticket`, the by-turns case is unchanged, and the dashboard package's tests pass. Add this case as a test row.

**F2. The head says "closed: do not ask it again" where the factory has just said to ask again.** `free/ask.go:149` (`askedText`). Run: a write permission question answered "yes, allow it". `said` prints "words settle nothing: show them the offered words (allow, deny) once more"; `free status` then prints "question 1, closed: do not ask it again". A chat that takes over reads only the second, so the permission is never recorded.
Fix: share the condition of `wordsNote` as one helper, and give that state its own head, such as "answered in words, no option chosen yet". Add a test row.

**F3. "Press twice with a person's gap" misses a real double click.** `craft/manual-pass.md:13`. Run in Chromium through Playwright:
- `dblclick()`: clicks 1 ms apart, `dblclick` fires.
- `click()`, 150 ms, `click()`: two clicks, no `dblclick` event.
- `click({clickCount: 2, delay: 75})`: clicks 161 ms apart, `dblclick` fires.

On a feature opened by a double click, an agent following the line sees nothing happen and reports a false bug.
Fix: add "as one double click with a pause inside it where the tool can (a click count of 2 with a delay); two separate clicks do not make the page's double-click event".

Small:

- **F4.** Refused `said` commands still write the line: `--checker 9 --page 1` (`next.go:380`) and `--question 1` with a missing file (`ask.go:402`). The spec asks for it after the refusals. Fix: call `goOn` after `writeSaid` / `saidWrite` succeeds.
- **F5.** `GoOn` reads through `read`, so one broken journal line prints "invalid line 1 skipped" at every `next`. Fix: `readReport` with a silent report.
- **F6.** `capture.go:562` (`end`): a request begun with no session id and gone on with by a real chat changes from "end unknown: no session id" to "open, until ...". An end from a printed session names no request, so "open" may be false. Fix: keep `printed` true once any start is printed.
- **F7.** `START.md` item 2: a person who used `--name` must repeat it, or the old command stays beside the new one. Add "with the same `--name`".
- **F8.** On a stopped request an unanswered question reads "open". `said` there answers that no stage reads the words. Fix with F2.
- **F9.** The commit and the report name no AR invariant, though the diff touches the reader of AR-27 and AR-28 (`capture.go:187`). Fix: name them in the fix round's commit.

## Answers to A

1. **Real data.** Exact match with the harness's last result line of each chat:

| Chat | Page | Harness |
|---|---|---|
| 1aff74a0 | [private], 152 requests | [private] |
| 7a212b57 | [private], 33 requests | [private] |
| both | [private] | [private] |

No model request of the two chats stands outside; no key is counted twice. Without the lines, 32 requests of 7a212b57 were under `no ticket` and 1aff74a0 was not read.
The dispatch's premise on 082981c0 does not hold: its transcript is found. The profile's place is `~/.claude/projects/*/{session}.jsonl`, any folder, by session id; it lies under the `story-1` folder. It adds [private], all from 11:14 to 11:25 of this request. The page says [private], "agree", and no "no model request found".

2. **Labels.**
- Person between `status` and `next`: the `status` request stays under `no ticket` (the spec's non-goal).
- Two requests by turns: each stretch goes to the last named one.
- `free_on` after the end: `GoOn` writes none.
- `next` by a subagent: counted by reach-back. If the chat still has another request running, the whole subagent goes to that other one, as on the base.

3. **Placing and locks.** `goOn` never runs inside the request's lock; `PathEnd` takes the journal's lock inside it, and nothing takes them the other way, so there is no deadlock. Twelve parallel `next` and one `stop` finished in 2.1 s. A stale lock holds each command 10 s, then it works and names the file to delete. Accepted commands that write none: `status`, `ask` (as the spec says).

4. **1.1.0** (81d98702, installed in a throwaway project): `journal tickets` and `refile` print "invalid line 2 skipped", "invalid line 3 skipped" and work, exit 0. The page is built with [private] and the warning "invalid journal lines [2 3] skipped". The request stays `open`.

## Standing questions

- tests: fit -- both mutants killed; expected values come from the spec by hand; no duplicate row; F1 has no row. `closeList`'s unreadable-plan branch is untested, as the report says.
- one road: fit -- no harness, language or project name in the code.
- factory node: fit -- `project differs:` and `free agent:` are answered; no session id keeps the old words.
- DUPLICATION AND CONSISTENCY: F2 (a second reading of "answered"); else none found: grepped `free_start`, `free_refile`, `Starts()` over factory, forge, measure.
- CODE QUALITY: none found: read every changed function; none over 60 lines, LF kept.
- VARIETY: fit -- an unwritable journal stops nothing and is said.
- judgment moved into code: none. Ratchet raises: none seen in the diff.
- seams: fit -- additive; listing and `open` unchanged (run).
- builder's claims: `similar:` and the readers list hold by my grep.
- CI: no pull request and no run on this branch; the ratchets are unproven until one exists.
- class completeness: every reader of a journal kind walked (`readReport`, `safeEvent`, `apply`, `Accounting`, `lastMarked`, `printRequests`, `capture.go`); the end of a request seen from another chat is F1.

## Trail

- Clone at `ca8e6c56` in `scratchpad/t-10910IMT-1/clone`; probes in `zz/`, the F1 trial in `fixtry/`, throwaway projects in `proj/`. The run's own folder was only read.
- Control: `TestGoOn` and `TestCaptureGoesOn` green.
- probe 1: `journal.go`, `ended(...)` dropped from `GoOn`, `TestGoOn`: `outcome: killed`.
- probe 2: `capture.go`, bound starts only on `free_start`, `TestCaptureGoesOn`: `outcome: killed`.
- Two earlier calls were `invalid` (my probe file made the tree unclean): no mutant ran. That is four runner calls, one over the cap of three.
- Not run: the full `free` package, live chats, the page in a browser.
