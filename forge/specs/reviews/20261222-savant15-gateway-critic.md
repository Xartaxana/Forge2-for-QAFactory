# Critic: Savant 1.5 gateway and `run --jobs` (t-10820PUV)

Tree C:/QAFactory/forge2-wt/exam-savant15-1222 at 692c83d2, diff 6dcf7e24..692c83d2 without measure/runs. failure_class: capability.

## Verdicts

measure/tools/chat_gateway.py: blocker -- a malformed chunk after the reply is opened ends the client's stream with no error event (F1)
measure/tools/seeded.py: blocker -- `--jobs 1` no longer stops at the first failed task: the next task is started and waited for (F2)
measure/seeded/arms.yaml: fit -- one data row, same env, unset, key and hello as the two rows beside it
measure/seeded/EXAMS.md: fit_with_fixes -- stale reopening rule and model id (F9)
forge/tests/test_chat_gateway.py: fit_with_fixes -- the retry status set is unguarded (probe survived), and the log is read before it is surely written (F7, F8)
departure, streaming upstream: fit -- it removes the two measured cuts; no [DONE] is a 502, and beaten replies are counted right by Claude Code (spot-check 1)
departure, returning reasoning: fit_with_fixes -- right by the provider's docs as the dispatch quotes them; the store is keyed by a bare tool id (F3)
TESTS: fit_with_fixes -- three rows for the new gateway behaviours, none for `--jobs`, none for a status that must not be retried (F7)
ONE ROAD: fit_with_fixes -- usage in a stream relies on SubQ sending it unasked (F6); no provider or project name in the code's branches
FACTORY NODE: fit -- not a factory node: measure/ is the forge's own exam tool, nothing under factory/ changed
VARIETY: fit_with_fixes -- unknown chunk shapes crash the call instead of getting a named 502 (F1); an absent usage or finish is a named 502
DUPLICATION AND CONSISTENCY: fit -- none found: grepped `def .*retry|RETRY|read_stream|text/event-stream` in *.py of measure, forge, factory; no hit outside the gateway and its test
CODE QUALITY: fit_with_fixes -- no function over 60 lines; the worker writes `rec` after the handler has logged it (F4)
class completeness: walked: chunk shape (content list, null choice, error chunk, no usage, no [DONE]), client gone, idle cap, id reuse; `--jobs` writers (run counter, runs/scores, lot.json, judges/, build, export, snapshot, reuse, cleanup, claim_dir)

## Findings

F1. BLOCKS. chat_gateway.py:342-371 (read_stream), 334-339 (add_call), 547 (work). Surface: chunk shape. A chunk with `delta.content` as a list of text parts raises TypeError; `choices: [null]` raises AttributeError. `work` keeps it as `crash`, and `messages` raises it again. Run:
- not opened: the client sees RemoteDisconnected, no reply; the log line has no `status`;
- opened by a beat: 200, then thinking deltas, then the connection closes. No `error` event, no `message_stop`. The dispatch's edge asks for an SSE error event.
The same list content in a non-streamed reply returns 200 (text_of), so this is also a regression. Fix: use text_of for `content`, and turn any other exception from reading or converting into `Fail(502, "api_error", "upstream reply malformed (<class>)")`, so both reply forms get their error. One test row: opened, then a malformed chunk, last event `error`.

F2. BLOCKS. seeded.py:1168-1170. With one worker the pool thread takes the next task before the main thread sees the exception; `map` cancels only tasks not started, and leaving the `with` waits for the running one. Before, the loop stopped at once. A script of the same shape (ThreadPoolExecutor(1), pool.map, task 0 fails after 50 ms): a later task started in 20 of 20 rounds. (When task 0 failed instantly, 0 of 20; a real task takes minutes.) Cost: a full extra task of paid runs after a failure, and the refusal is printed only after it. With N jobs, up to N more tasks start the same way. Fix: a shared stop flag set in the task wrapper's `except` and checked before each task; or the plain loop when jobs is 1 plus the flag for more.

F3. Fix before merge. chat_gateway.py:542-544 and 147. `kept` is one map for all conversations, keyed by the first tool call id alone. Two conversations whose upstream ids repeat (`call_0`) mix. Run: session A and B both got `call_0`; A's next turn went up with `SESSION-B`. Under 8 parallel runs that is silent contamination of one run by another. Whether SubQ's ids are unique is not measured: the log holds no ids and the runs used --no-session-persistence. So it is not a claim that the exam was affected. Fix: key by all tool ids of the turn plus a digest of names and inputs, or by the session header plus the id.

F4. Fix before merge. chat_gateway.py:374-383, 550-572. When the client leaves during beats, the handler ends but the worker goes on. Run: client closed after 0.15 s, upstream answered 503: 4 upstream calls were made for nobody. The log line has neither `status` nor `retried`, because the worker adds to `rec` after it was written. Fix: an event set when the handler ends, checked before each repeat (`wait` on it instead of `sleep`); log `client gone`.

F5. Fix before merge. chat_gateway.py:22, 484. `srv.last` moves only when a request finishes. One call may now last 3000 s per try, four tries plus 85 s, over the idle cap of 3600 s. A lone long call can then be killed by idle-exit. Run in small: idle 1 s, a call of 2 s in flight, at 1.6 s the server was stopping. Not seen in the exam (longest call 258 s). Fix: do not count idle time while a request is in flight. Also line 398: a TOTAL_CAP cut is reported as "upstream timeout after <--timeout> s", a wrong number.

F6. Fix before merge. chat_gateway.py:200 and 357.
- The body asks for a stream with no `stream_options: {"include_usage": true}`. OpenAI-form servers that send stream usage only on request get "upstream usage missing", 502, on every call (run: a stream without usage gives this 502). SubQ sends it unasked, so its exam is unaffected. The direction is safe, but EXAMS 10.3 offers this road for any OpenAI-compatible API. Whether SubQ accepts the key needs one canary call.
- An error chunk's text is dropped: `{"error": {"code": 400, "message": "context length exceeded"}}` becomes "upstream error inside the stream", and, being a 502, is repeated for 85 s. Fix: put the scrubbed, cut text into the message, as http_error does.

F7. Fix before merge. Tests.
- Mutant survived: `f.status not in RETRY_ON` removed from chat_gateway.py:380, and test_a_cut_stream_is_502_and_retried still passes. Add to that row: with retry on, a 400 reaches the client after one upstream call.
- `--jobs` has no row (grep `--jobs` in test_seeded.py: 0). One row through `run --jobs 2` on two tasks: distinct run ids, every run in runs.jsonl once, lot.json holding every judge run. One for F2: a failing first task, no second task started.

F8. Fix before merge. The IndexError in test_credentials_never_forwarded_or_logged. It is a race between the reply and the log line: `send` writes the whole body with Content-Length, and `finish_rec` writes the log afterwards, in `finally`. The client can read the log in between. The race is in the base too. Measured, 6 x 600 posts of an upstream 400 on each side, alternating: base 5 of 3600 replies came before their log line, head 38 of 3600. The rounds vary widely (head 0 to 14 per 600), so "likelier on this head" is supported and the size is not; why is not established. test_a_cut_stream_is_502_and_retried (test_chat_gateway.py:491) reads the last line the same way, so the diff adds a second flaky place. Fix: log_lines waits, with a cap, for the expected line.

F9. Fix before merge. EXAMS.md 10.3.
- Line 246: "`ms` over 400000 reopens the upstream streaming question (plan Q4)" is stale; this diff answers Q4 with streaming.
- Lines 231, 239, 248 still give `--model subq-savant-1.4` as the command.
- The drafts still say `stream: false`, reasoning dropped, no retries, Q4 decided (a). Add one line there naming the change and L-133, or the test header's "expected from: draft t-9249" points at the opposite.

F10. Fix before merge, small. seeded.py:1168: `--jobs 0` or `-3` silently becomes 1, while `--repeat` below its minimum is refused by name. Refuse it the same way.

## Seam and class notes

- `--jobs` siblings: build, export and snapshot write under a folder named by the run id, which the locked counter makes unique; judges/ files are named by run id; reuse goes through `record`, locked; cleanup and finished.txt run after the pool; claim_dir runs once before it; `ex.prior` is only read. No lost row or shared run id found by reading.
- Invariants touched: AR-27 (an unknown never passes) holds for no [DONE], no usage and an unmapped finish. The commits name no AR-n.
- Served-id latch: kept, set in the handler's thread; a mismatch is raised outside call_retrying, so it is not repeated.
- Key: the beat reply, the SSE error, `error` and `retried` are all scrubbed before any cut. `reasoning` is not logged.
- Ratchet rows and allow rows: none in the diff. CI not read: no PR run was named in the dispatch.

## Spot-checks

1. Beaten replies start with usage 0 and give the real numbers in message_delta. Does Claude Code count them? Yes, on the exam's own data: 186 raw.txt joined to gateway.jsonl by session. modelUsage never equals the log's sum (0 of 186); in 177 runs the gap is exactly 1 to 3 whole calls, and none of those is a beaten call; in 9 runs no such subset of 1 to 3 was found. So the gap is not from the beats. It does mean step (d) of EXAMS L1 ("equal, or the difference named") has a difference to name in result.md; that is outside this review.
2. "One retried call, no unmeasured run": the log agrees on 2636 calls, all 200, one `retried` (a 429), 666 with beats, longest 258312 ms.
3. "Two repetitions fail on the base too": not re-run.

## Trail

- Read: the whole diff; chat_gateway.py 200-760; seeded.py 395-552 and 555-1175; test_chat_gateway.py 1-148 and the new rows; the drafts by grep for stream, reasoning, retry; run_savant15.py 1-80.
- Control run: `python -B -m pytest -q -p no:cacheprovider forge/tests/test_chat_gateway.py` -> `66 passed in 8.27s`; status clean before and after the probes.
- Probe 1 (cut stream accepted): `outcome: invalid`, --old not found exactly once. Probe 2 (error raised after opening): `outcome: invalid`, same reason. Probe 3 (RETRY_ON check removed): control `1 passed`, mutant `1 passed`, `outcome: survived`. The cap of three is used, so no kill is shown for the [DONE] check or the SSE error event; their rows assert both directly.
- Scripts and logs: C:/Users/i_mas/AppData/Local/Temp/claude/s/518356760892/scratchpad/t-10820PUV-1 (gw.py, pool.py, race.py, usage2.py). Local fake upstream only; no live call, key not read.
