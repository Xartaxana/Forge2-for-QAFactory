pages of the forge, fed1136a4..33654ece3: blocker -- the rename of the main branch leaves the move at a failed `git pull`; the line on the test and code counts is false in a new project
failure_class: capability
pages with findings: README, board, checks, close, install, memory, move-from-old-kit, project, session, spend, other-vendor, first-page: fit_with_fixes, but checks, install, move-from-old-kit: blocker
pages without: journal, product-description, road, roles: fit
class completeness: siblings walked: the 14 pages, other-vendor.md, first-page.md; neighbours named under Notes
claims: 103 (my count, one for each statement of a changed sentence), opened: 100

Judged by the dispatch's edges 1 to 5: no page of the project judges these texts.

## Findings

Each replacement is in the one patch at the end.

1. **move-from-old-kit, step 5; install, After the write 4** -- "rename it before the push, here and on GitHub: `git branch -m <its name> main`". Blocks. The command renames the local branch only. Ran, trunk `master`, a bare repository as the host:
   - renamed here only, `git push` stops: "The upstream branch of your current branch does not match";
   - renamed on both sides, step 6 `git switch main`, `git pull` exits 1: "merge with the ref 'refs/heads/master' ... no such ref was fetched". Every other clone meets the same.
   No work is lost, but the road stops with no word on why. With `git fetch origin` and `git branch -u origin/main main` added, the pull passes here and in a second clone (ran).
2. **checks, Tests** -- "prints how many lines of tests and of code the project holds in all". Blocks: wider than the code. `size_ratchet.py::figure` counts only folders whose `code` row has `test-lines`, `product-lines` or `go`. Ran in a new project that holds `src/app.py`: `tests: 0 lines, product: 0 lines (ratio n/a)`.
3. **move, step 5** -- "the forge now refuses an agent a commit that names none". Fix before merge. The same hook refuses more, so "the rest it does alone" fails at the first commit. Ran `foreign_write.py` of the installed copy: refused are `git add -A -- forge` (the form the installer prints), `git commit -m x a.txt` (a file named, no `--`), `git commit -m x -- forge`; passed is `git commit -m x -- a.txt forge/BOOT.md`. Whether a session already open loads the hook at once was not measured.
4. **move, step 5, the check** -- `ci.py --local` stayed bare while project.md now says `--local --head HEAD`. Fix before merge. Ran both: bare gives `not judged here: secrets`, with `--head HEAD` `ok   secrets`.
5. **project, See your mistake** -- "With a wrong value the commit passes with a warning". Fix before merge. A wrong value of `secret_patterns` itself refuses the commit (`secret_scan.py::load_table`, the branch `faults`); the page excepts only a table that cannot be read. Read.
6. **README, the picture** -- `pull -- "no" --> fix`. Fix before merge. The task is accepted by then, and journal.md says that the code refuses a new launch of an accepted task, "so the fix is a new task"; COORDINATOR says the same ("never a reopening"). The arrow goes to "A task is issued".
7. **close, row 7** -- "with the session's token counts unless `journal_tokens` is false". Fix before merge. `journal.py::session_tokens` reads `band.transcripts`, Claude Code's folder alone; a Codex session gets no counts. Read.
8. **spend, Making the page; README** -- "every conversation that Claude Code and Codex keep on the computer". Fix before merge. `memory.py::live_sources` reads `~/.codex` only; the other vendor's critic runs in a home of its own, so its sessions are not in the page. Read.
9. **other-vendor, What leaves your computer** -- "each part of a file that the critic opens". Fix before merge: it says less than leaves. `tree_tools.py` also gives the critic `glob` and `grep`, so file names and found lines go too. "Goes there too" reads as the home. Read.
10. **session, Where it differs** -- "a branch `cloud-take/<name>`". Fix before merge. The branch is `cloud-take/` and 12 hex digits of a hash (`worklist.py`, `take`), so nobody finds it by name; that the command is run at all is a rule, and it is not named. Read.
11. **session, Compaction** -- "names an older snapshot: look at the time in its name". Fix before merge. That time is UTC, and the line already prints the age; with no older file it says `none yet` (`session_start.py::newest_snapshot`). Read.
12. **board, What you can set** -- "the card takes that milestone". Fix before merge. It also loses the one it stood under and every earlier one (`worklist.py::moved_keys`); the reader takes it for an addition. Read.
13. **memory, What goes in** -- "The desktop app's own records ... are copied too". Fix before merge. `archive.py::store_roots` looks in `AppData/Local` alone: Windows only. Read.
14. **first-page, What it needs** -- "git". Fix before merge: install.md now asks for 2.43 (`landing.py::auto_merge`), the first page a stranger reads does not.

## The marks

- `false` (W5, R1): agreed. The page already shows the quoting right and shortens with `...`; `pre-push::other_remote` and `release_refusal` walk no deletion.
- `taste` (S1, S10, W6, W11, R8, R13, I2, N7): agreed.
- `real`, but mended by half: C7 (finding 2), C9 (5), C12 (4), I7 (3), I10 (1), N6 (14), S5 (13), S13 (7), R3 (12), R6 (8), R11 (6), N1 (10), N4 (9), S11 (11).
- The other real marks: the sentence is there and holds. The count of 73 is right: 63, 8, 2.

## Notes

- Edge 5 beyond finding 1: the count of 0 stops the move before anything is deleted, and the new order loses no work (read; the kit's own steps 1 to 4 were not run, no old kit was at hand).
- Edge 4: English is plain; no id of this repository stands in a changed sentence.
- Programs with the same gap, outside this task (non-goal), for the Lead to place: `start_project.py::closing` prints the local rename alone; `install.py::closing` prints a bare `ci.py --local`; the text `t.cloud.nojournal` of `spend-texts.json` says that the journal "holds no token counts", while spend.md now rightly says that earlier ones still show.
- A text that says the same: `forge/project/first-page.md` and the optional parts in README agree on what leaves the computer.
- tests, code quality, duplication: n/a -- a text. probe: none -- a text.
- not judged: GitHub's own rename page and the review of hooks inside Codex -- neither opened; that hooks in `.git/hooks` run again once the setting is out -- git's behaviour, not tried.

replacement texts: 1 to 14 re-read; not re-read: none. The commands of 1 and 4 were run in the new order: rename on the host, the three commands, `ci.py --local --head HEAD` exit 0 with 12 rows `ok`, push, landing, `git pull` in two clones.

## Trail

- Ran, in the throwaway folder `t-11538-1`: `forge_build.py build` from 33654ece3 (it wrote only there); `install.py` plan and write into a project with the trunk `master` (183 of 183); `foreign_write.py` with nine commands; `ci.py --local` with and without `--head HEAD`; the rename in three orders.
- Read: `install.py`, `install_joins.py`, `pre-push`, `pre-commit`, `ci.py`, `ci.yml` whole; the named functions of `start_project`, `secret_scan`, `foreign_write`, `codex_hook`, `journal`, `dispatch`, `worklist`, `retro`, `band`, `spend`, `memory`, `archive`, `product_docs`, `size_ratchet`, `suppress_ratchet`, `refs`, `landing`, `codex_arm`, `other_vendor`, `serve.py`, `board.js`, `session_start`, `pre_compact`; the skills session-handoff and other-vendor, CLOUD.md; COORDINATOR by search.
- The worktree is unchanged: `git status --porcelain` prints nothing.

read: forge/docs/README.md b5641f1bfae264856fdc65e31611952a809a9781
read: forge/docs/board.md ca18db3c48d18f4b2119473712cb91956c3fd67d
read: forge/docs/checks.md 623ddd627d51a8ce3e2244f0195b31a0d9c30355
read: forge/docs/close.md ccbc6eadae126b52d5cd2c4daa17202e76b9b83a
read: forge/docs/install.md 43c562e07e9530abaefd742ad82a0f83148823fe
read: forge/docs/journal.md b3ba37d2a50be7f31f46e2785a0f671510a56e88
read: forge/docs/memory.md 53a952f7b94eeeb4878a3aac066b3ff92ad44c5e
read: forge/docs/move-from-old-kit.md 7927bb949430e190ff76247c602f78928f0f510a
read: forge/docs/product-description.md cb977b11ddd44a5ae1fb447671cb0006a0860cfd
read: forge/docs/project.md e13046668c58adeeb4bac7f7fbd952f5284041c0
read: forge/docs/road.md 6cbd904de0715bf765f2991207c4bc67d9aec228
read: forge/docs/roles.md 3e0aac426b4a2351ef3d687bca165ef2d14a07fc
read: forge/docs/session.md 1469a598625fcced847577ceb5e03bd0b404510e
read: forge/docs/spend.md 9db32baebc68f557a0aa73c428a6d44b4a9a299e
read: forge/other-vendor.md 2bc809608931b3648470a0b397d68f13b71a9e0e
read: forge/project/first-page.md ca2e5448546e542c01e69bc252231bf76849869f

## The patch

Applies to 33654ece3 (`git apply --check`). The fence has four backticks, for the patch holds a fence of three.

````diff
diff --git a/forge/docs/README.md b/forge/docs/README.md
index b5641f1..f1888fd 100644
--- a/forge/docs/README.md
+++ b/forge/docs/README.md
@@ -69,7 +69,7 @@ flowchart TD
   check -- "no" --> fix
   check -- "yes" --> accept["The session accepts it"]
   accept --> pull{"A pull request: do the checks on GitHub pass?"}
-  pull -- "no" --> fix
+  pull -- "no: the fix is a new task" --> task
   pull -- "yes" --> merge["It is merged into main"]
 ```
 
@@ -135,7 +135,7 @@ follows `chat_language`: Russian and English today. A running board keeps its po
 Ctrl+C, then start it again. More on [the work list and the board](board.md).
 
 `python -B forge/tools/spend.py` writes a page that shows where your tokens go: by agent, model, project and day, and
-what lay in the context. It reads every conversation that Claude Code and Codex keep on the computer, and is kept outside git: [the token spend page](spend.md).
+what lay in the context. It reads every conversation in the usual folders of Claude Code and Codex, and is kept outside git: [the token spend page](spend.md).
 
 ## What happens around the work
 
diff --git a/forge/docs/board.md b/forge/docs/board.md
index ca18db3..0786541 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -63,7 +63,7 @@ The board, backlog and goal tree also have a search field, a milestone selector,
 
 ## What you can set
 
-Click a card to open it. There you can choose its milestones and its priority, change its state and, while it is unfinished, its place in the queue. In the backlog you can also drag a row. Dropped among the cards of another milestone, or into an empty one, the card takes that milestone.
+Click a card to open it. There you can choose its milestones and its priority, change its state and, while it is unfinished, its place in the queue. In the backlog you can also drag a row. If you drop it among the cards of another milestone, or into an empty one, the card takes that milestone and loses the one it stood under, and any that comes before the new one.
 
 A priority is written when you choose it, and a dragged row when you drop it. Milestones ticked in the card, and a place typed there, wait until you press their button. Each is written into `forge/worklist.yaml`, marked as yours. After that `worklist.py set`, the command agents use to change a card, refuses to overwrite that value.
 
diff --git a/forge/docs/checks.md b/forge/docs/checks.md
index 623ddd6..308c600 100644
--- a/forge/docs/checks.md
+++ b/forge/docs/checks.md
@@ -121,7 +121,8 @@ is not counted unless its folder has the word `mechanism` in `code`.
 
 By rule (`forge/TESTING.md`), tool code is tested, text is not. An expected value comes from the spec, a rule or your
 word, never from the code under test. A branch has no more new test lines than code lines; a test line only moved, renamed or reworded in place is not new. The `size` job prints how many lines
-of tests and of code the project holds in all, and judges neither. By rule a critic also breaks new code on purpose, at most three times, to see whether a test fails
+of tests and of code it finds, and judges neither. It counts only folders that `code` names with the words `test-lines`,
+`product-lines` or `go`; with none named, both are 0. By rule a critic also breaks new code on purpose, at most three times, to see whether a test fails
 (`mutate_once.py`).
 
 ## What no program checks
diff --git a/forge/docs/close.md b/forge/docs/close.md
index ccbc6ea..d28244a 100644
--- a/forge/docs/close.md
+++ b/forge/docs/close.md
@@ -21,7 +21,7 @@ The full checklist is [the handoff skill](../../.claude/skills/session-handoff/S
 | 4 | Checks size limits, and that the files named by `forge/BOOT.md` and the start text exist | rule; `size_ratchet.py` checks sizes when run |
 | 5 | Stops its own background processes or names them, and copies the conversation if you have a memory folder | rule |
 | 6 | Writes the retro; a session of a few turns may skip it and say why | rule; `retro.py` counts part of it |
-| 7 | Reports to you, commits and pushes what steps 2 to 6 changed, adds the `session_end` line to the journal, with the session's token counts unless [`journal_tokens`](journal.md) is false, then commits and pushes the journal and the retro | rule; `journal.py` refuses a `session_end` with no note or no name of who closed |
+| 7 | Reports to you, commits and pushes what steps 2 to 6 changed, adds the `session_end` line to the journal, with the token counts of a Claude Code session unless [`journal_tokens`](journal.md) is false, then commits and pushes the journal and the retro | rule; `journal.py` refuses a `session_end` with no note or no name of who closed |
 
 The `session_end` line proves little. In a trial `journal.py` accepted it from a session with a task still unjudged, and from one with no retro file.
 
diff --git a/forge/docs/install.md b/forge/docs/install.md
index 43c562e..b050e47 100644
--- a/forge/docs/install.md
+++ b/forge/docs/install.md
@@ -41,6 +41,8 @@ kit](move-from-old-kit.md).
 3. Fill the lines in angle brackets in `forge/BOOT.md` and in the pages of `forge/project/`.
 4. Before the first push, in `my-project`: `python -m pip install -r forge/ci-requirements.txt`. The checks before a push
    know the main branch as `main`; if yours has another name, rename it: `git branch -m <its name> main`.
+   If it is on GitHub already, rename it there first, in the settings of the repository; after the command above run
+   `git fetch origin` and `git branch -u origin/main main`.
 5. On GitHub, make the check `all-green` required for `main`. Until then a red run stops no merge.
 
 **Undo:** commit, then `git revert HEAD`. A write that stops half way prints its undo.
diff --git a/forge/docs/memory.md b/forge/docs/memory.md
index 53a952f..fc8e210 100644
--- a/forge/docs/memory.md
+++ b/forge/docs/memory.md
@@ -38,7 +38,7 @@ Claude Code and Codex write each conversation into a file on your computer. The
 
 What goes in:
 
-- The copies are compressed transcripts of Claude Code and Codex on this computer, **of other projects too**. Tool output is in them; some of the host program's service lines are dropped. The desktop app's own records of its sessions are copied too; the search does not read those.
+- The copies are compressed transcripts of Claude Code and Codex on this computer, **of other projects too**. Tool output is in them; some of the host program's service lines are dropped. On Windows the Claude desktop app's own records of its sessions are copied too; the search does not read those.
 - The text in `text/` is made when you search, and by `memory.py contents` and `memory.py refresh`. It holds what you and the agent said, without tool calls and their output. It covers conversations you held in your checkout's parent folder or in a git repository standing directly in it, so a neighbouring project can turn up.
 - **A password or key stays readable**: one said in a talk, in the copy and in the text, where a search can print it; one that a command printed, in the copy. Nothing masks it.
 
diff --git a/forge/docs/move-from-old-kit.md b/forge/docs/move-from-old-kit.md
index 7927bb9..1b9a533 100644
--- a/forge/docs/move-from-old-kit.md
+++ b/forge/docs/move-from-old-kit.md
@@ -126,21 +126,30 @@ Commit with `git add -u` and `git add old-kit-notes.md`. Files git does not trac
 
 Follow [Install](install.md), from the folder it names: the plan, the write with its code, then "After the write".
 
+- **You** make the first commit, in your own terminal, with the `git add` line that the write printed and `git commit`: with
+  the forge in, an agent is refused both a `git add` of whole folders and a commit that does not name its files.
 - A plan that says `the old kit is here` names what is left of it: `delegation.config.yaml` or
   `tools/journal_validator.py`, which every version has.
 - The plan may say that a rule file is over its ceiling, a long `AGENTS.md` of yours for one. **You** give the number;
   write it into `forge/project/budgets.json` before the first push, as [The size of the
   rules](install.md#the-size-of-the-rules) says.
 - In the new session, move each line of `old-kit-notes.md` into a page of `forge/project/`, or drop it. **You** decide
-  which. Delete the file and commit; name the files, for the forge now refuses an agent a commit that names none.
-- The forge knows the main branch as `main`. Where yours has another name, **You** rename it before the push, here and on
-  GitHub: `git branch -m <its name> main`.
+  which. Delete the file and commit, with each file named after `--`: `git commit -m "<message>" -- <file> <file>`.
+- The forge knows the main branch as `main`. Where yours has another name, **You** rename it before the push: first on
+  GitHub, in the settings of the repository, then here with the three commands below. From then on its name is `main` in
+  every command of this page, the way back too.
+
+```sh
+git branch -m <its name> main
+git fetch origin
+git branch -u origin/main main
+```
 
 Then check, and push the branch:
 
 ```sh
 python -m pip install -r forge/ci-requirements.txt
-python -B forge/tools/ci.py --local
+python -B forge/tools/ci.py --local --head HEAD
 ```
 
 `rule-cuts` says `cuts not judged`: the branch you came from holds no forge to compare with.
@@ -148,7 +157,8 @@ python -B forge/tools/ci.py --local
 ## 6. After the merge
 
 **You** run `git switch main` and `git pull` in your own terminal: the forge refuses an agent the switch. Every other
-clone of the project runs `git config --unset core.hooksPath` once, after it pulls. Drop the fetched kit and the lists:
+clone of the project runs `git config --unset core.hooksPath` once, after it pulls; where the main branch was renamed, it
+first runs the three commands of step 5. Drop the fetched kit and the lists:
 
 ```sh
 git for-each-ref --format='delete %(refname)' refs/kit | git update-ref --stdin
diff --git a/forge/docs/project.md b/forge/docs/project.md
index e130466..dc77a20 100644
--- a/forge/docs/project.md
+++ b/forge/docs/project.md
@@ -125,7 +125,7 @@ In `forge/project/`, add a file of the same name as the forge's table. Its rows
 | A role heading of another word | the launch text has no `role rules:` line |
 
 `project.py check` prints the first five. A session's start shows a line `project data:` for a wrong key or value.
-With broken JSON, or a table of `secret_patterns` that cannot be read, the commit is refused. With a wrong value the commit passes with a warning, and the push is refused.
+With broken JSON, a wrong value of `secret_patterns`, or a table it names that cannot be read, the commit is refused. With any other wrong value the commit passes with a warning, and the push is refused.
 A wrong value in `protected_roots` protects no folder until you mend it. On GitHub the job `project` runs the same check.
 
 A path that is not there is printed as `not there:`, and the check stays green. A new project prints such lines for
diff --git a/forge/docs/session.md b/forge/docs/session.md
index 1469a59..bcafee9 100644
--- a/forge/docs/session.md
+++ b/forge/docs/session.md
@@ -74,10 +74,10 @@ flowchart TD
     H --> B
 ```
 
-Before a compaction, a hook writes a file in `logs/journal/snapshots/`: open tasks, the last 20 journal lines, `git status` and the branch. If that fails, compaction still goes ahead, and the start text names an older snapshot: look at the time in its name. Afterwards the start text is printed again with the snapshot's name, and the reading reminder is armed again. The session has to open the snapshot itself. What only the chat knows is not in the snapshot: by rule the session writes it into files, and you can ask for that before a compaction.
+Before a compaction, a hook writes a file in `logs/journal/snapshots/`: open tasks, the last 20 journal lines, `git status` and the branch. If that fails, compaction still goes ahead, and the start text names an older snapshot, or none: look at the age printed beside the name. Afterwards the start text is printed again with the snapshot's name, and the reading reminder is armed again. The session has to open the snapshot itself. What only the chat knows is not in the snapshot: by rule the session writes it into files, and you can ask for that before a compaction.
 
 ## Where it differs
 
 - **A worker** reads `CLAUDE.md` and its role file in `.claude/agents/` by rule. Its launch text carries the task, its limits and the lines your `forge/project/ROLES.md` holds for its role. The limits are shown again at its first tool call.
-- **A cloud session** (`CLAUDE_CODE_REMOTE=true`) gets extra lines on how to attach another repository and which script to run first. `forge/CLOUD.md` holds the rest. Before a cloud session starts, a command run in your main checkout reserves its cards: it pushes a branch `cloud-take/<name>` to your repository, and by rule the cloud session starts only after that branch has landed in `main`.
+- **A cloud session** (`CLAUDE_CODE_REMOTE=true`) gets extra lines on how to attach another repository and which script to run first. `forge/CLOUD.md` holds the rest. By rule, whoever starts a cloud session first runs `worklist.py take` in your main checkout. It reserves the cards of that session and pushes them to your repository in a branch whose name begins with `cloud-take/`; the cloud session starts only after that branch has landed in `main`.
 - **Codex** takes its wiring from `.codex/hooks.json`: the start text, the check before a tool call and the snapshot. `AGENTS.md` says they are registered after you review the hooks. The count of wired hooks in the start text does not cover them. There is no hook after a worker launch, so the launch is not journaled by itself. Where the host gives no environment file, the session line says the id was not saved, and commands that write a record, such as `journal.py --event`, need `--session`.
diff --git a/forge/docs/spend.md b/forge/docs/spend.md
index 9db32ba..6dac6a2 100644
--- a/forge/docs/spend.md
+++ b/forge/docs/spend.md
@@ -10,7 +10,7 @@ python -B forge/tools/spend.py
 python -B forge/tools/spend.py --memory <a folder outside git>
 ```
 
-It runs only when you ask. It reads every conversation that Claude Code and Codex keep on the computer, not the copies in the memory folder, so it takes minutes, and a second run costs the
+It runs only when you ask. It reads every conversation in the usual folders of Claude Code and Codex, not the copies in the memory folder, so it takes minutes, and a second run costs the
 same. It prints the path of the page and one line of counts: files, replies, damaged lines. When
 there is no price table, or the price module fails, it also says so, once for each reason. It writes the page and nothing else.
 
@@ -83,6 +83,7 @@ Token counts are not estimates.
 ## What is not counted
 
 - Chats outside Claude Code and Codex.
+- Codex sessions kept in another folder than `.codex` in your home folder, such as those of the critic of another vendor.
 - Cloud sessions, and conversations your host has deleted, unless this project's journal holds their tokens. The page
   shows how many sessions of this project have no count, and adds nothing for them.
 - Damaged lines, and replies with no readable time. Their number is printed.
diff --git a/forge/other-vendor.md b/forge/other-vendor.md
index 2bc8096..1978f4e 100644
--- a/forge/other-vendor.md
+++ b/forge/other-vendor.md
@@ -12,9 +12,9 @@ diff: about 3 minutes, 5 to 7 points of one five-hour window, under 1 point of t
 
 ## What leaves your computer
 
-Your request, the critic's rules, `CLAUDE.md` where the project has one, and each part of a file that the critic opens go
-to the service of Codex's vendor. The home holds the session's record and a log of its calls; with `--out <folder>` a copy
-of that log goes there too. Keep both out of git.
+Your request, the critic's rules, `CLAUDE.md` where the project has one, each part of a file that the critic opens, and the file
+names and lines that its searches find go to the service of Codex's vendor. The home holds the session's record and a log of
+its calls; with `--out <folder>` a copy of that log goes into that folder. Keep the home and that folder out of git.
 
 ## Prepare the machine
 
diff --git a/forge/project/first-page.md b/forge/project/first-page.md
index ca2e544..fbf76e6 100644
--- a/forge/project/first-page.md
+++ b/forge/project/first-page.md
@@ -6,7 +6,7 @@ over what cannot be undone. It keeps its records as files beside your code, in a
 
 ## What it needs
 
-- git
+- git, 2.43 or newer for the check of merges
 - Python 3.12; the check before a push also needs `python -m pip install -r forge/ci-requirements.txt`, run in your
   project once the forge stands there
 - Claude Code or Codex
````
