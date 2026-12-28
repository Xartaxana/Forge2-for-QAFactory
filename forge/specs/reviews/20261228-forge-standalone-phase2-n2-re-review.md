phase 2 N2 fixes: fit_with_fixes -- F1, F3, F4, F7 and F8 are closed and CI is green on Linux; the first page still loses a person's files when followed in its order, the rename-last has no row that can fail, and one refusal names a wrong door

Subject: `git show 002817277`, branch w/t-11380ZSB at fad3959f7. Reviewer: critic, t-11382ZSB. Nothing blocks; G1 to G3 are fixed before the merge by the one patch below.

## Findings

**G1. Fix before merge. `forge/project/first-page.md:16-26` (F5 half closed).** Followed in order, by a person with their own `CLAUDE.md` and `.gitignore`:
- "Copy the files" stands first, "set them aside first" one paragraph later. Who acts line by line has already overwritten them.
- Their own `.gitignore` with the common line `logs/`, put under the marker as told: `git check-ignore` hides `logs/journal/x.jsonl`; the journal never reaches git, and no check says so (`project.py check` and `ci.py --local` green).
- Their own `.claude/settings.json` has a name the forge uses, so it neither "can go back" nor is anything else said of it.
- "Into `ROLES.md`": rules put at its end land under `## designer` and bind that role alone.

**G2. Fix before merge. `forge/tests/test_forge_build.py::test_against` (F6).** The code is right, no row holds it. Mutant, `staged` put before `against`: survived in `test_against`; no other row makes `left_out` or `against` fail. Three lines with the existing `odd_name` kill it.

**G3. Fix before merge, small. `forge/tools/forge_build.py:51`.** A replace ref whose replacement is missing (for example pruned): "git cannot name HEAD: fatal: missing object ...; door: run in a git checkout that has a commit". Exit 2 is right, the door is wrong. `--format=%(refname)` reads no object and gives the right door.

## Verdict per fix

- F1: fit -- CI run 52292388025 on fad3959f7, whole run success; `suite` on Linux: 4727 passed, 2 skipped
- F2: fit_with_fixes -- G3; the refusal's mutant is killed
- F3: fit -- the commit that lands now changes the tree
- F4: fit -- the printed steps run on a scratch release: `A 0, D 0, M 0`, no dirty line
- F5: fit_with_fixes -- G1
- F6: fit_with_fixes -- G2; a name not UTF-8 in CHECKOUT: exit 2, no OUT, no stage left
- F7: fit -- all five points; F8: fit -- both copies gone, `genv` filters the same names

## Verdict per edge

- (1) fixes as prescribed, nothing broken: fit_with_fixes -- G1 to G3
- (2) replaced object: fit_with_fixes -- none: exit 0; loose and packed: exit 2, the door works; shallow clone: exit 0, same digest, same tree; an all-zero ref: exit 2 at the blob; missing replacement: G3
- (3) rename last: fit_with_fixes -- G2. After it only the two prints can fail: with a broken pipe exit 120, OUT stands whole, its digest is in its manifest; a message has nowhere to go
- (4) CHECKOUT: fit -- empty, absent, a file, a subfolder, itself, `.` inside itself, its linked worktree: exit 1, no OUT; relative and `.` inside the release: compared rightly
- (5) first page: own files: G1; empty folder: fit, start and check exit 0, `ci.py --local` has no red row
- (6) the spec's lines: fit -- hex, "files of the release", `next` for the full build only, the row of `git replace`; steps 3 and 4 equal the data file

## Standing questions

- tests (Q5): fit_with_fixes -- G2. DUPLICATION (Q6): none found: grepped `genv(`, `refs/replace`, `cat-file`, `ls-tree`. CODE QUALITY (Q7): fit. Ratchet raises (Q9): none; the cost row says 315, counted 315
- One road (Q12): fit -- one packer form, no branch on a language or project
- judgment in code (Q11), CR LF (Q8): fit

## Sibling, not fixed here

`forge/hooks/secret_scan.py` (`blobs`, `walk`) follows refs/replace, and `git push` sends the original. Measured in a scratch clone: a commit with a masked AWS-shaped key: exit 1; the same after `git replace` of its blob: exit 0, and the bare remote held the key. The push guard passes a secret. Proposed node, next free id, owner the Lead: `forge/hooks/_io.py::genv` also sets `GIT_NO_REPLACE_OBJECTS=1`; tried in the clone: exit 1 again.
Without `genv`, `ratchets.git`, `project._git` and `factory_build.compare` judge replaced bytes too: a local answer may differ from CI, whose clone has no such refs. The same node covers them.

class completeness: walked replace refs (none, loose, packed, missing, zero), clone depth, forms of CHECKOUT, failures on both sides of the rename, a person's own files by name (git files, agent rules, settings), line ends (`* text=auto` below the marker, a CRLF clone: commit hook and local checks work).

## Replacement texts

One patch, `git apply --check` passes at fad3959f7. It leaves 315 nonblank lines in the tool and 51 lines in the page.

replacement texts: G1 to G3 re-read; not re-read: none. Run with it: `test_build`, `test_against`, the replaced object (3 passed); G2's mutant killed; a missing replacement gives the right door, and after the door exit 0; the page followed with own files: the journal is tracked, `project.py check` green (the `## Worker duties` words were added after that walk and read only).

```diff
diff --git a/forge/project/first-page.md b/forge/project/first-page.md
index 4be601c6b..a1b417792 100644
--- a/forge/project/first-page.md
+++ b/forge/project/first-page.md
@@ -13,14 +13,21 @@ over what cannot be undone. It keeps its records as files beside your code, in a
 
 ## Start
 
-Copy the files of this release into the folder of your project, the hidden ones too (`.claude`, `.codex`,
-`.gitattributes`, `.gitignore`). Leave out this page and the license file at the top, which belong to this repository
-(the license also travels with the forge, in its own folder), and the folder `.git` if you cloned the release.
-
-Copying overwrites your files of the same name. If you have your own `CLAUDE.md`, `AGENTS.md`, `.gitattributes`,
-`.gitignore`, `.claude` or `.codex`, set them aside first. Afterwards put the lines of your two git files under the
-line `# project lines` of the new ones, and your rules for the agents into `forge/project/ROLES.md`, which the second
-command below writes. What you had in `.claude` and `.codex` under names the forge does not use can go back.
+Copying overwrites your files of the same name. So if you have your own `CLAUDE.md`, `AGENTS.md`, `.gitattributes`,
+`.gitignore`, `.claude` or `.codex`, first move them out of the folder of your project.
+
+Then copy the files of this release into that folder, the hidden ones too (`.claude`, `.codex`, `.gitattributes`,
+`.gitignore`). Leave out this page and the license file at the top, which belong to this repository (the license also
+travels with the forge, in its own folder), and the folder `.git` if you cloned the release.
+
+Then bring back what you moved out:
+
+- The lines of your two git files go under the line `# project lines` of the new ones. Leave out a line that hides
+  `logs/`: the forge keeps its journal there.
+- Your rules for the agents go into `forge/project/ROLES.md`, under `## Worker duties`, once the second command below
+  has written that file.
+- What you had in `.claude` and `.codex` under names the forge does not use goes back as it was. From a file the forge
+  has too, such as `.claude/settings.json`, add your own lines to the forge's file.
 
 Then, with your own values:
 
diff --git a/forge/tests/test_forge_build.py b/forge/tests/test_forge_build.py
index 03dec1b4e..469af79c8 100644
--- a/forge/tests/test_forge_build.py
+++ b/forge/tests/test_forge_build.py
@@ -279,6 +279,9 @@ def test_against(home, tmp_path, capsys):
     assert code == 0 and git(release, "status", "--porcelain") == before, err
     assert "\nA forge/tools/bread.py\nD old.md\nM forge/LICENSE\nM mode forge/tools/oven.py\nA 1, D 1, M 2\n" in err, err
     assert "\ngit update-index --chmod=+x -- forge/tools/oven.py\n" in err and "is dirty" in err
+    odd_name(release)  # git lists the name there, the comparison cannot read it
+    code, _, err = build(capsys, home, tmp_path / "late", "--against", str(release))
+    assert code == 2 and not (tmp_path / "late").exists(), err  # the rename is the last step
     git(release, "tag", "v1.0.0-alpha.1")
     code, _, err = build(capsys, home, tmp_path / "again", "--against", str(release))
     assert code == 1 and "the tag v1.0.0-alpha.1 exists" in err and not (tmp_path / "again").exists(), err
diff --git a/forge/tools/forge_build.py b/forge/tools/forge_build.py
index 4c07a9125..0a119e105 100644
--- a/forge/tools/forge_build.py
+++ b/forge/tools/forge_build.py
@@ -48,7 +48,7 @@ def git(root, *args):
 def head(root):
     try:
         commit = git(root, "rev-parse", "--verify", "HEAD^{commit}").decode().strip()
-        replaced = git(root, "for-each-ref", "--count=1", "refs/replace")
+        replaced = git(root, "for-each-ref", "--count=1", "--format=%(refname)", "refs/replace")
     except (OSError, subprocess.CalledProcessError) as exc:
         raise refuse("git cannot name HEAD: " + fb.detail(exc).partition("\n")[0], "run in a git checkout that has a commit", 2)
     if replaced:  # every read below would give the replacement under the commit's own id
```

## Trail

Read: the first verdict; the whole fix diff; `forge_build.py`; the test file; the spec, sections 3 to 5 and 8; `factory_build.py` (`place_of`, `staged`, `tracked`, `compare`); `_io.py::genv`; `secret_scan.py` (`blobs`, `walk`); `start_project.py`.

```
control in the subject: -k "replaced or empty_name or empty or test_build or same_commit or test_against"    5 passed, 51 deselected
probe 1 (mutate_once, clone): `if replaced:` -> `if False:`          control 1 passed; outcome: killed (0 for 2)
probe 2 (mutate_once, clone): staged before against                 control 1 passed; outcome: survived
probe 3 (mutate_once, patched clone): probe 2 again                  control 1 passed; outcome: killed ("late" exists)
build at fad3959f7                 exit 0, 139 files, 4087b5a28608...; shallow clone: equal, diff -r empty
replaced, loose and packed         exit 2, "git replace swaps an object"; after git replace -d: exit 0
release steps                      before M 3 (modes), after the commit A 0, D 0, M 0
patched clone: ci.py --local       no FAIL row, `ok ties` among them
CI 52292388025                     success, headSha fad3959f7; run 52292388058 success on both systems
```

The positive control of "nothing else handles refs/replace": the same grep finds `forge_build.py:51`. Probes ran in scratch clones, since the worktree is not to be written. The subject's worktree: `git status --porcelain` empty at the end, head fad3959f7.
