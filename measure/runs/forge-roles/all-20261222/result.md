# The single exam, set `all`, SubQ Savant 1.5, bare arm, 22.12.2026 (L-133)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

The owner's order of 22.12.2026: the model `subq-savant-1.5`, no forge rules, the same exam the other models took. 62 tasks, 88 items, 61 intact passages, 3 runs per task; 186 of 186 runs measured. The arm with rules (W-355) was not run.

| bare arm | solved, rule `all` | rule `majority` | runs caught of 264 | false alarms of 61 |
|---|---|---|---|---|
| claude-fable-5-2 | 70 | 74 | 222 | 7 |
| claude-opus-5-5 | 68 | 74 | 220 | 6 |
| subq-savant-1.5, judge of 02.12 | 61 | 64 | 193 | 4 |
| subq-savant-1.5, today's judge head | 59 | 63 | 189 | 3 |
| claude-haiku-5-5 | 54 | 62 | 183 | 5 |
| claude-sonnet-5-5 | 51 | 63 | 180 | 6 |

The comparable Savant row is the first: the other models' rows of 02.12.2026 were judged with that prompt and reader (commit 60dea6db). Carriers: `compare.py scores-old-judge.jsonl`, `compare.py`, `table-all.txt`, `table-majority.txt`. The two judges differ on 5 of 447 score rows, each time today's head marks `missed`.

On the 57 tasks unchanged since 02.12 (without builder/T2, T4, T5, T9 and scout/T9; 79 items), rule `all`: Fable 66, Opus 64, Savant 57, Haiku 50, Sonnet 47.

How it ran: Claude Code 2.1.328 through `measure/tools/chat_gateway.py` at commit dc20fb4f (upstream streamed, the model's `reasoning` string sent back, cut calls retried: 1 retry). `run_savant15.py` split answers from judging because the judge's login had expired; `rejudge_old_head.py` gave the 02.12 judge row. Answers 19:03:14Z to 20:55:22Z, 8 tasks side by side; median run 149 s, longest 1362 s. Key value count in the logs and raw answers: 0.

Tokens (gateway log, SubQ tokenizer): the prompt, cached and completion counts and the computed amount are private. The docs' list prices of 22.12.2026: 0.05 / 0.005 / 0.25 per million; the amount was computed from them, not an invoice.

Token check against Claude Code (EXAMS 10.3 L1 (d)): its `modelUsage` leaves out its own side calls, 351 of the 2,636 logged calls (no reasoning sent back, 350 of them finish `stop`). Without them `modelUsage` equals the gateway log in 186 of 186 runs. The totals and the price above include them. On the other 2,285 calls `reasoning_sent` equals the number of earlier tool turns with reasoning. Counted by a one-off script over gateway.jsonl and the runs' raw.txt.

Limits: Savant ran at its default reasoning effort (`high`; the gateway drops the harness's effort), the 02.12 models at an unrecorded harness default. Three runs per task: a difference of 2 to 3 items is not a ranking. The gateway and `--jobs` changes had no critic review when the exam ran; the later reviews are `forge/specs/reviews/20261222-savant15-gateway-critic.md` and `20261223-savant15-gateway-critic-2.md`, and the code changed after the exam.
