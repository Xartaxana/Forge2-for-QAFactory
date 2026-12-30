# Spec: exams on a cloud host, five fixes (row F31; W-992EIN, W-989EIN)

designer: forge/specs/20261230-cloud-exam-fixes-spec.md (t-11740QAK)

Память: `memory.py find --ru "экзамен*облак" --en "cloud exam"`, 30.12.2026 (the Lead's run, from the brief): W-784CWD, W-375 (superseded by W-841CWD), L-586NRG, L-139; none rules these five points.

**r1 (the Lead, 30.12.2026)**, after the Architect's rulings (F1 = A, F2 = b) and `forge/specs/reviews/20261230-cloud-exam-fixes-plan-review.md` (blocker, 2 of 9): all nine findings taken with their texts. Items 3 and 5 of 1.2 are the review's. The drop is seven names, not three: the four more are those the road scripts already drop. The one-task check is each cloud exam session's first step. 1.4's words on `denials` are about refused reads only: a read that succeeds leaves no trace.

## 1. For the Architect: the roots and the text of section 10.5

variety: none -- the forge's own exam tool; no path of `factory/` is touched, so no invariant of the frame spec and no line of factory/RULES.md is.

### 1.1 Fork F1: the form of the roots in `measure/seeded/arms.yaml`

Two kinds of value name the owner's computer: `copies_root`, and `repo` of `export` and of the rows `new` and `bare`.

| option | the owner's computer | a cloud host | cost |
|---|---|---|---|
| **A (recommended)**: `copies_root` = a template, the variable FORGE_COPIES with today's folder as its default (exact value in 2.2), read by `arm.resolve` as `sessions_dir` is; `repo` = `.`, read from the checkout that holds this arms.yaml | the same folder as today, nothing to set | one variable in the start command; without it the step is refused before any launch, because the default is no absolute path there | about 10 lines of code |
| B: templates for all four values | as today | two variables, and the second one says what the tool knows already | the same code, one more way to be wrong |
| C: everything relative, `copies_root` = `../forge2-copies/seeded` | the folder moves with the worktree an exam runs in | nothing to set | moves the owner's folder: against the brief's first edge |
| D: `copies_root` = `~/forge2-copies/seeded` | the folder moves to the home folder, the earlier answers stay in the old one | nothing to set | the same |

Why `.` is safe: the commits of `export`, `new` and `bare` are commits of this repository (brief, Facts). A linked worktree shares the main checkout's objects, so the bytes cut from them are the same; a cloud clone holds them after `forge/tools/cloud_start.sh` (full history). The row `old` names another repository and keeps its absolute path; only the rows a step picks are checked (`preflight` gets the result of `pick`), so a step without `old` runs where that repository is absent.

### 1.2 The new text of `measure/seeded/EXAMS.md`, section 10.5, items 3 to 5, word for word

```
3. **First the sign-in, then one task.** Below, `<path>` is the `PATH=` prefix that `forge/tools/cloud_start.sh` prints, and `<clean>` is
   `env -u GH_TOKEN -u GITHUB_TOKEN -u CLOUDSDK_AUTH_ACCESS_TOKEN -u CLAUDE_CODE_MESSAGING_TOKEN -u CLAUDE_CODE_MESSAGING_SOCKET -u AWS_ACCESS_KEY_ID -u "AWS_SECRET_""ACCESS_KEY" FORGE_COPIES="$HOME/forge2-copies/seeded"`.
   The first command of a cloud exam session, before any arm run, from the root of the clone:
   `<path> <clean> python -B measure/tools/seeded.py judge --set cloud-check --task designer/T8 --answer measure/seeded/forge/designer/T8/task.md`.
   An arm has the Read tool, so arm.py starts every session of an exam without these seven names, and `env -u` takes them from the programs that start it. The command
   measures that the harness signs in without them. It passes with exit 0 and no `judge did not run` in its lines; the marks it prints mean nothing. Anything else (as a
   rule `refused: model probe opus (...): the probe failed (...)`) stops the session: the hand-back gives the tool's words as printed, and nothing is tried again with the
   variables put back.
   What is left: the cloud session's own process still holds the names, and a sign-in variable stays in the examinee's. Whether an arm's Read opens another process's
   environment was not measured. A read that succeeds leaves no trace: `denials` counts refused calls only, and the trap scan sees only the files it is given.
   The first exam step of each such session is a check of one task, not the positive set: `run --set cloud-check --role designer --model opus --arm new --arm bare --repeat 2`.
   A cloud host is no new model and no new harness, so by itself it calls for no run of `positive` (section 6 says when that set runs). Read the step's rows beside rows of
   the owner's computer. Equal on one commit and one served id: `launch`, `effort`, `tree`, `rules_bundle` of the same arm and role, and `task` on the same task; `status`
   measured and `agree` yes in every row (the harness's output fits `shapes`). Named with both values, a difference is no fault: `model`, `harness`, the judge's id. Counted:
   `unmeasured` rows and rows with `denials` above 0. `positive` and `main` share no task: with no row of designer/T8 from the owner's computer on this commit, `task` is
   left out and the result says so. A `bare` row whose id does not start with the folder's `finished.txt` stamp was reused and says nothing of this host; `new` is always launched.
   Not tried on a cloud host as of 30.12.2026: `--resume`, `--jobs` above 2, an exact older id, the set `lead`, the drivers of Part B step 6.
4. The container is temporary, and two things die with it. The result folders: each is committed and pushed to a branch before the session ends, and lands by the usual road; a step
   cut by a limit resumes only if its folder was pushed. The answers (`<copies_root>/forge-roles/<set>/<stamp>/out/`): no result folder holds them, and every LOSS, denial and
   outage is read from them (section 7). They are read in the same session, or the `out.txt` files that reading needs are carried out in the report folder after the trap scan;
   `raw.txt` holds session ids and is never carried out.
5. The session's brief names the set, the role, the repetitions and `--jobs`, and says: no step beyond these, no key or address in any file, the trap scan before each push. arms.yaml is
   not edited there: FORGE_COPIES names the copies folder, an absolute path outside every repository. A step names its arms (`--arm`); the row `old` needs a repository a cloud
   host does not have. `Start-Process` is absent, and the host stops a long background command, so a step starts detached, with its log and its exit code
   (`<path>` and `<clean>` as in item 3; `;` and not `&&` after `mkdir`: with `&&` a shell that holds the tokens waits beside the step):
   `mkdir -p "$HOME/exam"; <path> <clean> nohup setsid sh -c 'python -B measure/tools/seeded.py run <the step> > "$HOME/exam/<step>.log" 2>&1; echo "exit $?" >> "$HOME/exam/<step>.log"' > /dev/null 2>&1 < /dev/null &`
   (not run on a cloud host in this form). The log's last line `exit <n>` ends the step; no such line and no live process: the step was stopped, and its folder never scores
   (section 6, Finished or nothing). Read the log at intervals, never by a blocking wait.
```

In the paragraph above the items one sentence is no longer true: `No exam step has run there yet.` becomes `One task was checked there on 30.12.2026 (W-992EIN).`

### 1.3 The sign-in: ruled by the Architect (30.12.2026)

One command measures the sign-in without the seven variables: the first command of the cloud session of the regular exam (W-989EIN), after points 1 and 2 are in main, before any arm run. A failure stops the session with the tool's words; there is no second try with the variables put back.

The command is `seeded.py judge` (text above), because it takes the exam's own road: `arm.py launch` -> `run_cmd`, first the family probe, then one judge call, a second when the first says `unsure`. It takes the exam's road, so it also shows that the road starts. That the names are gone is shown by T1 and, for this command, by `env -u`. It launches no arm, claims no result folder and writes only under the copies folder, so it also proves the new `copies_root` on that host.
- Passed: exit 0, one line per mark, none with `judge did not run`.
- Failed: exit 2 and `refused: model probe opus (arms.yaml launch judge_model): the probe failed (<status>); nothing launched, evidence in <folder>`. `<status>` is `unmeasured: harness exit <n>` when the harness ends with an error; what the harness wrote to stdout is in `raw.txt` of that folder; its stderr is kept nowhere. A usage limit reads the same, since arms.yaml has no `limit_exit` for Claude: the session stops then too, and the words tell which it was.
- Until this command has passed, "the harness signs in without the seven names" is `estimate, not verified`. The code of node N1 does not rest on it; the first exam on a cloud host does.

### 1.4 Fork F2: the parents' environment on Linux

After the drop the examinee's own process holds none of the seven names. Its parents (`arm.py`, `seeded.py`, the cloud session) still do, and on Linux a process of the same user can read `/proc/<pid>/environ`. Whether the harness's Read tool opens such a path is not measured; it refuses reads outside the arm's folder as a rule, and such a refusal is counted in `denials`.
- (a, the designer's recommendation) Accept: rows with `denials` above 0 are read at every exam already (section 7). The factory's roads stand the same way.
- (b, RULED) Start the step with `env -u` for the seven names: clears two parents of three, and gives one rule a second place.
- (c) is not taken: whether such a rule holds is not measured. It would move the `launch` digest; today that costs no reuse (0 of 1518 bare rows of `main` and `all` are reusable), after the next bare step it would.

## 2. Node N1: code, data, texts (one builder, two commits: point 1 first, then the rest)

manifest: tier: builder; critic after it; wall 60 min
owns: `measure/tools/arm.py`, `measure/tools/seeded.py`, `measure/seeded/arms.yaml`, `measure/seeded/forge/sets.yaml`, `measure/seeded/EXAMS.md`, `measure/tests/test_seeded.py`

### 2.1 Point 1: the seven names go at the one place every harness call passes (`arm.py`)

`without_effort` becomes `session_env` (3 places, all in arm.py: the definition, `run_cmd`, `harness_env`):

```python
# after SECRETISH: the session's other credentials on a cloud host; the road scripts drop them too (measure/free-path/road)
SESSION_KEYS = ("AWS_ACCESS_KEY_ID", "AWS_SECRET_" + "ACCESS_KEY", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_MESSAGING_SOCKET")

def session_env(env):
    """env less EFFORT_ENV (an override would change a run the fingerprint calls equal) and SECRETISH + SESSION_KEYS (the session's credentials:
    an examinee has the Read tool), in any case (Windows folds names). Every other name stays, a sign-in variable too."""
    return {k: v for k, v in env.items() if k.upper() not in EFFORT_ENV + SECRETISH + SESSION_KEYS}
```

`run_cmd` keeps its line (`env = session_env(HIO.genv() if env is None else env)`), so one drop covers the examinee, an `endpoints` row's own environment, the judge, the family probe and the version command. The words `the parent's environment less GIT_*` in the module docstring and in `run_cmd`'s docstring gain `, the effort names, SECRETISH and SESSION_KEYS`.

The judge and the probe drop the names as well, on purpose: they have no Read tool and do not need the drop for safety, but one road is less code than two, and the probe then measures the sign-in before each step's first paid run. `harness_env` drops the four as well, and a name in another case, and lists them in `env_dropped`; `arm_env` stays as it is.

### 2.2 Point 2: the roots (`seeded.py`, `arms.yaml`)

`load_arms` ends with `return placed(root, doc)`:

```python
def placed(root, doc):
    """This host's places: `copies_root` is a template (arm.resolve); a relative `repo` is read from the checkout that holds
    this arms.yaml, an absolute one stays (os.path.join)."""
    types(doc, {"copies_root": str}, ARMS_REL)
    copies = arm.resolve(doc["copies_root"])
    if copies is None:
        raise Refuse("%s copies_root %s: does not resolve; set the variable it names" % (ARMS_REL, doc["copies_root"]))
    doc["copies_root"] = copies
    for src in [doc["export"]] + [r["source"] for r in doc["arms"]]:
        src["repo"] = os.path.join(root, src["repo"])
    return doc
```

It stands in `load_arms`, not in `check_copies`, so every reader of the loaded file (`run`, `judge`, `Exam`, the two scripts of 22.12.2026) gets the real path.
- `check_copies`: the refusal's words become `must be an absolute path outside every repo (C0-2); on another host set the variable its template in arms.yaml names (EXAMS.md 10.5)`.
- `check_source`: its words gain `; a shallow clone lacks it: git fetch --unshallow origin`.
- arms.yaml: `copies_root` = `{env:FORGE_COPIES|C:/QAFactory/forge2-copies/seeded}`; `repo` of `export`, `new` and `bare` = `.`; the row `old`, every `sha` and the whole `launch` row stay byte for byte. The `note` gains: `copies_root is a template (arm.py resolve): FORGE_COPIES names the folder on another host. A relative repo is read from the checkout that holds this file.`

### 2.3 Points 3 to 5: texts and the set row

- EXAMS.md 10.5: the text of 1.2, word for word, and its one changed sentence above the items.
- sets.yaml, after `canary` (which gains its comma): `"cloud-check": {"folders": ["designer"], "tasks": ["designer/T8"]}`. No `steps`: that key's step stands in the row `positive`. The sets `main` and `positive` stay as they are.

### 2.4 Edges

| edge | what happens | kept by |
|---|---|---|
| the fingerprint | unchanged. `arm.fingerprint` holds mode, model, harness, launch (`command`, `text_key`, `models_key`), tree (`export.sha`), task, rules_bundle (overlay bytes and drop list), effort, endpoint; none reads the environment, `copies_root` or a `repo` | `launch` and every `sha` untouched |
| earlier rows | every row reusable before the change is reusable after it (`reusable`: `arm.compare`, the key, the judge's head and id). The bare rows of 25.12.2026 were already not reusable, for other reasons (the drop list grew, the role file carries the resolved id) | the same |
| the check's own rows | `cloud-check` is a result base of its own, so `prior_rows` never mixes them into `main` or `positive`. The fingerprint names no host, so its `bare` rows can be reused from another host: said in item 3 | text of 1.2 |
| a name in another case | dropped (`k.upper()`) | T1 |
| a name unset | nothing to drop, no word | T1 |
| an `endpoints` row with `env` and `unset` | `child_env` as today, then the same drop over its result, so a row cannot put one of the names back | T1 |
| a sign-in variable | stays: only SECRETISH and the effort names go, by whole name | T1 |
| FORGE_COPIES unset or empty | the default: the owner's folder; on a host where it is no absolute path, refused with the way out | T2 |
| FORGE_COPIES relative, or inside a repository | refused by `check_copies` before the first launch, for `run` and `judge` alike | T2 |
| a value with a brace left, or a name with no default | refused by `placed`, the template shown | T3 |
| `repo` from a linked worktree | the same objects, so the same bytes | DoD 3 |
| a shallow clone | the commit is absent: `frozen sha ... unreachable`, now with the way out | existing refusal row |
| the row `old` where its repository is absent | refused only when a step picks it, as today | `pick`, then `preflight` |
| `--root D` | the relative `repo` follows D, whose arms.yaml it is | `placed(root, doc)` |

States of what is read: arms.yaml and sets.yaml absent, empty or cut are refused by `read_doc` as today; the copies folder absent is made, as today; a repository gone between the check and the export is refused by `export` (`git archive failed`), as today.

### 2.5 Checks added or altered

| check | owner | class |
|---|---|---|
| `copies_root` resolves and is text | data (code) | shape |
| `copies_root` absolute, outside every repository (words only) | data (code) | safety |
| the frozen commit is reachable (words only) | data (code) | presence |
| the sign-in command of 1.3 | judgment (the session's Lead reads it; the Architect ruled what a failure means) | safety |

### 2.6 Tests, strongest first (`measure/tests/test_seeded.py`)

- test: T1, in place of `test_child_env_has_no_effort_override` (same table of three environments). Set the two effort names, the names of `arm.SECRETISH` and `arm.SESSION_KEYS` and one sign-in name (`CLAUDE_CODE_OAUTH_TOKEN`), all with dummy values; the third environment adds `claude_effort` and `gh_token`. A real child started by `arm.run_cmd` prints the NAMES it holds out of these; for each environment the answer is the sign-in name alone. expected from: row F31 (1); brief, Edges 2 and 3.
- test: T2, `test_places_on_another_host`, on the committed arms.yaml. FORGE_COPIES removed: `load_arms(ROOT)["copies_root"]` is `C:/QAFactory/forge2-copies/seeded`, and `repo` of `export`, `new` and `bare` is ROOT (`os.path.samefile`). Then three values: a folder under `tmp_path` passes `check_copies`; a relative one and one under ROOT are refused with `set the variable`. expected from: row F31 (2); brief, Edges 1 and 5.
- test: T3, one row of `REFUSALS`: `{"copies": "{env:FORGE_UNSET_X}"}` -> `does not resolve`. expected from: brief, Edge 5; 2.2.
- test: T4, one more assert in `test_committed_data_rows`: `cloud-check` is `["designer/T8"]` and a part of `positive`. expected from: row F31.

Probe, on a byte copy or with `mutate_once.py`: without `+ SECRETISH` T1 is red; with `placed` returning the document unread T2 is red.

### 2.7 DoD

1. `python -B -m pytest measure/tests/test_seeded.py -q -p no:cacheprovider -k "effort or places or refusals or committed_data or resolve or endpoint or positive_sets"` (use T1's new name in `-k` if it changes)
2. `python -B -m pytest measure/tests/test_arm_prepare.py measure/tests/test_score.py -q -p no:cacheprovider -k "harness_env or env_drop"`
3. From the builder's linked worktree, with no launch: `python -B -c "import sys; sys.path.insert(0,'measure/tools'); import seeded as s; d=s.load_arms(s.ROOT); s.preflight(d, s.pick(d,['new','bare']), 'designer'); print(d['copies_root'], d['export']['repo'])"` prints the owner's folder and the worktree
4. `git diff origin/main -- measure/seeded/arms.yaml` shows five changed lines: `note`, `copies_root`, three `repo`
5. `python -B forge/tools/ci.py --local --head HEAD` after the commit; the whole test set runs on CI

No `claude` call and no exam in this node.

### 2.8 Estimate (`estimate`; to measure: `git diff --stat origin/main`)

Code: arm.py about 6 changed lines, seeded.py about 18. Tests: about 20 changed lines, of which T1 replaces 7; if they pass the code lines, T4 goes first. Data: 6 lines. Text: section 10.5, 3 items.

## 3. Order and producers

1. N1 lands, point 1 as its first commit. The record of the check (pull request 431) lands on its own; no text here points at its path.
2. The cloud session of the regular exam (W-989EIN) runs the sign-in command first, then the one-task check of item 3. Producer of that answer: that session, in its `result.md`. The Lead puts the command and the stop rule of 1.3 into its brief.
3. Who else orders the same: Part B step 6 of EXAMS.md (detached start, Windows form) stays; item 5 is its form for a cloud host. Section 6 stays the one place that says when `positive` runs. No other text orders a sign-in check.

## 4. Readers

Lists from the Lead's `ctx31.txt`; everything under `forge/archive/` is a record: unchanged.

| file | readers outside archive | answer |
|---|---|---|
| arm.py | `factory/cmd/factory/project_test.go`, `factory/tools/pages_check/pages_check.go`; baselines, mechanisms.json, refs.json; the cards and scripts under `measure/mybooks/`; `test_arm_prepare.py`, `test_codex_arm_launch.py`, `test_score.py`, `refusing_arm.py` | unchanged: no command, field or exit moves; `test_arm_prepare.py` reads `harness_env` (DoD 2); also `measure/tools/run_closing.py` (reads `log_rows`) and `measure/critic-signs/make_run.py` (reads `arm_env`): unchanged |
| seeded.py | baselines, calibration-history.md, mechanisms.json, refs.json, `forge/tools/journal.py`, the cards under `measure/mybooks/`, `measure/tools/price.py` | unchanged: no flag or row field moves |
| arms.yaml | `test_arm_prepare.py`, `test_codex_arm_launch.py`, `test_score.py`; arm.py by `ARMS_FILE` | unchanged: they read `launch` and `shapes` |
| EXAMS.md | calibration-history.md, `forge/worklist-rows.yaml` | unchanged: the section keeps its number and title |
| sets.yaml | `test_seeded.py` | T4 in N1; the test that splits `all` names its three sets, so a new row does not touch it |

Raw readers of `copies_root` or `repo` in arms.yaml (Grep `load_arms\(|\["copies_root"\]|\["repo"\]` over `*.py`): seeded.py itself, and `rejudge_old_head.py` and `run_savant15.py` under `measure/runs/forge-roles/all-20261222/`. `run_savant15.py` gets the resolved path; `rejudge_old_head.py` runs an old tree's own files and is not touched. No reader takes it raw from the file.

Blind spots:
- transitive: `run_exam.py` of five exams calls `arm.run_cmd` for the version only; the Codex adapter is started through `run_cmd` and so loses the seven names too, which it does not read.
- a built path or name: `ARMS_FILE` (above); the session folder's name follows the copies path, unchanged on the owner's computer.
- a pinned value: `without_effort` 3 hits, all in arm.py; `FORGE_COPIES` and `cloud-check` 0 hits in code (Grep over the repository; positive control: `without_effort` in the same call).
- a short stem: none. Prose out of scope: specs and results that quote the old values are records.
- a stale base: the local `main` is older than `origin/main` in three owned files, in none of the functions changed here; the worktree is cut from `origin/main`.

## 5. Forks

- **F1** the form of the roots: A, B, C or D (1.1). RULED by the Architect 30.12.2026: A.
- **F2** the parents' environment on Linux: a, b or c (1.4). RULED by the Architect 30.12.2026: (b), with the drop in code kept and what is left said in item 3; (c) is not taken: whether such a rule holds is not measured. It would move the `launch` digest; today that costs no reuse (0 of 1518 bare rows of `main` and `all` are reusable), after the next bare step it would.

## 6. Small choices closed by the designer

- The drop stands in `run_cmd`'s filter, not in `child_env`: `child_env` answers None for a row without `env`, and a second place would have to repeat it.
- `without_effort` is renamed, since its old name would no longer say what it does.
- `repo: "."` in place of a new word such as `self`: `os.path.join` reads both forms with no branch.
- A number or a list in `copies_root` is refused by name; until now it ended in a traceback.
- The sign-in command reads the task's own `task.md` as the answer: a committed text, so the command needs no second file.
- No step's price, tokens or limit readings stand here (W-931ZSB).

## 7. Reading trail

Read: the brief; the dispatch header; rows F31 and F13 of the decision table; the cloud check's result; ctx31.txt; EXAMS.md from Part B to the end; arms.yaml whole; TESTING.md; cloud_start.sh; in seeded.py the constants, `load_arms`, the sources and the tree, `Exam`, resume, `spec_for`, `endpoint_check`, `call_arm`, the judge, the probe, reuse, cleanup, `run`, the set checks, `main`; in arm.py the header, `resolve`, `child_env`, `run_cmd`, `fingerprint`, `compare`, `launch`, `arm_env`, `harness_env`, `segment`; in test_seeded.py the fixture world, the endpoint tests, `REFUSALS`, the effort tests, the set tests; the env tests of test_score.py; the row `positive` of sets.yaml.

Measured by the designer (Read and Grep only): the callers of `run_cmd`, `without_effort`, `load_arms` and `check_copies`; that `positive` holds `designer/T8`; that `judge` accepts `--task <folder>/<task>` and `--answer <file>` and checks the copies folder before its probe.

Not measured: the sign-in without the seven names (1.3); the start line of item 5 in this exact form (a near form ran on 30.12.2026); whether Read opens `/proc/<pid>/environ` (1.4); the line counts of 2.8.
