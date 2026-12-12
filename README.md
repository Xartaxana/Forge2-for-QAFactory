# Forge 2 and the light QA factory

Status: the plan is approved. The light factory itself is not built yet.

## What this repository is for

- **The light factory** (not built yet) -- the QA factory rebuilt: work goes in stages, each stage in a fresh
  context with its own craft page; one story record is the only handoff form between stages; a gate at the exit of
  each stage does not hinder the performer inside the stage and does not let unfinished work pass.
- **Forge 2** -- the tooling and rules that build the light factory.

The main idea in pictures: [forge/visual](forge/visual/README.md) -- craft pages tell the agent how to test; project knowledge tells it how to test here.

## Yardstick

The factory does everything a free agent with one prompt would do, and more: better and more predictably. A factory
that does less than a free agent is working wrong.

## Where the plan and the spec live

**План фабрики и Forge** открывается двойным щелчком по [Открыть доску.cmd](forge/board/Открыть%20доску.cmd) на Windows. На любой платформе с Python 3 выполните `python forge/board/serve.py --open`. Оставьте окно сервера открытым на время работы.

Доска и дерево показывают все карточки. В бэклоге позиции получают только незавершённые задачи. Их можно перетаскивать или задать позицию в карточке. Порядок, вехи и иерархия хранятся в [реестре Forge](forge/worklist.yaml) (эпики и фичи — в его файле строк): бэклог идёт по общему рангу, под заголовками вех, `Без вехи` последней. Панель читает реестр и пишет в него только через `worklist.py owner-set`: приоритет, вехи, место (перетаскивание в другую веху меняет и веху, и место одной записью).

Выберите «Фабрика» или «Forge» в боковой панели. Доску, бэклог и дерево можно отфильтровать по вехе одним списком. Вехи назначаются в карточке. «Вопросы» над перечнем эпиков показывает обращения к владельцу и ведёт к связанным задачам. Для сверки реестра с исходными перечнями (читает реестр, не доску) запустите `python -B forge/board/check_coverage.py`.

Ответ владельца можно отправить в разделе «Вопросы» или в связанной карточке. «Одобрить» сохраняет одобрение и комментарий, «Отправить уточнение» оставляет решение на подтверждении. Для вопроса можно выбрать предложенный вариант или написать свой ответ. Forge записывает текст в `forge/owner-words.yaml` с номером `W-…`. Агент видит его у задачи через `python forge/tools/worklist.py view` и может прочитать исходный вопрос и ответ через `words.py show W-…`.

Byte copies, made in phase 0 card C0-1, are in `forge/specs/`:

- the plan: `forge/specs/20261125-forge2-light-factory-plan.md`
- the frame: `forge/specs/20261125-forge2-light-factory-spec.md`
- the other spec parts are in the same folder; each copy, its source path, source commit and sha256 are in
  `forge/specs/SOURCES.md`.

The layout of this repository and the rules in force are in section 1 of the frame (`Frame and invariants`); they
are not repeated here.

## The previous factory

FROZEN since 25.11.2026. Its state at the freeze is recorded in `C:/QAFactory/forge-repo/CURRENT_CONTEXT.md`.
Nothing is copied from it by default: what moves here is decided by the plan, item by item.

## Phases

| Phase | What | State |
|---|---|---|
| 0 | place, measuring projects, arm launcher, free-agent baseline (cards C0-*) | in work |
| 1 | rules, ratchets, token tools, hooks, CI (cards C1-*) | in work: C1-1..C1-6 built |
| 2 | cards C2-* of the spec | not started |
| 3 | cards C3-* of the spec | not started |
| 4 | cards C4-* of the spec | not started |
