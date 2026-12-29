# Build report: node 2, the gateway (t-11559ZSB, L-737ZSB)

Branch `w/t-11559ZSB`, commits `c528c6f44` and `6fd1911dd` (one variable renamed), not pushed. All three items DONE.

| Item | State | Files |
|---|---|---|
| Gateway code (4.1) | DONE | `forge/tools/chat_gateway.py` |
| Page (4.2) | DONE | `forge/api.md` |
| Tests (4.3), all five rows | DONE | `forge/tests/test_chat_gateway.py` |

## dispatch check
1. Claims. "The one-service tests stay unchanged" holds. "The file runs alone in one-service mode" holds (copied alone to temp: `listening`, exit 0). "scrub: 1 outside owns: forge/hooks/git/pre-push" is false: no `scrub(` there, only `mask()` for URLs and a comment "GIT_* scrub". "Sibling: the scrub of codex_arm.py" is false: that file has no scrub, redact or secret (grep 0 hits; control `chat_gateway.py`, 15).
2. fit. Silent edges, each taken the simplest way:
   - one service used by `api` is still shown as `name=url`; services stand in the file's order;
   - `--models ""` reads from the current folder;
   - `--models` with no `models.py` beside ends in a traceback (`models.py` is core);
   - hosts are compared as `netloc` text, so another spelling of one host (case, `:443`) is refused.
3. Outside owns: `forge/mechanisms.json`, row `forge/tools/chat_gateway.py`, `cost` says "687 nonblank lines"; it is 752 now.
4. Mechanism: `mechanism:` line not printed in the dispatch. Touched: `forge/tools/chat_gateway.py` (MECHANISM, MECH; both commits), `forge/api.md` (MECHANISM; `c528c6f44`).

## Deviations from the draft
- `asked_services` returns `(services, None)` or `(None, line)` in place of raising `Broken`: `project` stays a late import.
- The empty-table text: `forge/project/models.json: the table api names no model; door: write the models in it (forge/api.md)`.
- `make_server` builds `srv.upstream` from the services in both modes.
- `serve_refusal` is split: `of_service`, `address_refusal`, `keys_refusal`.
- Test lines added: 117 (the draft estimated 50). Branch: 342 test lines, 489 code lines added.

The page texts stand word for word; none failed against the code.

## Witness
- After the last edit, at `6fd1911dd`: `pytest forge/tests/test_chat_gateway.py`: `91 passed in 26.02s`. `ci.py --local --head HEAD`: exit 0, 16 `ok` rows (`size`, `rule-cuts`, `models` among them); `not judged here: crap` (no coverage installed).
- DoD grep: `srv\.key\b|server\.key\b` 0 hits; control `srv\.keys`, 8.
- Red before (the base gateway, a copy in temp): `13 failed, 78 passed`.
- Mutants, each `1 failed, 90 passed`: keys not longest first; stream judged by the asked id; session without the service; asked id not restored; no two-host refusal.

## Complexity (`crap_ratchet.py --local --list`, limit 20)
`scrub` 2, `route` 6, `fetch_reply` 10, `read_stream` 15, `call_retrying` 8, `http_error` 3, `stream_error` 3, `Log.__init__` 1, `Log.write` 1, `send` 3, `send_error_json` 1, `work` 7, `messages` 14, `make_server` 5, `asked_services` 8, `of_service` 2, `address_refusal` 8, `keys_refusal` 10, `serve_refusal` 6, `cmd_serve` 6, `main` 1.

## battery: local-server
- A second local user or process on loopback: no test row. The gateway has no auth of its own (unchanged), so such a process can spend the keys, now of every service. The Content-Type and Host refusals are tested already.
- A cookie on 127.0.0.1: not applicable, the gateway sets and reads none and forwards no incoming header.
- A port reused across runs: not applicable, it serves no page and holds no origin state.

## Not proven
No real service was called. Two keys that overlap without one containing the other could leave a fragment in a text that holds both joined; not handled.

similar: `grep -rnE '\.replace\([a-z_]*key|<key>|partition\("/"\)|urlsplit\(' --include=*.py forge/tools forge/hooks measure/tools` -> outside this file: `models.py:81`, `spend.py:520`, `install.py:570,575`, `arm.py:306` and text hits; control: 7 hits in `chat_gateway.py`. each: differs: `models.py` judges the file's ids, `route` routes an asked id that need not stand in it; `spend.py` and `install.py` split their own keys and paths; `arm.py` masks URLs in run logs, no known key.

friction: n/a -- no tool a role calls (the owner starts the gateway by hand)

carry: skipped -- no rule text. New config keys: none; new option `serve --models [folder]`, default folder: the root of this copy.

## Hygiene
- My first fixture started the stand-in servers after `make_server`; on the base code its teardown waited for ever. I stopped my own pytest (pid 23064) and fixed the fixture (`duo`, `start`). Nothing left running.
- `ci.py --local` ran three times, not once: the first run's trimmed output showed no exit code, and one edit followed.

Needed beyond `given`: `forge/tests/test_chat_gateway.py`, `forge/tools/project.py` (`_bytes`), `forge/TESTING.md`, `forge/siblings.md`, `forge/project/ROLES.md`.

Verdict: built as specified; ready for the critic.
