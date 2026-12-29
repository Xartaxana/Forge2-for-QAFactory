# Review: the project page, the move page and their code (t-11519ZSB)

Judged: `1c9c1fda0..969e87136`, branch w/t-11515ZSB. The branch moved to `2b6db4f81` during the review (one test line); that commit was read, not judged.

## Verdict lines

- forge/docs/move-from-old-kit.md: blocker -- step 1 can end with the person's work on the branch that the way back deletes (F1); the way back is refused to the agent that the page tells to do it (F2)
- forge/hooks/session_start.py: blocker -- it says `no such folder` of a folder that is there, and tells the person to take the setting out (F3)
- forge/tools/rule_cuts.py: fit_with_fixes -- a base that lost the table frees every cut (F5)
- forge/tools/dispatch.py: fit_with_fixes -- rules under a second heading in another case are still lost unseen (F6)
- forge/tools/install.py: fit_with_fixes -- the refusal has no answer for a person's own file of that name (F7)
- forge/tools/install_joins.py: fit -- right in 8 cases: 2 scopes by 4 values (relative, absolute with a space, `~`, null device)
- forge/docs/project.md: fit_with_fixes -- two key rows wider or narrower than the code (F8)
- forge/docs/install.md, checks.md, README.md, CHANGELOG.md, forge/project/first-page.md: fit
- tests (Q5): fit_with_fixes -- one surviving mutant (F9); no duplicate row; 21 test lines added to 31 of code
- failure_class: capability (F1, F2, F3)

Blocking: 3 (F1, F2, F3). Every fix below is a ready patch.

## Findings

**F1. Step 1, "Commit your work" comes before the kit's hooks are off. Blocks.** Surface: order of steps.
Scratch project at v0.5.0, `core.hooksPath .githooks`, an edited `DECISIONS.md` and a new file: `git commit` exits 1, the kit's hook refuses. The page's block then switches the branch and unsets the hooks, so the same work is committed on `move-to-forge`; "The way back" ends with `git branch -D move-to-forge`, which drops it. Patch P1: hooks off, commit on the main branch, then switch.

**F2. The way back, and the return after the merge, are refused to the agent. Blocks (edge 2).** Line 6 gives the agent every step without **You**. After step 5 the forge's hook is live. Its answer to the page's command, in the moved project:
`foreign_write: refused "git switch main" in the main checkout, rule (b): the main checkout stays on main` (exit 2). Step 6 also never says that the main checkout still stands on the move branch. P1 gives both to **You**, in a terminal. The page also names `main` for a project whose branch is `master` (`fatal: invalid reference: main`); P1 says what to read there.

**F3. The start line calls an existing folder gone. Blocks.** forge/hooks/session_start.py, `git_hooks_text`. `core.hooksPath` = `~/myhooks`, the folder exists, git runs it. Output: `hooksPath wrong: ~/myhooks (no such folder; door: git config --unset core.hooksPath, then a new session)`. Who obeys loses their own hooks. The installer's line reads the same setting with `--type=path` and is right. Second defect of the same line: for a value set with `--global` the printed command exits 5 and changes nothing. Patch P2.

**F4. Files committed with Windows line ends: step 2 names a wrong version. Fix before merge (edge 3).** v0.7.0 with CRLF in the commits: every count is 0, and the last line is `0 refs/kit/v0.9.0-fixes`. Even against the right version step 4 then lists 108 files as "changed by you" (3 really differ). P1 adds a check and a conversion of the files at kit paths; after it the last line is `105 refs/kit/v0.7.0` and 3 files are listed.

**F4b. The fetch is all or nothing. Fix before merge.** Where `<address>` is a copy without the two fixes: `not our ref 89ce7a60...`, exit 128, 0 refs fetched, so step 2 prints nothing. P1 makes it two fetches and says when to go on without.

**F5. A lost table frees every cut. Fix before merge (edge 5).** forge/tools/rule_cuts.py, `run`. Commit 1 deletes `forge/rule-cuts.json` (red at that push: `absent at HEAD`, exit 2). Commit 2 puts it back and removes 30 lines of `CLAUDE.md`. Against commit 1: `born: ... cuts not judged`, exit 0. A line is printed, but the check is green. P3 calls a base "no forge" only when it lacks this program too: the same range gives 48 fragments and is red, the real move still says `cuts not judged`.

**F6. A second heading in another case is lost unseen. Fix before merge (edge 7).** forge/tools/dispatch.py, `role_lines`. `## builder` with a line and `## Builder` with a line: only the first is printed and nothing names the second, though project.md promises the message. The other way round, `## Builder` inside a code block is named as a lost heading. P4 mends both.

**F7. No answer for a file of the person's own. Fix before merge (edge 4).** forge/tools/install.py, `refused_files`. A project with its own `tools/journal_validator.py` and no kit is refused and sent to a page that does not fit it. The check runs only while there is no manifest, so the answer is short: take the file out for the install, then put it back. Run: installed, file back, the next plan says `the same version, nothing changed`. P5 says it.

**F8. project.md, two rows. Fix before merge.** (a) `protected_roots`: "no agent writes to". With the key set, Write, Edit, `echo >` and `cp` are refused (exit 2); `python -c "open(...,'w')"` passes (exit 0). A wrong value (a relative path) protects nothing: `foreign_write not checked`, exit 0; the page does not say so. (b) `journal_tokens`: `false` still leaves the context in use in a warning or a cut (`KEYS`; journal.md says the same). P6.

**F9. A surviving mutant. Fix before merge.** In `git_hooks_text`, dropping `main` from the two folders looked at passes all rows: no row has a folder that only the main checkout holds, seen from a linked worktree. The row is in P2.

Small points inside P1: the lists left in `.git/`, hooks in the untracked `.claude/settings.local.json`, and the folder from which install.md's commands run (the page says "every command from the top folder of the project").

## Seam and class notes

- class completeness: axis 1 walked (installer line, start line, checks.md, install.md on the same setting); neighbours walked: scope, `~`, space in the path, null device, linked worktree, CRLF, partly fetched kit, trunk of another name. The three other pages that speak of the hooks path stay true with the patches.
- DUPLICATION AND CONSISTENCY (Q6): the hooks path has two readers, `install_joins.hook_notes` and `session_start.git_hooks_text`; F3 is their drift. P2 aligns the reading and does not join them: the start hook must also work on a git with no `--show-scope`.
- CODE QUALITY (Q7): none found: read every changed function; none over 60 lines or 3 levels by this diff.
- One road (Q12): fit. `OLD_KIT` is a data tuple of the installer's own refusal; `universality` is ok in the local run.
- Architecture (Q10): no invariant is named by the commits. VARIETY: F5 and F7 are the two unknown values met.
- factory node lines: n/a, nothing of factory/ is touched. Go: n/a, no Go code.
- docs lines (each commit has one): true, but for project.md on the heading (F6) and checks.md on the command for a global value (F3).
- friction: the builder's two dead stops are gone in my walk as well.
- CI at 969e87136, pull request 390: `all-green`, `release-tree`, `release-tree-core` red, one cause, `test_hook_folder[.githooks-global-...]` cannot write the global config there. `2b6db4f81` addresses it; no run of that commit was seen. The submitters' `no FAIL row` is a local run and does not cover these jobs.
- decision for the tier above: whether F7's refusal should look into the file instead of at its name.

## Spot-checks

- claims: project.md 31 in the builder's list, opened 15; move page 12, opened 10. Not opened by a run: the size ceiling, the second clone.
- both files of `OLD_KIT` stand in all 12 tags; `BEGIN` and `END` markers once in each tag's INSTALL.md; the ledger's words at v0.5.0 and v0.9.0.
- Walk, v0.6.0 in a folder with a space (own lines in the block, own hook, a hook of mine that runs a kit program, edited kit files, untracked note, `.env`): count `69 refs/kit/v0.6.0` last; both own lines seen in the block diff; untracked files kept; install 184 of 184; start line `hooksPath set`; `rule-cuts` ok.
- project.md run: rule-cut example word for word; broken JSON refused at commit; wrong value a warning; start line `project data:`; `[]` and `null` rows; docs_data `null`: `not judged, nothing written`.
- not judged: `board_areas` on a live board, a live agent session, Codex, macOS and Linux shells -- no run of mine; the push refusals -- my scratch remote did not match `forge/remote.json`; `product_design`, `results` -- rules for agents.
- replacement texts: P1, P6 re-read, P1's commands walked on a CRLF project at v0.5.0 on `master` with uncommitted work: commit rc 0, 97 files found and converted, `93 refs/kit/v0.5.0`, way back leaves the work on `master`. Its wording on the branch's name was changed after that walk and re-read. P2 to P5: run on the inputs of their findings, old good results unchanged. Not re-read: none.

## Trail

- probe (control: 34 passed on the four rows, clone at 969e87136, clean tree):
  - install_joins.py, `if not os.path.isdir(...)` -> `if False`: `outcome: killed`
  - rule_cuts.py, `if old is None` -> `if False`: `outcome: killed`
  - session_start.py, `(top.strip(), main)` -> `(top.strip(),)`: `outcome: survived` (F9)
- with the patches: hooks, dispatch, rule-cuts and old-kit rows `75 passed, 1 failed`; the failing row reads the order of git's arguments, so the order was changed; then the hooks rows `25 passed`. `ci.py --local --only ...` against 1c9c1fda0: lint, size, words, rule-cuts, refs, universality, ties ok; `blocks: 5 compared, 0 different`.
- read: forge/docs/project.md eab42f0dc1bccb43c6c450831e631c41fc43acfc
- read: forge/docs/move-from-old-kit.md fa037dbbd5912e1062c4f467b1c456c97ca4b2ef
- read: forge/docs/install.md 75e2f3fc7e0fcd7c113c962a7fe676c60880203a
- read: forge/docs/checks.md 2a5078041a1d07cc2a96ef4868876384fafe9b59
- read (the diff alone): README.md ff22aa1f2f70344203fbcdd0313a2a2d0d050c84, CHANGELOG.md 33c293f33b865efcf420a646d27d0c693c255afd, first-page.md 72ce2e891b1ddfac8858b6be33384b9ccea890db
- read: both build reports, roles.md, the changed functions and tests, the kit's INSTALL.md at v0.9.0 and part of v0.5.0

## Patches, against 969e87136, each applies alone

P1 (F1, F2, F4, F4b). The fence is longer because the page holds fences of its own.

````diff
diff --git a/forge/docs/move-from-old-kit.md b/forge/docs/move-from-old-kit.md
index fa037dbbd..b64442e51 100644
--- a/forge/docs/move-from-old-kit.md
+++ b/forge/docs/move-from-old-kit.md
@@ -9,25 +9,44 @@ project. It runs every command from the top folder of the project, in the main c
 
 ## 1. A branch, and the kit's git hooks off
 
-Commit your work. **You** close the other agent sessions of the project.
+**You** close the other agent sessions of the project. Turn the kit's commit checks off, so that they stop no commit
+from here on, and commit all your work on your main branch before you leave it. This page calls that branch `main`; put
+its own name there.
 
 ```sh
-git switch -c move-to-forge
 git config --unset core.hooksPath   # silent; where it was never set, only an exit code
-git fetch --no-tags <address> "+refs/tags/v*:refs/kit/v*" \
-  89ce7a60db62bcba52b3b459e68e81e3dc22c860:refs/kit/v0.9.0-fixes
+git status --short                  # commit what it names, then go on
+git switch -c move-to-forge
+git fetch --no-tags <address> "+refs/tags/v*:refs/kit/v*"
+git fetch --no-tags <address> 89ce7a60db62bcba52b3b459e68e81e3dc22c860:refs/kit/v0.9.0-fixes
 ```
 
-`<address>` is the repository you took the kit from; the second name is the kit's two fixes made after `v0.9.0`.
-The kit's commit checks are now off, so they do not stop the commits of the move.
+`<address>` is the repository you took the kit from. The second fetch brings the kit's two fixes made after `v0.9.0`;
+where it says `not our ref`, that repository does not have them: go on without.
 
-**The way back**, before the merge: commit what stands on the branch, then `git switch main` and
-`git config core.hooksPath .githooks`. `git branch -D move-to-forge` drops the whole move.
+**The way back**, before the merge: commit what stands on the branch. Then **You** run `git switch main` and
+`git config core.hooksPath .githooks` in your own terminal: once the forge is in, it refuses an agent the switch.
+`git branch -D move-to-forge` drops the whole move, and any other work committed on that branch.
 
 ## 2. The version
 
 `docs/ADOPTION_LEDGER.md`, where you kept it, names it at `Kit snapshot revision`. A copy taken after a tag may match
-a later one better, so count the files equal to yours and take the last line:
+a later one better, so you count the files equal to yours. A file committed with Windows line ends equals none, so look for
+such files first:
+
+```sh
+git ls-files --eol | grep -c -E '^i/(crlf|mixed)'
+```
+
+If this prints more than 0, give the files at the kit's paths plain line ends, and commit:
+
+```sh
+git for-each-ref --format='%(refname)' refs/kit | xargs -n1 git ls-tree -r --name-only | sort -u > .git/kit-paths.txt
+git ls-files | grep -x -F -f .git/kit-paths.txt | xargs sed -i 's/\r$//'
+git commit -q -a -m "Plain line ends in the files of the kit"
+```
+
+Then count, and take the last line:
 
 ```sh
 for t in $(git for-each-ref --format='%(refname)' refs/kit); do
@@ -43,7 +62,7 @@ a refusal of the agent's call.
 
 In `.claude/settings.json` take out every hook that the kit's file has, and an event left empty. Your own hooks and
 permissions stay: `git diff refs/kit/v0.9.0 HEAD -- .claude/settings.json` shows what is yours. **You** hear of a hook
-of yours that runs a kit program.
+of yours that runs a kit program, one in `.claude/settings.local.json` too, which git does not track.
 
 In `CLAUDE.md` the kit is the block from `<!-- BEGIN supervised-delegation policy` to
 `<!-- END supervised-delegation policy -->`. Find your own lines inside it:
@@ -96,7 +115,7 @@ Commit with `git add -u` and `git add old-kit-notes.md`. Files git does not trac
 
 ## 5. The forge
 
-Follow [Install](install.md): the plan, the write with its code, then "After the write".
+Follow [Install](install.md), from the folder it names: the plan, the write with its code, then "After the write".
 
 - A plan that says `the old kit is here` names what is left of it: `delegation.config.yaml` or
   `tools/journal_validator.py`, which every version has.
@@ -117,8 +136,10 @@ python -B forge/tools/ci.py --local
 
 ## 6. After the merge
 
-Every other clone of the project runs `git config --unset core.hooksPath` once, after it pulls. Drop the fetched kit:
+**You** run `git switch main` and `git pull` in your own terminal: the forge refuses an agent the switch. Every other
+clone of the project runs `git config --unset core.hooksPath` once, after it pulls. Drop the fetched kit and the lists:
 
 ```sh
 git for-each-ref --format='delete %(refname)' refs/kit | git update-ref --stdin
+rm -f .git/kit-*.txt .git/kit-page.md .git/block.md
 ```
````

P2 (F3, F9)

```diff
diff --git a/forge/hooks/session_start.py b/forge/hooks/session_start.py
index 49a55e4e7..6285ec4f5 100644
--- a/forge/hooks/session_start.py
+++ b/forge/hooks/session_start.py
@@ -250,7 +250,7 @@ def git_hooks_text(root):
     main, why = HIO.main_checkout(root, GIT_WAIT_S)  # t-2140: not dirname(common dir), wrong for --separate-git-dir
     if main is None:
         return "? (%s)" % why
-    val, why = git_out(main, "config", "--get", "core.hooksPath")
+    val, why = git_out(main, "config", "--get", "--type=path", "core.hooksPath")  # `~` opened, as git does
     if val is None:
         hp = "unset" if why == "git exit 1" else "? (%s)" % why
         if hp == "unset":
@@ -264,7 +264,7 @@ def git_hooks_text(root):
                 os.path.normcase(os.path.normpath(os.path.join(main, "forge", "hooks", "git")))
             hp = "ok" if same else "wrong: " + clip(val.strip())
             if not any(os.path.isdir(os.path.join(d, val.strip())) for d in (top.strip(), main)):  # an old kit's folder, taken out
-                hp += " (no such folder; door: git config --unset core.hooksPath, then a new session)"
+                hp += " (no such folder; door: git config --unset core.hooksPath, with --global where it is set there, then a new session)"
     folder = os.path.join(main, "forge", "hooks", "git")
     files = sorted(f for f in os.listdir(folder) if "." not in f and os.path.isfile(os.path.join(folder, f))) \
         if os.path.isdir(folder) else []
diff --git a/forge/tests/test_hooks.py b/forge/tests/test_hooks.py
index faaae30df..c500567d3 100644
--- a/forge/tests/test_hooks.py
+++ b/forge/tests/test_hooks.py
@@ -937,9 +937,10 @@ def test_session_start_hooks_line(tmp_path, settings, want):
 
 
 @pytest.mark.parametrize("path,want", [(None, "hooksPath set, "), ("forge/hooks/git", "hooksPath ok, "),
-                                       ("elsewhere", "hooksPath wrong: elsewhere (no such folder; door: git config --unset core.hooksPath, then a new session), "),
-                                       ("forge/hooks", "hooksPath wrong: forge/hooks, ")])
-def test_session_start_git_hooks(tmp_path, path, want):
+                                       ("elsewhere", "hooksPath wrong: elsewhere (no such folder; door: git config --unset core.hooksPath, with --global where it is set there, then a new session), "),
+                                       ("forge/hooks", "hooksPath wrong: forge/hooks, "), ("~", "hooksPath wrong: {home}, ")])
+def test_session_start_git_hooks(tmp_path, monkeypatch, path, want):
+    monkeypatch.setenv("HOME", tmp_path.as_posix())
     root = mkrepo(tmp_path)
     put(root + "/forge/hooks/git/pre-push", "#!/bin/sh\n")
     put(root + "/forge/hooks/git/pre-commit", "#!/bin/sh\n")  # untracked
@@ -948,7 +949,15 @@ def test_session_start_git_hooks(tmp_path, path, want):
     git(root, "update-index", "--chmod=+x", "forge/hooks/git/pre-push")
     if path:
         git(root, "config", "core.hooksPath", path)
-    assert sst.git_hooks_text(root) == want + "1 of 2 tracked executable (1 untracked)"
+    assert sst.git_hooks_text(root) == want.replace("{home}", sst.clip(tmp_path.as_posix())) + "1 of 2 tracked executable (1 untracked)"
+
+
+def test_a_hooks_folder_that_main_alone_has_is_not_gone(tmp_path):  # untracked in main, so no linked worktree holds it
+    root = mkrepo(tmp_path)
+    os.mkdir(root + "/own")
+    git(root, "config", "core.hooksPath", "own")
+    git(root, "worktree", "add", "-q", str(tmp_path / "side"))
+    assert sst.git_hooks_text(str(tmp_path / "side")).startswith("hooksPath wrong: own, ")
 
 
 # expected from: phase 3 spec, section 5, "The project's own git hooks": a hook in .git/hooks leaves the setting unset and is
```

P3 (F5)

```diff
diff --git a/forge/tests/test_rule_cuts.py b/forge/tests/test_rule_cuts.py
index 0d1c2f3b6..48fae466d 100644
--- a/forge/tests/test_rule_cuts.py
+++ b/forge/tests/test_rule_cuts.py
@@ -324,7 +324,8 @@ FORGED = dict(release("1.0.0", PAGE2, NOTE1, 0.6))
     ({}, {"forge/BOOT.md": NOTE2}, 1, ['cut "- Copper walrus', "!by the release"]),
     ({}, FORGED, 1, ['cut "- Lantern', "!by the release"]),  # page, kept text and digest edited, one version
     ({MF: None}, UP, 1, ['cut "- Lantern', 'cut "- Copper', "!by the release"]),
-    ({rc.REL: None}, {**UP, "CLAUDE.md": None}, 0, ["holds no forge/rule-cuts.json, cuts not judged", "!new:", "!raises"]),  # t-11515ZSB edge 1: a base with no forge; the deleted-page row is its other side
+    ({rc.REL: None}, {**UP, "CLAUDE.md": None}, 0, ["holds no forge, cuts not judged", "!new:", "!raises"]),  # t-11515ZSB edge 1: a base with no forge; the deleted-page row is its other side
+    ({rc.REL: None, "forge/tools/rule_cuts.py": "x"}, {**UP, "CLAUDE.md": None}, 1, ["new:", "!not judged"]),  # the table lost, the forge there
 ])
 def test_an_update(tmp_path, base, head, code, has):
     git = lambda *a: subprocess.run(["git", "-C", str(tmp_path), "-c", "user.name=t", "-c", "user.email=t@t", *a], check=True,
diff --git a/forge/tools/rule_cuts.py b/forge/tools/rule_cuts.py
index 7b5593dee..e358c5ba0 100644
--- a/forge/tools/rule_cuts.py
+++ b/forge/tools/rule_cuts.py
@@ -15,8 +15,8 @@ A gist holds `gist_min` words and covers every cut holding it (normal form, case
 cuts it equals; an id is one of the base set's carry ids and covers its gone id and every cut whose removed line holds it (a
 rule whose case stands in forge/rule-origins.md does not hold it: that cut is named by its gist). `paired:`, `reworded (by
 line):`, `to code (by line):` and `unused:` are evidence for the critic and the Lead, never a verdict. A config key changed
-against the base needs `ratchet-raise: rule-cuts.json <key> -- <W-n>`. A base with no forge/rule-cuts.json holds no forge:
-nothing is judged. In a range that brings a new release of the forge,
+against the base needs `ratchet-raise: rule-cuts.json <key> -- <W-n>`. A base with neither forge/rule-cuts.json nor
+this program holds no forge: nothing is judged. In a range that brings a new release of the forge,
 what the release itself cut or changed is not judged (brought, project.rows) and `by the release:` counts its cuts.
 """
 import collections
@@ -460,10 +460,11 @@ def run(argv):
         print("cuts not judged: no base")
         return 0
     old = ratchets.table(a.root, REL, base, lambda _: None, brought_to="HEAD")
-    if old is None:  # no forge at the base: every line of an old kit's rules would be a cut (the move off it: 1624 of them)
-        print("born: %s holds no %s, cuts not judged" % (base[:12], REL))
+    # no forge at the base: every line of an old kit's rules would be a cut (the move off it: 1624 of them)
+    if old is None and ratchets.git(a.root, "cat-file", "-e", "%s:forge/tools/rule_cuts.py" % base).returncode:
+        print("born: %s holds no forge, cuts not judged" % base[:12])
         return 0
-    keys = raised(old, cfg)
+    keys = raised(old, cfg) if old is not None else {}  # the forge is there, its table was lost: judged
     was = old.get("not_confirming") if isinstance(old, dict) else None
     listed = set(cfg["not_confirming"]) | set(was if CHECKS["not_confirming"](was) else ())  # B2: the push may empty it
     log = ratchets.text_of(ratchets.git(a.root, "log", "--no-show-signature", "--format=%B", "%s..HEAD" % base))
```

P4 (F6)

````diff
diff --git a/forge/tests/test_dispatch_checks.py b/forge/tests/test_dispatch_checks.py
index f4dcc2be6..7f33479c0 100644
--- a/forge/tests/test_dispatch_checks.py
+++ b/forge/tests/test_dispatch_checks.py
@@ -290,7 +290,9 @@ TWO = "\u044f" * 2996  # 5992 bytes: with `a` above it the printed section is 60
     ("builder", "## builder\n```\n## in a block\n", [PAGE % "builder", "  ```", OPEN]),
     ("builder", "## builder\na\n%sx\n" % TWO, [PAGE % "builder", "  a", "  %sx" % TWO]),
     ("builder", "## builder\na\n%sxx\n" % TWO, [PAGE % "builder", "  a", '  [cut: 1 more lines, read "## builder" in forge/project/ROLES.md]']),
+    ("builder", "```\n## Builder\n```\n", []),
     ("builder", "## Builder\nx\n", ['role rules: not printed: forge/project/ROLES.md: write "## Builder" as "## builder"']),
+    ("builder", "## builder\na\n## Builder\nx\n", [PAGE % "builder", "  a", 'role rules: not printed: forge/project/ROLES.md: write "## Builder" as "## builder"']),
     ("builder", b"\xff", ["role rules: not printed: forge/project/ROLES.md not text, not read"])])
 def test_role_section_follows_the_header(tpl, tmp_path, capsys, role, data, want):
     root = tmp_path / "page"
diff --git a/forge/tools/dispatch.py b/forge/tools/dispatch.py
index 23462e8a8..996d0c03b 100644
--- a/forge/tools/dispatch.py
+++ b/forge/tools/dispatch.py
@@ -885,13 +885,15 @@ def role_lines(root, role):
     heading that differs in case or spaces alone is named, or its rules would be lost unseen."""
     head = "## " + role
     body, why, _ = section(root, ROLE_PAGE, head)
+    if not os.path.exists(os.path.join(root, ROLE_PAGE)):
+        return []
+    text = read_text(root, ROLE_PAGE)[0]
+    rows = (text or "").splitlines()
+    fences = itertools.accumulate(bool(FENCE.match(x)) for x in rows)  # an odd count: the line stands in a code block, no heading
+    near = [x for x, n in zip(rows, fences) if n % 2 == 0 and x.rstrip() != head and x.casefold().split() == head.split()]
+    lost = ['role rules: not printed: %s: write "%s" as "%s"' % (ROLE_PAGE, near[0], head)] if near else []
     if not body:
-        if not os.path.exists(os.path.join(root, ROLE_PAGE)):
-            return []
-        text = read_text(root, ROLE_PAGE)[0]
-        near = [x for x in (text or "").splitlines() if x.rstrip() != head and x.casefold().split() == head.split()]
-        why = '%s: write "%s" as "%s"' % (ROLE_PAGE, near[0], head) if near else why
-        return ["role rules: not printed: " + why] if near or text is None else []
+        return lost or (["role rules: not printed: " + why] if text is None else [])
     kept = body[:sum(n <= ROLE_MAX for n in itertools.accumulate(len(x.encode()) + 1 for x in body))]
     out = ['role rules: %s, "%s" -- the project\'s own rules for this role, a part of the launch text' % (ROLE_PAGE, head)] + kept
     if len(kept) < len(body):
@@ -900,7 +902,7 @@ def role_lines(root, role):
         out.append("  (%s)" % why)
     if sum(bool(FENCE.match(x)) for x in kept) % 2:  # a `## ` line inside a code block ends a section
         out.append('  (a code block stands open here: read "%s" in %s)' % (head, ROLE_PAGE))
-    return out
+    return out + lost
 
 
 RESULT_SKILL = ".claude/skills/text-result/SKILL.md"
````

P5 (F7)

```diff
diff --git a/forge/tools/install.py b/forge/tools/install.py
index 8b906b235..e90eff6ed 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -361,7 +361,8 @@ def refused_files(release, rows, proj, wanted):
     kit = [path for path in OLD_KIT if os.path.lexists(os.path.join(proj.root, path))]
     if kit:
         found.append("the old kit is here: %s; door: take it out as forge/docs/move-from-old-kit.md of the release says, commit, "
-                     "run again" % ", ".join(kit))
+                     "run again; a file of your own by that name, with no old kit here: take it out for this install alone, then put it back"
+                     % ", ".join(kit))
     return found
 
 
```

P6 (F8)

```diff
diff --git a/forge/docs/project.md b/forge/docs/project.md
index eab42f0dc..133d59b9a 100644
--- a/forge/docs/project.md
+++ b/forge/docs/project.md
@@ -78,11 +78,11 @@ Keep every key in the file. For "none" a list takes `[]`, not `null`; a key that
 | `chat_language` | the language the agents use with you, such as `en`; it needs a value |
 | `board_areas` | the areas of [the board](board.md); the first is the default |
 | `code` | your code folders and what judges each: [the words](checks.md#in-ci) |
-| `protected_roots` | folders outside the repository that no agent writes to, as absolute paths |
+| `protected_roots` | folders outside the repository, as absolute paths: in Claude Code a hook refuses a write there that the call itself names, not one inside a script |
 | `product_design` | your design page, read before work on the product; `null`: none |
 | `docs_data` | the file behind [the description of your product](product-description.md); `null`: nothing is judged |
 | `results` | kinds of results that are texts, and [the page that judges each](road.md); `[]`: none |
-| `journal_tokens` | `true` or `false`: whether the [journal](journal.md), kept in git, holds token counts |
+| `journal_tokens` | `true`: the [journal](journal.md), kept in git, holds token counts; `false`: only the context in use, at a warning or a cut |
 
 All keys and their meanings are the table `KEYS` in `forge/tools/project.py`. To check the file:
 
@@ -123,7 +123,7 @@ In `forge/project/`, add a file of the same name as the forge's table. Its rows
 
 `project.py check` prints the first five. A session's start shows a line `project data:` for a wrong key or value.
 With broken JSON the commit is refused. With a wrong value the commit passes with a warning, and the push is refused.
-On GitHub the job `project` runs the same check.
+A wrong value in `protected_roots` protects no folder until you mend it. On GitHub the job `project` runs the same check.
 
 A path that is not there is printed as `not there:`, and the check stays green. A new project prints such lines for
 folders it does not have yet. Read them after you write a path.
```
