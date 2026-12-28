# Review t-11405ZSB: memory.md, roles.md, and the fix diff of road.md and board.md

Reviewed head 369a79e3101affaf199fdd6d6aa8aa4fb21017dd. Tried on a release built from it and a project started from that release (`--chat-language en`), with its own home, transcripts invented for the trial and its own `memory-archive`.

forge/docs/memory.md: verdict: fit_with_fixes -- F1 to F5; what is copied, from where and when is told as it runs
forge/docs/roles.md: verdict: fit_with_fixes -- F6 to F9; model names, table and samples match the files and the runs
forge/docs/road.md (fix diff): verdict: fit_with_fixes -- F10, one arrow of the critic's own earlier patch skips a step
forge/docs/board.md (fix diff): verdict: fit_with_fixes -- F11, one clause of the critic's own earlier patch is false

No finding blocks by itself; all are to be fixed before the merge. The patch below answers all of them.

## Verdict per edge

- edge 1, no false sentence: verdict: fit_with_fixes -- F1, F2, F4, F6, F7, F11
- edge 2, a rule called a rule: verdict: fit_with_fixes -- F5, F9
- edge 3, a person of another project: verdict: fit -- no product name, no record id; the links of both pages resolve in the release; `forge/specs/` is absent at first and is named as what the work leaves
- edge 4, one name: verdict: fit_with_fixes -- F1 (memory.md and board.md named different writers of `forge/owner-words.yaml`); worktree, journal, calibration, launch, limits agree with README, session and journal pages
- edge 5, the diagrams: verdict: fit_with_fixes -- F3, F10; the diagrams of all four pages render before and after the patch (4 blocks, 4 svg, 0 syntax errors)
- edge 6, roles and models: verdict: fit_with_fixes -- all twelve names equal the files; F6, F7, F8
- edge 7, what is copied: verdict: fit_with_fixes -- F2; the rest confirmed by the runs
- (Q6) DUPLICATION AND CONSISTENCY: fit -- the limits and the start are told by a link to session.md, repeated only as numbers that agree
- (Q7) CODE QUALITY: none found: the diff holds no code
- (Q12) one road: fit -- text only, no shared mechanism touched
- (Q5) tests: n/a -- pages only

The fix diff `dbfcbaa22..bd9f35d25` equals the earlier patch line for line (its added and removed lines compared, no difference).

## Findings

memory.md

F1, fix before merge. Table: owner-words.yaml is written by "the session, with `words.py`". The board writes it too when a question is answered there: `forge/board/serve.py` runs `words.py add`. board.md says so already.

F2, fix before merge. "A password or key said in a talk stays readable". True, but it leaves the reader thinking only of talk. Run: what a command printed is in the copy as well, unmasked. An invented key said in the talk came back whole from the copy and from a search.

F3, fix before merge. Diagram. Every saying led to a record, while the text above says that a yes to one act gets none: the arrow is labelled. "It sees what was said and decided" promised more than a search gives: two of the runs below miss or cut.

F4, fix before merge. Two loose sentences.
- "some quoted in Russian": all 90 records of kind `word` in `forge/forge-words.yaml` hold Cyrillic in `words` (counted by script over the shipped file; the 24 decisions hold none in `text`).
- The searchable text "covers conversations held in" the checkout: a run marked `sdk-cli` in the checkout was left out of the text (and is in the copies). Now "you held".

F5, fix before merge. "yours start at 101" is a rule: an own line `P55` passed `words.py check`, exit 0.

roles.md

F6, fix before merge. "The session has one of two roles." On a model weaker than the Lead's it is neither (forge/COORDINATOR.md, Tiers and roles: a session below lead).

F7, fix before merge. Two sentences wider than the program.
- "Nothing stops a builder from writing outside its files": in a new project true (hook exit 0, also for a neighbouring folder); with that folder in `protected_roots` the same write is refused.
- "The forge's programs do not refuse a worker because of its model": true of a launch (a builder launched as `opus` passed both hooks and was journaled). The two optional programs named on the same page do compare models: `forge/tools/other_vendor.py` refuses a verdict file that names another one, and the `api` part refuses a reply from another one.

F8, fix before merge. "Changing a model" tells the person to edit the Architect's line and does not say that this switches nothing: by rule the Architect is the session itself, switched by the person, and the line says which model counts.

F9, fix before merge. Rules with no label: what the Architect does first; that the launch text goes into the launch.

road.md, board.md (both are sentences of the previous verdict)

F10, fix before merge. After two rejections caused by the spec the arrow led from the designer straight to a builder. A draft passes the session's acceptance before any task uses it (`.claude/agents/designer.md`, first line).

F11, fix before merge. "open a card to read the rest", after a list that ends in "where it came from, a state and a history". Run: the board's data holds the text and the note; the history note and the source are not in it, though they are in the store and in `worklist.py show`.

## Seam and class notes

class completeness: F1 and F6 walked over README, session, journal and board pages for the same names: they agree. F2 walked over README ("Passwords and keys said in a conversation stay readable in its copy"): true as it stands, not changed. F7 walked over README ("What it does not do"): not a universal, true.

replacement texts: F1 to F11 re-read in place, diagrams rendered again, `git apply --check` clean against 369a79e31; not re-read: none. Each stands on a run below with one neighbour, except F6, F8, F9 and F10, which quote rules.

probe: none -- the diff holds pages only.

snag, a defect of the product and not of a page: `journal.py` takes the highest `t-<n>` found anywhere in the journal text, the folder of an accept's check run included. In the scratch project, whose path holds `t-11405ZSB-1`, the task after `t-2` became `t-11406` -> numbers jump in a project whose path holds such a word -> read only the field `task`.

## Spot-checks

```text
find, no folder              records; "no conversations kept: ... is absent"; exit 0
find, --en alone             refused: missing --ru; exit 2
FORGE_MEMORY, absent folder  refused
folder inside a repository   refused
start, no folder             makes none
start in a linked worktree   copies nothing
start in the main checkout   9 archived: 8 Claude Code files, 1 Codex file
second start within 20 h     a new transcript was not copied
in the copies                talk, tool call and output, a worker's transcript, a folder
                             outside the parent, the invented key; not in: api-request line
in the searchable text       garden, a neighbouring repository, the parent folder, Codex;
                             not in: a folder with no repository, a repository one level
                             deeper, a folder elsewhere, sdk-cli, worker, tool call, output
original and text removed    the search made the text again from the copy
a word standing in a spec    nothing found
--limit 1                    cut: 2 records, 2 conversations
words.py add                 future date, no session, linked worktree, second replacement
                             of one record: each refused; invented words: added
words.py check               P999 in BOOT.md: red; own P101 cited: green once its line stands
dispatch.py new, page sample issued, t-1; the same file again: held: src/app.py by t-1 (open)
fields left out              missing: non-goals, handoff, edges, DoD, siblings, test
ROLES.md, critic, 150 lines  6000 bytes printed, then [cut: 70 more lines]; the line
                             under Worker duties is not printed
launch label                 `builder: t-1 app`: dispatch line written; no task: not written
accept                       beyond the owns (a warning; the accept goes on): extra.txt
reject                       no cause: refused; second, no mark: refused; `converging`:
                             attempt 2; third, `converging`: refused; `escalating:`: attempt 3
start_project                other_vendor_adapter: forge/tools/codex_arm.py
```

Control for the negative rows: the same search found the other marks.

not established: that `claude -p` marks its transcript `sdk-cli` (the mark itself was tried); a real Codex or cloud session; the switch of a model inside a running host.

## Trail

Read whole: the given pages but board.md, README.md, session.md, journal.md, the product-docs skill, forge/tools/memory.py, forge/tools/archive.py (to its main), forge/tools/start_project.py, forge/hooks/dispatch_line.py, both hosts' settings and hook files, the front matter of the five role files, the model lines of the six Codex files, forge/caps.json, the earlier verdict. In part: forge/COORDINATOR.md, forge/CLOUD.md, forge/api.md, board.md, forge/tools/words.py, forge/tools/dispatch.py, forge/tools/other_vendor.py, forge/tools/codex_arm.py, forge/hooks/foreign_write.py, forge/hooks/session_start.py, forge/board/serve.py, forge/board/board.js.
Runs: mk.py, edit.py, mer.py (copied) and the project `work/garden` in C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11405ZSB-1; its board ran on port 8951 and was stopped by pid. The worktree is clean; the real archive and port 8733 were not touched.

## Patch

The fence has four backticks, since the patch itself holds lines of three.

````diff
diff --git a/forge/docs/board.md b/forge/docs/board.md
index 5eefaed..3bc63c1 100644
--- a/forge/docs/board.md
+++ b/forge/docs/board.md
@@ -6,7 +6,7 @@ Where you see the planned work, and what you can change there yourself. The othe
 
 The work list is one file, `forge/worklist.yaml`, written by the program `forge/tools/worklist.py`. Each entry in it is a **card**. A new project has five kinds of card: task, bug, idea, question and milestone. A **milestone** is a stop on your timeline, such as a first release. A card of the kind task is planned work; the numbered tasks that the session hands to workers are kept apart from it, in the journal, `logs/journal/`.
 
-A card has an id, a short title, a full text, where it came from, a state and a history, and it can have a note. The board shows the title; open a card to read the rest. The field names of the title and the note end in `_ru`, and the program calls the title Russian, but in a project set to English it takes an English one. A card other than a milestone also has:
+A card has an id, a short title, a full text, where it came from, a state and a history, and it can have a note. The board shows the title; open a card to read its text and its note. The field names of the title and the note end in `_ru`, and the program calls the title Russian, but in a project set to English it takes an English one. A card other than a milestone also has:
 
 - a **feature**: a part of an **epic**, which is a large part of the product. Both are listed in `forge/worklist-rows.yaml`, edited by hand. A new project starts with one of each, to replace with yours;
 - a **priority**: P1 means the goal is not reached without it, P2 noticeably better, P3 desirable.
diff --git a/forge/docs/memory.md b/forge/docs/memory.md
index d9f01a8..c69aa60 100644
--- a/forge/docs/memory.md
+++ b/forge/docs/memory.md
@@ -4,7 +4,7 @@ A new session of the agent does not remember the last one. What carries over sta
 
 | What | Where | Who writes it |
 |---|---|---|
-| Your words and the decisions | `forge/owner-words.yaml` | the session, with `words.py` |
+| Your words and the decisions | `forge/owner-words.yaml` | the session, and the board when you answer there, both with `words.py` |
 | Records that come with the forge | `forge/forge-words.yaml` | the forge's authors |
 | Tasks, bugs, ideas, open questions | `forge/worklist.yaml` | the agents and you, with `worklist.py` or the board |
 | General principles | [forge/PRINCIPLES.md](../PRINCIPLES.md) | the forge's authors |
@@ -23,11 +23,11 @@ By rule, the session writes your words down as you said them, then the decision.
 
 A new answer is a new record that names the old one in `supersedes`. The old one stays, and search marks it as replaced. A second replacement of the same record is refused.
 
-`forge/forge-words.yaml` holds records of the forge's own history, some quoted in Russian. `words.py` and the search read them beside yours. Each record names its scope, what it is about, and by rule one of another scope is listed, not applied.
+`forge/forge-words.yaml` holds records of the forge's own history; the words quoted there are Russian. `words.py` and the search read them beside yours. Each record names its scope, what it is about, and by rule one of another scope is listed, not applied.
 
 ## Principles, goal documents and specs
 
-A principle is one line with a number, such as `P101`. The general ones come with the forge; yours start at 101. `words.py check` fails when `forge/BOOT.md`, for example, cites a number that neither file has.
+A principle is one line with a number, such as `P101`. The general ones come with the forge; by rule yours start at 101. `words.py check` fails when `forge/BOOT.md`, for example, cites a number that neither file has.
 
 By rule, goal documents (a short plan of a new idea, which you approve) and specs (what exactly to build) stand in `forge/specs/`. See [the goal document skill](../../.claude/skills/idea-goal/SKILL.md).
 
@@ -40,8 +40,8 @@ Claude Code and Codex write each conversation into a file on your computer. The
 What goes in:
 
 - The copies are compressed transcripts of Claude Code and Codex on this computer, **of other projects too**. Tool output is in them; some of the host program's service lines are dropped.
-- The text in `text/` is made when you search. It holds what you and the agent said, without tool calls and their output. It covers conversations held in your checkout's parent folder or in a git repository standing directly in it, so a neighbouring project can turn up.
-- **A password or key said in a talk stays readable** in the copy and in the text, and a search can print it. Nothing masks it.
+- The text in `text/` is made when you search. It holds what you and the agent said, without tool calls and their output. It covers conversations you held in your checkout's parent folder or in a git repository standing directly in it, so a neighbouring project can turn up.
+- **A password or key stays readable**: one said in a talk, in the copy and in the text, where a search can print it; one that a command printed, in the copy. Nothing masks it.
 
 A copy stays when the original transcript is removed.
 
@@ -51,14 +51,14 @@ A copy stays when the original transcript is removed.
 
 ```mermaid
 flowchart TD
-  said["You say something in the chat"] --> record["By rule the session writes a record"]
+  said["You say something in the chat"] -- "a decision, a no, a condition" --> record["By rule the session writes a record"]
   said --> transcript["Claude Code or Codex saves the conversation"]
   record --> words["forge/owner-words.yaml, a file in git"]
   words --> find["A later session searches with memory.py find"]
   transcript --> folder{"Is there a memory folder?"}
   folder -- "yes" --> find
   folder -- "no" --> none["The conversation is not searched"]
-  find --> later["It sees what was said and decided"]
+  find --> later["It sees the records and talks that match"]
 ```
 
 ## The search
diff --git a/forge/docs/road.md b/forge/docs/road.md
index e96e130..c6a5a58 100644
--- a/forge/docs/road.md
+++ b/forge/docs/road.md
@@ -54,7 +54,7 @@ flowchart TD
   four -- "yes" --> top["It goes to the Architect or to you"]
   four -- "no" --> bad{"Were two rejections caused by the spec?"}
   bad -- "yes" --> designer["The designer writes the spec again"]
-  designer --> rebuild["A builder works from the new spec"]
+  designer --> rebuild["Once the session accepts the new spec, a builder works from it"]
   rebuild --> review
   bad -- "no" --> up{"Is it time to move one level up?"}
   up -- "yes, up to the session's own model" --> higher["A stronger model takes over"]
diff --git a/forge/docs/roles.md b/forge/docs/roles.md
index 909f2e7..2995b05 100644
--- a/forge/docs/roles.md
+++ b/forge/docs/roles.md
@@ -5,8 +5,9 @@ such as rule, code, worktree and journal are explained in [the overview](README.
 
 ## The roles
 
-The session has one of two roles. By rule it reads which from the model it actually runs on. The **Lead** plans, hands
-out tasks and accepts the results. The **Architect** is the same session on the strongest model.
+By rule the session reads its role from the model it actually runs on. The **Lead** plans, hands out tasks and accepts
+the results. The **Architect** is the same session on the strongest model. On a model weaker than the Lead's it is,
+by the same rule, neither.
 
 | Role | What it does | What it may write | What it never does | Claude Code | Codex |
 |---|---|---|---|---|---|
@@ -28,9 +29,12 @@ tools: the scout's, for example, are Read, Glob and Grep.
 | The Lead's | `model` in `.claude/settings.json` | `model` in `.codex/config.toml` |
 | Any other role's | the `model:` line in `.claude/agents/<role>.md` | `model` in `.codex/agents/<role>.toml` |
 
-A running session keeps the old definition of a role, the rules say, so start a new session after a change. The
-forge's programs do not refuse a worker because of its model; comparing what ran with what is set is part of the weekly
-calibration, a rule. A cloud session takes its own model from neither file: see [forge/CLOUD.md](../CLOUD.md).
+The Architect's line does not switch your session. By rule it says which model counts as the Architect; you switch to it
+yourself.
+
+A running session keeps the old definition of a role, the rules say, so start a new session after a change. A
+worker launched on another model is not refused; comparing what ran with what is set is part of the weekly calibration,
+a rule. A cloud session takes its own model from neither file: see [forge/CLOUD.md](../CLOUD.md).
 
 ## Optional parts with another model
 
@@ -44,8 +48,8 @@ in `forge/api.md`, including what was not measured.
 
 Switch the model of your session when you bring a new idea, when the weekly calibration is due, or when the Lead says
 that a question has gone up to the Architect, for example a conflict between two rules. By rule the Lead writes it into
-the work list, goes on with other work and tells you. The Architect takes what needs it first, then says that the
-rest is better done as the Lead.
+the work list, goes on with other work and tells you. The Architect, by rule too, takes what needs it first, then says
+that the rest is better done as the Lead.
 
 ## How a task reaches a worker
 
@@ -89,7 +93,7 @@ DoD: `python -B src/app.py`; ...
 duties: one verification run after your last edit, ...
 ```
 
-These lines go into the launch itself. By rule the launch label starts with the role and names the task, as in
+By rule these lines go into the launch itself, and the launch label starts with the role and names the task, as in
 `builder: t-1ABC ...`. In Claude Code a hook reads that label and records the launch in the journal.
 
 ## Two builders at once
@@ -100,9 +104,9 @@ Give each its own files. While one task is open, `dispatch.py new` refuses anoth
 held: src/app.py by t-1ABC (open) -- accept or reject t-1ABC if it is done or dead ...
 ```
 
-The check happens when the task is issued. Nothing stops a builder from writing outside its files while it works. When
-the branch is accepted, `journal.py` prints the changed paths beyond them, as a warning. A worktree of its own for each
-builder is a rule.
+The check happens when the task is issued. In a new project a builder that writes into another file is not stopped at
+that moment. When the branch is accepted, `journal.py` prints the changed paths beyond them, as a warning. A worktree
+of its own for each builder is a rule.
 
 ## A worker's limits
 
````
