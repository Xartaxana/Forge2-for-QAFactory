# Which factory cards lost their ground: brief for two readers

The owner, 23.12.2026: «И проверь не надо ли убрать задачи и карточки в связи с тем что мы убираем много кода».

## What left the factory, and what stands instead

- Launching stages by code: no runner, no launch row, no grant, no budget or wall of a launch, no probe, no idle clock, no exit-code reading, no launch retry. The agent in the chat leads: `factory free next` prints a brief, a subagent does it (D-89IMT, W-699IMT; PR 137).
- The safety hook in every form: hook command, registration, proof, address point, red-zone refusal before an action (W-689IMT, D-87IMT). Instead: one git check at a stage's end asks the person about files changed outside the places she opened; prevention is the harness's own permissions.
- The approved copy of the project (W-690IMT). The factory works in the real project.
- Judging a command, a payload or an address before it is sent; the leak detector. Secret masking stays.
- `dashboard serve`, `dashboard rate add`; the page is written at each stage's end.
- Code per known harness. A host profile is a small data row (entry file, session variable, transcript).
- A short route for small requests (W-696IMT).

Her rules for judging: less code, any harness, «Мы не пишем харнес, мы пишем агента который будет тестировать» (W-688IMT, W-698IMT). The story flow is still to be built, on the one road: stages led by the chat's agent, routes as data rows.

## What exists now

`factory/` at the head of `C:/QAFactory/forge2-wt/t-10817IMT` (commands: install, host_adapter, knowledge, journal, record, exit_check, collect, free, dashboard; pages in `factory/craft/`; data in `factory/data/`).

## Question

For each card of your list: what does it ask to build, and which part of that rests on something that left? Give one verdict:

- `gone`: all it asks rests on what left, or the thing it guards no longer exists.
- `done`: the package already does it (name the file).
- `part`: a named part is gone and the rest stands (quote both parts in a few words).
- `merge`: what is left duplicates another card (name it).
- `stands`: nothing of it rests on what left.

A verdict is a proposal with its ground, not a decision. Read the card's section in its spec (the `doc` field of its row in `forge/worklist.yaml`, the section headed by its key) and its row's history notes, which may amend it. `done` needs a file you opened. A search that found nothing needs a control search of the same form that finds something.

## Form of the answer

Write the file named in your handoff. One line per card, in the list's order, none missing: `<L-id> <key> | <verdict> | <what it asks, at most 12 words> | <ground: the part that left, or the file that does it>`. Then a `trail:` list of the files and sections read, and `unsure:` for the cards you could not judge, with why. At most 12,000 characters.
