# Node N4: the hooks read the project's names by key (L-705ZSB, t-11264ZSB)

fix round by the Lead, 28.12.2026, after the plan review `reviews/20261228-forge-standalone-n4-hooks-review.md` (F1-F12); its `journal.py` line is N4's
designer: this file (first draft, for the Lead's acceptance)
frame: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md` and its part 2; "frame n" points there. N1, N13: their node specs of 27.12.2026
readers: `forge/specs/recon/20261228-L-705ZSB-n4-readers.md`, answered in section 9
Память: хуки читают ключи файла данных проекта; стартовая печать; секреты; защищённые корни / hooks read project data keys; start print; secret patterns; protected roots -- W-125 (the old forge repository is a protected root), L-449PGG and L-450PGG (the secret table and its Go twin); taken from the dispatch, not searched again (no shell)
variety: none -- nothing under `factory/` changes; "what if the project is built another way" is answered by the keys
Marks: **[unrun]** is a statement about a command or a run that the designer had no shell to check (`estimate, not verified`). Everything else was read in the main checkout on 28.12.2026.

## 1. Scope

Six hook files stop naming this project: `forge/hooks/secret_scan.py`, `foreign_write.py`, `session_start.py`, `_io.py`, `git/pre-push`, `git/pre-commit`. `forge/hooks/protected-roots.json` is deleted. Keys read: `secret_patterns`, `protected_roots`, `product_design`, `other_repos`, `measure_root`.

Invariants (frame 1): I2, behaviour here stays, except the lines named in 5.3 and 7.2; I3, no default that names the factory; I4, one reader, `project.py::load`, reached by one function of `_io.py`; I7, a hook that cannot read says so and never locks a role in.
Invariants of `factory/RULES.md`: none touched. Siblings, axis 1: one reader and one table of outcomes for all hooks.

| Check altered | Owner served | Class |
| --- | --- | --- |
| secret scan: where its table is | data (code) | safety (P13) |
| clearance step of pre-push: which folder is held back | intent (the owner's word stays the only clearance) | safety |
| protected roots: where the list is | data (code) | safety |
| start lines | data (code) | presence |

**Direction of error.** `secret_scan.py` and the clearance step err red: any doubt about their own key refuses. `foreign_write.py` errs green on its key, with one line, as today. `session_start.py` never fails the start. No function gains a more consequential role. The settings can now be weakened by editing one more file: `measure_root: null` opens the clearance step. That equals today's reach of `forge/remote.json::measure_cleared`, which the same step reads from the same working tree; the net is the review of the diff.

`project differs:` every value comes by key; `null` or `[]` means none, except `secret_patterns` (F5 of the frame).
`free agent:` git hooks and `secret_scan.py` work on any harness; the two harness hooks are wired as today (R5).

## 2. Every constant that names the project

| File | Constant or text | Replaced by |
| --- | --- | --- |
| `secret_scan.py` | `TABLE` | key `secret_patterns`; the constant goes |
| | `DOOR` | the text built in 3.2 |
| | docstring, "a row of factory/data/secret-patterns.yaml" | "a row of the table the key secret_patterns names" |
| `foreign_write.py` | the path parts in `load_roots`; `DOOR`; docstring line 1 | key `protected_roots`; "... the list changes by a reviewed commit of the key protected_roots in forge/project/project.json" |
| `session_start.py` | `OLD_REPOS` | key `other_repos` |
| | the line `factory design:` in `WHERE` | key `product_design` (5.1) |
| | the label `old factory repos:`; docstring and comments that hold it | `other repos:` |
| `git/pre-push` | `"measure/"` in `step_measure` and in four texts of `measure_refusal` | key `measure_root` |
| | `DOORS["measure"]`, `STEP["measure"]`, `step_measure`, `measure_refusal` | `DOORS["clearance"]`, `STEP["clearance"]`, `step_clearance`, `clearance_refusal` |
| | comment "forge 2's own case" | "the forge's own case" |
| `git/pre-commit` | `DOORS["found"]`, "of secret-patterns.yaml" | "of the table the key secret_patterns names" |
| `_io.py` | no constant | -- |

Names that need no key, with the answer:
- `measure_cleared`, `old_roots`, `origin` are field names of `forge/remote.json`, a project file; the ties pattern does not match them. They stay.
- `SCHEMA = "secret-patterns/2"` is the name of a format. It stays.
- `CLOUD_HOSTS`, `forge/CLOUD.md`, "an old forge root" in `REFUSED`: a host tie (R5), a general page, a general notion. They stay.
- `F88`, card ids, `L-`, `t-`: not matched by any pattern of `names`; R11 speaks of rule texts. They stay.
- Old-forge pointers (`FH-<n>`) in comments: removed, the words of the comment stay. `_io.py`: the comments of `CUT`, `CMD_MAX`, `clip`, `process_list`, `valid_parent`, `write_output`. `pre-push`: `step_irreversible`. `session_start.py`: the comment of `CUT`, `now_text`, `last_text`, `harness_hooks`, `harness_text`, `git_hooks_text`, `parent` in `old_text`, `tree_state`, `sweep_row`, `can_sweep`, `git_run`, `body`. The full list is what `python -B forge/tools/ties.py --home --list` prints for these files.

## 3. The shared reading

### 3.1 `_io.py`: two functions

```python
def project_keys(root, keys):
    """The ONE road of a hook to the project data file: (values, faults, note). values: the sound keys of `keys`; faults:
    {key: text} of the others; note: one line for the faults of keys this hook does not read, else ""."""
    data, problems = tool_module("project").load(root)
    faults = {k: p.text for p in problems for k in keys if p.key in (None, k)}
    rest = [p.text for p in problems if p.key is not None and p.key not in keys]
    ...
    return {k: data[k] for k in keys if k not in faults}, faults, note


def key_door(key):
    """`repair the key <key> in forge/project/project.json, or restore that file from git (a branch older than the file: git checkout main -- forge/project/project.json, commit, then git merge main)`"""
```

`note` is one line in total, whatever the number of faults: `project data: <first fault, clip 200>[ (and <n> more)]; all of them: python -B forge/tools/project.py check`. When the file as a whole cannot be read, every key of `keys` has that cause and `note` is empty.

`project_keys` does not catch an error of `project.py` itself (absent, a syntax error). In the git hooks and `foreign_write.py` the existing guard handles it (refuse, or "not checked ... own error"); `session_start.py` catches it (5.2).

### 3.2 `secret_scan.py`: the error carries its kind

`class Cannot(Exception)` gains `__init__(self, text, kind="git")` and the field `kind`: `git`, `key` or `table`. No caller looks for a path in the text any more.

`load_table(root, say=None)`:
1. `project_keys(root, ("secret_patterns",))`.
2. A fault of the key: `Cannot(key_door("secret_patterns") + ": " + fault, "key")`. `null` is such a fault (`project.py` calls it "null is not legal").
3. `note` and `say` given: `say(note)`. This is after step 2, so the line never stands before a refusal.
4. The table is `os.path.join(root, *path.split("/"))`. Every table fault goes through `bad(path, why, row=None)`, which raises kind `table` with the text `restore <path, clip 120> from git, or correct the key secret_patterns in forge/project/project.json: [row <id>: ]<why>`.

`check_row` and `check_decode` call `bad`; they receive it with the path bound (`functools.partial`) or a `path` argument, the builder's choice. The judgment of rows does not change.

**The 300 characters of accept.** `journal.py::secret_gate` keeps `stderr.strip()[:300]`. The scanner prints `secret_scan: cannot judge: ` (27 characters) first. With kind `key` accept's text is 227 characters in all (plan review); with kind `table` it is at most 27 + 8 + 120 + 80. So key and door stand whole inside the cut, and the cause may be cut. `main` collects the note in a list and prints it to stderr **after** the verdict text; were it printed at once it would take the first place.

## 4. The git hooks

`DOORS` of both hooks:
- `"table"`: `restore the table the key secret_patterns names from git, or correct that key in forge/project/project.json`. The path itself stands in the refusal's text just above.
- `"key"` (new): `repair the key named above in forge/project/project.json, or restore that file from git; a branch older than the file: git checkout main -- forge/project/project.json, commit, then git merge main`.
- `"git"` as today.

Every door stays under the 300 characters of `test_doors_fit_the_journal_note`.

`pre-commit::step_body`: `except ss.Cannot as exc: refuse_git(root, "pre-commit", str(exc), DOORS[exc.kind])`. `pre-push::step_scan`: `return str(exc), exc.kind`. Both pass `say=lambda line: print("WARN: " + line)`: `_io.py::run_steps` drops the text of a passing step unless a line starts with `WARN`.

`pre-push::step_clearance`, in this order:
1. `read_cfg`; its refusal is returned, as today.
2. `act` is empty (a delete, nothing pushed): pass; no key is read. The scan step already behaves so.
3. `project_keys(root, ("measure_root",))`; a fault: `(key_door("measure_root") + ": " + fault, "key")`.
4. `null`: pass, silent.
5. No pushed path under `<folder>/`: pass.
6. `clearance_refusal(root, cfg["measure_cleared"], folder)`, the four texts of today with `<folder>/` in place of `measure/`. Here they read the same, letter for letter.

The step prints no note: the scan step of the same push, two steps earlier, has printed it. `STEP` keeps its order and timeouts: remote, irreversible, scan, **clearance** (300 s), release, ci. `DOORS["clearance"]`: `the folder of the key measure_root leaves the machine only after the owner clears it: measure_cleared in forge/remote.json is an owner-word line (F88), or a live W-<n> of kind word the Lead records in forge/owner-words.yaml`. The comment above `STEP` and the docstring follow.

## 5. The harness hooks

### 5.1 `foreign_write.py::load_roots(root)`

Returns `(normalised roots, why, note)`. A fault: `([], fault, "")`. `[]` in the file: `([], None, note)`: passes with no line. `body`: `why` or no payload: today's line `foreign_write not checked: <why>`, exit 0. A non-empty note: one stderr line `foreign_write: <note>`, then the call is judged as usual. The order of `body` stays: the pane road and the main-checkout rule run before the roots are read. A backslash root is legal in the file, and `norm` folds both slashes, as today. One bad root makes the whole key faulty, as today. `import json` goes.

### 5.2 `session_start.py`

`WHERE` keeps its nine other lines as a constant. `project_lines(root, cloud)` returns the three texts `design`, `repos`, `data`; `compose` puts them in the parts under these names, and `render` prints them in this order straight after `WHERE`, before the cloud block.

| Line | Key | `null` or `[]` | Fault of the key | Sound |
| --- | --- | --- | --- | --- |
| `product design: ...` | `product_design` | left out | `product design: not judged: <why, clip 200>` | `product design: <path, clip 200> -- before a product card` |
| `other repos: ...` | `other_repos` | left out | `other repos: not judged: <why, clip 200>` | the rows, first `ROWS_MAX`, then `, and <k> more`; repo and note clipped at 64 each; states on a cloud host as today |
| `project data: ...` | none: `note` of 3.1 | -- | -- | absent when every other key is sound |

- `project.py` itself raising: both lines say `not judged: forge/tools/project.py: <why>`; the start goes on. Written as `except Exception:` with a plain comment, as `rules_text` does, so the suppress baseline does not move.
- `repos_text(root, cloud, rows)` takes the rows; with no rows `beside` makes no git call.
- `rules_text`: when `forge/project/COORDINATOR.md` is a file, `, forge/project/COORDINATOR.md` is added at the end of either form (frame 2, "How a moved role line still reaches the role"). It does not exist today, so nothing is printed.
- **Cut level 6**, after the cloud block's level 5: the three lines together become `[cut: product design, other repos; forge/project/project.json]` (no marker when all three lines are empty). `fit` runs to 6, and its non-UTF-8 branch renders at 6. Reason: two "not judged" lines can add about 460 bytes, and a clean clone stands at 9457 of 9500 with the boot page at its ceiling (dispatch facts). With sound keys level 5 suffices, so the repos line is still never cut here (fork 3).

### 5.3 Every line of the start print and the key it needs

| Line | Key | Here |
| --- | --- | --- |
| warn, BOOT, `hooks:`, `refused here:`, checklist, `now:`, `calibration:`, `archive:`, `session:`, `work list:`, `main:`, `old processes:`, `worktrees:`, linked worktree, `merged branches`, `cards to close`, neighbours, dirty hand files | none | identical |
| `where to look`, nine lines | none | identical |
| `factory design: forge/FACTORY.md -- before a factory card` | `product_design` | **changed**: now `product design: forge/FACTORY.md -- before a product card`, directly below the block instead of its sixth line |
| `old factory repos: ...` | `other_repos` | **changed**: the label is `other repos:`; the rest is identical |
| `project data: ...` | any other | absent here |
| cloud block | none | identical |
| `re-read now` | none | identical until N9 adds the project's page |

These two are the only differences allowed. With both keys `null` / `[]`, exactly these two lines vanish.

## 6. Outcomes, every cell

"File" stands for absent, empty, not UTF-8, not JSON, not an object, over 262144 bytes, or no `forge/project` folder: `project.py` gives all of them the key `None`, so a hook has one outcome for them. "Key" stands for absent, wrong type, out of range, a backslash or a path that leaves the repository, standing twice.

| Consumer | File | Key | `null` | `[]` | Table absent or malformed | Fault in another key (an unknown key, an old `schema`) |
| --- | --- | --- | --- | --- | --- | --- |
| `foreign_write.py` | one line, exit 0 | one line, exit 0 | one line (wrong type), exit 0 | silent pass | -- | one line, judged |
| `pre-commit` | refuse, door `key` | refuse, `key` | refuse, `key` | refuse, `key` (wrong type) | refuse, `table` | one `WARN:` line, judged |
| `pre-push` scan | refuse, `key` | refuse, `key` | refuse, `key` | refuse, `key` | refuse, `table` | one `WARN:` line, judged |
| `pre-push` clearance | refuse, `key` | refuse, `key` | silent pass | refuse, `key` | -- | silent, judged |
| `pre-push`, nothing pushed | pass | pass | pass | pass | pass | pass |
| accept | nothing written, "secret scan not judged" with key and door | the same | the same | the same | the same, with path and key | the accept goes on; the scanner's stderr is not shown by accept |
| CI row `secrets` | exit 2 | exit 2 | exit 2 | exit 2 | exit 2 | one stderr line, judged |
| `session_start.py` | both lines "not judged" | that line "not judged" | `product_design`: left out; `other_repos`: "not judged" | `other_repos`: left out; `product_design`: "not judged" | -- | the line `project data:` |

Git failing: `pre-commit` and `pre-push` refuse with door `git`, as today.

**Repair is never locked.** Write and Edit of `forge/project/project.json` pass (`foreign_write.py` prints and passes). `git checkout HEAD -- forge/project/project.json` names one file, so the main-checkout rule passes it. The commit of the repaired file passes: the hook reads the working tree, which is repaired by then. In an old worktree the refused commit's files are staged, and git then refuses `git merge main` on a branch with commits of its own. So the door takes the one file first, commits, then merges: tried by the plan review in a scratch repository.

**Old worktrees.** `core.hooksPath` points every linked worktree at the main checkout's hooks, but `ss.toplevel()` is the worktree. From the landing on, a worktree whose branch was cut before N1 has no data file, so its commits and pushes are refused with the door above (fork 2). Landing step for the Lead: list the live worktrees without the file and tell their sessions first.

Otherwise:

| Choice | A case it does not name |
| --- | --- |
| kind of `Cannot` | a `Cannot` raised with no kind is `git`: refused, its own text shown |
| a key a hook reads | only the fault texts of `project.py`; a new fault there is shown whole and handled as "Key" |
| faults of other keys | the first is shown, the rest counted, the command that lists all is named; nothing is stopped |
| more repositories than `ROWS_MAX` | counted as `and <k> more`; the data keeps them |
| start text over the cap at level 6 | printed whole, as today |
| `measure_cleared` of another form | refused as malformed, as today |

## 7. Tests

### 7.1 What each test file opens, and N4's change

`helpers.py::data_file(**changes)` returns `{"forge/project/project.json": <text>}` from `test_project.GOOD`, whose product is an invented bakery (`secret_patterns` is `bakery/s.yaml`, `measure_root` is `runs`). It is imported inside the function that uses it (conftest loads `helpers` before pytest rewrites the tests). The draft of N2 describes the same function; whichever node lands first writes it with this signature, the other uses it.

| File | Opens | Change |
| --- | --- | --- |
| `test_hooks.py` | its own trees; the real hook programs; copies of the real `journal.py`, `words.py`, `snapshot.py`, `caps.json`; the live `logs/journal` listing (one test compares bytes). After N4 no project file | `mkroot` writes `data_file()` and the table at `bakery/s.yaml`; `test_git_launches_hook_interpreter` also copies `project.py` into the fixture, because the copied hooks load the tools beside them; the rows of 7.2; the four ties rows leave |
| `test_irreversible.py` | its own trees through `mkrepo` | unchanged |
| `test_start_cloud.py` | its own trees; the real `cloud_start.sh` | `world` writes `data_file(other_repos=<two invented rows>)`; `QA` and `OLDF` become the invented rows; expected print by 5.3 |
| `test_start_tools.py` (shared with N5) | its own trees; the real `retro.py` | only the docstring in line 2 loses `(FH-2060)`; no test of it changes |
| `test_token_tools.py` (shared) | its own trees; real tools | only the helper `gitted`: data file plus table at `bakery/s.yaml` |
| `test_journal_dispatch.py` (shared) | its own trees; the real `journal.py` and scanner | only `test_accept_scans_the_task_branch_for_secrets` |
| `test_home.py` (shared) | the real files, each named at its test | `test_real_secret_table_passes_itself`, `test_cap_at_the_boot_page_ceiling_on_the_cloud_host`, the import from `test_start_cloud`; one new row. `test_table_real_seed_rows` and `test_secret_moved_rules_python` keep their code and now reach the table through the real `project.json`: their comments name it |
| `test_budgets.py`, `test_log_signature.py`, `test_worklist.py`, `test_retro_destructive.py` | nothing that N4 moves: path strings, `pp.message`, `PANE_DOOR`, the shell reader | unchanged |
| `test_factory_build.py` | copies `forge/hooks` into its tree; loads the real `pre-push` for `owner_word` | unchanged: no step runs there |
| `test_dispatch_line.py` | copies `forge/hooks`; runs `dispatch_line.py` | unchanged: that hook reads no key |

### 7.2 Expected values that change, and why

Everything else in the existing hook tests keeps its expected value.
- `test_real_secret_table_passes_itself`: the expected value stays; the real table's text is put at the fixture's `bakery/s.yaml` (the scanner reads it there) and also staged at the real path, read from the real `project.json`, so the file's own name is judged too, as today.
- `test_table_refused`: the text holds the fixture's path and `correct the key secret_patterns` in place of `ss.TABLE` and "restore secret-patterns.yaml (C1-5)" (frame 3.3). `test_table_decode_as_go`: only the fixture (data file, table at `bakery/s.yaml`).
- `test_pre_push_steps`, `test_pre_push_measure_id`: the door is `clearance`, the folder `runs/`; `test_pre_push_lines`: the step list.
- `test_roots_file`: rows become values of the key; `[]` turns from "not checked" to a silent pass (frame 3.3).
- `test_journal_refuse`, `test_codex_hook_event_dispatch`: only the fixture (`data_file(protected_roots=[...])`).
- `test_home.py::test_cap_...` and `test_start_cloud.py`: the label.

### 7.3 New rows, strongest first

Card A:
- **A1** `test_hooks.py::test_data_file_faults_in_git_hooks`, one parameterised table: fault by outcome. Faults: file absent, empty, 262145 bytes; `secret_patterns` absent, `null`, `5`, written twice, `../s.yaml`, `bakery\s.yaml`; an unknown key; `schema: project/2`. Each row calls `ss.load_table`, `pp.step_scan`, `pp.step_clearance` and expects the kind (`key`, or a pass with one note). For a refusal: the first 300 characters of the scanner's stderr hold `secret_patterns` and `forge/project/project.json`. The same faults are put on `measure_root` for the clearance step; there `null` passes, and a fault of another key passes with no note.
- **A2** clearance: `measure_root: null` with a pushed `runs/a` passes; `measure_root: "за меры/x"` (a space and Cyrillic) holds back a path under it and not `за меры/xy`; a broken key with nothing pushed passes.
- **A3** `test_accept_scans_...`: shape `table absent` also expects `bakery/s.yaml` and `secret_patterns` in the output; new shapes `key null` (2, nothing written) and `other key` (0, written); and `table absent` once more with the path `Иван/s.yaml`: refused, the key in the output.
- **A4** through the process: `git/pre-commit` with an unknown key exits 0 and prints exactly one line with `WARN: project data:`; with the table absent its last line is the door `table`; with the file absent the door `key`. This row proves the choice of door by kind.

Card B:
- **B1** `test_roots_file` as the table for `protected_roots`: file absent, key absent, `null`, `5`, `["rel/x"]`, written twice: one line, exit 0; `[]`: exit 0, empty stderr; `C:\\Prot\\Root` and `C:/Prot/Root/`: refused; an unknown key beside a sound list: refused, and one note line. One more assertion on a broken file: a Write to `forge/project/project.json` exits 0, and `git commit -m x` in a main checkout is still refused.
- **B2** `test_start_cloud.py::test_project_lines`: sound; `null` and `[]` (exactly two lines fewer than the sound print); each key faulty; file absent; an unknown key (one `project data:` line); seven repositories (`and 2 more`); `project.py` raising. The start text is printed in every row.
- **B3** the cap: `fit` with a boot text that fits only at level 6 gives the cut line and stays at or under `CAP`; one byte less keeps the lines whole.
- **B4** `rules_text` with and without `forge/project/COORDINATOR.md`.
- **B5** `test_home.py`: with the real `project.json`, `project_lines(ROOT, False)` equals the two lines of 5.3 written out in full, and `data` is empty.

**The cap test's fixed checkout.** `test_cap_at_the_boot_page_ceiling_on_the_cloud_host` builds its repository in `tmp_path` with `test_start_cloud.world`, then copies in the real `forge/project/project.json`, `.claude/settings.json` and `forge/hooks`, writes a `forge/project/COORDINATOR.md`, and gives the journal seven live neighbours, so the neighbours part has its longest cut form. `boot_block` is patched to the ceiling of the real `forge/budgets.json`, as today. Its asserts stay, with the new label and the real row written out (`other repos: Xartaxana/QAFactory (qa-factory/)`); `QA` is no longer imported. Neither the neighbours nor the worktrees of the running checkout reach it. Expected under 9500 **[unrun]**; it measures the never-cut parts, the real print is compared by the DoD.

The builder writes the rows top-down until the branch's test lines reach its code lines and names the rows not written (`TESTING.md`, item 5; fork 4).

### 7.4 Battery `record-file`

One reader, `project.py::load`; its full table is N1's `test_project.py`. For the hooks:

| Row | Covered by |
| --- | --- |
| absent, empty, a very large file | A1, B1 (absent), B2 (absent): one outcome, "File" |
| a key absent, null, of the wrong type, a duplicate key, out of range | A1, B1; B2 for absent and wrong type |
| an unknown extra key | A1, A4, B1, B2 |
| a new key read through an existing reader | these are the five keys; the rows above |
| a row valid under the old table | A1, `schema: project/2`: a fault of a key no hook reads, judged with one note |

The second input, the secret table, keeps `test_table_refused` whole.

## 8. Cost, trial and proof

**Trying a change without touching neighbours.** The live hooks are the files of the main checkout (`core.hooksPath` is absolute; the harness starts `$CLAUDE_PROJECT_DIR/forge/hooks/...`). The builder edits only its linked worktree, so nothing is live before the landing. It never changes `core.hooksPath`, `.claude/settings.json` or a file of the main checkout. A git hook is tried only in a scratch repository, with `git -c core.hooksPath=<worktree>/forge/hooks/git commit ...`; a harness hook by feeding JSON to the worktree's file with `--root <scratch repository>`. After the landing the Lead runs, in the main checkout: `session_start.py` with `{"source": "resume"}` and `--root .`, and one `foreign_write.py` payload under a protected root (exit 2). If either fails, the landing is reverted at once.

**Cost.** Two clones in the builder's scratch folder: the base commit and the branch, each with a stub `forge/tools/ci.py` that exits 0 and a branch one commit ahead. For each hook 20 runs of each side, alternating base and branch, timed around the process: `foreign_write.py` (a Write outside the roots), `secret_scan.py --range HEAD~1..HEAD`, `session_start.py --root <clone>`, `git/pre-push` (one line). Median before, median after, difference. More than 10 ms added goes back to the Lead. `session_start.py` lists processes, whose noise may exceed 10 ms, so the time of the first `project_keys` call in a fresh process is reported beside each figure. The hooks run with `-B`, so without a cached bytecode file `project.py` is compiled at each call: measured with and without `forge/tools/__pycache__`.

**Start print.** `session_start.py` of the base and of the branch, both with `--root <the same clean clone>` and the same input; the texts compared with `git diff --no-index`. Allowed: 5.3's two lines, the time in `now:`, the rows of `old processes:`.

## 9. Readers

| Reader | Answer |
| --- | --- |
| `factory/tools/secret_rows/*.go` | unchanged: they read the table, whose place and form stay |
| `forge/ci-jobs.json` | unchanged: the row `secrets` calls `secret_scan.py --range` |
| `forge/tools/journal.py` | changes, one line: `secret_gate` reads the scanner with `encoding="utf-8", errors="replace"` in place of the machine's encoding (a Cyrillic path in a table fault stops accept with a traceback today); the exit code and the 300 characters stay |
| `forge/tools/dispatch.py`, `retro.py` | unchanged: they use the shell reader of `foreign_write.py`, not `load_roots`; `MECHANISM` goes by folder |
| `forge/tools/ci.py`, `words.py`, `factory_build.py`, `snapshot.py`, `cloud_start.sh` | unchanged: they name a hook in a comment or load `owner_word`; `snapshot.py` is N5's and its functions are called as before |
| `forge/hooks/budget.py`, `hio.py`, `codex_hook.py` | unchanged; `codex_hook.py` calls `foreign_write.body`, whose signature stays |
| `.claude/settings.json`, `.claude/agents/builder.md`, `critic.md`, `session-handoff/SKILL.md`, `CLAUDE.md`, `COORDINATOR.md`, `CLOUD.md`, `TESTING.md` | unchanged: Grep for `protected-roots`, `secret-patterns`, `OLD_REPOS`, `old factory repos` over the rule files: no hit; control, `factory design` in the same call: 2 hits |
| `forge/mechanisms.json` | changes, fork 1 |
| `forge/baselines/ties.json` | changes: 21 rows leave |
| `forge/owner-words.yaml` (two records name `protected-roots.json` as their carrier), `measure/seeded/forge/scout/T10` | unchanged: records and frozen exam input; `words.py check` and `refs.py check` stay green without the file |
| `forge/baselines/suppress.json` | unchanged: the number of `noqa` per file stays |
| tests | 7.1 |

Blind spot, a path built from parts: `protected-roots.json` is joined from parts only in `foreign_write.py::load_roots`; Grep of the bare name over `forge/hooks`, `forge/tools`, `forge/tests`: those lines and four in `test_hooks.py`.

## 10. Builder's cards

Two cards, one after the other (they share `_io.py`'s function, `test_hooks.py`, `test_home.py`, `ties.json`). One card would hold about 200 changed code and test lines over twelve files, beyond one builder's comfortable round.

**Card N4-A, the scanner and the git hooks.**
owns: `forge/hooks/_io.py`, `forge/hooks/secret_scan.py`, `forge/hooks/git/pre-push`, `forge/hooks/git/pre-commit`, `forge/tools/journal.py` (that line of `secret_gate`), `forge/tests/test_hooks.py`, `forge/tests/test_journal_dispatch.py`, `forge/tests/test_token_tools.py`, `forge/tests/test_home.py`, `forge/tests/helpers.py` (`data_file`, unless N2 has landed it), `forge/baselines/ties.json`, `forge/mechanisms.json` (the row of `secret_scan.py`)
commits: (1) `project_keys`, `key_door`, the kind of `Cannot`, both git hooks and their tests, in one commit, since a half breaks the doors; (2) wording of comments. Every commit that frees a row carries its `ties.py --home --update`.
estimate: about 75 nonblank code lines added, 45 test lines, and about 35 test lines reworded in place.
narrow commands: `python -B -m pytest -q forge/tests/test_hooks.py -k "scan or table or pre_push or pre_commit or git_launches or doors or data_file"`; `python -B -m pytest -q forge/tests/test_irreversible.py forge/tests/test_home.py -k "secret or table or pre_push"`; `python -B -m pytest -q forge/tests/test_journal_dispatch.py -k accept_scans`; `python -B -m pytest -q forge/tests/test_token_tools.py`; once, after the last edit, `python -B -m pytest -q forge/tests/test_hooks.py` whole; `python -B forge/tools/ties.py --home`; `python -B forge/hooks/secret_scan.py --range origin/main..HEAD`.

**Card N4-B, the harness hooks.** After N4-A is merged.
owns: `forge/hooks/foreign_write.py`, `forge/hooks/session_start.py`, `forge/hooks/protected-roots.json` (deleted), `forge/tests/test_hooks.py`, `forge/tests/test_start_cloud.py`, `forge/tests/test_start_tools.py` (line 2), `forge/tests/test_home.py`, `forge/baselines/ties.json`, `forge/mechanisms.json` (the rows of `foreign_write.py`, `session_start.py` where it names the old label, and `protected-roots.json`)
commits: (1) `foreign_write.py`, the deleted file, its mechanism row and tests; (2) `session_start.py`, its tests, the cap test; (3) comments. Every commit that frees a row carries its `ties.py --home --update`.
estimate: about 45 nonblank code lines added, 15 removed; 50 test lines, about 20 reworded.
narrow commands: `python -B -m pytest -q forge/tests/test_hooks.py -k "foreign or roots or journal_refuse or codex_hook or session_start or where_to_look or cut_"`; `python -B -m pytest -q forge/tests/test_start_cloud.py forge/tests/test_start_tools.py -k "not cloud_start_script and not retro"`; `python -B -m pytest -q forge/tests/test_home.py -k "cap or project_lines"`; `python -B forge/tools/ties.py --home`; `python -B forge/tools/size_ratchet.py --base origin/main`.

DoD of both cards:
- every cell of section 6 for the card's consumers is a written row, or reported as not written with its reason;
- `ties.py --home` is green, and the baseline holds no row of the card's files. After A: `_io.py`, `git/pre-push` (3), `secret_scan.py`, `test_token_tools.py::factory`, `test_journal_dispatch.py::factory`; the four rows of `test_hooks.py` leave with the card that removes the last name, B at the latest. After B: all 21;
- no expected value changes beyond 7.2;
- B: the start print comparison and the cost table of section 8 (A measures `secret_scan.py` and `pre-push`, B the other two);
- `git grep -n "protected-roots"` over `forge/hooks`, `forge/tools`, `forge/tests`, `forge/mechanisms.json` prints nothing after B;
- the door for an old branch is tried in a scratch repository with a commit of the branch's own and a new file staged (section 6);
- lint, `dead-code`, clone and complexity rows of CI are green on the pull request; the full sets run there only.

Size, `estimate`: about 120 code and 95 test lines, with about 55 reworded ones. Command: `git diff --stat origin/main...HEAD`.

## 11. Forks, as questions

1. **`forge/mechanisms.json` is not among N4's files in the frame.** Its row `forge/hooks/protected-roots.json` describes a deleted file, and the rows of `foreign_write.py` and `secret_scan.py` name the old places. (a) N4 deletes the first and corrects the two, taking its turn as a writer of that file -- recommended: a row that names a missing file is false from the day of the landing. (b) N8 does it with the split; until then `size_ratchet.py` prints the row as ignored.
2. **Worktrees cut before the data file existed.** (a) Refused, with the door `git merge main`, and the Lead warns live sessions at the landing -- recommended: it is the frame's cell "file unreadable", and one rule holds. (b) A linked worktree without the file reads the main checkout's: softer for a few days, but a second road to the data, and a branch would be judged by a file it does not hold.
3. **The repositories line was ruled "never cut" (L-462WAS, Q4(a)).** (a) A new last cut level for the project's three lines, reached only when the text would otherwise pass 9500 bytes -- recommended: past the cap the harness shows a 2,000-character preview, so every line is lost, this one too. (b) No cut; then a broken data file with the boot page near its ceiling breaks the cap.
4. **Test lines reworded in place** (`measure/` to `runs/`, an `FH-` id gone) show as added lines in the diff. (a) They are listed apart and do not count against item 5 of `TESTING.md`, as the Architect ruled for N13's moved lines -- recommended. (b) They count; then B3 and B4 are not written.
5. **The page `forge/project/COORDINATOR.md` in the re-read line.** The frame gives the duty to "the start hook" and names no node. (a) N4 adds it now, printed only when the file exists -- recommended: N4 owns the hook, N9 only texts. (b) N9 takes `session_start.py` into its owns.

Ruled by the Lead, 28.12.2026: (a) in all five. 1: `forge/mechanisms.json` is written by one node at a time, N4 in its turn. 2: the Lead warns live sessions before the landing. 3: the new cut level is reached only past 9500 bytes, so the line stays uncut in every print of today. 5: N9 writes only the page.

## 12. Small choices closed by the designer

- The step is called `clearance`: the word of its docstring, and no folder's name.
- `product design` and `other repos` as labels: general words of the same or smaller length, so the print does not grow.
- The design line stands below the `where to look` block, not inside it: the block stays one constant, and the tests that pin it keep their values.
- One note line in total per hook, not one per fault: `foreign_write.py` runs at every call.
- `project_keys` lives in `_io.py`, beside the tool loader it uses, not in `project.py`: tools have `read`, which raises and prints; a hook needs each key's own fault.
- The data file is read from the working tree, as the table and `remote.json` are today, not from the index or the pushed commit.
- The path in a table fault is clipped at 120 characters, so the key always fits into accept's 300.

## 13. Reading trail

- Whole: both parts of the frame, the readers file, `project.json`, `project.py`, the six hook files, `hio.py`, `protected-roots.json`, `test_home.py`, `test_start_cloud.py`, `test_start_tools.py`, `test_irreversible.py`, `helpers.py`, `TESTING.md`.
- In part: `test_hooks.py` (1-823, 1290-1379, 2036-2097; elsewhere only names of tests and fixtures by Grep), `test_journal_dispatch.py` (1-180), `test_token_tools.py` (1-90, 1112-1140), `test_factory_build.py` (48-112), `test_project.py` (1-75), `journal.py::secret_gate`, `ties.py` (1-110), N1's spec (1-60), N2's spec (296-331), the mechanism row of `protected-roots.json`.
- Not read: `test_hooks.py` 824-1289 and 1380-2035, `size_ratchet.py::gaps` beyond a Grep of its messages, the text of the mechanism rows of `session_start.py` and `pre-push`. The builder reads the first before editing `mkroot`: a test there may list the fixture's files.
- No shell: no command in this file was run by the designer.

similar: `forge/hooks/budget.py` holds two `FH-` pointers (Grep) and is in no node's owns, so N14 takes it as a leftover name; `rows` of the split tables and `project_keys` are the two ways a fault of the data file reaches a caller, and N5's tools use `project.read`, not a third; `other_repos` and `board_areas` are both lists printed to a person, so N15's list needs a bound of its own.
friction: `test_hooks.py` tests eight hooks in 2,215 long lines, so a node that owns three of them cannot read its tests whole within the cap; a split by hook would pay back in N5 and N14. The dispatch's readers list counts whole files, so the one question that mattered (who calls `load_roots`, who reads `TABLE`) needed its own Grep.
