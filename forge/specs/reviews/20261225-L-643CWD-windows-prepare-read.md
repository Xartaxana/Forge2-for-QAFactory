# L-643CWD: why `prepare` returns 2 on Windows (critic t-11017WZE)

Every Windows statement here is a reading of code and of documented platform behaviour, or a simulation on Linux. Nothing was run on Windows.

## Verdict

- L-643CWD cause: fit_with_fixes -- `world()` writes the fake factory as an extensionless `#!/bin/bash` file, and `arm.py::sh` starts it directly; Windows cannot start such a file. The defect is in the test fixture, not in `arm.py`.
- fix: two parts, both needed (F1). The record can close after the fix and the operator's run, not on this reading.
- class completeness: the cause breaks 27 rows of `test_score.py`, not one (F2); two neighbouring Windows defects stay behind it (F3, F4); `test_arm_prepare.py` is not touched by it.
- probe: none -- a reading, with no diff under review.

## Findings

**F1. The cause.** `forge/tests/test_score.py:521-524` (`world`) writes `pkg/bin/linux-amd64/factory` from `FAKE`, a bash script, and sets mode 755. The path to the refusal:

1. `prepare` calls `check_factory`. `os.access(..., os.X_OK)` passes: on Windows it is true for any existing file (reading). `package_exe` passes: it checks folder names only.
2. The clones are made, then `install_factory` calls `sh([exe, "install", "--digest"], ...)`.
3. `subprocess.run` calls `CreateProcess`, which ignores `#!` lines and refuses a file that is not a Windows executable: WinError 193 (reading). Python raises it as an `OSError`.
4. `sh` turns it into the refusal, `main` prints it and returns 2.

Expected text: `refused: <tmp>\pkg\bin\linux-amd64\factory: cannot start (%1 is not a valid Win32 application)`. The last words may be in the language of the Windows installation.

The free arm never starts the factory; it runs only `bash stand.sh status`. That matches the record: free returns 0, free+factory returns 2. Raising that same `OSError` for `#!` files on Linux gave the record's assert: `assert (0 == 0 and 2 == 0)`.

Smallest fix, in `world()` only (blocks closing the record):

```python
    exe.write_text(FAKE, newline="\n")  # bash reads a CRLF script as a syntax error
    exe.chmod(0o755)
    real = arm.sh  # Windows starts no `#!` file (WinError 193): the fake goes through bash on every OS
    monkeypatch.setattr(arm, "sh", lambda argv, cwd, env=None: real((["bash"] if os.path.isfile(argv[0]) else []) + argv, cwd, env))
```

- Without the first line the test still fails: Windows `write_text` writes CRLF, and bash stops on the fake's `case` block. Simulated: fix with a CRLF fake fails, fix with an LF fake passes.
- There is no platform branch, so Linux CI runs the same road.
- `arm.py` needs no change: a real card names a real `factory.exe`, and refusing a file that cannot start is correct. Teaching `sh` to call bash would let a non-package script pass as a factory.
- A platform skip is not needed.

**F2. Would other tests fail the same way? Yes, and this does not refute the cause.** The dispatch says that if others would fail while only one is recorded, the candidate is wrong. The premise "only this one" does not hold: the others were never run.

- Journal `ca8be048`, task t-10996CWD: the builder's command was `-k prompt`, and its return says "DoD -k prompt has one failure". The record itself names one test and does not say "only".
- `-k prompt` collects 8 rows. This test is the only one of them that uses `world()`.
- With the simulated Windows refusal, `-k prompt` gives exactly 1 failure, at HEAD (7 pass) and at the record's base 403f4b82 (2 pass).

The whole file under the same simulation: 27 failed, 232 passed. The rows, all in `test_score.py`:

| Test | Rows |
|---|---|
| `test_free_factory_refuses_bad_prints` | 13 |
| `test_prepare_installs_the_card_target_of_a_package` | 3 (env0, env3, env4) |
| `test_package_gate_resolves_links_as_go_does` | 2 (relative, parent) |
| `test_free_factory_positive_path` | 1 |
| `test_empty_store_is_the_empty_block` | 1 |
| `test_store_absolute_path_and_dry_run_refusal` | 1 |
| `test_env_drop_and_listing` | 1 |
| `test_free_arm_and_dry_run_and_compare` | 1 |
| `test_tree_sha_no_collision_and_knowledge_kept` | 1 |
| `test_launch_env_cwd_command_row_and_reset` | 1 |
| `test_command_placed_default_form_and_prompt_call` | 1 (the record's) |
| `test_command_place_holding_another_file_refuses_and_command_mark_contaminates` | 1 |

`forge/tests/test_arm_prepare.py` does not use `world()`. Its one `install_factory` test replaces `arm.sh`, so this cause cannot reach it.

**F3. Two of those rows would still fail on Windows after F1** (fix in the same round; does not block this record's test):

- `test_free_factory_positive_path`, line 702: the expected seed hash is taken from `PATCH` with LF, while the fixture writes `patch.diff` with CRLF. Fix: `newline="\n"` on that `write_text`. Reproduced with simulated CRLF.
- `test_prepare_installs_the_card_target_of_a_package`, row env0: it expects a logged path ending in `/.light-factory/...`; on Windows the path has backslashes (reading). Fix: compare `r.replace("\\", "/")`.

**F4. The `armrun` rows have the same class of defect at another site** (a separate change, in this round or as its own record). `armrun` writes a fake `claude` as an extensionless `#!` Python script and puts it first on PATH. `arm.py::harness_argv` looks it up with `shutil.which` on Windows. By the source of Python 3.12.3, `which` would return the fake, which cannot start. Older Python versions match only names with a known extension, so there `which` could return the real `claude`, and the test would start a real, paid session. The Python version on that machine was not checked. **Do not run the whole file on Windows until this is settled**; the command at the end avoids these rows.

## Every refusal reachable in this test's world

Fires on Windows only:

| Rank | Site in `arm.py` | Assessment |
|---|---|---|
| 1 | `sh`, from `install_factory`, "cannot start" | The cause (F1). It is the first factory start, so no later factory refusal can be reached before it. |
| 2 | `install_factory`, "gave no digest" | Not today. It is what follows a fix that adds bash but leaves the fake with CRLF. Same fix, first line. |
| 3 | `stand_row`, "stand precheck: no healthy ..." | Possible if `bash` is the WSL one, which cannot open a `C:\` path. But it would fail the free arm first, and the record says free passed. |
| 4 | `fold`, `squash`, `record_tail` ("cannot fold", "not clean") | Possible through CRLF conversion or file modes. The free arm runs `squash` and `record_tail` on the same sources and passed; `fold` comes after rank 1. |

Cannot be the cause:

| Site | Why |
|---|---|
| `load_card`, `launch_card`, `fill_prompt`, `sources_before`, `source_state`, `holds_entry`, `launch_effort`, `factory_mode` | Same code and inputs in the free arm, which passed. |
| `arm_places`, `copy_env`, `clone_sources` | Same: both arms read `arm-free` and clone the same sources; the arm folders have different names. |
| `seed_patch`, "seed patch does not apply" | This test gives no seed. |
| `check_knowledge` | `store.yaml` exists; an absolute or relative join works on both systems. |
| `check_factory`, "not an executable" | `os.access` is true for an existing file on Windows (reading). |
| `check_factory`, "`profile` absent" | The card gives it. |
| `package_exe`, `factory_build` | Folder names only; `realpath` keeps the last four parts. The loaded config file is LF by `.gitattributes`. |
| `install_factory` "refused", `installed_exe`, `parse_register`, `place_command`, `cut_block`, "knowledge list failed" | They come after the first factory start, so rank 1 fires before them. With CRLF text files and F1 applied, the test passes in simulation. |

## Not proven

- The refusal text on the real machine. The command below prints it.
- That the fake works under that machine's bash after the fix: `mkdir -p`, `cp` and `>>` with `C:\...` paths. The free arm's passing `bash stand.sh` shows only that bash opens such a path.

## Trail

Read: `measure/tools/arm.py` (696-1200, 1223-1256, 1560-1597), `forge/tests/test_score.py` (470-845, 888-912, 978-1016), all rows of `forge/tests/test_arm_prepare.py` that touch prepare, `.gitattributes`, record L-643CWD, journal `ca8be048` (rows of t-10996CWD). `forge/tests/fixtures/` holds no fake factory; `FAKE` is inside `test_score.py`. The dispatch header appeared a few minutes after the start and was then read whole.

Simulations were pytest plugins and scratch copies in `scratchpad/t-11017WZE-1`; no file of the repository was changed except this report. `win193` raises `OSError(8, "%1 is not a valid Win32 application")` when the program started is a `#!` file. It does not cover a program found through PATH, so it does not show F4.

| Run on `test_score.py` | Output |
|---|---|
| unchanged | `259 passed in 23.92s` |
| `win193` | `27 failed, 232 passed in 19.60s` |
| `win193`, `-k prompt`, HEAD | `1 failed, 7 passed, 251 deselected` |
| `win193`, `-k prompt`, base 403f4b82 | `1 failed, 2 passed, 251 deselected` |
| F1 in a scratch copy | `259 passed in 25.31s` |
| F1 in a scratch copy, `win193` | `259 passed in 23.53s` |
| F1 in a scratch copy, `win193`, CRLF text files | `7 failed, 252 passed`: F3's seed hash (line 702) and six `armrun` rows; the record's test passes |
| bash wrapper only, CRLF fake, the record's test | `1 failed` |

The six `armrun` failures in the CRLF run come from a CRLF `#!` line on Linux; they are not evidence of what Windows does there.

## Command for the operator

Run in PowerShell from the root of the checkout, before the fix. It starts no real harness. It prints each refusal and runs one sibling test beside the record's:

```
python -B -c "import sys, pytest; sys.path.insert(0, 'measure/tools'); import arm; arm.Refuse.__init__ = lambda self, *a: print('REFUSAL:', a, file=sys.__stderr__); sys.exit(pytest.main(['forge/tests/test_score.py', '-q', '-s', '-p', 'no:cacheprovider', '--tb=no', '-k', 'test_command_placed_default_form_and_prompt_call or test_env_drop_and_listing']))"
```

The cause is confirmed if both tests fail and both `REFUSAL:` lines name `...\bin\linux-amd64\factory: cannot start`. It is wrong if `test_env_drop_and_listing` passes or the text differs; the printed text then names the real site.
