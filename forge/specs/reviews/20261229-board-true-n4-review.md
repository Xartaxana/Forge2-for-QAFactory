# Critic's verdict: board true by itself, N4 (t-11541ZSB)

Reviewed: 91b2114bf, node N4 over 221c78973, with the Lead's two mends and `board.md`, `journal.md`.

N4: fit_with_fixes -- the lines, the texts and the revision are right; the facts are read apart from the list they are kept under, and two failures pass without a word
F1 to F4, F6 block the merge; F5, F7 and F8 are fixed in the same round. One patch joins them all, at the end.

## Findings

1. **F1, blocks. A journal file that cannot be read: a partial answer, no line, and it is kept.** `forge/board/digest.py:34`, `forge/board/serve.py:109-114`. `journal.load` reports such a file in `bad` and goes on; nobody reads `bad`. Input: a builder launched on L-3, `S.jsonl` refuses to open for one load. Output: column `idea`, no line, no doubt; after the file is free the page still says `idea`, for its size, its time and main are the same. It stays so until some journal line, the list or main moves. Surface: a source that answers in part. Neighbours: git failing, a shallow clone, an exception are not kept (right); a bad single line is skipped by the spec.
2. **F2, blocks. The list is read twice.** `serve.py:229` parses it for the stamp, `worklist.py:306` reads it again for the records. Input: a write between the two. Output: the page shows the new title under the old revision, so its first click is refused; the answer is kept under the OLD bytes, and when the list returns to them (a rollback) the page shows the title that is no longer there, with a revision that passes. `digest.py:66` has the same pair: `source_bytes` of one list, cards of another, against its own docstring.
3. **F3, blocks. `KEPT` is read twice.** `serve.py:110-111`: another request may replace it between the comparison and the return; the caller gets the answer of another key. Forced in a probe; I did not see it happen by itself.
4. **F4, blocks. The digest says nothing when main was not read.** `digest.py:72` drops the lines. Input: a shallow clone, main holds `done: L-3`. Output: L-3 in `idea`, stderr empty, exit 0. On Actions that publishes an untrue queue with no trace.
5. **F5. A hung git holds the page.** Each call waits 30 s; the probe made two in a row wait, 60 s, and nothing is kept, so each load pays again. The patch gives a load 5 s a call; the slowest measured took 0.55 s.
6. **F6, blocks. The page contradicts itself.** `texts.json:42` and `:222`, shown in the opened card: "A session has this card in work: only it changes the state". A launch now puts it there and a landing takes it away; `board.md` already says so.
7. **F7. Tests.** (a) "An answer with `main_unread` is not kept" has no row: that break survived. (b) `test_each_row_of_the_table` is a table of 12 rows for `serve.worded`, a function `forge/TESTING.md` item 2 does not list, a row per spec edge; a reviewer refuses it. I compared its texts with section 5 by script instead. The patch cuts it and writes the rows for F1, F2, F4 and (a). If the Lead wants it kept, a line in that file is his to add.
8. **F8. A line `serve.py` does not know blanks the page.** `serve.py:84`, `LINES[e["key"]]`: a key added to `cardfacts.py` alone gives `KeyError`, a 500 for the whole board. None is missing today. The patch shows the key, as a missing text does.

## Edges

- **1 the kept answer: fails, F1, F2.** The key holds the root, the list and rows bytes, each journal file's size and time, both refs of main. `judge` reads no clock. Language and time zone are applied after, on each load. Not in the key: that a file was readable (F1); which bytes were judged (F2); shallow or not (harmless, `main_unread` is not kept); a journal rewritten with the same size and time (not reached by an appending writer).
- **2 two requests: fails, F2, F3.** The journal is stamped before it is read, so a line written between costs one more judgement, never an old state.
- **3 the revision: holds.** It hashes the list, the rows, the owner's words and the states; a new `left` or time refuses nothing (row in `test_the_page_and_the_digest_follow_the_facts`).
- **4 failing facts: fails, F1, F4, F5.** An exception and git's failure: stored states and the line.
- **5 a person's text: holds.** One pass of `fill`; `node` sets `textContent`; `<b>{t}` came back as written.
- **6 texts and pages: hold but for F6.** Nine rows of section 5 are equal to both columns character for character, by script; the live row was read by eye, split into four keys. `now.at_it`, `now.unconfirmed` and `now.time` are additions, sound. `board.md` and `journal.md` agree with `judge` and `word_problems`; no false sentence found.
- **7 the workflow: holds but for F4.** First-parent landings in main since 22.12.2026: 232, of them 145 touched the old `paths`, so about 1.6 times the runs. The last 12 runs took 18 to 38 s, shallow. The repository is public, 76 MB by the host's count; `ci.yml` already takes the whole history. The time of a full checkout here is not measured. An unchanged queue ends early; a cancelled run is followed by one that reads the newest main. The digest runs before the step that fetches `board-data` with depth 1, so that fetch cannot make it shallow.

## The Lead's rulings

No objection to any. On "a launch that moves another card's state makes a click stale": any `set --note` of a session already does the same, so it adds a few reloads, no new kind of refusal. A reason typed in the opened card is lost with the reload, as today.

## Standing questions

- Fit to the spec (Q1): F1, F4. Silent points (Q2): the safe way, but for F1. Seams (Q3): additive. `read_now` gains one optional argument in the patch; its other callers are unchanged.
- Tests (Q5): fit_with_fixes, F7. Expected values come from the spec; the builder's red-before is stated, 16 rows.
- DUPLICATION AND CONSISTENCY (Q6): none found: grep of `read_now|read_store|column_of` over `forge/board`, `forge/hooks`; `LINES` repeats its keys because `test_texts_hold_every_asked_key_in_both_languages` seeks literals.
- CODE QUALITY (Q7): F3; no function over 60 lines added. Line ends (Q8): LF as before. Ratchets (Q9): no row raised in the diff.
- Architecture (Q10): the forge has no frame spec. VARIETY: an unknown line, F8; an unknown role gets "someone is at it". Judgment in code (Q11): none new. One road (Q12): `fit`, no project or language name in the code.
- class completeness: walked failure in part, failure whole, two readers, two requests, each reader of a state (board, backlog, tree, questions, opened card, digest, start text) and the texts that say who moves a state. Left, outside this node: `forge/docs/session.md` item 7 says "work-list cards to close"; `cards_text` lists milestones only. For the Lead, with the pages branch: "work-list milestones to close".
- Seen, no finding: a card with an unanswered `question` object leaves Questions when the facts finish it, as when it is closed by hand; no live card has one today.

## Probe

`mutate_once.py`, clean clone of 91b2114bf, control 76 passed:

| break in `serve.py` | row | outcome |
|---|---|---|
| nothing is kept | `test_the_page_and_the_digest_follow_the_facts` | killed |
| the revision without the states | the same | killed |
| `main_unread` is kept | `test_facts_that_fail_leave_the_stored_states` | survived (F7a) |

## Trail

Read whole: the spec, the diff, the report, `cardfacts.py`, `serve.py`, `digest.py`, `board-data.yml`. In part: `worklist.py`, `journal.py`, `board.js`, `session_start.py`, `TESTING.md`. Taken from the Lead, not rerun: `ci.py --local`, his look at the page.
Own probes of F1 to F5 before the patch: `after release: idea`; `page shows: new`, `click accepted: False`, `list back to the old bytes, page shows: new`; `ANOTHER REQUEST'S ANSWER`; `shallow: ['idea'] stderr: ''`; `waits [30, 30]`. After it: `in_work` with its line; `old`; `old`; its own answer; the stderr line; `[5, 5]`.
With the patch: `test_serve.py` and `test_board_digest.py` 65 passed; the same with `test_worklist.py` and `test_cardfacts.py`, before two last edits (a lambda of a test row, F8): 438 passed. The two new rows on the old code: 2 failed, by assertion. `ci.py --local` was not run on the patch.

replacement texts: F1 to F8 re-read; not re-read: none. Inputs traced through the patch: a readable journal, an unreadable file, no git, a shallow clone, a list written between the reads, a repeated load.

## The patch, against 91b2114bf

```diff
diff --git a/forge/board/digest.py b/forge/board/digest.py
index 35301f0a7..80b77873f 100644
--- a/forge/board/digest.py
+++ b/forge/board/digest.py
@@ -10,6 +10,7 @@ import sys
 from pathlib import Path
 
 sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "tools"))
+import journal
 import worklist
 
 PRIORITIES = ("P1", "P2", "P3")
@@ -27,19 +28,26 @@ def card(record, order, epic_of):
             "milestone": worklist.earliest(record, order)}
 
 
-def computed(root, records):
-    """(records with the computed state, {id: entries of cardfacts.judge}), through the one function of the page and the digest.
-    When it fails, `records` stay as stored and each live one says so: the page is never blank over a journal or git."""
+def computed(root, records, timeout=30):
+    """(records with the computed state, {id: entries of cardfacts.judge}), through the one function of the page and the digest;
+    the very records given, never a second read of the list. When it fails, a journal file that cannot be read included, they stay
+    as stored and each live one says so: the page is never blank over a journal or git."""
     try:
-        data, nows, why = worklist.read_now(root)
-    except Exception as exc:  # whatever the journal or git held
-        data, why = None, repr(exc)
-    if data is not None:
+        loaded = journal.load(root)
+        unread = [b for b in loaded[1] if not b.n]  # n 0: a whole file, not one line
+        if unread:
+            raise OSError("; ".join(unread))
+        data, nows, _ = worklist.read_now(root, loaded, timeout, {"records": records})
         return data["records"], nows
-    print("facts not read: %s" % why, file=sys.stderr)
+    except Exception as exc:  # whatever the journal or git held
+        print("facts not read: %r" % exc, file=sys.stderr)
     return records, {r["id"]: [{"key": "main_unread"}] for r in records if r["state"] not in worklist.words.CLOSED}
 
 
+def main_unread(nows):
+    return any(e["key"] == "main_unread" for entries in nows.values() for e in entries)
+
+
 def build(records, rows, source_bytes):
     """The digest of a parsed store: pure. The queue order is worklist.queue_rank's, never a second copy of it."""
     ranks = worklist.queue_rank(records, rows)
@@ -69,7 +77,10 @@ def digest_bytes(root):
     data, err = worklist.sealed_store(raw, worklist.LIST, False)
     if err:
         raise ValueError(err)
-    obj = build(computed(str(root), data["records"])[0], worklist.load_rows(str(root)), len(raw))
+    records, nows = computed(str(root), data["records"])
+    if main_unread(nows):
+        print("main was not judged: finished work may stand here as unfinished", file=sys.stderr)
+    obj = build(records, worklist.load_rows(str(root)), len(raw))
     return (json.dumps(obj, ensure_ascii=False, separators=(",", ":")) + "\n").encode("utf-8")
 
 
diff --git a/forge/board/serve.py b/forge/board/serve.py
index ce4a6c4be..957bf1285 100644
--- a/forge/board/serve.py
+++ b/forge/board/serve.py
@@ -39,6 +39,7 @@ LINES = {"returned": "now.returned", "left": "now.left", "accepted": "now.accept
          "held_landed": "now.held_landed", "rejected": "now.rejected", "named": "now.named", "waits_closed": "now.waits_closed",
          "main_unread": "now.main_unread"}
 DOUBTS = ("named", "waits_closed", "main_unread")  # not confirmed: they stand beside the line of what happens now
+GIT_WAIT_S = 5  # each git call of a load; the slowest measured took 0.55 s
 KEPT = (None, None)  # (what the facts were read from, digest.computed's answer)
 
 
@@ -81,7 +82,7 @@ def worded(table, entries):
     in the one pass of `fill`, and the page sets it as text."""
     now, doubts = None, []
     for e in entries:
-        key = AT_WORK.get(e["role"], "now.at_it") if e["key"] == "live" else LINES[e["key"]]
+        key = AT_WORK.get(e["role"], "now.at_it") if e["key"] == "live" else LINES.get(e["key"], e["key"])
         line = fill(table, key, dict(e, t=local_time(table, e.get("at", ""))))
         if e["key"] in DOUBTS:
             doubts.append(line)
@@ -95,7 +96,7 @@ def marks(root):
     cannot be said, and then nothing is kept."""
     try:
         stats = [(path, os.stat(path)) for path in journal.files(root)]
-        refs, why = journal.git_text(root, ["for-each-ref", "--format=%(objectname) %(refname)", cardfacts.MAIN, cardfacts.TRUNK])
+        refs, why = journal.git_text(root, ["for-each-ref", "--format=%(objectname) %(refname)", cardfacts.MAIN, cardfacts.TRUNK], GIT_WAIT_S)
         return None if why else (refs, [(path, s.st_size, s.st_mtime_ns) for path, s in stats])
     except Exception:  # digest.computed reads the same and says what failed
         return None
@@ -107,10 +108,11 @@ def facts(records, stamp):
     global KEPT
     root = str(ROOT)
     key = (root, stamp, marks(root))
-    if key == KEPT[0]:
-        return KEPT[1]
-    got = digest.computed(root, records)
-    if key[2] and not any(e["key"] == "main_unread" for entries in got[1].values() for e in entries):
+    kept = KEPT  # read once: another request may replace it between two reads
+    if key == kept[0]:
+        return kept[1]
+    got = digest.computed(root, records, GIT_WAIT_S)
+    if key[2] and not digest.main_unread(got[1]):
         KEPT = (key, got)
     return got
 
diff --git a/forge/board/texts.json b/forge/board/texts.json
index 261261a5c..3d50f85d9 100644
--- a/forge/board/texts.json
+++ b/forge/board/texts.json
@@ -39,7 +39,7 @@
     "state.need_reason": "Напишите, почему снимаете карточку.",
     "state.not_both": "Оставьте что-то одно: условие или дату.",
     "state.too_long": "Здесь {n} знаков, а помещается не больше {max}: сократите.",
-    "state.locked_work": "Карточку взяла в работу сессия: статус меняет только она, скажите ей.",
+    "state.locked_work": "Карточка в работе: её статус меняет сама работа или сессия. Чтобы изменить его, скажите сессии.",
     "state.locked_done": "Карточка готова: открыть её заново может только сессия.",
 
     "priority.title": "Приоритет",
@@ -219,7 +219,7 @@
     "state.need_reason": "Write why you drop the card.",
     "state.not_both": "Keep one of the two: the condition or the date.",
     "state.too_long": "This is {n} characters, over {max}: make it shorter.",
-    "state.locked_work": "A session has this card in work: only it changes the state, so tell it.",
+    "state.locked_work": "This card is in work: the work itself or a session changes its state. To change it, tell a session.",
     "state.locked_done": "This card is done: only a session reopens it.",
 
     "priority.title": "Priority",
diff --git a/forge/tests/test_serve.py b/forge/tests/test_serve.py
index 7d56a1623..100b1434a 100644
--- a/forge/tests/test_serve.py
+++ b/forge/tests/test_serve.py
@@ -647,27 +647,25 @@ def test_the_page_and_the_digest_follow_the_facts(monkeypatch, tmp_path, languag
 
 
 def test_facts_that_fail_leave_the_stored_states(monkeypatch, tmp_path):
-    """expected from: section 8 N4 edges: stored states and one main_unread line; the page is not blank."""
+    """expected from: section 8 N4 edges: stored states and one main_unread line; the page is not blank, and the next good read is true."""
     world(monkeypatch, tmp_path, [rec("L-3", stage="specified")])
-    monkeypatch.setattr(serve.worklist, "read_now", lambda *a: {}["no facts"])
-    task = serve.snapshot()["tasks"][0]
-    assert (task["column"], task["now"], task["doubts"]) == ("specified", None, ["Историю проекта прочитать не удалось: готовность не проверена"])
-
-
-@pytest.mark.parametrize("entry,ru", [
-    ({"key": "live", "role": "designer", "at": "?"}, "Сейчас: готовится решение, с ?"),
-    ({"key": "live", "role": "critic", "at": "?"}, "Сейчас: идёт проверка, с ?"),
-    ({"key": "live", "role": "scout", "at": "?"}, "Сейчас: собираются сведения, с ?"),
-    ({"key": "live", "role": "", "at": "?"}, "Сейчас: кто-то работает, с ?"),
-    ({"key": "returned", "at": "?"}, "Работа сдана ?, ждёт приёмки"),
-    ({"key": "left", "at": "?", "left": "{id}"}, "Принято ?. Осталось: {id}"),
-    ({"key": "accepted", "at": "?"}, "Принято ?. Что осталось, не сказано"),
-    ({"key": "not_landed"}, "Сделано, но ещё не вошло в основную версию"),
-    ({"key": "held_landed"}, "Сделано и вошло в основную версию; карточка на паузе"),
-    ({"key": "rejected", "at": "?"}, "Результат отклонён ?, сейчас никто не работает"),
-    ({"key": "named", "at": "?"}, "? в основную версию вошло изменение с этой карточкой. Закончена ли она, не сказано"),
-    ({"key": "waits_closed", "id": "L-9Z"}, "L-9Z, которую ждёт эта карточка, закрыта")])
-def test_each_row_of_the_table(entry, ru):
-    """expected from: section 5's table; a time that is no time shows as written, a role the table lacks claims no kind of work."""
-    now, doubts = serve.worded(columns()["ru"], [entry])
-    assert [now] + doubts == ([None, ru] if entry["key"] in ("named", "waits_closed") else [ru])
+    git(tmp_path, "init", "-q", "-b", "main")
+    git(tmp_path, "commit", "-q", "--allow-empty", "-m", "x")
+    journalled(tmp_path, *builder("t-1"))
+    unread = ([], [serve.journal.Bad("unreadable file S.jsonl", "S.jsonl")], True)
+    for module, name, broken in ((serve.worklist, "read_now", lambda *a: {}["no facts"]), (serve.journal, "load", lambda *a: unread)):
+        with monkeypatch.context() as m:
+            m.setattr(module, name, broken)
+            task = serve.snapshot()["tasks"][0]
+        assert (task["column"], task["now"], task["doubts"]) == ("specified", None, [columns()["ru"]["now.main_unread"]])
+        assert serve.snapshot()["tasks"][0]["column"] == "in_work"
+        serve.KEPT = (None, None)
+
+
+def test_a_write_between_the_two_reads(monkeypatch, tmp_path, capsys):
+    """expected from: read_work: the revision hashes what the page shows; section 5: a history that was not read is said."""
+    path = world(monkeypatch, tmp_path, [rec("L-3", title_ru="old")])
+    work = serve.read_work()
+    path.write_text(serve.worklist.render([rec("L-3", title_ru="new")], []), encoding="utf-8")
+    assert serve.snapshot(work)["tasks"][0]["title"] == "old"
+    assert serve.digest.digest_bytes(tmp_path) and "main was not judged" in capsys.readouterr().err  # no git here
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index 9cd48de67..26740cdf7 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -300,10 +300,10 @@ def settle(rec, fields, session=None):
         rec["by"] = session
 
 
-def read_now(root, loaded=None, timeout=30):
+def read_now(root, loaded=None, timeout=30, data=None):
     """(data, nows, error): read_store with the computed state on each record not closed, {id: now} beside it; loaded is a
-    journal.load already made, timeout bounds each git call. Nothing is written."""
-    data, err = read_store(root)
+    journal.load already made, timeout bounds each git call, data is a store already parsed, judged in place. Nothing is written."""
+    data, err = (data, None) if data else read_store(root)
     if data is None:
         return None, {}, err
     live = [r for r in data["records"] if r["state"] not in words.CLOSED]
```
