# Re-review: board conditions (card L-749ZSB, diff aaea7936e..760a6fad3, task t-11670ZSB)

verdict: fit_with_fixes

No finding blocks. Two to fix before the merge, both in one tested patch below. The three faults of the first review are gone.

F1, a named card done by the facts: fit -- refused as "met already" on a copy of the real list
F2, an answered question: fit -- the line goes, and only that line; the guard that keeps the others has no test (R2)
F3, `set` drops a field in silence: fit_with_fixes -- a condition is refused now; `--reason`, `--commit`, `--answer` and an empty condition are still dropped (R1)
760a6fad3, the spend page: fit_with_fixes -- right in every mix I ran; no test reads the line itself (R2)

## Findings

**R1. `set` still drops state fields in silence, and one call leaves a false history.** Fix before merge; older than this diff. `forge/tools/worklist.py::unread_flags`, `condition_given`. Runs on the copy, each exit 0 and `set L-...`:
- `--state held --redecide 2027-01-05 --reason "..."`, `--state open --reason "..."`: the reason is stored nowhere. `--state in_work --commit abc1234`: the commit is lost.
- `--redecide D --probe-who lead`: `lead` is lost.
- `--probe-action "" --note "condition off"` on a held card: the history says "condition off", the condition stands.
- The new docstring claims more than the body does.

**R2. Two new behaviours have no test that fails without them.** Fix before merge.
- `serve.py::answered`: with the `waits_for owner` test removed, `test_snapshot_from_store` stays green (probe 3). An architect's card with a resolved question would lose "Ждёт Архитектора".
- `spend.html::renderCloud`: every page test gives `counted: True` and none reads the block. With the old template (`journaled`) all 31 spend tests stay green, while the line would show always.

## Edges

1. Holds: each fix does what was asked, nothing more.
2. Named card: holds. Done by the facts -> refused, also two of them, also beside an unknown id; open, in work by the facts, held, or done beside an open one -> taken. Main unread (shallow clone) -> taken, as an unknown should be. Time, one run each: 2.0-3.6 s with a named card, 1.7 s for a plain note.
3. `answered`: holds. Two owner's questions: only the answered card loses its line. Approve: off. Clarify, defer, an answer superseded by a plain word: stays. Asked anew in other words: back. Architect's card: its line stays. Asked anew in the same words with the old answer live: neither in Questions nor waiting; the closure rule was so before.
4. `unread_flags`: R1. A take-over with `--state held` and a condition is taken; with `--state open` or alone it is refused. No call in CLOUD.md, COORDINATOR.md, the skills, `replay.py` or `dispatch.py` is refused, before or after the patch.
5. Spend line: holds. Key true: no line. Key false: the line only with no `setting.json`. A broken or empty setting counts as set up, so the page is silent; `spend_share.py` and the session start say that the counts are not sent, and "sessions without a count" still shows. An older template would always show the line, but only a foreign `--root` mixes the two. A page already built keeps the old sentence until it is built again.

## Standing questions

- Tests (Q5): R2.
- DUPLICATION AND CONSISTENCY (Q6): none to fix. The test for `setting.json` also stands in `spend.py::others` and `spend_counts.setting`; calling that one would print its warning twice.
- CODE QUALITY (Q7): the docstring in R1; else none found (changed functions read whole).
- One road (Q12), VARIETY, otherwise (Q10): fit; unknowns tried: an unread main, an unknown state, a broken setting.
- Ratchets (Q9): not judged, no CI run was given. Request: a draft pull request.

class completeness: walked every state with every state field, given and empty, with and without a take-over; all callers of `set`; the producer and the reader of `counted`.

replacement texts: patch re-read; not re-read: none. Traced: the edge 4 inputs, each R1 call (all refused, nothing stored), and the takes that passed before.

## Trail

- Control on 760a6fad3, clean clone: test_worklist.py by `-k` 30 passed; test_serve.py, test_spend.py, test_spend_page.py 97 passed.
- probe 1 (`spend.html`, `counted` back to `journaled`): outcome: invalid, the runner takes `.py` only; shown instead by the old template in a scratch clone.
- probe 2 (`condition_problems`, `!= "done"` to `!= "gone"`): outcome: killed.
- probe 3 (`answered`, the `waits_for` test dropped): outcome: survived (R2).
- With the patch: test_worklist.py by `-k` 149 passed; test_serve.py and test_spend_page.py 72 passed. Without it the three new rows of test_worklist.py fail; the serve row fails on the mutant, the page row on the old template.
- The reviewed worktree is unchanged; the whole test_worklist.py was not run.

## Patch (R1, R2), against 760a6fad340a18b5e89af7260feb86bfe9aff9e6

```diff
diff --git a/forge/tests/test_serve.py b/forge/tests/test_serve.py
index b360990c3..702c55131 100644
--- a/forge/tests/test_serve.py
+++ b/forge/tests/test_serve.py
@@ -103,7 +103,7 @@ def test_snapshot_from_store(monkeypatch, tmp_path):
         rec("L-3A", feature="F", milestones=["b"], number=1024, title_ru="Три", stage="specified", doc="d.md", question=q, kind="idea"),
         rec("L-4A", feature="F", milestones=["a"], number=1024, probe={"action": "выйдет релиз", "who": "lead"}, stage="idea"),
         rec("L-5A", kind="question", title_ru="Пять?", note_ru="Почему", **{"for": "owner"}), rec("L-6A", state="done", question={"resolved": "r"}),
-        rec("L-7A", question={"resolved": "r"}, kind="idea")])
+        rec("L-7A", question={"resolved": "r"}, kind="idea", **{"for": "architect"})])
     got = serve.snapshot()
     assert [m["id"] for m in got["milestones"]] == ["a", "b"] and "kind" not in got["milestones"][0]
     assert got["past"] == [{"id": k, "title": "M " + k, "note": "n " + k} for k in ("x", "y")]  # the timeline: done, by number, no dropped
@@ -114,7 +114,7 @@ def test_snapshot_from_store(monkeypatch, tmp_path):
     assert tasks["L-3A"]["column"] == "specified" and tasks["L-6A"]["column"] == "done" and tasks["L-3A"]["source"] == "d.md"
     assert (tasks["L-4A"]["condition"], tasks["L-3A"]["condition"]) == ("выйдет релиз", None)
     assert sorted(i for i, t in tasks.items() if t["idea"]) == ["L-4A", "L-7A"]  # by stage, by kind; L-3A is in another column
-    assert tasks["L-5A"]["now"] == "Ждёт вас"
+    assert (tasks["L-5A"]["now"], tasks["L-7A"]["now"]) == ("Ждёт вас", "Ждёт Архитектора")  # an answered question takes off no other line
     said = dict(word("W-1", "2026-01-01"), carrier=serve.answers.BOARD_ANSWER + "task=L-5A&mode=answer&question=" + [x["key"] for x in got["questions"] if x["id"] == "L-5A"][0])
     (tmp_path / "forge" / "owner-words.yaml").write_text(__import__("words").render([said]), encoding="utf-8")
     assert [t["now"] for t in serve.snapshot()["tasks"] if t["id"] == "L-5A"] == [None]  # answered, not closed yet
diff --git a/forge/tests/test_spend_page.py b/forge/tests/test_spend_page.py
index b6b836860..6fd7fab6e 100644
--- a/forge/tests/test_spend_page.py
+++ b/forge/tests/test_spend_page.py
@@ -13,12 +13,12 @@ pytestmark = pytest.mark.skipif(not shutil.which("node") and not os.environ.get(
 DEVICE = {"at": None, "own": False, "unread": 0}
 
 
-def shown(tmp_path, then, devices, rows=(), top=(), last="2026-02-10"):  # a row: day, tokens, money, device
+def shown(tmp_path, then, devices, rows=(), top=(), last="2026-02-10", counted=True):  # a row: day, tokens, money, device
     with open(os.path.join(TOOLS, "spend.html"), encoding="utf-8") as page, open(os.path.join(TOOLS, "spend-texts.json"), encoding="utf-8") as labels:
         script, texts = page.read().split("<script>")[1].split("</script>")[0], json.load(labels)["en"]
     data = {"days": ["2026-01-01", "2026-02-01"], "last": last, "models": ["m"], "agents": ["main"], "sources": ["Claude Code"], "projects": [], "currency": "USD",
             "rows": [[d, 0, 0, 0, n, 0, 0, 0, 1, money, None, device] for d, n, money, device in rows], "top": list(top), "devices": devices,
-            "sessions": {}, "posts": [], "generated": "G", "lang": "en", "texts": texts, "cats": [], "outs": [], "buckets": [], "misses": [], "launches": [], "cloud": {"sessions": [], "blank": [], "counted": True}}
+            "sessions": {}, "posts": [], "generated": "G", "lang": "en", "texts": texts, "cats": [], "outs": [], "buckets": [], "misses": [], "launches": [], "cloud": {"sessions": [], "blank": [], "counted": counted}}
     put(tmp_path / "page.js", DOM % json.dumps(data) + script + then)
     return json.loads(subprocess.run(["node", str(tmp_path / "page.js")], capture_output=True, check=True, timeout=30).stdout.decode("utf-8"))
 
@@ -36,6 +36,13 @@ def test_a_bar_per_device_with_its_tokens_money_and_date(tmp_path):
     assert "NaN" not in shown(tmp_path, said, three)[1]
 
 
+@pytest.mark.parametrize("counted", [True, False])
+def test_uncounted_cloud_sessions_are_told_of(tmp_path, counted):
+    said = "console.log(JSON.stringify([all.cloud.hidden, all.cloud.innerHTML]))"
+    hidden, html = shown(tmp_path, said, [dict(DEVICE, name="laptop", own=True)], counted=counted)
+    assert (hidden, "New cloud sessions are not counted here" in html) == (counted, not counted)
+
+
 def test_a_session_of_another_device_and_the_foot(tmp_path):
     top = [[title, "2026-02-08", "2026-02-09", n, 0, 1, n, 0, dev] for title, n, dev in (("", 30, 1), ("", 20, 0), ("mine", 10, 1))]
     html, foot = shown(tmp_path, "location.hash = '#where'; render(); console.log(JSON.stringify([all['w-top'].innerHTML, all.foot.textContent]))",
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index 7abcfb32b..13d9ea9b5 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -469,7 +469,9 @@ def test_repeat_reopens(box):  # K2 and plan record 22:20: a repeat moves a reco
     (["--state", "held", "--probe-action", "look", "--probe-who", "lead"], "no Russian"),
     (["--commit", "abc1234"], "--commit is read only"), (["--answer", "W-1"], "--answer is read only"),  # t-11052BVJ E1-E3
     (["--reason", "r"], "--reason is read only"), (["--state", "open", "--redecide", "2027-01-05"], "--redecide is read only"),
-    (["--redecide", "2027-01-05", "--probe-action", "ждём", "--probe-who", "lead"], "not both")])
+    (["--redecide", "2027-01-05", "--probe-action", "ждём", "--probe-who", "lead"], "not both"),
+    (["--state", "held", "--redecide", "2027-01-05", "--reason", "r"], "--reason is read only"),
+    (["--redecide", "2027-01-05", "--probe-who", "lead"], "not both"), (["--probe-action", "", "--note", "снято"], "held needs")])
 def test_state_required_fields(box, args, said):
     a = box.add()
     before = box.store()
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index b6c507513..cad81b79d 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -64,6 +64,9 @@ OWNER_MOVES = {"open": ("held", "dropped"), "held": ("held", "open", "dropped"),
 OWNER_STATE_FIELDS = {"held": ("probe_action", "redecide"), "open": (), "dropped": ("reason",)}
 OWNER_LOCKED = {"in_work": "{id} is in work by session {by} since {since}: tell that session",
                 "done": "{id} is done: a session reopens it"}
+READ_WITH = dict(dict.fromkeys(("probe_action", "probe_who", "redecide"), "--state held, or with no --state on an open or held card"),
+                 commit="--state done on a card that is no question", answer="--state done on a question",
+                 reason="--state dropped or --take-over; --note takes the words of any other move")
 FOR, PRIO, TEXT_MAX, MAX_AHEAD = ("lead", "architect", "owner"), ("P1", "P2", "P3"), 500, 366
 # N1: the id regexes are journal.py's one grammar (plain and tagged ids both valid)
 DID_RE = re.compile(journal.id_form("D"))
@@ -1065,7 +1068,7 @@ def condition_of(rec):
 
 
 def condition_given(a):
-    return bool(a.probe_action or a.probe_who or a.redecide)
+    return any(v is not None for v in (a.probe_action, a.probe_who, a.redecide))  # an empty one is refused, never dropped
 
 
 def set_condition(rec, a, session, ts, root):
@@ -1219,19 +1222,19 @@ def set_gap(rows, rec, a, owner=False):
     return []
 
 
-def unread_flags(a):
-    """A form problem per state field the call would drop in silence: one given with no --state (measured on L-641HJZ), a condition
-    beside a state that holds none, words beside a date."""
-    both = ["pass --probe-action or --redecide, not both"] if a.probe_action is not None and a.redecide is not None else []
-    if a.state in STATES and a.state != "held":
-        given = {"--probe-action": a.probe_action, "--probe-who": a.probe_who, "--redecide": a.redecide}
-        return both + ["%s is read only with --state held, or with no --state on an open or held card (--state %s drops it)" % (f, a.state)
-                       for f, v in given.items() if v is not None]
-    if a.state:
-        return both
-    given = {"--commit": a.commit, "--answer": a.answer, "--reason": None if a.take_over else a.reason}  # take_over reads it
-    return both + ["%s is read only with --state (alone it is dropped): add --state <state>, the record's own state to rewrite its fields" % f
-                   for f, v in given.items() if v is not None]
+def unread_flags(a, kind):
+    """A form problem per state field the call would drop in silence (measured on L-641HJZ): one that its state, or a call with no
+    state, does not read; words or their judge beside a date."""
+    done = "answer" if kind == "question" else "commit"
+    reads = dict.fromkeys(("probe_action", "probe_who", "redecide"), ("held", None))
+    reads.update(commit=("done",) if done == "commit" else (), answer=("done",) if done == "answer" else (), reason=("dropped",))
+    bad = ["pass --probe-action with --probe-who, or --redecide, not both"] if a.redecide is not None and (
+        a.probe_action is not None or a.probe_who is not None) else []
+    if a.state not in (None,) + STATES:  # an illegal state is state_fields' problem alone
+        return bad
+    given = [f for f in reads if getattr(a, f) is not None and not (f == "reason" and a.take_over)]  # take_over reads it
+    return bad + ["--%s is read only with %s (%s drops it)" % (f.replace("_", "-"), READ_WITH[f], "--state " + a.state if a.state else "no --state")
+                  for f in given if a.state not in reads[f]]
 
 
 def set_checks(root, rows, data, rec, a, ts, owned):
@@ -1251,7 +1254,7 @@ def set_checks(root, rows, data, rec, a, ts, owned):
         attempt(bad, for_value, a.for_)
     bad += owner_field_problems(a, rec, data)
     bad += set_gap(rows, rec, a)
-    bad += unread_flags(a)
+    bad += unread_flags(a, rec["kind"])
     if a.before or a.after:
         attempt(bad, place_target, a, data, rec)
     if not bad and nothing_given(a, owned, plain):
```
