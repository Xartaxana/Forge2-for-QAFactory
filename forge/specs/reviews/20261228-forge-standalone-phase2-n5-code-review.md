pull request 369, phase 2 N5 at 570056513: fit_with_fixes -- the move is whole, the core lives without both parts, CI is green; one mechanism row claims a check the adapter does not make, EXAMS.md still names the old place
pull request 368, the two fixes at fe1aaa6a7: fit_with_fixes -- one server a port holds; the new count loses a file moved out of a mechanism path and is misled by marks in a message

Reviewer: critic, t-11391ZSB. No blocker. F1 to F8 before the merge; D1, D2: the Lead decides.

## Findings

**Pull request 369**

**F1. `forge/mechanisms.json`, row `forge/tools/codex_arm.py`, `protects`: false.** It says a session gives a result "only when its records name the asked model". Asked `m-1`, stand-in scenarios `other`, `two`, `reroute`: exit 0, result `OK`, models `other-model` or both. The comparison is `arm.py`'s, which no release holds.

**F2. `measure/seeded/EXAMS.md`, "The adapter": an old path left, and "NOT BUILT".** Item 1 proposes `measure/tools/<harness>_arm.py` and says `measure/tools` keeps it out of the arm trees; now `seeded.py::ALWAYS` does. The spec, section 11, gives this reader to N5.

**F3. `forge/tests/test_other_vendor.py:3`, core, names `fixtures/fake_codex.py`, now a file of the part.** Untrue before, too: the test never runs it. `forge/tools/other_vendor.py:3` says "the exam's adapter"; a project has no exam.

**F4. `forge/docs/README.md`: silent on a limit.** The adapter refuses every Codex but `codex-cli 0.179.0` (exit 13).

**F5. `forge/tests/test_codex_arm.py:129`: a dead assertion.** `code and "error" in doc` cannot fail after the line above it.

**Pull request 368**

**F6. `forge/tools/calibration.py::commit`, row 8: a regression.** `git mv forge/hooks/a.py attic.py`: the base named the commit, the head does not, since only the new path is read. `journal.py::changed` reads both sides (`--no-renames`).

**F7. The same reader, input surface: what a message or a path may hold.**
- `\x03` in the message: 120 lines at the base, 0 at the head. With a tail `5<tab>6<tab>forge/hooks/z.py` the message itself counts as a mechanism file (base too).
- `\x01` in the message: ValueError, no reading (base too).
- A path that is not UTF-8: AttributeError (base too).
`product_docs.py::history` splits the same marks more safely. The patch goes further: a message holds no NUL, so the first NUL ends it.

**F8. Two texts.** `forge/mechanisms.json` gives 253 and 669 nonblank lines (`grep -c .`); now 265 and 670, and 264 after the patch. After an update of the forge, a second click opens the older copy that still runs, with its old program: measured, exit 0. Right for a second click, told nowhere.

**For the Lead**
- **D1.** A project that gets the part has no text on preparing it. The skill sends to "the adapter's own documents"; no release holds any, and a home with other files is refused (exit 12). Proposed: N6, which sets the key, or a page like `api.md`. Its text needs a run of the vendor's program, forbidden here.
- **D2.** `other_vendor.py::write_part` heads the verdict with the asked model; another recorded one shows only in the price line (`models_recorded`). Old, outside N5's files. Proposed: the part's heading names the recorded models when they differ.

## Verdict per edge

1. Node N5, every bullet: fit_with_fixes -- F2. `import arm` is gone; the DoD's grep finds nothing.
2. sha, shown, strict_loads: fit. 18 texts (repeated key, nested too, NaN, Infinity, BOM, deep nesting, a million characters, a secret-shaped one) and 11 strings: equal results and messages. `shown` differs for a dict or list only; `named_type` passes strings alone. Broken bytes: refused line by line.
3. Test rows: fit_with_fixes -- F5. 95 row ids before, the same 95 and one new after. The replaced assertion is no weaker: the old one could not fail there either, and `test_seeded.py` holds "a non-zero exit is unmeasured".
4. The part and the core: fit_with_fixes -- F3. Built: 150 files, 141 without both parts (3 and 6 fewer). The core names the parts by path in three rows of `forge/mechanisms.json`, which section 2 allows, and in F3. There `other_vendor.py` ends with exit 2 for a null key and for a key naming the absent file. The skill's text holds.
5. Readers: fit_with_fixes -- F2. No other old path outside history and closed cards.
6. Pages, changelog, rows: fit_with_fixes -- F1, F4. 593 and 247 lines are exact by `grep -c .` at this head. L-130 resolves in no release, like the ids of most rows there.
7. One server a port: fit. Windows, measured on ports 18912 to 18951, gateway and board: new after new, new after old, old after new are refused; restart at once after `stop`, and after a kill with a client still open, serves. The second click opens the running board; another checkout's board gives "busy". Linux: the value is unchanged; both second-start rows passed in CI there. `allow_reuse_port` is False in Python 3.14 too.
8. numstat: fit_with_fixes -- F6, F7. Right: root commit, merge, empty commit, binary, moved binary, copy, tab, newline, `diff.renames=false`.

## Seam and class notes

class completeness: walked message marks, path bytes, both sides of a move, old and new server in each order, old path forms (F2 is one the plain grep misses). Left: D1, D2.
one road (Q12), judgment (Q11): fit.
residual: D1 and D2 are proposed with an executor, none passed on.
duplication and consistency (Q6): fit_with_fixes -- F7. `sha` and `shown` are the copies the spec orders; `strict_loads` reuses the hooks of `ratchets.py`.
code quality (Q7): none found: read every changed function; none over 60 lines.
tests (Q5): fit_with_fixes -- F5, F6. The Windows port rows can fail on Windows only; CI runs them on Linux, so a local run alone guards them.
ratchets (Q9): two vulture keys, `BoardServer` and `GatewayServer` `allow_reuse_address`, new, D-171ZSB. The other moved lines are sorting.
CI row `ties`, 369: `boundary: project_files - forge/tests/fixtures/codex_stand.py`: right, the part holds it. No `narrowed:` line.
seams: the branches merge cleanly as they stand. With the fixes both touch neighbouring rows of `forge/mechanisms.json`: the second to land takes both.
not checked: a real Codex session (forbidden); a Linux run of my own.

## Replacement texts

369, on 570056513:

```diff
diff --git a/forge/docs/README.md b/forge/docs/README.md
index 184c6e59e..65f260a20 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -144,5 +144,6 @@ These three are rules; the programs only help with them.
 A release may leave out a part; the forge works without it. The part `api` runs a session on another model, paid by
 an API key. A copy that has it holds the page `api.md` in its `forge` folder. The part `other-vendor` is the program
-that runs the critic of another vendor, Codex; without it the session writes down that the step was skipped.
+that runs the critic of another vendor, Codex; without it the session writes down that the step was skipped. It accepts
+one version of Codex, the one it was tried on, and refuses any other.
 
 ## What it does not do
diff --git a/forge/tests/test_codex_arm.py b/forge/tests/test_codex_arm.py
index f00e68d18..9075a1edf 100644
--- a/forge/tests/test_codex_arm.py
+++ b/forge/tests/test_codex_arm.py
@@ -127,5 +127,4 @@ def test_each_failure_has_its_exit_and_never_scores(world, number, scenario, set
     code, doc = world.run(scenario)
     assert (code, doc["error"]["exit"]) == (number, number), doc
-    assert code and "error" in doc, doc
 
 
diff --git a/forge/tests/test_other_vendor.py b/forge/tests/test_other_vendor.py
index 43fcee9b2..5251c587e 100644
--- a/forge/tests/test_other_vendor.py
+++ b/forge/tests/test_other_vendor.py
@@ -1,5 +1,5 @@
 # card: L-681YTF
 """The command of the other-vendor review; expected values: spec 20261227-other-vendor-command-spec (steps 1 to 5, the
-verdict file, the price, the refusals, the children, the exits). The vendor's program is fixtures/fake_codex.py.
+verdict file, the price, the refusals, the children, the exits). No vendor's program runs: a stand-in replaces the adapter.
 
 Not applicable: diff.relative and submodule rows of the git-child battery (the tool runs no diff, reads no submodule)."""
diff --git a/forge/tools/other_vendor.py b/forge/tools/other_vendor.py
index 5aa18324d..2c694aeb4 100644
--- a/forge/tools/other_vendor.py
+++ b/forge/tools/other_vendor.py
@@ -1,5 +1,5 @@
 # card: L-681YTF
 """The planned review of another vendor, launched one way (spec 20261227-other-vendor-command-spec): build a clean tree of
-the reviewed commit, run one session of the exam's adapter in it, write the verdict file, print the price line.
+the reviewed commit, run one session of the project's adapter in it, write the verdict file, print the price line.
 
 python -B forge/tools/other_vendor.py --commit <rev> --spec <path> --task <file> --slug <slug> --scratch <folder>
```

By text, since these lines are over 1000 characters or stand beside such:
- `forge/mechanisms.json`, `codex_arm.py`, `protects`, whole: `a Codex session gives a result only when its rules and task alone reached it and it read only its tree through our three tools at the asked effort; anything else is a non-zero exit, so it gives no result. The models its records name stand in the result; it does not compare them with the asked one.`
- EXAMS.md, for `NOT BUILT; worklist L-130`: `` built for Codex: `forge/tools/codex_arm.py`; worklist L-130 ``
- EXAMS.md, for `no Codex or Gemini command exists;`: `no Gemini command exists (for Codex see the adapter below);`
- EXAMS.md, item 1, for the bracket "(proposed ... does not resolve)": `` (`forge/tools/codex_arm.py`: `seeded.py::ALWAYS` drops it from every arm tree, so a relative path does not resolve) ``

368, on fe1aaa6a7:

```diff
diff --git a/forge/docs/README.md b/forge/docs/README.md
index 5b733b7eb..3e548cc2c 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -123,5 +123,6 @@ readable in its copy.
 The board shows the work list: run `python -B forge/board/serve.py` and open the address it prints. There you can
 set priority, order and milestones, and answer a question. An answer does not close its card. The board's screen
-text is in Russian.
+text is in Russian. A running board keeps its port and its old program: after an update of the forge end it with
+Ctrl+C, then start it again.
 
 ## What happens around the work
diff --git a/forge/tests/test_calibration.py b/forge/tests/test_calibration.py
index b8bb86e28..c905b3852 100644
--- a/forge/tests/test_calibration.py
+++ b/forge/tests/test_calibration.py
@@ -187,6 +187,9 @@ def test_git_part_names_the_mechanism_and_the_large_commits(tmp_path, capsys):
     os.rename(tmp_path / "shelf" / "pot.py", tmp_path / "kitchen" / "кот {1}.py")  # dispatch edge 5: into a counted folder
     commit(tmp_path, "kitchen/кот {1}.py", 401, "moved, t-8")
+    os.rename(tmp_path / "forge" / "hooks" / "a.py", tmp_path / "attic.py")  # out of a mechanism path; the message holds the marks
+    commit(tmp_path, "attic.py", 1, "moved out \x01 \x03")
     origin_main(tmp_path)
-    assert "101 lines named:y moved, t-8" in run(tmp_path, capsys, "git")
+    out = run(tmp_path, capsys, "git")
+    assert "101 lines named:y moved, t-8" in out and "axis:- tier:- moved out" in out
     data_file(tmp_path, "kitchenette/big.py", "ratchet")  # a row that names one file
     assert "over 100 non-test code lines: 1 |" in run(tmp_path, capsys, "git")
@@ -195,5 +198,5 @@ def test_git_part_names_the_mechanism_and_the_large_commits(tmp_path, capsys):
     os.remove(tmp_path / "forge" / "project" / "project.json")
     out = run(tmp_path, capsys, "git")
-    assert "no tier line: 2 (project keys not read)\n" in out and "row 2: unmeasured: forge/project/project.json: absent" in out
+    assert "no tier line: 3 (project keys not read)\n" in out and "row 2: unmeasured: forge/project/project.json: absent" in out
 
 
diff --git a/forge/tools/calibration.py b/forge/tools/calibration.py
index f8d8c57ad..68581973e 100644
--- a/forge/tools/calibration.py
+++ b/forge/tools/calibration.py
@@ -198,23 +198,21 @@ def code_folders(root):
 
 def numstat(rest):
-    """[(added, removed, path)] of one commit of `git log -z --numstat`. A moved file is an empty path and two more words,
-    the old path and the new one, so no name is read out of braces or an arrow."""
+    """[(added, removed, path, old path)] of one commit of `git log -z --numstat`; the two paths differ for a moved file alone.
+    Git writes it as an empty path and two more words, the old path and the new one: no name is read out of braces."""
     words, files = iter(rest.lstrip("\0\n").split("\0")), []
     for word in words:
         if word.count("\t") >= 2:
             added, removed, path = word.split("\t", 2)
-            if not path:
-                next(words)  # the old path
-                path = next(words)
-            files.append((added, removed, path))
+            old = path or next(words)
+            files.append((added, removed, path or next(words), old))
     return files
 
 
-def commit(w, folders, chunk):
+def commit(w, folders, h, text):
     """(sha, date, subject, on a mechanism path, has an axis line, has a tier line, non-test code lines, names its ground)."""
-    head, rest = chunk.split("\x03", 1)
-    h, d, body = head.split("\x02", 2)
+    d, _, text = text.partition("\x02")
+    body, _, rest = text.partition("\0")  # a message holds no NUL: whatever mark it holds stays in it
     files = numstat(rest)
-    mech = bool(files) and not dispatch.mechanism_paths([f[2] for f in files], w.root).startswith("none")
+    mech = bool(files) and not dispatch.mechanism_paths([p for f in files for p in f[2:]], w.root).startswith("none")
     code = sum(int(f[0]) + int(f[1]) for f in files
                if f[0].isdigit() and (f[2] + "/").startswith(folders) and "/tests/" not in f[2] and "_test." not in f[2])
@@ -225,9 +223,10 @@ def commit(w, folders, chunk):
 def git_part(w):
     run = subprocess.run(["git", "-C", w.root, "log", "--no-show-signature", "origin/main", "--since=" + w.since, "--no-merges", "--numstat", "-z", "-M",
-                          "--format=%x01%h%x02%ad%x02%B%x03", "--date=short"], capture_output=True, text=True, encoding="utf-8")
+                          "--format=%x01%h%x02%ad%x02%B", "--date=short"], capture_output=True, text=True, encoding="utf-8", errors="replace")
     if run.returncode:
         return ["rows 2, 8: unmeasured, git log failed: %s" % run.stderr.strip()[:200]]
     folders, unmeasured = code_folders(w.root)
-    all_ = [commit(w, folders, c) for c in run.stdout.split("\x01")[1:]]
+    parts = re.split(r"(?:\A|\0)\x01([0-9a-f]+)\x02", run.stdout)
+    all_ = [commit(w, folders, h, text) for h, text in zip(parts[1::2], parts[2::2])]
     mech = [c for c in all_ if c[3]]
     big = [c for c in all_ if c[6] > 100]
```

`forge/mechanisms.json`, `cost`: `calibration.py` 264 nonblank lines, `chat_gateway.py` 670.

replacement texts: F1 to F8 re-read; not re-read: none. Inputs traced through the 368 patch: every commit kind of edge 8, the last commit of the log, `\x01`, `\x02`, `\x03`, a Latin-1 path, a Latin-1 message: all counted right.

## Trail

- Probes, `mutate_once.py --root <clone>`, control green, clean tree before and after, 3 runs:
  - 369: `object_pairs_hook=ratchets.one_object, ` dropped, `test_each_failure_has_its_exit_and_never_scores`: `1 failed, 49 passed`, `outcome: killed`.
  - 368: the gateway's `allow_reuse_address = True`, `test_bound_to_loopback_and_one_server_a_port`: `assert (0, '') == (2, 'port 64734 in use\n')`, `outcome: killed`.
  - 368: the board's, `test_do_get_routes_and_refusals`: TimeoutExpired, the second server ran on; `outcome: killed`.
- Clones of both heads: 369 `145 passed, 1 skipped`; 368 `100 passed`.
- With the patches: 369 `128 passed`, 368 `14 passed`; `ci.py --local --base 87c995df3 --head HEAD`: every row it runs here ok, both. The new test on the old `calibration.py`: `1 failed, 8 passed` (ValueError, at the `\x01`; the lost move was shown by the edge script).
- `calibration.py --since 2026-12-15 git` here, base, head and patch: equal, 2366 commits, row 8 607, row 2 160.
- CI 52312607302 (369) and 52311407681 (368): `all-green` passed. `release-tree-core`: `141 files, parts: none, the core alone`, `2914 passed, 1 skipped`; `release-tree`: `150 files, parts: api, other-vendor`, `3076 passed, 1 skipped`.
- Read: both diffs, `codex_arm.py`; in part `calibration.py`, `serve.py`, `chat_gateway.py`, `other_vendor.py`, `product_docs.py`, `dispatch.py`; the skill; the spec, sections 1, 2, 6 to 8, 10, 11.
- Both worktrees clean; my servers ended, none listens on 189xx; port 8733 and the owner's Codex app untouched; clones left in scratch.
