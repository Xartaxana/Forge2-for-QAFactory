# Code review: phase 3, the second fix of the printed commands and N4 (t-11470ZSB)

Reviewed: 15b2fb18d..60d387d2a, in a clone. CI: green on 5e50db2c8 (`gh pr checks 375`); **60d387d2a has no CI run** (`gh run list --commit`: empty), so the ratchets of N4 are not seen on Actions. Push it before the accept.

(A) 5e50db2c8, the fix: fit -- the patch as given; the Lead's three changes hold. failure_class: none
(B) 621aaad75 and 60d387d2a, N4: blocker -- two printed doors and one written line take something of the person's without a word (1, 2, 3)
failure_class (B): spec (1, 2, 3: section 5's own sentences), capability (4 to 6)
With the patch below, and a green CI run, I know of nothing that blocks.
class completeness: surfaces are what N4 prints as a door, what it writes into a joined file, and what the joined file then does. Walked: 5 joined kinds, own files beside them in the same folders, 3 doors of the data file, the hand copy's door, the hooks' door. Left out: see Noted

## Findings

1. **High, blocks. `install_joins.py:160` `hook_notes`.** The plan's door loses a person's data. World: a project with git-lfs (its hooks stand in `.git/hooks`), a real build of 60d387d2a. `forge/hooks/git/pre-push "$@"` put above `git lfs pre-push "$@"`: the push ends with 0, the remote has the commit and **0 LFS objects** (control, LFS alone: 1). The forge's hook reads the whole input, so the next one gets none. Below LFS the object goes up, and the forge's hook prints nothing: it judged an empty list. Its refusal is also lost when another command follows, for the door has no `|| exit 1`.
   The second way, `git config core.hooksPath forge/hooks/git`, silences the person's hooks, which is what this code exists to prevent, and does not say so. It names no folder either, the class of (A).
   Fix: the text gives the call with `|| exit 1` and one input for both; the second way goes. Run with the real hook and LFS: `gates: ok (6 checks)`, 1 object.
2. **High, blocks. `install_joins.py:19` `OWN_BYTES`.** `.claude/**`, `.codex/**` and `logs/**` also hold the project's own files. World: Windows, `core.autocrlf=true`, own `.claude/hooks/own.sh`, CR LF on disk and LF in git. After the install `git check-attr text` says `unset` for it. One line added and the printed `git add -A`: the whole file is a change and the blob begins `#!/bin/sh\r\n`, so the hook is broken for everyone on Linux or macOS. Files as fresh as the index show as changed at once: `critic.md`, `own.md`, `config.toml`, `logs/app/x.txt`, against the card's DoD (`git status` shows only the joined files). An own `text eol=lf` for such a file stops holding too. The plan names none of it.
   Fix: a folder with files of the project's own gets the release's files by name; `logs/journal/**` for `logs/**`. Run: only the joined files changed, the blob keeps LF.
3. **High, blocks. `install.py:352` `refused_files`.** The Lead's change spares the joined kinds only. World: a hand copy under `forge/`, own `.claude/agents/critic.md` and `.codex/config.toml`. The refusal lists both and says `delete the release's paths in one commit`. "The release's paths" also takes in `README.md` and `LICENSE`, which stand in the release's manifest.
   Fix: delete the listed files of `forge/` alone; everything outside is named as not to delete. Followed to the end: all five own files stand, the install is written.
4. **Medium, fix before merge. `install_joins.py:29` `_above`.** (a) A copy of the same release made by hand, own lines above the forge's in `CLAUDE.md`: no refusal, and the forge's rules stand in the page twice (33 `stands twice` lines in the plan). Fix: a page that holds the forge's text whole stays as it is, with its row. (b) A page that ends inside an open code fence or `<!--`: the forge's rules land inside it, no word. That a host then does not read them as rules is an estimate, not verified. Fix: one note.
5. **Medium, fix before merge. `install_joins.py:124` `data_file`.** A part gone from the release whose file the person edited: the file stays (`yours now`), the key becomes null, and the line says `its file leaves with the part`. The person's module stops being used and the reason given is false. Fix: the note names the old value.
6. **Medium, fix before merge. `install_joins.py:126`.** `forge/secret-patterns.yaml` deleted: the plan says of `secret_patterns` `set it to null`. Null is not legal there; whoever does it has a broken data file, and the next run ends with 2. Fix: `bring it back or name another`.
7. **Medium, fix before merge. Rows.** `hook_notes` has no row (the mutant survives). In the patch, with rows for 2 to 6.

Noted, no patch:
- `* !text` also covers a person's global attributes file (`core.attributesFile`), which stands lower. Read, not run.
- After the first meeting a release that rewords the first line of `CLAUDE.md` stops, and shows the whole of the person's page as the clash. That is L10; `--keep-mine` takes it.
- `disableAllHooks: true` is named, but the lines `hooks the host will run: ... added` still follow it.
- A file with no dot in `.git/hooks` that is no hook (`README`) keeps the setting unset; the start names it.
- Own files under `forge/` make the join name some 145 files one by one. Rare; right, but long.

## Edges

1 the second fix: fit -- the stash first, the pop second; `project_of` and the kept text go through `command`, with `COMMIT` for a placeholder. Mutant killed
2 the first meeting: blocker -- 2. No line was lost in any kind. `.gitignore` with a byte order mark, CR LF and nested exceptions: `check-ignore` equal before and after on 12 paths but for the forge's own `__pycache__/`. `.gitattributes` with a mark, CR LF, a macro and LFS: `check-attr` equal outside the folders of 2. Settings: own model, hook and ban stay, what comes is named
3 the next update, a cut run: fit -- the head follows, the lines below stay; the cut is undone byte for byte (`test_first_meeting`)
4 the parts: fit_with_fixes -- 5
5 the data file: fit -- CR LF, an escaped key, an unknown key: changed in place or refused with the lines
6 own hooks: blocker in the plan (1), fit at the start (below)
7 the hand copy: blocker -- 3
8 the start hook: fit
9 what can go: below

**The start hook.** I found no way for `own_hooks` to make it fail: git's failure and a folder that cannot be listed come back as a reason, everything else is caught, and the setting is then not written. git has the 5 s limit; the listing has none (a dead network drive; read, not run). Cost while the setting is unset, so at every start of a project with hooks of its own: one git call and 51 to 55 ms of import on top of what the start loads. Linked worktree: the main checkout's hooks are found. `--separate-git-dir`: found. Bare common dir: the line says `? (main checkout not found ...)`, nothing is set. No hooks folder, or a file in its place: set as before. This repository: `core.hooksPath` is set in its config, so the code is not reached.

## Questions

Q1 blocker -- 1, 2, 3. Q2 fit_with_fixes -- 4, 6
Q3 fit. Q4 blocker -- 3 is the class the Lead's change began, 1 the class of (A)
Tests (Q5): fit_with_fixes -- 7. Volume, whole branch over `origin/main`: 1541 test lines, 1884 code; with the patch 1551 and 1919
DUPLICATION (Q6): fit -- none found: only `own_hooks` lists `.git/hooks` (`git grep -iE "\.git/hooks"`; the git call is asked for in 5 other places, each for another end), `merge_json` and `lost` are reused
CODE QUALITY (Q7): fit -- none found over 60 lines or 3 levels
Q8 fit. Q9 fit, no ratchet raised. Q10, Q11 fit -- no `factory/` file. Q12 fit -- start_project, install, install_joins, page_merge: one road each

## What can go

- Row `.gitattributes` with the marker (`test_join_refused`): the `.gitignore` row runs the same function. Out in the patch, nothing unguarded.
- `test_unknown_parts`: `test_parts` has the word `core`. Unguarded then: two unknown words at once, and `page`.
- Row `.gitignore` empty (`test_join`): weakest left. Unguarded: an empty file.
- `install.py:376`, `and part["id"] not in had`: no row notices it gone (the mutant survives), and section 5 says a key that is null is set. Without it `--part` given again sets a key the person had nulled, and says so. The Lead's choice.
- `install.py:349`, the files of parts that are not here: unguarded then, an edited part file in a hand copy passes unnamed until `--part`.

**The spec's sentences that follow (section 5).** `.gitattributes`: "then `<path> -text` for `forge/**`, `.claude/**`, `.codex/**`, `CLAUDE.md`, `AGENTS.md`, `logs/journal/**`; a folder where the project has files of its own gets the release's files by name". Hand copy, the door: "delete the listed files of `forge/` alone in one commit, run again, then put your edits back; a listed file outside `forge/` is not deleted, the release's lines go out of it". Git hooks: "The plan names them too, and how yours call the forge's: with `|| exit 1`, and in `pre-push` with one input given to both".
replacement texts: the patch and the three sentences, re-read; the code run on: own files in the three folders, a hand copy older and of the same release, an update after it, LFS with the real `pre-push`, an open fence, a longer fence, an open and a closed comment; not re-read: none

## Trail

- Read: install_joins.py, install.py, page_merge.py, start_project.py whole; session_start.py to 310; the diff of the tests; spec sections 1 to 14; the earlier verdict; parts of pre-push, pre-commit, _io.py, project.py, release_manifest.py, ties.py.
- Control, clone at 60d387d2a: `test_install.py` and `test_install_joins.py`, 107 passed in 98.43 s.
- Probe, `mutate_once.py --root <clone>`, three runs, tree clean after: `stash pop --index` to `stash pop`, `test_refusal_loses_nothing`: `outcome: killed`. `if not names` to `if names` in `hook_notes`, `test_first_meeting`: `outcome: survived`. `not in had` dropped, `test_parts`: `outcome: survived`.
- By hand, git 2.56 and git-lfs 3.8 on Windows, releases built by `forge_build.py build` from 60d387d2a and from the patch.
- The patch, after the last edit: 106 passed in 90.07 s; `test_hooks.py -k "own_hooks or hooks_path"` 6 passed; `ci.py --local --base-fallback 15b2fb18d` exit 0; `git apply --check` on a fresh clone at 60d387d2a passes.
- The worktree is untouched: status empty, head 60d387d2a. Not judged: macOS, Linux, what a host does with an unclosed fence.

## Patch

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index f81608670..e2fcfce38 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -90,8 +90,8 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "257 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "788 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
-{"id": "forge/tools/install_joins.py", "protects": "a project's own files and hooks survive an install", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "134 nonblank lines, one git call per run, one per session start with core.hooksPath unset", "pays": "who installs", "detector": "`test_install_joins.py`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "790 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install_joins.py", "protects": "a project's own files and hooks survive an install", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "163 nonblank lines, one git call per run, one per session start with core.hooksPath unset", "pays": "who installs", "detector": "`test_install_joins.py`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "316 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index dc3aec9ef..70c6ab9f3 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -514,9 +514,9 @@ REFUSED = [  # (act, exit, what the output says)
         '"forge_home": false', '"forge_home": true').encode()), 1, "the forge's home"),
     ("manifest-empty", manifest(lambda raw: b""), 2, "empty; door: git -C "),
     ("manifest-cut", manifest(lambda raw: raw[:40]), 2, "door: git -C "),
-    ("hand-copy", both(lambda w: put(w["p"], rm.MANIFEST, None), committed("forge/t", MINE)), 1,
-     "from its text: forge/CHANGELOG.md, forge/t; door: delete the release's paths in one commit, keep forge/project/, forge/BOOT.md, "
-     "forge/specs/ and the stores, and do not delete CLAUDE.md: "),
+    ("hand-copy", both(lambda w: put(w["p"], rm.MANIFEST, None), committed("forge/t", MINE), committed(".codex/config.toml", MINE)), 1,
+     "from its text: forge/CHANGELOG.md, forge/t; door: delete these alone in one commit, run again, then put your edits back; do not "
+     "delete .codex/config.toml, CLAUDE.md: "),
     ("hand-copy-no-data", both(fresh, committed("forge/t", MINE)), 1, "door: give the call"),
     ("data-missing-key", data_without, 1, 'lacks the key chat_language'),
     ("data-broken", committed("forge/project/project.json", b"{"), 2, "door: restore it from git"),
@@ -555,7 +555,8 @@ def template(tmp_path_factory):
     put(str(top / "p"), "own.txt", OLD)
     os.mkdir(top / "plain")
     commit(str(top / "p"))
-    release(str(top / "n"), {PAGE: text("a b d"), "forge/t": NEW, "forge/new": NEW, "forge/budgets.json": TABLE}, "1.1.0")
+    release(str(top / "n"), {PAGE: text("a b d"), "forge/t": NEW, "forge/new": NEW, "forge/budgets.json": TABLE,
+                            ".codex/config.toml": NEW}, "1.1.0")
     return top
 
 
@@ -621,7 +622,7 @@ def test_install(tmp_path, template):
     git(str(tmp_path), "init", "-q", "-b", "main", "p")
     args = ("--session", "s1", "--chat-language", "en", "--product", "Bread")
     code, out = run(project, new, *args)
-    assert code == 0 and "an install" in out and "new: CLAUDE.md, forge/CHANGELOG.md, forge/budgets.json, forge/new, forge/t" in out, out
+    assert code == 0 and "an install" in out and "new: .codex/config.toml, CLAUDE.md, forge/CHANGELOG.md, forge/budgets.json, forge/new, forge/t" in out, out
     assert "the start will make: forge/worklist.yaml" in out and "forge/project/project.json" in out, out
     assert run(project, new, *args[:-1], "Cake")[1].splitlines()[-1] != out.splitlines()[-1]
     assert os.listdir(project) == [".git"]
@@ -670,6 +671,7 @@ def test_first_meeting(tmp_path, monkeypatch):
     for path, raw in own.items():
         put(project, path, raw)
     commit(project)
+    put(project, ".git/hooks/pre-push", b"#!/bin/sh\n")
     files = {PAGE: b"rule\n", IGNORE: HEAD, ".gitattributes": HEAD, ours: hook("ring.py"), config: b"theirs = 1\n", TOOL: GREEN}
     release(new, files, lines=(PAGE, ours))
     before, real, calls = work(project), os.replace, []
@@ -688,6 +690,7 @@ def test_first_meeting(tmp_path, monkeypatch):
     assert work(project) == before
     code, out = write(project, new, *args)
     assert code == 0 and "written and checked" in out and "yours, the new version is not in: " + config in out, out
+    assert "own hooks stand in .git/hooks: pre-push;" in out and "the same input to both" in out, out
     got = work(project)
     assert got[PAGE] == b"mine\n\nrule\n" and got[IGNORE] == HEAD + b"keep/\n" and b"*.bin binary\n" in got[".gitattributes"]
     assert b"own.py" in got[ours] and b"ring.py" in got[ours] and got[config] == own[config]
@@ -711,11 +714,14 @@ def test_attributes_of_none(tmp_path, tracked):
     if tracked:
         put(project, "own.txt", OLD)
         commit(project)
-    release(new, {".gitattributes": HEAD})
+    if tracked:  # a folder with a file of the project's own is not named whole: git would commit that file's CR LF
+        put(project, ".claude/own.sh", OLD)
+        commit(project)
+    release(new, {".gitattributes": HEAD, ".claude/ring.md": OLD})
     incoming = install.release_of(new)
     rows, _ = install.rows_of(incoming, install.project_of(project, incoming), False)
     after = {row.path: row.after for row in rows}[".gitattributes"]
-    assert after.startswith(HEAD + b"* !text\nforge/** -text\n") if tracked else after == HEAD
+    assert after.startswith(HEAD + b"* !text\nforge/** -text\n.claude/ring.md -text\n.codex/** -text\n") if tracked else after == HEAD
 
 
 # expected from: section 5, Parts, the table's rows in order: brought and its key set; a deleted file named; a part gone
diff --git a/forge/tests/test_install_joins.py b/forge/tests/test_install_joins.py
index 423628640..49b529ba5 100644
--- a/forge/tests/test_install_joins.py
+++ b/forge/tests/test_install_joins.py
@@ -13,7 +13,7 @@ import start_project
 
 MARK = b"\xef\xbb\xbf"
 HEAD = b"*.tmp\n# project lines\n"
-OWN = ("forge/**", ".claude/**", ".codex/**", "CLAUDE.md", "AGENTS.md", "logs/**")
+OWN = ("forge/**", ".claude/**", ".codex/**", "CLAUDE.md", "AGENTS.md", "logs/journal/**")
 TAIL = "".join("%s -text\n" % name for name in OWN).encode()
 
 
@@ -21,7 +21,7 @@ TAIL = "".join("%s -text\n" % name for name in OWN).encode()
 @pytest.mark.parametrize("path,mine,theirs,after", [
     ("CLAUDE.md", b"a\nb\n", b"f\n", b"a\nb\n\nf\n"),
     ("AGENTS.md", MARK + b"a\r\nb", b"f\n", MARK + b"a\nb\n\nf\n"),
-    ("CLAUDE.md", b"", b"f\n", b"f\n"),
+    ("CLAUDE.md", b"a\r\nf\r\ng", b"f\n", b"a\r\nf\r\ng"),
     (".gitignore", MARK + b"!x.tmp\r\nown", HEAD, HEAD + b"!x.tmp\nown\n"),
     (".gitignore", b"", HEAD, HEAD),
     (".gitattributes", MARK + b"* text=auto\r\n", HEAD, HEAD + b"* !text\n* text=auto\n" + TAIL),
@@ -34,7 +34,6 @@ def test_join(path, mine, theirs, after):
 # expected from: section 5 (the marker, a JSON file that does not parse) and section 8 (a page that is no text)
 @pytest.mark.parametrize("path,mine,said", [
     (".gitignore", MARK + b"# project lines\r\nkeep\n", "holds the line '# project lines' already"),
-    (".gitattributes", b"a\n# project lines\n", "holds the line '# project lines' already"),
     (".claude/settings.json", b"{", "mine is no hook file"),
     (".codex/hooks.json", b"", "mine is no hook file"),
     ("CLAUDE.md", b"\xff\n", "CLAUDE.md: a text is not UTF-8"),
@@ -58,8 +57,11 @@ def test_join_hooks():  # expected from: section 5: the project's stays, the res
     assert joins.KINDS[path](path, again, theirs)[0] == again  # nothing comes: byte for byte
 
 
-def test_rule_line_twice():  # expected from: a page that already holds a line of the forge keeps both, and it is said
-    assert joins.KINDS["AGENTS.md"]("AGENTS.md", b"rule\n", b"rule\n") == (b"rule\n\nrule\n", ["stands twice: AGENTS.md: rule"])
+def test_rule_notes():  # expected from: a page that holds a line of the forge keeps both, and it is said; so is an open fence or comment
+    after, notes = joins.KINDS["AGENTS.md"]("AGENTS.md", b"rule\n", b"rule\nmore\n")
+    assert after == b"rule\n\nrule\nmore\n" and notes == ["stands twice: AGENTS.md: rule"]
+    for mine, said in ((b"```\na\n```\n<!-- b -->\n", 0), (b"````\na\n```\n", 1), (b"a\n<!-- b\n", 1)):
+        assert len(joins.KINDS["AGENTS.md"]("AGENTS.md", mine, b"rule\n")[1]) == said, mine
 
 
 def data(eol):
@@ -80,6 +82,8 @@ def test_parts_and_keys(eol):
     assert any("new in forge/project/project.json: results: []" in note for note in notes)
     kept, _, notes = joins.data_file(after, {}, set(), {"forge/api.py"})
     assert kept == after and "key price_module of forge/project/project.json names forge/api.py" in notes[0]
+    needed = "forge/secret-patterns.yaml"  # null is not legal there
+    assert "null" not in joins.data_file(after, {}, set(), {needed})[2][0]
 
 
 @pytest.mark.parametrize("old,new,set_keys,said", [
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 350c45574..c2ce7c84c 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -37,7 +37,7 @@ JOIN_DOOR = "door: put your lines into the release's file, commit, run again"
 
 Row = collections.namedtuple("Row", "path act before after note")  # after: the bytes that stand after the run, or None
 Release = collections.namedtuple("Release", "folder doc files")
-Project = collections.namedtuple("Project", "root doc files tracked")  # doc: its manifest or None; files: {path: bytes or None}
+Project = collections.namedtuple("Project", "root doc files tracked")  # doc: its manifest or None; files: {path: bytes or None}; tracked: git's names
 Said = collections.namedtuple("Said", "problems notes clashes pages")  # what the judging of the files found, filled in place
 
 
@@ -133,8 +133,7 @@ def project_of(root, release):
     paths = {row["path"] for row in release.doc["files"] + (doc or {}).get("files", [])}
     paths |= {start_project.WORKFLOW, start_project.BESIDE}
     paths |= {release_manifest.kept_name(path) for path in paths} | {release_manifest.MANIFEST, project.REL}
-    tracked = bool(git_names(root, ["ls-files", "-z"]))
-    return Project(root, doc, {path: read_file(root, path) for path in sorted(paths)}, tracked)
+    return Project(root, doc, {path: read_file(root, path) for path in sorted(paths)}, git_names(root, ["ls-files", "-z"]))
 
 
 def data_faults(proj):
@@ -259,12 +258,16 @@ def check_join(path, mine, kept, theirs, got, said):
     said.notes.extend("stands twice: %s: %s" % (path, line) for line, _ in lost.twice)
 
 
-def meet(path, mine, theirs, new, said):
+def meet(path, mine, new, release, proj, said):
     """(act, after, row) of a file the project had before any manifest knew it (section 5)."""
-    if path not in install_joins.KINDS:
+    kinds, theirs, names = install_joins.KINDS, release.files[path], ()
+    if path not in kinds:
         return "yours", mine, None
+    if path == install_joins.ATTRIBUTES:
+        own = {p for p in proj.tracked if p not in kinds and not same(proj.files.get(p), release.files.get(p))}
+        names = (install_joins.own_bytes([p for p in release.files if p not in own], own),)
     try:
-        after, notes = install_joins.KINDS[path](path, mine, theirs)
+        after, notes = kinds[path](path, mine, theirs, *names)
     except page_merge.Cannot as exc:
         said.problems.append(str(exc))
         return "refused", mine, None
@@ -288,7 +291,7 @@ def judge_file(path, old, new, release, proj, keep_mine, said):
     since = old and proj.doc["version"]
     if first_meeting(path, old, act, proj):
         mine, tail = whole, b""
-        act, after, row = meet(path, whole, theirs, new, said)
+        act, after, row = meet(path, whole, new, release, proj, said)
     elif act == "edited" and old["sha256"] != new["sha256"] and old.get("by") and new.get("by") and kept is not None:
         act, after = join(path, mine, kept, theirs, keep_mine, said)
     elif act == "edited":
@@ -349,12 +352,11 @@ def refused_files(release, rows, proj, wanted):
     differ += [row["path"] for row in release.doc["files"] if row["part"] not in wanted | {"page"}
                and proj.files[row["path"]] is not None and not same(proj.files[row["path"]], release.files[row["path"]])]
     if any(path.startswith("forge/") for path in differ):
-        yours = [path for path in sorted(differ) if path in install_joins.KINDS]
-        found.append("this copy of the forge has no manifest, so its edits cannot be told from its text: %s; door: delete the "
-                     "release's paths in one commit, keep forge/project/, forge/BOOT.md, forge/specs/ and the stores%s; run "
-                     "again, then put your edits back" % (
+        yours = [path for path in sorted(differ) if not path.startswith("forge/")]
+        found.append("this copy of the forge has no manifest, so its edits cannot be told from its text: %s; door: delete these "
+                     "alone in one commit, run again, then put your edits back%s" % (
                          ", ".join(path for path in sorted(differ) if path not in yours),
-                         ", and do not delete %s: take out the release's lines alone" % ", ".join(yours) if yours else ""))
+                         "; do not delete %s: take out the release's lines alone, where it has any" % ", ".join(yours) if yours else ""))
     if os.path.lexists(os.path.join(proj.root, "tools", "install_parity.py")):
         found.append("the kit v0.9.0 is here; its move is a step of its own, not in this version; door: wait for that step")
     return found
diff --git a/forge/tools/install_joins.py b/forge/tools/install_joins.py
index f8589d769..9e35a43f6 100644
--- a/forge/tools/install_joins.py
+++ b/forge/tools/install_joins.py
@@ -16,7 +16,7 @@ import ties
 
 ATTRIBUTES = ".gitattributes"
 # the forge hashes and counts its working files, so these keep their bytes on every system
-OWN_BYTES = ("forge/**", ".claude/**", ".codex/**", "CLAUDE.md", "AGENTS.md", "logs/**")
+OWN_BYTES = ("forge/**", ".claude/**", ".codex/**", "CLAUDE.md", "AGENTS.md", "logs/journal/**")
 BOM = b"\xef\xbb\xbf"
 
 
@@ -26,14 +26,31 @@ def _ended(raw):
     return raw if raw.endswith(b"\n") or not raw else raw + b"\n"
 
 
+def _left_open(raw):
+    """Whether a page ends inside a code fence or a comment."""
+    fence = b""
+    for line in raw.split(b"\n"):
+        found = re.match(rb" {0,3}(`{3,}|~{3,})(.*)", line)
+        if found and not fence:
+            fence = found[1]
+        elif found and found[1].startswith(fence) and not found[2].strip():
+            fence = b""
+    return bool(fence) or raw.rfind(b"<!--") > raw.rfind(b"-->")
+
+
 def _above(path, mine, theirs):
-    """A rule page: the project's text, an empty line, the forge's; releases add at the end."""
+    """A rule page: the project's text, an empty line, the forge's; releases add at the end. A page that holds the forge's text
+    whole, as a copy made by hand does, stays as it is."""
+    if b"\n" + theirs in b"\n" + _ended(mine):
+        return mine, []
     after = _ended(mine) + b"\n" + theirs if mine else theirs
     try:
         twice = page_merge.lost(mine, b"", theirs, after).twice  # it also refuses a page that is no text
     except page_merge.Cannot as exc:
         raise page_merge.Cannot("%s: %s" % (path, exc))
-    return after, ["stands twice: %s: %s" % (path, line) for line, _ in twice]
+    notes = ["your text of %s ends inside a code fence or a comment, the forge's rules below it may not be read as rules: close it"
+             % path] if _left_open(_ended(mine)) else []
+    return after, notes + ["stands twice: %s: %s" % (path, line) for line, _ in twice]
 
 
 def _own_lines(path, mine):
@@ -50,10 +67,23 @@ def _below(path, mine, theirs):
     return theirs + _own_lines(path, mine), []
 
 
-def _attributes(path, mine, theirs):
+def own_bytes(delivered, own):
+    """What keeps its bytes: a folder whole, or the release's files alone where the project has some of its own in it: git would
+    show those as changed, and commit their CR LF."""
+    names = []
+    for name in OWN_BYTES:
+        folder = name[:-2]
+        if name.endswith("/**") and any(path.startswith(folder) for path in own):
+            names += [path for path in delivered if path.startswith(folder)]
+        else:
+            names.append(name)
+    return names
+
+
+def _attributes(path, mine, theirs, names=OWN_BYTES):
     """.gitattributes: the head's `* -text` alone would show every file of a Windows checkout as changed. mine None: none there."""
     kept = _own_lines(path, mine or b"")
-    return theirs + b"* !text\n" + kept + "".join("%s -text\n" % name for name in OWN_BYTES).encode(), []
+    return theirs + b"* !text\n" + kept + "".join("%s -text\n" % name for name in names).encode(), []
 
 
 def _by_key(path, mine, theirs):
@@ -121,9 +151,10 @@ def data_file(raw, set_keys, gone, absent):
             continue
         if value in gone and project.KEYS[key][1] is True:
             new[key] = None
-            notes.append("set in %s: %s: null, its file leaves with the part" % (project.REL, key))
+            notes.append("set in %s: %s: null, was %s: the release has no such part now" % (project.REL, key, value))
         elif value in absent:
-            notes.append("key %s of %s names %s, which is not there: set it to null" % (key, project.REL, value))
+            notes.append("key %s of %s names %s, which is not there: %s" % (
+                key, project.REL, value, "set it to null" if project.KEYS[key][1] is True else "bring it back or name another"))
     after = _edited(raw, doc, new)
     try:
         read = project._parse(after)
@@ -158,4 +189,6 @@ def hook_notes(root):
     if not names:
         return []
     return ['your own hooks stand in .git/hooks: %s; the forge\'s commit and push checks do not run there, CI alone judges, until '
-            'you call forge/hooks/git/<name> "$@" from yours, or run git config core.hooksPath forge/hooks/git' % ", ".join(names)]
+            'yours call them: forge/hooks/git/pre-commit "$@" || exit 1; in pre-push, which must give the same input to both: '
+            'refs=$(cat); echo "$refs" | forge/hooks/git/pre-push "$@" || exit 1; echo "$refs" | <your own command>'
+            % ", ".join(names)]
```

## Applied by the Lead (a3b48df79 over 60d387d2a)

The patch as given, with these of the Lead's own: a part asked for again sets its null key again, as section 5 says (`not in had` went, a row in `test_parts`); `test_unknown_parts` and the row of an empty `.gitignore` went, as the verdict offers. Ran: 20 rows of the two files over the changed places, `ci.py --local` exit 0, vulture exit 0. The class of 1 to 3 is the spec's, so a critic reads the fix diff (`re-review: blocker`).
