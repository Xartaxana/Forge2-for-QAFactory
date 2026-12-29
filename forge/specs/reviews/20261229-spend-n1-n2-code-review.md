# Code review: N1 and N2 of the shared spend page (t-11577ZSB)

Head 6c991cea6, diff `git diff origin/main...6c991cea6`. Critic, 29.12.2026.

N1 counts and merging (t-11573ZSB): blocker -- a counted conversation shrinks, doubles or drops to 0 after ordinary events, and one unsound file in `shared/` stops the page
N2 the page and its description (t-11574ZSB): fit_with_fixes -- the page is right; two sentences of spend.md are untrue (F6)
tests: fit_with_fixes -- all 24 tests of test_spend_counts.py pass on the code that gives the wrong totals of F1 to F3 (F7)
failure_class: capability (F2, F3, F4, F5); spec for F1 (section 3 item 7 compares token sums and is silent on what follows)

After the one patch below both nodes are fit, with the limits named under "What stays".

## Findings

Tokens are invented; "want" is every reply counted once. Lines are of 6c991cea6.

F1. **Lost worker, then the conversation goes on: the counts shrink.** spend.py:535-558 (`shrinking`, `short`). Blocks.
- s-1 holds 10, its worker 20. The worker's file goes: 30. One reply of 5 is added: the page says 15, want 35. The signature differs from the noted one, so `short` no longer protects (builder's choice 2).
- A growth larger than the loss: 30, then 35, want 55. The rule compares sums, so the loss is hidden by the growth. This one is the spec's own rule.

F2. **Forks beside a lost worker: replies lost or doubled.** spend.py:554-557, 577-579. Blocks.
- Lost: s-1 (10+20), its fork s-f (4 of its own, worker 100). The worker goes and s-1 grows by 1: 134 becomes 105, want 135, and stays so. s-f is read first and takes s-1's ids; its old counts are then kept, but the ids are not given back, so s-1 counts nothing for them.
- Doubled: both lost a worker (100 and 5): 139 becomes 164. The fork takes the original's replies, then the original keeps its old counts.
- A change of the price table reads everything again, so the condition is met for all such pairs at once.

F3. **A transcript that cannot be opened during a reread sets its conversation to 0 for good** (the builder's first residual; not acceptable). spend.py:543-558, spend_counts.py:171-185. Blocks.
- 10 counted, the file grows by 5, the open is refused once: 0, the own counts file is deleted, the new signature is noted. The next run, with the file open again: still 0, want 15. A Codex file: 100, 0, 0.
- The old tool recovered on the next run. If the host then deletes the transcript, the loss is final.
- Same family: when `write_atomic` fails, the entry is dropped (spend.py:591-593), so a conversation with a lost worker shrinks at the next run: 30, 30, 15, want 35.

F4. **One unsound counts file stops the page.** spend_counts.py:124-139 (`sound`), 239. Blocks: section 2 says such a file is "not counted, the page says how many".

| File in `shared/b/` that `sound` passes | Result |
|---|---|
| `rows` empty | `ValueError` in `add_record`, no page |
| a day in `buckets`, `misses` or `outs` with no row of tokens | `KeyError` in `tables`, no page |
| a count of 10**400 in `cats` | `OverflowError`, no page |
| context size 9 in `buckets` | the second view stops: `TypeError` in the script |
| day 0001-01-01 | the period "all" stops: `RangeError` in the script |

By reading, not run: `os.listdir` of `shared/`, removed by a neighbour's reset between two calls, raises (section 2, "gone between two calls").

F5. **Names.** Fix before merge.
- spend_counts.py:97: the cut comes before the lower case. A computer named with the Turkish capital dotted I gets a folder name that `DEVICE` refuses, so every other computer would pass over it in silence.
- spend.py:875: a device name the console's code page cannot show ends the run with `UnicodeEncodeError`, exit 1, after the page is written (seen with cp1252 and a Cyrillic name). Cure as in archive.py.

F6. **spend.md, mechanisms.json.** Fix before merge.
- "A conversation stays counted once it was read" is false under F1 to F3. "Later runs read what changed" hides that a changed price table has everything read again, at each turn when two projects have different tables.
- mechanisms.json, row spend_counts.py: `pays` says "disk space"; the column names who pays. The spec wrote it so.

F7. **Tests.** Missing rows: F1 to F4. In the patch: two scenario tests, six unsound rows, one line for the name. On the base code 8 of the 32 rows are red, by assertion or by the fault itself, none at import; `peak: -1` is green there and guards a check no row held.

## What the patch does

A reply belongs to the conversation that counted it. Before the reading all ids of the state are held; each conversation gets its own back when its turn comes. When a counted id is not found again, the old counts stay and a second reading adds the new replies alone. `shrinking`, `short` and the sorting go. A file that cannot be opened is left out of the noted signature, so the next run tries it again. A failed write keeps the old state entry.
This departs from section 3 item 7 ("the new signature is noted", "read before all others"): the wrong results above are the reason; the ruling is the Lead's.

## The builders' residuals and choices

Residuals: 1, not accepted (F3). 2, accepted: one line of an old host's worker file per run. 3, accepted: the agent's name changes at the next growth.

N1 choices: 1 good. 2 wrong (F1), removed. 3 good. 4 good. 5 good. 6 good. 7 good, it closes a double count with the journal. 8 good. 9 good.
N2: the order of bars, the foot's `{n}` and the two docs deviations are good.

## What stays (no fix; the Lead's word)

- State file lost while a conversation is gone and a fork of it stays: the fork's copies count twice (14, then 24). Counts files hold no ids, by the spec. The patch says it in spend.md.
- A worker that goes on growing in a conversation that lost another transcript is counted as one launch more. Tokens are right.
- A run killed between the counts file and the state, in a conversation with a lost transcript, may add its last growth twice (by reading, not run).
- A read fault in the middle of a file, after a good open, is still a short read.

## Volume: 529 code lines against 240

Over twice the estimate. The added code of the two files is one store with its form checks, one pass per conversation and one merge; I found no second implementation in it. Removable with no edge lost: `shrinking`, `short` and the sort (about 12 lines, gone in the patch); the second look for `setting.json` in `others` (2 lines); the wrapper `spend_counts.lock` could merge into its callers (about 4). Nothing else: `sent_at`, `load`, `save`, `choose`, `rates_tag` and `day_ok` each hold a row of section 2 or an edge. The patch adds 65 code lines and removes 35, tests +45 -1.

## Standing questions

fit to the spec (Q1): N1 fails section 2 "unsound" and "gone between two calls", and edge 10 when the open fails; the other edges hold by reading, by test or by run. N2: items 1 to 6, all labels and the 6 edges hold.
silent points (Q2): choice 2 went the unsafe way; the rest are safe.
seams (Q3): `group_of(path, groups)`, `main`, `cloud()` stay; `count` and `page_file` match the contract with N3 and N4.
class completeness (Q4): surface "a reply's owner across reruns": growth, fork, lost worker, lost conversation, both lost, changed rates, refused open, refused write, lost state; Claude and Codex both. Surface "form of a counts file": empty, magnitude, day range, cross-table day, index range, lone surrogate (harmless).
siblings: Codex reader -- F3 held there too, cured and run. Cloud rows -- unaffected, `total.local` holds; tested. The archive's and memory's stores -- other folders and locks, not touched.
tests (Q5): see F7; expected values are hand counts; 284 added test lines against 529 code lines. No row to cut.
duplication and consistency (Q6): none found: grepped `def (joined|shut_files|one_pass|read_counts|load|setting)`, `take_lock(`, short sha256 names over forge `*.py` (control: finds the new ones). Lock, atomic write and folder rule are reused.
code quality (Q7): none found: no new function over 60 lines; highest complexity after the patch `sound` 19, limit 20.
hygiene (Q8): LF kept, no CR in the patch.
ratchets (Q9): not judged -- `gh run list` shows no CI run of this branch; it needs its pull request. No ratchet row is in the diff. Lint was not run on the patch (ruff is absent here).
architecture (Q10): nothing under factory/ is touched. VARIETY: an unknown model, agent, folder, device or price goes on under a safe name; an unsound file is shown, not hidden, after F4.
judgment in code (Q11): none; the code judges form and sums.
one road (Q12): holds; Claude and Codex are the two rows of `HOSTS`, as before this diff.
otherwise: a third host in a file: unread and shown; a name Windows reserves: `-pc`; an unreadable setting: own name, one line; no store: the full pass; a busy lock: the saved counts, one line.
S3, no word in a counts file: holds for title, prompt, reply, tool input, path, agent and model (test and reading). A rate bucket is the price module's text and may hold the host's `speed` field; not a conversation's word.
one computer, no setting: the page has no card "Devices" and the old foot; `shared/` is not read (tested).
similar and friction lines: agree with the diff. docs lines: every commit but the test and merge ones has one.

## Probe

probe: none -- three calls of `mutate_once.py` were refused before a mutant ran (`--test must be path::name`, my mistake) and an invalid run counts toward the three. The tree stayed clean. Instead of mutants:
- the red-before of F7 on an untouched copy of the base code;
- random histories, each checked after 9 runs, by day and model, against a count of every reply once. 60 histories per set:

| Set | Base: wrong histories | Patched |
|---|---|---|
| growth, forks, workers, changed rates, changed order | 0 | 0 |
| the same and deletions | 21 | 0 |
| the same and refused opens | 32 | 0 |

This covers one model of events; it does not cover a lost state file, a kill midway or two processes.

## Trail

- Read whole: every file under `given`, usage_line.py; in part: memory.py, journal.py (locks), band.py, mutate_once.py, archive.py, TESTING.md, ROLES.md.
- Control: `python -B -m pytest forge/tests/test_spend_counts.py -q` in the tree: 24 passed.
- Scratch, invented transcripts only: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11577ZSB-1 (`scen.py`, `cx.py`, `hostile.py`, `js.py`, `enc.py`, `fuzz.py`, `fix.patch`).
- Patched, in a clean clone at 6c991cea6 after `git apply`: the three test files, 60 passed.
- Inputs traced or run on the patch: unchanged, grown, forked, lost and returned transcripts; Codex grown, shut, moved to its archive, deleted; a refused write; no store.
- Not run: the real transcripts, Linux, two processes at once, the page in a browser.

replacement texts: F1 to F7 re-read; not re-read: none

## The patch (one for all fixes, against 6c991cea6)

````diff
diff --git a/forge/docs/spend.md b/forge/docs/spend.md
index e6ec842..be81803 100644
--- a/forge/docs/spend.md
+++ b/forge/docs/spend.md
@@ -11,9 +11,11 @@ python -B forge/tools/spend.py --memory <a folder outside git>
 ```
 
 It runs only when you ask. It reads the conversations in the usual folders of Claude Code and Codex, not the copies in the memory folder. The first run reads all of them, so it takes
-minutes; later runs read what changed. It prints the path of the page, the files, replies and damaged lines of this computer,
-how many files it read this time and how many conversations it kept unread, and, when it has counts of other computers, a
-line that names them. When there is no price table, or the price module fails, it also says so, once for each reason.
+minutes; later runs read what changed, and everything again after a change of the price table or the price module. The counts are
+shared by all projects of the computer, so two projects with different price tables make each other read everything.
+
+It prints the path of the page, the files, replies and damaged lines of this computer, how many files it read this time and
+how many conversations it kept unread, and, when it has counts of other computers, a line that names them. When there is no price table, or the price module fails, it also says so, once for each reason.
 
 It writes the page, and two things in the folder `.forge/spend` of your home folder:
 
@@ -57,7 +59,8 @@ One reply stands on several lines of a transcript and may be copied into another
 first appears, by its message id. A journal's `tokens` is a running total, so the last value counts, and it is spread
 over the days it grew on. A session with a transcript or a Codex file here, or with saved counts, is never taken from its journal.
 
-A conversation stays counted once it was read, even after your host deletes it.
+A reply stays counted once it was read, even after your host deletes the conversation or one transcript of it. If the state
+file is lost, replies of a deleted conversation that were copied into another one are counted twice.
 
 When there are counts of the same conversation from two computers, the fuller copy, the one with more tokens, counts
 whole. What only the other copy holds is not added. Reply ids are not part of the counts, so a conversation copied to
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index b6bbcdb..90290ad 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -97,7 +97,7 @@
 {"id": "forge/manifest.json", "protects": "a changed file is told from an unchanged one", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "1 line per file", "pays": "the update of a project", "detector": "`start_project.py` refuses a broken one", "skip": "no"},
 {"id": "forge/secret-patterns.yaml", "protects": "no secret is committed", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "read at each commit", "pays": "whoever commits", "detector": "the commit hook refuses when it is absent", "skip": "the key `secret_patterns` names another"},
 {"id": "forge/tools/spend.py", "protects": "the owner's view of where tokens go", "origin": "an analysis of the transcripts that found a large fixed part in every request", "cost": "one full pass over the transcripts on request", "pays": "whoever asks for the page", "detector": "`test_spend.py` for the counting; nothing tells a wrong figure on real transcripts", "skip": "nothing owes its run"},
-{"id": "forge/tools/spend_counts.py", "protects": "a conversation on two computers is counted once, no word of it leaves", "origin": "L-739ZSB", "cost": "disk space", "pays": "disk space", "detector": "`test_spend_counts.py`", "skip": "nothing owes its run"},
+{"id": "forge/tools/spend_counts.py", "protects": "a conversation on two computers is counted once, no word of it leaves", "origin": "L-739ZSB", "cost": "disk space", "pays": "the computer that counts", "detector": "`test_spend_counts.py`", "skip": "nothing owes its run"},
 {"id": "forge/project/models.json", "protects": "the model of every role stands in one file of the project.", "origin": "the same fact stood in twelve files of two hosts, and two could differ unseen; 29.12.2026.", "cost": "8 lines of data.", "pays": "the person who changes a model.", "detector": "the CI row `models`.", "skip": "the row is red when the file is gone or unsound."},
 {"id": "forge/tools/models.py", "protects": "a changed model reaches every file a host reads, and no other byte of it changes.", "origin": "the same.", "cost": "318 nonblank lines (grep -c .), 13 file reads per run.", "pays": "who runs it.", "detector": "`test_models.py`, in the CI job `tests`.", "skip": "a file changed by hand: the CI row `models` names it."},
 {"id": "ci:models", "protects": "a role that runs on another model than the file says is named before the push.", "origin": "the same.", "cost": "CI time.", "pays": "who changes a model.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."}
diff --git a/forge/tests/test_spend_counts.py b/forge/tests/test_spend_counts.py
index bc69586..7b4396b 100644
--- a/forge/tests/test_spend_counts.py
+++ b/forge/tests/test_spend_counts.py
@@ -2,6 +2,7 @@
 """The token counts per conversation and the sum of several computers, each a home folder of its own in tmp_path.
 
 expected from: forge/specs/20261229-spend-all-devices-draft.md, sections 2 and 3 (items and edges); figures are hand counts."""
+import builtins
 import collections
 import json
 import os
@@ -73,6 +74,7 @@ def test_two_computers_add_up_with_one_conversation_counted_once(tmp_path, monke
     assert totals(tmp_path, root)[0] and "cannot be read as a setting" in capsys.readouterr().err
     put(store(a) / "setting.json", {"device": "COM1"})  # a name Windows reserves
     assert totals(tmp_path, root)[0].devices[0]["name"] == "com1-pc"
+    assert spend_counts.DEVICE.fullmatch(spend_counts.device_name(chr(0x130) + "stanbul"))  # its lower case is two characters
 
 
 def test_no_word_of_a_conversation_stands_in_a_counts_file(tmp_path, monkeypatch):
@@ -149,6 +151,47 @@ def test_a_lost_transcript_does_not_shrink_the_counts(tmp_path, monkeypatch):
     assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 30}
 
 
+def test_a_counted_reply_stays_with_its_conversation(tmp_path, monkeypatch):
+    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
+    first, workers = [reply("m1", input_tokens=10), reply("m2", input_tokens=20)], at / "claude" / "projects" / "c--bakery"
+
+    def total():
+        return sum(by_model(totals(tmp_path, root)[1][0]).values())
+
+    session(at, "s-1", *first)
+    put(workers / "s-1" / "subagents" / "agent-1.jsonl", reply("w1", input_tokens=100))
+    assert total() == 130
+    session(at, "s-fork", *first, reply("m3", input_tokens=4))
+    put(workers / "s-fork" / "subagents" / "agent-2.jsonl", reply("w2", input_tokens=5))
+    assert total() == 139
+    for name in ("s-1", "s-fork"):
+        shutil.rmtree(workers / name)
+    put(os.path.join(root, "p", "r"), "new rates")  # both are read again, each with a worker lost
+    assert total() == 139
+    session(at, "s-1", *first, reply("m4", input_tokens=1))  # goes on, by less than was lost, then by more
+    assert total() == 140
+    session(at, "s-1", *first, reply("m4", input_tokens=1), reply("m5", input_tokens=500))
+    assert total() == 640
+
+
+def test_a_transcript_that_cannot_be_opened_keeps_its_counts_and_is_tried_again(tmp_path, monkeypatch):
+    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
+    session(at, "s-1", reply("m1", input_tokens=10))
+    spend.count(root)
+    session(at, "s-1", reply("m1", input_tokens=10), reply("m2", input_tokens=5))
+    real = builtins.open
+
+    def held(path, *a, **k):
+        if str(path).endswith("s-1.jsonl"):
+            raise PermissionError(13, "held")
+        return real(path, *a, **k)
+
+    with monkeypatch.context() as m:
+        m.setattr(builtins, "open", held)
+        assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 10}
+    assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 15}
+
+
 def test_a_run_without_a_price_module_leaves_the_buckets_and_a_changed_table_reads_again(tmp_path, monkeypatch):
     at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
     session(at, "s-1", reply("m1", input_tokens=200))
@@ -201,7 +244,8 @@ def changed_row(at, value):
 
 UNSOUND = ["cut {", dict(GOOD, form=0), dict(GOOD, form=2), dict(GOOD, session="other"), dict(GOOD, host="other"), changed_row(5, -1),
            changed_row(5, True), changed_row(0, "2026-12-31"), changed_row(0, "2026-02-30"), changed_row(3, "f" * 261),
-           dict(GOOD, rows=[GOOD["rows"][0][:-1]]), [1]]
+           dict(GOOD, rows=[GOOD["rows"][0][:-1]]), [1], dict(GOOD, rows=[]), changed_row(5, 10**400), changed_row(0, "0001-01-01"),
+           dict(GOOD, misses=[["2026-12-29", 0, 5, 1]]), dict(GOOD, buckets=[["2026-12-30", 0, 5, 5, 1]]), dict(GOOD, peak=-1)]
 
 
 def test_a_sound_counts_file():
diff --git a/forge/tools/spend.py b/forge/tools/spend.py
index d7d1f5e..e8c4cfb 100644
--- a/forge/tools/spend.py
+++ b/forge/tools/spend.py
@@ -532,30 +532,46 @@ def current(entry, sig, record, tag):
     return record is not None and (not tag or entry["tag"] == tag and all(row[4] is not None for row in record["rows"]))
 
 
-def shrinking(entry, sig):
-    """Whether a new count may hold less than was there: a transcript is gone, or was gone when these files were noted."""
-    if not entry:
-        return False
-    gone = {row[0] for row in entry["sig"]} - {row[0] for row in sig}
-    return bool(gone) or entry["short"] and entry["sig"] == sig
+def shut_files(paths):
+    """The transcripts that cannot be opened now; no signature is kept of them, so the next run tries again."""
+    shut = set()
+    for path in paths:
+        try:
+            with open(path, "rb"):
+                pass
+        except OSError:
+            shut.add(path)
+    return shut
 
 
-def read_one(total, key, paths, sig, entry, old):
-    """(counts or None, state entry) of one conversation; the old counts stay when a lost transcript would shrink them."""
+def one_pass(total, key, paths):
     one = total.part()
     for path in paths:
         if key[0] == "codex":
             read_codex(one, path)
         else:
             Reader(one, path).read(path)
-    record = record_of(key, one)
-    title = next((facts["title"] for facts in one.facts.values()), "")
-    new = {"sig": sig, "ids": one.mine, "title": title, "damaged": one.damaged, "tag": "", "empty": record is None, "short": False}
-    if old and shrinking(entry, sig) and spend_counts.tokens(old) > spend_counts.tokens(record):
-        total.ids.update(entry["ids"])
-        new.update(ids=entry["ids"], title=title or entry["title"], damaged=entry["damaged"], empty=False, short=True)
-        return old, new
-    return record, new
+    return one
+
+
+def read_one(total, key, paths, sig, entry, old):
+    """(counts or None, state entry) of one conversation. A reply stays with the conversation that counted it. When a counted
+    one is not found again (its transcript is gone or cannot be opened), the old counts stay and only new replies are added."""
+    known = entry["ids"] if entry and old else []
+    total.ids.difference_update(known)
+    shut = shut_files(paths)
+    one = one_pass(total, key, paths)
+    record, ids = record_of(key, one), one.mine
+    title = next((facts["title"] for facts in one.facts.values()), "") or (entry["title"] if entry else "")
+    # a Codex file has no reply ids: its tokens tell
+    if old and (set(known) - set(ids) or (shut or key[0] == "codex") and spend_counts.tokens(old) > spend_counts.tokens(record)):
+        total.ids.difference_update(ids)
+        total.ids.update(known, [None])  # None: a reply with no id cannot be told from a counted one
+        more = one_pass(total, key, paths) if known else None
+        total.ids.discard(None)
+        record, ids = spend_counts.joined(old, more and record_of(key, more)), known + (more.mine if more else [])
+    return record, {"sig": [row for row in sig if row[0] not in shut], "ids": ids, "title": title, "damaged": one.damaged,
+                    "tag": "", "empty": record is None}
 
 
 def tallied(total, state, records, unread):
@@ -574,13 +590,13 @@ def read_own(total, base, path):
     sigs = {key: signature(paths) for key, paths in found.items()}
     tag = spend_counts.rates_tag(total.prices.rates, total.prices.module.__file__) if total.prices.module else ""
     todo = [key for key in found if sigs[key] and not current(state.get(key), sigs[key], records.get(key), tag)]
-    for key in set(state) - set(todo):
+    for key in set(state) & set(records):  # those read now too: a fork must not take their replies
         total.ids.update(state[key]["ids"])
-    todo.sort(key=lambda key: not shrinking(state.get(key), sigs[key]))  # first: a fork must not count their replies
     total.kept = len((set(state) | set(records)) - set(todo))
-    total.read_now, unwritten = sum(len(sigs[key]) for key in todo), set()
+    total.read_now, unwritten = sum(len(sigs[key]) for key in todo), {}
     for key in todo:
-        record, entry = read_one(total, key, found[key], sigs[key], state.get(key), records.get(key))
+        before = state.get(key)
+        record, entry = read_one(total, key, found[key], sigs[key], before, records.get(key))
         state[key] = dict(entry, tag=tag)
         records.pop(key, None)
         if record:
@@ -588,9 +604,9 @@ def read_own(total, base, path):
         if path and spend_counts.save(path, key[1], record, files):
             unsound.discard(key[1])
         elif path:
-            unwritten.add(key)
+            unwritten[key] = before  # as its file: the next run reads it again
     if path:
-        spend_counts.write_state(path, {key: e for key, e in state.items() if key not in unwritten})
+        spend_counts.write_state(path, {key: e for key, e in {**state, **unwritten}.items() if e})
     return tallied(total, state, records, len(unsound))
 
 
@@ -877,4 +893,5 @@ def main(argv=None):
 
 
 if __name__ == "__main__":
+    sys.stdout.reconfigure(errors="backslashreplace")  # a path or a device may have a name the console cannot show
     sys.exit(main())
diff --git a/forge/tools/spend_counts.py b/forge/tools/spend_counts.py
index 18c2ad8..c5a1bd1 100644
--- a/forge/tools/spend_counts.py
+++ b/forge/tools/spend_counts.py
@@ -21,14 +21,16 @@ from usage_line import natural
 
 FORM = 1
 HOSTS = ("claude", "codex")
-# the columns of each table of a counts file: d a day, t a text, o a text or null, n a whole number from 0
-TABLES = {"rows": "dttoonnnnnn", "cats": "dntn", "outs": "dntn", "buckets": "dnnnn", "misses": "dnnn", "launches": "dtn"}
+# the columns of each table of a counts file: d a day, t a text, o a text or null, and whole numbers from 0: n a count,
+# s the side (0 main, 1 workers), z the size of the context (the five of spend.SIZES)
+TABLES = {"rows": "dttoonnnnnn", "cats": "dstn", "outs": "dstn", "buckets": "dsznn", "misses": "dsnn", "launches": "dtn"}
+MOST = {"n": 10**15, "s": 1, "z": 4}  # a greater number is no count: it would stop the sums or the page
 AGENT = re.compile(r"[\w:.-]{1,64}")
 MODEL = re.compile(r"[\w:.@/\[\]-]{1,100}")
 SESSION = re.compile(r"[\w-]{1,80}")
 DEVICE = re.compile(r"[\w-]{1,40}")
 DAY = re.compile(r"\d{4}-\d\d-\d\d")
-TEXT_MOST = 260
+TEXT_MOST, FIRST_DAY = 260, "1970-01-01"
 RESERVED = re.compile(r"con|prn|aux|nul|(com|lpt)[1-9]")  # names Windows gives to devices: no folder can hold them
 
 
@@ -94,7 +96,7 @@ def setting(path):
 
 def device_name(asked):
     """This computer's folder among the devices, lower-cased: on Windows two names that differ by case are one folder."""
-    name = re.sub(r"[^\w-]", "-", asked or platform.node())[:40].lower() or "computer"
+    name = re.sub(r"[^\w-]", "-", (asked or platform.node()).lower())[:40] or "computer"
     return name + "-pc" if RESERVED.fullmatch(name) else name
 
 
@@ -104,7 +106,7 @@ def tomorrow():
 
 
 def day_ok(text, latest):
-    if not DAY.fullmatch(text) or text > latest:
+    if not DAY.fullmatch(text) or not FIRST_DAY <= text <= latest:
         return False
     try:
         datetime.date.fromisoformat(text)
@@ -114,20 +116,20 @@ def day_ok(text, latest):
 
 
 def cell_ok(kind, value, latest):
-    if kind == "n":
-        return natural(value)
+    if kind in MOST:
+        return natural(value) and value <= MOST[kind]
     if value is None:
         return kind == "o"
     return isinstance(value, str) and len(value) <= TEXT_MOST and (kind != "d" or day_ok(value, latest))
 
 
 def sound(data, session, latest):
-    """Whether `data` is a counts file of this form, named `session`, with no day after `latest`."""
+    """Whether `data` is a counts file of this form, named `session`: a row of tokens for each day it names, no day after `latest`."""
     if not isinstance(data, dict) or not natural(data.get("form")) or data["form"] != FORM:
         return False
     if data.get("session") != session or data.get("host") not in HOSTS:
         return False
-    if not natural(data.get("peak")) or not natural(data.get("compactions")):
+    if not cell_ok("n", data.get("peak"), latest) or not cell_ok("n", data.get("compactions"), latest):
         return False
     for name, kinds in TABLES.items():
         table = data.get(name)
@@ -136,7 +138,8 @@ def sound(data, session, latest):
         for row in table:
             if not (isinstance(row, list) and len(row) == len(kinds) and all(cell_ok(k, v, latest) for k, v in zip(kinds, row))):
                 return False
-    return True
+    days = {row[0] for row in data["rows"]}
+    return bool(days) and all(row[0] in days for name in TABLES for row in data[name])
 
 
 def read_counts(path, latest):
@@ -150,6 +153,14 @@ def tokens(record):
     return sum(sum(row[5:10]) for row in record["rows"]) if record else 0
 
 
+def joined(old, more):
+    """The counts of a conversation with those of its new replies added; `more` is None when there are none."""
+    if not more:
+        return old
+    return dict(old, peak=max(old["peak"], more["peak"]), compactions=max(old["compactions"], more["compactions"]),
+                **{name: old[name] + more[name] for name in TABLES})
+
+
 def choose(candidates):
     """The one copy of a conversation that is counted, of (record, from own/, time of its send or None, device): the most
     tokens; then own; then the later send; then the device's name."""
@@ -187,7 +198,7 @@ def save(path, session, record, files):
 
 def entry_ok(e):
     return (isinstance(e, dict) and all(isinstance(e.get(k), t) for k, t in (("sig", list), ("ids", list), ("title", str),
-                                                                               ("tag", str), ("empty", bool), ("short", bool)))
+                                                                               ("tag", str), ("empty", bool)))
             and natural(e.get("damaged")) and all(isinstance(i, str) for i in e["ids"])
             and all(isinstance(s, list) and len(s) == 3 and isinstance(s[0], str) for s in e["sig"]))
 
@@ -235,8 +246,10 @@ def shared(path, own, mine, latest):
     """({(host, session): candidates}, {device: files not counted}, {device: time of its send}) of shared/; a conversation of
     `mine` is not looked up in the copy of this computer's own folder `own`."""
     found, unread, sent = {}, {}, {}
-    top = os.path.join(path, "shared")
-    for entry in sorted(os.listdir(top)) if os.path.isdir(top) else []:
+    top, entries = os.path.join(path, "shared"), []
+    with contextlib.suppress(OSError):  # absent, or removed by a neighbour's reset
+        entries = sorted(os.listdir(top))
+    for entry in entries:
         here = os.path.join(top, entry)
         if not DEVICE.fullmatch(entry) or not os.path.isdir(here):
             continue
````
