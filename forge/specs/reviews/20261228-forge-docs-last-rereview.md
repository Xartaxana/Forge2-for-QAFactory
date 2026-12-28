# Review t-11429ZSB: the last round of the forge's pages (4dca4da2b..e366152c5)

Reviewed head e366152c5. Tried on a release built from it (1.0.0-alpha.1) and a project started from that release.

forge/docs/journal.md: verdict: blocker -- a launch line with a secret in its note is written, the page says it is refused (F1) (failure_class: capability)
forge/docs/board.md: verdict: blocker -- with four answered cards the start text names three (F2) (failure_class: capability)
forge/docs/checks.md: verdict: fit_with_fixes -- F3, F4
forge/other-vendor.md: verdict: fit_with_fixes -- F5
forge/docs/product-description.md: verdict: fit_with_fixes -- F6
forge/api.md: verdict: fit_with_fixes -- F7
forge/docs/README.md, close.md, memory.md, road.md, roles.md, session.md: verdict: fit -- each changed sentence matches its rule or code
.claude/skills/session-handoff/SKILL.md: verdict: fit -- the journal and the retro now wait for the next step

## Verdict per edge

- edge 1, true of the code: verdict: blocker -- F1, F2
- edge 2, refusals: verdict: blocker -- F1; the others are met as told
- edge 3, commands: verdict: fit_with_fixes -- F5
- edge 4, no contradiction between pages: verdict: fit -- none found; all twelve read side by side
- edge 5, plain words: verdict: fit_with_fixes -- F4, F5, F7
- edge 6, diagrams: verdict: fit -- 13 of 13 drawn, before the patch and after it
- (Q4) class completeness: walked: each event against the two journal refusals; two and four answered cards; a row, the last row, a moved folder, an added one; all four model names; siblings api.md and other-vendor.md
- (Q5) tests, (Q7) CODE QUALITY: n/a, no code; (Q8) no CR in the pages
- (Q6) DUPLICATION AND CONSISTENCY: none found: the limits, the close, the other vendor, the board's answers compared across pages
- (Q11), (Q12) one road: fit -- no language or project reaches a shared mechanism
- `factory/` lines of forge/project/ROLES.md: n/a -- the diff holds no `factory/` file

probe: none -- pages and one rule line, no new behaviour of code

## Findings

F1, blocks. journal.md, "The code also refuses": "an `accept`, a `reject` or another of these with a value in its note that looks like a secret". The list "these" points to begins with a launch. Run: `--event dispatch` of an issued task with a token-shaped note: written. The same note in `accept`, `reject`, `return`, `escalated`, `defect_found`: refused. The code means it so (`ON_ISSUED`). Patch: the five by name; a launch is not checked.

F2, blocks. board.md, "Questions to you": "The start text of the next session names the unfinished cards that hold an answer." Four answered cards gave `board answers on 4 cards (L-1WSR, L-2WSR, L-3WSR, ...)`; two gave both. Patch: counts them, names at most three.

F3, fix before merge. checks.md, "Known faults": "name the folder's new place first". Done so, the tool refuses again: `basis roots ['src', 'forge/tests'] -> ['lib', 'forge/tests']`, exit 2; the same when a second folder is added to `code`. The page never mentions `basis`. And `--record <id>` alone, as the sentence can be read, exits 2: it goes beside `--update`. Patch: both.

F4, fix before merge. checks.md, job `secrets`: "the commits of the range" -- no page says what the range is. Patch: the commits that a pull request, or a push to `main`, brings.

F5, fix before merge. other-vendor.md, "Run one review": the command uses `$TASK_FILE` and `$SCRATCH`, and the page never says to set them. Run as it stands: `--task: an empty value`, exit 2. Patch: says so.

F6, fix before merge. product-description.md: "`--library <file>` names a copy you have". Another file: `is not mermaid 11.17.2: its sha256 is not the pinned one`, exit 2. Patch: another version is refused.

F7, fix before merge. api.md: four variables "set to `$MODEL_ID`". In bash a variable set and not exported does not reach `claude`. Patch: exported.

## Spot-checks

- Journal: a never-issued number is refused in all six events; a secret in the accept's command refused, in its output `[withheld: ...]` and the accept written; a second accept written; a launch of an accepted task refused; `trail_unchecked` printed at a critic's return and accept.
- Board (port 8791, stopped by pid): "not set" refused; `view`, `view --for owner`, `list` as told; take-over needs a reason and keeps it.
- Hook: `git switch x`, `git add -A`, `git commit -m x` exit 2, `git stash` too on a dirty tree; a commit that names a file passes.
- `ci.py matrix` as on Actions: first push of `main`: `whole=1`; with another default branch: a base, no `whole`.
- other-vendor: seven refusals of exit 2, exit 4 with 10, 12, 13, 23; a link came as its text, a submodule as an empty folder, `eol=crlf` changed nothing.
- api.md: the repository's record measured the mapping for a `haiku` role only; run again on the stand-in service with all four names: each worker asked for the mapped id. The sentence holds.
- `my-check` as written runs; 0 dead links or anchors.

replacement texts: F1 to F7 re-read in place; F1, F2, F5, F6 rest on the runs above; F3 also run with `basis` edited and its lines given (exit 0) and with the last row deleted by hand (`clear` asked); F4 on the matrix run and the workflow's text; F7 on a set and an exported variable; not re-read: none

not established: exits 3 and 5 of the other vendor's command, a real Codex session, `diagrams.py fetch`, `trail_unbacked` and `hung?:` (code read only), a run on GitHub.

## Trail

- Read whole: the ten pages, api.md, other-vendor.md, the skills product-docs and other-vendor, the earlier verdict, diagrams.py, other_vendor.py, codex_arm.py, trail.py. In part: journal.py, ratchets.py, suppress_ratchet.py, ci.py, worklist.py, serve.py, board.js, budget.py, foreign_write.py, session_start.py, the workflow, COORDINATOR.md, three skills.
- Runs, in the scratch folder t-11429ZSB-1: `forge_build.py build`, `start_project.py`, the start hook, the above; `diagrams.py check forge/docs forge/api.md forge/other-vendor.md --library ...`: ten pages `all drawn`, exit 0; without a library exit 2; a broken diagram: its line, exit 1.
- `refs: green`; `complete: named 47 of 74`; `git apply --check` against e366152c5 passes.

## The patch

````diff
diff --git a/forge/api.md b/forge/api.md
index f616f35ba..3a7093754 100644
--- a/forge/api.md
+++ b/forge/api.md
@@ -45,7 +45,8 @@ log out.
   the model named by its exact id and the tools `Read`, `Glob` and `Grep` alone: no file written, no command run.
 - Measured on a stand-in service on 127.0.0.1: a worker whose role file names `haiku` asks your service for Anthropic's
   `claude-haiku-5-5`, whatever `--model` the session has. With `ANTHROPIC_DEFAULT_OPUS_MODEL` and its three siblings
-  (`SONNET`, `HAIKU`, `FABLE` in place of `OPUS`) set to `$MODEL_ID` in terminal 2, all of them ask for your model.
+  (`SONNET`, `HAIKU`, `FABLE` in place of `OPUS`) exported in terminal 2 with the value of
+  `$MODEL_ID`, all of them ask for your model.
 - Not measured: an interactive session.
 
 The effort setting of Claude Code does not reach the model, and an image is replaced by a line of text.
diff --git a/forge/docs/board.md b/forge/docs/board.md
index 6a67e0c4e..4b71962bb 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -69,7 +69,7 @@ The board does not change a card's text, title or state. Tell the session. By ru
 
 A question for you is a card, and it appears under Questions. You type an answer, or pick one of the offered variants where there are some. A preliminary decision has two buttons instead: approve, or send a clarification.
 
-Your answer is saved in `forge/owner-words.yaml`, the record of your words. **It does not close the card.** A plain answer or an approval takes the question off the list; after a clarification, or a variant that means "later", it stays. `worklist.py view` prints answers under the open cards they belong to, `view --for owner` also those of held cards; `list` and `show` print none. The start text of the next session names the unfinished cards that hold an answer. A session that is already running is not told, so tell it that you have answered. To mark a question done, the session has to name a recorded answer or decision.
+Your answer is saved in `forge/owner-words.yaml`, the record of your words. **It does not close the card.** A plain answer or an approval takes the question off the list; after a clarification, or a variant that means "later", it stays. `worklist.py view` prints answers under the open cards they belong to, `view --for owner` also those of held cards; `list` and `show` print none. The start text of the next session counts the unfinished cards that hold an answer and names at most three of them. A session that is already running is not told, so tell it that you have answered. To mark a question done, the session has to name a recorded answer or decision.
 
 ## Who changes what
 
diff --git a/forge/docs/checks.md b/forge/docs/checks.md
index 1c35ca112..9169fe106 100644
--- a/forge/docs/checks.md
+++ b/forge/docs/checks.md
@@ -62,8 +62,9 @@ A new project's jobs, each with what makes it red:
 - `size`: a size over its ceiling, or a new mechanism with no price.
 - `suppress`: a new comment that silences a checker.
 - `vulture`: new unused code.
-- `secrets`: a secret in the commits of the range; on the first push of the main branch, in its whole history. Push
-  `main` first: while another branch is GitHub's default, a first push of `main` is read only in part.
+- `secrets`: a secret in the commits that a pull request, or a push to `main`, brings; on the first push of the main
+  branch, in its whole history. Push `main` first: while another branch is GitHub's default, a first push of `main` is
+  read only in part.
 - `words`: a citation of a record or principle that does not exist.
 - `rule-cuts`: rule text removed without a stated reason.
 - `worklist`: a damaged work list, or a task in it with no priority.
@@ -88,9 +89,11 @@ For a check of your own, write `forge/project/ci-jobs.json`:
 ## Known faults and size limits
 
 A list in `forge/baselines/`, such as `lint.json`, names old faults with reasons; a new project has none. A listed fault
-stands, a new one is red. A row whose fault is gone is red too; the tool's `--update` removes it. The last row goes only
-with `--record <id>` and a commit line `ratchet-raise: <file> clear -- <id>`. A list is not emptied while a folder named in
-`code` is not there: name the folder's new place first. Adding a row to a list that the base already has needs a commit line
+stands, a new one is red. A row whose fault is gone is red too; the tool's `--update` removes it. It takes the last
+row out only with `--record <id>` beside it, and the commit then needs a line `ratchet-raise: <file> clear -- <id>`. The tool
+does not empty a list while a folder named in `code` is not there: name the folder's new place first. A list names the
+folders it was made for in `roots`, under `basis`: when you change them in `code`, change them there too, with a commit
+line `ratchet-raise: <file> basis -- <id>`. Adding a row to a list that the base already has needs a commit line
 `ratchet-raise: <file> <row> -- <id>`, naming a record of your words or of a decision. A brand new list goes in without
 one.
 
diff --git a/forge/docs/journal.md b/forge/docs/journal.md
index 4948f89e8..77f602311 100644
--- a/forge/docs/journal.md
+++ b/forge/docs/journal.md
@@ -55,8 +55,8 @@ The code also refuses, for example:
 - an accept of a task whose branch holds a secret in commits not pushed yet;
 - a launch, an `accept`, a `reject`, a `return`, an `escalated` or a `defect_found` line for a number that was never
   issued;
-- an `accept`, a `reject` or another of these with a value in its note that looks like a secret, or an `accept` with one
-  in its command;
+- an `accept`, a `reject`, a `return`, an `escalated` or a `defect_found` line with a value in its note that looks like a
+  secret, or an `accept` with one in its command (a launch line is not checked for one);
 - a new launch of an accepted task: accepted work is not reopened.
 
 A second `accept` of a closed task is written, and the program says that the task was already closed. When the output of
diff --git a/forge/docs/product-description.md b/forge/docs/product-description.md
index 275919c2c..41c9c37d8 100644
--- a/forge/docs/product-description.md
+++ b/forge/docs/product-description.md
@@ -85,8 +85,8 @@ is already on your computer (Edge, Chrome or Chromium) and names the line of eac
 `diagrams.py draw <page or folder> --out <folder>` also writes a picture of each.
 
 It needs one library file: `diagrams.py fetch` downloads it once and checks it, or `--library <file>` names a copy you
-have. With no library or no browser it judges nothing and exits 2. It does not say whether a picture is easy to read,
-and no hook or CI job runs it.
+have. Another version of the library is refused. With no library or no browser it judges nothing and exits 2. It does not
+say whether a picture is easy to read, and no hook or CI job runs it.
 
 ## What it does not do
 
diff --git a/forge/other-vendor.md b/forge/other-vendor.md
index fc8ae6407..4e0ef1d9d 100644
--- a/forge/other-vendor.md
+++ b/forge/other-vendor.md
@@ -33,8 +33,9 @@ Neither checks that you are signed in.
 
 ## Run one review
 
-The task file is your request to the critic, and holds the spec's path. The commit holds the spec and
-`.claude/agents/critic.md`. The scratch folder is empty or absent, outside the project and the home.
+Set `TASK_FILE` to the path of a text file with your request to the critic; the text holds the spec's path. Set `SCRATCH`
+to the path of a folder that is empty or absent, outside the project and the home. The commit holds the spec and
+`.claude/agents/critic.md`.
 
 ```sh
 python -B forge/tools/other_vendor.py --commit HEAD --spec forge/specs/your-spec.md --task "$TASK_FILE" --slug your-step --scratch "$SCRATCH" --exe "$CODEX" --home "$CODEX_HOME_DIR"
````
