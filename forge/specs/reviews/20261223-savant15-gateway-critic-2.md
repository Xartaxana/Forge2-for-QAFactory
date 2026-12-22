# Critic, re-review: Savant 1.5 gateway and `run --jobs` (t-10822PUV)

Tree C:/QAFactory/forge2-wt/t-10821PUV at 461e9314, diff 38246034..461e9314. Overall: fit_with_fixes, 0 blocking. Both blockers of the first verdict (F1, F2) are gone.

## Verdicts

F1: fit_with_fixes -- every malformed upstream shape tried is now a named 502, and after a beat an SSE `error` event; on the request side one shape still drops the connection (N1)
F2: fit -- a flag set inside the task wrapper stops every later task; the row fails on the old code
F3: fit_with_fixes -- sessions no longer mix; inside one session repeated ids still send a wrong string (N2), and the key now needs the whole turn back in one message (N3)
F4: fit_with_fixes -- no repeat after the client left; the log line can lose the upstream's own error (N4)
F5: fit_with_fixes -- a busy server does not idle-exit and the cap message is right; the row does not guard "idle time counts from its end" (N5)
F6: fit -- `include_usage` is sent; the error chunk's text reaches the reply, scrubbed before the cut
F7: fit_with_fixes -- the 400 row and both `--jobs` rows exist; one assertion passes for the wrong reason (N6)
F8: fit_with_fixes -- the two named rows wait for the line; three key-in-log rows still read the log too early (N7)
F9: fit -- the stale Q4 rule is gone, the commands say 1.5, both drafts carry the note
F10: fit -- `--jobs 0` and `-3` are refused by name before any result folder
residual (a), ids repeated inside one session: fit_with_fixes -- a finding, not a residual: N2
residual (b), non-streamed client that leaves: fit -- drop: at most three spare calls, and the handler has nothing to write until the reply, so noticing it needs socket polling
residual (c), TOTAL_CAP message without a row: fit -- drop: run by hand, 504 "upstream timeout after <cap> s"; a message text does not earn a row
residual (d), serialised arm calls in the `--jobs 2` row: fit -- drop: the limit is the fixture's stdout redirect; counter, row files and lot.json are still written from two threads
malformed request is a 400: fit_with_fixes -- the right direction, one exception class missing (N1)
TESTS: fit_with_fixes -- [DONE] check and SSE error event both killed; one mutant survived (N5); weak assertions N6, N7; no duplicate row
ONE ROAD: fit -- no provider, model or project name in a branch; `include_usage` is sent to every upstream alike
FACTORY NODE: fit -- not a factory node: measure/ is the forge's own exam tool, nothing under factory/ changed
VARIETY: fit -- an unknown reply shape is a named 502, an unknown request shape a named 400 except N1
DUPLICATION AND CONSISTENCY: fit -- none found: grepped `def (run_tasks|malformed|stream_error|log_line)|ThreadPoolExecutor` in *.py of measure, forge, factory; only the diff's own lines
CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels, no dead branch
class completeness: walked: exception paths of Handler.messages (request conversion, worker, beat write, reply write, log write), chunk shapes (12), stores keyed by an upstream id (`kept` only; `latched` is keyed by model), log readers in the test file

## Findings

None blocks the merge. All are small and belong in this round.

N1. Fix before merge. chat_gateway.py:618. Surface: exception classes of request conversion. A tool id with a lone surrogate (`"\ud800"`) makes `hash_id` raise UnicodeEncodeError, a ValueError, which the `except (TypeError, AttributeError, RecursionError)` misses. Run: client sees RemoteDisconnected, log has only `{"event": "error", "class": "UnicodeEncodeError"}`. Fix: add ValueError to the tuple (`Fail` is not a ValueError, so its own 400s stay).

N2. Fix before merge. chat_gateway.py:578. Run: two turns of one session both with id `call_0`, reasoning `turn-1` and `turn-2`; the next request sends `['turn-2', 'turn-2']`. The provider asks for the string unchanged, and the wrong one goes up with no trace. Whether SubQ repeats ids is not measured. Fix in one line, erring to "send none": when the key already holds a different string, store `""` (falsy, so nothing is sent, and it stays so). One row: two such turns, both sent without `reasoning`.

N3. Fix before merge, by measurement. chat_gateway.py:147. The lookup needs all tool ids of the turn in one assistant message. Run: a two-tool turn returned as two assistant messages gives `[None, None]`; the old key would have found the first. Many turns are of this kind: 1719 of 2636 replies in the exam's gateway.jsonl called more than one tool. Claude Code is believed to return them merged (estimate, not verified). If not, most reasoning silently stops going back. Fix: one Claude Code run against a local fake upstream with a two-tool reply (no paid call), or make the canary line of EXAMS.md 10.3 L1 stricter: `reasoning_sent` equals the number of earlier tool turns with reasoning in that session, not just "above 0".

N4. Fix before merge. chat_gateway.py:562. `rec["error"] = "client gone"` overwrites an error already recorded. Run: upstream 400 "context too long", client's socket dead at the write; the log line is `"error": "client gone", "status": 400`, the cause lost. Fix: write `client gone` into its own field, or append it to the existing error; adjust the F4 row to match.

N5. Fix before merge. test_chat_gateway.py:576. Mutant survived: `self.server.last = time.monotonic()` (chat_gateway.py:513) replaced by `pass`. The comment over the row says "idle time counts from its end", but the row looks at `stopping` at the instant of the reply, before the watch's next 0.2 s tick. In use, the gateway would exit right after any call ending 3600 s after start. Fix: wait about 0.5 s after the reply, then assert not stopping.

N6. Fix before merge. test_chat_gateway.py:502-503. `chunks(..., done=False)` has the default finish `tool_calls` with no tool call, which is a 502 even with [DONE] (run: "upstream finish_reason tool_calls not mapped"). So the first assertion proves nothing about the cut; under the [DONE] mutant it still passed and only line 508 failed. Fix: `finish="stop"` in both cut replies.

N7. Fix before merge. test_chat_gateway.py:148, 158, 394. These assert that the key is absent from the log right after the reply, the same race as F8. When the line is late they pass without having looked at it. Fix: `log_line(...)` before the check; the `gate` rows have their own log and `log_line` reads `world.log`, so pass `gw` there.

## Seam and class notes

- Invariants: AR-27 (an unknown never passes) is touched and holds; the commit names no AR-n, as in the first round.
- Latch: with retries on, a wrong served id costs one upstream call, the second request none; the same after a beat. Not retried.
- Key: absent from every reply and from the log across all shapes tried, including error text with the key across the 500 cut.
- An error chunk that is permanent (for example code 400) is still a 502 and repeated for 85 s. The first verdict asked only for the text, so this is a note.
- Ratchet and allow rows in the diff: none. CI: no pull request exists for w/t-10821PUV (`gh pr list --state all --head` gives `[]`), so no ratchet has run; the Lead opens a draft PR before the merge.

## Spot-checks

1. Builder's "70 passed": reproduced, 70 passed in 15.27s. "331 passed" for seeded: not re-run (two minutes); the new rows and code were read.
2. F2 by reading: `failed.set()` runs in the pool thread before the future carries the exception, so one worker cannot pick the next task first. A task already running with `--jobs N` finishes, as ruled.
3. F5 by reading: `last` is set before `busy` drops, under one lock; `busy` returned to 0 after all runs, dropped connections included.
4. `--jobs 2` row is not empty: it opens lot.json, which only `keep_judge` writes.

## Trail

- Read: first verdict; whole fix diff; chat_gateway.py and test_chat_gateway.py whole; seeded.py run_tasks, run, keep_judge.
- Status clean before and after the probes and at the end; HEAD 461e9314.
- Probes, mutate_once.py `--root` this tree, target measure/tools/chat_gateway.py:
  1. `if not done:` -> `if False:`, test_a_cut_stream_is_502_and_retried: `outcome: killed` (line 508, `assert (502 == 200)`).
  2. SSE error write -> `pass`, test_a_malformed_reply_is_a_named_error: `outcome: killed` (line 540, `'content_block_delta' == 'error'`).
  3. `self.server.last = time.monotonic()` -> `pass`, test_idle_exit_waits_for_the_request_in_flight: control `1 passed`, mutant `1 passed`, `outcome: survived`.
- Scripts: C:/Users/i_mas/AppData/Local/Temp/claude/s/518356760892/scratchpad/t-10822PUV-1/p.py and q.py; local fake upstream only, no live call, real key not read.
