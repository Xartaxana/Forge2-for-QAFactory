# The money of a chat that goes on with a request (L-615IMT)

Task: a request taken up by another chat shows that chat's spend and time on the Cost page as its own.

## Fact (live check cut-3, 23.12.2026, 1.2.0 candidate)
Request r-bff061e3 was begun by session A, taken up by session B (two checkers and the last stage ran there) and ended by session C. The journal holds two lines: `free_start` of A and `path_end` of C. Session B stands nowhere, so the page says "no model request found in the hand-outs of free_check" and "... of free_final", [private] USD for the request; the chats' own result lines say 2.1 times that for B and C together.
`dashboard/capture.go::units` reads only sessions the journal names; `callerUnit` makes a bound that starts a label only of `free_start`.

## Change
1. `tools/journal`: a new event kind `free_on` {at, session, request}: "this session goes on with this request". One writer `journal.GoOn(s local.Store, request string) error`, under the journal's own lock, last mark read there. It writes when all hold: the session has an id (not `printed:`); the request stands in the journal and has no `path_end`; the session's last mark (`free_start`, `free_on`, `path_end`) does not already name this request as going on (so: no mark, a mark of another request, or an end). Else it writes nothing and returns nil. `safeEvent` accepts the kind only with a valid request id and every other field empty.
2. `tools/free`: `next`, `said` and `resume` call it once each, after the request was found and its refusals passed, before the work of the command. `status` and `ask` do not. An error of the journal never stops the command: the work matters more than the count; it is said in one line on stderr as the neighbours of that kind are (find how `free` reports a journal or dashboard failure today and use that road).
3. `Accounting` hands the kind out in `Marks`; `Ends`, `Requests`, `Unmatched` do not change.
4. `tools/dashboard/capture.go`: a `free_on` bound starts a label like `free_start` (`bounds`, `started`; `end` where it looks for the last start of the request). One helper says "a mark that starts", used in every such place; no second list of kinds.

## Edges
- The same chat runs `free next` ten times: one line at most, and none in the chat that began the request (its `free_start` is its last mark).
- Chat A begins request 1, then request 2, then goes on with request 1: `free_on` for 1; the requests after it count for 1, those before stay with 2.
- A chat goes on with a request by a subagent before its first `free next` (status, then the step, then `next`): the existing reach-back of `label` covers it when no person spoke between. Prove it with a test.
- Two chats at once on one request: each has its line; a model request is counted once by its key.
- No session id: no line, the page says what it said before.
- A request the journal does not hold, an ended one: no line, no error.
- An older package that reads the new line: names it an invalid line and goes on (its reader does that today: check by reading, not by changing it).
- A journal that cannot be written (read-only file): the command does its work and says so once.
- `free tickets`, `refile`, the reminder, the open list, the installer: every reader of the journal's kinds is walked; a `free_on` line changes nothing in them, or the report says what and why. The listing "last moved" and the state `open` must not change.

## Tests
Journal: one table for the writer's cases above, one row per case. Free: `next`, `said`, `resume` from another session write one line; `status` none; an unwritable journal does not stop `next`. Dashboard: a request of three sessions as in the fact above (A begins, B goes on, C goes on and ends): each session's requests stand under the request and its stages, and no "no model request found" line; the A-1-2-1 case. Every new test is shown red without its change.

## Not in this node
The time and money of a chat before its first command with a person's message between; the first chat's transcript when a project folder was moved.

project differs: nothing here depends on the project; a harness with no session id keeps today's words.
free agent: it has no such count; nothing is asked of the agent, the commands it runs anyway write the line.
estimate: 55
