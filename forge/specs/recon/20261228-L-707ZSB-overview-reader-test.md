# The overview page read by a reader who knew nothing (t-11375ZSB, page at 2cfcd19e0)

Digest for t-11375ZSB (scout). Page read: C:/QAFactory/forge2-wt/t-11372ZSB/forge/docs/README.md. Links on the page were not followed. Other files were not opened.

Trail: Read C:/QAFactory/forge2-wt/t-11372ZSB/forge/docs/README.md (whole file, 134 lines). No content searches were run. The MCP connector instructions in the context were not used for this task.

Answers, from the page alone:

1. What is this for, and is it for me?
Page: "The forge is a set of rules and small programs for building a product with AI coding agents. It is for a person who has a product to build, wants agents to plan, write and review it, and wants to keep the say over what is meant and over what cannot be undone." Page also: "It is written in Python and keeps its records as files beside your code, in a git repository. It is wired into Claude Code (`.claude/`) and, in part, into Codex (`.codex/`)." The page describes this audience and does not say who it is not for. Whether it suits me is a judgment I am not giving here.

2. An idea for a new feature, step by step.
- "You bring an idea" -> "Does it change how the product works or how it is built?"
- yes: "The session asks you what you mean" -> "It writes a short goal document" -> "Do you say yes?" -> yes: "A spec is written, by a designer when it is large" -> "A critic reads the spec" -> "A task is issued".
- no: "no: a small edit, or a part of an approved plan" -> "A task is issued" (goes straight to the task).
- "A builder writes the code in its own worktree" -> "Does accepting it need judgment?"
- yes: "A critic reviews it" -> "Is it fit?" -> yes: "The session accepts it"; no: "A fix round" -> back to "Does accepting it need judgment?".
- no judgment needed: "The session accepts it" directly.
- "It is merged into main".
Sent back at: the yes question, where "no, correct it" returns to the goal document; the fit question, where "no" goes to "A fix round"; and any rejected result, which "is recorded with a cause". The diagram returns a fix round to the judgment question, not to the builder; the page does not say whether a builder redoes the work. The page does not show a branch for a critic who rejects a spec.

3. Which things am I asked to decide, and which does a program hold?
Table "Where you decide":
- "What an idea means" | "rule: the session asks before it designs"
- "Whether the goal is right" | "rule: your yes is written into the goal document"
- "Priority of work" | "code: `worklist.py set` does not overwrite a priority recorded as yours"
- "A release" | "rule: published only on your word"
- "Spending money, changing host settings, narrowing what you asked" | "rule"
Page also: "Code also stops a push of a release tag or release branch, and a push to a remote other than `origin`, when the commit carries no line `owner-word: «your words» YYYY-MM-DD`. It checks that the line is there, not who typed it." So the push gate is code, and it checks presence only. Code holds, per the page, also: "A task gets its number from `dispatch.py`. It refuses a task that claims a file another open task already holds." and "`journal.py` runs it, refuses a failing run, and records the command and the end of its output. It does not judge whether that was the right command." Page on the order of the road: "The order of this road is a rule." "That a worker does not accept its own work, and when a critic is owed, are rules."

4. Where to look.
- What is waiting to be done: "Tasks, bugs, ideas, open questions | `forge/worklist.yaml`, written by `worklist.py`". Also: "The board shows the work list: run `python -B forge/board/serve.py` and open the address it prints."
- What I decided last week: "Your words and the decisions taken | `forge/owner-words.yaml`, written by `words.py`". Records that come with the forge: "`forge/forge-words.yaml`". The page does not state dates for these entries, apart from the owner-word line format.
- What was said in an earlier conversation: "Past conversations | a folder `memory-archive` beside your checkout, outside git". "`memory.py find` searches the records and the conversations." The page also says "Past conversations are kept once you make the `memory-archive` folder."

5. An existing project, used today.
Can do: "Where the forge's files already stand in a git repository, `start_project.py` writes your project's data file, its pages and its empty records, and refuses when one of them is already there."
Cannot do (listed as "What it does not do"): "Copy itself into your project (not built)." "Update a copy already in your project (not built)." "Build a release of itself (not built)." "Open or merge a pull request." "Come with a CI workflow for your repository."
Must bring: "Before the first commit you bring a table of secret patterns, and before the first push you write `forge/remote.json`."

6. Stopping for the day.
Page: "When you stop for the day, the session writes down what only the chat knows, commits and pushes its work, closes its tasks in the journal and writes a short look back at what got in the way. `retro.py` counts part of it from the journal. No program runs at the end of a session: you say that you are stopping, or ask it to close." What I do: say that I am stopping, or ask it to close. The page lists no other step for me. The page says this is a rule.

unclear: "the session" is used for the chat I talk to, for "the coordinating session, in your main checkout", and for "The session accepts it", and the page does not say these are one thing; "away" in "When you are away" is not defined, nor how the forge knows I am away; "Priority of work" is listed as code but the text says only "does not overwrite a priority recorded as yours", with no account of how it is recorded; "A release" is "rule: published only on your word" in the table while the next paragraph says code stops a release-tag push, so it is unclear which holds it; "a push to a remote other than `origin`" could mean every such push is stopped or only those without the owner-word line; "Passwords and keys said in them are not removed" could mean the forge deletes nothing or that the stored text keeps secrets unredacted; "A new answer that replaces an old one is a new record naming the old one" does not say whether the old record is kept or hidden; "Records that come with the forge itself" does not say how these differ from "Your words"; "Goal documents, specs, reviews | `forge/specs/`, by rule" does not say which rule; "Does accepting it need judgment?" does not say who judges; "the check before a push leaves out some jobs" does not say what the check is; "the check command" for a builder's task is not said; "the start text says when the last one was more than seven days ago" does not say which start text; "a critic from another vendor ... when your project has such a program set up" does not say what sets one up; "not built" is used on four lines without a definition; "worktree", "journal", "spec", "fix round", "compacted" (in "before a session's memory is compacted"), "milestones" and "CI workflow" are used without explanation; "Where the forge's files already stand" does not say how they get into a repository in the first place; "in a git repository" is not defined beyond this phrase.

missing: the command line to run start_project.py and what it needs installed (Python version, git, Claude Code or Codex); how a new idea is entered into the session (only "You bring an idea" is said, with no channel); the format of a check command and how one is chosen; what a goal document contains; whether a fix round sends the work back to the builder; who judges "judgment" and what a critic review is for; what "away" means and how the forge detects it; what the board's address is (it is only said to be printed) and how the board's Russian-language screen text affects use; what "the start text" is; where the memory-archive folder comes from and what goes into it; what a release is and how one is published; whether any of this works without Claude Code or Codex; the cost or time of a step.

Not done: the linked files (CLAUDE.md, COORDINATOR.md, idea-goal SKILL.md, calibration.md, session.md, BOOT.md, the board, the start script) were not opened, as the brief required; so the answers reflect only what this page says, and any rule it points to is unchecked. No verdict on the page's style was given, as instructed.
