verdict: fit

# t-9285 review (critic t-9286): a system message inside `messages` (git diff 072d27d..0ae59aa)

## Verdict lines
- measure/tools/chat_gateway.py::convert_messages (role "system" branch): fit -- maps in place and reuses join_text(content, None), the same call body.system makes. That call drops cache_control (only `text` is read) and refuses image, document, tool_result and any other block with 400 `unsupported block <type>`.
- forge/tests/test_chat_gateway.py::test_system_role_inside_messages: fit -- 4 rows in one table, pure function, no new world. Each expected value comes from the capture and the dispatch.
- one road: fit -- no second road. One shared text joiner (join_text) and one system form `{"role":"system","content":...}`. The branch keys on a protocol role value, not on a client, language or project name.
- DUPLICATION AND CONSISTENCY: none found: grepped `join_text(`, `"role": "system"` and `unsupported role` over measure/ and forge/tests. The new line repeats the line-149 expression shape but calls the shared helper, so nothing is re-implemented.
- CODE QUALITY: none found -- 2 lines, nesting unchanged, no dead branch, the comment says why.
- VARIETY: fit -- an unknown role still gets 400 `unsupported role`; an unknown block in a system message gets 400 with its type named. There is no silent default.
- architecture: the commit names AR-27, C0-4 K2 and axis 1. AR-27 (an unknown never passes) holds: only the named role "system" turns from refuse to map. Producer and reader: convert_request -> call_upstream is unchanged, and the rec and log fields are unchanged.
- class completeness: walked these siblings: the body.system branch (the same helper, so it stays consistent), user_msgs and assistant_msgs (their block refusals are untouched), and other roles (still refused). Neighbours walked: str content, list content, cache_control, image, tool_result, None content (blocks_of gives 400), empty str or [] (gives an empty system message; the user role already does the same for "").
- probe: none -- no runner with `--root` (forge 2 has none yet: forge/tools holds no mutate or probe tool).
- findings: 0

## Answers
1. Mapping, order, position: right. The entry is appended at its own index in the loop, after the body.system message and after the earlier turns. The row asserts the whole list `[system top, user "a\n\nb", system S]`, so a hoist or reorder fails it.
2. Scrub, limits, logs, credentials:
   - The text goes upstream, which is the purpose. Like user text, it is not scrubbed on the way out.
   - It is never logged. messages() puts only model, dropped and images_dropped into rec. The error path logs rec["error"], which carries only the block type. That echo is the same class as the existing user and assistant refusals, and Log.write scrubs it.
   - Any echo of the gateway key in a reply goes through Handler.send -> scrub, the same as for other text.
   - MAX_BODY covers the whole body, so the limit is the same as for any text.
   - The gateway forwards no incoming header, so no incoming credential reaches the system text by any new route. Client-written text in that message travels exactly like user text.
3. Second road: none. join_text is reused, not copied.
4. Rows:
   - The image row kills two mutants: passing `st` (the image would become IMAGE_MARK, not a 400) and routing through user_msgs.
   - The tool_result row kills the user_msgs route.
   - The cache_control row kills a raw-content passthrough.
   - The str row is the str shape at the door.
   - Red before the fix, traced at base line 161: rows 1-2 raise Fail, and rows 3-4 assert "unsupported block" but get "unsupported role system". All 4 were red.
   - The dispatch's key-scrub edge needs no row: the convert path does no scrub, and the existing rows test_key_* cover the reply and log scrub.
5. Budget: acceptable. 19 lines are 4 rows of one parameterised table in an existing file. They add no world and no subprocess and run in milliseconds.

## Seam and class notes
- Not verified (estimate): whether the upstream accepts a system message that is not first. Some chat templates refuse it. If the upstream refuses, the error surfaces as `upstream 400: ...` and does not pass silently. The L1 canary rerun is the measurement. If that rerun is red, choosing between in place and merging into the leading system message is the Lead's decision.
- Hygiene: the working tree is CRLF (611/611 lines) and the blob is LF (0 CRLF in 611 lines), with core.autocrlf=true. Base is the same, so line endings are kept.

## Trail
- Read: the dispatch file; the capture cap.jsonl (5 identical shapes: messages = [user(2 text), system(1 text with cache_control, text_len 1831)]); chat_gateway.py lines 1-210 and 300-489; test file lines 145-160 and the new rows.
- `git status --porcelain` in the worktree: empty.
- `python -B -m pytest forge/tests/test_chat_gateway.py -q -p no:cacheprovider`: `63 passed in 8.99s`, exit=0 (read from `$?` with the output redirected to a file, no pipe).
- `git show 0ae59aa --stat`: 2 files, 21 insertions.
