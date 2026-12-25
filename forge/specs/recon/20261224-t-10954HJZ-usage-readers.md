# Scout t-10954HJZ: the two transcript usage scanners (L-30), final message verbatim

## Report t-10954HJZ: the two transcript usage scanners (budget.py and band.py)

The question is answered for both files, read in full. The DoD asked for no line numbers, so code is cited as `path::symbol` with quoted lines. I made no edit, so no verification run was needed. I did not run `journal.py`, and no accept or reject was written. The question asks for facts, so there is no verdict on the merits.

**Premise check (work-list L-30):** neither file imports the other. `budget.py` imports `contextlib, json, os, re, sys, time` and `hio` (`hio.py` loads `_io.py`, which has no usage or transcript reader). `band.py` imports `datetime, glob, hashlib, json, os, re, sys, tempfile` and `price` from `measure/tools`. The record's "one reader, imported by both" is not what the code shows. There are two independent scanners.

### 1. Functions that open or parse a transcript: `forge/hooks/budget.py`

- **`budget.py::scan(path, st, codex=False)`**. Input: path, state dict (`offset`, `ctx`, `spend`, `last_id`), codex flag. Returns True, or False on `OSError` when opening or `fstat` fails. Reads from `st["offset"]` to end of file (`data = fh.read()`), cuts at the last newline, decodes with `"replace"`, and per line calls `codex_use` or `line_use`. Keys: via `line_use`. Malformed lines: via `line_use`. Missing file: False. Sidechain or subagent lines: not checked. Duplicate ids: consecutive only (§4). Callers: `measure` only.
- **`budget.py::line_use(line)`**. Input: one raw line. Returns `(id or None, ctx, spend)` or None. Keys: `input_tokens`, `cache_creation_input_tokens`, `cache_read_input_tokens`, `output_tokens` (the `USAGE` constant). ctx is `sum(g[:3])` (input + cache_creation + cache_read). Spend is `sum(g)` (all four). Malformed JSON, non-object line, non-dict message: None, silent (`except (ValueError, AttributeError, TypeError): return None`). Missing usage, `<synthetic>`, non-int count: None, silent. Callers: `scan` only.
- **`budget.py::codex_use(line)`**. Returns `(context, spend)` from `info.last_token_usage.input_tokens` and `info.total_token_usage.total_tokens`. Accepted only if both are int and `0 <= context <= spend`. Malformed: None, silent. Callers: `scan` when `codex=True`, which `measure` sets from `host_row(payload)["usage"] == "token_count"`.
- **`budget.py::measure(st, path, first, info, codex)`**. Calls `scan`. Missing or unreadable transcript: `tokens unmeasured: the transcript is absent or unreadable` once. No usage line: `nousage` line once from the second call. Callers: `evaluate`.
- **`budget.py::first_user_text(path)`**. Reads from the start; returns the first user message text (Claude `type == "user"`, or Codex `event_msg/user_message`). A malformed line containing `"user"` raises inside the loop; the outer `except` catches it, and the whole function returns None, so the dispatch is unread on that call. Missing file: None. Sidechain: not checked; it reads whichever file it is given. Callers: `read_dispatch`.
- **`budget.py::read_dispatch(st, path)`**. Parses `role`, `handoff`, `task` from `first_user_text`'s text. Returns None. Callers: `begin`.
- **`budget.py::keys(payload)`**. Computes the transcript path; opens nothing. Worker on claude: `sub = os.path.join(tp[:-6] if tp.endswith(".jsonl") else tp, "subagents", "agent-%s.jsonl" % aid)`. Worker on codex: the payload's `transcript_path`. Main: `tp`. Callers: `evaluate`.
- **`budget.py::begin`, `evaluate`, `body`**. `evaluate` calls `begin` (which calls `read_dispatch`), then `measure`. `body` wraps `evaluate`. Callers of `body`: `forge/hooks/codex_hook.py` (two calls) and the hook's `run`.

Not transcript readers: `state_of`, `failed_role`, `clear_marks` (caller: `session_start.py`), `said_edit`.

### 2. Functions that open or parse a transcript: `forge/tools/band.py`

- **`band.py::transcripts(sid, base=None)`**. Returns `[main] + sorted(glob("<dir>/<sid>/subagents/*.jsonl"))`, or `[]`. Uses `find` for the main file. Opens nothing itself. Callers: `report`; `forge/tools/retro.py` (`band.transcripts(session)`); `forge/tools/trail.py` (`band.transcripts(s)`); `measure/tools/calibration.py` (`band.transcripts(sid)`).
- **`band.py::find(projects, sid)`**. Glob `projects/*/<sid>.jsonl`; first hit or None. Callers: `transcripts`.
- **`band.py::scan(path, files, bucket_of)`**. Returns the per-file entry dict. `size = os.path.getsize(path)` is outside any `try`, so `OSError` propagates. Reads in chunks of `CHUNK` (16 MiB); a line longer than `CHUNK` is skipped; cuts at the last newline; trims `seen` to the last `SEEN_KEEP` (5000). Callers: `report` (main and each subagent).
- **`band.py::read_line(e, seen, line, bucket_of)`**. Works on bytes. `if b'"usage"' not in line: return` (silent). `json.loads` `ValueError` and non-dict results increment `e["bad"]`. Callers: `scan`.
- **`band.py::fold(e, seen, j, bucket_of)`**. `if j.get("type") != "assistant": return` (silent). Non-dict `message` increments `bad`. `usage` None or `<synthetic>`: silent. `untrusted(u, model)` increments `bad`. Dedup key `dedup_key(m, j)` (message.id, then requestId, then uuid) checked against the file's `seen` set. Totals via `usage_tokens`; buckets via `bucket_of(model, speed, in+cr+w5+w1h)`; `calls += 1`; `last` (timestamp via `instant`, model, ttl1h) set after the dedup return. Callers: `read_line`.
- **`band.py::usage_tokens(u)`**. Keys: `input_tokens`, `output_tokens`, `cache_read_input_tokens`, `cache_creation.ephemeral_5m_input_tokens`, `cache_creation.ephemeral_1h_input_tokens`; falls back to top-level `cache_creation_input_tokens` when there is no 5m split. Returns `dict(zip(KINDS, (count(i), count(o), count(r), w5, count(c1))))`. Callers: `fold`.
- **`band.py::counts_ok`, `untrusted`, `instant`, `dedup_key`, `split`**. Validation helpers, all called from `fold`.
- **`band.py::report(sid, root, tmp, rates)`**. Main is `found[0]`; subs are `found[1:]`; writes the state file; returns the dict. Callers: `main`.
- **`band.py::main(argv)`**. Caller: `__main__` only.

### 3. Differences (quoted lines, by function)

| Aspect | budget.py | band.py |
|---|---|---|
| Candidate gate | `line_use`: `if '"usage"' in line` (str) | `read_line`: `if b'"usage"' not in line: return` (bytes) |
| Torn JSON | `line_use`: `except (ValueError, AttributeError, TypeError): return None` (silent) | `read_line`: `except ValueError: e["bad"] += 1` |
| Non-object line | `line_use`: silent via AttributeError | `read_line`: `if not isinstance(j, dict): e["bad"] += 1` |
| Non-dict message | `line_use`: silent via AttributeError | `fold`: `if not isinstance(m, dict): e["bad"] += 1` |
| Type check | `line_use`: none | `fold`: `if j.get("type") != "assistant": return` |
| Usage non-dict (e.g. 5) | `line_use`: silent None | `fold`: `untrusted` gives `bad += 1` |
| Model missing or empty | `line_use`: not checked; counted | `untrusted`: `bad` |
| `<synthetic>` | `line_use`: `m.get("model") == "<synthetic>"` silent | `fold`: `if u is None or model == "<synthetic>": return` silent |
| Counts: null, 0, absent | `line_use`: `(m.get("usage") or {}).get(k) or 0` gives 0 | `counts_ok`: `natural(None)` False, so `bad` |
| Counts: str, float | `line_use`: `all(isinstance(x, int) for x in g)` fails; whole line dropped silently | `counts_ok`: `natural` fails, `bad` |
| Counts: bool | `isinstance(True, int)` passes; counted as 1 | `natural`: `not isinstance(v, bool)`; `bad` |
| Counts: negative int | `isinstance` passes; counted | `natural`: `v >= 0`; `bad` |
| `cache_creation` object | `line_use`: not read (top-level `cache_creation_input_tokens` only) | `usage_tokens`: uses the split; `split` returns None for non-dict, so `counts_ok` `bad` |
| `speed` | not read | `untrusted`: `speed is not None and not isinstance(speed, str)`; `bad` |
| `timestamp` | not read | `fold`: `instant(j.get("timestamp"))` |
| Dedup scope | `scan`: `if use[0] is None or use[0] != st["last_id"]:` (consecutive only; `last_id` kept in the sidecar) | `fold`: `if ident in seen: return`; `seen` per file, trimmed to `SEEN_KEEP` |
| Dedup key | message.id only; no id means counted on each line | `dedup_key`: message.id, then `requestId`, then `uuid` |
| Context value | `scan`: `st["ctx"] = use[1]` on every usage line (newest, even a duplicate) | no ctx; `last` set only for non-duplicates |
| Spend sum | `line_use`: `sum(g)` = in + out + cache_creation (top-level) + cache_read | `usage_tokens`: in + out + cache_read + w5 + w1h |
| Subagent files | `keys`: `"agent-%s.jsonl" % aid` (one file per worker) | `transcripts`: `glob(... "subagents", "*.jsonl")` (all of the session) |
| Sidechain flag | not checked (no `isSidechain` in the file) | not checked (no `isSidechain` in the file) |
| Missing file | `scan`: `except OSError: return False`, then `measure` prints unmeasured | `scan`: `size = os.path.getsize(path)` uncaught |
| Read size | `scan`: `data = fh.read()` (rest of file, no cap) | `scan`: `buf = f.read(min(CHUNK, size - e["offset"]))`; `CHUNK = 16*1024*1024` |
| Oversized line | processed whole | `scan`: `if end < 0: e["offset"] += len(buf); continue` (skipped) |
| Decoding | `scan`: `.decode("utf-8", "replace")` | `read_line`: `json.loads(bytes)`; invalid UTF-8 raises `ValueError`, so `bad` |
| Newline cut | `scan`: `cut = data.rfind(b"\n") + 1` | `scan`: `end = buf.rfind(b"\n")` |
| Shrink | `scan`: `st.update(offset=0, ctx=None, spend=0, last_id=None)` | `scan`: `if e is None or size < e["offset"]: e = fresh()` |
| State location | `logs/budget/<key>.json` (sidecar) | temp dir `cost-band-<sid>.json`, sealed |
| Codex | `codex_use` | none |
| Returns | `line_use`: (id, ctx, spend); `scan`: True or False | `fold`: totals, by_bucket, last; `scan`: entry dict |

No difference in: the `<synthetic>` skip (both), the `"usage"` substring gate (both, different types), the newline cut (both, §4 shows the form), and the shrink-rescan effect (both rescan).

### 4. Tests in the given files

- **`budget.py::line_use`**: no direct test. Covered through `evaluate`: `test_hooks.py::test_budget_warn_once_at_and_beyond`, `test_budget_spend_counts_a_message_once_and_main_has_no_stop`, `test_budget_newest_line_without_usage_keeps_last_value`, and `test_token_tools.py::test_hook_limits_line_states_use`. Not found for budget: torn, non-int, `<synthetic>`, or non-consecutive duplicate lines.
- **`budget.py::codex_use`, `scan(codex=True)`**: `test_hooks.py::test_codex_budget_reads_dispatch_and_cumulative_usage` (positive case only) and `test_hooks.py::test_hung_host_by_key` (ctx 300). Not found: an invalid `token_count` (ctx > spend, non-int).
- **`budget.py::first_user_text`, `read_dispatch`**: `test_codex_budget_reads_dispatch_and_cumulative_usage`, `test_hooks.py::test_dispatch_header_form_read`, `test_hooks.py::test_budget_cut_edges` (transcript unreadable on call 1, readable on call 2).
- **`budget.py::measure`**: `test_hooks.py::test_budget_wall_cut_and_unreadable_transcript` (`tokens unmeasured`); `test_budget_cut_edges` (`no usage line`).
- **`budget.py::evaluate`, `body`**: many `test_hooks.py` budget tests; `test_budget_crash_passes_and_journals_role` for `body`; `test_token_tools.py::test_hook_limits_line_states_use`.
- **`budget.py::keys`**: `test_codex_budget_reads_dispatch_and_cumulative_usage`, plus worker-path tests via `fx`.
- **`budget.py::scan` shrink branch**: not seen in the given tests.
- **`band.py::scan`**: `test_band.py::test_tokens_per_bucket_from_fixture`; `test_state_file_is_a_cache_never_a_price` (`the transcript shrank`); `test_missing_root_and_damaged_lines` (`CHUNK` 300, long line skipped).
- **`band.py::read_line`**: `test_missing_root_and_damaged_lines` (torn and non-object lines each give `bad_lines == 1`).
- **`band.py::fold`, `usage_tokens`, `counts_ok`, `untrusted`, `instant`, `dedup_key`**: `test_band.py::test_transcript_fields_are_typed_in_fold` (table of 20+ cases); `test_tokens_per_bucket_from_fixture` (synthetic, user line, consecutive `m1` duplicate).
- **`band.py::transcripts`, `find`**: `test_band.py::test_transcripts_is_main_then_subagents`; `test_session_id_battery`.
- **`band.py::report`, `money`, `load_state`, `stamp`, `main`**: `test_band.py` (price, state seal; `test_missing_root_and_damaged_lines` for `main`).
- **`band.py` `SEEN_KEEP` trim and cross-file duplicate ids**: not found in the given tests (grep `SEEN_KEEP|5000` in `forge/tests`: no hit).

### 5. Other transcript usage readers (listed, not judged)

Grep `(?i)usage|input_tokens|cache_read`:
- `forge/`, `*.py`: 196 occurrences in 21 files. The non-test, non-budget, non-band hits are text only: `forge/hooks/_io.py` (1, usage message), `forge/hooks/pre_compact.py` (1), `forge/hooks/session_start.py` (1), `forge/tools/crap_ratchet.py` (2), `forge/tools/dispatch.py` (1), `forge/tools/factory_build.py` (1), `forge/tools/ratchets.py` (1), `forge/tools/retro.py` (1). None reads transcript usage.
- `measure/tools/`: 44 in 4 files. `arm.py` (25): `arm.py::transcript_calls(files)` reads `message.usage` from transcripts, last line wins per id across all files; `arm.py::session_money` calls it. `arm.py::result_of` and `segment_usage` read harness `result` lines (stdout stream), not transcripts. `chat_gateway.py` (14): `usage_of` reads the upstream API response. `price.py` (3) and `seeded.py` (2): no transcript reads.
- `measure/runs/*.py`: 12 hits in 8 files, not read (outside the DoD's `measure/tools/` scope).
- `forge/tests/fixtures/harness.py` (5): fixture only.

Transcript readers that do not read usage:
- `forge/tools/retro.py::transcript_rows(path)`, used by `session_counts_tx`, `bash_results`, `evidence_reads`, `role_messages`.
- `forge/tools/trail.py::read(path)` (uses `retro.transcript_rows`; judge via `band.transcripts`).
- `forge/tools/memory.py::live_sources` (glob via `band.config_base`), `convert`, `message` (reads `isMeta`, `isCompactSummary`, `isSidechain` on the row: the only sidechain check in the repo).
- `forge/tools/archive.py` (copies transcripts; `band.config_base` only).
- `measure/tools/calibration.py::transcripts_part` (via `band.transcripts` and `retro.tx_count_lines`).

### trail

- Read in full: `/home/user/Forge2-for-QAFactory/forge/hooks/budget.py`, `/home/user/Forge2-for-QAFactory/forge/tools/band.py`, `/home/user/Forge2-for-QAFactory/forge/tests/test_band.py`.
- Read in ranges: `/home/user/Forge2-for-QAFactory/forge/tests/test_hooks.py` (budget-related ranges: the `fx`, `call_wall`, cut, codex, dispatch-header tests, and `test_hung_host_by_key`); `/home/user/Forge2-for-QAFactory/forge/tests/test_token_tools.py` (budget-related range); `/home/user/Forge2-for-QAFactory/measure/tools/arm.py` (`result_of` through `session_money`).
- Grepped only: `/home/user/Forge2-for-QAFactory/forge/hooks/hio.py` (`usage|transcript|jsonl|input_tokens|cache_read|^from |^import ` and `^io\s*=`, the last giving a positive hit), `forge/hooks/_io.py`, `forge/tools/retro.py`, `forge/tools/trail.py`, `forge/tools/memory.py`.
- Root `CLAUDE.md`: its text was in the session context; it was not re-read with Read.
- Searches (hit counts):
  - Positive control: `(?i)usage|input_tokens|cache_read` in `forge/tools/band.py`: 17.
  - Same pattern in `forge/` `*.py`: 196 in 21 files.
  - Same pattern in `measure/tools/`: 44 in 4 files.
  - Same pattern in `forge/tests/`: 169 in 10 files.
  - Same pattern in `measure/runs/` `*.py`: 12 in 8 files.
  - `(?i)\.jsonl` in `forge/` `*.py`: 26 files.
  - `(?i)transcript|\.jsonl|subagents` in repo `*.py`: 53 files.
  - `(?i)sidechain` in repo `*.{py,md,json}`: 11 files; hits in `memory.py` and `test_journal_dispatch.py`; none in `budget.py` or `band.py` (positive control: the hits in the other files).
  - `(?i)subagents` in `budget.py`: 3. `requestId|uuid|cache_creation|ephemeral_1h` in `budget.py`: 1; in `band.py`: 4.
  - `band\.\w+|import band|from band` in repo `*.py`: 14 hits in 6 files.
  - `\bbudget\.\w+|import budget|BUDGET\b|hooks/budget|first_user_text|read_dispatch|line_use|codex_use` in repo `*.py`: about 60 hits.
  - `\b(budget|band)\.\w+\(` in `forge/tests`: 21 (band 6, hooks 13, token_tools 2). Positive control for the `-o` pattern: `band.report` in `test_band.py`.
  - `SEEN_KEEP|token_count|total_token_usage|torn|isSidechain|"type": "assistant"` in `forge/tests`: multiple hits; `SEEN_KEEP` none.
- Globs: `forge/hooks/*io*.py` (3 files: `hio.py`, `_io.py`, `session_start.py`).

### Not done

- `forge/tests/test_budgets.py` (22 budget-word hits, no budget or band import): not read.
- `forge/tests/test_calibration.py` and `forge/tests/test_start_tools.py` (retro and band road): not read.
- `measure/runs/*.py`: not read.
- `retro.py`, `trail.py`, `memory.py`, `archive.py`, `calibration.py` transcript readers: listed from grep, not read in full.
- No test run was executed; no edit was made; no `journal.py` call; no accept or reject.
- Memory was not used for this task.
