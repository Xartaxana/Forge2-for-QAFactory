# Code review: talk texts, node N2 (t-11678ZSB)

Diff b91b6daab..c998fd896, read whole. Trials ran in a shared clone at c998fd896 with a scratch home, invented texts and local bare repositories.

verdict: blocker
failure_class: capability (F1, F3), spec (F2)

forge/tools/talk_share.py: blocker -- three ways to lose text with no line that says so (F1, F2, F3)
forge/tools/memory.py: fit -- `foreign` and `short` do what they say; no case found that drops a standing text
forge/tests: fit_with_fixes -- the removal rows lay CRLF texts on Windows, which hold no message (F6); one mutant survives (F7)
forge/project/PAGES.md: fit

## Findings

**F1 (blocks) A cut page replaces a whole message.** talk_share.py `take_one`, `beats`. The builder states that a session taken again is replaced only by a text with more messages. The code passes `tie=True`, so the same number with other bytes replaces too. A `Claude or its tool call, start only` row also counts as a message, so cut calls raise the number.
- Run: first take `Claude: the whole long answer, its end: walnut`; second take, whose page shows the same message as `start only`: `taken: 1 messages`, the end is gone. With a cut call beside it: 2 beats 1, the same loss.
- Two computers: A sent the whole text, B took the cut one and sent it. The branch and then A's own copy became the cut text.
- Condition: two readings cut the same message differently. The recon says that the tool cuts a long row at about 15,000 characters; whether the page's limit moves the cut is not measured.

**F2 (blocks, spec) A shorter own text removes a longer taken one.** `superseded`, `drop_taken`. The spec asks only that the uuid's text "stands".
- Run: taken text 5 messages, uuid's text 1 message or the form line alone: the taken text left the branch and the memory folder. With an empty uuid text it left the branch only.
- `take` then refuses the id and `missing` does not name it, so no road brings the text back.
- Fix: it goes only when the uuid's text holds a message and ends no earlier, by the newest header time. A number would not do: cut calls count.
- Spec words to change, `missing` and `take`, third bullet: "names a uuid whose text stands in the branch and ends no earlier than the taken one".

**F3 (blocks) An older first page stands for the latest one.** `pages_in` drops an answer that is no page, so `chain` falls back.
- Run: a whole chain, then a later call with no `before_id` whose answer was saved to a file: `taken: 1 messages`, exit 0. If the session grew, its newest messages are missing and no line says it. The spec names "the page of the latest call".
- Fix: that call is a gap, `call list_events with no before_id`. Older links keep any good page, since older messages do not change.

**F4 (fix in the round) `find` keeps a removed taken text.** `fetch` writes into `talks-read/text` and removes nothing. Run on a computer with no archive: after the removal from the branch the session is still found under its `session_` name. This is the sibling of `drop_taken`; the fix calls it there.

**F5 (fix in the round) A backslash of the message is eaten.** `ESCAPED` turns `<\w+>` into `<w+>` and `<\d` into `<d`. The fix reads back only a name of two or more signs closed by a blank, `/` or `>`. Left: a message that itself holds `<\tag>` cannot be told from an escaped one; a one-letter tag keeps its backslash.

**F6 (fix in the round) `test_send_removes_a_taken_text` compares texts with no message.** `put` writes CRLF on Windows, so no header is seen. The rows passed because only presence was asked. The patch lays LF.

**F7 (fix in the round) Surviving mutant.** Host text is left out for `message to Claude` only; without that condition the test stays green. One row added.

**Note for the Lead, no code asked.** A session that went on after its `send` or its `take` is named by nobody. The patch says so in the tool's head.

## Edges

1 a text lost: blocker -- F1, F2, F4. Held: a cloud session's send removes the taken text; removal by another computer first; uuid's text not writable here (the taken one stays); `--dry` changes neither the branch nor the folder.
2 a wrong text written: fit_with_fixes -- F5. Held: a quoted page; a row head inside a text; U+2028, VT and NEL; a call asked twice with another limit (the later is followed). Two first pages at one time: either is followed whole. A page of another session: by reading only, an answer is tied to its call's id.
3 the chain: blocker -- F3. Held: growth between rounds, with an overlapping page and with a link that joins the old pages: messages 1 to 6 once each, in order.
4 the counts of N1: fit -- with no `cloud/` file and no mark, `gone` is empty and the loop is N1's; N1's rows pass, before and with the patch.
5 `missing`: fit -- a squash message with two links and a link in a quoted text are listed; no origin/main: exit 3 (test_talk_share.py::test_missing_and_what_take_refuses). origin/main is read as last fetched.
6 memory.py: fit -- a text held with no sharing keeps its entry; with the lock held the entry goes from the answer and state.json stays, the next run writes it. Old state files, by reading: another form sets the time to None and the text is read again.
7 the screen: fit -- by reading every print: ids, counts, fixed words; git's words pass `unaddressed`.

## Standing questions

Fit to the spec (Q1): blocker -- F3. Silent points (Q2): blocker -- F1; no file for no message and the refusal of an unseen head are safe, both are said.
Seams (Q3): fit -- additive; `send` returns two more values to its one caller.
class completeness: places that remove or overwrite a text: `Talks.write`, `Talks.remove`, `take_back`, `drop_taken`, `fetch`, `take_one`, memory.py `remake`; F1 to F4 cover those with a loss, `remake` is unchanged.
Tests (Q5): fit_with_fixes -- F6, F7; 153 test lines to 258 code lines, with the patch 191 to 294 by added lines; no row to cut.
DUPLICATION AND CONSISTENCY (Q6): none found: grep `tool_result` over forge/tools, forge/hooks, measure/tools hits five other readers (chat_gateway, go_checks, retro, spend, trail), none named for this tool's pages; rows, blocks and host text are memory.py's.
CODE QUALITY (Q7): none found: no new function over 60 lines or 3 levels of loops and conditions; no unread result.
Hygiene (Q8): fit -- no CR in the diff. Ratchets (Q9): not judged: the branch is not pushed, there is no CI run.
Architecture (Q10): fit -- no factory file; an unknown head stops one session, not the others. Q11: fit. One road (Q12): fit.
docs: fit -- `none` holds, no product page tells of these commands.

## Probe

Runner mutate_once.py on the clean clone; control before it: `21 passed` (talk_share), `5 passed` (memory).
- memory.py `bool(gone or found)` to `bool(found)`: killed
- talk_share.py `drop_taken` without its condition: killed
- talk_share.py host text without `kind ==`: survived (F7)

## Patch

Against c998fd896; `git apply --check` passes. With it test_talk_share.py: `95 passed`. An earlier state of the patch, without F7's row and the head's line, had its new test rows run on the old tool: 4 failed (F1, F2 with F4, F3, F5). F7's row was not run against its mutant (three runs is the cap).
replacement texts: F1 to F7 re-read; not re-read: none. Traced inputs: a cut page, a grown text with a cut tail (still replaces), an own text that quotes the mark (still sent), a later uuid text (still removes). Within one minute an earlier end is not seen: headers hold minutes.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index c490f7ee7..ebfe095ab 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -371,6 +371,8 @@ NEWER, OLDER = page("f2", row("Claude", "newer")), page("f9", row("message to Cl
     ([(None, "Permission for this action was denied by the user."), ("f2", OLDER)], 1, "with no before_id, then", None),
     # the session grew after its pages were read: the latest first page starts the chain
     ([(None, NEWER), ("f2", OLDER), (None, page("f7", row("Claude", "grown")))], 1, "with before_id f7, then", None),
+    # the latest first page was refused or saved to a file: an earlier one does not stand for it
+    ([(None, page("f1", row("Claude", "only"), more=False)), (None, "Output has been saved")], 1, "with no before_id, then", None),
     ([(None, page("f1", "a line at the margin", more=False))], 3, "a line of a page has no known form", None),
     ([(None, page("f1", row("Claude says", "x"), more=False))], 3, "a line of a page has no known form", None),
     ([(None, page("f1", row("Claude", "x")))], 1, "with before_id f1, then", None),
@@ -394,18 +396,18 @@ def test_which_rows_are_kept(tmp_path, monkeypatch, capsys, world):
     quoted = page("q", row("Claude", "quoted"))
     rows = [row("message to Claude", "see this:", *quoted.split("\n"), "### 7 2026-12-01T10:11 user"),
             row("message to Claude", "<\\system-reminder>", "host", "<\\/system-reminder>"),
-            row("message to Claude", "<\\system-reminder>x<\\/system-reminder> walnut"),
+            row("message to Claude", "<\\system-reminder>x<\\/system-reminder> walnut <\\w+>"),
             row("Claude calls Bash", "ls"), row("tool output", "o"), row("turn ended", "t"), row("tool error", "e"),
             row("tool output or message to Claude, start only", "u"),
-            row("Claude or its tool call, start only", "cut")]
+            row("Claude or its tool call, start only", "cut"), row("Claude", "<\\system-reminder>x<\\/system-reminder>")]
     paged(a, "lead", (None, page("f1", *rows, more=False)))
     out = run(capsys, root, a, "take", "session_01Ab")[1]
     assert out.splitlines()[-1] == ("left out: calls 1, host text 1, tool error 1, tool output 1, "
                                     "tool output or message to Claude 1, turn ended 1")
     got = list(talk_share.memory.blocks_in((a / "memory" / "text" / "session_01Ab.txt").read_text(encoding="utf-8")))
-    assert [role for _, _, role, _ in got] == ["user", "user", "assistant"]
+    assert [role for _, _, role, _ in got] == ["user", "user", "assistant", "assistant"]
     assert got[0][3].startswith("see this:\n" + talk_share.PAGE) and got[0][3].endswith("\n ### 7 2026-12-01T10:11 user")
-    assert got[1][3] == "<system-reminder>x</system-reminder> walnut" and got[2][3] == "cut\n[start only]"
+    assert got[1][3] == "<system-reminder>x</system-reminder> walnut <\\w+>" and got[2][3] == "cut\n[start only]"
     # the taken text is memory's own form: it is sent and found
     assert run(capsys, root, a, "send")[1].startswith("sent: 1 texts;") and held(url) == ["text/session_01Ab.txt"]
     assert "session_01Ab.txt:" in run(capsys, root, a, "find", "--ru", "none", "--en", "walnut")[1]
@@ -426,11 +428,28 @@ def test_taken_twice(tmp_path, monkeypatch, capsys, world, second, line, words):
     assert (line if second else "no message") in out and len(list(talk_share.memory.blocks_in(text))) == words
 
 
+def test_a_cut_page_does_not_replace_a_whole_message(tmp_path, monkeypatch, capsys, world):
+    root, url = world
+    a = joins(tmp_path, monkeypatch, "a", url)
+    cut = "Claude or its tool call, start only"
+    for rows in ([row("Claude", "a long walnut")], [row(cut, "a long"), row(cut, "ls")]):  # the call counts as a message
+        paged(a, "lead", (None, page("f1", *rows, more=False)))
+        out = run(capsys, root, a, "take", "session_01Ab")[1]
+    text = (a / "memory" / "text" / "session_01Ab.txt").read_text(encoding="utf-8")
+    assert "the text here stays" in out and "a long walnut" in text and not talk_share.beats(text.replace(" walnut", "\n[start only]"), text, True)
+
+
+def lay(path, text):
+    """`put` ends a line as the computer does; a text of the memory has LF alone, else its headers are not seen."""
+    path.parent.mkdir(parents=True, exist_ok=True)
+    path.write_text(text, encoding="utf-8", newline="\n")
+
+
 def branch_holds(tmp_path, url, files):
     """The branch forge-talks made to hold exactly `files`."""
     work = tmp_path / ("work%d" % len(list(tmp_path.glob("work*"))))
     for name, text in files.items():
-        put(work / name, text)
+        lay(work / name, text)
     git(url, "--work-tree=%s" % work, "add", "-A")
     git(url, "--work-tree=%s" % work, "commit", "-q", "-m", "texts")
     git(url, "update-ref", "refs/heads/forge-talks", "HEAD")
@@ -472,7 +491,20 @@ def test_send_removes_a_taken_text(tmp_path, monkeypatch, capsys, world, branch,
     a = joins(tmp_path, monkeypatch, "a", url)
     branch_holds(tmp_path, url, dict({"text/%s.txt" % sid: version(1) for sid in branch}, **{"cloud/session_01Ab": "u-1"}))
     for sid in here:
-        put(a / "memory" / "text" / (sid + ".txt"), version(1).rstrip("\n"))
+        lay(a / "memory" / "text" / (sid + ".txt"), version(1))
     assert run(capsys, root, a, "send")[1].startswith("sent: %d texts;" % sent)
     assert held(url) == ["cloud/session_01Ab"] + ["text/%s.txt" % sid for sid in left]
     assert sorted(p.stem for p in (a / "memory" / "text").glob("*.txt")) == kept
+
+
+def test_a_taken_text_that_ends_later_stays(tmp_path, monkeypatch, capsys, world):
+    root, url = world
+    a = joins(tmp_path, monkeypatch, "a", url)
+    later = version(1, word="walnut") + "### 1 2026-12-01T12:00 user\nlate\n\n"
+    lay(a / "memory" / "text" / "session_01Ab.txt", later)
+    for own, there in ((version(1), True), (later, False)):
+        branch_holds(tmp_path, url, {"text/session_01Ab.txt": later, "text/u-1.txt": own, "text/o.txt": version(1), "cloud/session_01Ab": "u-1"})
+        talk_share.main(["find", "--root", root, "--ru", "none", "--en", "walnut"])  # the folder of `find` is cleared too
+        assert (store(a) / "talks-read" / "text" / "session_01Ab.txt").exists() == there
+        run(capsys, root, a, "send")
+        assert ("text/session_01Ab.txt" in held(url), (a / "memory" / "text" / "session_01Ab.txt").exists()) == (there, there)
diff --git a/forge/tools/talk_share.py b/forge/tools/talk_share.py
index df574a80c..7e0b9ca6f 100644
--- a/forge/tools/talk_share.py
+++ b/forge/tools/talk_share.py
@@ -8,6 +8,7 @@ talk_share.py take <session_id>...   the text of a cloud session from the pages
 All take --root D and --memory D.
 To take: `missing`; a light subagent calls list_events for one session, then with before_id = a page's `first` id, to `no more
 pages`, and answers `done` (a long one: several, each from the id `take` names; a page saved to a file is none: ask fewer); then `take`.
+Take a session that has ended: `missing` does not name one that went on after its `send` or its `take`.
 
 A computer sends only with "talks": true in `~/.forge/spend/setting.json`, a cloud host only when the branch is already there.
 The repository and the test that it is private are the counts' (spend_share.py); the clone `talks/`, its lock and its branch are
@@ -73,7 +74,8 @@ EMPTY = "[no messages on this page]"
 ROW = re.compile(r"\[(.+?) (\d{4}-\d\d-\d\d) (\d\d:\d\d) UTC(, start only)?\]")
 KEPT = {"Claude": "assistant", "message to Claude": "user", "Claude or its tool call, start only": "assistant"}
 LEFT = re.compile(r"(Claude calls \S+|tool output(?: or message to Claude)?|turn ended|tool error)(, start only)?")
-ESCAPED = re.compile(r"<\\(?=/?[A-Za-z])")  # the page shows `<tag` as `<\tag`
+ESCAPED = re.compile(r"<\\(?=/?[A-Za-z][\w-]+[\s/>])")  # the page shows `<tag>` as `<\tag>`; `<\w+>` is a message's own
+CUT = "\n[start only]"
 OFF = "not shared: talks are not switched on"
 NOT_OURS = "the branch forge-talks of %s holds other files: nothing was sent. Name another repository in %s"
 
@@ -170,9 +172,21 @@ def version(text):
     return int(form[1]) if form else 0, sum(1 for _ in memory.blocks_in(text))
 
 
+def cuts(new, old):
+    """Whether `new` shows only the start of a message that `old` holds whole: the reading tool's page cut it."""
+    whole = [(stamp, role, body) for _, stamp, role, body in memory.blocks_in(old) if not body.endswith(CUT)]
+    return any(body.endswith(CUT) and any((stamp, role) == was[:2] and was[2].startswith(body[:-len(CUT)]) for was in whole)
+               for _, stamp, role, body in memory.blocks_in(new))
+
+
+def last(text):
+    """The time of a text's newest message, "" with none."""
+    return max((stamp for _, stamp, _, _ in memory.blocks_in(text)), default="")
+
+
 def beats(new, old, tie):
     """Whether `new` replaces `old` (None: there is none); `tie`: at one form and number `new` stands."""
-    return old is None or new != old and (version(new) > version(old) or tie and version(new) == version(old))
+    return old is None or new != old and not cuts(new, old) and (version(new) > version(old) or tie and version(new) == version(old))
 
 
 def messages(text):
@@ -237,10 +251,12 @@ class Talks(spend_share.Clone):
         if not memory.write_atomic(path, text):
             raise spend_share.Fault("%s is not written" % rel)
 
-    def superseded(self, mark, coming):
-        """({session id: uuid}, the session ids whose taken text goes): the session's own text is in the branch or about to be."""
+    def superseded(self, mark, *held):
+        """({session id: uuid}, the session ids whose taken text goes): the session's own text is in the branch or about to be, and
+        ends no earlier. held: {sid: text} of the branch and of this machine."""
         named = dict(self.named(), **dict([mark] if mark else []))
-        return named, {sid for sid, uuid in named.items() if uuid in coming}
+        ends = {sid: max(last(texts.get(sid, "")) for texts in held) for pair in named.items() for sid in pair}
+        return named, {sid for sid, uuid in named.items() if ends[uuid] and ends[uuid] >= ends[sid]}
 
     def remove(self, gone, branch):
         for sid in gone & set(branch):
@@ -260,7 +276,7 @@ class Talks(spend_share.Clone):
                 old = True
                 counts.append(found)
                 self.write("text/%s.txt" % sid, branch[sid])
-        named, gone = self.superseded(mark, set(branch) | set(own))
+        named, gone = self.superseded(mark, branch, {sid: text for sid, (text, _, _) in own.items()})
         for sid, (text, found, source) in own.items():
             if sid in gone:
                 continue
@@ -367,10 +383,11 @@ def take_back(folder, branch, sources):
 
 
 def drop_taken(folder, named):
-    """A taken text leaves the memory folder once its session's own text stands there."""
+    """A taken text leaves the memory folder once its session's own text stands there and ends no earlier."""
     for sid, uuid in named.items():
         path = memory.text_path(folder, sid)
-        if memory.kept(memory.text_path(folder, uuid)):
+        taken, own = memory.kept(path), memory.kept(memory.text_path(folder, uuid))
+        if taken and own and last(own) >= last(taken):
             with contextlib.suppress(OSError):  # absent, or held by another program: the next send tries again
                 os.remove(path)
 
@@ -461,6 +478,7 @@ def fetch(home, into):
             dest = memory.text_path(into, sid)
             if memory.kept(dest) != text:
                 memory.write_atomic(dest, text)
+        drop_taken(into, clone.named())
 
 
 def archive_of(a):
@@ -508,9 +526,8 @@ def pages_in(path, pages):
                     calls[str(part.get("id"))] = asked, str(row.get("timestamp") or "")
             elif part.get("type") == "tool_result" and str(part.get("tool_use_id")) in calls:
                 asked, when = calls[str(part["tool_use_id"])]
-                page = page_of(part.get("content"), asked, when)
-                if page:
-                    pages[asked["session_id"]].append(page)
+                page = page_of(part.get("content"), asked, when) or {"before": asked.get("before_id"), "when": when, "body": None}
+                pages[asked["session_id"]].append(page)
 
 
 def pages_of(ids):
@@ -533,13 +550,15 @@ class Gap(Exception):
 
 
 def chain(pages):
-    """The pages from the latest call with no before_id down to `no more pages`, oldest first."""
+    """The pages from the latest call with no before_id down to `no more pages`, oldest first. When that call's answer is no
+    page (refused, saved to a file), an earlier one does not stand for it: the session may have grown."""
     got, link, seen = [], None, set()
     while not got or not got[-1]["end"]:
-        found = [page for page in pages if page["before"] == link]
-        if not found:
+        found = [page for page in pages if page["before"] == link and (link is None or page["body"] is not None)]
+        page = max(found, key=lambda page: page["when"], default=None)
+        if page is None or page["body"] is None:
             raise Gap(link)
-        got.append(max(found, key=lambda page: page["when"]))
+        got.append(page)
         link = got[-1]["first"]
         if link in seen:
             raise memory.Refuse("the pages lead in a circle")
@@ -576,7 +595,7 @@ def text_of(pages):
                 continue
             said = "\n".join(" " + x if memory.BLOCK.fullmatch(x) else x for x in said.split("\n"))
             if kind.endswith("start only"):
-                said += "\n[start only]"
+                said += CUT
             blocks.append("### %d %s %s\n%s\n\n" % (len(blocks) + 1, stamp, KEPT[kind], said))
     return memory.FORM_LINE + "".join(blocks) if blocks else "", len(blocks), left
 
@@ -598,7 +617,7 @@ def take_one(folder, sid, pages, left):
     if not text:
         return 0, "no message: nothing was written"
     if not beats(text, old or None, True):
-        return 0, "the text here stays: it is the same or holds more messages"
+        return 0, "the text here stays: it is the same, or holds more"
     os.makedirs(os.path.dirname(path), exist_ok=True)
     return (0, "taken: %d messages" % count) if memory.write_atomic(path, text) else (3, "not written")
 
```

## Trail

Read: the spec, the build report, talk_share.py, the diff, memory.py from its head to `table`, `blocks_in`, `file_of`, spend_share.py `Clone` and `rounds`, journal.py `git_rc`, the plan review's F3 to F5, ROLES.md.
Trials: scratchpad/talk-n2-critic/trial.py, 10 of its cases red before the patch besides F3's; with it two stay red and are the limits named above (one minute, a literal `<\tag>`).
The worktree t-11676ZSB: `git status --porcelain` empty, HEAD c998fd896 at the end.
