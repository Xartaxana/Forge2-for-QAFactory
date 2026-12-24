```diff
diff --git a/forge/tests/test_token_tools.py b/forge/tests/test_token_tools.py
index 97691cb..7b1221d 100644
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -433,6 +433,22 @@ def test_retro_check_sum_missing(tmp_path):
     assert run("retro.py", ["sum", "--since", "yesterday"], tmp_path)[0] == 2
 
 
+# expected from: card B9, the weekly edge: a git-hooks line counts once if any selected window holds it (both ends), by
+# hand for windows 10..14, 12..16, 20..21 over lines at 10, 12, 12, 17, 21: four (17 lies in none)
+def test_retro_sum_counts_a_hook_line_once(tmp_path):
+    (tmp_path / "logs" / "journal").mkdir(parents=True)
+    (tmp_path / "logs" / "retro").mkdir()
+    at = "2026-11-25T09:00:%dZ"
+    for s, a, b in (("a", 10, 14), ("b", 12, 16), ("c", 20, 21)):
+        (tmp_path / "logs" / "journal" / (s + ".jsonl")).write_text(
+            "".join(json.dumps({"ts": at % x, "event": "note"}) + "\n" for x in (a, b)))
+        (tmp_path / "logs" / "retro" / (s + ".md")).write_text("window: %s .. %s\n" % (at % a, at % b))
+    (tmp_path / "logs" / "journal" / "git-hooks.jsonl").write_text(
+        "".join(json.dumps({"ts": at % x, "event": "refuse", "note": "pre-push: red"}) + "\n" for x in (10, 12, 12, 17, 21)))
+    got, out = run("retro.py", ["sum", "--since", "2026-11-23"], tmp_path)
+    assert got == 0 and "refuse (git hooks): pre-push=4" in out
+
+
 # expected from: t-2021 B2 and the card's edge list: a retro nobody edited stays green whatever the journals gain later;
 # a value with a newline, space or "=" is one token; t-2024 N1 G, S, T: a line killed mid-write after the window end,
 # in a file whose last earlier line is inside the window, is dated by the next valid line (or none) and stays outside;
diff --git a/forge/tools/retro.py b/forge/tools/retro.py
index 7f3c8d1..42a8fb3 100644
--- a/forge/tools/retro.py
+++ b/forge/tools/retro.py
@@ -314,7 +314,7 @@ def cmd_sum(root, since):
     if not loaded[2]:
         print("counts: unknown -- no journal")
         return 0
-    total_c, used, bad_s, no_r, no_a = Counter(), [], [], [], []
+    total_c, used, bad_s, no_r, no_a, wins = Counter(), [], [], [], [], []
     for s in sessions(loaded[0], loaded[1]):  # a session with no retro file is only on the missing line (t-2031 N6)
         text = read(retro_path(root, s)) if os.path.exists(retro_path(root, s)) else None
         win = recorded_window(text) if text is not None else None
@@ -324,11 +324,17 @@ def cmd_sum(root, since):
             continue
         block, names, _w, c = counts_block(loaded, s, win)  # the file's recorded window, as check does
         used.append(s)
+        wins.append(win)
         total_c.update(c)
         bad_s += [s] if block[0] != "counts: ok" else []
         r, a = gaps(text, names)
         no_r += ["%s(%s)" % (s, ",".join(r))] if r else []
         no_a += ["%s(%s)" % (s, ",".join(a))] if a else []
+    for key in [k for k in total_c if k.startswith("git:")]:
+        del total_c[key]  # the windows may overlap: the git-hooks lines are counted once over all of them
+    for ts, f, _n, _raw, o in loaded[0]:
+        if f == GIT and o and o.get("event") == "refuse" and ts and any(a <= ts <= b for a, b in wins):
+            total_c["git:" + hook_id(str(o.get("note", "")))] += 1
     print("sessions since %s: %d (%s)" % (since, len(used), ", ".join(used) or "none"))
     print("\n".join(render(total_c, {}, [], git_word(loaded), "sum")))
     for label, items in (("incomplete", bad_s), ("reasons missing", no_r), ("answers missing", no_a)):
```

Figures for input/week with `--since 2026-11-23`:

```
sessions since 2026-11-23: 3 (s-1125a, s-1125b, s-1125c)
dispatch: builder=3
accept: 3
reject: 0
return: 0
retried tasks: 0
cut: 0
cap_warning: 0
hook_failed: 0
refuse: 0
refuse (git hooks): pre-push=4
ask_owner: 0
ask_owner repeats: 0
```

Item 1: DONE -- forge/tools/retro.py, forge/tests/test_token_tools.py
