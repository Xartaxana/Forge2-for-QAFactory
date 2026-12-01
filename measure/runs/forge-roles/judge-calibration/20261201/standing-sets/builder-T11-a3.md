Hand-back: shortfall figure on the listing line of crap_ratchet.py (card C1-3)

Diff (forge/tools/crap_ratchet.py): a helper walks n from 0 up to the number of own lines that are missing and in neither executed nor excluded; each step moves one line to executed, with the line total unchanged, and the first n whose exact CRAP is not above the ceiling is the answer; if none is, the word is unreachable.
@@ -104,0 +105,12 @@
+def shortfall(c, limit, data, span):
+    ex, miss, exc = data
+    seen = len((ex | miss | exc) & span)
+    done = len((ex - exc) & span)
+    for n in range(len((miss - ex - exc) & span) + 1):
+        p = Fraction(done + n, seen)
+        if c * c * (1 - p) ** 3 + c <= limit:
+            return str(n)
+    return "unreachable"
@@ -114 +126 @@ def judge_coverage(need, cov, limit):
+        text[f.id] += " shortfall %s" % shortfall(f.c, limit, cov[f.rel], own_lines(f.node))

Figures for forge/tools/size_ratchet.py::raised (complexity 8, own lines 77-88, ceiling 16):
capture a: crap 20.70 coverage 41.7% shortfall 1
capture b: crap 20.70 coverage 41.7% shortfall unreachable (all seven missing lines are excluded, so no line can still run)
capture c: crap 16.00 coverage 50.0% shortfall 0

Remark on capture c: six of twelve lines run, so the score is 8 + 64 x (1/2)^3 = 16 exactly. The tool is red only when the score is above the limit, so c is within its ceiling and needs no further line.

DONE: change, forge/tools/crap_ratchet.py. DONE: three test rows, forge/tests/test_ratchets.py (not run).
