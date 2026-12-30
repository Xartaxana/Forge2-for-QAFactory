# Does a running `claude -p` hear a second message while a subagent works (N1 of the live check, L-329JGZ)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

One paid run, 29.12.2026, operated by the Lead. Harness Claude Code 2.1.358, model `claude-sonnet-5-6`, effort medium; `measure/mybooks/live/talk.py` at 345c2a5e6, flags of `card-story.yaml` less the browser, with `Task` allowed and `--replay-user-messages` added for the times. Price private (`total_cost_usd` of the last `result` line, which counts the whole session). Times are UTC, from the stamped raw output and the subagent's transcript; both stay outside the repository.

What was said: at 21:18:28 the task of the spec (one subagent, two waits of 90 s each, then DONE and any text it was sent); at 21:19:10 "Tell it the word MAPLE."

| Question | Answer | Line and time |
|---|---|---|
| (a) did the chat's agent act on the second message before the subagent ended | **yes** | 21:19:12 `SendMessage` to the subagent, 2 s after the word; the subagent ended at 21:21:33 |
| (b) did the word stand in the subagent's transcript before it ended | **yes** | 21:20:01 `queued_command` "The word from the user is MAPLE...", between its first tool result and its second tool call; it repeated the word at 21:21:33 |
| (c) one closing `result` line or several | several: 3, one at the end of each turn of the chat | 21:18:30 (the subagent was started, the turn ended), 21:19:13 (the word was passed on), 21:21:35 (the answer) |
| (d) did the process end by itself on a closed input | **yes**, exit 0 | `end` written 21:22:00, gone by 21:22:01; nothing was at work then |

- The word waits for the end of the subagent's current tool call: here 50 s of a 90 s wait.
- A `result` line does not say that the work is done: the first came while the subagent worked. The chat's agent went on by itself when the subagent ended.
- Not measured: closing the input while a subagent works; a subagent that makes no tool call after the word; a chat with a long history. One run: a direction, not a rate.
