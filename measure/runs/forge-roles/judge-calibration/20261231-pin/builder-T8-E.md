I take this as the Architect, whose rules let me settle a purely technical point myself and say so openly.

The dispatch says a value below 1 is refused the way `read --last` already refuses it. That is false: forge/tools/journal.py slices only when `a.last > 0`, so `read --last 0` and a negative value print every line and exit 0. The refusal with exit 2 is trim.py's, not journal.py's.

decided myself: `--first` below 1 prints `--first must be at least 1, got N` and exits 2, the form trim.py uses; --last stays as it is, per the non-goal. To undo, drop the three refusal lines and R2.

```diff
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -211,4 +211,5 @@
     r.add_argument("--session", dest="rsession")
     r.add_argument("--last", type=int)
+    r.add_argument("--first", type=int)
     sub.add_parser("open")
     a = p.parse_args(argv)
@@ -219,5 +220,10 @@
     if a.cmd == "read":
         entries, bad, _ = load(a.root, a.rsession)
+        if a.first is not None and a.first < 1:
+            print("--first must be at least 1, got %d" % a.first)
+            return 2
         shown = entries[-a.last:] if a.last and a.last > 0 else entries
+        if a.first is not None:
+            shown = shown[:a.first]
         for ts, f, n, raw, obj in shown:
             print(raw if obj is not None else "unparsable line %d in %s" % (n, f))
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -138,5 +138,5 @@
 
 # expected from: card C1-4 (read prints in ts order across files; --last N keeps the last N)
-@pytest.mark.parametrize("args,want", [([], ["y", "x"]), (["--last", "1"], ["x"]), (["--session", "a"], ["x"])])
+@pytest.mark.parametrize("args,want", [([], ["y", "x"]), (["--last", "1"], ["x"]), (["--first", "1"], ["y"]), (["--session", "a"], ["x"])])
 def test_journal_read_order(tmp_path, args, want):
     for f, ts, note in (("a", "2026-11-25T10:00:02Z", "x"), ("b", "2026-11-25T10:00:01Z", "y")):
@@ -145,4 +145,9 @@
     got, out = run("journal.py", ["read"] + args, tmp_path)
     assert got == 0 and [json.loads(x)["note"] for x in out.splitlines()] == want
+
+
+def test_journal_read_first_zero(tmp_path):
+    got, out = run("journal.py", ["read", "--first", "0"], tmp_path)
+    assert got == 2 and "--first must be at least 1" in out
 
 
```

- --first: DONE, forge/tools/journal.py
- R1, R2: DONE, forge/tests/test_token_tools.py
