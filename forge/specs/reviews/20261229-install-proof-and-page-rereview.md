# Re-review: the proof of the install and update, and their page (t-11498ZSB)

Reviewed: 993d77db6, the diffs `04e9f05c7 3173aacef` and `7bda727bc 993d77db6`, on Windows, in scratch clones and scratch projects. Pull request 383, all 17 checks green on this head, `release-tree`, `release-tree-core` and `release-tree-windows` among them.

the round: fit_with_fixes -- all ten findings are answered, seven in full, three in part (1, 6, N1); four fixes, none blocks, all before the merge
the hint about a hidden journal: fit_with_fixes -- A, B; it sees every form tried, but its second answer fails on 7 of 13
the rule-to-code road: fit -- no way around the gate, no question to the owner; the message has two untrue words: C
the first page: fit
the proof: fit -- red on the planted fault
class completeness: axis 1 walked: the hint, the ceiling line, the closing line of a stop, install.md, CHANGELOG.md, the first page. Left over by the round: the ceiling line (D) and the hint's page (A)

## The first verdict's findings

| Finding | State | Where |
| --- | --- | --- |
| 1 a lost caution | fixed in part | `install.md:25`, `install.py::journal_notes`; the advice is wrong for some lines: A |
| 2 the undo | fixed | `install.md:40` |
| 3 the green proof | fixed | `forge_build.py::updated`; the fault planted again: red |
| 4 the untrue pairs | fixed | 1 reworded line, true; 12 to code, judged below; the three kept steps are on the first page |
| 5 the answers to a stop | fixed | `install.md:57`, `CHANGELOG.md:9` |
| 6 the ceiling | fixed on the page, not in the tool | `install.md:77`; `install.py:515` still says the late moment: D |
| 7 docs/README.md | fixed | the link alone |
| 8 the refused build | fixed | `planted` runs before a step; the old assertion is back |
| N1 the hidden journal | fixed in part | A |
| N2 the closing line of a stop | fixed | `install.py:772` |

## Findings

A. **Medium, fix before merge. `install.py:633`, `install.md:25`: the second answer often does not work.** "Take that line out of your ignore file or put `!/logs/` below it." Run as told, with `!/logs/` below the line, the plan still says the journal is hidden for `logs/*`, `logs/**`, `logs/journal/`, `logs/journal/*`, `journal/`, `*.jsonl` and `*`. It works for `logs/`, `logs`, `/logs/`, `**/logs`, `log*` and `LOGS/`. The hint also does not say which line it means, and `*.jsonl` does not look like one about logs. Patch: the hint prints file, line number and pattern, and gives three lines that work for all 13. A line in a `.gitignore` inside `logs/` can only be taken out; the hint names that file.

B. **Medium, fix before merge. `install.py::place_faults`: the files the start makes are not asked about.** Surface: ignore lines. A project with `*.yaml` in `.gitignore`: the plan names two hidden files of the release and is silent on `forge/worklist.yaml`, `forge/owner-words.yaml` and `forge/worklist-rows.yaml`. After the install `git check-ignore -v` names all three, so the work list and the owner's words stay out of the commits, unseen. This is N1's neighbour, not in the first verdict. Patch: the same question is asked for them.

C. **Low, fix before merge: the message of 993d77db6.** "install.py does each of them, and names an ignore line that hides the journal." Not each: your rules for the agents stay in your `CLAUDE.md`; after an install of a project with a rule of its own, `forge/project/ROLES.md` holds none of it. And no line is named before patch A. The commit is pushed, so no rewrite; put into the message of the fix commit:

> Two words on 993d77db6: install.py has joined the files since 684e7eaca, before this branch, and nothing moves your rules for the agents into forge/project/ROLES.md: they stay in your CLAUDE.md.

D. **Low, fix before merge. `install.py:515`.** The plan says "before the first pull request", the page now says "before the first push". Finding 6 showed that the first is too late. One word in the patch; no test holds the old text.

## The road rule-to-code (edge 3)

**It is not a way around the gate, and no question to the owner is needed.** W-188 itself allows it: a rule may be turned into code; what may not happen is that it is dropped without a reason. The plan of phase 3 gives this page to the installer. The spec of the tool (20261228-forge-standalone-n3-refs-mutation-spec.md) says that whether the code holds the rule is the critic's to judge. So I judged it by an install into a project with files of its own.

**But the gate's own check proves nothing here.** It asks only that the named file changed in the range. install.py changed for the hint and the closing line; ten of the twelve things it did before. With install.py put back to 89b94ef09 the tool refuses all twelve: "is no tool or hook file changed in the range". The green row is therefore no evidence; the run below is.

| Line | Does install.py do it | Since |
| --- | --- | --- |
| 1, 2 own files, move them out | yes: joined or left, nothing to move | before |
| 3, 4 copy the files, the hidden too | yes: 154 new files | before |
| 5, 6 leave out this page, the license, `.git` | yes: own README.md and LICENSE unchanged | before |
| 7 bring back | yes: nothing left the folder | before |
| 8 the two git files under `# project lines` | yes, both | before |
| 9, 10 a line that hides `logs/` | it tells, the person does it: A | this branch |
| 11 your rules into ROLES.md | another way: they stay in CLAUDE.md, above the forge's, and an update keeps them | before |
| 12 settings.json | yes: own hook and own ban stand. A role file of the same name is not joined; the plan shows the difference | before |

The reworded line is true: own files in `.claude` and `.codex` stood byte for byte.

## Edges

1 fit_with_fixes -- the table above
2 fit_with_fixes -- 13 hiding forms, all seen; a line that hides something else gives no hint; an update (same version) gives it too; the plan code is the same with and without the hint (60a6ed2e70e3 twice)
3 fit -- the table above; the message: C
4 fit -- each step stands once on the page; the commands are on install.md and the page says so. The pip line and the `--origin` line stand on both pages: kept steps, so no fix
5 fit -- `prove --no-tests` with a page kept whole: `red the page after the update: forge/COORDINATOR.md does not hold the project's lines and the release's`, exit 1

## Q1 to Q12, those the round touches

Q1 fit_with_fixes -- A, B
Q2 fit -- when git cannot answer, the hint is silent; the same git call for the other files is silent too
Q3 fit -- additive
Q4 fit_with_fixes -- B, D
Q5 fit_with_fixes -- the rows of `test_hidden_journal` try the one form whose advice works; the patch adds `logs/*` and the printed answer, net 2 lines. No row to cut
Q6 DUPLICATION fit -- none found: grep `check-ignore` over forge/tools: two calls in install.py, one for paths of the run, one for a path not there yet
Q7 CODE QUALITY fit -- `journal_notes` is 5 lines
Q8 fit -- LF
Q9 fit -- no ratchet row raised; no `narrowed:` line in the log of the run
Q10 fit -- the hint blocks nothing
Q11 fit
Q12 fit -- nothing in `factory/`

probe (runner, scratch clone, control: 20 passed): the three mutants that survived the first verdict
- `base = update() or base` -> `update()`: killed
- `[*START, *parts]` -> `[*START]`: killed
- `if len(waits) != 1 or wrote:` -> without `wrote`: killed, by the row "a stop that writes"

replacement texts: A, B, C, D re-read; not re-read: none. Code run on: 13 hiding forms and `*.log`, which does not hide the journal, each plain, with `!/logs/`, and with the three lines (the hint goes in all 13); an exception line alone; an install with a hidden start file; a same-version update. `test_install.py` whole: 92 passed.

## Trail

- Read: the first verdict, both diffs whole, rule_cuts.py, install.py, install_joins.py, the first page before and after, install.md, start_project.py (judge, targets, closing), W-188, W-887ZSB.
- `rule_cuts.py --base 89b94ef09`: `cuts: 13 fragments, 0 ids gone, 13 covered`.
- `forge_build.py build`, twice; 84 plans over ignore forms; one install written into a project with own CLAUDE.md, AGENTS.md, both git files, settings, two role files, a Codex file, README.md, LICENSE: `written: 175 of 175`.
- `prove --no-tests`: once, with the fault, 80 s beside other work.
- On the patch: refs green, project green, size_ratchet exit 0, rule_cuts 13 of 13.
- Not run: `prove` on the patch, a linter on the patch, Linux by hand. In the reviewed worktree I ran one `git fetch`; its files and branch are unchanged.

## Patch

`git apply` on 993d77db6 (checked on a clean clone). It holds A, B and D.

````diff
diff --git a/forge/docs/install.md b/forge/docs/install.md
index b8a4c7f9a..ff2cd4bab 100644
--- a/forge/docs/install.md
+++ b/forge/docs/install.md
@@ -22,10 +22,10 @@ anything changed in between, nothing is written and you get a new plan.
 `--origin URL` writes `forge/remote.json`, which the check before a push needs; else the command says what to write.
 
 **Your own files stay.** `CLAUDE.md` and `AGENTS.md` keep your text, with the forge's rules below. Your `.gitignore`
-lines and your keys and hooks in `.claude/settings.json` stay. If a line of your `.gitignore` hides `logs/`, take it
-out or put `!/logs/` below it: the forge's journal is there and belongs in your commits. Your `ci.yml` stays; the
-forge's workflow is then `forge-ci.yml` beside it. If yours has a job `all-green`, rename it: GitHub cannot tell two
-checks of one name apart.
+lines and your keys and hooks in `.claude/settings.json` stay. If an ignore line of yours hides the forge's
+journal in `logs/journal`, the plan names the line and says what to do: the journal belongs in your commits. Your
+`ci.yml` stays; the forge's workflow is then `forge-ci.yml` beside it. If yours has a job `all-green`, rename it: GitHub
+cannot tell two checks of one name apart.
 If you have hooks in `.git/hooks`, the plan says how to call the forge's from them.
 
 ## After the write
diff --git a/forge/mechanisms.json b/forge/mechanisms.json
index 827ed7423..f49e79d16 100644
--- a/forge/mechanisms.json
+++ b/forge/mechanisms.json
@@ -90,7 +90,7 @@
 {"id": "ci:project", "protects": "an unsound key or a lost path is red before a tool stops on it.", "origin": "L-705ZSB and the frame of 27.12.2026.", "cost": "CI time.", "pays": "the editor of the file.", "detector": "`ci.py check` is red when a built row is deleted.", "skip": "runs on each pull request and push to main under `all-green`."},
 {"id": "forge/tools/start_project.py", "protects": "a new project gets its data file, pages and empty stores in one run, and nothing that exists is overwritten.", "origin": "L-705ZSB, the extract spike of 27.12.2026.", "cost": "257 nonblank lines, one run per project.", "pays": "whoever starts a project.", "detector": "`test_start_project.py`, in the CI job `tests`.", "skip": "nobody has to run it: a project may write the files by hand, `project.py check` judges them."},
 {"id": "forge/tools/release_manifest.py", "protects": "one form of the manifest for build, start and update", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "112 nonblank lines, no run of its own", "pays": "who changes the form", "detector": "`test_forge_build.py` and `test_start_project.py`", "skip": "its readers refuse without it"},
-{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "794 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
+{"id": "forge/tools/install.py", "protects": "nothing of a project is overwritten unseen", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "797 nonblank lines, seconds per run", "pays": "who updates", "detector": "`test_install.py`; CI `release-tree`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/install_joins.py", "protects": "a project's own files and hooks survive an install", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "159 nonblank lines, one git call per run, one per session start with core.hooksPath unset", "pays": "who installs", "detector": "`test_install_joins.py`", "skip": "files copied by hand: shown as edited"},
 {"id": "forge/tools/page_merge.py", "protects": "an update neither loses a project's rule nor drops a new one", "origin": "L-705ZSB, phase 3 of 28.12.2026.", "cost": "316 nonblank lines, 13 git calls per update", "pays": "who updates", "detector": "`test_page_merge.py`; its count of lines on every run", "skip": "a page copied by hand: shown as edited"},
 {"id": "forge/start/ci.yml", "protects": "a new project's pushes are judged by CI", "origin": "L-705ZSB, phase 2 of 28.12.2026.", "cost": "95 lines, one copy per project", "pays": "whoever starts a project", "detector": "`test_home.py` holds it equal to the home's workflow but for the marked lines; `start_project.py` refuses when it cannot be read", "skip": "a project's own ci.yml stays; the forge's is written beside it"},
diff --git a/forge/tests/test_install.py b/forge/tests/test_install.py
index 3678dc92f..56f1a3361 100644
--- a/forge/tests/test_install.py
+++ b/forge/tests/test_install.py
@@ -621,8 +621,9 @@ def test_install(tmp_path, template):
     project, new = str(tmp_path / "p"), str(template / "n")
     git(str(tmp_path), "init", "-q", "-b", "main", "p")
     args = ("--session", "s1", "--chat-language", "en", "--product", "Bread")
+    put(project, ".git/info/exclude", b"/forge/worklist.yaml\n")
     code, out = run(project, new, *args)
-    assert code == 0 and "an install" in out and "new: .codex/config.toml, CLAUDE.md, forge/CHANGELOG.md, forge/budgets.json, forge/new, forge/t" in out, out
+    assert code == 0 and "git add -f: forge/worklist.yaml\n" in out and "an install" in out and "new: .codex/config.toml, CLAUDE.md, forge/CHANGELOG.md, forge/budgets.json, forge/new, forge/t" in out, out
     assert "the start will make: forge/worklist.yaml" in out and "forge/project/project.json" in out, out
     assert run(project, new, *args[:-1], "Cake")[1].splitlines()[-1] != out.splitlines()[-1]
     assert os.listdir(project) == [".git"]
@@ -658,14 +659,15 @@ def test_notes(tmp_path):
 
 
 # expected from: the first page of the release before install.py: a line that hides logs/ is named, the journal is kept there
-@pytest.mark.parametrize("own, told", [(b"logs/\n", 1), (b"logs/\n!/logs/\n", 0), (b"logs/budget/\n", 0)])
+@pytest.mark.parametrize("own, told", [(b"logs/\n", 1), (b"x\nlogs/*\n", 2),
+                                       (b"logs/**\n*.jsonl\n!/logs/\n!/logs/journal/\n!/logs/journal/*.jsonl\n", 0), (b"logs/budget/\n", 0)])
 def test_hidden_journal(tmp_path, own, told):
     project, new = str(tmp_path / "p"), str(tmp_path / "n")
     installed(project, {PAGE: text("a")})
     put(project, ".git/info/exclude", own)
     release(new, {PAGE: text("a")})
     code, out = run(project, new)
-    assert code == 0 and out.count("git ignores logs/journal,") == told and "the same version, nothing changed" in out, out
+    assert code == 0 and ("your commits: .git/info/exclude:%d: " % told in out) == ("git ignores logs/journal" in out) == (told > 0) and "the same version, nothing changed" in out, out
 
 
 # expected from: section 5 and card N4's DoD: every line of a project's own files stands after the install, git shows only
diff --git a/forge/tools/install.py b/forge/tools/install.py
index d2daa8706..773272643 100644
--- a/forge/tools/install.py
+++ b/forge/tools/install.py
@@ -512,7 +512,7 @@ def ceiling_notes(root, budgets, rows, start):
         names |= {path for path in sizes if any(size_ratchet.glob(path, name) for name in paths)}
         value = sum(sizes[path] if path in sizes else os.path.getsize(os.path.join(root, path)) for path in names)
         if value > row["ceiling"]:
-            found.append("%s: %d of %d: put a ceiling into forge/project/budgets.json before the first pull request"
+            found.append("%s: %d of %d: put a ceiling into forge/project/budgets.json before the first push"
                          % (key, value, row["ceiling"]))
     return found
 
@@ -612,12 +612,13 @@ def dirty_line(root, dirty, hidden, born):
                 % (command(root, "stash push --all", seen), command(root, "stash pop --index"))) if seen else ""))
 
 
-def place_faults(proj, release, rows):
-    """(refusals, notes) of the places the run touches, all of them, not only those to write: a cut run left files."""
+def place_faults(proj, release, rows, started=()):
+    """(refusals, notes) of the places the run touches, all of them, not only those to write: a cut run left files.
+    started: the files the start will make."""
     paths = {project.REL} | {row.path for row in rows if row.act != "yours" or not row.path.startswith(".github/")}
     dirty, modes = dirty_faults(proj.root, paths)
     found = link_faults(proj.root, paths) + case_faults(proj.root, paths, modes) + dirty
-    writes = sorted(row.path for row in rows if row.act in ("new", "replace", "join"))
+    writes = sorted([*started, *(row.path for row in rows if row.act in ("new", "replace", "join"))])
     ignored = journal.git_text(proj.root, ["-c", "core.quotePath=false", "check-ignore", "--no-index", "--", *writes],
                                ok=(0, 1))[0] if writes else ""
     notes = ["git ignores it, not in your commits, change that line or git add -f: %s" % path
@@ -628,10 +629,12 @@ def place_faults(proj, release, rows):
 
 
 def journal_notes(root):
-    """No file of the journal stands yet, so no path of the run shows it: git is asked about one that a session would write."""
-    hidden = journal.git_text(root, ["check-ignore", "--no-index", "--", "logs/journal/session.jsonl"], ok=(0, 1))[0]
-    return ["git ignores logs/journal, the forge's journal, so it is not in your commits; take that line out of your ignore file "
-            "or put !/logs/ below it"] if hidden else []
+    """No file of the journal stands yet, so no path of the run shows it: git is asked about one that a session would write. Its
+    answer is FILE:LINE:PATTERN; a pattern with a ! hides nothing."""
+    said = journal.git_text(root, ["check-ignore", "-v", "--no-index", "--", "logs/journal/session.jsonl"], ok=(0, 1))[0]
+    found = re.match(r"(.+?:\d+):(?!!)([^\t]+)", said or "")
+    return ["git ignores logs/journal, the forge's journal, so it is not in your commits: %s: %s ; take that line out, or put three "
+            "lines at the end of the .gitignore in the top folder: !/logs/ and !/logs/journal/ and !/logs/journal/*.jsonl" % found.groups()] if found else []
 
 
 # ---- print
@@ -756,7 +759,7 @@ def plan(args, release, proj):
     rows, said = rows_of(release, proj, args.keep_mine, args.part)
     start_refused, start = start_of(args, proj.root)
     after = {row.path: row.after for row in rows if row.after is not None}
-    place_refused, place_notes = place_faults(proj, release, rows)
+    place_refused, place_notes = place_faults(proj, release, rows, start[0] if start else ())
     table_refused, budgets = table_faults(proj, after)
     refused += said.problems + start_refused + stores_faults(proj, after) + table_refused + place_refused
     lines = head_lines(release, proj) + file_lines(release, proj, rows) + clash_lines(said.clashes)
````
