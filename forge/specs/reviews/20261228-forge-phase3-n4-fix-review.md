# Code review: the fix of the first meeting (t-11472ZSB)

Reviewed: 60d387d2a..a3b48df79, in clones. The worktree moved to f5cb51ea9 while I read; the reviewed files are the same there and the patch applies to both. **a3b48df79 has no CI run** (`gh run list --commit`: empty; PR 375 was merged without it), so it needs a pull request of its own before the accept.

the fix diff: blocker -- 1; with the patch below and a green CI run I know of nothing that blocks
tests: fit_with_fixes -- rows for 1 to 4 are in the patch
failure_class: spec (1: row F12; 2: the sentence on names; 4: row `--part`), capability (3, 5)
class completeness: the surface is whose line ends and names `.gitattributes` holds, and when. Walked: install, update, fresh Windows clone, hand copy, own files in `.claude/`, `.codex/`, `forge/`, `logs/journal/`; axis 1: start_project (its projects have `* -text`: not touched), install, install_joins

## Findings

1. **High, blocks. `install.py:209` `verdict`, `install_joins.py:44` `_above`.** CR LF gets committed after all. World: Windows, autocrlf, a hand copy of this release with a rule of the project's own above the forge's in `CLAUDE.md`, own `.gitattributes`. The files are CR LF on disk and `recorded` as they stand; then `-text` comes. After the printed `git add -A` 167 blobs hold CR LF, `forge/tools/cloud_start.sh` with `env bash\r` among them. `CLAUDE.md` is this diff's own part: 60d387d2a folded it, the new early return does not. The other files were so before it: the first verdict's finding 2, on the forge's files; whether git notices at once depends on file times. Fix: such a file gets the release's bytes (as F3 does), a joined page is folded.
2. **Medium, fix before merge. `install_joins.py:70` `own_bytes`: your doubt, below.** Fix: an update adds the line.
3. **Medium, fix before merge. `install_joins.py:193`.** The pre-push line, run as printed with git-lfs. New branch: exit 0, 1 object on the remote. A deleted branch: 0. **Nothing to push: exit 1**, `refused: cannot judge pushed line 1`: `echo ""` sends an empty line. Fix: `printf "${refs:+%s\n}" "$refs"`; run again as printed: 0, 0, 0 and 1 object; a refusal still stops the push.
4. **Medium, fix before merge. `install.py:378`.** The part's file deleted and its key set to null, as the tool itself advises; `--part other-vendor` again: `set in ...: other_vendor_adapter: "forge/tools/codex_arm.py"`, and next `names forge/tools/codex_arm.py, which is not there: set it to null`. Fix: a key is set only where its file stands.
5. **Low, fix before merge. `install_joins.py:76`.** An own `forge/notes.md` gives 147 names, but what the forge writes itself has none: in a fresh Windows clone the stores, `BOOT.md`, `project/`, `delivered/` and the manifest are CR LF (`BOOT.md` 555 bytes for 539). One tracked journal file takes the line `logs/journal/**` away whole. Fix: a constant of what the forge writes; those are never "own", and are named.

## Edge 2, the doubt

A new `.claude/skills/new/SKILL.md` has no line: `text: unspecified`.

- git shows nothing: written LF, committed LF; a fresh Windows clone has CR LF on disk and a clean status.
- install sees no edit: `same` and `holds` fold CR LF (`install.py`), `the same version, nothing changed`. `project.py::listed_bytes` compares exactly, but `rule_cuts.py` gives it commits, and blobs are LF. Store seals are taken over parsed records. The 8 checks and `ci.py --local` in that clone: green.
- **It hurts in one place:** `size_ratchet.py` counts bytes on disk. A release that brings `.claude/agents/tester.md`: the plan says `rules_worker: 51147 of 50000: put a ceiling`; with 51147 written there, a fresh Windows clone is red, `51351 > ceiling 51147`, and its pre-push refuses. With the patch: 51147, exit 0.

## The seven

1 closed but for 3. 2 closed at the install, open at the update (2). 3 closed. 4 closed, but the page kept whole keeps its CR LF (1). 5, 6, 7 closed.

## Questions

Q1 fit_with_fixes -- 2, 4
Q2 fit_with_fixes -- 4
Q3 fit
Q4 blocker -- 1 is the sibling of the first verdict's 2
Q5 fit_with_fixes -- no row noticed whether an own file is kept out of the names (`p not in own`), nor ran the printed line. The dropped rows: as the first verdict said. Patch: 13 test lines, 33 of code
Q6 fit -- none found: `git grep -E "[-]text|check-attr"` finds one other writer, `other_vendor.py`, for its scratch tree; the patch reuses `project.covers`
Q7 fit -- none found over 60 lines or 3 levels
Q8 fit
Q9 fit -- no ratchet raised
Q10 fit -- no `factory/` file
Q11 fit
Q12 fit -- one road each

Noted: with the patch a hand copy on Windows prints some 168 lines `line ends of ... were converted`.

**The spec's sentences that follow.** F12: "equal to N: recorded; equal but for CR LF: as F3. Else section 5". `.gitattributes`: "a folder where the project has files of its own gets the forge's files by name, those it writes itself among them, and an update adds a line for each file that comes there". `--part ID`: "its keys that are null are set where their file stands". Git hooks: "with one input given to both, and nothing where git gave nothing".
replacement texts: the patch and the four sentences, re-read; run on: an install and an update beside own files, an own file in `forge/`, a hand copy with CR LF, a part whole and not whole, the pre-push line with four inputs; not re-read: none

## Trail

- Read: install_joins.py, install.py whole; release_manifest.py, pre-push; the changed tests; parts of project.py, worklist.py, _io.py; spec sections 3, 5, 6; the first verdict.
- Control at a3b48df79: both test files, 104 passed in 80.52 s.
- probe: none -- my three calls of `mutate_once.py` gave `--test` without `::name`; each came back `outcome: invalid` before any mutant ran, and the cap of three counts them. Q5 is from reading.
- By hand: git 2.56, git-lfs 3.8, Windows; releases built by `forge_build.py build` from 60d387d2a, a3b48df79, the patch, and next releases of the last two.
- The patch, after its last edit: 104 passed in 77.58 s; `ci.py --local --base-fallback a3b48df79` exit 0; `git apply --check` passes on fresh a3b48df79 and f5cb51ea9.
- The worktree is untouched by me. Not judged: macOS, Linux (read from the blobs only).

## Patch

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index d2b871dea..9b1e2685a 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -90,8 +90,8 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "257 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "789 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
-{"id": "forge/tools/install_joins.py", "protects": "a project's own files and hooks survive an install", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "163 nonblank lines, one git call per run, one per session start with core.hooksPath unset", "pays": "who installs", "detector": "`test_install_joins.py`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "802 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install_joins.py", "protects": "a project's own files and hooks survive an install", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "172 nonblank lines, one git call per run, one per session start with core.hooksPath unset", "pays": "who installs", "detector": "`test_install_joins.py`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "316 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index ada1ed34c..a2321d94a 100644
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
@@ -666,7 +666,7 @@ def test_first_meeting(tmp_path, monkeypatch):
     def hook(command):
         return (json.dumps({"hooks": {"Stop": [{"hooks": [{"command": command}]}]}}) + "\n").encode()
 
-    own = {PAGE: b"mine\n", IGNORE: b"keep/\n", ".gitattributes": b"*.bin binary\n", ours: hook("own.py"),
+    own = {PAGE: b"mine\n", ".claude/own.md": OLD, IGNORE: b"keep/\n", ".gitattributes": b"*.bin binary\n", ours: hook("own.py"),
            ".github/workflows/ci.yml": b"name: own\n", config: b"own = 1\n"}
     for path, raw in own.items():
         put(project, path, raw)
@@ -691,6 +691,9 @@ def test_first_meeting(tmp_path, monkeypatch):
     code, out = write(project, new, *args)
     assert code == 0 and "written and checked" in out and "yours, the new version is not in: " + config in out, out
     assert "own hooks stand in .git/hooks: pre-push;" in out and "the same input to both" in out, out
+    line = re.search(r"to both: (.*) <your own command>", out)[1].replace('forge/hooks/git/pre-push "$@"', "cat") + " cat"
+    for refs in (b"", b"a b\nc d\n"):  # an empty line for no ref is a line the forge's hook refuses
+        assert subprocess.run([shutil.which("sh"), "-c", line], input=refs, capture_output=True, check=True).stdout == refs * 2
     got = work(project)
     assert got[PAGE] == b"mine\n\nrule\n" and got[IGNORE] == HEAD + b"keep/\n" and b"*.bin binary\n" in got[".gitattributes"]
     assert b"own.py" in got[ours] and b"ring.py" in got[ours] and got[config] == own[config]
@@ -700,10 +703,12 @@ def test_first_meeting(tmp_path, monkeypatch):
     before = tree(project)
     code, out = run(project, new)
     assert code == 0 and "the same version, nothing changed" in out and config in out and tree(project) == before, out
-    release(new, dict(files, **{PAGE: b"rule\nmore\n", IGNORE: b"*.bak\n# project lines\n"}), "1.1.0", lines=(PAGE, ours))
+    release(new, dict(files, **{PAGE: b"rule\nmore\n", IGNORE: b"*.bak\n# project lines\n", ".claude/new.md": NEW}), "1.1.0", lines=(PAGE, ours))
     assert write(project, new)[0] == 0
     got = work(project)
     assert got[PAGE] == b"mine\n\nrule\nmore\n" and got[IGNORE] == b"*.bak\n# project lines\nkeep/\n" and b"own.py" in got[ours]
+    assert got[".gitattributes"].endswith(b"binary\nforge/** -text\n.claude/settings.json -text\nCLAUDE.md -text\nAGENTS.md -text\nlogs/journal/** -text\n"
+                                          b".claude/new.md -text\n")
 
 
 # expected from: section 5: with tracked files and no .gitattributes the folders of the forge are kept; with none, the head alone
@@ -716,6 +721,7 @@ def test_attributes_of_none(tmp_path, tracked):
         commit(project)
     if tracked:  # a folder with a file of the project's own is not named whole: git would commit that file's CR LF
         put(project, ".claude/own.sh", OLD)
+        put(project, "logs/journal/s.jsonl", OLD)  # the forge's own, whoever committed it
         commit(project)
     release(new, {".gitattributes": HEAD, ".claude/ring.md": OLD})
     incoming = install.release_of(new)
@@ -751,5 +757,8 @@ def test_parts(tmp_path):
     commit(project)
     out = run(project, new)[1]
     assert "part api is not whole: " + api in out and "key %s of forge/project/project.json names %s" % (key, api) in out, out
+    put(project, data, work(project)[data].replace(b'"forge/api.md"', b"null"))
+    commit(project)
+    assert "set in" not in run(project, new, "--part", "api")[1]  # its file is not there
     release(new, {"forge/t": OLD, TOOL: GREEN}, "1.2.0")
     assert write(project, new)[0] == 0 and held() == ([], None)
diff --git a/forge/tools/install.py b/forge/tools/install.py
index ecd6e80fe..186d8f76a 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -206,7 +206,9 @@ def verdict(old, new, mine, theirs):
     if old is None:
         if mine is None:
             return "new", theirs, new
-        return ("recorded", mine, new) if same(mine, theirs) else ("refused", mine, None)
+        if not same(mine, theirs):
+            return "refused", mine, None
+        return "recorded" if mine == theirs else "replace", theirs, new  # its CR LF would be committed: .gitattributes keeps bytes
     if mine is None:
         return "absent", None, new
     if same(mine, theirs):
@@ -272,6 +274,7 @@ def meet(path, mine, new, release, proj, said):
         said.problems.append(str(exc))
         return "refused", mine, None
     said.notes.extend(notes)
+    after = fold(after)  # .gitattributes keeps its bytes from now on, a CR LF would be committed
     return "new" if mine is None else "same" if after == mine else "join", after, new
 
 
@@ -305,6 +308,16 @@ def judge_file(path, old, new, release, proj, keep_mine, said):
     return Row(path, act, whole, after, note), row
 
 
+def name_new(row, came, said):
+    """.gitattributes with a line for each new file in a folder it names file by file: it keeps its bytes as the others do."""
+    after = row.after and install_joins.with_new(row.after, came)
+    if after == row.after:
+        return row
+    if row.act == "yours":
+        said.notes.append("its head stays yours, the new one is not in: %s" % row.path)
+    return row._replace(act="join", after=after)
+
+
 def change(path, before, after):
     """The row of a file the tool alone writes."""
     if after is None:
@@ -375,7 +388,7 @@ def data_rows(release, proj, here, asked, rows, said):
     raw = proj.files[project.REL]
     if raw is None:
         return []
-    set_keys = {key: value for part in here if part["id"] in asked for key, value in part["keys"].items()}
+    set_keys = {key: value for part in here if part["id"] in asked for key, value in part["keys"].items() if value not in absent}
     left = had - {part["id"] for part in release.doc["parts"]}
     gone = {row["path"] for row in old.get("files", []) if row["part"] in left and row["path"] not in release.files}
     after, refused, notes = install_joins.data_file(raw, set_keys, gone, absent)
@@ -401,6 +414,8 @@ def rows_of(release, proj, keep_mine, asked=()):
             row, entry = judge_file(path, old, new, release, proj, keep_mine, said)
         rows += [row, *kept_rows(path, old, entry, release, proj)]
         entries += [entry] if entry else []
+    came = [row.path for row in rows if row.act == "new"]
+    rows = [name_new(row, came, said) if row.path == install_joins.ATTRIBUTES else row for row in rows]
     said.problems.extend(refused_files(release, rows, proj, wanted))
     rows += workflow_rows(release, proj, said) + data_rows(release, proj, here, asked, rows, said)
     head = {key: value for key, value in release.doc.items() if key != "files"}
diff --git a/forge/tools/install_joins.py b/forge/tools/install_joins.py
index 6463804f2..bc982965b 100644
--- a/forge/tools/install_joins.py
+++ b/forge/tools/install_joins.py
@@ -17,6 +17,9 @@ import ties
 ATTRIBUTES = ".gitattributes"
 # the forge hashes and counts its working files, so these keep their bytes on every system
 OWN_BYTES = ("forge/**", ".claude/**", ".codex/**", "CLAUDE.md", "AGENTS.md", "logs/journal/**")
+# what the forge itself writes there beside the release's files: never a file of the project's own
+WRITTEN = ("forge/manifest.json", "forge/remote.json", "forge/BOOT.md", "forge/*.yaml", "forge/delivered/**", "forge/project/**",
+           "forge/specs/**", "forge/archive/**", "forge/baselines/**", "logs/journal/**")
 BOM = b"\xef\xbb\xbf"
 
 
@@ -68,18 +71,26 @@ def _below(path, mine, theirs):
 
 
 def own_bytes(delivered, own):
-    """What keeps its bytes: a folder whole, or the release's files alone where the project has some of its own in it: git would
+    """What keeps its bytes: a folder whole, or the forge's files alone where the project has some of its own in it: git would
     show those as changed, and commit their CR LF."""
-    names = []
+    names, own = [], [path for path in own if not project.covers(WRITTEN, path)]
     for name in OWN_BYTES:
         folder = name[:-2]
         if name.endswith("/**") and any(path.startswith(folder) for path in own):
-            names += [path for path in delivered if path.startswith(folder)]
+            names += [path for path in (*delivered, *WRITTEN) if path.startswith(folder)]
         else:
             names.append(name)
     return names
 
 
+def with_new(raw, came):
+    """.gitattributes after a first meeting, with a line for each file that comes into a folder named file by file."""
+    held = raw.decode("utf-8", "replace").replace("\r\n", "\n").split("\n")
+    names = [line[:-len(" -text")] for line in held if line.endswith(" -text")]
+    new = [path for path in came if "* !text" in held and project.covers(OWN_BYTES, path) and not project.covers(names, path)]
+    return raw + b"\n" * (bool(new) and not raw.endswith(b"\n")) + "".join("%s -text\n" % path for path in new).encode()
+
+
 def _attributes(path, mine, theirs, names=OWN_BYTES):
     """.gitattributes: the head's `* -text` alone would show every file of a Windows checkout as changed. mine None: none there."""
     kept = _own_lines(path, mine or b"")
@@ -190,5 +201,5 @@ def hook_notes(root):
         return []
     return ['your own hooks stand in .git/hooks: %s; the forge\'s commit and push checks do not run there, CI alone judges, until '
             'yours call them: forge/hooks/git/pre-commit "$@" || exit 1; in pre-push, which must give the same input to both: '
-            'refs=$(cat); echo "$refs" | forge/hooks/git/pre-push "$@" || exit 1; echo "$refs" | <your own command>'
-            % ", ".join(names)]
+            'refs=$(cat); printf "${refs:+%%s\\n}" "$refs" | forge/hooks/git/pre-push "$@" || exit 1; '
+            'printf "${refs:+%%s\\n}" "$refs" | <your own command>' % ", ".join(names)]
```

## Applied by the Lead: another road for 1, 2 and 5

The second `spec` reject on this node: the fault was the spec's choice of `-text` (bytes by name), and the patch would add a third list. Measured first (git 2.56, `core.autocrlf` true, false, input; own files, a hand copy with CR LF, a binary file, a fresh clone): with `<path> text=auto eol=lf` every blob is LF, every checkout is LF, the binary file keeps its bytes, `git status` of the clone is clean. So one attribute replaces `own_bytes`, the names, the list of what the forge writes and the line an update would add; F12 stays as it was. Findings 3 and 4 went in as the patch has them, with their rows; a row runs git over the attribute. `test_install.py` and `test_install_joins.py`: 62 and 42 passed. A critic reads this diff (`re-review: logic`).
