# Reader probe: the release README 1.3.0 against the five control questions (t-11133DJU, 27.12.2026)

The one probe of the plan `forge/specs/20261226-product-docs-plan.md` (its section on mismatches, "Пробы до дизайна"). A scout was given one file, the README of the public release repository Xartaxana/AIQAFactory at version 1.3.0 (78 lines, 9,478 bytes, fetched 26.12.2026 by `gh api repos/Xartaxana/AIQAFactory/readme`), and the five control questions of the plan's success section; it opened no other file. Its final message follows verbatim. Result read by the Architect: four questions answered from the page, one partly (q4); the order of steps in q2 is the reader's reading of the sentence order, the page does not number them, and the page has no diagram.

Cost: [private] subagent tokens, one tool use, 26 s (the task notification of the run).

## The scout's final message

**Answers**

**q1. What is the product for, and how does it differ from a coding agent given one request?**
It is a test factory that works inside your project and your coding agent. The page says it "splits the request into stages, gives each stage tested craft and what it knows about your project, has the result checked by independent checkers, and answers with a verdict, the defects found and what stayed unchecked." It is "built for sizeable projects, where the answer must stand on evidence." The difference is stated as cost and scale: it "takes longer and costs more than one agent with one prompt," and "For a small question ask your agent directly." The page gives no further comparison of result quality.

**q2. Which steps does a request pass from the person's words to the answer? Name them in order.**
The page does not number the steps. Read in the order of its sentences, the steps are:
1. Onboarding, once before the first request: the factory "reads the project, asks what it could not find, and keeps the answers with their source" (line 8).
2. The person's request is split into stages: "You ask for testing in your own words; the factory splits the request into stages" (line 3).
3. The agent in the chat leads the stages and gives each to a subagent: "gives each one to a subagent with a fresh context" (line 13).
4. Each stage reads the testing-craft pages its work needs: "A stage reads the pages its work needs" (line 9).
5. Independent checkers: "Checkers with a fresh context try to disprove the result before you see it" (line 10).
6. A changed-files check: "Before the answer closes it asks git which files changed outside the results the plan names" (line 12).
7. The answer: "answers with a verdict, the defects found and what stayed unchecked" (line 3).

**q3. Where does the product stop and ask the person?**
- During onboarding, it asks what it could not find, and asks for permission to write tests "once" (lines 8, 14).
- It asks "only what it cannot find out, and keeps your words" (line 11).
- Onboarding also asks "which documents the project wants from a task, when, and in which form" (line 51).
- At the work ceiling: "A request stops before its next step after about 5.5 hours at work or 110 steps and asks whether to go on" (line 55).
- On changed files, before the answer closes, and a deleted file is always asked about (line 66).
- Harmful acts wait for the person: "Acts that can harm what nobody asked to touch (deleting or rewriting files, a second copy of the product, writing to a shared stand, stopping a process) wait for your word" (line 68).
- When the system refuses to run the program, "the agent asks you once" (line 63).
- A finished request "waits for your answers" (line 15).

**q4. What does the product store in the project, and where?**
"Everything the factory keeps is in `.light-factory/` of your project" (line 38). Named items in that folder: `.light-factory/knowledge.yaml`, which "holds what the factory knows of your project" (line 76), and `.light-factory/factory/START.md` (line 36). Outside the folder, the install adds "the command file and the line it added to `CLAUDE.md` or `AGENTS.md`" (line 38). The page also describes request records, a dashboard page written by `factory dashboard page`, and an archive, but it does not say where the dashboard page or the archive is written. The page does not say where the request records are kept beyond the folder rule.

**q5. What does the product not do and not guard?**
- It sends nothing outside the machine by its own step: "no merge request, no tracker write" (line 21).
- It does not guard writes: "Your harness's own permission questions do: keep them on" (line 22).
- The changed-files list "shows only what git reports; `START.md` names what it cannot see" (line 22).
- It masks secrets only in its own records: "A secret typed into a command is not refused" (line 23).
- It runs no fixed flows yet (line 24).
- It is not meant for small projects or small requests (line 25).
- The Codex price is "unmeasured" (line 26).
- File names that are not UTF-8 are not shown in the changed-files list on Linux (line 27).

**Verdict lines**
- q1: answered from the page
- q2: answered from the page
- q3: answered from the page
- q4: partly -- the page does not say where the dashboard page, the archive or the request records are written, beyond the `.light-factory/` rule
- q5: answered from the page

**Trail**
- Read, whole and once: the given file `release-readme-1.3.0.md` in the session scratchpad (78 lines).
- No other file read, no search, no command run. The MCP server instructions in the environment were not used.
- No edits were made, so no verification run applies.
- No journal.py call was made. No accept or reject was written.

**Not done**
- Nothing in the dispatch was left unchecked. The answers rest on the one file only, as the edges require.
