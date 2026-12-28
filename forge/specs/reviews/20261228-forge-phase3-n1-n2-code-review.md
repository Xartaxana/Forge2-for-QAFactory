# Code review: phase 3, nodes N1 and N2 (t-11435ZSB)

Reviewed: `C:/QAFactory/forge2-wt/ph3` at cc952ae36. N1 = `d4b8882f2..e9d8de8b2`, N2 = `1d46b0668`.

N1: blocker -- `against` answers `A 0, D 0, M 0` for a release checkout whose commit holds other bytes (3); fixes 4, 5, 6, 8
N2: blocker -- a line both pages hold can vanish with no clash and no word (1); a hook can change its matcher in silence (2); fixes 7, 8, 9
failure_class: N1 capability; N2 spec (section 4: "never below 0" in the guard's formula, and `hook_entries` as the measure of a hook)
class completeness: loss, doubling, clash label over own, shared, blank and JSON lines; for `against` disk, index mode and bytes, link, submodule, filter, foreign env

## Verdict per edge

1 manifest: fit_with_fixes -- 25 malformed forms refused by name, unknown keys pass; `version`, `digest`, `source` absent or of another form pass (4)
2 build of one commit: fit -- 152 files before, 153 after; the one new file and the changed digests are files of the node, 15 rows gained `by`, nothing else
3 against: blocker -- link, folder on the way, submodule, mode are told; bytes of the index are not (3)
4 foreign git environment: fit -- `--against` under foreign GIT_* names gives the clean counts, the node's test the same digest; `prove` judged by reading (`genv` reaches each call)
5 prove's lines: fit_with_fixes -- 5, 6
6 must and next: fit -- a missing `must` path refuses a pre-release too; the printed step holds pre-push's OWNER_LINE and a filled line matches its OWNER
7 no line lost or doubled untold: blocker -- 1, 7
8 odd texts: fit -- CR LF, no last end, empty, equal texts, a mark-like line of each of the four signs, U+2028, lone CR, a 5 MB line; NUL, not UTF-8 and the separator are Cannot. A line ending CR CR LF makes `lost` name lines falsely: it stops, safe
9 git: fit -- absent or a broken config: Cannot; conflictStyle zdiff3 and merge, diff.algorithm, autocrlf, eol, renormalize change nothing
10 JSON: blocker -- valid JSON always or a fault, but 2
Tests (Q5): fit_with_fixes -- 3 mutants killed; no row held 1, 2, 3. Lines of test to code on both nodes: 236 to 364
Duplication (Q6): fit -- none found: grep of `merge-file`, `manifest_fault|FILE_ROW`, CR LF folding over forge/tools, hooks, tests
Code quality (Q7): fit -- none found: no function over 60 lines
Seams, one road, role judgment, hygiene (Q3, Q12, Q11, Q8): fit -- one manifest reader, one blob reader, the commit scan's environment as before, LF kept. No `factory/` file in the diff.
Ratchets (Q9): no CI run; the branch is on no remote branch; to be read on the pull request

## Findings

**1. Blocks. `forge/tools/page_merge.py:103` and `:144`: a rule both pages hold vanishes.** Base `R b c R`, project `b c R`, release `R b c` (each removed another copy).
Output: `b c`, no clash, `Lost((), ())`, counts 0, 0, 0. The plan would say nothing. The formula gives 1 + 1 - 2 = 0. In my random run 30 clean joins and 10 with clashes of 3,600 did this (33 of these 40 with a rule-like line, 7 with a table separator); 0 with unique lines.
Fix: a non-blank line both pages hold stands at least once, else Cannot; `lost` the same. The door works: with the release's text taken the next run is clean (run). The spec's sentence is below.

**2. Blocks. `forge/tools/page_merge.py:170`: a hook under another matcher reads as unchanged.** Base: group `Bash` with hook a. Project: that group's matcher narrowed to `Mm37`. Release: a new group `Bash` with hook t348 before it.
Output: clean, `json_fault` `""`, yet t348 runs under `Mm37` and a under `Bash` again: the project's choice is undone and the release's hook does not fire.
Of 1,000 random pairs of edits 67 joined clean this way on a small file and 39 on this repository's `settings.json`; with a clash 15 and 18 more.
Fix: the entry is counted with its group's other keys. After it: 0 such, and the good joins stay 763 and 841, so no new false stop there.

**3. Blocks. `forge/tools/forge_build.py:288`: the disk is compared, the commit is not.** Two inputs, both with a clean status and `A 0, D 0, M 0`: (a) HEAD holds `9.9.9` in `forge/VERSION`, the file is `--assume-unchanged`, the disk has the built bytes; (b) a `filter` in the clone's `.git/info/attributes` turns `alpha` to `omega` on `git add`: the commit holds `1.0.0-omega.1`.
The tag then goes on a wrong tree. Fix: the index's blob id must be the id of the built bytes; the new line is `M staged <path>`.

**4. Fix before merge. `forge/tools/release_manifest.py:57`:** a manifest with no `version`, `digest: null`, a 63-digit digest or `version: "v1"` is trusted. N3a reads all three keys first. Fix: their form is judged. (That the digest fits the rows stays N3a's: a project's rows differ by design.)

**5. Fix before merge. `forge/tools/forge_build.py:381`:** only a line that begins with `not judged` is told. `cuts not judged: no base` and `ties: not judged here: forge_home is false` in an entry of many rows print nothing: `noted` gave `['ok   x  1.0 s']`. The row reads as green. Fix: the words anywhere in the line, with the row's id.

**6. Fix before merge. `forge/tools/forge_build.py:414`:** with `--no-tests` it prints that the tests "run on the first alone"; they ran on neither. Fix in the patch.

**7. Fix before merge, the Lead's decision. `forge/tools/page_merge.py:145`: a line both sides added at two places stands twice, untold.** Base `a b c`, project `R a b c`, release `a b c R` -> `R a b c R`, no clash, `Lost` empty: a rule the project had sent upstream. The spec allows x + z - y = 2, edge 7 of the dispatch does not. The patch adds `Lost.twice`; N3a prints `stands twice: <page>: <line>`, not for the two JSON pages.

**8. Fix before merge. Cost rows, `forge/project/mechanisms.json:88`:** `forge_build.py` says 407 lines, it had 410; the patch sets both changed rows. `page_merge.py` has no row in `forge/mechanisms.json`, though section 12 gives its text: it comes with N3a's commit.

**9. Low, does not block. `forge/tools/page_merge.py:88`:** in 1 of 3,600 random pages the clash's line number was wrong (project of 3 lines, `line` 4, for a repeated blank line). The three texts beside it were right; no fix offered.

Spec sentence, section 4, after "(never below 0)": `, and at least once where both pages hold it`.

## Seam and class notes

- The guard against the join laid one line off: not passed in 3,600 pages. No line held by the project alone vanished, no new line of the release went without its clash. Finding 1 is a hole of the count, not of the shift.
- `_astray` alone does not see a line both sides came to by different roads (1 of 3,600); `lost` does. So N3a must call `lost` on every page, clean ones too; there a missing blank line also stops.
- A file symlink was not made on this Windows; judged by index mode 120000 and by a junction above the file.
- The builders' reports were not given to me: their `similar:`, `friction:` and red-before lines are not judged.

## Spot-checks

- "Every row equal but for the node's files": reproduced by two builds; the whole digest changed with them.
- replacement texts: 1 to 8 re-read and run; the spec sentence re-read; not re-read: none. Inputs traced after the patch: finding inputs 1 to 7, a clean checkout (`A 0, D 0, M 0`), a foreign environment (the same), a submodule (`M mode`).

## Trail

- Tests at cc952ae36, in a clone: `test_page_merge.py` 24 passed; `test_forge_build.py` 73 passed in 203 s; `test_start_project.py` 75 passed.
- Mutants by `mutate_once.py`, in the clone, control green: the loss half of `_astray` off -> killed (`neighbour-lost`); `casefold` off in `_twice` -> killed; `M link` off -> killed. A fourth call was a slip of mine (`outcome: invalid`, nothing run), one over the cap of three.
- Random control: hidden identity of each line, 3 to 14 lines, 1 to 4 edits a side, seed 11, 1,200 pages for each of three alphabets. Cannot 139, 122, 86 at cc952ae36; 139, 153, 93 with the patch. With it findings 1 and 7 give 0, but for 4 doubled table separators, left out on purpose.
- `prove` on cc952ae36: exit 1, `prove: red: suite, first commit`. This machine has neither pytest-xdist nor coverage (`unrecognized arguments: -n --dist`, `coverage not importable`), so the tests in a built release are not judged here; every other step was `ok`. Some of my runs overlapped with it and with the patch's test run, against "one run at a time".
- Patch: applied to a fresh clone of cc952ae36 (`git apply --check` clean). `test_page_merge.py` 25 passed, `test_start_project.py` 78 passed; `test_forge_build.py` 73 passed before finding 5's hunk, its 12 `prove` and link rows passed after it.
- Read: both diffs, the spec, the measure, the other vendor's part one, the helpers they call, `ci.py` 395 to 560.

## Patch against cc952ae36

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 7d34ede05..b06b106a5 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -86,7 +86,7 @@
 {"id": "forge/tools/ties.py", "protects": "a general file does not name the project it lives in.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "111 nonblank lines, one read of each general file per run.", "pays": "the author who rewords or moves a line.", "detector": "the rows of `test_ties.py`, in the CI job `tests`; the critic reads the `boundary:` lines.", "skip": "the CI row `ties`."},
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "256 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
-{"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "96 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
+{"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "102 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
 {"id": "forge/secret-patterns.yaml", "protects": "no secret is committed", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "read at each commit", "pays": "whoever commits", "detector": "the commit hook refuses when it is absent", "skip": "the key `secret_patterns` names another"}
diff --git a/forge/project/mechanisms.json b/forge/project/mechanisms.json
index 055f8c6b7..6f62ba67b 100644
--- a/forge/project/mechanisms.json
+++ b/forge/project/mechanisms.json
@@ -85,6 +85,6 @@
 {"id": "forge/tools/tlc.py", "protects": "a TLC run uses the pinned release of tla2tools.jar and nothing else (its SHA-256 is checked before java starts); every main run ends clean with its listed actions fired, and every control ends in the violation of the one invariant its row names.", "origin": "none -- prediction: a jar downloaded with no pin would run unreviewed code in CI; record L-677NVY.", "cost": "136 nonblank lines (read: grep -c . forge/tools/tlc.py); one java process per row of runs.json, 25 s for the whole command on 4 cores (record L-677NVY).", "pays": "CI time.", "detector": "forge/tests/test_tlc.py in the CI tests job; a hash mismatch, a failed download, a missing java or a malformed list is exit 2, a run that ends otherwise is exit 1: both are a red tlc job.", "skip": "only the `tlc` row of forge/project/ci-jobs.json calls it; with no java it says it cannot judge and never passes."},
 {"id": "forge/tools/replay.py", "protects": "a claim of the writers model is checked against the real dispatch.py, journal.py, worklist.py and git, and a counterexample of TLC can be replayed on them by one command, judged from exit codes and raw files (record L-677NVY).", "origin": "review t-11119NVY: its E1 is invisible when read through journal.py::states, and its finding 12 names three concurrent tests that pass with the lock gone.", "cost": "841 nonblank lines (read: grep -c . forge/tools/replay.py); a trace not judged under parallel load is replayed alone once; forge/tests/test_writers_model.py, which replays the traces, each in temporary clones, took 6.7 to 7.5 s in three runs on 4 cores in the cloud session (record L-677NVY), and 64 to 66 s in two runs on the owner's Windows computer (the builder's hand-back of t-11184YTF, 27.12.2026); the CI tests job prints no time per file.", "pays": "CI time; whoever renames a wrapped function (journal.py::judge, ::append_bytes, ::take_lock, ::tag_of, worklist.py::now_ts, ::save) or changes an exit code of the three tools.", "detector": "forge/tests/test_writers_model.py::test_a_missing_protection_shows replays traces with the lock or the tag taken out and demands red, so a replayer that sees nothing is red.", "skip": "the CI tests job replays every trace of the folder; by hand on a red tlc job, on discipline: no code asks for it, no detector."},
 {"id": "forge/models/writers/joint.json", "protects": "every action, invariant and control of the writers model names the code it abstracts and the test that drives it, so a renamed or removed function, test, invariant or trace is seen.", "origin": "none -- prediction: a proof about a model alone says nothing about the code (record L-677NVY).", "cost": "60 lines of data, read by one test and by replay.py --joint.", "pays": "whoever renames a function of the protocol or changes the model edits its row; dispatch.py context lists the file as a reader of the three tools.", "detector": "forge/tests/test_writers_model.py::test_joint_file in the CI tests job; none for a row whose names exist and whose meaning is wrong: the code critic reads it.", "skip": "the CI tests job runs the test on every pull request and every push to main."},
-{"id": "forge/tools/forge_build.py", "protects": "a release holds what one commit holds, each file with digest and part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "407 nonblank lines, seconds per run", "pays": "the Lead, per release", "detector": "`test_forge_build.py`; CI `release-tree`", "skip": "a folder copied by hand: no manifest, no update"},
+{"id": "forge/tools/forge_build.py", "protects": "a release holds what one commit holds, each file with digest and part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "417 nonblank lines, seconds per run", "pays": "the Lead, per release", "detector": "`test_forge_build.py`; CI `release-tree`", "skip": "a folder copied by hand: no manifest, no update"},
 {"id": "forge/forge-build.json", "protects": "what a release adds, cuts and calls a part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "20 lines", "pays": "who adds a part", "detector": "the build refuses a broken row", "skip": "no"}
 ]}
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index 7c832a9c8..1c4cd4915 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -327,6 +327,12 @@ def test_a_link_a_mode_and_a_foreign_git(home, tmp_path, capsys, monkeypatch):
     blob = git(release, "rev-parse", ":forge/LICENSE")
     git(release, "update-index", "--cacheinfo", "120000,%s,forge/LICENSE" % blob)  # the disk holds the built bytes
     git(release, "commit", "-qm", "x")
+    version = release / "forge/VERSION"  # the commit holds other bytes than the disk, and git is told not to look
+    raw = version.read_bytes()
+    version.write_bytes(b"9.9.9\n")
+    git(release, "commit", "-qm", "y", "forge/VERSION")
+    git(release, "update-index", "--assume-unchanged", "forge/VERSION")
+    version.write_bytes(raw)
     shutil.move(release / "forge/docs", tmp_path / "docs")
     link(release / "forge/docs", tmp_path / "docs")
     other = tmp_path / "other"
@@ -334,7 +340,7 @@ def test_a_link_a_mode_and_a_foreign_git(home, tmp_path, capsys, monkeypatch):
     for name, value in {"GIT_DIR": ".git", "GIT_WORK_TREE": "", "GIT_INDEX_FILE": ".git/index", "GIT_OBJECT_DIRECTORY": ".git/objects"}.items():
         monkeypatch.setenv(name, str(other / value))
     code, out, err = build(capsys, home, tmp_path / "out", "--against", str(release))
-    assert (code, out) == (0, clean) and "\nM mode forge/LICENSE\nM link forge/docs/README.md\nA 0, D 0, M 2\n" in err, err
+    assert (code, out) == (0, clean) and "\nM mode forge/LICENSE\nM staged forge/VERSION\nM link forge/docs/README.md\nA 0, D 0, M 3\n" in err, err
 
 
 PERSON = """[user]
@@ -358,7 +364,7 @@ CI = """import json, os, sys
 if "matrix" in sys.argv:
     print(json.dumps({"include": [{"id": name} for name in open("forge/tools/entries").read().split()]}))
 else:
-    print("not judged: a row\\nok   bake  1.0 s\\nnot judged: a row\\nok   loaf  1.0 s\\n7 passed in 1 s")
+    print("not judged: a row\\nok   bake  1.0 s\\ncuts not judged: a row\\nok   loaf  1.0 s\\n7 passed in 1 s")
     print("base", sys.argv[sys.argv.index("--base") + 1].strip("0") or "none", os.environ.get("GITHUB_ACTIONS"), *sys.argv[-1:])
 """
 STUBS = {"forge/tools/start_project.py": "", "forge/tools/probe.py": PROBE, "forge/tools/ci.py": CI,
@@ -368,8 +374,8 @@ STUBS = {"forge/tools/start_project.py": "", "forge/tools/probe.py": PROBE, "for
 # the arguments, the check's names, what is replaced in the module, exit, what the output holds
 PROVED = {
     "green": (["--no-tests"], ["probe.py"], {}, 0, ["tests not run: --no-tests", "ok git add: no output", "ok probe.py: said by prove", "prove: green", "not in the build",
-                                                    "ok quick, first commit: not judged: a row [bake] | not judged: a row [loaf] | 7 passed in 1 s | base none true quick\n",
-                                                    "not run on the second commit: the tests", "ok quick, second commit: "]),
+                                                    "ok quick, first commit: not judged: a row [bake] | cuts not judged: a row [loaf] | 7 passed in 1 s | base none true quick\n",
+                                                    "not run on the second commit: the tests and crap (the CI entry suite), nor on the first: --no-tests\n", "ok quick, second commit: "]),
     "a red check": (["--no-tests"], ["red.py", "probe.py"], {}, 1, ["red red.py: exit 1\nline 10\n", "ok probe.py", "prove: red: red.py\n"]),
     "with tests": ([], ["probe.py"], {}, 0, ["ok suite, first commit: ", "prove: green"]),
     "nothing but the suite": (["--no-tests"], ["probe.py"], {"entries": "suite"}, 1, ["red the entries of ci.py matrix: suite\n"]),
diff --git a/forge/tests/test_page_merge.py b/forge/tests/test_page_merge.py
index c887706f9..a93588ced 100644
--- a/forge/tests/test_page_merge.py
+++ b/forge/tests/test_page_merge.py
@@ -102,6 +102,7 @@ def test_random(tmp_path):
 @pytest.mark.parametrize("base,mine,theirs,line", [
     pytest.param("a b c d", "a b c2 d", "a n b d", "b", id="neighbour-lost"),
     pytest.param("c i h", "c m h", "i h t c", "c", id="moved-line-twice"),
+    pytest.param("r b c r", "b c r", "r b c", "r", id="each-side-took-out-another-copy"),
     pytest.param("a . c d", "a . c2 d", "a n . d", None, id="blank-lost"),
 ])
 def test_astray(base, mine, theirs, line):
@@ -122,12 +123,16 @@ def hooks(*commands):
 # stands though a side took it out; a JSON result has no key twice
 def test_lost():
     base, mine, theirs = page("a b c"), page("a b c own"), page("a c new")
-    assert pm.lost(mine, base, theirs, page("a c own new")) == ((), ())
-    assert pm.lost(mine, base, theirs, page("a b c own")) == ((("new", 1),), (("b", 1),))
-    assert pm.lost(page("a n"), page("a"), page("a n n"), page("a n")) == ((("n", 1),), ())  # both added: the larger count
+    assert pm.lost(mine, base, theirs, page("a c own new")) == ((), (), ())
+    assert pm.lost(mine, base, theirs, page("a b c own")) == ((("new", 1),), (("b", 1),), ())
+    assert pm.lost(page("a n"), page("a"), page("a n n"), page("a n")) == ((("n", 1),), (), ())  # both added: the larger count
+    assert pm.lost(page("b c r"), page("r b c r"), page("r b c"), page("b c")) == ((("r", 1),), (), ())  # both pages hold it
+    assert pm.lost(page("n a b"), page("a b"), page("a b n"), page("n a b n")) == ((), (), (("n", 1),))
     old, both = hooks("old"), hooks("old", "theirs")
     assert pm.json_fault(hooks("mine", "old"), old, both, hooks("mine", "old", "theirs")) == ""
     assert pm.json_fault(hooks("mine", "old"), old, both, hooks("old", "theirs")) == 'hook entry gone: Stop {"command": "mine"}'
+    narrow, wide = (old.replace(b'{"hooks": [{', b'{"matcher": "%s", "hooks": [{' % word) for word in (b"Edit", b"Bash"))
+    assert pm.json_fault(narrow, wide, wide, wide) == 'hook entry gone: Stop {"matcher": "Edit"} {"command": "old"}'
     assert "duplicate key" in pm.json_fault(old, old, old, b'{"hooks": {}, "hooks": {}}')
 
 
diff --git a/forge/tests/test_start_project.py b/forge/tests/test_start_project.py
index 43f9910b8..0023231f5 100644
--- a/forge/tests/test_start_project.py
+++ b/forge/tests/test_start_project.py
@@ -251,7 +251,8 @@ FILES = [{"path": path, "sha256": "0" * 64, "part": word}
 
 
 def manifest(**changes):
-    return json.dumps({"schema": "forge-manifest/1", "parts": PARTS, "files": FILES, **changes}).encode()
+    top = {"schema": "forge-manifest/1", "version": "1.0.0", "source": "0" * 40, "digest": "0" * 64}
+    return json.dumps({**top, "parts": PARTS, "files": FILES, **changes}).encode()
 
 
 def row(**changes):
@@ -273,6 +274,9 @@ def row(**changes):
     (manifest(parts=[dict(PARTS[0], keys={"calibration_tool": "forge/a.py"})]), [], 2, "take the release again", None),
     (manifest(parts=[dict(PARTS[0], keys={"chat_language": "forge/api.md"})]), [], 2, "take the release again", None),
     (row(by="lines", exec=True, until="# project lines", new=None, **{"from": "1.0.0-rc.1"}), [], 0, "parts: api, other-vendor\n", "forge/a.py"),
+    (manifest(version="v1"), [], 2, "version: must be", None),
+    (manifest(digest=None), [], 2, "digest: must be", None),
+    (manifest(source="HEAD"), [], 2, "source: must be", None),
     (row(sha256=None), [], 2, "files: row 1: sha256", None),
     (row(sha256=7), [], 2, "files: row 1: sha256", None),
     (row(sha256="0" * 63), [], 2, "files: row 1: sha256", None),
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index 7d5e7650e..5d070677b 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -9,6 +9,7 @@ build: stdout is the digest. Exit 0 done, 1 refused, 2 cannot build here; every
 prove: build into a temporary folder, start a project there, run its checks, then its CI rows as its workflow runs them,
 on the first commit and on a second one. Exit 0 green, 1 a step is red, 2 there is no build."""
 import argparse
+import hashlib
 import itertools
 import json
 import os
@@ -285,14 +286,18 @@ def release_checkout(root, checkout, version):
         raise refuse("the tag v%s exists in %s" % (version, fb.shown(checkout)), "raise forge/VERSION and the changelog")
 
 
-def differs(checkout, path, executable, raw, mode):
-    """The line on a path both hold that is not as built, or None: the whole mode of the index, and no link on the disk."""
+def differs(checkout, path, executable, raw, mode, blob):
+    """The line on a path both hold that is not as built, or None: no link on the disk, the bytes on the disk, the whole mode of the
+    index, and the index's own blob: a filter or `assume-unchanged` of the clone commits other bytes than the disk shows."""
     there = os.path.join(checkout, path)
     if os.path.normcase(os.path.realpath(there)) != os.path.normcase(os.path.join(os.path.realpath(checkout), path)):
         return "M link " + path
     if not os.path.isfile(there) or Path(there).read_bytes() != raw:
         return "M " + path
-    return "M mode " + path if mode != ("100755" if executable else "100644") else None
+    if mode != ("100755" if executable else "100644"):
+        return "M mode " + path
+    name = hashlib.new("sha256" if len(blob) == 64 else "sha1", b"blob %d\0" % len(raw) + raw).hexdigest()
+    return "M staged " + path if blob != name else None
 
 
 def against(files, checkout):
@@ -303,7 +308,7 @@ def against(files, checkout):
         if git(checkout, "status", "--porcelain").strip() else []
     added = ["A " + path for path in sorted(built.keys() - held.keys())]
     gone = ["D " + path for path in sorted(held.keys() - built.keys())]
-    changed = [line for path in sorted(built.keys() & held.keys()) if (line := differs(checkout, path, *built[path], held[path][0]))]
+    changed = [line for path in sorted(built.keys() & held.keys()) if (line := differs(checkout, path, *built[path], *held[path][:2]))]
     lines += added + gone + changed + ["A %d, D %d, M %d" % (len(added), len(gone), len(changed))]
     modes = [shlex.quote(path) for path, (executable, _) in built.items() if executable]
     return lines + (["git update-index --chmod=+x -- " + " ".join(modes)] if modes else [])
@@ -370,16 +375,17 @@ def fault_of(argv, folder, env, log):
 
 
 def noted(said):
-    """The lines of a step's output that say a row was not judged or not run, or count tests, and its last line. A row's own
-    `not judged` words get the id of the verdict line below them: two such rows would read as one."""
+    """The lines of a step's output that say a row was not judged or not run, or count tests, and its last line. A line with
+    `not judged` anywhere in it gets the id of the verdict line below it: a row says it in its own words, two rows in the same."""
     rid, kept = "", []
     for at, line in reversed(list(enumerate(said))):
         verdict = re.match(r"(?:ok   |FAIL )(\S+)", line)
         rid = verdict[1] if verdict else rid
         if at == len(said) - 1:
             kept.append(line)
-        elif re.match(r"not judged|not run|[0-9]+ passed", line):
-            kept.append(line + (" [%s]" % rid if rid and line.startswith("not judged:") else ""))
+        elif re.match(r"(.*\b)?not judged|not run|[0-9]+ passed", line):
+            named = rid and "not judged" in line and not line.startswith("not judged here:")  # that one ends with its id
+            kept.append(line + (" [%s]" % rid if named else ""))
     return kept[::-1]
 
 
@@ -411,7 +417,8 @@ def ci_rows(folder, env, log, tests, red):
     base = "0" * 40  # what a first push gives
     for turn in ("first commit", "second commit"):
         if turn == "second commit":
-            print("not run on the second commit: the tests and crap (the CI entry %s), they run on the first alone" % SUITE, flush=True)
+            print("not run on the second commit: the tests and crap (the CI entry %s)%s"
+                  % (SUITE, ", they run on the first alone" if tests else ", nor on the first: --no-tests"), flush=True)
             made = subprocess.run(["git", "rev-parse", "HEAD"], cwd=folder, env=env, capture_output=True, text=True)
             base = made.stdout.strip() or base
             Path(folder, "product.txt").write_bytes(b"bread\n")
diff --git a/forge/tools/page_merge.py b/forge/tools/page_merge.py
index 81069fc74..0c5bacbf5 100644
--- a/forge/tools/page_merge.py
+++ b/forge/tools/page_merge.py
@@ -22,7 +22,7 @@ JSON_PAGES = (".claude/settings.json", ".codex/hooks.json")  # json_fault is for
 
 Merged = collections.namedtuple("Merged", "text clashes")  # text: bytes with LF ends; None where a clash stops
 Clash = collections.namedtuple("Clash", "line mine base theirs")  # line: 1-based, in the project's page; the rest: lines
-Lost = collections.namedtuple("Lost", "missing stands")  # each a tuple of (line, how many times)
+Lost = collections.namedtuple("Lost", "missing stands twice")  # each a tuple of (line, how many times)
 Counts = collections.namedtuple("Counts", "come yours wait")
 
 
@@ -96,11 +96,12 @@ def _line_in(mine, ours, at):
 def _astray(mine, base, theirs, out):
     """A line, blank ones aside, that the join takes from the project's page or writes once more though no side did so, else
     None. git may align one side's change a line off: a neighbour nobody touched then sits inside a clash and leaves with it,
-    and `git merge-file --ours` loses it too."""
+    and `git merge-file --ours` loses it too. Or each side took out another copy of one line: git takes out both, and a line
+    that both pages hold is gone."""
     m, b, t, o = (collections.Counter(p) for p in (mine, base, theirs, out))
     for line in dict.fromkeys(mine + theirs + out):
         x, y, z, n = m[line], b[line], t[line], o[line]
-        if line.strip() and (n < min(x, max(0, x + z - y)) or (x >= y and z >= y and n > x + z - y)):
+        if line.strip() and (n < min(x, max(z > 0, x + z - y)) or (x >= y and z >= y and n > x + z - y)):
             return line
     return None
 
@@ -133,21 +134,26 @@ def merge(mine, base, theirs, keep_mine, page="the page"):
 
 
 def lost(mine, base, theirs, text):
-    """Lost(missing, stands) of a result, counted line by line over the whole of it. missing: fewer than must stand. stands:
-    more than may stand where a side had taken the line out. After keep_mine a missing line belongs to a clash when some
-    Clash.theirs holds it (as often as they hold it); any other missing line is a failed join."""
+    """Lost(missing, stands, twice) of a result, counted line by line over the whole of it. missing: fewer than must stand. stands:
+    more than may stand where a side had taken the line out. twice: a line with a letter or a digit that both sides added, more
+    often than either page holds it (each at its own place; in a JSON page this is common and says nothing).
+    After keep_mine a missing line belongs to a clash when some Clash.theirs holds it (as often as they hold it); any other
+    missing line is a failed join."""
     pages = [_lines(raw) for raw in (mine, base, theirs, text)]
     m, b, t, out = (collections.Counter(p) for p in pages)
-    missing, stands = [], []
+    missing, stands, twice = [], [], []
     for line in dict.fromkeys(x for p in pages for x in p):
         x, y, z, n = m[line], b[line], t[line], out[line]
-        low = max(x, z) if x > y and z > y else max(0, x + z - y)
+        both = x > y and z > y
+        low = max(x, z) if both else max(1 if x and z and line.strip() else 0, x + z - y)
         high = min(x, z) if x < y and z < y else x + z - y
         if n < low:
             missing.append((line, low - n))
         if n > high and (x < y or z < y):
             stands.append((line, n - high))
-    return Lost(tuple(missing), tuple(stands))
+        if both and n > low and any(c.isalnum() for c in line):
+            twice.append((line, n - low))
+    return Lost(tuple(missing), tuple(stands), tuple(twice))
 
 
 def counts(mine, base, theirs, clashes):
@@ -168,13 +174,22 @@ def counts(mine, base, theirs, clashes):
 
 
 def _hooks(raw):
+    """The hook entries of a page, each with its event and what its group says beside `hooks`: under another matcher a hook runs
+    for other tools."""
     doc = json.loads(raw.decode("utf-8-sig"), object_pairs_hook=ratchets.one_object)
-    return collections.Counter((event, json.dumps(entry, sort_keys=True)) for event, entry in ratchets.hook_entries(doc))
+    ratchets.hook_entries(doc)  # the one judge of the shape
+    found = collections.Counter()
+    for event, groups in (doc.get("hooks") or {}).items():
+        for group in groups:
+            rest = {key: value for key, value in group.items() if key != "hooks"}
+            place = "%s %s" % (event, json.dumps(rest, sort_keys=True)) if rest else event
+            found.update((place, json.dumps(entry, sort_keys=True)) for entry in group.get("hooks") or [])
+    return found
 
 
 def json_fault(mine, base, theirs, text):
-    """"" when the result of a JSON_PAGES page parses with no key twice and holds each hook entry either side added, else
-    what failed. A side that does not parse fails too: what it added cannot be told."""
+    """"" when the result of a JSON_PAGES page parses with no key twice and holds each hook entry either side added, under
+    its own matcher, else what failed. A side that does not parse fails too: what it added cannot be told."""
     read = []
     for name, raw in zip(NAMES + ("result",), (mine, base, theirs, text)):
         try:
diff --git a/forge/tools/release_manifest.py b/forge/tools/release_manifest.py
index 381225d87..48abb1b45 100644
--- a/forge/tools/release_manifest.py
+++ b/forge/tools/release_manifest.py
@@ -17,6 +17,9 @@ VERSION_FORM = re.compile(r"[0-9]+\.[0-9]+\.[0-9]+(-[0-9a-z]+(\.[0-9a-z]+)*)?")
 SHA256 = re.compile(r"[0-9a-f]{64}")
 PARTS = project._list(project._row(id=project._word, gives=project._text,
                                    keys=lambda v: "" if isinstance(v, dict) else "must be an object"), project._by_id)
+# the keys above `files` that an update reads: (key, its form, what it must be)
+HEAD = (("version", VERSION_FORM, "must be <n>.<n>.<n>[-<word>[.<word>]*]"), ("digest", SHA256, "must be 64 lower-case hex digits"),
+        ("source", re.compile(r"[0-9a-f]{40}|[0-9a-f]{64}"), "must be the full id of a commit"))
 # the keys a row may lack; a key named nowhere here is passed over, so a later release may add one
 OPTIONAL = {"exec": lambda v: v is True, "by": lambda v: v == BY_LINES, "until": lambda v: v == ties.HEAD_LINE,
             "from": lambda v: isinstance(v, str) and bool(VERSION_FORM.fullmatch(v))}
@@ -58,6 +61,9 @@ def fault(doc):
     """Why a manifest cannot be trusted, or ""."""
     if not isinstance(doc, dict) or doc.get("schema") != SCHEMA:
         return "not an object of the schema %s" % SCHEMA
+    for name, form, must in HEAD:
+        if not (isinstance(doc.get(name), str) and form.fullmatch(doc[name])):
+            return "%s: %s" % (name, must)
     for name, judge in (("parts", PARTS), ("files", project._list(_row_fault))):
         why = judge(doc.get(name))
         if why:
```
