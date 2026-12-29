# Code review: N5 and the third fix diff (t-11587ZSB)

Tree: branch w/L-739ZSB-join, head db8509613. Critic, 29.12.2026.

N5 (t-11584ZSB, 935b3c03d..e5fc09bae, and the pages of 99113d6e6): fit_with_fixes -- the code is right; one sentence of the skill can carry the private repository's name into a tracked file (F2), one row does not hold the tool's name (F3)
the third fix diff (935b3c03d..761d2b0fb): blocker -- its tests are red on Linux, 11 of them, so CI is red (F1); the product code is right
tests: blocker -- F1; F3
failure_class: capability

With the patch below both are fit, once CI is green on Linux. Nothing in the counting itself blocks.

## The findings of the last review

A1 (another address): closed in the product; its tests are red on Linux (F1). Ten settings run twice each: `url` and `pushurl` with the same address, another, both in either order, and emptied. Nothing reached the other repository; the five with another address in force end with exit 3, the other five send.
A2 (the person's git config): closed by its row; red on Linux now by F1.
A3 (the page): closed; both sentences agree with the code.
A4 (`copy_own`): closed. A copy that cannot be written: exit 3, nothing sent, the next run sends it, the one after sends 0 files.
B1 (a press and a late answer): closed; read, and its row passes. The answer to a read asked before the press is dropped.
B2 (`PYTHONUNBUFFERED`): closed by its row.
C1 (a refused last write): closed. See Spot-checks.
C2 (replies with no id): closed for a fresh store; an older store needs one look (For the Lead, 1).
C3 (the second look): closed by its row.

## Findings

### The third fix diff

F1. **Eleven tests of test_spend_share.py fail on Linux.** forge/tests/test_spend_share.py:31-33. Blocks the merge.
- CI run 52544441686 on this head: `suite`, `release-tree` and `release-tree-core` red, `11 failed`, all in this file. `crap` is red only because the tests are.
- Cause: the fix names a git remote by the address. In the tests the address is a path, on Linux `/tmp/...`, and git ignores a remote whose name begins with `/`.
- Run with plain git: `/tmp/p.git` gives `warning: config remote shorthand cannot begin with '/'` and `error: No such remote`; `https://h.example/u/p` and `file:///tmp/p.git` are answered.
- A person is not hurt: the setting takes `https://` only.
- Fix: the tests' address is `file:///...` on every system. Not run on Linux: this machine has none, so the CI run is the proof. The parts of these tests after the first send have never passed on Linux.

### N5

F2. **The refusal can go into a public file.** .claude/skills/session-handoff/SKILL.md:46. Fix before merge.
- "Exit 3: its line goes into the report." Five of the refusals hold the repository's address, others hold the home path.
- The same close writes a retro and a `session_end` note, both committed and pushed. An agent that copies the line there publishes the address, which by section 13 of the spec stands in no tracked file.
- The sentence also names exit 3 alone; a crash of the tool ends with 1 and has no rule.
- Fix: any exit but 0, the report in the chat, never a tracked file.

F3. **No row holds which tool the start asks.** forge/tests/test_start_tools.py:673-681. Fix before merge.
- Mutant `"spend_share"` to `"spend_shar"` in `run()` survives: the test's stand-in prints the label only. Every start would then say `spend: not started: No module named ...`.
- Mutant that joins empty notes too survives: blank lines in the start text of everyone with no archive and no setting.
- Fix: the stand-in prints the tool, and one row has a silent archive. Both mutants are then killed.

## For the Lead

1. **A store written by an earlier commit of this branch.** The id of a reply with no id has a new form and the store's form number did not change. Run in a scratch home: two such replies counted by 935b3c03d, a third added, counted at this head: 65, want 35. No release has the old form, so no code is asked. On each computer that ran an earlier commit, this only reads and prints a number:

```text
python -B -c "import json,os,re;s=json.load(open(os.path.expanduser('~/.forge/spend/state.json'),encoding='utf-8'));print(sum(bool(re.fullmatch(r'[^#]+#\d+',i)) for e in s['conversations'].values() for i in e['ids']))"
```

   0: nothing to do. More: delete `state.json` in that folder before the next count; the run after it gave 35. What a deletion loses: conversations of which a part of the transcripts is already gone keep only what is still there.
2. Section 7, item 1 of the spec holds the old sentence of F2.
3. A worktree `L-739ZSB-fix` appeared while I read; I did not open it. If it repairs F1 too, take one of the two.

## Edges

Section 7:
1. No setting: no line; the one cost beyond the look is the import, 0.05 s by your measure.
2. A broken tool: `spend: not started: <why>` by its row; the exception is caught at import and at the call.
3. A linked worktree, a folder with no `.git`: nothing, run with the real tool. A made-up root: nothing, by its row and a mutant.
4. A session that never closes: the line appears after 24 hours, run at 1 h, 49 h and in the future.
5. Replies after the send: counted next time, by the counting's tests.
6. The start text at its cap: the longest line was 200 characters, 201 bytes with its newline; `arch` stands in no cut of `render`, the cut order is unchanged. A non-ASCII home path adds bytes, as the report says.

The dispatch's own:
- A slow tool: the call reads two small files and asks no git and no network; there is no time limit on it, as for the archive.
- The skill with no setting: one line `not shared: no setting at ...`, exit 0, nothing owed. With a refusal: F2. A run longer than a tool allows: the skill says "in the background", and the tool ends itself (600 s for the lock and the rounds; the counting before it has only its lock's limit).

## Seam and class notes

class completeness: F1's surface "a test address used as a remote's name" walked over `/`, a drive, `file://`, `https://` with and without a last slash; every address in the file comes from `bare`. F2's surface "a line with the address" walked over the skill, the start line (into the session's context only) and `last-run.json` (in the home folder).
siblings: the archive's line at the start goes the same road (`tool_note`) and prints as before. The archive's line in the skill names no address and needs no change.
fit to the spec (Q1): N5 as written.
silent points (Q2): the builder's two (no clip, no other road than the background) go the safe way.
seams (Q3): additive; the merge of main changed no file of the two diffs.
tests (Q5): expected values come from the spec; no duplicate row, none to cut. The branch adds 808 test lines to 1,126 code lines; the patch adds 2 net.
duplication and consistency (Q6): none found: `at_session_start|not started:` over forge `*.py` finds the two tools, the one road and `pre_compact.py`, which starts a process.
code quality (Q7): none found: `tool_note` 10 lines, `write_last` 7, `copy_own` 13; none nests deeper than three levels.
hygiene (Q8): no CR, no character outside ASCII in the added lines.
ratchets (Q9): CI `quick-a`, `quick-b`, `quick-c` green; `crap` not judged there (F1).
architecture (Q10): nothing under factory/ touched. VARIETY: an unreadable setting or time is told in one line and stops nothing.
judgment in code (Q11): none.
one road (Q12): no language, product or project name in the code.
factory node: not one; no `project differs` answer is owed.
otherwise: the setting (absent, cut, a folder), the last run (absent, cut, a list, future), the tool's exit (F2), git's addresses (none, several, emptied).
docs: close.md, session.md, spend.md, spend-devices.md, README.md, board.md read against both diffs; no false sentence.
builder's lines: `similar:` and `friction:` agree with the diff.

## Spot-checks

- Random histories of my own, 120 seeds of 8 steps: replies with and without ids in two folders and two conversations, files lost, each state write refused or not. At this head no reply was counted twice and none lost that a saved run had counted. The same script at 935b3c03d is red, so it can see the fault.
- Head db8509613, the four test files here: `220 passed in 148.84s`. Windows only, which is why F1 was not seen.

## Probe

Clone of db8509613, status empty before and after, the control above. Runner `mutate_once.py`:

| Verdict | Mutant | Outcome |
|---|---|---|
| N5 | the tool's name in `run()` misspelt | survived |
| N5 | empty notes joined too | survived |
| N5 | notes taken with `--root` too | killed |
| fix | the counts not put back after a refused state | killed |
| fix | the counter of equal replies with no id dropped | killed |
| fix | `--all` dropped from `get-url` | killed |

The two survivors, run again on the patched tree to judge my own rows: killed.

## Trail

- Read: the files under `given` (spend.py, board.js and the spec in the parts the diffs touch), both diffs, spend_counts.py, `_io.py` and `archive.py` in part, the log of the CI run.
- Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11587ZSB-1 (`mine/`, `up/go.py`, `fix.patch`), with HOME and USERPROFILE inside it. The worktree was only read; its status is empty. The start hook was not run: its functions were called on made-up folders.
- After the last edit of the tests, in a clone with the patch: test_spend_share.py and test_start_tools.py, `120 passed in 75.61s`; after it only the skill's sentence was wrapped anew. `ci.py --local` was cut by my own time limit at `ties`; that row alone then `ok`.
- Not run: Linux, a real host, a real login, a live close or start, the page in a browser.

replacement texts: F1, F2, F3 re-read. Inputs run: exits 0 and 3 of the tool, both notes, one note, none; the tests' address through every test of the file. not re-read: none

## The patch (against db8509613, `git apply --check` passes)

````diff
diff --git a/.claude/skills/session-handoff/SKILL.md b/.claude/skills/session-handoff/SKILL.md
index 7cdc2dfdc..d912d939e 100644
--- a/.claude/skills/session-handoff/SKILL.md
+++ b/.claude/skills/session-handoff/SKILL.md
@@ -43,7 +43,8 @@ start reads, the close-out verifies. The outcome is a short report against point
 - Before the close run `python -B forge/tools/archive.py` in the background and wait for its last line (a foreground command is cut at 2 minutes),
   so the last session is in the archive. `holds the lock`: wait and repeat. No archive folder: it refuses, skip.
 - Run `python -B forge/tools/spend_share.py` in the background too and wait for its last line: it sends the token counts when
-  `~/.forge/spend/setting.json` names a repository, else does nothing. Exit 3: its line goes into the report, the close goes on.
+  `~/.forge/spend/setting.json` names a repository, else does nothing. Exit not 0: its last line goes into the report in
+  the chat, never into a tracked file (it can name that repository), and the close goes on.
 - A cloud card this session proposed and nobody started: withdraw it, set its records `--state open` and land that; a card the owner is to start stays
   with its takes, and the closing message to the owner names it. (partner: forge/CLOUD.md, Before the start)
 
diff --git a/forge/tests/test_spend_share.py b/forge/tests/test_spend_share.py
index 0d78851e0..538038e00 100644
--- a/forge/tests/test_spend_share.py
+++ b/forge/tests/test_spend_share.py
@@ -24,13 +24,14 @@ VISIBLE = spend_share.visible  # before a test replaces it
 
 def git(where, *args):
     env = dict(os.environ, GIT_CONFIG_NOSYSTEM="1")
+    where = str(where).replace("file:///", "" if os.name == "nt" else "/")
     argv = ["git", "--git-dir=%s" % where, "-c", "user.name=t", "-c", "user.email=t@t"] + list(args)
     return subprocess.run(argv, env=env, check=True, capture_output=True, text=True).stdout.strip()
 
 
 def bare(at):
     subprocess.run(["git", "init", "-q", "--bare", str(at)], check=True)
-    return at.as_posix()
+    return "file:///" + at.as_posix().lstrip("/")  # git knows no remote whose name begins with "/"
 
 
 def held(url):
@@ -64,7 +65,7 @@ def joins(tmp_path, monkeypatch, name, url, device=None, tokens=5):
 
 @pytest.fixture
 def world(tmp_path, monkeypatch):
-    """(root, address of an empty bare repository); a path stands for the https address, and it is taken for private."""
+    """(root, address of an empty bare repository); a file address stands for the https one, and it is taken for private."""
     monkeypatch.setattr(spend_share, "ADDRESS", r"(.+)")
     monkeypatch.setattr(spend_share, "PAUSE", (0, 0))
     monkeypatch.setattr(spend_share, "visible", lambda url, *a: ("private", ""))
diff --git a/forge/tests/test_start_tools.py b/forge/tests/test_start_tools.py
index 3f3e8221e..df96eedf0 100644
--- a/forge/tests/test_start_tools.py
+++ b/forge/tests/test_start_tools.py
@@ -670,10 +670,11 @@ def test_archive_note(tmp_path, monkeypatch, tool, dot_git, want):
     assert sst.tool_note(str(tmp_path), tool, want.partition(":")[0]) == want
 
 
-@pytest.mark.parametrize("argv,want", [([], "archive: told\nspend: told"), (["--root", "made-up"], "")])
-def test_archive_started_only_without_root(monkeypatch, argv, want):
+@pytest.mark.parametrize("argv,quiet,want", [([], "", "archive: archive\nspend: spend_share"), ([], "archive", "spend: spend_share"),
+                                             (["--root", "made-up"], "", "")])
+def test_archive_started_only_without_root(monkeypatch, argv, quiet, want):
     seen = []
-    monkeypatch.setattr(sst, "tool_note", lambda root, tool, label: label + ": told")
+    monkeypatch.setattr(sst, "tool_note", lambda root, tool, label: "" if tool == quiet else "%s: %s" % (label, tool))
     monkeypatch.setattr(sst, "body", lambda value, note, root, limits_note, arch: seen.append(arch))
     monkeypatch.setattr(sst.HIO, "guard", lambda call, *a: call({}, ""))
     monkeypatch.setattr(sst, "T0", None)  # L-662XHI: run() sets it; restored for the tests after this one
````
