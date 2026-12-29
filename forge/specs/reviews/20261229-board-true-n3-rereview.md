# Re-review: a card's state is computed, the fix round (t-11531ZSB)

Reviewed: `git diff f30c7e80b 180455ac5` on w/t-11521ZSB, against the first review (t-11530ZSB) and the spec. Decisions below are proposals; patch 2 changes rule 3 of the spec and is the Lead's word.

fix diff 180455ac5: blocker -- the mend of F7 brings back a wrong `done` that the reviewed head did not give (N1)
tests (Q5): fit_with_fixes -- the added rows hold; the two missing doors and the new findings have rows in the patches
the Lead's four spec sentences: fit_with_fixes -- true to the code, but one reads as its opposite (N5)
failure_class: capability (N1, N2), spec (N3, N4: the spec is silent on them)

## F1 to F9

| | closed | witness |
|---|---|---|
| F1 | yes, for an accept's word; the `done:` line is N4, a bare second accept N3 | rows `late reject`, `accepted again`, `rejected earlier task` pass |
| F2 | in part | tip on its creation commit: no head. Four other empty branches still give one: N2 |
| F3 | yes | `keep_state` made a no-op: `test_facts_in_one_repository` fails, killed. By script: note beside note, note beside `--state open`, two notes over a computed `done`, repeat beside note: `merge3` finds no problem; a stored condition survives a note |
| F4 | yes | the `waits_closed` assertion of the same test. The second judgement starts anew from the same inputs and replaces the first by id, so no line is lost or doubled |
| F5 | yes | the same test merges a message holding 0x1E |
| F6 | yes | row `settled` |
| F7 | second accept: broken, N1. Held line: yes, but N4. Hook: yes, read only | rows `no head`, `held line` |
| F8 | yes | `read_now` put back to `read_store`: killed by the new row `L-1,L-5`. On a copy of the live list and journal 0.82 to 1.59 s, three runs; L-705ZSB (in work) may be named, L-1 (done) may not |
| F9 | yes by reading; the numbers not measured again | |

## Findings

**N1. Round 2 with no head closes the card on round 1's commit. Blocks.** `cardfacts.py:48`.
Accept with `done`, head `aaa` in main; the task is launched again; the second accept finds no branch, or an empty one (F2 now blanks it). `take_verdict` keeps `aaa`: `done`, commit `aaa`, no line. This is row 1c of the spec with the head lost; at f30c7e80b the head became empty and the card stayed in work. F2 and F7 are each right alone and wrong together. Five tasks of the live journal were accepted, launched again and accepted again.
Fix: the old head is kept only when no launch came after the accept that wrote it.

**N2. An empty branch still gives a head when it was moved, or pushed. Fix before merge.** `journal.py:1046`.
Measured in throwaway repositories, nothing committed on the branch, main moved on:

| branch | head at 180455ac5 | with patch 1 |
|---|---|---|
| `branch -f`, or `worktree add -B` | main's commit | none |
| `reset --hard main` | main's commit | none |
| fast-forwarded to main | main's commit | none |
| cut from main and pushed empty (`cut_point` takes it for a fetched branch) | main's commit | none |
| one commit; amended; fetched from the host; landed before its accept, by a merge or a fast-forward | the tip | the tip |

Such a head is later than the launch, so the card is `done` at the accept. None of the 11 live `w/` branches here was moved so (their reflogs), hence not blocking.
The simpler rule "a tip already in main is no head" would miss real landings: of 63 builder tasks whose merge subject names them, 4 landed before the accept, and for 1 of the 4 no commit passes rule 2's second test. So the patch reads how the branch came to stand on the tip.
Left as a safe miss: a branch made at a commit written elsewhere, with nothing committed on it since, has no head; the second test may still find it, else the page says `not_landed`.

**N3. A bare accept after a reject brings the word back at its old time. Fix before merge.** `cardfacts.py:49`.
Accept with `done` at 4, reject at 5, `set --state open` at 6, accept again with no flag at 7 (none is asked), landed: the card stays `open` with no line at all. With `--done` typed again it is `done`. The other way: `left` at 4, reject, another task's `done` at 6, the first accepted again at 7: `done`, though the newest accept speaks for a task that had something left.
Fix: such an accept says the last word again at its own time.

**N4. A `done:` line does not hear a later reject, and a hold shows a line older than a reopening. Fix before merge; the Lead's word (rule 3).** `cardfacts.py:152`, `:188`.
- A builder's commit with `done: L-70` in main at 3, that task rejected at 5: `done`. This is F1 on the second road; a later `left` is already heard there.
- Done by the line at 3, reopened by hand at 5, held at 6: "Done and in the main version; the card is on hold", against the person's own reopening. The all-true test (`lambda ts: True`) came in with F7.
Fix: patch 2. A critic's or a scout's reject does not count.

**N5. One spec sentence. Fix before merge.** Section 3, `writable`: "so an idle card needs no take-over, where the write itself names the state" says that a note does need one. In patch 1.

replacement texts: patch 1, patch 2 re-read; not re-read: none

## Class and standing questions

- class completeness: axes walked: order of verdicts (11 sequences), how a branch came to its tip (15 shapes), kind of write over a computed state, reader of the list at an accept. `CLOSING` holds accept and reject only, so no third event passes as an accept. Shallow clone: `head` is still written, no landing is judged, `main_unread` is said.
- Q1, Q2: N1, N3, N4. Q3: local. Q4: N2, N4. Q8: no CR in either patch.
- Q6 DUPLICATION: `only_moved` asks `cut_point` and adds what it cannot say; `branch_in_main` reads the local main alone, which lags here, so it is not reused. None other found: grepped `reflog`, `cut_point(`, `done_problems`.
- Q7 CODE QUALITY: none found beyond the above; no function over 60 lines in the fix diff.
- Q9: no ratchet row in the diff. Q10, Q12: no frame invariant, no project name or language; an unknown stays "not landed". Q11: none.
- An own card finished by the facts but open in the store still takes `--left` from a second accept: the card goes back to work with the text shown (row 4 of the spec). No fix asked.

## Trail

- At bd5c3eb48 (the branch took main in while I worked; `cardfacts.py`, `journal.py` and `test_cardfacts.py` are the same there): test_worklist `-k "facts or owner_set or repeat or named_and_left or merge or note or unclosed or in_work"` 80 passed; test_start_tools `-k "cards or neighbour or takes"` 4 passed.
- New rows on the unpatched code: `round 2 no head`, `said again`, `moved`, `pushed`, `line then reject`, `held reopened` fail; `L-1,L-5`, `empty` and `landed` pass, as they guard what F8, F2 and patch 1 do.
- Both patches on 180455ac5, last run: test_cardfacts, test_journal_dispatch, test_worklist `-k "judge or accept_of_a or cut or facts_in_one"` 76 passed.
- probe (`mutate_once.py`, own clean clone, control green), 3 runs, all `outcome: killed`: `read_now` to `read_store` in `done_problems`; `keep_state` returning at once; the `cut_point` half of `only_moved` dropped (row `empty`).
- Inputs traced through the patches: the 11 orders and 15 shapes; the live copy gives the same states and lines before and after.
- Not run: the whole DoD, the ratchets, complexity, the page.

## Patches

Each applies alone to 180455ac5, and patch 2 after patch 1; both also apply to bd5c3eb48. Patch 1: N1, N2, N3, N5 and the rows for F2 and F8. Patch 2: N4.

```diff
diff --git a/forge/specs/20261229-board-true-by-itself-spec.md b/forge/specs/20261229-board-true-by-itself-spec.md
index 9f2b213e9..3a988ac5b 100644
--- a/forge/specs/20261229-board-true-by-itself-spec.md
+++ b/forge/specs/20261229-board-true-by-itself-spec.md
@@ -92,7 +92,7 @@ New module `forge/tools/cardfacts.py`: no writes, no store read.
 
 Rules of `judge`. *Said* = the time of the last history entry that changed the state (`from` differs from `to`, no `field` key),
 else `created`. An entry written from the facts is no such change. An event counts for the state only when it is later than *said*.
-While a task's newest verdict is a `reject`, its accept and its word say nothing (F1). A tip that is the branch's own cut point is no `head` (F2).
+While a task's newest verdict is a `reject`, its accept and its word say nothing (F1). A bare accept after it says the last word again, at its own time. A tip that the branch was only moved to, its cut point or a commit of main, is no `head` (F2). An accept with no `head` keeps the one before, unless a launch came between.
 
 1. Stored `done`, `dropped` or `held`: the state stands. A person's or a session's stop is never lifted by a fact.
 2. **done** when all hold: the newest word on the card is `done`; no task of the card is live; the task that said it, and every builder task of the card accepted since *said*, is landed. A task is landed when its `head` is among the commits of main, or when a non-merge commit of main, committed later than the task's newest launch, names the task id whole and touches a path of its `owns` (`dispatch.related`; paths under `dispatch.RECORDS` count only for a task that owns nothing else). Otherwise it is not landed, and the page says so; the door is `set --state done --commit`. `commit` = the `head`, or that commit, of the task that said it.
@@ -110,7 +110,7 @@ In `worklist.py`:
   closed. `loaded` is a journal already read.
 - `writable(root, session, rid)` settles the record `rid` being written, whatever its computed state, and no other. So `hold_refused`, `set_gap`
   and the owner's `--state` of L-732ZSB judge the true state and need no change. An `in_work` with no live task is
-  settled with `by` = the writing session, so an idle card needs no take-over, where the write itself names the state; one with a live task keeps its
+  settled with `by` = the writing session, so an idle card needs no take-over (stored only where the write itself names the state); one with a live task keeps its
   holder. The history entry is dated by the fact, not the clock: `by the facts: t-11466ZSB accepted, in main at 60d387d2a`.
 - `column_of`: `in_work` is the column "in work" whatever the stage; an open card with stage `in_work` (none live
   today) shows as `specified`.
diff --git a/forge/tests/test_cardfacts.py b/forge/tests/test_cardfacts.py
index 66a0a179c..68e891f4d 100644
--- a/forge/tests/test_cardfacts.py
+++ b/forge/tests/test_cardfacts.py
@@ -69,6 +69,8 @@ ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of
                 {"state": "in_work", "history": [{"from": "held", "to": "open", "date": T % 2}, {"from": "open", "to": "in_work", "date": T % 5,
                                                   "note": "by the facts: t-1 accepted, not in main"}]}, "in_work", {}, ["not_landed"]),
     "no head": (SAID + [A(6, done=(), head="")], [C()], {}, "done", {"commit": "aaa"}, []),
+    "round 2 no head": (SAID + [D(5), A(6, done=(), head="")], [C()], {}, "in_work", {}, ["not_landed"]),
+    "said again": (SAID + [E(5, "t-1", "reject"), A(7, done=(), head="ccc")], [C("ccc", 6)], {"history": OPENED}, "done", {"commit": "ccc"}, []),
     "early commit": (RUN + [E(3, "t-1", "reject"), D(5), A(6, head="zzz")], [C("bbb", 4, "t-1", CODE)], {}, "in_work", {}, ["not_landed"]),
     "holder": (RUN, [], {"state": "in_work", "by": "sb"}, "in_work", {"by": None}, ["live"]),  # nothing to settle: a typed hold stands
     "held line": ([], [C("bbb", 3, "done: L-70")], {"state": "held"}, "held", {}, ["held_landed"]),
diff --git a/forge/tests/test_journal_dispatch.py b/forge/tests/test_journal_dispatch.py
index c7d02668f..79048a9d9 100644
--- a/forge/tests/test_journal_dispatch.py
+++ b/forge/tests/test_journal_dispatch.py
@@ -450,7 +450,12 @@ LEFT = "ы" * 200  # the list's chat language is Russian; 200 is the spec's limi
     ("", ["--done", "L-3"], 2, "the card is done"),
     ("", ["--done", "L-4"], 2, "a question card"),
     ("", ["--done", ","], 2, "names no card"),
+    ("", ["--done", "L-1,L-5"], 2, "--done L-5: the card is done"),  # finished by the facts, open in the store
     ("no branch", ["--done", "L-1"], 0, ""),
+    ("empty: branch w/t-1 w/t-A", ["--done", "L-1"], 0, ""),  # nothing of its own committed: no head
+    ("moved: reset -q --hard main", ["--done", "L-1"], 0, ""),
+    ("pushed: update-ref refs/remotes/origin/w/t-1 main", ["--done", "L-1"], 0, ""),
+    ("landed: update-ref refs/remotes/origin/main w/t-1", ["--done", "L-1"], 0, ""),  # before its accept: the head stays
     ("scout", [], 0, ""),
     ("none -- x", [], 0, ""),
     ("before this node", [], 0, ""),
@@ -464,12 +469,14 @@ LEFT = "ы" * 200  # the list's chat language is Russian; 200 is the spec's limi
 def test_accept_of_a_builders_card_says_what_is_left(tmp_path, capsys, shape, flags, code, said):
     import journal
     root, _, git = cut_repo(tmp_path)
-    cards = [("L-1", "task", "open"), ("L-2", "task", "in_work"), ("L-3", "task", "done"), ("L-4", "question", "open")]
+    cards = [("L-1", "task", "open"), ("L-2", "task", "in_work"), ("L-3", "task", "done"), ("L-4", "question", "open"), ("L-5", "task", "open")]
     records = [{"id": i, "kind": k, "topic": "t", "text": "x", "source": "s", "created": "2026-11-01", "state": s} for i, k, s in cards]
     prep = {"ts": "2026-11-25T10:00:00Z", "task": "t-1", "event": "prepare", "note": "p", "role": "scout" if shape == "scout" else "builder",
             "owns": ["fix.py"], **({} if shape == "before this node" else {"work": shape if shape.startswith("none") else "L-3" if shape == "closed card" else "L-1"})}
     old = [prep] + [{**prep, "ts": "2026-11-25T10:30:00Z", "role": "critic", "work": "none -- a review"}] * (shape == "critic after")
     old += [{"ts": "2026-11-25T11:00:00Z", "task": "t-1", "event": "accept", "note": "first"}] * (shape == "accepted")
+    old += [{**prep, "task": "t-5", "work": "L-5"}, {"ts": "2026-11-25T10:01:00Z", "task": "t-5", "event": "dispatch", "note": "role:builder handle:x"},
+            {"ts": "2026-11-25T10:02:00Z", "task": "t-5", "event": "accept", "done": ["L-5"], "head": git("rev-parse", "main")}]
     for rel, text in [*helpers.data_file(chat_language="ru").items(), ("bakery/s.yaml", helpers.SECRET_TABLE),
                       ("forge/worklist.yaml", json.dumps({"schema": "worklist/1", "records": records})),
                       ("logs/journal/o.jsonl", "".join(json.dumps(x) + "\n" for x in old))]:
@@ -478,6 +485,12 @@ def test_accept_of_a_builders_card_says_what_is_left(tmp_path, capsys, shape, fl
     tip = "" if shape == "no branch" else git("rev-parse", "w/t-1")
     if shape == "no branch":
         git("checkout", "-q", "main"), git("branch", "-D", "w/t-1")
+    how, _, move = shape.partition(": ")
+    if how in ("empty", "pushed"):
+        git("checkout", "-q", "main"), git("branch", "-D", "w/t-1"), how == "pushed" and git("branch", "w/t-1", "main")
+    if move:
+        git(*move.split())
+        tip = tip if how == "landed" else ""
     got = journal.main(["--root", root, "--event", "accept", "--task", "t-1", "--by", "lead", "--session", "s9", "--note", "ok",
                         "--run", "echo ran> ran.txt", *flags])
     out = capsys.readouterr().out
diff --git a/forge/tools/cardfacts.py b/forge/tools/cardfacts.py
index 3d1395f29..e61ba63e7 100644
--- a/forge/tools/cardfacts.py
+++ b/forge/tools/cardfacts.py
@@ -39,13 +39,17 @@ def texts(value):
 
 
 def take_verdict(t, ts, session, o):
-    """An accept or a reject onto the task. A second accept that found no branch keeps the head of the first."""
-    t["verdict"] = (ts, o["event"])
+    """An accept or a reject onto the task. A second accept that found no branch keeps the head of the first, unless a launch came
+    between: that round's work is not in it. A bare accept after a reject says the last word again, at its own time."""
+    before, t["verdict"] = t["verdict"][1], (ts, o["event"])
     if o["event"] == "reject":
         t["head"] = ""
         return
     done, left = texts(o.get("done")), o.get("left") if isinstance(o.get("left"), str) else ""
-    t["accepted"], t["head"] = ts, str(o.get("head") or "") or t["head"]
+    if before == "reject" and not (done or left) and t["words"]:
+        done, left = t["words"][-1][1:3]
+    kept = "" if any(x[0] > t["accepted"] for x in t["launches"]) else t["head"]
+    t["accepted"], t["head"] = ts, str(o.get("head") or "") or kept
     if done or left:
         t["words"].append((ts, done, left, session))
 
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index c882c59ce..2d6087657 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -624,6 +624,9 @@ def prepared_owns(task, entries):
     return qs if all(isinstance(q, list) and all(isinstance(p, str) for p in q) for q in qs) else None
 
 
+MOVED = re.compile(r"branch: (?:Created from|Reset to) |reset: moving to |.*: Fast-forward$")  # a reflog line of no new commit
+
+
 def cut_point(root, task):
     """(sha, why) L-445PGG: the commit w/<task> was cut from, read from the branch's own reflog: its oldest entry only when that is
     the creation (`branch: Created from <ref>`, <ref> neither naming nor sitting on the branch's own remote tip) and the branch still contains it; else
@@ -651,6 +654,19 @@ def cut_point(root, task):
     return (sha, "") if rc == 0 else (None, "w/%s does not contain its cut point %s" % (task, sha[:9]))
 
 
+def only_moved(root, task, tip):
+    """True when w/<task> stands on a commit it was only moved to, its cut point or one of main's: nothing of the task is there, and
+    as a `head` it would read as the work landed. A move that names w/<task> brought the task's own commits; with no reflog line at
+    the tip nothing is said."""
+    lines = (git_text(root, ["reflog", "show", "--format=%H%x09%gs", "refs/heads/w/" + task])[0] or "").splitlines()
+    here = [subject for sha, _, subject in (x.partition("\t") for x in lines) if sha == tip]
+    own = re.compile(r"w/%s(?![\w-])" % re.escape(task))
+    if not here or any(own.search(s) or not MOVED.match(s) for s in here):
+        return False
+    return tip == cut_point(root, task)[0] or any(git_rc(root, ["merge-base", "--is-ancestor", tip, ref], ok=(0, 1))[0] == 0
+                                                  for ref in ("refs/remotes/origin/main", "refs/heads/main"))
+
+
 def pick_base(root, task):
     """(base, label, problem): the ref the branch diff is taken from, shared by changed() and the accept-time secret scan so both
     read one base (L-526LOQ). problem is None when base is set, "" when there is no branch w/<task>, else the one-line reason git
@@ -1042,8 +1058,7 @@ def card_fields(a, entries):
         raise Refused(words.refusal_text(bad))
     a.done = done
     tip = (git_text(a.root, ["rev-parse", "--verify", "-q", "refs/heads/w/" + a.task])[0] or "").strip()
-    # a branch with nothing committed stands on main's own commit, which would read as the work landed
-    a.head = "" if tip and tip == cut_point(a.root, a.task)[0] else tip
+    a.head = "" if tip and only_moved(a.root, a.task, tip) else tip
 
 
 def extra_fields(a, proof):
```

```diff
diff --git a/forge/specs/20261229-board-true-by-itself-spec.md b/forge/specs/20261229-board-true-by-itself-spec.md
index 9f2b213e9..a5ff12006 100644
--- a/forge/specs/20261229-board-true-by-itself-spec.md
+++ b/forge/specs/20261229-board-true-by-itself-spec.md
@@ -96,7 +96,7 @@ While a task's newest verdict is a `reject`, its accept and its word say nothing
 
 1. Stored `done`, `dropped` or `held`: the state stands. A person's or a session's stop is never lifted by a fact.
 2. **done** when all hold: the newest word on the card is `done`; no task of the card is live; the task that said it, and every builder task of the card accepted since *said*, is landed. A task is landed when its `head` is among the commits of main, or when a non-merge commit of main, committed later than the task's newest launch, names the task id whole and touches a path of its `owns` (`dispatch.related`; paths under `dispatch.RECORDS` count only for a task that owns nothing else). Otherwise it is not landed, and the page says so; the door is `set --state done --commit`. `commit` = the `head`, or that commit, of the task that said it.
-3. **done** too when a commit of main later than *said* has the line `done: <card>` and no task of the card is live.
+3. **done** too when a commit of main later than *said* has the line `done: <card>`, no task of the card is live, and no `left` and no reject of a builder's task of the card is newer than that commit.
 4. **in_work** when a builder or designer was launched, or the newest word is `done` and not landed (`by` and `since` of that accept). `since` = the first such launch, `by` = the newest one's session. `probe` and
    `redecide` go, as `state_fields` does on a state change.
 5. Else the stored state.
diff --git a/forge/tests/test_cardfacts.py b/forge/tests/test_cardfacts.py
index 66a0a179c..c65bd8c1c 100644
--- a/forge/tests/test_cardfacts.py
+++ b/forge/tests/test_cardfacts.py
@@ -73,6 +73,9 @@ ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of
     "holder": (RUN, [], {"state": "in_work", "by": "sb"}, "in_work", {"by": None}, ["live"]),  # nothing to settle: a typed hold stands
     "held line": ([], [C("bbb", 3, "done: L-70")], {"state": "held"}, "held", {}, ["held_landed"]),
     "question": ([], [C("aaa", 3, "done: L-70")], {"kind": "question"}, "open", {}, []),
+    "line then reject": (RUN + [E(5, "t-1", "reject")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["rejected"]),
+    "held reopened": ([], [C("bbb", 3, "done: L-70")], {"state": "held", "history": [
+        {"from": "done", "to": "open", "date": T % 5}, {"from": "open", "to": "held", "date": T % 6}]}, "held", {}, []),
 }
 
 
diff --git a/forge/tools/cardfacts.py b/forge/tools/cardfacts.py
index 3d1395f29..23be9b5dc 100644
--- a/forge/tools/cardfacts.py
+++ b/forge/tools/cardfacts.py
@@ -144,12 +144,13 @@ def landing(word, own, later, commits):
     return found[0] if all(found) else None
 
 
-def done_by(rid, word, landed, later, commits):
+def done_by(rid, own, word, landed, later, commits):
     """(commit, date, text) that finishes a card with no live task, else None: the landed `done` word, else a `done:` line."""
     if word and landed and later(word["at"]):
         return landed["sha"], max(word["at"], landed["at"]), "%s accepted, in main at %s" % (word["task"]["id"], landed["sha"][:9])
-    # a newer `left` is a doubt on an older `done:` line
-    floor = word["at"] if word and word["kind"] == "left" else ""
+    # a newer `left`, or a newer reject of a builder's work, is a doubt on an older `done:` line
+    floor = max([word["at"] if word and word["kind"] == "left" else ""]
+                + [t["verdict"][0] for t in own if t["builder"] and t["verdict"][1] == "reject"])
     line = max((c for c in commits or [] if rid in c["done"] and later(c["at"]) and c["at"] > floor), key=lambda c: c["at"], default=None)
     return (line["sha"], line["at"], "`done:` line in main at %s" % line["sha"][:9]) if line else None
 
@@ -157,7 +158,7 @@ def done_by(rid, word, landed, later, commits):
 def state_of(rec, own, word, landed, later, commits):
     """The state fields that differ from the store of a record that is not closed or held."""
     live = any(t["live"] for t in own)
-    done = None if live or rec["kind"] == "question" else done_by(rec["id"], word, landed, later, commits)
+    done = None if live or rec["kind"] == "question" else done_by(rec["id"], own, word, landed, later, commits)
     if done:
         return {"state": "done", "commit": done[0], "fact": (done[1], MADE_BY_FACTS + done[2])}
     if rec["state"] == "in_work":
@@ -185,7 +186,9 @@ def live_line(own):
 
 def line_of(rec, own, word, landed, commits):
     """The one line of the face of a card with no live task as data, or None."""
-    if rec["state"] == "held" and (landed or done_by(rec["id"], word, None, lambda ts: True, commits)):
+    # the hold itself is younger than what it holds; a reopening before it is not
+    later = later_than_said(dict(rec, history=[h for h in rec.get("history", []) if h.get("to") != "held"]))
+    if rec["state"] == "held" and done_by(rec["id"], own, word, landed, later, commits):
         return {"key": "held_landed"}
     at, verdict = max((t["verdict"] for t in own), default=("", ""))
     if verdict == "reject" and (not word or at > word["at"]):
```
