# Recon t-10136PKP: world practice -- what to do and why at each step, knowledge loaded on action, how a tester plans

Scout digest saved verbatim by the Lead. Lead's check under the digest.

---

## t-10136PKP scout digest: world practice on (w1) what to do and why at each step, with knowledge loaded only when an action needs it, and (w2) how a tester plans testing

**Labels.** `primary` means I read the source text itself: the full page markdown, or PDF text pulled out with pdftotext and then grepped or printed. `by summary` means I only saw the WebFetch model's summary of the page. All giftsofprometheus talk pages are the site's own summaries of the talks, so everything from that site is by summary.

### w1: telling the agent per step what to do and why; loading a step's knowledge only on demand

1. **Anthropic, skill authoring best practices** (primary): https://platform.claude.com/docs/en/agents-and-tools/agent-skills/best-practices
   - Three loading levels:
     - Only the name and description of every skill are preloaded.
     - `SKILL.md` is read when the skill becomes relevant.
     - Other files are read "only as needed".
   - The description must say what the skill does **and when to use it**, because Claude picks among 100+ skills by the description alone.
   - **Action-keyed pointers.** The body is a table of contents that sends the agent to a page tied to an action. Example: "If you need to fill out a PDF form, read ./forms.md and follow its instructions." Another example: "**For tracked changes**: See REDLINING.md". The doc says Claude reads that file "only when the user needs those features".
   - Domain split: files like `reference/finance.md` and `reference/sales.md` keep other domains out of context.
   - Structure rules:
     - Pointers stay one level deep, because nested references get partially read with `head -100`.
     - A reference file over 100 lines gets a table of contents.
     - The `SKILL.md` body stays under 500 lines.
   - Step practice:
     - "Copy this checklist and track your progress", with a body under each step.
     - Validate, fix, repeat.
     - Conditional workflow: "Creating new content? -> Follow 'Creation workflow'".
     - Tip: put large workflows in separate files and "tell Claude to read the appropriate file based on the current task".
   - "Degrees of freedom": fragile steps get exact commands; open steps get a direction.

2. **Anthropic, "Equipping agents for the real world with Agent Skills"** (by summary): https://www.anthropic.com/engineering/equipping-agents-for-the-real-world-with-agent-skills
   - Same three levels.
   - Contexts that are mutually exclusive or rarely used together go in separate paths.
   - A skill is likened to an onboarding guide for a new team member.

3. **Anthropic, prompting best practices, section "Add context to improve performance"** (primary, grep of the saved page): https://platform.claude.com/docs/en/build-with-claude/prompt-engineering/claude-prompting-best-practices
   - Give the reason behind an instruction. Quote: "explaining to Claude why such behavior is important". Example: never use ellipses because a text-to-speech engine will read the response aloud.

4. **Anthropic, multi-agent research system** (by summary): https://www.anthropic.com/engineering/multi-agent-research-system
   - A lead agent gives each subagent an objective, an output format, guidance on tools and sources, and task boundaries.
   - Short directives such as "research the semiconductor shortage" led subagents to misread the scope or repeat each other's work.

5. **Anthropic, effective context engineering** (by summary): https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents
   - "Just in time": the agent holds lightweight identifiers (paths, links) and loads the data through tools at runtime.
   - The system prompt sits at the "right altitude", between brittle if-else rules and vague guidance.
   - Structured notes (a to-do list, NOTES.md) carry progress across steps.
   - Subagents return condensed summaries of about 1-2k tokens.

6. **giftsofprometheus.com** (by summary; searches: skills, context engineering, Horthy, test plan, QA)
   - Nisi and Proser, "Skills at Scale", AI Engineer Europe 2026: https://giftsofprometheus.com/talks/skills-at-scale
     - Scripts and references load only for the scenario that needs them.
     - The description acts as a selection rule.
     - Three hard constraints in the description work better than a long step-by-step text.
   - Nisi, "How I deleted 95% of my agent skills": https://giftsofprometheus.com/talks/how-i-deleted-95-of-my-agent-skills-and-got-better-results
     - A skill of about 10k lines generated from docs dropped task success from 97% to 77% (figures from an article linked on the page).
     - It was replaced by about 553 lines of gotchas.
     - Eval run time fell from 68 to 6 minutes.
   - Horthy, "Context engineering for complex codebases" (research, plan, implement), AI Engineer Code 2025: https://giftsofprometheus.com/talks/context-engineering-for-complex-codebases
     - Each phase hands a compact artifact to a fresh agent: research gives files and lines; plan gives changes plus a check after each step.
     - Keep context under about 40% of the window.
     - The human reads the plan.
   - Horthy, "Why we stopped trusting AI to write the plan": https://giftsofprometheus.com/talks/why-we-stopped-trusting-ai-to-write-the-plan
     - A skill asks clarifying questions until the intent is explicit.
     - Costly decisions are settled by people up front.
     - Reviewers' comments are turned into changes to skills and rules.
   - Lyon, "Turning agent memory into skills that work": https://giftsofprometheus.com/talks/turning-agent-memory-into-skills-that-work
     - AIP adds a step schema to Agent Skills, which makes a skill an execution graph.
     - The page gives no fields and no numbers.
   - Voss, "How long can your skills be": https://giftsofprometheus.com/talks/how-long-can-your-skills-be-before-your-agent-forgets-what-you-told-it
     - A rerun of the IFScale rule-count benchmark; the order of instructions changes quality.
     - The talk's advice section is behind a login, so I did not read it.

7. **Checklists keyed on a moment, from outside software: WHO Surgical Safety Checklist** (by summary): https://en.wikipedia.org/wiki/WHO_Surgical_Safety_Checklist
   - Three pause points, each tied to an action:
     - Sign-in, before induction of anaesthesia.
     - Time-out, before the skin incision.
     - Sign-out, before the patient leaves the room.
   - One person marks the items.
   - This is the closest analogue to the owner's "read the questions page only when about to ask".

### w2: how a human tester plans and runs testing of a request

1. **ISTQB CTFL v4.0.1, section 1.4.1** (primary, PDF text): https://www.istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf
   - Seven activities, "often implemented iteratively or in parallel" and tailored to context:
     - **Planning:** define the test objectives, then choose the approach that best meets them within constraints.
     - **Monitoring and control:** compare progress against the plan and act.
     - **Analysis:** read the test basis, find testable features, set prioritised test conditions by risk, and assess defects and testability in the basis. It answers "what to test?" in terms of measurable coverage criteria.
     - **Design:** turn the conditions into test cases or charters, test data and environment. It answers "how to test?".
     - **Implementation:** build the testware, procedures and schedule; verify the environment.
     - **Execution:** run, compare actual with expected, log, analyse anomalies, report.
     - **Completion:** create defect or backlog items, archive testware, record lessons learned, write the completion report.
   - Section 1.4.2: testing's final goal is to help meet the stakeholders' business needs.

2. **Bach, Heuristic Test Strategy Model** (primary, v6.0, 2/8/2024, developsense copy): https://developsense.com/htsm . The satisfice page lists v6.3 of 2 Dec 2024 (by summary): https://www.satisfice.com/download/heuristic-test-strategy-model
   - Purpose: "to remind testers of what to think about during that process."
   - **Project Environment:** Mission ("Why are you testing?", who the customers are), Information, Developer Relations, and so on.
   - **Product Elements:** what to cover.
   - **Quality Criteria:** categories of product risk.
   - **General Test Techniques:** the choice "requires an analysis of project environment, product elements, and quality criteria".
   - Result: the Testing and Quality Story, an assessment told as a story, not "verified quality".

3. **Bach, "Exploratory Testing Explained" (2003)** (primary, PDF text): https://www.cs.uleth.ca/~benkoczi/3720/pres/exploratory_testing_explainedBach03.pdf
   - ET is simultaneous learning, test design and test execution.
   - Loop:
     - Align with the mission.
     - Ask questions about the product that serve the mission.
     - Design tests that answer them.
     - Execute, adjust, and keep going.
     - Be "ready to report our status and results at any time".
   - A charter states the mission and possibly the tactics. The test lead can assign charters (delegation).
   - Charters are short because the testers are already trained in vocabulary and techniques.

4. **J. Bach, "Session-Based Test Management", STQE** (primary, PDF text): https://www.ida.liu.se/~TDDD04/labs/2019/exploratory_testing/stqe-sbtm.pdf
   - The work unit is a session: an "uninterrupted block of reviewable, chartered test effort" of about 90 minutes.
   - Chartered means a mission: what to test or which problems to look for.
   - The session sheet holds:
     - Charter (mission and areas).
     - Task breakdown: test design and execution, bug investigation and reporting, setup; plus time on charter versus on opportunity.
     - Data files, notes, issues, bugs.
   - A debrief with the lead follows each session.

5. **Kaner, "Defining Exploratory Testing" (2008)** (by summary): https://kaner.com/?p=46
   - Learning, test design, execution and interpretation are "mutually supportive activities that run in parallel".
   - The tester has personal freedom and responsibility.

6. **Agent analogue, giftsofprometheus** (by summary): https://giftsofprometheus.com/talks/agents-don-t-do-standups-building-the-post-engineer-engineering-org
   - A deploy to staging triggers a QA agent that checks the tickets' acceptance criteria and flags the ones that fail.
   - The page does not describe its per-step prompts.

### Pattern across sources
The step's mission and reason are stated up front (charter, objective, why). A short index of when to read what is always loaded. Each heavy page is tied to a named action or pause point and read only then. Each step ends with a compact artifact the next fresh agent starts from.

### Gaps
- PROOF debrief names: not confirmed in any primary text.
- Hendrickson charter template: the O'Reilly page returned 403.
- AIP step-schema fields: not described on the page.
- Voss's advice section: behind a login.

### Trail
- **Searches:** Anthropic skills progressive disclosure; ISTQB test process activities; ISTQB v4 "what to test"; SBTM charter/debrief/PROOF; HTSM parts; Kaner ET definition; WHO checklist pause points. giftsofprometheus searches: `?q=skills`, `context+engineering`, `Horthy`, `test+plan`, `QA`.
- **Pages read:** every URL above, plus the giftsofprometheus home page and https://magdalenaolak.gitbook.io/istqb-foundation-level/1-fundamentals-of-testing/1.4-test-process/1.4.2-test-activities-and-tasks (secondary, superseded by the ISTQB PDF).
- **Downloads:** WebFetch saved the PDFs under the session's tool-results folder. I wrote no files.

**Check for the Lead:** in the ISTQB PDF, section 1.4.1, the sentence "Test analysis answers the question 'what to test?' in terms of measurable coverage criteria."

---

## Lead's check (11.12.2026)

- The ISTQB sentence verified against the downloaded PDF (pdftotext, grep): "answers the question "what to test?" in terms of measurable coverage criteria." -- holds.
