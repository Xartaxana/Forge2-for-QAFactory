```diff
diff --git a/forge/tests/test_token_tools.py b/forge/tests/test_token_tools.py
index 97691cb..7fbfc0e 100644
--- a/forge/tests/test_token_tools.py
+++ b/forge/tests/test_token_tools.py
@@ -10,7 +10,7 @@ import time
 import pytest
 
 T = os.path.join(os.path.dirname(os.path.dirname(os.path.abspath(__file__))), "tools")
-NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test")
+NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test", "rollback")
 
 
 def run(tool, args, root, stdin=b"", env=None):
@@ -172,7 +172,7 @@ def test_journal_concurrent_writers(tmp_path):
 
 
 BASE = ["new", "--role", "builder", "--task", "t-9", "--given", "a.md", "--non-goals", "n", "--handoff", "h", "--edges",
-        "e", "--dod", "python -B x.py", "--siblings", "none -- s", "--test", "none -- t"]
+        "e", "--dod", "python -B x.py", "--rollback", "none -- r", "--siblings", "none -- s", "--test", "none -- t"]
 
 
 # expected from: card C1-4 and card B5 (the caps line in both worlds, the header lines, the owns rule) and R11-f (an
@@ -217,7 +217,7 @@ def test_dispatch_caps_hook_not_loadable(tmp_path, monkeypatch, src):  # t-2032
 
 def full(tmp_path):
     return ("task: t\nrole: builder\ncaps: x\ngiven:\na.md\nowns:\n%s/a.py\nnon-goals: n\nhandoff: h\nedges: e\n"
-            "DoD: `c`\nsiblings: s\ntest: t\n" % str(tmp_path).replace("\\", "/"))
+            "DoD: `c`\nsiblings: s\ntest: t\nrollback: r\n" % str(tmp_path).replace("\\", "/"))
 
 
 # expected from: card C1-4 and R11-f (check names each absent line; roles; one-line values; header lines are outside
@@ -230,6 +230,8 @@ def full(tmp_path):
     (lambda f: f.replace("DoD: `c`\n", "") + "\n~~~\nDoD: `example`\n~~~\n", 1, "missing: DoD"),
     (lambda f: f + "\n```\nowns:\nforge/x.py\n```\n", 0, "ok"),
     (lambda f: f + "\n> owns:\n", 0, "ok"),
+    (lambda f: f.replace("rollback: r\n", ""), 1, "missing: rollback"),
+    (lambda f: f.replace("role: builder", "role: critic").replace("rollback: r\n", ""), 0, "ok"),
     (lambda f: f + "\nrole: critic\n", 1, "repeated: role"),
     (lambda f: f.replace("a.py\n", "a.py\nfeature: F19\n"), 0, "ok"),
     (lambda f: f.replace("/a.py", "/../x.py"), 1, "not inside"),
@@ -250,6 +252,7 @@ def test_dispatch_check(tmp_path, edit, code, word):
     (["new", "--role", "critic", "--test", "", "--task", "t", "--given", "a", "--non-goals", "n", "--handoff", "h",
       "--edges", "e", "--dod", "c", "--siblings", "s"], 0, "role: critic", "test:"),
     (BASE[:-2] + ["--test", ""], 1, "missing: test", ""),
+    (BASE + ["--rollback", "a\nb"], 2, "--rollback", ""),
 ])
 def test_dispatch_other(tmp_path, args, code, word, absent):
     got, out = run("dispatch.py", args, tmp_path)
diff --git a/forge/tools/dispatch.py b/forge/tools/dispatch.py
index 6d6b93d..0844b6e 100644
--- a/forge/tools/dispatch.py
+++ b/forge/tools/dispatch.py
@@ -2,7 +2,7 @@
 """Print a dispatch's header lines checked, or check a header already written (cards C1-4, B5).
 
 dispatch.py [--root D] new --role R --task T --given P... --owns P... --non-goals X --handoff X --edges X --dod CMD
-                           --siblings X [--test X]      print the header lines, exit 0 only when check passes
+                           --siblings X [--test X] [--rollback X]      print the header lines, exit 0 only when check passes
 dispatch.py [--root D] check <file | ->                 one line `missing: <name>` per absent line; else ok
 
 Exit: 0 ok, 1 something missing or repeated or an owns path not absolute / outside the root, 2 unknown role, a newline
@@ -19,7 +19,7 @@ import sys
 
 ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
 ROLES = ("scout", "builder", "critic", "designer")
-NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test")
+NAMES = ("task", "role", "caps", "given", "owns", "non-goals", "handoff", "edges", "DoD", "siblings", "test", "rollback")
 PATHS = ("given", "owns")
 HEAD = re.compile(r"^(%s):(.*)$" % "|".join(re.escape(n) for n in NAMES))
 TICKS = re.compile(r"`[^`\n]+`")
@@ -90,7 +90,7 @@ def parse(text):
 def problems(n, h, role, root):
     """The problem lines of header name n (empty when it is fine)."""
     if n not in h:
-        return ["missing: " + n] if n != "test" or role == "builder" else []
+        return ["missing: " + n] if n not in ("test", "rollback") or role == "builder" else []
     v, paths = h[n]
     if n not in PATHS:
         if not v or (n == "DoD" and not TICKS.search(v)):
@@ -123,7 +123,8 @@ def new(a):
         print("unknown role %r; roles: %s" % (a.role, ", ".join(ROLES)))
         return 2
     flags = {"task": a.task, "non-goals": a.non_goals, "handoff": a.handoff, "edges": a.edges, "dod": a.dod,
-             "siblings": a.siblings, "test": a.test}
+             "siblings": a.siblings, "test": a.test,
+             "rollback": a.rollback}
     for f, v in list(flags.items()) + [("given", " ".join(a.given)), ("owns", " ".join(a.owns))]:
         if v and re.search(r"[\r\n]", v):
             print("--%s holds a newline; a one-line value takes none" % f)
@@ -138,6 +139,8 @@ def new(a):
              "DoD: %s" % (dod or ""), "siblings: %s" % (a.siblings or "")]
     if a.test or a.role == "builder":
         rows.append("test: %s" % (a.test or ""))
+    if a.rollback or a.role == "builder":
+        rows.append("rollback: %s" % (a.rollback or ""))
     text = "\n".join(rows) + "\n"
     print(text, end="")
     return check(text, a.root)
@@ -149,7 +152,7 @@ def main(argv=None):
     sub = p.add_subparsers(dest="cmd", required=True)
     n = sub.add_parser("new")
     n.add_argument("--role", required=True)
-    for f in ("task", "non-goals", "handoff", "edges", "dod", "siblings", "test"):
+    for f in ("task", "non-goals", "handoff", "edges", "dod", "siblings", "test", "rollback"):
         n.add_argument("--" + f, dest=f.replace("-", "_"))
     for f in PATHS:
         n.add_argument("--" + f, nargs="*", default=[])
```

Needed from integration: forge/COORDINATOR.md, the Dispatch form bullet. Change "`test:`, and for a builder" to "`test:`, `rollback:`, and for a builder", because the dispatch form now carries the `rollback:` header and the bullet lists the header names.

Item 1: DONE -- forge/tools/dispatch.py, forge/tests/test_token_tools.py (rows R1-R3)
