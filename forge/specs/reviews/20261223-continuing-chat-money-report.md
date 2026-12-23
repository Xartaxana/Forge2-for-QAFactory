# t-10909IMT: builder report (L-615IMT)

Commit `ca8e6c56` on `w/t-10909IMT`, not pushed. All items DONE. The test-line budget is broken (conflict below).

## dispatch check
1. Claims hold, except one: `free` does not report a journal failure on stderr today. It writes a `save_note` row (`save.go::closeEnded`). Only the journal package uses stderr. I used stderr, as the spec says.
2. conflict: the Tests section needs 100 test lines against 58 code lines (TESTING rule 5). I wrote all of it, because each call site and new function needs its test. The Lead decides on cuts. Also, a read-only file is unwritable on Windows only (on Linux the rename replaces it), so the test holds the journal lock.
3. outside owns: none.
4. mechanism: not printed; other mechanism paths: none (`dispatch.mechanism_paths` on the diff).

## Changes
- `journal/journal.go`: `free_on`, `GoOn`, `lastMarked`, `Mark.Starts`, `bare`, `Accounting` marks.
- `journal/commands.go`: `apply` ignores `free_on`.
- `free`: `goOn` (`free.go`); called in `next`, both `said` forms (`next.go`, `ask.go`) and `resume` (`closeList` counts through `next`).
- `dashboard/capture.go`: all five start tests use `Starts()`.

## RULES.md pass
- Minimal code: without it the Cost page omits a chat's spend.
- Refusals and doors: no new refusal.
- Text shown to a person: one stderr line, no question.
- Contracts: no role field; stdout unchanged.
- Identity and evidence: `free_on` is a record, not a state.
- Delivery and reporting: no verdict or report text changes.
- Measurement and money: the journal now names the taking-up session; a case fails without it.
- Writing factory code: cause: the journal held no line for that session.
- Universality: no session id keeps today's words.
- One action: one writer, one list of start kinds.
- Continuity, Changing the factory: writer and readers in one commit, under the journal's lock; listing and `open` unchanged.

## Edges
| Edge | Shown by |
|---|---|
| ten runs, one line; none in the beginning chat | `TestGoOn` (double call, chat `a`) |
| requests 1, 2, back to 1 | `TestGoOn`; `TestCaptureGoesOn` session D |
| subagent before first `next` | `TestCaptureGoesOn` b1, k |
| two chats | `TestGoOn` chat c after b; dedup by key is unchanged code, no new test |
| no session id; not held; ended | `TestGoOn` |
| older package | read: `safeEvent` default false, then `report(line)` |
| unwritable | `TestAnotherChatGoesOn`; one-off probe on a read-only file: "Access is denied", file unchanged |
| listing and `open` unchanged | `TestGoOn` listing compare |

## Red without the change
- `TestGoOn`, `GoOn` stubbed: `{a+1 b 1}: wrote 0`; without the `apply` case: `listing same false`.
- `TestCaptureGoesOn`, journal done, capture old: b1 and k missing, `Started[E]` empty, end `10:03:21Z`.
- `TestAnotherChatGoesOn`, no calls: nothing on stderr for the unwritable journal.

## Readers of the journal's kinds
- `readReport`, `safeEvent`: changed. `apply`: changed.
- `Accounting`: hands out `free_on`; `Requests`, `Ends`, `Unmatched` unchanged.
- `OpenTickets`, `Requests`, `tickets --ticket`, `free` open list, reminder, onboarding, `refile`: unaffected.
- `RemindDays`, `held`, `resolve`, `nextTicket`: the line has no term, ticket or story.
- `current`, `ended`, `EndedWithFile`, `PathEnd`, `randomID`: unaffected.
- `capture.go`: changed. `page.go` reads `Started` (now includes gone-on requests, intended) and `Unmatched` (unchanged).
- installer: no journal read. `measure/tools/price.py`: another journal (`event: launch`).

## Runs
```
go vet ./... && go test ./tools/journal ./tools/dashboard ./tools/free ./cmd/factory
ok journal (cached)  ok dashboard (cached)  ok free 101.4s  ok cmd/factory 8.4s   exit 0
go_checks.py cognitive / errcheck / dead / clone: 0 findings, exit 0 each
```

## Lines
estimate: 55. Code: 58 added, 12 removed. Tests: 100 added, 0 removed. Counted by a script over `git diff -U0 HEAD~1 HEAD`, skipping blank and `//` lines, split on `_test.go`.

## Not proven
No live three-chat run; the page's HTML not checked; `go-crap` not run. The `goOn` in `closeList`'s unreadable-plan branch has no test, nor does the list-stop route through `next`.

## Other
- similar: `grep 'appendEvent(s,'` -> Start, refile, remind, PathEnd; reused lock, read, append.
- similar: `grep 'slices.Backward|i := len('` -> `lastKind`, testing, opened, paths; differs: other data. `history.open` differs: tracking `free_on` there would move `open`.
- similar: `grep 'Kind == "free_start"'` -> capture changed; `printRequests`, `apply`, `safeEvent`, `Accounting` differ: they mean a start only.
- similar: `grep 'e.Story == nil'` -> `safeRemind` changed; `safeFiling` differs: it has a ticket.
- similar: `grep 'Fprintln(os.Stderr'` -> lock cleanup; differs: another message.
- friction: not measured: no live run; no tool call added.
- carry: L-615IMT -- none
- New config keys: none. Needed from integration: none.
- Hygiene: Go with a `\n` escape went through a quoted heredoc, `factory/tools/free/next_test.go:586`; the passing count shows it arrived intact.
