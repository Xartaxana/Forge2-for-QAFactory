# Build report: node N4, the registry stays home, the check turns (t-11516ZSB)

Commit: 38d72b47417d36be48445259a769fd3ca39c8655 on w/t-11516ZSB (worktree C:/QAFactory/forge2-wt/t-11516ZSB). Not pushed.

## Question for the Lead (one part left unimplemented)

`words.py::id_cause` still says `not in forge/owner-words.yaml nor forge/forge-words.yaml` where the second file does not stand.
The spec (N4, What) asks to name it only where it stands. Four test rows outside my owns expect the old text in worlds with no
forge file: `test_worklist.py` three rows, `test_hooks.py` one row. Seen in a scratch project (edge 14 witness below).
Patch, to apply together or not at all:

- `forge/tools/words.py::id_cause`, replace `return "not in %s nor %s" % REGS` with
  `return "not in %s nor %s" % REGS if os.path.lexists(os.path.join(root, FORGE_REG)) else "not in %s" % REG`
- `forge/tests/test_worklist.py` (test_owner_set_roads, test_add_battery, test_owner_ids_names_every_bad_id) and
  `forge/tests/test_hooks.py` (test_pre_push_measure_id): `not in forge/owner-words.yaml nor forge/forge-words.yaml` becomes
  `not in forge/owner-words.yaml`. One row then has to cover the side where the forge file stands.

## dispatch check

1. Claims. "NO_RECORD_DOOR names forge-words.yaml" (spec N4): false, it names `forge/owner-words.yaml` alone, nothing to change.
   "forge-words.yaml is also named outside your owns in ...": holds, but the list is short: also `install.py`, `journal.py`,
   `landing.py`, `memory.py`, `refs.py`, `.gitattributes` (spec section 10: unchanged). `id_cause` readers: holds (`worklist.py`,
   `pre-push`; also `ratchets.resolve`). Head of `rule-origins.md`: holds.
2. conflict: the `id_cause` change against the four rows above. Settled: an untracked-only home reads 0 files, exit 2 (spec 5).
3. Outside owns: the README and CHANGELOG lines below; the `id_cause` patch above.
4. mechanism: the dispatch's line not printed. Paths touched, all in 38d72b474: `forge/forge-build.json`, `forge/mechanisms.json`,
   `forge/project/mechanisms.json`, `forge/project/project.json`, `forge/rule-origins.md`, `forge/tools/forge_build.py`,
   `forge/tools/ratchets.py`, `forge/tools/ties.py`, `forge/tools/words.py`.

## Plan items

- DONE `forge/forge-words.yaml` into `project_files` (project.json); its mechanism row moved to the project's table.
- DONE section 5: `cites_record` judges a token for `check` and the build; `held_back` turned; `forge/tests/` walked; the old
  judges skip the general files read; 0 read is exit 2; the count line (words.py, forge_build.py).
- DONE `VERBATIM` and its line leave (ties.py); step 1 of `next` leaves, renumbered (forge-build.json).
- DONE ids in words.py and test_words.py; origin line `- forge/tools/words.py: D-46HOU, W-101, W-390` (rule-origins.md).
- DONE `forge/docs/memory.md`; README and CHANGELOG handed back.
- PARTIAL ratchets.py part: `RESOLVE_DOOR` done; `id_cause` not done (question above).

## Verification

Red before: both new rows against the base words.py and forge_build.py, in a scratch copy: 2 failed.

After the last edit:

- The four files of the DoD: `558 passed, 1 skipped in 408.71s`.
- test_serve, test_journal_dispatch, test_dispatch_checks, test_hooks `-k` (words, registry, measure_id, record, seed,
  first_task): `14 passed, 769 deselected`.
- The first run of the four files had 1 failure (the prove test, below), fixed in its fixture list.

- `words.py check`: `general files: 172 read, 0 citations`. `ties.py --home`: exit 0.
- `forge_build.py prove --no-tests`: exit 0, `prove: green`.
- Count of section 9 on a fresh build: 177 files; 0 hits outside `forge/tests`; 552 in `forge/tests`; no registry file.
- `ci.py --local --head HEAD` after the commit: every row run here `ok`, none `FAIL`; rows with `local: false` not run.
- Readers: test_project_tools, test_start_project, test_landing_store: 128 passed. test_worklist `-k` (merge, promote, move,
  owner_set, owner_ids, add_battery, words): 111 passed, 246 deselected.

## Edges

| Edge | Witness |
|---|---|
| 1 to 7, 8, 9 | `test_words.py::test_a_general_file_citing_a_record` (exact list of red lines; before `git init`; home false) |
| 10, 11, 12 | `test_forge_build.py::test_a_record_cited_in_the_release`; 11 also the real build: no `forge/forge-words.yaml` |
| 13 | scratch project installed from the build: `0 citations`, `4 principle citations`, exit 0 |
| 14 | there, a raise citing W-85: `new: forge/budgets.json::rules_worker cannot resolve W-85: not in forge/owner-words.yaml nor forge/forge-words.yaml (door: cite a live record of kind word in forge/owner-words.yaml, written by the Lead: python -B forge/tools/words.py add <file>)` |
| 15 | held by `test_install.py` F9 and `test_write` as the spec names; not run by me |
| 16 | `ties.py --home` exit 0 |
| 17 | the door says "the id goes to a line under the page's heading in forge/rule-origins.md, whose head holds the rule"; asserted in the row of edge 1 |

## Battery, git readers

- Inherited GIT_DIR and GIT_WORK_TREE of another tree, subfolder cwd: run by hand, home check still `172 read, 0 citations`.
- The person's git config: not applicable, `ls-files -z` and `cat-file` give raw names and bytes.
- GIT_LITERAL_PATHSPECS, diff.relative: not applicable, the new read passes no pathspec and runs no diff.
- .gitmodules: a submodule is a folder to the check (not read, not counted); the build refuses it (row "a submodule").

## Needed from integration

`forge/docs/README.md`, delete the line (no new line):

    | Records that come with the forge itself | `forge/forge-words.yaml` |

`forge/docs/README.md`, under "What is kept, and where", a new paragraph between the table and the line that begins
"A new answer that replaces an old one" (blank line on each side):

    Ids such as L-12, t-345 or B7 and commit names in comments and in forge/mechanisms.json are the forge's own history; there is nothing to look up.

`forge/CHANGELOG.md`, one more bullet under `## 1.0.0-alpha.1`:

    - `forge/forge-words.yaml` no longer ships: an update deletes the delivered file and keeps one you changed. If a word of yours names a record that came with it, bring the file back: `git restore --source=<commit before the update> forge/forge-words.yaml`.

## What the readers of id_cause read now

`worklist.py`, `test_worklist.py`, `pre-push` and `ratchets.resolve` read the same cause texts and the same `NO_RECORD_DOOR` as
before. Only `ratchets.RESOLVE_DOOR` changed: it ends with the `words.py add <file>` command.

## Decided differently, and why

- `id_cause` left as it was (above).
- The moved mechanism row: `protects` and `pays` reworded, the spec says "moves whole"; "shipped rules cite" had become false.
- The head of `rule-origins.md`: "once N4 ... has landed" replaced, and the build named beside the check.
- `design_findings` is skipped when the design page is among the general files read (one cause, one door).
- The build names the first citation only: a refusal is one line.
- `test_prove_second_commit_is_a_real_update` copied every tool and board file of this repository, project files too, and the
  build refused `check_coverage.py` (W-475JGZ). It now copies the files that ship.

## Numbers

- Lines, four tools: 105 added, 58 removed (spec estimate 45 and 25). Tests: 52 added, 27 removed, rewordings counted, so
  the branch's test lines stay under its code lines.
- Complexity (limit 20): build 18, recorded 4, uncited 4, general_files 8, scan 5, check 9, citation_findings 7, cited_ids 9,
  cites_in 3, cites_record 3, decoded 2, exempt_path 3, general_cites 9, held_back 5, pair_findings 4, text_lines 2.
- New config keys: none (one entry in `project_files`).
- similar: Grep `CITE_RE|\[WD\]-` over tools, hooks, board (control: it finds `words.py` CITE_RE) -> words.py readers and a
  comment in worklist.py; each: `cites_in` reuses CITE_RE, the old judges differ (they judge liveness), worklist.py differs (L-ids).
- friction: not measured: `words.py check` prints one more line, `forge_build.py build` one more refusal.
- Unproven: CI on Linux and macOS, the full test set, edge 15, an install update over a trial install.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11516ZSB-1, removed. No process left running.
- Read beyond `given`: the four test files, test_worklist/test_hooks fixtures, rule-origins.md, memory.md, README, CHANGELOG,
  both mechanism tables, project.json, forge-build.json.
