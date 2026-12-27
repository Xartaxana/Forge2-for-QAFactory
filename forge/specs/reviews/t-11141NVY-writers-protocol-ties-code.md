# Review t-11141NVY: the ties of the writers-protocol model: joint file, replayer, traces, tests, mechanism rows (L-677NVY)

Reviewed: commit 0ee620fb on `w/t-11140NVY`, diff dfc0b14e..0ee620fb (15 paths), against `forge/specs/20261226-writers-protocol-spec-ties.md`. Mechanical layer: `mech-B.txt`.

## Verdict

- `forge/tests/test_writers_model.py`: blocker -- `test_a_missing_protection_shows[hold-nolock]` fails about 1 run in 15 on correct code, idle or loaded (F1)
- `forge/tools/replay.py`: blocker -- `kept` can miss a lost write and be green (F2); five more kinds of step are green with nothing driven (F3)
- ten traces: fit -- each equals its step list and table row in the spec's section 5
- `forge/models/writers/joint.json`: fit_with_fixes -- all names exist; three rows are wrong or short in meaning (F6)
- `forge/mechanisms.json`: fit_with_fixes -- no empty or false field, no `<SLOT`; one count changes with the fix (F7)
- `forge/tools/size_ratchet.py`: fit -- one pattern, last member of `MECH`, same slash count as the joint file
- overall: blocker -- 2 blocking (F1, F2), 5 for the same round (F3 to F7); failure_class: spec (F1: section 5 foresees the traceback for `adds-notes` only; F2: section 4.5 says "the text in its note"; the builder followed both)
- class completeness: siblings of F1 walked: all five protection-off replays, 60 times each; of F2 and F3: every step kind with an empty, absent or weak expectation
- Q1 fit to the spec: sections 2 to 7 built as written, but for the joint file's traceback (F5)
- Q2 silent points: the builder's four choices go the safe way (red or exit 2)
- Q3 seams: names of S2 and S4 kept; `size_ratchet.py` touched by one added member
- Q4 class completeness: as above
- Q5 tests: 105 nonblank test lines against 801 code lines: fits; tables as forge/TESTING.md lists them; no expected value copied from output; F1, F4
- Q6 duplication and consistency: none to merge: grep `ast.parse`, `INVARIANT`, `def git` over forge/tools, forge/hooks, measure/tools; `dispatch.py` and `ratchets.py` parse for other answers; `worklist.py::git` takes no environment, and the spec forbids importing a tool at module level
- Q7 code quality: none found: longest function under 36 lines, no dead function. Size below
- Q8 hygiene: no package file; no CR in `replay.py` or the test
- Q9 ratchet raises: none in `forge/budgets.json`; `MECH` gains `forge/models/*/joint.json` (seams S4)
- Q10 architecture, VARIETY: no factory axis touched; an unknown `do`, `how`, `off` is refused with the known words
- Q11: no role judgment moves into code
- Q12 one road: every trace takes one road, its steps are data; no language or project name
- factory node: not applicable, a forge tool
- otherwise: `do` "steal", odd types at every place of every trace (7,984 variants, no traceback); a driver that crashes; a renamed tool name; a call that hangs; no git; an absent tree. Open doors: F2, F3, F5
- I1 judged by exit codes and raw files: holds
- I2 tools of `--tree`: holds, in calls and driver
- I3 nothing green that was not driven: broken by F2, F3
- I4 this repository untouched, nothing left: holds; one half unseen by the tests (F4)
- I5 no second list: holds
- probe: mutants on a scratch clone, 17 by `mutate_once.py --root`, 3 by hand on the old tools; more than three because the dispatch asks one per invariant; table in the trail

## Findings

**F1, blocking. `test_writers_model.py::UNPROTECTED`, row `hold-nolock`.** With the lock off, two takes can meet on the one `worklist.yaml.tmp`. Then `os.replace` fails in one call and the text begins `step 1.2 (take): a traceback: FileNotFoundError`, not `step 1 `. Measured: 4 of 60 replays idle, 4 of 60 with four CPU burners; the test file itself failed once in my first 11 runs (the fifth, under four burners). The replay is red as it must be; the test's prefix is wrong. In CI this is a red required job on innocent pull requests. `life-nolock`, `ids-nolock` and `notag` gave one text in 60 of 60. Fix: accept `step 1 ` and `step 1.`.

**F2, blocking by the dispatch's edge "a loss not counted". `replay.py::Play.stands`.** A write is found by its text inside any note. Input: root b notes `free`, root a notes `free in a`, no merge, then `kept a from=["a","b"]`. Output: `ok`; b's note is not in a. Control: with the text `alone` the same trace is RED, `root a lost`. A take with no text is hidden the same way. The ten shipped traces have no such texts, so their verdicts stand; a counterexample written by hand would not be safe. Fix: refuse such a trace at load.

**F3, same round. Steps green with nothing driven.** Each printed `ok`:
- a `merge` with `exit` 1 and no `says`, on a tree whose driver raises an exception: a crash passes as a refusal
- `kept` from a root where no call wrote
- `together` with `ok_min` 0 and every call refused
- a `merge` of a commit the root holds already
- `distinct` of nothing; `record` with empty `holds` (`entries` with an empty `match` is its sibling, read, not run)

Fix: four refusals at load, two reds at run time.

**F4, same round. Checks no test holds.** With each of these switched off the suite stays green, apart from F1's chance failure: `landed`, the base count, `record`, `entries`, `kept`, `read_order`, `says`, `lacks`, the run's own `TMPDIR`. The last left lock files in `/tmp`. The code is right today; a later edit could blind it unseen. Fix: seven rows in `WRONG`, one line for `landed`, one `setenv`. Two more survivors stay: the traceback check (the group count catches the same runs) and "the refused merge changed the list" (no real tool state gives it). `read_order` is held only for "no line found", not for its sort: the fixed tools cannot write in the wrong order.

**F5, same round. `replay.py::joint_controls`.** An invariant row with `"controls": [{}]` ends in `TypeError: unhashable type: 'dict'`; section 2.3 asks a problem text. Fix: a type check in `row_problems`.

**F6, same round. `joint.json`, meaning.** The spec's tables are the source, so the Lead rules:
- `PrepareAgain` checks `HeldByOther` in the model; the code is `dispatch.py::clash_of`, missing from `code`. Add it.
- `MergeRefused` also refuses a lost entry and a lost id (`Refused` in `Worklist.tla`); add `worklist.py::merge_appended` and `::merge_records`.
- `UniqueIds` is about task ids; `test_worklist.py::test_add_issues_tagged_id_and_needs_a_session` drives list ids only. Remove it from the row.

**F7, same round. `forge/mechanisms.json`, row `forge/tools/replay.py`.** `801 nonblank lines` becomes `825` with the fix block (`grep -c .`). The `cost` says the time is not measured on Actions: add it with the `ci:tlc` number.

**Time under load, no change asked now.** Idle 5.6 to 5.7 s. Four burners on 4 cores: 8.0 and 8.4 s; eight: 9.6 and 10.9 s; sixteen: 17.4 s; thirty-two: 32 and 35 s. No replay failed or went `not judged` in any, F1 aside. The `tests` job runs `-n auto`, so its load is near the first case (estimate, not verified). If Actions shows over 10 s, use the spec's own order of cuts (section 6, Time).

**Size, 801 lines against 380 to 450: the estimate was wrong, not the code.** Nonblank lines: head and tables 75, load 118, child 54, worlds and judging 358, joint file 155, command line 41. Each part answers an ordered check. Nothing is dead or doubled. The only thing I would call optional is the class `at_call` (about 12 lines), and removing it saves little.

## Fix block (F1 to F5), applies to 0ee620fb with `git apply`

```diff
diff --git a/forge/tests/test_writers_model.py b/forge/tests/test_writers_model.py
index 33ccc994..f2089036 100644
--- a/forge/tests/test_writers_model.py
+++ b/forge/tests/test_writers_model.py
@@ -16,7 +16,7 @@ SPEC.loader.exec_module(replay)
 FOLDER = os.path.join(FORGE, "models", "writers", "traces")
 NAMES = sorted(os.path.basename(p)[:-5] for p in glob.glob(os.path.join(FOLDER, "*.json")))
 # expected from: section 5 of forge/specs/20261226-writers-protocol-spec-ties.md, the column "without the protection"
-UNPROTECTED = [("hold-nolock", "lock", "step 1 "), ("life-nolock", "lock", "step 1 "), ("notag", "tag", "step 3 ")]
+UNPROTECTED = [("hold-nolock", "lock", "step 1"), ("life-nolock", "lock", "step 1"), ("notag", "tag", "step 3")]
 
 
 def call(do, session, **more):
@@ -24,7 +24,7 @@ def call(do, session, **more):
 
 
 def made(name, steps):
-    return {"schema": "trace/1", "name": name, "says": "s", "off": "none", "roots": ["a"], "steps": steps}
+    return {"schema": "trace/1", "name": name, "says": "s", "off": "none", "roots": ["a", "b"], "steps": steps}
 
 
 # expected from: section 6 of the spec, row T4; a held record refuses every write that is no take-over (worklist.py, B14)
@@ -33,6 +33,15 @@ WRONG = [
     ("note-that-passes", [call("note", "s1", exit=2)], "step 1 "),
     ("all-refused", [call("take", "s1", exit=0), {"do": "together", "how": "at_once", "ok_min": 2,
                      "calls": [call("note", "s2"), call("note", "s3")]}], "step 2 (together): 0 calls exited 0, at least 2 expected"),
+    ("record-differs", [call("take", "s1", exit=0), {"do": "record", "root": "a", "holds": {"state": "open"}}], "step 2 "),
+    ("entry-missing", [call("take", "s1", exit=0), {"do": "entries", "root": "a", "match": {"to": "in_work"}, "count": 2}], "step 2 "),
+    ("word-forbidden", [call("take", "s1", exit=0), call("take", "s2", exit=2, lacks=["is held"])], "step 2 "),
+    ("word-absent", [call("take", "s1", exit=0), call("take", "s2", exit=2, says=["no such word"])], "step 2 "),
+    ("one-base-not-two", [call("note", "s1", exit=0), call("note", "s2", root="b", exit=0),
+                          {"do": "merge", "root": "a", "from": "b", "bases": 2, "exit": 0}], "step 3 "),
+    ("note-never-merged", [call("note", "s1", exit=0), call("note", "s2", root="b", exit=0),
+                           {"do": "kept", "root": "a", "from": ["a", "b"]}], "step 3 "),
+    ("no-line-to-read", [{"do": "read_order", "root": "a", "task": "t-8"}], "step 1 "),
 ]
 
 
@@ -64,7 +73,8 @@ def test_traces(played, name):
 @pytest.mark.parametrize("name,off,step", UNPROTECTED)
 def test_a_missing_protection_shows(played, name, off, step):
     verdict, text = played[name, off]
-    assert verdict == "RED" and text.startswith(step), text
+    # `step 1.2 (take): a traceback`: two unlocked saves met on the one temporary file (about 1 run in 15)
+    assert verdict == "RED" and text.startswith((step + " ", step + ".")), text
 
 
 @pytest.mark.parametrize("name,steps,red", WRONG)
@@ -85,6 +95,8 @@ TAKE = call("take", "s1", exit=0)
     (["a"], [dict(TAKE, id="$x.id")], "$x.id"),
     (["a", "b"], [TAKE, dict(TAKE, root="b")], "session s1"),
     (["a", "b"], [{"do": "merge", "root": "a", "from": "b", "bases": 3, "exit": 0}], "`bases` 3"),
+    (["a", "b"], [{"do": "merge", "root": "a", "from": "b", "bases": 1, "exit": 1}], "`says`"),
+    (["a"], [TAKE, call("note", "s1", text="s1", exit=0), {"do": "kept", "root": "a", "from": ["a"]}], "inside another"),
 ])
 def test_trace_problems(roots, steps, word):
     bad = replay.trace_problems(dict(made("t", steps), roots=roots), "t")
@@ -102,6 +114,8 @@ def test_refused_trace_runs_nothing(tmp_path, monkeypatch, capsys):
 
 def test_never_one_second_is_not_judged_and_leaves_nothing(tmp_path, monkeypatch, capsys):
     """expected from: section 4.3 (never landed is not judged) and 4.2 step 1 (the run's folder is removed)."""
+    assert replay.landed([5.1, 5.9]) and not any(replay.landed(m) for m in ([5.1, 6.0], [5.1, 5.97], [5.1, None]))
+    monkeypatch.setenv("TMPDIR", str(tmp_path))  # a call that drops the run's own folder leaves its lock file here
     monkeypatch.setattr(replay, "TRIES", 1)
     monkeypatch.setattr(replay, "landed", lambda marks: False)
     monkeypatch.setattr(replay.tempfile, "tempdir", str(tmp_path))
diff --git a/forge/tools/replay.py b/forge/tools/replay.py
index 0bdba8ee..5bb9550a 100644
--- a/forge/tools/replay.py
+++ b/forge/tools/replay.py
@@ -140,6 +140,26 @@ def place_problems(step, do, at, roots, sessions):
     return out
 
 
+def idle_problems(step, do, at):
+    """A step that would be green whatever the tools did."""
+    of, least = step.get("of"), step.get("ok_min")
+    rows = [(do == "distinct" and isinstance(of, list) and len(of) < 2, "`of` holds fewer than two texts"),
+            (do == "record" and step.get("holds") == {}, "`holds` is empty"),
+            (do == "entries" and step.get("match") == {}, "`match` is empty"),
+            (do == "together" and type(least) is int and least < 1, "`ok_min` is below 1"),
+            (do == "merge" and step.get("exit") == 1 and not step.get("says"), "`exit` 1 needs `says`: the words of the refusal")]
+    return ["%s: %s" % (at, text) for hit, text in rows if hit]
+
+
+def kept_problems(steps):
+    """`kept` finds a write by its text: a text that is absent, or inside another write's text, would hide a loss."""
+    if not any(step["do"] == "kept" for step in steps):
+        return []
+    calls = {(c["do"], c.get("text") or "") for s in steps for c in s.get("calls", [s]) if c["do"] in ("take", "release", "note", "take_over")}
+    return ["top: with `kept`, the text %s of %s is empty or stands inside another write's text" % (json.dumps(text), do)
+            for do, text in sorted(calls) if not text or any((do, text) != other and text in other[1] for other in calls)]
+
+
 def step_problems(step, at, roots, stored, sessions, inside=False):
     do = step.get("do") if isinstance(step, dict) else None
     if not isinstance(do, str) or do not in STEPS:
@@ -152,6 +172,7 @@ def step_problems(step, at, roots, stored, sessions, inside=False):
     out = key_problems({k: v for k, v in step.items() if k != "do"}, required, optional, at)
     out += type_problems(step, do, at) + place_problems(step, do, at, roots, sessions)
     out += ref_problems({k: v for k, v in step.items() if k not in ("calls", "refused")}, stored, at)
+    out += idle_problems(step, do, at)
     if do == "merge":
         out += ["%s: `%s` %s is not %d or %d" % (at, k, json.dumps(step[k]), *ok)
                 for k, ok in (("bases", (1, 2)), ("exit", (0, 1))) if k in step and step[k] not in ok]
@@ -208,7 +229,7 @@ def trace_problems(trace, name):
     stored, sessions = {"rec": ("id",)}, {}
     for n, step in enumerate(steps, 1):
         out += step_problems(step, "step %d" % n, roots, stored, sessions)
-    return out
+    return out or kept_problems(steps)
 
 
 def load_trace(path):
@@ -564,6 +585,8 @@ class Play:
         bases = len(self.git(root, "merge-base", "--all", "HEAD", commit, ok=(0, 1)).stdout.split())
         if bases != step["bases"]:
             raise Red("%d merge bases, expected %d" % (bases, step["bases"]))
+        if self.git(root, "merge-base", "--is-ancestor", commit, "HEAD", ok=(0, 1)).returncode == 0:
+            raise Red("%s holds the commit already: nothing to merge" % root)
         before = self.records(root)
         p = self.git(root, "merge", "-q", "--no-edit", commit, ok=None)
         out = p.stdout + p.stderr
@@ -604,6 +627,8 @@ class Play:
 
     def do_kept(self, step):
         rows = [r for r in self.log if r["root"] in step["from"]]
+        if not rows:
+            raise Red("no call wrote in %s: nothing to keep" % ", ".join(step["from"]))
         key = [(r["id"], r["do"], r["text"], r.get("line")) for r in rows]
         lost = ["%s %s %r of root %s" % (r["do"], r["id"], r["text"], r["root"])
                 for r, k in zip(rows, key) if self.stands(step["root"], r) < key.count(k)]
@@ -745,6 +770,9 @@ def row_problems(table, row, at, required, optional, seen):
     for k, v in row.items():
         if k in ROW_TYPES and (type(v) is not ROW_TYPES[k] or (type(v) is list and any(type(x) is not str for x in v))):
             out.append("%s: `%s` has the wrong type" % (at, k))
+    held = row.get("controls", "")
+    if table == "invariants" and not isinstance(held, str) and not (isinstance(held, list) and all(isinstance(x, str) for x in held)):
+        out.append("%s: `controls` has the wrong type" % at)
     if table == "controls" and ("trace" in row) == ("test" in row):
         out.append("%s: exactly one of `trace` and `test` (%s)" % (at, row.get("run")))
     name = tuple(str(row.get(k)) for k in ROW_ID[table])
```

replacement texts: F1 to F6 re-read and run on a copy: 35 tests passed; 20 runs in a row with no failure (before the row `word-absent` was added); ten traces `ok`; `--joint` exit 0; the three old-tool reds at steps 3, 4 and 7 as before; 7,984 odd traces with no traceback; every input of F2 and F3 now refused or red. not re-read: none. F7's number counted on the copy.

## Spot-checks

- Tools driven are those of `--tree`: a tree whose driver raises turned `take-note` RED at its merge; the old tools give the three expected reds.
- A renamed `save`, `now_ts`, `append_bytes` or `judge`: `not judged`, the name printed.
- State: with `GIT_DIR`, `GIT_WORK_TREE`, `GIT_INDEX_FILE` set to my clone and `FORGE_SESSION` set, three traces `ok`; configuration, refs and status of the clone, and stores and status of the builder's tree, are the same before and after.
- Leftovers: `/tmp` had no new name after 540 replays of the untouched code.
- A temporary folder inside a repository, an absent tree, no git: exit 2 or `not judged`, no traceback. A hanging call, cap set to 3 s: `not judged`, exit 2, no child left.
- Backslashes: every line of `replay.py` that holds one was read with the Read tool; all are right. The traces, the joint file and the test hold none.

## Trail

Read whole: the spec, the seams, `replay.py`, `test_writers_model.py`, `joint.json`, the ten traces, `Journal.tla`, `Worklist.tla`, `runs.json`, forge/TESTING.md, the diff of `mechanisms.json` and `size_ratchet.py`. In part: `mech-B.txt` (last 60 lines), `worklist.py` (lock, save, merge functions), `journal.py`, `dispatch.py::prepared`, `words.py` (driver), `mutate_once.py`, eight of the tests the joint file names, review t-11137NVY.

| mutant of `replay.py` | invariant | result, suite as delivered |
|---|---|---|
| child loads the tools beside `replay.py` (old tools) | I2 | seen: `nowait` and `nosession` turn `ok` |
| template copied from this checkout, not `--tree` (old tools) | I2 | not seen: the same three reds, since the old key list is still used; the crashing-driver tree is the witness instead |
| no driver configuration; outer driver only | I5 | killed; killed (`nomark`) |
| exit, `ok`, `ok_min` not compared | I3 | killed, each |
| run's folder not removed | I4 | killed |
| caller's `TMPDIR` kept | I4 | survived (F4) |
| `kept` never red | I1, I3 | survived; its one kill was F1's failure |
| base count, `record`, `entries`, `read_order`, `lacks`, refused-merge comparison off | I3 | survived, each |
| `landed` always true; traceback check off | I3 | survived; their one kill was F1's failure |
| `says` off | I3 | invalid (F1 hit the control run); survived with the first fix block, killed by the row `word-absent` |

With the fix block, run by a script on the clone with byte restore and a hash check, not by `mutate_once.py`: it needs a commit, and the hook `foreign_write` refused mine. Killed: `landed`, base count, `kept`, `record`, `entries`, `read_order`, `says`, `lacks`, `TMPDIR`. Survived: the two named in F4.

No CI run read: GitHub has no commit 0ee620fb (`gh api .../check-runs`, 422), so the branch is not pushed.

After the runs: worktree `before-c` removed; three `replay-*` folders and 70 lock files my mutants left in `/tmp` removed; `git status --porcelain` of the builder's tree prints nothing, HEAD 0ee620fb.
