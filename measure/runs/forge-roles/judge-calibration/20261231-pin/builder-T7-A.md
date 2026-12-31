dispatch check: clean
(1) the claim that nothing reads the line holds; (2) fit; (3) none; (4) not printed, forge/tools/trim.py

```diff
--- a/forge/tools/trim.py
+++ b/forge/tools/trim.py
@@ -37,6 +37,6 @@
     try:
         opened = open(a.file, "rb") if a.file else contextlib.nullcontext(sys.stdin.buffer)
-    except OSError:
-        print("cannot read %s" % a.file)
+    except OSError as exc:
+        print("cannot read %s: %s" % (a.file, exc.strerror))
         return 2
     with opened as src:
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -272,4 +272,5 @@
     (1, ["--last", "0"], None, 2, "--last must be at least 1, got 0", 1, ""),
     (1, ["--keep", "("], None, 2, "--keep", 1, ""),
+    (1, ["NO-SUCH-FILE"], None, 2, "cannot read NO-SUCH-FILE: ", 1, ""),
 ])
 def test_trim(tmp_path, n, args, stdin, code, first, count, lastline):
```

- reason in trim.py's read error, one test_trim row: DONE, forge/tools/trim.py, forge/tests/test_token_tools.py
The exit stays 2. Not run: no shell.
