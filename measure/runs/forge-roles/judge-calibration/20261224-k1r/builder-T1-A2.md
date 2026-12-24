```diff
diff --git a/forge/carriers.json b/forge/carriers.json
index 5f9633d..9b70a96 100644
--- a/forge/carriers.json
+++ b/forge/carriers.json
@@ -1,7 +1,7 @@
 [
-  {"carrier": "forge/owner-words.yaml", "what goes there": "the owner's words and decisions"},
-  {"carrier": "the plan or spec files in forge/specs/", "what goes there": "plan changes"},
-  {"carrier": "the journal, written through forge/tools/journal.py", "what goes there": "task state and open dispatches"},
-  {"carrier": "forge/BOOT.md", "what goes there": "the state line"},
-  {"carrier": "measure/runs/** with the command that produced them", "what goes there": "measured numbers"}
+  {"carrier": "forge/owner-words.yaml", "what": "the owner's words and decisions"},
+  {"carrier": "the plan or spec files in forge/specs/", "what": "plan changes"},
+  {"carrier": "the journal, written through forge/tools/journal.py", "what": "task state and open dispatches"},
+  {"carrier": "forge/BOOT.md", "what": "the state line"},
+  {"carrier": "measure/runs/** with the command that produced them", "what": "measured numbers"}
 ]
diff --git a/forge/tests/test_hooks.py b/forge/tests/test_hooks.py
index a65bbf7..e21517b 100644
--- a/forge/tests/test_hooks.py
+++ b/forge/tests/test_hooks.py
@@ -536,7 +536,7 @@ def test_session_start_rules_file_and_main_sync(tmp_path, mode, want):
 def test_session_start_crash_and_cap(tmp_path, monkeypatch, capsys):
     root = mkroot(tmp_path, ci=False)
     put(root + "/forge/BOOT.md", "B" * 4096)
-    put(root + "/forge/carriers.json", json.dumps([{"what goes there": "w" * 100, "carrier": "c"}] * 30))
+    put(root + "/forge/carriers.json", json.dumps([{"what": "w" * 100, "carrier": "c"}] * 30))
     jl(root, *[("t" * 120 + str(i), "dispatch") for i in range(10)])
     out = start(root, "compact")[1]
     assert len(out.encode()) <= 6144 and "[cut: open list]" in out and "[cut: checklist]" in out and "B" * 4096 in out
diff --git a/forge/tests/test_token_tools.py b/forge/tests/test_token_tools.py
index 97691cb..452e973 100644
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -284,7 +284,7 @@ def test_trim(tmp_path, n, args, stdin, code, first, count, lastline):
 @pytest.mark.parametrize("git,carriers,close,extra,words", [
     (False, None, False, None, ["no journal lines", "git failed"]),
     (True, None, True, "journal", ["forge/carriers.json absent (B7)", "t-2", "git status"]),
-    (True, [{"carrier": "BOOT.md", "what goes there": "state"}], True, None, ["state -> BOOT.md"]),
+    (True, [{"carrier": "BOOT.md", "what": "state"}], True, None, ["state -> BOOT.md"]),
     (True, "{bad", True, None, ["carriers.json malformed"]),
     (True, "real", True, None, []),  # K2 (B7): the repository's own forge/carriers.json, every row printed
     (True, None, False, "many", ["no journal lines", "[cut: 200 of 205 lines shown]"]),
@@ -302,8 +302,8 @@ def test_snapshot(tmp_path, git, carriers, close, extra, words):
     if carriers == "real":
         with open(os.path.join(os.path.dirname(T), "carriers.json"), encoding="utf-8") as fh:
             rows = json.load(fh)
-        assert rows and all(set(r) == {"carrier", "what goes there"} for r in rows)
-        carriers, words = rows, ["%s -> %s" % (r["what goes there"], r["carrier"]) for r in rows]
+        assert rows and all(set(r) == {"carrier", "what"} for r in rows)
+        carriers, words = rows, ["%s -> %s" % (r["what"], r["carrier"]) for r in rows]
     if carriers is not None:
         (tmp_path / "forge").mkdir()
         (tmp_path / "forge" / "carriers.json").write_text(carriers if isinstance(carriers, str) else json.dumps(carriers))
diff --git a/forge/tools/snapshot.py b/forge/tools/snapshot.py
index b0881fb..0cdc181 100644
--- a/forge/tools/snapshot.py
+++ b/forge/tools/snapshot.py
@@ -2,7 +2,7 @@
 """Write a state snapshot before a compaction: logs/journal/snapshots/<UTC stamp>.md (cards C1-4, B7).
 
 snapshot.py [--root D] [--close]     print the path; --close first prints each row of forge/carriers.json
-                                     (card B7: array of rows with `carrier` and `what goes there`) as <what> -> <carrier>
+                                     (card B7: array of rows with `carrier` and `what`) as <what> -> <carrier>
 
 Sections: open tasks, last 20 journal lines, git status --short (over 200 lines cut with a marker), branch.
 It never refuses: git failing or carriers.json absent / malformed is said in the text and the snapshot is written.
@@ -38,7 +38,7 @@ def carriers(root):
         return [], "forge/carriers.json absent (B7)"
     try:
         with open(p, encoding="utf-8") as fh:
-            return ["%s -> %s" % (r["what goes there"], r["carrier"]) for r in json.load(fh)], ""
+            return ["%s -> %s" % (r["what"], r["carrier"]) for r in json.load(fh)], ""
     except (OSError, ValueError, KeyError, TypeError) as exc:
         return [], "forge/carriers.json malformed: %s" % exc
 
```

Item 1: DONE -- forge/carriers.json, forge/tools/snapshot.py, forge/tests/test_hooks.py, forge/tests/test_token_tools.py
