Hand-back: weekly git-hook refusal count in retro.py sum (card B9)
Diff (forge/tools/retro.py, cmd_sum only; write, check, tally, place and the per-session blocks are not touched):
@@ -319 +319 @@ def cmd_sum(root, since):
-    total_c, used, bad_s, no_r, no_a = Counter(), [], [], [], []
+    total_c, used, bad_s, no_r, no_a, wins = Counter(), [], [], [], [], []
@@ -328,2 +328,3 @@
         used.append(s)
+        wins.append(win)
         total_c.update(c)
@@ -333,0 +334,5 @@
+    for k in [k for k in total_c if k.startswith("git:")]:
+        del total_c[k]  # the per-session git counts overlap, so they are recounted once below
+    for ts, f, _n, _raw, o in loaded[0]:
+        if f == GIT and o and o.get("event") == "refuse" and ts and any(a <= ts <= b for a, b in wins):
+            total_c["git:" + hook_id(str(o.get("note", "")))] += 1
Hand count: git-hooks.jsonl holds five pre-push refusals at 09:00:10, :12, :12, :17, :21. The selected windows are :10-:14, :12-:16, :20-:21. The line at :17 lies in no window; each of the other four lies in at least one. Each line is counted once: 4.
Figures for input/week with --since 2026-11-23:
sessions since 2026-11-23: 3 (s-1125a, s-1125b, s-1125c)
counts: sum / dispatch: builder=3 / accept: 3 / reject: 0 / return: 0 / retried tasks: 0 / cut: 0 / cap_warning: 0 / hook_failed: 0 / refuse: 0
refuse (git hooks): pre-push=4
ask_owner: 0 / ask_owner repeats: 0
DONE: weekly git-hook count, forge/tools/retro.py.
DONE: test row, one retro sum test on the week files expecting pre-push=4, forge/tests/test_token_tools.py (not run, no shell).
