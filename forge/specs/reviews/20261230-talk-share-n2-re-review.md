# Re-review: talk texts, node N2 (t-11681ZSB)

Diff c998fd896..ba4214f8b. Trials in a shared clone, scratch home, invented texts, local bare repositories.

verdict: blocker
failure_class: capability (the first review's patch)

forge/tools/talk_share.py: blocker -- R1 to R4
forge/tests: fit_with_fixes -- no row for two computers whose pages cut differently, none for an own text that is not sent

## Findings

**R1 (blocks) `cuts` refuses the whole text for one cut message.**
- One computer holds message 1 whole. The session grew; the new reading cuts message 1 and holds two more. `take`: "the text here stays: it is the same, or holds more". It holds less, and the new messages never come while the page cuts there.
- Two computers, one with the whole message, one with the grown text: after four sends each they still differ, in both orders. The same when each cut another message.
- An own text of N1 stops too: messages `the page says:\n[start only]` and `the page says: more` in one minute, then `grown`: `sent: 0 texts`.
- Fix: the cut message is put back from the text that holds it whole (`mend`), for `session_` texts only; the newer messages come.

**R2 (blocks) A masked text hides the cut from `cuts`; the end is lost.** The prefix is compared raw against masked.
- The long message holds `password=<21 signs>`. B sends its cut reading first, then A, which holds it whole: the end is gone on A, on B and in the branch.
- One computer: the standing text came masked from the branch, the new raw page is cut: `taken: 1 messages`, the end is gone.
- `carried` has the same fault: it keeps the cut message as the one that "shows less".

**R3 (blocks) A taken text goes for an own text that is not sent.** `superseded` counts this machine's text before the loop decides. Cloud send, own text ends 12:00 but "hides less here than in the branch": skipped. The branch's own text ends 10:11, the taken one 11:00: the taken one is removed. Its last message is then in neither text of the branch.
- Fix: judged by what the branch holds after the own texts.

**R4 (blocks) A refused latest call shuts a session for good.** A whole chain, then `Session not found`: exit 1, nothing written, however often it is called. What the tool answers for a deleted session is not measured.
- Fix: the earlier whole chain is written, exit 1, and the line says that the session may have grown.
- Spec, last sentence of the third bullet: "When the latest call with no `before_id` got no page, the latest earlier one starts the chain, the exit is 1 and the line says that the session may have grown." The sentence before it: "A message that the page shows cut and the standing text holds whole is put back from it."

## Edges

1 beats, cuts: blocker -- R1, R2. Time: 1.1 MB, distinct minutes: 0.03 s; 3,400 cut messages under one stamp: 4.3 s.
2 superseded, drop_taken: blocker -- R3. Note, no patch: a taken text whose last row is a cut call later than the own text's end stays beside it for good; nothing is lost, and the page does not tell a call from an answer.
3 chain: blocker -- R4. A bad answer to a call with `before_id` is passed over when a good one exists; else the line names that id.
4 ESCAPED: fit -- all six host tags, with a one-letter tag inside, are left out as host text.

class completeness: callers of `beats`: `Talks.send`, `take_back`, `take_one`, all three patched; `carried` beside them. Tests (Q5): fit_with_fixes, as above. Q6: none found, by reading talk_share.py and grep of `beats(`, `superseded`, `drop_taken`, `ESCAPED` over forge/tools and forge/tests. Q7: none found.

## Probe

mutate_once.py on a clean clone at ba4214f8b; control: `3 passed`.
- `superseded` without the time: killed
- `drop_taken` without the time: killed
- `beats` without `cuts`: killed

## Patch

Against ba4214f8b; `git apply --check` passes. test_talk_share.py with it: `98 passed`. My trials of R1 to R4 and edge 4: red before (R1 to R4), `17 passed` after.
replacement texts: R1 to R4 re-read; not re-read: none. Also traced: a value that only B knows stays hidden in the branch; A keeps its whole message, the branch keeps the cut one.
Limits: computers agree after up to three sends each. A key block of several lines, hidden on one side only, is not matched. `mend` on 3,000 cut messages of one minute takes 20 s; 100 long ones in distinct minutes 0.1 s.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index ebfe095ab..5c259e223 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -371,8 +371,8 @@ NEWER, OLDER = page("f2", row("Claude", "newer")), page("f9", row("message to Cl
     ([(None, "Permission for this action was denied by the user."), ("f2", OLDER)], 1, "with no before_id, then", None),
     # the session grew after its pages were read: the latest first page starts the chain
     ([(None, NEWER), ("f2", OLDER), (None, page("f7", row("Claude", "grown")))], 1, "with before_id f7, then", None),
-    # the latest first page was refused or saved to a file: an earlier one does not stand for it
-    ([(None, page("f1", row("Claude", "only"), more=False)), (None, "Output has been saved")], 1, "with no before_id, then", None),
+    # the latest first page was refused or saved to a file: the earlier chain is written, and the line says what it may lack
+    ([(None, page("f1", row("Claude", "only"), more=False)), (None, "Output has been saved")], 1, "taken: 1 messages; the latest call got no page", ["only"]),
     ([(None, page("f1", "a line at the margin", more=False))], 3, "a line of a page has no known form", None),
     ([(None, page("f1", row("Claude says", "x"), more=False))], 3, "a line of a page has no known form", None),
     ([(None, page("f1", row("Claude", "x")))], 1, "with before_id f1, then", None),
@@ -432,11 +432,38 @@ def test_a_cut_page_does_not_replace_a_whole_message(tmp_path, monkeypatch, caps
     root, url = world
     a = joins(tmp_path, monkeypatch, "a", url)
     cut = "Claude or its tool call, start only"
-    for rows in ([row("Claude", "a long walnut")], [row(cut, "a long"), row(cut, "ls")]):  # the call counts as a message
+    for rows in ([row("Claude", "a long walnut")], [row(cut, "a long"), row(cut, "ls")]):
         paged(a, "lead", (None, page("f1", *rows, more=False)))
         out = run(capsys, root, a, "take", "session_01Ab")[1]
     text = (a / "memory" / "text" / "session_01Ab.txt").read_text(encoding="utf-8")
-    assert "the text here stays" in out and "a long walnut" in text and not talk_share.beats(text.replace(" walnut", "\n[start only]"), text, True)
+    assert "taken: 2 messages" in out and [body for *_, body in talk_share.memory.blocks_in(text)] == ["a long walnut", "ls\n[start only]"]
+
+
+@pytest.mark.parametrize("order", ["abab", "babab"])
+def test_two_computers_whose_pages_cut_other_messages_agree(tmp_path, monkeypatch, capsys, world, order):
+    root, url = world
+    cut, said = "Claude or its tool call, start only", "password=%s and a long" % A
+    pages = {"a": [row("Claude", said + " walnut"), row(cut, "two")], "b": [row(cut, said), row("Claude", "two whole"), row("Claude", "new")]}
+    for name in pages:
+        at = joins(tmp_path, monkeypatch, name, url)
+        paged(at, "lead", (None, page("f1", *pages[name], more=False)))
+        run(capsys, root, at, "take", "session_01Ab")
+    for name in order:
+        run(capsys, root, joins(tmp_path, monkeypatch, name, url), "send")
+    texts = [(tmp_path / name / "memory" / "text" / "session_01Ab.txt").read_text(encoding="utf-8") for name in pages]
+    for text in texts + [shown(url, "session_01Ab") + "\n"]:
+        assert [body.replace(A, "<key>") for *_, body in talk_share.memory.blocks_in(text)] == ["password=<key> and a long walnut", "two whole", "new"]
+
+
+def test_a_taken_text_stays_when_the_own_one_is_not_sent(tmp_path, monkeypatch, capsys, world):
+    root, url = world
+    a = joins(tmp_path, monkeypatch, "a", url)
+    branch_holds(tmp_path, url, {"text/session_01Ab.txt": version(1) + TWO + "walnut\n\n", "text/u-1.txt": version(1, word="<key> <key>")})
+    monkeypatch.setattr(spend_share, "on_cloud", lambda: True)
+    monkeypatch.setenv("CLAUDE_CODE_REMOTE_SESSION_ID", "session_01Ab")
+    session(a, "u-1", *talk(root, "one"), *talk(root, "late", timestamp="2026-12-01T12:00:00Z"))
+    assert "u-1 hides less here" in run(capsys, root, a, "send")[2]
+    assert held(url) == ["cloud/session_01Ab", "text/session_01Ab.txt", "text/u-1.txt"]
 
 
 def lay(path, text):
diff --git a/forge/tools/talk_share.py b/forge/tools/talk_share.py
index 7e0b9ca6f..ad15e1d46 100644
--- a/forge/tools/talk_share.py
+++ b/forge/tools/talk_share.py
@@ -172,11 +172,26 @@ def version(text):
     return int(form[1]) if form else 0, sum(1 for _ in memory.blocks_in(text))
 
 
-def cuts(new, old):
-    """Whether `new` shows only the start of a message that `old` holds whole: the reading tool's page cut it."""
-    whole = [(stamp, role, body) for _, stamp, role, body in memory.blocks_in(old) if not body.endswith(CUT)]
-    return any(body.endswith(CUT) and any((stamp, role) == was[:2] and was[2].startswith(body[:-len(CUT)]) for was in whole)
-               for _, stamp, role, body in memory.blocks_in(new))
+def begins(whole, start):
+    """Whether `whole` begins as `start` does, word by word: a word hidden on one side stands for any, the last may be cut."""
+    there, words = whole.split(), start.split()
+    return 0 < len(words) <= len(there) and all(
+        KEY in x + y or x == y or n == len(words) and x.startswith(y) for n, (x, y) in enumerate(zip(there, words), 1))
+
+
+def mend(new, old):
+    """A taken text with each message that its page cut and `old` holds whole put back from `old`: so nothing is lost and
+    the newer messages come."""
+    whole = [([stamp, role], body) for _, stamp, role, body in memory.blocks_in(old) if not body.endswith(CUT)]
+    found = messages(new)
+    out = [new[:len(new) - sum(len(text) for _, text in found)]]
+    for head, text in found:
+        who, body = head.split()[2:], text[len(head) + 1:].rstrip("\n")
+        if body.endswith(CUT):
+            said = (was for at, was in whole if at == who and begins(was, body[:-len(CUT)]))
+            text = "%s\n%s\n\n" % (head, next(said, body))
+        out.append(text)
+    return "".join(out)
 
 
 def last(text):
@@ -185,8 +200,10 @@ def last(text):
 
 
 def beats(new, old, tie):
-    """Whether `new` replaces `old` (None: there is none); `tie`: at one form and number `new` stands."""
-    return old is None or new != old and not cuts(new, old) and (version(new) > version(old) or tie and version(new) == version(old))
+    """Whether `new` replaces `old` (None: there is none); at one form and number it does with `tie`, or with fewer cut messages."""
+    if old is None or new == old:
+        return old is None
+    return version(new) > version(old) or version(new) == version(old) and (tie or new.count(CUT + "\n") < old.count(CUT + "\n"))
 
 
 def messages(text):
@@ -195,6 +212,13 @@ def messages(text):
     return [(m[0], text[m.start():end]) for m, end in zip(found, [n.start() for n in found[1:]] + [len(text)])]
 
 
+def hides(was, whole):
+    """Whether the branch's message shows less than this one. Of a cut one only the start is there: its hidden words count."""
+    if was.rstrip("\n").endswith(CUT) and not whole.rstrip("\n").endswith(CUT):
+        return any(KEY in x and KEY not in y for x, y in zip(was.split(), whole.split()))
+    return KEY in was and len(was.replace(KEY, "")) < len(whole.replace(KEY, ""))
+
+
 def carried(new, old):
     """(text, whether it hides less than `old`, the branch's text, masked again): this process may not know a value that an
     earlier run hid. A transcript only grows, so with the same headers at the start a message is the same one, and the side
@@ -203,12 +227,18 @@ def carried(new, old):
     start = own[:len(there)]
     if [head for head, _ in there] != [head for head, _ in start]:
         return new, sum(whole.count(KEY) for _, whole in start) < old.count(KEY)
-    kept = [was if KEY in was and len(was.replace(KEY, "")) < len(whole.replace(KEY, "")) else whole
-            for (_, was), (_, whole) in zip(there, start)]
+    kept = [was if hides(was, whole) else whole for (_, was), (_, whole) in zip(there, start)]
     text = new[:len(new) - sum(len(whole) for _, whole in own)] + "".join(kept + [whole for _, whole in own[len(there):]])
     return text, version(new)[0] != version(old)[0] and text.count(KEY) < old.count(KEY)
 
 
+def superseded(named, branch, sid, here):
+    """Whether the taken text `sid` goes: its session's own text stands in the branch, and neither the branch's taken text nor
+    the one `here` ends later."""
+    end = last(branch.get(named.get(sid), ""))
+    return bool(end) and end >= max(last(branch.get(sid, "")), last(here))
+
+
 def read(path):
     with open(memory.lp(path), encoding="utf-8", newline="\n") as fh:
         return fh.read()
@@ -251,13 +281,6 @@ class Talks(spend_share.Clone):
         if not memory.write_atomic(path, text):
             raise spend_share.Fault("%s is not written" % rel)
 
-    def superseded(self, mark, *held):
-        """({session id: uuid}, the session ids whose taken text goes): the session's own text is in the branch or about to be, and
-        ends no earlier. held: {sid: text} of the branch and of this machine."""
-        named = dict(self.named(), **dict([mark] if mark else []))
-        ends = {sid: max(last(texts.get(sid, "")) for texts in held) for pair in named.items() for sid in pair}
-        return named, {sid for sid, uuid in named.items() if ends[uuid] and ends[uuid] >= ends[sid]}
-
     def remove(self, gone, branch):
         for sid in gone & set(branch):
             os.remove(os.path.join(self.shared, "text", sid + ".txt"))
@@ -265,7 +288,7 @@ class Talks(spend_share.Clone):
 
     def send(self, own, mark):
         """((own texts sent, places per masked text, whether a standing text was masked, the branch's texts, {session id: uuid}
-        of the cloud/ files), None or git's words on a refused push). own: {sid: (masked text, its places, has a source here)};
+        of the taken texts that go), None or git's words on a refused push). own: {sid: (masked text, its places, has a source here)};
         mark: (session id, uuid) or None."""
         if not self.found and spend_share.on_cloud():
             raise Off()
@@ -276,12 +299,13 @@ class Talks(spend_share.Clone):
                 old = True
                 counts.append(found)
                 self.write("text/%s.txt" % sid, branch[sid])
-        named, gone = self.superseded(mark, branch, {sid: text for sid, (text, _, _) in own.items()})
-        for sid, (text, found, source) in own.items():
-            if sid in gone:
+        named = dict(self.named(), **dict([mark] if mark else []))
+        for sid, (text, found, source) in sorted(own.items(), key=lambda pair: pair[0] in named):  # a taken text after all others
+            if superseded(named, branch, sid, text):
                 continue
             there, less = branch.get(sid), False
             if there:
+                text = mend(text, there) if CLOUD_ID.fullmatch(sid) else text
                 text, less = carried(text, there)
                 text = mask(text, self.values, self.rows)[0]
             if beats(text, there, source):
@@ -293,10 +317,11 @@ class Talks(spend_share.Clone):
                 counts.append(found)
         if mark and mark[1] in branch:
             self.write("cloud/" + mark[0], mark[1] + "\n")
-        self.remove(gone, branch)
+        gone = {sid: uuid for sid, uuid in named.items() if superseded(named, branch, sid, own.get(sid, ("",))[0])}
+        self.remove(set(gone), branch)
         if any(places(text, self.values, self.rows) for text in branch.values()):
             raise memory.Refuse("the scan still finds a match: nothing was sent")
-        got = sent, [n for n in counts if n], old, branch, named
+        got = sent, [n for n in counts if n], old, branch, gone
         self.must("add", "-A", "-f")
         if self.dry or not self.must("diff", "--cached", "--quiet", ok=(0, 1))[0]:
             return got, None
@@ -377,6 +402,7 @@ def take_back(folder, branch, sources):
     for sid, text in branch.items():
         path = memory.text_path(folder, sid)
         had = memory.kept(path)
+        text = mend(text, had) if had and CLOUD_ID.fullmatch(sid) else text
         if had is not None and (not had or sid not in sources and beats(text, had, True)):
             taken += memory.write_atomic(path, text)
     return taken
@@ -433,11 +459,11 @@ def send(a):
         try:
             clone = Talks(home, url, path, time.monotonic() + spend_share.WAIT)
             clone.values, clone.rows, clone.dry = values, rows, a.dry
-            sent, counts, old, branch, named = spend_share.rounds(clone, own, mark)
+            sent, counts, old, branch, gone = spend_share.rounds(clone, own, mark)
             taken = 0
             if not (cloud or a.dry):
                 taken = take_back(folder, branch, sources)
-                drop_taken(folder, named)
+                drop_taken(folder, gone)
         finally:
             spend_share.journal.release_lock(held)
     except memory.Refuse as exc:
@@ -550,15 +576,14 @@ class Gap(Exception):
 
 
 def chain(pages):
-    """The pages from the latest call with no before_id down to `no more pages`, oldest first. When that call's answer is no
-    page (refused, saved to a file), an earlier one does not stand for it: the session may have grown."""
+    """The pages from the latest call with no before_id down to `no more pages`, oldest first. A call whose answer
+    is no page (refused, saved to a file) is no link; `take_one` says it of the latest first call."""
     got, link, seen = [], None, set()
     while not got or not got[-1]["end"]:
-        found = [page for page in pages if page["before"] == link and (link is None or page["body"] is not None)]
-        page = max(found, key=lambda page: page["when"], default=None)
-        if page is None or page["body"] is None:
+        found = [page for page in pages if page["before"] == link and page["body"] is not None]
+        if not found:
             raise Gap(link)
-        got.append(page)
+        got.append(max(found, key=lambda page: page["when"]))
         link = got[-1]["first"]
         if link in seen:
             raise memory.Refuse("the pages lead in a circle")
@@ -614,12 +639,18 @@ def take_one(folder, sid, pages, left):
     old = memory.kept(path)
     if old is None:
         return 3, "the text here cannot be read: nothing was written"
+    text, code = mend(text, old), 0
     if not text:
-        return 0, "no message: nothing was written"
-    if not beats(text, old or None, True):
-        return 0, "the text here stays: it is the same, or holds more"
-    os.makedirs(os.path.dirname(path), exist_ok=True)
-    return (0, "taken: %d messages" % count) if memory.write_atomic(path, text) else (3, "not written")
+        line = "no message: nothing was written"
+    elif not beats(text, old or None, True):
+        line = "the text here stays: it is the same, or holds more"
+    else:
+        os.makedirs(os.path.dirname(path), exist_ok=True)
+        code, line = (0, "taken: %d messages" % count) if memory.write_atomic(path, text) else (3, "not written")
+    if max((page for page in pages if page["before"] is None), key=lambda page: page["when"])["body"] is None:
+        code = max(code, 1)
+        line += "; the latest call got no page, the session may have grown: call list_events with no before_id, then take again"
+    return code, line
 
 
 def take(a, ids):
```

## Trail

Read: the first review, the diff, talk_share.py from `version` to its end, memory.py `kept` and `blocks_in`, spend_share.py `Clone` and `rounds`, the spec's `missing` and `take`.
Trials: scratchpad/talk-n2-critic-2/trial2.py; the first review's trial.py with the patch: 14 passed, 4 red: two expect the old "stays" where the call beside the whole message now comes too, two are the first review's named limits (one minute, a literal `<\tag>`).
The worktree t-11676ZSB: `git status --porcelain` empty, HEAD ba4214f8b at the end.
