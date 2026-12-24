# The price of a request run in Codex (L-562IMT)

Owner's words: W-684IMT, W-761IMT. Drafted by the Lead 24.12.2026, revised the same day after `reviews/20261224-codex-factory-page-spec-review.md` (C1-C12 taken; C4 by the word on the page), from a measurement of the 46 session files of Codex CLI 0.179.0 on this machine.

project differs: nothing here is a project's; a project's own rate rows (`.light-factory/rates.yaml`) win as today.
invariants: AR-27 and AR-28 (an unknown is never 0 and never passes).
harness: the shapes below are form fields of a profile, none names Codex in Go code (FACTORY.md provision 8).
free agent: it shows no price per request; the page says what was not measured.

## Measured (scripts kept in this file's facts, 1079 model requests)

- A session is one file `~/.codex/sessions/YYYY/MM/DD/rollout-<local time>-<thread id>.jsonl`; `CODEX_THREAD_ID` is that thread id. A subagent is a file of its own under the same place.
- The first record of all 46 files is `session_meta`; its `payload.id` is the thread, `payload.session_id` the ROOT thread (a root's own id), `payload.parent_thread_id` the parent.
- One model request = one record `{"timestamp", "type": "token_usage_record", "payload": {"response_id", "model", "usage": {"input_tokens", "cached_input_tokens", "cache_write_input_tokens", "output_tokens", "reasoning_output_tokens", "total_tokens"}}}`. No other record has `payload.usage`. `response_id` never repeats in a file. In all 1079 `total = input + output`, so `input` holds the cached tokens and `output` the reasoning ones. `cache_write_input_tokens` is 0 in all 1079.
- A person's message: `payload.type` "message", `payload.role` "user", and `payload.internal_chat_message_metadata_passthrough.content_item_kinds` a list whose items are all "user.text". The harness's own user records have the list `["environments.environment_context"]` or `["agents_md.instructions", "environments.environment_context"]`.
- A tool call: `payload` is itself the block `{"type": "function_call", "name": "spawn_agent", "call_id"}`; its result `{"type": "function_call_output", "call_id", "output"}`. Shell calls have the type `custom_tool_call`.
- `payload.thread_settings.service_tier` stands in the record `thread_settings_applied`: absent in 44, "default" in 4. No web search was called in any file.

## N1. The reader (`factory/tools/host_adapter/transcript.go`)

1. A record's content that is one object is one block, for `tools` and `holdsPrinted` only (today: no block). `incomplete` and `textOf` keep lists: an object there stays what it is today (review C6).
2. `marked`: `person_origin` holds when the value, or any item of a list value, reads as `equals`. `Neutral.holds` is unchanged (C2).
3. When the content is one object, a call read outside a usage record waits for the file's next request: its name joins that request's `Tools`, its `ToolAt` becomes that request's `at`. A call with no request after it keeps its own time. Claude Code's list form never enters this (C3: the call is written before the usage record of the same request; without it active time is 28 % short).
4. Form field `in_includes` (list of kind names, absent: none): the kinds the harness counts inside `in`. `in` becomes `in` minus them; when one of them or `in` is not a count, or the difference is below 0, `in` is not a count (never clipped, never 0).
5. Form field `unpriced` (a list of pairs): a record that holds one makes the next request (the last, when none follows) `incomplete: <field>=<value>`, by the waiting state of item 3. A request already incomplete by its own record keeps that word. `request` names no gap for an absent `server_tools` when the form has `unpriced` (C5, C9).
6. Form field `price_note` (a text): what the harness does not record and the price assumes. The Cost tab says it once among its notes, when any row of the page came from a file of that form.
7. Transcript field `root` (a dotted path into the FIRST record of a file), the second way to children beside `children`, and `child_depth` (a dotted path in the child's first record). With `root`:
   - `find` for an exact id: the file found by `place`; when its first record's root id is another valid id, the file of that id is the main one (a command run inside a subagent has the subagent's id). A root file that is not there: "session not found"; two: `ambiguous: <n>`, as today.
   - the found file has no root id or an unreadable first record: it is the main one, with one child whose `Why` is "unknown: no root id in the first record" (C7).
   - its children are the other files of the place whose first record's root id is the main file's id, in name order, each inside the place's folder. Only the first line of a file is read, under the line cap (46 files: 1 MB, 4 ms). A file whose first line cannot be read is skipped.
   - `Child.ToolUseID` is "", `Child.Depth` the value at `child_depth`, 0 when absent (C1).
   - a printed id is answered at once: "unknown: printed ids are not searched" (C10).
8. `Transcript.check` in `profile_check_test.go` refuses a name in `in_includes` that is no usage kind, and `root` beside `children` (C8).

## N2. The capture (`factory/tools/dashboard/capture.go`)

1. A child found by `root` (no `ToolUseID`, no `Why`): each of its rows is labelled by the row's own time on the main timeline (`at(q.At)`): 10 of 28 measured agents were given work again. No "spawn not found" for it. Its `bad` word goes to the label of its first request's time; with no request, to "", so every request of the session carries it (C12).
2. `read`: only such a child with `Depth` 1 or more answers a spawn, whose id is not known, as a child with no readable meta does today (`nameless`). One with 0 (a reviewer the harness started itself) is counted and priced and answers none (C1). So spawns above the count of spawned children are "file absent".
3. A mark written in a subagent's shell now has the root's file as its main one: `callers` joins the units by `f.Main`, as today.

## N3. Data

1. `factory/data/hosts/codex.yaml`, `transcript`: `place` `~/.codex/sessions/*/*/*/rollout-*-{session}.jsonl`; `root` `payload.session_id`; `child_depth` `payload.source.subagent.thread_spawn.depth`; `form`: `request_key` ["payload.response_id"], `at` "timestamp", `type` "payload.role", `human` "user", `not_person` [] , `person_origin` {path "payload.internal_chat_message_metadata_passthrough.content_item_kinds", equals "user.text"}, `content` "payload", `model` "payload.model", `usage` "payload.usage", `kinds` {in: input_tokens, out: output_tokens, cache_read: cached_input_tokens, cache_write and cache_write_total: cache_write_input_tokens}, `in_includes` ["cache_read", "cache_write"], `unpriced` payload.type "web_search_call", payload.type "image_generation_call", type "compacted" (none seen in the 46 files; whether their cost reaches a usage record is not known), `price_neutral` [{"path": "payload.usage.cache_write_input_tokens", "equals": "0"}] (whether a write is counted inside `input` was never seen: such a request keeps its known part and says so), `price_note` "the service tier is not recorded: Standard rates are assumed" (C4: 44 of 48 settings records name no tier and the faster tiers cost at least double; no paid run is made to find out), `tool` {type "function_call", id "call_id", name "name", command "arguments", result_type "function_call_output", result_id "call_id", result_text "output"}, `spawn_tools` ["spawn_agent"], `line_cap_bytes` 16777216.
2. Rates, four rows by the one writer `python -B measure/tools/price.py add-rate ...` then its `ship` (never by hand), currency USD, `basis` list_price, `tariff_date` 2026-12-24 (the day the page was read; it shows no date), source `https://developers.openai.com/api/docs/pricing (Standard, <model>, <up to|over> 272,000 input tokens, cached included; read 2026-12-24, the page shows no date)`:
   - gpt-6.3-astra and gpt-6.2-astra alike, both rows read on that page by the Lead's reader, 24.12.2026: in 8, out 40, cache_read 0.40, cache_write 10; over 272000 (`prompt_over`): in 16, out 60, cache_read 0.80, cache_write 20.
   - `cache_write` here is the page's 30-minute write, no 12-hour row: the record does not tell them apart and `price_neutral` already names such a request.

## Edges

- A session file still being written: its last line with no newline is left, as today.
- `in` smaller than the cached count: `in` unknown, the request unmeasured; never a negative.
- A model with no rate (codex-auto-review): "no rate for codex-auto-review", the rest of the sum stays.
- A date before 2026-12-24: "no rate", as for any model; not back-dated.
- A forked child holding copies of the parent's records: `seen` drops them by `response_id`, as today; a copied call without its usage record counts once more in Top tools.
- Two profiles: `Transcripts` asks each; an exact id is found by one. `transcript_test.go` pins the old word of Codex (N8): it changes.
- Claude Code: every number of its tests and of a real page stays the same, to the byte.
- The sum of the four known kinds of a session equals the sum of the harness's own `total_tokens`: the proof on real files.

## Proof

1. Tests on small hand-written session files (never copies of the real ones): one per numbered item and edge.
2. On this machine, read only: `C:/QAFactory/mybooks-runs/walk14-codex` copied to the scratchpad with a project rates file dated 2026-12-01; the page's Cost tab shows a price for LOCAL-1 and LOCAL-2 by stage; the tokens equal the sum of `total_tokens` of the root and its six children counted by a separate script.
