# Review t-11142NVY: the fix round of the writers-protocol ties (L-677NVY)

Reviewed: commit f8809cc8 on `w/t-11140NVY`, diff 0ee620fb..f8809cc8 (4 files), against the seven findings of review t-11141NVY and section 12 of `forge/specs/20261226-writers-protocol-spec-ties.md`. Mechanical layer: `mech-B2.txt`. What the first verdict called fit was not reviewed again.

## Verdict

- `forge/tools/replay.py`: blocker -- all the asked changes stand, but `kept` still misses a lost write when two writes have the same text (G1), and a crashed driver still passes for a refusal (G2)
- `forge/tests/test_writers_model.py`: fit_with_fixes -- F1 is closed; seven of the new checks have no test (G3)
- `forge/models/writers/joint.json`: fit
- `forge/mechanisms.json`: fit_with_fixes -- the two rows are as asked; one time is stale and one count moves with the fix (G4)
- section 12 of the spec: fit_with_fixes -- two sentences say more than is true (G2, G3)
- overall: blocker -- 1 blocking (G1), 3 for the same round (G2 to G4); failure_class: spec (the first verdict's fix block, which section 12 repeats, was too narrow; the builder applied it exactly). A ready, tested fix block is below.

| finding | state | command and output |
|---|---|---|
| F1 | fixed: `UNPROTECTED`, `test_a_missing_protection_shows` | `pytest forge/tests/test_writers_model.py`: 24 of 24 idle, 24 of 24 under four CPU burners. `replay.py --off lock hold-nolock.json life-nolock.json`: RED 100 of 100 each (60 idle, 40 loaded); `hold-nolock` took the traceback form 10 times |
| F2 | fixed as asked, class still open (G1): `kept_problems` | `free` beside `free in a`, a take with no text, and the same inside a group: exit 2, `is empty or stands inside another write's text`. The ten shipped traces: `ok`, exit 0 |
| F3 | fixed as asked, crash still open (G2): `idle_problems`, `do_merge`, `do_kept` | five idle steps: exit 2 each. `a holds the commit already: nothing to merge`: RED. `no call wrote in b: nothing to keep`: RED |
| F4 | fixed | `mutate_once.py`: `landed`, base count, `kept`, `record`, `entries`, `read_order`, `says`, `lacks`, `TMPDIR`: `outcome: killed`, nine of nine, each by an assertion |
| F5 | fixed: `row_problems` | eleven values of `controls`, `[{}]`, null, 5 and `[["a"]]` among them: a problem text each. 160 odd joint files: no traceback |
| F6 | fixed | the three rows read as ruled; `replay.py --joint`: no output, exit 0 |
| F7 | fixed | both rows one line, no empty field; `grep -c .` gives 825; `gh run view 52029988972`: `tlc in 50s` |

- beyond the fixes: nothing. The code and test changes equal the fix block (mechanical layer), and I read the four files' diff whole. The `cost` text of the replay row was reworded, as F7 needs
- class completeness: siblings of F2 walked: equal text, text by reference, text the tools write themselves, empty text, a text inside a group; of F3: each kind of weak expectation, and a crash with empty, common and exact words; of F5: ten odd values at every key of the first row of each table
- Q1, Q2 fit and silent points: G1, G2
- Q3 seams: names of S2 and S4 untouched
- Q4 class completeness: G1, G2
- Q5 tests: G3; rows are small, in the two tables that exist; no duplicate row
- Q6 duplication and consistency: none found: `idle_problems` and `kept_problems` read against the other `*_problems` functions of the file, no shared rule
- Q7 code quality: none found: both new functions are under 15 lines
- Q8 hygiene: no package file
- Q9 ratchet raises: none
- Q10 architecture, VARIETY: no factory axis touched; an idle trace is refused with its reason
- Q11: no role judgment moves into code
- Q12 one road: every trace takes the same checks; no language or project name
- factory node: not applicable, a forge tool
- otherwise: equal texts, a crashing driver, odd types; doors open: G1, G2
- probe: 18 mutants by `mutate_once.py --root` on a scratch clone, tree clean before and after; more than three because the dispatch names nine and G3 needs the rest

## Findings

**G1, blocking: the same edge as F2, "a loss not counted". `replay.py::Play.stands` and `::do_kept`.** A write is still looked up by text alone, not by who wrote it. Three traces load and print `ok` though b's note never reached a:
- a notes `free`, b notes `free`, no merge, `kept a from ["b"]`: a's own note is counted as b's. `kept_problems` compares a set, so two equal texts look like one
- b notes `$z.session` (which becomes `s2`), a notes `see s2`: the load check sees the text before it is resolved
- b notes `e`: it stands inside `number by s0`, which `worklist.py` wrote itself

Control: the text `alone` is RED, `root a lost`. The ten shipped traces use distinct texts, so their verdicts stand. Fix: a history entry names its session, so match the session and the whole note, and count by session too.

**G2, same round. `replay.py::Play.do_merge`.** Section 12 says a crash of the driver must not pass for a refusal. It still can. With a tree whose driver raises an exception, a merge with `exit` 1 and `says` `["CONFLICT"]` prints `ok`: git prints that word for a crash too. `[""]` also passes. The shipped `nomark` asks for `conflict:` and `$rec.id state`, words the driver itself prints, so it is safe. Fix: the traceback check every call already has, in the merge as well.

**G3, same round. New checks no test holds.** These mutants survive: the "holds already" red, the "no call wrote" red, the refusals of `distinct`, `holds`, `match` and `ok_min`, and the type check of `controls`. Section 12 says only two checks have no test, so it is wrong today. Fix: seven small rows. With the block below its sentence becomes true: the traceback check, now also in the merge, and "a refused merge changed the list" stay untested.

**G4, same round. `forge/mechanisms.json`, row `forge/tools/replay.py`.** `825` becomes `830` with the block. The `5.5 s` was measured on 26 tests, before this round; 43 tests take 5.6 to 6.6 s.

## Replacement texts

`forge/mechanisms.json`, start of the row's `cost`: `830 nonblank lines (read: grep -c . forge/tools/replay.py); forge/tests/test_writers_model.py, which replays the traces, each in temporary clones, took 5.6 to 6.6 s on 4 cores in the cloud session (review t-11142NVY); the CI tests job prints no time per file.`

Section 12, to add at the end of the bullet on `kept`: `At run time a take, release or note stands when an entry holds its session and exactly its text; a take-over, when an entry holds its session and begins "take-over: <text> (".`

Section 12, to add at the end of the first bullet: `A traceback in a merge's output is red whatever its says.`

Fix block for G1 to G3, applies to f8809cc8 with `git apply`:

```diff
diff --git a/forge/tests/test_writers_model.py b/forge/tests/test_writers_model.py
index f2089036..3cc062ed 100644
--- a/forge/tests/test_writers_model.py
+++ b/forge/tests/test_writers_model.py
@@ -41,6 +41,14 @@ WRONG = [
                           {"do": "merge", "root": "a", "from": "b", "bases": 2, "exit": 0}], "step 3 "),
     ("note-never-merged", [call("note", "s1", exit=0), call("note", "s2", root="b", exit=0),
                            {"do": "kept", "root": "a", "from": ["a", "b"]}], "step 3 "),
+    ("same-text-never-merged", [call("note", "s1", text="free", exit=0), call("note", "s2", root="b", text="free", exit=0),
+                                {"do": "kept", "root": "a", "from": ["b"]}], "step 3 "),
+    ("text-by-reference", [call("note", "s2", root="b", text="see s2", exit=0, **{"as": "n"}),
+                           call("note", "s2", root="b", text="$n.session", exit=0),
+                           {"do": "merge", "root": "a", "from": "$n.commit", "bases": 1, "exit": 0},
+                           {"do": "kept", "root": "a", "from": ["b"]}], "step 4 "),
+    ("held-already", [call("note", "s1", exit=0), {"do": "merge", "root": "a", "from": "b", "bases": 1, "exit": 0}], "step 2 "),
+    ("nothing-to-keep", [call("note", "s1", exit=0), {"do": "kept", "root": "a", "from": ["b"]}], "step 2 "),
     ("no-line-to-read", [{"do": "read_order", "root": "a", "task": "t-8"}], "step 1 "),
 ]
 
@@ -97,6 +105,10 @@ TAKE = call("take", "s1", exit=0)
     (["a", "b"], [{"do": "merge", "root": "a", "from": "b", "bases": 3, "exit": 0}], "`bases` 3"),
     (["a", "b"], [{"do": "merge", "root": "a", "from": "b", "bases": 1, "exit": 1}], "`says`"),
     (["a"], [TAKE, call("note", "s1", text="s1", exit=0), {"do": "kept", "root": "a", "from": ["a"]}], "inside another"),
+    (["a"], [{"do": "distinct", "of": ["x"]}], "`of`"),
+    (["a"], [{"do": "record", "root": "a", "holds": {}}], "`holds`"),
+    (["a"], [{"do": "entries", "root": "a", "match": {}, "count": 2}], "`match`"),
+    (["a"], [{"do": "together", "how": "at_once", "ok_min": 0, "calls": [call("note", "s1"), call("note", "s2")]}], "below 1"),
 ])
 def test_trace_problems(roots, steps, word):
     bad = replay.trace_problems(dict(made("t", steps), roots=roots), "t")
@@ -144,6 +156,7 @@ def test_joint_file():
         "Invented": dict(joint, invariants=invariants + [dict(last, invariant="Invented")]),
         "nosession": dict(joint, controls=controls[:-1]),
         "`controls` is": dict(joint, invariants=renamed(invariants, last, "controls", [])),
+        "wrong type": dict(joint, invariants=renamed(invariants, last, "controls", [{}])),
         "nowait.json": dict(joint, traces=traces[:-1]),
     }
     for name, faulty in faults.items():
diff --git a/forge/tools/replay.py b/forge/tools/replay.py
index 5bb9550a..24bdac8c 100644
--- a/forge/tools/replay.py
+++ b/forge/tools/replay.py
@@ -590,6 +590,7 @@ class Play:
         before = self.records(root)
         p = self.git(root, "merge", "-q", "--no-edit", commit, ok=None)
         out = p.stdout + p.stderr
+        no_traceback(out)  # a crashed driver is a conflict to git too
         self.judge_exit(step, p.returncode, out)
         if p.returncode:
             if self.records(root) != before:
@@ -623,13 +624,17 @@ class Play:
         if row["do"] == "add" or not found:
             return len(found)
         to = {"take": "in_work", "release": "open"}.get(row["do"])
-        return sum((row["text"] or "") in h.get("note", "") and (to is None or h.get("to") == to) for h in found[0].get("history", []))
+        if row["do"] == "take_over":  # worklist.py writes `take-over: <reason> (<from> -> <to>)`
+            wrote = [h for h in found[0].get("history", []) if h.get("note", "").startswith("take-over: %s (" % row["text"])]
+        else:
+            wrote = [h for h in found[0].get("history", []) if h.get("note") == row["text"]]
+        return sum(h.get("session") == row["session"] and (to is None or h.get("to") == to) for h in wrote)
 
     def do_kept(self, step):
         rows = [r for r in self.log if r["root"] in step["from"]]
         if not rows:
             raise Red("no call wrote in %s: nothing to keep" % ", ".join(step["from"]))
-        key = [(r["id"], r["do"], r["text"], r.get("line")) for r in rows]
+        key = [(r["id"], r["do"], r["session"], r["text"], r.get("line")) for r in rows]
         lost = ["%s %s %r of root %s" % (r["do"], r["id"], r["text"], r["root"])
                 for r, k in zip(rows, key) if self.stands(step["root"], r) < key.count(k)]
         if lost:
```

replacement texts: G1 to G4 re-read; not re-read: none. The code was run on a copy of f8809cc8:
- 43 tests passed, three runs in a row; the ten traces `ok`; `--joint` exit 0
- the three G1 traces RED; the crashing driver RED with `["CONFLICT"]` and with `[""]`; a merged note still `ok`; two equal texts with no merge still RED
- the tools of 9721dfb3 (before the fixes): `nowait`, `nosession`, `nomark` RED at steps 3, 4 and 7, as before; `ids-nolock` and `adds-notes` with the lock off RED
- mutants: the seven of G3 killed, though the `controls` one by the `TypeError` it guards against; the session match and the whole-note match killed; the traceback check in the merge survives (no real tool state gives a crash)

These mutants ran by a script with byte restore and a comparison, not by `mutate_once.py`, which needs a commit.

## Trail

Read: the fix diff, the first verdict, `mech-B2.txt`, section 12 and parts of sections 5 and 7 of the spec; `replay.py` but for its head and its last lines; the test file from its line 60 and its diff; `Refused` in `Worklist.tla` and `PrepareAgain` in `Journal.tla`, for F6; the build outputs `mech-B.txt` and `actions-tlc-52029988972.txt`, in part. The two output files the mechanism rows cite are on the Lead's branch, not on `w/t-11140NVY`; the paths become true at the merge.

Run, all on clones in the scratch folder `t-11142NVY-1`, Python from `/root/.forge-venv312/bin`:
- `replay.py` on 23 hand-made traces, on the ten shipped ones, and with `--tree` on a copy whose `worklist.py::driver` raises
- 9,430 odd traces through `trace_problems`: no traceback
- `mutate_once.py --root . --target forge/tools/replay.py --old .. --new .. --test forge/tests/test_writers_model.py::<test>`, 18 times: 11 killed, 7 survived (G3)

No CI run of f8809cc8 was read; run 52029988972 is of `claude/focused-cray-mn01j8`. My CPU burners are stopped, `/tmp` has no new name, and `git status --porcelain` of the builder's tree prints nothing.
