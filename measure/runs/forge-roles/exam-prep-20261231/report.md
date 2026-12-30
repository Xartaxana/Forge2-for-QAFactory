# Preparation of the next regular exam of the roles designer and lead, 30.12.2026

Card L-715ZSB; the owner's words W-989EIN, W-992EIN. No exam was run: its launch waits for the owner's word on its time. No amount stands here (W-996EIN, W-997EIN). Model versions are not written here: the rows hold them (`fingerprint.model`).

## Part 1. The arm `new` puts the project's two pages

What changed and its witness stand in the pull request. What an operator meets: the pin of the row `new` (`828687e6`, 25.12.2026) is older than both pages (`8b519e57d` and `3f14910b0`, 28.12.2026), so from this change on every step with `--arm new` is refused until the exam re-pins the row. The check of Part 2 therefore ran before the change, on commit `d2eb2c21`.

## Part 2. The cloud host check of EXAMS.md section 10.5, items 3 to 5

Host: one cloud session, commit `d2eb2c21`, `arms.yaml` as committed, `<path>` and `<clean>` as item 3 writes them.

| step | command | exit | result |
|---|---|---|---|
| sign-in, item 3 | `judge --set cloud-check --task designer/T8 --answer measure/seeded/forge/designer/T8/task.md` | 0 | two mark lines, no `judge did not run`: passed, the harness signs in without the seven names |
| one task, item 5's detached form | `run --set cloud-check --role designer --model opus --arm new --arm bare --repeat 2` (no `--jobs`) | 0 | `measure/runs/forge-roles/cloud-check/20261230`, `finished.txt` present, last log line `exit 0`; 22:50:49Z to 22:55:33Z |

Launched: 4 arm runs (`new` 2, `bare` 2) and 4 judge runs. Every run id starts with the folder's stamp, so no `bare` row was reused. `unmeasured` rows: 0 of 8. Rows with `denials` above 0: 0 of 4 (judge rows carry no such field). No `cleanup failed:` line in the log. Marks, alike in both arms: T8-1 `caught` 4 of 4, the intact passage T8-I1 no alarm 4 of 4.

Rows beside those of the owner's computer: the bare step of 26.12.2026 (`measure/runs/forge-roles/main-claude-bare-20261226/results/20261226` and `20261226-4`), the committed rows there with the same served arm version. They come from an older commit of the tool and hold no `new` row, so item 3's condition "one commit" is not met by any committed row; the last column says what that leaves.

| field | this host | owner's computer, 26.12.2026 | reading |
|---|---|---|---|
| `launch`, arm rows | `32c2502c` | `32c2502c` | equal |
| `launch`, judge rows | `f9fdabf4` | `f9fdabf4` | equal |
| `effort` | medium | medium | equal |
| `tree` | `ab6dc5f9` | `ab6dc5f9` | equal |
| `rules_bundle`, `bare` | `13faeb4d` | `3524df70` | not comparable: the tool's list of dropped paths grew between the two commits (traced in `../positive-cloud-20261230/result.md`) |
| `rules_bundle`, `new` designer | `ab55134c` | none | no row to compare |
| `status`, `agree` | measured, yes, in 8 of 8 | measured, yes, in every row | equal |
| served arm version | the family `opus`, resolved by the probe | the same version, given by its exact id | equal |
| judge version | the version of the arms | an older one | named, no fault |
| `harness` | 2.1.358 | 2.1.357 | named, no fault |
| `task` | `c669820d` | no row of designer/T8 on this commit | left out, as item 3 says; the rows of this task from 02.12.2026 hold the same digest (`../positive-cloud-20261230/result.md`) |

Beside the cloud check of the same day (`../positive-cloud-20261230/one-task`, another container): `launch`, `effort`, `tree`, `task`, `rules_bundle` of both arms, the served version and the harness are equal. That run still had the token variables in its environment; this one did not.

Not done: the prices of this step were not sent. The step printed `prices not sent (cannot tell whether the repository is private ...)`, as item 4 expects under `<clean>`. The printed `send` command, run without `<clean>`, ended with exit 3: GitHub access to the private repository is not enabled for this session. To enable it the session has to name that repository in a tool call, and its brief forbids printing the setting's value. The full rows of these 8 runs end with the container.

Not measured: `--jobs` above 1; `--resume`; the set `lead`; the drivers of Part B step 6; whether an arm's Read opens another process's environment.

## Part 3. What the next `main` exam still waits for (Part B, steps 1 and 2)

A reading of the work list, git and the committed folders; nothing was run.

### Named by step 1, and done

| what | record | state |
|---|---|---|
| J1, the judge's reason | L-129 | done (920c345) |
| judge calibration `20261224-l127` | L-127 | done: 20 of 20 marks agree |
| judge calibrations `20261224-k1`, `20261224-k1r` | L-128 | done: 436 of 436 and 347 of 347 after the rulings of D-94CWD |
| the role-neutral judge head | L-40 | done with the same calibration (18a8ecbe) |

These were owed before the `main` exam of 25.12.2026 and were closed that day; step 1 still spoke of them as owed.

### Still open

1. **A judge calibration of the keys changed since.** The calibration of 25.12.2026 judged the keys of commit `27f429e3`. L-651JHC and L-658GOR then changed 17 of the 49 keys of `main`, 31 items and passages: architect T1, T5, T6, T9; designer T1, T2, T4, T6; lead T1, T2, T4, T5, T6; scout T3, T7, T8, T12 (counted by comparing each parsed `key.yaml` at `27f429e3` and at `d2eb2c21`). W-807CWD asks for their calibration before the next exam. No folder under `judge-calibration/` is newer than `20261224-*`. Record L-758RLO, opened here.
2. **L-660JHC** (node K): the walk of the keys that name `COORDINATOR.md` and the ruling on which rule files join the row's `closure`. Its text names `828687e6`; at a new pin the walk is made against that pin. Its condition, the owner's decision to hold the exam, is met by W-989EIN.
3. **L-661JHC** (node R): the key review of builder/T8 T8-1. The same condition, met. Its key joins the calibration of point 1.
4. **The steps of step 1 itself**: the worktree, the new pin of the row `new` (a commit that holds both project pages), the report folder with the three scripts.
5. **The positive set**: the family `opus` serves a newer version than the exam of 25.12.2026 ran. Section 10.1 puts `positive` before `main` for a new model; W-992EIN keeps it to a change of model. On the new version only the bare step of `positive` was run (`../positive-cloud-20261230/bare-step`, no miss). Whether a new version of one family is a new model is a question for whoever sets the exam's time; recommended: no participant step, the bare step stands.

L-687VTL is open on the list while six commits of 30.12.2026 name it; step 1 does not wait for it.

### Budget by step 2, family `opus`, participants designer and lead

Unit: one arm run of the reference model of step 2. By its multiples an arm run on this family is 3.1 and a judge run 0.59.

| part | arm runs | units |
|---|---|---|
| bare, 49 tasks x 3 | 147 | about 540 |
| designer, `new`, 2.2 per task | about 108 | about 400 |
| lead, `new`, 2.2 per task | about 108 | about 400 |
| sum | about 363 | about 1340 |

- Each arm run has one judge run inside its units; a second one after `unsure` is not counted.
- The bare step is budgeted whole: the served version, the harness version and `rules_bundle` all differ from the rows of 25.12.2026, and the bare rows of 26.12.2026 stand outside the result base and had another harness and judge.
- The multiple 3.1 was measured on an earlier version of the family (02.12.2026). For the version served now it is `estimate, not verified`.
- Not in the sum: the calibration of point 1 and any run of `positive`.
- Time: by step 2's figures, one task at a time, bare about 4.3 h and a participant about 2.0 to 2.6 h (four fifths of the set `all`). Measured on the owner's computer with `--jobs 4`: bare 34 min (26.12.2026, `main-claude-bare-20261226`), the designer and the lead 37 min each, side by side with the critic (25.12.2026, `main-20261225/claude-opus-5-5.driver.log`). On a cloud host only `--jobs` up to 2 was tried.
