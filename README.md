# Forge 2 and the light QA factory

Status: the plan is approved and the factory is being built. Its craft pages in [factory/craft](factory/craft), data files in [factory/data](factory/data) and tools in [factory/tools](factory/tools) (one program, `factory`, entry in [factory/cmd/factory](factory/cmd/factory)) grow card by card.

## What this repository is for

- **The light factory** -- the QA factory rebuilt; what it is stands in the words the owner chose (Russian) in [forge/FACTORY.md, section 1](forge/FACTORY.md).
- **Forge 2** -- the tooling and rules that build the light factory.

The main idea in pictures: [visual](visual/README.md).

## Yardstick

The factory does everything a free agent with one prompt would do, and more: better and more predictably. A factory
that does less than a free agent is working wrong.

## Where the plan and the spec live

**План фабрики и Forge** открывается двойным щелчком по [Открыть доску.cmd](forge/board/Открыть%20доску.cmd) на Windows. На любой платформе с Python 3 выполните `python forge/board/serve.py --open`. Оставьте окно сервера открытым на время работы.

Доска и дерево показывают все карточки. В бэклоге позиции получают только незавершённые задачи. Их можно перетаскивать или задать позицию в карточке. Порядок, вехи и иерархия хранятся в [реестре Forge](forge/worklist.yaml) (эпики и фичи — в его файле строк): бэклог идёт по общему рангу, под заголовками вех, `Без вехи` последней. Панель читает реестр и пишет в него только через `worklist.py owner-set`: статус (на паузу, вернуть, снять), приоритет, вехи, место (перетаскивание в другую веху меняет и веху, и место одной записью).

Выберите «Фабрика» или «Forge» в боковой панели. Доску, бэклог и дерево можно отфильтровать по вехе одним списком. Вехи назначаются в карточке. «Вопросы» над перечнем эпиков показывает обращения к владельцу и ведёт к связанным задачам. Для сверки реестра с исходными перечнями (читает реестр, не доску) запустите `python -B forge/board/check_coverage.py`.

Ответ владельца можно отправить в разделе «Вопросы» или в связанной карточке. «Одобрить» сохраняет одобрение и комментарий, «Отправить уточнение» оставляет решение на подтверждении. Для вопроса можно выбрать предложенный вариант или написать свой ответ. Forge записывает текст в `forge/owner-words.yaml` с номером `W-…`. Агент видит его у задачи через `python forge/tools/worklist.py view` и может прочитать исходный вопрос и ответ через `words.py show W-…`.

### Правила для трудных мест и происхождение находки

[Сравнение фреймворков и что из них взято](forge/specs/reports/20261214-adaptive-workflow-comparison.md).
Короткие правила на случай развилки, повторного сбоя, спайка, изменившегося
требования и сведения параллельных изменений собраны на одной странице:
`.claude/skills/evidence/SKILL.md`. Это не стадия и не маршрут: страницу
открывают в нужный момент.

Находку, встреченную по ходу другой работы, можно связать с исходной карточкой:

```sh
python -B forge/tools/worklist.py add --kind bug-forge --topic T --text X --source S --title-ru T --priority P2 --discovered-from L-10
```

Связь указывает происхождение, а не блокировку, приоритет или включение в релиз.

Byte copies, made in phase 0 card C0-1, are in `forge/specs/`:

- the plan: `forge/archive/20261125-forge2-light-factory-plan.md` (moved to the archive)
- the frame: `forge/specs/20261125-forge2-light-factory-spec.md`
- the other spec parts are in the same folder; each copy, its source path, source commit and sha256 are in
  `forge/specs/SOURCES.md`.

The layout of this repository and the rules in force are in section 1 of the frame (`Frame and invariants`); they
are not repeated here.

## The previous factory

FROZEN since 25.11.2026. Its state at the freeze is recorded in `C:/QAFactory/forge-repo/CURRENT_CONTEXT.md`.
Nothing is copied from it by default: what moves here is decided by the plan, item by item.

## Phases

| Phase | What |
|---|---|
| 0 | place, measuring projects, arm launcher, free-agent baseline (cards C0-*) |
| 1 | rules, ratchets, token tools, hooks, CI (cards C1-*) |
| 2 | craft pages, seeded sets and measuring runs (cards C2-* of the spec) |
| 3 | cards C3-* of the spec |
| 4 | cards C4-* of the spec |

The state of each phase's cards and tasks lives in one place, [forge/worklist.yaml](forge/worklist.yaml) (the board above shows it); it is not copied here.
