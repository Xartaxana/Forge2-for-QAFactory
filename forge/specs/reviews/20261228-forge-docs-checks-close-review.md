# Review t-11415ZSB: checks.md, close.md, the fix diff 547b7d612 and the links and skill line of 4dca4da2b

Reviewed head 4dca4da2b. Tried on a release built from it (1.0.0-alpha.1) and four scratch projects started from that release, with a local bare `origin` and the git hooks on.

forge/docs/checks.md: verdict: blocker -- the first table says GitHub refuses a red job; by itself it does not (F1); two more fixes (F2, F3) (failure_class: capability)
forge/docs/close.md: verdict: blocker -- one arrow of the diagram is false from the sixth session on (F4); step 7 lags behind the skill's new line (F5) (failure_class: capability)
forge/docs/product-description.md, journal.md, README.md (547b7d612): verdict: fit -- the commit equals the patch of the earlier verdict byte for byte; nothing new is false
forge/docs/README.md (two links of 4dca4da2b): verdict: fit -- both resolve in the release too
.claude/skills/session-handoff/SKILL.md (one line): verdict: fit_with_fixes -- it closes the hole, and as worded it contradicts the next line (F6)

The patch at the end answers F1 to F7.

## Verdict per edge

- edge 1, no false sentence: verdict: blocker -- F1, F4
- edge 2, rule or code: verdict: fit -- each "by rule" was looked up in its rule file; each claim about code was run or read (Spot-checks)
- edge 3, a person of another project: verdict: fit_with_fixes -- 43 links and the anchor resolve in the tree and in the release; F3 leaves the person with a refused push
- edge 4, one name: verdict: fit -- the names agree; F1 also contradicts the overview ("until then a red run stops no merge")
- edge 5, the diagrams: verdict: blocker -- F4; the other arrows hold, no choice lacks one, 13 of 13 diagrams draw
- edge 6, the fix diff: verdict: fit -- F1 to F6 of the earlier verdict are done as written
- edge 7, the skill line: verdict: fit_with_fixes -- F5, F6; no other rule says it (searched `git status --short` and `session_end` in the skills, COORDINATOR.md, CLAUDE.md; control: point 1 and point 7 are found)
- edge 8, every mechanism on a page: verdict: fit_with_fixes -- F7, the table below
- (Q4) class completeness: the sibling of F4 on session.md is fixed in the patch; F1's siblings (the CI section, the overview, road.md) read, all right
- (Q5) tests: n/a -- pages and one rule line
- (Q6) DUPLICATION AND CONSISTENCY: none found: the push line for the owner's word, the worker's limits and the calibration's seven days are told on two pages each, in one sense
- (Q7) CODE QUALITY, (Q8) line ends: none found: no code; LF as in the files
- (Q11), (Q12) one road: fit -- one place tells what the close commits; no language or project reaches a shared mechanism
- `factory/` lines of forge/project/ROLES.md: n/a -- the diff holds no `factory/` file

probe: none -- pages and one rule line, no new behaviour of code

## Findings

F1, blocks. checks.md, first table, row "On GitHub", column "Refused": "a red job". A red job refuses nothing until the person makes `all-green` required; the workflow only reports, and the overview says so. Patch: a merge is refused once the check is required; red jobs move to "only said".

F2, fix before merge. checks.md, same table, row 1: only "in a dirty main checkout, git commands that can lose work". Run on a clean tree of the main checkout: `git switch x`, `git add -A` and `git commit -m x` are refused too (exit 2, rules b and c); `git stash` passes there and is refused on a dirty tree. The person meets these refusals daily and does not find them in the column "Refused".

F3, fix before merge. checks.md, "For a check of your own, write `forge/project/ci-jobs.json`". Done exactly so: the push is refused, `FAIL size`, `new: mechanism::ci:my-check no complete row`. The price section says a job needs a row, but nowhere the id `ci:my-check`. With a row of that id in `forge/project/mechanisms.json` the push passed; the file `ci-jobs.json` itself needs none (a second row for it is refused as held twice).

F4, blocks. close.md, "The next start gives it a row of its own". Input: seven other sessions within 24 hours. Printed: five rows, then `- and 2 more`. Neighbour: two sessions, two rows. session.md, "Those active in the last 24 hours get a row", has the same fault.

F5, fix before merge. close.md, step 7: "adds the `session_end` line to the journal, then commits and pushes the journal and the retro". The skill now has a commit before that line; the page misses it, and a reader sees the very hole the skill line closed.

F6, fix before merge. session-handoff, point 7: "What points 2 to 6 wrote ... commit and push it before the `session_end` line". Point 6 writes the retro and point 2 writes journal lines, while the next line, and session-retro step 6, commit both after `session_end`. An agent that obeys the first cannot obey the second as written. Patch: the journal file and the retro file wait for the next step.

F7, fix before merge. Mechanisms of the digests that stand on no page; the patch adds a sentence for ten of them. Two are left without a ready text, since I ran neither: the `hung?:` line (session.md) and the trail check at an accept (journal.md).

## Edge 8: mechanism | page or missing

| Mechanism | Page |
|---|---|
| start text, its order and size limit, rules read by hand, dispatch form printed, compaction, snapshot, limits and cut, Codex and cloud | session.md |
| sweep of worktrees, old processes, neighbours, merge driver set at a start | session.md |
| line `hung?:` about a call that hangs | missing: session.md; no ready text |
| words, decisions, replacing, principles, search, transcript copies, no masking | memory.md |
| ids with the session's three letters | shown in samples only; enough |
| history moved to `forge/archive/` | missing: memory.md; in the patch |
| `words.py promote`, `ties.py` | the forge's own development, no page |
| cards, states, epics, priority, milestones, owner-set, board, answers, areas, merge of the list | board.md |
| take-over of a card another session holds | missing: board.md; in the patch |
| publication of the board's data on the web | this project alone, no page |
| eight steps, shorter roads, fix rounds, four-round ceiling, one level up, other vendor, merge | road.md |
| owner away, release, `start_project.py`, optional parts | README.md |
| rules for a fork, a repeated failure, a trial (skill `evidence`) | missing: road.md; in the patch |
| roles, models, dispatch and its refusals, two builders, ROLES.md | roles.md |
| goal of six writing builders | missing: roles.md; in the patch |
| hand-back `decomposable:` | missing: roles.md; in the patch |
| work on a model weaker than the Lead's (`lead_degraded`) | half on roles.md; the journal event missing; in the patch |
| journal, life of a task, proof, rejects, defect found later | journal.md |
| scan of the task's branch for secrets at an accept | missing: journal.md; in the patch |
| events `ask_owner`, `dispatch_skipped`, `escalated` | missing: journal.md; in the patch |
| trail check of a critic's or a scout's report | missing: journal.md; no ready text |
| the critic's trial of breaking new code (`mutate_once.py`) | missing: checks.md; in the patch |
| hooks of Claude Code, git hooks, CI jobs, lists of known faults, size limits, price of a mechanism, test rules | checks.md |
| what to do at a passed size limit (skill `boot-diet`) | missing: checks.md; in the patch |
| `axes:` and `tier:` lines of a commit, `tlc`, carry, Go jobs | the forge's own development or this project, no page |
| four procedures of a product's description, its commands | product-description.md |
| close, retro, calibration | close.md |
| role exams | the forge's own development, no page |
| two halves, keys of `project.json`, the project's own tables beside the forge's | project.md, written after phase 3 |

## Diagram arrows

- checks.md, moments: commit no and yes, push no and yes (runs); a branch with no pull request starts no CI, main, release and `v*` do (`on:` of the workflow the start writes); `all-green` red when the list or a job fails (its script). Refusal: a raise line given, or no reason taken (runs).
- close.md, missed close: `session_end` last gives no row; no line, no name; within 24 hours a row (F4); older, `older sessions without session_end: 1`. Calibration: `unknown -- no journal`; `none ever ran -- overdue`; five minutes under and over seven days give `6 days ago` and `7 days ago -- overdue`.

## Spot-checks

- Push, in the page's order: no `forge/remote.json`; another remote; a `local/` branch; a branch holding local-only history; a secret; a folder of measurements with no clearance; a tag `v1`: each refused with a `door:` line. `gates: ok (1 checks)` at a commit.
- `core.hooksPath` unset with an own `.git/hooks/pre-commit`: it ran before the start and not after. `.husky` set: `hooksPath wrong: .husky`, left as it was.
- A new project, `ci.py --local`: `clone`, `crap`, `suppress` print `not judged` and pass; `vulture`, run alone, says the same and exits 0; `tests`, `vulture` and `product-docs` are left out at a push. `src` named with the three words: `lint` and `vulture` red on an unused import.
- Lists: a new list needs no line; an added row does; a stale row is red, `--update` removes it; the last row it does not remove.
- Limits: a higher one with no line, exit 1; with a decision, `wants word`, exit 1; with a record of the person's words, exit 0. Over the limit, exit 1.
- A retired job: red with no `retire-job:` line, green with it. A secret pushed past the hook: `FAIL secrets` for the range.
- `session_end` accepted with a task unjudged and with no retro; refused with no note and with no `--by`. `calibrated` with the note `x`: written.
- `retro.py` write, check, missing, sum as the table says. `calibration.py --since` prints counts; the new project names it.

snag: the output of an accept's check command is stored in the journal unmasked: a value shaped like a secret, printed by `--run`, stood in the accept line of a trial, while the scan reads only the branch's commits -> the commit hook then refuses that journal -> scan the stored tail before it is written.

replacement texts: F1 to F7 re-read in place; run with one neighbour each: F2, F3, F4, the secret scan, the take-over, the four events; read against their rule only: the archive, six builders, `decomposable`, `evidence`, `boot-diet`, `mutate_once.py`; not re-read: none

not established: a merge refused by GitHub (no repository there was touched; the overview's own sentence is the ground); an Actions run; the hooks inside a live Claude Code or Codex session; a shallow clone and a clone with no `main` (code read only).

class completeness: axes and neighbours walked: magnitude (sessions, days), empty input (no journal, no list, no note), clean and dirty tree, each table row against its section.

## Trail

- Read whole: checks.md, close.md, the seven other pages, README.md, the skills product-docs, session-handoff and session-retro, the nine digests, the earlier verdict, `pre-push`, `pre-commit`, `ci.py`, `ci-jobs.json`, `forge/TESTING.md`. In part: `size_ratchet.py`, `ratchets.py`, `session_start.py`, `foreign_write.py`, `retro.py`, `journal.py`, `words.py`, COORDINATOR.md, calibration.md, CLOUD.md.
- Runs, in the scratch folder t-11415ZSB-1: `forge_build.py build`, `start_project.py`, the start hook, the commands above, pushes to local bare repositories, `mer.py` (`blocks 13 svgs 13 title ['OK'] syntax errors 0`, before the patch and after it).
- After the patch, in a clone: `refs.py check` green; `complete --data forge/forge-docs.json`: `named 46 of 72`, before it 43; `git apply --check` against 4dca4da2b passes.

## The patch

````diff
diff --git a/.claude/skills/session-handoff/SKILL.md b/.claude/skills/session-handoff/SKILL.md
index 0d86ba33e..3eff47b0a 100644
--- a/.claude/skills/session-handoff/SKILL.md
+++ b/.claude/skills/session-handoff/SKILL.md
@@ -55,7 +55,7 @@ start reads, the close-out verifies. The outcome is a short report against point
 
 - Outcome: a short report against points 1-6 (OK or FAIL for each, and what was done).
 - A FAIL is fixed BEFORE the session closes, never written down as "later".
-- What points 2 to 6 wrote (a carrier, a fix) came after the commit of point 1: `git status --short` once more, commit and push it before the `session_end` line.
+- What points 2 to 6 changed (a carrier, a fix) came after the commit of point 1: `git status --short` once more, commit and push it before the `session_end` line; the journal file and the retro file wait for the next step.
 - Then `journal.py --event session_end --by <lead|architect>`, and after it the commit (`git commit -m <msg> -- <paths>`) and push of the session's journal file and retro file (logs/journal/*.jsonl and logs/retro/*.md are not git-ignored): that commit and push is the session's very last act.
 
 ## Detector
diff --git a/forge/docs/board.md b/forge/docs/board.md
index 3bc63c1b8..08b07ac5d 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -86,7 +86,7 @@ One board serves the project. To split it, for example into the product and its
 
 ## Several writers
 
-The board and several sessions can use one file. A save from a board page that is out of date is refused: reload the page. A command that finds another write running waits, and after some seconds is refused as busy. The list is written in the main checkout only: in a linked worktree (a second folder of the repository, for one task) `worklist.py` refuses.
+The board and several sessions can use one file. A save from a board page that is out of date is refused: reload the page. A command that finds another write running waits, and after some seconds is refused as busy. A card that one session has in work is refused to another, unless that one takes it over with a reason, which the history keeps. The list is written in the main checkout only: in a linked worktree (a second folder of the repository, for one task) `worklist.py` refuses.
 
 The board does not commit. By rule the session commits the list together with your words. When two branches are merged, the forge's merge rule, set at a session start, joins changes to different cards; a title given a different text on each side, for example, is a conflict.
 
diff --git a/forge/docs/checks.md b/forge/docs/checks.md
index 902a5ef55..6a180f85a 100644
--- a/forge/docs/checks.md
+++ b/forge/docs/checks.md
@@ -19,10 +19,10 @@ flowchart TD
 
 | Moment | Looked at | Refused | Only said or recorded |
 |---|---|---|---|
-| While an agent works | its tool calls | a write into a folder you list as protected (a new project lists none); in a dirty main checkout, git commands that can lose work, such as `git stash`; a worker past its limit of tokens or time | warnings near a limit; a record of worker launches |
+| While an agent works | its tool calls | a write into a folder you list as protected (a new project lists none); in the main checkout, `git switch`, `git add -A` and a `git commit` that names no files; there too, while changes are not committed, git commands that can lose work, such as `git stash`; a worker past its limit of tokens or time | warnings near a limit; a record of worker launches |
 | At a commit | staged files | a secret | warnings |
 | At a push | what is pushed | the steps below | warnings, for example about a page not edited |
-| On GitHub | the pull request or push | a red job | measurements with no ceiling |
+| On GitHub | the pull request or push | a merge while `all-green` is red, once you make that check required | red jobs; measurements with no ceiling |
 
 The first row is Claude Code; Codex has fewer hooks. A hook that cannot judge a call can let it through.
 
@@ -81,7 +81,8 @@ For a check of your own, write `forge/project/ci-jobs.json`:
 [{"id": "my-check", "command": "python -B tools/t.py", "card": "none", "state": "built", "local": false}]
 ```
 
-`"local": false` leaves it out at a push. Removing the job later needs a commit line `retire-job: my-check -- <reason>`.
+`"local": false` leaves it out at a push. The job also needs a row with the id `ci:my-check`, or the job `size` is red: see
+[the price of a mechanism](#the-price-of-a-mechanism). Removing the job later needs a commit line `retire-job: my-check -- <reason>`.
 
 ## Known faults and size limits
 
@@ -92,7 +93,9 @@ the list. Adding a row to a list that the base already has needs a commit line
 one.
 
 `forge/budgets.json` limits the size of the rule files and of `forge/BOOT.md`, among others. By rule a higher limit
-waits for you. Code asks for the same line with a record of your words; a decision is refused.
+waits for you. Code asks for the same line with a record of your words; a decision is refused. By rule, a passed limit is
+answered first by moving or joining text, and a rule is cut to fit only on your word: see
+[its skill](../../.claude/skills/boot-diet/SKILL.md).
 
 ## The price of a mechanism
 
@@ -105,7 +108,8 @@ is not counted unless its folder has the word `mechanism` in `code`.
 
 By rule (`forge/TESTING.md`), tool code is tested, text is not. An expected value comes from the spec, a rule or your
 word, never from the code under test. A branch has no more test lines than code lines. The `size` job prints both counts and
-does not judge them.
+does not judge them. By rule a critic also breaks new code on purpose, at most three times, to see whether a test fails
+(`mutate_once.py`).
 
 ## What no program checks
 
diff --git a/forge/docs/close.md b/forge/docs/close.md
index a4df66ff6..17667b1be 100644
--- a/forge/docs/close.md
+++ b/forge/docs/close.md
@@ -20,7 +20,7 @@ The full checklist is [the handoff skill](../../.claude/skills/session-handoff/S
 | 4 | Checks size limits, and that the files named by `forge/BOOT.md` and the start text exist | rule; `size_ratchet.py` checks sizes when run |
 | 5 | Stops its own background processes or names them, and copies the conversation if you have a memory folder | rule |
 | 6 | Writes the retro | rule; `retro.py` counts part of it |
-| 7 | Reports to you, adds the `session_end` line to the journal, then commits and pushes the journal and the retro | rule; `journal.py` refuses a `session_end` with no note or no name of who closed |
+| 7 | Reports to you, commits and pushes what steps 2 to 6 changed, adds the `session_end` line to the journal, then commits and pushes the journal and the retro | rule; `journal.py` refuses a `session_end` with no note or no name of who closed |
 
 The `session_end` line proves little. In a trial `journal.py` accepted it from a session with a task still unjudged, and from one with no retro file.
 
@@ -33,7 +33,7 @@ flowchart TD
   ended -- "no" --> wrote{"Did it write any journal line?"}
   wrote -- "no" --> unseen["The neighbour lines do not name it"]
   wrote -- "yes" --> day{"Was the last one within 24 hours?"}
-  day -- "yes" --> row["The next start gives it a row of its own"]
+  day -- "yes" --> row["The next start lists it: five rows at most, then a count"]
   day -- "no" --> count["The next start only counts it among older sessions"]
 ```
 
diff --git a/forge/docs/journal.md b/forge/docs/journal.md
index b3d5bf484..2128d4d66 100644
--- a/forge/docs/journal.md
+++ b/forge/docs/journal.md
@@ -13,7 +13,9 @@ a reject's cause or an accept's check run.
 new line. The files are not in `.gitignore`: once committed, they are in git.
 
 `dispatch.py new` writes the line that issues a task. In Claude Code a hook writes the line for a launch. By rule
-the session records the return, the acceptance and the rejection with `journal.py`.
+the session records the return, the acceptance and the rejection with `journal.py`. By rule it also records, for
+example, a question to you (`ask_owner`), a worker's job it did itself (`dispatch_skipped`), a move one level up
+(`escalated`) and work on a model weaker than the Lead's (`lead_degraded`).
 
 ## The life of a task
 
@@ -50,6 +52,7 @@ The code also refuses, for example:
 
 - a builder's accept with no `--run`;
 - an accept with no `--by`, or a reject with no `--cause`;
+- an accept of a task whose branch holds a secret in commits not pushed yet;
 - a launch line for a number that was never issued;
 - a new launch of an accepted task: accepted work is not reopened.
 
diff --git a/forge/docs/memory.md b/forge/docs/memory.md
index c69aa6006..53e94ca78 100644
--- a/forge/docs/memory.md
+++ b/forge/docs/memory.md
@@ -29,7 +29,7 @@ A new answer is a new record that names the old one in `supersedes`. The old one
 
 A principle is one line with a number, such as `P101`. The general ones come with the forge; by rule yours start at 101. `words.py check` fails when `forge/BOOT.md`, for example, cites a number that neither file has.
 
-By rule, goal documents (a short plan of a new idea, which you approve) and specs (what exactly to build) stand in `forge/specs/`. See [the goal document skill](../../.claude/skills/idea-goal/SKILL.md).
+By rule, goal documents (a short plan of a new idea, which you approve) and specs (what exactly to build) stand in `forge/specs/`. See [the goal document skill](../../.claude/skills/idea-goal/SKILL.md). By rule, history such as an old plan or an applied draft moves to `forge/archive/`.
 
 ## Past conversations
 
diff --git a/forge/docs/road.md b/forge/docs/road.md
index c6a5a580d..0200812de 100644
--- a/forge/docs/road.md
+++ b/forge/docs/road.md
@@ -35,6 +35,8 @@ These are rules.
 - **A part of an approved plan** gets no new goal document either.
 - **A bug whose cause is unclear** goes to a critic before the session starts debugging it itself.
 
+At an open choice, a repeated failure or a trial before a design, the agents follow [these short rules](../../.claude/skills/evidence/SKILL.md).
+
 ## When the critic finds faults
 
 These are rules, except where code is named.
diff --git a/forge/docs/roles.md b/forge/docs/roles.md
index 2995b05f1..616701edd 100644
--- a/forge/docs/roles.md
+++ b/forge/docs/roles.md
@@ -106,13 +106,14 @@ held: src/app.py by t-1ABC (open) -- accept or reject t-1ABC if it is done or de
 
 The check happens when the task is issued. In a new project a builder that writes into another file is not stopped at
 that moment. When the branch is accepted, `journal.py` prints the changed paths beyond them, as a warning. A worktree
-of its own for each builder is a rule.
+of its own for each builder is a rule. So is the goal of six builders writing at once when there is parallel work.
 
 ## A worker's limits
 
 By default a worker is warned at 250,000 tokens of context or 48 minutes, and cut at 400,000 tokens or 60 minutes. The
 numbers stand in `forge/caps.json`; [the session page](session.md) says what a cut worker can still do. By rule it hands
-back what is done and what is not, a fresh worker gets the rest, and unfinished work is not accepted as done.
+back what is done and what is not, a fresh worker gets the rest, and unfinished work is not accepted as done. By rule, a task too large for
+the limits, or made of independent parts, comes back with a proposal of how to split it.
 
 ## Your project's own lines for a role
 
diff --git a/forge/docs/session.md b/forge/docs/session.md
index edae16add..6180190bc 100644
--- a/forge/docs/session.md
+++ b/forge/docs/session.md
@@ -41,7 +41,7 @@ The snapshot is named, and its contents are not printed. If no start text appear
 ## Unfinished work, other sessions, old processes
 
 - An open task was issued and is not yet accepted or rejected. `RESULT PENDING` means the worker's return is journaled and nobody has judged it. `PREPARED` means an id was issued and no launch is recorded.
-- Other sessions are those whose journal does not end with a `session_end` line. Those active in the last 24 hours get a row with their open tasks.
+- Other sessions are those whose journal does not end with a `session_end` line. Those active in the last 24 hours get a row with their open tasks, five rows at most; the rest are counted.
 - An old process is one whose command names a folder of the project and that is more than two hours old (by default; `forge/hooks/limits.json`). The start lists them and stops nothing.
 
 ## What the start changes on disk
````
