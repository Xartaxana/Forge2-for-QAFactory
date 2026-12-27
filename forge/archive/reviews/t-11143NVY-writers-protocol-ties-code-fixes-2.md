# Review t-11143NVY: the second fix round of the writers-protocol ties (L-677NVY)

Reviewed: commit 75b6599d on `w/t-11140NVY`, diff f8809cc8..75b6599d (3 files), against G1 to G4 of review t-11142NVY and section 12 of `forge/specs/20261226-writers-protocol-spec-ties.md`. Mechanical layer: `mech-B3.txt`. Nothing the two earlier verdicts called fit was reviewed again.

## Verdict

- `forge/tools/replay.py`: blocker -- the asked block is in and does what it was asked, but `kept` can still print `ok` for a lost write (H1)
- `forge/tests/test_writers_model.py`: fit_with_fixes -- G3 closed; rows for H1 and H2 are missing
- `forge/mechanisms.json`: fit -- the count and time move only with the fix below
- section 12 of the spec: fit_with_fixes -- the identity rule is still too loose (H1), one effect is unsaid (H3)
- overall: blocker -- 1 blocking (H1), 2 for the same round (H2, H3); failure_class: spec (the fix block of review t-11142NVY, which section 12 repeats, was too narrow; the builder applied it exactly). A tested fix block is below.

**Can a lost write still be green? Yes, on 75b6599d.** Six traces below show it. The plainest needs no trick: one session adds two records at once with the lock out, one is lost, `kept` says `ok`. No shipped trace has any of these shapes, so the ten shipped verdicts stand.

| finding | state | command and output |
|---|---|---|
| G1 | the three named traces fixed: `Play.stands`, `Play.do_kept`; its class not fixed (H1) | `replay.py` on same text, `$n.session` beside `see s2`, and `e`: RED, `root a lost`, all three. The same writes merged: `ok` |
| G2 | fixed: `Play.do_merge` | `--tree` with a driver that raises, `says` `["CONFLICT"]` and `[""]`: `RED step 3 (merge): a traceback: RuntimeError: probe`, both. On f8809cc8: `ok`, both |
| G3 | fixed: seven rows | the seven mutants: `outcome: killed`, seven of seven, `controls` by the `TypeError` it guards against. The merge's traceback check and "a refused merge changed the list" survive the whole file, as section 12 says |
| G4 | fixed: one line, 830, `5.6 to 6.6 s` | `grep -c .`: 830. My three runs of the 43 tests: 6.02, 6.63, 6.64 s, so the row's figure stands for this commit |

- shipped traces: ten `ok`, exit 0; `--joint` exit 0. On the tools of 9721dfb3 `nowait`, `nosession`, `nomark` are RED at steps 3, 4, 7 (and four more, H3). With the lock or tag out: `ids-nolock`, `adds-notes`, `hold-nolock`, `life-nolock`, `notag` RED
- beyond the fixes: no logic the verdict did not ask for; two side effects of the session match, H2 and H3
- class completeness: every kind of write walked, table under H1
- Q1, Q2 fit and silent points: H1, H2
- Q3 seams: names of S2 and S4 untouched
- Q4 class completeness: H1
- Q5 tests: no duplicate row; the missing rows are in the block
- Q6 duplication and consistency: none found: `stands` is the only reader of written entries in `replay.py`
- Q7 code quality: none found: no function over 20 lines in the diff
- Q8 hygiene: no package file
- Q9 ratchet raises: none
- Q10 architecture, VARIETY: no factory axis touched, no AR-n touched
- Q11: no role judgment moves into code
- Q12 one road: every trace takes the same checks; no language or project name
- factory node: not applicable, a forge tool
- otherwise: a second write that fits the first one's entry; a session given by reference; tools whose entries carry no session: H1, H2, H3
- probe: ten mutants by `mutate_once.py --root` on a clean clone (more than three because the dispatch names nine): eight killed (the seven and the session match), two `invalid` because the tool wants one test name. Those two were rerun over the whole test file by a script with byte restore and sha256: survived

## Findings

**H1, blocking: a lost write still counts as standing. `replay.py::Play.stands`, `::do_kept`.** The code asks for each write alone whether some entry fits it. It never asks whether two writes lean on the same entry, and it accepts entries the call did not write. Each trace loads and prints `ok` on 75b6599d with one write lost:

| trace | why it is green |
|---|---|
| `--off lock`; at once: s1 adds `one`, s1 adds `two`; `kept a from [a]` | both got one id, one record is left; an `add` is found by id alone |
| `--off tag`; a: s1 adds `one`; b: s2 adds `two`; no merge; `kept a from [b]` | the same: a's own record is taken for b's |
| b: s2 takes with `s2`, merged; then s2 notes `$n.session` (= `s2`) | the note is found in the take's entry: a note names no state, and the count keeps take and note apart |
| b: s2 notes `s2`, takes, merged; then releases with `$n.session` | a note on an open record also has `to` `open` |
| b: s2 notes `s2` while holding, merged; then takes again with `$n.session` | the same with `in_work` |
| b: s2 adds r, merged; then s2 notes `number by s2` on r | `worklist.py` wrote that entry itself, with s2's session |

A seventh of the same kind: a take-over with `s3 (b`, merged, hides a later one with `$n.session` (= `s3`), since its entry also begins `take-over: s3 (`.

Lost and correctly RED: take, release, note, take-over, add, prepare, dispatch, reject, each alone; the same note twice with one merged; a note on a lost add; two sessions' adds, or one session's two notes, with the lock out. Journal lines have no such door: the whole printed line is compared.

Fix: treat an entry as one place that can hold one write. Collect for each write the places that fit it; writes that can stand only inside one set of places need as many places. An added record must also hold its text, and an entry with a `field` key is the tool's own.

**What stays green after the fix, one case I know of.** One session writes the same text twice on one record in different seconds, and one merge both drops the first entry and doubles the second. I built such a merge: `ok` before and after the fix. It takes two faults that cancel out in one merge and a trace with a repeated text. I leave it out of the block: closing it (comparing with the writer's own root) cost eight more lines and left three checks no test holds. The section 12 text below says so; the choice is the Architect's.

**H2, same round. `replay.py::place_problems`, `Play.written`.** A session given by reference (`"session": "$n.session"`) loads. The log keeps the unresolved text, so the new session match never fits: a merged note is RED on 75b6599d and was `ok` on f8809cc8. It also slips past the rule that a session writes in one root. No shipped trace does it. Fix: refuse it at load.

**H3, same round, text only.** On tools whose entries carry no session, `kept` now calls every take, release, note and take-over lost. On 9721dfb3 `adds-notes`, `crisscross`, `hold-nolock` and `take-note` are RED too; the replayer of f8809cc8 gave `ok`. The red is defensible, since the session in the entry is itself a protection, but the word `lost` misleads and section 12 does not say it.

## Replacement texts

Section 12, in place of the bullet "The identity of a write": `**The identity of a write** (4.5, G1, H1): at run time an entry fits a take, release or note when it holds its session, exactly its text and, for a take or release, its state; a take-over, when it holds its session and begins "take-over: <text> ("; an entry with a "field" key is the tool's own and fits none. A record fits an add when it holds its id and its text. One entry, record or journal line is one write: writes that fit only the same places need as many places, else kept is red and names them all. A session is written out, never a reference (H2). On tools whose entries carry no session (before the fixes, 9721dfb3) kept is red for every such write (H3). Not seen: one merge that drops one of two entries with the same session and text and doubles the other.`

Section 12, to add in "Checks the tests hold", after `of a wrong type`: `; after the third (t-11143NVY): a take that hides a note, a tool's own entry that hides a note, two adds of one id, and a session by reference`

Section 12, the heading: `Amended after the code reviews t-11141NVY, t-11142NVY and t-11143NVY (all blockers, cause: this spec)`

`forge/mechanisms.json`, row `forge/tools/replay.py`, in `cost`: `830` becomes `833`; `5.6 to 6.6 s on 4 cores in the cloud session (review t-11142NVY)` becomes `6.4 to 7.7 s on 4 cores in the cloud session (review t-11143NVY)`: 47 tests, six runs.

Fix block for H1 and H2, applies to 75b6599d with `git apply`:

```diff
diff --git a/forge/tests/test_writers_model.py b/forge/tests/test_writers_model.py
index 3cc062ed..eedfa67b 100644
--- a/forge/tests/test_writers_model.py
+++ b/forge/tests/test_writers_model.py
@@ -47,10 +47,20 @@ WRONG = [
                            call("note", "s2", root="b", text="$n.session", exit=0),
                            {"do": "merge", "root": "a", "from": "$n.commit", "bases": 1, "exit": 0},
                            {"do": "kept", "root": "a", "from": ["b"]}], "step 4 "),
+    ("take-hides-note", [call("take", "s2", root="b", text="s2", exit=0, **{"as": "n"}),
+                         {"do": "merge", "root": "a", "from": "$n.commit", "bases": 1, "exit": 0},
+                         call("note", "s2", root="b", text="$n.session", exit=0), {"do": "kept", "root": "a", "from": ["b"]}], "step 4 "),
+    ("tool-entry-hides-note", [call("add", "s2", root="b", exit=0, **{"as": "r"}),
+                               {"do": "merge", "root": "a", "from": "$r.commit", "bases": 1, "exit": 0},
+                               call("note", "s2", root="b", text="number by s2", id="$r.id", exit=0),
+                               {"do": "kept", "root": "a", "from": ["b"]}], "step 4 "),
+    ("add-of-one-id", [call("add", "s1", exit=0), call("add", "s2", root="b", exit=0),
+                       {"do": "kept", "root": "a", "from": ["b"]}], "step 3 "),
     ("held-already", [call("note", "s1", exit=0), {"do": "merge", "root": "a", "from": "b", "bases": 1, "exit": 0}], "step 2 "),
     ("nothing-to-keep", [call("note", "s1", exit=0), {"do": "kept", "root": "a", "from": ["b"]}], "step 2 "),
     ("no-line-to-read", [{"do": "read_order", "root": "a", "task": "t-8"}], "step 1 "),
 ]
+WRONG_OFF = {"add-of-one-id": "tag"}  # adds of two sessions meet in one id only with the tag out
 
 
 def loaded(path):
@@ -68,7 +78,7 @@ def played(tmp_path_factory):
     for name, steps, _ in WRONG:
         path = folder / (name + ".json")
         path.write_text(json.dumps(made(name, steps)), encoding="utf-8")
-        jobs.append((loaded(path), "none"))
+        jobs.append((loaded(path), WRONG_OFF.get(name, "none")))
     return {(name, off): (verdict, text) for (name, verdict, text), (_, off) in zip(replay.replay_all(jobs, 4), jobs)}
 
 
@@ -87,7 +97,7 @@ def test_a_missing_protection_shows(played, name, off, step):
 
 @pytest.mark.parametrize("name,steps,red", WRONG)
 def test_red_names_the_step(played, name, steps, red):
-    verdict, text = played[name, "none"]
+    verdict, text = played[name, WRONG_OFF.get(name, "none")]
     assert verdict == "RED" and text.startswith(red), text
 
 
@@ -102,6 +112,7 @@ TAKE = call("take", "s1", exit=0)
     (["a"], [call("take", "s1")], "exit"),
     (["a"], [dict(TAKE, id="$x.id")], "$x.id"),
     (["a", "b"], [TAKE, dict(TAKE, root="b")], "session s1"),
+    (["a"], [call("take", "s1", exit=0, **{"as": "n"}), call("note", "$n.session", exit=0)], "is a reference"),
     (["a", "b"], [{"do": "merge", "root": "a", "from": "b", "bases": 3, "exit": 0}], "`bases` 3"),
     (["a", "b"], [{"do": "merge", "root": "a", "from": "b", "bases": 1, "exit": 1}], "`says`"),
     (["a"], [TAKE, call("note", "s1", text="s1", exit=0), {"do": "kept", "root": "a", "from": ["a"]}], "inside another"),
diff --git a/forge/tools/replay.py b/forge/tools/replay.py
index 24bdac8c..3302310a 100644
--- a/forge/tools/replay.py
+++ b/forge/tools/replay.py
@@ -135,6 +135,8 @@ def place_problems(step, do, at, roots, sessions):
     if isinstance(session, str):
         if session == "s0":
             out.append("%s: session s0 is the template's" % at)
+        if REF.search(session):
+            out.append("%s: session %s is a reference: a session is written out" % (at, session))
         if sessions.setdefault(session, step.get("root")) != step.get("root"):
             out.append("%s: session %s stands in two roots" % (at, session))
     return out
@@ -615,28 +617,29 @@ class Play:
         if count != step["count"]:
             raise Red("%d entries hold %s, expected %d" % (count, json.dumps(match), step["count"]))
 
-    def stands(self, root, row):
-        """How many times what a call wrote stands in the raw files of a root."""
+    def places(self, root, row):
+        """The places in the raw files of a root that can be what a call wrote: a set."""
         if "line" in row:
-            path = os.path.join(self.roots[root], "logs", "journal", row["session"] + ".jsonl")
-            return self.journal(root, row["session"] + ".jsonl").count(row["line"]) if os.path.exists(path) else 0
+            name = row["session"] + ".jsonl"
+            lines = self.journal(root, name) if os.path.exists(os.path.join(self.roots[root], "logs", "journal", name)) else []
+            return {(name, n) for n, line in enumerate(lines) if line == row["line"]}
         found = [r for r in self.records(root) if r["id"] == row["id"]]
-        if row["do"] == "add" or not found:
-            return len(found)
+        if row["do"] == "add":
+            return {(row["id"], "record") for r in found if r["text"] == row["text"]}
         to = {"take": "in_work", "release": "open"}.get(row["do"])
-        if row["do"] == "take_over":  # worklist.py writes `take-over: <reason> (<from> -> <to>)`
-            wrote = [h for h in found[0].get("history", []) if h.get("note", "").startswith("take-over: %s (" % row["text"])]
-        else:
-            wrote = [h for h in found[0].get("history", []) if h.get("note") == row["text"]]
-        return sum(h.get("session") == row["session"] and (to is None or h.get("to") == to) for h in wrote)
+        begins = "take-over: %s (" % row["text"]  # worklist.py writes `take-over: <reason> (<from> -> <to>)`
+        return {(row["id"], n) for r in found for n, h in enumerate(r.get("history", []))
+                if h.get("session") == row["session"] and "field" not in h and (to is None or h.get("to") == to)
+                and (h.get("note", "").startswith(begins) if row["do"] == "take_over" else h.get("note") == row["text"])}
 
     def do_kept(self, step):
         rows = [r for r in self.log if r["root"] in step["from"]]
         if not rows:
             raise Red("no call wrote in %s: nothing to keep" % ", ".join(step["from"]))
-        key = [(r["id"], r["do"], r["session"], r["text"], r.get("line")) for r in rows]
+        at = [self.places(step["root"], r) for r in rows]
+        # one place is one write: the writes that can stand only within the places of a write need as many places
         lost = ["%s %s %r of root %s" % (r["do"], r["id"], r["text"], r["root"])
-                for r, k in zip(rows, key) if self.stands(step["root"], r) < key.count(k)]
+                for r, mine in zip(rows, at) if not mine or len(mine) < sum(bool(x) and x <= mine for x in at)]
         if lost:
             raise Red("root %s lost: %s" % (step["root"], "; ".join(lost)))
 
```

replacement texts: H1 to H3 re-read; not re-read: none. The block was run on a copy of 75b6599d:
- 47 tests passed, six runs; ten shipped traces `ok`; `--joint` exit 0; `nowait`, `nosession`, `nomark` RED on 9721dfb3 at the same steps
- the seven traces of H1 RED; the other lost writes above still RED
- still `ok` when merged: every kind of write in one trace, equal texts of two sessions, text by reference, a take and a note with one text, take-overs with one prefix, a note equal to the tool's own entry, one note twice, texts with outer spaces; two adds of one session with the lock on
- the raising driver RED twice; the session by reference refused at load
- mutants of the new lines, whole test file, byte restore: the count of places, the `field` test, the text of an add, the session match, the refusal of a reference: killed, five of five

## Trail

Read: the fix diff; review t-11142NVY; `mech-B3.txt`; section 12 and parts of sections 4 to 6 of the spec; `replay.py` from its constants to the joint file's symbol check; the test file whole; the ten traces; in `worklist.py` `hist`, `change_field`, `new_record`, `take_over`, `set_state`, `cmd_set` and the merge functions; `journal.py::tag_of`, `::next_id`.

Run, all on copies in the scratch folder `t-11143NVY-1`, Python from `/root/.forge-venv312/bin`:
- `replay.py` of f8809cc8, 75b6599d and the fixed copy on 37 hand-made traces, in part with `--off lock`, `--off tag` or `--tree`, and on the ten shipped ones
- `pytest forge/tests/test_writers_model.py`: three runs on 75b6599d, six on the fixed copy
- `mutate_once.py --root <clone> --target forge/tools/replay.py ... --test forge/tests/test_writers_model.py::<test>`, ten times

One command was refused by the hook `foreign_write.py` (a `git checkout` in my own scratch clone, read as the main checkout). None of it ran; I used `git archive` instead. No CI run of 75b6599d was read. `/tmp` has no new name, and `git status --porcelain` of the builder's tree prints nothing.
