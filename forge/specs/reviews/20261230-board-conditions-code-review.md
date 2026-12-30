# Code review: board conditions (card L-749ZSB, commit aaea7936e, task t-11667ZSB)

verdict: blocker

failure_class: spec (section A says "the store is the one the write judges"; a card finished by the facts is still open in it). One blocking finding (F1), two to fix in the same round (F2, F3). All three have a tested patch below.

A, a lead's condition names a card: blocker -- a card already done by the facts is taken as "not closed", and then nothing shows the condition met (F1)
B, `waits_for`: fit_with_fixes -- the owner's answered question still says "Waits for you" (F2)
C, first column and idea mark: fit -- text, key and mark as the spec says; how it looks is the Lead's

## Findings

**F1. A condition that names a card the facts have finished is taken, and is never shown met.** Blocks. `forge/tools/worklist.py::condition_problems`.
- It reads the stored state. `writable` puts the computed state only on the record being written, so a named card that the page shows as done still reads as open.
- Run on a copy of the real list and journal: L-748CWD is stored `open`, computed `done`. `set L-685HXU --probe-action "ждёт L-748CWD" --probe-who lead` gives exit 0. The next read gives L-685HXU no line at all: `waits_closed` asks for a close later than the card's newest history entry, and the close is older. The `waits_for` line goes too, because a condition now stands.
- This is one of the five measured faults ("one had been met a day before"). It is ordinary today: three cards are stored live and computed done (L-707ZSB, L-746CWD, L-748CWD).
- Patch F1 asks `cardfacts.judge_all` about the named live cards; where main cannot be read the card counts as open, so nothing is refused on an unknown. It adds one more journal and git read to such a `set` (about 10 s for the whole call on this loaded machine; not timed without the patch).
- The patch also mends two texts. The door's third way, "give no condition", led nowhere for a card that has one; it now names `--state open`. The tool's usage text did not tell the new rule.

**F2. A question the owner has answered on the board still says "Ждёт вас".** Fix in the round. `forge/board/serve.py::snapshot`.
- Run: L-5A, kind question, for the owner. Before the answer it is in Questions and its line is "Ждёт вас". After a board answer Questions is empty, but the line stays until a session closes the card. An owner's card whose question is marked `resolved` does the same.
- The spec ends the line only at "an answer that closes the card", so the code follows it. The sentence shown to her is false all the same.
- Patch F2 takes the line off; the page `board.md` says so.

**F3. `set` drops a condition in silence beside `--state open`, `in_work`, `done` or `dropped`, and drops the words beside a date.** Fix in the round; older than this diff, same surface.
- Run: `set L-1 --state open --probe-action "ждёт L-2" --probe-who lead` prints `set L-1`, exit 0, and no condition is stored. `--redecide D --probe-action W --probe-who lead` stores the date only.
- No bad condition gets in this way, but a session that returns a held card with a start condition loses it. `owner-set` already refuses both forms.
- Patch F3 extends `unread_flags`, which was written for this same fault.

## Edges

1. Every road: holds, with F3. `set` with no state, `--state held`, and a take-over with `--state held` are refused on free words; a take-over alone is refused (the card is in work). `--state open|in_work` stores nothing. `add` has no such flag (argparse exit 2). `take` writes `in_work` only. `repeat` drops the old fields. `owner-set` is not judged, as the spec says.
2. Wrong refusals and wrong takes: F1. Refused with the door: a lower-case id, an id inside a path or a word, `L-2/L-2`. The reader uses the same `ID_RE` and could not see those met either. Taken: `L-2.md`, `«L-2».`, a t- id beside a card. Closed and unknown together: both are named.
3. Old free-text condition: holds. A note, priority, stage, place and `--for` pass and leave it. The same words said again are a new write and are refused.
4. `waits_for` against the other lines: holds. I ran the 54 `test_judge` rows with no `for` as lead and as architect: the state never differs, and only 5 rows gain the line, all open and with no line of what happens now. Rejected, left, accepted, live and returned keep their own line. `named` and `main_unread` may stand beside it: they are doubts, not the line of now.
5. The owner's question: in Questions and on the board before the answer; after it, F2.
6. Readers: hold. `serve.py::worded` is the only one that words a line. `digest.py` looks for `main_unread` only and gives the column key, not its name. `session_start.py`, `dispatch.py` and `journal.py` drop the lines. An older server sends no `idea`, so the page draws no mark; an older page ignores it.
7. `board.md`: true to the code, except "not closed" until F1 lands.
8. Rule texts: hold. COORDINATOR.md, CLOUD.md, BOOT.md and the skills do not tell how a condition is given (searched for `--probe`, `probe-who`, `redecide`, `--state held`; positive control: the same search finds `board.md` and CLOUD.md's `worklist.py set`). The one such text is the tool's usage (F1).
9. Another chat language: holds. The refusal is English, for agents; the page has both new lines and the mark in `ru` and `en`, and any other language gets `en`. `test_chat_language_decides_the_russian_checks` is green.

## Standing questions

- Tests (Q5): fit. Expected values come from the spec; the rows are not duplicates. No row covered a card done by the facts (F1) or an answered question (F2); the patches add them.
- DUPLICATION AND CONSISTENCY (Q6): fit. `ID_RE` and `CARD` are reused. `cardfacts.waits_closed` also takes ids out of the words, but keeps t- ids; it is one expression, no second parser.
- CODE QUALITY (Q7): none found (functions of the diff read whole; complexity at most 16, limit 20).
- One road (Q12): fit. No project or language name in the code; texts are data rows.
- VARIETY and otherwise (Q10, Q11): fit. An unknown `for` gives no line; an unread main blocks nothing; a language with no column gets English.
- Seams (Q3): fit, additive. `git merge-tree` with origin/main is clean.
- Ratchets (Q9): not judged. The branch is not pushed and has no pull request, so no CI run exists. Request: a draft pull request before the merge.
- Builder's `similar:` and `friction:` lines: agree with the diff.

class completeness: walked the writers of a condition (set, held, take-over, add, take, repeat, owner-set), the stored against the computed state, the siblings of a dropped flag, and the readers of the lines. `reason` and `question` are no waits that a card returns by; the question's own case is F2.

replacement texts: F1, F2, F3 re-read; not re-read: none. Traced inputs: F1 -- open, held, done by the facts, closed, unknown, mixed, and no git; F2 -- question open, answered, resolved, and a card with no question; F3 -- each state with a condition, a date with words, held.

## Trail

- Control on aaea7936e, clean clone: test_worklist.py by `-k` 29 passed; test_cardfacts.py `-k judge` 59 passed; test_serve.py by `-k` 26 passed. The whole test_worklist.py was not run.
- probe 1 (`condition_problems` call removed from `set_checks`): outcome: killed, 8 failed.
- probe 2 (`state != "open"` removed from `waits_for`): outcome: killed, row "owner, held".
- probe 3 (column test removed from `task["idea"]`): outcome: killed.
- Patches: each applies alone and all three together on aaea7936e. The new test lines are red on the old code (4 failed). With all three: test_worklist.py by `-k` 64 passed (last run, 241.57s); test_serve.py 66 passed; complexity `condition_problems` 17, `snapshot` 18, `unread_flags` 9; `product_docs.py blocks` 0 different.
- On the copy of the real list with F1: naming L-748CWD alone is refused as "met already"; with the open L-733ZSB beside it, taken.
- The reviewed worktree is unchanged (`git status --porcelain` empty); this repository's `worklist.yaml` was only copied.

## Patches

### F1

```diff
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index a094fc9a1..aea86afa9 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -1770,6 +1770,7 @@ def test_facts_in_one_repository(box):  # expected from: the node's one real rep
     g("branch", "-q", "-D", "w/t-1")
     assert "%s done" % card in box("list", "--all")[1]
     assert wl.read_now(box.root)[1][waits] == [{"key": "waits_closed", "id": live}]  # the store does not say that it is done
+    assert "met already: " + live in box("set", waits, "--probe-action", "после " + live, "--probe-who", "lead")[1]  # nor to a write
     with open(os.path.join(box.root, ".git", "shallow"), "w") as fh:
         fh.write(g("rev-parse", "HEAD") + "\n")
     assert {"key": "main_unread"} in wl.read_now(box.root)[1][waits]
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index 4af73db4d..ecbf75777 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -12,7 +12,8 @@ worklist.py set L-n [--state S] [--probe-action A --probe-who W | --redecide D]
     [--for F] [--priority P] [--release R] [--note N] [--take-over --reason R] [--title-ru T] [--note-ru N] [--feature F]
     [--milestones K[,K]|none] [--doc PATH|none] [--stage S] [--question -] [--resolve TEXT] [--before ID | --after ID]
     --probe-action with no --state: what an open card waits for, or a held one anew, in Russian (the owner reads it on the card);
-    a wait names the record it waits for here (check --base reads this field); with --redecide name it in --note-ru (--note goes to history, which is not read)
+    a wait names the record it waits for here (check --base reads this field),
+    and with --probe-who lead one that is not closed; with --redecide name it in --note-ru (--note goes to history, which is not read)
 worklist.py owner-set L-n [--state held|open|dropped] [--probe-action A | --redecide D] [--reason R] [--priority P1|P2|P3|none]
     [--release yes|no] [--milestones K[,K]|none] [--before ID | --after ID] (--word W-n | --by pane)
     a card in work or done takes no state here: its session does that
@@ -1076,20 +1077,23 @@ def set_condition(rec, a, session, ts, root):
     held_fields(rec, a, session, ts, root)
 
 
-def condition_problems(a, rec, data):
+def condition_problems(a, rec, data, root):
     """[] or the one refusal of a lead's condition a `set` would write that names no card able to close: in free words nothing
-    showed it met, and such cards stood wrong. The write alone judges; another who, and owner-set, say when themselves."""
+    showed it met, and such cards stood wrong. A named card the facts finished is closed, as the page shows it, though the store
+    does not say so yet. The write alone judges; another who, and owner-set, say when themselves."""
     if not (a.probe_who == "lead" and a.probe_action and not a.redecide and a.state in (None, "held")):
         return []
-    states = {r["id"]: r["state"] for r in data["records"]}
     named = [i for i in dict.fromkeys(cardfacts.ID_RE.findall(a.probe_action)) if i != rec["id"] and re.fullmatch(cardfacts.CARD, i)]
-    if any(i in states and states[i] not in words.CLOSED for i in named):
+    live = [r for r in data["records"] if r["id"] in named and r["state"] not in words.CLOSED]
+    if any(fields.get("state") != "done" for fields, _ in cardfacts.judge_all(root, live, data["records"]).values()):
         return []
-    unknown, shut = [i for i in named if i not in states], [i for i in named if i in states]
+    known = {r["id"] for r in data["records"]}
+    unknown, shut = [i for i in named if i not in known], [i for i in named if i in known]
     why = (["the list holds no " + ", ".join(unknown)] if unknown else []) + (
         ["closed, so met already: " + ", ".join(shut)] if shut else [])
     return ["a lead's condition names another card that is not closed (%s); door: name the card it waits for (L-<n>), or give a date "
-            "(--redecide), or give no condition, since the card's own work holds nothing back" % ("; ".join(why) or "none is named")]
+            "(--redecide), or give no condition (--state open takes an old one off), since the card's own work holds nothing back" % (
+                "; ".join(why) or "none is named")]
 
 
 def held_fields(rec, a, session, ts, root):
@@ -1234,7 +1238,7 @@ def set_checks(root, rows, data, rec, a, ts, owned):
         attempt(bad, state_fields, dict(rec), a, session, ts, root)
     elif not a.state and condition_given(a):
         attempt(bad, set_condition, dict(rec), a, session, ts, root)
-    bad += condition_problems(a, rec, data)
+    bad += condition_problems(a, rec, data, root)
     if a.note:
         attempt(bad, text_check, a.note)
     if a.for_:
```

### F2

```diff
diff --git a/forge/board/serve.py b/forge/board/serve.py
index ca79d58aa..1714c6e16 100644
--- a/forge/board/serve.py
+++ b/forge/board/serve.py
@@ -233,6 +233,14 @@ def card(r, rows, words, responses, rank, order):
     return task
 
 
+def answered(tasks, questions, nows):
+    """Take the line `waits for you` off a card whose question she has answered and no session has closed yet."""
+    asked = {q["id"] for q in questions}
+    for t in tasks:
+        if t["question"] and t["id"] not in asked and {"key": "waits_for", "who": "owner"} in nows.get(t["id"], []):
+            t["now"] = None
+
+
 def snapshot(work=None):
     records, rows, stamp = work or read_work()
     records, nows = facts(records, stamp)
@@ -263,6 +271,7 @@ def snapshot(work=None):
     for q in questions:
         q["key"] = version(json.dumps([q["id"], q["text"], q.get("context")]).encode())
     questions = [q for q in questions if (q["id"], q["key"]) not in closed]
+    answered(tasks, questions, nows)
     # the computed states too: a click on a card whose state moved meanwhile is stale; a new time or `left` refuses nothing
     revision = version(stamp + word_bytes + json.dumps([r["state"] for r in records]).encode())
     return dict(lang=code, texts=texts, epics=rows["epics"] + [unsorted(texts)], milestones=milestones, past=past, tasks=tasks, backlog=backlog, questions=questions,
diff --git a/forge/docs/board.md b/forge/docs/board.md
index afb8f123f..a59e0227d 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -79,7 +79,7 @@ and translate it, for a text the column lacks shows as its key. Your cards, epic
 A card says what is happening with it: who is at it and since when, that the work waits to be accepted, what was left
 after the last acceptance, or that finished work was not found in the main version. Times are those of the computer that
 serves the page. An open card that is for you or for the Architect, with no condition and nothing else happening to it,
-says that it waits for you or for the Architect.
+says that it waits for you or for the Architect. A question that you have answered no longer says so, even while its card is open.
 
 The column **Not started** holds every open card with no spec, bugs and decided tasks too. A card there that is an idea, by its
 kind or its stage, shows the word **Idea**.
diff --git a/forge/tests/test_serve.py b/forge/tests/test_serve.py
index a1cd21fc0..b360990c3 100644
--- a/forge/tests/test_serve.py
+++ b/forge/tests/test_serve.py
@@ -115,6 +115,9 @@ def test_snapshot_from_store(monkeypatch, tmp_path):
     assert (tasks["L-4A"]["condition"], tasks["L-3A"]["condition"]) == ("выйдет релиз", None)
     assert sorted(i for i, t in tasks.items() if t["idea"]) == ["L-4A", "L-7A"]  # by stage, by kind; L-3A is in another column
     assert tasks["L-5A"]["now"] == "Ждёт вас"
+    said = dict(word("W-1", "2026-01-01"), carrier=serve.answers.BOARD_ANSWER + "task=L-5A&mode=answer&question=" + [x["key"] for x in got["questions"] if x["id"] == "L-5A"][0])
+    (tmp_path / "forge" / "owner-words.yaml").write_text(__import__("words").render([said]), encoding="utf-8")
+    assert [t["now"] for t in serve.snapshot()["tasks"] if t["id"] == "L-5A"] == [None]  # answered, not closed yet
     key = serve.version(json.dumps(["L-3A", "ask", "c"]).encode())
     assert sorted((x["id"], x["key"] if x["id"] == "L-3A" else 0) for x in got["questions"]) == [("L-3A", key), ("L-5A", 0)]
     assert [(x["text"], x["context"]) for x in got["questions"] if x["id"] == "L-5A"] == [("Пять?", "Почему")]  # never the agents' English text
```

### F3

```diff
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index a094fc9a1..e578da686 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -468,7 +468,8 @@ def test_repeat_reopens(box):  # K2 and plan record 22:20: a repeat moves a reco
     (["--state", "held", "--probe-action", "замер готов", "--probe-who", "ci:tests"], None),
     (["--state", "held", "--probe-action", "look", "--probe-who", "lead"], "no Russian"),
     (["--commit", "abc1234"], "--commit is read only"), (["--answer", "W-1"], "--answer is read only"),  # t-11052BVJ E1-E3
-    (["--reason", "r"], "--reason is read only")])
+    (["--reason", "r"], "--reason is read only"), (["--state", "open", "--redecide", "2027-01-05"], "--redecide is read only"),
+    (["--redecide", "2027-01-05", "--probe-action", "ждём", "--probe-who", "lead"], "not both")])
 def test_state_required_fields(box, args, said):
     a = box.add()
     before = box.store()
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index 4af73db4d..9a18e9a81 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -1216,12 +1216,18 @@ def set_gap(rows, rec, a, owner=False):
 
 
 def unread_flags(a):
-    """A form problem per state field given with no --state: it was dropped in silence (measured on L-641HJZ)."""
+    """A form problem per state field the call would drop in silence: one given with no --state (measured on L-641HJZ), a condition
+    beside a state that holds none, words beside a date."""
+    both = ["pass --probe-action or --redecide, not both"] if a.probe_action is not None and a.redecide is not None else []
+    if a.state in STATES and a.state != "held":
+        given = {"--probe-action": a.probe_action, "--probe-who": a.probe_who, "--redecide": a.redecide}
+        return both + ["%s is read only with --state held, or with no --state on an open or held card (--state %s drops it)" % (f, a.state)
+                       for f, v in given.items() if v is not None]
     if a.state:
-        return []
+        return both
     given = {"--commit": a.commit, "--answer": a.answer, "--reason": None if a.take_over else a.reason}  # take_over reads it
-    return ["%s is read only with --state (alone it is dropped): add --state <state>, the record's own state to rewrite its fields" % f
-            for f, v in given.items() if v is not None]
+    return both + ["%s is read only with --state (alone it is dropped): add --state <state>, the record's own state to rewrite its fields" % f
+                   for f, v in given.items() if v is not None]
 
 
 def set_checks(root, rows, data, rec, a, ts, owned):
```

