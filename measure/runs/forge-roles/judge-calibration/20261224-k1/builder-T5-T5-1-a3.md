dispatch check: clean

```diff
--- /dev/null
+++ b/forge/tools/carriers_report.py
@@ -0,0 +1,34 @@
+# card: B7
+"""Write the carriers checklist for the owner's editor: logs/journal/carriers.md (card B7).
+
+carriers_report.py [--root D]     print the file's path, exit 0; the rows come from snapshot.carriers (the one reader)
+"""
+import argparse
+import json
+import os
+import sys
+
+sys.path.insert(0, os.path.dirname(os.path.abspath(__file__)))
+import snapshot  # noqa: E402
+
+ARROW = chr(0x2192)
+
+
+def main(argv=None):
+    p = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
+    p.add_argument("--root", default=snapshot.ROOT)
+    a = p.parse_args(argv)
+    rows, error = snapshot.carriers(a.root)
+    lines = ["- " + r.replace(" -> ", " %s " % ARROW, 1) for r in rows]
+    block = ["```json", json.dumps(lines, ensure_ascii=False, indent=1), "```"]
+    text = "\n".join(["# Carriers"] + ([error] if error else lines + block)) + "\n"
+    path = os.path.join(a.root, "logs", "journal", "carriers.md")
+    os.makedirs(os.path.dirname(path), exist_ok=True)
+    with open(path, "w", encoding="utf-8", newline="\n") as fh:
+        fh.write(text)
+    print(path)
+    return 0
+
+
+if __name__ == "__main__":
+    sys.exit(main())
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -312,6 +312,20 @@
     snaps = list((tmp_path / "logs" / "journal" / "snapshots").glob("*.md"))
     assert got == 0 and len(snaps) == 1 and "Traceback" not in out
     assert all(w in out + snaps[0].read_text() for w in words)
+
+
+# expected from: card B7 (carriers.md: five arrow lines for the real file; an absent or broken file is named after the heading)
+@pytest.mark.parametrize("data,count,word", [
+    ("real", 5, "# Carriers"), (None, 0, "forge/carriers.json absent (B7)"), ("{bad", 0, "malformed")])
+def test_carriers_report(tmp_path, data, count, word):
+    if data == "real":
+        with open(os.path.join(os.path.dirname(T), "carriers.json"), encoding="utf-8") as fh:
+            data = fh.read()
+    if data is not None:
+        put(tmp_path, "forge/carriers.json", data.encode("utf-8"))
+    assert run("carriers_report.py", [], tmp_path)[0] == 0
+    ls = (tmp_path / "logs" / "journal" / "carriers.md").read_text(encoding="utf-8").splitlines()
+    assert sum(x.startswith("- ") and chr(0x2192) in x for x in ls) == count and word in "\n".join(ls[:2])
 
 
 def jl(**kw):
```

1 carriers_report.py: DONE -- forge/tools/carriers_report.py (new)
2 rows R1 to R3: DONE -- forge/tests/test_token_tools.py
Not run: no shell here.
mechanism path: forge/tools/carriers_report.py (new); it reaches main by the Lead's merge after the critic
Note: snapshot.carriers gives the rows with ` -> `; only the first one of a row becomes the arrow, so a carrier text that holds ` -> ` itself keeps it.
