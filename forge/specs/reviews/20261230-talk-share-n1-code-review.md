# Code review: talk texts, node N1 (t-11668ZSB)

Code: fb47f543c of w/t-11665ZSB, base 2144753d6. Reviewed and tried in a shared clone, scratch HOME, invented texts, local bare repositories.

verdict: blocker
failure_class: spec (F1: step 5 of the plan orders it; F2: its list of forms is too narrow), capability (the address row of F2, F3, F4)
blocking findings: 3 (F1, F2, F3); fix before merge: 2 (F4, F5); not blocking: 2 (F6, F7), and one question for the Lead (F8)

The frame holds: consent, the private check, the lock, the clone, the counts' road. The blockers are repaired by the patches below. They apply to fb47f543c with `git apply`, each alone and all in the order F1 to F6; with all six test_talk_share.py and test_memory.py gave `94 passed`; with F1 to F5 test_spend_share.py passed too (`155 passed`, my 12 trial rows included).

## Findings

**F1 (blocks) A masked value comes back from the very computer that masked it.** talk_share.py::Talks.send with `beats`. Run: computer A holds the transcript and the variable; `send` masks the value. The variable is gone (another shell, a replaced key); `send` again: `sent: 1 texts; masked: 0 places`, and the value stands in the branch. The same with one message more, and with two computers that both hold the transcript and know one value each: the value of one returns with each send of the other. Step 5 orders it ("With a source here it stands when it has at least as many messages"), so the spec changes too. The patch: a message that hides more places in the branch's text stands as it is there; a text that would still hide fewer is not sent, and stderr says so. Added sentence for step 5:
> A message that hides more places in the branch's text than in the own one stands as it is in the branch; a text that would still hide fewer places than the branch's is not sent, and one line says it.

Residual, for the spec's "Not seen": when the branch was deleted, a process that no longer knows the value sends it again. After a deletion the first send belongs to a process that knows the value.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index 69658bee2..301a5227b 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -148,6 +148,14 @@ def test_two_computers_and_a_value_learned_later(tmp_path, monkeypatch, capsys,
     assert run(capsys, root, b, "send")[1].startswith("sent: 0 texts; taken: 1;")
     assert A not in shown(url, "s-a") and A not in copy.read_text(encoding="utf-8")
 
+    joins(tmp_path, monkeypatch, "a", url)  # the computer of the transcript no longer knows the value
+    assert run(capsys, root, a, "send")[1].startswith("sent: 0 texts;") and A not in shown(url, "s-a")
+    session(a, "s-a", *talk(root, "привет " + A, "plum"))
+    assert run(capsys, root, a, "send")[1].startswith("sent: 1 texts;")
+    assert A not in shown(url, "s-a") and shown(url, "s-a").endswith("plum")
+    session(a, "s-a", {"type": "a line more, so each header changes"}, *talk(root, "привет " + A, "plum", "pear"))
+    assert "hides less here" in run(capsys, root, a, "send")[2] and A not in shown(url, "s-a")
+
 
 @pytest.mark.parametrize("talks", [None, False, "yes", 1])
 def test_not_switched_on(tmp_path, monkeypatch, capsys, world, talks):
diff --git a/forge/tools/talk_share.py b/forge/tools/talk_share.py
index fcfda0717..fb8c3aa90 100644
--- a/forge/tools/talk_share.py
+++ b/forge/tools/talk_share.py
@@ -128,6 +128,20 @@ def beats(new, old, tie):
     return old is None or new != old and (version(new) > version(old) or tie and version(new) == version(old))
 
 
+def messages(text):
+    """[(header line, the message with its header)]; a header holds the line number in the transcript, so it is met once."""
+    found = list(HEADER.finditer(text))
+    return [(m[0], text[m.start():end]) for m, end in zip(found, [n.start() for n in found[1:]] + [len(text)])]
+
+
+def carried(new, old):
+    """`new`, but a message that hides more places in `old` (the branch's text, masked again) stands as it is there: this
+    process may not know a value that an earlier run hid."""
+    there, own = dict(messages(old)), messages(new)
+    kept = [there[head] if there.get(head, "").count(KEY) > whole.count(KEY) else whole for head, whole in own]
+    return new[:len(new) - sum(len(whole) for _, whole in own)] + "".join(kept)
+
+
 def read(path):
     with open(memory.lp(path), encoding="utf-8", newline="\n") as fh:
         return fh.read()
@@ -175,7 +189,13 @@ class Talks(spend_share.Clone):
                 counts.append(found)
                 self.write("text/%s.txt" % sid, branch[sid])
         for sid, (text, found, source) in own.items():
-            if beats(text, branch.get(sid), source):
+            there = branch.get(sid)
+            if there:
+                text = mask(carried(text, there), self.values, self.rows)[0]
+            if beats(text, there, source):
+                if there and text.count(KEY) < there.count(KEY):
+                    skip("%s hides less here than in the branch: the branch's text stands" % sid)
+                    continue
                 self.write("text/%s.txt" % sid, text)
                 branch[sid], sent = text, sent + 1
                 counts.append(found)
```

**F2 (blocks) Values leave unmasked in the shapes a conversation has.** talk_share.py::OWN_PATTERNS, NAMED, secrets_of. Run, all unchanged by the mask and unseen by the scan:
- an address with a password after `+`, `-`, `.` or a digit: a line of a diff (`+postgres://name:password@db`), `1.https://...`. The left border forbids these signs, while the spec says "from the scheme to the `@`": a fault of the code;
- a named value in Markdown (`**TOKEN:** value`, the name or the value in backticks), in JSON inside JSON (a backslash before the quote), after `:=` or `=>`, and `X-Api-Key: value` inside a curl command (the table's header row wants the line's start). The spec's wording is met; its aim is not;
- a variable's value that ends in a line end, met in the text without it.

The patch covers these. Plain addresses with a port and an `@` in the path stay as they were. It also bounds a repetition: `places` over 100,000 characters of a repeated `TOKEN` had not ended when I cut the script at 110 s.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index 69658bee2..6ca2202cf 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -48,6 +48,13 @@ def no_cloud(monkeypatch):
     ("sk-" + "a" * 19, [], "sk-" + "a" * 19),
     ("AIza" + "b" * 34, [], "AIza" + "b" * 34),
     ("TOKEN: " + A[:15], [], "TOKEN: " + A[:15]),
+    ("+postgres://bob:" + "pw@db", [], "+<key>db"),
+    ("1.https://bob:" + "pw@h/x", [], "1.<key>h/x"),
+    ("see http://localhost:8080/x@y", [], "see http://localhost:8080/x@y"),
+    ("**TOKEN:** `%s`" % A, [], "**TOKEN:** `<key>`"),
+    ('{\\"token\\": \\"%s\\"}' % A, [], '{\\"token\\": \\"<key>\\"}'),
+    ("TOKEN := " + A, [], "TOKEN := <key>"),
+    ("-H 'X-Api-Key: %s'" % A, [], "-H 'X-Api-Key: <key>'"),
 ])
 def test_the_mask(text, values, out):
     rows = talk_share.table(str(FACTORY.parents[2]))
diff --git a/forge/tools/talk_share.py b/forge/tools/talk_share.py
index fcfda0717..a2fb051db 100644
--- a/forge/tools/talk_share.py
+++ b/forge/tools/talk_share.py
@@ -31,8 +31,9 @@ SECRET_NAME = re.compile(r"KEY|TOKEN|SECRET|PASSWORD|CREDENTIAL", re.I)
 OWN_PATTERNS = [re.compile(x) for x in (
     r"(?<![A-Za-z0-9])sk-[A-Za-z0-9_-]{20,}",
     r"AIza[A-Za-z0-9_-]{35,}",
-    r"(?<![A-Za-z0-9+.-])[A-Za-z][A-Za-z0-9+.-]*://[^\s/?#:\"<>]*:[^\s/?#\"<>]+@")]  # scheme://name:password@
-NAMED = re.compile(r"(?i)(?:API_KEY|APIKEY|SECRET|TOKEN|PASSWORD|PASSWD|CREDENTIAL)[\w-]*[\"']?[\t ]*[=:][\t ]*[\"']?"
+    r"[A-Za-z][A-Za-z0-9+.-]{0,30}://[^\s/?#:\"<>]*:[^\s/?#\"<>]+@")]  # scheme://name:password@
+# between the name, the sign and the value: quotes, the marks of Markdown, the backslash of JSON inside JSON
+NAMED = re.compile(r"(?i)(?:API[_-]?KEY|SECRET|TOKEN|PASSWORD|PASSWD|CREDENTIAL)[\w-]{0,60}[\"'`*\\]{0,4}[\t ]*(?::=|=>|==?|:)[\t \"'`*\\]{0,8}"
                    r"([A-Za-z0-9_./+=-]{16,})")
 HEADER = re.compile("^%s$" % memory.BLOCK.pattern, re.M)
 KEY_END = re.compile(r"-----END [A-Z0-9 ]*PRIVATE KEY-----")
@@ -48,7 +49,7 @@ class Off(Exception):
 
 def secrets_of(environ):
     """The values of this process's secret-named variables that are long enough to look for."""
-    return [v for k, v in environ.items() if SECRET_NAME.search(k) and len(v) >= LONG]
+    return [v.strip() for k, v in environ.items() if SECRET_NAME.search(k) and len(v.strip()) >= LONG]
 
 
 def table(root):
```

**F3 (blocks) The screen can name the private repository.** talk_share.py::unaddressed replaces the whole address only. git's words are cut at 200 characters (journal.py::git_rc), so a refused push of a long address prints the owner and part of the name; a pre-receive refusal that names a page of the repository without `.git`, and gh's words about `repos/<owner>/<name>`, print both. The first and second were run, the third given to the function by hand. Breaks step 8 and edge 21.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index 69658bee2..0dab6daed 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -197,6 +197,15 @@ def test_refused_with_nothing_sent(tmp_path, monkeypatch, capsys, world, harm, l
     assert held(url) == before
 
 
+def test_no_part_of_the_address_is_said():
+    path = "someowner/private-talks.git"
+    url = "https://github.com/" + path
+    for words in ("rejected refs to '%s" % url[:-9], 'Get "https://api.github.com/repos/%s": Forbidden' % path[:-4],
+                  "remote: see %s/security" % url[:-4], "git@github.com:%s: closed" % path):
+        said = talk_share.unaddressed(talk_share.memory.Refuse("the push failed (%s)" % words), url, path)
+        assert "someowner" not in said and "private-t" not in said and said.startswith("the push failed (")
+
+
 def test_dry_needs_no_key_and_a_push_beaten_by_another_lands(tmp_path, monkeypatch, capsys, world):
     root, url = world
     a = joins(tmp_path, monkeypatch, "a", url, talks=None)
diff --git a/forge/tools/talk_share.py b/forge/tools/talk_share.py
index fcfda0717..326247e67 100644
--- a/forge/tools/talk_share.py
+++ b/forge/tools/talk_share.py
@@ -282,8 +282,12 @@ def locked(home, wait):
 
 
 def unaddressed(exc, url, path):
-    """A refusal of the counts' clone, on one line and without the address it names."""
-    return "; ".join(str(exc).replace(url, "the repository").replace(path, "the repository").splitlines())
+    """A refusal of the counts' clone, on one line and without the address it names. git's words are cut at 200 characters and
+    a host names its pages, so any address goes, a part of one too."""
+    words = re.sub(r"(?:[A-Za-z][\w+.-]*://|[\w.-]+@)[^\s'\")]+", "the repository", str(exc).replace(url, "the repository"))
+    for name in (path, path.removesuffix(".git")):
+        words = words.replace(name, "the repository")
+    return "; ".join(words.splitlines())
 
 
 def send(a):
```

**F4 (fix before merge) The cloud session's own transcript.** talk_share.py::cloud_mark, cloud_texts. Answer to the builder: yes, CLAUDE_CODE_SESSION_ID should pick it. Today it is also wrong with ONE text: the session's own transcript has no message yet, an older one has, and `cloud/<id>` names the older one (run: it held `u-old`). With the variable set only its own uuid is named; without it the present rule stays. In the same functions: started from a linked worktree, the tool found no transcript of a session whose folder is the main checkout (`sent: 0`, run), and a text with half a surrogate pair counts as sent on every run.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index 69658bee2..d3c2ac9e4 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -28,7 +28,7 @@ ONE, TWO = "### 1 2026-12-01T10:11 user\n", "### 2 2026-12-01T10:12 assistant\n"
 
 @pytest.fixture(autouse=True)
 def no_cloud(monkeypatch):
-    for name in ("CLAUDE_CODE_REMOTE", "CLAUDE_CODE_REMOTE_SESSION_ID", "FORGE_MEMORY", "FORGE_TEST_TOKEN"):
+    for name in ("CLAUDE_CODE_REMOTE", "CLAUDE_CODE_REMOTE_SESSION_ID", "CLAUDE_CODE_SESSION_ID", "FORGE_MEMORY", "FORGE_TEST_TOKEN"):
         monkeypatch.delenv(name, raising=False)
 
 
@@ -249,6 +249,11 @@ def test_a_cloud_host_sends_its_own_transcripts(tmp_path, monkeypatch, capsys, w
     assert code == 0 and "talks-read/text/s-b.txt" in out and "not read" not in err
     session(a, "u-2", *talk(root, "fig"))
     assert ("2 transcripts hold messages" if marked else line) in run(capsys, root, a, "send")[1]
+    monkeypatch.setenv("CLAUDE_CODE_SESSION_ID", "u-empty")  # the session's own holds no message: no other one is named
+    assert ("2 transcripts hold messages" if marked else line) in run(capsys, root, a, "send")[1]
+    monkeypatch.setenv("CLAUDE_CODE_SESSION_ID", "u-2")
+    assert line in run(capsys, root, a, "send")[1]
+    assert not marked or git(url, "show", "forge-talks:cloud/%s" % sid) == "u-2"
 
 
 def test_find_with_no_network_and_with_an_archive(tmp_path, monkeypatch, capsys, world):
diff --git a/forge/tools/talk_share.py b/forge/tools/talk_share.py
index fcfda0717..08ca1fe41 100644
--- a/forge/tools/talk_share.py
+++ b/forge/tools/talk_share.py
@@ -211,9 +211,9 @@ def computer_texts(main, flag):
     return folder, got, sources
 
 
-def cloud_texts(root):
-    """{uuid: (text, True)} of the container's main transcripts of this checkout, whatever their entrypoint."""
-    here = os.path.join(os.path.normcase(os.path.realpath(root)), "")
+def cloud_texts(*roots):
+    """{uuid: (text, True)} of the container's main transcripts of these checkouts, whatever their entrypoint."""
+    here = tuple(os.path.join(os.path.normcase(os.path.realpath(root)), "") for root in roots)
     got = {}
     for source in memory.live_sources():
         if source["host"] != "claude":
@@ -227,6 +227,7 @@ def cloud_texts(root):
             skip("a transcript cannot be read")
             continue
         if body:
+            body = body.encode("utf-8", "replace").decode("utf-8")  # half a surrogate pair is written as "?": the same next time
             got[sid] = memory.FORM_LINE + body, True
         else:
             skip("its name is no session id" if body is None else "%s has no message" % sid)
@@ -237,8 +238,9 @@ def cloud_mark(own):
     """((session id, uuid) or None, the line that says which form the host's session id has)."""
     got = os.environ.get("CLAUDE_CODE_REMOTE_SESSION_ID", "")
     if re.fullmatch(r"session_[A-Za-z0-9]+", got):
-        if len(own) == 1:
-            return (got, next(iter(own))), "cloud session id: the form session_"
+        mine = os.environ.get("CLAUDE_CODE_SESSION_ID") or (next(iter(own)) if len(own) == 1 else None)
+        if mine in own:
+            return (got, mine), "cloud session id: the form session_"
         why = "%d transcripts hold messages, which one is this session's is not known" % len(own)
     else:
         why = "the session id has the form cse_" if got.startswith("cse_") else "no session_ id (absent, or another form)"
@@ -294,7 +296,7 @@ def send(a):
         home = spend_counts.folder(main)
         rows, values = table(a.root), secrets_of(os.environ)
         if cloud:
-            folder, raw, sources = None, cloud_texts(a.root), set()
+            folder, raw, sources = None, cloud_texts(a.root, main), set()
             mark, line = cloud_mark(raw)
         else:
             folder, raw, sources = computer_texts(main, a.memory)
```

**F5 (fix before merge) `find` on a cloud host can miss the session's own sent text.** memory.py::orphans: a transcript with entrypoint `sdk-cli` is left out by memory.py, yet its uuid counts as known, so the branch's text of that name, fetched to the disk, is not searched (run: `nothing found`). `find` promises "this container's own talk". Which entrypoint a cloud session has: estimate, not verified. The change is in a shipped file; for another project it differs only when a text stands whose every source is left out, and memory.py makes none such.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index 69658bee2..f53a483ed 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -245,6 +245,7 @@ def test_a_cloud_host_sends_its_own_transcripts(tmp_path, monkeypatch, capsys, w
     assert code == 0 and line in out and "sent: 1 texts; taken: 0;" in out
     assert held(url) == ["cloud/%s" % sid] * marked + ["text/s-b.txt", "text/u-1.txt"]
     assert shown(url, "u-1").startswith("form 3\n### 1 ")
+    assert "talks-read/text/u-1.txt" in run(capsys, root, a, "find", "--ru", "none", "--en", "walnut")[1]  # its own, sdk-cli
     code, out, err = run(capsys, root, a, "find", "--ru", "none", "--en", "hazel")
     assert code == 0 and "talks-read/text/s-b.txt" in out and "not read" not in err
     session(a, "u-2", *talk(root, "fig"))
diff --git a/forge/tools/memory.py b/forge/tools/memory.py
index bc29d141e..165290838 100644
--- a/forge/tools/memory.py
+++ b/forge/tools/memory.py
@@ -399,7 +399,7 @@ def remake(memory, sid, sources, state):
 def orphans(memory, state):
     """E7: {key: entry} of the texts no state entry names (a gone source after a broken state), read from the text itself,
     and read again when such a text's size or time changed. The host is not in the text, so it is not guessed."""
-    known, got = {e["sid"] for e in state.values()}, {}
+    known, got = {e["sid"] for e in state.values() if not e["out"]}, {}  # a source left out made no text: the file is another's
     for name in os.listdir(os.path.join(memory, "text")):
         sid, ext = os.path.splitext(name)
         made = state.get("text:" + sid)
```

**F6 (not blocking) The last scan has no row.** The probe with the scan switched off survived. In the present code a settled mask leaves it nothing to find, so it guards later changes only; one row of the existing table holds it.

```diff
diff --git a/forge/tests/test_talk_share.py b/forge/tests/test_talk_share.py
index 69658bee2..f1b611606 100644
--- a/forge/tests/test_talk_share.py
+++ b/forge/tests/test_talk_share.py
@@ -172,6 +172,10 @@ def no_table(monkeypatch, root, url):
     (Path(root) / "t.json").write_text("{", encoding="utf-8")
 
 
+def no_mask(monkeypatch, root, url):
+    monkeypatch.setattr(talk_share, "mask", lambda text, *a: (text, 0))
+
+
 def foreign(monkeypatch, root, url):
     work = Path(root).parent / "work"
     put(work / "text" / "заметка.md", "x")
@@ -184,12 +188,13 @@ def foreign(monkeypatch, root, url):
     (public, "the repository is public: nothing was sent."),
     (unknown, "cannot tell whether the repository is private: nothing was sent (no answer about the repository)"),
     (no_table, "the pattern table cannot be read: nothing was sent"),
+    (no_mask, "the scan still finds a match: nothing was sent"),
     (foreign, "the branch forge-talks of the repository holds other files: nothing was sent."),
 ])
 def test_refused_with_nothing_sent(tmp_path, monkeypatch, capsys, world, harm, line):
     root, url = world
     a = joins(tmp_path, monkeypatch, "a", url)
-    session(a, "s-a", *talk(root, "walnut"))
+    session(a, "s-a", *talk(root, "walnut AIza" + "b" * 35))
     harm(monkeypatch, root, url)
     before = held(url)
     code, out, err = run(capsys, root, a, "send")
```

**F7 (not blocking) The test file.** 23 to 27 s here against 10 s for a new file in forge/TESTING.md's rule, and five parameterised tables. Weakest first: the values `False` and 1 of `test_not_switched_on`, then `cse_01Ab` of the cloud test. No patch: CI's own time decides.

**F8 (question for the Lead, no patch: the spec or the shared table settles it)** Still unmasked after F2, run: `sk-` right after a literal `\n` (the spec's own border), a private key headed `ENCRYPTED` (the table's row knows three kinds and the bare one), `Authorization: Basic` inside a curl command. Either rows of the table, or words in "Not seen".

## Edges

1. blocker: F2. Holds, run or by the builder's rows: the table's rows, overlaps, a value over two messages, a header inside, the second pass. CRLF: a text with CRLF headers loses the next header to a key with no END line (run); memory.py writes LF only and the clone has autocrlf off, so I found no road to it.
2. fit: own texts are masked before `write`; the branch's are fetched as they stand. The scan precedes the commit; each Refuse leaves `rounds` with no push; a commit whose push failed is reset by the next `take`.
3. fit: `Clone.check` runs before each round, not changed by the diff. `find` checks the address only, and sends nothing.
4. blocker: F1. The orders A-B-A with a foreign copy hold.
5. fit: only `true` switches on; `--dry` leaves no branch and no value in the clone's files (run); a cloud host with no branch sends nothing (probe killed).
6. fit: read line by line: with the class's own `ref` and `folder` the calls, words and order are the old ones; `take`'s new result is not read there. test_spend_share.py is unedited and passed.
7. blocker: F3. The commit says `texts`; skipped lines name a session id only; the lines of a lock or a fault name the home folder, as the counts' do.
8. fit_with_fixes: F5. With an archive: memory.py's own search, no fetch. `talks/` and `talks-read/` stay under the home folder; a text removed from the branch stays in `talks-read/` (matters from N2 on).
9. fit: a second refresh reads an unchanged foreign text no more (the builder's row, red before). A file with no message is read on each run, as before.
10. fit_with_fixes: F4.
11. fit: 66 invented texts, 6.1 million characters, patches in: 5.7 s the first run, 7.3 s the second with `sent: 0`; peak 49 MB. A local repository: the network's time is not in it.
12. fit: the PAGES lines and the skill's line say what the tool does; the two test-table lines match `mask` and `beats`.

## Standing questions

- fit to the spec (Q1): blocker -- F2 (the address), F3.
- silent points (Q2): fit_with_fixes -- F4. The others go the safe way; the removal of a taken text left to N2 is right.
- seams (Q3): fit -- both shipped changes are local.
- class completeness: axes walked: left border, quoting, nesting, line ends, encoding, two computers, one computer at two times, two transcripts, worktree, cut words. Writers of a text of the memory: `remake` (local, unmasked by design), `Talks.write`, `take_back`, `fetch`. Refusals reused from spend_share: PUBLIC, UNKNOWN, ELSEWHERE, SHUT, NOT_OURS, the failed push, git's fault: all pass `unaddressed`, so F3 covers them.
- tests (Q5): fit_with_fixes -- F6, F7; expected values come from the spec. Test lines 279 against 406 code lines.
- duplication and consistency (Q6): none found: grep for `def mask|def cut`, and the builder's `similar:` read; clone, rounds, lock, private check are reused.
- code quality (Q7): fit -- no function over 60 lines.
- hygiene (Q8): fit -- LF as the neighbours. Ratchet rows (Q9): none in the diff.
- architecture, VARIETY (Q10): fit -- an unknown answer sends nothing and the close goes on.
- judgment in code (Q11): fit. One road (Q12): fit -- a project's own tool; nothing shipped branches on it.
- The project's critic rules on factory nodes, `otherwise:` and Go do not apply: no factory file is touched.
- docs: `docs: none` stands: no page tells of the tool, no shipped behaviour a person sees changed.

## Trail

Control run: test_talk_share.py `38 passed in 23.48s`, clean tree.
probe 1: the scan off, whole file named: outcome: invalid (the runner wants one test name).
probe 2: the cloud host's branch test off, ::test_a_cloud_host_sends_its_own_transcripts: outcome: killed (3 failed, by assertion).
probe 3: the scan off, ::test_two_computers_and_a_value_learned_later: outcome: survived (F6).
Trials on fb47f543c: 12 rows, 10 red (F1 to F5), 2 green (a second run, `--dry`); with F1 to F5 all green.
replacement texts: F1 to F6 re-read and run; the sentence for step 5 re-read; not re-read: none. After the patches a plain text, a grown text, one or two transcripts and a whole address give the same result as before.
Not checked: a real cloud host, gh, a real repository, the real archive; Linux.
