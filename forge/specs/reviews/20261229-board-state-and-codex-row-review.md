# t-11485ZSB review: the board's state controls and the Codex row

Reviewed: w/t-11484ZSB at 80ecae1bd against origin/main 372afb6c8. A fix is named by path::symbol with its line on that commit. One patch at the end carries all eight.

## Verdict

- A, the state controls (worklist.py, serve.py, board.js, board.md): fit_with_fixes -- the store's table is right in every cell run; the page misjudges two limits and holds a second table of moves
- B, the Codex row (budget.py): fit_with_fixes -- the measured form is matched; the line calls another chat's work this session's
- project.json, the row for measure/mybooks: fit -- the folder holds three Python tools, `project.py check` is green
- test_ratchets_root.py, the Windows fixture: fit_with_fixes -- it starts, and 11 of its 23 rows fail in a plain shell
- failure_class: none (no blocker). Fixes: 8, none blocks the merge, all belong to this round.

- Q1 fit to the spec: fit -- 1344 calls (6 starting cards, 7 wanted states, 16 field sets, 2 roads): 28 written, the 28 the table allows; every refusal left the file's bytes equal
- Q2 silent points: fit_with_fixes -- both conditions at once are refused, which is safe; fix 1 is the unsafe one
- Q3 seams: fit -- additive; `set_gap` gained a parameter with the old default
- Q4 class completeness: fit_with_fixes -- walked: axis 1 (set, owner-set, serve, page), the page's other limits (fixes 1, 2), both docs pages (5, 6), the Claude and posix rows (unchanged)
- Q5 tests: fit_with_fixes -- probe below; fix 8. No duplicate row, no subprocess per row, 67 test lines added against 118 code lines
- Q6 duplication and consistency: fit_with_fixes -- fixes 3 and 7
- Q7 code quality: fit_with_fixes -- fix 4, a branch nothing needs; the longest new function has 20 lines
- Q8 hygiene: fit -- no CR in the diff or in the base of board.js
- Q9 ratchets: not judged -- the branch is not pushed and has no pull request, so no CI run exists to read; the diff itself touches no ratchet row. Request: a draft PR and its run before the merge
- Q10 architecture: fit -- no invariant named in the commits; the one touched is AR-27 (an unknown is said): a call whose parent is gone goes to the orphan line, a listing fault to `hung check: ?`. VARIETY: nothing blocks on an unknown value
- Q11 judgment in code: fit -- shape and presence only
- Q12 one road: fit_with_fixes -- `owner-set` uses `state_fields`, `set_state` and `set_gap`; fix 7 is the step it leaves out. ROLES.md: nothing here is in `factory/`
- class completeness: axis 1 and the neighbours under Q4; leftover: none

## Findings

1. forge/board/board.js::tomorrow (484). The page counts the day by the local clock, the store by UTC (`worklist.py::today`). New York, 29.12 at 20:00: the page offers 30.12, the store refuses it, in English, as not after today. Berlin time only loses one legal day after midnight. Fix: the UTC day. Blocks: no.
2. forge/board/board.js::stateForm (479). `maxLength=500` makes the browser cut a pasted text with no word; the store's own rule is "it is never cut". 600 characters pasted as a reason -> 500 saved. Fix: say the count and the limit, send nothing. Blocks: no.
3. forge/board/board.js::stateMoves (9). A second copy of `worklist.py::OWNER_MOVES`, and a second 500; no test ties them, so a changed move leaves a button the store refuses. Fix: the server sends both. This also covers a board started before the merge: it reads the new page from disk but has no `state` action, so today's buttons answer «Неизвестное действие»; with the fix there are none until a restart. Blocks: no.
4. forge/hooks/budget.py::CODEX_NT (90). `(?!--__codex)` in `session` guards nothing met: by the dispatch's measurement hooks start from the app-server, never under the launcher; the mutant without it survives, and two spaces defeat it. It can go. Blocks: no.
5. forge/hooks/budget.py::own_line (653). One app process serves every chat, so chat A reads "1 tool calls of session <pid> ... then stop by pid" about chat B's command. Only a code comment says so. Fix: the row names whose calls they are. Blocks: no.
6. forge/docs/session.md (46) says the check works "in Claude Code"; it now works in the Codex app on Windows too. forge/docs/board.md (66): after "unfinished" was removed, it promises a place in the queue for any card; a done or dropped one has none. Commits 7be7b48ed and 9c4215c2e carry no `docs:` line; the fix commit needs one. Blocks: no.
7. forge/tools/worklist.py::cmd_owner_set (1298). `set` prints `names it: <cards>` after a drop, `owner-set` does not, so the Lead who drops a card on her word is not told who waits for it (the push check finds it later). Fix: one helper for both. Blocks: no.
8. forge/tests/test_ratchets_root.py::run (43). The child writes its refusal in the ANSI code page and the test reads UTF-8: 11 failed, 11 passed, 1 skipped here. With PYTHONUTF8=1 set: 22 passed, 1 skipped, the result L-706ZSB records. Fix: the encoding is set for the child. Blocks: no.

Not findings: store refusals reach her in English, as before; a tab in a pasted text is refused; a text over about 32,000 characters gives an OS error, and with fix 2 the page never sends one.

What can go (edge 10): the lookahead (4), `tomorrow`, `stateMoves` and the shared `condition` (1, 3).

## Seam and class notes

- Edge 5, over a scratch server: a second save with the old revision -> 409, bytes equal. In the page `saving` drops a second press; read, not run.
- Edge 4: `-ждёт <b>"x"</b> \` was stored as typed; the page writes through textContent. NUL, a newline and 501 characters -> 409, bytes equal.
- Edge 3: `--state open --priority P1 --after <card>` on a dropped card with no priority is one save.
- Edge 8: an empty command, a brace line, a first line `}`, quotes and CR LF inside give the right inner text.
- Edge 9: `NT_ROW` and the Claude row have no changed line.

## Spot-checks

- "The old row named nothing": the old pattern holds only the bash and cmd forms (read). The live listing was not repeated: Codex is out of bounds.
- "A program a finished call left behind is gone within 30 s": estimate, not verified by me.
- Part B came with no report, so its red-before was not attached; probe 1 stands in for it.
- The builder's `similar:` holds; its `friction:` is honest (not measured). README.md is already corrected on the branch.

probe (runner with `--root` on a clean scratch clone; control green before it):
- budget.py, orphans by `valid_parent` in place of `caller_of` -> outcome: killed
- budget.py, the lookahead dropped -> outcome: survived (finding 4)
- worklist.py, the priority rule skipped when a state is given -> outcome: killed

replacement texts: 1-8 re-read; not re-read: none. The patch was run: the page functions under node for every state, for text, date, both, neither, 500 and 600 characters, and with no `owner_state` from the server; test_serve.py and test_ratchets_root.py 80 passed, 1 skipped; test_hooks.py `-k hung` 21 passed; test_worklist.py `-k "names_it or owner"` 68 passed. `git apply --check` passes on the worktree. Not seen in a real browser: the new too-long message.

## Trail

- Read: the whole diff and its commit messages; worklist.py (text checks, place, state, set, owner-set), serve.py from `read_work` to the POST handler, board.js (head, card view, save), budget.py (host rows, hung check), _io.py (parent links), codex_hook.py, board.md whole, session.md and COORDINATOR.md at the `hung?:` lines, ROLES.md critic section, L-63, L-706ZSB, L-732ZSB, W-932ZSB.
- `pytest forge/tests/test_worklist.py -q -k owner` on the clone -> `65 passed, 285 deselected in 44.85s`
- the state table, a scratch test -> `cells 1344 written 28`
- `pytest forge/tests/test_ratchets_root.py -q` -> `11 failed, 11 passed, 1 skipped`
- `gh pr list --head w/t-11484ZSB --state all` -> `[]`
- The worktree was not written: `git status --porcelain` printed nothing at the end. The board on 8733 and Codex were not touched.

## Ready patch

Applies to 80ecae1bd with `git apply`.

```diff
diff --git a/forge/board/board.js b/forge/board/board.js
index f4d29301a..ad4e0c31d 100644
--- a/forge/board/board.js
+++ b/forge/board/board.js
@@ -5,15 +5,12 @@ const labels = {idea:"state.idea",specified:"state.specified",in_work:"state.in_
 const colors = {open:"#909ea9",in_work:"#428bc1",held:"#d5a649",done:"#40a78a",dropped:"#a49994"};
 const views = {board:"view.board",backlog:"view.backlog",tree:"view.tree",map:"view.map",questions:"view.questions"};
 const priorities = {none:"priority.none",P1:"priority.p1",P2:"priority.p2",P3:"priority.p3"};
-// The states the owner gives a card, by the state it is in (worklist.py OWNER_MOVES); a card a session holds says who can.
-const stateMoves = {open:["pause","drop"],held:["recondition","back","drop"],dropped:["back"]};
+// The states the owner gives a card come with the data (data.owner_state.moves); a card a session holds says who can.
 const stateLocks = {in_work:"state.locked_work",done:"state.locked_done"};
-const condition = {text:["text","state.waits_for"],date:["date","state.until"]};
 const stateActions = {
-  pause:{state:"held",label:"state.pause",fields:condition},
-  recondition:{state:"held",label:"state.recondition",fields:condition},
-  back:{state:"open",label:"state.back"},
-  drop:{state:"dropped",label:"state.drop",fields:{text:["text","state.reason"]}},
+  held:{label:"state.pause",fields:{text:["text","state.waits_for"],date:["date","state.until"]}},
+  open:{label:"state.back"},
+  dropped:{label:"state.drop",fields:{text:["text","state.reason"]}},
 };
 let texts=null, lang=null; // the table and its code, served with the data (texts.json)
 // A key the table lacks shows as itself, never as an empty label; values go in one pass, so a brace in a value stays a brace.
@@ -467,32 +464,31 @@ function sourceLink(path,title) {
 function stateControls(t) {
   const line=node("div","formline"), form=node("div","state-form");
   if(stateLocks[t.stored]) line.append(node("p","hint",say(stateLocks[t.stored])));
-  for(const a of (stateMoves[t.stored]||[]).map(name=>stateActions[name]))
-    line.append(button("state-button",say(a.label),()=>a.fields?stateForm(form,t,a):change({action:"state",id:t.id,state:a.state})));
+  for(const state of data.owner_state?.moves[t.stored]||[]) { // absent: a board started before this version
+    const {label,fields}=stateActions[state];
+    line.append(button("state-button",say(state===t.stored?"state.recondition":label),
+      ()=>fields?stateForm(form,t,state,fields):change({action:"state",id:t.id,state})));
+  }
   return [node("h3","",say("detail.state")),line,form];
 }
-function stateForm(form,t,a) {
+function stateForm(form,t,state,fields) {
   const inputs={};
-  const rows=Object.entries(a.fields).map(([key,[type,caption]])=>{
+  const rows=Object.entries(fields).map(([key,[type,caption]])=>{
     const label=node("label","",say(caption)), input=node("input","");
     input.type=type;inputs[key]=input;label.append(input);
-    if(type==="date") input.min=tomorrow(); else input.maxLength=500; // the store's own limits, met before the call
+    if(type==="date") input.min=new Date(Date.now()+86400000).toISOString().slice(0,10); // the store's day is UTC
     return label;
   });
-  form.replaceChildren(...rows,button("save",say("state.save"),()=>sendState(t,a,inputs)));
-}
-function tomorrow() {
-  const d=new Date();d.setDate(d.getDate()+1);
-  return [d.getFullYear(),d.getMonth()+1,d.getDate()].map(n=>String(n).padStart(2,"0")).join("-");
+  form.replaceChildren(...rows,button("save",say("state.save"),()=>sendState(t,state,inputs)));
 }
-// A pause takes words or a date, never both; a drop takes its reason.
-function sendState(t,a,{text,date}) {
-  const day=date?.value;
+// A pause takes words or a date, never both; a drop takes its reason. A text over the store's limit is named, never cut.
+function sendState(t,state,{text,date}) {
+  const day=date?.value, max=data.owner_state.text_max, n=[...text.value].length;
   if(date&&!date.reportValidity()) return;
-  text.setCustomValidity(text.value.trim()||day ? "" : say(date?"state.need_one":"state.need_reason"));
+  text.setCustomValidity(n>max ? say("state.too_long",{n,max}) : text.value.trim()||day ? "" : say(date?"state.need_one":"state.need_reason"));
   if(!text.reportValidity()) return;
   if(text.value.trim()&&day) return message(say("state.not_both"),true);
-  change({action:"state",id:t.id,state:a.state,...(day?{date:day}:{text:text.value})});
+  change({action:"state",id:t.id,state,...(day?{date:day}:{text:text.value})});
 }
 function show(t) {
   active=t.id;
diff --git a/forge/board/serve.py b/forge/board/serve.py
index 6b6f38ca5..391aacf65 100644
--- a/forge/board/serve.py
+++ b/forge/board/serve.py
@@ -195,7 +195,8 @@ def snapshot(work=None):
     revision = version(stamp + word_bytes)
     code, texts = screen()
     return dict(lang=code, texts=texts, epics=rows["epics"] + [unsorted(texts)], milestones=milestones, past=past, tasks=tasks, backlog=backlog, questions=questions,
-                responses=responses, revision=revision, checkout=CHECKOUT, board_areas=setting("board_areas"))
+                responses=responses, revision=revision, checkout=CHECKOUT, board_areas=setting("board_areas"),
+                owner_state=dict(moves=worklist.OWNER_MOVES, text_max=worklist.TEXT_MAX))
 
 
 def chosen(q, body):
diff --git a/forge/board/texts.json b/forge/board/texts.json
index f34924e1e..1b3b61846 100644
--- a/forge/board/texts.json
+++ b/forge/board/texts.json
@@ -38,6 +38,7 @@
     "state.need_one": "Напишите, чего ждёт карточка, или выберите дату.",
     "state.need_reason": "Напишите, почему снимаете карточку.",
     "state.not_both": "Оставьте что-то одно: условие или дату.",
+    "state.too_long": "Здесь {n} знаков, а помещается не больше {max}: сократите.",
     "state.locked_work": "Карточку взяла в работу сессия: статус меняет только она, скажите ей.",
     "state.locked_done": "Карточка готова: открыть её заново может только сессия.",
 
@@ -201,6 +202,7 @@
     "state.need_one": "Write what the card waits for, or choose a date.",
     "state.need_reason": "Write why you drop the card.",
     "state.not_both": "Keep one of the two: the condition or the date.",
+    "state.too_long": "This is {n} characters, over {max}: make it shorter.",
     "state.locked_work": "A session has this card in work: only it changes the state, so tell it.",
     "state.locked_done": "This card is done: only a session reopens it.",
 
diff --git a/forge/docs/board.md b/forge/docs/board.md
index 0c13aeff6..83405f1fc 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -63,7 +63,7 @@ The board, backlog and goal tree also have a search field, a milestone selector,
 
 ## What you can set
 
-Click a card to open it. There you can choose its milestones, its priority and its place in the queue, and change its state. In the backlog you can also drag a row.
+Click a card to open it. There you can choose its milestones and its priority, change its state and, while it is unfinished, its place in the queue. In the backlog you can also drag a row.
 
 A priority is written when you choose it, and a dragged row when you drop it. Milestones ticked in the card, and a place typed there, wait until you press their button. Each is written into `forge/worklist.yaml`, marked as yours. After that `worklist.py set`, the command agents use to change a card, refuses to overwrite that value.
 
diff --git a/forge/docs/session.md b/forge/docs/session.md
index 38f2cbfa6..d5cdfdc4c 100644
--- a/forge/docs/session.md
+++ b/forge/docs/session.md
@@ -43,7 +43,7 @@ The snapshot is named, and its contents are not printed. If no start text appear
 - An open task was issued and is not yet accepted or rejected. `RESULT PENDING` means the worker's return is journaled and nobody has judged it. `PREPARED` means an id was issued and no launch is recorded.
 - Other sessions are those whose journal does not end with a `session_end` line. Those active in the last 24 hours get a row with their open tasks, five rows at most; the rest are counted.
 - An old process is one whose command names a folder of the project and that is more than two hours old (by default; `forge/hooks/limits.json`). The start lists them and stops nothing.
-- During the work, in Claude Code, a hook looks from time to time for a command of the session that has run for more than an hour (`hung_after_s` in the same file) and names it in a line `hung?:`. It stops nothing; by rule the session looks at the process and then ends it or says why it stays.
+- During the work, in Claude Code and in the Codex app on Windows, a hook looks from time to time for a command of the session (in the Codex app, of any of its chats) that has run for more than an hour (`hung_after_s` in the same file) and names it in a line `hung?:`. It stops nothing; by rule the session looks at the process and then ends it or says why it stays.
 
 ## What the start changes on disk
 
diff --git a/forge/hooks/budget.py b/forge/hooks/budget.py
index 1384bb299..10c5e93d1 100644
--- a/forge/hooks/budget.py
+++ b/forge/hooks/budget.py
@@ -87,9 +87,9 @@ NT_ROW = {"wrapper": "(?s)(?:%s)|(?:%s)" % (BASH_FORM, CMD_FORM),
 # (Codex's own opening lines up to a `}` at the line's start, then the command) under a launcher, `codex.exe --__codex-windows-mxc`, whose
 # parent is the app's one `codex.exe ... app-server`; that process serves every chat of the app, so a line names the calls of them all.
 # A program that a finished call left behind is ended by Codex: it was gone within 30 s.
-CODEX_NT = {"session": r'^"?[^"]*?\\codex\.exe"?(?:\s+(?!--__codex)|$)', "launcher": r'^"?[^"]*?\\codex\.exe"? --__codex-windows-mxc(?:\s|$)',
+CODEX_NT = {"session": r'^"?[^"]*?\\codex\.exe"?(?:\s|$)', "launcher": r'^"?[^"]*?\\codex\.exe"? --__codex-windows-mxc(?:\s|$)',
             "wrapper": r'(?s)^"?[^"]*?\\(?:pwsh|powershell)\.exe"? .*?-Command "try \{ \[Console\]::OutputEncoding=',
-            "inner": r'(?s)\n\}\r?\n(.*?)"?\s*$'}
+            "inner": r'(?s)\n\}\r?\n(.*?)"?\s*$', "of": "any chat of the app process"}
 # t-9713 (c): posix shapes measured on a Linux host (ps -eo args=): the session is `/opt/claude-code/bin/claude ...`, a Bash call is
 # its direct child `/bin/bash -c source <snapshot> ... eval '<cmd>' < /dev/null && pwd -P ...`; claude only (codex/posix unmeasured)
 POSIX_ROW = {"session": r"^(?:\S*/)?claude(?:\s|$)", "wrapper": r"(?s)^(?:\S*/)?bash -c source .*\beval '",
@@ -650,9 +650,9 @@ def own_line(own, sess, by, row, now, lim):
     n = lim["rows_max"]
     items = [call_text(r, row, by, now, n) for r in own[:n]]
     more = " and %d more" % (len(own) - n) if len(own) > n else ""
-    return ["hung?: %d tool calls of session %d older than %d s: %s%s -- check pid, start and command, then stop by pid "
+    return ["hung?: %d tool calls of %s %d older than %d s: %s%s -- check pid, start and command, then stop by pid "
             "or leave it (the Lead); a run started on purpose ends its command with '# %s' and shows as long run: until %d s" % (
-                len(own), sess[0], lim["hung_after_s"], "; ".join(items), more, LONG_RUN, 4 * lim["hung_after_s"])] if own else []
+                len(own), row.get("of", "session"), sess[0], lim["hung_after_s"], "; ".join(items), more, LONG_RUN, 4 * lim["hung_after_s"])] if own else []
 
 
 def orphan_line(orphans, row, now, n):
diff --git a/forge/tests/test_hooks.py b/forge/tests/test_hooks.py
index aaa33ab64..3a7bdfa35 100644
--- a/forge/tests/test_hooks.py
+++ b/forge/tests/test_hooks.py
@@ -1933,7 +1933,7 @@ def test_hung_host_by_key(tmp_path, monkeypatch):  # K7: one road; the codex row
     # expected from: L-63, the listing of 29.12.2026 (paths redacted): call <- launcher <- app-server; the hook's own pwsh is no call
     text = get(mxc(150, 100, 3602), call(201, 150, 3601, "Start-Sleep 900"), call(202, 100, 3700, "if (1) {\n}\necho b"),
                (203, 100, NOW - 9000, r'"C:\p\pwsh.exe" -NoProfile -Command "& python -B x.py"'))
-    assert "hung?: 2 tool calls of session 100" in text and " 1h00m sleep Start-Sleep 900 -- check" in text and "echo b" in text
+    assert "hung?: 2 tool calls of any chat of the app process 100" in text and " 1h00m sleep Start-Sleep 900 -- check" in text and "echo b" in text
     assert "hung?" not in get(mxc(150, 100, 3602), call(201, 150, 3600, "x")) and "orphan calls" not in text
     gone = get(mxc(150, 999, 3602), call(201, 150, 3601, "Start-Sleep 900"))  # its app is gone, the launcher lives
     assert "hung?" not in gone and "201@" in orphan_line(gone)
diff --git a/forge/tests/test_ratchets_root.py b/forge/tests/test_ratchets_root.py
index 06e15c7f7..f9fbb2b51 100644
--- a/forge/tests/test_ratchets_root.py
+++ b/forge/tests/test_ratchets_root.py
@@ -40,7 +40,8 @@ def root_link(world):
 
 def run(w, row, cwd, env):
     script, *rest = [x.format(**w) for x in row.split()]
-    env = dict(os.environ, **{k: v.format(**w) for k, v in env.items()})
+    utf8 = {"PYTHONIOENCODING": "utf-8"} if os.name == "nt" else {}  # a child's pipe is in the ANSI code page there
+    env = {**os.environ, **utf8, **{k: v.format(**w) for k, v in env.items()}}
     return subprocess.run([sys.executable, "-B", os.path.join(ROOT, script), *rest], cwd=os.path.join(ROOT, cwd.format(**w)),
                           env=env, capture_output=True, encoding="utf-8", errors="replace", timeout=120)
 
diff --git a/forge/tests/test_worklist.py b/forge/tests/test_worklist.py
index c9211437b..e2228fe42 100644
--- a/forge/tests/test_worklist.py
+++ b/forge/tests/test_worklist.py
@@ -1720,6 +1720,8 @@ def test_named_and_left_in_a_repo_and_names_it(box):  # expected from: spec sect
             json.dump(dict(WORDS, records=list(recs)), fh)
 
     assert "names it: " + ids[1] in box("set", ids[0], "--state", "dropped", "--reason", "gone")[1]
+    assert box("owner-set", ids[0], "--state", "open", "--by", "pane")[0] == 0
+    assert "names it: " + ids[1] in box("owner-set", ids[0], "--state", "dropped", "--reason", "gone", "--by", "pane")[1]
     edited = [dict(WORDS["records"][0], words=ids[2])] + WORDS["records"][1:]
     words_file(*edited)  # a record of the base, edited to name a card: only an added one counts
     g1, g2 = "red: %s: names %s, closed in this change" % (ids[1], ids[0]), "red: %s: named by W-9 of this change" % ids[2]
diff --git a/forge/tools/worklist.py b/forge/tools/worklist.py
index c6527fc51..0c47e9d42 100644
--- a/forge/tools/worklist.py
+++ b/forge/tools/worklist.py
@@ -1195,6 +1195,13 @@ def replaced_lines(was, plain):
             for f, old in was.items() if old and plain.get(f, old) != old]
 
 
+def show_naming(data, a):
+    """After a card is closed, by either road: the live cards that name it, which may wait for it."""
+    cards = naming(data["records"], a.id) if a.state in words.CLOSED else []
+    if cards:
+        print("names it: " + ", ".join(cards))
+
+
 def cmd_set(root, a):
     def run():
         rows, data = writable(root)
@@ -1217,9 +1224,7 @@ def cmd_set(root, a):
             hist(rec, ts, session, rec["state"], rec["state"], text_check(a.note))
         save(root, data)
         print("\n".join(["set %s" % a.id] + replaced_lines(was, plain)))
-        cards = naming(data["records"], a.id) if a.state in words.CLOSED else []
-        if cards:
-            print("names it: " + ", ".join(cards))
+        show_naming(data, a)
         return 0
     return locked(root, run)
 
@@ -1296,6 +1301,7 @@ def cmd_owner_set(root, a):
             place(data, rows, rec, a, ts, src, True, root)
         save(root, data)
         print("owner-set %s (%s)" % (a.id, src))
+        show_naming(data, a)
         if a.word:
             show_word(root, a.word)
         return 0
```
