# Cloud check of the exam tool, 30.12.2026: a bare step of set `positive` and one task with the role's rules

A technical check, not an exam record: it compares hosts and judges no role. No folder of it stands under a result base, so no table and no `score` reads it.

Operator: one cloud session on the default cloud environment, started for a Lead's track; by its session data it ran on the Architect's model, not the Lead's (the exact id stands in the session's final message: the host keeps a session's own model id out of pushed files).

## What was asked and what changed on the way

The brief: the short step of `measure/seeded/EXAMS.md` section 10.5 (set `positive`, role `designer`, model `opus`, `--jobs 2`): the bare step, its rerun, the participant step.

During the bare step a message came from the starter's session (16:43Z by this host's clock). It cited the owner's word of 30.12.2026: one task is enough for this check, and the positive set runs only when a model changes. It asked: stop the bare step, no rerun, no participant step; nothing under a result base in a commit; one check of the arm `new` on one task of the positive set from the folder `designer`; the report on what is held. `origin/main`, fetched at 16:43Z, held no record of that word; it was followed as a narrowing of the task. One point was not followed: the bare step stood at 44 of 45 arm runs when the message was read, so it was not killed and ended by itself two minutes later. This session could not answer the starter (the host refused the message: a cloud session may write to a session on the owner's computer only after the owner allows it on a trusted device), so the answer is this file.

## The commands

All from this clone, `PATH` with the Python 3.12 environment of `forge/tools/cloud_start.sh`, each started detached with a log, its state read without a blocking wait.

| # | command (`python -B measure/tools/seeded.py run ...`) | exit | folder here | arm runs launched | judge runs | served arm id / judge id | harness | unmeasured rows | rows with denials above 0 | wall time |
|---|---|---|---|---|---|---|---|---|---|---|
| 0 | `--set positive --role designer --model opus --arm bare --repeat 3 --jobs 2`, the file as it stands | 2 | none | 0 | 0 | none | none | none | none | under 1 s |
| 1 | the same, after the paths rule | 0 | `bare-step/` | 45 (15 tasks x 3) | 45 | claude-opus-5-6 / claude-opus-5-6 | 2.1.358 (Claude Code) | 0 of 90 | 0 of 45 | 17 min 17 s (16:27:38Z to 16:44:55Z) |
| 2 | `--set cloud-check --role designer --model opus --arm new --arm bare --repeat 2 --jobs 1` | 0 | `one-task/` | 4 (`new` 2, `bare` 2) | 4 | claude-opus-5-6 / claude-opus-5-6 | 2.1.358 (Claude Code) | 0 of 8 | 0 of 4 | 4 min 44 s (16:45:16Z to 16:50:00Z) |

Not run, by the changed task: the rerun of the bare step (Part B step 4) and the participant step on the 15 tasks.

The summed price of this session's rows, and of the two family probes outside the rows: the amount is kept outside this repository (the owner's word of 30.12.2026: no sum of her usage, money, tokens or limit readings, stands in a tracked file). A probe's record under the copies root holds no `price`, as section 6 says. A judge run cost 0.14 of a bare arm run and took 0.09 of its time (means of the bare step, 45 runs each).

Each step printed `model: claude-opus-5-6 (--model opus)` and `judge model: claude-opus-5-6 (arms.yaml launch judge_model opus)`, then `written: <folder>`. No `cleanup failed:` line in either log (0 lines with `cleanup`). Both folders hold `finished.txt`. Every row: `status` `measured`, `agree` `yes`, a numeric `price` as the step wrote it (the field is removed here, see Carriers), rate row `{"claude-opus-5-6": "2026-12-21"}`. No judge said `unsure` (judge runs equal arm runs).

Marks, for the record only: in `bare-step/scores.jsonl` 51 item rows `caught` and 42 intact rows `missed` (no alarm) of 93; in `one-task/scores.jsonl` 4 item rows `caught` and 4 intact rows `missed` of 8, `new` and `bare` alike, so no third run was launched.

## Every refusal, word for word

1. Command 0: `refused: measure/seeded/arms.yaml copies_root C:/QAFactory/forge2-copies/seeded: must be an absolute path outside every repo (C0-2)` (exit 2).
2. The message to the starter's session: `non-retryable (elevated_session_untrusted_device): a message from a cloud session into a session that runs on its owner's own computer is allowed only for a session that may reach its owner's other sessions, and this one may not. Nothing was sent.` The owner's card was not asked for.

No other refusal. The tool did not ask for the old forge's repository: the arm row `old` stayed as it stands and no step named it. The set row `cloud-check` was taken as written.

## The paths rule, as applied

In the working tree only, in no commit, restored by a byte copy after the last run (`git diff` of both files is empty):

- `measure/seeded/arms.yaml`: `copies_root` to `$HOME/forge2-copies/seeded` (outside every repository); the `repo` of `export` and of the `source` of rows `new` and `bare` to this clone's absolute path. No `sha` and no other value changed.
- `measure/seeded/forge/sets.yaml`: one set row, `"cloud-check": {"folders": ["designer"], "tasks": ["designer/T8"]}` (the form of the committed row `canary`). `designer/T8` is the only task of the positive set in the folder `designer`.

Pinned commits after `git fetch --unshallow origin` (done by `cloud_start.sh`: 515 commits before, 6027 after): `ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe` (export, `bare`) reachable, an ancestor of `origin/main`; `828687e6412406996172d419f0f0524e7b135436` (`new`) reachable, an ancestor of `origin/main`; `b01363a15dd4f2078334b54538bfdf2e347ceb10` (`old`, another repository) absent, as expected.

## The comparison

### What can and cannot be put side by side

The brief asked for the rows of the 15 tasks beside the committed rows of the exam of 25.12.2026. **That exam holds no row of any of the 15 tasks**: the sets `positive` and `main` share no task (`measure/seeded/forge/sets.yaml`, the two `tasks` lists; counted: 0 of 15 in `main`). The only committed rows of these tasks on an Opus model are those of 02.12.2026 (set `all`). So the comparison has two parts: the fields that do not depend on the task, against the designer's folder of 25.12.2026 (`measure/runs/forge-roles/main/20261225-24`, 108 `new`, 147 reused `bare`, 110 judge rows); and the one task `designer/T8`, against `measure/runs/forge-roles/all/20261202-4` (bare) and `all/20261202-10`, `-11`, `-12` (new).

### Fields that do not depend on the task

| field | owner's computer, 25.12.2026 (`main/20261225-24`) | this host, 30.12.2026 | reading |
|---|---|---|---|
| served arm id (`fingerprint.model`) | claude-opus-5-5, every row (asked by exact id) | claude-opus-5-6, every row (family `opus` resolved by the probe) | differs: a newer version of the family is served; the trial of 26.12.2026 saw the same id on both hosts that day |
| judge id | claude-opus-5-5 | claude-opus-5-6 | differs, same cause |
| harness | 2.1.357 (Claude Code) | 2.1.358 (Claude Code), one value in every row, equal to the shell's `claude --version` | differs by one patch version |
| `launch` (arm rows) | `32c2502c...` | `32c2502c...` | equal |
| `launch` (judge rows) | `f9fdabf4...` | `f9fdabf4...` | equal |
| `tree` | `ab6dc5f9...` | `ab6dc5f9...` | equal |
| `effort` | medium | medium | equal |
| `rules_bundle`, `bare` | `3524df70...` | `13faeb4d...` | differs, by the tool, not the host (below) |
| `rules_bundle`, `new` designer | `53bede74...` | `ab55134c...` | differs, by the tool, not the host (below) |
| rate row | `{"claude-opus-5-5": "2026-12-01"}` | `{"claude-opus-5-6": "2026-12-21"}` | follows the id |
| `shapes` (usage shape and `run_expect`) | every row `measured`, `agree` `yes` | every row `measured`, `agree` `yes`; read in one raw result: `service_tier` standard, `inference_geo` global, `fallback_credit` null, `fast_mode_state` off, `provider` firstParty, `costBasis` list, the five token keys of the map present | equal: the shape of `arms.yaml` fits this host's harness output |
| row keys | arm: 18 keys with `denials` and `rep`; judge: 16 | the same 18 and 16 | equal |
| `unmeasured` rows | 0 of 365 | 0 of 98 | equal |
| rows with `denials` above 0 | 1 of 108 `new` (`20261225T021717614784-scout.T9-new-260`), 0 of 147 `bare` | 0 of 2 `new`, 0 of 47 `bare` | no answer to read here: no denial, so no outage candidate (section 7) |
| `cleanup failed:` lines | not read here | 0 | none |

The two `rules_bundle` differences were traced by a measurement on this host. A scratch copy of the whole tree at `6de54f737` (the preparation commit of the exam of 25.12.2026, where row `new` was pinned to `828687e6`) computes, by that tool's own steps, `3524df70c17da4c3098c68db02e9a787a85b748d6f747dabebd9146cd0a79755` for `bare` and `53bede749ee069a984c2ad0357c4fd08cd7aa435f943f6098906cb0331f5af09` for `new` designer: exactly the values of the committed rows. So the rule files reach an arm here with the same bytes as on the owner's computer. Today's values differ because the tool changed after that commit: its always-dropped list grew from 7 entries (read at `ca2653f36`, 24.12.2026) to 18 (with today's code and that old list alone, `bare` gives `3524df70...` again), and the role file's `model:` line now carries the resolved id. Effect for a regular exam: no bare run of 25.12.2026 is reusable, on any host; and a `new` bundle differs between two served ids by construction.

### The one task, `designer/T8`

Same in every row below: `tree` `ab6dc5f9...`, task digest `c669820d...` (the task's bytes on 02.12.2026 and today are the same).

| rows | arm | n | model | harness | effort | `launch` | `rules_bundle` | status | denials | wall, s |
|---|---|---|---|---|---|---|---|---|---|---|
| this host, `one-task/` | new | 2 | claude-opus-5-6 | 2.1.358 | medium | `32c2502c` | `ab55134c` | measured | 0, 0 | 75, 82 |
| this host, `one-task/` | bare | 2 | claude-opus-5-6 | 2.1.358 | medium | `32c2502c` | `13faeb4d` | measured | 0, 0 | 49, 53 |
| this host, `bare-step/` | bare | 3 | claude-opus-5-6 | 2.1.358 | medium | `32c2502c` | `13faeb4d` | measured | 0, 0, 0 | 54, 51, 45 |
| owner's computer, `all/20261202-4` | bare | 3 | claude-opus-5-5 | 2.1.328 | no field | `1b9bb69f` | `650a962e` | measured | no field | 83, 113, 95 |
| owner's computer, `all/20261202-10` | new | 2 | claude-opus-5-5 | 2.1.328 | no field | `1b9bb69f` | `d9ad5c2d` | measured | no field | 87, 80 |
| owner's computer, `all/20261202-11` | new | 2 | claude-opus-5-5 | 2.1.328 | no field | `1b9bb69f` | `3d3025ac` | measured | no field | 141, 180 |
| owner's computer, `all/20261202-12` | new | 2 | claude-opus-5-5 | 2.1.328 | no field | `1b9bb69f` | `1e9013be` | measured | no field | 84, 99 |

Which of the three folders of 02.12.2026 is the designer was not read: the rows carry no role. Fields that differ from 02.12.2026: model, harness, `launch`, `rules_bundle`, and the fields added since (`effort`, `denials`). The task bytes and the tree are equal. Sizes are given as ratios of means only; the counts are kept outside this repository. On this host the arm `new` against `bare` (2 runs against 5): price 1.42, context read 1.86, output 1.58, wall time 1.56. The bare arm here against the bare arm of 02.12.2026 (5 runs against 3): price 1.19, context read 1.12, output 0.77, wall time 0.52. A judge call here against one of 02.12.2026 on this task (7 against 9): context read 0.73, wall time 0.45. The model, the harness and the tool differ between the two dates, so nothing finer is read from them: the context a bare arm reads is of the same order on both hosts.

The five bare runs of this task on this host (three of the bare step under `--jobs 2`, two of the one-task step under `--jobs 1`) carry one fingerprint and the same marks.

## The trial's not-measured list, item by item

Carrier of the list: `measure/runs/forge-roles/cloud-trial-20261226.md`.

1. **A call with the exam's own flags.** Works. The process list showed the examinee as `claude -p --model claude-opus-5-6 --effort medium --tools Read,Glob,Grep --output-format json --no-session-persistence --agent worker <task>`; the judge command and the family probe ran too; 49 arm and 49 judge rows `measured`.
2. **A whole step under `--jobs`.** Works under `--jobs 2`: 15 tasks, 90 sessions, exit 0, `finished.txt`, no unmeasured row, no `cleanup failed:` line. A higher `--jobs` (the exam of 25.12.2026 used 4): not shown by this check.
3. **Limits under parallel load.** No limit met: no step exited 3, no `cut.txt`, 98 sessions in 22 minutes. The session's own limit reading during the bare step is kept outside this repository. How far two roles of `main` (about 360 arm runs and their judges) go into the limit: not shown by this check.
4. **The sign-in after `arm.py` drops the GitHub tokens.** On the exam's road `arm.py` does not drop them. Measured: the environment of two running examinee processes (names only, read from the process table) held `GH_TOKEN`, `GITHUB_TOKEN` and `CLOUDSDK_AUTH_ACCESS_TOKEN`; `CLAUDE_EFFORT` was gone, as the effort rule says. The drop (`arm.py` `arm_env`) is called on the factory roads only; a seeded launch with no `endpoints` row passes the parent's environment less the `GIT_` names. The sign-in works with the three present. Whether it survives their removal: not shown by this check.
5. **An exact older id (a `5-5` one).** Not shown by this check: only the family `opus` was asked, and it resolved to claude-opus-5-6.
6. **Whether the examinee's context equals the one on the owner's computer.** Partly. Equal: the rule files' bytes (the `rules_bundle` measurement above), the tree, the task bytes, the launch row, the usage shape. Not shown: the harness's own system context. This host's examinee inherits the cloud session's variables (among them `CLAUDECODE`, `CLAUDE_CODE_REMOTE`, `CLAUDE_CODE_ENTRYPOINT`, `CLAUDE_CODE_SESSION_ID`, `CLAUDE_CODE_CHILD_SESSION`, `ANTHROPIC_BASE_URL`), and the host's user-level harness folder holds synced skills, plugins and remote settings that the owner's computer does not hold in this form. No committed row of the same task, tool and model exists to measure the difference against.
7. **Whose usage the nested calls draw on.** No row shows an account: a raw result names `provider: firstParty`, `costBasis: list`, `service_tier: standard`, and no account or organisation field. `claude auth status` says: signed in, method `oauth_token`, provider `firstParty`, the session's own sign-in. That the nested calls count against the same limits as the owner's sessions is `estimate, not verified`.

## What a regular exam of two roles on this host needs changed

A list for the Architect; no file named here was edited.

1. **`measure/seeded/arms.yaml`, host roots.** `copies_root` and three `repo` values name the owner's computer; the first refuses every step here. Today the operator edits the working tree and keeps it dirty for the whole exam (the host's stop hook then asks for a commit at every turn end). A form both hosts can read (a template as `sessions_dir` has, or a path relative to the tool's root) would end that. The row `old` did not stand in the way: no step named it.
2. **`measure/seeded/EXAMS.md` section 10.5, step 3.** "Compare its run rows with a local step of the same commit" has nothing to compare with: `positive` and `main` share no task, and no local positive step exists on today's tool, harness and served id. Either a local run of the same one task is made, or the step says which fields are compared (those of the table above).
3. **The served id.** `opus` resolves to claude-opus-5-6; the exam of 25.12.2026 ran claude-opus-5-5. Part B step 2 already says a newly served version ends reuse: the bare step runs whole. The tool's changes since 25.12.2026 (the dropped list, the role file's `model:` line) end reuse too, on any host.
4. **Budget and time, measured here** (`runs.jsonl` of `bare-step/`, fields `start`, `end`, `wall_s`): a bare arm run took 38 s on average, a judge run 3.4 s; under `--jobs 2` an arm run with its judge took 23 s of wall time (45 in 17 min 17 s). `new` designer on one task: 75 and 82 s. For `main` with two participants, by Part B step 2's own run counts (147 bare, about 108 a participant): about 56 minutes for bare (147 x 23 s), about 75 minutes for each participant under `--jobs 2` (108 x 83 s, halved) (`estimate, not verified`: the positive tasks are not the `main` tasks, and one task gave the `new` time). The price of a run and the estimate in money for such an exam: the amount is kept outside this repository; as ratios, a judge run costs 0.14 of a bare arm run, and on the one task a `new` run cost 1.42 of a bare one.
5. **The answers die with the container.** `<copies_root>/.../out/<run>/` (`out.txt`, `raw.txt`) is the only evidence for the reading of every LOSS, denial and outage (section 7), and it is in no result folder. On this host that reading has to happen in the same session, or the answers have to be carried out. Scanned here by kind: of 100 `out.txt` files 3 hold a host home path and 2 an e-mail form; every `raw.txt` holds session ids. So carrying them out needs the trap scan and a decision on what is stripped.
6. **Tokens in the examinee's environment.** See item 4 of the list above: on this host the examinee's process holds the three token variables, and the arm has the Read tool. The seeded launch should drop them as the factory roads do, and the sign-in should be measured once without them.
7. **Starting a step.** `Start-Process` and the Windows process checks of Part B do not apply. Here a step ran detached (`nohup setsid` around a small wrapper that writes the log and the exit code), because the host stops a background command at its cap (30 minutes by default, 2 hours at most) and a stopped `seeded.py` step never scores. `run_exam.py` and `status.py` were not tried here.
8. **A one-task check** needs a set row; none is committed for the folder `designer` (`canary` is `builder/T1`). If such checks repeat, a committed row saves the working-tree edit.
9. **Talking to the starter.** A cloud session cannot answer a session on the owner's computer without the owner's card; a changed task reaches it, its answer does not. The pull request is the answer's carrier.
10. **The operator's model.** This session, started for a Lead's track, ran on the Architect's model (`forge/CLOUD.md`, Before the start).
11. **Not tried, still open for the regular exam:** `--resume` after a cut (the folder must be pushed first, section 10.5 step 4), a participant step that reuses a bare step of the same base, `--jobs` above 2, the set `lead` (`role_from`), `score --table`.

## The trap scan

Before the commit every file of this folder was scanned for keys and tokens, e-mail addresses, IP addresses, URLs, home paths of both hosts, account and session ids, and account names; the scan's positive control (one made-up sample of each kind) hit on all eight kinds. Found in `bare-step/` and `one-task/`: nothing, nothing removed. In this file: one kind, the owner's-computer root inside the refusal's words (it stands in `measure/seeded/arms.yaml` already and is quoted because every refusal is owed word for word). This host's paths are written as `$HOME/...` and "this clone".

After the owner's word on the pull request (30.12.2026: no price of an exam run stands in this repository) a second commit removed every amount of money, every token count and the limit reading from this file, and the fields that hold them from the row files (Carriers). The first commits of the branch still hold them: the branch's history was not rewritten, by the starter's instruction.

## Carriers

- `bare-step/`: the result folder of command 1 (`finished.txt`, `runs.jsonl`, `scores.jsonl`, `lot.json`, `residual.txt`, `residual-sets.txt`, `judges/` with 45 files), removed from `measure/runs/forge-roles/positive/` in the working tree.
- `one-task/`: the same for command 2 (4 judge files), removed from `measure/runs/forge-roles/cloud-check/`.
- Removed fields: from every row of both `runs.jsonl` the fields `price`, `harness_cost`, `tokens` and `currency` (98 rows); from every row of both `scores.jsonl` the fields `price` and `tokens` (101 rows); `lot.json` holds none of them (its fields: `arm`, `label`, `run`). Every other field stands as written, so the two folders are no longer byte-equal to what the steps wrote. `score` was not run on the stripped rows; whether it reads them is not shown here.
- Counts and sums of this file: `runs.jsonl` and `scores.jsonl` of the two folders (fields `arm`, `status`, `denials`, `wall_s`, `fingerprint`, `catch`; the ratios of price and size were counted from the fields `price` and `tokens` before their removal and have no carrier here), and for the owner's computer `runs.jsonl` of `measure/runs/forge-roles/main/20261225-24` and of the four `all/20261202-*` folders named above.
- Not committed: the answers and raw results under the copies root (item 5), the step logs (their lines are quoted above).
