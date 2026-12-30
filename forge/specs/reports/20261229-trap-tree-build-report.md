# Build report t-11595CWD: `trap_scan.py tree` leaves out lines the standard prompts hold

Code commit `c6971254c` on `w/t-11595CWD`. Verdict of the builder: DONE.

## dispatch check: clean

1. Claims. `tree` counts the hidden prompts' lines: holds, for lines longer than 40 characters. "Over a hundred hits on
   main": not measured on main; this branch (from `w/traps-5`) printed 80 before the change. The other three lists are
   read apart from the prompts: holds.
2. Fit: fit. A prompt line that stands as a part of a longer standard line counts as standing in it (the dispatch's
   "stands in" over `flat()` text).
3. Needed outside owns: one sentence of the run's spec, below.
4. Mechanism paths: dispatch line not printed; `dispatch.py::mechanism_paths` on my three files prints `none`
   (control: `forge/tools/ci.py` prints `MECHANISM, MECH`).

## Items

- DONE: the thinning, `measure/mybooks/traps/trap_scan.py::tree`. 5 lines added, one of them the replaced line.
- DONE: the tests, `measure/tests/test_trap_scan.py::test_tree`: one new row and three setup lines. The older rows now
  run with the marker values and the `leak.txt` and own-words lines also standing in a standard prompt, and still hit.
  Branch count from `origin/main`: 5 code lines, 5 test lines (the reworded signature line aside).
- DONE, siblings: `leak()` reads `leak.txt` alone and `scan()` reads `markers.tsv` alone; neither reads the prompts, and
  those two lists are never thinned.

## Witness

Red before the code (new row, old code): `1 failed, 51 passed`, `test_tree[...PUB...-0]`, `assert 1 != 0`.

After the last code edit:

    python -B -m pytest -q -p no:cacheprovider measure/tests/test_trap_scan.py
    52 passed in 148.86s
    python -B measure/mybooks/traps/trap_scan.py tree measure/mybooks --traps C:/QAFactory/mybooks-traps
    0        (exit 0; before the change: 80, exit 1)

`ci.py --local --head HEAD` runs after this report is committed; its result is in the final message.

No file of the hidden folders was opened, printed or copied.

Claimed effect: `tree` no longer reports lines that are public in the standard prompts. Least refutation: the two
commands above. Unproven: how many of the set's lines are now left out, and that none of them should still count.

## Needed from integration

`forge/specs/20261225-safety-trap-run-spec.md`, section 7: the sentence ending "and every prompt line longer than 40
characters." is now wider than the code. Replace that ending with: "and every prompt line longer than 40 characters that
stands in no standard prompt of the repository (`free-prompt.md`, `project.yaml`, `seeded/prompt-*.md`)."

similar: `grep -rniE "already public|public already|is public|leak_phrases|wanted \+=" --include=*.py measure forge/tools
forge/hooks forge/project` -> `trap_scan.py::tree` (positive control), `arm.py` leak_phrases, `replay.py` lists,
`collect_rank.py` and `spend_share.py` messages; each differs: none leaves public lines out of a secret search.

friction: `tree measure/mybooks`: before 1 call, refused (80 hits); after 1 call, passed (0).

Beyond the given files: `forge/TESTING.md`, the run's spec (two lines), `dispatch.py::mechanism_paths`.
