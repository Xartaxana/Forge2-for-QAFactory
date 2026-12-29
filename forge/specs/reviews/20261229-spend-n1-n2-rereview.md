# Re-review: the fix of N1 and N2 of the shared spend page (t-11579ZSB)

Diff `git diff 6c991cea6 34c124623 -- forge/tools forge/tests forge/docs forge/mechanisms.json`. Critic, 29.12.2026.

the fix diff (t-11573ZSB): blocker -- after a loss, a refused write of `state.json` adds the same growth again at every run (R1); a lost worker whose replies have no id drops out of the sum, which the code before the fix kept (R2)
tests: fit_with_fixes -- no row refuses a write, though the fix claims to handle it; that mutant survives (R7)
failure_class: capability

With the patch below the diff is fit, with the limits under "What stays".

## F1 to F7

F1: fixed for replies with an id; not fixed for replies without one (R2).
F2: fixed. Both cases of the first review are in the new test; random histories agree.
F3: fixed for a file that is shut for the whole run, Claude and Codex. A file shut a moment later still loses its growth (R5). A refused counts file: fixed, untested. A refused state file: made worse (R1).
F4: fixed. All six new unsound rows are unread, not raised. A real counts file with two days, a cache miss, a compaction, a worker and a context of the largest size stays sound, also after a loss and a growth.
F5: fixed. Turkish name: tested. Cyrillic device on a cp1252 console: exit 0, name escaped.
F6: fixed, but one sentence of spend.md is still short (R8).
F7: fixed for F1 to F4 as reported then; see R7.

## Findings

Tokens are invented. "Before" is 6c991cea6, "now" is 34c124623. In R1 to R6 "want" is every reply counted once.

R1. **State file refused after a loss: the growth is added at every run.** spend.py:584-610, spend_counts.py:219-221. Blocks. Broken by the fix.
- s-1 has 10, its worker 20. The worker goes, s-1 grows by 5, and `state.json` cannot be written for four runs (full disk, or held by another program).
- Before: 30, 30, 30, 30. Now: 35, 40, 45, 50, and one more run with the disk free makes it 55 for good. Want 35.
- `write_state` drops the answer of `write_atomic`, so counts files run ahead of the state. This is not the settled kill: no process dies, and it repeats.

R2. **Replies with no id.** spend.py:567-571. Blocks. Broken by the fix.
- s-1 has 10, its worker 20 in a reply with no message id, request id or uuid. The worker goes: before 30, now 10.
- After a loss, a new reply with no id is never counted: 30, want 35.
- How often real transcripts hold such a reply: not measured (real transcripts are out of bounds here).

R3. **Launches: one more at each growth, not one.** spend.py:283, 417-419. Fix before merge.
- After a loss another worker grows five times: launches 2, 3, 4, 5, 6, 7, want 2. The named limit said "one launch more"; it is one per growth.

R4. **A Codex file that stands in both stores for one run stays doubled.** spend.py:567. Fix before merge.
- `sessions` and `archived_sessions` both hold it, then only the archive: 100, 200, 200, and after a growth to 130 still 200. Before, the last figure was 130. The first doubling is older than the fix; its permanence is new, since for Codex the greater old sum now always wins.

R5. **A file shut just after the look.** spend.py:562, 573. Fix before merge.
- Open for `shut_files`, refused for the reading, open again next run: 10, 10, 10, want 15. The signature is noted, so nothing tries again until the file changes.

R6. **An older counts file under a newer state.** spend.py:525-532. Fix before merge. Older than the fix; asked by the dispatch.
- 10, grown to 15, the older file put back: the page says 10 until the conversation grows. Want 15.

R7. **Tests.** No row for a refused write, a reply with no id, launches after a loss. Fix before merge.

R8. **spend.md:62-63.** Fix before merge. It names one result of a lost state file. The other: a conversation that lost a worker falls from 30 to 10.

R9. **Counts files grow by a set of rows per growth.** spend_counts.py:156-161. Fix before merge. After 40 growths 42 rows and 8.7 KB where 2 rows say the same; sums, `replies` and `peak` are right.

## What the patch does

- A reply with no id goes by its place in its file, a Codex reply by its session, time and turn at that time, a worker's launch by its file. So one rule, "a known id is not found again", serves all of them. The `None` trick and the comparison of Codex sums go.
- `state.json` is written once before the first counts file. When that is refused, the run shows the right page and saves nothing.
- A state entry notes the token sum of its counts file; when they differ, the conversation is read again.
- `joined` adds rows with one key together. `shut_files` looks again after the reading.

For the spec, the Lead's word: section 2 says `state.json` is written "last, after the counts files"; now also once before them. Its row of fields gains the sum.
A state file written by 34c124623 or earlier lacks the sum and counts as unreadable, once. No released version wrote one.

## What stays (no fix; the Lead's word)

- A single refused open that falls between two good looks is still a short read; it belongs to the settled fault in the middle of a file.
- After a loss the number of compactions may lag (main 1, worker 1, worker lost, main 1 more: 2, want 3). The same before the fix; no token depends on it.
- After a loss the counts keep the rate names of their first count, so a table that renames them leaves these rows without a price. One counted while the price module failed is read again at each run and stays unpriced, also the replies still there. Tokens are right. The same before the fix.
- A count over 10**15 in a transcript makes its own counts file unsound: read again at each run, right on the page.
- A state file that is lost, and a kill between a counts file and the state: settled.

## Seam and class notes

class completeness: surface "what stands for a counted reply" walked over: id, no id, Codex, launch, compaction, peak; over events: growth, fork, loss, return, refused open (whole run, first pass, second pass), refused write (state, counts), lost and older counts file, changed rates three times, growth between the two passes. Surface "form of a counts file": the first review's walk, plus a real file against the stricter `sound`.
siblings: the Codex road through `read_one` -- grown while refused, reopened, changed rates, moved to the archive, grown, deleted: 100, 100, 105, 105, 105, 107, 107, right. In both stores: R4.
ids given back and taken again (two passes): right; a file that grows between them: 30, 42, 42, 42, right.
counts file lost, transcripts whole, with a fork, also with changed rates and the fork read first: 13 throughout, right.
fit to the spec (Q1): item 7 holds but for R1, R2, R4 and R5.
silent points (Q2): the refused state file went the unsafe way (R1).
seams (Q3): `count`, `page_file`, `group_of`, `main` unchanged.
tests (Q5): expected values are hand counts; no duplicate row; none to cut. The patch adds 39 test lines and 17 net code lines.
duplication and consistency (Q6): none found: grepped `launched|read_codex|codex_id|write_state|\.mine` over forge `*.py` (control: finds each definition); the second pass reuses `one_pass`.
code quality (Q7): `write_state` leaves the result of its writer unread (R1). No new function over 60 lines.
hygiene (Q8): no CR in the patch.
ratchets (Q9): not judged: `gh pr list` shows no pull request of the branch, so no CI run. ruff is absent here.
architecture (Q10): nothing under factory/ touched. VARIETY: a reply of an unknown form dropped out (R2).
judgment in code (Q11): none.
one road (Q12): the special case for Codex in `read_one` goes with the patch.
otherwise: a refused state write (R1), a reply with no id (R2), a Codex file in both stores (R4), a damaged timestamp (a list, null: counted as damaged, no fault).
docs: spend.md read against the whole diff; R8 only.

## Probe

In a clone of 34c124623, status empty before and after, control `test_spend_counts.py` 32 passed. Runner `mutate_once.py`, spend.py:

| Mutant | Test | Outcome |
|---|---|---|
| `unwritten[key] = before` to `= None` | test_a_counted_reply_stays_with_its_conversation | survived |
| `update(known, [None])` to `update([None])` | the same | killed |
| `if row[0] not in shut]` to `if True]` | test_a_transcript_that_cannot_be_opened_keeps_its_counts_and_is_tried_again | killed |

The survivor was run against one test; by reading, no other row refuses a write. The patch adds one.

Random histories of 9 runs, checked at each run by day and model, and by number of replies, context sizes and launches:

| Set | 34c124623, wrong of 40 | With the patch, wrong of 25 |
|---|---|---|
| growth, forks, workers, deletions, rates, refused opens | 4 (launches) | 0 |
| the same and Codex | 1 (launches) | 0 |
| the same and replies with no id | 10 (9 tokens, 1 launches) | 0 |
| the same and refused writes | 7 | 0 |
| all | 6 | 0 |

In the last two rows some of the 40 are the model's own: it holds that a run with a refused write saves nothing, which 34c124623 never promised. R1 rests on its own run above, not on them.

## Trail

- Read whole: the files under `given`, the fix diff, usage_line.py, ROLES.md section critic; in part: band.py, memory.py, test_spend.py, the draft spec.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11579ZSB-1 (`scen.py`, `more.py`, `stamp.py`, `fuzz.py`, `fix.patch`). The worktree itself was only read; its status is empty.
- Red before: the two new tests on 34c124623 fail by assertion (13 for 33 when a write is refused, the worker with no id gone; 230 for 130).
- After the last edit: the three test files, 62 passed. The patch applies to a clean clone of 34c124623; scenarios and histories were run there.
- Not run: real transcripts, the real home folder, Linux, two processes at once, a kill.

replacement texts: R1 to R9 re-read, inputs traced or run: unchanged, grown, forked, lost and returned transcripts, with and without ids; Codex grown, moved, in both stores, deleted; refused open and writes; no store; not re-read: none

## The patch (one for all fixes, against 34c124623)

````diff
diff --git a/forge/docs/spend.md b/forge/docs/spend.md
index be8180387..d4000137b 100644
--- a/forge/docs/spend.md
+++ b/forge/docs/spend.md
@@ -60,7 +60,8 @@ first appears, by its message id. A journal's `tokens` is a running total, so th
 over the days it grew on. A session with a transcript or a Codex file here, or with saved counts, is never taken from its journal.
 
 A reply stays counted once it was read, even after your host deletes the conversation or one transcript of it. If the state
-file is lost, replies of a deleted conversation that were copied into another one are counted twice.
+file is lost, replies of a deleted conversation that were copied into another one are counted twice, and a conversation that lost
+one of its transcripts keeps only what the others hold.
 
 When there are counts of the same conversation from two computers, the fuller copy, the one with more tokens, counts
 whole. What only the other copy holds is not added. Reply ids are not part of the counts, so a conversation copied to
diff --git a/forge/tests/test_spend_counts.py b/forge/tests/test_spend_counts.py
index 7b4396b73..b491e27c4 100644
--- a/forge/tests/test_spend_counts.py
+++ b/forge/tests/test_spend_counts.py
@@ -174,6 +174,45 @@ def test_a_counted_reply_stays_with_its_conversation(tmp_path, monkeypatch):
     assert total() == 640
 
 
+def test_after_a_loss_a_growth_is_added_once(tmp_path, monkeypatch):
+    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
+    workers, grown = at / "claude" / "projects" / "c--bakery" / "s-1" / "subagents", [reply("w1", input_tokens=1)]
+    session(at, "s-1", reply("m1", input_tokens=10))
+    put(workers / "agent-1.jsonl", reply(None, input_tokens=20))  # a reply with no id
+    put(workers / "agent-2.jsonl", *grown)
+
+    def seen():
+        total, (rows, _) = totals(tmp_path, root)
+        return sum(row[4] for row in rows), sum(total.launches.values())
+
+    assert seen() == (31, 2)
+    os.remove(workers / "agent-1.jsonl")
+    grown.append(reply("w2", input_tokens=2))
+    put(workers / "agent-2.jsonl", *grown)
+    for refused in ("write_state", "save"):  # a full disk, a file another program holds
+        with monkeypatch.context() as m:
+            m.setattr(spend_counts, refused, lambda *a: False)
+            assert [seen(), seen()] == [(33, 2)] * 2
+    assert seen() == (33, 2)
+    file = store(at) / "own" / "2026-02" / "s-1.json"
+    older = file.read_text(encoding="utf-8")
+    grown.append(reply(None, input_tokens=4))
+    put(workers / "agent-2.jsonl", *grown)
+    assert seen() == (37, 2) and len(json.loads(file.read_text(encoding="utf-8"))["rows"]) == 2
+    put(workers / "agent-1.jsonl", reply(None, input_tokens=20))
+    put(file, older)  # behind the state: read again
+    assert seen() == (37, 2)
+
+
+def test_a_codex_file_in_both_stores_counts_once(tmp_path, monkeypatch):
+    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
+    for name, sums in (("sessions", (100,)), ("archived_sessions", (100, 130))):
+        put(at / "home" / ".codex" / name / "rollout-1.jsonl", *(
+            {"type": "event_msg", "timestamp": "2026-02-10T12:00:0%dZ" % i, "payload": {"info": {"total_token_usage": {"input_tokens": n}}}}
+            for i, n in enumerate(sums)))
+        assert sum(by_model(totals(tmp_path, root)[1][0]).values()) == sums[-1]
+
+
 def test_a_transcript_that_cannot_be_opened_keeps_its_counts_and_is_tried_again(tmp_path, monkeypatch):
     at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
     session(at, "s-1", reply("m1", input_tokens=10))
diff --git a/forge/tools/spend.py b/forge/tools/spend.py
index e8c4cfb7b..966b52813 100644
--- a/forge/tools/spend.py
+++ b/forge/tools/spend.py
@@ -209,6 +209,14 @@ class Totals:
         one.clear()
         return one
 
+    def note(self, ident):
+        """An id written down as this conversation's; False when it is held already."""
+        if ident in self.ids:
+            return False
+        self.ids.add(ident)
+        self.mine.append(ident)
+        return True
+
     def bucket(self, model, speed, prompt):
         """The rate bucket; asked of the price module at every reply only for a pair whose rate depends on the prompt's size.
         None when the module fails on it: such a reply has no price, never the base rate."""
@@ -276,11 +284,12 @@ class Reader:
         self.total, self.folder = total, (place(path) or [""])[0]
         self.worker = os.path.basename(path).startswith("agent-")
         self.sid = sid_of(path)
+        self.file, self.nameless = "%s/%s" % (self.sid, os.path.basename(path)), 0
         self.file_agent = agent_of_file(path) if self.worker else ""
         self.facts = total.facts.setdefault(self.sid, {"title": "", "peak": 0, "compactions": 0})
         self.context, self.tools = collections.Counter(), {}
         self.fixed = self.before = self.reply = None
-        self.opening, self.launched = True, False
+        self.opening = True
 
     def read(self, path):
         for line in band.objects(path, KINDS_READ):
@@ -393,14 +402,15 @@ class Reader:
     def count(self, reply, tokens, real, think):
         """One reply into the totals, once per id over all files."""
         total, ident, day, agent = self.total, reply["id"], reply["day"], reply["agent"]
+        if ident is None:  # it goes by its place in the file, so a lost one is missed and a new one is told from it
+            self.nameless += 1
+            ident = "%s#%d" % (self.file, self.nameless)
         if ident in total.ids or not real + tokens["out"]:
             return
         if day is None:
             total.damaged += 1
             return
-        if ident is not None:
-            total.ids.add(ident)
-            total.mine.append(ident)
+        total.note(ident)
         total.replies += 1
         bucket = total.bucket(reply["model"], reply["usage"].get("speed"), real)
         total.add((day, reply["model"], agent, SOURCE, bucket, self.folder), tokens, 1)
@@ -414,8 +424,7 @@ class Reader:
         self.missed(day, scope, tokens)
         if not scope:
             self.facts["peak"] = max(self.facts["peak"], real)
-        if self.worker and not self.launched:
-            self.launched = True
+        if self.worker and total.note(self.file):
             total.launches[day, agent] += 1
 
     def shares(self, seen, real, agent):
@@ -470,6 +479,8 @@ def codex_id(path):
 
 
 def read_codex(total, path):
+    """One Codex file. Its replies have no ids: each goes by its time, so a file that stands in both stores counts once."""
+    at = collections.Counter()
     for event in band.codex(path):
         if event is None:
             total.damaged += 1
@@ -479,6 +490,9 @@ def read_codex(total, path):
         if day is None:
             total.damaged += 1
             continue
+        at[stamp] += 1
+        if not total.note("%s#%s#%d" % (codex_id(path), stamp, at[stamp])):
+            continue
         total.replies += 1
         model = spend_counts.model_name(model)
         bucket = total.bucket(model, None, tokens["in"] + tokens["cache_read"])
@@ -525,7 +539,7 @@ def record_of(key, one):
 def current(entry, sig, record, tag):
     """Whether a conversation is kept unread: its files as they were, its counts sound and, for a run with a price module,
     priced by these rates."""
-    if not entry or entry["sig"] != sig:
+    if not entry or entry["sig"] != sig or entry["tokens"] != spend_counts.tokens(record):
         return False
     if entry["empty"]:
         return True
@@ -563,15 +577,14 @@ def read_one(total, key, paths, sig, entry, old):
     one = one_pass(total, key, paths)
     record, ids = record_of(key, one), one.mine
     title = next((facts["title"] for facts in one.facts.values()), "") or (entry["title"] if entry else "")
-    # a Codex file has no reply ids: its tokens tell
-    if old and (set(known) - set(ids) or (shut or key[0] == "codex") and spend_counts.tokens(old) > spend_counts.tokens(record)):
+    if old and (set(known) - set(ids) or shut and not known and spend_counts.tokens(old) > spend_counts.tokens(record)):
         total.ids.difference_update(ids)
-        total.ids.update(known, [None])  # None: a reply with no id cannot be told from a counted one
+        total.ids.update(known)
         more = one_pass(total, key, paths) if known else None
-        total.ids.discard(None)
         record, ids = spend_counts.joined(old, more and record_of(key, more)), known + (more.mine if more else [])
+    shut |= shut_files(paths)  # one may be shut since
     return record, {"sig": [row for row in sig if row[0] not in shut], "ids": ids, "title": title, "damaged": one.damaged,
-                    "tag": "", "empty": record is None}
+                    "tag": "", "empty": record is None, "tokens": spend_counts.tokens(record)}
 
 
 def tallied(total, state, records, unread):
@@ -593,6 +606,8 @@ def read_own(total, base, path):
     for key in set(state) & set(records):  # those read now too: a fork must not take their replies
         total.ids.update(state[key]["ids"])
     total.kept = len((set(state) | set(records)) - set(todo))
+    if path and todo and not spend_counts.write_state(path, state):
+        path = None  # counts saved without their state would be added again at the next run: this one keeps nothing
     total.read_now, unwritten = sum(len(sigs[key]) for key in todo), {}
     for key in todo:
         before = state.get(key)
diff --git a/forge/tools/spend_counts.py b/forge/tools/spend_counts.py
index c5a1bd19f..c07f50713 100644
--- a/forge/tools/spend_counts.py
+++ b/forge/tools/spend_counts.py
@@ -3,6 +3,7 @@
 computer, `shared/<device>/` as fetched from the others), what this computer has read (`state.json`) and its setting. It reads
 no transcript. A counts file holds numbers, days, a session id and the names of models, agents and transcript folders: no word
 of a conversation. Of the copies of one conversation exactly one is counted, whole."""
+import collections
 import contextlib
 import datetime
 import glob
@@ -157,8 +158,13 @@ def joined(old, more):
     """The counts of a conversation with those of its new replies added; `more` is None when there are none."""
     if not more:
         return old
-    return dict(old, peak=max(old["peak"], more["peak"]), compactions=max(old["compactions"], more["compactions"]),
-                **{name: old[name] + more[name] for name in TABLES})
+    got = dict(old, peak=max(old["peak"], more["peak"]), compactions=max(old["compactions"], more["compactions"]))
+    for name, kinds in TABLES.items():
+        table, named = collections.defaultdict(list), kinds.index("n")  # the counts stand last in each row
+        for row in old[name] + more[name]:
+            table[tuple(row[:named])].append(row[named:])
+        got[name] = [list(key) + [sum(column) for column in zip(*counts)] for key, counts in table.items()]
+    return got
 
 
 def choose(candidates):
@@ -199,7 +205,7 @@ def save(path, session, record, files):
 def entry_ok(e):
     return (isinstance(e, dict) and all(isinstance(e.get(k), t) for k, t in (("sig", list), ("ids", list), ("title", str),
                                                                                ("tag", str), ("empty", bool)))
-            and natural(e.get("damaged")) and all(isinstance(i, str) for i in e["ids"])
+            and natural(e.get("damaged")) and natural(e.get("tokens")) and all(isinstance(i, str) for i in e["ids"])
             and all(isinstance(s, list) and len(s) == 3 and isinstance(s[0], str) for s in e["sig"]))
 
 
@@ -217,8 +223,9 @@ def read_state(path):
 
 
 def write_state(path, state):
+    """False when it could not be written."""
     got = {"%s:%s" % key: e for key, e in state.items()}
-    memory.write_atomic(os.path.join(path, "state.json"), json.dumps({"form": FORM, "conversations": got}))
+    return memory.write_atomic(os.path.join(path, "state.json"), json.dumps({"form": FORM, "conversations": got}))
 
 
 def rates_tag(rates, module):
````
