<!-- card: C4-6 -->
# Cost pilot: compare imported usage for one story

The Cost tab shows a reference price from the installed rate list, **not an invoice**. The offline file needs no server. Optional refresh talks only to the local factory process. Nothing here starts a model, scans a home directory or proves that a comparison took place.

For the [six-slot rehearsal](three-arm-pilot.md#check-the-associations-before-importing), check the manifest against the frozen plan and a separate session ledger before import. The dashboard does not perform that check. Only the Cost manifest and usage exports go in the dashboard folder. Verify actual conditions and run identities independently.

## Build the local page

1. In a separate approved, sanitized analysis copy, follow [installation and the local probe](../../../factory/START.md). Use the installed executable in that folder from a clean operator terminal. Do not install the factory in the `free` control to collect data.
2. Run `factory dashboard page` once. It creates `.light-factory/dashboard/` with its own `.gitignore` and an empty page. Confirm the whole folder is private and untracked; ignore rules do not protect files already tracked. Keep the exports, manifest and HTML out of commits, test results and uploads.
3. Put `runs.json` and one authorized, sanitized `<id>.jsonl` per listed session directly in that dashboard folder. Do not point the command at raw chat histories. Match the session's pseudonymous ID exactly; keep request identifiers stable across resumed exports.
4. Run `factory dashboard page --input runs.json` and open `.light-factory/dashboard/index.html`. Use the same command after updating the files, then reload. The file's Refresh control shows the command. Without `--input` both commands show an empty view, not a refresh of imported data.

### Refresh in the browser

Run `factory dashboard serve --input runs.json` in the same clean operator terminal. Open the printed `http://127.0.0.1:PORT/` on the same computer. Use a private, trusted machine: other local processes could read the page. Do not publish, proxy or share the listener. If you already use SSH, forward that same port on loopback only (`ssh -L 127.0.0.1:PORT:127.0.0.1:PORT user@host`).

After replacing the sanitized files, select **Refresh**. The server rereads the selected manifest and exports. A browser reload alone shows the last successful view. On a failed refresh, correct the inputs and retry. The local view does not read or overwrite `index.html`. Use the `page` command separately for an updated offline file.

The default `--port 0` chooses a free port; use `--port N` to request a specific one. Press Ctrl+C to stop the server. It also stops after one hour of inactivity (fixed for this pilot; an idle-time settings table is deferred). Reopen the printed address after each restart.

Example manifest for three runs, one per arm. To cover the planned repeats, add another row per arm with fresh run and session IDs. Use one ticket and the same frozen story. A `factory` session can carry an optional stage ID only if the entire session belongs to that stage. Do not import guided sessions or replays as standard story runs. For a standard session spanning several stages omit the stage rather than guessing a split.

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

Refresh was also exercised on an installed executable with a browser and
synthetic usage: the button picked up a changed import without restarting
the listener, and the offline HTML retained its original SHA-256. No bill
or live provider usage was collected.
