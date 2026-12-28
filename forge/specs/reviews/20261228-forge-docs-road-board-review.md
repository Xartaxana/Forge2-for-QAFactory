# Review t-11399ZSB: road.md, board.md and the README diff of the forge's description

Reviewed head dbfcbaa2251301b1043a0f025fb8777743ccb7a4, cut from d6797ef5a. Tried on a release built from it and a project started from that release (`--chat-language en`), board on ports 8941 to 8944.

forge/docs/README.md (its diff): verdict: fit -- both links resolve; the adapter is named in a release with the part and `null` in one without it
forge/docs/road.md: verdict: blocker -- three arrows of the diagram contradict the rules, and one "only" is false (failure_class: capability)
forge/docs/board.md: verdict: blocker -- "written at once" is false for milestones and place: a person who closes the card loses the choice (failure_class: capability)

## Verdict per edge

- edge 1, no false sentence: verdict: blocker -- F1 to F5
- edge 2, rule or code: verdict: fit_with_fixes -- F6; what the pages call code was refused or allowed as they say in the runs below
- edge 3, a person of another project: verdict: fit -- no product name, no record id; `forge/specs/` is absent in a new project but is named as what the steps leave
- edge 4, one name: verdict: fit_with_fixes -- F7
- edge 5, the diagrams: verdict: blocker -- F1, F8; both render (Mermaid 11.17.2 in headless Edge, no syntax error), as do the four of the other pages
- edge 6, the four defects: verdict: fit -- all four confirmed, below
- (Q6) DUPLICATION AND CONSISTENCY: fit_with_fixes -- the calibration is "weekly" on two pages and "periodic" on board.md (F7)
- (Q7) CODE QUALITY: none found: the diff holds no code
- (Q12) one road: fit -- text only, no shared mechanism touched
- (Q5) tests: n/a -- pages only

## Findings

All are answered by the patch. "Blocks" means before the merge.

F1, blocks. road.md, the diagram.
- `designer --> fix`: after two rejections caused by the spec the rule sends the card to a re-spec, "not to another fix round" (forge/COORDINATOR.md, Escalation and delegation). Now: a builder works from the new spec, then the critic.
- `higher --> fix` for every move up: above the session's own model the work goes to the Architect, who judges it "as a task first, before any further round". Now two arrows.
- `done -- "no" --> fix` skips the record and the ceiling of four rounds, so the loop never reaches the Architect. Now it returns to "The rejection is recorded".

F2, blocks. road.md, "may check a fix itself only after a fit with fixes ... Otherwise a critic reads the fix". The last round is an exception: at the session's level, with only wording or test rows left, the session checks it itself "whatever the verdict's word" (same section). The page's own later paragraph names that case. "Only" is cut, "Otherwise" weakened.

F3, blocks. board.md, "Each of these is written ... at once". Run: a milestone ticked in the card left the file unchanged until its button was pressed; a typed place too. A priority and a dragged row are written at once.

F4, fix before merge. board.md, "To close a question the session has to name a recorded answer". Run: `set <question> --state dropped --reason "not needed"` exits 0. True of "done" only.

F5, fix before merge. board.md, two sentences that say something else than the program.
- The title is listed under what a card "other than a milestone also has". Run: `add --kind milestone` with no title is refused, `title_ru is required`.
- "A new project shows ... on the left ... Epic buttons". Run: a fresh project shows none; a button needs a card in its epic, and the epic map and Questions have none.

F6, fix before merge. Rules with no label: road.md (when a designer writes the spec, the section on faults, the marks on the other vendor's findings, acceptance before the merge, a release on your word) and board.md (`owner-set` on your word). On the other side, `journal.py` does hold that a rejection names its cause; the page did not say so.

F7, fix before merge. "Task" is a numbered piece of work on road.md and a kind of card on board.md, with no word that they differ. "Periodic check" is the "weekly reading" of the other pages.

F8, fix before merge. board.md, the diagram: a question is usually answered while open; run: open to done with `--answer` exits 0. One arrow added.

F9, fix before merge. board.md, two small ones. An area row with only an id and a label turns `project.py check` red (`lacks the field plan`), so the page says "with the same fields". "The same field changed on both sides is a conflict": the same new title on both sides merged clean, so the sentence now gives the case that was run.

## The four defects, and two more

D1 confirmed. Priority "not set" on an open card: `409 refused: a live task card needs a priority`. Fix, tried in scratch: in `forge/board/board.js::show`, first in the loop over `priorities`, `if(k==="none"&&t.priority&&!closed(t))continue;`. The open card then offers P1, P2, P3; a closed card with no priority still shows "not set". With that fix the last sentence on "not set" leaves board.md.

D2 confirmed. In the English project `add` with no title answers `title_ru is required: the plain Russian title the board shows`, and `view` prints two group headings in Russian (for the Architect, for the owner). Fix: `worklist.py::add_checks` says "the plain title the board shows, in the project's chat language" (three rows of forge/tests/test_worklist.py quote the old text); `worklist.py::group_cards` takes its two labels by `chat_language`. Neighbour: approving without a comment stores the Russian word of the button as your words (`serve.py::answer_question`).

D3 confirmed. No rule file, hook or skill sends a session to the answers. Searched, ignoring case: CLAUDE.md, AGENTS.md, forge/COORDINATOR.md, BOOT.md, CLOUD.md, calibration.md, `.claude`, `.codex`, forge/hooks and the pages of forge/project. `worklist.py view` has one hit, about release marks; the control `worklist.py list` has hits in five files. No Python hook names `owner-words.yaml` or its reader (`read_registry`). Fix: one line in forge/COORDINATOR.md, Owner's words and questions: at a start, and before a question is asked again, read `worklist.py view --for owner`. It does not show held cards: an answer on a held card was not printed.

D4 confirmed. An answer about a colour ("Decide later") was taken as the word for another card's priority: `owner-set L-4KZK (W-887QTQ)`, exit 0; an id that does not exist is refused. Code cannot judge the meaning. Fix: `worklist.py::cmd_owner_set` also prints the first line of the cited words, so that a wrong id is seen at once.

D5, new. Ten days after a calibration the board says the next is due in a month (level `normal`, 18.01.2027), while `session_start.py::calibration_text` marks it overdue after seven days. Fix: `board.js::displayCalibration` counts seven days.

D6, a neighbour of D1: a preliminary decision that also carries variants shows them, and an approval sent with one chosen is refused (409; with none chosen, saved). Fix: `board.js::replyForm` shows no variants for a preliminary decision.

## Seam and class notes

class completeness: walked the sibling pages memory.md and session.md for names only, and the rule files the pages tell of; F6 and F7 were walked over every section of both pages.
replacement texts: F1 to F9 re-read in place, the two diagrams rendered again, `git apply --check` clean; not re-read: none. The cases behind them are the runs below. The fixes of D2 to D6 are proposals, not run.
probe: none -- the diff holds pages only.

## Spot-checks

```text
dispatch.py new, same file   held: src/a.txt by t-1KZK (open); task: (not issued: refused)
accept, no run               --run is required: a builder ... has not been run by the acceptor
accept, failing run          refused: the run exited 1; a red run is no witness
accept, a file not claimed   beyond the owns of t-11400KZK (a warning; the accept goes on): beyond.txt
reject, no cause             --cause is required for reject
second counted, no mark      refused; with `converging` written, attempt 2
third, `converging`          refused; with `escalating:` written, attempt 3
later ones                   attempts 4, 5, 6, 7 written: no ceiling in code
set over your value          priority, milestones, number: exit 2, set by the owner
stale board page             409
variant "later", clarify     the question stays; answer, approve: it leaves, the card stays open
view / list / show           answer printed / not printed / not printed
owner-set --by pane          hook exit 2; control `list`: exit 0
linked worktree              refused
busy list                    refused after 10 s
merge                        different cards: clean; two titles for one card: conflict
port taken                   exit 1, Port 8941 is busy
two areas                    switch shown: My product | Site
milestone ticked             ["m1"]; after the button ["m1","m2"]
place typed                  rank 1; after the button rank 2
row dragged                  order changed on the drop
calibration, day 10          board: normal
```

not established: that the `.cmd` file opens a browser (read, not clicked); the GitHub workflow (its triggers read in the generated file; it also runs on `v*` tags); another vendor's review (no session was run).

## Trail

Read whole: the two pages, the README and its diff, product-docs, idea-goal and other-vendor skills, forge/COORDINATOR.md, forge/project/ROLES.md, forge/board/serve.py, answers.py, board.js, index.html. In part: forge/tools/worklist.py, forge/tools/journal.py, forge/tools/start_project.py, forge/hooks/foreign_write.py, forge/hooks/session_start.py, forge/start/ci.yml, the digest file (the board part).
Runs: run1.sh, run2.py, run3.sh, run5.sh, run6.sh, run7.sh, run8.sh, ui.py, ui2.py, mer.py in C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11399ZSB-1; the boards were stopped by pid.

## Patch

The fence has four backticks, since the patch itself holds lines of three.

````diff
diff --git a/forge/docs/board.md b/forge/docs/board.md
index 088f857..5eefaed 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -4,13 +4,12 @@ Where you see the planned work, and what you can change there yourself. The othe
 
 ## The work list and its cards
 
-The work list is one file, `forge/worklist.yaml`, written by the program `forge/tools/worklist.py`. Each entry in it is a **card**. A new project has five kinds of card: task, bug, idea, question and milestone. A **milestone** is a stop on your timeline, such as a first release.
+The work list is one file, `forge/worklist.yaml`, written by the program `forge/tools/worklist.py`. Each entry in it is a **card**. A new project has five kinds of card: task, bug, idea, question and milestone. A **milestone** is a stop on your timeline, such as a first release. A card of the kind task is planned work; the numbered tasks that the session hands to workers are kept apart from it, in the journal, `logs/journal/`.
 
-A card has an id, a full text, where it came from, a state and a history. A card other than a milestone also has:
+A card has an id, a short title, a full text, where it came from, a state and a history, and it can have a note. The board shows the title; open a card to read the rest. The field names of the title and the note end in `_ru`, and the program calls the title Russian, but in a project set to English it takes an English one. A card other than a milestone also has:
 
 - a **feature**: a part of an **epic**, which is a large part of the product. Both are listed in `forge/worklist-rows.yaml`, edited by hand. A new project starts with one of each, to replace with yours;
-- a **priority**: P1 means the goal is not reached without it, P2 noticeably better, P3 desirable;
-- a short title and, if written, a note. These are what you read on the board. Their field names end in `_ru`, and the program calls the title Russian, but in a project set to English it takes an English one.
+- a **priority**: P1 means the goal is not reached without it, P2 noticeably better, P3 desirable.
 
 The states are open, in work, held, done and dropped. Held means waiting for a named condition or a date.
 
@@ -19,6 +18,7 @@ The usual paths of a card:
 ```mermaid
 flowchart TD
   new["Added: open"] -- "a session takes it" --> work["In work"]
+  new -- "a question, answered" --> done
   new -- "it has to wait" --> held["Held"]
   work -- "it has to wait" --> held
   held -- "taken up again" --> work
@@ -53,23 +53,23 @@ The screen text is Russian. A new project shows your product's name as the headi
 | Backlog | unfinished cards in working order, grouped by milestone |
 | Goal tree | unfinished cards under their epics and features |
 | Questions | what waits for your answer, with a count |
-| Epic buttons | narrow the list to the epics you press |
+| Epic buttons | narrow the board, the backlog or the goal tree to the epics you press; an epic with no card has no button |
 
-The board, backlog and goal tree also have a search field, a milestone selector, a line of milestones and buttons P1, P2 and P3 that filter. The top line is about the calibration, the periodic check of how the work went.
+The board, backlog and goal tree also have a search field, a milestone selector, a line of milestones and buttons P1, P2 and P3 that filter. The top line is about the calibration, the weekly reading of how the work went.
 
 ## What you can set
 
 Click an unfinished card to open it. There you can choose its milestones, its priority and its place in the queue. In the backlog you can also drag a row.
 
-Each of these is written into `forge/worklist.yaml` at once, marked as yours. After that `worklist.py set`, the command agents use to change a card, refuses to overwrite that value. The priority list also offers "not set"; for an unfinished card the board refuses it.
+A priority is written when you choose it, and a dragged row when you drop it. Milestones ticked in the card, and a place typed there, wait until you press their button. Each is written into `forge/worklist.yaml`, marked as yours. After that `worklist.py set`, the command agents use to change a card, refuses to overwrite that value. The priority list also offers "not set"; for an unfinished card the board refuses it.
 
-The board does not change a card's text, title or state. Tell the session. When the session writes a priority, milestone or place for you, it uses `worklist.py owner-set` with the id of your recorded words. Code checks that such a record exists, not that it says this. In Claude Code a hook also refuses an agent's shell command that passes itself off as the board (`--by pane`).
+The board does not change a card's text, title or state. Tell the session. By rule, when the session writes a priority, milestone or place on your word, it uses `worklist.py owner-set` with the id of your recorded words. Code checks that such a record exists, not that it says this. In Claude Code a hook also refuses an agent's shell command that passes itself off as the board (`--by pane`).
 
 ## Questions to you
 
 A question for you is a card, and it appears under Questions. You type an answer, or pick one of the offered variants where there are some. A preliminary decision has two buttons instead: approve, or send a clarification.
 
-Your answer is saved in `forge/owner-words.yaml`, the record of your words. **It does not close the card.** A plain answer or an approval takes the question off the list; after a clarification, or a variant that means "later", it stays. `worklist.py view` prints answers under the open cards they belong to; `list` and `show` do not. The board does not notify a session, so tell it that you have answered. To close a question the session has to name a recorded answer or decision.
+Your answer is saved in `forge/owner-words.yaml`, the record of your words. **It does not close the card.** A plain answer or an approval takes the question off the list; after a clarification, or a variant that means "later", it stays. `worklist.py view` prints answers under the open cards they belong to; `list` and `show` do not. The board does not notify a session, so tell it that you have answered. To mark a question done, the session has to name a recorded answer or decision.
 
 ## Who changes what
 
@@ -82,13 +82,13 @@ Your answer is saved in `forge/owner-words.yaml`, the record of your words. **It
 
 ## Areas
 
-One board serves the project. To split it, for example into the product and its website, add a row to `board_areas` in `forge/project/project.json`, and give epics in `forge/worklist-rows.yaml` that area's id. With two or more areas the board shows a switch at the top left.
+One board serves the project. To split it, for example into the product and its website, add a row with the same fields to `board_areas` in `forge/project/project.json`, and give epics in `forge/worklist-rows.yaml` that area's id. With two or more areas the board shows a switch at the top left.
 
 ## Several writers
 
 The board and several sessions can use one file. A save from a board page that is out of date is refused: reload the page. A command that finds another write running waits, and after some seconds is refused as busy. The list is written in the main checkout only: in a linked worktree (a second folder of the repository, for one task) `worklist.py` refuses.
 
-The board does not commit. By rule the session commits the list together with your words. When two branches are merged, the forge's merge rule, set at a session start, joins changes to different cards; the same field changed on both sides is a conflict.
+The board does not commit. By rule the session commits the list together with your words. When two branches are merged, the forge's merge rule, set at a session start, joins changes to different cards; a title given a different text on each side, for example, is a conflict.
 
 ## After an update of the forge
 
diff --git a/forge/docs/road.md b/forge/docs/road.md
index 5898ccb..e96e130 100644
--- a/forge/docs/road.md
+++ b/forge/docs/road.md
@@ -21,7 +21,7 @@ A **spec** is the detailed description of what to build. A **task** is a numbere
 
 The goal document says what will be true when the work is done and how that will be measured. It lists the technical choices the session made itself, and you can cancel them.
 
-A designer is called for when the spec has three or more numbered items or touches three or more files.
+By rule, a designer writes the spec when it has three or more numbered items or touches three or more files.
 
 The order of the steps is a rule. Code holds parts of step 7: `dispatch.py new` gives a task its number, and refuses one that claims a file another open task holds.
 
@@ -37,11 +37,13 @@ These are rules.
 
 ## When the critic finds faults
 
+These are rules, except where code is named.
+
 For the spec of a new idea, the session has the faults corrected and checks them; the critic reads again only if the corrections change the design.
 
 For code, a rejection is recorded with its cause: the spec, the worker's ability, the looking up, or the tools. One for the tools is not counted. A "fit with fixes" that the session agrees with is a rejection too. The fix goes to a fresh worker with the change and the verdict.
 
-The session may check a fix itself only after a "fit with fixes", when the fix does exactly what the verdict asks, adds no new logic, can be compared with a commit of the reviewed state, and the session ranks above the builder. Otherwise a critic reads the fix.
+The session may check a fix itself after a "fit with fixes", when the fix does exactly what the verdict asks, adds no new logic, can be compared with a commit of the reviewed state, and the session ranks above the builder. In most other cases a critic reads the fix.
 
 ```mermaid
 flowchart TD
@@ -52,21 +54,23 @@ flowchart TD
   four -- "yes" --> top["It goes to the Architect or to you"]
   four -- "no" --> bad{"Were two rejections caused by the spec?"}
   bad -- "yes" --> designer["The designer writes the spec again"]
-  designer --> fix["A fresh worker does the fix round"]
+  designer --> rebuild["A builder works from the new spec"]
+  rebuild --> review
   bad -- "no" --> up{"Is it time to move one level up?"}
-  up -- "yes" --> higher["A stronger model takes over"]
-  higher --> fix
+  up -- "yes, up to the session's own model" --> higher["A stronger model takes over"]
+  up -- "yes, above it" --> judge["The Architect first judges the task itself"]
+  higher --> fix["A fresh worker does the fix round"]
   up -- "no" --> fix
   fix --> who{"May the session check this fix itself?"}
   who -- "no" --> review
   who -- "yes" --> done{"Is each fault fixed?"}
   done -- "yes" --> on
-  done -- "no" --> fix
+  done -- "no" --> reject
 ```
 
 By rule, work moves one level up after two failed attempts on one level, or when a worker says the task is beyond it. A second rejection may stay if its fixes are small enough for the session to check itself, or, on the session's own level, if only wording or test rows are left. A third one moves up in any case. The **Architect** is a session on the strongest model, which you switch to.
 
-Code holds a part of this: `journal.py` refuses a second counted rejection unless its note begins with a mark that says which case it is, and a third unless it is marked as moving up. It does not move the work or refuse a fifth round.
+Code holds a part of this: `journal.py` refuses a rejection with no cause, a second counted one unless its note begins with a mark that says which case it is, and a third unless it is marked as moving up. It does not move the work or refuse a fifth round.
 
 ## A critic from another vendor
 
@@ -76,16 +80,16 @@ By rule, a second critic, made by another company than the first, reads at three
 2. a large piece of work, cut into more than four tasks, after its last task is accepted;
 3. a release, before it is published.
 
-It replaces nothing. The session marks each finding as real, false or taste, and fixes the real ones. It runs through a program named in `forge/project/project.json`, and needs the other vendor's tool on a machine. A step that is not run is written down. See [its skill](../../.claude/skills/other-vendor/SKILL.md).
+It replaces nothing. By rule, the session marks each finding as real, false or taste, and fixes the real ones. The critic runs through a program named in `forge/project/project.json`, and needs the other vendor's tool on a machine. By rule, a step that is not run is written down. See [its skill](../../.claude/skills/other-vendor/SKILL.md).
 
 ## How accepted work reaches main
 
-Acceptance comes before the merge. For a builder's task, `journal.py` runs the check command the session names, refuses a failing run and keeps the end of its output. It also warns about changed files that the task did not claim.
+By rule, acceptance comes before the merge. For a builder's task, `journal.py` runs the check command the session names, refuses a failing run and keeps the end of its output. It also warns about changed files that the task did not claim.
 
 By rule, accepted work then goes to `main` soon, in a pull request of one task or a few related ones. No program of the forge opens or merges it. Before a push, a git hook runs some of the checks. The workflow that the forge writes for GitHub runs on pull requests and on pushes to `main` and `release`.
 
 ## Where the road waits for you
 
-It waits for your answers in steps 1 and 3, your yes in step 4, and any later question that only you can answer, such as one about money. A release goes out only on your word.
+It waits for your answers in steps 1 and 3, your yes in step 4, and any later question that only you can answer, such as one about money. By rule, a release goes out only on your word.
 
 By rule, a question to you stops only the work that needs its answer; the rest is started in the same turn that asks. What changes when you are away is on [the overview](README.md).
````
