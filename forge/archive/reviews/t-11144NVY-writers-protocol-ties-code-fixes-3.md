# Review t-11144NVY: the third fix round of the writers-protocol ties (L-677NVY)

Reviewed: commit 1a9fbfc4 on `w/t-11140NVY`, diff 75b6599d..1a9fbfc4 (3 files), against H1 to H3 of review t-11143NVY and section 12 of `forge/specs/20261226-writers-protocol-spec-ties.md`. Mechanical layer: `mech-B4.txt`.

## Verdict

- `forge/tools/replay.py`: blocker -- H1 and H2 are in as asked, but one lost write is still `ok` by a road section 12 does not name (J1)
- `forge/tests/test_writers_model.py`: fit_with_fixes -- the row `add-of-one-id` uses two different texts, so it misses J1
- `forge/mechanisms.json`: fit_with_fixes -- one line, 833 is right, the time is not the layer's (J3)
- section 12 of the spec: fit_with_fixes -- the argument about sets holds; the words on an add (J1) and on the residual (J2) need a change
- overall: blocker -- 1 blocking (J1), 2 for the same round (J2, J3); failure_class: spec (section 12 says a record fits an add by id and text; that rule came from the fix block of review t-11143NVY, and the builder applied it exactly)

**Can a lost write still be `ok`, other than the named residual? Yes, one: an add.** Two sessions add the same text in two roots and get one id; the other root's own record is taken for the lost one. A tested fix of three lines is below. After it I know of no other road, and the reason is given under "The argument".

| finding | state | command and output |
|---|---|---|
| H1 | fixed as asked: `Play.places`, `Play.do_kept`; one sibling open (J1) | the seven traces by `replay.py`: RED, `root a lost`, seven of seven. The same kinds of write merged (ten traces): `ok`, ten of ten |
| H2 | fixed: `place_problems` | session by reference: `step 2: session $n.session is a reference: a session is written out`, exit 2. The ten shipped traces: `ok`, exit 0 |
| H3 | fixed: section 12, "The identity of a write" | `--tree` of 9721dfb3: `adds-notes`, `crisscross`, `hold-nolock`, `take-note` RED at `kept`, as the text says |

- the argument of section 12: holds for the sets and the count; it does not cover who made the record (J1)
- `nowait`, `nosession`, `nomark` on the tools of 9721dfb3: RED at steps 3, 4, 7
- beyond the fixes: nothing; `replay.py` and the test file equal the last verdict's block, `mechanisms.json` is one row
- class completeness: every kind of write walked for "whose place is it": table under "The argument"
- Q1, Q2 fit and silent points: J1, J2
- Q3 seams: untouched
- Q4 class completeness: J1 is the add's form of G1 (two sessions, one text), which was closed for notes only
- Q5 tests: J1; no duplicate row
- Q6 duplication and consistency: none found: `places` is the only reader of written entries in `replay.py`
- Q7 code quality: none found: no function over 20 lines in the diff
- Q8 hygiene: no package file
- Q9 ratchet raises: none
- Q10 architecture, VARIETY: no factory axis and no AR-n touched
- Q11: no role judgment moves into code
- Q12 one road: every trace takes the same checks; no language or project name
- factory node: not applicable, a forge tool
- otherwise: a record with the right id and text that another session made: J1; an entry of the tool that fits no kind: none reachable from the nine calls
- probe: three runs of `mutate_once.py --root` on a clean clone of 1a9fbfc4. The count of places removed: killed (`take-hides-note`). The text of an add removed: killed (`add-of-one-id`). The refusal of a reference: `invalid`, I gave a test name that does not exist; not rerun, the refusal is shown by the H2 command

## Findings

**J1, blocking: a lost add is `ok` when the other root made a record of the same id and text. `replay.py::Play.places`, the `add` branch.** An entry carries its session and a journal line stands in its session's file, but a record is matched by id and text alone.

| trace | on 1a9fbfc4 | with the fix |
|---|---|---|
| `--off tag`; a: s1 adds `one`; b: s2 adds `one`; no merge; `kept a from [b]` | `ok` | RED step 3 |
| the same, then a merge refused with `clash`, then `kept a from [b]` | `ok` | RED step 4 |
| no protection out: sessions `s36` and `s49`, whose names give one tag, `HSJ`; same steps as the first | `ok` | RED step 3 |
| control: s1 and s2, tag in | RED | RED |
| control: `s36` and `s49`, two texts | RED | RED |

This is not two faults that cancel. It needs one missing protection, the one `--off tag` exists to show, and two equal texts. No shipped trace has the shape, so the ten shipped verdicts stand.

Fix: the record must also hold the entry `number by <session>`, which `worklist.py` writes for every add. A renumbered neighbour gets `number renumber by`, so it does not match. The text of that entry is the same on 9721dfb3, so the add stays judged there.

**J2, same round, text only. Section 12, the residual.** It names "two entries with the same session and text". The case is a little wider: two take-overs whose words begin alike have different texts. On hand-made entries `do_kept` gave `ok` for: a note dropped and a take of the same text doubled; a take-over `s3` dropped and a take-over `s3 (b` doubled. It is still a drop and a doubling that cancel, so decision F42 stands and this does not block.

**J3, same round. `forge/mechanisms.json`, row `forge/tools/replay.py`, `cost`.** It says `6.6 to 6.7 s`; the layer of this round prints 7.02, 6.60 and 6.64 s.

## The argument

**The sets are nested or disjoint: holds.** On one record and in one session:

| pair | why |
|---|---|
| take, release | `to` differs: disjoint |
| take or release, note | equal text: inside the note's; else disjoint |
| two of one kind (take, release, note) | equal text: the same set; else disjoint |
| two take-overs | each asks for a beginning; one beginning holds the other, or no entry has both |
| take-over, any of the three | the other asks for one whole note: it has the beginning (inside) or not (disjoint) |
| add, journal line, entry | a record, a line of a file, an entry: never one place; two lines are equal or disjoint |

Different sessions share no entry and no line. For such sets the count over each write's own set is the full condition for a place each. I compared it with a real matching search on 1,299,480 cases (up to 4 writes of 9, up to 4 entries of 12): no overlap without nesting, no difference.

**What the argument leaves out.** A place for each write proves "nothing lost" only if every fitting place was made by a write in the count. That holds where the place names its session: a session writes in one root, so `from` holds all its writes. The tool's own entries carry `field`; the two without it come from `repeat` and a condition, which no call of a trace can ask for. Only the add's place names no session: J1. With J1 fixed, a lost write needs a doubled one to hide it, and that is the residual.

## Replacement texts

Section 12, "The identity of a write": `A record fits an add when it holds its id and its text.` becomes `A record fits an add when it holds its id, its text and the tool's own entry "number by <session>" (J1: two sessions can meet in one id).`

Same bullet: `one merge that drops one of two entries with the same session and text and doubles the other` becomes `a merge that drops one of two entries of one session that fit the same write (the same text, or take-overs whose words begin alike) and doubles the other`.

The paragraph above the bullets, to add at its end: `The count proves that nothing is lost only because every place names the session that made it, and a session writes in one root; so the place of an add is judged by its session too (review t-11144NVY, J1).`

"Checks the tests hold": `two adds of one id` becomes `two adds of one id and one text`. The heading: add `and t-11144NVY` to the list of reviews.

`forge/mechanisms.json`, same row: `833` becomes `835`; `6.6 to 6.7 s` becomes `6.6 to 7.0 s`.

Fix block for J1, applies to 1a9fbfc4 with `git apply`:

```diff
diff --git a/forge/tests/test_writers_model.py b/forge/tests/test_writers_model.py
index eedfa67b..c6563bd1 100644
--- a/forge/tests/test_writers_model.py
+++ b/forge/tests/test_writers_model.py
@@ -54,7 +54,7 @@ WRONG = [
                                {"do": "merge", "root": "a", "from": "$r.commit", "bases": 1, "exit": 0},
                                call("note", "s2", root="b", text="number by s2", id="$r.id", exit=0),
                                {"do": "kept", "root": "a", "from": ["b"]}], "step 4 "),
-    ("add-of-one-id", [call("add", "s1", exit=0), call("add", "s2", root="b", exit=0),
+    ("add-of-one-id", [call("add", "s1", text="one", exit=0), call("add", "s2", root="b", text="one", exit=0),
                        {"do": "kept", "root": "a", "from": ["b"]}], "step 3 "),
     ("held-already", [call("note", "s1", exit=0), {"do": "merge", "root": "a", "from": "b", "bases": 1, "exit": 0}], "step 2 "),
     ("nothing-to-keep", [call("note", "s1", exit=0), {"do": "kept", "root": "a", "from": ["b"]}], "step 2 "),
diff --git a/forge/tools/replay.py b/forge/tools/replay.py
index 3302310a..15cb187f 100644
--- a/forge/tools/replay.py
+++ b/forge/tools/replay.py
@@ -625,7 +625,9 @@ class Play:
             return {(name, n) for n, line in enumerate(lines) if line == row["line"]}
         found = [r for r in self.records(root) if r["id"] == row["id"]]
         if row["do"] == "add":
-            return {(row["id"], "record") for r in found if r["text"] == row["text"]}
+            by = "number by " + row["session"]  # worklist.py numbers every added record in its session's name
+            return {(row["id"], "record") for r in found if r["text"] == row["text"]
+                    and any(h.get("field") == "number" and h.get("note") == by for h in r.get("history", []))}
         to = {"take": "in_work", "release": "open"}.get(row["do"])
         begins = "take-over: %s (" % row["text"]  # worklist.py writes `take-over: <reason> (<from> -> <to>)`
         return {(row["id"], n) for r in found for n, h in enumerate(r.get("history", []))
```

replacement texts: J1 to J3 re-read; not re-read: none. The block was run on a copy of 1a9fbfc4:
- 47 tests passed, three runs (6.68, 6.64, 6.61 s); 835 nonblank lines; `--joint` exit 0
- ten shipped traces `ok`; on 9721dfb3 the same verdicts as before the block, `ids-nolock` and `notag` `ok`
- adds still `ok` when they stand: two of one session at once with the lock on, two sessions with one text merged, one add merged among all kinds of write, one with outer spaces, one with a note `number by s2` beside it
- lost adds RED: never merged, lock out with one and with two sessions, tag out with two texts
- the changed test row without the code change: 1 failed, 46 passed, `ok` where RED is asked
- with the block, no test holds the text check of an add any more (removed: 47 passed), because the session check covers its row. I would keep it: it costs nothing and a record with another text is not what the add wrote

## Trail

Read: the fix diff; review t-11143NVY; `mech-B4.txt`; section 4 and section 12 of the spec; F42 of the decisions file; `replay.py` from its constants to the joint file's shape check; the first part of the test file; in `worklist.py` `session_of`, `hist` and all its callers, `set_number`, `give_number`, `new_record`, `take_over`, `set_state`, `cmd_set` and the merge functions; `journal.py::session_id`, `::tag_of`, `::next_id`.

Run in the scratch folder `t-11144NVY-1`, Python from `/root/.forge-venv312/bin`:
- `replay.py` of 1a9fbfc4 and of the fixed copy on 42 hand-made traces (33 of review t-11143NVY, 9 new), in part with `--off lock` or `--off tag`, on the session by reference (1a9fbfc4 only), and on the ten shipped ones, also with `--tree` of 9721dfb3
- `pytest forge/tests/test_writers_model.py` on 1a9fbfc4, three runs: 47 passed in 6.79, 6.58, 6.65 s
- the matching search and the residual on hand-made entries, through `Play.places` and `Play.do_kept`
- `mutate_once.py --root <clone> --target forge/tools/replay.py --test forge/tests/test_writers_model.py::<test>`, three times

No CI run of 1a9fbfc4 was read. After the runs `/tmp` had no new name; `git status --porcelain` of the builder's tree prints nothing, its head is 1a9fbfc4.
