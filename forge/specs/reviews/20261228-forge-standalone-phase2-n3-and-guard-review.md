phase 2 N3: fit_with_fixes -- the proof runs, stops at nothing and is green on both systems; but four of its eight `ok` lines stand over checks that judged nothing, and no line says so
guard L-717ZSB: fit_with_fixes -- every replaced object is judged by its real bytes, in the push and in the commit; one of the changed places has no row, and the build's own refusal is left without a purpose

Subjects: `ab4f00b3a..6f7271c6d` (t-11384ZSB, PR 365) and `db273dd6e` (t-11383ZSB, PR 366). Reviewer: critic, t-11385ZSB. No blocker. Four fixes, each before the merge of the branch it names. Both pull requests: `all-green` passed.

## Findings

**A1. Fix before merge. `forge/tools/forge_build.py:400`, `prove`: an unknown is printed as a pass.** The output of a green step is thrown away. In the built project `ties.py` says "not judged here: forge_home is false", `rule_cuts.py` "cuts not judged: no base", `refs.py check` "no cards yet: not judged", `ci.py check` "the list rules were not judged". The log of `release-tree` shows `ok` for each. `worklist.py check` and `size_ratchet.py` judge in part. The suite is the same: `ok tests` hides its counts, so a suite that skips nearly all is green unseen. Fix: a green step prints its last line, where these four say it and pytest gives its counts. The set of checks is the spec's and stays.

**A2. Fix before merge. `forge/project/mechanisms.json`, the two `ci:release-tree*` rows.** "About two minutes, measured" and "two minutes, estimate" are now known: 62 s and 40 s for the jobs.

**A3. Fix in the branch that lands second. `forge/tools/forge_build.py:61-65`, `head` (edge 8).** With the guard in place the refusal protects nothing. In a clone holding both branches, with the refusal off, a replaced blob, data file, tree and commit each gave the digest of the clean build; without the guard each gave another result. Its comment, "every read below would give the replacement", becomes false, and the build refuses a repository it can build. Proposed: remove it, and move its row to `test_same_commit_same_bytes`. Never before the guard is in. The decision is the Lead's, since section 8 of the spec changes with it.

**B1. Fix before merge. `forge/tools/other_vendor.py:223`.** The change has no row: no test of that tool holds a replaced object (grep `git replace` over `forge/tests`; it finds the rows in `test_hooks.py`, `test_project.py`, `test_forge_build.py`). The second critic reads the commit in this environment. One entry in the existing table closes it; the mutant is then killed. `product_docs.py:709` has no row either and needs none: its reads go through `journal.git_text`, which has one, and `ci.commit_of`, whose `rev-parse` keeps a replaced commit's own id.

## Verdict per edge

1. Section 6 and the eight edges: fit. Steps, exits 0/1/2, last 60 lines, environment, folder removed.
2. False green: fit_with_fixes -- A1. A red step is always said; a suite that collects nothing is exit 5 of pytest, so red. The built suite collects 2904 tests.
3. Cap: fit. One hung step costs 15 minutes of the job's 60; four would be cut by the job, red, with the earlier lines already flushed. After a cut pytest's workers end by themselves (measured, `-n 2`, Windows). On Windows a cut step leaves the empty project folder; the line `left on disk, remove it by hand` came and the exit was 1. A grandchild of another kind lives out its own time; whether a test starts a lasting one was not checked.
4. Own process: fit. `main` is the only caller, and it exits. In the tests what is lost is `GIT_*`, `FORGE_BASE`, `FORGE_SESSION`; the fixtures clear `GIT_*` and `FORGE_BASE` before each row anyway, so `GIT_NO_REPLACE_OBJECTS`, left set after `prove`, cannot make a guard row green.
5. Replaced objects: fit. Push: blob, commit, subtree, root tree, tag; commit: staged blob, tree of HEAD; `core.useReplaceRefs=true`; an inherited `GIT_REPLACE_REF_BASE`. All refused; without the change all but the last pass.
6. Places: fit. Not found: none that a guard rests on. Two strip `GIT_*` and lose the variable, both harmless: `replay.py::replay_all` (its own fresh clones) and `measure/mybooks/traps/trap_scan.py` (a measurement). `codex_arm.py::child_env` keeps it.
7. Tools by hand: fit. `ratchets.git`, `ci.git`, `worklist.git`, `landing.git`, `rule_cuts`, `snapshot`, `session_start.git_run`, and the witness run of `journal.py accept`, which inherits the person's environment. Each verdict is judged again on Actions, whose clone has no such refs; the snapshot and the start print are reports. The one artifact made by hand with no second judge is the forge's build, and it is covered by the guard (A3). The factory's package is built by `release.yml`.
8. The refusal in `head`: fit_with_fixes -- A3.

## Seam and class notes

class completeness: walked the kinds of object, both hooks, the two git settings, every `os.environ` and git call under `forge/`. The neighbour class is `.git/info/grafts`: a graft hides a leaking commit from the push guard (exit 0), but the push itself is refused by the remote, "missing necessary objects", and the bare remote did not hold the commit. No leak, no fix.
seams: both branches merge with no conflict; `prove --no-tests` and the touched rows are green on the merge.
one road (Q12): fit. `prove` uses `build`, `genv`; the CI rows are the general list's form.
duplication and consistency (Q6): none new. Four makers of a git environment (`_io.genv`, `journal.git_rc`, `project._git`, `other_vendor.run_adapter`) stood before; the change extends each. grep: `startswith("GIT_")`.
code quality (Q7): none found: `prove` 24 lines, no nesting over 3; no dead branch, but A3.
roles and judgment (Q11): none.
tests (Q5): fit_with_fixes -- B1. N3 has 57 lines to 62 of code. The guard's 28 to 11 is accepted by the Lead; B1 adds 2. Untested in N3: the line `left on disk`; seen in the probe, no row asked.
CI row `ties`: no `boundary:` line in either run. No `narrowed:` line.
docs lines: true for both commits.
not checked: the cap on Linux; a run of the whole suite here.

## Replacement texts

A1 (on 6f7271c6d):

```diff
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index ed2d5ead9..d8826b776 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -301,6 +301,7 @@ templateDir = no-such-template
 PROBE = """import os, subprocess, sys
 left = [k for k in ("GIT_DIR", "FORGE_BASE", "FORGE_SESSION") if k in os.environ]
 who = subprocess.run(["git", "log", "-1", "--format=%an %ae"], capture_output=True, text=True).stdout.strip()
+print("said by", who)
 sys.exit(0 if not left and who == "prove prove@example.invalid" else "%s %s" % (left, who))
 """
 STUBS = {"forge/tools/start_project.py": "", "forge/tools/probe.py": PROBE,
@@ -308,7 +309,7 @@ STUBS = {"forge/tools/start_project.py": "", "forge/tools/probe.py": PROBE,
          "forge/tools/slow.py": "import time\ntime.sleep(60)\n"}
 # the arguments, the check's names, what is replaced in the module, exit, what the output holds
 PROVED = {
-    "green": (["--no-tests"], ["probe.py"], {}, 0, ["tests not run: --no-tests", "ok probe.py", "prove: green", "not in the build"]),
+    "green": (["--no-tests"], ["probe.py"], {}, 0, ["tests not run: --no-tests", "ok git add: no output", "ok probe.py: said by prove", "prove: green", "not in the build"]),
     "a red check": (["--no-tests"], ["red.py", "probe.py"], {}, 1, ["red red.py: exit 1\nline 10\n", "ok probe.py", "prove: red: red.py\n"]),
     "no pytest": ([], ["probe.py"], {"TESTS": "-m no_such_pytest"}, 1, ["red tests: exit 1", "No module named", "prove: red: tests\n"]),
     "no end": (["--no-tests"], ["slow.py", "probe.py"], {"CAP_S": 5}, 1, ["red slow.py: no end in 5 s", "ok probe.py"]),
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index 311e1dbf7..71cb0e295 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -382,7 +382,8 @@ def fault_of(argv, folder, env, log):
 
 
 def prove(root, without=(), tests=True):
-    """Every step runs whatever the earlier ones gave; a red one is named with its last 60 lines. Returns the exit."""
+    """Every step runs whatever the earlier ones gave; a red one is named with its last 60 lines, a green one with its last:
+    there a check says what it did not judge, and pytest its counts. Returns the exit."""
     env = secret_scan.HIO.genv()
     for name in ("FORGE_BASE", "FORGE_SESSION"):
         env.pop(name, None)
@@ -397,10 +398,11 @@ def prove(root, without=(), tests=True):
             print("tests not run: --no-tests", flush=True)
         for name, argv in steps_of(tests):
             why = fault_of(argv, folder, env, log)
-            print("red %s: %s" % (name, why) if why else "ok " + name, flush=True)
+            said = log.read_bytes().decode("utf-8", "replace").splitlines()
+            print("red %s: %s" % (name, why) if why else "ok %s: %s" % (name, said[-1] if said else "no output"), flush=True)
             if why:
                 red.append(name)
-                print("\n".join(log.read_bytes().decode("utf-8", "replace").splitlines()[-60:]), flush=True)
+                print("\n".join(said[-60:]), flush=True)
     if os.path.lexists(scratch):
         print("left on disk, remove it by hand: %s" % scratch)
     print("prove: red: %s" % ", ".join(red) if red else "prove: green")
```

A2, in `forge/project/mechanisms.json`: `one CI job of its own; 62 s on Linux, 50 s of it the command (run 52297136778)`; `one Windows job of its own; 40 s, 7 s of it the command (run 52297136778)`; in the row of `forge_build.py` `379 nonblank lines` (375 after A3).

A3 (after A1 and with the guard merged in):

```diff
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index d8826b776..6c8e4b302 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -119,7 +119,7 @@ def test_build(home, tmp_path, capsys):
     assert set(made(tmp_path / "core")) == {*files, "forge/manifest.json"} - {"forge/tools/bread.py"}
 
 
-# expected from: R1 and section 8 (dirty, untracked, deleted, line ends, a commit that lands while the build runs)
+# expected from: R1 and section 8 (dirty, untracked, deleted, line ends, a replaced object, a commit that lands while the build runs)
 def test_same_commit_same_bytes(home, tmp_path, capsys, monkeypatch):
     clean, source = build(capsys, home, tmp_path / "clean")[1], git(home, "rev-parse", "HEAD")
     (home / "forge/tools/oven.py").write_bytes(b"burnt")
@@ -129,6 +129,7 @@ def test_same_commit_same_bytes(home, tmp_path, capsys, monkeypatch):
     (home / "src").mkdir()
     (home / "src/own.txt").write_bytes(b"x")
     git(home, "config", "core.autocrlf", "true")
+    git(home, "replace", "HEAD:forge/tools/bread.py", "HEAD:forge/tools/oven.py")  # the commit's own object is built
     real = forge_build.listed
 
     def lands(*args):
@@ -205,7 +206,6 @@ REFUSED = {
     "against no checkout": ({}, ["--against", "{home}/forge"], 1, "is not the top"),
     "against itself": ({}, ["--against", "{home}"], 1, "is this repository"),
     "against an empty name": ({}, ["--against", ""], 1, "is not the top"),
-    "a replaced object": (lambda home: git(home, "replace", "HEAD:forge/tools/bread.py", "HEAD:forge/tools/oven.py"), [], 2, "git replace swaps"),
 }
 
 
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index 71cb0e295..f77f0fafa 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -57,13 +57,9 @@ def git(root, *args):
 
 def head(root):
     try:
-        commit = git(root, "rev-parse", "--verify", "HEAD^{commit}").decode().strip()
-        replaced = git(root, "for-each-ref", "--count=1", "--format=%(refname)", "refs/replace")
+        return git(root, "rev-parse", "--verify", "HEAD^{commit}").decode().strip()
     except (OSError, subprocess.CalledProcessError) as exc:
         raise refuse("git cannot name HEAD: " + fb.detail(exc).partition("\n")[0], "run in a git checkout that has a commit", 2)
-    if replaced:  # every read below would give the replacement under the commit's own id
-        raise refuse("git replace swaps an object of this repository", "git replace -l, then git replace -d <each>", 2)
-    return commit
 
 
 def at_commit(root, commit, rel, door, code):
```

Section 8 of the spec, the row of `git replace`: `| An object replaced by git replace | no effect: the commit's own object is read | R1 |`

B1 (on 6650016e5):

```diff
diff --git a/forge/tests/test_project.py b/forge/tests/test_project.py
index 37d4c8b71..87a06c570 100644
--- a/forge/tests/test_project.py
+++ b/forge/tests/test_project.py
@@ -189,10 +189,11 @@ def test_a_commit_is_read_by_its_revision(tmp_path, monkeypatch):
 
 
 # expected from: dispatch t-11383ZSB, the invariant (no git reader of the forge sees an object `git replace` put in place)
-@pytest.mark.parametrize("reader", ["project", "journal", "job_env"])
+@pytest.mark.parametrize("reader", ["project", "journal", "job_env", "vendor"])
 def test_a_reader_gets_the_object_git_replace_hid(tmp_path, reader):
     import ci
     import journal
+    import other_vendor
     root, args = str(tmp_path), ["cat-file", "blob"]
     git(root, "init", "-q")
     put(root, "real", b"real")
@@ -200,6 +201,7 @@ def test_a_reader_gets_the_object_git_replace_hid(tmp_path, reader):
     real, other = git(root, "hash-object", "-w", "real", "other").split()
     git(root, "replace", real, other)
     got = {"project": lambda: project._git(root, "HEAD", *args, real), "journal": lambda: journal.git_rc(root, [*args, real])[1].encode(),
+           "vendor": lambda: other_vendor.run_adapter(["git", *args, real], root)[1],
            "job_env": lambda: subprocess.run(["git", "-C", root, *args, real], capture_output=True, env=ci.job_env("")).stdout}
     assert got[reader]() == b"real"
 
```

replacement texts: A1, A2, A3, B1 re-read and run together in the merged clone; not re-read: none. Inputs traced: a green step with output, one without, a red step, one that does not start, one cut; a home with a replaced blob.

## Trail

- Probes (`mutate_once.py --root <merged scratch clone>`, clean tree, control green):
  - `GIT_CONFIG_GLOBAL` dropped in `prove` -> `test_prove_names_the_red_step`: `5 failed, 1 passed`, `outcome: killed`
  - the variable dropped in `_io.genv` -> `test_pre_push_reads_past_git_replace`: `2 failed`, `outcome: killed`
  - the variable dropped in `other_vendor.run_adapter`, B1 applied: `1 failed, 3 passed`, `outcome: killed`
- After the last edit: `test_forge_build.py` whole and `test_a_reader_gets_the_object_git_replace_hid`: `66 passed in 60.32s`. `vulture_ratchet.py`, `words.py check`, `project.py check`, `size_ratchet.py --base ab4f00b3a`: exit 0. `git apply --check`: A1 on t-11384ZSB, B1 on t-11383ZSB.
- `prove --no-tests` with A1: `ok rule_cuts.py: cuts not judged: no base`, `ok ties.py: ties: not judged here: forge_home is false`, `ok git add: no output`, `prove: green`.
- CI run 52297136778: `release-tree` 15 `ok` lines, `prove: green`, 50.2 s; `release-tree-windows` 14, `prove: green`, 6.7 s; both from commit eb2035e8b5fe, 139 files.
- Guard probe, the same script on the hooks of t-11384ZSB (no guard) and t-11383ZSB: `exit 0` against `refused:key` for each kind of edge 5 but the inherited `GIT_REPLACE_REF_BASE`, refused by both; the unreplaced key refused by both (control).
- Cut probe: `red workers: no end in 8 s, stopped`, `ok next`, `left on disk, remove it by hand: ...`, `exit 1`.
- Read: the two diffs, `forge_build.py`, `secret_scan.py`, `pre-commit` whole; `pre-push` to `run_ci`; parts of `ci.py`, `journal.py`, `codex_arm.py`, `replay.py`, `factory_build.py`; sections 1, 3, 5, 6, 8 to 10 of the spec.
- Both worktrees: `git status --porcelain` empty at the end. The clones are removed; scripts and patches stay in the scratch folder.
