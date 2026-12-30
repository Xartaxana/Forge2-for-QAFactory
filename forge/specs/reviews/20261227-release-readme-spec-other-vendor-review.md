other-vendor review | model: gpt-6.2-sol | reviewed: f3683ee41cbe157fe08a9b33374422460434ddc4 | sessions: 1 | parts not read: none
spec: forge/specs/20261227-release-readme-spec.md

## Part whole

**N5 — `blocker`, 3 блокирующих замечания. `failure_class: spec`.**

- Соответствие требованиям (Q1) — `blocker`. Версия и источник обзора могут разойтись с заявленными, F1–F2.
- Решения на неописанных входах (Q2) — `fit_with_fixes`. Заголовок без текста и незакрытый блок проходят в сборку, F3.
- Стыки (Q3) — `blocker`. Шаг публикации может пропустить изменение, вошедшее в пакет при слиянии, F5.
- Полнота класса (Q4) — `blocker`. Прослежены сборщик пакета, обе строки механизма, README и шаги публикации. F1–F5 закрываются в N5.
- Тесты (Q5) — `fit_with_fixes`. §8 проверяет точные байты, повторную запись и отказы на ссылках. Строка с реальными данными проверяет наличие результата и пропускает F1–F3. В §11 оценка узла — 80 строк кода и 55 строк тестов. Предыдущее ревью приводит 94 и 72 добавленные строки для своего диффа. Итог по всей ветке относительно `main` не проверен.
- Повторное использование (Q6) — `fit_with_fixes`. Для истории слияний уже есть `landings`, F5.
- Качество кода (Q7) — `fit_with_fixes`. Чтение обзора и проверка его принадлежности пакету разошлись, F2.
- Концы строк (Q8) — `fit_with_fixes`. CRLF и одиночный CR в Markdown нормализуются. Строки из JSON проходят второй дорогой, F4. Сравнение выходных байтов Windows и Linux не проверено.
- Рэтчеты (Q9) — `fit` по заявленным изменениям. §9 обновляет описания и стоимость двух существующих строк. CI-рэтчеты текущего дерева не проверены.
- Архитектура и `VARIETY` (Q10) — `blocker`. Сборщик создаёт пакет, а `readme` доверяет пути обзора из конфигурации без проверки по списку пакета, F2. Для нового формата версии есть `release.title`. Для заголовка с допустимым форматом, но чужой версией проверки нет, F1.
- Граница суждения (Q11) — `fit`. Команда работает с формой, путями и подстановками. Содержание заметок и обзора проходит как данные, без исполнения.
- Одна дорога (Q12) — `fit_with_fixes`. README собирает одна команда, название и адрес продукта заданы в данных. Для списка изменений шагу публикации нужна существующая дорога учёта слияний, F5.
- Узел фабрики — `fit`. §1 отвечает на `project differs`, `free agent` и случай неизвестного хоста. Сборка README не обращается к профилю хоста.
- `otherwise` — `blocker`. Пустые заметки дают отказ по числу заголовков, пустой обзор — по первой строке. Отсутствие файла и ошибки UTF-8 проходят через `text_of`. Неизвестная форма из таблицы §8 и цель вне списка пакета дают отказ, существующий выход защищён `xb`. Допустимый заголовок чужой версии, внешний источник обзора и CR в шаблоне дают ошибочный успех, F1, F2, F4.
- Читатели и предпосылки — `fit_with_fixes`. §9 отвечает по перечисленным читателям, но для устаревания базы сообщает только SHA. Linux-отчёт подтверждает сборку с заметками 1.3.0 и отказ при повторной записи. Сравнение с `origin/main` и повтор предпосылок недоступны через Read, Glob и Grep.

## Замечания

1. **F1 · §§2, 6–7 — блокирует. Версия публикации не сверяется с заметками.** При подготовке `v1.4.0` публикующий по ошибке передаёт заметки 1.3.0. Команда успешно создаёт README с заголовком 1.3.0, клоном `v1.3.0` и ссылкой на дайджест старого релиза. Под тегом `v1.4.0` читатель получает инструкции для другой версии. **В построенном коде есть.** Linux-отчёт показывает успешную сборку свежего пакета с историческими заметками в сухом прогоне. Исправление — передавать ожидаемую версию из шага публикации, сверять её с захватом заголовка до записи и брать тег из того же значения.

2. **F2 · §§2, 5, 7 и 9 — блокирует. Путь обзора может вывести чтение из пакета.** Задать `release.overview` как `../overview.md` и положить рядом с `package/` UTF-8-файл с заголовком и абзацем без ссылок. Сборка успешна, абзац попадает в README, хотя сборщик пакета его не копировал. Аналог на границе Windows и Linux — `readme.md` в настройке при единственном `README.md` в пакете. **В построенном коде есть.** `readme` читает результат `os.path.join(package, overview)` без сверки с уже полученным списком. Исправление — до чтения требовать точное имя файла из списка пакета и подтверждать, что фактический путь остаётся внутри пакета. Строка механизма должна обещать это после проверки.

3. **F3 · §§2–3, 7–8 — исправить до слияния. Проверка частей пропускает потерю разделов при склейке.** Обзор `# Overview`, затем открывающая строка из трёх обратных кавычек и обычный текст без закрывающей строки. Сборка успешна, но GitHub показывает установку и список изменений внутри блока кода. Обзор из одного заголовка тоже проходит и оставляет страницу без обзора. **В построенном коде есть.** Исправление — требовать содержательный остаток после заголовка и проверять в DoD структуру собранного GFM. Публикующий должен открыть отрисованную страницу и увидеть обзор, установку и изменения как отдельные разделы.

4. **F4 · §§2, 5, 7 — исправить до слияния. Гарантия LF охватывает только Markdown-файлы.** Строка `release.start` с JSON-экранированным CRLF декодируется в настоящий CRLF. При корректных остальных входах команда записывает его в выход вместе с LF. **В построенном коде есть.** `markdown` нормализует два файла, а `write_new` пишет полученные байты. Исправление — применить общую нормализацию ко всем частям до проверки ссылок и проверить точные байты на строке шаблона с CRLF.

5. **F5 · §6, шаг 5 — блокирует. Изменение, внесённое при разрешении конфликта, пропадает из списка.** Слияние меняет поведение в `factory/` при разрешении конфликта. Его родители этой правки не содержат. `git log --no-merges` исключает сам merge-коммит, а шаг обещает показать каждое изменение пакета. **В опубликованной инструкции этого дерева есть.** Команда `readme` историю не читает. Исправление — брать список по модели `landings`, которая учитывает собственные правки слияния, и сверять её на слиянии с такой правкой.

Зонды не запускались по условию задания. Выводы по входам получены трассировкой кода. Единственный использованный прогон текущей сборки — сохранённый Linux-отчёт. Готовых текстов на замену нет.

## След чтения

- План N5, целевой план в части N5 и оба предыдущих ревью N5.
- `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json`, `forge/tools/ratchets.py`.
- `factory/README.md`, `factory/RULES.md`, `forge/specs/20261222-first-release-notes.md`, `forge/mechanisms.json`.
- `forge/tools/factory_build.py`, `.github/workflows/release.yml`, `forge/TESTING.md`, `forge/BOOT.md`, `forge/COORDINATOR.md`.
- `measure/runs/20261227-docs-tool-write-landings-release/README.md`, §5.

## Marks (the Architect, 27.12.2026, each finding reread at its source on main f3683ee4)

Its severity is not taken over (skill other-vendor): none of the five blocks a landing, since nothing is published before the owner's word and a person reads the README; all five are real and cheap, and enter one fix round before the next release uses the command (the fix's task id stands in the journal of session 2cf7c849).

- F1: real. `product_docs.py::readme` takes the version only from the notes' title (`notes_of`, the `release.title` group); no argument names the version being published, so the notes of another release give a README of that release with exit 0. Fix: `readme --version <v>` is required and a title of another version is a refusal; publishing step 6 passes the version it tags.
- F2: real, small. `readme` reads `os.path.join(package, overview)` and never asks whether `overview` stands in `names`, the list it has already built; `../x.md` or a name of another case is read. The data file is ours and reviewed, so the road is a mistake in it, not an attack. Fix: `overview` must be one of the listed files, compared as listed, before it is read.
- F3: real in its first half, small: an overview that is a title and nothing else passes and leaves the release with no overview. Fix: an empty body after the title is a refusal. Second half (a code fence opened and not closed) is real and rare: the overview is a page our critics and the weekly reading see; fixed by one cheap refusal on an odd count of fence lines in the overview, no GFM parser.
- F4: real, tiny. `markdown` folds CR only in the two files; `release.start` comes from JSON and a `\r\n` written there reaches `write_new` as it is. Fix: the joined text is folded once, before the links are judged and before it is written.
- F5: real, text of publishing step 5 only. Its `git log --no-merges ... -- factory forge/factory-build.json` drops a merge commit whose own conflict edit changed the package; the same class the counter `changes` closed by landings. Fix: the step's command drops `--no-merges` (with the path limit, git then shows a merge only when it differs from its parents on those paths) and says so.

