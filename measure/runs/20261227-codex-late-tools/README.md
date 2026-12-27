# How Codex records the tools it sent: one record or two (L-690YTF, 27.12.2026)

Why: on 27.12.2026 the exam's adapter `measure/tools/codex_arm.py` refused a session that had run to its end (exit 17,
"the tools sent are not ours and the three resource tools") and its paid answer reached no caller
(`measure/runs/20261227-other-vendor-free-request/README.md`, Session 2). Before any change to the proof, the session
files of the exam home were counted. Nothing here ran Codex; the scripts read record kinds and tool names only, no
message text, and wrote nothing into the home.

## Commands and what they printed

Home: `C:/QAFactory/codex-exam-home`, read on 27.12.2026 about 13:00 UTC, `codex-cli 0.179.0`.

1. `python -B sent_records.py <home>`: the form of the `additional_tools` records of every session file. Output tail:
   `shapes.txt`. 955 session files:

| files | the `additional_tools` records of the file |
|---|---|
| 929 | one record: `functions` (the three resource tools) and `mcp__files` (Glob, Grep, Read) |
| 16 | two records: first `functions` with the three resource tools alone, later `mcp__files` with our three alone |
| 5 | none |
| 2 | one record: `functions` with `exec`, `wait` |
| 2 | one record: `functions` with `exec`, `send_message_to_user_async`, `wait` |
| 1 | one record: `functions` with the three resource tools, and no second record |

2. `python -B split_records.py <home>`: the 16 files with two records. Output: `split.txt`. In all 16:
   - the first record is record 2 of the file, before the first user message;
   - the model's first answer came before the second record and held exactly one call, `list_mcp_resources`
     (`calls before 2nd 1`, 16 of 16); no call of our tools stands before the second record;
   - the second record is at record 19 to 22;
   - 14 of the 16 ran to `task_complete`, 2 did not;
   - 15 are of 25.12.2026 between 21:37 and 23:21, one of 27.12.2026 00:39 (the lost answer). The plan review
     t-11166VTL (its F5) matched 13 of the finished ones to exit 17 rows of the three Codex exams' runs.jsonl by
     start time; not rerun here.

   The record kinds from the start of the file to the second record, in the file of 27.12.2026: `session_meta`,
   `task_started`, `additional_tools`, developer message, developer message, user message, `world_state`,
   `turn_context`, `thread_settings_applied`, user message, `item_completed`, `configuration_update`,
   `item_completed`, assistant message, call `list_mcp_resources`, `token_usage_record`, `item_completed`,
   `function_call_output`, `token_count`, developer message, `additional_tools`.

3. `python -B split_proofs.py <home> <repo>/measure/tools`: the adapter's own pure proofs over those 16 files. Output:
   `proofs.txt`. In all 16:
   - the record directly before the second `additional_tools` record is a developer message whose kind list is
     exactly `['tools.incremental_update']`; its content is the same 247 characters of JSON in all 16, one sentence
     of the harness saying that this is an incremental tools update;
   - `sent_why` refuses (exit 17); `tool_records` passes (the `list_mcp_resources` call is an allowed extra);
   - `kinds_why` refuses too (exit 20, "a developer message of kinds ['tools.incremental_update']"), so a change of
     `sent_why` alone would not give the answer back;
   - the effort in every `turn_context` is `medium`.

4. `python -B calls_after.py <home> <repo>/measure/tools`: the calls of our tools in those 16 files. Output:
   `calls.txt`. 15 of the 16 hold a call of our tools after the second record (2 to 35 calls, the first of them two
   to four records after it), and all 14 finished sessions are among them. The one file with no call of ours has 21 records
   and ends one record after its second tools record.

5. After the fix was written (builder commit 0842484d, branch `w/t-11167VTL`; rerun on the last round's head
   50b1f0cc with the same output, then landed in main by the merge 8b2dbcef):
   `python -B differential.py <home> <repo>/measure/tools <worktree>/measure/tools`, the five pure proofs
   (`sent_why`, `tool_records`, `kinds_why`, `effort_why`, `served_why`) of the old and the new adapter over the same
   955 files. Output: `differential.txt`. 16 files change verdict, all of them two-record files, and no other file.
   The 14 finished ones pass all five proofs. Of the 2 unfinished, one passes them and one is refused with the new
   sentence "our tools came late and were not used after that" (the file with no call of ours). Control before it:
   the same adapter on both sides gave `files: 955, changed: 0`.

## What it shows

The harness sometimes sends the first request before our tool server has listed its tools: the model gets the three
resource tools only, spends one call on `list_mcp_resources`, and then the harness adds our three tools with a
developer sentence of its own. 16 of 955 files, 1.7 %. No tool other than ours and the three resource tools stands in
any of the 16.

Not measured: why the server is late (the 15 of 25.12.2026 stand in bursts of sessions seconds apart, so load is a
guess, not a finding); whether a harness setting makes the first request wait for the server.
