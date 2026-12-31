```diff
--- a/forge/tools/trim.py
+++ b/forge/tools/trim.py
@@ -37,6 +37,6 @@
     try:
         opened = open(a.file, "rb") if a.file else contextlib.nullcontext(sys.stdin.buffer)
-    except OSError:
-        print("cannot read %s" % a.file)
+    except OSError as exc:
+        print("cannot read %s: %s" % (a.file, exc.strerror or exc))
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

dispatch check: clean. On point (4): the rules point at forge/tools/dispatch.py::MECHANISM for the mechanism paths, and that list is not in this tree's dispatch.py; the dispatch printed no `mechanism:` line. `or exc` covers an OSError whose strerror is empty.
