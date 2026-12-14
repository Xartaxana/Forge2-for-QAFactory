<!-- card: C4-6 -->
# Cost pilot: compare imported usage for one story

The Cost tab shows a reference price from the installed rate list, **not an invoice**. The browser never contacts a service. Nothing here starts a model, scans a home directory or proves that a comparison took place. Keep the [six-slot comparison plan](three-arm-pilot.md) separate: it contains no usage. Check conditions and run identities independently before comparing costs.

## Build the local page

1. In a separate approved, sanitized analysis copy, follow [installation and the local probe](../../../factory/START.md). Use the installed executable in that folder from a clean operator terminal. Do not install the factory in the `free` control to collect data.
2. Run `factory dashboard page` once. It creates `.light-factory/dashboard/` with its own `.gitignore` and an empty page. Confirm the whole folder is private and untracked; ignore rules do not protect files already tracked. Keep the exports, manifest and HTML out of commits, test results and uploads.
3. Put `runs.json` and one authorized, sanitized `<id>.jsonl` per listed session directly in that dashboard folder. Do not point the command at raw chat histories. Match the session's pseudonymous ID exactly; keep request identifiers stable across resumed exports.
4. Run `factory dashboard page --input runs.json` and open `.light-factory/dashboard/index.html`. Use the same command after updating the files, then reload. The file's Refresh control shows the command; there is no background server. The command without `--input` builds an empty page, not a refresh of imported data.

Example manifest for three runs, one per arm. To cover the planned repeats, add another row per arm with fresh run and session IDs. Use one ticket and the same frozen story. A `factory` session can carry an optional stage ID only if the entire session belongs to that stage. For a guided session spanning several stages omit it: the run is shown without a guessed stage split.

```json
{
  "schema": "cost-pilot/1",
  "ticket": "QA-7",
  "runs": [
    {"run":"a1","arm":"free","sessions":[{"id":"sa"}]},
    {"run":"c1","arm":"free+factory","sessions":[{"id":"sc"}]},
    {"run":"d1","arm":"factory","sessions":[{"id":"sd","stage":"sources"}]}
  ]
}
```

A **synthetic** usage line for `sa.jsonl`, ending in a newline. For a three-row rehearsal use equivalent fixtures for `sc.jsonl` and `sd.jsonl`, changing both `sessionId` and `requestId`. Never manufacture metadata or token counts for an actual run. Remove message bodies, tool arguments, filenames, account data and credentials before import.

```json
{"type":"assistant","sessionId":"sa","requestId":"req-a","timestamp":"2026-12-13T10:01:00Z","message":{"model":"claude-opus-5-5","usage":{"input_tokens":1000,"output_tokens":200,"cache_read_input_tokens":300,"cache_creation_input_tokens":50,"cache_creation":{"ephemeral_5m_input_tokens":30,"ephemeral_1h_input_tokens":20},"service_tier":"standard","inference_geo":"global","iterations":[{"type":"message"}],"server_tool_use":{"web_search_requests":0}}}}
```

Use short file-safe identifiers (ASCII letters or digits first, then letters, digits, dot, underscore or hyphen; 128 characters at most). One manifest per snapshot: up to 1 MiB, 64 runs, 128 distinct sessions, 64 MiB total usage files and 65,536 parsed requests. Provide complete newline-terminated exports: an unfinished last line is not imported.

## Read the comparison

- Cards show **totals**, not averages. Use the individual run rows to compare unequal repeat counts. Active time merges observed intervals capped at 120 seconds per gap within each session, not full elapsed time. A single timestamp does not measure a duration.
- Within one run, resumed history counts once. An ID shared between runs is excluded everywhere and marks both runs incomplete. A missing file, unread row, missing rate or unknown usage is not a zero. Known portions and ranges remain labelled; different currencies are never added together.
- The model, day, session and stage views regroup the same imports. They are not independent billing checks. There is no automatic journal attribution, host discovery, human-wait or top-tool measurement in this pilot. [Live verification remains open](../20261214-dashboard-pass/notes.md). Retain the original evidence privately; a page is not evidence that a flow launched or passed.
