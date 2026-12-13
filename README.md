# Forge 2 and the light QA factory

The first Go pilot checks [craft pages](factory/craft) and prints the free-request assignment, shared rules and reading guide. The [first thin comparison](forge/specs/20261213-free-first.md) will compare the same request with and without factory knowledge, rules and PDCA. The story flow and its agent-led path follow the free request.

## Run the pilot

From the repository root with the Go toolchain in [factory/go.mod](factory/go.mod), run

```sh
cd factory
go run ./cmd/factory pages_check
```

For a free request follow [START](factory/START.md) in a clean session on an approved sanitized copy. The installed CLI checks the package against an independently approved digest, reads project observations, issues a request ID and ticket, and saves the path and feedback locally. The probe checks a local marker only. Live host controls and budget enforcement remain unverified. The first comparison still requires the safety evidence in the linked plan.

After changing critic criteria in [the index](factory/data/craft-pages.yaml), run `go run ./cmd/factory pages_check --write-how-checked` from the same directory and review the diff. The command keeps each page's handwritten self-check.

For a local executable run `python -B forge/tools/factory_build.py host` from the repository root. Run the resulting `factory/bin/<os>-<arch>/factory` from your working folder. On Windows the filename ends in `.exe`.

## What this repository is for

- **The light factory** -- the QA factory rebuilt; what it is stands in the words the owner chose (Russian) in [forge/FACTORY.md, section 1](forge/FACTORY.md).
- **Forge 2** -- the tooling and rules that build the light factory.

The main idea in pictures: [visual](visual/README.md).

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

| Phase | What |
|---|---|
| 0 | place, measuring projects, arm launcher, free-agent baseline (cards C0-*) |
| 1 | rules, ratchets, token tools, hooks, CI (cards C1-*) |
| 2 | craft pages, seeded sets and measuring runs (cards C2-* of the spec) |
| 3 | cards C3-* of the spec |
| 4 | cards C4-* of the spec |

The state of each phase's cards and tasks lives in one place, [forge/worklist.yaml](forge/worklist.yaml) (the board above shows it); it is not copied here.
