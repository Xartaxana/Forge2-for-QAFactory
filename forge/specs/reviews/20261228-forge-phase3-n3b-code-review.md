# Code review: phase 3, N3b and the fix round of N2b (t-11461ZSB)

Reviewed: `C:/QAFactory/forge2-wt/ph3` at 68b01c003. CI run 52389669674 on that head: **red**, `tests` (`release-tree`, `release-tree-core` and `crap` with it), one cause, finding 3. The run before it, on dfc464f1c, is green.

A, t-11456ZSB (the writing): blocker -- the writer itself lost no file in any trial; the commands it prints can: 1 and 2, both reproduced. And the head is red on Linux, 3
failure_class: spec (1: the spec orders this undo in the refusal), capability (2, 3, 4)
B, dfc464f1c (the fix round of t-11452ZSB): fit -- the predecessor's patch, the count cut, `_waiting` split; same results
failure_class: none

With patch 1 I know of nothing that blocks A; its CI run is still owed. Patch 2 is a cut the Lead decides.
class completeness: printed commands (surface of 1 and 2) walked: the refusal, the half-way undo, the start's undo, the red check's undo, the right to run, the staging line. Paths: space, Cyrillic, `[`, `$`, 253 and 273 characters, linked worktree, submodule, nested repository, no commit yet. States: changed, staged, untracked, ignored, hidden, a folder in place

## Findings

1. **High, blocks. `install.py:554` `dirty_line`.** The Lead's doubt is right, and `clean` is only half of it. The refusal cannot know whose the files are, yet prints `restore --source=HEAD --staged --worktree` and `clean -f -q -x` over them all. Reproduced: a good update, not committed yet; the person adds a rule to `CLAUDE.md` and runs the tool again; the line hands over a `restore` of `CLAUDE.md`, and the rule is gone for good. The same for an own untracked `forge/new` (clean) and an own folder `forge/t.forge-new/` (clean takes the whole folder). The spec's `remove:` would leave the `restore` half standing.
   Fix: one command that is right in both cases and loses nothing:
   `door: commit what is yours (hidden: ...; too long: a shorter path), or put all of it aside, as after a run that was cut; git stash pop brings it back: git -C "<root>" --literal-pathspecs stash push -q --all -- <paths>`
   Measured, git 2.56, no name set: changed, staged, deleted, untracked, ignored, binary, a folder, `autocrlf` on and off: put aside and given back. Paths outside the list are not touched. A hidden path is not seen by the stash (a sparse one ends it with an error, nothing lost), so the command leaves hidden ones out. A path with one text staged and another on disk: both are in the stash; `pop` gives the disk's.
   The run's own undo (half-way, start, red check) stays `restore` and `clean`: it names only what this run wrote over paths found clean, and a stash needs a first commit and room on the disk.
2. **High, blocks. `install.py:546` `undo`.** The root stands in double quotes, so a shell reads a `$` in it. Reproduced in Git Bash: a project in `w/$bakery`, `w` itself a repository with a forge. The cut update's undo ran as `git -C "w/"`: it deleted the untracked `forge/sub/new` of the OTHER project, exit 0, and undid nothing here; its `restore` would take that project's edits of the named paths too. Fix: single quotes where the root holds `$`, a backtick, `"` or `!`; run in Git Bash and PowerShell. Left: a root with such a sign and an apostrophe too.
3. **High, blocks. `test_install.py:245`.** Red on Linux: the row takes the right to run out of the index and leaves it on the disk, which git there calls a change; the tool refuses rightly. Fix: `chmod` beside it. By trace, not run on Linux.
4. **Medium, fix before merge. Rows missing.** Two mutants survive: the start that refuses (`code != 2`) may name the person's file for deletion, and `read_back` may always say yes. Two checks added.
5. **Low, fix before merge. `install.py:858`, `:782`.** The staging line has no root, unlike the undo, and `git add -A -- ".claude"` also takes what else is new there; seen with an own `.claude/settings.local.json`. Fix: `-C`, and the words `with whatever else is changed there`.
6. **Low, fix before merge. Written twice.** `undo` built the same command three times and carried a flag `staged` no edge needs; the lines for the right to run and for staging quoted paths again. One `command` now. `project_check` took `GIT_*` out of the environment, which `project.py`'s one git runner does itself.
7. **Low, the Lead's decision: patch 2, 20 nonblank lines.** `rule_lines`, the closing's sum over all pages. The plan above it names every changed page, and each joined one with its counts; no edge reads the sum, and an unreadable page needed a branch of its own. Closing check (c) of the spec goes with it.

Noted, no fix proposed:
- A path too long for Windows (tried: 253 characters, over with `.forge-new`, and 273) passes the plan and stops the write with `No such file or directory`; the undo gives the tree back.
- A start killed half-way: the next run names its files in a refusal of its own, `restore each from git, or remove it yourself`. The stash does not take them.
- Between the start's look and its last file, another program's file at a start target would be named in the undo: a window of the start alone, not reproduced.

## Edges

1 lost or overwritten: blocker -- by the writer: none found; by the printed undo: 2; by the refusal: 1
2 a cut: fit_with_fixes -- a file held open on Windows with a real release (169 files): undone in Git Bash and PowerShell, `git status` empty, the next run finishes. A process killed inside the start; an install cut with no commit yet. A full disk and a refused right only as errors put in; a read-only folder not tried
3 changed in between: fit -- each file is read again before its write; the mutant dies
4 the closing check: fit_with_fixes -- 4, 7. Checked: the bytes, `project.py check`. Said as not checked: tests, CI rows, own tools
5 the index: fit_with_fixes -- 5. After a good run only the files with the right to run are staged; after a cut and undone run, nothing
6 paths: blocker -- 2. LongPathsEnabled is 0 here; with it on, not judged
7 the byte rows: fit -- a real install and an update with an own `CLAUDE.md` line, a deleted `AGENTS.md`, a longer `ROLES.md`: `rules_worker`, `rules_coordinator`, `boot_page`, `agents_md` equal the disk to the byte. Exact while a row's path holds no `**` (no shipped row does): with `forge/**/*.md` an install said 75488 of 179854. A missing twin is judged by the general table
8 the fix round: fit -- part B
9 tests: fit_with_fixes -- 3, 4. 83 rows, 52 s here; 85 rows, 66 and 84 s with the patch. That is over the 10 s of a new file, as at N3a; the time is git's processes. First to cut: the write at the end of `test_update` in two of its three rows

## Part B

Against the predecessor's patch, applied to ef2d33dd4: the count and its tests are gone, `_seeds` is lifted out unchanged, nothing else. The Lead's comparison on fresh seeds (91000000 on, 4000 pages, with and without keep_mine): 8000 runs, 612 stops, 0 differ; its first side is the predecessor's file, sha256 equal. The spec's "Shown" already says it. Nothing to patch.
Q1 fit. Q2 fit. Q3 fit. Q4 fit. Tests (Q5) fit -- the dropped `COUNTED` rows checked a count that is gone; probe: none -- no new behaviour. DUPLICATION (Q6) none found: `_seeds`, `_waiting`, the clone ratchet. CODE QUALITY (Q7) fit -- `_keys` 20 and `_seeds` 17 by CI's list, the row green on that commit. Q8 fit. Q9 fit, no ratchet raised. Q10, Q11 fit. Q12 fit

## Part A, questions

Q1 blocker -- 1, 2. Q2 fit_with_fixes -- 5
Q3 fit -- `start_project.main` is called as its command is, `release_manifest.mark_exec` reused. Q4 fit_with_fixes -- 5, 6
Tests (Q5): fit_with_fixes -- 3, 4. No row twice. Net lines of the branch over main: tests 1232, code 1514; with both patches 1259 and 1496
DUPLICATION (Q6): fit_with_fixes -- 6; the clone ratchet passes
CODE QUALITY (Q7): fit_with_fixes -- 6; no function over 60 lines
Q8 fit. Q9 fit, no ratchet raised. Q10, Q11 fit -- no `factory/` file, no role's judgment moved. Q12 fit
The commits' `docs: none` holds: the page is N6's. The builder's `similar:` and `friction:` lines were not handed over: not checked.

**The spec's sentences that follow patch 1.** Section 2, The writer, the last sentence: "The next run finds the paths dirty and refuses; it cannot know whose they are, so its one command loses nothing: `git stash push --all -- <the paths, hidden ones left out>`, and `git stash pop` brings them back." Same place, the undo: "`git restore --source=HEAD --staged --worktree -- <the paths HEAD has>`, and for the new paths and each `<name>.forge-new` `git rm --cached`, then `git clean -f -x`". Section 8, the executable bit: strike "so its undo is of the work tree alone".
replacement texts: patches 1 and 2 and the sentences, re-read; the code run on a changed, staged, untracked, ignored and hidden path, a `$` root, a linked worktree, a submodule, a repository with no commit, a killed start; not re-read: none

## Trail

- Read: install.py, page_merge.py, test_install.py, start_project.py, release_manifest.py, the earlier verdict whole; spec sections 1, 2, 5 to 10, 12; parts of project.py, words.py, ratchets.py, size_ratchet.py, journal.py; the red CI log.
- Control, clean clone at 68b01c003: test_install 83 passed in 51.99 s.
- `mutate_once.py`, three: `if start and code != 2:` to `if start:` -> `outcome: survived`; `read_back` to `return True` -> `outcome: survived`; the read before the write to `if False:` -> `outcome: killed`. Tree clean after. That the new rows catch the two survivors is by trace: three runs are the cap.
- By hand: a release built by `forge_build.py` and a second one made from it; install, commit, update, cut at a held file, undo, finish; then the same on the patched code in `q $x Проект`.
- Patch 1: 85 passed in 84 s; after it only its line count in `mechanisms.json` changed. Patches 1 and 2 together, after the last edit: 85 passed in 66 s; lint, vulture, clone, size exit 0. `crap` not run here.
- Both apply to a fresh clone of 68b01c003, 2 after 1. ph3 untouched: status empty, head the same.
- Not judged: Linux and macOS, long paths switched on.

## Patch 1

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index fdad8e5c0..5564c7c0e 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -89,7 +89,7 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "256 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "765 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "767 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "316 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index 2145a5ad6..dc4fd5f35 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -214,7 +214,7 @@ def write(project, new, *more):
 
 
 def pair(tmp_path, tool=GREEN):
-    project, new = str(tmp_path / "p [a] ж"), str(tmp_path / "n")  # edge: a space, Cyrillic and a [ in the path
+    project, new = str(tmp_path / "p [a] ж $x"), str(tmp_path / "n")  # edge: a space, Cyrillic, a [ and a $ in the path
     before = {PAGE: text("a b c"), "AGENTS.md": text("z"), "forge/t": OLD, "forge/gone": OLD, TOOL: GREEN, HOOK: OLD}
     installed(project, before, lines=(PAGE, "AGENTS.md"), bits=(HOOK,))
     release(new, {PAGE: text("a b d"), "AGENTS.md": text("z"), "forge/t": NEW, "forge/sub/new": NEW, TOOL: tool, HOOK: NEW},
@@ -232,7 +232,7 @@ def test_write(tmp_path):
     put(project, "AGENTS.md", b"\xff\n")  # the project's own, the release leaves it: no line of it can be counted
     commit(project)
     code, out = write(project, new)
-    assert code == 0 and "written and checked" in out and "to stage: git add -A -- " in out, out
+    assert code == 0 and "written and checked" in out and "add -A -- " in out, out
     assert "not judged: tests" in out and "end every session" in out and "staged already: 1 files" in out, out
     assert "rule lines of the pages: 1 came, 0 are yours, 0 wait; not counted: AGENTS.md\n" in out, out
     got = work(project)
@@ -242,6 +242,7 @@ def test_write(tmp_path):
     before = tree(project)
     code, out = run(project, new)
     assert code == 0 and "the same version, nothing changed" in out and tree(project) == before, out
+    os.chmod(os.path.join(project, HOOK), 0o644)
     git(project, "update-index", "--chmod=-x", HOOK)  # only the right to run is left to do
     git(project, "commit", "-q", "-m", "c")
     code, out = write(project, new)
@@ -272,21 +273,26 @@ def test_cut_write(tmp_path, monkeypatch, call, at):
     assert code == 1 and "not finished: " in out and ": Permission denied; written: " in out, out
     assert work(project)[rm.MANIFEST] == before[rm.MANIFEST]  # the manifest last: the old one stands
     code, again = run(project, new)
-    assert code == 1 and "after a run that was cut: git -C" in again, again
+    assert code == 1 and "stash push" in again, again
+    assert "git -C '" in out and 'git -C "' not in out + again  # a shell would read the $x of the root's name
     undone(project, [line.strip() for line in out.splitlines() if line.startswith("  git -C")])
     assert work(project) == before and write(project, new)[0] == 0
 
 
-# expected from: section 5, Start, and section 8: a run cut after the manifest, before the end of the start
-@pytest.mark.parametrize("door", ["half-way", "next-run"])
-def test_cut_start(tmp_path, monkeypatch, door):
+def fresh_start(tmp_path):
     project, new = str(tmp_path / "p"), str(tmp_path / "n")
     git(str(tmp_path), "init", "-q", "-b", "main", "p")
     git(project, "config", "core.autocrlf", "false")
     put(project, "own.txt", OLD)
     commit(project)
     release(new, {TOOL: GREEN, HOOK: OLD}, bits=(HOOK,))
-    args = ("--session", "s1", "--chat-language", "en", "--product", "Bread")
+    return project, new, ("--session", "s1", "--chat-language", "en", "--product", "Bread")
+
+
+# expected from: section 5, Start, and section 8: a run cut after the manifest, before the end of the start
+@pytest.mark.parametrize("door", ["half-way", "next-run"])
+def test_cut_start(tmp_path, monkeypatch, door):
+    project, new, args = fresh_start(tmp_path)
 
     def full(*_):
         raise OSError(28, "No space left on device")
@@ -297,15 +303,35 @@ def test_cut_start(tmp_path, monkeypatch, door):
     assert code == 1 and "not finished: the start" in out, out
     if door == "half-way":
         commands = [line.strip() for line in out.splitlines() if line.startswith("  git -C")]
-    else:  # a killed run prints nothing: the next one names the undo
-        refused = run(project, new, *args)[1]
-        commands = refused.split("after a run that was cut: ")[1].splitlines()[0].split(" and then ")
+    else:  # a killed run prints nothing: the next one names what puts its files aside
+        commands = [run(project, new, *args)[1].split("brings it back: ")[1].splitlines()[0]]
     undone(project, commands)
     assert work(project) == {"own.txt": OLD} and not mode(project, HOOK)
     code, out = write(project, new, *args)
     assert code == 0 and "started in " in out and "written and checked" in out and mode(project, HOOK) == "100755", out
 
 
+# expected from: U1: a start that refuses has written nothing, the file it met is the person's
+def test_start_refused_late(tmp_path, monkeypatch):
+    project, new, args = fresh_start(tmp_path)
+    real = install.write_rows
+    monkeypatch.setattr(install, "write_rows", lambda root, rows: (real(root, rows), put(root, "forge/BOOT.md", MINE))[0])
+    code, out = write(project, new, *args)
+    assert code == 1 and "not finished: the start" in out and "clean -f" in out and '"forge/BOOT.md"' not in out, out
+
+
+# expected from: U1: the command a refusal prints loses no byte of the person's, a cut run's files or not
+def test_refusal_loses_nothing(tmp_path):
+    project, new = pair(tmp_path)
+    put(project, ".git/info/exclude", b"forge/sub/\n")
+    for path in (PAGE, "forge/sub/new", "forge/t.forge-new"):  # changed, ignored, untracked
+        put(project, path, MINE)
+    before = work(project)
+    undone(project, [run(project, new)[1].split("brings it back: ")[1].splitlines()[0]])
+    git(project, "stash", "pop", "-q")
+    assert work(project) == before
+
+
 # expected from: section 8, a file changed between the plan and its own write; U1: the undo names nothing of another
 def test_changed_under_the_run(tmp_path, monkeypatch):
     project, new = pair(tmp_path)
@@ -316,10 +342,14 @@ def test_changed_under_the_run(tmp_path, monkeypatch):
     assert "forge/sub/new\"" not in out and work(project)["forge/sub/new"] == MINE, out
 
 
-def test_red_check(tmp_path):
-    project, new = pair(tmp_path, RED)  # expected from: section 2, the closing check (b): a red one is exit 1
+# expected from: section 2, the closing check (a) and (b): bytes that are not the plan's, a red data file
+def test_red_check(tmp_path, monkeypatch):
+    project, new = pair(tmp_path, RED)
+    real = install.mark
+    monkeypatch.setattr(install, "mark", lambda root, *more: (real(root, *more), put(root, "forge/t", MINE)))
     code, out = write(project, new)
     assert code == 1 and "the data file is red" in out and "written and checked" not in out and "restore --source=HEAD" in out, out
+    assert "not read back as written: forge/t\n" in out, out
 
 
 # expected from: section 7, The ceiling: the byte rows are measured on the texts that would be written
diff --git a/forge/tools/install.py b/forge/tools/install.py
index ac30316d5..f559af6da 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -524,7 +524,7 @@ def dirty_faults(root, paths):
     status = git_names(root, ["--no-optional-locks", "status", "--porcelain", "-z", "--no-renames", "--untracked-files=no"])
     changed = {line[3:] for line in status}
     modes = dict(line.split("\t", 1)[::-1] for line in git_names(root, ["ls-files", "-v", "-s", "-z"]))  # {path: tag, mode, blob, stage}
-    tracked = set(modes)
+    tracked, hidden = set(modes), {path for path, said in modes.items() if said[0] != "H"}
     born = journal.git_text(root, ["rev-parse", "-q", "--verify", "HEAD"])[0] is not None
     delivered = os.path.join(root, release_manifest.DELIVERED)
     paths = set(paths) | {p for p in changed if p.startswith(release_manifest.DELIVERED)}
@@ -533,33 +533,37 @@ def dirty_faults(root, paths):
     for path in sorted(paths):
         full = os.path.join(root, path)
         there = os.path.isfile(full) or os.path.islink(full)
-        if path in changed or there != (path in tracked) or not born and there or modes.get(path, "H")[0] != "H":
+        if path in changed or there != (path in tracked) or not born and there or path in hidden:
             dirty.append(path)
         if os.path.lexists(full + ".forge-new"):
             dirty.append(path + ".forge-new")
-    return ([dirty_line(root, dirty, tracked, born)] if dirty else []), modes
+    return ([dirty_line(root, dirty, hidden, born)] if dirty else []), modes
 
 
-def undo(root, held, new, staged=False):
-    """The commands that put the named paths back, to run as printed from any folder. held: HEAD has them; new: it does not;
-    staged: the index may hold them too."""
-    git = 'git -C "%s" --literal-pathspecs' % root.replace(os.sep, "/")
-    held, new = (" ".join('"%s"' % path for path in paths) for paths in (held, new))
-    found = ["%s restore --source=HEAD%s --worktree -- %s" % (git, " --staged" if staged else "", held)] if held else []
-    if new and staged:
-        found.append("%s rm -q -f --cached --ignore-unmatch -- %s" % (git, new))
-    return found + (["%s clean -f -q -x -- %s" % (git, new)] if new else [])
+def command(root, act, paths):
+    """One git command on the named paths, to run as printed from any folder. In double quotes a shell would read a $ of the
+    root's name, and the command would land in another folder."""
+    quote = "'" if re.search(r'[$`"!]', root) else '"'
+    return "git -C %s%s%s --literal-pathspecs %s -- %s" % (quote, root.replace(os.sep, "/"), quote, act, " ".join('"%s"' % p for p in paths))
 
 
-def dirty_line(root, dirty, tracked, born):
-    """The one refusal of every unclean path, with the door and the undo of a cut run."""
+def undo(root, held, new):
+    """The commands that put back what this run alone wrote. held: HEAD has these paths; new: it does not."""
+    return ([command(root, "restore --source=HEAD --staged --worktree", held)] if held else []) + (
+        [command(root, "rm -q -f --cached --ignore-unmatch", new), command(root, "clean -f -q -x", new)] if new else [])
+
+
+def dirty_line(root, dirty, hidden, born):
+    """The one refusal of every unclean path. Whose they are is not known, a cut run's or the person's, so its command loses
+    nothing: the stash keeps every byte, untracked and ignored files too. It does not see the hidden ones."""
     if not born:
         return ("the repository has no commit and these stand: %s; door: make the first commit of your files"
                 % ", ".join(dirty))
-    commands = undo(root, [p for p in dirty if p in tracked], [p for p in dirty if p not in tracked], True)
-    return ("changed, staged, hidden from git, untracked or ignored: %s; door: commit what is yours or move it aside (hidden: git "
-            "update-index --no-assume-unchanged, then --no-skip-worktree; a shorter path); after a run that was cut: %s"
-            % (", ".join(dirty), " and then ".join(commands)))
+    seen = [path for path in dirty if path not in hidden]
+    return ("changed, staged, hidden from git, untracked or ignored: %s; door: commit what is yours (hidden: git update-index "
+            "--no-assume-unchanged, then --no-skip-worktree; too long: a shorter path)%s" % (", ".join(dirty), (
+                ", or put all of it aside, as after a run that was cut; git stash pop brings it back: %s"
+                % command(root, "stash push -q --all", seen)) if seen else ""))
 
 
 def place_faults(proj, release, rows):
@@ -779,7 +783,7 @@ def mark(root, release, rows):
         return
     why = release_manifest.mark_exec(root, paths)
     if why:
-        print('before the commit: git add --chmod=+x -- %s (refused: %s)' % (" ".join('"%s"' % p for p in paths), " ".join(why.split())))
+        print("before the commit: %s (refused: %s)" % (command(root, "add --chmod=+x", paths), " ".join(why.split())))
         return
     staged = journal.git_text(root, ["diff", "--cached", "--name-only", "-z", "--", *paths])[0]
     if staged:
@@ -795,7 +799,7 @@ def read_back(root, row):
 
 def project_check(root):
     """"" when the project's new copy of project.py is green on it, else what it said."""
-    env = dict({k: v for k, v in os.environ.items() if not k.startswith("GIT_")}, PYTHONIOENCODING="utf-8")
+    env = dict(os.environ, PYTHONIOENCODING="utf-8")  # GIT_* is taken out by its one git runner
     call = [sys.executable, "-B", os.path.join(root, "forge/tools/project.py"), "check", "--root", root]
     try:
         r = subprocess.run(call, capture_output=True, text=True, encoding="utf-8", errors="replace", timeout=120, env=env)
@@ -816,13 +820,13 @@ def write_out(root, release, rows, said, start):
     if start and code != 2:  # 2: the start refused and wrote nothing
         new += start[0]
     if code:
-        return stopped(["not finished: the start; %s" % count], undo(root, held, new, True))
+        return stopped(["not finished: the start; %s" % count], undo(root, held, new))
     mark(root, release, rows)
     red = ["not read back as written: %s" % row.path for row in written if not read_back(root, row)]
     said_red = project_check(root)
     red += ["project.py check of the new copy is red: %s" % said_red] if said_red else []
     if red:
-        return stopped(red, undo(root, held, new, True))
+        return stopped(red, undo(root, held, new))
     print("written and checked; %s" % count)
     print(rule_lines(release, rows, said))
     closing(root, [row.path for row in written] + (start[0] if start else []))
@@ -855,7 +859,7 @@ def closing(root, paths):
     print("not judged: tests, CI rows, your own tools; run python -B forge/tools/ci.py --local")
     tops = sorted({path.split("/")[0] for path in paths})
     if tops:
-        print("to stage: git add -A -- %s" % " ".join('"%s"' % name for name in tops))
+        print("to stage, with whatever else is changed there: %s" % command(root, "add -A", tops))
     if journal.git_text(root, ["symbolic-ref", "-q", "HEAD"], ok=(0, 1))[0] == "":
         print("the head is detached: make a branch before the commit")
     print("end every session that is open in this project and start a new one: an open session keeps the rules it has read, "
```

## Patch 2, after patch 1, if the Lead takes 7

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 5564c7c0e..63ce071c8 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -89,7 +89,7 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "256 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "767 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "747 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "316 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index dc4fd5f35..12d90596c 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -229,12 +229,9 @@ def mode(root, path):
 # expected from: section 2, the writer and the closing check; section 8, the executable bit and a second run
 def test_write(tmp_path):
     project, new = pair(tmp_path)
-    put(project, "AGENTS.md", b"\xff\n")  # the project's own, the release leaves it: no line of it can be counted
-    commit(project)
     code, out = write(project, new)
     assert code == 0 and "written and checked" in out and "add -A -- " in out, out
     assert "not judged: tests" in out and "end every session" in out and "staged already: 1 files" in out, out
-    assert "rule lines of the pages: 1 came, 0 are yours, 0 wait; not counted: AGENTS.md\n" in out, out
     got = work(project)
     assert (got[PAGE], got["forge/t"], got["forge/sub/new"], got[rm.kept_name(PAGE)]) == (text("a b d"), NEW, NEW, text("a b d"))
     assert "forge/gone" not in got and got[rm.MANIFEST] == work(new)[rm.MANIFEST] and mode(project, HOOK) == "100755"
diff --git a/forge/tools/install.py b/forge/tools/install.py
index f559af6da..5b05eb3f1 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -722,7 +722,7 @@ def plan(args, release, proj):
     code = plan_code(release, args.keep_mine, said, rows, start)
     lines.append("let the sessions open here finish first")
     if args.write == code:
-        return lines, 0, (rows, said, start)
+        return lines, 0, (rows, start)
     if args.write is None:
         return lines + ["to write it: run again with --write %s" % code, "plan code: %s" % code], 0, None
     return lines + ["the plan is not the one of the code given, nothing is written; door: read this plan, run again with its code",
@@ -808,7 +808,7 @@ def project_check(root):
     return "" if r.returncode == 0 else (r.stdout + r.stderr).strip() or "exit %d" % r.returncode
 
 
-def write_out(root, release, rows, said, start):
+def write_out(root, release, rows, start):
     """Write the plan, start the project where it has no data file, check what stands; the exit."""
     written, left, why = write_rows(root, rows)
     held = [row.path for row in written if row.before is not None]
@@ -828,32 +828,10 @@ def write_out(root, release, rows, said, start):
     if red:
         return stopped(red, undo(root, held, new))
     print("written and checked; %s" % count)
-    print(rule_lines(release, rows, said))
     closing(root, [row.path for row in written] + (start[0] if start else []))
     return 0
 
 
-def rule_lines(release, rows, said):
-    """One line of counts over every page compared by lines, a page the project deleted left out."""
-    by_path = {row.path: row for row in rows}
-    total, unread = [0, 0, 0], []
-    for page in release.doc["files"]:
-        path = page["path"]
-        row = by_path.get(path)
-        if not page.get("by") or path in page_merge.JSON_PAGES or row is None or row.act == "absent":
-            continue
-        mine = row.before or b""
-        kept = by_path.get(release_manifest.kept_name(path))
-        base = kept.before if kept and kept.before is not None else mine
-        clashes = said.pages[path][3].clashes if path in said.pages else []
-        try:
-            total = [a + b for a, b in zip(total, page_merge.counts(mine, base, release.files[path], clashes))]
-        except page_merge.Cannot:  # a page of the project's own that is no text: named, never counted as nothing
-            unread.append(path)
-    line = "rule lines of the pages: %d came, %d are yours, %d wait" % tuple(total)
-    return line + ("; not counted: %s" % ", ".join(unread) if unread else "")
-
-
 def closing(root, paths):
     """What a written and checked run leaves to the person."""
     print("not judged: tests, CI rows, your own tools; run python -B forge/tools/ci.py --local")
```
