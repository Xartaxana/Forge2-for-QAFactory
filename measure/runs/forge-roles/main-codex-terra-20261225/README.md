# The short exam in Codex on gpt-6.1-terra, 25.12.2026

The owner's word W-824CWD ("Запускай терру тоже в несколько параллельных потоков"), her go-ahead typed in the Lead's chat; W-826JHC: the Codex five-hour window is for exams only, so the Architect's [private] % pause was dropped. Same form as the Luna run (`../main-codex-20261225/README.md`): worktree `codex-exam-1225b` on main 2e6fa482, adapter 722bf4aa2261, one shared home, `EXAM_JOBS=5`, `home_guard.py` and `limits_log.py` beside the driver. Model id: Codex's bundled list holds two Terra ids, `gpt-6.1-terra` and `gpt-5.6-terra`; the repository's binding `.codex/agents/builder.toml` names `gpt-6.1-terra`, which ran. Probe: `terra-canary.log` (canary set, 2 bare runs measured, model reported gpt-6.1-terra; result folder `results/canary-20261225-2` in main).

In main the exam's result folders (`measure/runs/forge-roles/main/20261225-4` to `-8` and `canary/20261225-2` of the worktree) stand under `results/` of this folder; the worktree's `arms.yaml` row does not land. `pause_at_bare_end.py` is the 80 % pause, cancelled by W-826JHC before it fired.

## Course

| step | from | to | runs |
|---|---|---|---|
| bare (bare-1; bare-2 launched 0) | 22:17:40Z | 22:36:47Z | 152 launched, 147 measured |
| scout participant | 22:37:44Z | 22:46:38Z | cut by the five-hour limit: 59 new runs measured, 43 exit 23 and 3 exit 15 (Codex exit 1 at the limit), 23 repetitions in `cut.txt` of `20261225-6` |
| resume 1 | 22:53:06Z | 22:55:25Z | refused: see below; `20261225-7` |
| resume 2 | 22:55:56Z | 23:04:28Z | done, `20261225-8` (finished.txt): the 59 reused, the rest launched, 108 new runs measured |

Active time about 37 min (19 + 9 + 8.5); with the wait for the reset 47 min.

Limits (carrier `limits.log`): before [private] % (5 h) and [private] % (weekly); bare quarter 2 at 22:26Z [private] % / [private] %; participant quarter 1 at 22:42Z [private] % / [private] %; [private] % / [private] % at 22:46Z, when Codex refused (exit 23). The owner saw the window reset at about 22:52Z, not at the 23:34Z the readings named; after it the readings named a new five-hour window (resets [private]) and a new weekly window ([private] %, resets [private]); resume 2 ended at [private] % / [private] %. So the whole exam took about 107 points of a five-hour window (82 + 25) and 16 of a weekly one (12 + 4): about 0.4 point per session against Luna's [private]; one Terra exam does not fit one five-hour window.

Known behaviour, for the next exam: after a limit refusal whose reset Codex does not report, the adapter writes `paused.json` with reset `unknown` into the home and refuses every later session with exit 23 before Codex is asked, until the Lead removes it (codex_arm.py `paused`, `keep_marks`). Resume 1 was refused so, after the window had reset; the Lead moved the mark to `paused-22-46Z.json` here and resumed again. As in the Luna run, 5 bare sessions exited 17 (runs.jsonl of `20261225-4`) on split `additional_tools` records and were rerun (the Architect's known behaviour); no home, lock or session-file refusal.

## Scores

Carriers `table-all.txt`, `table-majority.txt` (`python -B measure/tools/seeded.py score --set main --table [--rule majority]`), judge claude-opus-5-5 under the same judge head as the Luna rows; Codex rows: model as requested, serving not reported (W-797CWD).

| participant | model | solved of 76 (majority) | false alarms of 49 | passage runs marked |
|---|---|---|---|---|
| scout, rules | gpt-6.1-terra | 49 (49) | 3 | 5 of 108 |
| bare worker | gpt-6.1-terra | 41 (45) | 2 | 6 of 147 |
| scout, rules | gpt-6-luna | 30 (35) | 3 | 4 of 114 |
| bare worker | gpt-6-luna | 21 (33) | 1 | 3 of 147 |

Beside the Claude rows of `measure/runs/forge-roles/main-20261225/result.md` (an earlier judge head scored them, W-825CWD): scout, rules, claude-haiku-5-5 48 (56), false alarms 6; bare claude-haiku-5-5 44 (49), 4.
