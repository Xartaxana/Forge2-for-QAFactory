# Re-review 3: talk texts, node N2 (t-11682ZSB)

Diff b91b6daab..1cb094577, forge/tools/talk_share.py. Trials in shared clones, scratch home, invented texts, local bare repositories.

verdict: blocker
failure_class: capability

forge/tools/talk_share.py: blocker -- F1, F2; the rule itself is fit: `send`, `take_back` and the refresh keep it
forge/tests/test_talk_share.py: fit_with_fixes -- no row for F1 and F2; both are in the patch

## Findings

**F1 (blocks) A latest call with no answer yet is not seen; an earlier chain is written, for good.** `pages_in` records a call only at its `tool_result`. Input: a whole chain "early"; the session grew; a second call with no `before_id` still runs, or its session was killed. `take`: exit 0, `taken: 1 messages`. After that call is made again: "its text stands here". "grown" never comes, and `missing` is silent. The plan asks for a missing link here.
- Fix: the call is recorded when made, its answer fills it.

**F2 (blocks) `take` replaces a text written while it read the pages.** The check stands before `pages_of`, which reads every transcript with no lock; `take_one` then writes unasked. Input: `take` 1 has read a cut page; `take` 2 writes "a long walnut"; `take` 1 writes "a long [start only]" over it: the end is gone. The same over a text that a parallel `send` brought (the branch still holds that one).
- Fix: asked again right before the write. Between that check and the write a moment remains.

**F3 (fix before merge) Dead code.** `named` reads each `cloud/` file for a uuid that nobody reads since `superseded` went; `files` serves only that.
- Fix: `named` gives the ids; `texts` is N1's again.

Words, no patch: `send` steps 5 and 7 of the plan do not except a taken text; "`send` brings it" is untrue where `talks` is off; mechanisms.json says "about 390 lines", the file has 645.

## Edges

1 written once: blocker -- F2. No other road found: `Talks.send`, `take_back`, `remake` (only ids of transcripts), `foreign` (entries only), archive.py (no write to `text/`). Refresh with a broken state, a new form, a held lock: same bytes.
2 value learned later: fit -- B masks the branch; A and B send twice more without the value: the branch stays masked, both local texts raw; a third computer gets the masked one.
3 N1's road: fit -- old and new module over 128 combinations of here, branch and source, one uuid: same result, writes and stderr.
4 take: blocker -- F1. Refused call, text here, text in the branch, `cloud/` file: exits 1, 0, 0, 3.
5 dead code: fit_with_fixes -- F3.

class completeness: writers and removers of `text/<id>.txt` as in edge 1; `fetch` writes only the mirror `talks-read`. Q5: above. Q6: none found, by reading. Q7: F3. Q12: fit, a project file.

## Probe

mutate_once.py, clean clone at 1cb094577; control `6 passed`.
- `send` without the skip: killed
- `take_back` without `CLOUD_ID`: killed
- `take` without the check here: killed

## Patch

Against 1cb094577; `git apply --check` passes. test_talk_share.py with it: `94 passed`. My 8 trials: 3 red before (F1, F2 twice), `8 passed` after.
replacement texts: F1 to F3 re-read; not re-read: none. Also traced: a fork's copy of a call that lacks the answer does not hide the answered one.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index c1656f2b0..3b8a90bdf 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -346,7 +346,7 @@ def row(kind, *lines):
 
 
 def paged(at, name, *calls):
-    """A transcript that made these calls of the tool: (before_id or an input's keys, the answer), the later one later."""
+    """A transcript that made these calls of the tool: (before_id or an input's keys, the answer or None), the later one later."""
     lines = [{"message": None}, {"message": "s"}, {"message": {"content": ["list_events", None, {"type": "tool_use", "input": None}]}}]
     for n, (asked, answer) in enumerate(calls):
         asked = asked if isinstance(asked, dict) else {"before_id": asked} if asked else {}
@@ -354,7 +354,7 @@ def paged(at, name, *calls):
         use = {"type": "tool_use", "id": ident, "name": "mcp__claude-code-remote__list_events",
                "input": dict(asked, session_id="session_01Ab")}
         lines += [{"type": "assistant", "timestamp": "2026-12-02T10:%02d:00Z" % n, "message": {"content": [use]}},
-                  {"type": "user", "message": {"content": [{"type": "tool_result", "tool_use_id": ident, "content": answer}]}}]
+                  {"type": "user", "message": {"content": [{"type": "tool_result", "tool_use_id": ident, "content": answer}]}}][:2 if answer else 1]
     session(at, name, *lines)
 
 
@@ -373,6 +373,7 @@ NEWER, OLDER = page("f2", row("Claude", "newer")), page("f9", row("message to Cl
     ([(None, NEWER), ("f2", OLDER), (None, page("f7", row("Claude", "grown")))], 1, "with before_id f7, then", None),
     # the latest first page was refused or saved to a file: an earlier one does not stand for it
     ([(None, page("f1", row("Claude", "only"), more=False)), (None, "Output has been saved")], 1, "with no before_id, then", None),
+    ([(None, page("f1", row("Claude", "only"), more=False)), (None, None)], 1, "with no before_id, then", None),  # not answered yet
     ([(None, page("f1", "a line at the margin", more=False))], 3, "a line of a page has no known form", None),
     ([(None, page("f1", row("Claude says", "x"), more=False))], 3, "a line of a page has no known form", None),
     ([(None, page("f1", row("Claude", "x")))], 1, "with before_id f1, then", None),
@@ -426,6 +427,16 @@ def test_a_taken_text_is_written_once(tmp_path, monkeypatch, capsys, world):
     assert "a long walnut" in (a / "memory" / "text" / "session_01Ab.txt").read_text(encoding="utf-8")
 
 
+def test_a_text_written_while_the_pages_are_read_stays(tmp_path, monkeypatch, capsys, world):
+    root, url = world
+    a = joins(tmp_path, monkeypatch, "a", url)
+    paged(a, "lead", (None, page("f1", row("Claude", "a"), more=False)))
+    path, real = a / "memory" / "text" / "session_01Ab.txt", talk_share.pages_of
+    monkeypatch.setattr(talk_share, "pages_of", lambda ids: (real(ids), lay(path, version(2)))[0])
+    assert "its text stands here" in run(capsys, root, a, "take", "session_01Ab")[1]
+    assert path.read_text(encoding="utf-8") == version(2)
+
+
 def lay(path, text):
     """`put` ends a line as the computer does; a text of the memory has LF alone, else its headers are not seen."""
     path.parent.mkdir(parents=True, exist_ok=True)
diff --git a/forge/tools/talk_share.py b/forge/tools/talk_share.py
index aba2956c3..2c679c5ee 100644
--- a/forge/tools/talk_share.py
+++ b/forge/tools/talk_share.py
@@ -77,6 +77,7 @@ KEPT = {"Claude": "assistant", "message to Claude": "user", "Claude or its tool
 LEFT = re.compile(r"(Claude calls \S+|tool output(?: or message to Claude)?|turn ended|tool error)(, start only)?")
 ESCAPED = re.compile(r"<\\(?=/?[A-Za-z][\w-]+[\s/>])")  # the page shows `<tag>` as `<\tag>`; `<\w+>` is a message's own
 OFF = "not shared: talks are not switched on"
+STANDS = "its text stands here: a taken text is written once"
 NOT_OURS = "the branch forge-talks of %s holds other files: nothing was sent. Name another repository in %s"
 
 
@@ -219,19 +220,15 @@ class Talks(spend_share.Clone):
         self.found = super().take()
         return self.found
 
-    def files(self, name):
-        """{file name: content} of one folder of the clone."""
+    def texts(self):
         try:
-            return {os.path.basename(p): read(p) for p in glob.glob(os.path.join(glob.escape(self.shared), name, "*"))}
+            return {os.path.basename(p)[:-4]: read(p) for p in glob.glob(os.path.join(glob.escape(self.shared), "text", "*.txt"))}
         except UnicodeDecodeError:
             raise memory.Refuse("a text of the branch is not UTF-8: nothing was sent")
 
-    def texts(self):
-        return {name[:-4]: text for name, text in self.files("text").items()}
-
     def named(self):
-        """{session id: uuid} of the cloud/ files: whose own text a cloud session has sent."""
-        return {sid: uuid.strip() for sid, uuid in self.files("cloud").items()}
+        """The session ids of the cloud/ files: whose own text a cloud session has sent."""
+        return {os.path.basename(p) for p in glob.glob(os.path.join(glob.escape(self.shared), "cloud", "*"))}
 
     def write(self, rel, text):
         path = os.path.join(self.shared, *rel.split("/"))
@@ -452,29 +449,30 @@ def missing(a):
     if code is None:
         raise memory.Refuse("the commit messages of origin/main cannot be read in %s" % main)
     with fetched(home) as (clone, _):
-        held = set(clone.named()) | set(clone.texts())
+        held = clone.named() | set(clone.texts())
     for sid in dict.fromkeys(LINK.findall(log)):
         if sid not in held and not os.path.exists(memory.text_path(folder, sid)):
             print(sid)
     return 0
 
 
-def page_of(content, asked, when):
-    """One answer of list_events as a page of the chain, or None: a refused or failed call has another form."""
+def page_of(content):
+    """What one answer of list_events shows, or {}: a refused or failed call has another form."""
     if isinstance(content, list):
         content = "\n".join(str(memory.obj(part).get("text", "")) for part in content)
     lines = str(content).rstrip().split("\n")
     foot = FOOT.fullmatch(lines[-1])
     if not foot or not lines[0].startswith(PAGE):
-        return None
+        return {}
     body = lines[1:-1]
     while body and body[-1] in ("", EMPTY):  # a page with no message says it, then a blank line
         body.pop()
-    return {"before": asked.get("before_id"), "when": when, "end": foot[1] == "no more", "first": foot[2], "body": body}
+    return {"end": foot[1] == "no more", "first": foot[2], "body": body}
 
 
 def pages_in(path, pages):
-    """Adds to `pages`, {session id: [page]}, the pages of one transcript: the answers of its own list_events calls."""
+    """Adds to `pages`, {session id: [page]}, the list_events calls of one transcript, each with its answer: `body` is None when
+    the answer is no page, or has not come (the call still runs, its session was killed)."""
     calls = {}
     for _, row in memory.rows({"path": path, "archived": False}):
         content = memory.obj(row.get("message")).get("content")
@@ -482,11 +480,11 @@ def pages_in(path, pages):
             asked = memory.obj(part.get("input"))
             if part.get("type") == "tool_use" and str(part.get("name")).endswith("remote__list_events"):
                 if str(asked.get("session_id")) in pages and not asked.get("after_id"):
-                    calls[str(part.get("id"))] = asked, str(row.get("timestamp") or "")
+                    page = {"before": asked.get("before_id"), "when": str(row.get("timestamp") or ""), "body": None}
+                    calls[str(part.get("id"))] = page
+                    pages[str(asked["session_id"])].append(page)
             elif part.get("type") == "tool_result" and str(part.get("tool_use_id")) in calls:
-                asked, when = calls[str(part["tool_use_id"])]
-                page = page_of(part.get("content"), asked, when) or {"before": asked.get("before_id"), "when": when, "body": None}
-                pages[asked["session_id"]].append(page)
+                calls[str(part["tool_use_id"])].update(page_of(part.get("content")))
 
 
 def pages_of(ids):
@@ -509,12 +507,12 @@ class Gap(Exception):
 
 
 def chain(pages):
-    """The pages from the latest call with no before_id down to `no more pages`, oldest first. When that call's answer is no
-    page (refused, saved to a file), an earlier one does not stand for it: the session may have grown."""
+    """The pages from the latest call with no before_id down to `no more pages`, oldest first. When that call got no
+    page (refused, saved to a file, no answer yet), an earlier one does not stand for it: the session may have grown."""
     got, link, seen = [], None, set()
     while not got or not got[-1]["end"]:
         found = [page for page in pages if page["before"] == link and (link is None or page["body"] is not None)]
-        page = max(found, key=lambda page: page["when"], default=None)
+        page = max(found, key=lambda page: (page["when"], page["body"] is not None), default=None)  # a fork's copy may lack the answer
         if page is None or page["body"] is None:
             raise Gap(link)
         got.append(page)
@@ -568,8 +566,10 @@ def take_one(folder, sid, pages, left):
         return 1, "a page is missing: call list_events with %s, then take again; nothing was written" % asked
     except memory.Refuse as exc:
         return 3, "%s: nothing was written" % exc
-    left.update(dropped)
     path = memory.text_path(folder, sid)
+    if os.path.lexists(path):  # a parallel run wrote it while the pages were read
+        return 0, STANDS
+    left.update(dropped)
     if not text:
         return 0, "no message: nothing was written"
     os.makedirs(os.path.dirname(path), exist_ok=True)
@@ -583,7 +583,7 @@ def take(a, ids):
     with fetched(home) as (clone, _):
         why = dict.fromkeys(clone.texts(), (0, "its text stands in the branch, `send` brings it: a taken text is written once"))
         why.update(dict.fromkeys(clone.named(), (3, "the branch holds its cloud/ file: the session sends its own text")))
-    why.update((sid, (0, "its text stands here: a taken text is written once")) for sid in ids if os.path.lexists(memory.text_path(folder, sid)))
+    why.update((sid, (0, STANDS)) for sid in ids if os.path.lexists(memory.text_path(folder, sid)))
     pages = pages_of([sid for sid in ids if sid not in why])
     code, left = 0, collections.Counter()
     for sid in dict.fromkeys(ids):
```

## Trail

Read: the plan, the second review, talk_share.py and its tests whole; memory.py `head_of` to `refresh`; spend_share.py `Clone`, `rounds`; archive.py `park_file` to `remove_quietly`.
Trials: scratchpad/talk-n2-critic-3/trial3.py, run by go.sh.
The worktree t-11676ZSB: `git status --porcelain` empty, HEAD 1cb094577 at the end.
