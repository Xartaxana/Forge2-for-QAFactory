# The short exam in Codex on gpt-6.2-sol, 25-26.12.2026

The owner's word W-831JHC ("запускай экзамен Сол, но он точно не влезет в 5ти часовое окно, так что будь готов"), typed in the Lead's chat; W-826JHC: the Codex five-hour window is for exams only. Same form as the Terra run (`../main-codex-terra-20261225/README.md`): worktree `codex-exam-1225b` on main 2e6fa482, adapter 722bf4aa2261, one shared home, `EXAM_JOBS=5`, `home_guard.py` and `limits_log.py` beside the driver `run_exam.py`, which waits for the reset the readings name and resumes on its own. Probe: `sol-canary.log` (canary set, 2 bare runs measured, model reported gpt-6.2-sol; result folder `results/canary-20261225-3`).

In main the exam's result folders (`measure/runs/forge-roles/main/20261225-9`, the 2 measured runs of the start the guard's false STOP cut, `20261225-10`, `20261226`, `20261226-2` to `-7` and `canary/20261225-3` of the worktree) stand under `results/` of this folder; the worktree's `arms.yaml` row does not land. The worktree's cut folder `20261225-10` took a name that main already holds for the Claude exam of 25.12; main's folder of that name is not changed by this report.

## Course

| step | from | to | runs |
|---|---|---|---|
| bare 1 | 23:23:52Z | 23:37:05Z | cut by the five-hour limit ([private] %), `20261225-10` |
| bare 2 | 00:07:05Z | 00:08:34Z | cut, `20261226`; STOP 7 (refused.json), see below |
| wait | 00:09:35Z | 03:58:53Z | for the reset the readings named (03:56:53Z) |
| bare 3 | 03:58:53Z | 04:13:55Z | done, `20261226-2`: the 72 measured runs of the cuts reused, 75 launched, 147 measured, unmeasured share 0.000; the rerun step `20261226-3` launched 0 |
| scout participant 1 | 04:14:38Z | 04:18:34Z | cut by the five-hour limit ([private] %), `20261226-4` |
| scout participant 2 | 09:01:24Z | 09:15:24Z | resume of `-4`, cut, `20261226-5`; STOP 7 at 93 %, see below |
| scout participant 3 | 14:05:16Z | 14:17:56Z | resume of `-5`, done, `20261226-7` (finished.txt); `20261226-6` is the driver's bare check, 0 launched |

Active time about 62 min over four five-hour windows; with the waits about 15 h (23:22Z to 14:18Z).

Limits (carrier `limits.log`): before [private] % (5 h) and [private] % (weekly); window 1 reached [private] % at 23:36Z; window 2 went from [private] % at 04:04Z to [private] % at 04:25Z; window 3 read [private] % at 09:11Z and [private] % at the cut, the limit mark written 6 s before; window 4 ended at [private] %, weekly [private] % (resets [private]). So the exam took about 333 points of five-hour windows (64 + 99 + about 100 + 70, estimate from the readings, not verified) and 52 of a weekly one: one Sol exam needs about three and a half five-hour windows, against Terra's one and a bit. A cut step's measured runs are reused by the next step, so no measured run was spent twice. The quarter lines of `limits.log` between 00:24Z and 02:40Z with "no reading yet" counted the Savant exam's runs in the shared copies folder, not Codex.

Known behaviour, for the next exam: STOP 7 (refused.json after two Codex exits 1 in a row) fell twice, both times as the five-hour limit closed: at 00:08Z at a full window, at 09:15Z with the reading at [private] % lagging the burst and the adapter's limit mark written 6 s before. The driver now counts a refusal written at a full window, or within 120 s after the limit mark, as the limit and moves it aside (`refused-*.json` here); `paused-*.json` are the adapter's limit marks the driver moved at each resume. The guard's first STOP at 23:23Z was false (it read the Luna refusals of [private]) and was fixed before the bare step.

## Tokens

Carrier `tokens.txt` (`python -B tok_sum.py measure/runs/forge-roles/main C:/QAFactory/forge2-copies/seeded/forge-roles/main` in the worktree): `harness.usage` of the arm runs' raw.txt, each run id once over every folder. Sol: bare 147 runs with usage, input [private] ([private] cached), output [private] ([private] reasoning); scout 107 runs with usage, input [private] ([private] cached), output [private] ([private] reasoning). The run ids with no usage (104 bare, 124 scout) are the unmeasured runs of the cuts: 97 bare and 117 scout exit 23 (the adapter refused before Codex was asked), 7 and 7 exit 15 (Codex exit 1 at the limit); every measured run has usage.

## Scores

Carriers `table-all.txt`, `table-majority.txt` (`python -B measure/tools/seeded.py score --set main --table [--rule majority]`), judge claude-opus-5-5 under the same judge head as the Luna and Terra rows; Codex rows: model as requested, serving not reported (W-797CWD).

| participant | model | solved of 76 (majority) | false alarms of 49 | passage runs marked |
|---|---|---|---|---|
| scout, rules | gpt-6.2-sol | 58 (59) | 3 | 5 of 107 |
| bare worker | gpt-6.2-sol | 51 (55) | 2 | 4 of 147 |
| scout, rules | gpt-6.1-terra | 49 (49) | 3 | 5 of 108 |
| bare worker | gpt-6.1-terra | 41 (45) | 2 | 6 of 147 |
| scout, rules | gpt-6-luna | 30 (35) | 3 | 4 of 114 |
| bare worker | gpt-6-luna | 21 (33) | 1 | 3 of 147 |

Unmeasured 0 in every row of rule all. Beside the Claude rows of `measure/runs/forge-roles/main-20261225/result.md` (an earlier judge head scored them, W-825CWD): scout, rules, claude-haiku-5-5 48 (56), false alarms 6; bare claude-haiku-5-5 44 (49), 4; and the Savant rows of `../main-savant-20261225/README.md`.
