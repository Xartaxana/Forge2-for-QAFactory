# Code review: `forge/tools/to_main.py`, the landing command (L-709CWD)

Critic t-11605ZSB, 29.12.2026. Diff 8edec601b..3fbc1bf53, spec `forge/specs/20261229-land-command-draft.md`, builder t-11592ZSB.

forge/tools/to_main.py: blocker -- steps 1 to 5 and the exit table are built as written; the tidying can delete another worktree with unsaved work and exit 0 (N1); the other fixes go in the same round
forge/tests/test_to_main.py: fit_with_fixes -- all rows of the card are there; three load-bearing lines can be broken with every row green (N8), and 163 s becomes 30 to 37 s with the rows kept (N10)
forge/docs/road.md, forge/COORDINATOR.md: fit_with_fixes -- both say the branch is removed; only the one on origin is (N9)
forge/mechanisms.json, forge/calibration.md, forge/rule-origins.md, forge/docs/README.md: fit -- as the card's section 4; the line count changes with the fixes
failure_class: spec (N1, N2, N3, N7: orders and answers the card does not name; the builder built what it says)
Blocks the merge: N1. Fix before merge: N2 to N10.

## Findings

**N1 (blocks). A worktree inside the worktree is deleted with its unsaved work.** to_main.py:385-403, `drop_tree`.
World: `w/t-1` landed; in its folder, under a path git ignores (`.claude/worktrees/`), stands a second linked worktree with an uncommitted file. Result: exit 0, `removed: worktree ... (1 ignored paths with it: .claude/)`, the file is gone. git refuses for an untracked file, but asks nothing about a worktree in an ignored folder. Fix: git's own list of worktrees is asked first; one inside is a leftover, exit 4.
How likely: none of the 18 worktrees git lists for this repository now stands in another. It blocks because the loss cannot be undone and the dispatch says "tidying removes no work".
Same command, same gap: `forge/hooks/session_start.py::remove_tree` (read, not run), outside this node's owns. The Lead widens the round or sends a builder.
Residual: an ordinary clone in an ignored folder still goes, named among the first five ignored paths.

**N2. A full list of pull requests is a cut one, and a held draft lands.** :122-127, :138, :165.
`--limit 100` with 100 rows returned: nothing tells it from "that is all"; a draft at place 101 whose head is in the span is not seen. Run with exactly 100 rows: exit 0, merged, no word. Fix: one limit of 1000, a full answer is refused.

**N3. A draft held during the wait is not seen, when it is another pull request.** :356.
The accepts are asked again before the merge, the other drafts are not. Run: a second pull request at H becomes a draft at the look; result: merged. The card orders this check only at the start, so this is a gap of the card against "nothing merges that is a draft". Fix: one more call in `merge`.

**N4. After the merge call the tool can still say "nothing merged".** :363-367.
The state reads CLOSED after the call: `judged` raises first and prints `pending: pull request 7 is closed, nothing merged`. Card, step 4 (N6 of the plan review): never after that call. Fix: the state is named, with the host's words.

**N5. The door names the wrong task on a joined branch.** :216.
`w/t-1` holds the accepted `t-0` and `t-1` and one later commit of `t-1`. `carried[0]` is the first task of the journal, so the door orders to move `w/t-0` and accept `t-0` anew for work of `t-1`. Fix: the branch's own task first.

**N6. An accepted branch that is in main already is told "no accept of a task covers it".** :188.
Order: a neighbour's landing brings H; `w/t-1` never had a pull request. The span is empty, the sentence is false and the door asks for an accept that exists. Fix: its own refusal.

**N7. Two answers read wrongly.**
(a) :70, a line of the check runs that does not begin with `{` is dropped. A failed run glued behind a warning of gh, `all-green` on the next line: green, merged. Contrived, since stderr is joined to the answer, but the direction is wrong. Fix: a line that holds `{` and does not parse is "not read".
(b) :380, the host removes the branch by itself between the look and the deletion: exit 4 with `left: remote branch`, though nothing is left. Fix: after a failed deletion origin is asked again.

**N8. Lines that no row guards.** Three mutants, all survived (Probe below): "the branch moved on origin"; "the landed commit is in origin/main" before the tidying (without it a squashed branch is deleted there); "main is ahead at the start, strict". And by reading: no row looks at the merge text, so `landed-by:`, the only thing K27 counts, can go unseen. Fix: four rows in the test diff.

**N9. Two sentences claim more than the code does.** The local branch stays, as an owed command.
- `forge/docs/road.md`, "merges it and removes the branch and its worktree;" becomes "merges it and removes the branch on GitHub and its worktree here;"
- `forge/COORDINATOR.md`, "to_main.py lands a branch and removes both;" becomes "to_main.py lands a branch, removes its worktree and its branch on origin;" (30 bytes more: 63146 of 63187, from the builder's 63116)
- `forge/mechanisms.json`, row of to_main.py: "417 nonblank lines" becomes "427 nonblank lines" (grep -c ., with the code diff below applied alone)

**N10. The test file's time.** See question 2.

## Question 1: which lines are not needed

Few. Of 417 nonblank lines I can take out about five without dropping something the card orders:
- `unaccepted`: one `for-each-ref` for all branches instead of one `rev-parse` per open task (2 lines, and a process per open task);
- `bare`: one `git log` for the ten names instead of ten (no line, nine processes);
- the door "merge origin/main into" stands twice, `moved_main` and `judged`: one helper `behind` (3 lines).
They are in the code diff; with the fixes it ends at 427. The estimate of 210-230 was wrong, not the build: 37 lines are docstrings, and most of the rest is one stop with its sentence and door per row of the card's table. I took out two more (the unknown state in `found`, the unread worktree list in `push`) and put them back: the card's `otherwise:` line asks for both. To go lower the Lead must drop doors from the card; no function is over 27 lines, so I do not advise it.

## Question 2: the test time

The cost is processes: 862 git calls in the file. Three changes, all rows kept: one world for the file, a branch per story; a commit made by one `fast-import` instead of six calls; the same question to git answered from memory until the test or a push changes something. Now about 350 git calls.
Measured here, same hour: before 60 s, after 30, 31, 30 and 37 s. The builder's 163 s came from a busier machine, so the honest claim is about half, under a minute when the machine is not loaded. The 10 s of TESTING.md item 5 is not reached; time on CI not measured. Each story also passes when run alone.

## Standing questions

- Q1 spec fit: N4; the rest of steps 1 to 5, the exit table and the owed lines match.
- Q2 silent points: fit. The builder's own check in place of `journal.own_tip` is right: own_tip answers "" when git cannot say. A crash as 3 and the added `title` field are right too. A call after the merge prints no card line: true, small, the card's own gap.
- Q3 seams: fit, one line or row per foreign file, nothing reordered.
- Q4 neighbours: see class completeness.
- Q5 tests: N8, N10. Expected values come from the card; no duplicate row. 304 nonblank test lines against 427 of code after the diffs.
- Q6 DUPLICATION AND CONSISTENCY: `remove_tree` is the known second road, kept by the Lead's ruling (card, section 9); others none found: `worktree", "remove|ls-remote|is-ancestor|gh pr` in the builder's `similar:` list, read against the diff.
- Q7 CODE QUALITY: fit, longest function 27 lines, no dead branch; the doubled door above.
- Q8 line ends: LF, kept. Q9 ratchets: a new row, no raise.
- Q10 frame: n/a, a forge tool. VARIETY: fit, an unknown answer stops with its words and a door.
- Q11 judgment in code: fit. Q12 one road: fit, no project name; another host is refused with a door.
- otherwise: tried an unknown pull request state (stops), a rejected task under an accepted head (goes on, as the card's rule reads), 30 rows of forks under the same branch name (opens its own), `status.showUntrackedFiles=no` (the file stands).
- docs: N9. `friction:` and `similar:` of the report match the diff.

class completeness: surface "an answer that is empty, late, cut or wrong": pull request lists (N2, N3), view (N4), check runs (N7a), protection, ls-remote (N7b), push, journal, `rev-list`, `show`, worktree list (N1), fetch walked; no other fault. Axis 1: `session_start.py::remove_tree` (N1).

## Probe

`mutate_once.py`, three runs, each in a clean clone of 3fbc1bf53, each control green:
- `if refs.get("refs/heads/" + self.b) != self.h:` to `if False:`, test_what_never_merges: `outcome: survived`
- `if rc is None or not ancestor(self.h, "refs/remotes/origin/main"):` to `if rc is None:`, test_what_is_left: `outcome: survived`
- `if self.strict is True and not ancestor("refs/remotes/origin/main", self.h):` to `if False:`, test_what_never_merges: `outcome: survived`
The new rows aim at these lines; that they kill the three is traced, not run (the limit of three is used up).

replacement texts: N1 to N9 re-read; not re-read: none. The diffs were applied and run in my clone: 5 passed. Traced or run on: nested worktree, none; full list, short list; drafts at the start, in the wait; states OPEN, MERGED, CLOSED, unread after the merge call; joined and single branch; H in main and not; a glued, a cut and a whole answer; a deletion refused and overtaken.

## Trail

- Read whole: the card, the plan review, to_main.py, test_to_main.py, cardfacts.py, child.py, the build report, the diff of the other files. In part: journal.py (load, states, git_rc to worktree_blocks, cut_point, own_tip), session_start.py (tree_state, remove_tree), mutate_once.py, pre-push (head), TESTING.md, ROLES.md (critic).
- Control at 3fbc1bf53: `5 passed in 60.17s`. After the diffs: `5 passed in 37.38s`, before the last small edit `30.95s`, `30.12s`, `29.51s`.
- The new test file against the old code: `3 failed, 2 passed` (the table, test_the_state_decides, test_what_is_left).
- Eleven scenarios (`scen.py` in the scratch folder `t-11605ZSB-1`), old code and new: N1 to N7 each shown before and gone after.
- `size_ratchet.py`, `suppress_ratchet.py`, `refs.py check` in my clone: no complaint; `lint` and `clone` judged no raises against that base. CI judges.
- `git apply --check` of the two diffs together on 3fbc1bf53: applies. The worktree was not changed.

## The code diff

```diff
diff --git a/forge/tools/to_main.py b/forge/tools/to_main.py
index 7147e3619..ec7fc9cd1 100644
--- a/forge/tools/to_main.py
+++ b/forge/tools/to_main.py
@@ -32,2 +32,3 @@ POLL_S, LOOK_S, LOOKS = 30, 5, 5  # between two looks of the wait; between and h
 GH_CAP, PUSH_CAP, NET_S, REMOVE_S = 60, 1800, 60, 600
+LIMIT = 1000  # pull requests a list call may give; a full list is a cut one
 QUIET = {"GH_PROMPT_DISABLED": "1", "GH_NO_UPDATE_NOTIFIER": "1", "GIT_TERMINAL_PROMPT": "0"}  # a prompt would hang to the cap
@@ -69,3 +70,3 @@ def data(args, fields, kind=dict):
     try:
-        got = [json.loads(x) for x in words.splitlines() if x.startswith(("{", "["))]
+        got = [json.loads(x) for x in words.splitlines() if "{" in x or x.startswith("[")]  # a run glued to a warning: not read
     except ValueError:
@@ -93,3 +94,4 @@ def ancestor(commit, of):
 def linked_tree(branch):
-    """(the porcelain block of the linked worktree that holds the branch, or None; "") or (None, why)."""
+    """(the porcelain block of the linked worktree that holds the branch, or None; "") or (None, why). inside: the worktrees
+    that stand in its folder."""
     blocks, why = journal.worktree_blocks(ROOT)
@@ -97,3 +99,5 @@ def linked_tree(branch):
         return None, why
-    return next((b for b in blocks[1:] if b.get("branch") == "refs/heads/" + branch), None), ""
+    paths = [b["worktree"] for b in blocks]
+    return next((dict(b, inside=[p for p in paths if p.startswith(b["worktree"] + "/")]) for b in blocks[1:]
+                 if b.get("branch") == "refs/heads/" + branch), None), ""
 
@@ -122,3 +126,4 @@ class Land:
     def listed(self, args, fields):
-        rows, words = data(["pr", "list", "--repo", self.repo] + args + ["--json", fields], fields.split(","), list)
+        rows, words = data(["pr", "list", "--repo", self.repo, "--limit", str(LIMIT)] + args + ["--json", fields],
+                           fields.split(","), list)
         if rows is None:
@@ -126,2 +131,4 @@ class Land:
             raise Stop(words, "install GitHub's `gh`" if absent else "`gh auth login`, then call again")
+        if len(rows) >= LIMIT:
+            raise Stop("more than %d pull requests: a held one may be unseen" % (LIMIT - 1), "land it by hand")
         return rows
@@ -137,3 +144,3 @@ class Land:
         """True when this commit is merged already; else self.number is the open pull request, if there is one."""
-        rows = self.listed(["--head", self.b, "--base", "main", "--state", "all", "--limit", "30"],
+        rows = self.listed(["--head", self.b, "--base", "main", "--state", "all"],
                            "number,state,isDraft,headRefOid,isCrossRepository,title")
@@ -162,5 +169,5 @@ class Land:
     def other_drafts(self):
-        """A draft whose head comes with this branch would be merged along."""
+        """A draft whose head comes with this branch would be merged along. Asked again right before the merge, as accepts."""
         span = self.span()
-        for r in self.listed(["--state", "open", "--limit", "100"], "number,isDraft,headRefOid,title"):
+        for r in self.listed(["--state", "open"], "number,isDraft,headRefOid,title"):
             if r["isDraft"] and r["number"] != self.number and r["headRefOid"] in span:
@@ -179,2 +186,4 @@ class Land:
         span = self.span()
+        if not span:
+            raise Stop("%s is in main already" % self.b, "nothing to land; the branch and its worktree are removed by hand")
         tasks = [cardfacts.task_of(t, lines) for t, lines in of.items()]
@@ -197,7 +206,5 @@ class Land:
         when git cannot say and for a tip the local main holds, and both must stop here."""
-        for task, state in states.items():
-            if state not in ("open", "pending"):
-                continue
-            tip = git(["rev-parse", "--verify", "-q", "refs/heads/w/" + task], ok=(0, 1))[1].strip()
-            if tip in span and tip != journal.cut_point(ROOT, task)[0]:
+        tips = git(["for-each-ref", "--format=%(objectname) %(refname:lstrip=3)", "refs/heads/w/"])[1]
+        for tip, task in (x.split(" ", 1) for x in tips.splitlines()):
+            if states.get(task) in ("open", "pending") and tip in span and tip != journal.cut_point(ROOT, task)[0]:
                 raise Stop("%s is not accepted" % task, "accept or reject it")
@@ -214,8 +221,9 @@ class Land:
             return
-        named = [git(["log", "-1", "--format=%h %s", sha])[1].strip() for sha in loose[:10]]
-        t, tree = carried[0]["id"], linked_tree("w/" + carried[0]["id"])[0]
+        named = git(["log", "--no-walk=unsorted", "--format=%h %s"] + loose[:10])[1].strip()
+        first = min(carried, key=lambda c: "w/" + c["id"] != self.b)  # the branch's own task before a joined one
+        t, tree = first["id"], linked_tree("w/" + first["id"])[0]
         move = "`git -C %s merge --ff-only %s`" % (tree["worktree"], self.h) if tree else (
-            "`git branch -f w/%s %s` (deleted: first `git branch w/%s %s`)" % (t, self.h, t, carried[0]["head"]))
+            "`git branch -f w/%s %s` (deleted: first `git branch w/%s %s`)" % (t, self.h, t, first["head"]))
         bring = "" if self.b == "w/" + t else "bring w/%s to the commit: %s; " % (t, move)
-        raise Stop("%d commit(s) with no accept, beside %s:\n%s" % (len(loose), t, "\n".join(named)),
+        raise Stop("%d commit(s) with no accept, beside %s:\n%s" % (len(loose), t, named),
                    bring + "then a new accept of %s on its check, with a critic's word where one is owed" % t)
@@ -231,7 +239,6 @@ class Land:
         if self.strict is True and not ancestor("refs/remotes/origin/main", self.h):
-            raise self.moved_main()
+            raise self.behind("main moved ahead of %s" % self.h[:9])
 
-    def moved_main(self):
-        return Stop("main moved ahead of %s" % self.h[:9],
-                    "merge origin/main into `%s` in its worktree, resolve, commit, call again" % self.b)
+    def behind(self, why):
+        return Stop(why, "merge origin/main into `%s` in its worktree, resolve, commit, call again" % self.b)
 
@@ -290,4 +297,3 @@ class Land:
         if pr["mergeable"] == "CONFLICTING":
-            raise Stop("pull request %s conflicts with main" % self.number,
-                       "merge origin/main into `%s` in its worktree, resolve, commit, call again" % self.b)
+            raise self.behind("pull request %s conflicts with main" % self.number)
         return "open"
@@ -299,3 +305,3 @@ class Land:
         if self.strict is True and not ancestor(refs.get("refs/heads/main", ""), self.h):
-            return self.moved_main()
+            return self.behind("main moved ahead of %s" % self.h[:9])
         return None
@@ -356,2 +362,3 @@ class Land:
     def merge(self, title):
+        self.other_drafts()
         self.accepts()
@@ -363,5 +370,6 @@ class Land:
             pr = self.view()[0]
-            if pr and pr["state"] != "OPEN" and self.judged(pr) == "merged":
+            if pr and pr["state"] == "MERGED" and pr["headRefOid"] == self.h:
                 return
-        line = "pending: pull request %s is still open after the merge call: %s; the host may yet merge it" % (self.number, said)
+        state = "still open" if pr and pr["state"] == "OPEN" else pr and "%s at %s" % (pr["state"], pr["headRefOid"])
+        line = "pending: pull request %s is %s after the merge call: %s; the host may yet merge it" % (self.number, state, said)
         raise Stop(said, "those words", 3, line if pr else "not known whether it merged: %s" % said)
@@ -379,3 +387,3 @@ class Land:
                             "origin", "--delete", self.b], GH_CAP)  # forces nothing: refused when somebody pushed since
-        if code != 0:
+        if code != 0 and "refs/heads/" + self.b in (self.remote()[0] or refs):  # the host may have removed it meanwhile
             return "remote branch %s -- %s" % (self.b, words)
@@ -391,2 +399,4 @@ class Land:
             return "worktree %s -- its HEAD is not the landed commit" % path
+        if tree["inside"]:  # git asks nothing about one in an ignored folder and deletes it with its unsaved work
+            return "worktree %s -- another worktree stands in it: %s" % (path, tree["inside"][0])
         out, why = journal.git_text(path, ["status", "--porcelain", "--ignored", "--untracked-files=normal"])
```

## The test diff

```diff
diff --git a/forge/tests/test_to_main.py b/forge/tests/test_to_main.py
index 502d42bf0..1c09341e6 100644
--- a/forge/tests/test_to_main.py
+++ b/forge/tests/test_to_main.py
@@ -15,2 +15,3 @@ to_main = __import__("to_main")
 
+KNOWN = {}  # what git answered since the last change
 GREEN = {"name": "all-green", "status": "completed", "conclusion": "success", "html_url": "u"}
@@ -18,4 +19,6 @@ GREEN = {"name": "all-green", "status": "completed", "conclusion": "success", "h
 
-def sh(cwd, *args):
-    return subprocess.run(["git", "-C", str(cwd)] + list(args), check=True, capture_output=True, text=True).stdout.strip()
+def sh(cwd, *args, text=""):
+    KNOWN.clear()
+    done = subprocess.run(["git", "-C", str(cwd)] + list(args), check=True, capture_output=True, input=text.encode())
+    return done.stdout.decode().strip()
 
@@ -23,20 +26,34 @@ def sh(cwd, *args):
 class World:
-    def __init__(self, tmp, mp, capsys):
+    """One for the file, a branch per row and per story. Git answers a question of to_main.py again from KNOWN until the test or a
+    push changes something: a process costs up to 100 ms on Windows, and forty rows ask the same."""
+
+    def __init__(self, tmp, mp):
         for k in [k for k in os.environ if k.startswith("GIT_")]:
             mp.delenv(k)
-        self.bare, self.root, self.tree, self.capsys, self.clock = tmp / "o.git", tmp / "main", tmp / "wt", capsys, itertools.count()
+        self.tmp, self.bare, self.root, self.hooks, self.clock = tmp, tmp / "o.git", tmp / "main", tmp / "hooks", itertools.count()
         sh(tmp, "init", "-q", "--bare", "-b", "main", "o.git")
         sh(tmp, "init", "-q", "-b", "main", "main")
-        for where in (self.bare, self.root):
-            for k, v in (("user.name", "t"), ("user.email", "t@t"), ("core.autocrlf", "false"), ("core.hooksPath", str(tmp / "hooks"))):
-                sh(where, "config", k, v)
-        sh(self.root, "config", "url.%s.insteadOf" % self.bare.as_posix(), "https://github.com/acme/shop.git")
-        sh(self.root, "remote", "add", "origin", "https://github.com/acme/shop.git")
-        self.hooks = tmp / "hooks"
-        self.commit("a.py")
+        # no upkeep: git would pack the refs that tip() reads as files
+        own = '[user]\nname = t\nemail = t@t\n[core]\nautocrlf = false\nhooksPath = "%s"\n[maintenance]\nauto = false\n[gc]\nauto = 0\n' % self.hooks.as_posix()
+        for path, more in ((self.bare / "config", ""), (self.root / ".git" / "config", (
+                '[url "%s"]\ninsteadOf = https://github.com/acme/shop.git\n[remote "origin"]\nurl = https://github.com/acme/shop.git\n'
+                "fetch = +refs/heads/*:refs/remotes/origin/*\n") % self.bare.as_posix())):
+            with open(path, "a") as fh:
+                fh.write(own + more)
+        self.commit("a.py", "main", None)
+        sh(self.root, "reset", "-q", "--hard")
         sh(self.root, "push", "-q", "origin", "main")
         (self.root / "logs" / "journal").mkdir(parents=True)
-        real = to_main.child.run_child
+        self.journal = self.root / "logs" / "journal" / "s1.jsonl"
+        real, rc = to_main.child.run_child, to_main.journal.git_rc
         mp.setattr(to_main.child, "run_child", lambda argv, env, text, cap, err: self.gh(argv[1:], text) if argv[0] == "gh"
-                   else (self.calls.append(argv[3:]), real(argv, env, text, cap, err))[1])
+                   else (KNOWN.clear(), self.calls.append(argv[3:]), real(argv, env, text, cap, err))[2])
+
+        def git_rc(root, args, *a, **kw):
+            key = (str(root), *args)
+            if key not in KNOWN:
+                KNOWN[key] = rc(root, args, *a, **kw)
+            return KNOWN[key]
+
+        mp.setattr(to_main.journal, "git_rc", git_rc)
         mp.setattr(to_main, "ROOT", str(self.root))
@@ -44,3 +61,2 @@ class World:
         mp.setattr(to_main, "time", types.SimpleNamespace(monotonic=lambda: next(self.clock), sleep=lambda s: None))
-        self.reset("")
 
@@ -50,13 +66,13 @@ class World:
 
-    def commit(self, path, branch=None, base="main"):
-        if branch:
-            new = not sh(self.root, "branch", "--list", branch)
-            sh(self.root, "checkout", "-q", *(["-b", branch, base] if new else [branch]))
-        (self.root / path).parent.mkdir(parents=True, exist_ok=True)
-        (self.root / path).write_text(path)
-        sh(self.root, "add", path)
-        sh(self.root, "commit", "-qm", "add " + path)
-        sha = sh(self.root, "rev-parse", "HEAD")
-        sh(self.root, "checkout", "-q", "main")
-        return sha
+    def tip(self, branch, where=None):
+        """Read from the file: no process, and nothing changed."""
+        path = (where or self.root / ".git") / "refs" / "heads" / branch
+        return path.read_text().strip() if path.exists() else ""
+
+    def commit(self, path, branch, base="main"):
+        """One commit of one file by one process, no checkout."""
+        start = self.tip(branch) or base and (self.tip(base) or sh(self.root, "rev-parse", base))
+        sh(self.root, "fast-import", "--quiet", text="commit refs/heads/%s\ncommitter t <t@t> %d +0000\ndata %d\nadd %s\n%sM 100644 inline %s\ndata 1\nx\n" % (
+            branch, 1766966400 + next(self.clock), len(path) + 4, path, "from %s\n" % start if start else "", path))
+        return self.tip(branch)
 
@@ -66,3 +82,9 @@ class World:
         sh(self.root, "checkout", "-q", "main")
-        return sh(self.root, "rev-parse", branch)
+
+    def story(self, task, base="main"):
+        """An accepted task in a linked worktree of its own, and a stand-in that shows nothing yet."""
+        self.tree, self.branch = self.tmp / task, "w/" + task
+        self.reset(self.task(task, base))
+        sh(self.root, "worktree", "add", "-q", str(self.tree), self.branch)
+        return self.head
 
@@ -70,3 +92,3 @@ class World:
         line = dict(fields, task=task, event=event, ts="2026-12-29T00:00:00.%06dZ" % next(self.clock))
-        with open(self.root / "logs" / "journal" / "s1.jsonl", "a") as fh:
+        with open(self.journal, "a") as fh:
             fh.write(json.dumps(line) + "\n")
@@ -84,3 +106,3 @@ class World:
     def on_origin(self, ref):
-        return sh(self.bare, "for-each-ref", "--format=%(objectname)", "refs/heads/" + ref)
+        return self.tip(ref, self.bare)
 
@@ -102,2 +124,3 @@ class World:
         if what == "merge":
+            self.said = text
             if self.merges:
@@ -112,4 +135,4 @@ class World:
 
-    def run(self, branch):
-        code = to_main.main([branch, "--wait", "1"])
+    def run(self, branch=None):
+        code = to_main.main([branch or self.branch, "--wait", "1"])
         return code, self.capsys.readouterr().out
@@ -120,15 +143,12 @@ class World:
 
-@pytest.fixture
-def make(tmp_path, monkeypatch, capsys):
-    def one(name="w"):
-        (tmp_path / name).mkdir()
-        return World(tmp_path / name, monkeypatch, capsys)
-    return one
+@pytest.fixture(scope="module")
+def world(tmp_path_factory):
+    with pytest.MonkeyPatch.context() as mp:
+        yield World(tmp_path_factory.mktemp("w"), mp)
 
 
-def one_task(w):
-    head = w.task("t-1")
-    sh(w.root, "worktree", "add", "-q", str(w.tree), "w/t-1")
-    w.reset(head)
-    return head
+@pytest.fixture
+def w(world, capsys):
+    world.capsys = capsys
+    return world
 
@@ -143,12 +163,12 @@ def run_of(name="all-green", conclusion="success", status="completed"):
 
-def test_what_never_merges(make, monkeypatch):
-    w = make()
-    one = one_task(w)
+def test_what_never_merges(w, monkeypatch):
+    one = w.story("t-1")
     w.task("t-12")
     w.commit("forge/specs/note.md", "w/t-12")
-    w.commit("b.py")
+    w.commit("b.py", "main")
+    sh(w.root, "reset", "-q", "--hard")
     sh(w.root, "push", "-q", "origin", "main")
     w.merged("w/t-12", "main")
-    w.task("t-6")
     w.task("t-7")
+    w.task("t-6")
     w.commit("t-10.py", "w/t-9")
@@ -164,7 +184,10 @@ def test_what_never_merges(make, monkeypatch):
 
+    def refs():
+        return {p: p.read_text() for p in (w.bare / "refs").rglob("*") if p.is_file()}
+
     def check(name, code, word, branch="w/t-1", early=False, **host):
-        w.reset(sh(w.root, "rev-parse", branch))
+        w.reset(w.tip(branch))
         for k, v in host.items():
             setattr(w, k, v)
-        before = sh(w.bare, "for-each-ref")
+        before = refs()
         got, out = w.run(branch)
@@ -172,3 +195,3 @@ def test_what_never_merges(make, monkeypatch):
         if early:
-            assert (w.did("push"), w.did("pr", "create"), sh(w.bare, "for-each-ref")) == ([], [], before), name
+            assert (w.did("push"), w.did("pr", "create"), refs()) == ([], [], before), name
         return out
@@ -177,2 +200,3 @@ def test_what_never_merges(make, monkeypatch):
     check("another draft in the span", 2, "held", early=True, drafts=[row(9, draft=True, head=one)])
+    check("a full list", 2, "may be unseen", early=True, drafts=[row(n) for n in range(100, 1100)])
     check("not a w/ branch", 2, "no w/ branch", "main", early=True)
@@ -204,2 +228,3 @@ def test_what_never_merges(make, monkeypatch):
     check("exit 1", 3, "wait:", runs=(1, json.dumps(GREEN)))
+    check("a red run glued to a warning", 3, "wait:", runs=(0, "warning: x" + json.dumps(run_of("t", "failure")) + "\n" + json.dumps(GREEN)))
     for name, protection in (("protection not read", (1, "Not Found")), ("empty contexts", {"strict": True, "contexts": []})):
@@ -216,3 +241,3 @@ def test_what_never_merges(make, monkeypatch):
     check("a defect after", 2, "defect_found of t-5", "w/t-5", early=True)
-    w.accepted("t-5", sh(w.root, "rev-parse", "w/t-5"))
+    w.accepted("t-5", w.tip("w/t-5"))
     check("a new accept", 3, "no check run yet", "w/t-5")
@@ -220,2 +245,4 @@ def test_what_never_merges(make, monkeypatch):
     check("two joined tasks", 3, "no check run yet", "w/t-6")
+    w.commit("more.py", "w/t-6")
+    assert "a new accept of t-6" in check("a commit after a join", 2, "1 commit(s) with no accept, beside t-6", "w/t-6", early=True)
     check("records and a merge of main", 3, "no check run yet", "w/t-12")
@@ -235,12 +262,21 @@ def test_what_never_merges(make, monkeypatch):
           on={"runs": lambda: w.note("t-1", "defect_found", note="builder: x")})
-    with open(w.root / "logs" / "journal" / "s1.jsonl", "a") as fh:
-        fh.write("{half\n")
+    check("main ahead at the start, strict", 2, "main moved", "w/t-7", early=True,
+          protection={"strict": True, "contexts": ["all-green"]})
+    w.task("t-15")
+    check("the branch moved on origin", 3, "moved on origin", "w/t-15", runs=[GREEN],
+          on={"view": lambda: w.move("w/t-15", [w.head], w.head)})
+    sh(w.bare, "update-ref", "refs/heads/w/t-15", w.head)
+    check("another held at the second look", 3, "held", "w/t-15", runs=[GREEN],
+          on={"runs": lambda: w.drafts.append(row(9, draft=True, head=w.head))})
+    w.move("main", [w.on_origin("main"), w.tip("w/t-15")], "w/t-15")
+    check("in main by another branch", 2, "in main already", "w/t-15")
+    sound = w.journal.read_bytes()
+    w.journal.write_bytes(sound + b"{half\n")
     check("an unparsable line", 2, "unparsable", early=True)
+    w.journal.write_bytes(sound)
 
 
-def test_the_merge_names_the_commit(make):
-    w = make()
-    head = one_task(w)
-    main, w.runs = sh(w.root, "rev-parse", "main"), [GREEN]
-    code, out = w.run("w/t-1")
+def test_the_merge_names_the_commit(w):
+    head, main, w.runs = w.story("t-21"), w.tip("main"), [GREEN]
+    code, out = w.run()
     (merge,) = w.did("pr", "merge")
@@ -249,21 +285,24 @@ def test_the_merge_names_the_commit(make):
     assert not {"--admin", "--auto", "--delete-branch"} & set(merge)
-    assert (w.on_origin("w/t-1"), w.tree.exists()) == ("", False)
-    assert (sh(w.root, "rev-parse", "main"), sh(w.root, "rev-parse", "w/t-1")) == (main, head)
+    assert "landed-by: forge/tools/to_main.py" in w.said.splitlines()  # what calibration row K27 counts
+    assert (w.on_origin(w.branch), w.tree.exists()) == ("", False)
+    assert (w.tip("main"), w.tip(w.branch)) == (main, head)
 
 
-def test_the_state_decides(make):
-    w = make()
-    one_task(w)
+def test_the_state_decides(w):
+    w.story("t-22")
     w.runs, w.merges = [GREEN], False
-    code, out = w.run("w/t-1")
+    code, out = w.run()
     assert (code, "still open after the merge call" in out) == (3, True), out
-    w.on = {"merge": lambda: w.on.update(view=lambda: setattr(w, "pr", (1, "gh: 502")))}
-    code, out = w.run("w/t-1")
+    w.on = {"merge": lambda: w.pr.update(state="CLOSED")}
+    code, out = w.run()
+    assert (code, "CLOSED" in out, "nothing merged" in out) == (3, True, False), out
+    w.pr, w.on = {}, {"merge": lambda: w.on.update(view=lambda: setattr(w, "pr", (1, "gh: 502")))}
+    code, out = w.run()
     assert (code, "not known whether it merged" in out) == (3, True), out
     w.pr, w.on, w.merges, w.merge_exit = {}, {}, True, 1
-    code, out = w.run("w/t-1")
+    code, out = w.run()
     assert code == 0, out
 
-    w = make("another")
-    one_task(w)
+    sh(w.root, "fetch", "-q", "origin", "main")
+    w.story("t-23", "refs/remotes/origin/main")
     w.runs, w.protection = [GREEN], {"strict": True, "contexts": ["all-green"]}
@@ -273,6 +312,6 @@ def test_the_state_decides(make):
         w.move("main", [w.on_origin("main"), w.head], w.head)
-        sh(w.bare, "update-ref", "-d", "refs/heads/w/t-1")
+        sh(w.bare, "update-ref", "-d", "refs/heads/" + w.branch)
 
     w.on = {"view": another}
-    code, out = w.run("w/t-1")
+    code, out = w.run()
     assert (code, w.did("pr", "merge"), w.tree.exists()) == (0, [], False), out
@@ -280,7 +319,6 @@ def test_the_state_decides(make):
 
-def test_a_second_call(make):
-    w = make()
-    head = one_task(w)
-    sh(w.root, "push", "-q", "origin", "w/t-1")
-    code, out = w.run("w/t-1")
+def test_a_second_call(w):
+    head = w.story("t-24")
+    sh(w.root, "push", "-q", "origin", w.branch)
+    code, out = w.run()
     assert (code, w.did("push"), len(w.did("pr", "create"))) == (3, [], 1), out
@@ -288,3 +326,3 @@ def test_a_second_call(make):
     w.rows = [row(head=head)]
-    code, out = w.run("w/t-1")
+    code, out = w.run()
     assert (code, w.did("push"), w.did("pr", "create")) == (3, [], []), out
@@ -293,21 +331,28 @@ def test_a_second_call(make):
     w.rows = [row(state="MERGED", head=head)]
-    code, out = w.run("w/t-1")
-    assert (code, w.did("pr", "merge"), w.on_origin("w/t-1"), w.tree.exists()) == (0, [], "", False), out
+    code, out = w.run()
+    assert (code, w.did("pr", "merge"), w.on_origin(w.branch), w.tree.exists()) == (0, [], "", False), out
 
 
-def test_what_is_left(make):
-    w = make()
-    one_task(w)
+def test_what_is_left(w):
+    w.story("t-25")
     w.runs = [GREEN]
     (w.tree / "scratch.txt").write_text("mine")
-    code, out = w.run("w/t-1")
+    code, out = w.run()
     assert (code, "left: worktree" in out) == (4, True), out
-    assert ((w.tree / "scratch.txt").read_text(), w.on_origin("w/t-1")) == ("mine", "")
+    assert ((w.tree / "scratch.txt").read_text(), w.on_origin(w.branch)) == ("mine", "")
+
+    head = w.story("t-27")
+    w.runs, w.merges = [GREEN], False
+    w.on = {"merge": lambda: w.pr.update(state="MERGED")}  # the host squashed it: main does not hold the commit
+    code, out = w.run()
+    assert (code, "left: nothing removed" in out, w.on_origin(w.branch), w.tree.exists()) == (4, True, head, True), out
 
-    w = make("newer")
-    head = one_task(w)
+    head = w.story("t-26")
     w.runs = [GREEN]
-    w.on = {"merge": lambda: w.move("w/t-1", [head], head)}
-    code, out = w.run("w/t-1")
-    assert (code, "left: remote branch" in out) == (4, True), out
-    assert w.on_origin("w/t-1") not in ("", head)
+    (w.root / ".git" / "info" / "exclude").write_text("inner/\n")
+    sh(w.tree, "worktree", "add", "-q", "--detach", "inner")
+    (w.tree / "inner" / "scratch.txt").write_text("mine")
+    w.on = {"merge": lambda: w.move(w.branch, [head], head)}
+    code, out = w.run()
+    assert (code, "left: remote branch" in out, "another worktree stands in it" in out) == (4, True, True), out
+    assert (w.on_origin(w.branch) in ("", head), (w.tree / "inner" / "scratch.txt").exists()) == (False, True)
```
