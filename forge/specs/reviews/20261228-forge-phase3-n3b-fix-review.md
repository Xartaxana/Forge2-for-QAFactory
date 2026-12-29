# Fix review: phase 3, N3b (t-11465ZSB)

Reviewed: 68b01c003..2481a2c83, in a clone at 15b2fb18d. CI on that head: all rows pass, `all-green` too (`gh pr checks 375`).

the fix diff: blocker -- the stash loses nothing, but the `git stash pop` printed with it does, silently (1); the quoting still lets a command land in another project (2)
failure_class: spec (1: the spec's sentence, taken from the first verdict, says `git stash pop`), capability (2, 3)
With the patch below I know of nothing that blocks.
class completeness: surface of 1 and 2 = every git command install.py prints. Walked: the refusal's two, the three of the undo, the right to run, staging, the `diff` of a file kept. Neighbours: 24 states of the index and the disk, 8 names of a root in 4 shells, a sign in a path. One left outside the diff: see Noted

## Findings

1. **High, blocks. `install.py:565` `dirty_line`.** The refusal says `git stash pop brings it back`. Input: `CLAUDE.md` with one text staged and another on disk. Stash, then `git stash pop`: exit 0, no word, the disk's text is back, the index holds HEAD's, the stash is dropped. The staged text is gone but for a loose object.
   Also: the line has no `-C`, though the other printed commands run from any folder; run elsewhere it pops another project's stash (read, not run).
   Fix: `git -C <root> ... stash pop --index`. Measured: disk and index both equal to before; also for a new staged file, a staged deletion, a merge or rebase with its conflicts resolved.
2. **High, blocks. `install.py:543` `command`.** Three holes, each reproduced:
   - cmd reads `%` inside double quotes. Root `a%OS%`, a second project in `aWindows_NT`: the undo deleted the other project's untracked file and took its edit, exit 0.
   - A root with `$` and two apostrophes, `a'b'$x`: in Git Bash and sh the same loss, in `ab$x`.
   - Paths stay in double quotes. The refusal lists whatever name stands in `forge/delivered/`: `$(rm own.txt).txt` there ran the `rm` in Git Bash and PowerShell. A new release path `forge/$new` makes the undo `clean ... "forge/"`: the person's untracked `forge/own` was deleted. No shipped path holds a `$` today.
   Fix: one `quoted` for root and paths, with `%` and the apostrophe.
3. **Medium, fix before merge. `install.py:566`.** `stash push -q` says nothing when it put nothing aside: an empty folder `forge/t.forge-new`, or a path inside a nested repository. Exit 0, silence; the pop then takes an older stash of the person's. Fix: without `-q` git says `No local changes to save`.
4. **Medium, fix before merge. Rows.** By trace: no row runs the undo after a red check, the one place where something is staged, so `--staged` could go from `restore` unseen; and `--all` could become `-u`, since the ignored file is never looked for after the stash. Both asserted in the patch, and the staged text of 1.

Noted, no patch:
- `install.py:131` (`project_of`), outside the diff: `door: git restore -- forge/manifest.json` has no `-C` either; run in another project it takes that one's edit of its manifest. Read, not run. For the Lead to widen the round: `command(root, "restore", [release_manifest.MANIFEST])`.
- A merge half-way: the stash takes the other side's files and `MERGE_HEAD` stays. A merge committed before the pop lacks them; the stash has them.

## Edges

1 the stash: fit -- no byte lost in any state. It ends with an error and changes nothing: unmerged, `index.lock`, a file locked against reading, `git add -N`, a nested repository with no commit. It ends with an error or a warning after saving: a file held open, a staged file deleted from disk. No name set: works. A nested repository stays where it is
2 cut, stash, next run, pop: fit -- nothing lost, the stash is always kept. The person sees an error: before a commit `Your local changes ... would be overwritten`, after it `forge/sub/new already exists, no checkout`. An own line in `CLAUDE.md` comes back after the commit, here between conflict marks.
3 quoting: blocker -- 2. **cmd and a `$` in the root:** git gets the quote as a part of the name and stops, `fatal: cannot change to ''C:/...'': Invalid argument`; nothing is changed, here or elsewhere. So in cmd such a root has no working command; Git Bash and PowerShell have. With `&` in it as well, cmd runs the rest of the line as a command of its own: here `b`, not found
4 the undo, always with the index: fit -- its paths were found clean, so the index held HEAD's text or nothing; after a red check the hooks are staged and must go. Row missing: 4
5 the closing sum: fit -- no reader left of `rule_lines` (`git grep`; the control, `counts(`, finds its use in `rows_of`)
6 the Linux test: fit -- green on CI

## Questions

Q1 blocker -- 1, 2. Q2 fit_with_fixes -- 3
Q3 fit. Q4 blocker -- 2
Tests (Q5): fit_with_fixes -- 4. No row twice
DUPLICATION (Q6): fit -- none found: `shlex.quote` passes `%` bare, so it cannot serve; the clone ratchet passes
CODE QUALITY (Q7): fit -- none found over 60 lines or 3 levels; vulture passes
Q8 fit. Q9 fit, no ratchet raised. Q10, Q11 fit -- no `factory/` file, no role's judgment moved. Q12 fit -- one `command`; the patch takes the `diff` line in
`project_check` without its own `GIT_*` filter: fit -- `project.py` has one git runner, which drops them; run with a false `GIT_DIR`: exit 0

**The spec's sentences that follow.** Section 2, The writer, the end: "`git stash push --all -- <the paths, hidden ones left out>`, and `git stash pop --index` brings them back, the staged too". Section 8, the row of a space: "printed commands are quoted: in single quotes where a shell would read a sign of the name; cmd then stops with an error".
replacement texts: the patch and both sentences, re-read; the code run on a changed, staged, ignored, untracked path, 8 roots in 4 shells, a sign in a path; not re-read: none

## Trail

- Read: the first verdict, the fix diff, install.py 100 to 200 and 470 on, test_install.py to 385, spec sections 2, 8 to 10; parts of its neighbours.
- Control, clone at 15b2fb18d: test_install 85 passed in 53.89 s.
- probe: none -- three calls of `mutate_once.py`, all `outcome: invalid`: I gave `--test` a file without `::name`. The cap of three counts invalid ones, so no mutant ran; 4 stands by trace.
- By hand, git 2.56 on Windows: scratch repositories; Git Bash, its sh, PowerShell 5.1, cmd fed by its input, not typed. A line of 11752 characters in cmd: refused, nothing deleted.
- The patch: 85 passed in 65.00 s after the last edit; `ci.py --local --base-fallback main` exit 0; `git apply --check` on a fresh clone of 15b2fb18d passes. In all four shells no other project was touched (8 roots). Left: a root with a sign and an apostrophe stops with an error in PowerShell.
- ph3 untouched: status empty, head 15b2fb18d. Not judged: macOS, the patch on Linux.

## Patch

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index c33b634c8..76b0156ec 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -90,7 +90,7 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "257 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "747 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "750 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "316 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index 12d90596c..acb58c634 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -276,6 +276,11 @@ def test_cut_write(tmp_path, monkeypatch, call, at):
     assert work(project) == before and write(project, new)[0] == 0
 
 
+def aside(out):
+    """The two commands of a refusal: what brings the files back, what puts them aside."""
+    return re.search(r"run that was cut; (git .*) brings it back, the staged too: (git .*)", out).groups()
+
+
 def fresh_start(tmp_path):
     project, new = str(tmp_path / "p"), str(tmp_path / "n")
     git(str(tmp_path), "init", "-q", "-b", "main", "p")
@@ -301,7 +306,7 @@ def test_cut_start(tmp_path, monkeypatch, door):
     if door == "half-way":
         commands = [line.strip() for line in out.splitlines() if line.startswith("  git -C")]
     else:  # a killed run prints nothing: the next one names what puts its files aside
-        commands = [run(project, new, *args)[1].split("brings it back: ")[1].splitlines()[0]]
+        commands = aside(run(project, new, *args)[1])[1:]
     undone(project, commands)
     assert work(project) == {"own.txt": OLD} and not mode(project, HOOK)
     code, out = write(project, new, *args)
@@ -321,12 +326,19 @@ def test_start_refused_late(tmp_path, monkeypatch):
 def test_refusal_loses_nothing(tmp_path):
     project, new = pair(tmp_path)
     put(project, ".git/info/exclude", b"forge/sub/\n")
-    for path in (PAGE, "forge/sub/new", "forge/t.forge-new"):  # changed, ignored, untracked
+    put(project, PAGE, NEW)
+    git(project, "add", PAGE)
+    sign = rm.DELIVERED + "it's $x.txt"
+    for path in (PAGE, "forge/sub/new", "forge/t.forge-new", sign):  # staged and changed again, ignored, untracked, a sign
         put(project, path, MINE)
     before = work(project)
-    undone(project, [run(project, new)[1].split("brings it back: ")[1].splitlines()[0]])
-    git(project, "stash", "pop", "-q")
-    assert work(project) == before
+    back, away = aside(run(project, new)[1])
+    assert '"%s"' % sign not in away, away  # a shell would read the $x
+    undone(project, [away])
+    assert "forge/sub/new" not in work(project)
+    subprocess.run(shlex.split(back), check=True, capture_output=True)
+    staged = subprocess.run(["git", "-C", project, "show", ":" + PAGE], capture_output=True).stdout
+    assert work(project) == before and staged == NEW
 
 
 # expected from: section 8, a file changed between the plan and its own write; U1: the undo names nothing of another
@@ -342,11 +354,13 @@ def test_changed_under_the_run(tmp_path, monkeypatch):
 # expected from: section 2, the closing check (a) and (b): bytes that are not the plan's, a red data file
 def test_red_check(tmp_path, monkeypatch):
     project, new = pair(tmp_path, RED)
-    real = install.mark
+    before, real = work(project), install.mark
     monkeypatch.setattr(install, "mark", lambda root, *more: (real(root, *more), put(root, "forge/t", MINE)))
     code, out = write(project, new)
     assert code == 1 and "the data file is red" in out and "written and checked" not in out and "restore --source=HEAD" in out, out
     assert "not read back as written: forge/t\n" in out, out
+    undone(project, [line.strip() for line in out.splitlines() if line.startswith("  git -C")])  # the hook is staged already
+    assert work(project) == before
 
 
 # expected from: section 7, The ceiling: the byte rows are measured on the texts that would be written
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 5b05eb3f1..694e552e7 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -540,11 +540,16 @@ def dirty_faults(root, paths):
     return ([dirty_line(root, dirty, hidden, born)] if dirty else []), modes
 
 
-def command(root, act, paths):
-    """One git command on the named paths, to run as printed from any folder. In double quotes a shell would read a $ of the
-    root's name, and the command would land in another folder."""
-    quote = "'" if re.search(r'[$`"!]', root) else '"'
-    return "git -C %s%s%s --literal-pathspecs %s -- %s" % (quote, root.replace(os.sep, "/"), quote, act, " ".join('"%s"' % p for p in paths))
+def quoted(name):
+    """A name as a shell takes it. In double quotes it would read a $, and the command would land in another folder; cmd knows
+    no single quotes: there git finds no such folder and stops."""
+    return "'%s'" % name.replace("'", "'\"'\"'") if re.search(r'[$`"!%]', name) else '"%s"' % name
+
+
+def command(root, act, paths=()):
+    """One git command on the named paths, to run as printed from any folder."""
+    return "git -C %s --literal-pathspecs %s%s" % (
+        quoted(root.replace(os.sep, "/")), act, " -- " + " ".join(map(quoted, paths)) if paths else "")
 
 
 def undo(root, held, new):
@@ -562,8 +567,8 @@ def dirty_line(root, dirty, hidden, born):
     seen = [path for path in dirty if path not in hidden]
     return ("changed, staged, hidden from git, untracked or ignored: %s; door: commit what is yours (hidden: git update-index "
             "--no-assume-unchanged, then --no-skip-worktree; too long: a shorter path)%s" % (", ".join(dirty), (
-                ", or put all of it aside, as after a run that was cut; git stash pop brings it back: %s"
-                % command(root, "stash push -q --all", seen)) if seen else ""))
+                ", or put all of it aside, as after a run that was cut; %s brings it back, the staged too: %s"
+                % (command(root, "stash pop --index"), command(root, "stash push --all", seen))) if seen else ""))
 
 
 def place_faults(proj, release, rows):
@@ -617,8 +622,8 @@ def difference(release, proj, row):
         shown = list(difflib.unified_diff(a, b, "yours", "the release's", lineterm="", n=1))[:40]
     except UnicodeDecodeError:
         shown = ["not a text"]
-    return ["    " + line for line in shown] + ['  all of it: git diff --no-index -- "%s" "%s"' % (
-        os.path.join(proj.root, row.path), os.path.join(release.folder, source))]
+    return ["    " + line for line in shown] + ["  all of it: git diff --no-index -- %s %s" % (
+        quoted(os.path.join(proj.root, row.path)), quoted(os.path.join(release.folder, source)))]
 
 
 def file_lines(release, proj, rows):
```

## Applied by the Lead (5e50db2c8 over 15b2fb18d)

The patch as given, with three changes of the Lead's own: the refusal prints the stash first and the pop second (the patch named the pop first, and a reader runs the first command they meet); `project_of`'s door goes through `command`; so does the door of a kept text, with COMMIT for a placeholder a shell would read as a redirect. Ran: `test_install.py` 85 passed, `ci.py --local` exit 0, vulture exit 0. A critic reads this commit together with the next node (N4).
