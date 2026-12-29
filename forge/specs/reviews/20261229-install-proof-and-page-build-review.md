# Code review: the proof of the install and update, and their page (t-11491ZSB)

Reviewed: a73ec7bc3 against origin/main 10c0b9e9d, on Windows, in scratch clones and scratch projects; the worktree is untouched. **The branch has no pull request**: no ratchet and no `release-tree*` row has run on it, and the spec's N6 asks for those three green before the merge.

the page install.md: blocker -- 1, 2, 5, 6; the commands themselves run as typed
the first page and README: fit_with_fixes -- 7
the proof: blocker -- 3; the planted update is real and the rows judge it
the 18 rule-reworded lines: blocker -- 4: 2 true, 5 moved, 11 cut
tests: fit_with_fixes -- all three mutants survived; rows in the patch
failure_class: capability (1, 2, 3, 5, 6, 7), spec (4: N6 replaces lines of a page the rule-cut check counts and names no word for it)
class completeness: axis 1 walked: README.md, docs/README.md, CHANGELOG.md, install.md, the DOOR of project.py, the printed lines of install.py and start_project.py. The sentence of 5 stands in three places: two are in the patch, the third is N2

## Findings

1. **High, blocks. `forge/docs/install.md:24`: a caution was lost.** The old first page said: leave out a line that hides `logs/`, the forge keeps its journal there. No page says it now, and the plan is silent. Run: a project with `logs/` in its `.gitignore`; after the install `git add logs/journal/zz.jsonl` answers "ignored by one of your .gitignore files". So the record of tasks and accepts never reaches a commit, unseen. Patch: the sentence with its door, `!/logs/` below the line; run, the journal is seen and the forge's own ignores hold.
2. **High, blocks. `install.md:38`: the undo fails on the page's first example.** In `git init -b main my-project`, before a commit, `git stash push --include-untracked` ends with `You do not have the initial commit yet`, exit 128. Commit and `git revert HEAD` works in an empty repository and in one with files (diff to the start: none). Patch: that one road; the stash goes.
3. **High, blocks. `forge_build.py:473` `updated`: the proof is green when the update brings nothing to the page.** I gave the real installer one fault: a page both sides changed keeps the project's text whole. The commit held a new manifest and kept text, and no line of the release. `quick-a` exits 0 and says `by the release: 0 lines`. That is U2, the promise the update exists for. Only the five-line unit test sees it. Patch: `planted` also returns the page as `--keep-mine` must leave it, and `updated` compares. On the real pages: equal with the honest installer, different with the faulty one.
4. **High, blocks: the owner's word. The commit message.** See the table. Most pairs say the opposite of a rewording: "copy the files into that folder" became "get this repository into a folder outside your project". The check passes because it asks only that the new gist exists. The cuts are right, the lines are not. The commit is not pushed, so the message can be amended.
5. **Medium, fix before merge. `install.md:56`: two of three answers to a stop cannot work.** "The release's, yours or a third. Commit and run again." Run: yours, exit 1, 1 waits; a third, exit 1, 1 waits; the release's, exit 0. Patch: the release's line, run again; anything else, `--keep-mine`. The CHANGELOG has the same half-truth; patched.
6. **Medium, fix before merge. `install.md:73-80`: the ceiling.** "Before the first pull request" is too late for who commits the install to `main` and pushes. Run: the install committed, then the ceiling in the next commit: exit 1, `needs ratchet-raise`. The same after an update that pushes a file over. Patch: before the first push; any later raise, after an update too.
   Also patched here: hooks call `python`, so a machine with `python3` alone installs nothing (line 5); `--part` goes to both commands, else the code is refused; without `--origin` the command prints what to write.
7. **Low, fix before merge. `docs/README.md:163`.** "A copy made by hand has no manifest": false for a copy of a release, which holds `forge/manifest.json` and the secret table. The paragraph also offers a second first command. Patch: the link alone. The first page links install.md twice; one goes.
8. **Medium, fix before merge. `test_forge_build.py:430`.** The assertion "a refused build runs no step" was narrowed to `--without`, since `planted` now refuses late: with the tests on, after the whole suite. Patch: plant right after the build; the old assertion is back.

Faults met in install.py, outside this node's owns. Proposed: one node, builder, the Lead gives the id.
- N1. `place_faults` asks git about ignored paths only for the files it writes, so `logs/` is not named. Smallest fix: ask for `logs/journal/x.jsonl` too.
- N2. The stop's closing line gives the advice of finding 5.

## The 18 lines (edge 7)

| Old line | It is |
| --- | --- |
| "says what is left to do, and overwrites nothing"; "What you had in .claude and .codex under names ..." | rewording, true: 2 |
| the pip line; `git init -b main`; "pages, its empty records and a CI workflow"; "With --origin URL" | moved to install.md: 4 |
| "Leave out a line that hides" + "logs/: the forge keeps its journal there." | lost, one rule in two fragments; the second counts as moved with the patch, the first as cut |
| your own CLAUDE.md ...; first move them out; copy the files; `.gitignore).`; leave out this page; the folder .git; bring back; under `# project lines`; your rules go into ROLES.md; add your own lines to settings.json | cut, the command does it: 10 |

`forge/project/*.md` is in the set by W-887ZSB. The page is read by people, not by a role, so whether W-188 reaches it is the owner's to say. The way through is one question to her: may the hand-copy steps leave the release's front page, now that a command does them? Then in the message every line but the two true ones becomes `rule-cut: "<old gist>" -- W-<her word>`. The form was tried in scratch with a stand-in word: 18 of 18 covered. No record found covers it.

## Edges

1 blocker -- 1, 2, 5, 6. Run as typed and true: both installs, own lines, hook, `ci.yml`, the wrong code, revert, update, a deleted file, an edited tool, a part, a release cloned with `autocrlf=true`
2 fit_with_fixes -- 7; lost: 1
3 blocker -- 3. Not planted, held by test_install.py and test_install_joins.py: a first meeting with own files, a hook file both changed, a file that comes or goes
4 fit -- a red step, no plan code, an entry that comes or goes: rows. No optional part: by reading, `parts` is empty; `release-tree-core` must show it
5 fit -- today 2 lines and the ceiling are judged as the release's. The lines are picked by position; if a later pick is no cut for the check, only that part of the proof weakens, never a false red
6 fit -- one run each, alone: 28.5 s before, 41.0 s after. The 12.5 s: five installer runs about 9, `git add` 2, the rest rows. The spec's 15 holds; the 105 s was the machine's load. Nothing worth cutting
7 blocker -- 4
8 fit -- no id and no Cyrillic in the four shipped pages; forge_build.py does not ship
9 fit -- no `forge-prove-*` left after my runs; a crash and a refusal have rows. If the removal itself fails during a crash, the folder is not named: Windows' temp cleanup, no fix
10 cut: the stash, four lines of README, the double link

## Q1 to Q12

Q1 blocker -- 1, 2, 3
Q2 fit_with_fixes -- exit 2 for a page or ceiling it cannot plant in is right, but late: 8
Q3 fit -- additive; no other node's file reordered
Q4 fit_with_fixes -- 5 in three places
Q5 fit_with_fixes -- 57 test lines for 138; the patch adds 12 net. No row to cut
Q6 DUPLICATION fit -- none found: grep `rendered(|copytree(|plan code: ` over forge/tools; the one manifest writer is reused
Q7 CODE QUALITY fit -- longest new function `planted`, about 40 lines, no deep nesting
Q8 fit -- LF as the repository keeps it
Q9 fit -- no ratchet row raised; the CI row `size` is not read, there is no run
Q10 fit -- U1 to U8; U2's witness is 3. VARIETY: an unknown entry list is red, not silent
Q11 fit -- code judges bytes and exits only
Q12 fit -- axis 1 above; nothing in `factory/`, so no universality, `otherwise:` or harness line is owed

similar: true. friction: true. The cost row said 495 nonblank lines, `grep -c` counts 497; patched to 504 with the patch in.

probe (runner, scratch clone; control: 14 passed, then 13 rows of `test_prove_names_the_red_step`)
- `base = update() or base` -> `update()`: survived; the update would be judged against nothing
- `[*START, *parts]` -> `[*START]`: survived; the proof would install the core alone
- `if len(waits) != 1 or wrote:` -> without `wrote`: survived; a stop that writes would pass

replacement texts: 1, 2, 3, 5, 6, 7, 8 re-read; not re-read: none. Code traced on: the real pages with an honest and a faulty installer, a missing page, a missing ceiling, no plan code, a crash. With the patch: 17 passed; lint, refs, project, product_docs green. `prove` itself was not run with the patch (two runs allowed, both used), and the three mutants were not run again: by reading, each now meets a printed value.

## Trail

- Read whole: the spec's sections 1 to 4, 6 to 14, the build report, the branch's diff, install.py, install_joins.py, docs/README.md, the built README.md. In part: forge_build.py (head, prove), test_forge_build.py (world, prove rows), rule_cuts.py (docstring).
- `forge_build.py prove --no-tests`: once on the branch (exit 0, 41.0 s), once on 10c0b9e9d (exit 0, 28.5 s).
- `rule_cuts.py --base origin/main`: `cuts: 18 fragments, 0 ids gone, 18 covered`.
- By hand: `forge_build.py build`; four installs written and one planned, updates from a planted next release, each with its exit read. `gh pr list --head w/t-11491ZSB`: `[]`.
- Not run: `prove` with the tests, any run on Linux, a live session after an install.

## Patch

`git apply` on a73ec7bc3. The front page's sentences that the two true pairs name are unchanged.

````diff
diff --git a/forge/CHANGELOG.md b/forge/CHANGELOG.md
index 7d13a705f..659dbf22c 100644
--- a/forge/CHANGELOG.md
+++ b/forge/CHANGELOG.md
@@ -6,7 +6,7 @@
 - One command, `install.py`, puts the forge into a git repository, empty or with files of your own. It prints a plan
   first and writes only with that plan's code; your own lines, keys and hooks stay.
 - The same command updates a project to a later release. Rule pages are updated line by line. A line that you and the
-  release both changed stops the run, and you answer by editing the page or with `--keep-mine`.
+  release both changed stops the run: you take the release's line, or keep yours with `--keep-mine`.
 - A project gets rules for a coordinating session and its workers, programs that keep the work list, your words and a journal as files beside the code, checks before a commit and before a push, and a board in the browser.
 - A project gets a table of secret patterns for the commit check, and a list of every file of the release with its digest.
 - An optional part, `api`: a session on another model, paid by an API key.
diff --git a/forge/docs/README.md b/forge/docs/README.md
index f6f19fc80..abac2c00b 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -160,8 +160,4 @@ one version of Codex, the one it was tried on, and refuses any other. A copy tha
 - Stop a builder from writing outside its task's files at the moment of writing. Acceptance of the task's branch prints such files.
 - Run every job before a push: the check there leaves out some, the test job among them.
 
-To put the forge into a repository of yours, and to update it there: [install and update](install.md). The install
-writes your project's data file, its pages, its empty records and a CI workflow for GitHub by running
-`start_project.py`; you can also run that yourself where the forge's files already stand. A copy made by hand has no
-manifest: bring its `forge/secret-patterns.yaml`, the table of secret patterns, before the first commit, or the commit
-hook refuses.
+To put the forge into a repository of yours, and to update it there: [install and update](install.md).
diff --git a/forge/docs/install.md b/forge/docs/install.md
index 688d1a1ea..b8a4c7f9a 100644
--- a/forge/docs/install.md
+++ b/forge/docs/install.md
@@ -2,9 +2,9 @@
 
 One command puts the forge into a git repository, and updates it later. Without `--write` it only prints a plan.
 
-**You need** git with your name and email set, Python 3.12, Claude Code or Codex, and the release in a folder outside
-your project. Below it is `forge-release` and your project is `my-project`, side by side. Run the commands from the
-folder that holds both.
+**You need** git with your name and email set, Python 3.12 that starts as `python` (the forge's hooks call it so),
+Claude Code or Codex, and the release in a folder outside your project. Below it is `forge-release` and your project is
+`my-project`, side by side. Run the commands from the folder that holds both.
 
 ## Install
 
@@ -19,11 +19,13 @@ The first command prints the plan. It ends with `plan code:`. The second writes
 anything changed in between, nothing is written and you get a new plan.
 
 `--session` is one word of Latin letters, digits, `-` and `_`. `--chat-language` is the agents' language with you.
-`--origin URL` writes `forge/remote.json`, which the check before a push needs; else you write it yourself.
+`--origin URL` writes `forge/remote.json`, which the check before a push needs; else the command says what to write.
 
 **Your own files stay.** `CLAUDE.md` and `AGENTS.md` keep your text, with the forge's rules below. Your `.gitignore`
-lines and your keys and hooks in `.claude/settings.json` stay. Your `ci.yml` stays; the forge's workflow is then
-`forge-ci.yml` beside it. If yours has a job `all-green`, rename it: GitHub cannot tell two checks of one name apart.
+lines and your keys and hooks in `.claude/settings.json` stay. If a line of your `.gitignore` hides `logs/`, take it
+out or put `!/logs/` below it: the forge's journal is there and belongs in your commits. Your `ci.yml` stays; the
+forge's workflow is then `forge-ci.yml` beside it. If yours has a job `all-green`, rename it: GitHub cannot tell two
+checks of one name apart.
 If you have hooks in `.git/hooks`, the plan says how to call the forge's from them.
 
 ## After the write
@@ -35,8 +37,7 @@ If you have hooks in `.git/hooks`, the plan says how to call the forge's from th
 4. Before the first push, in `my-project`: `python -m pip install -r forge/ci-requirements.txt`.
 5. On GitHub, make the check `all-green` required for `main`. Until then a red run stops no merge.
 
-**Undo:** commit, then `git revert HEAD`. Before the commit, `git stash push --include-untracked` puts it all aside,
-your other uncommitted files too (`git stash pop` brings it back). A write that stops half way prints its undo.
+**Undo:** commit, then `git revert HEAD`. A write that stops half way prints its undo.
 
 ## Update
 
@@ -53,10 +54,9 @@ release's changes come in. The hook files are joined by key and hook.
 **A stop.** A line that you changed and the release changed too stops the run. It exits with 1, writes nothing, and
 prints the page, the line and three texts: yours, the delivered one, the release's. Answer in one of two ways.
 
-- Put the text you want into that line of your page: the release's, yours or a third. Commit and run again. If it
-  still waits, use the other way.
-- Keep your line: add `--keep-mine`. The plan shows what does not come and gives a code; write with
-  `--keep-mine --write CODE`.
+- Take the release's line: put it into your page, commit and run again. If it still waits, use the other way.
+- Keep your line, or a new text that you put there and committed: add `--keep-mine`. The plan shows what does not come
+  and gives a code; write with `--keep-mine --write CODE`.
 
 ## What stays yours
 
@@ -66,15 +66,15 @@ prints the page, the line and three texts: yours, the delivered one, the release
 - `forge/delivered/` holds each rule page as delivered, `forge/manifest.json` lists the release's files. Edit neither.
 
 **Parts.** A plain install brings the core, and the plan names the parts left out. To add one, at the install or
-later, add `--part ID` to the command, for example `--part api`.
+later, add `--part ID` to both commands, for example `--part api`.
 
 ## The size of the rules
 
 The forge limits how long the rule files may be. If your rules push one over, the plan says so, for example
-`rules_worker: 65138 of 50000`. Before the first pull request, put your limit into `forge/project/budgets.json`:
+`rules_worker: 65138 of 50000`. Before the first push, put your limit into `forge/project/budgets.json`:
 
 ```json
 {"ceilings": {"rules_worker": 70000}}
 ```
 
-A later raise of that number needs a line in the commit message that names your recorded word; the check prints it.
+Any later raise, after an update too, needs a commit line that names your recorded word; the check prints it.
diff --git a/forge/project/first-page.md b/forge/project/first-page.md
index 298508a3f..e0bff72a5 100644
--- a/forge/project/first-page.md
+++ b/forge/project/first-page.md
@@ -29,6 +29,5 @@ Everything is the core but for two parts, which a release may leave out; you add
 ## Read further
 
 - [What changed](forge/CHANGELOG.md)
-- [Install and update](forge/docs/install.md)
 - [How the forge works](forge/docs/README.md)
 - [License](LICENSE)
diff --git a/forge/project/mechanisms.json b/forge/project/mechanisms.json
index 7bb5a1538..4eeae14c9 100644
--- a/forge/project/mechanisms.json
+++ b/forge/project/mechanisms.json
@@ -85,6 +85,6 @@
 {"id": "forge/tools/tlc.py", "protects": "a TLC run uses the pinned release of tla2tools.jar and nothing else (its SHA-256 is checked before java starts); every main run ends clean with its listed actions fired, and every control ends in the violation of the one invariant its row names.", "origin": "none -- prediction: a jar downloaded with no pin would run unreviewed code in CI; record L-677NVY.", "cost": "136 nonblank lines (read: grep -c . forge/tools/tlc.py); one java process per row of runs.json, 25 s for the whole command on 4 cores (record L-677NVY).", "pays": "CI time.", "detector": "forge/tests/test_tlc.py in the CI tests job; a hash mismatch, a failed download, a missing java or a malformed list is exit 2, a run that ends otherwise is exit 1: both are a red tlc job.", "skip": "only the `tlc` row of forge/project/ci-jobs.json calls it; with no java it says it cannot judge and never passes."},
 {"id": "forge/tools/replay.py", "protects": "a claim of the writers model is checked against the real dispatch.py, journal.py, worklist.py and git, and a counterexample of TLC can be replayed on them by one command, judged from exit codes and raw files (record L-677NVY).", "origin": "review t-11119NVY: its E1 is invisible when read through journal.py::states, and its finding 12 names three concurrent tests that pass with the lock gone.", "cost": "841 nonblank lines (read: grep -c . forge/tools/replay.py); a trace not judged under parallel load is replayed alone once; forge/tests/test_writers_model.py, which replays the traces, each in temporary clones, took 6.7 to 7.5 s in three runs on 4 cores in the cloud session (record L-677NVY), and 64 to 66 s in two runs on the owner's Windows computer (the builder's hand-back of t-11184YTF, 27.12.2026); the CI tests job prints no time per file.", "pays": "CI time; whoever renames a wrapped function (journal.py::judge, ::append_bytes, ::take_lock, ::tag_of, worklist.py::now_ts, ::save) or changes an exit code of the three tools.", "detector": "forge/tests/test_writers_model.py::test_a_missing_protection_shows replays traces with the lock or the tag taken out and demands red, so a replayer that sees nothing is red.", "skip": "the CI tests job replays every trace of the folder; by hand on a red tlc job, on discipline: no code asks for it, no detector."},
 {"id": "forge/models/writers/joint.json", "protects": "every action, invariant and control of the writers model names the code it abstracts and the test that drives it, so a renamed or removed function, test, invariant or trace is seen.", "origin": "none -- prediction: a proof about a model alone says nothing about the code (record L-677NVY).", "cost": "60 lines of data, read by one test and by replay.py --joint.", "pays": "whoever renames a function of the protocol or changes the model edits its row; dispatch.py context lists the file as a reader of the three tools.", "detector": "forge/tests/test_writers_model.py::test_joint_file in the CI tests job; none for a row whose names exist and whose meaning is wrong: the code critic reads it.", "skip": "the CI tests job runs the test on every pull request and every push to main."},
-{"id": "forge/tools/forge_build.py", "protects": "a release holds what one commit holds, each file with digest and part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "495 nonblank lines; `prove` without tests about 105 s on Windows", "pays": "the Lead, per release", "detector": "`test_forge_build.py`; CI `release-tree`", "skip": "a folder copied by hand: no manifest, no update"},
+{"id": "forge/tools/forge_build.py", "protects": "a release holds what one commit holds, each file with digest and part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "504 nonblank lines; `prove --no-tests` 41 s on Windows alone, 105 s beside other work", "pays": "the Lead, per release", "detector": "`test_forge_build.py`; CI `release-tree`", "skip": "a folder copied by hand: no manifest, no update"},
 {"id": "forge/forge-build.json", "protects": "what a release adds, cuts and calls a part", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "20 lines", "pays": "who adds a part", "detector": "the build refuses a broken row", "skip": "no"}
 ]}
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index baa4cc873..e13c55da6 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -371,11 +371,16 @@ else:
 INSTALL = """import shutil, sys
 from pathlib import Path
 release = Path(sys.argv[0]).parents[2]
+page, joins = Path(sys.argv[1], "forge/COORDINATOR.md"), "--keep-mine" in sys.argv and not (release / "forge/tools/lazy").exists()
+mine = page.read_bytes() if "--session" not in sys.argv else b""
 if "--session" not in sys.argv and "--keep-mine" not in sys.argv and not (release / "forge/tools/calm").exists():
+    (release / "forge/tools/messy").exists() and page.write_bytes(b"half")
     sys.exit(print("waits: a line") or 1)
 if "--write" not in sys.argv:
     sys.exit(print("no code" if (release / "forge/tools/mute").exists() else "plan code: 1"))
 shutil.copytree(release, sys.argv[1], dirs_exist_ok=True)
+if joins:
+    page.write_bytes(mine.replace(b"three", b"three (the next version)").replace(b"- four\\n", b""))
 if "--keep-mine" in sys.argv and (release / "forge/tools/later").exists():
     shutil.copy(release / "forge/tools/later", Path(sys.argv[1], "forge/tools/entries"))
 """
@@ -401,6 +406,8 @@ PROVED = {
     # edges 2, 3, 4 and 7 of dispatch t-11491ZSB, and section 10 of the phase 3 spec (the matrix read at each commit)
     "no plan code": (["--no-tests"], [], {"mute": "x"}, 1, ["red install.py, the install: no plan code", "red install.py, the update: no plan code"]),
     "no stop": (["--no-tests"], [], {"calm": "x"}, 1, ["red the stop: one line waits and nothing is written: 0 wait"]),
+    "a stop that writes": (["--no-tests"], [], {"messy": "x"}, 1, ["red the stop: one line waits and nothing is written: 1 wait, git status:  M forge/COORDINATOR.md"]),
+    "the release's lines do not come": (["--no-tests"], [], {"lazy": "x"}, 1, ["red the page after the update: forge/COORDINATOR.md does not hold"]),
     "an entry comes and one goes": (["--no-tests"], [], {"later": "fresh suite"}, 0,
                                     ["the matrix of the update adds: fresh; no longer has: quick\n", "ok fresh, second commit: ", "prove: green"]),
     "no page to change": (["--no-tests"], [], {"COORDINATOR.md": "- one\n"}, 2, ["cannot build here: forge/COORDINATOR.md has fewer than four"]),
@@ -427,10 +434,11 @@ def test_prove_names_the_red_step(home, tmp_path, capsys, monkeypatch, args, che
     said = "".join(capsys.readouterr())
     assert got == code and all(text in said for text in holds) and "line 9\n" not in said and "the next step" not in said, said
     assert "suite, second commit" not in said and ("ok suite," in said) == (code == 0 and not args), said
-    assert ("git init" not in said) == (args[:1] == ["--without"]) and os.listdir(tmp_path / "scratch") == []  # a refused build runs no step
+    assert (code == 2) == ("git init" not in said) and os.listdir(tmp_path / "scratch") == []  # a refused build runs no step
 
 
 def test_prove_removes_the_folder_after_a_crash(home, tmp_path, monkeypatch):  # expected from: edge 4 of the dispatch
+    commit(home, STUBS)
     monkeypatch.setattr("tempfile.tempdir", str(tmp_path))
     monkeypatch.setattr(forge_build, "fault_of", lambda *a: (_ for _ in ()).throw(KeyboardInterrupt()))
     with pytest.raises(KeyboardInterrupt):
@@ -438,11 +446,15 @@ def test_prove_removes_the_folder_after_a_crash(home, tmp_path, monkeypatch):  #
     assert os.listdir(tmp_path) == ["home"]
 
 
-SEES = """import json, sys
+SEES = """import json, subprocess, sys
 if __name__ == "__main__":  # the rest of the module stays the real ci.py: the tools import its names
     read = lambda path: open(path, encoding="utf-8").read()
-    print(json.dumps({"include": [{"id": "quick"}]}) if "matrix" in sys.argv else "sees %s %s %s" % (
-        json.loads(read("forge/manifest.json"))["version"], read("forge/COORDINATOR.md").splitlines(),
+    if "matrix" in sys.argv:
+        sys.exit(print(json.dumps({"include": [{"id": "quick"}]})))
+    old = subprocess.run(["git", "show", sys.argv[sys.argv.index("--base") + 1] + ":forge/COORDINATOR.md"], capture_output=True, text=True).stdout
+    doc = json.loads(read("forge/manifest.json"))
+    print("base %s, sees %s %s %s %s" % (
+        old.splitlines()[-1:], doc["version"], [part["id"] for part in doc["parts"]], read("forge/COORDINATOR.md").splitlines(),
         json.loads(read("forge/budgets.json"))["rows"]["r"]["ceiling"]))
     sys.exit(0)
 """
@@ -458,7 +470,7 @@ def test_prove_second_commit_is_a_real_update(home, capsys, monkeypatch):
     monkeypatch.setattr(forge_build, "CHECKS", ())
     got = forge_build.main(["prove", "--no-tests"], root=home)
     said = "".join(capsys.readouterr())
-    before = "sees 1.0.0-alpha.1 ['- one', '- two', '- three', '- four', '- five'] 9000"
-    after = ("sees 1.0.1 ['- one', '- two (ours)', '- three (the next version)', '- five', %r] 10000"
-             % forge_build.OWN_LINE.decode())
+    before = "base [], sees 1.0.0-alpha.1 ['bread'] ['- one', '- two', '- three', '- four', '- five'] 9000"
+    after = ("base [%r], sees 1.0.1 ['bread'] ['- one', '- two (ours)', '- three (the next version)', '- five', %r] 10000"
+             % ((forge_build.OWN_LINE.decode(),) * 2))
     assert got == 0 and "ok quick, first commit: " + before in said and "ok quick, second commit: " + after in said, said
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index e2cb8cb49..bd37da095 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -439,7 +439,8 @@ def raised_ceiling(raw):
 
 def planted(release, copy):
     """Copy the release into `copy` as its next version: a raised version, a rule dropped, a ceiling raised and lines of
-    PAGE changed. Returns the page as the project edits it first: one line that the release changes too, one line of its own."""
+    PAGE changed. Returns the page as the project edits it first, one line that the release changes too and one of its own,
+    and the page as --keep-mine must leave it."""
     doc = release_manifest.read((release / release_manifest.MANIFEST).read_bytes())
     page = (release / PAGE).read_bytes().split(b"\n")
     rules = [at for at, line in enumerate(page) if line.startswith(b"- ") and page.count(line) == 1]
@@ -452,6 +453,9 @@ def planted(release, copy):
     del theirs[goes]
     mine[both] += b" (ours)"
     mine.insert(len(mine) - 1, OWN_LINE)
+    wanted = list(theirs)
+    wanted[both] = mine[both]
+    wanted.insert(len(wanted) - 1, OWN_LINE)
     number = doc["version"].partition("-")[0].split(".")
     version = ".".join([*number[:2], str(int(number[2]) + 1)])
     log = (release / CHANGELOG).read_bytes()
@@ -467,14 +471,13 @@ def planted(release, copy):
     head = dict({key: value for key, value in doc.items() if key != "files"}, version=version,
                 digest=release_manifest.digest_of(rows))
     (copy / release_manifest.MANIFEST).write_bytes(release_manifest.rendered(head, rows))
-    return b"\n".join(mine)
+    return b"\n".join(mine), b"\n".join(wanted)
 
 
-def updated(release, folder, run, red):
+def updated(copy, pages, folder, run, red):
     """The project edits a page of the forge and commits, then takes the next version: a stop at the line both changed,
-    the answer --keep-mine, the commit. Returns the commit before the update, the base its CI rows are judged against."""
-    copy = folder.parent / "update"
-    mine = planted(release, copy)
+    the answer --keep-mine, the commit. `pages`: what planted() returned. Returns the commit before the update, the base its CI rows are judged against."""
+    mine, wanted = pages
     (folder / PAGE).parent.mkdir(parents=True, exist_ok=True)  # an install that failed left none
     (folder / PAGE).write_bytes(mine)
     committed("our own lines", "our own lines", run)
@@ -486,6 +489,8 @@ def updated(release, folder, run, red):
         failed("the stop", "one line waits and nothing is written: %d wait, git status: %s"
                % (len(waits), " ".join(wrote) or "clean"), red)
     installed(copy, folder, ["--keep-mine"], "the update", run, red)
+    if (folder / PAGE).read_bytes() != wanted:
+        failed("the page after the update", "%s does not hold the project's lines and the release's" % PAGE, red)
     committed("the update", "second commit", run)
     return base[-1] if base else ""
 
@@ -533,13 +538,15 @@ def prove(root, without=(), tests=True):
     with tempfile.TemporaryDirectory(prefix="forge-prove-", ignore_cleanup_errors=True) as scratch:  # it lifts read-only
         release, folder, log = Path(scratch, "release"), Path(scratch, "project"), Path(scratch, "step.log")
         build(root, release, without, publishing=False)
+        copy = Path(scratch, "update")
+        pages = planted(release, copy)  # a release it cannot plant in is refused before a step runs
         folder.mkdir()
         if not tests:
             print("tests not run: --no-tests leaves out the CI entry %s, the tests and crap" % SUITE, flush=True)
         run = functools.partial(step, folder=folder, env=env, log=log, red=red)
         hosted = functools.partial(step, folder=folder, env=dict(env, GITHUB_ACTIONS="true"), log=log, red=red)  # a row not judged is red, and a fed row is fed
         first_commit(release, folder, run, red)
-        ci_rows(hosted, tests, red, lambda: updated(release, folder, run, red))
+        ci_rows(hosted, tests, red, lambda: updated(copy, pages, folder, run, red))
     if os.path.lexists(scratch):
         print("left on disk, remove it by hand: %s" % scratch)
     print("prove: red: %s" % ", ".join(red) if red else "prove: green")
````
