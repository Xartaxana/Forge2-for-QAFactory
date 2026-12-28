# The release tree runs its own tests: a measurement for phase 2 (L-705ZSB, 28.12.2026)

Question: does the general half of the forge, with nothing of this project beside it, start a project and pass its own tests. Run once on Actions (run 52255375922, branch `w/spike-l705`, deleted; head = N14's build c1de4af6b plus the workflow below).

| | Linux | Windows |
| --- | --- | --- |
| files copied (every tracked file no glob of `project_files` covers) | 176, the workflow of the run among them | the same |
| `start_project.py --chat-language en --product Bakery`, one commit | done, 8 files | done |
| the eight commands of N14's spec, section 2 | exit 0, all | exit 0, all |
| `pytest forge/tests -n 4` | 2908 passed, 7 failed, 30 errors, 58 s | 2871 passed, 21 failed, 53 errors, 240 s |

## Causes

Two causes give every red of Linux and stand on Windows too:

1. **A general test calls a project tool.** `carry.py` ships with this project, and `test_token_tools.py::test_dispatch_new_carry` (4 rows), `::test_dispatch_check_carry_ids` (2 rows) and `test_dispatch_line.py::test_new_refusal_and_missing_values_name_both` need it. 7 failures. This is the leak F4 of the N14 plan review named: an import or a call of a project's tool in a general test is seen by no check.
2. **`replay.py::template` copies the project's own `forge/worklist-rows.yaml`** and then adds a record with the topic `gates` and the feature `queue`, words of this project. A new project's rows do not hold them: `unknown topic 'gates'`. 30 errors, all of `test_writers_model.py`.

Three more on Windows only, none about the project:

3. The checkout on drive D and pytest's folder on drive C: `os.path.relpath` raises in `refs.py` (2 tests: the tool's own defect on two drives) and in `test_mutate_once.py` (6), and `test_words.py::test_add[mut18...]` (1). A run whose temporary folder is on the checkout's drive would not meet it.
4. A fixture of `test_ratchets_root.py` reads a tool's output as UTF-8 and meets the byte 0xe9 (23 errors), as on the owner's computer.
5. Three known reds of the owner's computer: `test_handoff_drive_case_and_relative`, `test_cloud_start_script`, `test_a_page_that_cannot_be_read_is_named` (a path printed with a backslash).

So the shipped half stands on its own but for 1 and 2. On Linux the whole measurement takes about two minutes.

## The workflow

```yaml
# card: L-705ZSB
# One measurement for phase 2, never merged: the general half alone, started as a new project, runs its own tests.
name: spike
permissions:
  contents: read
on:
  push:
    branches: [w/spike-l705]
jobs:
  tree:
    strategy:
      fail-fast: false
      matrix:
        os: [ubuntu-latest, windows-latest]
    runs-on: ${{ matrix.os }}
    timeout-minutes: 40
    defaults:
      run:
        shell: bash
    env:
      PYTHONIOENCODING: utf-8
      FORGE_SESSION: spike-session-0001
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0
          persist-credentials: false
      - uses: actions/setup-python@v5
        with:
          python-version: "3.12"
      - run: python -m pip install -q -r forge/ci-requirements.txt
      - name: copy the general half
        run: |
          python -B - <<'P'
          import os, shutil, subprocess, sys
          sys.path.insert(0, "forge/tools")
          import project
          held = project.read(".", ("project_files",))["project_files"]
          names = subprocess.run(["git", "ls-files", "-z"], capture_output=True, check=True).stdout.decode("utf-8").split("\0")
          ship = [n for n in names if n and not project.covers(held, n)]
          for n in ship:
              to = os.path.join("..", "np", n)
              os.makedirs(os.path.dirname(to), exist_ok=True)
              shutil.copy2(n, to)
          print(len(ship), "files")
          P
          cd ../np && git init -q -b main && git config user.name t && git config user.email t@example.com
          python -B forge/tools/start_project.py --chat-language en --product Bakery
          git add -A . && git commit -q -m first
      - name: the checks
        run: |
          cd ../np
          for c in "project.py check" "words.py check" "refs.py check" "worklist.py check" "size_ratchet.py" "rule_cuts.py" "ties.py" "ci.py check"; do
            python -B forge/tools/$c > out.txt 2>&1 && echo "0 $c" || { echo "RED $c"; tail -5 out.txt; }
          done; rm out.txt
      - name: the tests
        run: |
          cd ../np
          python -B -m pytest forge/tests -q -p no:cacheprovider -n 4 2>&1 | tail -150
```

## Repeated after the two fixes

Run 52258345008, the same workflow on Linux alone, on N14's branch at feacfa319 (the carry rows stand in `test_carry.py`,
`replay.py` writes its own rows): 176 files copied, the eight checks exit 0, `2939 passed, 8 warnings in 63.53s`, no failure and
no error. The two causes are closed. Windows was not repeated.
