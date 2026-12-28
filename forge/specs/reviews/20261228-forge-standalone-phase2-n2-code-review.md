phase 2 N2: blocker -- CI is red on Linux on two rows of the new test file (F1), and a replaced git object reaches the release (F2); the build, the split and the manifest are otherwise as written, and one patch below closes all findings

failure_class: capability (the test world was judged on Windows alone)
Subject: `git diff 888425ede 7ed95d387`, branch w/t-11380ZSB. Reviewer: critic, t-11381ZSB.

## Findings

**F1. Blocks. `test_forge_build.py::template` and `::test_against`: red on Linux.** CI run 52289809796, job `suite`: `2 failed, 4723 passed`, `test_build` and `test_against`; `crap` is red only because of it (`not judged: tests exit 1`). The rows set the executable bit in the index and not on the disk. Where the system has the bit, the scratch home is then really dirty: `1 changed or untracked general files: forge/tools/oven.py`. The build is right, the world is wrong. The mode on disk had no row either; the patch adds one.

**F2. Blocks. `forge_build.py::head`: R1 is broken by `git replace`.** Scratch home, `git replace` of the blob of `bread.py`: exit 0, the same `source`, another digest (1f48fa71ac32 for baa1122109d5), the replaced bytes shipped, nothing said. Every reader (`ls-tree`, `cat-file`, `project.read`, `secret_scan.blobs`) follows the replacement, so the one place is `head`: refuse, exit 2.

**F3. Fix before merge. The row for "another session's commit" cannot fail.** The commit that lands in `test_same_commit_same_bytes` is empty, so its tree is the same. Mutant `listed` reads `HEAD` in place of the commit: survived. With `-qam` the same mutant is killed.

**F4. Fix before merge. `forge-build.json`, step 4: "its three counts are 0" is true of a wrong commit.** `against` reads the disk (section 8 says so). Local bare repository, the commit holds a wrong `CLAUDE.md`, the disk the right one: `A 0, D 0, M 0`, beside a line `is dirty` the step does not mention. Step 3: "remove every tracked file" done by deleting files keeps the old index: `A 1, D 1, M 1` after the commit (a name changed only by case, a bit that was lost) and no line says how to mend it. With `git rm -r -q .` the counts are 0. The step names that command.

**F5. Fix before merge. `first-page.md`, Start: a person who follows it loses files.** "Copy the files of this release into the folder of your project" overwrites their `CLAUDE.md`, `AGENTS.md`, `.gitignore`, `.gitattributes`, `.claude/settings.json`; the page then says "overwrites nothing" of the second command only. Also missing: the hidden files, the `.git` of a clone, and pyflakes. In a started project, on a Python with no packages, `ci.py --local` gives `FAIL lint (exit 2)`, and the push hook runs that command.

**F6. Fix before merge. `build`: a failure after the rename.** `left_out` and `against` run after `staged`. A name in CHECKOUT that is not UTF-8: exit 2, no digest, and OUT stands. The patch moves the rename last.

**F7. Fix before merge, small.**
- `left_out`: an uncommitted `first-page.md`, `LICENSE`, secret table, `forge-build.json` or `project.json` is not named, though the release is made from it. Reproduced: silence.
- `--against ""` (an unset variable) reads as "not given": exit 0. Section 3 asks for exit 1.
- `--without` prints the steps of publishing; section 5 says such a build is a trial.
- `forge/manifest.json` tracked here: refused, but the door names `add.to`.
- No row holds "with `--without` the page's links are not judged": mutant survived. The patch gives the page a link to the part's file.

**F8. Fix before merge, duplication.** `_io.py::genv` stands and is loaded through `secret_scan`; the filter of `GIT_*` is written twice more here. `on_disk` is one expression. Both go.

## Verdict per bullet of N2

- sections 3, 4, 5; `parts` is `[]`: fit_with_fixes -- F2, F4, F6, F7
- `project_files`: fit -- `ties` prints three `boundary:` lines, all `+`: `forge/forge-build.json`, `forge/tools/forge_build.py`, `forge/tests/test_forge_build.py`; all three are the home's own
- `start_project.py`: fit -- with the table no line, without it the line; run from the built release: exit 0, `project.py check` green
- `LICENSE`: fit -- MIT, both places
- Q2: not judged here; it is being measured apart
- otherwise (a file in no edge row ships as core): fit

## Verdict per edge row (section 8)

- dirty tree, untracked file: fit_with_fixes -- F7. Missing on disk: fit
- a blob git cannot give; no git, no HEAD: fit
- a commit lands meanwhile: code fit, row F3
- OUT present, no parent, inside; made by another run: fit -- `place_of`, today's texts
- the build is cut: fit
- a part another needs: fit, no part yet
- `--without` a wrong word, twice: fit
- a file of two parts, of none, outside both lists; `keys`; a part's file absent: fit
- `add.from`, `add.to`: fit; the door for the manifest F7
- marker absent, twice, file absent: fit
- link, submodule; path outside; names by case or dot: fit
- Cyrillic: fit. A name the system cannot write: fit
- line ends; two builds; two commits: fit on Windows (33d79201cb8b, equal to yours)
- `VERSION`; the tag: fit
- CHECKOUT: fit_with_fixes -- F4, F6, F7
- the project named by a general file: fit, `ties` green
- links with a part left out: code fit, row F7
- refusals the table does not name (a name not UTF-8, `add.part`, a taken part id, a key twice, a fault of `project_files`, a broken page link, the changelog): fit, all fail closed

## Standing questions

- R4, the split: fit -- order of checks, texts and cleanup are the old ones, line by line; `tracked` gained two arguments with the old defaults
- manifest against section 4: fit -- read as phase 3 will: lines below the marker leave the digest equal, CR LF folds to equal, a changed file, an absent file and a page file are told apart. No file of this release holds CR LF
- against, after the printed steps on Windows: 0, 0, 0 with `git rm`. On Linux: traced, not run
- update-index line: fit -- a space, Cyrillic and an apostrophe in bash: 3 of 3 bits set. PowerShell fails on the apostrophe, cmd on any quoted name; the three real names need no quotes
- changelog, `forge/docs/README.md`: fit, true of what is built
- node N1, `two_names`: fit -- equal to the old expression for 0 to 4 names, one caller, main's CI green
- tests (Q5): fit_with_fixes -- F1, F3, F7; 231 nonblank test lines, under the code
- DUPLICATION (Q6): F8; otherwise none found: grepped git helpers, `ls-tree`, `show-toplevel`; CI `clone: 0 findings`
- CODE QUALITY (Q7): fit -- the highest complexity is `build` 16, 18 with the patch
- judgment in code (Q11): fit. CR LF (Q8): fit. Ratchet raises (Q9): none
- One road (Q12): fit -- one packer form
- siblings: fit -- `install_smoke.py` calls `package`, unchanged; no other text says who brings the table
- volume: 317 against 190. The patch leaves 315 while adding F2, F6 and F7. I found nothing else to cut without losing an edge; the estimate left out the refusals

The builder's choices: all stand. No `-x` line: safe, the counts fail closed, and `git rm` removes the cause. Hex: right, but say it in the spec. Colon and backslash on Windows alone: right, the home is checked out on Windows. `relink` only judges: right. The missing rows for a device name, a backslash and a file missing in the clone: acceptable.

class completeness: walked ways into the bytes (tree, settings, `GIT_DIR`, replace refs, a later commit), states of CHECKOUT (absent, a file, empty name, dirty, tag, itself, a name not UTF-8, OUT inside it), shells, both systems' modes.

## Replacement texts

One patch, for `git apply` at 7ed95d387 (`--check` passes). Beside it, in `forge/project/mechanisms.json`, the row of `forge_build.py`: `317 nonblank lines` -> `315 nonblank lines`.

For the Lead, in the spec:
- section 3, step 6: "sha256 of the bytes in hex"
- section 3, output: "`not in the build, HEAD is built: <n> changed or untracked files of the release: <first five>`" and "the lines of `next`, for the full build only"
- section 5, step 3: "`git rm -r -q .`" for "remove every tracked file"; step 4: "its three counts are 0 and no line says the checkout is dirty"
- section 8, a new row: "| An object replaced by `git replace` | exit 2; door: `git replace -d` | R1 |"

replacement texts: F1 to F8 re-read; not re-read: none. Patch run on Windows: clean home, replaced blob, dirty sources, empty, absent and wrong CHECKOUT, a name not UTF-8, a tracked manifest, the release steps on the bare repository. The Linux half of F1 is traced, not run: its control is the next CI run.

```diff
diff --git a/forge/forge-build.json b/forge/forge-build.json
index b430db4df..bd5d08cba 100644
--- a/forge/forge-build.json
+++ b/forge/forge-build.json
@@ -9,6 +9,6 @@
  "next": [
   "1. The Architect reads forge/forge-words.yaml whole: those words will stand in a public repository.",
   "2. The owner gives the word for this version.",
-  "3. In a fresh clone of the release repository, its tags with it: build OUT --against CHECKOUT first, then remove every tracked file, copy the built folder in, git add -A, run the printed update-index line.",
-  "4. One commit: `forge <version>`, a line `owner-word: <words> <date>`, a line `digest: <64 hex>`. After the commit and before the tag, build OUT2 --against CHECKOUT from the same commit here: its three counts are 0, else no tag and no push. Then the tag v<version>, then the push."]
+  "3. In a fresh clone of the release repository, its tags with it: build OUT --against CHECKOUT first, then in the clone `git rm -r -q .`, copy the content of the built folder in, `git add -A`, run the printed update-index line.",
+  "4. One commit: `forge <version>`, a line `owner-word: <words> <date>`, a line `digest: <64 hex>`. After the commit and before the tag, build OUT2 --against CHECKOUT from the same commit here: its three counts are 0 and no line says the checkout is dirty, else no tag and no push. Then the tag v<version>, then the push."]
 }
diff --git a/forge/project/first-page.md b/forge/project/first-page.md
index 18e59ff8e..4be601c6b 100644
--- a/forge/project/first-page.md
+++ b/forge/project/first-page.md
@@ -7,14 +7,22 @@ over what cannot be undone. It keeps its records as files beside your code, in a
 ## What it needs
 
 - git
-- Python 3.12
+- Python 3.12; the check before a push also needs `python -m pip install -r forge/ci-requirements.txt`, once the files
+  below are copied
 - Claude Code or Codex
 
 ## Start
 
-Copy the files of this release into the folder of your project, without this page and the license file at the top,
-which belong to this repository (the license also travels with the forge, in its own folder). Then, with your own
-values:
+Copy the files of this release into the folder of your project, the hidden ones too (`.claude`, `.codex`,
+`.gitattributes`, `.gitignore`). Leave out this page and the license file at the top, which belong to this repository
+(the license also travels with the forge, in its own folder), and the folder `.git` if you cloned the release.
+
+Copying overwrites your files of the same name. If you have your own `CLAUDE.md`, `AGENTS.md`, `.gitattributes`,
+`.gitignore`, `.claude` or `.codex`, set them aside first. Afterwards put the lines of your two git files under the
+line `# project lines` of the new ones, and your rules for the agents into `forge/project/ROLES.md`, which the second
+command below writes. What you had in `.claude` and `.codex` under names the forge does not use can go back.
+
+Then, with your own values:
 
 ```sh
 git init -b main
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index 7ec218e96..03dec1b4e 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -33,12 +33,12 @@ HOME = {"forge/forge-build.json": json.dumps(DATA),
         ".gitignore": "logs/\n# project lines\nsrc/\n",
         ".gitattributes": "* -text\n# project lines",
         "forge/project/LICENSE": "free\n",
-        "forge/project/page.md": "[read](forge/docs/README.md)\n",
+        "forge/project/page.md": "[read](forge/docs/README.md) [loaf](forge/tools/bread.py)\n",
         "forge/project/project.json": json.dumps({**json.loads(start_project.data_text("Bakery", "en")),
                                                   "project_files": ["forge/project/**", "src/**"]})}
 SHIPPED = {**{p: t.encode() for p, t in HOME.items() if not p.startswith("forge/project/")},
            ".gitignore": b"logs/\n# project lines\n", ".gitattributes": b"* -text\n# project lines\n",
-           "forge/LICENSE": b"free\n", "README.md": b"[read](forge/docs/README.md)\n"}
+           "forge/LICENSE": b"free\n", "README.md": HOME["forge/project/page.md"].encode()}
 
 
 def git(root, *args, feed=None):
@@ -65,6 +65,7 @@ def template(tmp_path_factory):
     git(root, "init", "-q")
     git(root, "config", "core.protectNTFS", "false")  # git on Windows refuses the trailing-dot name of one row
     commit(root, HOME)
+    (root / "forge/tools/oven.py").chmod(0o755)  # the disk too: where the system has the bit, the index alone reads as a change
     git(root, "update-index", "--chmod=+x", "forge/tools/oven.py")
     git(root, "commit", "-qm", "x")
     return root
@@ -95,6 +96,7 @@ def test_build(home, tmp_path, capsys):
     files = made(tmp_path / "out")
     doc = json.loads(files.pop("forge/manifest.json"))
     assert code == 0 and files == SHIPPED, err
+    assert os.name == "nt" or os.access(tmp_path / "out/forge/tools/oven.py", os.X_OK)
     total = hashlib.sha256()
     for path in sorted(files):
         total.update(path.encode() + b"\0" + (b"1" if path == "forge/tools/oven.py" else b"0") + b"\0"
@@ -113,7 +115,7 @@ def test_build(home, tmp_path, capsys):
     commit(home, {".gitignore": HOME[".gitignore"] + "more/\n", ".gitattributes": HOME[".gitattributes"] + "\nmore binary\n"})
     assert build(capsys, home, tmp_path / "below")[1] == out  # the parts above the markers did not change
     code, lean, err = build(capsys, home, tmp_path / "core", "--without", "bread", "--without", "bread")
-    assert code == 0 and lean != out and "parts: none, the core alone" in err and manifest(tmp_path / "core")["parts"] == []
+    assert code == 0 and lean != out and "parts: none, the core alone" in err and "the next step" not in err and manifest(tmp_path / "core")["parts"] == []
     assert set(made(tmp_path / "core")) == {*files, "forge/manifest.json"} - {"forge/tools/bread.py"}
 
 
@@ -123,19 +125,20 @@ def test_same_commit_same_bytes(home, tmp_path, capsys, monkeypatch):
     (home / "forge/tools/oven.py").write_bytes(b"burnt")
     (home / "forge/new.md").write_bytes(b"x")
     (home / "forge/docs/README.md").unlink()
+    (home / "forge/project/LICENSE").write_bytes(b"paid")  # a file of the project that ships by `add`
     (home / "src").mkdir()
     (home / "src/own.txt").write_bytes(b"x")
     git(home, "config", "core.autocrlf", "true")
     real = forge_build.listed
 
     def lands(*args):
-        git(home, "commit", "-qm", "another", "--allow-empty")
+        git(home, "commit", "-qam", "another")  # its tree is not the one the build began with
         return real(*args)
     monkeypatch.setattr(forge_build, "listed", lands)
     code, out, err = build(capsys, home, tmp_path / "dirty")
     assert (code, out) == (0, clean) and made(tmp_path / "dirty") == made(tmp_path / "clean")
     assert manifest(tmp_path / "dirty")["source"] == source != git(home, "rev-parse", "HEAD")
-    assert "3 changed or untracked general files: forge/docs/README.md, forge/new.md, forge/tools/oven.py\n" in err, err
+    assert "4 changed or untracked files of the release: forge/docs/README.md, forge/new.md, forge/project/LICENSE, forge/tools/oven.py\n" in err, err
 
 
 def part(**changes):
@@ -201,6 +204,8 @@ REFUSED = {
     "no git": (lambda home: shutil.rmtree(home / ".git", onerror=lambda f, p, e: (os.chmod(p, 0o666), f(p))), [], 2, "git cannot name HEAD"),
     "against no checkout": ({}, ["--against", "{home}/forge"], 1, "is not the top"),
     "against itself": ({}, ["--against", "{home}"], 1, "is this repository"),
+    "against an empty name": ({}, ["--against", ""], 1, "is not the top"),
+    "a replaced object": (lambda home: git(home, "replace", "HEAD:forge/tools/bread.py", "HEAD:forge/tools/oven.py"), [], 2, "git replace swaps"),
 }
 
 
@@ -260,6 +265,7 @@ def test_against(home, tmp_path, capsys):
     release = shutil.copytree(tmp_path / "first", tmp_path / "release")
     git(release, "init", "-q")
     git(release, "add", "-A")
+    (release / "forge/tools/oven.py").chmod(0o644)
     git(release, "update-index", "--chmod=-x", "forge/tools/oven.py")
     git(release, "commit", "-qm", "x")
     err = build(capsys, home, tmp_path / "clean", "--against", str(release))[2]
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index c4a97f0a3..4c07a9125 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -42,15 +42,18 @@ def refuse(text, door, code=1):
 
 
 def git(root, *args):
-    env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}  # a hook's GIT_DIR would answer for another tree
-    return fb.run(["git", "--no-optional-locks", *args], root, env).stdout
+    return fb.run(["git", "--no-optional-locks", *args], root, secret_scan.HIO.genv()).stdout  # a hook's GIT_DIR would answer for another tree
 
 
 def head(root):
     try:
-        return git(root, "rev-parse", "--verify", "HEAD^{commit}").decode().strip()
+        commit = git(root, "rev-parse", "--verify", "HEAD^{commit}").decode().strip()
+        replaced = git(root, "for-each-ref", "--count=1", "refs/replace")
     except (OSError, subprocess.CalledProcessError) as exc:
         raise refuse("git cannot name HEAD: " + fb.detail(exc).partition("\n")[0], "run in a git checkout that has a commit", 2)
+    if replaced:  # every read below would give the replacement under the commit's own id
+        raise refuse("git replace swaps an object of this repository", "git replace -l, then git replace -d <each>", 2)
+    return commit
 
 
 def at_commit(root, commit, rel, door, code):
@@ -131,7 +134,8 @@ def clash(paths):
     taken = set()
     for path in paths:
         if path in taken:
-            raise refuse("%s stands twice" % fb.shown(path), "fix add.to in the data file", 2)
+            door = "the build writes it: take it out of git or of add.to" if path == MANIFEST else "fix add.to in the data file"
+            raise refuse("%s stands twice" % fb.shown(path), door, 2)
         taken.add(path)
     names = {}
     for path in paths:
@@ -263,11 +267,11 @@ def write(stage, files):
         raise refuse("the system did not keep the name %s" % fb.shown(lost[0]), "rename the file")
 
 
-def left_out(root, commit, own):
-    """The general files whose working state is not the commit's."""
+def left_out(root, commit, own, sources):
+    """The general files, and the project's own a release is made from, whose working state is not the commit's."""
     raw = git(root, "diff", "--name-only", "--no-renames", "-z", commit) + git(root, "ls-files", "-z", "--others", "--exclude-standard")
     return sorted({name for name in raw.decode("utf-8", "replace").split("\0")
-                   if name and project.covers(ties.GENERAL, name) and not project.covers(own, name)})
+                   if name in sources or name and project.covers(ties.GENERAL, name) and not project.covers(own, name)})
 
 
 def release_checkout(root, checkout, version):
@@ -279,7 +283,7 @@ def release_checkout(root, checkout, version):
         top = git(checkout, "rev-parse", "--show-toplevel").decode().strip()
     except (OSError, subprocess.CalledProcessError):
         top = None
-    if not top or not os.path.samefile(top, checkout):
+    if not (checkout and top and os.path.samefile(top, checkout)):
         raise refuse("%s is not the top of a git checkout" % fb.shown(checkout), "name a clone of the release repository")
     if common(checkout) == common(root):
         raise refuse("%s is this repository, its v* tags are not the forge's" % fb.shown(checkout), "name a clone of the release repository")
@@ -287,17 +291,9 @@ def release_checkout(root, checkout, version):
         raise refuse("the tag v%s exists in %s" % (version, fb.shown(checkout)), "raise forge/VERSION and the changelog")
 
 
-def on_disk(path):
-    try:
-        with open(path, "rb") as handle:
-            return handle.read()
-    except OSError:
-        return None
-
-
 def against(files, checkout):
     """The lines that say how CHECKOUT differs from the built files; nothing is changed there."""
-    held = fb.tracked(".", checkout, {k: v for k, v in os.environ.items() if not k.startswith("GIT_")})
+    held = fb.tracked(".", checkout, secret_scan.HIO.genv())
     built = {path: (executable, raw) for path, executable, raw, _ in files}
     lines = ["%s is dirty: its tracked names are compared with the bytes on its disk" % fb.shown(checkout)] \
         if git(checkout, "status", "--porcelain").strip() else []
@@ -305,8 +301,8 @@ def against(files, checkout):
     gone = ["D " + path for path in sorted(held.keys() - built.keys())]
     changed = []
     for path in sorted(built.keys() & held.keys()):
-        executable, raw = built[path]
-        if on_disk(os.path.join(checkout, path)) != raw:
+        (executable, raw), there = built[path], Path(checkout, path)
+        if not there.is_file() or there.read_bytes() != raw:
             changed.append("M " + path)
         elif executable != (held[path][0] == "100755"):
             changed.append("M mode " + path)
@@ -320,7 +316,7 @@ def build(root, out, without=(), checkout=None):
     out = fb.place_of(out, Path(root).resolve())
     commit = head(root)
     data, own, version = settings(root, commit)
-    if checkout:
+    if checkout is not None:
         release_checkout(root, checkout, version)
     tree = listed(root, commit)
     rows = chosen(tree, own, data, without)
@@ -335,16 +331,16 @@ def build(root, out, without=(), checkout=None):
     parts = [{key: part[key] for key in ("id", "gives", "keys")} for part in data["parts"] if part["id"] not in without]
     top = {"schema": "forge-manifest/1", "version": version, "source": commit, "digest": digest, "parts": parts}
     files.append((MANIFEST, False, manifest(top, files), "core"))
-    fb.staged(out, lambda stage: write(stage, files))
     said = ["version %s, commit %s, %d files, parts: %s"
             % (version, commit[:12], len(files), ", ".join(part["id"] for part in parts) or "none, the core alone")]
-    dirty = left_out(root, commit, own)
+    dirty = left_out(root, commit, own, {DATA, project.REL, *(add["from"] for add in data["add"])})
     if dirty:
-        said.append("not in the build, HEAD is built: %d changed or untracked general files: %s"
+        said.append("not in the build, HEAD is built: %d changed or untracked files of the release: %s"
                     % (len(dirty), ", ".join(map(fb.shown, dirty[:5]))))
     said += ["absent: %s: this is legal only with a pre-release mark" % path for path in absent]
     said += against(files, checkout) if checkout else ["versions of the release checkout not judged: no --against"]
-    print("\n".join(said + data["next"]), file=sys.stderr)
+    fb.staged(out, lambda stage: write(stage, files))  # last: what fails above leaves nothing at OUT
+    print("\n".join(said + ([] if without else data["next"])), file=sys.stderr)
     return digest
 
 
```

## Trail

Read: the spec, sections 1 to 5, 8 to 10; the whole diff; `project.py`, `ties.py`, `secret_scan.py::blobs`, `_io.py::genv`, `product_docs.py::relink`; the verdict on N1.

```
control: pytest -k "test_build or same_commit"            2 passed, 52 deselected in 6.96s
probe 1: listed(): commit -> "HEAD"                        outcome: survived
probe 2: links() judged with --without too                 outcome: survived
probe 3: probe 1 on the patched tree (control 1 passed)    outcome: killed (AssertionError on the exit code)
build at 7ed95d387                                         139 files, 33d79201cb8b...
steps, git rm      before A 136, D 2, M 3                  after the commit A 0, D 0, M 0
steps, files deleted                                       after the commit A 1, D 1, M 1
wrong commit, right disk                                   is dirty; A 0, D 0, M 0
ci.py --local, Python with no packages                     FAIL lint (exit 2); failed: lint
patched: narrow rows                                       15 passed; 7 passed; 11 passed (overlapping)
patched: refs, words, ties, size, vulture, clone, lint     exit 0 each
CI 52289809796                                             suite red: tests exit 1, crap exit 3 (not judged)
```

The subject's worktree: `git status --porcelain` empty at the end.
