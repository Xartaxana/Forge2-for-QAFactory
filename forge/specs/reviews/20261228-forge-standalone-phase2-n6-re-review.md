# Re-review: phase 2, node N6, the fix round and `runnable` (t-11403ZSB)

Reviewed: `git diff d6797ef5a..a752f44f2`, head a752f44f216194de9f1cfb2b30da86cf18b89a5f. All runs: scratch clones and repositories, on Windows; no Linux at hand.

verdict: fit_with_fixes

## Verdicts

- F1: fit -- closed
- F2: fit -- closed
- F3: fit -- closed
- F4: fit -- closed
- F5: fit -- closed
- F6: fit -- closed
- F7: fit -- closed
- F8: fit -- closed
- F9: fit -- closed
- edge 1, nothing but the patch and `runnable`: fit -- the first patch applied to d6797ef5a differs from a752f44f2 only in `runnable` with its readers, its test, the README sentence and the line count in `forge/mechanisms.json`
- edge 2, `runnable`: fit_with_fixes -- G1, G2; the index of the person is not harmed (table below)
- edge 3, texts: fit_with_fixes -- G1, G4
- edge 4, smallest form: fit_with_fixes -- G1: the manifest carries more than the defect needs and misses a case (the patch is 3 lines longer in all)
- Q5 tests: fit_with_fixes -- G3; two of three mutants killed
- Q6 DUPLICATION AND CONSISTENCY: fit -- the patch finds the hooks as `session_start.py::git_hooks_text` does, one expression; the CI row `clone` is green on it
- Q7 CODE QUALITY: fit -- none found: `lint`, `size`, `vulture` exit 0
- class completeness: axis 1 walked: the build, the start, the start print, the phase 3 draft (a bit lost in the project alone is no edit there)

No finding blocks by itself; G1 to G4 are fixed before the merge, by the patch.

## Findings

**G1, fix before merge. `start_project.py::parts_of`: a copy made by hand keeps the defect, in silence.** Input: the forge's files copied by hand, no `forge/manifest.json`, Windows. The start ends with 0, says `this copy is no release` and nothing on the hooks; after `git add -A` both hooks are `100644`. The start serves such a copy on purpose; the README's new sentence ("It stages the two git hooks") is false there. Surface: where the list of files comes from. The patch lists the hooks' folder and takes the fourth value out of `parts_of` and `judge`. The third file of the manifest, `cloud_start.sh`, loses its bit in the project; nothing needs it: `forge/CLOUD.md`, the start print and the test all call it with `bash`.

**G2, fix before merge. `main`: a start cut after the last file and before the staging cannot be run again.** Run: cut there, then a second start: exit 2, `9 of 9 targets exist`, index empty, no word on the hooks. The window is one `git add` long; the cure is one line moved. If a write fails after the staging, the staged hooks harm nothing.

**G3, fix before merge. The `chmod` has no test.** The mutant without it survives. On Windows it is equivalent; by reading it survives on Linux too, where lost bits would come back with a later `git add -A`. The patch adds one assertion, which can fail on Linux and macOS alone: CI is its judge.

**G4, fix before merge. Two texts.** README: "It stages" stands after a sentence about `forge/remote.json` and does not say that the hooks go into the next commit. Docstring: "a later `git add` keeps it" is true only with `core.fileMode` false; with true on Windows (a repository made from Linux on the same disk) `git add -A` gave `100644`. No code is asked: the start print counts the bits.

## What `runnable` does to the index (runs)

| Case | Result at a752f44f2 |
| --- | --- |
| other file partly staged | untouched, `AM` before and after |
| a hook partly staged | staged whole, with the bit |
| committed with the bit; committed as 644 | index clean; mode change only |
| all, or one of three, ignored | the others are staged; the line is printed with git's own hint `-f` |
| index lock; git absent; `core.safecrlf` true | exit 0, the line with git's reason |
| a path with `..` | exit 2 |
| a path inside `.git`; one with `[ab]` | named but not staged; a neighbour staged too. Only a forged manifest holds them; the patch ends both |
| later `git add -A`, fileMode false | the bit stays |

By reading only: a hook that is a link (`chmod` follows it to the person's own file, git refuses, the line is printed); lost bits on Linux (`chmod`, then `add`, is right).

## Probes

Clone at a752f44f2, clean before and after, control `2 passed`.

| Mutant | Outcome |
| --- | --- |
| `os.chmod(...)` to `pass` | survived: G3 |
| `--chmod=+x` dropped | killed, by the modes |
| `if why` to `if False` | killed, by the line |

## Trail

Read: the first verdict; the diff and `start_project.py` whole; `git_rc`; `git_hooks_text`; `forge_build.py` 235 to 345; `project.py::_path`; the README part; the phase 2 and 3 specs by search. Callers of `cloud_start.sh`: `grep -rn`, each found with `bash`.

CI run 52326463014: 15 jobs success, `suite` and `release-tree` among them; `go-staticcheck` still going at the last look.

Verification, the patch applied in a fresh clone: `test_start_project.py`, `test_forge_build.py`, `test_home.py`, `test_code_key.py`: `203 passed, 1 skipped, 15 errors in 101.96s` (the 15 known `foreign_cwd` rows). `ci.py --only lint,clone,size,suppress,vulture,refs,project`: exit 0. A release built from it and started: both hooks `100755` after `git add -A`.

replacement texts: G1 to G4 re-read; not re-read: none. Inputs run: every row of the table, no manifest, a cut start, a built release.

## Patch

Against a752f44f2, LF.

```diff
diff --git a/forge/docs/README.md b/forge/docs/README.md
index db8f7f710..f51c263d2 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -163,7 +163,8 @@ Make the check `all-green` required for `main` in the settings of your repositor
 The command refuses when any other file it writes is already there. A release of the forge brings a table of
 secret patterns, `forge/secret-patterns.yaml`; in a copy without that file you bring it before the first commit, and the
 commit hook refuses without it. With `--origin URL` the command writes
-`forge/remote.json`, which the check before a push needs; without it you write that file before the first push. It stages
-the two git hooks and any other file that has to run, since Windows would commit them without the right to run. The command, with your own values in place of the three here:
+`forge/remote.json`, which the check before a push needs; without it you write that file before the first push.
+The command also stages the two git hooks with the right to run, so they go into your next commit: Windows would commit
+them without it, and git on Linux and macOS skips such a hook. The command, with your own values in place of the three here:
 `python -B forge/tools/start_project.py --session first --chat-language en --product "My product"`. The session name is
 one word of Latin letters, digits, `-` and `_`.
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 9a8e47cee..11a8be750 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -85,7 +85,7 @@
 {"id": "forge/tools/project.py", "protects": "one reader and one joiner; a missing key is named, never replaced by a default.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "363 nonblank lines, one read per run.", "pays": "the author of a tool.", "detector": "the battery table of `test_project.py`, in the CI job `tests`.", "skip": "the tools import it."},
 {"id": "forge/tools/ties.py", "protects": "a general file does not name the project it lives in.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "111 nonblank lines, one read of each general file per run.", "pays": "the author who rewords or moves a line.", "detector": "the rows of `test_ties.py`, in the CI job `tests`; the critic reads the `boundary:` lines.", "skip": "the CI row `ties`."},
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
-{"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "279 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
+{"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "282 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
 {"id": "forge/secret-patterns.yaml", "protects": "no secret is committed", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "read at each commit", "pays": "whoever commits", "detector": "the commit hook refuses when it is absent", "skip": "the key `secret_patterns` names another"}
diff --git a/forge/tests/test_start_project.py b/forge/tests/test_start_project.py
index abaf1b70f..ae4efae00 100644
--- a/forge/tests/test_start_project.py
+++ b/forge/tests/test_start_project.py
@@ -206,15 +206,13 @@ def test_a_workflow_of_the_projects_own(tmp_path, capsys):
 
 # expected from: the trial of a started project on GitHub, 28.12.2026: hooks committed from Windows had no executable bit
 @pytest.mark.parametrize("ignored", [False, True])
-def test_the_files_that_run_are_staged_with_the_bit(tmp_path, capsys, ignored):
+def test_the_git_hooks_are_staged_with_the_bit(tmp_path, capsys, ignored):
     root = new_repo(tmp_path / "r")
     git(root, "config", "core.fileMode", "false")  # what `git init` sets on Windows
-    hook, gone = "forge/hooks/git/pre-push", "forge/hooks/git/gone"
+    hook, page = "forge/hooks/git/pre-push", "forge/hooks/git/a.md"  # and no manifest: a copy made by hand
     (root / hook).parent.mkdir(parents=True)
     (root / hook).write_bytes(b"#!/bin/sh\n")
-    (root / "forge/a.md").write_bytes(b"x")
-    files = [{"path": hook, "part": "core", "exec": True}, {"path": gone, "part": "core", "exec": True}, {"path": "forge/a.md", "part": "core"}]
-    (root / "forge/manifest.json").write_bytes(manifest(parts=[], files=files))
+    (root / page).write_bytes(b"x")
     if ignored:
         (root / ".gitignore").write_bytes(b"forge/hooks/\n")
     assert start(root) == 0
@@ -223,9 +221,10 @@ def test_the_files_that_run_are_staged_with_the_bit(tmp_path, capsys, ignored):
         assert "before the first commit: git add --chmod=+x -- %s; " % hook in out and "staged with" not in out, out
         return
     assert "staged with the right to run: %s\n" % hook in out, out
+    assert os.access(root / hook, os.X_OK)  # says something on Linux and macOS alone, where git looks at the file on the disk
     git(root, "add", "-A")
     modes = {line.split("\t")[1]: line[:6] for line in journal.git_text(str(root), ["ls-files", "-s"])[0].splitlines()}
-    assert (modes[hook], modes["forge/a.md"]) == ("100755", "100644")
+    assert (modes[hook], modes[page]) == ("100755", "100644")
 
 
 # expected from: section 7, `--origin`, and the three keys `pre-push` requires (the row forge/remote.json)
diff --git a/forge/tools/start_project.py b/forge/tools/start_project.py
index ade61a11b..f1e127144 100644
--- a/forge/tools/start_project.py
+++ b/forge/tools/start_project.py
@@ -20,6 +20,7 @@ TARGETS = (worklist.LIST, words.REG, worklist.ROWS, words.BOOT, "forge/project/C
 FOLDERS = ("forge", "forge/project", "logs/journal", ".github/workflows")
 WORKFLOW, BESIDE = ".github/workflows/ci.yml", ".github/workflows/forge-ci.yml"
 REMOTE, MANIFEST, VERSION = "forge/remote.json", "forge/manifest.json", "forge/VERSION"
+HOOKS = "forge/hooks/git/"
 SHIPPED = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "start", "ci.yml")
 # `git@host:path`, or a URL with a repository path. A user name stands before `host:path` and in ssh alone: elsewhere a token may
 # stand for one. No query and no fragment, no `%` before the path, digits for a port and no `@` in a path: a secret stands there too
@@ -179,18 +180,17 @@ def manifest_fault(doc):
 
 
 def parts_of(root):
-    """(the keys of the parts that are whole, the closing lines, the files that have to run, the problem): the manifest is read
-    once, here."""
+    """(the keys of the parts that are whole, the closing lines, the problem): the manifest is read once, here."""
     try:
         with open(os.path.join(root, MANIFEST), "rb") as fh:
             doc = project._parse(fh.read())
         fault = "a key stands twice" if project._repeats(doc) else manifest_fault(doc)
     except FileNotFoundError:
-        return {}, ["parts not judged: no %s, this copy is no release" % MANIFEST], [], None
+        return {}, ["parts not judged: no %s, this copy is no release" % MANIFEST], None
     except (OSError, project.Broken) as exc:
         fault = str(exc)
     if fault:
-        return {}, [], [], "%s: %s; door: take the release again" % (MANIFEST, fault)
+        return {}, [], "%s: %s; door: take the release again" % (MANIFEST, fault)
     keys, whole, broken = {}, [], []
     for part in doc["parts"]:
         held = [row["path"] for row in doc["files"] if row["part"] == part["id"]]
@@ -202,13 +202,16 @@ def parts_of(root):
             whole.append(part["id"])
             keys.update(part["keys"])
     said = ", ".join(whole) or ("none whole" if broken else "none, the core alone")
-    runs = [row["path"] for row in doc["files"] if row.get("exec") and os.path.isfile(os.path.join(root, row["path"]))]
-    return keys, ["parts: " + said, *broken], runs, None
+    return keys, ["parts: " + said, *broken], None
 
 
-def runnable(root, paths):
-    """The closing line on the files that have to run. Windows keeps no executable bit, so a plain `git add` there commits a hook
-    that git skips on Linux and macOS: they are staged here with the bit, and a later `git add` keeps it."""
+def runnable(root):
+    """The closing line on the git hooks, found in their folder as the start print counts them: a copy made by hand has no manifest.
+    Windows keeps no executable bit, so a plain `git add` there commits a hook that git skips on Linux and macOS: they are staged
+    here with the bit, and a later `git add` keeps it where core.fileMode is false, which `git init` sets on Windows."""
+    folder = os.path.join(root, HOOKS)
+    names = sorted(os.listdir(folder)) if os.path.isdir(folder) else []
+    paths = [HOOKS + name for name in names if "." not in name and os.path.isfile(os.path.join(folder, name))]
     if not paths:
         return []
     try:
@@ -242,9 +245,9 @@ def judge(a, root):
         return session, problems + ["%s is no folder" % root], None
     workflow = text_at(SHIPPED)
     lost = None if workflow else "forge/start/ci.yml is empty or cannot be read; door: take the release again"
-    keys, lines, runs, broken = parts_of(root)
+    keys, lines, broken = parts_of(root)
     targets = targets_of(root, a.origin, workflow)
-    found = {"targets": targets, "workflow": workflow, "keys": keys, "lines": lines, "runs": runs}
+    found = {"targets": targets, "workflow": workflow, "keys": keys, "lines": lines}
     return session, problems + [p for p in (root_problem(root), look_problem(root, targets), lost, broken) if p], found
 
 
@@ -321,10 +324,10 @@ def main(argv=None):
     if problems:
         print(words.refusal_text(problems))
         return 2
+    found["lines"] += runnable(root)  # before the writing: a start cut after its last file is refused when it is run again
     code = write(root, found["targets"], texts_of(a, found))
     if code:
         return code
-    found["lines"] += runnable(root, found["runs"])
     print("\n".join(closing(root, a, session, found)))
     return 0
 
```
