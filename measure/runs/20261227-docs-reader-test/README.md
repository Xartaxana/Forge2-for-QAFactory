# Reader test of the factory overview (27.12.2026)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

The first success number of `forge/specs/20261226-product-docs-plan.md` (phase 0): a reader who opens only the overview answers the five control questions from the page alone.

## Method

- The reader: a fresh scout on the scout's bound model, one per run, with no other context of the product.
- Given: one file, `factory/README.md`, read once, whole; no other Read, no Glob, no Grep (the trail check of `journal.py --event return` met one file name in each transcript).
- "The page does not say" is a valid answer. The reader also names, in a line `unclear:`, any sentence that can be read two ways.
- An answer counts when it answers the question from the page and nothing in it contradicts the page; each was read against the page by the coordinator of the session (the Architect).

## The five questions

1. What is the product for, and how does it differ from an agent that is given one request?
2. Which steps does a request go through, from the person's words to the answer?
3. Where does the product stop and ask the person?
4. What does it store in the project, and where?
5. What does it not do and not guard?

## Result

| Run | Task | Page at | Answered from the page | "The page does not say" | Unclear sentences named | Seconds |
|---|---|---|---|---|---|---|
| 1 | t-11147ERL | 0e5ad1eb (before the review's fixes) | 5 of 5 | 0 | 2 | 11 s |
| 2 | t-11150ERL | f9534f61 (after the fix round) | 5 of 5 | 0 | 2 | 16 s |

Carrier of tokens and seconds: the task notification of each launch (`subagent_tokens`, `duration_ms`).

The count is five of five in both runs, so the fix round the plan allows for a count under five was not needed for the count. The fix round that did run was the critic's (`forge/specs/reviews/20261227-product-docs-first-pages-review.md`); run 1's two unclear sentences went into it as finding F10 and both were imprecise against code. Run 2 is the run on the fixed page.

What the test does not show: that the answers are true of the product. Run 1 answered five of five from a page that then held six false or misleading statements; the reader repeated them faithfully (for example that `stop` at a dead end leads back into the work, as the diagram drew it). The reader test measures whether the page answers the questions; the critic measures whether the page is true.

Run 2's unclear sentences: "in the modes where nobody is asked, it ends" (what "it" is) and the reach of an `allow` across branches. Both are settled in the commit that follows the re-review; see the pull request text.

## Run 1, the reader's answers, verbatim

> <!-- scout t-11147ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->
>
> Reading test of factory/README.md, one file read whole, nothing else opened. No edits made, so no verification run. No journal.py accept or reject run; no verdict given beyond the answers below.
>
> 1. What is the product for, and how does it differ from an agent that is given one request?
> Section "What it is for": the product runs a testing or quality-engineering request in a set way, not in one go. An agent with the project's tools could take the request as one piece of work. The program adds: splitting the work into steps, each with a written brief handed to a fresh-context helper (a stage); gates that check form between steps but not meaning; craft pages of testing technique copied into the request folder; a request record and a journal; project knowledge collected once by onboarding; stops that wait for the person; ceilings on time and steps; and a local dashboard of usage.
>
> 2. Which steps does a request go through, from the person's words to the answer?
> Section "How a request goes": the agent in the chat saves the person's words to a file, starts the request, and does what the program prints. The first step is a planner that picks a route: `answer` (planner alone, written to answer.md), `work` (planner, then one worker whose account is the result), or `work_checked` (planner, worker, up to two checkers in turn, then a final-answer agent). Onboarding is a separate one-step request started with `--onboard`, and an ordinary request is refused until the project is onboarded. A gate that fails sends the step back once; a second failure stops a plan at a dead end, while other steps record remaining problems as debts and go on. The page also says that if a helper agent cannot be started, the step may be done by the agent itself, which must say the stages were not independent.
>
> 3. Where does the product stop and ask the person?
> Section "Where it stops and asks you": it stops for a question from a step that only the person can answer; for permission to write files matching a pattern (allow or deny, kept in `.light-factory/opened.jsonl`); at a dead end (retry or stop); at a ceiling of 20100 seconds of work or 110 steps (go_on or stop); for changed files outside allowed places at the end of a request (keep or undo); and when other unfinished requests exist. A waiting request can go on without the answer (`without`). Mode is set by FACTORY_MODE: in `comparison` or `night` nobody is asked, so a dead end stops the request. The page also says the factory can be stopped at any time with `factory stop`.
>
> 4. What does it store in the project, and where?
> Section "What it stores in your project, and where": everything lives under `.light-factory` in the project root. This includes the installed program copy (`factory/`), the install digest, each request folder `free/<id>/` (words, plan, briefs, work account, checks, questions, craft-page and knowledge copies, row log), the journal `requests/journal.jsonl`, `knowledge.yaml`, `ceilings.jsonl`, `opened.jsonl`, `reply.md`, `stopped.json`, `collect/`, and `dashboard/` with `index.html`. What the request itself makes (reports, bug files, tests) goes where the request, the person or the project say; evidence with no named place goes to `evidence/` in the request record. The page says no tracker is contacted.
>
> 5. What does it not do and does not guard?
> Section "What it does not do and does not guard": it installs no hook and does not intercept the agent's own tool calls, so nothing blocks a write or shell command when it happens; changed files are checked only at the end of a request, and only if git is present. A stop does not interrupt an agent already working; the program does not check who lifts a stop. The program makes no network call (the page says nothing about what agents reach with their own tools), starts no agent, runs no test, and does not touch the product. It does not check that steps were run by separate agents. Gates check form, not meaning. Secret detection is pattern-based only. The dashboard shows list price, not a bill, and a model without a rate shows `unmeasured`. The "story route" is marked not built.
>
> unclear:
> - Section "Where it stops and asks you", the line about changed files: "for those in no place you opened and none the plan names for the results" can be read as "files in no opened place and in no plan-named results place" (my reading) or as two separate exemptions.
> - Section "How a request goes", the line "A step that left no record file is handed out once more without using that one return" can be read as a re-handout that does not count against the one return, or as a step that is re-run in addition to a failed gate.
>
> Trail: Read /home/user/Forge2-for-QAFactory/factory/README.md (whole, one call). No other reads, no Glob, no Grep.
>
> Not done: nothing skipped from the page. Did not open the linked docs/free-request.md or START.md, as the task forbids other reads, so anything they would add is outside this answer.

## Run 2, the reader's answers, verbatim

> <!-- scout t-11150ERL, final message verbatim, saved by the coordinator of session 1e5c3234 on 27.12.2026 -->
>
> Reading test t-11150ERL, scout. Answers come from the one page only.
>
> 1. What is the product for, and how does it differ from an agent that is given one request?
> Heading: "What it is for". The product is a program, `factory`, plus shipped files, that has the agent carry a testing or quality-engineering request out in a set way. It splits the work into steps: the program writes a brief per step, and a helper agent with a fresh context runs it (a stage). Between steps a gate checks that the left files are complete and well formed, but does not judge whether they are right. It also adds craft pages, a request record and journal, project knowledge collected by onboarding, stops that wait for the person's answer, ceilings on time and steps, and a local dashboard. The page says an agent with the project's tools "could take that as one request and do it in one go"; the difference is the list of additions above, and the page makes no claim about better results.
>
> 2. Which steps does a request go through, from the person's words to the answer?
> Heading: "How a request goes". The agent in the chat saves the person's words to a file and starts the request. The first step is a planner, which picks one route and says why: `answer` (the planner alone, answer written to `answer.md`), `work` (the planner, then one worker whose last message is the answer), or `work_checked` (the planner, a worker, up to two checkers in turn, then a last agent that writes the final answer). Onboarding is a separate one-step request run once with `--onboard`, and an ordinary request is refused until the project is onboarded. A gate that finds a problem sends the step back once; if the plan's form is still wrong, the request reaches a dead end. If the agent cannot start a helper, it may do the step itself and must say the stages were not independent.
>
> 3. Where does the product stop and ask the person?
> Heading: "Where it stops and asks you". It stops for: a question from a step (answer in own words or the offered word); permission to write matching files (`allow` or `deny`); a dead end (`retry` or `stop`); a ceiling, by default 20100 seconds of work or 110 steps handed out (`go_on` or `stop`); files changed outside the allowed places at the end (`keep` or `undo`); open questions left after the work is finished; and a new start while other requests are unfinished. Onboarding asks at most ten questions in one turn by default. In `comparison` or `night` mode (set by `FACTORY_MODE`) nobody is asked: a dead end stops the request, and in `night` a ceiling still waits for the person.
>
> 4. What does it store in the project, and where?
> Heading: "What it stores in your project, and where". Paths are relative to the project root, in the folder `.light-factory`. The table lists: `factory/` (installed copy of the program), `install.json` (digest), `.gitignore`, `free/<id>/` (one request: words, plan, briefs, work account, checks, questions, replies, craft-page and knowledge copies, row log), `requests/journal.jsonl` (journal of requests and tickets), `knowledge.yaml` (project knowledge as history of events), `ceilings.jsonl`, `opened.jsonl` (allowed or denied write places), `reply.md`, `stopped.json`, `collect/`, and `dashboard/` (the page `index.html` and related files). What a request produces goes where the request, the person or the project says; evidence with no named place goes to `evidence/` in the request record. A ticket is a grouping name, and no tracker is contacted.
>
> 5. What does it not do and not guard?
> Heading: "What it does not do and does not guard". It installs no hook and does not intercept the agent's tool calls, so nothing blocks a write or shell command when it happens; changed files are looked for only at the end of a request, which needs git, and it does not see git-ignored files or files outside the repository. A stop does not interrupt a running agent, and the program does not check who lifts a stop. The program makes no network call, starts no agent, runs no test and does not touch the product, and does not check whether steps were really run by separate agents. Gates check form, not meaning. Secret patterns are checked, but files are not cleaned, so answers and agent output are stored as given. The dashboard is not a bill (a model with no rate shows `unmeasured`). Only the free request flow is built; a second fixed flow for whole stories is not.
>
> unclear: Line 30 of the page: "A gate that finds a problem sends the step back once. If the plan's form is still wrong after that, the request stops at a dead end (below); in the modes where nobody is asked, it ends." The word "it" can refer to the request or to the dead end. Also line 82 ("An `allow` holds for later requests on the same git branch too (on every branch when asked at the onboarding)") can be read as covering either the onboarding answer or the later requests.
>
> Verification: no edits were made, so no verification run was due. I ran no journal.py command, with or without accept or reject, and I wrote no accept or reject verdict; no verdict on any journal entry is given here.
>
> Trail: one Read of /home/user/Forge2-for-QAFactory/factory/README.md, whole. No Glob, no Grep, no other Read, no writes.
>
> Not done: nothing else was opened, by design. Answers rely only on the page, so any fact about the repository outside it is absent here, as the test requires.
