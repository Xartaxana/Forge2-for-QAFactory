# The role exam in Codex on gpt-6-luna, 25.12.2026 (W-819CWD)

Asked by the owner (W-819CWD): run the exam on Luna and see whether one exam fits the five-hour Codex window. Run by the Lead (session de7766db) in the worktree `C:/QAFactory/forge2-wt/codex-smoke-1225` (branch `w/codex-smoke-1225`, never merged), whose `measure/seeded/arms.yaml` launch row is card C4's (byte copy: `arms.yaml.copy`). Adapter `measure/tools/codex_arm.py`, home `C:/QAFactory/codex-exam-home`, `codex-cli 0.179.0`; judge claude-opus-5-5 as on the exam road; set `main`, bare 3 repetitions, then the scout participant; one Codex session at a time. The Claude result folders of `main` were removed from this worktree only, so the Codex table stands alone (W-797CWD).

In main the exam's three result folders (`measure/runs/forge-roles/main/20261225`, `-2`, `-3` of the worktree) stand under `results/` of this folder, in the form of the Claude exam folders; the worktree's `arms.yaml` row (card C4's launch row) does not land.

## Attempt 1 (void): 18:46:57Z to 20:03:13Z

The driver (`run_exam.py`, a copy of the 25.12.2026 Claude exam's with ROOT and card C4's `launched` change) stopped with STOP 5: unmeasured share of the bare step's score rows 0.578 > 0.15 (`void-1.gpt-6-luna.driver.log`). No participant step ran.

Cause: from 19:55:30Z every session exited 12, `the home holds .sqlite-maintenance.lock`: Codex itself wrote that empty file into the home after about a hundred sessions, and the adapter's allowed home list lacked it. Rows (`bare-1-void-home-lock/runs.jsonl`): 101 bare runs measured, 122 unmeasured (exit 12), 1 unmeasured (exit 16, `unknown item type`, its type not kept), 102 judge runs. The folder is kept as it was, under this name, for its limit readings; it is not a result.

### The limit readings (measured, bare step)

Carrier: `void-1.limits.log`, written by `limits_log.py` from `harness.limits` (the session's last `token_count.rate_limits`) of the newest arm run's raw.txt.

| UTC | arm runs done | 5-hour window used | weekly used |
|---|---|---|---|
| before, ~18:38 (the last smoke session) | 0 | [private] % | [private] % |
| 19:02 | 20 | [private] % | [private] % |
| 19:17 (quarter 1) | 39 | [private] % | [private] % |
| 19:37 (quarter 2) | 76 | [private] % | [private] % |
| 19:56 (quarter 3) | 115 | [private] % | [private] % |
| 20:03 (end) | 224 launched, 101 measured | [private] % | [private] % |

The 5-hour window resets [private], the weekly 13:38Z [private]. The share is reported in whole percent. The 122 exit-12 runs failed before the child was started (the home check runs first), so the [private] % is the cost of the 101 measured sessions (about 6 to 7 model responses each, smoke run P11), 68 minutes of wall time.

### For the whole exam (estimate, not verified)

Bare 147 sessions plus the scout participant about 108 (EXAMS.md Part B step 2): about 255 Luna sessions, so about [private] % of one five-hour window and about 3 hours of wall time at the measured rate. The weekly window did not move in this attempt.

## Attempt 2 (void): parallel sessions, one home, 20:36:09Z to 20:37:40Z

Moved to the worktree `C:/QAFactory/forge2-wt/codex-exam-1225b` (origin/main bdbc1636, landing 30 in). The owner's word W-822CWD: run the Luna exam in parallel; `EXAM_JOBS=5`. `home_guard.py` stopped the driver after 2 sessions exited 12 `the home holds thread-writer-locks/<thread id>.lock`: Codex's empty per-session lock of a session running beside it (`void-2.home_guard.log`, folder `bare-2-void-shared-home`). A home per job needs a login file per home, which may not be copied; the adapter was changed instead (t-11094JHC, landing 31): one shared home for parallel sessions.

Isolation, measured live before attempt 3 (`isolation_probe.py`, `isolation_probe.log`): a marker given to session A was absent from the stdout and the whole session files of B1 (running beside A) and B2 (after A); their call logs name nothing outside their trees; their message kinds are only base instructions, permissions, environment context and user text. Codex stores the marker in the home's state_5 and thread_history_1 sqlite files and A's rollout, and handed none of it to B1 or B2. B1 and B2 called no tool.

## Attempt 3: 21:18:15Z to 22:08:24Z, done

Worktree on origin/main 2e6fa482 (landing 31), adapter 722bf4aa2261, `EXAM_JOBS=5`, guard and limit log beside it (`gpt-6-luna.driver.log`, `home_guard.log`, `limits.log`). Wall time 50 min 9 s: bare step 23.5 min (147 runs measured), scout participant 25.5 min (114 new runs measured; bare reused). 9 sessions exited 17 `the tools sent are not ours and the three resource tools` and were run again by seeded.py (runs.jsonl: bare 2, new 7 unmeasured, then measured): in 8 of them Codex recorded our two tool spaces in two `additional_tools` records instead of one, in 1 only the resource tools (read from the home's rollout files, tool names only); the tools were ours, the adapter's check is stricter than Codex's recording under load. No home, lock or session-file refusal.

Known behaviour for the next GPT exam (dropped knowingly by the Architect, 25.12.2026: no record, no adapter work): with parallel sessions about 9 of 261 sessions (3.4 %) exit 17 on split `additional_tools` records; seeded.py reruns each, no task is lost and nothing foreign reaches the examinee; the strict check errs to the safe side, and a looser one would be more code in the check that guards which tools reach the examinee.

Limits (carrier `limits.log`): before [private] % (5 h) and [private] % (weekly); bare quarter 1 at 21:25Z [private] %; end at 22:09Z [private] % and [private] %. The whole exam, 270 Luna sessions with the 9 reruns (runs.jsonl: bare 149, new 121) and 265 Claude judge runs, took 13 points of one five-hour window and 3 points of the weekly window, in 50 minutes.

Scores (carriers `table-all.txt`, `table-majority.txt`; `python -B measure/tools/seeded.py score --set main --table [--rule majority]` in the worktree), judge claude-opus-5-5 under the current judge head (not the head of the Claude exam of 25.12.2026: comparison with an asterisk), model as requested, serving not reported (W-797CWD):

| participant | model | solved of 76 (majority) | false alarms of 49 | passage runs marked |
|---|---|---|---|---|
| scout, rules | gpt-6-luna | 30 (35) | 3 | 4 of 114 |
| bare worker | gpt-6-luna | 21 (33) | 1 | 3 of 147 |

Beside the Claude rows of `measure/runs/forge-roles/main-20261225/result.md`: scout, rules, claude-haiku-5-5 48 (56), false alarms 6; bare claude-haiku-5-5 44 (49), 4.

## Leftovers

Landed on 26.12.2026 before the exam worktrees were removed, under `leftovers/`: from `codex-exam-1225b`, the seeded step logs of the Luna exam and of void 1 (each names the folder it wrote) and the canary folder of 20:30Z 25.12 (`canary-20261225`, 2 bare runs on gpt-6-luna with their judges); from `codex-smoke-1225`, the void 1 step log and the canary folder of 18:37Z 25.12. Two empty files of void 2 were not kept; the `arms.yaml` launch row and its copy do not land.
