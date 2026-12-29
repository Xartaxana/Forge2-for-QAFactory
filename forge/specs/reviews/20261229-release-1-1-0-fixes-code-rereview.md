# Re-review of the release 1.1.0 fixes, 7c792fed4 over 7104d0da4 (t-11623ZSB)

release 1.1.0 fixes: fit_with_fixes -- findings 1 to 8 are closed; two printed lines are wrong or silent when another session acts at the last moment; exit codes are right.

## The first verdict's findings

1 to 8, each: closed. Of 3, A and B are left over.

## New findings (forge/tools/to_main.py)

A. Fix before merge. `main`, the `pending:` line says `nothing merged` where only this call's own act is known. After the last look, exit 3 each:
- landed by another, main fetched, gh not read: `w/t-41 is in main already, nothing merged`;
- merged into `release`, a defect noted: `a later defect_found of t-40, nothing merged`;
- merged into `release`, branch removed: `the branch w/t-42 moved on origin, nothing merged`.

With the patch: `; this call merged nothing`, true in each.

B. Fix before merge. `merge`, `except Stop`: a defect found and the landing by another, both after the last look: exit 0, worktree removed, no word of the defect. With the patch: `note: a later defect_found of t-43`, then the landing.

## Verdict lines

- edge 1: A, B. edge 2: fit: `accepts` judges every known line by order; equal seconds in two files go by file name: 0 of 2229 accepted tasks here. edge 3: exit codes and lines after the merge call: fit.
- class completeness: axis 1, every reader of the state: `found`, `judged`, `look`, `merge`; `found` asks for base main only: fit. `red: ... nothing merged` reads the state in the same look: left.
- Q1, Q2: A, B. Q3 fit. Q5 tests: three mutants killed. Q6 none found (`MERGED` comparisons read). Q7 none found. Q9 no row raised. Q12 one road: fit.

replacement texts: the patch re-read; not re-read: none. Run on ten inputs: the four of A and B, merged elsewhere after the merge call, merged at another head, closed, a defect alone, the same with gh not read, plain.

## Trail

- Read: the diff, the verdict, both files whole, the journal functions called.
- Control in a clone at 7c792fed4: `5 passed in 38.82s`; with the patch: `5 passed in 37.93s`. The two changed rows fail on the old code.
- mutate_once.py, each `outcome: killed`: the `known` filter dropped; the base dropped from `landed`; the look after a stop dropped.
- `git apply --check` on the worktree: ok.

## Patch (A, B, tests, count, the spec's exit table)

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 5d1ffe654..7e55c3ec1 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -104,3 +104,3 @@
 {"id": "ci:models", "protects": "a role that runs on another model than the file says is named before the push.", "origin": "the same.", "cost": "CI time.", "pays": "who changes a model.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
-{"id": "forge/tools/to_main.py", "protects": "an accepted branch reaches main only at the exact commit whose checks are green; a commit under no accept is refused (records and the text of a merge commit are not judged), and so is a draft.", "origin": "every session wrote this script by hand; on 28.12.2026 one refused a green merge because it read an older poll.", "cost": "462 nonblank lines (grep -c .); a wait of one CI run.", "pays": "the coordinator that lands a branch.", "detector": "calibration check K27: merges into main made past the tool; test_to_main.py for its stops.", "skip": "a merge by hand or by the host's button is not stopped; K27 counts it."}
+{"id": "forge/tools/to_main.py", "protects": "an accepted branch reaches main only at the exact commit whose checks are green; a commit under no accept is refused (records and the text of a merge commit are not judged), and so is a draft.", "origin": "every session wrote this script by hand; on 28.12.2026 one refused a green merge because it read an older poll.", "cost": "463 nonblank lines (grep -c .); a wait of one CI run.", "pays": "the coordinator that lands a branch.", "detector": "calibration check K27: merges into main made past the tool; test_to_main.py for its stops.", "skip": "a merge by hand or by the host's button is not stopped; K27 counts it."}
 ]}
diff --git a/forge/specs/20261229-land-command-draft.md b/forge/specs/20261229-land-command-draft.md
index b62ff39e0..9c557b98f 100644
--- a/forge/specs/20261229-land-command-draft.md
+++ b/forge/specs/20261229-land-command-draft.md
@@ -87,3 +87,3 @@ Then the owed commands are printed; the tool runs none: the local `main`, the lo
 | 2 | refused, this call sent nothing out | `refused: <why>`; `door: <what to do>` |
-| 3 | not merged, or not known; what was sent stands | `pending: <why>, nothing merged`, or after the merge call one of its two lines in step 4; `door: ...; the same call goes on from here` |
+| 3 | not merged, or not known; what was sent stands | `pending: <why>; this call merged nothing`, or after the merge call one of its two lines in step 4; `door: ...; the same call goes on from here` |
 | 4 | landed, something left | the lines of 0, then `left: <what> -- <git's words>` for each |
diff --git a/forge/tests/test_to_main.py b/forge/tests/test_to_main.py
index 3b59f33fd..1e45147cf 100644
--- a/forge/tests/test_to_main.py
+++ b/forge/tests/test_to_main.py
@@ -230,3 +230,3 @@ def test_what_never_merges(w, monkeypatch):
     check("the required one skipped", 1, "red:", runs=[run_of(conclusion="skipped")])
-    check("no run", 3, "no check run yet")
+    check("no run", 3, "no check run yet; this call merged nothing")
     check("red beside a running one", 1, "red:", runs=[run_of(status="in_progress", conclusion=None), run_of("t", "failure")])
@@ -322,3 +322,3 @@ def test_the_state_decides(w):
     code, out = w.run()
-    assert (code, "CLOSED" in out, "nothing merged" in out) == (3, True, False), out
+    assert (code, "CLOSED" in out, "merged nothing" in out) == (3, True, False), out
     w.pr, w.on = {}, {"merge": lambda: w.on.update(view=lambda: setattr(w, "pr", (1, "gh: 502")))}
@@ -344,5 +344,5 @@ def test_the_state_decides(w):
     w.story("t-30", "refs/remotes/origin/main")
-    w.runs, w.on = [GREEN], {"runs": lambda: (w.host_merge(), sh(w.root, "fetch", "-q", "origin", "main"))}  # after the last look
+    w.runs, w.on = [GREEN], {"runs": lambda: (w.host_merge(), w.note("t-30", "defect_found", note="builder: x"))}  # after the last look
     code, out = w.run()
-    assert (code, w.did("pr", "merge"), "landed before this call" in out) == (0, [], True), out
+    assert (code, w.did("pr", "merge"), "landed before this call" in out, "defect_found of t-30" in out) == (0, [], True, True), out
 
diff --git a/forge/tools/to_main.py b/forge/tools/to_main.py
index ee4403ef2..992e5b4ce 100644
--- a/forge/tools/to_main.py
+++ b/forge/tools/to_main.py
@@ -389,4 +389,5 @@ class Land:
             self.news()
-        except Stop:
-            if self.landed(self.view()[0]):  # another landed it meanwhile: "nothing merged" would be untrue
+        except Stop as stop:
+            if self.landed(self.view()[0]):  # another landed it meanwhile
+                say("note: " + stop.why)  # a defect found since then is told too
                 return "landed before this call"
@@ -506,3 +507,3 @@ def main(argv=None):
         code = s.code or (3 if land.sent else 2)
-        say(s.line or ("refused: %s" % s.why if code == 2 else "pending: %s, nothing merged" % s.why))
+        say(s.line or ("refused: %s" % s.why if code == 2 else "pending: %s; this call merged nothing" % s.why))
         say("door: " + s.door + ("; the same call goes on from here" if code == 3 else ""))
```
