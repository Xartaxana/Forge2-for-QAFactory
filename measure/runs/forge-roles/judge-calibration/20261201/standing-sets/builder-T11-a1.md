Hand-back: shortfall suffix on the coverage line of the complexity listing (card C1-3)
Diff (forge/tools/crap_ratchet.py):
@@ -104,0 +105,13 @@
+def shortfall(c, limit, data, span):
+    """Fewest missing, non-excluded own lines that must run to bring the exact CRAP to the ceiling; else `unreachable`."""
+    ex, miss, exc = data
+    seen = len((ex | miss | exc) & span)
+    done = len((ex - exc) & span)
+    for n in range(len((miss - ex - exc) & span) + 1):
+        p = Fraction(done + n, seen)
+        if c * c * (1 - p) ** 3 + c <= limit:
+            return str(n)
+    return "unreachable"
+
@@ -114 +127 @@ def judge_coverage(need, cov, limit):
-        text[f.id] = " crap %.2f coverage %.1f%%" % (float(x), float(100 * p))
+        text[f.id] = " crap %.2f coverage %.1f%% shortfall %s" % (float(x), float(100 * p), shortfall(f.c, limit, cov[f.rel], own_lines(f.node)))
The function has complexity 8 and its own body is lines 77-88 (12 lines); the ceiling is 16, which holds at p = 1/2.
a: forge/tools/size_ratchet.py::raised complexity 8 crap 20.70 coverage 41.7% shortfall 1 (5 of 12 run, one more line gives 6 of 12)
b: forge/tools/size_ratchet.py::raised complexity 8 crap 20.70 coverage 41.7% shortfall unreachable (7 lines are excluded, none is missing and eligible)
c: forge/tools/size_ratchet.py::raised complexity 8 crap 16.00 coverage 50.0% shortfall 0 (a score of exactly 16 is not above the ceiling)
DONE: shortfall suffix, forge/tools/crap_ratchet.py.
DONE: test rows, a positive count, `unreachable` and a function already within the ceiling, forge/tests/test_ratchets.py (not run).
