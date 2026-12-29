# Re-review: the fixes to the project page, the move page and their code (t-11525ZSB)

Judged: `2b6db4f81..9774c5746`, branch w/t-11515ZSB, against the first review (t-11519ZSB). The changed lines of the diff are the lines of its six patches: 107 and 107, equal as sorted lists.

## Verdict lines

- forge/docs/move-from-old-kit.md: fit_with_fixes -- F1, F2, F4, F4b closed; step 1's block still loses the work when it is run whole (R1), step 2 rewrites the person's own README.md (R2)
- forge/hooks/session_start.py: fit -- F3 closed
- forge/tools/rule_cuts.py: fit_with_fixes -- F5 closed; a table put back with weaker keys passes with no word (R4)
- forge/tools/dispatch.py: fit_with_fixes -- F6 closed; a heading after a mixed code block is lost unseen, which the old code named (R3)
- forge/tools/install.py: fit -- F7 closed
- forge/docs/project.md: fit_with_fixes -- F8 closed; the new row leaves Codex out (R5)
- tests (Q5): fit -- F9 closed; three mutants, three killed; no duplicate row
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- `role_lines` counts fences beside the right reader in `parse` of the same file (R3 makes one of them)
- CODE QUALITY (Q7): none found: read every changed function; none over 60 lines or 3 levels by this diff
- One road (Q12): fit -- no language, project or case enters a shared mechanism by this diff
- class completeness: axis 1 walked (start line, installer line, checks.md on one setting); neighbours walked: own file at a kit path, own file elsewhere, space in a path, empty list, automatic line-end conversion on, mixed fences, a base without table, program, both

Blocking: 0. Five fixes, all before the merge, one ready patch below.

## F1 to F9

| | state | witness |
|---|---|---|
| F1 | closed | v0.3.0, folder with a space, the kit's hook refuses the commit; page's order: hooks off, commit on `main` rc 0, steps 1 to 5, install 184 of 184, way back, `branch -D`: both pieces of work stand on `main` |
| F2 | closed | the live hook refuses `git switch main` and `git switch master` (exit 2), and the page gives both switches to **You**; it lets the agent's other commands of the way back and of step 6 through (exit 0) |
| F3 | closed | global `~/myhooks`, folder there: `hooksPath wrong: <path>`, no `no such folder`; global `~/gone`: the door names `--global`, that command exits 0, the next start says `set` |
| F4 | closed | v0.3.0 committed with Windows line ends: 78 files found, last line `76 refs/kit/v0.3.0`, then 2 files listed as changed, both edited by me or by the move |
| F4b | closed | a copy without the two fixes: first fetch rc 0 with its 3 refs, second `not our ref`, rc 128; the page says go on |
| F5 | closed | 30 lines of `CLAUDE.md` cut; base without the table: 26 fragments, exit 1; without the program: the same; without both: `holds no forge, cuts not judged`, exit 0; with both: 26, exit 1 |
| F6 | closed | twin after and before the right heading: named; heading only inside a code block: silent; no page: silent; not text, or a folder of that name: named |
| F7 | closed | own `tools/journal_validator.py`: refused with the new words; taken out, installed, put back: `the same version, nothing changed` |
| F8 | closed | both rows and the sentence on a wrong value stand as the first review measured them; R5 is the rest |
| F9 | closed | the first review's mutant is now killed |

## New findings

**R1. Step 1's block, run whole, repeats the loss of F1. Fix before merge.** Surface: order of steps inside one block. "Commit what it names, then go on" is a comment between two commands, and an agent runs a block in one call. Run so at v0.5.0 with an edited `DECISIONS.md`: the edit goes over to the branch, step 2's `git commit -a` takes it in as "Plain line ends in the files of the kit", and `main` does not have it. Not a blocker: the sentence above the block says it right. The comment also orders every untracked file into git, while step 4 says that such files stay on the disk. The patch makes two blocks and says which file stays out.

**R2. Step 2 rewrites files of the person's own. Fix before merge (edge 2).** `README.md`, `LICENSE`, `.gitignore`, `.gitattributes` stand at kit paths and are the person's (step 4). A README.md of my own with Windows line ends: rewritten whole, `6 +++---`, and committed. Three more on the same command:
- The check counts every file. With one own `run.bat` it prints 1, nothing is to convert, and the commit exits 1.
- An empty list: `sed: no input files`, exit 123.
- `sed -i` without a suffix is GNU only; on macOS it takes the script for a suffix (estimate, not verified: no such machine here). The page promises any POSIX shell.

A path with a space does no harm: no kit path in the 12 versions holds one, and the person's own `my notes.txt` stayed byte for byte.

**R3. A heading after a mixed code block is lost unseen. Fix before merge (edge 4).** forge/tools/dispatch.py, `role_lines`. Page: `~~~`, a line of three backticks, `~~~`, then `## Builder` with a line. Output: nothing. The code before the fix named it. Three fence lines are an odd count, so the rest of the page is taken for a code block. The other way round, `## Builder` inside a block of four backticks that holds one line of three is named as lost. `parse` in the same file already closes a block rightly; the patch makes that one reader of both. The note `a code block stands open here` keeps its count: a wrong one there only adds a line, no rule is lost.

**R4. A lost table hides a weaker one. Fix before merge (edge 3).** forge/tools/rule_cuts.py, `run`. Base without the table, HEAD puts it back with `gist_min` 1: no line about the key. With the table at the base the same change prints `new: ... gist_min key changed`. The patch prints that the keys were not compared.

**R5. project.md, `protected_roots`: "in Claude Code a hook refuses". Fix before merge.** The Codex hook refuses the same: its `apply_patch` and shell calls into a protected folder exit 2, a shell call into the project exits 0. The patch drops the host's name.

## Seam and class notes

- docs line of the commit: true for both pages. checks.md, "with the command that takes the setting out", stays true.
- Architecture (Q10): no invariant named or met. VARIETY: R4 is the one unknown value that passed with no word.
- factory: not touched; no Go code.
- After the way back an untracked `logs/journal/` stays on the disk; harmless, no change asked.
- CI: pull request 390 at 9774c5746: every job a success, `all-green`, `release-tree` and `release-tree-core` among them.
- not judged: macOS and Linux shells, a live agent session (the hooks were run on payloads of mine), F8's rows other than `protected_roots`.

## Trail

- control rows in a clone at 9774c5746, clean tree: hooks 19 passed, role section 14 passed, `test_an_update` 12 passed
- probe, by the runner:
  - session_start.py, `(top.strip(), main)` -> `(top.strip(),)`: `outcome: killed`
  - dispatch.py, `if n % 2 == 0 and x.rstrip()` -> `if x.rstrip()`: `outcome: killed`
  - rule_cuts.py, the second half of `if old is None and ...` dropped: `outcome: killed`
- with the patch: test_dispatch_checks.py `146 passed`, `test_an_update` `12 passed`; local rows lint, size, words, refs ok on the last text, rule-cuts, universality, ties ok before the one row of R5
- replacement texts: R1 to R5 re-read; not re-read: none. Step 2 was run from the patched page's own blocks on v0.3.0 with Windows line ends and an own README.md (`72 refs/kit/v0.3.0`), v0.7.0 with automatic conversion on (`101 refs/kit/v0.7.0`), v0.8.0 with an own `run.bat` alone (0 to convert, `138 refs/kit/v0.8.0`): own files unchanged by checksum in all three. R3 on 19 inputs, no page and a folder among them: three answers change, the mixed blocks alone; R4 by its row.
- read: the fix diff, forge/docs/move-from-old-kit.md and install.md whole, part of checks.md and project.md, `run` and `raised` of rule_cuts.py, `git_hooks_text`, `section`, `parse`, `role_lines`, codex_hook.py

## Patch, against 9774c5746

````diff
diff --git a/forge/docs/move-from-old-kit.md b/forge/docs/move-from-old-kit.md
index b64442e51..af27dfebf 100644
--- a/forge/docs/move-from-old-kit.md
+++ b/forge/docs/move-from-old-kit.md
@@ -10,12 +10,17 @@ project. It runs every command from the top folder of the project, in the main c
 ## 1. A branch, and the kit's git hooks off
 
 **You** close the other agent sessions of the project. Turn the kit's commit checks off, so that they stop no commit
-from here on, and commit all your work on your main branch before you leave it. This page calls that branch `main`; put
-its own name there.
+from here on:
 
 ```sh
 git config --unset core.hooksPath   # silent; where it was never set, only an exit code
-git status --short                  # commit what it names, then go on
+git status --short
+```
+
+Commit all your work on your main branch before you leave it; this page calls that branch `main`, put its own name there.
+A file that git should not hold, such as one with a password, stays untracked. Only when your work is committed go on:
+
+```sh
 git switch -c move-to-forge
 git fetch --no-tags <address> "+refs/tags/v*:refs/kit/v*"
 git fetch --no-tags <address> 89ce7a60db62bcba52b3b459e68e81e3dc22c860:refs/kit/v0.9.0-fixes
@@ -31,18 +36,21 @@ where it says `not our ref`, that repository does not have them: go on without.
 ## 2. The version
 
 `docs/ADOPTION_LEDGER.md`, where you kept it, names it at `Kit snapshot revision`. A copy taken after a tag may match
-a later one better, so you count the files equal to yours. A file committed with Windows line ends equals none, so look for
-such files first:
+a later one better, so you count the files equal to yours. A file committed with Windows line ends equals none. List such
+files at the kit's paths first. `README.md` and the other three that the last filter drops are yours and keep theirs:
 
 ```sh
-git ls-files --eol | grep -c -E '^i/(crlf|mixed)'
+git for-each-ref --format='%(refname)' refs/kit | xargs -n1 git ls-tree -r --name-only | sort -u > .git/kit-paths.txt
+git ls-files --eol | grep -E '^i/(crlf|mixed)' | cut -f2- | grep -x -F -f .git/kit-paths.txt |
+  grep -v -x -E 'LICENSE|README.md|.gitignore|.gitattributes' > .git/kit-crlf.txt
+wc -l < .git/kit-crlf.txt
 ```
 
-If this prints more than 0, give the files at the kit's paths plain line ends, and commit:
+If this prints more than 0, give those files plain line ends, and commit:
 
 ```sh
-git for-each-ref --format='%(refname)' refs/kit | xargs -n1 git ls-tree -r --name-only | sort -u > .git/kit-paths.txt
-git ls-files | grep -x -F -f .git/kit-paths.txt | xargs sed -i 's/\r$//'
+while IFS= read -r f; do
+  tr -d '\r' < "$f" > .git/kit-lf.txt && cat .git/kit-lf.txt > "$f"; done < .git/kit-crlf.txt
 git commit -q -a -m "Plain line ends in the files of the kit"
 ```
 
diff --git a/forge/docs/project.md b/forge/docs/project.md
index 133d59b9a..208476aad 100644
--- a/forge/docs/project.md
+++ b/forge/docs/project.md
@@ -78,7 +78,7 @@ Keep every key in the file. For "none" a list takes `[]`, not `null`; a key that
 | `chat_language` | the language the agents use with you, such as `en`; it needs a value |
 | `board_areas` | the areas of [the board](board.md); the first is the default |
 | `code` | your code folders and what judges each: [the words](checks.md#in-ci) |
-| `protected_roots` | folders outside the repository, as absolute paths: in Claude Code a hook refuses a write there that the call itself names, not one inside a script |
+| `protected_roots` | folders outside the repository, as absolute paths: a hook refuses a write there that the call itself names, not one inside a script |
 | `product_design` | your design page, read before work on the product; `null`: none |
 | `docs_data` | the file behind [the description of your product](product-description.md); `null`: nothing is judged |
 | `results` | kinds of results that are texts, and [the page that judges each](road.md); `[]`: none |
diff --git a/forge/tests/test_dispatch_checks.py b/forge/tests/test_dispatch_checks.py
index 7f33479c0..dadd454b4 100644
--- a/forge/tests/test_dispatch_checks.py
+++ b/forge/tests/test_dispatch_checks.py
@@ -291,6 +291,7 @@ TWO = "\u044f" * 2996  # 5992 bytes: with `a` above it the printed section is 60
     ("builder", "## builder\na\n%sx\n" % TWO, [PAGE % "builder", "  a", "  %sx" % TWO]),
     ("builder", "## builder\na\n%sxx\n" % TWO, [PAGE % "builder", "  a", '  [cut: 1 more lines, read "## builder" in forge/project/ROLES.md]']),
     ("builder", "```\n## Builder\n```\n", []),
+    ("builder", "~~~\n```\n~~~\n## Builder\nx\n", ['role rules: not printed: forge/project/ROLES.md: write "## Builder" as "## builder"']),
     ("builder", "## Builder\nx\n", ['role rules: not printed: forge/project/ROLES.md: write "## Builder" as "## builder"']),
     ("builder", "## builder\na\n## Builder\nx\n", [PAGE % "builder", "  a", 'role rules: not printed: forge/project/ROLES.md: write "## Builder" as "## builder"']),
     ("builder", b"\xff", ["role rules: not printed: forge/project/ROLES.md not text, not read"])])
diff --git a/forge/tests/test_rule_cuts.py b/forge/tests/test_rule_cuts.py
index 48fae466d..48a68440f 100644
--- a/forge/tests/test_rule_cuts.py
+++ b/forge/tests/test_rule_cuts.py
@@ -325,7 +325,7 @@ FORGED = dict(release("1.0.0", PAGE2, NOTE1, 0.6))
     ({}, FORGED, 1, ['cut "- Lantern', "!by the release"]),  # page, kept text and digest edited, one version
     ({MF: None}, UP, 1, ['cut "- Lantern', 'cut "- Copper', "!by the release"]),
     ({rc.REL: None}, {**UP, "CLAUDE.md": None}, 0, ["holds no forge, cuts not judged", "!new:", "!raises"]),  # t-11515ZSB edge 1: a base with no forge; the deleted-page row is its other side
-    ({rc.REL: None, "forge/tools/rule_cuts.py": "x"}, {**UP, "CLAUDE.md": None}, 1, ["new:", "!not judged"]),  # the table lost, the forge there
+    ({rc.REL: None, "forge/tools/rule_cuts.py": "x"}, {**UP, "CLAUDE.md": None}, 1, ["new:", "lost forge/rule-cuts.json: compare", "!not judged"]),  # the table lost, the forge there
 ])
 def test_an_update(tmp_path, base, head, code, has):
     git = lambda *a: subprocess.run(["git", "-C", str(tmp_path), "-c", "user.name=t", "-c", "user.email=t@t", *a], check=True,
diff --git a/forge/tools/dispatch.py b/forge/tools/dispatch.py
index 996d0c03b..aa852966d 100644
--- a/forge/tools/dispatch.py
+++ b/forge/tools/dispatch.py
@@ -209,21 +209,25 @@ def inside(root, path):
 FENCE = re.compile(r"^\s*(`{3,}|~{3,})(.*)$")  # a fence marker, indented or not
 
 
-def parse(text):
-    """Return ({name: (inline value, [path lines])}, [repeated names]). Fenced and > quoted lines are no header lines
-    (R11-f); the first of a repeated name stays; a key-shaped line ends a path block, any other line joins it."""
-    out, rep, cur, fence = {}, [], None, None
+def unfenced(text):
+    """The lines outside code blocks. A block is closed only by its own character, at least as long, nothing after it (review
+    t-1947, N1); an unclosed one leaves the rest unread: a missing line is reported, never a false ok."""
+    fence = None
     for ln in text.splitlines():
         f = FENCE.match(ln)
         if fence is None and f:
             fence = f.group(1)
-            continue
-        if fence is not None:
-            # closed only by its own character, at least as long, nothing after it (review t-1947, N1); an unclosed
-            # fence leaves the rest unread: a missing line is reported, never a false ok
-            if f and f.group(1)[0] == fence[0] and len(f.group(1)) >= len(fence) and not f.group(2).strip():
-                fence = None
-            continue
+        elif fence is None:
+            yield ln
+        elif f and f.group(1).startswith(fence) and not f.group(2).strip():
+            fence = None
+
+
+def parse(text):
+    """Return ({name: (inline value, [path lines])}, [repeated names]). Fenced and > quoted lines are no header lines
+    (R11-f); the first of a repeated name stays; a key-shaped line ends a path block, any other line joins it."""
+    out, rep, cur = {}, [], None
+    for ln in unfenced(text):
         if ln.startswith(">"):
             continue
         m = HEAD.match(ln)
@@ -888,9 +892,7 @@ def role_lines(root, role):
     if not os.path.exists(os.path.join(root, ROLE_PAGE)):
         return []
     text = read_text(root, ROLE_PAGE)[0]
-    rows = (text or "").splitlines()
-    fences = itertools.accumulate(bool(FENCE.match(x)) for x in rows)  # an odd count: the line stands in a code block, no heading
-    near = [x for x, n in zip(rows, fences) if n % 2 == 0 and x.rstrip() != head and x.casefold().split() == head.split()]
+    near = [x for x in unfenced(text or "") if x.rstrip() != head and x.casefold().split() == head.split()]
     lost = ['role rules: not printed: %s: write "%s" as "%s"' % (ROLE_PAGE, near[0], head)] if near else []
     if not body:
         return lost or (["role rules: not printed: " + why] if text is None else [])
diff --git a/forge/tools/rule_cuts.py b/forge/tools/rule_cuts.py
index e358c5ba0..8a1f60f59 100644
--- a/forge/tools/rule_cuts.py
+++ b/forge/tools/rule_cuts.py
@@ -464,7 +464,9 @@ def run(argv):
     if old is None and ratchets.git(a.root, "cat-file", "-e", "%s:forge/tools/rule_cuts.py" % base).returncode:
         print("born: %s holds no forge, cuts not judged" % base[:12])
         return 0
-    keys = raised(old, cfg) if old is not None else {}  # the forge is there, its table was lost: judged
+    if old is None:  # the forge is there, its table was lost: the cuts are judged, a changed key cannot be seen
+        print("%s lost %s: compare its keys by hand with the last commit that holds it" % (base[:12], REL))
+    keys = raised(old, cfg) if old is not None else {}
     was = old.get("not_confirming") if isinstance(old, dict) else None
     listed = set(cfg["not_confirming"]) | set(was if CHECKS["not_confirming"](was) else ())  # B2: the push may empty it
     log = ratchets.text_of(ratchets.git(a.root, "log", "--no-show-signature", "--format=%B", "%s..HEAD" % base))
````
