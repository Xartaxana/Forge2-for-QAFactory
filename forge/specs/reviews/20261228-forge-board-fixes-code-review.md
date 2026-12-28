# Review: board and work-list fixes D1 to D6 (t-11404ZSB at 867c02a38)

Critic t-11416ZSB, 28.12.2026. Reviewed: `git diff origin/main...867c02a38`, 9 files. The decision is the coordinator's.

## Verdict

verdict: blocker -- four asked edges give a wrong result on a scratch project (F1 to F4); all fixes stand in the patch below, tried
failure_class: capability

- D1, the priority list: fit -- real page: an open card offers P1/P2/P3, a dropped one also "not set"
- D2, no Russian in another language: blocker -- the texts are right with `en` and `de`; a broken data file now refuses (F3)
- D3, the start line about answers: blocker -- counts, held, closed, superseded are right; the head is cut in the middle of an id (F1), an absent registry is called unknown (F4)
- D4, the cited words: fit_with_fixes -- F6
- D5, the calibration: blocker -- late by up to a day against the start (F2)
- D6, no variants on a preliminary decision: fit_with_fixes -- F5
- edge 1, on a real page: fit_with_fixes -- D1, D5, D6 seen in headless Edge on a built release; F5 found there
- edge 2, other language, broken data file: blocker -- F3
- edge 3, the start line: blocker -- F1, F4; the door survives the cut at 200 and the second cut of the start text
- edge 4, one judgement of an overdue calibration: blocker -- F2
- edge 5, the rest as before: blocker -- F1 (the release notice), F3 (`view --json`)
- edge 6, the test that runs board.js: fit_with_fixes -- F8; it runs here (node v26.13.0)
- (Q1) fit to the spec: blocker -- F1 to F4
- (Q2) silent points: fit -- a superseded answer and `related` not counted, an approval with a comment stored as `Approved` plus the comment: all three are the safe way
- (Q3) seams: fit -- additive, nothing reordered
- (Q4) class completeness: fit_with_fixes -- see Seam and class notes
- (Q5) tests: fit_with_fixes -- F9; two of three mutants survived
- (Q6) DUPLICATION AND CONSISTENCY: fit -- one reader of the answers (`answers.py::board_answers`), one of the language (`project.py::read`); the seven days stand twice, in Python and in JavaScript, each now naming or matching the other
- (Q7) CODE QUALITY: fit_with_fixes -- a dead first `plain = box("line")[1]` in `test_line_leads_to_board_answers`; no function over 60 lines, no new nesting over 3
- (Q8) line ends: fit -- the patch holds no CR
- (Q9) ratchets: not judged -- see Requests
- (Q10) architecture, VARIETY: blocker -- F3: an unknown language stops a reader; else no new store, form or writer
- (Q11) role judgment into code: fit -- none; D4 shows the words and judges nothing
- (Q12) one road: fit -- the language is a data key with one door; `ru` against all others is the asked fork
- factory rules: n/a -- no `factory/` file in the diff

## Findings

F1, blocks. `worklist.py::line_of`: the tail takes 90 to 110 of the 200 characters and the head is cut wherever that falls.
- The forge's own list (65 open), four answered cards: `...; top: L-1...; answers from the board on 4 cards: ...`. The top card is L-10; L-1 is another real card. So a session is pointed at the wrong one.
- The same list, one release passed and one answer: `release v2.0.0: 3 marked not done ...`: "ask the owner" is lost; with 12 answers only `release...` is left. Before the diff both stood whole.
Fix: a shorter tail, and pieces give way whole: the top card's text, its key but the id, the ids of the answered cards, the top card. The counts, the release notice and the door stay. With a release notice the ids of the answers are therefore not shown.

F2, blocks. `board.js::displayCalibration` counts calendar days, `session_start.py::calibration_text` counts seconds (`> 7 * 86400`). One second after the seventh day the start says overdue and the board "due today", until local midnight. Seen on a real page and a real start hook, 7 days and 1 hour after the last: board `[soon]`, start `overdue`. Fix: the same seven days to the second.

F3, blocks. `worklist.py::group_cards`, `serve.py::answer_question`: "a broken data file as before" does not hold.
- `chat_language` 5 or absent, or a broken file: `view`, `view --for owner` and `view --json` exit 2 with no card; before, exit 0 with the list. `view --for owner` is the very door the start line names.
- `chat_language` 5 or absent: approving on the board gives 409 and the approval is not stored; before, 200.
- A fault in another key (`product_scope` 7): `view --json` prints the fault line before the JSON, so its output is no JSON.
Fix: `worklist.py::says_russian`, one for both places: silent, and Russian as before when the file does not say.

F4, blocks. `answers.py::answered_cards` treats the registry as absent only if both files are. A release always carries `forge/forge-words.yaml`, so a project with no `forge/owner-words.yaml` gets `board answers unknown: ... No such file` at every start; asked: as today. The builder's row has neither file, so it stays green. Fix: only the project's file is asked for.

F5, fix before merge. `board.js::replyForm`: a variant chosen while the card was a question stays in the page's draft (its key holds the text, not `when`). Real page: choose a variant, the session turns the question into a preliminary decision with the same text, press approve: 409 "choose one of the variants", with none on the screen; only a reload of the page helps. Before the diff the list was there to undo the choice. Fix: a decision drops the draft's variant.

F6, fix before merge. `worklist.py::show_word`: words that begin with an empty line print `W-892KZK says:` and nothing, so a wrong id is not seen. Fix: strip first.

F7, fix before merge. `answers.py::answered_cards`: a board record with no `asked`, `words`, `date` or `id` (a hand edit; `words.py add` refuses it) ends `line` with a KeyError, and the start loses the whole work list line; before, the line was printed. Fix: said as `board answers unknown: a board answer lacks the field 'asked'`. `view` failed on it before the diff too and still does.

F8, fix before merge. `test_serve.py::test_board_script` is skipped where there is no node, on CI too, and a skip there is green: the only check of D1, D5 and D6 would vanish unseen. Fix: with `CI` set it is not skipped, so a missing node is red.

F9, fix before merge. Tests: nothing fails when superseded answers are counted, nor when a language that is neither `ru` nor `en` gets Russian (two surviving mutants). Fix: a row for a superseding word; `de` in place of `en`; a broken key; the release notice; a second past day 7; the draft.

For the Lead, at integration: three sentences of `forge/docs/board.md` (read at 22941ae7e) are no longer true.
- "The priority list also offers "not set"; for an unfinished card the board refuses it." It is offered only on a closed card, or on one with no priority.
- "The board does not notify a session, so tell it that you have answered." True for a running session; the next start names the answered cards.
- "`worklist.py view` prints answers under the open cards they belong to" lacks: `view --for owner` prints the held ones too.
The count of `worklist.py` in `forge/mechanisms.json` becomes 1848 with the patch (1836 now, both counted as nonblank lines); it is left out of the patch, since that row is one line other branches change.

## Seam and class notes

class completeness: axis 1 walked on both sides for the calibration (page and hook on one clock, ten instants, two time zones, a clock change between), the answers (line, view, start text, its cut form) and the language (`add`, `view`, `view --json`, approval, each with a sound, missing, malformed key and a broken file). Surface of F1: a fixed width shared by growing parts (walked: a release notice, a long release error, 1 to 12 answers); of F3 and F4: a file newly read by a command that did without it. The notice stays until the answered card is closed, as asked; the forge's own list has no such card today.
replacement texts: F1 to F9 re-read in place and run; not re-read: none. Inputs traced: the runs below repeated on a project with the patch.

## Spot-checks

```text
                              base         867c02a38                    patched
open card, options            none+P1-P3   P1/P2/P3                     same
dropped card                  none+P1-P3   none+P1-P3                   same
decision with variants        3 radios     0 (a question: 3)            same
approve after the flip        409          409, no list to undo         saved
day 7 sharp: start, board     ok, normal   ok, soon                     ok, soon
day 7 + 1 s                   overdue, normal   overdue, soon           overdue, late
day 8                         overdue, normal   overdue, late           same
view, chat_language 5         exit 0       exit 2                       exit 0
approve, chat_language 5      200          409                          200
approve, en / de              Russian      Approved                     Approved
view --json, product_scope 7  JSON         a fault line, then JSON      JSON
line, own registry absent     plain        "board answers unknown"      plain
line, registry `{`            plain        unknown: broken syntax       same
superseded, then dropped card -            5 cards -> 4 -> 3            same form
held card, view --for owner   not shown    shown with its answer        same
Cyrillic in view, en project  3 words      none                         none
```

The line on the forge's own list, four answers:

```text
867c02a38  ... owner: 2; top: L-1...; answers from the board on 4 cards: L-252JGZ, L-275JGZ, L-329JGZ, ... -- read: worklist.py view --for owner
patched    ... owner: 2; top: L-10 wl-24: verify ...; board answers on 4 cards (L-252JGZ, L-275JGZ, L-329JGZ, ...): worklist.py view --for owner
patched, 12 answers, a release   ... release v2.0.0: 3 marked not done -- ask the owner; top: L-10; board answers on 12 cards: worklist.py view --for owner
```

The answers and the release state of this list were put in by the probe; the counts and ids are the list's own.

probe (mutate_once.py, own clean clone, control `2 passed`; the third one's control ran inside the tool):

```text
answers.py: superseded answers counted     test_line_leads_to_board_answers        outcome: survived
worklist.py: view --for owner not widened  test_line_leads_to_board_answers        outcome: killed
worklist.py: `== "ru"` -> `!= "en"`        test_view_labels_and_owner_set_words    outcome: survived
```

The two survivors were not mutated again after the patch: three runs are the cap.

## Requests

- The branch has no pull request, so no CI run: the ratchets and node on CI are not established. That ubuntu-latest carries node is an estimate, not verified; F8 makes the first run tell.
- Not run: the whole of forge/tests; another browser than Edge.

## Trail

Read: the diff whole; answers.py; the changed functions and their neighbours in serve.py, board.js, worklist.py, session_start.py; project.py::read; words.py (the readers); forge/TESTING.md item 5; ROLES.md "critic"; the earlier verdict's section.
Builds: releases of origin/main's merge base and of 867c02a38, projects started with `--chat-language en`; HOME and USERPROFILE in the scratch; boards on ports 8951 to 8965, stopped by pid.
Scripts, in C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11416ZSB-1: setup.sh, fresh.sh, drive.py, edge.py, appr.py, other.py, ui.py, cal.py, real.py, sup.py; picture new.png.

```text
867c02a38  test_worklist.py test_serve.py                       349 passed in 348.48s
867c02a38  test_hooks.py -k "cut or start or work"              101 passed, 327 deselected
867c02a38 with the patch's tests, the touched rows              7 failed, 3 passed (all seven at an assertion or the refused key)
patched    test_worklist.py test_serve.py                       351 passed in 392.76s (0:06:32)
patched    test_hooks.py -k "cut_ or work_text or calibration"  18 passed, 410 deselected in 21.65s
volume, whole branch with the patch (added lines)               tests 90, code 106
```

## Patch

Against 867c02a38, LF; `git apply --check` clean in a fresh clone.

````diff
diff --git a/forge/board/answers.py b/forge/board/answers.py
index 754d4b864..b34750910 100644
--- a/forge/board/answers.py
+++ b/forge/board/answers.py
@@ -23,14 +23,17 @@ def board_answers(records):
 
 
 def answered_cards(root):
-    """(ids, None) of the cards that hold a live board answer, or (None, why); no registry file at all holds none."""
-    if not any(os.path.lexists(os.path.join(root, rel)) for rel in words.REGS):
+    """(ids, None) of the cards that hold a live board answer, or (None, why); no registry of the project holds none."""
+    if not os.path.lexists(os.path.join(root, words.REG)):
         return set(), None
     records, error = words.read_registry(root)
     if error:
         return None, error
     # the answered card only, never `related`: closing the answered card is what ends the notice
-    return {a["task"] for a in board_answers(records) if not a["superseded"]}, None
+    try:
+        return {a["task"] for a in board_answers(records) if not a["superseded"]}, None
+    except KeyError as exc:
+        return None, "a board answer lacks the field %s" % exc
 
 
 def attach_to_view(view, root):
diff --git a/forge/board/board.js b/forge/board/board.js
index e9ed8e232..9708b968f 100644
--- a/forge/board/board.js
+++ b/forge/board/board.js
@@ -276,6 +276,7 @@ function replyForm(q,showHistory=true) {
   const draft=replyDrafts.get(q.key)||{comment:"",option:null,expanded:false};
   replyDrafts.set(q.key,draft);
   const decision=q.when==="decision";
+  if(decision) draft.option=null; // chosen while it was a question: no list is left to take it back
   const textBox=node("textarea","");
   textBox.rows=2;textBox.value=draft.comment;
   const label=node("label","reply-label");
@@ -549,14 +550,14 @@ function displayCalibration(info,now=new Date()) {
     el.dataset.level="late";return;
   }
   const last=new Date(info.last);
-  // seven days, as session_start.py::calibration_text counts
-  const next=new Date(last.getFullYear(),last.getMonth(),last.getDate()+7);
+  // seven days to the second, as session_start.py::calibration_text counts
+  const next=new Date(last.getTime()+7*86400000),late=now>next;
   const day=d=>Date.UTC(d.getFullYear(),d.getMonth(),d.getDate());
-  const left=(day(next)-day(now))/86400000;
   const fmt=d=>d.toLocaleDateString("ru-RU",{day:"2-digit",month:"2-digit",year:"numeric"});
-  const status=left<0?"просрочена с "+fmt(next):left===0?"срок сегодня":"следующая "+fmt(next);
+  const today=day(next)===day(now);
+  const status=late?"просрочена с "+fmt(next):today?"срок сегодня":"следующая "+fmt(next);
   el.textContent="Последняя калибровка "+fmt(last)+" · "+status;
-  el.dataset.level=left<0?"late":left===0?"soon":"normal";
+  el.dataset.level=late?"late":today?"soon":"normal";
 }
 async function loadCalibration() {
   try {
diff --git a/forge/board/serve.py b/forge/board/serve.py
index 77fc37590..8018b5dfd 100644
--- a/forge/board/serve.py
+++ b/forge/board/serve.py
@@ -159,7 +159,7 @@ def answer_question(body, current):
         raise ValueError("Выберите действие для этого вопроса.")
     title = ""
     if mode == "approve":  # stored as the owner's words, so it takes the chat language
-        title = "Одобрить" if setting("chat_language") == "ru" else "Approved"
+        title = "Одобрить" if worklist.says_russian(str(ROOT)) else "Approved"
     if option is not None:
         selected = next((o for o in q.get("options", []) if o["id"] == option), None)
         if not selected or mode != "answer":
diff --git a/forge/hooks/session_start.py b/forge/hooks/session_start.py
index fdd6f1da4..4f5a2dafe 100644
--- a/forge/hooks/session_start.py
+++ b/forge/hooks/session_start.py
@@ -795,9 +795,9 @@ def cut_work(text):
     """t-9651: the work list line starts with its counts; the marker keeps them (clipped) and names the command. Board answers
     keep a line of their own: the list command prints none of them."""
     marker = "[cut: work list: %s; python -B forge/tools/worklist.py list]" % text[len("work list:"):].strip()[:50]
-    answers = re.search(r"answers from the board on (\d+ cards?)|board answers unknown", text)
+    answers = re.search(r"; (board answers (?:on \d+ cards?|unknown))", text)
     if answers:
-        marker += "\n[cut: %s; python -B forge/tools/worklist.py view --for owner]" % answers.group(0)
+        marker += "\n[cut: %s; python -B forge/tools/worklist.py view --for owner]" % answers.group(1)
     return marker
 
 
diff --git a/forge/tests/test_hooks.py b/forge/tests/test_hooks.py
index 059f07d4d..d3a130e8c 100644
--- a/forge/tests/test_hooks.py
+++ b/forge/tests/test_hooks.py
@@ -1471,7 +1471,7 @@ def test_cut_markers_count_and_command():
     assert all(len(x.encode()) <= 120 for x in out.splitlines() if "[cut" in x)
     assert "[cut" not in sst.render(dict(p, work=""), 0)  # nothing cut, and no work list: no marker
     assert "[cut: work" not in sst.render(dict(p, work=""), 2)
-    door = "answers from the board on 2 cards: L-4, L-9 -- read: worklist.py view --for owner"  # t-11404ZSB D3
+    door = "board answers on 2 cards (L-4, L-9): worklist.py view --for owner"  # t-11404ZSB D3
     out = sst.render(dict(p, work=p["work"] + "; " + door), 2)
     assert "on 2 cards" in out and "view --for owner" in out and all(len(x) <= 120 for x in out.splitlines() if "[cut" in x)
 
diff --git a/forge/tests/test_serve.py b/forge/tests/test_serve.py
index 8bdeca898..eaa968e1f 100644
--- a/forge/tests/test_serve.py
+++ b/forge/tests/test_serve.py
@@ -400,27 +400,28 @@ CASES = """
 data={milestones:[],questions:[],backlog:[],responses:[]};
 const all=(n,tag)=>n?.children?[...(n.tag===tag?[n]:[]),...n.children.flatMap(c=>all(c,tag))]:[];
 const offered=(state,priority)=>(show({id:"L",state,priority,e:{},f:{}}),all($("#detailBody"),"option").map(o=>o.value));
+replyDrafts.set("decision",{comment:"",option:"a"}); // chosen while it was a question
 const radios=when=>all(replyForm({key:when,when,options:[{id:"a"}]}),"input").length;
-const due=day=>(displayCalibration({complete:true,last:"2026-12-01T12:00:00"},new Date(2026,11,1+day,12)),
+const due=(day,s=0)=>(displayCalibration({complete:true,last:"2026-12-01T12:00:00"},new Date(2026,11,1+day,12,0,s)),
   [$("#calibration").dataset.level,$("#calibration").textContent.includes("срок сегодня")]);
-console.log(JSON.stringify([offered("open","P2"),offered("done","P2"),offered("open"),radios("decision"),radios("now"),due(6),due(7),due(8)]));
+console.log(JSON.stringify([offered("open","P2"),offered("done","P2"),offered("open"),radios("decision"),replyDrafts.get("decision").option,radios("now"),due(6),due(7),due(7,1)]));
 """
 
 
-@pytest.mark.skipif(not shutil.which("node"), reason="node runs the page's script; none on this machine")
+@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
 def test_board_script(tmp_path):
-    """expected from: t-11404ZSB D1, D6 and D5 (day 6 normal, day 7 due today, day 8 overdue, as session_start.py counts)."""
+    """expected from: t-11404ZSB D1, D6 and D5 (day 6 normal, day 7 due today, one second later overdue, as session_start.py counts)."""
     script = tmp_path / "probe.js"
     with open(os.path.join(FORGE, "board", "board.js"), encoding="utf-8") as fh:
         script.write_text(PROBE + fh.read() + CASES, encoding="utf-8")
     got = json.loads(subprocess.run(["node", str(script)], capture_output=True, check=True, timeout=30).stdout)
     four = ["none", "P1", "P2", "P3"]
-    assert got == [four[1:], four, four, 0, 2, ["normal", False], ["soon", True], ["late", False]]
+    assert got == [four[1:], four, four, 0, None, 2, ["normal", False], ["soon", True], ["late", False]]
 
 
-@pytest.mark.parametrize("language,comment,stored", [("ru", "", "Одобрить"), ("en", "", "Approved"), ("en", "but", "Approved\n\nbut")])
+@pytest.mark.parametrize("language,comment,stored", [("ru", "", "Одобрить"), (5, "", "Одобрить"), ("en", "", "Approved"), ("de", "but", "Approved\n\nbut")])
 def test_approval_word_by_chat_language(monkeypatch, tmp_path, language, comment, stored):
-    """expected from: t-11404ZSB D2: the button's word is Russian for `ru`, `Approved` for anything else."""
+    """expected from: t-11404ZSB D2: the button's word is Russian for `ru` and a broken key, `Approved` for anything else."""
     world(monkeypatch, tmp_path, [], chat_language=language)
     seen = call(monkeypatch, 0, b"added W-77KQZ\n")
     asked = dict(current(), questions=[{"id": "q1", "key": "k", "text": "ask?", "when": "decision"}])
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index 18fe4ddd0..ceae70061 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -1866,8 +1866,8 @@ def test_chat_language_decides_the_russian_checks(box, monkeypatch, language, co
 
 def test_line_leads_to_board_answers(box):
     """expected from: t-11404ZSB D3: unclosed cards (held too) with a live board answer, the door kept inside 200 characters."""
+    repo(box, tags=("v1",))  # a real tag read: the long git error would eat the room of the ids
     ids = [box.add("x" * 150 + str(i), "--for", "lead") for i in range(3)]
-    plain = box("line")[1]
     assert box("--session", "s", "set", ids[0], "--state", "held", "--redecide", "2027-01-01")[0] == 0
     assert box("--session", "s", "set", ids[2], "--state", "dropped", "--reason", "r")[0] == 0
     plain, registry = box("line")[1], os.path.join(box.root, "forge", "owner-words.yaml")
@@ -1876,18 +1876,25 @@ def test_line_leads_to_board_answers(box):
     with open(registry, "w") as fh:
         json.dump(dict(WORDS, records=WORDS["records"] + answers), fh)
     line = box("line")[1].strip()
-    assert line.endswith("; answers from the board on 2 cards: %s, %s -- read: worklist.py view --for owner" % (ids[0], ids[1]))
-    assert len(line) <= 200 and line.startswith("work list: ")
+    assert line.endswith("; board answers on 2 cards (%s, %s): worklist.py view --for owner" % (ids[0], ids[1])) and len(line) <= 200
+    rows, data, _ = wl.store_or_none(box.root)
+    view, tails = wl.build_view(box.root, rows, data), wl.answers_tail(box.root, rows, data)
+    view.update(release_error=None, newest_tag="v2.0.0", counts=dict(view["counts"], release_passed=12))
+    short = wl.line_of(view, tails)  # the owner's release notice stays whole, no id is cut in half
+    assert "12 marked not done -- ask the owner; " in short and short.endswith(tails[1]) and len(short) <= 200
     shown = box("view", "--for", "owner")[1]
     assert "said 7" in shown and "said 8" in shown and "said 9" not in shown
+    with open(registry, "w") as fh:  # her later word replaces the answer: nothing is left to read
+        json.dump(dict(WORDS, records=WORDS["records"] + answers + [{"id": "W-10", "kind": "word", "words": "other", "supersedes": "W-7"}]), fh)
+    assert "; board answers on 1 card (%s): " % ids[1] in box("line")[1]
     with open(registry, "w") as fh:
         fh.write("{")
     assert "; board answers unknown: " in box("line")[1]
-    os.remove(registry)
+    os.replace(registry, registry.replace("owner-words", "forge-words"))  # the forge's own half alone: the project has no registry
     assert box("line")[1] == plain
 
 
-@pytest.mark.parametrize("language,labels", [("ru", ("Архитектору", "Владельцу")), ("en", ("For the architect", "For the owner"))])
+@pytest.mark.parametrize("language,labels", [("ru", ("Архитектору", "Владельцу")), (5, ("Архитектору", "Владельцу")), ("de", ("For the architect", "For the owner"))])
 def test_view_labels_and_owner_set_words(box, language, labels):
     """expected from: t-11404ZSB D2 (labels by chat_language) and D4 (first line of the cited words, 120 at most, no controls)."""
     write_data(box.root, chat_language=language)
@@ -1896,6 +1903,6 @@ def test_view_labels_and_owner_set_words(box, language, labels):
     out = box("view")[1]
     assert all("== " + label in out for label in labels)
     with open(os.path.join(box.root, "forge", "owner-words.yaml"), "w") as fh:
-        json.dump(dict(WORDS, records=[{"id": "W-1", "kind": "word", "words": "Later\x1b" + "y" * 200 + "\nsecond"}]), fh)
+        json.dump(dict(WORDS, records=[{"id": "W-1", "kind": "word", "words": "\nLater\x1b" + "y" * 200 + "\nsecond"}]), fh)
     said = box("owner-set", a, "--priority", "P1", "--word", "W-1")[1]
     assert said.splitlines()[1] == "  W-1 says: Later" + "y" * 115
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index 678b59cd0..762f0279f 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -799,14 +799,22 @@ def not_in_chat_language(root, text):
     return not RUSSIAN_RE.search(text) and chat_language(root) == "ru"
 
 
-def chat_language(root):
+def chat_language(root, out=print):
     import project  # late: only these answers need the data file
     try:
-        return project.read(root, ("chat_language",))["chat_language"]
+        return project.read(root, ("chat_language",), out=out)["chat_language"]
     except project.Broken as e:
         raise Refuse(str(e))
 
 
+def says_russian(root):
+    """The language of the program's own words here. A data file that does not say keeps the Russian ones: a reader is never refused for a label."""
+    try:
+        return chat_language(root, lambda text: None) == "ru"
+    except Refuse:
+        return True
+
+
 def question_value(a, rec, data, root):
     """The checked question object --question or --resolve makes, or None when neither is given."""
     if a.question is not None and getattr(a, "resolve", None) is not None:
@@ -1263,7 +1271,7 @@ def cmd_owner_set(root, a):
 def show_word(root, wid):
     """The first line of the cited words, so that a wrong id is seen at once; a record with no words shows nothing."""
     records = words.read_registry(root)[0]  # owner_road has resolved wid, so the registry reads
-    for line in str(words.by_id(records)[wid].get("words") or "").splitlines()[:1]:
+    for line in str(words.by_id(records)[wid].get("words") or "").strip().splitlines()[:1]:
         shown = "".join(c if c.isprintable() else " " if c.isspace() else "" for c in line)
         print("  %s says: %s" % (wid, shown[:120]))
 
@@ -1321,7 +1329,7 @@ def group_cards(rows, cards, root=None):
     order = ["architect", "owner"] + ["topic:" + t for t in ids_of(rows, "topics")]
     labels = {}
     if root and any(group_key(c) in ("architect", "owner") for c in cards):
-        russian = chat_language(root) == "ru"
+        russian = says_russian(root)
         labels = {"architect": "Архитектору" if russian else "For the architect", "owner": "Владельцу" if russian else "For the owner"}
     labels.update({"topic:" + t["id"]: t["label"] for t in rows["topics"]})
     groups = [{"key": k, "label": labels.get(k, k), "records": [c for c in cards if group_key(c) == k]} for k in order]
@@ -1360,20 +1368,20 @@ def build_view(root, rows, data, who=None, release=False, answered=(), labelled=
 
 
 def answers_tail(root, rows, data):
-    """What the `line` adds while unclosed cards hold board answers: the count, the first ids, the door."""
+    """What the `line` adds while unclosed cards hold board answers: the count, the first ids, the door; the long form, then the short one."""
     held, error = board_answers.answered_cards(root)
     if error:
-        return "; board answers unknown: %s" % error[:50]
+        return "; board answers unknown: %s" % error[:50], "; board answers unknown"
     ids = [r["id"] for r in data["records"] if r["id"] in held and r["state"] not in words.CLOSED and is_queued(r, rows)]
     if not ids:
-        return ""
-    return "; answers from the board on %d card%s: %s%s -- read: worklist.py view --for owner" % (
-        len(ids), "" if len(ids) == 1 else "s", ", ".join(ids[:3]), ", ..." if len(ids) > 3 else "")
+        return ("",)
+    said, door = "; board answers on %d card%s" % (len(ids), "" if len(ids) == 1 else "s"), ": worklist.py view --for owner"
+    return said + " (%s%s)" % (", ".join(ids[:3]), ", ..." if len(ids) > 3 else "") + door, said + door
 
 
-def line_of(view, tail=""):
-    """At most 200 characters; the tail stays whole and the head gives way."""
-    limit = 200 - len(tail)
+def line_of(view, tails=("",)):
+    """At most 200 characters. With a tail the pieces give way whole, never half an id: the top card's text, its key but the id, the
+    ids of the tail, the top card; the counts and the release notice stay."""
     c, pr = view["counts"], view["counts"]["per_priority"]
     head = "work list: %d open (P1 %d, P2 %d, P3 %d), %d to re-decide, architect: %d, owner: %d" % (
         c["total"], pr["P1"], pr["P2"], pr["P3"], c["redecide"], c["for_architect"], c["for_owner"])
@@ -1381,10 +1389,16 @@ def line_of(view, tail=""):
         head += ", release: unknown -- %s" % view["release_error"].splitlines()[0][:60]
     elif c["release_passed"]:
         head += ", release %s: %d marked not done -- ask the owner" % (view["newest_tag"], c["release_passed"])
-    if not view["top"]:
+    t = view["top"][0] if view["top"] else None
+    lead = "; top: %s %s #%s %s " % (t["id"], t["milestone"] or "no milestone", t["rank"], t["priority"] or "-") if t else ""
+    tail = tails[-1]
+    if tail:
+        brief = "; top: %s " % t["id"] if t else ""
+        forms = ((tails[0], lead), (tails[0], brief), (tail, brief))
+        tail, lead = next((f for f in forms if len(head + f[1].rstrip() + f[0]) <= 200), (tail, ""))
+    limit = 200 - len(tail)
+    if not lead:
         return clipped(head, limit) + tail
-    t = view["top"][0]
-    lead = "; top: %s %s #%s %s " % (t["id"], t["milestone"] or "no milestone", t["rank"], t["priority"] or "-")
     room = min(60, limit - len(head) - len(lead))  # the key can take 60 characters (I6): the text gives way, the line keeps 200
     text = t["text"] if len(t["text"]) <= room else t["text"][:max(0, room - 3)] + "..."
     out = (head + lead + text) if room > 3 else (head + lead).rstrip()
````
