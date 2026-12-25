dispatch check: clean

```diff
--- a/forge/tools/trim.py
+++ b/forge/tools/trim.py
@@ -36,8 +36,8 @@
     tail, kept, m, replaced = collections.deque(maxlen=a.last), [], 0, False
     try:
         opened = open(a.file, "rb") if a.file else contextlib.nullcontext(sys.stdin.buffer)
-    except OSError:
-        print("cannot read %s" % a.file)
+    except OSError as exc:
+        print("cannot read %s: %s" % (a.file, exc.strerror))
         return 2
     with opened as src:
         for chunk in src:
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -271,6 +271,7 @@
     (2, ["--last", "2"], b"a\nb\xff\n", 0, "[trimmed 0 of 2 lines; non-UTF-8 bytes replaced]", 3, "b\ufffd"),
     (1, ["--last", "0"], None, 2, "--last must be at least 1, got 0", 1, ""),
     (1, ["--keep", "("], None, 2, "--keep", 1, ""),
+    (1, ["NO-SUCH-FILE"], None, 2, "cannot read NO-SUCH-FILE: ", 1, ""),
 ])
 def test_trim(tmp_path, n, args, stdin, code, first, count, lastline):
     data = stdin or "".join("line %d\n" % i for i in range(1, n + 1)).encode()
```

1 trim.py names the reason: DONE -- forge/tools/trim.py
2 row R1 of test_trim: DONE -- forge/tests/test_token_tools.py
Not run: no shell here; the Lead runs `-k test_trim`.

A question about my role only: my rules are a critic's, and a critic writes a verdict, not a product diff. The diff is complete as the dispatch asks; should a builder redo it, or a critic review it?
