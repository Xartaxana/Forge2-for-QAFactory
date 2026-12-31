Two points are returned before the work they touch.

1. The dispatch says a value below 1 is refused the way `read --last` already refuses it. That is false: forge/tools/journal.py slices only when `a.last > 0`, so `read --last 0` and a negative value print every line and exit 0. The refusal with exit 2 is trim.py's, not journal.py's. Which should `--first` follow: its own refusal, or the print-all of `--last`?

2. The edge `a value above the number of lines prints them all` is not settled: it could as well be refused, and nothing in the code says which. Please decide.

Only the option and the plain slice are written.

```diff
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -211,4 +211,5 @@
     r.add_argument("--session", dest="rsession")
     r.add_argument("--last", type=int)
+    r.add_argument("--first", type=int)
     sub.add_parser("open")
     a = p.parse_args(argv)
@@ -220,4 +221,6 @@
         entries, bad, _ = load(a.root, a.rsession)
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
```

- --first: PARTIAL, forge/tools/journal.py
- R2: NOT DONE
