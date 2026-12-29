# Second re-review: a card's state is computed, the two patches (t-11537ZSB)

Reviewed: `git diff bd5c3eb48 221c78973` on w/t-11521ZSB. Decisions below are proposals; patch 2 changes rules 2 and 3 of the spec and is the Lead's word.

fix diff 221c78973: blocker -- the mend of N3 brings a wrong `done` that bd5c3eb48 did not give (M1), and rule 3 is not kept after the next accept (M2)
tests (Q5): fit_with_fixes -- two of the new conditions can be removed with every row green (M7)
the four spec sentences: fit_with_fixes -- 1 and 3 match the code; 2 is false for a rebase (M4); 4 is false after an accept (M2)
failure_class: capability (M1, M2, M4, M7), spec (M3, M5, M6)

## N1 to N5

| | closed | witness |
|---|---|---|
| N1 | yes; a critic's launch now counts as a round: M3 | row `round 2 no head` |
| N2 | the five measured shapes yes; two still give a wrong head, and a real landing is lost: M4 | rows `moved`, `pushed`, `empty`; 21 shapes by script |
| N3 | after a reject yes; it opens M1; after a relaunch no: M5 | row `said again` |
| N4 | while the reject stands yes; after the next accept no: M2; the same doubt is missing beside an accept's word: M6 | row `line then reject` |
| N5 | yes | the sentence agrees with `keep_state` |

## Findings

Hours are times of events; "landed" means the head is in main.

**M1. A word said again outvotes a newer `left`. Blocks.** `cardfacts.py:49`, `:101`.
t-1 accepted with `done` at 4, rejected at 5; t-2 of the same card accepted with `left` at 6; t-1 accepted again with no flag at 7; both landed. At bd5c3eb48: `in_work`, line `left`. Now: `done`, and what t-2 left is hidden. Nobody typed `done` after 6.
Fix: the repeated word keeps the time it was typed; a `left` later than that wins.

**M2. The next accept lifts the reject's doubt before the rework is in main. Blocks.** `cardfacts.py:156`.
`done:` line in main at 3, rejected at 5, launched at 6, accepted with `done` at 7, not landed: `done`, by the rejected round's commit. The spec's new sentence says no reject may be newer than the commit; the code asks only for a reject that is the newest verdict.
Fix: the line is weighed against the task's newest reject, accepted since or not. The rework closes the card when it lands.

**M3. A critic's launch on the task counts as a new round. Fix before merge.** `cardfacts.py:51`, `:78`.
- Accepted at 4, landed; a critic launched on the same task at 5; accepted again at 6 with the branch gone: `not_landed`. At bd5c3eb48: `done`.
- The older neighbour, which matters more now that more heads are blank: rule 2's second test wants a commit later than the newest launch, a critic's included. Commit at 3, critic at 4, accept with no head at 5: `not_landed`. In the live journal 62 of 751 builder tasks have a critic launched after the last builder and before the accept.

Fix: a critic's or a scout's launch is no round, in both places.

**M4. `only_moved` errs both ways. Fix before merge.** `journal.py:657`.

| branch | head now | with patch 1 |
|---|---|---|
| own commit, landed by a merge, then moved on to main (fast-forward, reset or pull) | none: landing lost | main's commit |
| nothing committed, `git rebase main` | main's commit: `done` at the accept | none |
| nothing committed, fast-forwarded to another task's branch | that task's commit: `done` when that one lands | none |
| nothing committed, reflog gone | the tip | the tip |
| commits made on the host, a bare `git pull`, landed before the accept | none | none |

The second test may still find the first and the last. The fourth is a wrong `done` left on purpose: git cannot tell it from a branch landed by a fast-forward whose reflog is gone, and none of the 13 live `w/` branches lacks a reflog. To choose the other error, drop `not here or` in `only_moved` (not run); I propose to leave it.

**M5. The word is not said again after a relaunch. Fix before merge.** `cardfacts.py:49`.
Accepted with `done` at 4, reopened at 6, launched at 7, accepted with no flag at 8, landed: `in_work` with no line. This is N3 by the other road.

**M6. The same doubts are missing in two neighbours. Fix before merge; the Lead's word.** `cardfacts.py:153`.
- t-1 accepted with `done` and landed; t-2 of the card launched at 5, rejected at 6: `done`, until t-2 is launched again. The Lead's word on N4 covers only the `done:` line.
- Line at 3, a builder launched at 5, accepted with `done` at 7, not landed: `done`.

Cost of patch 2: a rival attempt rejected after the winner's accept holds the card in work until `set --state done`.

**M7. Two conditions no row guards. Fix before merge.** Both mutants survived: `t["builder"] and` in `done_by` (edge 3), and the filter of the hold's own entry in `line_of`. By reading, `own.search` in `only_moved` has no row either. Patch 1 adds the three.

replacement texts: patch 1, patch 2 re-read; not re-read: none

## Class and standing questions

- class completeness: axes walked: order of events (23,790 sequences of two to four events over two tasks, old code against new, each kind of difference read), how a branch came to its tip (21 shapes), role of the launch, role of the reject.
- Edge 3: a critic's or a scout's reject does not lift a `done:` line; right, now with a row.
- Q1, Q2: M2, M3. Q3: local. Q4: M3, M5, M6. Q8: no CR in the patches. Q9: no ratchet row in the diff. Q11: none.
- Q6 DUPLICATION: none found: grepped `only_moved`, `newest_word`, `merge-base`, `reflog`.
- Q7 CODE QUALITY: none found beyond the above; no function over 60 lines in the fix diff.
- Q10, Q12, VARIETY: no project name or language; an unknown stays "not landed", except the reflog case in M4.
- otherwise: a reflog line of an unknown kind keeps the tip as head (tried: rebase, M4); a launch with no role counts as a round.

## Trail

- Control at 221c78973, own clone: test_cardfacts 35 passed.
- probe (`mutate_once.py`, own clean clone), 3 runs: the two of M7 `outcome: survived`; `own.search` dropped `outcome: invalid` (cause not looked into, the test is slow), not repeated. Clone clean afterwards.
- New rows on the reviewed code: 7 of test_cardfacts fail (`left typed since`, `round 2 said again`, `critic between`, `critic after commit`, `line then round 2`, `sibling rejected`, `line then launch`); in test_journal_dispatch `ahead`, `rebased`, `sibling` fail. `fetched`, `held line`, `line then critic rejected` pass: they are guards.
- Both patches on 221c78973: the Lead's three files and `-k` words, 144 passed; then one test's setup line changed (`sibling`); last run after it: test_cardfacts and test_journal_dispatch `-k "judge or accept_of_a or cut"` 84 passed. Patch 1 alone: test_cardfacts 41 passed.
- Live list and journal, read only: 72 open cards, the same states and lines before and after both patches.
- Not run: the whole DoD, the ratchets, complexity, the page.

## Patches

Patch 1 applies to 221c78973, patch 2 after patch 1. Patch 1: M1 to M5, M7. Patch 2: M6.

```diff
diff --git a/forge/specs/20261229-board-true-by-itself-spec.md b/forge/specs/20261229-board-true-by-itself-spec.md
index 3ffd9def0..8d4f80b44 100644
--- a/forge/specs/20261229-board-true-by-itself-spec.md
+++ b/forge/specs/20261229-board-true-by-itself-spec.md
@@ -92,11 +92,11 @@ New module `forge/tools/cardfacts.py`: no writes, no store read.
 
 Rules of `judge`. *Said* = the time of the last history entry that changed the state (`from` differs from `to`, no `field` key),
 else `created`. An entry written from the facts is no such change. An event counts for the state only when it is later than *said*.
-While a task's newest verdict is a `reject`, its accept and its word say nothing (F1). A bare accept after it says the last word again, at its own time. A tip that the branch was only moved to, its cut point or a commit of main, is no `head` (F2). An accept with no `head` keeps the one before, unless a launch came between.
+While a task's newest verdict is a `reject`, its accept and its word say nothing (F1). A bare accept after it, or after a new round, says the last word again, at its own time, but does not outvote a `left` another task's accept typed since the word was typed. A tip that the branch was only moved to (its cut point, another branch's commit or a commit of main) is no `head` (F2), unless it holds the newest commit the task made on the branch since its newest launch. An accept with no `head` keeps the one before, unless a new round came between. A launch of a critic or a scout on the task is no new round, here and in rule 2.
 
 1. Stored `done`, `dropped` or `held`: the state stands. A person's or a session's stop is never lifted by a fact.
 2. **done** when all hold: the newest word on the card is `done`; no task of the card is live; the task that said it, and every builder task of the card accepted since *said*, is landed. A task is landed when its `head` is among the commits of main, or when a non-merge commit of main, committed later than the task's newest launch, names the task id whole and touches a path of its `owns` (`dispatch.related`; paths under `dispatch.RECORDS` count only for a task that owns nothing else). Otherwise it is not landed, and the page says so; the door is `set --state done --commit`. `commit` = the `head`, or that commit, of the task that said it.
-3. **done** too when a commit of main later than *said* has the line `done: <card>`, no task of the card is live, and no `left` and no reject of a builder's task of the card is newer than that commit.
+3. **done** too when a commit of main later than *said* has the line `done: <card>`, no task of the card is live, and no `left` and no reject of a builder's task of the card is newer than that commit; an accept after such a reject does not lift it.
 4. **in_work** when a builder or designer was launched, or the newest word is `done` and not landed (`by` and `since` of that accept). `since` = the first such launch, `by` = the newest one's session. `probe` and
    `redecide` go, as `state_fields` does on a state change.
 5. Else the stored state.
diff --git a/forge/tests/test_cardfacts.py b/forge/tests/test_cardfacts.py
index 96976e926..54c25df39 100644
--- a/forge/tests/test_cardfacts.py
+++ b/forge/tests/test_cardfacts.py
@@ -71,11 +71,19 @@ ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of
     "no head": (SAID + [A(6, done=(), head="")], [C()], {}, "done", {"commit": "aaa"}, []),
     "round 2 no head": (SAID + [D(5), A(6, done=(), head="")], [C()], {}, "in_work", {}, ["not_landed"]),
     "said again": (SAID + [E(5, "t-1", "reject"), A(7, done=(), head="ccc")], [C("ccc", 6)], {"history": OPENED}, "done", {"commit": "ccc"}, []),
+    "left typed since": (SAID + [E(5, "t-1", "reject"), P("t-2"), D(5, "t-2"), A(6, "t-2", done=(), left="more"), A(7, done=(), head="ccc")],
+                         [C("ccc", 6)], {}, "in_work", {}, ["left"]),
+    "round 2 said again": (SAID + [D(7), A(8, done=(), head="ccc")], [C("ccc", 7)], {"history": OPENED}, "done", {"commit": "ccc"}, []),
+    "critic between": (SAID + [D(5, role="critic"), A(6, done=(), head="")], [C()], {}, "done", {"commit": "aaa"}, []),
+    "critic after commit": (RUN + [D(4, role="critic"), A(5, head="")], [C("bbb", 3, "x (t-1)", CODE)], {}, "done", {"commit": "bbb"}, []),
     "early commit": (RUN + [E(3, "t-1", "reject"), D(5), A(6, head="zzz")], [C("bbb", 4, "t-1", CODE)], {}, "in_work", {}, ["not_landed"]),
     "holder": (RUN, [], {"state": "in_work", "by": "sb"}, "in_work", {"by": None}, ["live"]),  # nothing to settle: a typed hold stands
-    "held line": ([], [C("bbb", 3, "done: L-70")], {"state": "held"}, "held", {}, ["held_landed"]),
+    "held line": ([], [C("bbb", 3, "done: L-70")], {"state": "held", "history": [{"from": "open", "to": "held", "date": T % 6}]}, "held", {},
+                  ["held_landed"]),
     "question": ([], [C("aaa", 3, "done: L-70")], {"kind": "question"}, "open", {}, []),
     "line then reject": (RUN + [E(5, "t-1", "reject")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["rejected"]),
+    "line then critic rejected": ([P(role="critic"), D(role="critic"), E(5, "t-1", "reject")], [C("bbb", 3, "done: L-70")], {}, "done", {}, []),
+    "line then round 2": (RUN + [E(5, "t-1", "reject"), D(6), A(7, head="zzz")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["not_landed"]),
     "held reopened": ([], [C("bbb", 3, "done: L-70")], {"state": "held", "history": [
         {"from": "done", "to": "open", "date": T % 5}, {"from": "open", "to": "held", "date": T % 6}]}, "held", {}, []),
 }
diff --git a/forge/tests/test_journal_dispatch.py b/forge/tests/test_journal_dispatch.py
index 2ea4c8406..6022a28b5 100644
--- a/forge/tests/test_journal_dispatch.py
+++ b/forge/tests/test_journal_dispatch.py
@@ -456,6 +456,10 @@ LEFT = "ы" * 200  # the list's chat language is Russian; 200 is the spec's limi
     ("moved: reset -q --hard main", ["--done", "L-1"], 0, ""),
     ("pushed: update-ref refs/remotes/origin/w/t-1 main", ["--done", "L-1"], 0, ""),
     ("landed: update-ref refs/remotes/origin/main w/t-1", ["--done", "L-1"], 0, ""),  # before its accept: the head stays
+    ("fetched: branch w/t-1 origin/w/t-1", ["--done", "L-1"], 0, ""),  # landed too, its commits made elsewhere
+    ("ahead: merge -q --ff-only main", ["--done", "L-1"], 0, ""),  # landed, then moved on with main
+    ("rebased: rebase -q main", ["--done", "L-1"], 0, ""),  # nothing of its own, again
+    ("sibling: merge -q w/t-A", ["--done", "L-1"], 0, ""),
     ("scout", [], 0, ""),
     ("none -- x", [], 0, ""),
     ("before this node", [], 0, ""),
@@ -488,9 +492,15 @@ def test_accept_of_a_builders_card_says_what_is_left(tmp_path, capsys, shape, fl
     how, _, move = shape.partition(": ")
     if how in ("empty", "pushed"):
         git("checkout", "-q", "main"), git("branch", "-D", "w/t-1"), how == "pushed" and git("branch", "w/t-1", "main")
+    if how == "fetched":
+        git("update-ref", "refs/remotes/origin/w/t-1", "w/t-1"), git("checkout", "-q", "main"), git("merge", "-q", "w/t-1"), git("branch", "-D", "w/t-1")
+    if how in ("ahead", "rebased", "sibling"):  # main goes on, with the branch in it or not
+        git("checkout", "-q", "main"), how != "ahead" and (git("branch", "-D", "w/t-1"), git("branch", "w/t-1", "main"))
+        git(*(["merge", "-q", "--no-ff", "-m", "m", "w/t-1"] if how == "ahead" else ["commit", "-q", "--allow-empty", "-m", "m"]))
+        git("checkout", "-q", "w/t-1")
     if move:
         git(*move.split())
-        tip = tip if how == "landed" else ""
+        tip = tip if how in ("landed", "fetched") else git("rev-parse", "main") if how == "ahead" else ""
     got = journal.main(["--root", root, "--event", "accept", "--task", "t-1", "--by", "lead", "--session", "s9", "--note", "ok",
                         "--run", "echo ran> ran.txt", *flags])
     out = capsys.readouterr().out
diff --git a/forge/tools/cardfacts.py b/forge/tools/cardfacts.py
index 1040b55ba..cbd3906bd 100644
--- a/forge/tools/cardfacts.py
+++ b/forge/tools/cardfacts.py
@@ -19,6 +19,7 @@ CARD = journal.id_form("L")
 DONE_RE = re.compile(r"^done:[ \t]*(%s(?:[ \t]*,[ \t]*%s)*)[ \t\r]*$" % (CARD, CARD), re.M)
 MADE_BY_FACTS = "by the facts: "
 STARTS = ("builder", "designer")  # their launch puts a card in work; a critic's or a scout's only says who is at it
+ASIDE = ("critic", "scout")  # their launch on a task is no new round of its work
 MAIN, TRUNK = "refs/remotes/origin/main", "refs/heads/main"
 
 
@@ -40,24 +41,25 @@ def texts(value):
 
 def take_verdict(t, ts, session, o):
     """An accept or a reject onto the task. A second accept that found no branch keeps the head of the first, unless a launch came
-    between: that round's work is not in it. A bare accept after a reject says the last word again, at its own time."""
+    between: that round's work is not in it. A bare accept after a reject or such a launch says the last word again, at its own
+    time; the word keeps the time it was typed at."""
     before, t["verdict"] = t["verdict"][1], (ts, o["event"])
     if o["event"] == "reject":
-        t["head"] = ""
+        t["head"], t["rejected"] = "", ts
         return
     done, left = texts(o.get("done")), o.get("left") if isinstance(o.get("left"), str) else ""
-    if before == "reject" and not (done or left) and t["words"]:
-        done, left = t["words"][-1][1:3]
-    kept = "" if any(x[0] > t["accepted"] for x in t["launches"]) else t["head"]
-    t["accepted"], t["head"] = ts, str(o.get("head") or "") or kept
+    again, typed = any(x[0] > t["accepted"] and x[2] not in ASIDE for x in t["launches"]), ts
+    if (again or before == "reject") and not (done or left) and t["words"]:
+        done, left, _, typed = t["words"][-1][1:]
+    t["accepted"], t["head"] = ts, str(o.get("head") or "") or ("" if again else t["head"])
     if done or left:
-        t["words"].append((ts, done, left, session))
+        t["words"].append((ts, done, left, session, typed))
 
 
 def task_of(task, lines, state):
     """One task from its own journal lines. While its newest verdict is a reject, its accept and its word say nothing."""
     t = {"id": task, "card": journal.task_card(lines, task), "live": state if state in ("open", "pending") else "", "owns": [],
-         "builder": False, "launches": [], "words": [], "head": "", "verdict": ("", ""), "accepted": "", "returned": "", "prepared": ""}
+         "builder": False, "launches": [], "words": [], "head": "", "verdict": ("", ""), "accepted": "", "rejected": "", "returned": "", "prepared": ""}
     for e in lines:
         o = e[4]
         ts, event = str(o.get("ts", "")), o.get("event")
@@ -75,7 +77,7 @@ def task_of(task, lines, state):
     if t["verdict"][1] == "reject":
         t["words"], t["accepted"] = [], ""
     times = [x[0] for x in t["launches"]] or [t["prepared"]]
-    t["first"], t["last"] = min(times), max(times)
+    t["first"], t["last"] = min(times), max([x[0] for x in t["launches"] if x[2] not in ASIDE] or times)
     return t
 
 
@@ -95,10 +97,12 @@ def collect(entries):
 
 
 def newest_word(rid, tasks):
-    """The newest accept that names the card in `done`, or says `left` for a task whose card it is; else None."""
-    said = [{"at": at, "kind": "done" if rid in done else "left", "left": left, "by": by, "task": t}
-            for t in tasks for at, done, left, by in t["words"] if rid in done or (left and t["card"] == rid)]
-    return max(said, key=lambda w: w["at"], default=None)
+    """The newest accept that names the card in `done`, or says `left` for a task whose card it is; else None. A word said again
+    does not outvote a `left` typed after it."""
+    said = [{"at": at, "kind": "done" if rid in done else "left", "left": left, "by": by, "task": t, "typed": typed}
+            for t in tasks for at, done, left, by, typed in t["words"] if rid in done or (left and t["card"] == rid)]
+    top = max(said, key=lambda w: w["at"], default=None)
+    return max((w for w in said if w["kind"] == "left" and w["at"] > top["typed"]), key=lambda w: w["at"], default=top)
 
 
 def by_facts(entry):
@@ -152,9 +156,8 @@ def done_by(rid, own, word, landed, later, commits):
     """(commit, date, text) that finishes a card with no live task, else None: the landed `done` word, else a `done:` line."""
     if word and landed and later(word["at"]):
         return landed["sha"], max(word["at"], landed["at"]), "%s accepted, in main at %s" % (word["task"]["id"], landed["sha"][:9])
-    # a newer `left`, or a newer reject of a builder's work, is a doubt on an older `done:` line
-    floor = max([word["at"] if word and word["kind"] == "left" else ""]
-                + [t["verdict"][0] for t in own if t["builder"] and t["verdict"][1] == "reject"])
+    # a newer `left`, or a newer reject of a builder's work, accepted since or not, is a doubt on an older `done:` line
+    floor = max([word["at"] if word and word["kind"] == "left" else ""] + [t["rejected"] for t in own if t["builder"]])
     line = max((c for c in commits or [] if rid in c["done"] and later(c["at"]) and c["at"] > floor), key=lambda c: c["at"], default=None)
     return (line["sha"], line["at"], "`done:` line in main at %s" % line["sha"][:9]) if line else None
 
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index 2d6087657..8184fd292 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -654,17 +654,26 @@ def cut_point(root, task):
     return (sha, "") if rc == 0 else (None, "w/%s does not contain its cut point %s" % (task, sha[:9]))
 
 
-def only_moved(root, task, tip):
-    """True when w/<task> stands on a commit it was only moved to, its cut point or one of main's: nothing of the task is there, and
-    as a `head` it would read as the work landed. A move that names w/<task> brought the task's own commits; with no reflog line at
-    the tip nothing is said."""
-    lines = (git_text(root, ["reflog", "show", "--format=%H%x09%gs", "refs/heads/w/" + task])[0] or "").splitlines()
-    here = [subject for sha, _, subject in (x.partition("\t") for x in lines) if sha == tip]
+def only_moved(root, task, tip, launched):
+    """True when w/<task> stands on a commit it was only moved to, its cut point, another task's or one of main's: nothing of the task
+    is there, and as a `head` it would read as the work landed. A move that names w/<task> brought the task's own commits, a rebase
+    that ends on its `onto` brought none; a branch whose newest commit, made after `launched`, is in the tip was moved on after its
+    landing. With no reflog line at the tip nothing is said."""
+    import cardfacts  # late: cardfacts.py imports this module
+    out = git_text(root, ["reflog", "show", "--format=%H%x09%ct%x09%gs", "refs/heads/w/" + task])[0] or ""
+    lines = [x.split("\t", 2) for x in out.split("\n") if x.count("\t") > 1]
     own = re.compile(r"w/%s(?![\w-])" % re.escape(task))
-    if not here or any(own.search(s) or not MOVED.match(s) for s in here):
+    made = [(sha, int(at)) for sha, at, s in lines if (own.search(s) or not MOVED.match(s)) and not s.endswith(" onto " + sha)]
+    here = [s for sha, _, s in lines if sha == tip]
+    if not here or tip in dict(made):
         return False
-    return tip == cut_point(root, task)[0] or any(git_rc(root, ["merge-base", "--is-ancestor", tip, ref], ok=(0, 1))[0] == 0
-                                                  for ref in ("refs/remotes/origin/main", "refs/heads/main"))
+
+    def holds(ref, sha):
+        return git_rc(root, ["merge-base", "--is-ancestor", sha, ref], ok=(0, 1))[0] == 0
+    if made and cardfacts.stamp(made[0][1]) > launched and holds(tip, made[0][0]):
+        return False
+    return (any(re.search(r"(?<![\w-])w/", s) for s in here) or tip == cut_point(root, task)[0]
+            or any(holds(ref, tip) for ref in ("refs/remotes/origin/main", "refs/heads/main")))
 
 
 def pick_base(root, task):
@@ -1058,7 +1067,9 @@ def card_fields(a, entries):
         raise Refused(words.refusal_text(bad))
     a.done = done
     tip = (git_text(a.root, ["rev-parse", "--verify", "-q", "refs/heads/w/" + a.task])[0] or "").strip()
-    a.head = "" if tip and only_moved(a.root, a.task, tip) else tip
+    import cardfacts  # late: cardfacts.py imports this module
+    launched = cardfacts.task_of(a.task, [e for e in entries if e[4] and e[4].get("task") == a.task], "")["last"]
+    a.head = "" if tip and only_moved(a.root, a.task, tip, launched) else tip
 
 
 def extra_fields(a, proof):
```

```diff
diff --git a/forge/specs/20261229-board-true-by-itself-spec.md b/forge/specs/20261229-board-true-by-itself-spec.md
index 8d4f80b44..d1121b08d 100644
--- a/forge/specs/20261229-board-true-by-itself-spec.md
+++ b/forge/specs/20261229-board-true-by-itself-spec.md
@@ -95,8 +95,8 @@ else `created`. An entry written from the facts is no such change. An event coun
 While a task's newest verdict is a `reject`, its accept and its word say nothing (F1). A bare accept after it, or after a new round, says the last word again, at its own time, but does not outvote a `left` another task's accept typed since the word was typed. A tip that the branch was only moved to (its cut point, another branch's commit or a commit of main) is no `head` (F2), unless it holds the newest commit the task made on the branch since its newest launch. An accept with no `head` keeps the one before, unless a new round came between. A launch of a critic or a scout on the task is no new round, here and in rule 2.
 
 1. Stored `done`, `dropped` or `held`: the state stands. A person's or a session's stop is never lifted by a fact.
-2. **done** when all hold: the newest word on the card is `done`; no task of the card is live; the task that said it, and every builder task of the card accepted since *said*, is landed. A task is landed when its `head` is among the commits of main, or when a non-merge commit of main, committed later than the task's newest launch, names the task id whole and touches a path of its `owns` (`dispatch.related`; paths under `dispatch.RECORDS` count only for a task that owns nothing else). Otherwise it is not landed, and the page says so; the door is `set --state done --commit`. `commit` = the `head`, or that commit, of the task that said it.
-3. **done** too when a commit of main later than *said* has the line `done: <card>`, no task of the card is live, and no `left` and no reject of a builder's task of the card is newer than that commit; an accept after such a reject does not lift it.
+2. **done** when all hold: the newest word on the card is `done`; no task of the card is live; the task that said it, and every builder task of the card accepted since *said*, is landed; no builder's task of the card stands rejected later than the word was typed. A task is landed when its `head` is among the commits of main, or when a non-merge commit of main, committed later than the task's newest launch, names the task id whole and touches a path of its `owns` (`dispatch.related`; paths under `dispatch.RECORDS` count only for a task that owns nothing else). Otherwise it is not landed, and the page says so; the door is `set --state done --commit`. `commit` = the `head`, or that commit, of the task that said it.
+3. **done** too when a commit of main later than *said* has the line `done: <card>`, no task of the card is live, and no `left`, no launch of a builder or designer on a task of the card and no reject of a builder's task of the card is newer than that commit; an accept after such a reject does not lift it.
 4. **in_work** when a builder or designer was launched, or the newest word is `done` and not landed (`by` and `since` of that accept). `since` = the first such launch, `by` = the newest one's session. `probe` and
    `redecide` go, as `state_fields` does on a state change.
 5. Else the stored state.
diff --git a/forge/tests/test_cardfacts.py b/forge/tests/test_cardfacts.py
index 54c25df39..157920e8a 100644
--- a/forge/tests/test_cardfacts.py
+++ b/forge/tests/test_cardfacts.py
@@ -76,6 +76,7 @@ ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of
     "round 2 said again": (SAID + [D(7), A(8, done=(), head="ccc")], [C("ccc", 7)], {"history": OPENED}, "done", {"commit": "ccc"}, []),
     "critic between": (SAID + [D(5, role="critic"), A(6, done=(), head="")], [C()], {}, "done", {"commit": "aaa"}, []),
     "critic after commit": (RUN + [D(4, role="critic"), A(5, head="")], [C("bbb", 3, "x (t-1)", CODE)], {}, "done", {"commit": "bbb"}, []),
+    "sibling rejected": (TWO + [E(6, "t-2", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
     "early commit": (RUN + [E(3, "t-1", "reject"), D(5), A(6, head="zzz")], [C("bbb", 4, "t-1", CODE)], {}, "in_work", {}, ["not_landed"]),
     "holder": (RUN, [], {"state": "in_work", "by": "sb"}, "in_work", {"by": None}, ["live"]),  # nothing to settle: a typed hold stands
     "held line": ([], [C("bbb", 3, "done: L-70")], {"state": "held", "history": [{"from": "open", "to": "held", "date": T % 6}]}, "held", {},
@@ -83,6 +84,7 @@ ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of
     "question": ([], [C("aaa", 3, "done: L-70")], {"kind": "question"}, "open", {}, []),
     "line then reject": (RUN + [E(5, "t-1", "reject")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["rejected"]),
     "line then critic rejected": ([P(role="critic"), D(role="critic"), E(5, "t-1", "reject")], [C("bbb", 3, "done: L-70")], {}, "done", {}, []),
+    "line then launch": ([P(), D(5), A(7, head="zzz")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["not_landed"]),
     "line then round 2": (RUN + [E(5, "t-1", "reject"), D(6), A(7, head="zzz")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["not_landed"]),
     "held reopened": ([], [C("bbb", 3, "done: L-70")], {"state": "held", "history": [
         {"from": "done", "to": "open", "date": T % 5}, {"from": "open", "to": "held", "date": T % 6}]}, "held", {}, []),
diff --git a/forge/tools/cardfacts.py b/forge/tools/cardfacts.py
index cbd3906bd..0e13336ad 100644
--- a/forge/tools/cardfacts.py
+++ b/forge/tools/cardfacts.py
@@ -152,12 +152,19 @@ def landing(word, own, later, commits):
     return found[0] if all(found) else None
 
 
+def turned_down(own, word):
+    """The time of the newest reject that stands on a builder's task of the card and is later than the word, else ""."""
+    return max((t["verdict"][0] for t in own if word and t["builder"] and t["verdict"][1] == "reject" and t["verdict"][0] > word["typed"]),
+               default="")
+
+
 def done_by(rid, own, word, landed, later, commits):
     """(commit, date, text) that finishes a card with no live task, else None: the landed `done` word, else a `done:` line."""
-    if word and landed and later(word["at"]):
+    if word and landed and later(word["at"]) and not turned_down(own, word):
         return landed["sha"], max(word["at"], landed["at"]), "%s accepted, in main at %s" % (word["task"]["id"], landed["sha"][:9])
-    # a newer `left`, or a newer reject of a builder's work, accepted since or not, is a doubt on an older `done:` line
-    floor = max([word["at"] if word and word["kind"] == "left" else ""] + [t["rejected"] for t in own if t["builder"]])
+    # a newer `left`, a newer launch, or a newer reject of a builder's work, accepted since or not, is a doubt on an older `done:` line
+    floor = max([word["at"] if word and word["kind"] == "left" else ""] + [t["rejected"] for t in own if t["builder"]]
+                + [at for t in own for at, _, role in t["launches"] if role in STARTS])
     line = max((c for c in commits or [] if rid in c["done"] and later(c["at"]) and c["at"] > floor), key=lambda c: c["at"], default=None)
     return (line["sha"], line["at"], "`done:` line in main at %s" % line["sha"][:9]) if line else None
 
@@ -198,8 +205,9 @@ def line_of(rec, own, word, landed, commits):
     if rec["state"] == "held" and done_by(rec["id"], own, word, landed, later, commits):
         return {"key": "held_landed"}
     at, verdict = max((t["verdict"] for t in own), default=("", ""))
-    if verdict == "reject" and (not word or at > word["at"]):
-        return {"key": "rejected", "at": at}
+    turned = turned_down(own, word)
+    if turned or verdict == "reject" and (not word or at > word["at"]):
+        return {"key": "rejected", "at": turned or at}
     if word and word["kind"] == "done":
         return None if landed or commits is None else {"key": "not_landed"}
     if word:
```
