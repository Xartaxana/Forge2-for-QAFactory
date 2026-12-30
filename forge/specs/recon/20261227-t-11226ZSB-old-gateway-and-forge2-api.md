# t-11226ZSB: the old kit's API gateway folder against forge 2's own (scout digest)

Saved verbatim from the hand-back by the Architect, session 3ddd721b, 27.12.2026, for the idea L-705ZSB
(goal document `forge/specs/20261227-forge-standalone-plan.md`). The Architect's check of it stands in the goal document.

t-11226ZSB scout report: old kit gateway/ (Supervised Delegation 0.9.0) and forge 2 measure/tools.

Base (absolute): C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/L-705ZSB-1/kit-v0.9.0/ . Section A rows give `gateway/<file>` under that base. Count confirmed by Glob: 27 files.

## A. gateway/ files (27)

| file | kind | what it does | needs from outside |
|---|---|---|---|
| gateway/PI_HARNESS.md | doc | Recipe: Pi coding-agent CLI as gateway worker; gaps and fixes | Pi npm CLI; running proxy; Pi per-user provider config |
| gateway/README.md | doc | Gateway overview: proxy run, aliases, Ledger, Analyst, Shadow Evaluation | LiteLLM proxy; SQLite request log; env vars for paths and raw-text switch |
| gateway/analyst.py | measuring | Local model narrates Ledger digest; answers operator questions via alias analyst | running proxy; requests.db; litellm library; key env var |
| gateway/budgets.template.yaml | template | Example $ daily budgets and token quota windows per alias | copied to budgets.yaml; aliases must match config |
| gateway/config.template.yaml | template | LiteLLM config rendering role aliases to provider/model with key env refs | placeholders filled from delegation.config.yaml; provider key env vars; LiteLLM |
| gateway/conftest.py | test | Pytest fixture: per-test DB path; restores litellm callback lists | pytest; litellm |
| gateway/escalation_corpus.template.jsonl | template | Two placeholder escalation rows for lead replay | commit hashes from own repo |
| gateway/guard.py | judging | Pre-call hook: $ budget and token-quota walls; warn 80%, refuse 100% | LiteLLM callback (registered in config); requests.db; budgets file; no LLM |
| gateway/judge_calibration.json | test | Manually labelled replay pairs to calibrate the LLM judge | none (read by shadow_eval.py) |
| gateway/lead_replay.py | judging | Replays a commit's pre-image on target model; judges against git diff | git CLI; shadow_eval.py; corpus file; proxy; requests.db |
| gateway/lead_replay_corpus.template.jsonl | template | Two placeholder commit rows for lead replay | commit hashes from own repo |
| gateway/metrics.py | measuring | Ledger: daily digest per model from request log, no LLM | requests.db; optional shadow log file |
| gateway/regression_runner.py | measuring | Sends regression prompts to proxy as synthetic traffic; records status and length | running proxy; regression set file |
| gateway/regression_set_coding.jsonl | test | Coding task prompts used as regression traffic | none |
| gateway/requirements.txt | doc | Pins litellm[proxy] >=1.70 and pytest >=8 | pip (install only). No kind of the six fits exactly; doc is nearest |
| gateway/shadow_eval.py | judging | Replays logged requests on target; difflib or LLM judge verdict; evidence lines | running proxy; requests.db with raw text; judge alias; shadow log file |
| gateway/sqlite_logger.py | measuring | LiteLLM callback: writes each request to SQLite; masks prompt and response by default | LiteLLM callback (registered in config); SQLite file; env vars |
| gateway/test_analyst.py | test | Analyst tests with mocked completion | pytest; litellm |
| gateway/test_guard.py | test | Guard tests against a seeded SQLite log | pytest; litellm; temp SQLite |
| gateway/test_lead_replay.py | test | Lead-replay tests on mock responses; git-extraction checks | pytest; litellm; git |
| gateway/test_live_migration_check.py | test | Category-column migration on a copy of requests.db; skips if absent | pytest; optional requests.db |
| gateway/test_metrics.py | test | Ledger digest tests | pytest; SQLite |
| gateway/test_regression_runner.py | test | Regression runner tests; urlopen mocked | pytest |
| gateway/test_shadow_eval.py | test | Shadow Evaluation tests on mock responses | pytest; litellm |
| gateway/test_sqlite_logger.py | test | SQLite logger tests on mock responses | pytest; litellm; SQLite |
| gateway/test_stream_cache_logging.py | test | Cache-token logging unit tests, no network | pytest |
| gateway/tools_stream_check.py | test | Probe: does the proxy forward structured tool calls, streamed or not | running proxy at localhost:4000; urllib |

Kind note: zero rows are `connection`. The connection to providers is the third-party LiteLLM proxy, which the folder only configures (config.template.yaml). The two request-path callbacks, sqlite_logger.py (measuring) and guard.py (judging), are classed by the dispatch's own list. Fork for the Lead: if guard.py counts as connection, that one row changes. The rows are facts about the files, not an acceptance verdict.

## B. In the files' own words

1. Carrier. The files name LiteLLM as the proxy "that all real model traffic passes through" (README.md), run as `litellm --config config.yaml`, pinned in requirements.txt as litellm[proxy] >=1.70. The kit's own code is not the provider path. sqlite_logger.py and guard.py run inside that proxy as callbacks (listed in config.template.yaml). analyst.py and shadow_eval.py call the proxy through the litellm Python library at an OpenAI-compatible address; regression_runner.py and tools_stream_check.py use urllib. PI_HARNESS.md names the npm package @earendil-works/pi-coding-agent as a worker CLI pointed at the proxy. The files do not name the provider SDK; the proxy reaches a provider through a `provider/model` string.

2. Binding. delegation.config.yaml: `roles.<role>.api.{provider, model, api_key_env}`; the subscription channel uses `subscription.model`. Onboarding renders config.template.yaml, which writes `model: {{X_PROVIDER}}/{{X_MODEL}}` and `api_key: os.environ/{{X_API_KEY_ENV}}` per alias (lead, critic, builder, scout, judge, analyst, mock). budgets.yaml is keyed by the same alias names. Fact about the given delegation.config.yaml: every `api:` block is blank, and contour is `subscription`, so this copy binds no API route. The `reserve` rung is commented out; judge and analyst are `scope: api-keys-only`.

3. Rule text and tools through an API key. PI_HARNESS.md states: the Pi run uses `-t read,bash`, the role file is given by `--append-system-prompt <role-file>`, and `-nc` stops auto-loading a repo CLAUDE.md. The scout profile text is given inline in the recipe. Grep `append-system-prompt|\btools\b\s*=|role_file|CLAUDE\.md` over the folder: 7 hits in two files, all in PI_HARNESS.md (3) and config.template.yaml (4, comments only); positive control: the pattern hits PI_HARNESS.md. No .py file in the folder matches it. For the Python clients, the system prompt is the analyst's own constant, and replay resends stored prompt messages. Any other way a plain API-key worker receives rule text or tools: not stated.

4. Measuring and judging. Measuring: sqlite_logger (every request recorded), metrics.py (Ledger), analyst.py, regression_runner.py (synthetic traffic), tools_stream_check.py (probe). Judging: guard.py (budget gate: "enforces daily per-model budgets deterministically inside the request path"), shadow_eval.py (difflib by default; `--judge-model` optional; "calibrate it ... before trusting it"), lead_replay.py (judged against git diff). Which parts the connection needs to work: the README frames Gateway, Guard, Ledger and Analyst as one layer, and config.template.yaml registers sqlite_logger and guard as callbacks. Whether the proxy fails without the logger or Guard, or without the judge: not stated. The PI_HARNESS post-run guard (tools/pi_run_guard.py, named in the recipe, not in the folder) is called "mandatory" before trusting a transcript; it is a check after a run, not a connection need, per the files.

5. Not supported, experimental, or gapped:
- Raw text logging is off by default; when on, the log "may be sensitive"; no purge is shipped.
- Token-quota projection: output side invisible unless opted in. guard.py calls this "a known, documented hole".
- Local models: Ollama prefix choice (`ollama_chat/` vs `ollama/`); a GPU driver can break local CUDA.
- Streaming tool-call breaks on some providers: PI_HARNESS.md records "NOT reproduced on litellm 1.90.2".
- Reasoning echo gives 400 on multi-turn for some providers; fix is `reasoning_format: hidden` on a Groq-style backend.
- Small or free-tier models can fabricate tool calls and trails. PI_HARNESS.md concludes such a worker is "incompatible with a recon/scout function regardless of how often it happens to behave".
- Free-tier TPM can be smaller than the default Pi system prompt.
- Shadow Evaluation: one-shot replay only (no retry cost); difflib "crude"; Sonnet-family judges need `drop_params: true`.
- TWO_VOCABULARIES.md: "Opus-as-builder rejected by Rule #1 evidence".
- Windows: PYTHONUTF8=1 is required, else cp1251 consoles crash.
- README.md: 0 hits for `experimental|not supported|unsupported|known gap|hole`; the same pattern hits 13 times across the folder (positive control).

## C. forge 2 files (measure/tools/)

| file | what it does | which vendor or protocol it reaches | who calls it, per header or docstring |
|---|---|---|---|
| measure/tools/chat_gateway.py | Stdlib HTTP server on 127.0.0.1: turns Messages calls into Chat Completions calls and back; holds the upstream key from a named env var; retries 429/5xx/529 with waits; refuses a reply from another model id. Commands: serve, ready, stop | Chat Completions over HTTP (`/chat/completions`, Bearer header) to a `--upstream` URL; the vendor is not named in its docstring | "the chat gateway behind the launcher" (card C0-4); "Claude Code's Messages calls become Chat Completions calls". The launcher is not defined in the file |
| measure/tools/arm.py | Arm launcher: runs one harness command per spec, writes one run row with per-model tokens or `unmeasured`; prepares, compares, collects, recounts arm folders; drops cost keys before writing | The harness command from the spec (protocol not fixed in the header); usage shape from arms.yaml; prices via price.compute | "The one arm launcher"; the spec is written by seeded.py from arms.yaml. Commands: launch, answer, recount, compare, prepare, collect |
| measure/tools/codex_arm.py | Exam adapter: one `codex exec --json` session per call in an arm tree, with read-only tools; checks pinned CLI version and catalog digest; prints one JSON line. Commands: session, version | OpenAI Codex CLI (`codex exec --json`, pinned codex-cli 0.179.0), tools via tree_tools.py | "the other-harness adapter of the exam" (spec 20261224-codex-exam-adapter); arm.py reads its JSON line |

Comparison, facts only: chat_gateway.py covers the same role as the kit's proxy connection (one upstream, key kept in the local process), but its header names no budget and no per-model ledger; --log is a required option. arm.py covers the measuring side as run rows (tokens per model, unknowns as `unmeasured`, never 0), not as a SQLite digest. codex_arm.py is the forge 2 counterpart of the kit's Pi harness (an external agent program as worker). No forge 2 role-to-model binding file was checked.

## Trail
- Glob: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/L-705ZSB-1/kit-v0.9.0/gateway/* (27 files); measure/tools/* (9 files).
- Read whole: docs/TWO_VOCABULARIES.md; delegation.config.yaml; gateway/README.md; gateway/config.template.yaml; gateway/PI_HARNESS.md; gateway/requirements.txt; gateway/escalation_corpus.template.jsonl (5 lines, 2 rows).
- Read in part: gateway/budgets.template.yaml 1-60; gateway/judge_calibration.json 1-30; gateway/lead_replay_corpus.template.jsonl 1-5; gateway/regression_set_coding.jsonl 1-3; gateway/sqlite_logger.py 1-70 and 251-280; gateway/guard.py 1-70 and 797-813; gateway/metrics.py 1-50; gateway/analyst.py 1-62; gateway/shadow_eval.py 1-60 and 180-205; gateway/lead_replay.py 1-50; gateway/regression_runner.py 1-50; gateway/tools_stream_check.py 1-50; gateway/conftest.py 1-40; module-docstring heads of test_analyst, test_guard, test_lead_replay, test_metrics, test_regression_runner, test_shadow_eval, test_sqlite_logger (12 lines each), test_live_migration_check and test_stream_cache_logging (25 lines each).
- Forge 2, in part: measure/tools/chat_gateway.py 1-80 and 763-785; measure/tools/codex_arm.py 1-80 and 656-680; measure/tools/arm.py 1-60.
- Grep (gateway/, glob *.py unless noted; output_mode content or count):
  - `^(import|from) |urllib\.request|litellm\.(completion|acompletion)|localhost:4000|os\.environ|getenv`: output too large, saved and not used for claims.
  - `litellm\.completion|urlopen|os\.environ|getenv|^import litellm|^from litellm`: read in full.
  - `^def test_` family on test_*.py: 243 occurrences in 9 files.
  - `escalation` (whole folder): 1 file (test_lead_replay.py); `judge_calibration`: 3 files (positive control for the form).
  - `append-system-prompt|\btools\b\s*=|role_file|CLAUDE\.md`: 7 occurrences in 2 files.
  - `(?i)experimental|not supported|unsupported|known gap|hole`: 13 occurrences in 8 files; README.md alone: 0.
- Grep forge 2: `def cmd_|add_parser|subparsers` on arm.py (6 lines, 2192-2210) and chat_gateway.py (6 lines); `def main` on codex_arm.py; `chat/completions|/v1/|api\.[a-z]+\.[a-z]+|environ\[|environ\.get|os\.environ` on chat_gateway.py (4 hits); `chat_gateway|codex_arm|arm\.py` over C:/QAFactory/forge2-repo: 40 files, capped at 40, used only to see callers.
- Edits: none, so no verification run applies. journal.py: not run. Scout verdict: DoD met for A (27 rows), B (5 items) and C (3 rows). No accept or reject written.

## Not done
- Did not read the body of arm.py (dispatch limit) or the bodies of chat_gateway.py and codex_arm.py beyond the parts above. Did not read forge 2 test files (forge/tests/test_codex_arm.py exists) or any other forge 2 file.
- Did not read the rest of budgets.template.yaml, judge_calibration.json, the two corpus templates, the test bodies, or the bodies of metrics.py, shadow_eval.py, lead_replay.py.
- Not followed (outside the non-goal scope): tools/pi_run_guard.py, tools/preflight_quota.py, tools/mechanism_gate.py, docs/SHADOW_EVALUATION_LOG.md, PROCESS/WEEKLY_CALIBRATION_PROTOCOL.md, DELEGATION_TABLE.md. These are named in the files only.
- Nothing was run. No live state was checked; claims are about file contents only.
- This report is longer than the 2,000-character final-message cap, because the dispatch's DoD needs one row per file.
