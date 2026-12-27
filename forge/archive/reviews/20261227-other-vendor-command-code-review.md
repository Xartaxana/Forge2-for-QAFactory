# Review: the other-vendor command (t-11134VTL, L-681YTF)

Critic, task t-11137VTL. Reviewed: `1eb4a187..3e5cd21e` of `w/t-11134VTL`, against `forge/specs/20261227-other-vendor-command-spec.md` as it stands at 38f774ee (8ff6bb02 plus the Lead's lines on the vendor's session file).

other-vendor-command: blocker -- a session that ran to its end can lose its answer in four reproduced ways (F1), and a failed one does not say where its answer stands (F2); the rest of the tool is right.
failure_class: spec (it is silent on a write that fails after the session and on two runs of one slug; F2 was added after the diff). F4 to F8 are the work.

`ov` = `forge/tools/other_vendor.py`, `tov` = `forge/tests/test_other_vendor.py`, lines at 3e5cd21e. The replacement text of F1 to F9 is one patch, in the Appendix; I ran it.

## Findings

**F1, blocks. A paid answer is lost or written over** (`ov:241-255`, `ov:276-281`). Reproduced, the adapter replaced by a stand-in:

| what happens while the session runs | result at 3e5cd21e |
|---|---|
| the Lead's editor changes the first line (a BOM is enough) | `TypeError` at `spent`, exit 1, no part, no price line |
| the verdict file is renamed | `FileNotFoundError`, same loss |
| the verdict file is read-only or held by an editor | `PermissionError`, same loss |
| another first run of the slug writes its part | exit 0, and the other run's paid answer is overwritten |

By reading only: `write_bytes` empties the file first, so a full disk or a kill there also loses the earlier parts and marks (edge 6). In all these cases the answer survives only in the vendor's session file, which nothing names.
Fix: the first part is created with mode `x`; a later part goes to a temporary file and `os.replace`; any failure writes the part to `<scratch>/other-vendor-answer.md`, prints the price line, names the file and exits 5. Marks written under the parts during the session are kept already (`ov:245` reads the file after the session). Not closed: two *later* parts written within the same few milliseconds; the page allows one session at a time, so I propose no lock.

**F2, blocks. A failed session does not name what it left** (`ov:276-280`; the Lead's added spec lines). The Lead's shape is the right smallest one: list before and after, name, read nothing. An answer carried out through the adapter's error line would change the exam's proofs. It also covers `codex_arm.py:645-649`, where a finished review becomes exit 1 because a home mark could not be written. The patch adds one thing: the price line and the file names come out even when the count cannot be written (today `ov:278` can raise before `publish`).

What else the tool drops: only the adapter's stderr (`ov:211` captures it, nothing reads it). When the adapter crashes with no JSON line, the reason is gone; the measurement's launcher kept it as `stderr.txt`. The patch lets it through. The call log of a failed session stays in `<home>/calls`; its content is in the session file too, so nothing is owed.

**F3, blocks at landing, not in the diff. The page still says there is no tool.** The mechanism row says "the page's step 2 names it"; `.claude/skills/other-vendor/SKILL.md` step 2 names `run_codex_critic.py`, and State says `tool: none yet`. Land with the tool:
- step 2, in place of "Until the command below is built ... only after the session is spent.": `The command is forge/tools/other_vendor.py (its docstring holds the flags and exits): it builds the folder of step 1 from the commit, the spec path, the task text and the inputs, refuses an unclean folder before the session, writes the verdict file of step 3, and after a failed session names the vendor's session file.`
- State, in place of the `(tool: none yet ...)` sentence: `(tool: forge/tools/other_vendor.py launches the session and writes the verdict; whether a planned review is run and marked: discipline; detector: calibration row K22)`

**F4, fix before merge. The reviewed work can be written over on Windows** (`ov:93-95`). A commit with top-level `Task.md` and `INPUT/x` -> exit 0, one session, and `Task.md` in the tree holds the task text. Also, a `git cat-file` that times out reads as "not there", so an unknown passes. Fix: one `git ls-tree --name-only`, names compared without case, a git failure refused.

**F5, fix before merge. `--root` at a subfolder spends the call on a wrong tree** (`ov:288-298`). `--root <checkout>/forge --model m-1` -> exit 0 with the stand-in: `git archive` packs that subfolder alone, `CLAUDE.md` and the role file are absent, and the verdict lands in `forge/forge/specs/reviews/`. The real adapter would stop at exit 10 because the role file is missing. The builder's "subfolder cwd not applicable (`-C`)" is wrong. Fix: refuse a root with no `.git`.

**F6, fix before merge. `--out` or `--scratch` inside `--home` blocks later sessions** (`ov:121-133`). `--out <home>/o` -> exit 0, `price.json` in the home; then `codex_arm.home_why` answers `the home holds o`, which is exit 12 for every later session, the exam's too. Fix: refuse both.

**F7, fix before merge. Words that break the first line pass** (`ov:72`, `ov:143`). `--model "a|b"` -> a file whose first line the tool then refuses as "not a verdict's"; `--part " "` -> a heading with no name. Fix: one check for the three words.

**F8, fix before merge. An absolute path is required and no row holds it** (`ov:290`, `tov:117`). The mutant that drops `os.path.abspath` survived. The patch passes a relative `scratch` and `home` in the argv row.

**F9, fix before merge. The 300 s git cap is near the real load** (`ov:172`). On this repository (10,372 files) `git add -A -f` alone took 118 s and the whole build about 235 s; a slower hour gives exit 3. No session is lost, but the road is closed. Fix: 900 s. The commit also gets `--no-verify`, as `seeded.py:526` has it: a person's global hook must not judge the given.

**F10, fix before merge. A test pinned on script source** (`tov:272-274`), which the test rules list as a finding. Cut it; I read the code for edge 14.

**F11, fix in the round, not blocking this diff. Analogs in the exam's builder** (`measure/tools/seeded.py:399`, `:527`). Its `git` keeps `GIT_*`, and its `add -A` has no `-f`, so a committed but ignored file would leave the arm tree unclean and end in the adapter's exit 24 after a spent session. No tracked file is ignored today (`git ls-files -ci --exclude-standard` is empty). Two one-line changes, `env=` without `GIT_*` and `"-f"`. The file is outside this node's owns: the Lead widens the round or opens the node.

## Spec lines to add with the patch (section Settled)

- `Exit 5: the session ran and its part could not be written (the file changed, was held, or was created by another run). The part stands in <scratch>/other-vendor-answer.md, named on stderr; the price line has verdict null and error. The Lead adds the part and counts the session by hand.`
- `Also refused with exit 2: --root that is not the top folder of a checkout; --scratch or --out inside --home; a blank --part or --unread; a --model that is blank or holds a newline or "|"; a top-level task.md or input in any letter case.`
- In Children, "the one sha" becomes `the one sha and the names of the commit's top level`.

## Edges

1. refusals exit 2, create nothing: fit_with_fixes -- all listed ones hold, one row each; F4 to F7 are the missing ones.
2. no `GIT_*`: fit -- `journal.git_rc` and `run_adapter` drop them; the row has a hostile `GIT_DIR` and `GIT_WORK_TREE`.
3. the tree equals the commit: fit_with_fixes -- on the real commit 10,372 of 10,372 blobs are equal, plus `task.md`; three files lose the executable bit on Windows, which a reading session cannot see. F4.
4. unclean tree, exit 3, no session: fit -- mutant killed.
5. first file, first line, price line: fit_with_fixes -- the bytes are right; F1 (overwrite), F7.
6. later part keeps every byte: fit_with_fixes -- CRLF, a non-UTF-8 mark and no last newline are held by a row; F1 for a write cut short.
7. failed session counted, no part: fit_with_fixes -- F2, and the count itself can raise.
8. adapter argv exact: fit -- compared whole. Closed stdin is right in the code (`ov:211`) and has no row; none asked.
9. model source: fit_with_fixes -- flag, then the toml key, else refused; F7.
10. `--out`: fit_with_fixes -- F6; a failed write there gave a traceback after a written part, now one stderr line and exit 0.
11. spaces and non-ASCII: fit -- every path in the test world has both.
12. full sha: fit -- a short commit is given, the full id is written.
13. UTC date, later part of an earlier date: fit -- mutant killed.
14. no machine path: fit -- read; F10.

Settled section, item by item: slug match, right (slug `b` cannot find `a-b`). A flag given twice, right. The price line of a failure, right, now with `session_files`. Absolute paths, right, not tested (F8); an `--exe` as written is right, since the exact argv is the point. `core.eol=lf`, right. The session-file lines, right (F2).

## The builder's not-proven list

- Real Codex program and home: not a defect; the first planned use shows it.
- `export-ignore`, `eol`: not a defect here. The file is dropped (`CLAUDE.md` vanished in my probe), but this repository's `.gitattributes` has no `export-ignore` and only `eol=lf`, and the blobs came out equal.
- Relative `--exe`: not a defect, settled by the spec; the adapter exits 10 before any session.
- `Task.md`, `INPUT`: defect before landing, F4.
- OSError on the verdict or `--out`: defect before landing, F1 and edge 10.
- `stdin` closed, no test: not a defect.

## The four questions

1. Yes, both; F1 and F2 hold the cases and the fix.
2. Cost is git processes (about 0.16 s each here, a build has six) and the two or three real sessions. The Lead's guess is right in direction. What I ran: rows about what follows the session get no tree; the checks without git run before `check_commit`; the template has no sample hooks; the real-process test drops its middle session. Measured on this machine: 92 s before; after, 38 to 74 s over four runs, with six more rows. The real-process test alone is 8 to 14 s, so 10 s is not reachable on this computer with it. The limit is judged in CI, and the branch has no pull request, so no CI time exists. Estimate, not verified: under 10 s on Linux. Read it on a draft pull request; if it is over, cut the failing half of `test_real_sessions` first, since the stand-in rows hold that behaviour.
3. Almost nothing. All 257 lines serve a spec sentence; the only cut is F10, in the tests. The patch brings the tool to about 300 nonblank lines, the price of F1 and F2.
4. No. Importing `journal` reads and writes nothing, takes no lock and needs no session; those live in `write()`. `git_text` runs one git process with `GIT_*` removed.

## Standing questions

- TESTS (Q5): fit_with_fixes -- expected values come from the spec; F8, F10; test lines stay under code lines before and after.
- DUPLICATION AND CONSISTENCY (Q6): fit -- archive, unpack and one commit exist in `seeded.py::export` and `snapshot`, bound to arms, drops and their own refusal, so reuse would import the exam into the forge. The `GIT_*` filter at `ov:209` repeats `forge/hooks/_io.py::genv`, one line; not a fix. Same-shape grep: `"archive"`, `extractall`, `"add", "-A"`, `GIT_`.
- CODE QUALITY (Q7): fit -- no function over 60 lines or 3 levels, no dead branch; the unread stderr is in F2.
- HYGIENE (Q8): fit -- LF, as the repository keeps it.
- RATCHETS (Q9): none raised in the diff; `crap` was not judged locally, CI owes it.
- ARCHITECTURE, VARIETY (Q10): fit_with_fixes -- one reader and one writer of the verdict file; an unknown git answer passed as "absent" (F4). The commit names no AR-n and I found none touched.
- ROLE JUDGMENT IN CODE (Q11): fit -- none; marks and skip lines stay the Lead's.
- ONE ROAD (Q12): fit -- program, home and model are arguments. Against `run_codex_critic.py`: same argv, wait and price keys; that one kept the raw reply and stderr, this one did not (F1, F2).
- Factory node: not applicable, no file under `factory/`.
- otherwise: fit_with_fixes -- cases tried: file changed, renamed, held, created by another (F1); a root that is a subfolder (F5); a folder inside the home (F6); a word with `|` (F7); an adapter crash with no JSON (F2).
- similar and friction lines: not in the parts of the builder's report given to me.

class completeness: input surface (letter case, blank, `|`, a lone surrogate, relative path, subfolder, home), the write after the session (changed, renamed, held, raced, cut short), axis 1 (`run_codex_critic.py`, `seeded.py`: F11).

replacement texts: F1 to F10 and the spec lines re-read, the patch run; not re-read: none. Inputs traced through the patch: first part, later part, failure with and without a file, timeout, each case of F1 and F4 to F7, a lone surrogate in `--unread` (exit 5, answer kept), an `--out` that cannot be made (exit 0).

## Trail

- Read: the spec at 8ff6bb02 and 38f774ee; `ov`, `tov` and the mechanism row whole; the skill page; `codex_arm.py` 1-657; `test_codex_arm.py` 1-130; `journal.py` 1-243; `seeded.py` 398-412 and 425-560; `run_codex_critic.py`; `forge/TESTING.md`; `mutate_once.py`; `.gitattributes`; `forge/calibration.md` K22.
- All runs were in clones under the scratch folder `t-11137VTL-1`; the builder's worktree was only read, its status prints nothing. No Codex session was run.
- Control at 3e5cd21e: `43 passed in 92.48s`.
- Probes, `forge/tools/mutate_once.py`: `if left:` made never true -> `outcome: killed`; `datetime.now(timezone.utc)` -> `datetime.now()` -> `outcome: killed`; `os.path.abspath` dropped -> `outcome: survived` (F8).
- Real tree: the tool on 3e5cd21e with an absent program -> `session failed: exit 10: the program or the home is absent`, exit 4, 235 s.
- The patched tests on the reviewed tool: `8 failed, 7 passed, 34 deselected`; every failure is an assertion on a row of F1, F2 or F4 to F7.
- The patch, last run: `49 passed in 37.69s`. The F8 row's kill of its mutant is read, not run (three mutant runs spent).

## Appendix: the patch, against 3e5cd21e

```diff
diff --git a/forge/tests/test_other_vendor.py b/forge/tests/test_other_vendor.py
index 59f886a8..7c2c9e0b 100644
--- a/forge/tests/test_other_vendor.py
+++ b/forge/tests/test_other_vendor.py
@@ -40,7 +40,7 @@ def commit(tree, files):
 def template(tmp_path_factory):
     """(the root checkout, its commit), built once: a git process costs the file its ten seconds."""
     root = tmp_path_factory.mktemp("template")
-    git(root, "init", "-q")
+    git(root, "init", "-q", "--template=")
     git(root, "config", "core.autocrlf", "false")
     return root, commit(root, {"CLAUDE.md": "RULES\n", ov.ROLE: "---\nx: y\n---\nROLE\n", SPEC: "SPEC é\n",
                                ".codex/agents/critic.toml": 'model = "m-1"\n', ".gitignore": "task.md\ninput/\n"})
@@ -59,6 +59,10 @@ class World:
         self.scratch, self.out, self.reviews = base / "scratch", base / "out", self.root / ov.REVIEWS
         self.reply = (0, json.dumps({"result": "found é\n\n", "harness": {}}).encode())
 
+    def no_tree(self):
+        """For a row about what follows the session: the tree is test_tree_argv's, a build is six git processes."""
+        self.patch.setattr(ov, "ready", lambda a, sha, task: self.scratch.mkdir(exist_ok=True))
+
     def stand_in(self):
         self.patch.setattr(ov, "run_adapter", lambda argv, cwd: self.calls.append((argv, cwd)) or self.reply)
 
@@ -86,7 +90,7 @@ def head(world, sessions, unread, model="m-1"):
 
 
 def test_real_sessions(world, capsys):
-    """One success, one later part, one failure through the adapter as a real process."""
+    """One success and one failure through the adapter as a real process."""
     world.patch.setenv("FAKE_LOG", str(world.base / "fake.log"))
     world.patch.setenv("GIT_DIR", str(world.root / ".git"))  # the adapter's own git must not see it
     world.patch.setattr(ov, "ADAPTER", [sys.executable, "-B", "-c", WRAP.replace("sys.exit", "codex_arm.SETTLE = 0.02; sys.exit")])
@@ -101,17 +105,16 @@ def test_real_sessions(world, capsys):
     assert (world.out / "calls.jsonl").read_bytes() == log.read_bytes()
     assert git(world.root, "status", "--porcelain", "-uall") == "?? " + price["verdict"]  # nothing else under the root
     world.fresh()
-    assert world.run(*exe, part="two") == 0, capsys.readouterr().err
-    both = head(world, 2, "none") + b"## Part whole\n\nOK\n\n## Part two\n\nOK\n"
-    assert verdict.read_bytes() == both
-    world.fresh()
-    capsys.readouterr()
-    assert world.run("--exe", FAKE, "--exe", "exit1", part="three") == 4
+    old = set(world.home.rglob("rollout-*"))
+    assert world.run("--exe", FAKE, "--exe", "exit1", part="two") == 4
     said = capsys.readouterr()
-    assert said.err.startswith("other-vendor: session failed: exit 15: ") and said.err.count("\n") == 1
+    assert said.err.startswith("other-vendor: session failed: exit 15: ")
+    [left] = set(world.home.rglob("rollout-*")) - old
+    assert said.err.splitlines()[1:] == ["other-vendor: the session's file, if it ran: %s" % left]
     failed = json.loads(said.out)
     assert failed["error"] and failed["verdict"] is None and failed["exit"] == 15
-    assert verdict.read_bytes() == both.replace(b"sessions: 2", b"sessions: 3")
+    assert failed["session_files"] == [str(left)]
+    assert verdict.read_bytes() == head(world, 2, "none") + b"## Part whole\n\nOK\n"
 
 
 def test_tree_argv_and_git_environment(world):
@@ -125,7 +128,8 @@ def test_tree_argv_and_git_environment(world):
                         ("GIT_LITERAL_PATHSPECS", "1")):
         world.patch.setenv(name, str(value))
     world.stand_in()
-    assert world.run("--exe=-x y", "--model", "m-2", input=world.input, model="m-9") == 0  # given twice: the last
+    world.patch.chdir(world.base)  # the adapter's cwd is another folder: it must get absolute paths
+    assert world.run("--exe=-x y", "--model", "m-2", input=world.input, model="m-9", scratch="scratch", home="home") == 0
     scratch = world.scratch
     assert (scratch / "task.md").read_bytes() == world.task.read_bytes()
     assert (scratch / "input" / world.input.name).read_bytes() == b"diff\n"
@@ -164,6 +168,7 @@ def test_later_parts_keep_the_marks_and_the_first_date(world):
             return datetime(2030, 1, cls.day if zone is timezone.utc else 9, tzinfo=zone)
 
     world.patch.setattr(ov, "datetime", Clock)
+    world.no_tree()
     world.stand_in()
     assert world.run(commit=world.sha[:8]) == 0
     Clock.day = 2
@@ -186,6 +191,7 @@ def test_later_parts_keep_the_marks_and_the_first_date(world):
 
 @pytest.mark.parametrize("reply", [(7, b'{"error":{"why":"two\\nlines"}}'), (0, b"not json"), (0, b"{}"), None])
 def test_a_failed_session_is_spent_and_writes_no_part(world, capsys, reply):
+    world.no_tree()
     if reply is None:  # the wait ran out, on a real child
         world.patch.setattr(ov, "ADAPTER", [sys.executable, "-c", "import time; time.sleep(20)"])
         world.patch.setattr(ov, "WAIT", 0.2)
@@ -195,7 +201,7 @@ def test_a_failed_session_is_spent_and_writes_no_part(world, capsys, reply):
     assert world.run(out=world.out) == 4
     said = capsys.readouterr()
     assert said.err.startswith("other-vendor: session failed: exit ") and said.err.count("\n") == 1
-    assert set(json.loads(said.out)) == PRICE | {"error"} and world.verdicts() == []
+    assert set(json.loads(said.out)) == PRICE | {"error", "session_files"} and world.verdicts() == []
     world.reviews.mkdir(parents=True)
     verdict = world.reviews / "20260101-x-other-vendor-review.md"
     verdict.write_bytes(head(world, 1, "none") + b"## Part whole\n\nA\n")
@@ -204,6 +210,25 @@ def test_a_failed_session_is_spent_and_writes_no_part(world, capsys, reply):
     assert verdict.read_bytes() == head(world, 2, "none") + b"## Part whole\n\nA\n"
 
 
+@pytest.mark.parametrize("later", [False, True])
+def test_an_answer_that_cannot_be_written_is_kept(world, capsys, later):
+    """Another run writes the slug's file, or the Lead breaks its first line, while the session runs."""
+    world.no_tree()
+    name = datetime.now(timezone.utc).strftime("%Y%m%d") if not later else "20260101"
+    if later:
+        verdict(world)
+
+    def session(argv, cwd):
+        put(world.reviews / (name + "-x-other-vendor-review.md"), b"theirs\n")
+        return world.reply
+
+    world.patch.setattr(ov, "run_adapter", session)
+    assert world.run(part="two") == 5
+    kept = world.scratch / "other-vendor-answer.md"
+    assert kept.read_bytes() == "## Part two\n\nfound é\n".encode() and str(kept) in capsys.readouterr().err
+    assert [p.read_bytes() for p in world.verdicts()] == [b"theirs\n"]
+
+
 def put(path, data=b"x"):
     path.parent.mkdir(parents=True, exist_ok=True)
     path.write_bytes(data)
@@ -224,6 +249,11 @@ REFUSALS = {
     "blank task": ("--task", lambda w: put(w.task, b" \n") and {}),
     "no critic file": ("--commit", lambda w: (w.root / ov.ROLE).unlink() or {"commit": commit(w.root, {})}),
     "a task.md": ("--commit", lambda w: {"commit": commit(w.root, {"task.md": "t"})}),
+    "a Task.md": ("--commit", lambda w: {"commit": commit(w.root, {"Task.md": "t"})}),
+    "root a subfolder": ("--root", lambda w: {"root": w.root / "forge"}),
+    "out in the home": ("--out", lambda w: {"out": w.home / "o"}),
+    "model with a bar": ("--model", lambda w: {"model": "a|b"}),
+    "blank part": ("--part", lambda w: {"part": " "}),
     "an input": ("--commit", lambda w: {"commit": commit(w.root, {"input/a": "t"})}),
     "slug form": ("--slug", lambda w: {"slug": "a_B"}),
     "slug long": ("--slug", lambda w: {"slug": "a" * 61}),
@@ -267,8 +297,3 @@ def test_a_refused_argument_writes_nothing(world, capsys, row):
     err = capsys.readouterr().err
     assert named in err and err.count("\n") == 1, err
     assert state() == before and world.calls == []
-
-
-def test_no_machine_path_in_the_code():
-    source = Path(ov.__file__).read_text(encoding="utf-8")
-    assert not any(mark in source for mark in ("C:/", "C:\\", "/home/", "/Users/", "codex.exe"))
diff --git a/forge/tools/other_vendor.py b/forge/tools/other_vendor.py
index a8233735..43fb90d9 100644
--- a/forge/tools/other_vendor.py
+++ b/forge/tools/other_vendor.py
@@ -7,7 +7,8 @@ python -B forge/tools/other_vendor.py --commit <rev> --spec <path> --task <file>
 [--out <folder>] [--root <checkout>]
 
 Exit 0 a part was written; 2 a refused argument, nothing written; 3 the built tree is not clean or could not be built
-(the scratch folder left and named); 4 the session failed."""
+(the scratch folder left and named); 4 the session failed; 5 the session ran and its part could not be written (the
+answer kept in the scratch folder, named)."""
 import argparse
 import json
 import os
@@ -36,9 +37,9 @@ HARNESS = ("serving", "responses", "calls", "effort", "usage", "limits")
 
 
 class Stop(Exception):
-    def __init__(self, code, why):
+    def __init__(self, code, why, more=()):
         super().__init__(why)
-        self.code = code
+        self.code, self.more = code, more
 
 
 def refuse(flag, why):
@@ -66,12 +67,17 @@ def parse(argv):
     return a
 
 
+def unfit(value):
+    """Whether a word would break the verdict's first line or a part's heading."""
+    return not value.strip() or any(c in value for c in "\r\n|")
+
+
 def check_words(a):
     if not re.fullmatch(r"[a-z0-9]+(-[a-z0-9]+)*", a.slug) or len(a.slug) > 60:
         refuse("--slug", "not lower-case words joined by '-', at most 60 characters")
     for flag, value in (("--part", a.part), ("--unread", a.unread)):
-        if value is not None and any(c in value for c in "\r\n|"):
-            refuse(flag, "holds a newline or '|'")
+        if value is not None and unfit(value):
+            refuse(flag, "blank, or holds a newline or '|'")
     if len(a.part or "") > 80:
         refuse("--part", "longer than 80 characters")
 
@@ -90,8 +96,11 @@ def check_commit(a):
         refuse("--spec", "%s does not exist at the commit" % a.spec)
     if not holds(ROLE):
         refuse("--commit", "the commit holds no %s" % ROLE)
-    for name in ("task.md", "input"):
-        if holds(name):
+    top, why = journal.git_text(a.root, ["ls-tree", "--name-only", sha])
+    if top is None:
+        refuse("--commit", "its top level cannot be listed: %s" % why)
+    for name in top.splitlines():
+        if name.casefold() in ("task.md", "input"):  # Windows writes task.md over Task.md
             refuse("--commit", "the commit holds a top-level %s" % name)
     return sha
 
@@ -119,6 +128,8 @@ def taken(folder):
 
 
 def check_places(a):
+    if not os.path.exists(os.path.join(a.root, ".git")):
+        refuse("--root", "not the top folder of a checkout")  # git archive in a subfolder packs that subfolder alone
     if taken(a.scratch):
         refuse("--scratch", "exists and is not an empty folder")
     if inside(a.scratch, a.root):
@@ -127,6 +138,9 @@ def check_places(a):
         refuse("--out", "is not an empty folder, or lies inside the scratch folder")
     if not os.path.isdir(a.home):
         refuse("--home", "not a folder")
+    for flag, path in (("--scratch", a.scratch), ("--out", a.out)):
+        if path and inside(path, a.home):
+            refuse(flag, "lies inside the home")  # the adapter refuses every later session on a foreign file there
     if not all(os.path.isfile(p) for p in a.input):
         refuse("--input", "not a file")
     if len({os.path.normcase(os.path.basename(p)) for p in a.input}) < len(a.input):
@@ -140,8 +154,8 @@ def model_of(a):
             model = tomllib.loads(Path(a.root, ".codex", "agents", "critic.toml").read_bytes().decode("utf-8"))["model"]
         except (OSError, ValueError, KeyError):
             model = None
-    if not isinstance(model, str) or not model:
-        refuse("--model", "none given, and .codex/agents/critic.toml has no readable model")
+    if not isinstance(model, str) or unfit(model):
+        refuse("--model", "blank, or holds a newline or '|', or none given and .codex/agents/critic.toml has no readable model")
     return model
 
 
@@ -169,7 +183,7 @@ def check_verdict(a, sha, model):
 
 
 def git_or_stop(folder, *args):
-    out, why = journal.git_text(str(folder), list(args), timeout=300)
+    out, why = journal.git_text(str(folder), list(args), timeout=900)
     if out is None:
         raise Stop(3, "git %s: %s" % (" ".join(args[:1]), why))
     return out
@@ -189,7 +203,7 @@ def build(a, sha, task):
         shutil.copyfile(source, os.path.join(a.scratch, "input", os.path.basename(source)))
     for args in (["init", "-q"], ["config", "core.autocrlf", "false"], ["add", "-A", "-f"],
                  ["-c", "user.name=other-vendor", "-c", "user.email=other-vendor@localhost", "-c", "commit.gpgsign=false",
-                  "commit", "-q", "-m", "the given"]):
+                  "commit", "-q", "--no-verify", "-m", "the given"]):
         git_or_stop(a.scratch, *args)
 
 
@@ -208,7 +222,8 @@ def run_adapter(argv, cwd):
     """(exit code, stdout bytes), (None, b"") when the wait ran out."""
     env = {k: v for k, v in os.environ.items() if not k.upper().startswith("GIT_")}
     try:
-        done = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL, capture_output=True, timeout=WAIT)
+        done = subprocess.run(argv, cwd=cwd, env=env, stdin=subprocess.DEVNULL, stdout=subprocess.PIPE,
+                              timeout=WAIT)  # its stderr is ours: a crash of the adapter is seen
     except subprocess.TimeoutExpired:
         return None, b""
     return done.returncode, done.stdout
@@ -233,66 +248,101 @@ def read_answer(code, out):
 def spent(data, unread=None):
     """The verdict's bytes with one more session in the first line, and `parts not read` replaced when given."""
     head = HEAD.match(data)
+    if not head:
+        raise ValueError("the first line of the verdict file was changed during the session")
     kept = head["unread"] if unread is None else unread.encode("utf-8")
     return b"".join((data[:head.start("n")], b"%d" % (int(head["n"]) + 1),
                      data[head.end("n"):head.start("unread")], kept, data[head.end("unread"):]))
 
 
-def write_part(a, path, sha, model, answer):
+def part_of(a, answer):
     block = "## Part %s\n\n%s\n" % ("whole" if a.part is None else a.part, answer.rstrip("\r\n"))
-    block = block.encode("utf-8", "replace")
+    return block.encode("utf-8", "replace")
+
+
+def replace(path, data):
+    """The whole file or none of it: a write cut short would lose the earlier parts and the marks."""
+    new = path.with_name(path.name + ".tmp")
+    try:
+        new.write_bytes(data)
+        os.replace(new, path)
+    finally:
+        new.unlink(missing_ok=True)
+
+
+def write_part(a, path, sha, model, block):
     if path:
         data = spent(path.read_bytes(), a.unread)  # read now: marks written during the session stay
-        data += (b"" if data.endswith(b"\n") else b"\n") + b"\n" + block
-    else:
-        day = datetime.now(timezone.utc).strftime("%Y%m%d")
-        path = Path(a.root, REVIEWS, "%s-%s-other-vendor-review.md" % (day, a.slug))
-        first = "other-vendor review | model: %s | reviewed: %s | sessions: 1 | parts not read: %s\nspec: %s\n\n" % (
-            model, sha, "none" if a.unread is None else a.unread, a.spec)
-        data = first.encode("utf-8") + block
-        path.parent.mkdir(parents=True, exist_ok=True)
-    path.write_bytes(data)
+        replace(path, data + (b"" if data.endswith(b"\n") else b"\n") + b"\n" + block)
+        return path
+    day = datetime.now(timezone.utc).strftime("%Y%m%d")
+    path = Path(a.root, REVIEWS, "%s-%s-other-vendor-review.md" % (day, a.slug))
+    first = "other-vendor review | model: %s | reviewed: %s | sessions: 1 | parts not read: %s\nspec: %s\n\n" % (
+        model, sha, "none" if a.unread is None else a.unread, a.spec)
+    data = first.encode("utf-8") + block
+    path.parent.mkdir(parents=True, exist_ok=True)
+    with open(path, "xb") as fh:  # x: another run of the slug may have written its part since the check
+        fh.write(data)
     return path
 
 
+def session_files(home):
+    return set(Path(home).glob("sessions/*/*/*/rollout-*.jsonl"))
+
+
 def publish(a, price, log):
     line = json.dumps(price)
     print(line)
-    if a.out:
+    if not a.out:
+        return
+    try:
         os.makedirs(a.out, exist_ok=True)
         Path(a.out, "price.json").write_bytes(line.encode("ascii") + b"\n")
         if log and os.path.isfile(log):
             shutil.copyfile(log, os.path.join(a.out, "calls.jsonl"))
+    except OSError as exc:  # the price line is out already
+        print("other-vendor: --out not written: %s" % exc, file=sys.stderr)
 
 
 def session(a, sha, model, path):
     """One session, its part and its price line."""
     argv = [*ADAPTER, "session", *(w for word in a.exe for w in ("--exe", word)), "--home", a.home, "--model", model,
             "--effort", "medium", "--role-file", os.path.join(a.scratch, *ROLE.split("/"))]
-    start = time.monotonic()
+    before, start = session_files(a.home), time.monotonic()
     code, out = run_adapter(argv, a.scratch)
     price = {"exit": code, "wall_s": round(time.monotonic() - start, 1), "model_asked": model, "verdict": None}
     doc, why = read_answer(code, out)
     if why:
-        if path:
-            path.write_bytes(spent(path.read_bytes()))
-        publish(a, {**price, "error": why}, None)
-        raise Stop(4, "session failed: exit %s: %s" % ("none" if code is None else code, why))
-    path = write_part(a, path, sha, model, doc["result"])
-    harness = doc.get("harness") or {}
-    price.update({k: harness.get(k) for k in HARNESS}, verdict=path.relative_to(a.root).as_posix(),
-                 models_recorded=sorted(doc.get("modelUsage") or {}), denials=len(doc.get("permission_denials") or []))
-    publish(a, price, harness.get("log"))
+        left = [str(p) for p in sorted(session_files(a.home) - before, key=lambda p: p.name)]
+        failed = "session failed: exit %s: %s" % ("none" if code is None else code, why)
+        publish(a, {**price, "error": why, "session_files": left}, None)
+        try:
+            if path:
+                replace(path, spent(path.read_bytes()))
+        except (OSError, ValueError) as exc:
+            failed += "; not counted in the verdict file, count it by hand: %s" % exc
+        raise Stop(4, failed, ["the session's file, if it ran: %s" % p for p in left])
+    harness, block = doc.get("harness") or {}, part_of(a, doc["result"])
+    price.update({k: harness.get(k) for k in HARNESS}, models_recorded=sorted(doc.get("modelUsage") or {}),
+                 denials=len(doc.get("permission_denials") or []))
+    try:
+        path = write_part(a, path, sha, model, block)
+    except (OSError, ValueError) as exc:
+        kept = Path(a.scratch, "other-vendor-answer.md")
+        kept.write_bytes(block)
+        publish(a, {**price, "error": "the part was not written: %s" % exc}, harness.get("log"))
+        raise Stop(5, "the session ran, its part was not written: %s" % exc, ["the answer is kept at %s" % kept]) from exc
+    publish(a, {**price, "verdict": path.relative_to(a.root).as_posix()}, harness.get("log"))
 
 
 def review(a):
     # the adapter runs with the scratch folder as its cwd: a relative path would be read from there
     a.root, a.scratch, a.home = (os.path.abspath(p) for p in (a.root, a.scratch, a.home))
     check_words(a)
-    sha = check_commit(a)
     task = check_task(a)
     check_places(a)
     model = model_of(a)
+    sha = check_commit(a)
     path = check_verdict(a, sha, model)
     ready(a, sha, task)
     session(a, sha, model, path)
@@ -302,7 +352,8 @@ def main(argv):
     try:
         review(parse(argv))
     except Stop as stop:
-        print("other-vendor: %s" % " ".join(str(stop).splitlines()), file=sys.stderr)
+        for line in (str(stop), *stop.more):
+            print("other-vendor: %s" % " ".join(line.splitlines()), file=sys.stderr)
         return stop.code
     return 0
 
```
