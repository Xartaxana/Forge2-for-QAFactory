re-review of the pages fix, 33654ece3..3726966cf: fit_with_fixes -- all 14 findings are closed and the three printed texts are true; two siblings of findings 1 and 14 are left, both in the patch below
class completeness: siblings walked: printed texts, pages, skills and hooks, by search for each corrected phrase; left over: A and B

## Findings

- A. `forge/hooks/git/pre-push:49`, the text `trunk` -- fix before merge, a sibling of finding 1. It prints the local rename alone. Control run, renamed on the host and only that command here: `git pull` "no such ref was fetched", `git push` "upstream branch ... does not match".
- B. `forge/docs/move-from-old-kit.md:7`, "It needs git" -- fix before merge, a sibling of finding 14: install.md and first-page now ask for 2.43.

## The 14 findings

The page part of the commit equals the reviewed patch line for line (compared by script, `index` lines aside).

| Finding | State | Checked now by |
|---|---|---|
| 1 rename of main | closed | run: host first, then the three commands; fetch, pull, push dry run exit 0 |
| 2 test and code counts | closed | `size_ratchet.py::figure` |
| 3 first commit | closed | page read; the hook was run in the first review, not again |
| 4 `--head HEAD` | closed | run: `ok secrets`; bare: `not judged here: secrets` |
| 5 `secret_patterns` | closed | `secret_scan.py::load_table` |
| 6 picture | closed | text read, picture not rendered |
| 7 close, tokens | closed | `journal.py::session_tokens` |
| 8 usual folders | closed | `memory.py::live_sources` |
| 9 what leaves | closed | text read against the first review |
| 10 cloud-take | closed | `worklist.py::cmd_take` |
| 11 snapshot | closed | `session_start.py::newest_snapshot` |
| 12 milestone | closed | `worklist.py::moved_keys` |
| 13 Windows | closed | `archive.py::store_roots` |
| 14 git 2.43 | closed | `landing.py` |

## The three texts

- install.py: closed. Before the commit the printed command exits 1 (`failed: rule-cuts`), after it 0, so "after the commit" is right.
- start_project.py: closed. Its line, followed as printed in a project with the trunk `master`, ends in a working pull. install.py prints it too on a first install.
- `t.cloud.nojournal`: closed, en and ru: earlier counts still show (`spend.py::cloud`), new ones are not written (`keeps_tokens`, in journal.py and budget.py).

Edge 3: agree -- install.md step 4, move step 5, project.md (`ci.py`), spend.md ("gets no new token counts, and the page says so").

## Other questions

- duplication: the rename now stands in two programs and two pages; none found that could share it cheaply. code quality: none found, strings only.
- tests: `test_irreversible.py` and `test_start_project.py` with the patch: 102 passed.
- probe: none -- texts, no new behaviour.
- replacement texts: A, B re-read; not re-read: none. In a scratch clone with both, `ci.py --local` against 3726966cf: exit 0.
- not judged: GitHub's own rename page; a bare repository stood for the host.

## Trail

Scratch `t-11540-1`: `forge_build.py build` from 3726966cf, `install.py` plan and write (183 of 183), the commands above. The worktree is unchanged: status prints nothing.

## The patch

Against 3726966cf, `git apply --check` passes.

```diff
diff --git a/forge/docs/move-from-old-kit.md b/forge/docs/move-from-old-kit.md
index 1b9a53351..7fc6cc36f 100644
--- a/forge/docs/move-from-old-kit.md
+++ b/forge/docs/move-from-old-kit.md
@@ -4,8 +4,8 @@ For a project with the old kit, whose rules are called `supervised-delegation`,
 You take the kit out by hand, then [install](install.md) the forge as into any repository.
 
 Your agent reads this page and does the steps. A step that says **You** waits for your answer; the rest it does alone.
-It needs git, Python 3.12 as `python`, a POSIX shell (on Windows, Git Bash) and the release in a folder outside the
-project. It runs every command from the top folder of the project, in the main checkout.
+It needs git (2.43 or newer, for the check of merges), Python 3.12 as `python`, a POSIX shell (on Windows, Git Bash)
+and the release in a folder outside the project. It runs every command from the top folder of the project, in the main checkout.
 
 ## 1. A branch, and the kit's git hooks off
 
diff --git a/forge/hooks/git/pre-push b/forge/hooks/git/pre-push
index ccd623053..a7c859d82 100755
--- a/forge/hooks/git/pre-push
+++ b/forge/hooks/git/pre-push
@@ -46,8 +46,9 @@ DOORS = {
     "shallow": "git fetch --unshallow, then push",
     "worktree": "retry, or push from a clean tree",
     "git": "git must run to judge the push; fix git, then push",
-    "trunk": "a forge project's trunk is named `main`: git branch -m <your trunk> main, or in a clone that has only another "
-             "branch git fetch origin main:main",
+    "trunk": "a forge project's trunk is named `main`: git branch -m <your trunk> main (if it is on GitHub already, rename it there "
+             "first, then after that command: git fetch origin; git branch -u origin/main main), or in a clone that has only "
+             "another branch git fetch origin main:main",
 }
 OWNER = re.compile(r"\s*owner-word: «(.+)» (\d{4}-\d{2}-\d{2})\s*", re.ASCII)
 HEX = re.compile(r"[0-9a-f]{40}")
```
