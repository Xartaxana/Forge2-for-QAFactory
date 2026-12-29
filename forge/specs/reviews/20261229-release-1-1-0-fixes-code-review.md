# Code review of the release 1.1.0 fixes, 7104d0da4 over fde42d7c7 (t-11622ZSB)

release 1.1.0 fixes: blocker -- edges 1 and 3 fail on concrete inputs: a sound landing is refused (1), a merge into another branch is told as `landed` (2), a merge done by another as `nothing merged` (3). Nothing unaccepted gets into main. failure_class: capability

"Before" is 7104d0da4, "after" is with patch A; both in the test file's world.

## Findings

1. **blocks.** to_main.py `news`. A `reject`, then the accept, in one second, the reject also in origin's journal. `accepts` passes by line order; `news` compares `>=` over lines this checkout already holds. Before: exit 2, `a later reject of t-48 in origin/main`, though the reject is the earlier line. After: 0. In origin/main's journals 8 of 2229 accepted tasks have this shape (t-11122ALQ, t-10999AQF, ...). Patch: `news` judges only lines this checkout lacks, as its docstring says; an unknown defect of the accept's own second still stops (exit 2).
2. **blocks.** `judged`, `look`, `merge`. The base is read after the MERGED test, and not at all after the merge call. Retargeted to `release` and merged there: exit 4, `landed: pull request 7`. After: exit 3, `is MERGED into release`.
3. **blocks.** `merge`. Another session lands the commit after the last look and origin/main is fetched: exit 3, `w/t-30 is in main already, nothing merged`. Without that fetch: `landed`, where the spec's exit table has `landed before this call`. After: 0, those words. A defect found meanwhile is then not told, as in `look`.
4. Fix before merge. `news` reads more than journal lines. Each of these refuses every landing (exit 2, after: 0): `grep.lineNumber=true` or `color.ui=always` in the person's git config; U+0085 in a note (`splitlines` cuts it; `journal.load` does not); a snapshot page under logs/journal that quotes a cut line. Not on origin/main today: all 1473 matched lines parse, though many stand in `snapshots/*.md`.
5. Fix before merge. forge/mechanisms.json, row to_main.py: `425 nonblank lines (grep -c .)`; 7104d0da4 has 449. Patch A sets 462.
6. Fix before merge. forge/CHANGELOG.md: `this command sends nothing` -- the item names no command.
7. Fix before merge. session-handoff, step 5: both waits have a cap, neither says what follows it.
8. Two marks are untrue. Counts 5, `the spec gives an empty setting no meaning`: its table "States of each store" has `setting.json`, "Absent or empty": `no sharing`. Sending 5, `false`: `share` sets the deadline before the lock and `rounds` starts without asking it; local calls keep 120 s. Both are taste.

## Verdict lines

- Q1 spec: 1-3. Q2 silent points: safe side. Q3 seams: additive.
- edge 2: base changed, a reject or defect only on origin, main fetched late: all stop.
- edge 4: the sentences of README, road.md, spend.md and spend-devices.md are true of the code; not 6, 7.
- Q4 class completeness: axis 1, the `journal.load` callers by grep: cardfacts.py also judges an accept by this checkout alone, but only sets a card's state and rights itself at the next merge of main: no fix. Neighbours: line shape, equal seconds, merged by another or elsewhere.
- Q5 tests: base killed, news at the end killed, last view killed (mine); news at the start killed (the Lead's run). Patch A adds three rows: those of 2 and 3 fail on the old code, the input of 1 failed there in a probe.
- Q6 duplication: the MERGED-at-this-commit test stood three times; patch A makes it one, `landed`. Q7 quality: none found (`to_main.py` read whole). Q8 CRLF: LF kept.
- Q9: no row raised. Q10, Q11: untouched. Q12 one road: fit.

replacement texts: A, B, C re-read; not re-read: none. A traced by running: no journal on origin, plain, the inputs of 1-4, a defect unknown here.

## Trail

- Read: the diff, to_main.py, test_to_main.py, spend_share.py and both given specs whole; journal.py, cardfacts.py, spend.py in part.
- Control: `pytest forge/tests/test_to_main.py`: `5 passed in 42.65s`; with patch A: `5 passed in 38.89s`.
- mutate_once.py, three mutants, each `outcome: killed`; the tree clean after. Earlier calls ended `invalid` before any test (no project.json in the copy).
- `git apply --check` on the worktree: A, B, C ok.

## Patch A (1-5, code, tests, count)

```diff
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index cb786aa..5d1ffe6 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -102,5 +102,5 @@
 {"id": "forge/project/models.json", "protects": "the model of every role stands in one file of the project.", "origin": "the same fact stood in twelve files of two hosts, and two could differ unseen; 29.12.2026.", "cost": "8 lines of data.", "pays": "the person who changes a model.", "detector": "the CI row `models`.", "skip": "the row is red when the file is gone or unsound."},
 {"id": "forge/tools/models.py", "protects": "a changed model reaches every file a host reads, and no other byte of it changes.", "origin": "the same.", "cost": "318 nonblank lines (grep -c .), 13 file reads per run.", "pays": "who runs it.", "detector": "`test_models.py`, in the CI job `tests`.", "skip": "a file changed by hand: the CI row `models` names it."},
 {"id": "ci:models", "protects": "a role that runs on another model than the file says is named before the push.", "origin": "the same.", "cost": "CI time.", "pays": "who changes a model.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
-{"id": "forge/tools/to_main.py", "protects": "an accepted branch reaches main only at the exact commit whose checks are green; a commit under no accept is refused (records and the text of a merge commit are not judged), and so is a draft.", "origin": "every session wrote this script by hand; on 28.12.2026 one refused a green merge because it read an older poll.", "cost": "425 nonblank lines (grep -c .); a wait of one CI run.", "pays": "the coordinator that lands a branch.", "detector": "calibration check K27: merges into main made past the tool; test_to_main.py for its stops.", "skip": "a merge by hand or by the host's button is not stopped; K27 counts it."}
+{"id": "forge/tools/to_main.py", "protects": "an accepted branch reaches main only at the exact commit whose checks are green; a commit under no accept is refused (records and the text of a merge commit are not judged), and so is a draft.", "origin": "every session wrote this script by hand; on 28.12.2026 one refused a green merge because it read an older poll.", "cost": "462 nonblank lines (grep -c .); a wait of one CI run.", "pays": "the coordinator that lands a branch.", "detector": "calibration check K27: merges into main made past the tool; test_to_main.py for its stops.", "skip": "a merge by hand or by the host's button is not stopped; K27 counts it."}
 ]}
diff --git a/forge/tests/test_to_main.py b/forge/tests/test_to_main.py
index 40b2733..3b59f33 100644
--- a/forge/tests/test_to_main.py
+++ b/forge/tests/test_to_main.py
@@ -241,6 +241,7 @@ def test_what_never_merges(w, monkeypatch):
     check("another base", 3, "goes into release, not into main", pr={"baseRefName": "release"}, runs=[GREEN])
     check("another base at the last look", 3, "goes into release", runs=[GREEN],
           on={"runs": lambda: w.pr.update(baseRefName="release")})
+    check("merged into another base", 3, "MERGED into release", pr={"state": "MERGED", "baseRefName": "release"}, runs=[GREEN])
     check("another head", 3, "does not show", pr={"headRefOid": "0" * 40}, runs=[GREEN])
 
     check("no accept", 2, "no accept of a task", "w/t-3", early=True)
@@ -258,6 +259,13 @@ def test_what_never_merges(w, monkeypatch):
     check("a reject in origin's journal", 2, "reject of t-17 in origin/main", "w/t-17", early=True)
     w.accepted("t-17", w.tip("w/t-17"))
     check("accepted anew after it", 3, "no check run yet", "w/t-17")
+    w.task("t-18")
+    *lines, accept = w.journal.read_text().splitlines()
+    reject = json.dumps(dict(json.loads(accept), event="reject"))
+    w.journal.write_text("\n".join(lines + [reject, accept]) + "\n")
+    w.commit("logs/journal/s-t-18.jsonl", "news", text=reject)
+    sh(w.root, "push", "-q", "origin", "news:main")
+    check("a reject before the accept in its second, on origin too", 3, "no check run yet", "w/t-18")
     w.merged("w/t-6", "w/t-7")
     check("two joined tasks", 3, "no check run yet", "w/t-6")
     w.commit("more.py", "w/t-6")
@@ -333,6 +341,11 @@ def test_the_state_decides(w):
     code, out = w.run()
     assert (code, w.did("pr", "merge"), w.tree.exists()) == (0, [], False), out
 
+    w.story("t-30", "refs/remotes/origin/main")
+    w.runs, w.on = [GREEN], {"runs": lambda: (w.host_merge(), sh(w.root, "fetch", "-q", "origin", "main"))}  # after the last look
+    code, out = w.run()
+    assert (code, w.did("pr", "merge"), "landed before this call" in out) == (0, [], True), out
+
 
 def test_a_second_call(w):
     head = w.story("t-24")
diff --git a/forge/tools/to_main.py b/forge/tools/to_main.py
index e1dc94c..ee4403e 100644
--- a/forge/tools/to_main.py
+++ b/forge/tools/to_main.py
@@ -105,6 +105,7 @@ class Land:
         self.b, self.title, self.wait = branch, title, wait
         self.h = self.repo = ""
         self.number, self.sent, self.tasks, self.required, self.strict = None, False, [], [], None
+        self.known = set()  # the journal lines of this checkout, which accepts() has judged
 
     def place(self):
         """Step 1, before any outward act: who calls, what lands, where to."""
@@ -177,6 +178,7 @@ class Land:
         entries, bad, _ = journal.load(ROOT)
         if bad:
             raise Stop("; ".join(bad), "mend the named file")
+        self.known = {e[3].strip() for e in entries}
         of = {}
         for e in entries:
             if (e[4] or {}).get("task"):
@@ -201,9 +203,10 @@ class Land:
 
     def news(self):
         """A defect_found or a reject that another session's journal has brought to origin/main and this checkout not yet."""
-        out = git(["grep", "-hE", '"event": ?"(defect_found|reject)"', "refs/remotes/origin/main", "--", "logs/journal"], ok=(0, 1))[1]
+        out = git(["grep", "-ahE", "--no-line-number", "--no-column", "--no-color", '"event": ?"(defect_found|reject)"',
+                   "refs/remotes/origin/main", "--", ":(glob)logs/journal/*.jsonl"], ok=(0, 1))[1]
         try:
-            lines = [json.loads(x) for x in out.splitlines()]
+            lines = [json.loads(x) for x in out.split("\n") if x.strip() and x.strip() not in self.known]
         except ValueError as exc:
             raise Stop("a journal line of origin/main was not read: %s" % exc, "mend it in main")
         for t in self.tasks:
@@ -295,14 +298,19 @@ class Land:
         args = ["pr", "view", str(self.number), "--repo", self.repo, "--json", VIEW]
         return data(args, VIEW.split(","))
 
+    def landed(self, pr):
+        """Whether a pull request, None when not read, is merged into main at this commit."""
+        return bool(pr) and (pr["state"], pr["headRefOid"], pr["baseRefName"]) == ("MERGED", self.h, "main")
+
     def judged(self, pr):
         """"merged" or "open" of a pull request that was read; Stop on every state that ends the wait."""
-        if pr["state"] == "MERGED" and pr["headRefOid"] == self.h:
+        if self.landed(pr):
             return "merged"
         if pr["state"] == "CLOSED":
             raise self.closed(self.number)
         if pr["state"] != "OPEN":
-            raise Stop("pull request %s is %s at %s" % (self.number, pr["state"], pr["headRefOid"]), "see the pull request's page")
+            why = "pull request %s is %s into %s at %s" % (self.number, pr["state"], pr["baseRefName"], pr["headRefOid"])
+            raise Stop(why, "see the pull request's page", line="pending: " + why)
         if pr["baseRefName"] != "main":
             raise Stop("pull request %s goes into %s, not into main" % (self.number, pr["baseRefName"]),
                        "changed by mistake: `gh pr edit %s --base main`" % self.number)
@@ -332,8 +340,7 @@ class Land:
             return "wait", "wait: " + why, []
         stop = self.moved(refs)
         if stop:
-            again = self.view()[0]
-            if again and again["state"] == "MERGED" and again["headRefOid"] == self.h:
+            if self.landed(self.view()[0]):
                 return "merged", "", []  # another landed it, and may have removed the branch
             raise stop
         if pr["headRefOid"] != self.h:
@@ -374,25 +381,33 @@ class Land:
             time.sleep(POLL_S)
 
     def merge(self, title):
-        self.other_drafts()
-        self.accepts()
-        git(["fetch", "origin", "main"], NET_S)
-        self.news()
+        """How it landed, for the first line of tidy()."""
+        try:
+            self.other_drafts()
+            self.accepts()
+            git(["fetch", "origin", "main"], NET_S)
+            self.news()
+        except Stop:
+            if self.landed(self.view()[0]):  # another landed it meanwhile: "nothing merged" would be untrue
+                return "landed before this call"
+            raise
         pr, why = self.view()
         if pr is None:
             raise Stop(why, LATER)
         if self.judged(pr) == "merged":
-            return
+            return "landed before this call"
         said = call(["gh", "pr", "merge", str(self.number), "--repo", self.repo, "--merge", "--match-head-commit", self.h,
                      "--body-file", "-"], GH_CAP, "%s\n\n%s\n" % (title, MARK))[1]
         for n in range(LOOKS):  # the state decides, never the exit of the merge call
             if n:
                 time.sleep(LOOK_S)
             pr = self.view()[0]
-            if pr and pr["state"] == "MERGED" and pr["headRefOid"] == self.h:
-                return
-        state = "still open" if pr and pr["state"] == "OPEN" else pr and "%s at %s" % (pr["state"], pr["headRefOid"])
-        line = "pending: pull request %s is %s after the merge call: %s; the host may yet merge it" % (self.number, state, said)
+            if self.landed(pr):
+                return "landed"
+        state = "still open" if pr and pr["state"] == "OPEN" else pr and "%s into %s at %s" % (
+            pr["state"], pr["baseRefName"], pr["headRefOid"])
+        yet = "; the host may yet merge it" if state == "still open" else ""
+        line = "pending: pull request %s is %s after the merge call: %s%s" % (self.number, state, said, yet)
         raise Stop(said, "those words", 3, line if pr else "not known whether it merged: %s" % said)
 
     def drop_remote(self):
@@ -470,8 +485,7 @@ class Land:
                 "on the host's page; then call again. This tool runs no job again" % self.b)
             return 1
         if verdict == "green":
-            self.merge(title)
-            return self.tidy("landed")
+            return self.tidy(self.merge(title))
         return self.tidy("landed before this call")
 
 
```

## Patch B (6, 7)

```diff
diff --git a/.claude/skills/session-handoff/SKILL.md b/.claude/skills/session-handoff/SKILL.md
index 38ea4e7..dfc1725 100644
--- a/.claude/skills/session-handoff/SKILL.md
+++ b/.claude/skills/session-handoff/SKILL.md
@@ -40,9 +40,9 @@ start reads, the close-out verifies. The outcome is a short report against point
 ## 5. Background processes
 
 - A process tree of this session still running is stopped by pid after its command is checked, or named in the report with the reason it stays; a deliberate long run is started detached.
-- Before the close run `python -B forge/tools/archive.py` in the background and wait for its last line, an hour at most (a foreground command is cut at 2 minutes),
+- Before the close run `python -B forge/tools/archive.py` in the background and wait for its last line, an hour at most, then the report says it had not ended and the close goes on (a foreground command is cut at 2 minutes),
   so the last session is in the archive. `holds the lock`: wait and repeat. No archive folder: it refuses, skip.
-- Run `python -B forge/tools/spend_share.py` in the background too and wait for its last line, 30 minutes at most: it sends the token counts when
+- Run `python -B forge/tools/spend_share.py` in the background too and wait for its last line, 30 minutes at most, then the report says it had not ended and the close goes on: it sends the token counts when
   `~/.forge/spend/setting.json` names a repository, else does nothing. Exit not 0: its last line goes into the report in
   the chat, never into a tracked file (it can name that repository), and the close goes on.
   On a cloud host with that setting, first open the repository it names to the session with the `add_repo` tool, access
diff --git a/forge/CHANGELOG.md b/forge/CHANGELOG.md
index 25e5d8f..f969cef 100644
--- a/forge/CHANGELOG.md
+++ b/forge/CHANGELOG.md
@@ -4,7 +4,7 @@
 
 - The token spend page adds up several computers and cloud sessions. Each sends its counts to a private git repository that
   you name, and fetches those of the others; the page shows the spend by device too. No word of a conversation is sent, and
-  without that setting this command sends nothing. How to set it up: `forge/docs/spend-devices.md`.
+  with no repository named the counts of this page stay on your computer. How to set it up: `forge/docs/spend-devices.md`.
 - The counts of a conversation are kept after its host deletes the transcript.
 - The board has a button that refreshes the token spend page, and a link to the page.
 - The close of a session counts and sends. The start of a session says when a computer with the setting has not sent for over
```

## Patch C (8)

```diff
diff --git a/forge/specs/reviews/20261229-release-1-1-0-other-vendor-review.md b/forge/specs/reviews/20261229-release-1-1-0-other-vendor-review.md
index 45fadc4..3c9bc19 100644
--- a/forge/specs/reviews/20261229-release-1-1-0-other-vendor-review.md
+++ b/forge/specs/reviews/20261229-release-1-1-0-other-vendor-review.md
@@ -78,7 +78,7 @@ The counts and the page:
 2. taste (before) -- the person would have to link `own` into a checkout by hand.
 3. taste (before) -- the kill between a counts file and the state is a named limit of the spec.
 4. false (before) -- the ids are made at random by each program.
-5. false -- the spec gives an empty setting no meaning of its own; the send refuses it with the words of what it must hold, and the page shows counts that were fetched and are true.
+5. taste -- the spec's table of stores gives an absent or empty setting "no sharing", and the code treats an empty one as unsound; the send refuses it with the words of what it must hold, and the page shows counts that were fetched and are true.
 6. taste -- a cost of one opened line per file of an old layout; the counts are the same.
 7. in part real, fixed -- the page `spend.md` now says that a title known here is shown. "Counted now" while another run holds the lock: taste, that run is counting at the same moment and the command says so.
 
@@ -87,7 +87,7 @@ The sending and the board:
 2. taste (before), as 1 above.
 3. taste (before) -- the branch is the person's own.
 4. taste (before) -- git gives up by itself after 30 s without data.
-5. false (before) -- after the limit a network call gets one second.
+5. taste (before) -- a round does start when the lock comes at the limit; each of its network calls then gets one second, each local one up to 120.
 6. taste (before) -- the page is replaced in one step, no program removes it.
 7. real, fixed -- the close names a cap for both waits; the page says that a command run by hand sends too.
 
```

