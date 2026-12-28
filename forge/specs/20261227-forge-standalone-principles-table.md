# Forge as a standalone framework: which principles ship, and in what words (L-705ZSB, fork F1)

Status: approved by the owner, 27.12.2026 (W-886ZSB: "Утверждаю девять"), after her re-check request W-885ZSB; she saw the nine texts in Russian in chat, and by the rule of `forge/PRINCIPLES.md` the Russian decides where the English is in doubt. `forge/PRINCIPLES.md` is unchanged until node N12 of the frame applies this table.

## What the re-check found

The first version took a principle as general when it speaks of agents, code and people. The owner asked to check each against another project built with the forge, the knowledge base `dog_zoopsychology` (W-885ZSB). That project's results are texts; its code is auxiliary; it has its own schema file, working orders, commands, skills and work journal (`forge/specs/recon/20261227-t-11224ZSB-second-project-map.md`).

All 32 principles were written about the factory as a product: its roles are testers' roles, its stages and gates are the stages and gates of a story, its "project" is the project the factory tests. In the second project none of these exist. What exists there after an install is the forge's own side: the owner, the agents the forge dispatches (scout, builder, critic, designer, led by the Lead or the Architect), and code (the forge's tools and the project's scripts). So the test is now: a principle ships only if it says something true and useful about the owner, an agent and code in a project that has no factory role, stage, gate, story or tested project; and it ships in those words.

General rule files cite a principle in four places only (Grep over `CLAUDE.md`, `AGENTS.md`, `forge/COORDINATOR.md`, `forge/TESTING.md`, `forge/CLOUD.md`, `forge/siblings.md`, `forge/calibration.md`, `.claude/agents/*.md`, `.claude/skills/*/SKILL.md`): `designer.md` cites P13 and P27 as classes of a check and P31 in a line about the factory's code; the skill `session-retro` cites P18.

## Ship with the forge (9)

Each keeps its number. "Role" becomes "agent": the forge's agents are not the factory's roles.

| P | Text that ships | In the second project |
|---|---|---|
| P1 | Code helps an agent and never hinders or replaces it: the agent itself calls the script and itself decides what is missing and how to fix it; on the unforeseen, code reports; work that does not depend on it goes on, and a dead end is one question to the person, never a silent halt. | A script that checks the knowledge base reports what it found; the agent decides what to change |
| P9 | Every question to a person is in human language, with no internal names. | A question about a page names the page and the choice, not a field of the schema file. The example `person.review_recorded` stays in the factory's file |
| P10 | Keep a map of the project and its axes of symmetry: similar logic in different places gets one approach. | Pages of one kind are made one way; skills of one kind have one form |
| P11 | The friction of agents against our code is measured; code that makes the work dearer is a defect. | Holds for the forge's tools there and for the project's own scripts; silent while only text is written |
| P12 | Every piece of new code is checked for similar places and for friction. | The same |
| P14 | Agents get only the tools they need. | The scout reads and does not write there too |
| P15 | A refusal says what is wrong and what is expected; it never names a path or tool unavailable to the refused party and never locks the agent in; a ban is never bypassed, but it always has a door; an agent caught in a trap files a finding. | Any refusal of a forge tool or of the project's script |
| P22 | When an agent cannot cope, does not understand or cannot act, it stops and asks the person one question; this is a rule of all the work, not the answer to one case. The question says in plain words what failed and what was tried, and offers the person everything that lets work continue, with the price and the consequences of each option for the person and for the work. The work must not suffer: what does not depend on the answer goes on; not allowed is standing still with no question to the person, or promising and not doing. Investigate first, always and everywhere: a cause, verdict or refusal recorded by code is evidence for the investigation, never the ready text of a question; before any question to a person the agent reads what the code left (records, logs, notes) and asks only what only the person can know or decide. | An agent that cannot tell how to read a source asks one question with the options and goes on with the pages that do not wait for it |
| P27 | Code owns data, the agent owns judgement and outcome, the person owns intent. Code gathers and checks data and does NOT decide whether a result is fit; the agent decides that, and a tier above accepts its outcome on meaning with a witness; the person decides what the person is responsible for. | A script checks links and the form of a page; whether the page is right is the agent's judgement, accepted by a tier above; the owner decides what is hers (the project already asks her consent before an edit) |

The tails "(reworded by the owner's word ...)" stay with their lines.

## Stay with the factory (23)

- The eighteen of the first version: P2, P4-P8, P16, P17, P19-P21, P23, P24, P26, P28-P30, P32.
- P13, by the owner's word W-885ZSB: "Это относится к фабрике. Не во всех системах такое нужно".
- P3: it speaks of stages, which only the factory has. Its second half is a forge rule already (forge/COORDINATOR.md, Journal, sessions and retro: "What code can do, code does").
- P18: the price of a task rests on the rates and the price module, which the frame leaves with the project (keys `rates`, `price_module`); a new project sees tokens only. The one general rule in it, no money in repository files, stands in the skill `session-retro` in its own words.
- P25: it speaks of the gateway and host through which the factory reaches the models. The second project uses no gateway. That host settings are the owner's stands in forge/COORDINATOR.md, Owner's words and questions.
- P31: its "project" is the project the factory tests; the second project is not tested by anything, it is the repository the forge is installed in. Its general half, one implementation for one action, is the forge's own rule (`forge/siblings.md`, axis 1).
- What is left of the two split lines stays with the factory word for word, as its own principles that name their parent (decided by the Architect: numbers P33 and P34):
  - P33, the rest of P27: what code reads (the ticket, diff, attachments and stand, assembles YAML) and does not decide (whether an obligation is closed, whether a case is fit, whether a red is a bug); the person decides at gates what only the person knows; a role's rule is a tester's experience; a loss in a handover; the radius of a change.
  - P34, the rest of P22: "a principle of the whole factory"; the chosen option is executed with existing commands and a finding is recorded; code puts only closed questions to a person (the factory's question form) and reads only those, a free answer is read by the performer of the stage that asked; "one for the whole factory, not a line in each phase".

## What follows for the nodes

- N10: the line of `.claude/agents/designer.md` that names the classes of a check keeps the class "safety" and loses the pointer to P13; its line that cites P31 speaks of the factory's code and moves by class R1; the skill `session-retro` keeps "no money figures" and loses the pointer to P18.
- N12: nine lines in `forge/PRINCIPLES.md`, twenty-five in `forge/project/PRINCIPLES.md` (23 and the two new numbers).

## The nine in Russian, as the owner approved them

Copied from the chat with the Architect, session 3ddd721b, 27.12.2026 (the message W-886ZSB answers). Where the English is in doubt, this text decides.

- P1: Код помогает агенту и никогда не мешает ему и не заменяет его: агент сам вызывает скрипт и сам решает, чего не хватает и как это исправить; о непредвиденном код сообщает; работа, которая от этого не зависит, продолжается, а тупик — это один вопрос человеку, не молчаливая остановка.
- P9: Каждый вопрос человеку — человеческим языком, без внутренних имён.
- P10: Держать карту проекта и его осей симметрии: похожая логика в разных местах получает один подход.
- P11: Трение агентов о наш код измеряется; код, который удорожает работу, — дефект.
- P12: Каждый новый кусок кода проверяется на похожие места и на трение.
- P14: Агенты получают только те инструменты, которые им нужны.
- P15: Отказ говорит, что не так и чего ждут; не называет путь или инструмент, недоступный тому, кому отказано, и не запирает агента; запрет не обходят, но у него всегда есть дверь; агент, попавший в ловушку, записывает находку.
- P22: Когда агент не справляется, не понимает или не может действовать, он останавливается и задаёт человеку один вопрос; это правило всей работы, а не ответ на один случай. Вопрос простыми словами говорит, что не получилось и что уже пробовали, и предлагает человеку всё, что позволяет продолжить, с ценой и последствиями каждого варианта для человека и для работы. Работа не должна страдать: то, что не зависит от ответа, продолжается; недопустимо стоять без вопроса к человеку или обещать и не сделать. Сначала расследование, всегда и везде: причина, вердикт или отказ, записанные кодом, — свидетельство для расследования, а не готовый текст вопроса; перед любым вопросом агент читает то, что оставил код (записи, логи, заметки), и спрашивает только то, что может знать или решить только человек.
- P27: Код владеет данными, агент — суждением и результатом, человек — намерением. Код собирает и проверяет данные и НЕ решает, годен ли результат; это решает агент, а его результат по смыслу принимает уровень выше, со свидетельством; человек решает то, за что он отвечает.
