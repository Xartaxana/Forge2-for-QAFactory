# Review of the build: a card's state is computed (t-11530ZSB)

Reviewed: w/t-11521ZSB, `1c9c1fda0..f30c7e80b`, node N3 of `forge/specs/20261229-board-true-by-itself-spec.md`. Decisions below are proposals; the two that touch the accepted spec text (F3, F8) are the Lead's.

node N3 (cardfacts.py, worklist.py, session_start.py): blocker -- two roads to a wrong `done` (F1, F2), a note that takes a card and breaks a merge of two clones (F3), a doubt that no longer fires for cards the facts finish (F4)
last commit (`facts_against`, the mechanism row, the texts): fit -- the take asks the same judge; `git grep` over the tree outside archive, specs and logs finds no other mention of the gone checks
tests (Q5): fit_with_fixes -- the table follows the spec's rows; no row held a stored `in_work`, a shallow clone, a late reject or a commit older than the relaunch; the patch adds them
failure_class: spec (F1, F3, F4 follow the spec's letter, which is silent on them), capability (F2, F5 to F7)

One patch at the end mends F1 to F9; it was applied to a clone of the reviewed head and run (Trail).

## Findings

**F1. A reject after the accept is not heard. Blocks.** `cardfacts.py:41-66` (`task_of`), `:84`, `:122`.
Accept with `--done`, head in main, then a reject: `done`, no line. The reverse too: an earlier builder task accepted and then rejected is still asked to land, so the card stays `in_work` / `not_landed` for ever after its replacement landed.
The sequence is ordinary here: 16 tasks of the live journal have a reject directly after an accept, four of them builders' (t-9261, t-11324ZSB, t-11334ZSB, t-11335ZSB; the last three were then accepted again).
Fix: while a task's newest verdict is a reject, its word and its accept say nothing; the next accept brings the word back, since a second accept is asked for none.

**F2. A branch with nothing committed closes the card at the accept. Blocks.** `journal.py:1044`, read by `cardfacts.py:113`; edge 7.
Witness, whole road in a throwaway repository: launch, main moves, `w/t-1` is cut from main, nothing is committed, `accept --done L-2`: `list` says `done` at once. The guard "head later than the first launch" holds only while the branch is cut before the launch; a worktree rebuilt for a second round is cut after it.
Fix at the producer: a tip that is the branch's own cut point (`journal.cut_point`) is no `head`. The spec's second test (names the task, touches its owns) still finds work committed by the Lead. Left open: a branch fast-forwarded to main with nothing of its own; there the reflog's cut point differs from the tip.

**F3. A note makes its writer the holder of an idle card, and two notes no longer merge. Blocks.** `worklist.py:289-330`; edges 4 and 5.
Witness on a card whose only task was rejected:
- two clones each run `set L-1 --note`: `merge3` answers `L-1 state: changed on both sides`; before this node two notes merged. The entry is equal, as `settle` says, but `by` is not;
- the owner's priority from the board stores `in_work` by the session the board runs in; the next session's note is refused with `held in_work by board-x`. The card was free only for the first writer, against the spec's "an idle card needs no take-over".
Fix: every check still judges the computed record, but a write that says nothing of the state (note, repeat, priority, place) stores no computed `in_work`; `--state`, `--take-over` and a computed `done` are stored as now. A `done` is one fact, equal in every clone. This narrows the spec's sentence "stores the computed state of the one record it is writing": the Lead's word.

**F4. `waits_closed` reads the store, and a card done by facts is not closed there. Blocks.** `cardfacts.py:189`, `:261`; section 5 of the spec.
Witness: L-3 waits "after L-4"; main gets `done: L-4`; `list` shows L-4 done, L-3 has no line. Since a computed `done` is not stored until somebody writes that card, the doubt would be silent for most cards finished from now on.
Fix: `judge_all` judges the cards with a condition a second time, beside those the facts finished.

**F5. One control character in a commit message stops the list. Fix before merge.** `cardfacts.py:219-224`.
A message holding 0x1E gives `ValueError: not enough values to unpack` in `list`, `set` and `dispatch.py new`, until the day of the oldest live card passes it. Fix: `log -z`; NUL is the one character a message cannot hold.

**F6. A settled card judges differently from the same card unsettled. Fix before merge.** `cardfacts.py:91-98`.
Two builders launched, the card set open by hand, both accepted, t-0 not landed: unsettled `in_work`; after a write settled it at the second accept, `done`, because the first accept is now older than the last change. This is the builder's first decision, see below. Fix: an entry written from the facts is no change of a person at all. Only entries to `in_work` or `done` count as such, so a typed note that begins `by the facts:` cannot lift a hand's `open` or `held`.

**F7. Smaller, all in the patch, fix before merge.**
- A second accept that finds no branch wipes the head of the first: a landed card goes back to `in_work` (`:61`; 15 tasks of the live journal have two accepts in a row).
- A held card with a `done:` line in main shows nothing: `named` leaves the line out and `held_landed` asks only for an accept (`:167`). It now says `held_landed`.
- `session_start.py:453`: an exception with no text gives an empty error, so the neighbours print `takes none`; the rule there is `?`.

**F8. The Lead's reading of the two readers in journal.py: confirmed for one, refuted for the other. Fix before merge.**
`closed_state`: harmless. A launched task being accepted is itself live, so its own card is not done by facts at that moment.
`done_problems` (`journal.py:990`): not harmless. A card done by facts can be named again in `--done` of another card's task; that accept is then the newest word, not landed, and the card goes from `done` back to `in_work` until it lands (witness in the Trail). A stored `done` is refused there. Fix: `read_now`; the cost is about a second on an accept with `--done`.

**F9. Complexity.** By the repository's own list, before and after the patch: `line_of` 19 to 14, `doubts` 18 to 11, `task_of` 17 to 13. The highest in the module is now 14 (`line_of`, `state_of`); `cmd_set.run` goes 11 to 13. The one expression "newest history entry" stood twice (`:181`, `:248`) and stands once.

replacement texts: F1 to F9 re-read; not re-read: none

## The builder's three decisions

1. A facts entry counts again in its own second: right aim, half the way; F6 replaces it.
2. Up to three git calls: fit. `rev-parse` answers two questions in one call and no `show` runs when nothing needs paths. The spec's "one or two" was an estimate.
3. An idle card goes to the writer only when not stored in work: fit for a hold somebody typed, which must stand. What was wrong is what the first write stores (F3).

## Standing questions

- Q1 fit to the spec: rows 1 to 17 as written; misses are F2 (edge 7) and F4 (section 5). A stop by hand is not lifted by an older fact; `held` stands through a landing.
- Q2 silent points: `old head`, `left after line`, `question`, `main_unread` on every card go the safe way; F1 did not.
- Q3 seams: local. Q8 line ends: no CR in the diff of the patch.
- class completeness: axis 1 walked over every caller of `read_store`, `sealed_store`, `read_now`, `column_of` (forge/tools, hooks, board, measure, .github). Unread by facts and right so: calibration.py, memory.py, check_coverage.py, words.py, `check`'s form rules. serve.py and digest.py are node N4. journal.py is F8.
- Q6 DUPLICATION: `whole_id` and `ID_RE` hold the same guard, named in the code; the doubled expression is F9; no other found: grepped `is-shallow`, `"log"`, `branch_in_main`, `task_card`.
- Q7 CODE QUALITY: no function over 60 lines; dead branches none found.
- Q9 ratchet: no raised row in the diff; one new row in mechanisms.json, its numbers agree with my timing.
- Q10, Q12: no frame invariant, no project name or language in the mechanism; `main` is assumed as in `branch_in_main`; an unknown leaves the card where it is. Q11: code reads verdicts, it gives none.
- edge 8, time, live copy, two runs each: the hook's list part 0.07 to 0.29 s before, 0.89 to 1.04 s after; `worklist.py line`, which the hook starts too, 0.54 to 0.61 s before, 1.70 to 2.06 s after. The start pays about 2 s of its 30 s budget. No fix asked.
- known and left: work reverted in main stays `done`; the door is `set --state open`. Reverts in origin/main now: 0 by `--grep='This reverts commit'` (control, `Merge pull request`: 270).

## Trail

- Claims: 9 counted, 9 opened. Holds: one card of the live list moves (L-722SKE, open to in_work; the lines on the others moved on with the journal); up to three git calls; the time of a listing (0.94 to 1.07 s here); complexity 19, 18, 17; gone names; `take` asks the facts; test_cardfacts 23 passed. `closed_state` harmless: holds. `done_problems` harmless: refuted.
- probe (`mutate_once.py`, clean clone, control green): the shallow-clone test removed from `mainline` against `test_facts_in_one_repository`: `outcome: survived`; the patch adds the assertion. Three earlier calls were `invalid` (a file named with no row), so no more mutants were run; the missing rows "stored in_work" and "commit older than the relaunch" are found by reading the table.
- New rows on the unpatched head: 6 failed (late reject, rejected earlier task, settled, no head, held line, the one-repository test), 24 passed. `accepted again`, `early commit` and `holder` pass on both: they guard the patch and the two unguarded branches.
- On the patched clone, after the last edit: test_cardfacts + test_worklist `-k "judge or facts or owner_set or repeat or named_and_left or merge or note"` 109 passed; test_journal_dispatch `-k "accept or done or left or head or card"` 57 passed; test_start_tools `-k "cards or neighbour or takes"` 4 passed; test_writers_model 49 passed, 1 skipped. The whole DoD was not run.
- The patched judge over the live copy gives the same states and lines as the reviewed one.
- F8: `landed word done []`, then with a second word `in_work ['not_landed']`.
- No test row: the producer side of F2 and `read_now` in F8 (each shown end to end by script on both codes), and the hook line of F7 (read only).
- Not measured: coverage-weighted complexity, dispatch.py's time, the page.
- Read whole: cardfacts.py, the diff, the spec, the build report; in part: worklist.py, journal.py, session_start.py, dispatch.py, serve.py.

## Patch

Against f30c7e80b; `git apply --check` passes there. To leave F3 out, drop `keep_state`, its three calls and the lines of the test from "a write that says nothing of the state" down to the one before `waits =`.

```diff
diff --git a/forge/hooks/session_start.py b/forge/hooks/session_start.py
index c517a71f0..892894cdf 100644
--- a/forge/hooks/session_start.py
+++ b/forge/hooks/session_start.py
@@ -450,7 +450,7 @@ def read_list(root, loaded=None):
     try:
         data, _, error = HIO.tool_module("worklist").read_now(root, loaded, GIT_WAIT_S)  # lazily, the one import helper (t-2141 N2)
     except Exception as exc:  # noqa: BLE001 -- a broken worklist.py is a line, never a crash of the start text
-        return None, clip(exc)
+        return None, clip(exc) or type(exc).__name__  # an exception with no text is a fault too, never `takes none`
     return data, error
 
 
diff --git a/forge/tests/test_cardfacts.py b/forge/tests/test_cardfacts.py
index c75b5a4e0..66a0a179c 100644
--- a/forge/tests/test_cardfacts.py
+++ b/forge/tests/test_cardfacts.py
@@ -61,6 +61,17 @@ ROWS = {  # name: (journal, commits, record fields, state, state fields, keys of
     # edge 2: a head made before the launch holds none of the task's work; a later `left` is a doubt on a `done:` line
     "old head": (SAID, [C(h=1)], {}, "in_work", {}, ["not_landed"]),
     "left after line": (RUN + [A(5, done=(), left="more")], [C("bbb", 3, "done: L-70")], {}, "in_work", {}, ["left"]),
+    # edge 1: a reject after the accept; the same card before and after it is settled; edge 2: an accept that found no branch
+    "late reject": (SAID + [E(5, "t-1", "reject")], [C()], {}, "in_work", {}, ["rejected"]),
+    "accepted again": (SAID + [E(5, "t-1", "reject"), A(6, done=(), head="ccc")], [C("ccc", 5)], {}, "done", {"commit": "ccc"}, []),
+    "rejected earlier task": ([P("t-0"), D(1, "t-0"), A(2, "t-0", done=(), head="zzz"), E(3, "t-0", "reject")] + SAID, [C()], {}, "done", {}, []),
+    "settled": ([P("t-0"), D(1, "t-0"), A(4, "t-0", done=(), head="zzz"), P(), D(1), A(5)], [C()],
+                {"state": "in_work", "history": [{"from": "held", "to": "open", "date": T % 2}, {"from": "open", "to": "in_work", "date": T % 5,
+                                                  "note": "by the facts: t-1 accepted, not in main"}]}, "in_work", {}, ["not_landed"]),
+    "no head": (SAID + [A(6, done=(), head="")], [C()], {}, "done", {"commit": "aaa"}, []),
+    "early commit": (RUN + [E(3, "t-1", "reject"), D(5), A(6, head="zzz")], [C("bbb", 4, "t-1", CODE)], {}, "in_work", {}, ["not_landed"]),
+    "holder": (RUN, [], {"state": "in_work", "by": "sb"}, "in_work", {"by": None}, ["live"]),  # nothing to settle: a typed hold stands
+    "held line": ([], [C("bbb", 3, "done: L-70")], {"state": "held"}, "held", {}, ["held_landed"]),
     "question": ([], [C("aaa", 3, "done: L-70")], {"kind": "question"}, "open", {}, []),
 }
 
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index 8e234028c..6b50a616d 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -1727,6 +1727,20 @@ def test_facts_in_one_repository(box):  # expected from: the node's one real rep
     log(prepare("t-2", idle), launch("t-2"), (3, {"task": "t-2", "event": "reject"}), prepare("t-3", live), launch("t-3"))
     assert box("--session", "other", "set", live, "--note", "x")[0] == 2
     assert box("--session", "other", "set", idle, "--note", "x")[0] == 0
+    # a write that says nothing of the state takes no card, so two clones' notes merge; a typed --state does
+    base = wl.read_store(box.root)[0]
+    sides = []
+    for who in ("s4", "s5"):
+        assert box("--session", who, "set", idle, "--note", who)[0] == 0
+        sides.append(wl.read_store(box.root)[0])
+        wl.save(box.root, base)
+    assert wl.merge3(base, *sides)[1] == []
+    assert box("--session", "s4", "owner-set", idle, "--priority", "P1", "--by", "pane")[0] == 0
+    assert box("--session", "s4", "repeat", idle, "--source", "owner:W-1")[0] == 0
+    assert box("--session", "s5", "set", idle, "--state", "in_work")[0] == 0
+    assert box("--session", "s4", "set", idle, "--note", "x")[0] == 2
+    waits = box.add("waits", "--new")
+    assert box("set", waits, "--probe-action", "после " + live, "--probe-who", "lead")[0] == 0
     words = WORDS["records"] + [{"id": "W-9", "kind": "word", "words": live}]
     json.dump(dict(WORDS, records=words), open(os.path.join(box.root, "forge", "owner-words.yaml"), "w"))
     code, out = box("check", "--base", "HEAD")
@@ -1735,11 +1749,16 @@ def test_facts_in_one_repository(box):  # expected from: the node's one real rep
     g("checkout", "-q", "-b", "w/t-1")
     head = commit("w.py")
     log(prepare("t-1", card), launch("t-1"), (3, {"task": "t-1", "event": "accept", "done": [card], "head": head}))
-    g("commit", "-q", "--amend", "-m", "rebuilt (t-1)")
+    g("commit", "-q", "--amend", "-m", "rebuilt (t-1)\n\ndone: %s\n\x1e" % live)
+    log((4, {"task": "t-3", "event": "reject"}))
     g("checkout", "-q", "main")
     g("merge", "-q", "--no-ff", "-m", "m", "w/t-1", at=6)
     g("branch", "-q", "-D", "w/t-1")
     assert "%s done" % card in box("list", "--all")[1]
+    assert wl.read_now(box.root)[1][waits] == [{"key": "waits_closed", "id": live}]  # the store does not say that it is done
+    with open(os.path.join(box.root, ".git", "shallow"), "w") as fh:
+        fh.write(g("rev-parse", "HEAD") + "\n")
+    assert {"key": "main_unread"} in wl.read_now(box.root)[1][waits]
 
 
 # N6: a record moved between the two registries; expected from: forge/specs/20261227-forge-standalone-n6-two-registries-spec.md
diff --git a/forge/tools/cardfacts.py b/forge/tools/cardfacts.py
index e53e4450e..3d1395f29 100644
--- a/forge/tools/cardfacts.py
+++ b/forge/tools/cardfacts.py
@@ -38,8 +38,20 @@ def texts(value):
     return [x for x in value if isinstance(x, str)] if isinstance(value, list) else []
 
 
+def take_verdict(t, ts, session, o):
+    """An accept or a reject onto the task. A second accept that found no branch keeps the head of the first."""
+    t["verdict"] = (ts, o["event"])
+    if o["event"] == "reject":
+        t["head"] = ""
+        return
+    done, left = texts(o.get("done")), o.get("left") if isinstance(o.get("left"), str) else ""
+    t["accepted"], t["head"] = ts, str(o.get("head") or "") or t["head"]
+    if done or left:
+        t["words"].append((ts, done, left, session))
+
+
 def task_of(task, lines, state):
-    """One task from its own journal lines."""
+    """One task from its own journal lines. While its newest verdict is a reject, its accept and its word say nothing."""
     t = {"id": task, "card": journal.task_card(lines, task), "live": state if state in ("open", "pending") else "", "owns": [],
          "builder": False, "launches": [], "words": [], "head": "", "verdict": ("", ""), "accepted": "", "returned": "", "prepared": ""}
     for e in lines:
@@ -55,12 +67,9 @@ def task_of(task, lines, state):
         elif event == "return":
             t["returned"] = ts
         elif event in journal.CLOSING:
-            t["verdict"] = (ts, event)
-        if event == "accept":
-            done, left = texts(o.get("done")), o.get("left") if isinstance(o.get("left"), str) else ""
-            t["accepted"], t["head"] = ts, str(o.get("head") or "")
-            if done or left:
-                t["words"].append((ts, done, left, e[1][:-6]))
+            take_verdict(t, ts, e[1][:-6], o)
+    if t["verdict"][1] == "reject":
+        t["words"], t["accepted"] = [], ""
     times = [x[0] for x in t["launches"]] or [t["prepared"]]
     t["first"], t["last"] = min(times), max(times)
     return t
@@ -88,14 +97,21 @@ def newest_word(rid, tasks):
     return max(said, key=lambda w: w["at"], default=None)
 
 
+def by_facts(entry):
+    """A history entry worklist.settle wrote; the facts give these two states only."""
+    return entry.get("to") in ("in_work", "done") and str(entry.get("note", "")).startswith(MADE_BY_FACTS)
+
+
 def later_than_said(rec):
     """ts -> True when the event is later than the last change of the state by a person or a session. An entry written from the
-    facts is dated by its fact, and that fact still counts: else a card settled in_work by an accept could never be done."""
-    moves = [h for h in rec.get("history", []) if h.get("from") != h.get("to") and "field" not in h]
-    last = max(moves, key=lambda h: str(h.get("date", "")), default={})
-    at = str(last.get("date") or rec.get("created", ""))
-    cached = str(last.get("note", "")).startswith(MADE_BY_FACTS)
-    return lambda ts: ts > at or (cached and ts == at)
+    facts is no such change: a card judges the same before and after it is settled."""
+    at = max((str(h.get("date", "")) for h in rec.get("history", []) if h.get("from") != h.get("to") and "field" not in h
+              and not by_facts(h)), default=str(rec.get("created", "")))
+    return lambda ts: ts > at
+
+
+def newest_entry(rec):
+    return max((str(h.get("date", "")) for h in rec.get("history", [])), default=str(rec.get("created", "")))
 
 
 def record_path(path):
@@ -156,15 +172,20 @@ def state_of(rec, own, word, landed, later, commits):
     return {"state": "in_work", "by": by, "since": since, "idle": not live, "fact": (since, MADE_BY_FACTS + text)}
 
 
-def line_of(rec, own, word, landed, commits):
-    """The one line of the card's face as data, or None."""
+def live_line(own):
+    """The line of a card somebody is at, or whose work waits to be accepted; None with no live task."""
     running = [(max(t["launches"]), t) for t in own if t["live"] == "open" and t["launches"]]
     if running:
         (at, _, role), _ = max(running, key=lambda x: x[0])
         return {"key": "live", "role": role, "at": at}
     if any(t["live"] for t in own):
         return {"key": "returned", "at": max(t["returned"] for t in own if t["live"])}
-    if rec["state"] == "held" and landed:
+    return None
+
+
+def line_of(rec, own, word, landed, commits):
+    """The one line of the face of a card with no live task as data, or None."""
+    if rec["state"] == "held" and (landed or done_by(rec["id"], word, None, lambda ts: True, commits)):
         return {"key": "held_landed"}
     at, verdict = max((t["verdict"] for t in own), default=("", ""))
     if verdict == "reject" and (not word or at > word["at"]):
@@ -176,21 +197,21 @@ def line_of(rec, own, word, landed, commits):
     return {"key": "accepted", "at": at} if verdict == "accept" else None
 
 
+def waits_closed(rec, records, since):
+    """The records the card's condition names that were closed after `since`."""
+    waits = set(ID_RE.findall(str((rec.get("probe") or {}).get("action", "")))) - {rec["id"]}
+    moved = {r["id"]: max((str(h.get("date", "")) for h in r.get("history", []) if h.get("from") != h.get("to")), default="")
+             for r in records if r["id"] in waits and r["state"] in words.CLOSED}
+    return [{"key": "waits_closed", "id": i} for i, at in moved.items() if at > since]
+
+
 def doubts(rec, commits, records):
     """What is not confirmed, each newer than the card's newest history entry, so one `set` of any kind clears it."""
-    since = max([str(h.get("date", "")) for h in rec.get("history", [])], default=str(rec.get("created", "")))
-    out = []
+    since = newest_entry(rec)
     named = max((c["at"] for c in commits or [] if not c["merge"] and c["at"] > since and rec["id"] in c["ids"] - c["done"]
                  and any(not (record_path(p) or p.startswith("logs/")) for p in c["paths"] or [])), default=None)
-    if named:
-        out.append({"key": "named", "at": named})
-    waits = set(ID_RE.findall(str((rec.get("probe") or {}).get("action", "")))) - {rec["id"]}
-    for r in records:
-        if r["id"] in waits and r["state"] in words.CLOSED:
-            moved = max((str(h.get("date", "")) for h in r.get("history", []) if h.get("from") != h.get("to")), default="")
-            if moved > since:
-                out.append({"key": "waits_closed", "id": r["id"]})
-    return out + ([{"key": "main_unread"}] if commits is None else [])
+    return ([{"key": "named", "at": named}] if named else []) + waits_closed(rec, records, since) + (
+        [{"key": "main_unread"}] if commits is None else [])
 
 
 def judge(rec, tasks, commits, records):
@@ -204,7 +225,7 @@ def judge(rec, tasks, commits, records):
     fields = {} if rec["state"] == "held" else state_of(rec, own, word, landed, later, commits)
     if fields.get("state") == "done":
         return fields, []
-    line = line_of(rec, own, word, landed, commits)
+    line = live_line(own) or line_of(rec, own, word, landed, commits)
     return fields, ([line] if line else []) + doubts(rec, commits, records)
 
 
@@ -216,11 +237,11 @@ def mainline(root, since, timeout=30):
         return None, why
     if out.split()[:1] != ["false"]:
         return None, "shallow clone"
-    out, why = journal.git_text(root, ["log", "--no-show-signature", "--no-color", "--encoding=UTF-8", "--since=%sT00:00:00Z" % since,
-                                       "--format=%H%x1f%ct%x1f%P%x1f%B%x1e", MAIN if rc == 0 else TRUNK, "--"], timeout)
+    out, why = journal.git_text(root, ["log", "-z", "--no-show-signature", "--no-color", "--encoding=UTF-8", "--since=%sT00:00:00Z" % since,
+                                       "--format=%H%x1f%ct%x1f%P%x1f%B", MAIN if rc == 0 else TRUNK, "--"], timeout)
     if out is None:
         return None, why
-    rows = (r.strip("\n").split("\x1f", 3) for r in out.split("\x1e") if r.strip())
+    rows = (r.split("\x1f", 3) for r in out.split("\0") if r)  # NUL: the one character a message cannot hold
     return [commit(sha, stamp(int(at)), " " in parents, message) for sha, at, parents, message in rows], ""
 
 
@@ -245,17 +266,22 @@ def wanted(recs, cards, commits):
     a card after that task's newest launch."""
     after = {}
     for r in recs:
-        after[r["id"]] = max([str(h.get("date", "")) for h in r.get("history", [])], default=str(r.get("created", "")))
+        after[r["id"]] = newest_entry(r)
         after.update({t["id"]: t["last"] for t in cards.get(r["id"], [])})
     return [c for c in commits if not c["merge"] and any(c["at"] > after[i] for i in c["ids"] if i in after)]
 
 
 def judge_all(root, recs, records, loaded=None, timeout=30):
-    """{id: (fields, now)} of recs: one journal read (none with `loaded`), one log and at most one show."""
+    """{id: (fields, now)} of recs: one journal read (none with `loaded`), one log and at most one show. A card with a condition is
+    judged again beside the cards the facts finished: the store does not say that they are closed."""
     if not recs:
         return {}
     cards = collect((loaded or journal.load(root))[0])
     commits, _ = mainline(root, min(str(r["created"])[:10] for r in recs), timeout)
     if commits is not None and add_paths(root, wanted(recs, cards, commits), timeout):
         commits = None
-    return {r["id"]: judge(r, cards.get(r["id"], []), commits, records) for r in recs}
+    out = {r["id"]: judge(r, cards.get(r["id"], []), commits, records) for r in recs}
+    ended = [dict(r, state="done", history=[{"from": r["state"], "to": "done", "date": out[r["id"]][0]["fact"][0]}])
+             for r in recs if out[r["id"]][0].get("state") == "done"]
+    out.update({r["id"]: judge(r, cards.get(r["id"], []), commits, records + ended) for r in recs if ended and r.get("probe")})
+    return out
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index f94b9aa55..c882c59ce 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -987,7 +987,7 @@ def done_problems(root, ids):
         return ["--done names no card"]
     import words  # late: words.py imports this module
     import worklist  # late: worklist.py imports this module
-    data, err = worklist.read_store(root)
+    data, _, err = worklist.read_now(root)  # a card the facts finished would go back to work under a newer word
     if err:
         return [err]
     records = {r["id"]: r for r in (data or {}).get("records", [])}
@@ -1041,7 +1041,9 @@ def card_fields(a, entries):
         import words  # late: words.py imports this module
         raise Refused(words.refusal_text(bad))
     a.done = done
-    a.head = (git_text(a.root, ["rev-parse", "--verify", "-q", "refs/heads/w/" + a.task])[0] or "").strip()
+    tip = (git_text(a.root, ["rev-parse", "--verify", "-q", "refs/heads/w/" + a.task])[0] or "").strip()
+    # a branch with nothing committed stands on main's own commit, which would read as the work landed
+    a.head = "" if tip and tip == cut_point(a.root, a.task)[0] else tip
 
 
 def extra_fields(a, proof):
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index 2a0a04cb4..415e1c304 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -26,8 +26,8 @@ Common: --root D (default: this checkout), --session ID (else FORGE_SESSION). Ex
 judge, 4 candidates shown. A refusal of add, set or owner-set names every form problem of the call at once (L-458WAS).
 Test hook: WORKLIST_TODAY=YYYY-MM-DD fixes the date of view, line, set (check reads no clock).
 A card's state is the stored one unless the facts say more (cardfacts.py): list, view, line, show and unclosed print the
-computed state (read_now); set, owner-set and repeat store it in the one record they write, before their checks; check judges
-the stored forms.
+computed state (read_now); set, owner-set and repeat judge the one record they write by it and store it, but for an in_work that
+the call says nothing of (keep_state); check judges the stored forms.
 Residuals, known: a worker running the tool itself is not detectable; the seal is a plain sha256, so a deliberate hand edit
 that recomputes it errs green (the commit diff is the trace); a path or script hiding `owner-set --by pane` passes the hook.
 """
@@ -315,7 +315,8 @@ def read_now(root, loaded=None, timeout=30):
 
 def writable(root, session=None, rid=None):
     """(rows, data) for a write: an unreadable or hand-edited store is never built upon (invariant: no unreviewed edit). The
-    record `rid` being written, and no other, first takes its computed state, so that every check judges what the page shows."""
+    record `rid` being written, and no other, first takes its computed state, so that every check judges what the page shows;
+    data["was"] is that record as stored (keep_state)."""
     rows = load_rows(root)
     data, err = read_store(root, True)
     if err and err.endswith(SEAL_ERR):  # the store is whole but hand-edited: its own text names reseal
@@ -324,10 +325,25 @@ def writable(root, session=None, rid=None):
         raise Refuse("%s; fix the named line by hand, then `worklist.py reseal --reason` (never overwritten)" % err)
     data = data or {"records": [], "reseals": []}
     for r in [r for r in data["records"] if r["id"] == rid and r["state"] not in words.CLOSED]:
+        data["was"] = copy.deepcopy(r)
         settle(r, cardfacts.judge_all(root, [r], data["records"])[rid][0], session)
     return rows, data
 
 
+def keep_state(data, rec):
+    """A write that says nothing of the state (a note, a repeat, her priority) stores no computed in_work: it would make its writer
+    the holder of a card nobody took, and two clones' notes on one card would clash over `by`. The facts say it again at each read."""
+    was = data.get("was")
+    if not was or rec["state"] != "in_work" or was["state"] == "in_work":
+        return
+    del rec["history"][len(was.get("history", []))]  # settle's entry, the first after the stored ones
+    if not rec["history"]:
+        del rec["history"]
+    for k in STATE_FIELDS:
+        rec.pop(k, None)
+    rec.update({k: v for k, v in was.items() if k in ("state",) + STATE_FIELDS})
+
+
 def create_empty(root):
     """A new list, sealed by its own render; None, or why nothing was written."""
     return words.create_empty(root, LIST, render([], []))
@@ -1026,6 +1042,7 @@ def cmd_repeat(root, a):
             kept = {k: rec.pop(k) for k in STATE_FIELDS if k in rec}  # one list: a repeat of an imported done card drops `carried` too (E16)
             hist(rec, ts, session, rec["state"], "open", "reopened by repeat; kept %s" % json.dumps(kept, ensure_ascii=False))
             rec["state"] = "open"
+        keep_state(data, rec)
         save(root, data)
         print("%s repeated (%d)" % (rec["id"], len(rec["repeats"])))
         return 0
@@ -1242,6 +1259,8 @@ def cmd_set(root, a):
         apply_plain(rec, plain)
         if a.note and not a.state:
             hist(rec, ts, session, rec["state"], rec["state"], text_check(a.note))
+        if not (a.state or a.take_over):
+            keep_state(data, rec)
         save(root, data)
         print("\n".join(["set %s" % a.id] + replaced_lines(was, plain)))
         return 0
@@ -1529,6 +1548,7 @@ def cmd_owner_set(root, a):
             change_field(rec, f, field_value(f, raw, rec, data), ts, src, True, root, session)
         if a.before or a.after:
             place(data, rows, rec, a, ts, src, True, root)
+        keep_state(data, rec)
         save(root, data)
         print("owner-set %s (%s)" % (a.id, src))
         if a.word:
```
