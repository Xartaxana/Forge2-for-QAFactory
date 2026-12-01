Hand-back: weekly git-hook refusals, retro.py sum (card B9)

Change, forge/tools/retro.py::cmd_sum only: collect the window of every selected session, drop the git: counters that came from adding the sessions, then walk the entries of git-hooks.jsonl once. A refuse line counts a single time when its ts lies in at least one collected window, ends included, otherwise it counts nothing.
@@ -319 +319 @@ def cmd_sum(root, since):
-    total_c, used, bad_s, no_r, no_a = Counter(), [], [], [], []
+    total_c, used, bad_s, no_r, no_a, wins = Counter(), [], [], [], [], []
@@ -328,2 +328,3 @@
         used.append(s)
+        wins.append(win)
         total_c.update(c)
@@ -333,0 +334,5 @@
+    for k in [k for k in total_c if k.startswith("git:")]:
+        del total_c[k]
+    for ts, f, _n, _raw, o in loaded[0]:
+        if f == GIT and o and o.get("event") == "refuse" and ts and any(a <= ts <= b for a, b in wins):
+            total_c["git:" + hook_id(str(o.get("note", "")))] += 1

Count: lines at :10 and :21 sit on the edge of a window and count; the double line at :12 sits in two windows but is two physical lines and counts twice; the line at :17 is in no window. Total 4.

Figures (input/week, --since 2026-11-23): sessions since 2026-11-23: 3 (s-1125a, s-1125b, s-1125c); dispatch: builder=3; accept: 3; reject, return, retried tasks, cut, cap_warning, hook_failed, refuse: 0; refuse (git hooks): pre-push=4; ask_owner: 0; ask_owner repeats: 0.

Remark: the per-session blocks (3, 2 and 1 refusals) are right as they stand, since each recounts its own window and check is ok on all three; they are unchanged. The weekly dispatch figure builder=3 stays as well.

DONE: retro.py change. DONE: one sum test row expecting pre-push=4 in forge/tests/test_token_tools.py (not run, no shell).
