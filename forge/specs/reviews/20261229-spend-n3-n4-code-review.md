# Code review: N3, N4 and the counting's second fix (t-11583ZSB)

Tree: branch w/L-739ZSB-join, head 935b3c03d. Critic, 29.12.2026.

N3 (t-11580ZSB, 34c124623..c680ca33f): blocker -- one git setting of the person sends the counts to another address, exit 0 (A1)
N4 (t-11576ZSB and the Lead's edits, a403d1aa9..fd8c1dac7): fit_with_fixes -- a late answer hides a run that is going (B1)
the fix diff (34c124623..e1fad2657): fit_with_fixes -- R1 is half closed (C1), and replies with no id vanish in one case that was right before (C2)
tests: fit_with_fixes -- three of six mutants survived (A2, B2, C3)
failure_class: capability

With the patch below all three are fit. It applies to 935b3c03d by `git apply`.

## Findings

Tokens are invented. "Want" is a hand count.

### N3

A1. **Counts reach another address.** spend_share.py:144-151. Blocks.
- `check_address` asks git about a remote named `spend`, but the calls name the address itself. Git obeys the settings of a remote of that name too.
- Run, two bare repositories, the person's `.gitconfig` holds `[remote "<address>"]` and one of:

| Setting | 935b3c03d | With the patch |
|---|---|---|
| `pushurl = <other>` | exit 0, all in the other | exit 3, nothing sent |
| `pushurl = <address>`, then `pushurl = <other>` | exit 0, in both | exit 3, nothing sent |
| `url = <other>` | exit 0, all in the other | exit 3, nothing sent |

- The public test asks the named address alone, so the other one may be public. The setting is rare, but the refusal promises exactly this.
- Fix: the remote is named by the address, and all its addresses are compared (`get-url --all`).

A2. **No row holds the person's git config away from local calls.** test_spend_share.py:81. Fix before merge. The mutant that drops `LOCAL` survives. Fix: `commit.gpgSign` with an absent program in the first test's config.

A3. **spend-devices.md, two gaps.** Fix before merge.
- Line 22, what is sent: the numbers of started agents and of compactions and the largest context (`launches`, `compactions`, `peak`) are sent and not named.
- Line 69: behind a proxy named only in the global git config the answer is "cannot tell" at every run, and the page says "often no network". Run: `visible` ignored a global `http.proxy` and used the environment's.

A4. **`copy_own` nests five levels and reads each file twice.** spend_share.py:200-221. Fix before merge. The patch has one level and 13 lines instead of 22; what is judged is still what is sent.

### N4

B1. **A run that is going disappears from the header.** board.js:669-679. Fix before merge.
- A click into a window that had no focus sends a GET (focus), then the POST. When the GET's answer comes last, it shows "not running", frees the button and stops the poll.
- Run in node with that order of answers: text `since 9` becomes empty, the button is enabled, no timer is left. With the patch the text, the button and the timer stay.
- The run itself is not hurt; the next focus shows it.

B2. **No row for `PYTHONUNBUFFERED`.** test_serve.py:693. Fix before merge. The mutant survives; without it a held line can stand after the refusal and be shown as the reason (the builder's own probe).

### The fix diff

C1. **R1 again, when only the last write of the state is refused.** spend.py:623-624. Fix before merge.
- s-1 has 10, its worker 20; the worker goes, s-1 grows by 5. The first write of `state.json` passes, the last is refused, three runs: 35, 40, 45, and 50 for good. Want 35.
- The result of the last `write_state` is unread. This is no kill: the process lives and can put the counts back. The patch does.

C2. **Replies with no id: a conversation in two project folders loses some.** spend.py:405-407. Fix before merge.
- `s-1.jsonl` stands in two folders, one reply with no id in each, 10 and 7: 17 at 34c124623, now 10.
- The id is made of the file's name and the place, which are equal in both. The patch takes time and size instead, so a copied reply still counts once.
- How often real transcripts hold such replies is not measured.

C3. **No row for R5.** test_spend_counts.py:216. Fix before merge. The mutant of the second look survives.

R1: half (C1). R2: fixed, with C2. R3, R4, R6, R8, R9: fixed. R5: fixed, untested (C3). R7: fixed.

## What can go

- Done in the patch: the second reading and judging in `copy_own` (22 lines to 13).
- Possible, not done: the class `Fault` can be a plain `OSError(why)`, since `rounds` treats both alike (about 5 lines). The name helps the reader; the Lead's choice.
- Nothing else: each of the 12 refusals, `said`, `drop` and the two sets of config carry an edge.

## For the Lead

- Spec, section 5: item 5(a) says `remote.spend.url`, and the line "git would go elsewhere" gets two more setting names.
- Limits that stay, no fix: a `remote.<address>.vcs` that names a helper the person installed is not seen (an absent helper: exit 3, nothing sent). An ssh address is accepted by its path, whatever its host (the spec's rule). A kill between a counts file and the state (settled).

## Edges

N3, 18: 1, 4, 5, 7, 8, 9, 11, 13, 16 by the tests; 2 by its test and a mutant; 3 by reading (`check` opens each round); 6 and 10 run: three computers at once on an empty repository, one of them twice, then again: eight exits 0, three folders, eight commits, none lost; 12 by reading (`choose`); 14 by reading (`reset --hard`); 15 not measured; 17 blocked by A1, the rest run; 18 by reading.
The login, on a local server that asks for one: a stored login, `.netrc` and a header in the global config: `private`, and no login was sent.
A server that never answers: ended at 3.5 s for a limit of 3 s, no git process left.
A person's files: `drop` and `clean` touch `shared/` alone; `rmtree` does not follow a link. Nothing else is deleted.
A repository above: every call in the clone names `--git-dir`; `visible` runs in the home folder, which is refused inside a work tree.
N4, 13: 1, 2, 3, 5, 7, 8, 9, 11, 13 by the tests; 4 by the run above; 6, 10, 12 by reading. A foreign Origin, Host or type starts nothing.

## Seam and class notes

class completeness: A1's surface "where git goes" walked over `insteadOf`, `pushInsteadOf`, `remote.<address>` with url, pushurl, two pushurls, mirror, vcs, a person's remote `spend`, and `GIT_*` (dropped by `git_rc`); C1's surface "a refused write" over first state, last state, both, counts; B1's over GET and POST in both orders.
siblings: other callers of `git_rc` (cardfacts, journal, page_merge, words) read local data and pass no `env`: unchanged but for the ended tree. `run_child` (codex_arm, diagrams) keeps its default. The calibration box shares no state with the new one. The board's POST keeps its gate before the path is looked at.
fit to the spec (Q1): N3 but for 5(a), N4 but for the poll of item 4.
silent points (Q2): the builders' choices go the safe way. `last-run.json` only under the lock agrees with the table of stores.
seams (Q3): additive.
tests (Q5): expected values come from the spec or hand counts; no duplicate row; none to cut. The branch has 772 test lines against about 1,100 code lines; the patch adds 23 net.
duplication and consistency (Q6): none blocking: grepped `insteadOf|get-url|rmtree|taskkill|setting.json` over forge `*.py` (control: finds each definition). `spend_counts.setting` and `read_setting` both read the setting; one takes the name and never refuses, so it stays.
code quality (Q7): A4; C1 (an unread result).
hygiene (Q8): no CR in the patch.
ratchets (Q9): no CI run: `gh pr list` shows no pull request of the branch. Local `ci.py` on the patched tree: exit 0. `read_own` stands at the limit, 20.
architecture (Q10): nothing under factory/ touched. VARIETY: an unknown answer of git refuses to send and leaves the page.
judgment in code (Q11): none.
one road (Q12): no language, product or project name in the code.
factory node: not one; no `project differs` answer is owed.
otherwise: git's answer (unknown words: not sent, told), the run's exit (1: failed with its last line), the setting (other keys ignored), a refused write (C1).
docs: spend-devices.md, board.md, README.md and spend.md read against the diffs; A3 only.
builders' lines: `similar:` and `friction:` agree with the diffs.

## Probe

Clones of 935b3c03d, status empty before and after, control 102 passed. Runner `mutate_once.py`, two mutants for each of the three verdicts:

| Mutant | Outcome |
|---|---|
| spend_share.py: `else LOCAL))` to `else {}))` | survived |
| spend_share.py: the refusal of a public repository dropped | killed |
| serve.py: `PYTHONUNBUFFERED` dropped | survived |
| serve.py: `if not SPEND["running"]` to `if True` | killed |
| spend.py: the second `shut_files` dropped | survived |
| spend.py: `path = None` dropped after a refused state | killed |

The three survivors, run again on the patched tree to judge my own rows: killed.

## Trail

- Read: the files under `given` (serve.py and board.js in the parts the diffs touch), the three diffs, spend_counts.py, parts of spend.py, memory.py, band.py.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11583ZSB-1 (`leak.py`, `vis.py`, `conc.py`, `proxy.py`, `race.py`, `mine.py`, `fix.patch`). HOME and USERPROFILE were scratch folders. The worktree was only read; its status is empty.
- Random histories of the second reviewer, 25 new seeds in each of five sets: 0 wrong at 935b3c03d, 0 wrong with the patch.
- Red before: of the changed tests on the old code four fail by assertion (A1, B1, C1, C2); A2, B2 and C3 are rows for right code.
- After the last edit, in a clean clone with the patch: the three spend test files, test_serve.py, test_spend_share.py and test_words.py, `357 passed in 49.93s`.
- Not run: Linux, a real host, a real login, the page in a browser, a kill.

replacement texts: A1 to C3 re-read. Inputs run: no setting of git, each setting of the table, unsigned and signed commits, first and later sends, changed and unchanged files; replies with and without ids, grown, lost, copied; each state write refused; GET before and after a press. not re-read: none

## The patch (one for all fixes, against 935b3c03d)

````diff
diff --git a/forge/board/board.js b/forge/board/board.js
index 9115d9b39..ea93ea783 100644
--- a/forge/board/board.js
+++ b/forge/board/board.js
@@ -653,7 +653,7 @@ async function loadCalibration() {
 }
 window.addEventListener("focus",loadCalibration);
 // The token spend box. No state (a server older than this page, a failed read) keeps it hidden.
-let spendTimer=null;
+let spendTimer=null, presses=0;
 function displaySpend(state) {
   $("#spend").hidden=!state;
   if(!state) return;
@@ -668,11 +668,13 @@ function displaySpend(state) {
 }
 async function loadSpend(press) {
   if(!texts) return;
+  const turn=press===true?++presses:presses;
   let state=null;
   try {
     const response=await fetch("/api/spend",press===true?{method:"POST",headers:{"Content-Type":"application/json"},body:"{}"}:undefined);
     if(response.ok) state=await response.json();
   } catch {}
+  if(turn!==presses) return; // asked before a press, answered after it: old news
   displaySpend(state);
   clearTimeout(spendTimer); // one poll, however many reads were in flight
   if(state?.running) spendTimer=setTimeout(loadSpend,2000);
diff --git a/forge/docs/spend-devices.md b/forge/docs/spend-devices.md
index 94dc8c985..874e4ad8c 100644
--- a/forge/docs/spend-devices.md
+++ b/forge/docs/spend-devices.md
@@ -19,8 +19,9 @@ this command.
 
 ## What is sent
 
-- For each conversation: days, token counts and reply counts, the session id, and the names of models, agents and
-  transcript folders. A folder name is made of the path of the project, so it often holds your user name.
+- For each conversation: days, token counts, the numbers of replies, of started agents and of context compactions, the
+  size of the largest context, the session id, and the names of models, agents and transcript folders. A folder name is
+  made of the path of the project, so it often holds your user name.
 - For each computer: its name, the time of the last send and a random number that tells two computers of one name apart.
   With no `device` in the setting, the name is the one your system gives the computer.
 
@@ -66,13 +67,13 @@ The line begins `spend: not shared:`, and the command ends with exit code 3 (2 w
 | `... must hold {"repository": ...` | correct the setting; the line says what is wrong |
 | `... must be an https address with no name or password in it` | write the plain `https` address |
 | `... answers without a login, so it is public` | make the repository private, or name another |
-| `cannot tell whether ... is private` | often no network; the next run tries again |
+| `cannot tell whether ... is private` | often no network; the next run tries again. This question does not read `git config --global`: name a proxy in the environment variable `https_proxy` too, and a certificate in `git config --system` |
 | `git cannot open ...` | check the address, then run the `git ls-remote` line above once |
 | `the push failed 4 times` | your login may be allowed to read and not to write; the counts wait on this computer |
 | `another run holds ...` | wait for it to end |
 | `... cannot be used` | the folder `.forge/spend` cannot be written, or lies inside a git work tree |
 | `the name ... is taken` | write another `device`; this also happens after `.forge/spend` was removed |
-| `your git settings send ... to another address` | look for `insteadOf` and `pushInsteadOf` in `git config --global --list` |
+| `your git settings send ... to another address` | look for `insteadOf`, `pushInsteadOf`, `remote.<address>.url` and `remote.<address>.pushurl` in `git config --global --list` |
 | `the branch forge-spend of ... holds other files` | name another repository |
 | `git failed in .../shared` | the words in brackets are git's own; the folder `shared` can be removed and is made again |
 
diff --git a/forge/tests/test_serve.py b/forge/tests/test_serve.py
index b6b21a7ea..028edf300 100644
--- a/forge/tests/test_serve.py
+++ b/forge/tests/test_serve.py
@@ -690,7 +690,7 @@ def test_spend_press_and_the_states_of_a_run(monkeypatch, tmp_path):
     ran, gate, end = [], threading.Event(), [None]
 
     def run(argv, env, text, cap, err):
-        ran.append((argv[1:], env["PYTHONIOENCODING"], text, cap, err))
+        ran.append((argv[1:], env["PYTHONIOENCODING"], env["PYTHONUNBUFFERED"], text, cap, err))
         gate.wait(10)
         if isinstance(end[0], Exception):
             raise end[0]
@@ -722,7 +722,7 @@ def test_spend_press_and_the_states_of_a_run(monkeypatch, tmp_path):
                 threading.Event().wait(0.01)
             assert (got["running"], got["code"], got["why"], len(ran) - before) == (False, code, why, 1)
         tool = [str(serve.FORGE / "tools/spend_share.py"), "--root", str(serve.ROOT), "--page"]
-        assert ran[0] == (["-B"] + tool, "utf-8", "", 1800, subprocess.STDOUT)
+        assert ran[0] == (["-B"] + tool, "utf-8", "1", "", 1800, subprocess.STDOUT)
     finally:
         gate.set()
         server.shutdown()
@@ -757,7 +757,9 @@ const states=[null,{running:true,since:"9"},{running:false,since:"9",code:0,page
   {running:false,since:"9",code:3,why:"<b>",page:"10"},{running:false,since:"9",code:null,why:""},{running:false,since:null,code:null}];
 (async()=>{
   const got=states.map(s=>(displaySpend(s),seen()));
-  gone=true; await $("#spendRun").onclick(); got.push($("#spend").hidden,sent);
+  const early=loadSpend(), old=answer; // a focus asks, then the press; the first answer comes last
+  gone=true; await $("#spendRun").onclick(); old({ok:true,json:async()=>states[2]}); await early;
+  got.push($("#spend").hidden,sent);
   console.log(JSON.stringify(got));
 })();
 """
@@ -768,8 +770,8 @@ def test_spend_box_in_the_header(tmp_path):
     """expected from: draft section 6, items 4, edges 7, 8, 13 and its third test row."""
     script = tmp_path / "spend.js"
     waits = "fetch=()=>new Promise(()=>{})"
-    answers = "fetch=(u,o)=>gone?(sent=o?.method,Promise.resolve({ok:false})):new Promise(()=>{})"
-    script.write_text("let gone=false,sent=null;" + PROBE.replace(waits, answers) + source("board.js") + SPEND_CASES, encoding="utf-8")
+    answers = "fetch=(u,o)=>gone?(sent=o?.method,Promise.resolve({ok:false})):new Promise(r=>{answer=r})"
+    script.write_text("let gone=false,sent=null,answer=null;" + PROBE.replace(waits, answers) + source("board.js") + SPEND_CASES, encoding="utf-8")
     got = json.loads(subprocess.run(["node", str(script)], capture_output=True, check=True, timeout=30).stdout)
     assert [got[0][0], got[6], got[7]] == [True, True, "POST"]
     assert got[1:6] == [[False, True, "", "since 9"], [False, False, "open 10", ""], [False, False, "open 10", "partly <b>"],
diff --git a/forge/tests/test_spend_counts.py b/forge/tests/test_spend_counts.py
index b491e27c4..7daf3264e 100644
--- a/forge/tests/test_spend_counts.py
+++ b/forge/tests/test_spend_counts.py
@@ -193,6 +193,10 @@ def test_after_a_loss_a_growth_is_added_once(tmp_path, monkeypatch):
         with monkeypatch.context() as m:
             m.setattr(spend_counts, refused, lambda *a: False)
             assert [seen(), seen()] == [(33, 2)] * 2
+    with monkeypatch.context() as m:
+        real, calls = spend_counts.write_state, []
+        m.setattr(spend_counts, "write_state", lambda *a: calls.append(a) or len(calls) % 2 == 1 and real(*a))  # refused after the counts
+        assert [seen(), seen()] == [(33, 2)] * 2
     assert seen() == (33, 2)
     file = store(at) / "own" / "2026-02" / "s-1.json"
     older = file.read_text(encoding="utf-8")
@@ -204,6 +208,13 @@ def test_after_a_loss_a_growth_is_added_once(tmp_path, monkeypatch):
     assert seen() == (37, 2)
 
 
+def test_replies_with_no_id_in_two_project_folders(tmp_path, monkeypatch):
+    at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
+    session(at, "s-1", reply(None, input_tokens=10), reply(None, input_tokens=10))
+    session(at, "s-1", reply(None, input_tokens=10), reply(None, input_tokens=7), folder="c--other")  # one copied, one its own
+    assert sum(by_model(totals(tmp_path, root)[1][0]).values()) == 27
+
+
 def test_a_codex_file_in_both_stores_counts_once(tmp_path, monkeypatch):
     at, root = computer(tmp_path, monkeypatch, "a"), repo(tmp_path)
     for name, sums in (("sessions", (100,)), ("archived_sessions", (100, 130))):
@@ -218,16 +229,20 @@ def test_a_transcript_that_cannot_be_opened_keeps_its_counts_and_is_tried_again(
     session(at, "s-1", reply("m1", input_tokens=10))
     spend.count(root)
     session(at, "s-1", reply("m1", input_tokens=10), reply("m2", input_tokens=5))
-    real = builtins.open
+    real, looks = builtins.open, []
 
     def held(path, *a, **k):
         if str(path).endswith("s-1.jsonl"):
-            raise PermissionError(13, "held")
+            looks.append(path)
+            if len(looks) > free:
+                raise PermissionError(13, "held")
         return real(path, *a, **k)
 
-    with monkeypatch.context() as m:
-        m.setattr(builtins, "open", held)
-        assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 10}
+    for free in (0, 1):  # shut for the whole run, or just after the first look
+        looks.clear()
+        with monkeypatch.context() as m:
+            m.setattr(builtins, "open", held)
+            assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 10}
     assert by_model(totals(tmp_path, root)[1][0]) == {(DAY, "model-a"): 15}
 
 
diff --git a/forge/tests/test_spend_share.py b/forge/tests/test_spend_share.py
index f77f8b9a2..0d78851e0 100644
--- a/forge/tests/test_spend_share.py
+++ b/forge/tests/test_spend_share.py
@@ -78,7 +78,7 @@ def send(root, *more):
 def test_two_computers_meet_in_one_branch(tmp_path, monkeypatch, capsys, world):
     root, url = world
     a = joins(tmp_path, monkeypatch, "a", url, "Laptop")
-    put(a / "home" / ".gitconfig", "[core]", "hooksPath = %s" % (a / "hooks").as_posix())
+    put(a / "home" / ".gitconfig", "[core]", "hooksPath = %s" % (a / "hooks").as_posix(), "[commit]", "gpgSign = true", "[gpg]", "program = none")
     put(a / "hooks" / "pre-push", "#!/bin/sh", "exit 1")  # the person's hooks are not run, and git has no user name
     os.chmod(a / "hooks" / "pre-push", 0o755)
     assert send(root) == 0
@@ -176,6 +176,11 @@ def rewritten(tmp_path, monkeypatch, at, url):
     put(at / "home" / ".gitconfig", '[url "%s"]' % other, "pushInsteadOf = %s" % url)
 
 
+def also_pushed(tmp_path, monkeypatch, at, url):
+    other = bare(tmp_path / "mirror.git")
+    put(at / "home" / ".gitconfig", '[remote "%s"]' % url, "pushurl = %s" % url, "pushurl = %s" % other)
+
+
 def taken(tmp_path, monkeypatch, at, url):
     theirs(tmp_path, url, "a/device.json")
 
@@ -210,6 +215,7 @@ def no_clone(tmp_path, monkeypatch, at, url):
 @pytest.mark.parametrize("harm,line", [
     (person_branch, "the branch forge-spend of {url} holds other files: nothing was sent."),
     (rewritten, "your git settings send {url} to another address: nothing was sent."),
+    (also_pushed, "your git settings send {url} to another address: nothing was sent."),
     (taken, "the name a is taken by another computer, or by this one before"),
     (read_only, "the push failed 4 times ("),
     (absent, "git cannot open {url}-none: it does not exist, or this computer has no login for it."),
diff --git a/forge/tools/spend.py b/forge/tools/spend.py
index 966b52813..9e12dae8c 100644
--- a/forge/tools/spend.py
+++ b/forge/tools/spend.py
@@ -284,7 +284,7 @@ class Reader:
         self.total, self.folder = total, (place(path) or [""])[0]
         self.worker = os.path.basename(path).startswith("agent-")
         self.sid = sid_of(path)
-        self.file, self.nameless = "%s/%s" % (self.sid, os.path.basename(path)), 0
+        self.file, self.nameless = "%s/%s" % (self.sid, os.path.basename(path)), collections.Counter()
         self.file_agent = agent_of_file(path) if self.worker else ""
         self.facts = total.facts.setdefault(self.sid, {"title": "", "peak": 0, "compactions": 0})
         self.context, self.tools = collections.Counter(), {}
@@ -363,7 +363,7 @@ class Reader:
             if self.worker or line.get("isSidechain"):
                 agent = spend_counts.agent_name(text_of(line.get("attributionAgent")) or self.file_agent or "subagent")
             self.reply = {"id": ident, "model": spend_counts.model_name(model), "usage": usage, "seen": dict(self.context), "own": collections.Counter(),
-                          "day": local_day(line.get("timestamp")), "agent": agent}
+                          "at": line.get("timestamp"), "day": local_day(line.get("timestamp")), "agent": agent}
         for block in blocks(line["message"].get("content")):
             self.written(block)
 
@@ -402,9 +402,10 @@ class Reader:
     def count(self, reply, tokens, real, think):
         """One reply into the totals, once per id over all files."""
         total, ident, day, agent = self.total, reply["id"], reply["day"], reply["agent"]
-        if ident is None:  # it goes by its place in the file, so a lost one is missed and a new one is told from it
-            self.nameless += 1
-            ident = "%s#%d" % (self.file, self.nameless)
+        if ident is None:  # it goes by its file, time and size: a lost one is missed, a new one is told from it, a copy is not new
+            ident = "%s#%s#%d" % (self.file, reply["at"], real + tokens["out"])
+            self.nameless[ident] += 1
+            ident += "#%d" % self.nameless[ident]
         if ident in total.ids or not real + tokens["out"]:
             return
         if day is None:
@@ -594,6 +595,15 @@ def tallied(total, state, records, unread):
     return records, {key: e["title"] for key, e in state.items()}, unread
 
 
+def write_last(path, state, was, files):
+    """The state, after the counts. When it is refused, the counts go back to `was`, which the state that stands knows: counts
+    ahead of their state would be added again at every run."""
+    if not spend_counts.write_state(path, state):
+        for (_, session), record in was.items():
+            if record:
+                spend_counts.save(path, session, record, files)
+
+
 def read_own(total, base, path):
     """Read what changed and save it into the home folder `path`; with no path read everything and keep nothing."""
     latest = spend_counts.tomorrow()
@@ -608,7 +618,7 @@ def read_own(total, base, path):
     total.kept = len((set(state) | set(records)) - set(todo))
     if path and todo and not spend_counts.write_state(path, state):
         path = None  # counts saved without their state would be added again at the next run: this one keeps nothing
-    total.read_now, unwritten = sum(len(sigs[key]) for key in todo), {}
+    total.read_now, unwritten, was = sum(len(sigs[key]) for key in todo), {}, dict(records)
     for key in todo:
         before = state.get(key)
         record, entry = read_one(total, key, found[key], sigs[key], before, records.get(key))
@@ -621,7 +631,7 @@ def read_own(total, base, path):
         elif path:
             unwritten[key] = before  # as its file: the next run reads it again
     if path:
-        spend_counts.write_state(path, {key: e for key, e in {**state, **unwritten}.items() if e})
+        write_last(path, {key: e for key, e in {**state, **unwritten}.items() if e}, {key: was.get(key) for key in todo}, files)
     return tallied(total, state, records, len(unsound))
 
 
diff --git a/forge/tools/spend_share.py b/forge/tools/spend_share.py
index ab8503dca..32244a093 100644
--- a/forge/tools/spend_share.py
+++ b/forge/tools/spend_share.py
@@ -11,6 +11,7 @@ Exit: 0 done, or no setting; 2 the page was refused (spend.py's line); 3 not sha
 import argparse
 import contextlib
 import datetime
+import glob
 import json
 import os
 import random
@@ -35,8 +36,8 @@ QUIET = {"GIT_TERMINAL_PROMPT": "0", "GIT_ASKPASS": "", "GCM_INTERACTIVE": "neve
 LOCAL = {"GIT_CONFIG_GLOBAL": os.devnull, "GIT_CONFIG_NOSYSTEM": "1"}  # no ignore list, format or signing of the person
 NET = ("http.lowSpeedLimit=1000", "http.lowSpeedTime=30", "push.gpgSign=false")
 COMMAND = "python -B forge/tools/spend_share.py"
-ELSEWHERE = ("your git settings send %s to another address: nothing was sent. Look at url.*.insteadOf and pushInsteadOf in "
-             "git config --global --list")
+ELSEWHERE = ("your git settings send %s to another address: nothing was sent. Look at url.*.insteadOf, url.*.pushInsteadOf, "
+             "remote.*.url and remote.*.pushurl in git config --global --list")
 PUBLIC = "%s answers without a login, so it is public: nothing was sent. Make it private, or name another in %s"
 UNKNOWN = "cannot tell whether %s is private: nothing was sent (%s); the next run tries again"
 SHUT = "git cannot open %s: it does not exist, or this computer has no login for it. Run once by hand: git ls-remote %s"
@@ -142,12 +143,13 @@ class Clone:
             self.must("init", "-q")
 
     def check_address(self):
-        """Refuses unless git, with the person's config, would go where the setting says, to fetch and to push."""
+        """Refuses unless git, with the person's config, would go where the setting says, to fetch and to push. The remote is
+        named by the address itself: `push <address>` obeys the settings of a remote of that name."""
         self.init()
-        self.must("config", "remote.spend.url", self.url)
+        self.must("config", "remote.%s.url" % self.url, self.url)
         for flags in ((), ("--push",)):
-            got = self.must("remote", "get-url", *flags, "spend", person=True)[1].strip()
-            if not same_place(got, self.url, self.path):
+            got = self.must("remote", "get-url", "--all", *flags, self.url, person=True)[1].splitlines()
+            if not got or not all(same_place(one, self.url, self.path) for one in got):
                 raise memory.Refuse(ELSEWHERE % self.url)
 
     def check(self):
@@ -198,26 +200,17 @@ def utc_now():
 
 
 def copy_own(home, folder):
-    """Each sound file of own/ whose bytes differ, copied into the device's folder; the number copied. Nothing is deleted."""
+    """Each sound file of own/ that says something new, written into the device's folder; their number. Nothing is deleted."""
     latest, copied = spend_counts.tomorrow(), 0
-    for session, files in spend_counts.own_files(home, latest)[0].items():
-        for file in files:
-            try:  # the bytes judged are the bytes sent
-                with open(memory.lp(file), "rb") as fh:
-                    data = fh.read()
-                if not spend_counts.sound(json.loads(data), session, latest):
-                    continue
-            except (OSError, ValueError, RecursionError):
-                continue
-            to = os.path.join(folder, os.path.basename(os.path.dirname(file)), session + ".json")
-            with contextlib.suppress(FileNotFoundError):
-                with open(memory.lp(to), "rb") as fh:
-                    if fh.read() == data:
-                        continue
-            os.makedirs(os.path.dirname(to), exist_ok=True)
-            with open(memory.lp(to), "wb") as fh:
-                fh.write(data)
-            copied += 1
+    for file in sorted(glob.glob(os.path.join(glob.escape(home), "own", "*", "*.json"))):
+        session, record = spend_counts.read_counts(file, latest)
+        to = os.path.join(folder, os.path.basename(os.path.dirname(file)), session + ".json")
+        if record is None or spend_counts.load(to) == record:
+            continue
+        os.makedirs(os.path.dirname(to), exist_ok=True)
+        if not memory.write_atomic(to, json.dumps(record, ensure_ascii=False, separators=(",", ":"))):
+            raise OSError("%s is not written" % to)
+        copied += 1
     return copied
 
 
````
