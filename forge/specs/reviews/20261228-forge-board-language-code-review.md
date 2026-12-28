# Code review: the board in Russian and English (t-11437ZSB)

Reviewed: `ff3981d08` on `w/t-11434ZSB`, read-only. Everything was run in clones in scratch.

t-11434ZSB: fit_with_fixes -- the Russian board and every write are unchanged; three faults show only with a broken data file or a part-filled third column. Nothing blocks; fixes 1 to 6 are the patch below.

## Findings

**1. Medium, fix before merge. An open English page turns Russian when the data file breaks.** `forge/board/board.js:560`.
Input: `chat_language` is `en`, the backlog is open, `project.json` is cut to `{`, the page reads again (it does so on focus).
Output: the menu, title and calibration line are Russian; the heading over the backlog reads «Доска задач», the product's name became «План работ»; the list stays English until the file is mended.
Fix: take the texts of a failed reply only while no data is loaded.

**2. Medium, fix before merge. A third column without `meta.locale` leaves the board, backlog and goal tree empty.** `board.js:422`, `board.js:579`.
Input: a `de` column, the English one less `meta.locale`.
Output: the notice `Invalid language tag: meta.locale` and no cards; the calibration line says the journal data is incomplete, which is false.
Cause: `say()` returns the key, which is passed on as a locale. Fix: read the value itself; absent, the browser's locale is used.

**3. Low, fix before merge. The same column without `approve.stored` refuses every approval.** `serve.py:211`.
Output: status 500, `{"error": "'approve.stored'"}`. Before the commit a `de` project stored `Approved`.
Fix: fall back to `Approved`; a key must never be stored as the owner's words.

**4. Low, fix before merge. `board.md` does not say what `en-US` does.** `forge/docs/board.md`, "What is on the screen".
The data file refuses `en-US`, `EN` and `english`, so the board is Russian. Fix: the page names the form of the value, and says to copy `en` whole for a new column.

**5. Low, fix before merge. Three English texts read badly to a person who sees only them.** `texts.json`: `timeline.progress` ("done 3 of 5"), `error.registry_busy` ("Another write holds the record"), `backlog.hint` ("also into another milestone"). The other texts of both columns read well.

**6. Low, fix before merge. Two test rows are weaker than what they state.** `test_serve.py:477` accepts any English text for any refusal, so a wrong refusal passes. `test_do_get_routes_and_refusals` asks a failed read only for `error`, not for the texts. No row runs `install()` or `load()`. The patch tightens the two and adds one.

**Note, no fix proposed.** English dates are `en-GB`: 05/12/2026 is 12 May to an American reader. One date format serves both languages and the Russian must stay, so the choice is the Lead's.

## Edges

- 1 language by the setting: fit_with_fixes -- `ru` Russian; `en`, `de`, `uk` English; absent, null, cut, empty, not UTF-8, no file: Russian. The builder is right: `ru-RU` and `en-US` are refused, so Russian. `rus` is accepted and gives English, as `board.md` says (Russian for `ru`). Findings 1 and 4.
- 2 key or placeholder in one language alone, empty text: fit -- the row compares key sets, placeholder sets and blanks.
- 3 a key the file lacks: fit_with_fixes -- shown as itself, except findings 2 and 3. No key is built in code.
- 4 `texts.json` broken: fit -- absent, half, a list for a column (in the browser), a folder, not UTF-8 (`screen()` alone): one English sentence. With `{"en":{}}` finding 2 applies.
- 5 hostile values: fit -- `<b>`, `&`, quotes, `{id}`, `{text}` came out as typed, on the page and in the store.
- 6 numbers 1, 2, 5, 21: fit -- no wording needs a plural.
- 7 dates and search: fit -- the English board finds the same 34 cards for a Russian word in either case; dates: the note.
- 8 Russian word for word: fit -- old and new gave equal lists of texts, titles, placeholders and labels in 10 views (5 in each of 2 areas), 3 further states and the dialogs of all 763 cards. Condition: this repository's data, a 1440 px window, white space folded.
- 9 first paint: fit -- until the data comes the labels are empty, no key and no wrong language; `/api/board` answered in 0.44 s.
- 10 refusals: fit -- every refusal of the board's own is in the page's language, but for the lost `texts.json` (English) and the old server (both languages), where it is not known; a tool's text passes unchanged. The bare 400, 403 and 404 pages of the HTTP library stay English, as before; of the page's own requests only an answer over 64 KB meets one.
- 11 launcher: fit -- by `forge_build.chosen` the release holds `open-board.cmd` and not the Russian-named file, which is tracked (control). It ran from a folder with Cyrillic, spaces, `&` and `%` in its name, on a stand-in `serve.py`.
- 12 function split: fit -- 4,112 bodies through the old and the new `change()`: 0 differences in outcome, error text, command and record, in Russian, and in English after mapping the refusals by key. Condition: the subprocess was recorded, the date and session masked. Real writes in Russian (priority, milestones, two moves, approval, option, own answer) left equal stores in both clones, ids and dates masked. In English the three answers were written for real from the browser; priority, milestones and moves only with the subprocess recorded.

## Standing questions

- Q1 spec: fit_with_fixes -- findings 1 to 3. Q5 tests: fit_with_fixes -- finding 6; the branch adds 287 test lines against 574 code lines.
- Q2, Q3, Q4, Q8, Q10, Q11, Q12: fit -- an unreadable setting gives Russian as `says_russian` does; LF kept; one producer of the table (`screen`).
- Q6 duplication and consistency: none found: grep of `chat_language|says_russian` over forge's Python files; `say` stands in two languages of need.
- Q7 code quality: none found: `card`, `chosen`, `move` are 11, 26 and 9 lines; no dead key or branch.
- Q9 ratchets: not judged -- no pull request, so no CI run of `ff3981d08`. Request to the Lead: give the branch one, or merge it into #374, and read that run.
- factory lines of the role: not applicable, no `factory/` file in the diff.

class completeness: surface "a table served with the data": absent, cut, wrong type, part-filled, changed under an open page, hostile value; the three places that use a text as more than text (locale twice, stored words once) are in the patch.

probe: none -- three calls of `mutate_once.py` were refused as `invalid` before any change (two named a test file without a row, one a `.js` target), which spends the limit of three. In place of a kill: the patch's added checks on the unpatched code gave 5 failed, 40 passed.

replacement texts: 1 to 6 re-read; not re-read: none. Traced through a browser on patched code: a cut data file under an open page, `{"en":{}}`, a `de` column without the three keys, an approval there; the Russian comparison repeated, equal again.

## Trail

- Read whole: the commit, the board's files, `board.md`; in part: `test_serve.py`, `worklist.py`, `project.py`, `forge_build.py`, `forge/TESTING.md`.
- `pytest forge/tests/test_serve.py` at `ff3981d08`: `44 passed in 21.00s`; with FORGE_BASE: `44 passed in 16.98s`. Patched: `45 passed in 6.18s`; with FORGE_BASE: `45 passed in 10.83s`.
- Differential: `ru old/new (4112, 4112, 0, [])`, `en old translated/new (4112, 4112, 0, [])`.
- Launcher: `0 b"STUB ['--open'] False\r\n"`. Release: `1.0.0-alpha.1`, 163 files.
- `git apply --check` on a clean clone of `ff3981d08`: exit 0. Servers (ports 8792 to 8798) are stopped; the reviewed tree is clean.
- Scripts and `fix.patch`: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11437ZSB-1/`.

## Patch against ff3981d08

```diff
diff --git a/forge/board/board.js b/forge/board/board.js
index b40224faa..22333dd3f 100644
--- a/forge/board/board.js
+++ b/forge/board/board.js
@@ -419,7 +419,7 @@ function render() {
     $("#content").replaceChildren(grid);
     return;
   }
-  const locale=say("meta.locale");
+  const locale=texts["meta.locale"]; // absent: the browser's own; a key is no locale, and the call would throw
   const search=$("#search").value.trim().toLocaleLowerCase(locale);
   const items=tasks.filter(t=>inArea(t.e) && (view!=="backlog"||t.rank!==undefined) && (view!=="tree"||!closed(t)) && (!filter.size||filter.has(t.e.id)) &&
     matchesMilestone(t,milestone) && (!urgency.size||urgency.has(t.priority)) &&
@@ -557,7 +557,7 @@ async function load() {
   try{
     const res=await fetch("/api/board"), payload=await res.json();
     if(!res.ok) {
-      if(payload.texts) localize(payload);
+      if(payload.texts && !data) localize(payload); // an open page keeps its language: a broken data file answers in Russian
       throw Error(payload.error||say("page.read_failed"));
     }
     install(payload);render();
@@ -576,7 +576,7 @@ function displayCalibration(info,now=new Date()) {
   // seven days to the second, as session_start.py::calibration_text counts
   const next=new Date(last.getTime()+7*86400000),late=now>next;
   const day=d=>Date.UTC(d.getFullYear(),d.getMonth(),d.getDate());
-  const fmt=d=>d.toLocaleDateString(say("meta.locale"),{day:"2-digit",month:"2-digit",year:"numeric"});
+  const fmt=d=>d.toLocaleDateString(texts["meta.locale"],{day:"2-digit",month:"2-digit",year:"numeric"});
   const today=day(next)===day(now);
   const status=late?say("calibration.late",{date:fmt(next)}):today?say("calibration.today"):say("calibration.next",{date:fmt(next)});
   el.textContent=say("calibration.last",{date:fmt(last),status});
diff --git a/forge/board/serve.py b/forge/board/serve.py
index f9f37144d..4309961e2 100644
--- a/forge/board/serve.py
+++ b/forge/board/serve.py
@@ -208,7 +208,7 @@ def chosen(q, body):
         raise Refused("error.choose_action")
     title = ""
     if mode == "approve":  # stored as the owner's words, so it takes the chat language
-        title = screen()[1]["approve.stored"]
+        title = screen()[1].get("approve.stored", "Approved")  # never a key as the owner's words
     if option is not None:
         selected = next((o for o in q.get("options", []) if o["id"] == option), None)
         if not selected or mode != "answer":
diff --git a/forge/board/texts.json b/forge/board/texts.json
index a801b4619..b6af801fd 100644
--- a/forge/board/texts.json
+++ b/forge/board/texts.json
@@ -194,7 +194,7 @@
     "board.empty": "No tasks",
     "board.none_found": "No matching tasks.",
 
-    "backlog.hint": "The overall working order: milestones in sequence, and by number within a milestone. Independent tasks can run in parallel. Change a position in the card or drag the row, also into another milestone.",
+    "backlog.hint": "The overall working order: milestones in sequence, and by number within a milestone. Independent tasks can run in parallel. Change a position in the card or drag the row, even into another milestone.",
     "backlog.drop_here": "Empty. Drag a card here.",
 
     "bar.milestone": "Milestone",
@@ -205,7 +205,7 @@
 
     "timeline.more": "{n} more",
     "timeline.done": "done",
-    "timeline.progress": "done {done} of {total}",
+    "timeline.progress": "{done} of {total} done",
 
     "tree.goal": "Epic goal: {goal}",
 
@@ -286,7 +286,7 @@
     "error.choose_option": "Choose one of the options of this question.",
     "error.empty_answer": "Choose an option or write an answer.",
     "error.too_long": "The answer is too long for the record (limit 8192 bytes of UTF-8).",
-    "error.registry_busy": "Another write holds the record. Save again.",
+    "error.registry_busy": "Another session is writing to the record of your words. Save again.",
     "error.not_saved": "The answer was not saved. {detail}",
     "error.milestone": "Unknown milestone.",
     "error.stale": "The plan has changed. Reload the page and try again.",
diff --git a/forge/docs/board.md b/forge/docs/board.md
index 1f9a32311..f053a4371 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -45,9 +45,10 @@ If the port is taken, it prints that and stops; choose another with `--port`. Wi
 ## What is on the screen
 
 The screen follows `chat_language` in `forge/project/project.json`: Russian for `ru`, and also when that file
-does not say or cannot be read; English for another language, such as `en` or `de`. The texts stand in
-`forge/board/texts.json`, a column per language; another column, named by its code, adds a language. Your cards,
-epics and milestones are shown as written. A new project shows your product's name as the heading, and on the left:
+does not say, cannot be read or holds a value the forge refuses: a language is two or three lower-case letters, so
+`en` and not `en-US`. Another language, such as `en` or `de`, gives English. The texts stand in
+`forge/board/texts.json`, a column per language; another column, named by its code, adds a language: copy `en` whole
+and translate it, for a text the column lacks shows as its key. Your cards, epics and milestones are shown as written. A new project shows your product's name as the heading, and on the left:
 
 | Part | What it does |
 |---|---|
diff --git a/forge/tests/test_serve.py b/forge/tests/test_serve.py
index b459be072..2b290e9c7 100644
--- a/forge/tests/test_serve.py
+++ b/forge/tests/test_serve.py
@@ -263,7 +263,7 @@ def test_do_get_routes_and_refusals(monkeypatch, tmp_path):
         assert [request("GET", p)[0] for p in ("/nope", "/source?path=other.md", "/source?path=", "/source?path=../x")] == [404] * 4
         (tmp_path / "forge" / "worklist.yaml").unlink()
         status, data = request("GET", "/api/board")
-        assert status == 500 and "error" in json.loads(data)
+        assert status == 500 and {"error", "lang", "texts"} <= set(json.loads(data))  # t-11434ZSB edge 9: a failed first load has its words
     finally:
         server.shutdown()
 
@@ -474,10 +474,11 @@ def test_server_refusals_and_payload_in_english(monkeypatch, tmp_path):
     store = world(monkeypatch, tmp_path, [rec("L-3A")], chat_language="en")
     got = serve.snapshot()
     assert (got["lang"], got["texts"], got["epics"][-1]["title"]) == ("en", columns()["en"], columns()["en"]["unsorted.label"])
-    for body in ({"revision": "x"}, {"revision": got["revision"], "id": "no"}, {"revision": got["revision"], "action": "answer"}):
+    for body, key in (({"revision": "x"}, "error.stale"), ({"revision": got["revision"], "id": "no"}, "error.no_card"),
+                      ({"revision": got["revision"], "action": "answer"}, "error.question_gone")):
         with pytest.raises(ValueError) as refused:
             serve.change(body)
-        assert str(refused.value) in columns()["en"].values()
+        assert str(refused.value) == columns()["en"][key]
     store.unlink()
     with pytest.raises(ValueError, match="no work list"):
         serve.read_work()
@@ -505,6 +506,7 @@ def test_texts_file_battery(monkeypatch, tmp_path, content, table):
         assert list(serve.failure(ValueError("x"))) == ["error"] and "cannot be read" in serve.say("a.b")
     else:
         assert serve.screen()[1] == table and serve.say("no.key") == "no.key"
+        assert serve.chosen({"when": "decision"}, {"mode": "approve"}) == ("approve", "Approved")  # never a key as the owner's words
 
 
 @pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
@@ -517,3 +519,30 @@ def test_script_puts_hostile_text_as_text(tmp_path):
     assert got == ['<b> "{w}<i>" & {w} {', "no.key"] and "innerHTML" not in source("board.js")
     words = {w.strip() for w in re.findall(r">([^<>]*)<", source("index.html"))} - {""}
     assert words == {"F", "Forge", "/", "?"} and not re.search("[\u0400-\u04ff]", source("index.html"))
+
+
+FAILED_READS = """
+const failed=(lang,title)=>({ok:false,json:async()=>({error:"broken",lang,texts:{"page.title":title}})}), replies=[failed("en","Plan")];
+"""
+FAILED_CASES = """
+document.documentElement={};
+setTimeout(async()=>{
+  const got=[lang,document.title];
+  install({lang:"en",texts:{"page.title":"Plan"},board_areas:[],epics:[],tasks:[],milestones:[]});
+  replies.push(failed("ru","План")); await load();
+  displayCalibration({complete:true,last:"2026-12-01T12:00:00"}); // the table holds no meta.locale
+  console.log(JSON.stringify([...got,lang,document.title,$("#notice").textContent,$("#calibration").textContent]));
+});
+"""
+
+
+@pytest.mark.skipif(not shutil.which("node") and not os.environ.get("CI"), reason="node runs the page's script; none on this machine")
+def test_failed_read_and_the_page_language(tmp_path):
+    """expected from: t-11434ZSB edges 1, 3 and 9: a failed first read brings the words; a later one leaves an open page's language."""
+    script = tmp_path / "failed.js"
+    waits = "fetch=()=>new Promise(()=>{})"
+    assert waits in PROBE
+    probe = PROBE.replace(waits, "fetch=u=>u===\"/api/board\"&&replies.length?Promise.resolve(replies.shift()):new Promise(()=>{})")
+    script.write_text(FAILED_READS + probe + source("board.js") + FAILED_CASES, encoding="utf-8")
+    got = json.loads(subprocess.run(["node", str(script)], capture_output=True, check=True, timeout=30).stdout)
+    assert got == ["en", "Plan", "en", "Plan", "broken", "calibration.last"]
```
