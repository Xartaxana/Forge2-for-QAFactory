# BOOT: what forge 2 builds, how and why

## What we build and why

> Лёгкая тестовая фабрика помогает агенту качественно выполнять задачи тестирования. Страницы ремесла передают опыт тестировщиков и дают способы самопроверки. Знания проекта помогают применять этот опыт в конкретных условиях. Общие правила безопасности действуют на любом пути.
>
> В свободном запросе агент сам собирает последовательность действий и при необходимости опирается на собственный опыт. Для повторяющихся задач команда может закрепить проверенный путь в скилле. Если среда не умеет запустить его автоматически, агент ведёт тот же флоу сам.

We build the light test factory, set out in nine provisions below; what it is: the owner's words above, verbatim as in [FACTORY.md section 1](FACTORY.md)
Forge 2 is the rules and tools that build and change the light factory; its first requirement: no code that hinders the agent acting correctly, and token-saving tools from day one
Why light: in two comparison runs the free agent with one prompt gave a report in minutes, the old factory none in hours; the new factory does no less than the free agent, and more, with better quality and predictability
Growth guard: over half of the old factory's pile nodes (about 1270 of 2063) fixed its own code and rules, not testing, so growth is held by seven mechanisms, each with a number or a run
Why this page: every forge 2 session knows from its first turn what we build, how and why

## The yardstick

The yardstick is the free agent with one prompt (P7)
Goal: not worse than the free agent on any row of the comparison table, and better on requirements, traceability and repeatability; success: no false bug and one delivery verdict
A behaviour change of the factory is accepted only by a run on a measured project against the truth table and against the free agent; ordinary tests check tool code only
Worse than the free agent on even one row of the comparison table, or over five times its time and cost: the change is not accepted
Time and cost of a story: at most twice the free agent's as the goal, at most five times as the ceiling

## The nine provisions

1. A flow's work goes in stages: each has a fresh context and its own craft page, one story record passes between them, code prints the next stage's brief and checks each stage at its gate, the agent in the chat gives the brief to a fresh subagent, and inside a stage the executor acts as a free agent
2. Role craft is kept as pages, one home per rule; each page says how the work will be judged, and the critic judges by that same page
3. The story record is one data file with known sections; everything passed between stages goes through it; code owns its sections and links, never the project's formats; the executor writes its content
4. Gates stand between stages: nothing passes until the necessary is finished or the person authorizes passage, and acting is never hindered; a gate checks the record at stage exit, not the moves
5. The critic is part of a gate only where judgment is needed: three gates of six to start, and its placement is data changed by measurement
6. Project knowledge: onboarding looks at the project itself, asks at most ten main things and the rest once when first needed; an answer is remembered
7. The person is about intent: asked once, in plain words, only after the executor tried to find the answer; the answer is kept verbatim and reaches whoever acts on it (P27)
8. Code is tools the executor calls, with no hook; it never knows the harness: the harness form is a host-profile data row
9. Routes are data rows and one road leads them all, the agent in the chat: story, bug, pre-code, rerun, exploration, onboarding; a route is a list of stages

## What "light" means

Every form is a default: document, template, fields, levels, severities, environments, result place; the person's word or the project's practice replaces it (where the factory writes its documents and evidence: only the person's word); a clash with testing logic is a question with the reason; factory documents have no fixed templates or line limits
Universal, not uniform: one way of testing whatever the language, source or destination; "one road" is how factory code is written, not a demand on projects (P31)
The project's practice is adopted, never copied: onboarding finds its rules and asks for others, links each document, read fresh at every use, asks only where it contradicts the craft
Minimum code: gates and security; other code only helps (record form, project knowledge, context that never limits the role, manual-pass evidence and the like) and stays small; no adapter for what a free agent does unaided; builders' ceilings never limit a project (P1)
Every node answers: what if the project does it otherwise, is the factory here not worse than the free agent, and what does it give an agent outside a flow

## Six stages and where the person stands

Stages: 1 sources and understanding; 2 product look and smoke; 3 requirements and check plan (checklist and levels); 4 cases, autotests and manual passes, by requirement groups; 5 red analysis; 6 report and delivery
The factory stops for the person only at: a critical question; the sources list and understanding; the test plan (checklist and test levels); bug or not; before an MR and any outward write

## Decisions and state

decided by the owner: forge/owner-words.yaml
For factory work, read [the factory description and acceptance](FACTORY.md) before applying a card
Factory code start conditions are closed: every scenario passed a manual spec review and the common architecture is agreed (FACTORY.md section 16)
state: order, milestones and priority of work -- forge/worklist.yaml
