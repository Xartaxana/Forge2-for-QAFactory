# N13: tests of measuring tools and classes of tests (L-705ZSB, t-11249ZSB)

designer: forge/specs/20261227-forge-standalone-n13-tests-spec.md (first draft, for the Lead's acceptance)
Frame: `20261227-forge-standalone-phase1-frame-spec.md` (part 1: section 2 Tests, section 7) and its part 2 (section 6, Notes, the line N13). Neither is reopened here.
Память: «перенос тестов; тесты измерительных инструментов; класс теста» / «measure/tests; moved tests; test class; conftest symlink_to» -- ничего по этой теме (три разговора со словами «перенос тестов» говорят о другом)
manifest-skip: factory answers (`project differs:`, `free agent:`, `otherwise:`) -- the node touches no file under `factory/`

Forks F1-F5 ruled (a) by the Architect; F6: `<R>` is D-164ZSB.

## 1. Scope, invariants, variety

After N13 each test file and fixture has one class, tests of measuring tools live in `measure/tests/`, one pytest run covers both folders, and the exam's answers stay hidden.

variety: none -- the factory's package does not change (frame, section 1)
Invariants of `factory/RULES.md`: none touched.

Invariants of the frame: I2 (behaviour stays) is shown by section 7; I4 (one road) by one helpers module, one `tests` row, one list of hidden paths.

No new check. Three existing ones change scope:

| Check | Change | Owner, class |
| --- | --- | --- |
| `lint_ratchet.py` | also reads `measure/tests` | data (code), shape |
| `size_ratchet.py`, figure line | also counts `measure/tests` | data (code), shape; never a verdict |
| `seeded.py::ALWAYS` | also hides `measure/tests` | data (code), safety |

Direction of error of `ALWAYS`: a path too many only makes an exam tree poorer; a path too few shows the exam's answers. So paths are added and none is removed (fork F4).

## 2. Classes: every test file and fixture

50 test files stand today (Glob: the 48 of the frame, plus `test_project.py` and `test_ties.py`), one `conftest.py`, and the fixtures.

### 2.1 Move whole to `measure/tests/`, same file name (13 files, 5,006 nonblank lines)

| File | Lines | Edits beside the move |
| --- | --- | --- |
| `test_arm_prepare.py` | 515 | import (2.6) |
| `test_calibration.py` | 153 | gains one test (section 3.2) |
| `test_cells.py` | 129 | none |
| `test_chat_gateway.py` | 504 | one `noqa` comment dropped (2.7) |
| `test_codex_arm.py` | 290 | constants come from `codex_stand` (4.3) |
| `test_collect_rank.py` | 169 | import (2.6) |
| `test_free_road.py` | 28 | none |
| `test_prompt_templates.py` | 51 | none |
| `test_score.py` | 1,027 | import (2.6); ten `noqa` comments dropped |
| `test_seeded.py` | 1,547 | hidden paths (4.4); two `noqa` comments dropped |
| `test_thin_pass.py` | 193 | none |
| `test_trap_scan.py` | 229 | none |
| `test_tree_tools.py` | 171 | import (2.6) |

Both folders have the same depth, so a root built by `parents[2]` or three `dirname` calls stays right.

### 2.2 Project, stay in `forge/tests/`, listed in `project_files`

| File | State |
| --- | --- |
| `test_carry.py`, `test_factory_build.py`, `test_go_checks.py`, `test_install_smoke.py` | today's files; `test_factory_build.py` changes its import (2.6) |
| `test_universality.py` | new; the `universality.py` tests (section 3.1) |
| `test_home.py` | new; rows that read a real project file or run a project tool (section 3.4) |

### 2.3 General, stay in `forge/tests/` (33 files)

| Edit by N13 | Files |
| --- | --- |
| Split (section 3) | `test_budgets.py`, `test_log_signature.py` |
| Rows leave or take an invented fixture (3.4, 3.5) | `test_hooks.py`, `test_board_digest.py`, `test_ratchets.py`, `test_ratchets_root.py`, `test_product_docs.py`, `test_start_cloud.py`, `test_journal_dispatch.py`, `test_token_tools.py`, `test_quality_ratchets.py` |
| Import only | `test_other_vendor.py` (4.3) |
| None | `test_archive.py`, `test_band.py`, `test_dispatch_checks.py`, `test_dispatch_line.py`, `test_dispatch_paths.py`, `test_irreversible.py`, `test_landing.py`, `test_landing_store.py`, `test_memory.py`, `test_mutate_once.py`, `test_project.py`, `test_refs.py`, `test_retro_destructive.py`, `test_rule_cuts.py`, `test_start_tools.py`, `test_ties.py`, `test_tlc.py`, `test_words.py`, `test_writers_model.py` |
| Left to another node (fork F1) | `test_serve.py` (N15), `test_worklist.py` (N6) |

One new general file: `test_helpers.py` (section 6, row T3).

### 2.4 Fixtures and support

| File | Class | Destination |
| --- | --- | --- |
| `fixtures/harness.py` (23 lines), `fixtures/refusing_arm.py` (5) | project | `measure/tests/fixtures/`; the docstring of each names `measure/tests/test_seeded.py` |
| `fixtures/fake_codex.py` | general | stays, unchanged |
| `fixtures/codex_stand.py` | general, new | `forge/tests/fixtures/` (4.3) |
| `fixtures/go_control/**`, `fixtures/crap4go/**` | project | stay; two globs in `project_files` |
| `conftest.py` | general | stays, rewritten (4.2) |
| `helpers.py` | general, new | `forge/tests/helpers.py` (4.1) |
| `measure/tests/conftest.py` | project, new | 4.2 |

### 2.5 The fifteen files that name a project file or a split table

| File | What it reads | Verdict |
| --- | --- | --- |
| `test_dispatch_checks.py` | writes its own `ci-jobs.json`, `product-docs.json`; the real `batteries.json` is general | invented; unchanged |
| `test_dispatch_paths.py` | writes its own `ci-jobs.json`; the real `COORDINATOR.md` is general | invented; unchanged |
| `test_irreversible.py` | writes its own `remote.json` | invented; unchanged |
| `test_mutate_once.py` | writes its own `go.mod` | invented; unchanged |
| `test_log_signature.py` | writes its own `ci-jobs.json`; copies `rule-cuts.json`, whose general half ships | invented; split for `calibration` only |
| `test_budgets.py` | writes its own files, but `test_universality_planted` copies the real `factory/`, `universality-names.json`, `factory-build.json` | that test moves to `test_universality.py` |
| `test_hooks.py` | writes its own table, but one row of `test_scan_staged` opens the real `secret-patterns.yaml` | that row moves to `test_home.py` |
| `test_journal_dispatch.py` | copies the real `secret-patterns.yaml` | takes the invented table (3.5) |
| `test_token_tools.py` | `gitted` copies the real `secret-patterns.yaml` | takes the invented table (3.5) |
| `test_board_digest.py` | one test reads the real `board-data.yml` | that test moves to `test_home.py` |
| `test_product_docs.py` | two tests read the real `product-docs.json` and `factory/` | both move to `test_home.py` |
| `test_ratchets.py` | three tests expect project rows of the real `ci-jobs.json` or read `ci.yml`; two more read `ci-jobs.json` in a general way | three move; one is split; one stays (3.4) |
| `test_score.py` | the real `factory/tools/host_adapter/testdata`, its own `go.mod` | project; moves whole (2.1) |
| `test_factory_build.py` | the real `factory-build.json` | project; stays |
| `test_go_checks.py` | its own `go.mod` | project; stays |

**Real reads outside the fifteen, found for this draft.** The frame's search looked for a list of file names and could not see these:

| File | Real read | Answer |
| --- | --- | --- |
| `test_ratchets.py` | imports the project tool `universality` at module level, so the file would not load without it (it breaks the separation check of N14) | the one test that uses it moves to `test_universality.py` |
| `test_quality_ratchets.py` | two tests read the real `owner-words.yaml` | invented registry (3.5) |
| `test_ratchets_root.py` | rows run `price.py`, `universality.py`, `go_checks.py`, `install_smoke.py`, `factory_build.py` | those rows move to `test_home.py` |
| `test_start_cloud.py` | `test_cap_at_the_boot_page_ceiling_on_the_cloud_host` composes the start text from the real checkout | moves to `test_home.py` |
| `test_worklist.py` | copies the real `worklist-rows.yaml`; one test imports the project's `check_coverage` | N6 (fork F1) |
| `test_serve.py` | `test_coverage_on_store` imports `check_coverage` | N15 (fork F1) |
| `test_band.py`, `test_other_vendor.py` | through their tool they use the real `price.py` and `codex_arm.py` | stay, as the frame says; the keys `price_module` and `other_vendor_adapter` free them in N3 |

### 2.6 The import line

`from conftest import symlink_to` becomes `from helpers import symlink_to` in its seven users: the four marked in 2.1, `test_factory_build`, `test_product_docs` and `test_ratchets_root`.

### 2.7 `noqa` comments

A row of `baselines/suppress.json` is keyed `<path>::noqa::x<count>`. A moved file, or a file whose count changes, would therefore owe a **new** row and a raise line. The lint tool runs pyflakes, which reads no `noqa`, so these comments do nothing. The builder deletes them in the five files where the key would change: `test_budgets.py` (3), `test_ratchets.py` (6), `test_chat_gateway.py` (1), `test_score.py` (10), `test_seeded.py` (2). The baseline then loses five rows and gains none. New files carry no `noqa`.

## 3. Splits, test by test

### 3.1 `test_budgets.py`

| Test or helper | Goes to |
| --- | --- |
| `test_raises`, `test_size`, `test_coverage_ratchet`, `test_go_packages`, `test_mechanism_lines`, `test_mechanism_rows`, `test_layer3_kept`; `clean_env`, `put`, `budg`, `run`, `ceil`, `world`, `repo`, `mech`, `B`, `REGF`, `FULL`, `RJ`, `S, Y, Z, T`, `A, Y2`, `PY`, `SET`, `PARA` | stays |
| `test_universality`, `test_universality_release_binaries`, `test_universality_forms`, `test_universality_planted`, `test_names_file`, `test_update`, `test_universality_raises`, `test_update_warns`, `test_no_list_file`, `test_doors`; `names`, `FORMS`, `forms`, `row`, `uni_repo`, `D, T` (the pair of the forms table) | `forge/tests/test_universality.py` |
| `test_files_absent` | both: the `sz` half stays, `run(uni, tmp_path)[0] == 2` becomes a test of the same name in `test_universality.py` |
| `test_code_root_lists` | both: the `calibration` line goes to `measure/tests/test_calibration.py` (3.2), the rest stays |

- `T` has two meanings in the file today: `"factory/tools/a.py"` for the forms table, then `"forge/tools/"`. The first leaves, the second stays.
- `test_universality.py` takes `put`, `run`, `world`, `REGF` by `from test_budgets import ...`, as `test_irreversible.py` does with `test_hooks`. The autouse fixture is taken by assignment, `clean_env = test_budgets.clean_env` after `import test_budgets`; an imported and unused name is a lint finding.
- `test_raw_keys_stay_distinct` of `test_ratchets.py` moves here whole, and `import universality as uni` leaves `test_ratchets.py`.
- In `test_budgets.py` the `sys.path` line for `measure/tools`, `import universality` and the imports nobody uses any more go. The docstring names only `budgets.json` and `size_ratchet.py`.

### 3.2 `test_code_root_lists`, the calibration half

A new last test of `measure/tests/test_calibration.py`, with `forge/tools` added to its `sys.path`:

```python
# expected from: ratchets.py::ROOTS, L-622IQC (split from test_budgets.py::test_code_root_lists)
def test_code_roots_hold_the_ratchet_roots():
    import ratchets
    assert not [r for r in ratchets.ROOTS if not (r + "/").startswith(calibration.CODE_ROOTS)]
```

### 3.3 `test_log_signature.py`

| Row of `READERS` | Goes to |
| --- | --- |
| `ci`, `ratchets`, `rule_cuts`, `pre-push` | stay |
| `calibration` | `measure/tests/test_calibration_signature.py::test_show_signature_moves_no_calibration` |

The body of the test becomes a function `moves_nothing(repo, read, monkeypatch, capsys)` in the general file; its own test calls it with `READERS[reader]`. The new file does `import test_log_signature as signature`, `repo = signature.repo`, and calls `signature.moves_nothing` with the lambda that stands in `READERS` today. `import calibration`, `SimpleNamespace` and the `measure/tools` path leave the general file.

The new file must not be called `test_log_signature.py`: neither test folder is a package, so two test modules of one name stop the collection with "import file mismatch". Rule for the builder: no `test_*.py` name stands in both folders.

### 3.4 `forge/tests/test_home.py` (project)

Rows that read this project's real files or run its own tools. Each test names its file.

| From | Test | Change |
| --- | --- | --- |
| `test_hooks.py::test_scan_staged`, last row | `test_real_secret_table[passes itself]`, and a new row `[catches a key]`: a staged file with `"AKIA" + "Q" * 16` under the real table exits 1 and its text does not hold the key | Uses `leaky`, `put`, `git`, `hook`, `table`, `FIX` of `test_hooks`; the fixture table is put back at the end, as today. The new row replaces what 3.5 takes away: proof that the real table catches a key |
| `test_board_digest.py` | `test_workflow_publishes_from_main_only` | whole |
| `test_ratchets.py` | `test_ci_real_list_setup`, `test_ci_setup_steps_in_workflow`, `test_ci_real_list_local_false_set` | whole |
| `test_ratchets.py::test_ci_every_built_row_in_one_entry` | new `test_real_list_every_built_row_in_one_entry` | the invented list stays in the general test under the old id; the real list comes here |
| `test_product_docs.py` | `test_readme_of_the_real_overview_and_data_is_written`, `test_real_file_kinds_list_from_the_real_tree` | whole; `release` is imported from `test_product_docs` |
| `test_start_cloud.py` | `test_cap_at_the_boot_page_ceiling_on_the_cloud_host` | whole; `sst`, `QA`, `FORGE` from `test_start_cloud` |
| `test_ratchets_root.py` | `test_refused_only_from_a_foreign_cwd_naming_both_roots`, the rows of project tools | below |

A fixture of another file is taken by assignment (`leaky = test_hooks.leaky`), never by `from ... import`, for the lint reason of 3.1.

`test_ratchets.py::test_ci_real_feed` stays: it reads only the row `crap`, which is general after N8, from a file whose general half ships.

**`test_ratchets_root.py`.** The body of its test becomes `judge(world, request, row, cwd, env, refused)`, used by both files.
- To `test_home.py`: every row whose command holds `universality`, `go_checks`, `install_smoke`, `factory_build` or `price.py`, the fixture `git_link`, the constant `PRICE`; `world` and `root_link` by assignment.
- Stay: `clone_ratchet`, `crap_ratchet`, `lint_ratchet`, `size_ratchet`, `suppress_ratchet`, `vulture_ratchet`, `rule_cuts`, `refs`, and the rows built from them (`--root=`, `--update`, `GIT_DIR`, `{own}`).
- `USERS` is read by position. With `universality` gone, `USERS[3]` (size) and `USERS[4]` (suppress) hold, but `USERS[6]` (vulture) becomes `USERS[5]`.
- The only row that walks the link runs `price.py`. So that the general file keeps the edge "the root reached by a link", it gains one row: `("{out}/link/" + USERS[3] % "", "{out}/link/forge", {})`, not refused.

### 3.5 Real files replaced by an invented fixture (ids unchanged)

| Place | New content |
| --- | --- |
| `test_token_tools.py::gitted`, `test_journal_dispatch.py::test_accept_scans_the_task_branch_for_secrets` | write `helpers.SECRET_TABLE` to the same path in place of the copy; the key in the test stays `"AKIA" + "Q" * 16` |
| `test_quality_ratchets.py`, two tests | `forge/owner-words.yaml` = `{"schema": "words/2", "records": [{"id": "W-1", "kind": "word"}]}` (the form `test_budgets.py::test_doors` already uses); `--record W-1` in place of `W-388` |

The path `factory/data/secret-patterns.yaml` stays in these tests until N4 turns it into a key.

## 4. Code

### 4.1 `forge/tests/helpers.py`

```python
# card: L-705ZSB
"""What the tests of both folders share (forge/tests, measure/tests): git's quiet setting, a link, a secret table."""
import json

import pytest

# A test's `git commit` started detached maintenance, whose lock changed .git under a copytree (L-662XHI, CI run 51744802536).
QUIET = [("maintenance.auto", "false"), ("gc.auto", "0")]
# An invented table: a general test never copies the project's own.
SECRET_TABLE = json.dumps({"schema": "secret-patterns/2", "rows": [
    {"id": "fixture-key", "kind": "token_regex", "pattern": "AKIA[A-Z]{16}", "what": "fixture key"}]})


def quiet_git(env):
    """Add QUIET to git's settings in env, once: both conftest files call it, and a worker inherits the first call."""
    count = env.get("GIT_CONFIG_COUNT") or "0"
    if not count.isdecimal():  # left as it is: git names a bogus count itself
        return
    start = int(count)
    if [(env.get("GIT_CONFIG_KEY_%d" % i), env.get("GIT_CONFIG_VALUE_%d" % i)) for i in range(start - 2, start)] == QUIET:
        return
    for i, (key, value) in enumerate(QUIET, start):
        env["GIT_CONFIG_KEY_%d" % i], env["GIT_CONFIG_VALUE_%d" % i] = key, value
    env["GIT_CONFIG_COUNT"] = str(start + 2)
```

`symlink_to` follows, moved byte for byte from `conftest.py`.

### 4.2 The two `conftest.py`

`forge/tests/conftest.py` (its card line stays `L-662XHI`):

```python
import os

import helpers

helpers.quiet_git(os.environ)
```

`measure/tests/conftest.py` (card line `L-705ZSB`) is the same, with `import sys` and this line above `import helpers`:

```python
sys.path.insert(0, os.path.join(os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__)))), "forge", "tests"))
```

The line lets a moved test import `helpers`, `test_landing` and `test_log_signature`, also when `measure/tests` runs alone. pytest loads two `conftest.py` of folders without `__init__.py` side by side; only a test's own `from conftest import` was ambiguous, and none is left. No `__init__.py` is added.

### 4.3 The Codex stand-in

`forge/tests/fixtures/codex_stand.py` (card line `L-705ZSB`) takes from `test_codex_arm.py`, with their comments, `DIRECT` and `SHA`, and:

```python
FAKE = str(Path(__file__).parent / "fake_codex.py")


def wrap(tools):
    """The adapter as a real process with the stand-in's catalog pinned: the one value a child cannot take by patch."""
    return ("import sys; sys.path.insert(0, %r); import codex_arm; codex_arm.CATALOG_SHA256 = %r; "
            "sys.exit(codex_arm.main(sys.argv[1:]))" % (str(tools), SHA))
```

- `test_codex_arm.py`: `from codex_stand import DIRECT, FAKE, SHA, wrap`, then `WRAP = wrap(TOOLS)`.
- `test_other_vendor.py`: `from codex_stand import FAKE, wrap`, then `WRAP = wrap(Path(ov.ADAPTER[2]).parent)`. The folder comes from the tool's own constant, so the fixture names no project folder and owes no ties row.
- Each puts the fixtures folder on `sys.path` first: `sys.path.insert(0, str(Path(helpers.__file__).parent / "fixtures"))`. Not `from fixtures.codex_stand`: with two folders named `fixtures` that import depends on the order of `sys.path`.

### 4.4 `measure/tools/seeded.py::ALWAYS` and its test

```python
ALWAYS = ("measure/seeded", "forge/specs", "measure/runs/forge-roles", "measure/tools", "measure/tests", "forge/tests/test_seeded.py",
          "forge/tests/test_chat_gateway.py", "forge/tests/fixtures")
```

The comment above says: measure/tools, measure/tests and forge/tests/fixtures are the stand itself; the two single files stay, because `arms.yaml` pins the export to a commit from before the move. Measured by reading: `export.sha` is `ab6dc5f99317...`, and an exam tree is built from that commit, where the files stand at the old paths.

`test_seeded.py`: the export repository of `world` gains `"measure/tests/test_seeded.py": b"s"`, and the list `always` in `test_tree_per_arm` gains `"measure/tests"`. The old entries stay in both.

### 4.5 Changed rows and globs, exact values

| Place | New value |
| --- | --- |
| `forge/ci-jobs.json`, row `tests`, `command` | `python -B -m pytest forge/tests measure/tests -q -p no:cacheprovider -n auto --dist loadfile` |
| `lint_ratchet.py::EXTRA` | `("forge/tests", "measure/tests")`; the first docstring line says "(and forge/tests, measure/tests, F256 (b))" |
| `forge/baselines/lint.json`, `basis.roots` | gains `"measure/tests"` last, by hand (`--update` does not touch the basis) |
| `size_ratchet.py::TESTS` | `("forge/tests/**/*.py", "measure/tests/**/*.py", "factory/tests/**/*.py")` |
| `project.json`, `code` | after the row of `forge/tests`: `{"path": "measure/tests", "uses": ["tests", "test-lines"]}` |
| `project.json`, `project_files` | after the line of `carry.py`: `"forge/tests/test_carry.py", "forge/tests/test_factory_build.py", "forge/tests/test_go_checks.py", "forge/tests/test_install_smoke.py", "forge/tests/test_universality.py", "forge/tests/test_home.py", "forge/tests/fixtures/go_control/**", "forge/tests/fixtures/crap4go/**"` |
| `forge/refs.json`, three `allow` rows of token `S11-1` | `file` becomes `measure/tests/fixtures/harness.py`, `measure/tests/fixtures/refusing_arm.py`, `measure/tests/test_seeded.py` |
| `measure/seeded/EXAMS.md`, the sentence on what the runner drops | `measure/tests` joins the named paths |

`measure/**` already stands in `project_files`, so the moved tests need no line. The feed of the row `crap` takes the command of `tests` through `{module}` and does not change; `crap_ratchet.py::tests_command` passes both paths on as arguments.

`forge/mechanisms.json`, texts only, no row added:

| Row | Change |
| --- | --- |
| `ci:tests` | "under forge/tests" becomes "under forge/tests and measure/tests"; the quoted command is the new one |
| `forge/tools/lint_ratchet.py` | "and forge/tests" becomes "and forge/tests, measure/tests" |
| rows naming `test_calibration.py`, `test_tree_tools.py`, `test_cells.py` (two places), `test_codex_arm.py`, `test_collect_rank.py` | `forge/tests/` becomes `measure/tests/` before these names |
| the two rows naming `test_ratchets.py::test_ci_real_list_local_false_set` (install-smoke-windows, product-docs) | `forge/tests/test_home.py::test_ci_real_list_local_false_set` |
| the row naming "the data-joint test of forge/tests/test_product_docs.py" | `forge/tests/test_home.py` |

## 5. The ties baseline

Rows are keyed `<file>::<name>` and rewritten by the tool, never by hand.

| Rows | Count (Grep of `ties.json`) |
| --- | --- |
| dropped: the 13 moved files | 38 |
| dropped: `test_carry` 2, `test_factory_build` 1, `test_go_checks` 2, `test_install_smoke` 1 | 6 |
| dropped: `fixtures/crap4go` 3, `fixtures/go_control` 3 | 6 |
| dropped: `test_budgets.py::measure`, `test_log_signature.py::measure` | 2 |
| **added**: `forge/tools/lint_ratchet.py::measure` | 1 |

`estimate`: 196 rows become 145. The tool may drop a few more: `test_ratchets.py`, `test_ratchets_root.py`, `test_product_docs.py` and `test_quality_ratchets.py` lose lines that name the project. Each such row is reported by name. No other row may be added; a second new row means a general file gained a name, and the builder removes the name.

`ci-jobs.json::measure`, `size_ratchet.py::measure`, `mechanisms.json::measure` and `refs.json::measure` are held already, so the literal path in the `tests` row owes no new row. The frame expected one there. N2 drops the row of `lint_ratchet.py`.

Command, last step, after everything else is committed: `python -B forge/tools/ties.py --update --record <R>`, `<R>` from fork F6. Then `python -B forge/tools/suppress_ratchet.py --update`, with no record: rows only leave.

The commit message carries:

```
ratchet-raise: ties.json forge/tools/lint_ratchet.py::measure -- <R>
ratchet-raise: lint.json basis -- <R>
```

## 6. Tests, strongest first

- test T1: `measure/tests/test_seeded.py::test_tree_per_arm`: with `measure/tests/test_seeded.py` in the export repository, no arm tree holds `measure/tests`, nor any of the old paths. Red when `"measure/tests"` is taken out of `ALWAYS`.
- test T2: `test_home.py::test_real_secret_table`: the real table passes itself, and catches a key without printing it.
- test T3: `forge/tests/test_helpers.py::test_quiet_git_is_added_once`, one table: an empty env gives count 2 and both pairs; a second call changes nothing; a count of 1 held by the user keeps his pair at index 0 and gives 3; the count `"x"` leaves the env as it was.
- test T4: the new link row of `test_ratchets_root.py` (3.4).
- test T5: `test_calibration.py::test_code_roots_hold_the_ratchet_roots` and `test_universality.py::test_files_absent`, the halves that a split would otherwise lose.

Everything else is a move, judged by section 7.

## 7. How before and after are compared

`B` is the merge-base with main, `H` the branch head. Two comparisons, each of like with like: ids collected on this machine at both commits; results on the CI runner at both commits. The comparing script is a scratch file, `scratchpad/<task>-1/compare_ids.py`, and is not committed.

**Step 1, ids, by the builder** (collecting only, nothing runs). In a worktree at `B`, then at `H`:

```
python -B -m pytest forge/tests --collect-only -q -p no:cacheprovider > <scratch>/base.txt
python -B -m pytest forge/tests measure/tests --collect-only -q -p no:cacheprovider > <scratch>/head.txt
python -B <scratch>/compare_ids.py <scratch>/base.txt <scratch>/head.txt
```

**Step 2, results, by the Lead.** The `tests` row runs with `-q`, which prints no ids, and the workflow keeps no artifact. So each side gets a measuring branch that is never merged: `m/n13-base` at `B` and `m/n13-head` at `H`, each with one commit that changes `-q` to `-v` in the command of the row `tests`. Under `-v` the parallel plugin prints one line `[gw0] [ 12%] PASSED <id>` per test.

```
gh workflow run ci.yml --ref m/n13-base
gh workflow run ci.yml --ref m/n13-head
gh run view <run id> --log > <scratch>/base.log        (the same for head.log)
python -B <scratch>/compare_ids.py <scratch>/base.log <scratch>/head.log
```

Then both branches are deleted. Only the group `suite` of these runs is read; a red verdict of another row there says nothing about N13. The pull request's own run judges the node as usual.

**Control on each side:** the number of ids read equals the count pytest prints ("N tests collected"; for a run, the sum of passed, failed, skipped and the like in the last line). Unequal: the log was cut or a line was missed, and nothing is concluded. Ids are not compared between this machine and the runner.

**The script.**

It reads (id, result) pairs from each file: a run line by `\[gw\d+\] \[ *\d+%\] ([A-Z]+) (\S.*?)\s*$`, searched anywhere in the line because `gh` puts a prefix before it; a collected line is one that starts with `forge/tests/` or `measure/tests/` and holds `::`, with the result `collected`. Then:

1. Each **old** id is mapped, first match wins:
   - a file of 2.1: `forge/tests/` becomes `measure/tests/`;
   - `test_log_signature.py::test_show_signature_moves_no_reading[calibration]`: `measure/tests/test_calibration_signature.py::test_show_signature_moves_no_calibration`;
   - an id that starts with `test_hooks.py::test_scan_staged[files4`: `test_home.py::test_real_secret_table[passes itself]`;
   - a `test_ratchets_root.py` id that holds `universality`, `go_checks`, `install_smoke`, `factory_build` or `price.py`: the file becomes `test_home.py`;
   - a test that 3.1 or 3.4 moves whole: the file changes, the function and the `[...]` stay;
   - any other id: itself.
2. On both sides, in ids of `test_refused_only_from_a_foreign_cwd_naming_both_roots`, `-env<n>-` becomes `-env-`: pytest numbers a dict parameter by its place in the table, and that table is split.
3. The pairs are compared as multisets (`collections.Counter`), since ids can repeat after step 2 and a repeat must not hide a loss. Printed: the two counts read; `LOST or changed: <n>` (old less new) and `NEW or changed: <n>` (new less old), each with its rows.

**Green means:** `LOST or changed: 0`, and `NEW or changed` lists exactly these, each `PASSED` in the run:

1. `forge/tests/test_universality.py::test_files_absent`
2. `measure/tests/test_calibration.py::test_code_roots_hold_the_ratchet_roots`
3. `forge/tests/test_home.py::test_real_secret_table[catches a key]`
4. `forge/tests/test_home.py::test_real_list_every_built_row_in_one_entry`
5. the link row of `forge/tests/test_ratchets_root.py`
6. the rows of `forge/tests/test_helpers.py`

A result that differs because of order or load is a defect of the test: the test is fixed in this node, by isolating it, and never by a rerun that happens to pass. The likely way here: the new files change which files share a worker, and a test sees `sys.path` or `sys.modules` left by another.

## 8. The builder's card

One card, one branch, in this order:

1. **The move and the leak together:** `git mv` of 2.1 and 2.4, then all of section 4 but `mechanisms.json`. No commit of the branch holds the moved tests without the new `ALWAYS`.
2. **The splits:** 3.1 to 3.3.
3. **The project rows:** 3.4, 3.5, `test_helpers.py`, the texts of `mechanisms.json`.
4. **Baselines:** section 5, with the raise lines.

Owns: `measure/tests/**`; every file of `forge/tests` named in 2.1, 2.2, 2.4 and in the first three rows of 2.3; `measure/tools/seeded.py`, `measure/seeded/EXAMS.md`, `forge/tools/lint_ratchet.py`, `forge/tools/size_ratchet.py`, `forge/ci-jobs.json`, `forge/project/project.json`, `forge/refs.json`, `forge/mechanisms.json`, `forge/baselines/{ties,lint,suppress}.json`.

This is wider than the row of N13 in the frame by `refs.json`, `mechanisms.json`, `EXAMS.md`, the lint and suppress baselines and seven test files (fork F2). `mechanisms.json` has other writers: one landing at a time.

**DoD:**
- `python -B -m pytest forge/tests/test_helpers.py forge/tests/test_home.py forge/tests/test_universality.py forge/tests/test_ratchets_root.py -q -p no:cacheprovider` green (POSIX-only rows are skipped here).
- `python -B -m pytest measure/tests/test_seeded.py -k tree_per_arm -q -p no:cacheprovider` and `python -B -m pytest measure/tests/test_calibration_signature.py measure/tests/test_calibration.py measure/tests/test_tree_tools.py -q -p no:cacheprovider` green; the second also shows that `measure/tests` works alone.
- `python -B -m pytest forge/tests/test_other_vendor.py forge/tests/test_log_signature.py forge/tests/test_quality_ratchets.py -q -p no:cacheprovider` and `python -B -m pytest forge/tests/test_journal_dispatch.py -k secrets -q -p no:cacheprovider` green.
- Section 7, step 1: `LOST or changed: 0`, and the new ids are the list; the two counts and the list in the hand-back.
- `python -B forge/tools/lint_ratchet.py` and `size_ratchet.py` exit 0, and see the same test files as before: the number of files lint reads rises by 7, the new files (`helpers`, `codex_stand`, `test_helpers`, `test_home`, `test_universality`, `test_calibration_signature`, the second `conftest`). Both numbers in the hand-back.
- Exit 0: `project.py check`, `ties.py --home`, `refs.py check`, `suppress_ratchet.py`, `clone_ratchet.py`, `rule_cuts.py`, `ci.py check --base <B>`.
- Grep with a positive control: `from conftest import` stands nowhere in `forge/tests` and `measure/tests`; `import universality` stands only in `test_universality.py`.
- The probe of T1: `"measure/tests"` out of `ALWAYS` in a copy (`mutate_once.py`), the test red.
- The full set is **not** run on this machine; step 2 of section 7 is the Lead's.

**Estimates** (nonblank lines). Measured by Grep of `\S`: 5,034 move whole (13 files 5,006, two fixtures 28). `estimate, not verified`: about 290 move between files by the splits (about 205 of the 434 lines of `test_budgets.py`, the rest from six files); about 60 changed in place, 22 of them deleted `noqa` comments; about 95 new (helpers 15 beyond the moved part, conftest files 12, `codex_stand` 8, heads and fixtures of the new test files 30, new tests 30). Command for the Lead: `git diff -M --stat <B>..<H>`.

## 9. Forks and questions

- **F1. `test_worklist.py` and `test_serve.py`.** Both read a project file (2.5), but N6 and N15 own them and wait only for N1, so they may run beside N13. (a) N6 replaces the copied `worklist-rows.yaml` by an invented one, and N6 and N15 move their tests of `check_coverage.py` to a project test file -- recommended: no file gets two writers at once, and both imports are late, so the files load in N14's check. Until N6 and N15 land, "a general test reads no real project file" is false for these two. (b) N13 does it and waits for both nodes: one place, but N13 holds back N2 to N5.
- **F2. Real reads the frame did not know of** (`test_quality_ratchets`, `test_ratchets_root`, `test_start_cloud`, the import in `test_ratchets`), and the rows in `test_ratchets`, `test_product_docs`, `test_journal_dispatch`, `test_token_tools`. The frame lets N13 write only `test_hooks`, `test_budgets` and `test_board_digest` before their tools' nodes. (a) N13 writes these seven too, then the tool's node -- recommended: one class rule is applied once, one comparison covers it. It needs one order added: **N7 owns `test_journal_dispatch.py` and waits only for N6, so it must also wait for N13.** (b) Each tool's node moves its own rows: four more comparisons, and the rule is applied by five builders.
- **F3. Where the real-file rows live.** (a) One project file, `forge/tests/test_home.py` -- recommended: it is one line in `project_files`, and a reader sees at once what ties the tests to this project. (b) A project twin per general file (`test_ratchets_home.py` and so on): closer to each tool, six files of one to six tests.
- **F4. The two old paths in `ALWAYS`.** The frame says the list gains `measure/tests` and keeps `forge/tests/fixtures`; it is silent on `forge/tests/test_seeded.py` and `test_chat_gateway.py`. (a) Keep both -- recommended: the exam's export is pinned to a commit where they stand at the old paths, so dropping them opens the answers today. (b) Drop them in the change that pins the export to a commit after N13.
- **F5. Results from two CI runs.** (a) Two measuring branches with `-v`, started by hand -- recommended: main and the workflow do not change; the price is two full CI runs. (b) `-v` in the row for good: about 4,200 more log lines in every run, and the base still has none. (c) A result file kept as an artifact: a change of `ci.yml`, for one use.
- **F6. Question to the Lead: the record `<R>`** for the two raise lines of section 5. N1 used `D-162ZSB` for its ties rows; whether its words cover one more row and the wider lint scope was not read here. Without a record that covers both, a new decision is needed. It blocks only commit 4.

## 10. Small choices closed by the designer

- A helper that one other file uses stays in its test file; `helpers.py` holds what several files use.
- `SECRET_TABLE` holds the text only, and the caller holds the path, so `helpers.py` names no project folder.

Notes for other nodes:
- N5: `dispatch.py::READER_ROOTS` lists `measure/tools/` but not `measure/tests/`. After N13 a readers list no longer shows the moved tests; N5 takes the measuring root from its key.
- N2: the token `{tests}` replaces the two literal paths; `EXTRA` and `TESTS` come from `code`, and the ties row of `lint_ratchet.py` goes.
- N8: `test_home.py` reads `forge/ci-jobs.json` by path and expects the joined list (go rows, groups); N8 or N2 turns that read to `project.rows`.
- N3: `test_band.py` and `test_other_vendor.py` use real measuring modules through their tools.

## 11. Readers

Quoted from `forge/specs/recon/20261227-L-705ZSB-n13-n6-readers.md`, section N13 (history under `forge/archive/` and `forge/specs/` left out).

| File | Reader | Answer |
| --- | --- | --- |
| `conftest.py` | `mutate_once.py` | unchanged: it refuses any `conftest.py` as a target, by name |
| `test_budgets.py` | `baselines/suppress.json` | row dropped (2.7) |
| `test_log_signature.py`, `test_board_digest.py` | none | -- |
| `test_other_vendor.py` | `mechanisms.json` | unchanged, the file stays |
| `test_codex_arm.py` | `mechanisms.json` | changed (4.5) |
| `test_seeded.py` | `baselines/suppress.json`, `refs.json`, `harness.py`, `refusing_arm.py` | changed (2.7, 4.5, 2.4) |
| `test_hooks.py` | `suppress.json`, `mechanisms.json`, `test_worklist.py` | unchanged: count of `noqa` and the named test stay |
| `seeded.py` | `suppress.json`, `calibration.md`, `mechanisms.json`, `refs.json`, `journal.py`, `arm.py`, `price.py` | unchanged: only a constant grows; `always()` is its one user |
| `size_ratchet.py` | skills `boot-diet`, `session-handoff`; `mechanisms.json`, `refs.json`, `test_dispatch_paths.py` | unchanged: they name the tool, not the glob |
| `lint_ratchet.py` | `baselines/vulture.json`, `mechanisms.json`, `test_dispatch_paths.py`, `test_ratchets.py` | `mechanisms.json` changed; the rest unchanged |
| `ci-jobs.json` | `ci.yml`, `CLAUDE.md`, `COORDINATOR.md`, `TESTING.md`, `calibration.md`, `mechanisms.json`, `test_dispatch_checks`, `test_dispatch_paths`, `test_ratchets`, `ci.py`, `crap_ratchet.py`, `dispatch.py` | `mechanisms.json` and `test_ratchets` changed; the rest read rows by id and are unchanged |

Files the list does not cover, searched by the bare names of the moved and split tests over `forge/`, `measure/tools`, `measure/seeded`, `.github`, `.claude`, `.codex`, `factory/` and the root pages (hits outside history, positive control `test_seeded.py`):

| Reader | Answer |
| --- | --- |
| `measure/seeded/EXAMS.md` | changed (4.5) |
| `measure/seeded/forge/**/key.yaml` and `input/` | unchanged: exam material frozen at the pinned commit |
| `factory/cmd/factory/project_test.go`, `forge/universality-names.json` | unchanged: comments and reasons with the bare name `test_score.py` |
| `forge/worklist.yaml`, `forge/owner-words.yaml` | unchanged: history in records |
| `project.json` (`code`, `project_files`): `ties.py`, `project.py` | read the new lines as data; no code change |
| `words.py::EXEMPT_DIRS` | unchanged: `measure/` is not among the folders it walks |
| `vulture_ratchet.py`, `clone_ratchet.py`, `crap_ratchet.py` | unchanged: they scan `measure/tools`, not `measure/tests` |
| `suppress_ratchet.py` | unchanged: `measure/**/*.py` is in its scope already |
| `git/pre-push`, step `measure` | unchanged: the branch touches `measure/`, so the push needs `measure_cleared`, as any change there does |

## 12. Reading trail

- Whole: both frame parts, the readers file, `project.json`, `conftest.py`, `ci-jobs.json`, `refs.json`, `ties.py`, `lint_ratchet.py`, `crap_ratchet.py`, `suppress_ratchet.py`, `test_log_signature.py`, `test_budgets.py`, `test_board_digest.py`, `test_ratchets_root.py`.
- In part, the named places: the other test files that sections 3 and 4 change; `ratchets.py` (list driver), `seeded.py` (constants), `ci.yml` (triggers), `TESTING.md` (rules 6 to 8).
- By Grep only: `ci.py` (the feed and its `{module}`), `size_ratchet.py`, `mechanisms.json`, `words.py`, `other_vendor.py::ADAPTER`, `pre-push`, N1's spec (its commands for the baseline); the imports of the 13 moved files; in the other general tests, lines that build a path from the repository root.
- Not read: the bodies of the moved tests beyond those places; record `D-162ZSB` (F6).
- From knowledge of pytest and its parallel plugin, `estimate, not verified`: the form of a `-v` line, and that two `conftest.py` without packages load in one run. Step 1 of section 7 proves the second; the count control of section 7 catches an error in the first.
- No shell: no command here was run by the designer.

similar: the search for real reads by a list of file names missed the files of 2.5, second table, that read by a constant, a root path or an import; N3 to N8 have the same blind spot in their own tests. The hidden-path list must follow the pinned export as well as the tree. A baseline key that holds a count (`noqa::x3`) turns every split into a raise.
friction: whether a general test reads a real file can be seen only in its body, and the 13 moved and about 20 general bodies are long; a list "test file -> real paths it opens" from one traced CI run would settle the classes better than reading.