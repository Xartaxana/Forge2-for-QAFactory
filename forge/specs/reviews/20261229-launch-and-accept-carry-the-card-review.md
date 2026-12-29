# Verdict t-11503ZSB: the launch and the accept carry the card (node N2, t-11495ZSB)

Reviewed: 42823d4d1 on `w/t-11495ZSB`, diff `89b94ef09...42823d4d1`. The tree was read only; every probe ran in clones of my own.

node N2: blocker -- F1 and F2 block; the ready patch at the end mends F1 to F8
failure_class: spec (F1, F2 and F5 follow its literal words), capability (F3, F4, F6 to F8)

## Findings

Every fix is in the patch. "Blocks" is about the merge; the others are fixed in the same round.

**F1, blocks. A card closed before the accept leaves no honest accept.** `journal.py::word_problems`, `done_problems`. Input: a builder's task with `work: L-3`, and L-3 set `done` by hand meanwhile. Without a flag: `accept of t-90001 needs --done L-3 or --left ...`. With `--done L-3`: `the card is done; worklist.py list names the cards`. What remains is a false `--left` or reopening a finished card. Section 2 of the spec refuses a closed card in `--done` and does not say what the task's own closed card owes. Patch: no word is owed when the own card is closed, and the refusal says `leave it out`. This departs from the letter of section 2, so the decision is the Lead's.

**F2, blocks. A critic's `none` erases the builder's card.** `dispatch.py::earlier_work`. Input: builder `--work L-495LOQ`; critic `--task` with `--work "none -- review"`; builder `--task` with no flag. The third line got `none -- review`, and by `task_card` the accept then asks for nothing. The node's own edge says a critic's prepare does not erase `work`. The road is common: 85 tasks since 1 December were prepared for a builder, then another role, then a builder again (count over the live journals by `ts` and `role`; how many would carry an explicit `none` is unknown, the flag is new). Patch: the newest value of the same role first, else of any role.

**F3, before merge. The ready flags run together when the call has a second fault.** `dispatch.py::missing_work`. Input: no `--work` and a newline in `--dod`. `words.refusal_text` turns each newline of a problem into a space, so all five cards print as one line. Patch: the flags are printed below the refusal, one a line.

**F4, before merge. `--left` is accepted where it says nothing or contradicts.** `journal.py::word_problems`. (a) A task with `none -- x` and `--left`: exit 0, the text is stored and belongs to no card. (b) A critic's task on L-1 with `--done L-1 --left ...`: exit 0, both stored, while section 2 forbids that pair with no word on the role. Patch: both are refused before the run.

**F5, before merge. The door does not send to the owner on the one live card she held.** `dispatch.py::held_by_word`. L-252JGZ has the note "held on the owner's word of 29.12.2026 in the Lead's chat"; the refusal prints a bare `set L-252JGZ --state open`. The spec names only a `W-` id and `pane`. Of the 6 held cards none has either in its last state entry. Patch: the word `owner` counts too.

**F6, before merge. A refused card shows one door of three.** `dispatch.py::card_problems`. `--task` with no flag, card closed meanwhile: `--work L-698CWD: the card is done; worklist.py set L-698CWD --state open`. The caller typed no `--work`, and a reviewer needs no reopening. Patch: says it is the task's earlier value, and names another card or `none -- <why>`.

**F7, before merge. The queue is computed a second time.** `dispatch.py::missing_work` repeats the filter and the sort of `worklist.py::queue_rank`. Same place: an empty list with no rows file refuses the launch (`rows file ...: No such file or directory`), though no card can be asked for. Patch: `queue_rank`, and the rows are read only when a card is live.

**F8, before merge. Three rules of the node have no row; all three mutants survived** (Probe). Patch: rows for each, and for F1 to F7.

## Verdict lines

- Q1 fit to the spec: fit_with_fixes -- F2, F3, F4; the rest of section 2 and both tables of N2 hold.
- Q2 silent points: fit_with_fixes -- F1, F5, F6. Agreed: open cards when none is in work; `--done` on a held card; `text_problems` on `--left`; a milestone as a card (`worklist.py set --state done` takes one too). An own question card can truthfully say `--left`: the answer is what is left.
- Q3 seams: fit -- additions only; `replay.py` one argument; the merge with origin/main 01f139289 has no conflict (`git merge-tree`).
- Q4 class: fit_with_fixes -- both doors of `work` (launch, accept) and both flags walked.
- Q5 tests: fit_with_fixes -- F8. Expected values come from the spec; the refusal rows prove the command did not run. Volume with the patch: 120 test lines added, 167 code lines. No duplicate row, no new file.
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- F7. Others, none found: grepped `queue_key|is_queued`, `split(",")`, `refusal_text`, `== "prepare"`; `owner_ids_value` splits ids of another kind and refuses empties.
- Q7 CODE QUALITY: fit -- longest new function 17 lines, nesting at most 2. What can go: nothing in the diff but the lines of F7. `dispatch.py::refusal` has a test as its only caller; it was so before.
- Q8 hygiene: fit -- the patch adds no CR.
- Q9 ratchets: not judged -- the branch has no pull request, so no CI run exists; the builder's `ci.py --local` exit 0 is his. Request: a draft pull request after the patch.
- Q10 invariants: fit -- the forge has no frame spec. VARIETY: fit_with_fixes -- F1 stopped an accept with no door.
- Q11 judgment in code: fit -- code asks for the word and never decides it.
- Q12 one road: fit -- one writer of both lines, `journal.write`; no language, project or host by name; the chat language comes from the data file.
- factory node: not owed -- nothing under `factory/`.
- otherwise: fit_with_fixes -- `--work`: a closed card (F1, F6), a question, a milestone; `--left`: a task with no card (F4); the hold note: "owner" (F5); the list: empty with no rows (F7).
- docs: fit -- `docs: none` names node N4 for `journal.md`. `forge/docs/roles.md` shows `new` with no `--work` and stands in no node's owns: it goes into N4's. It is true in a new project until its first live card.

class completeness: axis 1. Writers: `journal.write` alone (`dispatch.py::prepared` calls it). Readers of the two lines (`calibration.py`, `retro.py`, `trail.py`, `worklist.py`, `journal.scan`) take named keys, so a new key passes. Neighbours: second fault, second role, closed or absent card, no list, broken list.

## The edges of the dispatch

1. Live list, no flag: exit 2, five cards in work, no line written; each of the five flags then passed, exit 0.
2. After a critic's: F2. After none: asked. Card closed meanwhile: refused, F6.
3. A refused accept runs nothing and writes nothing; a repeat is judged anew. An accepted task cannot be prepared again (`vet_launch`), so "a second accept is asked nothing" opens no hole.
4. F4. Two cards are stored as a list. Another session's card passes, as section 2 wants.
5. `head` is `refs/heads/w/<task>`: a linked worktree shares it; absent or renamed: no field, and the `owns check` line says `no branch`. A rebuilt branch and a cloud branch of another name are rule 2's second test, N3.
6. No list: not asked. Broken list or conflict marker: refused with the reader's text, for `none -- x` too. Empty list: F7.
7. No hook, skill or cloud page calls `new` or `accept` by code; `replay.py` is mended. Texts that name them get the door from the refusal and from `form`.
8. Old line with no `work`: accept asks nothing, a second prepare asks for the flag.
9. "N3" is refused, one Russian letter in an English text passes: the existing judge's rule, not this node's.
10. In process, on a copy of the live stores (15,033 journal entries): `--work` 0.05 to 0.10 s, `--task` with no flag 0.6 to 0.7 s (a second journal read, before the lock), `--done` 0.4 to 0.5 s. Whole calls, base against head, differ by less than their own spread.
11. Q7.

## For N3 (its spec, not this merge)

Section 3, `collect`: "The card is the `work` field alone" does not say which line of a task with two roles. Text: "The card of a task is `journal.task_card`: the `work` of its newest builder `prepare`, else of its newest `prepare` of another role." 40 tasks since 1 December have a builder's prepare and a newer one of another role.

replacement texts: F1 to F8, the N3 sentence re-read; not re-read: none

## Probe

`mutate_once.py` in a clean clone of 42823d4d1; every control run green, the tree clean after.

| mutant | outcome |
|---|---|
| `task_card`: the newest prepare of any role counts | survived |
| `missing_work`: open cards beside those in work, `shown = live` | survived |
| `earlier_work`: the oldest value instead of the newest | survived |

The patch's rows `critic after`, `test_the_ready_flags_...` and the longer `test_a_second_prepare_keeps_the_card` are written against these three. That they kill them is read from the code, not run: the limit of three runs was spent.

## Trail

- Read: the spec whole, the report whole, the diff whole; `journal.py` write, judge, witness, task_tree, vet_launch, vet_issued, vet_fields; `dispatch.py` new, prepared, form_problems, refusal; `worklist.py` read_store, text_problems, queue_rank, load_rows, chat_language; `words.py::refusal_text`; docs `journal.md` and `roles.md` in part.
- Control on the reviewed tree: `-k "card or second_prepare"` on both test files, `30 passed, 234 deselected in 75.59s`.
- 16 accept cases before and after the patch; the launches of F2, F3, F5 and of the empty list too; F6 by its test rows and its text only.
- The patch applied by `git apply` on a fresh clone of 42823d4d1. On the patched tree: `test_dispatch_checks.py` 141 passed; `test_journal_dispatch.py` 130 passed; `test_dispatch_line.py` and `test_dispatch_paths.py` 251 passed.
- `test_writers_model.py` on the patched tree, beside three other test runs: 48 passed, 2 FAILED (`test_traces[nosession]`, `[nowait]`). The two traces played alone: `not judged ... the calls did not land in one second in 5 tries`, exit 2. Played again after the hand-back: patched tree `nowait` ok (52.6 s), `nosession` not judged a second time; reviewed tree `nosession` ok (42.8 s), `nowait` not judged. Three more plays of `nosession` (patched, reviewed, patched) hit a cap of 58 s. No play showed a red step, and the likely cause is the speed of this machine, but `nosession` has no green run on the patched tree. Owed after the patch: this file run alone, or CI. `test_token_tools.py` was not run on the patch.
- Inputs traced through the patch: typed, kept, missing and `none` values; own card open, held, closed, absent; builder, critic, no card; one fault and two; empty list.

## The patch

Applies on 42823d4d1 with `git apply`. It is the text between the fences.

```diff
diff --git a/forge/tests/test_dispatch_checks.py b/forge/tests/test_dispatch_checks.py
index 4139767cc..7e18b8425 100644
--- a/forge/tests/test_dispatch_checks.py
+++ b/forge/tests/test_dispatch_checks.py
@@ -416,10 +416,11 @@ def test_a_text_gets_its_page_and_rules(tpl, tmp_path, capsys, role, paths, page
 
 
 def listed(tpl, root, records=None):
-    """A copy of the repo at root with a work list: L-1 open, L-2 held on a recorded word, L-3 done, L-4 held by a session."""
+    """A copy of the repo at root with a work list: L-1 open, L-2 held on a recorded word, L-3 done, L-4 held by a session, L-5 held on the owner's word."""
     shutil.copytree(tpl, root)
     seeded(root)
-    cards = [("L-1", "open", ""), ("L-2", "held", "held on W-5"), ("L-3", "done", ""), ("L-4", "held", "waits for the oven")]
+    cards = [("L-1", "open", ""), ("L-2", "held", "held on W-5"), ("L-3", "done", ""), ("L-4", "held", "waits for the oven"),
+             ("L-5", "held", "held on the owner's word")]
     records = records or [{"id": i, "kind": "task", "topic": "t", "text": "x", "title_ru": "title of " + i, "source": "s", "created": "2026-11-01", "state": s,
                            "history": [{"date": "2026-11-02T00:00:00Z", "from": "open", "to": s, "note": n}]} for i, s, n in cards]
     put(root, "forge/worklist.yaml", json.dumps({"schema": "worklist/1", "records": records}).encode())
@@ -440,6 +441,7 @@ def launched(root, capsys, args, role="builder"):
     ([], 2, "--work L-1   title of L-1", None),
     (["--work", "L-2"], 2, "ask the owner first, then worklist.py set L-2 --state open", None),
     (["--work", "L-4"], 2, "the card is held; worklist.py set L-4 --state open", None),
+    (["--work", "L-5"], 2, "ask the owner first, then worklist.py set L-5", None),
     (["--work", "L-3"], 2, "the card is done; worklist.py set L-3 --state open", None),
     (["--work", "L-9"], 2, "no such card", None),
     (["--work", "none"], 2, "needs a reason", None),
@@ -453,7 +455,9 @@ def test_new_ties_the_task_to_a_card(tpl, tmp_path, capsys, args, code, word, wo
 @pytest.mark.parametrize("shape, code, word", [("no list", 0, ""), ("broken", 2, "broken syntax"), ("all closed", 0, "")])
 def test_new_asks_for_no_card_where_none_can_be_named(tpl, tmp_path, capsys, shape, code, word):  # expected from: N2 edges; section 2
     root = listed(tpl, tmp_path / "r", [{"id": "L-3", "kind": "task", "topic": "t", "text": "x", "source": "s", "created": "2026-11-01", "state": "done"}])
-    if shape != "all closed":
+    if shape == "all closed":
+        os.remove(root / "forge" / "worklist-rows.yaml")
+    else:
         os.remove(root / "forge" / "worklist.yaml") if shape == "no list" else put(root, "forge/worklist.yaml", b"{")
     got, out, lines = launched(root, capsys, [])
     assert (got, [("work" in x) for x in lines]) == (code, [] if code else [False]) and word in out, out
@@ -462,5 +466,14 @@ def test_new_asks_for_no_card_where_none_can_be_named(tpl, tmp_path, capsys, sha
 def test_a_second_prepare_keeps_the_card(tpl, tmp_path, capsys):  # expected from: N2: --task with no --work; a critic's prepare does not erase it
     root = listed(tpl, tmp_path / "r")
     task = launched(root, capsys, ["--work", "L-1"])[2][0]["task"]
-    got, out, lines = launched(root, capsys, ["--task", task], role="critic")
-    assert (got, [x.get("work") for x in lines]) == (0, ["L-1", "L-1"]), out
+    for role, flag, want in [("critic", [], "L-1"), ("critic", ["--work", "none -- a review"], "none -- a review"), ("builder", [], "L-1"),
+                             ("builder", ["--work", "none -- b"], "none -- b"), ("builder", [], "none -- b")]:
+        got, out, lines = launched(root, capsys, ["--task", task, *flag], role=role)
+        assert (got, lines[-1].get("work")) == (0, want), (role, flag, out)
+
+
+def test_the_ready_flags_stand_one_a_line_beside_another_fault(tpl, tmp_path, capsys):  # expected from: section 2: at most five, in work
+    records = [{"id": "L-%d" % n, "kind": "task", "topic": "t", "text": "x", "title_ru": "title", "source": "s", "created": "2026-11-01",
+                "state": "open" if n == 1 else "in_work"} for n in range(1, 8)]
+    got, out, lines = launched(listed(tpl, tmp_path / "r", records), capsys, ["--worktree-base", "a\nb"])
+    assert (got, lines, [x for x in out.splitlines() if "--work L-" in x]) == (2, [], ["      --work L-%d   title" % n for n in range(2, 7)]), out
diff --git a/forge/tests/test_journal_dispatch.py b/forge/tests/test_journal_dispatch.py
index 9ae1862df..0e2fe7faf 100644
--- a/forge/tests/test_journal_dispatch.py
+++ b/forge/tests/test_journal_dispatch.py
@@ -454,6 +454,11 @@ LEFT = "ы" * 200  # the list's chat language is Russian; 200 is the spec's limi
     ("scout", [], 0, ""),
     ("none -- x", [], 0, ""),
     ("before this node", [], 0, ""),
+    ("closed card", [], 0, ""),
+    ("closed card", ["--done", "L-3"], 2, "leave it out"),
+    ("critic after", [], 2, "needs --done L-1"),
+    ("scout", ["--done", "L-1", "--left", "ы"], 2, "drop one"),
+    ("none -- x", ["--left", "ы"], 2, "t-1 has none"),
     ("accepted", [], 0, "already closed")])
 def test_accept_of_a_builders_card_says_what_is_left(tmp_path, capsys, shape, flags, code, said):
     import journal
@@ -461,8 +466,9 @@ def test_accept_of_a_builders_card_says_what_is_left(tmp_path, capsys, shape, fl
     cards = [("L-1", "task", "open"), ("L-2", "task", "in_work"), ("L-3", "task", "done"), ("L-4", "question", "open")]
     records = [{"id": i, "kind": k, "topic": "t", "text": "x", "source": "s", "created": "2026-11-01", "state": s} for i, k, s in cards]
     prep = {"ts": "2026-11-25T10:00:00Z", "task": "t-1", "event": "prepare", "note": "p", "role": "scout" if shape == "scout" else "builder",
-            "owns": ["fix.py"], **({} if shape == "before this node" else {"work": shape if shape.startswith("none") else "L-1"})}
-    old = [prep] + [{"ts": "2026-11-25T11:00:00Z", "task": "t-1", "event": "accept", "note": "first"}] * (shape == "accepted")
+            "owns": ["fix.py"], **({} if shape == "before this node" else {"work": shape if shape.startswith("none") else "L-3" if shape == "closed card" else "L-1"})}
+    old = [prep] + [{**prep, "ts": "2026-11-25T10:30:00Z", "role": "critic", "work": "none -- a review"}] * (shape == "critic after")
+    old += [{"ts": "2026-11-25T11:00:00Z", "task": "t-1", "event": "accept", "note": "first"}] * (shape == "accepted")
     for rel, text in [*helpers.data_file(chat_language="ru").items(), ("bakery/s.yaml", helpers.SECRET_TABLE),
                       ("forge/worklist.yaml", json.dumps({"schema": "worklist/1", "records": records})),
                       ("logs/journal/o.jsonl", "".join(json.dumps(x) + "\n" for x in old))]:
diff --git a/forge/tools/dispatch.py b/forge/tools/dispatch.py
index 0062ee715..5d3825170 100644
--- a/forge/tools/dispatch.py
+++ b/forge/tools/dispatch.py
@@ -522,21 +522,23 @@ def held_by(entries, task, owns, root):
     return judge_held((("open", live), ("closed", closed), ("dropped", dropped)), owns, root)
 
 
-def earlier_work(root, task):
-    """The `work` of the task's newest prepare line that holds one, else None."""
-    got = [o["work"] for o in (e[4] or {} for e in journal.load(root)[0]) if o.get("task") == task and o.get("event") == "prepare" and o.get("work")]
-    return str(got[-1]) if got else None
+def earlier_work(root, task, role):
+    """The `work` of the task's newest prepare line of this role that holds one (a critic's `none` is no word on the builder's
+    card), else of any role, else None."""
+    got = [(o.get("role"), str(o["work"])) for o in (e[4] or {} for e in journal.load(root)[0])
+           if o.get("task") == task and o.get("event") == "prepare" and o.get("work")]
+    return ([w for r, w in got if r == role] or [w for _, w in got] or [None])[-1]
 
 
 def held_by_word(rec):
-    """True when the entry that last changed the state cites a word or the pane: then the owner is asked before an open."""
+    """True when the entry that last changed the state cites a word, the owner or the pane: then the owner is asked before an open."""
     moves = [h for h in rec.get("history", []) if h.get("from") != h.get("to") and "field" not in h]
     note = str(moves[-1].get("note", "")) if moves else ""
-    return bool(re.search(r"(?<![A-Za-z0-9-])%s|\bpane\b" % journal.id_form("W"), note))
+    return bool(re.search(r"(?<![A-Za-z0-9-])%s|\bpane\b|\bowner\b" % journal.id_form("W"), note))
 
 
-def card_problems(given, records):
-    """Why the typed or earlier `--work` value may not be written, with its door."""
+def card_problems(given, records, kept=False):
+    """Why the typed or, `kept`, the earlier `--work` value may not be written, with its doors."""
     if given.split(" ")[0] == "none":
         return [] if re.fullmatch(r"none -- \S.*", given) else ["--work `none` needs a reason: `none -- <why>`"]
     rec = next((r for r in records if r["id"] == given), None)
@@ -545,38 +547,40 @@ def card_problems(given, records):
     if rec["state"] not in ("held", "done", "dropped"):
         return []
     ask = "ask the owner first, then " if rec["state"] == "held" and held_by_word(rec) else ""
-    return ["--work %s: the card is %s; %sworklist.py set %s --state open" % (given, rec["state"], ask, given)]
+    return ["--work %s%s: the card is %s; %sworklist.py set %s --state open, or name another card, or --work \"none -- <why>\"" % (
+        given, " (the task's earlier value)" if kept else "", rec["state"], ask, given)]
 
 
 def missing_work(root, records):
-    """The refusal of a launch with no card where a live queued card stands, with ready flags: cards in work, else open ones."""
+    """(problems, ready flags) of a launch with no card where a live queued card stands: the flags of cards in work, else of open
+    ones. They are printed below the refusal: words.refusal_text puts each problem on one line."""
     import worklist  # late, here and in work_of: worklist.py imports journal.py and this module is loaded by hooks
     from words import CLOSED
+    if all(r["state"] in CLOSED for r in records):  # an empty list needs no rows file
+        return [], ""
     try:
-        rows = worklist.load_rows(root)
+        rank = worklist.queue_rank(records, worklist.load_rows(root))
     except worklist.Refuse as exc:
-        return [str(exc)]
-    order = worklist.milestone_order(records)
-    live = sorted((r for r in records if r["state"] not in CLOSED and worklist.is_queued(r, rows)), key=lambda r: worklist.queue_key(r, order))
+        return [str(exc)], ""
+    live = sorted((r for r in records if r["id"] in rank), key=lambda r: rank[r["id"]])
     if not live:
-        return []
+        return [], ""
     shown = [r for r in live if r["state"] == "in_work"] or [r for r in live if r["state"] == "open"]
     flags = "".join("\n      --work %s   %s" % (r["id"], r.get("title_ru") or " ".join(r["text"].split())[:80]) for r in shown[:FLAGS_MAX])
-    return ['missing: work -- name the card this task moves, or --work "none -- <why>"' + flags]
+    return ['missing: work -- name the card this task moves, or --work "none -- <why>"'], flags
 
 
 def work_of(a):
-    """(the `work` of the prepare line, problems). No list in the root: no flag is asked and no field written."""
+    """(the `work` of the prepare line, problems, ready flags). No list in the root: no flag is asked and no field written."""
     import worklist
     data, err = worklist.read_store(a.root)
     if data is None:
-        return None, [err] if err else []
-    given = getattr(a, "work", None)
-    if given is None and a.task:
-        given = earlier_work(a.root, a.task)
+        return None, [err] if err else [], ""
+    typed = getattr(a, "work", None)
+    given = earlier_work(a.root, a.task, a.role) if typed is None and a.task else typed
     if given is None:
-        return None, missing_work(a.root, data["records"])
-    return given, card_problems(given, data["records"])
+        return (None, *missing_work(a.root, data["records"]))
+    return given, card_problems(given, data["records"], typed is None), ""
 
 
 def form_problems(a):
@@ -593,7 +597,7 @@ def form_problems(a):
             step()
         except journal.Refused as exc:  # the root is judged though the session refused
             bad.append(str(exc))
-    a.work, problems = work_of(a)
+    a.work, problems, a.flags = work_of(a)
     return bad + problems
 
 
@@ -654,7 +658,7 @@ def refusal_text(items):
 def refusal(a):
     """The text refusing the flags of `new` before the journal is touched (exit 2), else None."""
     bad = form_problems(a)
-    return refusal_text(bad) if bad else None
+    return refusal_text(bad) + a.flags if bad else None
 
 
 def joined(values):
@@ -1377,7 +1381,7 @@ def new(a):
     if any(not o.strip() for o in a.owns) or any(r == "." for r in owns_forms(a, "", bases)[0]):
         soft.append("--owns holds an empty entry; give a path or leave --owns out")
     if bad or soft:
-        print(refusal_text(bad + soft))
+        print(refusal_text(bad + soft) + a.flags)
         return 2 if bad else 1
     ctx = context_of(a, bases)
     if a.dod and not TICKS.search(a.dod):
diff --git a/forge/tools/journal.py b/forge/tools/journal.py
index cfe946a31..a4b68e47b 100644
--- a/forge/tools/journal.py
+++ b/forge/tools/journal.py
@@ -964,14 +964,22 @@ def judge(a, loaded, held, issued):
     return a.task or "", extra, repeat_line(a, entries)
 
 
-def task_card(entries, task):
-    """The card of the task's newest builder prepare line; "" with none, `none -- <why>`, or a line from before `work`."""
+def task_card(entries, task, roles=ASKED):
+    """The card of the task's newest prepare line of these roles; "" with none, `none -- <why>`, or a line from before `work`."""
     works = [o.get("work") for o in (e[4] or {} for e in entries)
-             if o.get("task") == task and o.get("event") == "prepare" and o.get("role") in ASKED]
+             if o.get("task") == task and o.get("event") == "prepare" and o.get("role") in roles]
     card = str(works[-1] or "") if works else ""
     return card if re.fullmatch(id_form("L"), card) else ""
 
 
+def closed_card(root, card):
+    """True when the list says the card is done or dropped: no word on it is owed, and --done would be refused."""
+    import words  # late: words.py imports this module
+    import worklist  # late: worklist.py imports this module
+    data = worklist.read_store(root)[0] or {}
+    return any(r["id"] == card and r["state"] in words.CLOSED for r in data.get("records", []))
+
+
 def done_problems(root, ids):
     """Why a card named in --done cannot be called finished: absent, closed or a question."""
     if not ids:
@@ -985,7 +993,7 @@ def done_problems(root, ids):
     bad = []
     for card in ids:
         rec = records.get(card)
-        why = ("no such card" if rec is None else "the card is %s" % rec["state"] if rec["state"] in words.CLOSED else
+        why = ("no such card" if rec is None else "the card is %s, leave it out" % rec["state"] if rec["state"] in words.CLOSED else
                "a question card" if rec["kind"] == "question" else "")
         bad += ["--done %s: %s; worklist.py list names the cards" % (card, why)] if why else []
     return bad
@@ -1005,13 +1013,16 @@ def left_problems(root, left):
 
 
 def word_problems(a, entries, done):
-    """The rule between the two flags and the task's own card; a second accept is asked for nothing."""
+    """The rule between the two flags and the task's own card; a second accept, and one on a closed card, is asked for nothing."""
     card = task_card(entries, a.task)
-    if not card:
+    if a.left is not None:
+        own = card or task_card(entries, a.task, ("scout", "critic", "designer"))
+        if not own:
+            return ["--left is about the task's own card and %s has none: leave it out" % a.task]
+        return ["--left speaks of %s and --done says nothing of it is left: drop one" % own] if own in done else []
+    if not card or card in done or any(e[4] and e[4].get("task") == a.task and e[4].get("event") == "accept" for e in entries):
         return []
-    if card in done:
-        return [] if a.left is None else ["--left speaks of %s and --done says nothing of it is left: drop one" % card]
-    if a.left is not None or any(e[4] and e[4].get("task") == a.task and e[4].get("event") == "accept" for e in entries):
+    if closed_card(a.root, card):
         return []
     return ["accept of %s needs --done %s or --left \"<what is left of %s>\" (the merge is not something left: code sees it)" % (a.task, card, card)]
 
```
