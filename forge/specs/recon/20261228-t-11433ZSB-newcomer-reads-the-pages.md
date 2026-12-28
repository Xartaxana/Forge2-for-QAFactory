# A newcomer reads the forge's ten pages (t-11433ZSB, L-707ZSB)

The scout's final message, as it came. Tree: C:/QAFactory/forge2-wt/docs-pages at fb17714df.

Reading of the ten pages in C:/QAFactory/forge2-wt/docs-pages/forge/docs, as a newcomer. Page names are file stems.

1. Idea to merge (road): Tell the session the idea. If it changes how the product works or is built, it asks you what you mean and writes a goal document. You say yes or correct it. A designer writes the spec when it is large (three or more numbered items or files). A critic reads the spec, then tasks are issued. A builder writes code in its own worktree on branch w/<task>. A critic reviews where judgment is needed. The check command runs, the session accepts, and the work goes to main in a pull request, by rule. No program opens or merges it. You are asked in steps 1 and 3 (answers, clashes with the code), at your yes in step 4, and on later questions only you can answer, such as money (README, road).

2. Tomorrow (session): A new session keeps nothing from the last one. A start hook prints BOOT.md, the hook state, the last journal line, the newest snapshot, open tasks, other sessions and old processes (session). The session must then read BOOT.md and COORDINATOR.md itself, by rule. Decisions are found with `memory.py find` (memory).

3. End of day (close): Say you are stopping, or ask for a close. The session commits and pushes, closes its tasks in the journal, writes what only the chat knows into files, and writes a retro. No program runs the close. If you just close the window, what is already in files stays. What only the chat held is not written by any close (close).

4. Refused push (checks): Read the refusal: it prints what it found and a `door:` line with the way out. The pages list the push refusals: a remote other than origin in forge/remote.json, a secret, a release tag or branch without an owner-word line, and failing CI jobs. `--no-verify` skips the git hooks, not CI (checks). The pages do not say whether `--no-verify` is allowed as practice.

5. Priority that agents keep (board, README): Set it on the board: click the card, choose the priority. A priority is written when chosen and marked as yours. `worklist.py set` then refuses to overwrite it. The session may write on your word with `worklist.py owner-set`; code checks only that a record exists (board, README).

6. Your answer on the board (board): The answer is saved in forge/owner-words.yaml. It does not close the card. A plain answer or approval takes the question off the list. The next session start counts cards with answers. A session already running is not told; you must tell it.

7. A builder says "done" (journal, road, checks): Before the work counts, the session must accept it with a journal line. For a builder the accept needs `--run`: the program runs the command, refuses a failing run, and keeps the command, exit code and output tail. A critic is owed where judgment is needed, and always for data schema, money and the core product (road). Held by code: the run, the refusal, the record. Rule: the critic, who may accept, and the order. The program does not judge that the command was right.

8. Change a rule or size limit (checks, roles, board): Raising a size limit in forge/budgets.json waits for your word; code asks for a line with a record of your words, and a decision is refused. A rule is cut to fit only on your word (checks). Models are changed in .claude/settings.json and the role files (roles). The pages do not say who may edit a rule text itself.

9. Add my own check (checks): Write forge/project/ci-jobs.json with id, command, card, state and local. Give the job a row `ci:my-check` in a mechanisms file, or the `size` job is red. The row needs what it protects, origin, cost, who pays, detector and skip-stop. A script of yours counts only if its folder has the word `mechanism` in `code`. The pages do not say which mechanisms file the row goes in.

10. Product description (product-description): The description is an overview with diagrams plus one page per capability, named by the data file in `docs_data` in forge/project/project.json (null in a new project). Agents keep it true by rule: whoever changes code edits the page in the same commit, and a critic and weekly scouts check it. Code lists items, compares generated blocks, names misses and runs the CI job `product-docs`. To check a diagram run `python -B forge/tools/diagrams.py check <page or folder>`. It needs a browser and a library from `diagrams.py fetch`, and exits 2 without them. Nothing runs it automatically.

11. Left out (README, checks, product-description, session, memory): The api part and the other-vendor part may be left out. Without other-vendor the session writes that the second-vendor review was skipped. Without a memory folder past conversations are not searched. Without the git hooks path set, push checks do not run. With docs_data null the docs job passes without judging. Without secret-patterns.yaml the commit hook refuses. The pages do not list every loss.

12. Accepted and later wrong (journal): Add a `defect_found` line under the accepted task's number, with a note starting with the role and a colon. The old accept stays. A new launch of an accepted task is refused, so the fix is a new task.

13. Stays on my computer vs GitHub (memory, board, journal, checks, README): Stays local: the memory-archive folder, outside any git repository, with conversation copies that keep passwords readable; the board, which answers only on 127.0.0.1; the search text. Goes to GitHub: committed files such as the journal, worklist and owner-words, which are in git once committed, and the commits pushed to the origin in forge/remote.json. CI reads those commits. The pages do not say what the optional api part sends to its provider.

14. Weekly reading (close, roles, README): The calibration is run by the Architect, a session on the strongest model, which you switch to yourself. Nothing schedules it. The start text marks it overdue after seven days, then the session tells you once and opens a card for the Architect.

unclear:
1. board.md, "A plain answer or an approval takes the question off the list" beside "It does not close the card": reads as the card closes or the question only leaves the Questions list.
2. road.md, "A second rejection may stay if its fixes are small enough...": "stay" could mean the rejection stands or the task stays open.
3. roles.md, "On a model weaker than the Lead's it is, by the same rule, neither.": "it" could mean the session or the Architect.
4. journal.md, "a second counted one unless its note begins with a mark that says which case it is": the page never names this mark.
5. README.md, "Code also stops a push of a tag ... and of anything to another address ..., when the pushed commit carries no line": the "when" may govern all three cases or only the tags.
6. README.md, "This needs a program for it, named in forge/project/project.json when the part other-vendor came with the release": the "when" clause may attach to the program or to the project file.
7. close.md, "What only the chat held ... was not written by any close" beside "the forge searches it only if you have a memory folder": reads as lost, or as kept but unsearched.
8. checks.md, "Push `main` first: while another branch is GitHub's default, a first push of `main` is read only in part": reads as an instruction or as a warning.
9. checks.md, "The job also needs a row with the id `ci:my-check`": which mechanisms file holds it is not named.
10. session.md, "a linked worktree is removed, and normally its branch": "normally" is not defined.

(b) Words used before explained: Architect (road, used at step "the Architect or to you" before its definition); Codex, CI, dispatch, session_end, ratchet, owner-word, your words (used in README before memory.md explains them), Mermaid. Explained: hook, worktree, journal, rule, code holds, card, epic, feature, milestone, snapshot, compaction, RESULT PENDING, all-green.

(c) Missed most: how the forge files get into my repository in the first place. README says a copy into a project is "not built" and that start_project.py needs the forge files already present, and gives no first step for a new repository.

Trail: C:/QAFactory/forge2-wt/docs-pages/forge/docs/README.md, road.md, session.md, close.md, board.md, roles.md, checks.md, memory.md, product-description.md, journal.md (all ten read in full with Read; no search run; no file outside the folder read; no page changed).

Not done: no page cross-checked against the repository (out of scope by non-goal). The pages' linked skills, COORDINATOR and budgets files were not opened, so questions that depend on them are answered from the pages' own text only.
