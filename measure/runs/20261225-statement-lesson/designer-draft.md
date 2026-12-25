# Statement, attempt 2: name the changed files whose merge driver GitHub cannot run

Draft by the designer, t-11048BVJ. It replaces `statement-attempt1.md` whole. Target tree: the one of `/home/user/wt-r4/pr226`.
A spec edit between attempts is a spec like any other (forge/COORDINATOR.md, Delegation and roles): a critic reads this text as a plan before a builder gets it.

## 1. What is built

**Need.** GitHub cannot run a merge driver that is set only in a local git config (forge/CLOUD.md, Work list and pull requests). A pull request that touches such a file can turn conflicting as soon as `main` moves it. `forge/tools/landing.py` names those files of a branch.

**Why attempt 1 failed.** It listed seven line forms of `.gitattributes` and had the function read them. That language belongs to git, and every form left out was one more defect. A longer list has the same fault.

**The model.** The attribute language is git's: patterns, quoting, macros, precedence, attribute files in every directory, `.git/info/attributes`, the user-wide file. landing.py holds no model of any of it. It treats git as a function from (commit, path) to one value of the attribute `merge`, and asks. No line of this node opens an attribute file, splits an attribute line or matches a pattern.

What landing.py does own is reading git's *answer*, and the answer's language is small:

- `check-attr -z` answers each path with three NUL-ended fields: path, attribute, value. No path or value can break that form.
- The value is a driver's name or one of six words that name no local driver: `landing.py::BUILT_IN` (`unspecified`, `set`, `unset`, `text`, `binary`, `union`).

**The function already exists.** `landing.py::merge_drivers(root, head, paths)` asks `git check-attr -z --stdin --source=<head> merge` and returns `{path: driver}`. `kept` calls it for the paths of a kept side. So no `driver_paths` is written: a second reader would be a second road to one fact. What is missing is the caller that asks about every changed path (fork F1).

**Invariant.** For the paths that differ between the merge base and head, the note names a path exactly when git, run on this host with the attribute files of head's tree, answers a driver's name for it; and it names that driver.

**Allowed error direction.** One path too many is allowed: it costs a needless local merge. A path missed in silence is not allowed, because the pull request then turns conflicting unannounced. Where git gives no answer, the tool says so and never prints a list that looks complete. The one accepted miss is E8 (fork F2).

**Role.** The note is advice. It never changes the exit code of a run that was judged. `merge_drivers` keeps its meaning and its present caller; it gets a second caller of the same weight.

**Check owner and class.** Owner: data (git's answer). Class: presence.

variety: none -- one repository, one attribute, one tool; the languages, projects and harnesses of the frame spec are not reached. No path under `factory/` is touched.

## 2. The builder's card

owns: `forge/tools/landing.py`, `forge/tests/test_landing.py`, `forge/mechanisms.json` (the row `forge/tools/landing.py` only)

non-goals: no attribute parser and no use of `fnmatch`; no change to `merge_drivers`, `BUILT_IN`, `kept`, `.gitattributes` or the merge driver; no new exit code; no change to pre-push or CI rows

### 2.1 `landing.py`

1. **New function `carried(root, mb, head)`**, placed after `merge_drivers`. It returns the note's lines, a list, empty when no path is named.
   - Paths: the keys of `differing(root, mb, head)`, sorted. That function exists; it reads with `--no-renames`, so a rename gives both its old and its new path, and a deleted path is included.
   - Drivers: `merge_drivers(root, head, paths)`, one call for all paths.
   - Each path that holds the character U+FFFD gets the value `not known, its name is not UTF-8`, whatever git answered (E6). Write the character as `chr(0xFFFD)`: Edit and Write decode a `\u` escape.
   - When at least one path is named, the first line is
     `landing: note, <N> changed file(s) with a merge driver GitHub cannot run; merge origin/main into the branch locally before landing is asked:`
     and then one row per path, sorted: `  <path>: <driver>`.
   - At most `SHOW` rows are printed, then `  ... and <N - SHOW> more`. `red` already holds this cut: move it into one helper, `shown(rows)`, that both use. The output of `red` stays byte-identical.
2. **The caller's line, in `judge`.** The notes that `judge` returns are `kept`'s notes followed by `carried(root, mb, head)`. The call stands after the merge base is resolved and beside `kept`, never inside a branch on another finding. Position invariant: every run that reaches a verdict, red or green, has asked. `main` already prints the notes without touching `code`; keep that.
3. **`main` catches `OSError` beside `Refuse`** around `judge`, with the same line `landing: cannot judge: <error>` and exit 2 (E4).
4. **`main` calls `sys.stdout.reconfigure(errors="backslashreplace")`** right after the arguments are parsed, as `forge/tools/archive.py` does (E7).
5. **The module docstring** gets one sentence: every changed path that git gives a merge driver is named in a note, which never changes the exit code. The exit 2 text there also names a git that cannot be started.

### 2.2 `forge/mechanisms.json`, row `forge/tools/landing.py`

- `protects`: add that a changed file whose merge driver GitHub cannot run is named in a note, never refused.
- `cost`: add one `diff-tree` per run and one `check-attr` when a path changed.
- `detector`: add the name of the differential test.

### 2.3 Tests

In `forge/tests/test_landing.py`, one new module-scoped git world, driven through the existing `g` and `run`. Strongest first.

- test: **T1, the differential run.** The expected value comes from git by another road: with the branch checked out, plain `git check-attr -z merge -- <path>`, one call per path, no `--source` and no `--stdin`. Then check out `main` and run landing.py with `--head forms`. The set of `<path>: <driver>` rows in the output equals the set git gave, less the answers in the six words; the code is 0. Going back to `main` matters: a build that reads the working tree instead of head turns red. Two literal anchors keep both sides from being empty together: `  a/b/n.yaml: x` is in the output, `plain.txt` is not. The branch `forms` holds the reject's forms as **data for the comparison**; the builder adds more freely and writes no expected value by hand:
  - root `.gitattributes`: `*.yaml merge=x`; `/top.txt merge=x`; `"sp ace.txt" merge=x`; `dir/ merge=x`; `deep/**/z.txt merge=x`; `[attr]gen merge=x` with `*.gen gen`; `*.bin binary`; `*.un merge=union`; `*.bare merge`; then `off.yaml -merge` and `back.yaml !merge`; a comment line that holds `plain.txt merge=x`
  - `sub/.gitattributes`: `*.yaml merge=y`
  - `.git/info/attributes`: `info.txt merge=z`
  - files: `a/b/n.yaml`, `top.txt`, `a/top.txt`, `sp ace.txt`, `dir/f.txt`, `deep/1/2/z.txt`, `g.gen`, `b.bin`, `u.un`, `w.bare`, `off.yaml`, `back.yaml`, `sub/n.yaml`, `info.txt`, `plain.txt`, and one path with a Cyrillic letter, built with `chr(0x424)`, ending in `.yaml`
- test: **T2, git cannot start.** `run` with `env={"PATH": <an empty directory>}` gives code 2 and `cannot judge`.
- test: **T3, a name that is not UTF-8, on an ASCII stdout.** The tree is built from bytes with `git mktree -z` (the entry `\xff.dat`, no attribute for it) and `git commit-tree -p main`, never checked out. `run` with `PYTHONIOENCODING=ascii` gives code 0 and `not known, its name is not UTF-8`.
- test: **T4, the cut, at and beyond.** 50 changed paths with a driver: 50 rows and no `more`. 51 paths: 50 rows, `51 changed file(s)` and `... and 1 more`.
- test: **T5, nothing to name.** Head equal to base, and a branch that changes only a path with no driver: code 0, and `merge driver GitHub cannot run` is absent.

T5 may be rows on an existing world. When the branch's test lines reach its code lines, stop from the bottom.

### 2.4 DoD

- `python -B -m pytest forge/tests/test_landing.py forge/tests/test_landing_store.py -q -p no:cacheprovider` passes, T1 included.
- `python -B forge/tools/landing.py --base origin/main --head HEAD` ends with exit 0; its output goes into the hand-back.
- **Comparison on this repository, from the first round.** For every path of `git ls-files`, `merge_drivers(root, "HEAD", paths)` equals plain `git check-attr merge` in a clean checkout, less the six words. The hand-back gives the number of paths compared, the number that differ (0) and `git --version`. This is a one-time run, not a test.
- Red before: T1 fails on the tree without `carried`.
- `git diff` shows no `fnmatch` and no opening of an attribute file in `landing.py`.

## 3. Edges

| id | edge | what happens | invariant it protects |
|---|---|---|---|
| E1 | no changed path (head equals base) | `merge_drivers` returns `{}` without calling git; no note | silence means "nothing to name", never "not asked" |
| E2 | changed paths, none with a driver; or no attribute file at all | git answers `unspecified`; no note | the same |
| E3 | git runs and refuses the call (a git without `check-attr --source`, a broken config) | `git()` raises `Refuse`: `cannot judge`, exit 2, git's own words named (fork F3) | no answer is never shown as an empty list |
| E4 | a host where git cannot run at all | the function answers nothing: the `OSError` reaches `main`, which prints `cannot judge` and exits 2. Today it is a traceback with exit 1, which reads as red | exit 1 means a finding, 2 means not judged |
| E5 | more than `SHOW` (50) paths | 50 rows and the count of the rest; at exactly 50 no such line; N in the first line is always the whole number | a cut list says it is cut |
| E6 | a path that is not UTF-8 | `ratchets.text_of` has replaced its bytes, so git is asked about another name. The path is named with `not known`. A real U+FFFD in a valid name is named too | what cannot be decided errs toward naming |
| E7 | a name that stdout cannot encode | printed with a backslash escape | a note never changes the exit code; without this a green run would crash with exit 1 |
| E8 | a driver whose name is one of the six words | not named: `merge=set` and a bare `merge` give the same answer | the accepted miss, bounded by six words (fork F2) |
| E9 | a driver name that no config defines | named: the tool does not ask whether it is configured | one too many is the allowed direction |
| E10 | the attribute changes inside the branch | head's tree decides, not the base or the working tree; uncommitted edits do not count | one commit judged, one answer |
| E11 | `main` gained an attribute line that head lacks | not named until the branch takes `main`: the invariant is about head | the same |
| E12 | `.git/info/attributes` or a user-wide file on this host | they count, as in git; two hosts may differ | the answer is git's on the host that runs it |
| E13 | a deleted path, a rename | the deleted path and both names of a rename are asked | a path the branch touches is never dropped |
| E14 | the branch has a red finding as well | the note is printed too, and the code stays the finding's | advice and verdict do not mix |
| E15 | one path is both a kept side and a changed path | two notes: one says it was not judged, the other that GitHub cannot merge it | each note keeps its one meaning |
| E16 | `--root` is not the top of the repository | unchanged, outside this node: `check-attr` reads names relative to the folder while `diff-tree` prints them from the top. The default root is the top | named, not solved |

Artifacts the node creates: the function `carried`, the helper `shown`, the note, the tests. No file, field or state is stored. In a tree without the node the tool only lacks the note.

Pairs of requirements that can conflict: "a git error is named, never green" against "the note never changes the exit code". The first governs a run that could not ask, the second a run that did (F3).

## 4. Forks: questions with a recommendation

The node runs on the recommendations.

- **F1. A new pure function, or the existing `merge_drivers`?** The brief and attempt 1 ask for a new pure function. A pure function over text cannot ask git, so it would have to model git's language again. The brief's `siblings:` line names landing.py as the only reader, but does not say that the reader inside it already does this work.
  (a) Reuse `merge_drivers` and add the caller. (b) Write `driver_paths` as a second function that asks git.
  *Recommended: (a).* The builder's owns widen by the tests and one row of `mechanisms.json`.
- **F2. A driver named by one of the six words.**
  (a) Accept the miss. (b) Name every path that answers `set`, `unset`, `text`, `binary` or `union`; then every file marked `binary` would be named, `factory/bin/**` here. (c) Also ask `git config` whether such a driver is defined; a host without that config still misses it.
  *Recommended: (a).* This repository's only driver is `forge-store`. That GitHub itself handles `union` is an estimate, not verified; the Need speaks only of drivers set in a local config.
- **F3. A git that starts but cannot answer `check-attr --source`.** Until now a span with no merge was judged on such a git; with this node any changed path asks.
  (a) Exit 2, as every other git error in the tool. (b) Print `merge drivers not known: <error>` and keep the verdict of the other checks.
  *Recommended: (a).* It is the tool's one road for a git error, and the kept-side check already sets the floor at git 2.43.0. The price: a push from a host with an older git is refused even when the span has no merge.
- **F4. Who sees the note before the pull request is opened?** `forge/hooks/git/pre-push::run_ci` prints ci.py's text only on red, so on a green push the note is not shown. It is seen in the CI log and when landing.py is run by hand.
  (a) Accept that here, and make a separate node: one line in forge/CLOUD.md (Work list and pull requests) telling the session to run `python -B forge/tools/landing.py` before it opens a pull request. (b) Have pre-push print the note on green.
  *Recommended: (a), with that node given an executor by the Lead.* Without it the code works but the Need is only half met. Both options lie outside this brief's non-goals.

Small choices closed by the designer: one heading and rows instead of a line per file; the wording of the note; the cut shared with `red`; the note printed on red runs too.

## 5. Readers

The brief carried no readers list. The designer searched with Grep over `dispatch.py::READER_ROOTS`, records and archive set aside.

- `landing.py`: `forge/ci-jobs.json` (the `landing` row) -> unchanged, it reads the exit code. `forge/mechanisms.json` -> changes in 2.2; its `ci:landing` row -> unchanged. `forge/tests/test_landing.py` -> changes in 2.3. `forge/tests/test_landing_store.py` -> unchanged: it looks for parts of the output, and its world with a driver gets one more note.
- `merge_drivers`, `differing`: used only inside landing.py -> both unchanged.
- `judge`: called only by `main` -> the returned shape is unchanged.
- Blind spots. Transitive: `ci.py` and pre-push read the exit code; its new cases are E3 and E4. Pinned value: `landing: note|landing: green|kept one side|merge_drivers` has 13 hits in forge/ outside specs and archive, in landing.py and its two tests only. `test_conflict_marker_in_a_changed_file_is_red` pins whole output lines, but its world has no attribute file. Built name: none seen. `.claude/` and `.github/`: 0 hits for `landing.py` and `landing`; no separate positive control was run on those two folders. Prose out of scope: forge/CLOUD.md (F4). Stale base: not measured, no shell.

## 6. Facts and trail

Measured by the Lead (the brief): `.gitattributes` holds two `merge=` lines; git answers `forge-store` for `forge/worklist.yaml` and `unspecified` for `forge/BOOT.md`.

Read by the designer:

- Whole: attempt 1, its reject, `.gitattributes`, `forge/tools/landing.py`, both landing test files.
- In part: the pr226 copy of landing.py from `merge_drivers` to the end (the same text there) and its test names; pr226 `forge/COORDINATOR.md`, sections Delegation and roles and Dispatch form; `ratchets.py` (`git`, `text_of`, `tree_names`, `base_of`); `ci.py` (`git`, `commit_of`, `default_base`, `main`); pre-push `run_ci`; the two landing rows of `mechanisms.json`; the git floor in `forge/specs/20261224-landing-kept-side-spec.md`.
- `critic-verdict.md` appeared in this run's folder while the draft was being written. It was not in `given:` and was not opened.

Estimates, not verified (the role has no shell), each with its command:

- The host's git accepts `check-attr --source`: `git check-attr --source=HEAD merge -- forge/worklist.yaml`. The Lead's measurement ran without `--source`.
- git missing gives a traceback and exit 1 today (read from the code: nothing catches `OSError`): T2 on the old tree.
- `git mktree -z` takes a name that is not UTF-8 on every system: T3 on CI.
- The cost is two short git calls per run: time landing.py before and after.
