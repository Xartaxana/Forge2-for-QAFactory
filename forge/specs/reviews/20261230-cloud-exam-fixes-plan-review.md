# Plan review: exams on a cloud host, five fixes (F31), t-11743QAK

Reviewed: `forge/specs/20261230-cloud-exam-fixes-spec.md`, as it stands after the Architect's rulings (F1 = A, F2 = b). Built in a scratch clone of `origin/main` e0f975e26 and run against a stand-in harness. No `claude` launch, no exam.

`forge/specs/20261230-cloud-exam-fixes-spec.md: blocker -- the examinee keeps four other session credentials the repo already knows of (1), and the start line leaves a shell with the tokens beside the step and starts the wrong python (2); the design stands, each fix is small`
`failure_class: recon`

The sign-in command does what 1.3 claims (Spot-checks). Findings 1 and 2 are the ones that block.

## Findings

1. **Blocks. 2.1 and item 3: three names are not all the session's credentials.** `forge/specs/20261215-thin-pass-cloud-plan.md` lists four more that the arms' launch on a cloud host dropped: AWS_ACCESS_KEY_ID, the AWS secret key variable, CLAUDE_CODE_MESSAGING_TOKEN, CLAUDE_CODE_MESSAGING_SOCKET. `measure/free-path/road/stages.py::__init__` and `lens.py` drop them in code. F31 says "as the factory's roads do"; `arm_env` is only one of those roads. After N1 an examinee still holds the four.
   - Nested `claude -p` ran without the four on 15.12.2026 (`measure/runs/phase4/free-path/unfamiliar/result.md`, Limits), so the sign-in does not need them.
   - Not measured: whether today's cloud host still sets them. The messaging token is set in my own session on the owner's computer today (name read, no value).
   - Fix, `arm.py`, after SECRETISH (SECRETISH and `arm_env` stay):
     ```python
     # the session's other credentials on a cloud host; the road scripts drop them too (measure/free-path/road)
     SESSION_KEYS = ("AWS_ACCESS_KEY_ID", "AWS_SECRET_" + "ACCESS_KEY", "CLAUDE_CODE_MESSAGING_TOKEN", "CLAUDE_CODE_MESSAGING_SOCKET")
     ```
     and in `session_env`: `not in EFFORT_ENV + SECRETISH + SESSION_KEYS`. In its docstring `SECRETISH (the session's tokens:` becomes `SECRETISH + SESSION_KEYS (the session's credentials:`. T1 sets `*arm.SESSION_KEYS` too.
   - 2.1, last paragraph: "`harness_env` drops the four as well, and a name in another case, and lists them in `env_dropped`; `arm_env` stays as it is."
2. **Blocks. Item 5, the start line.** Two faults, both shown by running it with stand-in programs in bash:
   - `mkdir ... && env -u ... &` puts the whole list in the background. A copy of bash waits for the step and holds the tokens to its end: the very thing (b) removes. With `;` no such shell is left.
   - "after the `PATH=` prefix" puts the prefix before `mkdir`, and only `mkdir` gets it. The step ran on the other `python` (on the host: 3.13, not the prepared 3.12).
   - Fix: the text of item 5 below.
3. **Before the merge. Item 3, "the trap scan ... is what would show a leak".** It would not. The scan reads only the files carried out. A read that succeeds is in no `denials` (`seeded.py::denials` counts refused calls), and `--no-session-persistence` leaves no transcript. 1.4 has the same gap: "such a refusal is counted" speaks of the harmless case only. Also unsaid: a sign-in variable stays in the examinee's own process. Fix: the text of item 3 below.
4. **Before the build. DoD 2 cannot be green on the owner's computer.** `test_launch_refusals_dry_run_and_answer` fails there before and after the change (it expects `/free/tests` with forward slashes). The test that reads the changed function stands in `test_arm_prepare.py`. Fix: "2. `python -B -m pytest measure/tests/test_arm_prepare.py measure/tests/test_score.py -q -p no:cacheprovider -k "harness_env or env_drop"`" (2 passed). In section 4, row arm.py: "`test_arm_prepare.py` reads `harness_env` (DoD 2)" in place of `test_score.py`.
5. **Before the build. Sections 1.4 and 5: the reason against (c) is not true today.** No earlier bare row is reusable now. Counted with this tool over `main` and `all`: 0 of 1518 rows have today's `rules_bundle`; 588 have today's `launch`. The condition: arm `bare`, built as `worker`; rows of `old` not counted. The ruling itself is the Architect's. Fix, both places: "(c) is not taken: whether such a rule holds is not measured. It would move the `launch` digest; today that costs no reuse (0 of 1518 bare rows of `main` and `all` are reusable), after the next bare step it would."
6. **Before the build. Section 1.3, three inexact statements.**
   - "then one judge call": two when the first says `unsure`. Fix: "then one judge call, a second when the first says `unsure`".
   - "the harness's own words are in `raw.txt`": `run_cmd` keeps stdout only. Fix: "what the harness wrote to stdout is in `raw.txt` of that folder; its stderr is kept nowhere".
   - "would measure the sign-in and not our drop": this command does not show the drop either; its lines name no variable. Fix: "It takes the exam's road, so it also shows that the road starts. That the names are gone is shown by T1 and, for this command, by `env -u`."
7. **Before the merge. Item 3: when is the one-task check owed?** "The first exam step on a cloud host" was already run on 30.12.2026, so the session of W-989EIN can read it as done, and section 3 (2) names only the sign-in. The container is new each time and the start line was never run in this form, so I read it as each session's first step. The old item 3 also held a list of what was not tried; the new one drops it. Fix: the text below. Section 3 (2) gains: "then the one-task check of item 3".
8. **Before the build. Larger than the need: the type check of `repo` and `sha`** (one line of `placed`, one row of T3). No edge asks for it, and a number there stops before any launch today too. Without both the tests pass, and test lines equal code lines. Fix: cut both; section 6, fourth point: "A number or a list in `copies_root` is refused by name; until now it ended in a traceback."
9. **Before the build. Section 4.**
   - "a stale base": local `main` differs from `origin/main` in `arm.py`, `seeded.py` and `test_seeded.py`. Fix: "the local `main` is older than `origin/main` in three owned files, in none of the functions changed here; the worktree is cut from `origin/main`."
   - "Both scripts take the path ... resolved one" is false for `rejudge_old_head.py`: it loads the `seeded.py` and arms.yaml of an old tree. Fix: "`run_savant15.py` gets the resolved path; `rejudge_old_head.py` runs an old tree's own files and is not touched."
   - Row arm.py gains: "`measure/tools/run_closing.py` (reads `log_rows`), `measure/critic-signs/make_run.py` (reads `arm_env`)": unchanged.

### Replacement text, items 3 and 5 (item 4 stays)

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
```

```
5. The session's brief names the set, the role, the repetitions and `--jobs`, and says: no step beyond these, no key or address in any file, the trap scan before each push. arms.yaml is
   not edited there: FORGE_COPIES names the copies folder, an absolute path outside every repository. A step names its arms (`--arm`); the row `old` needs a repository a cloud
   host does not have. `Start-Process` is absent, and the host stops a long background command, so a step starts detached, with its log and its exit code
   (`<path>` and `<clean>` as in item 3; `;` and not `&&` after `mkdir`: with `&&` a shell that holds the tokens waits beside the step):
   `mkdir -p "$HOME/exam"; <path> <clean> nohup setsid sh -c 'python -B measure/tools/seeded.py run <the step> > "$HOME/exam/<step>.log" 2>&1; echo "exit $?" >> "$HOME/exam/<step>.log"' > /dev/null 2>&1 < /dev/null &`
   (not run on a cloud host in this form). The log's last line `exit <n>` ends the step; no such line and no live process: the step was stopped, and its folder never scores
   (section 6, Finished or nothing). Read the log at intervals, never by a blocking wait.
```

replacement texts: 1 to 9 and items 3, 5 re-read; not re-read: none. Run: 1 (T1 widened, the endpoint tests, DoD 2 as replaced: green; the `env -u` form with seven names leaves 0 of the 6 set), 2 (stand-ins: right python, `exit 3` in the log, no process of the step's start with the tokens; `setsid` was a stand-in), 8 (152 passed). Read only: the rest.

## Questions of the gate

- Q1 fit to the spec: blocker -- 1, 2. The other edges hold: the owner's folder and fingerprint unchanged; without the variable refused before any launch.
- Q2 silent points: fit_with_fixes -- 7.
- Q3 seams: fit -- additive, nothing reordered.
- Q4 class: blocker -- 1.
- Q5 tests: fit_with_fixes -- 4, 8; T1 and T2 kill their mutants; expected values come from the row and the brief.
- Q5 volume: fit -- the branch is not cut and adds none. As built with 1 and 8: code 24 added lines, tests 24. No room: T4 goes first, as the plan says.
- Q6 duplication: fit -- the four names stand a third time (stages.py, lens.py, arm.py); the two scripts are records of closed runs. Grepped `MESSAGING_TOKEN`, `harness_env|arm_env|environ` over `measure/`.
- Q7 quality: fit -- `placed` is 14 lines; the rename is earned.
- Q9 ratchets: none named; the CI rows were not run here.
- Q10 variety: fit -- no path of `factory/`; an unknown place is refused with the way out.
- Q11 judgment in code: fit -- the sign-in stays read by the session.
- Q12 one road: fit -- one filter in `run_cmd` for examinee, judge, probe and version; no host branch.
- factory node: n/a -- no factory file, so no `project differs:` or `free agent:` answer is owed.
- otherwise: fit_with_fixes -- tried: a credential outside the list (1); a harness failing with exit 0 (refused, exit 2); a judge failing after a good probe (exit 0, `judge did not run`, caught by the rule).
- larger than the need: 8 only.

class completeness: launch roads walked: examinee, `endpoints` row, judge, probe, version, prepared road, `stages.py`, `lens.py`, `make_run.py`, the Codex adapter (drops CLAUDE* itself, gets the rest dropped by `run_cmd`); names in another case; parents of the step.

## Spot-checks

- Sign-in command on the built plan, stand-in harness, the real `seeded.py` and `arm.py`: pass -> exit 0, calls `probe`, `judge`, no call with `--agent`; sign-in refused -> exit 2 and the words of 1.3, one call; `unsure` -> two judge calls. The repository tree was untouched each time. Each call saw the sign-in name and none of the three tokens.
- DoD 1: 153 passed. DoD 3 prints the owner's folder and the worktree. arms.yaml: five changed lines.
- Whether Read opens `/proc/<pid>/environ` on the host: not measurable with my tools.

## Trail

- Read: the dispatch header, the brief, rows F31 and F13, the cloud check's result, `ctx31.txt`; `seeded.py` 1-1592 and 2050-2243; the launch road of `arm.py`; arms.yaml; EXAMS.md Part B, 6, 7, 10.5; `cloud_start.sh`; `forge/CLOUD.md`; the tests named above.
- Control: the narrow set before the change, 150 passed. The red of finding 4 reproduced on the unchanged commit.
- probe: `mutate_once.py --root <clone>`: `arm.py` without `+ SECRETISH`, T1 -> `outcome: killed`; `seeded.py` `return doc`, T2 -> `outcome: killed`.
