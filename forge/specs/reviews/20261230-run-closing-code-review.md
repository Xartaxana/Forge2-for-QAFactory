# Code review: the closing check of a measuring run (F10, N4), t-11732QAK

Reviewed: commit 6668a9711 on `w/t-11711QAK`, against `forge/specs/20261230-run-closing-check-draft.md` (r1, r2) and its plan review.

`measure/tools/run_closing.py: fit_with_fixes -- every check of the draft is there and the three folders give section 7 to the line; two inputs still pass green and should not (1, 2)`
`measure/tests/test_run_closing.py: fit_with_fixes -- two mutants survive in what the plan review called blocking; one more test (3)`
`measure/tools/arm.py, measure/mybooks/seeded/stage_cost.py: fit -- same return values, measured before and after`
`measure/mybooks/seeded/runbook.md: fit -- the three texts of section 9 as written`
`forge/project/mechanisms.json: fit_with_fixes -- the line count changes with the fixes (5)`

Overall: **fit_with_fixes**. Fixes 1 to 5 before the merge; none touches the design. One patch at the end holds 1 to 4; it applies to the branch as it stands and was run.

## Findings

1. **Fix before merge. `--free <letter>` with no such outcome is green** (`check_folders`, run_closing.py:242-252; the note at 308).
   Input: the whole hand-over of the tests plus `--free a`, and no `outcome-a` in the judge's folder -> `note: outcome-a: free, its questions were not compared`, `green`, exit 0. The same when `outcome-a` is a file. A free arm that never reached the judge is the hole F10 is about, and the note says it is there. The builder followed R17 as written: the draft was silent on this side. Fix: R17 both ways, in the patch.
   Draft, R17: add to the text "; or `outcome-<x>: named by --free, the judge's folder has none`", to the "when" "; a letter of `--free` with no such folder; with `--judge none` never".
2. **Fix before merge. A bare `K18:` is green** (`check_readme`, run_closing.py:255-268; `K19:` and `K25: <run>;` alike).
   Input: README line `K18:` with nothing after it -> exit 0. The draft counts "a zero said in words" as a line; a key with no words is an unsaid zero. Fix: `said()` in the patch.
   Draft, R18 and R19: after "begins with it" / "has no line" add "and says something after it".
3. **Fix before merge. Reds with no test row** (test_run_closing.py). The draft left R9, R15 to R17 to the code for want of room; the room was reckoned at 105 code lines and is there now (Q5, volume).
   - Need a row: **R15, R16, R17** (each the only guard of a lost reply or a forgotten story: plan findings 4 and 5), **a range** (`factory 1 to 2`; no test enters that branch of `numbers`), **`without` with no `gate` or `done` after it** and **a group with no text** (plan findings 1 and 7, both blocking there; both mutants survived, see Probe).
   - R9 comes free in the same world.
   - No row: the note of `--judged` (not a red), two dead ends at one stage (tried by hand, red), a range written backwards (tried, R4).
   Fix: one test, `test_a_lost_reply_or_outcome_is_named`, 16 nonblank lines, in the patch.
4. **Fix before merge. Size and tidiness** (Q7), in the patch:
   - `resume()` (run_closing.py:95-102) returns one thing and changes another; three lines inside `walk` say the same;
   - `check_table()` (215-219) only calls two functions; its caller does it;
   - `red` has two signatures, (rid, text) and (run, rid, text), tied by two lambdas; one is left;
   - `check_reply` (202-206) looks for a file named by the whole `none -- <why>` before it sees that this is a reason. Harmless here (a reason of 1000 characters tried on Windows); on Linux a name over 255 bytes would end in exit 2 (read, not run). Two lines change places.
5. **Fix before merge.** `forge/project/mechanisms.json`, row `measure/tools/run_closing.py`: `291 nonblank lines` -> `287 nonblank lines` (counted by `grep -c .` on the patched file).

replacement texts: 1 to 5 re-read; not re-read: none. The patch was run in a scratch clone: 6 tests green; 35 invented hand-overs give the same output as before but for the three of findings 1 and 2; the three commands of section 7 (with `--judged` on the two passes) print the same text, byte for byte. The new test on the old code is red only by the two lines of 1 and 2, so the other seven expected lines hold for the code as committed.

### 291 lines against an estimate of 105

The estimate was wrong, the tool is not padded. The draft asks for 19 reds, a strict table, a walk of 23 known kinds, three exits and a fixed print order; by place, about, in lines of the file: head and constants 28, reading the log 73, the table 50, the checks 125, the command and the order 70.
- Not asked by the draft: nothing found.
- Said twice: the form of `questions.md` stands in the docstring, in the text of R4 and in the runbook. The draft orders all three, for three readers. Keep.
- Can go with no red lost: finding 4, about 10 nonblank lines. With the 6 that findings 1 and 2 add: 287.
- Tried and taken back: the check that the two folders exist (282-284) and the separator branch of `table` (139-144). Without the first the operator gets the system's own message, and test 5 turns red; without the second a missing separator also throws away a good row.
To be much smaller the draft would have to give up checks; I propose none.

## The draft, section by section

- 2 Owns: fit -- the six files and no other; estimate off, see above.
- 3 The command: fit_with_fixes -- 1. Exits, print order, byte order mark, CRLF, doubled letter, run or path: as written.
- 4 The form: fit -- a second table, text under the table, a missing separator, a tail with a digit, a range backwards: each R4.
- 5 `stages.jsonl`: fit -- `handed`, `without` cut short, `carried` before and after, `stopped`, unknown kind, empty `open`: each as the table says.
- 6 The checks: fit_with_fixes -- 1 and 2; R1 to R19 each reached at least once, by the tests or by hand.
- 7 The three folders: fit -- 7, 7 and 2 reds, the seven count lines and the notes equal to the draft.
- 8 The row: fit_with_fixes -- 5.
- 9 The runbook: fit -- three places, ASCII, nothing moved.
- 10 Tests: fit_with_fixes -- 3; the five rows are there with the expected lists of the draft.

## The questions

- Q1 fit to the spec: fit -- a whole and right hand-over reaches exit 0, with `--free` for a real folder too.
- Q2 silent points: fit_with_fixes -- 1 and 2. A bare `none` counts as "no reply given" and is R7: the safe way.
- Q3 seams: fit -- `log_rows` is one extracted function; `stage_logs` and `request_rows` hash the same before and after on six real runs and on a torn file (a byte cut inside a character, CRLF, a list in place of a row).
- Q4 class: fit_with_fixes -- see class completeness.
- Q5 tests: fit_with_fixes -- 3. In words: the builder's check would have shown R1 to R8, R10 to R14, R18 and R19 failing, for the expected lists are compared whole; it would not have shown R9, R15, R16, R17, a range, a cut `without` or an empty group failing. Expected values come from the draft, none from the code. No duplicate row; the file runs in under 1 s.
- Q5 volume: fit -- the branch adds 162 test lines over origin/main against 400 code lines (`git diff --numstat`, all lines, the merge base e465e9067); with the patch 180 against 394.
- Q6 duplication and consistency: none found: grepped `stages.jsonl`, `errors="replace").split`, `questions.md` over the Python files of `measure`; the hits `arm.py` and `stage_cost.py` are the control. See Siblings.
- Q7 code quality: fit_with_fixes -- 4. No function over 60 lines or 3 levels; the longest, `walk`, is 32 and becomes 34.
- Q8 line ends: fit -- all six files LF in the index and on disk, as before.
- Q9 ratchets: not judged -- the branch has no pull request and is not pushed, so no CI run exists. Needed before the merge: a draft pull request. The diff itself raises no row of a budget file.
- Q10 architecture and VARIETY: fit -- a hand tool of the bench; it stops no stage; an unknown kind is a red the operator reads.
- Q11 judgment in code: fit -- it compares numbers, files and lines; the README's list of answers stays with a person.
- Q12 one road: fit -- a story and a plain request go one way; only R19 asks for `flow`, by the owner's calibration row.
- `docs: none`: fit -- a tool of the bench, no product page tells of it.

class completeness: surface = "a thing named by the operator or the log that is not there, or is empty". Walked: log (empty, torn, no stop, empty `open`), table (empty, no separator, doubled, foreign text), reply (missing, empty, a folder, shared, not UTF-8), judge's side (no folder, no file, no group, empty group, all rows quiet, unnamed outcome, **named and absent**), README (missing, empty, **a key with no words**). Bold: findings 1 and 2. A log with no `start` row makes no R19; the factory writes `start` first and a torn first line is R2, so no finding.

Siblings, the other readers of `stages.jsonl`: `stage_cost.py` now uses `log_rows`; `trap_scan.py` copies the file; `ao3-wrapper/outcomes.py` holds its name in a list; `critic-signs/make_run.py` reads a log it has just made and should fail aloud on a bad line; `planonly.py`, `request_times.py`, `brief_cost.py` stand under `measure/runs` and belong to past runs. None needs a change.

## Spot-checks

- The builder's claim on `test_arm_prepare.py`: **confirmed**. The same three tests are red on b813abd1d (a clean clone) and on 6668a9711: `test_the_past_reset_value_and_the_arm_record_are_leaks`, `test_leak_scan_reads_the_whole_line[value1]`, `test_prepare_changes_nothing_it_has_no_value_in[files2-...]`. The one whose text I read is CRLF against LF. Not of this diff.
- `handed` leaves the stop open: `next.go`, `hand`, writes it only at `waiting`, with the words "the stop stays open". `resume` of the tool agrees.
- "Same" in this file means: the same stdout for the same command on the same folders, on this machine today.

## Probe

By `forge/tools/mutate_once.py --root` on the worktree, clean before and after; control: 5 passed.

| mutant | test | outcome |
|---|---|---|
| `without` answers even with no `gate` or `done` after it | `test_every_loss_is_named` | survived -> finding 3 |
| the step after the walk that takes `carried` questions back is dropped | `test_a_whole_hand_over_is_green` | killed (an assertion, not an import) |
| a group with no text counts | `test_every_loss_is_named` | survived -> finding 3 |

The new test names both survivors' results in its list (`...reply: 4`; `holds 1 groups`); the mutants were not run again on it, the limit is three.

## Trail

Read whole: the draft, the plan review, `TESTING.md`, the project's `ROLES.md` (Worker duties, critic), the diff, `run_closing.py`, `test_run_closing.py`. In part: `arm.py` (`doc_of`, `stage_logs`), `free.go`, `next.go`, the six other readers.
Run: `pytest test_run_closing.py test_arm_prepare.py` in the worktree: 3 failed, 166 passed, 1 skipped, 71 s; `test_arm_prepare.py` on b813abd1d: 3 failed, 161 passed, 1 skipped; the three commands of section 7: exits 1, 1, 1, `red: 7`, `red: 7`, `red: 2 line(s) above; the judge's folder was not checked`.
Not attached to the dispatch: the builder's hand-back; the runs above stand in for it.
Scratch: `t-11732QAK-1` in the session scratchpad (`adv.py` the invented hand-overs, `same.py` the comparison, `fix.patch`).

## The patch (findings 1 to 4)

`git apply` from the root of the worktree; then finding 5 by hand.

````diff
diff --git a/measure/tests/test_run_closing.py b/measure/tests/test_run_closing.py
index d1b618a44..fa9a618e4 100644
--- a/measure/tests/test_run_closing.py
+++ b/measure/tests/test_run_closing.py
@@ -95,6 +95,24 @@ def test_every_loss_is_named(tmp_path, capsys):
         'README.md has no line "K18:"', 'README.md has no line "K19:"']
 
 
+def test_a_lost_reply_or_outcome_is_named(tmp_path, capsys):
+    res, judge, argv = whole(tmp_path)
+    jsonl(tmp_path / "work" / ".light-factory" / "free" / "r-1" / "stages.jsonl", LOG[:-1])  # cut after `without`: 4 is not answered
+    edit(res / "questions.md", "| factory 1, 2 |", "| factory 1 to 2 |")
+    edit(res / "questions.md", "answers/s-2.md", "none -- lost")
+    put(res / "questions.md", (res / "questions.md").read_text(encoding="utf-8") + row("factory 2", "answers/s-1.md"))
+    edit(res / "README.md", "K18: 0 plans read", "K18:")
+    edit(judge / "outcome-c" / "questions-answers.md", "who answered: x\nno\n", "who answered: x\n\n")
+    put(judge / "outcome-d" / "answer.md", "x\n")
+    assert reds(capsys, argv + ["--free", "a"]) == [
+        "s1: closed without an answer, and its row names a reply: 4", "s1: answered, and its row says none: dead_end story_check",
+        "s1: outcome-c holds 1 groups of questions, questions.md has 3 rows for the judge",
+        "README.md does not hold this line: s1: 3 stops, 5 questions, 3 answered; without an answer: 4, 5; carried, nobody asked: 3",
+        "s1: questions.md, line 9: names the reply file of another row: answers/s-1.md", "s1: has two rows in questions.md: 2",
+        "outcome-d: named by no --run and no --free", "outcome-a: named by --free, the judge's folder has none",
+        'README.md has no line "K18:"']
+
+
 def test_a_whole_hand_over_is_green(tmp_path, capsys):
     code, got = run(capsys, whole(tmp_path)[2])
     lines = got.out.splitlines()
diff --git a/measure/tools/run_closing.py b/measure/tools/run_closing.py
index d6c9ed22a..b8e85fac3 100644
--- a/measure/tools/run_closing.py
+++ b/measure/tools/run_closing.py
@@ -75,8 +75,10 @@ def walk(run, rows):
             stop = row["open"] if kind == "waiting" else [dead_name(ends, row.get("stage"))]
             log["stops"] += 1
             asked.update(dict.fromkeys(stop, False))
-        elif kind == "resumed":
-            stop = resume(stop, row.get("choice"), k < closes, asked)
+        elif kind == "resumed":  # any other choice (`handed`: the step is given back) leaves the stop open
+            if stop and (isinstance(stop[0], str) or row.get("choice") == "answered" or (row.get("choice") == "without" and k < closes)):
+                asked.update(dict.fromkeys(stop, True))
+                stop = []
         elif kind == "stopped":
             stop = []
         elif kind == "carried":
@@ -92,16 +94,6 @@ def walk(run, rows):
     return log
 
 
-def resume(stop, choice, gone_on, asked):
-    """The stop still open after a `resumed` row; answers what the choice answers."""
-    dead = bool(stop) and isinstance(stop[0], str)
-    if dead or choice == "answered" or (choice == "without" and gone_on):
-        asked.update(dict.fromkeys(stop, True))
-    elif choice != "without":
-        return stop  # `handed`: the step is given back and the stop stays open
-    return []
-
-
 def numbers(cell):
     """The factory's numbers in an `n` cell ([] for a dead end), None for another form: no number is lost in silence."""
     found = NUMBERS.fullmatch(cell)
@@ -174,15 +166,15 @@ def held_by(rows):
 def check_log(run, log, lines, red):
     """R1 to R3, R13, R14: what the log and the README say of one run."""
     if not log["rows"]:
-        red(1, "%s: stages.jsonl has no row" % run)
+        red(run, 1, "%s: stages.jsonl has no row" % run)
     elif not log["stops"]:
-        red(3, "%s: no stop in stages.jsonl" % run)
+        red(run, 3, "%s: no stop in stages.jsonl" % run)
     if log["broken"]:
-        red(2, "%s: stages.jsonl, broken line(s): %s" % (run, ", ".join(map(str, log["broken"]))))
+        red(run, 2, "%s: stages.jsonl, broken line(s): %s" % (run, ", ".join(map(str, log["broken"]))))
     for kind, n in log["unknown"].items():
-        red(14, "%s: %d row(s) of a kind this tool does not know: %s" % (run, n, kind))
+        red(run, 14, "%s: %d row(s) of a kind this tool does not know: %s" % (run, n, kind))
     if count_line(run, log) not in lines:
-        red(13, "README.md does not hold this line: %s" % count_line(run, log))
+        red(run, 13, "README.md does not hold this line: %s" % count_line(run, log))
 
 
 def check_rows(run, log, rows, red):
@@ -196,29 +188,22 @@ def check_rows(run, log, rows, red):
             (9, [q for q in asked if asked[q] and not held.get(q, True)], "answered, and its row says none"),
             (16, twice, "has two rows in questions.md")):
         if found:
-            red(rid, "%s: %s: %s" % (run, text, shown(found)))
+            red(run, rid, "%s: %s: %s" % (run, text, shown(found)))
 
 
 def check_reply(results, row, seen, red):
     """R7 and R15 of one row."""
-    path = next((p for p in (results / row["sent"], Path(row["sent"])) if p.is_file()), None)
-    if row["why"]:
+    if row["why"]:  # before the path: a long reason is no file name
         return
+    path = next((p for p in (results / row["sent"], Path(row["sent"])) if p.is_file()), None)
     if row["none"] or path is None or not read(path).strip():
-        red(7, "%s: questions.md, line %d: no reply file, or an empty one: %s" % (row["run"], row["line"], row["sent"]))
+        red(row["run"], 7, "%s: questions.md, line %d: no reply file, or an empty one: %s" % (row["run"], row["line"], row["sent"]))
     elif results.resolve() in path.resolve().parents:  # the fixed files of measure/mybooks/answers/ are shared lawfully
         if path.resolve() in seen:
-            red(15, "%s: questions.md, line %d: names the reply file of another row: %s" % (row["run"], row["line"], row["sent"]))
+            red(row["run"], 15, "%s: questions.md, line %d: names the reply file of another row: %s" % (row["run"], row["line"], row["sent"]))
         seen.add(path.resolve())
 
 
-def check_table(run, log, rows, results, seen, red):
-    """What the rows of questions.md say of one run."""
-    check_rows(run, log, rows, red)
-    for row in rows:
-        check_reply(results, row, seen, red)
-
-
 def groups(text):
     """The question groups the judge sees: headings counted in sequence, so neither a heading inside a reply nor an empty
     group counts."""
@@ -236,26 +221,34 @@ def check_groups(judge, letter, run, rows, red):
     r = sum(not (row["quiet"] or row["why"]) for row in rows)
     if g is None or g != r or (not g and rows):
         holds = "no questions-answers.md" if g is None else "%d groups of questions" % g
-        red(11, "%s: outcome-%s holds %s, questions.md has %d rows for the judge" % (run, letter, holds, r))
+        red(run, 11, "%s: outcome-%s holds %s, questions.md has %d rows for the judge" % (run, letter, holds, r))
 
 
-def check_folders(results, judge, letters, red):
-    """R12, R17."""
+def check_folders(results, judge, runs, free, red):
+    """R12, and R17 both ways: an outcome nobody named, a free one that is not there."""
     def refuse(error):
         raise error
     for top in filter(None, (results, judge)):
         for root, dirs, files in os.walk(top, onerror=refuse):
             if not dirs and not files:
-                red(12, "empty folder: %s" % root)
+                red(None, 12, "empty folder: %s" % root)
     for p in sorted(judge.iterdir()) if judge else []:
-        if p.is_dir() and p.name.startswith("outcome-") and p.name[8:] not in letters:
-            red(17, "%s: named by no --run and no --free" % p.name)
+        if p.is_dir() and p.name.startswith("outcome-") and p.name[8:] not in runs + free:
+            red(None, 17, "%s: named by no --run and no --free" % p.name)
+    for x in free if judge else []:
+        if not (judge / ("outcome-" + x)).is_dir():
+            red(None, 17, "outcome-%s: named by --free, the judge's folder has none" % x)
+
+
+def said(lines, key):
+    """Whether a line begins with the key and says something after it: a bare `K18:` is a zero."""
+    return any(line.startswith(key) and line != key for line in lines)
 
 
 def check_readme(lines, logs, judged, red, notes):
     """R18, R19."""
     for key in ("K18:", "K19:"):
-        if not any(line.startswith(key) for line in lines):
+        if not said(lines, key):
             red(None, 18, 'README.md has no line "%s"' % key)
     started = {run: log["start"].get("flow") for run, log in logs.items() if log["start"]}
     if None not in started.values():  # no plain request beside the stories
@@ -264,7 +257,7 @@ def check_readme(lines, logs, judged, red, notes):
     if stories and not judged:
         notes.append("K25 is asked for after the judge, by --judged")
     for run in stories if judged else []:
-        if not any(line.startswith("K25: %s;" % run) for line in lines):
+        if not said(lines, "K25: %s;" % run):
             red(run, 19, '%s: README.md has no line "K25: %s;"' % (run, run))
 
 
@@ -293,15 +286,16 @@ def check(a):
 
     notes = [n for log in logs.values() for n in log["notes"]]
     for letter, run, _ in a.run:
-        here = lambda rid, text: red(run, rid, text)
-        check_log(run, logs[run], lines, here)
+        check_log(run, logs[run], lines, red)
         if header:
             mine = [row for row in rows if row["run"] == run]
-            check_table(run, logs[run], mine, results, seen, here)
+            check_rows(run, logs[run], mine, red)
+            for row in mine:
+                check_reply(results, row, seen, red)
             if judge:
-                check_groups(judge, letter, run, mine, here)
+                check_groups(judge, letter, run, mine, red)
     check_form(bad, rows, logs, red)
-    check_folders(results, judge, [r[0] for r in a.run] + a.free, lambda rid, text: red(None, rid, text))
+    check_folders(results, judge, [r[0] for r in a.run], a.free, red)
     check_readme(lines, logs, a.judged, red, notes)
     if not header:
         notes.append("questions.md was not read, no question was compared")
````
