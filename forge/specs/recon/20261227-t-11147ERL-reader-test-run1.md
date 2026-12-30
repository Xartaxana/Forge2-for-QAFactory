<!-- scout t-11147ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->

Reading test of factory/README.md, one file read whole, nothing else opened. No edits made, so no verification run. No journal.py accept or reject run; no verdict given beyond the answers below.

1. What is the product for, and how does it differ from an agent that is given one request?
Section "What it is for": the product runs a testing or quality-engineering request in a set way, not in one go. An agent with the project's tools could take the request as one piece of work. The program adds: splitting the work into steps, each with a written brief handed to a fresh-context helper (a stage); gates that check form between steps but not meaning; craft pages of testing technique copied into the request folder; a request record and a journal; project knowledge collected once by onboarding; stops that wait for the person; ceilings on time and steps; and a local dashboard of usage.

2. Which steps does a request go through, from the person's words to the answer?
Section "How a request goes": the agent in the chat saves the person's words to a file, starts the request, and does what the program prints. The first step is a planner that picks a route: `answer` (planner alone, written to answer.md), `work` (planner, then one worker whose account is the result), or `work_checked` (planner, worker, up to two checkers in turn, then a final-answer agent). Onboarding is a separate one-step request started with `--onboard`, and an ordinary request is refused until the project is onboarded. A gate that fails sends the step back once; a second failure stops a plan at a dead end, while other steps record remaining problems as debts and go on. The page also says that if a helper agent cannot be started, the step may be done by the agent itself, which must say the stages were not independent.

3. Where does the product stop and ask the person?
Section "Where it stops and asks you": it stops for a question from a step that only the person can answer; for permission to write files matching a pattern (allow or deny, kept in `.light-factory/opened.jsonl`); at a dead end (retry or stop); at a ceiling of 20100 seconds of work or 110 steps (go_on or stop); for changed files outside allowed places at the end of a request (keep or undo); and when other unfinished requests exist. A waiting request can go on without the answer (`without`). Mode is set by FACTORY_MODE: in `comparison` or `night` nobody is asked, so a dead end stops the request. The page also says the factory can be stopped at any time with `factory stop`.

4. What does it store in the project, and where?
Section "What it stores in your project, and where": everything lives under `.light-factory` in the project root. This includes the installed program copy (`factory/`), the install digest, each request folder `free/<id>/` (words, plan, briefs, work account, checks, questions, craft-page and knowledge copies, row log), the journal `requests/journal.jsonl`, `knowledge.yaml`, `ceilings.jsonl`, `opened.jsonl`, `reply.md`, `stopped.json`, `collect/`, and `dashboard/` with `index.html`. What the request itself makes (reports, bug files, tests) goes where the request, the person or the project say; evidence with no named place goes to `evidence/` in the request record. The page says no tracker is contacted.

5. What does it not do and does not guard?
Section "What it does not do and does not guard": it installs no hook and does not intercept the agent's own tool calls, so nothing blocks a write or shell command when it happens; changed files are checked only at the end of a request, and only if git is present. A stop does not interrupt an agent already working; the program does not check who lifts a stop. The program makes no network call (the page says nothing about what agents reach with their own tools), starts no agent, runs no test, and does not touch the product. It does not check that steps were run by separate agents. Gates check form, not meaning. Secret detection is pattern-based only. The dashboard shows list price, not a bill, and a model without a rate shows `unmeasured`. The "story route" is marked not built.

unclear:
- Section "Where it stops and asks you", the line about changed files: "for those in no place you opened and none the plan names for the results" can be read as "files in no opened place and in no plan-named results place" (my reading) or as two separate exemptions.
- Section "How a request goes", the line "A step that left no record file is handed out once more without using that one return" can be read as a re-handout that does not count against the one return, or as a step that is re-run in addition to a failed gate.

Trail: Read /home/user/Forge2-for-QAFactory/factory/README.md (whole, one call). No other reads, no Glob, no Grep.

Not done: nothing skipped from the page. Did not open the linked docs/free-request.md or START.md, as the task forbids other reads, so anything they would add is outside this answer.
