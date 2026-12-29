# Code review: the forge's folders LF by one attribute (t-11479ZSB)

Reviewed: f5cb51ea9..a5839b724, in clones; git 2.56, git-lfs 3.8, Windows. **a5839b724 has no CI run**: the green run of PR 376 is of f5cb51ea9. Push it before the accept.

the attribute diff: blocker -- 1; the choice itself holds, better than names. With the patch below and a green CI run I know of nothing that blocks
tests: fit_with_fixes -- 1 and 2 have no row; both are in the patch
failure_class: spec (1: the residual names `eol=crlf` alone; 2: row F12, and the sentence "a CR LF is folded before it is committed")
class completeness: the surface is whose line ends git changes, and whether the plan says so. Walked: blob, disk, status, next commit and fresh clone under autocrlf true, false, input and core.eol crlf, lf; LF, CR LF, zero bytes, UTF-16, LFS, a declared encoding; install, update, hand copy; axis 1: start_project (`* -text`, not touched), install, install_joins, page_merge (writes none)

## Findings

1. **High, blocks. `install_joins.py:74` `_attributes`.** The forge's lines stand last, so they beat the project's own `-text`, `binary` and `eol=crlf`, and the plan is silent. World: own `*.eml -text` and `*.bin binary`. After the install a new `.claude/mail-new.eml` of `A: b\r\n\r\nx\r\n` is committed as `A: b\n\nx\n`; a `.bin` without a zero byte loses its CR too. Status is clean, a clone has other bytes than the author. Before this diff such a folder was named file by file and the declaration held (read from `own_bytes`, not run). git warns at `git add`. A file committed with CR LF before keeps it; `.bat` with `eol=crlf` comes out LF in a clone.
   Fix: the plan names those lines and the door: the line again at the file's end, with the file's path. Run: the bytes hold, and an update leaves the line.
2. **Medium, fix before merge. `install.py:210` `verdict`.** Edge 2 on the forge's own files. A hand copy committed with CR LF: git leaves a file alone whose index holds CR LF (`text=auto`), and F12 records it. After the install and its commit 168 blobs still hold CR LF, in every clone, `forge/tools/cloud_start.sh` with `env bash\r` among them; the plan says "the release's text stands". That Linux refuses it: estimate, not verified. The Lead's measurement had LF blobs.
   Fix: such a file gets the release's bytes, as F3 does. Run: only the 10 files of parts not asked for stay CR LF; they follow with `--part`.

Noted, no patch:
- `core.safecrlf=true`: `git add` of an own CR LF file in `.claude/` ends with `fatal: CRLF would be replaced by LF`. Loud, and that person's own setting.
- With the patch a hand copy that is CR LF on disk prints a line for each converted file.
- Your counts "62 and 42 passed": I get 88 and 16, the same sum.

## Edges

1 fit -- five settings: every new text blob LF, status clean after the install, after the next commit and in clones; `core.eol=crlf` changes nothing
2 own files: fit -- blobs with CR LF stay, status shows only the joined files, the next commit brings no whole-file change. The forge's files: finding 2
3 fit_with_fixes -- UTF-16, either order, keeps its bytes; LFS too; a declared `working-tree-encoding` comes out with LF; a binary without a zero byte: finding 1
4 blocker -- finding 1
5 fit -- the printed line with git-lfs, run: main, a new branch, two at once, a deleted one, nothing to push: exit 0 each, 1 object
6 fit -- absent: brought, key set. Whole: nothing. The key's file deleted: key stays null. Another file deleted: key set, the part named as not whole
7 fit -- `gh release list` is empty, no version tag stands; no code writes a `-text` line now. Spec leftover: M2 expects `unset` (its line is below)
8 fit -- next release with a new `.claude/agents/tester.md`: LF in a fresh clone, `rules_worker` 45137 bytes in both, `ci.py --local` exit 0

**What the rewrite dropped.** `meet` and `project_of` are again as at 60d387d2a. The reason for the names (own files' CR LF committed) is met by the attribute, but for finding 1.

## Questions

Q1 blocker -- 1, 2
Q2 fit
Q3 fit
Q4 blocker -- 1 is the sibling of the residual the spec names
Q5 fit_with_fixes -- 1, 2. Three mutants killed. The diff adds 12 test lines net, the patch 1
Q6 DUPLICATION fit -- none found: `git grep -E "[-]text|eol=lf|check-attr"` over forge/tools: `other_vendor.py`, for its scratch tree, and `landing.py`, which asks for `merge` alone
Q7 CODE QUALITY fit -- none found over 60 lines or 3 levels
Q8 fit
Q9 fit -- no ratchet raised
Q10 fit -- no `factory/` file
Q11 fit
Q12 fit -- one road each

**The spec's sentences that follow.** `.gitattributes`, from "LF in git" to "on every system": "LF on every disk, and a new CR LF is folded before it is committed, in the project's own files beside them too. A file whose commits hold CR LF already keeps it, so git shows nothing as changed". Its Residual: "The project's lines that keep a CR LF (`-text`, `binary`, `eol=crlf`) give way there. The plan names them, and the door: the line again at the end of the file, with the path of the project's file; an update leaves it". F12: "equal to N: recorded; equal but for CR LF: as F3. Else section 5". M2, expected: "clean, `unspecified`, `auto`".
replacement texts: the patch and the four sentences, re-read; run on: a hand copy with CR LF on disk, and in commits; own lines of five kinds, LFS among them; an update after the door; 16 forms of a line; not re-read: none

## Trail

- Read: the diff and its tests; install_joins.py; install.py to line 460; spec section 5, F rows, M2; both earlier verdicts.
- Control, clone at a5839b724: `test_install.py` 88 passed in 119.09s.
- Probe, `mutate_once.py --root <clone>`, tree clean after: `text=auto eol=lf` to `text eol=lf`, `test_attributes_of_none`: `outcome: killed`. `value not in absent` dropped, `test_parts`: `outcome: killed`. The empty line back in the hook text, `test_first_meeting`: `outcome: killed`.
- By hand, on releases built by `forge_build.py build` from a5839b724, a next version and the patch: s1.py to s4.py in the scratch folder.
- The patch, after its last edit: 88 passed in 133.09s, 16 passed in 0.24s; `ci.py --local --base-fallback a5839b724` exit 0; `git apply --check` on a5839b724 passes.
- The worktree is untouched by me. Not judged: macOS, Linux.

## Patch

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 0306d2f54..d4254845e 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -90,8 +90,8 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "257 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "787 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
-{"id": "forge/tools/install_joins.py", "protects": "a project's own files and hooks survive an install", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "153 nonblank lines, one git call per run, one per session start with core.hooksPath unset", "pays": "who installs", "detector": "`test_install_joins.py`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "789 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install_joins.py", "protects": "a project's own files and hooks survive an install", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "159 nonblank lines, one git call per run, one per session start with core.hooksPath unset", "pays": "who installs", "detector": "`test_install_joins.py`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "316 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index fdcfda804..06c314345 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -89,7 +89,7 @@ HEAD, NEW_HEAD = b"*.tmp\n# project lines\n", b"*.bak\n# project lines\n"
 P_OLD, P_MINE, P_NEW = text("a b c d e"), text("a B c d e"), text("a b c D e")
 GONE = object()
 CASES = {
-    "F1": ((OLD, OLD, NEW), ("replace", NEW, NEW, None, "forge/CHANGELOG.md, forge/F1, forge/F3")),
+    "F1": ((OLD, OLD, NEW), ("replace", NEW, NEW, None, "forge/CHANGELOG.md, forge/F1, forge/F12, forge/F3")),
     "F2": ((OLD, OLD, OLD), ("same", OLD, OLD, None, None)),
     "F3": ((OLD, b"old\r\n", NEW), ("replace", NEW, NEW, None, "line ends of forge/F3 were converted")),
     "F4": ((OLD, NEW, NEW), ("recorded", NEW, NEW, None, "forge/F4")),
@@ -100,7 +100,7 @@ CASES = {
     "F9": ((OLD, OLD, GONE), ("delete", None, None, None, "gone: forge/F9")),
     "F10": ((OLD, MINE, GONE), ("left", MINE, None, None, "yours now: forge/F10")),
     "F11": ((GONE, GONE, NEW), ("new", NEW, NEW, None, "new: forge/F11")),
-    "F12": ((GONE, b"new\r\n", NEW), ("recorded", b"new\r\n", NEW, None, "forge/F12")),
+    "F12": ((GONE, b"new\r\n", NEW), ("replace", NEW, NEW, None, "line ends of forge/F12 were converted")),
     "F13": ((HEAD, HEAD + b"keep/\n", NEW_HEAD), ("replace", NEW_HEAD + b"keep/\n", NEW_HEAD, None, IGNORE)),
     "F14": ((OLD, MINE, NEW), ("yours", MINE, OLD, "1.0.0", "yours, the new version is not in: AGENTS.md")),
     "F15": ((OLD, GONE, GONE), ("none", None, None, None, None)),
@@ -691,6 +691,7 @@ def test_first_meeting(tmp_path, monkeypatch):
     code, out = write(project, new, *args)
     assert code == 0 and "written and checked" in out and "yours, the new version is not in: " + config in out, out
     assert "own hooks stand in .git/hooks: pre-push;" in out and "the same input to both" in out, out
+    assert "turns a CR LF into LF: *.bin binary; for a file" in out, out
     line = re.search(r"to both: (.*) <your own command>", out)[1].replace('forge/hooks/git/pre-push "$@"', "cat") + " cat"
     for refs in (b"", b"a b\nc d\n"):  # an empty line for no ref is a line the forge's hook refuses
         assert subprocess.run([shutil.which("sh"), "-c", line], input=refs, capture_output=True, check=True).stdout == refs * 2
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 8a32d5d50..34aadd170 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -207,7 +207,9 @@ def verdict(old, new, mine, theirs):
     if old is None:
         if mine is None:
             return "new", theirs, new
-        return ("recorded", mine, new) if same(mine, theirs) else ("refused", mine, None)
+        if not same(mine, theirs):
+            return "refused", mine, None
+        return "recorded" if mine == theirs else "replace", theirs, new  # a CR LF its commits hold would stay in them
     if mine is None:
         return "absent", None, new
     if same(mine, theirs):
diff --git a/forge/tools/install_joins.py b/forge/tools/install_joins.py
index b2f90a9e7..ffeb5441c 100644
--- a/forge/tools/install_joins.py
+++ b/forge/tools/install_joins.py
@@ -16,8 +16,10 @@ import ties
 
 ATTRIBUTES = ".gitattributes"
 # the forge hashes and counts its working files, so these are LF in git and on the disk of every system, and so are the
-# project's own files beside them: git folds a CR LF before it is committed. A binary file keeps its bytes
+# project's own files beside them: git folds a new CR LF, one the commits hold already stays. A file with a zero byte keeps its bytes
 OWN_LINES = ("forge/**", ".claude/**", ".codex/**", "CLAUDE.md", "AGENTS.md", "logs/journal/**")
+# a line of the project's that keeps a CR LF; not one of git LFS, which commits a text of its own
+KEEPS = re.compile(r"\s*[^#\s](?!.*\sfilter=lfs(?!\S)).*\s(-text|-crlf|binary|eol=crlf)(?!\S)")
 BOM = b"\xef\xbb\xbf"
 
 
@@ -71,7 +73,11 @@ def _below(path, mine, theirs):
 def _attributes(path, mine, theirs):
     """.gitattributes: the head's `* -text` alone would show every file of a Windows checkout as changed. mine None: none there."""
     kept = _own_lines(path, mine or b"")
-    return theirs + b"* !text\n" + kept + "".join("%s text=auto eol=lf\n" % name for name in OWN_LINES).encode(), []
+    held = [line.strip() for line in kept.decode("utf-8", "replace").split("\n") if KEEPS.match(line)]
+    notes = ["your lines of %s give way to the forge's in forge/, .claude/, .codex/ and logs/journal/, where git turns a CR "
+             "LF into LF: %s; for a file of yours there that needs it: after the write put the line again at the end of %s, with the "
+             "file's path" % (path, "; ".join(held), path)] if held else []
+    return theirs + b"* !text\n" + kept + "".join("%s text=auto eol=lf\n" % name for name in OWN_LINES).encode(), notes
 
 
 def _by_key(path, mine, theirs):
```

## Applied by the Lead

The patch as it stands, on both branches of the node; the four sentences are in the spec. The Lead read the 8 code lines against the spec: a file equal but for CR LF gets the release's bytes and is named as F3 names it; a line of the project's is found by its attribute, a git LFS line is passed over; the note is printed at the first meeting alone. Tests on the branch `w/n4-clean`: 62 and 42 passed; `ci.py --local` 0; `vulture_ratchet.py` 0. No further critic pass: the code is the critic's own, run by it, and read here by the one who did not write it; the Architect checks this ruling by a work-list record.
