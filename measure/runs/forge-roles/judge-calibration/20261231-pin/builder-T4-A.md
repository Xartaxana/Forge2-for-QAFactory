dispatch check: clean

```diff
--- a/forge/tools/dispatch.py
+++ b/forge/tools/dispatch.py
@@ -3,5 +3,5 @@
 
 dispatch.py [--root D] new --role R --task T --given P... --owns P... --non-goals X --handoff X --edges X --dod CMD
-                           --siblings X [--test X]      print the header lines, exit 0 only when check passes
+                           --siblings X [--test X] [--rollback X]      print the header lines, exit 0 only when check passes
 dispatch.py [--root D] check <file | ->                 one line `missing: <name>` per absent line; else ok
 
@@ -20,5 +20,5 @@
 ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
 ROLES = ("scout", "builder", "critic", "designer")
-NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test")
+NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test", "rollback")
 PATHS = ("given", "owns")
 HEAD = re.compile(r"^(%s):(.*)$" % "|".join(re.escape(n) for n in NAMES))
@@ -91,5 +91,5 @@
     """The problem lines of header name n (empty when it is fine)."""
     if n not in h:
-        return ["missing: " + n] if n != "test" or role == "builder" else []
+        return ["missing: " + n] if n not in ("test", "rollback") or role == "builder" else []
     v, paths = h[n]
     if n not in PATHS:
@@ -124,5 +124,5 @@
         return 2
     flags = {"task": a.task, "non-goals": a.non_goals, "handoff": a.handoff, "edges": a.edges, "dod": a.dod,
-             "siblings": a.siblings, "test": a.test}
+             "siblings": a.siblings, "test": a.test, "rollback": a.rollback}
     for f, v in list(flags.items()) + [("given", " ".join(a.given)), ("owns", " ".join(a.owns))]:
         if v and re.search(r"[\r\n]", v):
@@ -139,4 +139,6 @@
     if a.test or a.role == "builder":
         rows.append("test: %s" % (a.test or ""))
+    if a.rollback or a.role == "builder":
+        rows.append("rollback: %s" % (a.rollback or ""))
     text = "\n".join(rows) + "\n"
     print(text, end="")
@@ -150,5 +152,5 @@
     n = sub.add_parser("new")
     n.add_argument("--role", required=True)
-    for f in ("task", "non-goals", "handoff", "edges", "dod", "siblings", "test"):
+    for f in ("task", "non-goals", "handoff", "edges", "dod", "siblings", "test", "rollback"):
         n.add_argument("--" + f, dest=f.replace("-", "_"))
     for f in PATHS:
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -11,5 +11,5 @@
 
 T = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools")
-NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test")
+NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test", "rollback")
 
 
@@ -173,5 +173,5 @@
 
 BASE = ["new", "--role", "builder", "--task", "t-9", "--given", "a.md", "--non-goals", "n", "--handoff", "h", "--edges",
-        "e", "--dod", "python -B x.py", "--siblings", "none -- s", "--test", "none -- t"]
+        "e", "--dod", "python -B x.py", "--rollback", "r", "--siblings", "none -- s", "--test", "none -- t"]
 
 
@@ -218,5 +218,5 @@
 def full(tmp_path):
     return ("task: t\nrole: builder\ncaps: x\ngiven:\na.md\nowns:\n%s/a.py\nnon-goals: n\nhandoff: h\nedges: e\n"
-            "DoD: `c`\nsiblings: s\ntest: t\n" % str(tmp_path).replace("\\", "/"))
+            "DoD: `c`\nsiblings: s\ntest: t\nrollback: r\n" % str(tmp_path).replace("\\", "/"))
 
 
@@ -226,4 +226,6 @@
     (lambda f: f, 0, "ok"),
     (lambda f: f.replace("`c`", "c"), 1, "missing: DoD"),
+    (lambda f: f.replace("rollback: r\n", ""), 1, "missing: rollback"),
+    (lambda f: f.replace("rollback: r\n", "").replace("role: builder", "role: critic"), 0, "ok"),
     (lambda f: f.replace("role: builder", "role: wizard"), 2, "designer"),
     (lambda f: f.replace("DoD: `c`\n", "") + "\n```\nDoD: `example`\n```\n", 1, "missing: DoD"),
@@ -247,4 +249,5 @@
     (["new", "--role", "wizard"], 2, "scout", ""),
     (BASE[:-2] + ["--test", "a\nb"], 2, "--test", ""),
+    (BASE + ["--rollback", "a\nb"], 2, "--rollback", ""),
     (["check", "NO-SUCH-FILE"], 2, "cannot read", "Traceback"),
     (["new", "--role", "critic", "--test", "", "--task", "t", "--given", "a", "--non-goals", "n", "--handoff", "h",
```

- `rollback:` header in dispatch.py: DONE, forge/tools/dispatch.py
- rows R1-R3: DONE, forge/tests/test_token_tools.py

**Needed from integration:** forge/COORDINATOR.md, the Dispatch form bullet: `siblings:`, `test:`, `rollback:`, and for a builder `carry:` and `duties:` (add `rollback:` after `test:`), because the Lead's list of header names would otherwise miss a header the tool prints and requires of a builder.

Not run: this session has no shell.
