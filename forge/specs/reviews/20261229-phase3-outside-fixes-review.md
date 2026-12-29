fit_with_fixes
failure_class: capability

t-11512ZSB, critic of w/t-11508ZSB at 0687175d9 (cut from 01f139289). Fixes: 6, none blocks the merge; 1 to 5 belong in this round, 6 is the Lead's choice and is cheap only before 1.0.0. Every ready patch stands at the end.

## Items

| finding of the outside review | verdict |
|---|---|
| I1 a rule gone into a file the project keeps | fit_with_fixes -- mended for a page replaced whole or gone; the line is also printed where the project's file holds the rule already (fix 3) |
| I2, B2 links on the start's way | fit_with_fixes -- mended for every target, installer and start alone; `logs` and `logs/journal`, which the start makes too, are not looked at (fix 2) |
| I3, B1 the undo names what the run did not make | fit -- 22 stops tried, below |
| I4 a part's key over the project's own file | fit_with_fixes -- refused before the write; one case gets a door that leads nowhere (fix 1) |
| I5 own workflow, changed template | fit -- 12 plans, no crash |
| I6 budget table of a wrong shape | fit -- refused with a door; sound tables pass |
| I8, J6, B6 quoting | fit -- 12 names, sh and Windows PowerShell |
| I8, J7, B7 the page on hooks | fit_with_fixes -- `install.md` and the plan are right; two pages and one printed line still promise more (fix 4) |
| B7 "shows the difference every time" | fit -- the sentence matches F5 and F7 |
| J1, B3 broken settings file in the release | fit -- the build refuses, exit 1 |
| J2 `"hooks": false` in a group | fit -- refused by the one shared reader; absent and null stay legal |
| J3 the digest leaves out the part | fit -- as marked; the row's word `by` is still outside (fix 6) |
| J8 the proof and an ignored file | fit -- read; not run by me, the builder's mutant went red |

## Findings

1. `forge/tools/install.py::stayed`, `key_faults`. Blocks: no. Surface: a row that stays behind. Input: 1.0.0 has `forge/a` in the core, the project edited it, 1.1.0 has it in part `api`, whose key names it; `--part api`. Output: exit 1, "which stays yours ... door: move your file aside, commit, run again". Done as told, the same refusal comes again, now about a file that is not there: `stayed` keeps the old row's part. If the project already has the part, no update is possible until the person restores a delivered text. A file of the part itself, edited or deleted, passes. Fix 1 gives the row the release's part.
2. `forge/tools/start_project.py::judge`, `install.py::place_faults`. Blocks: no. Surface: `FOLDERS`, made beside the targets. (a) `logs` a junction out of the project: plan code given, and a start alone exits 0 and makes the folder `journal` outside. (b) `logs` a committed file: plan code given, all files written, then "not finished: the start", and the person must undo. Spec section 8 refuses both. (b) was so on main too. Fix 2 refuses both before the write. New: a project whose `logs` is a link on purpose is refused, as the spec's row says.
3. `install.py::moved_notes`. Blocks: no. Input: page `a b c`, tool `b x`, the project's tool `b x mine`; the release drops `b` from the page and has `b y` in the tool. Output: "leaves CLAUDE.md; ... put it there by hand if you want it: b", though `b` stands there and nothing moved. Fix 3 leaves such lines out.
4. `forge/docs/checks.md`: "hooks you kept in `.git/hooks` then stop running" is false: `session_start.py::set_hooks_path` leaves the setting unset there. `forge/docs/session.md` and the start's closing line leave the same condition out. Blocks: no. Fix 4.
5. Tests. Blocks: no. Two mutants survive, below: the start's targets in `place_faults` and the main checkout in `_forge_folder` have no row. `test_hook_folder[None-False]` goes red on a machine with a global `core.hooksPath` (run with an own HOME: 1 failed, 4 passed), since `git_text` drops the `GIT_*` isolation. Rows are in fixes 2 and 5.
6. `release_manifest.py::digest_of`. Blocks: no; the Lead decides. Two releases of one version, one with `CLAUDE.md` outside `lines`, have one digest: the installer gives a plan code instead of "one version is one release". `gives` and `keys` of a part stay outside also after fix 6.

## Edges of the dispatch

1. Table above.
2. Own and untouched workflow, `ci.yml` and `forge-ci.yml`, template changed, unchanged, gone: 12 plans, exit 0.
3. 11 targets, each met by another's file and cut half-written by this run: the undo left the other's file in all 11, removed the half-written one in all 11, and no file from before was lost. Condition: the exclusive create finds the other's file.
4. Junctions at `.github`, `.github/workflows`, `forge`, `forge/project`: refused by both, nothing outside. `logs`: finding 2. Linux by reading: `realpath` against the joined path answers a symlink alike.
5. Sound tables (`rows` empty, no ceiling, `uses`, `limit` with floor or ceiling, `stage_start_load` null, extra key) pass. What is newly refused, CI refuses too (`size_ratchet.check_rows`). The real release installs with no part and with both.
6. One function, three callers (`forge_build.build`, its proof, `install.release_of`); the start computes none. A project made by a build of 01f139289 against this one: exit 1, "the project has another release of the version 1.0.0-alpha.1 ... door: take the release again". Clear enough: no release is published.
7. Relative, absolute, with `~`, with `%(prefix)`, empty, set globally (own HOME, because `git_text` drops `GIT_CONFIG_GLOBAL`), and from a linked worktree: right. A value git cannot expand (`~nobody/h`) says nothing, as on main.
8. Names with spaces, `'`, `$HOME`, `&`, `;`, a backtick, `!`, `%`, brackets, Cyrillic, a leading `'`: `git -C` and `git diff --no-index` each reached the right place in sh and PowerShell 5. `pwsh` is not on this machine.
9. New refusals against 01f139289: malformed budget rows; a start target committed and then deleted on the disk; `.GitHub` beside `.github`. All follow the spec; no sound project was found to break.

## Standing questions

- Q1 spec fit: fit_with_fixes -- findings 1, 2.
- Q2 silent points: fit -- each new unknown is refused, none passes.
- Q3 seams: fit -- `link_faults` and `folders_of` moved, no second copy left; both callers follow.
- Q4 class: fit_with_fixes -- findings 2, 4, 6.
- Q5 tests: fit_with_fixes -- finding 5. 89 test lines for 130 code lines added. Weakest rows, if room is needed: `budgets-2` (`5`) and `budgets-3` (`"x"`), the same branch as `[1]`.
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `link_faults|folders_of|digest_of|hook_entries|check_rows` over forge/tools, hooks, tests, one definition each.
- Q7 CODE QUALITY: none found: no new function near 60 lines or 3 levels, no dead branch.
- Q8 hygiene: fit -- the 12 files hold no CR.
- Q9 ratchets: no baseline row raised. No CI run exists: the branch has no pull request (`gh pr list` empty). Ratchets and `crap` are not judged; they need that run before the merge.
- Q10 frame: n/a -- nothing of factory/. VARIETY: an unknown hooks folder is shown, not blocked.
- Q11 judgment in code: none -- shapes, joins and presence only.
- Q12 one road: fit -- axis 1 walked: installer and start share `link_faults`, build and installer share `digest_of` and `page_merge.hooks`.

class completeness: axis 1 (installer, start alone, release build), plus link kinds, table shapes, settings scopes, shells, pages with the same promise; left over: findings 2, 4, 6, each with a patch.
builder's lines: `similar:` holds; `friction:` n/a holds.
replacement texts: 1 2 3 4 5 6 re-read; not re-read: none. Each applies alone on 0687175d9, and all six in order. Run on the fixed tree: finding 1's input through the write, a second run and the file deleted; links at six places; a file at three folders' places; finding 3's input, and a rule truly gone, still named; finding 6's input, refused.

## Probes

`mutate_once.py --root <own clone>`, control green first (28 passed, 1 skipped: the rows the diff adds and a few near them).
- `place_faults` without `*started` / `test_linked_workflows`: survived.
- `_forge_folder` with `tops = [root]` / `test_hook_folder`: survived.
- `write` not naming its half-written file / `test_start_names_its_own`: killed (`[True]`, an assertion).
The new rows of fixes 2 and 5 aim at the two survivors; they were not run against the mutants (three runs are the cap).

## Trail

Read whole: the diff, the outside review, the report, `install.py`, `start_project.py`; the spec's sections 1 to 8; the touched parts of the other tools, `session_start.py`, `install.md`, `checks.md`, `session.md`.
Ran, in clones: releases built from both commits; own probe scripts on invented projects. Last run, all six fixes in: `118 passed, 181 deselected in 128.70s` (all of test_start_project.py and the touched and neighbouring rows of the other three files). Not run: the four files whole, `forge_build.py prove`, Linux.

## Ready patches

Fix 1: the part of a row that stays behind

```diff
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index 7c611b1fb..682afb9ee 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -599,6 +599,9 @@ REFUSED = [  # (act, exit, what the output says)
     ("part-over-own-file", both(lambda w: release(w["n"], {"forge/a": NEW}, "1.1.0", api=("forge/a",), keys={"calibration_tool": "forge/a"}),
                                 committed("forge/a", MINE), lambda w: w["args"].extend(["--part", "api"])), 1,
      "part api: its key calibration_tool names forge/a, which stays yours"),
+    # the release moved the edited file into the part: its row goes along, so the key has its file
+    ("part-takes-edited-file", both(lambda w: release(w["n"], {"forge/t": NEW}, "1.1.0", api=("forge/t",), keys={"calibration_tool": "forge/t"}),
+                                    committed("forge/t", MINE), lambda w: w["args"].extend(["--part", "api"])), 0, "plan code"),
     # dispatch edge 6 and the battery of a record file: the budget table as the project may leave it
     *(("budgets-%d" % at, committed("forge/budgets.json", raw), 1, said) for at, (raw, said) in enumerate([
         (b"[]", "must hold"), (b"[1]", "must hold"), (b"5", "must hold"), (b'"x"', "must hold"), (b"{}", "must hold"),
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 9929805ad..561512f7d 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -191,10 +191,11 @@ def head_of(raw):
 
 
 def stayed(old, new, since):
-    """The row of a file that did not take the release's bytes: the old delivered text, or the new one where it is the same."""
+    """The row of a file that did not take the release's bytes: the old delivered text, or the new one where it is the same.
+    The part is the release's: a key of a part names a file of that part."""
     if old["sha256"] == new["sha256"]:
         return {key: value for key, value in new.items() if key != "by" or "by" in old}
-    return dict(old, **{"from": old.get("from") or since})
+    return dict(old, part=new["part"], **{"from": old.get("from") or since})
 
 
 def verdict(old, new, mine, theirs):
```

Fix 2: the folders of the start

```diff
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index 682afb9ee..05c352626 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -431,16 +431,17 @@ def test_notes_of_what_stays(tmp_path):
     assert "leaves CLAUDE.md; the release has it in forge/t, which stays yours: put it there by hand if you want it: b\n" in out, out
 
 
-# expected from: dispatch edge 3: a folder of the workflow that is a link out, refused by the installer and by a start alone
-def test_linked_workflows(tmp_path, capsys):
+# expected from: dispatch edge 3: a folder of the start that is a link out, refused by the installer and by a start alone
+@pytest.mark.parametrize("folder", [".github/workflows", "logs"])
+def test_linked_folder(tmp_path, capsys, folder):
     project, new, args = fresh_start(tmp_path)
     away = tmp_path / "away"
     away.mkdir()
-    os.mkdir(os.path.join(project, ".github"))
-    link(str(away), os.path.join(project, ".github", "workflows"))
+    os.makedirs(os.path.dirname(os.path.join(project, folder)), exist_ok=True)
+    link(str(away), os.path.join(project, folder))
     code, out = run(project, new, *args)
-    assert code == 1 and out.count(".github/workflows is a link") == 1 and "plan code" not in out, out
-    assert start_project.main(["--root", project, *args]) == 2 and ".github/workflows is a link" in capsys.readouterr().out
+    assert code == 1 and out.count(folder + " is a link") == 1 and "plan code" not in out, out
+    assert start_project.main(["--root", project, *args]) == 2 and folder + " is a link" in capsys.readouterr().out
     assert not os.listdir(away) and not os.path.exists(os.path.join(project, "forge"))
 
 
@@ -544,6 +545,7 @@ def git_env(w):
     git(w["p"], "config", "status.showUntrackedFiles", "no")
 
 
+START = ["--session", "s", "--chat-language", "en", "--product", "Bread"]
 REFUSED = [  # (act, exit, what the output says)
     ("release-absent", edit("n", "forge/t", None), 2, "release: forge/t is absent; door: take the release again"),
     ("release-edited", edit("n", "forge/t", MINE), 2, "forge/t is not the released file"),
@@ -594,6 +596,8 @@ REFUSED = [  # (act, exit, what the output says)
     ("all-together", both(committed(rm.kept_name(PAGE), MINE), edit("p", "forge/t", MINE)), 1, "  - the kept text"),
     ("inherited-git-and-config", git_env, 0, "plan code"),
     ("old-kit", both(fresh, committed("tools/install_parity.py", OLD)), 1, "the kit v0.9.0 is here"),
+    ("start-folder-is-a-file", both(fresh, committed("logs", MINE), lambda w: w["args"].extend(START)), 1, "logs is a file where a folder goes"),
+    ("start-folder-case", both(fresh, committed(".GitHub/x", MINE), lambda w: w["args"].extend(START)), 1, ".GitHub and .github are one name but for case"),
     ("flag-twice", lambda w: w["args"].extend(["--keep-mine", "--keep-mine"]), 0, "plan code"),
     # dispatch edge 5: the part's key would name a file the manifest cannot hold
     ("part-over-own-file", both(lambda w: release(w["n"], {"forge/a": NEW}, "1.1.0", api=("forge/a",), keys={"calibration_tool": "forge/a"}),
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 561512f7d..ada347b61 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -630,7 +630,7 @@ def place_faults(proj, release, rows, started=()):
     started: the files the start will make."""
     paths = {project.REL, *started} | {row.path for row in rows if row.act != "yours" or not row.path.startswith(".github/")}
     dirty, modes = dirty_faults(proj.root, paths)
-    found = start_project.link_faults(proj.root, paths) + case_faults(proj.root, paths, modes) + dirty
+    found = start_project.link_faults(proj.root, paths, start_project.FOLDERS if started else ()) + case_faults(proj.root, paths, modes) + dirty
     writes = sorted([*started, *(row.path for row in rows if row.act in ("new", "replace", "join"))])
     ignored = journal.git_text(proj.root, ["-c", "core.quotePath=false", "check-ignore", "--no-index", "--", *writes],
                                ok=(0, 1))[0] if writes else ""
diff --git a/forge/tools/start_project.py b/forge/tools/start_project.py
index 824a7813b..9c1420f61 100644
--- a/forge/tools/start_project.py
+++ b/forge/tools/start_project.py
@@ -164,9 +164,10 @@ def folders_of(paths):
     return {path[:at] for path in paths for at, char in enumerate(path) if char == "/"}
 
 
-def link_faults(root, paths, shapes=True):
-    """A link on the way; with shapes, a folder where a file goes and a file where a folder goes."""
-    found, top, folders = {}, os.path.realpath(root), folders_of(paths)
+def link_faults(root, paths, made=(), shapes=True):
+    """A link on the way; with shapes, a folder where a file goes and a file where a folder goes. made: folders the run makes
+    besides those of the paths."""
+    found, top, folders = {}, os.path.realpath(root), folders_of([*paths, *(folder + "/" for folder in made)])
     for step in sorted(folders | paths):
         full = os.path.join(root, step)
         if not os.path.lexists(full) or any(step.startswith(bad + "/") for bad in found):
@@ -239,7 +240,7 @@ def judge(a, root):
     keys, lines, broken = parts_of(root)
     targets = targets_of(root, a.origin, workflow)
     found = {"targets": targets, "workflow": workflow, "keys": keys, "lines": lines}
-    linked = link_faults(root, set(targets), shapes=False)  # the rest is the look's and the writer's to say
+    linked = link_faults(root, set(targets), FOLDERS, shapes=False)  # the rest is the look's and the writer's to say
     return session, problems + [p for p in (root_problem(root), look_problem(root, targets), lost, broken) if p] + linked, found
 
 
```

Fix 3: a rule the project's file holds already

```diff
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index 05c352626..e2adf2d5c 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -421,13 +421,14 @@ def test_order():  # expected from: section 6, a number before a word, a marked
 # expected from: dispatch edges 1 and 2: the project's own workflow and a changed template; a rule gone into a file that stays
 def test_notes_of_what_stays(tmp_path):
     project, new = str(tmp_path / "p"), str(tmp_path / "n")
-    installed(project, {PAGE: text("a b c"), "forge/t": OLD, install.SHIPPED_CI: OLD})
-    put(project, "forge/t", MINE)
+    installed(project, {PAGE: text("a b c e"), "forge/t": OLD, install.SHIPPED_CI: OLD})
+    put(project, "forge/t", text("mine e"))
     put(project, start_project.WORKFLOW, MINE)
     commit(project)
-    release(new, {PAGE: text("a c"), "forge/t": text("b"), install.SHIPPED_CI: NEW}, "1.1.0")
+    release(new, {PAGE: text("a c"), "forge/t": text("b e"), install.SHIPPED_CI: NEW}, "1.1.0")
     code, out = run(project, new)
     assert code == 0 and "the shipped workflow changed, %s is yours" % start_project.WORKFLOW in out, out
+    assert out.count("leaves CLAUDE.md") == 1, out  # not e: the project's file holds it
     assert "leaves CLAUDE.md; the release has it in forge/t, which stays yours: put it there by hand if you want it: b\n" in out, out
 
 
diff --git a/forge/tools/install.py b/forge/tools/install.py
index ada347b61..045139418 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -424,6 +424,12 @@ def normal(raw):
     return {" ".join(rule_cuts.norm(line)).casefold(): line.strip() for line in lines if rule_cuts.norm(line)}
 
 
+def lacking(theirs, mine):
+    """normal() of the release's text without the lines the project's file holds already."""
+    held = normal(mine or b"")
+    return {key: line for key, line in normal(theirs).items() if key not in held}
+
+
 def leaves(path, page, gone, stays):
     """The lines gone from a page that a file the project keeps would have had. page: its {normal form: line}."""
     return ["leaves %s; the release has it in %s, which stays yours: put it there by hand if you want it: %s"
@@ -446,9 +452,9 @@ def moved_notes(release, rows, said):
     acts = {row.path: row.act for row in rows}
     pages = {row["path"]: normal(release.files[row["path"]]) for row in release.doc["files"] if row.get("by")
              and row["path"] not in page_merge.JSON_PAGES}
-    stays = {path: normal(release.files[path]) for path, act in acts.items()
-             if act in ("yours", "absent") and path in release.files}  # the workflow's row is not: the release has its template
     befores = {row.path: row.before for row in rows}  # of a page nobody joined: it is the delivered text
+    stays = {path: lacking(release.files[path], befores[path]) for path, act in acts.items()
+             if act in ("yours", "absent") and path in release.files}  # the workflow's row is not: the release has its template
     found = whole_page_leaves(rows, befores, stays)
     for path, (mine, kept, theirs, got) in said.pages.items():
         m, k, t = normal(mine), normal(kept), normal(theirs)
```

Fix 4: the promise on hooks

```diff
diff --git a/forge/docs/checks.md b/forge/docs/checks.md
index dc9b08dbc..e20653ba9 100644
--- a/forge/docs/checks.md
+++ b/forge/docs/checks.md
@@ -42,8 +42,9 @@ The commit hook looks for secrets by `forge/secret-patterns.yaml`. The push hook
 A refusal prints what it found and a line `door:` with the way out.
 
 Git runs these hooks when `core.hooksPath` points at `forge/hooks/git` of your main checkout. The start of a session
-sets it only when it is not set, and hooks you kept in `.git/hooks` then stop running. If your project has set its own
-path, it stays, and the start line says `hooksPath wrong` and that these checks do not run.
+sets it only when it is not set and `.git/hooks` holds no hook of yours. With one there it stays unset, and the start line
+names your hooks. If your project has set its own path, it stays, and the start line says `hooksPath wrong`. In both cases
+these checks run only if your hooks call them.
 
 To see that they run, read the start line, or look for `gates: ok` when you commit. On Linux and macOS git skips a hook
 file that is not executable.
diff --git a/forge/docs/session.md b/forge/docs/session.md
index e9767e1db..1c3687522 100644
--- a/forge/docs/session.md
+++ b/forge/docs/session.md
@@ -49,7 +49,7 @@ The snapshot is named, and its contents are not printed. If no start text appear
 
 At a fresh start (not a resume, clear or compaction) in the main checkout, a linked worktree is removed, and its branch too unless git refuses to delete it, when its branch is `w/<task>`, the journal shows the task launched and then accepted or rejected, local `main` holds the branch's last commit, and git agrees to remove it without force. Uncommitted or untracked files, or a lock, keep it; ignored files are deleted with it. With a broken journal line it is kept. It can also stay until a later start, for example when this start runs out of its time.
 
-The start also points git at the forge's commit and push checks when no hooks path is set (a path you set is left as it is), and sets the merge rule for the work list and owner-word files. If a `memory-archive` folder stands beside the project, or `FORGE_MEMORY` names a folder, it starts a background archiver of session transcripts.
+The start also points git at the forge's commit and push checks when no hooks path is set and `.git/hooks` holds no hook of yours (a path you set is left as it is), and sets the merge rule for the work list and owner-word files. If a `memory-archive` folder stands beside the project, or `FORGE_MEMORY` names a folder, it starts a background archiver of session transcripts.
 
 ## Limits
 
diff --git a/forge/tools/start_project.py b/forge/tools/start_project.py
index 9c1420f61..c5ba0ba92 100644
--- a/forge/tools/start_project.py
+++ b/forge/tools/start_project.py
@@ -303,7 +303,7 @@ def closing(root, a, session, found):
             "then: replace the lines in angle brackets in forge/BOOT.md and the pages of forge/project/",
             *bring,
             "git runs the forge's commit and push checks, the secret check among them, from the first session start on, "
-            "which sets core.hooksPath when it is unset; a commit made before it is not checked",
+            "which sets core.hooksPath when it is unset and .git/hooks holds no hook of yours; a commit made before it is not checked",
             *remote,
             "if the project is on GitHub: make the check all-green required for main in the repository's settings; until then a red run stops no merge",
             "first task: python -B forge/tools/dispatch.py new --session %s ... (python -B forge/tools/dispatch.py form)" % session]
```

Fix 5: rows for the hooks folder

```diff
diff --git a/forge/tests/test_install_joins.py b/forge/tests/test_install_joins.py
index 5ef6be268..9489d85c4 100644
--- a/forge/tests/test_install_joins.py
+++ b/forge/tests/test_install_joins.py
@@ -98,9 +98,20 @@ def test_keys_refused(old, new, set_keys, said):  # expected from: section 5: a
 
 # expected from: dispatch edge 7: a hooks folder of the project's own is named; unset and the forge's folder say nothing
 @pytest.mark.parametrize("value,said", [(None, False), (".githooks", True), ("", True), ("forge/hooks/git", False), ("{}/forge/hooks/git", False)])
-def test_hook_folder(tmp_path, value, said):
+def test_hook_folder(tmp_path, monkeypatch, value, said):
+    for name in ("HOME", "XDG_CONFIG_HOME"):
+        monkeypatch.setenv(name, str(tmp_path))  # a hooks folder set globally on this machine is no part of the row
     subprocess.run(["git", "init", "-q", str(tmp_path)], check=True)
     if value is not None:
         subprocess.run(["git", "-C", str(tmp_path), "config", "core.hooksPath", value.replace("{}", tmp_path.as_posix())], check=True)
     notes = joins.hook_notes(str(tmp_path))
     assert bool(notes) == said and all("core.hooksPath is %s" % value in n and 'forge/hooks/git/pre-commit "$@"' in n for n in notes), notes
+
+
+def test_hook_folder_in_a_linked_worktree(tmp_path):  # expected from: dispatch edge 7: the main checkout's folder is the forge's
+    main, side = tmp_path / "main one", tmp_path / "side"
+    for call in (["init", "-q", str(main)], ["-C", str(main), "-c", "user.name=t", "-c", "user.email=t@t.invalid", "commit", "-q", "--allow-empty", "-m", "c"],
+                 ["-C", str(main), "worktree", "add", "-q", str(side)],
+                 ["-C", str(main), "config", "core.hooksPath", main.as_posix() + "/forge/hooks/git"]):
+        subprocess.run(["git", *call], check=True, capture_output=True)
+    assert joins.hook_notes(str(side)) == []
```

Fix 6: the word `by` in the digest (optional)

```diff
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index 1d570102f..d70eb05e7 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -101,6 +101,7 @@ def test_build(home, tmp_path, capsys):
     for path in sorted(files):
         total.update(path.encode() + b"\0" + (b"1" if path == "forge/tools/oven.py" else b"0") + b"\0"
                      + {"README.md": b"page", "forge/tools/bread.py": b"bread"}.get(path, b"core") + b"\0"  # the part too
+                     + (b"lines" if path == "forge/tools/bread.py" else b"") + b"\0"
                      + hashlib.sha256(files[path]).hexdigest().encode() + b"\n")
     assert out == total.hexdigest() + "\n"
     rows = {row.pop("path"): row for row in doc.pop("files")}
diff --git a/forge/tools/release_manifest.py b/forge/tools/release_manifest.py
index a8b8dce37..8c89de535 100644
--- a/forge/tools/release_manifest.py
+++ b/forge/tools/release_manifest.py
@@ -110,11 +110,11 @@ def kept_name(path):
 
 
 def digest_of(rows):
-    """One digest over the path, the executable bit, the part and the digest of each row, in the order given."""
+    """One digest over the path, the executable bit, the part, the word `by` and the digest of each row, in the order given."""
     total = hashlib.sha256()
     for row in rows:
-        total.update(b"%s\0%d\0%s\0%s\n" % (row["path"].encode("utf-8"), row.get("exec", False), row["part"].encode("utf-8"),
-                                            row["sha256"].encode()))
+        total.update(b"%s\0%d\0%s\0%s\0%s\n" % (row["path"].encode("utf-8"), row.get("exec", False), row["part"].encode("utf-8"),
+                                                 row.get("by", "").encode("utf-8"), row["sha256"].encode()))
     return total.hexdigest()
 
 
```
