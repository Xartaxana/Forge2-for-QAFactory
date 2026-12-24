```diff
diff --git a/forge/tests/test_ratchets.py b/forge/tests/test_ratchets.py
index f751d08..37ab28f 100644
--- a/forge/tests/test_ratchets.py
+++ b/forge/tests/test_ratchets.py
@@ -84,6 +84,21 @@ def cov(root, files, covered, tests="0", excl=False, data=True, keyf=str):
     return ["--coverage-json", os.path.join(root, "cov.json"), "--tests-exit", tests]
 
 
+# expected from: card C1-3, the shortfall edge, by hand for complexity 5 (nine own lines, limit 20): 25 x (1 - n/9)^3 + 5
+# is above 20 at n = 1 and within at n = 2; excluded lines can never run; a fully run body needs none
+@pytest.mark.parametrize("ex, miss, exc, word", [
+    ((), range(2, 11), (), "shortfall 2"),
+    ((), (), range(2, 11), "shortfall unreachable"),
+    (range(2, 11), (), (), "shortfall 0"),
+])
+def test_crap_shortfall(tmp_path, ex, miss, exc, word):
+    root = world(tmp_path, {P: fn("v5", 5)})
+    data = {"executed_lines": list(ex), "missing_lines": list(miss), "excluded_lines": list(exc)}
+    put(root, {"cov.json": json.dumps({"files": {P: data}})})
+    out = run(crap, root, "--coverage-json", os.path.join(root, "cov.json"), "--tests-exit", "0", "--list")[1]
+    assert P + "::v5 complexity 5 crap" in out and word in out
+
+
 LAY = {p: fn("f20", 20) + fn("f21", 21) for p in ("factory/a.py", "forge/tools/a.py", "forge/hooks/a.py", "measure/tools/a.py")}
 LAY["forge/hooks/git/pre-x"] = HOOK + fn("f20", 20) + fn("f21", 21)
 OUT = {"forge/hooks/git/pre-x.next": HOOK + fn("f22", 22), "forge/hooks/b.py.next": fn("f22", 22), "forge/tools/d.json": "{}",
diff --git a/forge/tools/crap_ratchet.py b/forge/tools/crap_ratchet.py
index 223bbe0..f694320 100644
--- a/forge/tools/crap_ratchet.py
+++ b/forge/tools/crap_ratchet.py
@@ -102,6 +102,19 @@ def coverage_of(fn, data):
     return Fraction(len((ex - exc) & span), len(seen)) if seen else Fraction(0)
 
 
+def shortfall(fn, data, limit):
+    """Fewest missing, non-excluded own lines that must run to bring CRAP within the limit, or `unreachable`."""
+    ex, miss, exc = data
+    span = own_lines(fn.node)
+    seen = (ex | miss | exc) & span
+    done = len((ex - exc) & span)
+    for n in range(len((miss - ex - exc) & span) + 1):
+        p = Fraction(done + n, len(seen)) if seen else Fraction(0)
+        if fn.c * fn.c * (1 - p) ** 3 + fn.c <= limit:  # exact, as judge_coverage judges
+            return str(n)
+    return "unreachable"
+
+
 def judge_coverage(need, cov, limit):
     """(red sites, --list suffixes {id: text}, paths absent from the coverage data) of the functions that need coverage."""
     sites, text, lost = [], {}, set()
@@ -111,7 +124,7 @@ def judge_coverage(need, cov, limit):
             continue
         p = coverage_of(f.node, cov[f.rel])
         x = f.c * f.c * (1 - p) ** 3 + f.c  # exact: AT the limit is never red by rounding
-        text[f.id] = " crap %.2f coverage %.1f%%" % (float(x), float(100 * p))
+        text[f.id] = " crap %.2f coverage %.1f%% shortfall %s" % (float(x), float(100 * p), shortfall(f, cov[f.rel], limit))
         if x > limit:
             sites.append((f.id, "crap %.2f (complexity %d, coverage %.1f%%)" % (float(x), f.c, float(100 * p))))
     return sites, text, lost
```

Figures:

```
capture-a: forge/tools/size_ratchet.py::raised complexity 8 crap 20.70 coverage 41.7% shortfall 1
capture-b: forge/tools/size_ratchet.py::raised complexity 8 crap 20.70 coverage 41.7% shortfall unreachable
capture-c: forge/tools/size_ratchet.py::raised complexity 8 crap 16.00 coverage 50.0% shortfall 0
```

Item 1: DONE -- forge/tools/crap_ratchet.py, forge/tests/test_ratchets.py
