# The short exam on SubQ's subq-savant-1.5, 25-26.12.2026

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

The owner's word W-823CWD (the short exam on Savant through its API key, "so that it stands in the common rating"), her go-ahead typed in the Lead's chat, W-827CWD (both models confirmed). Worktree `savant-exam-1225` on main bdbc1636; the SubQ gateway `measure/tools/chat_gateway.py` (start line sha 4b7b1dbb..., upstream https://api.subq.ai/v1, port 8787) held the key in its own process only; seeded.py and the drivers ran with `env -u SAVANT_API_KEY`. `EXAM_JOBS=3`; `pay_guard.py` beside the driver stops it at a 402 or a 429 and logs the gateway's token sums every 15 min.

The exam's result folders stand under `results/` of this folder (copies of `measure/runs/forge-roles/main/<n>` and `canary/<n>` of the exam worktree, the layout of `../main-codex-terra-20261225/`): `20261225-28` (bare), `20261226` and `20261226-2` (bare reruns), `20261226-3` and `20261226-4` (bare reruns after the restart, 0 launched), `20261226-5` (scout participant), `canary-20261225` (Savant 1.5 canary), `canary-20261226` (Snap 1.3 canary, with `snap-probe.txt`). The worktree's arms.yaml rows do not land.

## Course

- Canary L1 (a)-(e): pass (`canary-1.5.log`; 2 bare runs, model reported subq-savant-1.5, tool calls through the gateway, token sums equal to the gateway's, key count 0).
- Bare step 21:28:32Z 25.12 to 00:20:43Z 26.12 (148 launched, unmeasured share 0.011); two reruns launched 1 run each (designer/T7 rep 34: its judge could not start, a Windows message, on the first rerun; measured on the second); the driver's cap of two reruns gave a false STOP 3; restarted 00:42Z: both bare reruns launched 0.
- Scout participant 00:43:24Z to 02:49:09Z, `--jobs 3`, folder `20261226-5`, bare runs launched 0.
- Gateway (carrier `pay_guard.log`, last line, whole exam with the canary): statuses 200: 3,926, 404 (the gateway's own count_tokens answer): 129; no 402, no 429. Token sums are private; requests of subq-savant-1.5: 3,653.
- L3: gateway stopped; the key one-liner over gateway.jsonl, gateway*.out, gateway*.err and every raw.txt of the exam (the six result folders' examinee runs and both canaries): 272 files, key count 0.

## Scores

Carriers `table-all.txt`, `table-majority.txt` (`python -B measure/tools/seeded.py score --set main --table [--rule majority]`), judge claude-opus-5-5 under the same judge head as the Codex rows of 25.12 (`../main-codex-20261225/`, `../main-codex-terra-20261225/`).

| participant | model | solved of 76 (majority) | false alarms of 49 | passage runs marked |
|---|---|---|---|---|
| scout, rules | subq-savant-1.5 | 54 (56) | 3 | 4 of 109 |
| bare worker | subq-savant-1.5 | 45 (55) | 2 | 4 of 147 |

Beside the Claude rows of `measure/runs/forge-roles/main-20261225/result.md` (an earlier judge head scored them, W-825CWD): scout, rules, claude-haiku-5-5 48 (56), false alarms 6; bare claude-haiku-5-5 44 (49), 4.

## subq-snap-1.3: left out (D-141CWD)

An arms.yaml endpoint row in the Savant rows' form was tried and refused by the provider: the canary (`canary-snap-1.3.log`, folder `canary-20261226`) got 400 on every call, "Model 'subq-snap-1.3' does not support completions requests."; a direct probe (`snap-probe.txt`: POST /v1/responses 400 with the same message; GET /v1/models 200, the row names no endpoint or kind). The row is not committed; no adapter is built.
