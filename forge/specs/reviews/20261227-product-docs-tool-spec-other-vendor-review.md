other-vendor review | model: gpt-6.2-sol | reviewed: b94ef4f4ac7154b56b5c03af8add221406f06926 | sessions: 1 | parts not read: none
spec: forge/specs/20261227-product-docs-tool-spec.md

## Part whole

- spec r1: **blocker** — 7 блокирующих находок, F1–F7.
- failure_class: spec
- Q1, требования и границы: blocker — F1–F7.
- Q2, решения на открытых границах: blocker — F1, F2, F4, F5.
- Q3, стыки: fit_with_fixes — сверить условия запуска с записями механизма, F8.
- Q4, полнота класса: blocker — проверены соседи по оси 1 и по поверхностям ввода, см. ниже.
- Q5, тесты: fit_with_fixes — §9 оценивает обе части в 130 строк тестов на 390 строк кода. §6 сообщает 138 на 425 в построенном снимке, который уже включает обе части. Объём всей ветки относительно `origin/main` не подтверждён. Приложенный прогон сообщает `31 passed in 6.73s`; случаи F1–F7 разобраны по коду.
- Q6, переиспользование: fit — общие чтение JSON и текста, подбор файлов, отказы и итоговый код берутся из `ratchets.py`. Сопоставление путей использует `dispatch.hit`.
- Q9, ратчеты: fit — проверенные изменения добавляют строку CI и записи механизмов. Пределы самих узлов зафиксированы отдельно в §5.7 и §6.5.
- Q10, архитектура и VARIETY: blocker — неизвестное состояние источника, размещения или истории может выглядеть как успешная проверка, F1–F7.
- Q11, граница суждения роли: fit — страницы и вывод программы проходят как данные. `blocks` берёт команду для запуска из файла данных. F7 касается границы записей при чтении истории.
- Q12, one road: fit — проверенные ветви различают способ получения списка из файла данных. Для порядка проверки изменений действует один `miss_of`.
- Узел фабрики: вне области — инструмент и конфигурация принадлежат форджу. Сухой образец §10 использует собственные страницы и список роли.
- otherwise: blocker — недоступный список под отметкой, тихий блок с битым источником, лишняя копия блока, одноимённые страницы, `none.md`, правка только в merge-коммите и управляющий символ в имени файла разобраны в F1–F7.
- Предпосылки: blocker — приложенная опись опровергает ожидаемое число команд в §5.7 и §11, F9. Свежесть базы и состояние CI по этим файлам установить нельзя.
- Читатели: fit_with_fixes — §11 перечисляет прямых читателей и транзитивный pre-push. Привязка pin к `test_ratchets.py` подтверждается чтением. Для base, поиска значений на базе и полного списка читателей нового файла нужен воспроизводимый след по проверяемой ревизии.
- Форки: fit — для коммита с кодом двух страниц достаточно правки одной положенной страницы, если строка `docs:` не называет другую непоправленную страницу. F5 касается разрешения имени, F6 — состава истории.
- probe: none — план-гейт, диспетчер разрешил только чтение.
- replacement texts: none

## Находки

1. **F1 — §§4, 5.1, 7. Недоступный список роли принимается за отсутствующий. Блокирует.** Вход: `list: "private/screens.md"`, `built: false`, каталог `private` недоступен для поиска. Проверка `isfile()` может вернуть `False`, после чего `inventory` напечатает `nothing yet` с причиной `no such file`. Если файл исчезнет после `isfile()` или чтение даст ошибку доступа, `text_file` пропустит `OSError` наружу, а `guarded` его не обработает. **Исправление:** указать результат фактического чтения для каждого случая. Только подтверждённое отсутствие и прочитанный пустой список могут стать тихим `NoList`. Ошибка доступа или неверный тип пути дают именованный отказ с кодом 2. Применить ту же границу к чтению страниц. **В коде:** да, `from_role`, `ratchets.text_file`, `guarded`.

2. **F2 — §§5.3, 6.1, 7. Отметка скрывает дефект определения блока. Блокирует.** Вход: непоставленный блок тихого вида с некомпилируемым `line`. `blocks` проверяет ссылку на вид, затем пропускает построение и печатает `not placed yet`, код 0. Аналог таблицы при `built: false` — числовой заголовок в `columns`: объект проверяется, тип заголовка проверяется лишь при построении. Это расходится с §7, где дефект определения даёт 2 при любой отметке. **Исправление:** проверить статическое определение до решения о тихом пропуске и отдельно указать, какие ошибки требуют чтения источника. **В коде:** да, `source_of`, `blocks`, `wanted`, `table_lines`.

3. **F3 — §§3.2, 5.3. Сверка содержимого подменяет проверку размещения. Блокирует.** Вход: `page: "docs/a.md"`, правильный блок есть и в `a.md`, и в `b.md`; вариант — два последовательных экземпляра в `a.md`. Проверка печатает два `same:`, код 0. Если блок остался только в `b.md`, отсутствие в `a.md` ловится. После появления обязательного `page` спецификация определяет проверку присутствия, но оставляет лишние экземпляры без вердикта. **Исправление:** задать кратность после назначения `page` и проверять места по экземплярам. До назначения сохранить отдельно описанный режим сверки блока там, где он стоит. **В коде:** да, `standing` хранит множество страниц, `compare` сверяет каждый экземпляр, финальная проверка ищет только отсутствие.

4. **F4 — §§5.3, 7. Повреждённая открывающая метка выпадает из проверки. Блокирует.** Вход: блок ещё не имеет `page`, автор вставил `<!-- generated commands -->` вместо открывающей метки и пока не поставил закрывающую. `MARK` и `LOOSE` не срабатывают. Результат — `not placed yet`, код 0, хотя на странице осталась попытка поставить блок. С закрывающей меткой ошибка видна лишь по ней. **Исправление:** определить, как распознаётся открывающая метка с потерянным двоеточием, сохранив явно разрешённый комментарий `<!-- generated by a tool -->` и пример внутри внешнего ограждения. **В коде:** да, `split` использует обе регулярки из §5.3.

5. **F5 — §§6.4, 8, 12 Q5. Неоднозначное имя и префикс `none` дают ложный зачёт. Блокирует.** Вход: код двух страниц `docs/a/setup.md` и `docs/b/setup.md`, строка `docs: setup.md`, правлена только первая. Правило засчитывает совпадение по любой из двух, хотя из строки нельзя установить обещанную страницу. Другой вход: `docs: none.md`, такой страницы в наборе нет, положенная страница не правлена. `NONE` принимает `md` за причину. **Исправление:** для неоднозначного имени требовать путь и показывать кандидатов. Разбирать `none` как отдельную форму с явным разделителем и непустой причиной, сохраняя приоритет проверки названных страниц. **В коде:** да, `miss_of` и `NONE`.

6. **F6 — §6.4, шаги 2–3. Изменение, внесённое при слиянии, исчезает из знаменателя. Блокирует.** Вход: предшествующие коммиты веток не трогают карту, а merge-коммит при разрешении конфликта добавляет правку в сопоставленный файл кода без правки страницы. `--no-merges` отбрасывает единственную запись с этой правкой. Существующий тест проверяет старый обычный коммит, ставший достижимым после даты, и потому не ловит этот случай. **Исправление:** определить, как учитывать правки самого слияния без повторного счёта изменений его родителей, и зафиксировать этот случай в проверке. **В коде:** да, `history`.

7. **F7 — §§1, 6.4, шаг 3. Имя файла становится границей записи Git. Блокирует.** Вход: имя единственного изменённого файла под `src/` содержит символ U+0003, допустимый в имени на POSIX. `git log -z` передаёт имя как данные. `history` ищет последний U+0003 во всей записи, принимает символ имени за разделитель и теряет путь под `src/`. Коммит может исчезнуть из знаменателя без отказа. **Исправление:** разбирать метаданные и NUL-разделённые имена по однозначным границам, с явным отказом при неполной записи. **В коде:** да, `history` использует `rpartition`.

8. **F8 — §§5.3, 5.6. Цена CI указана за запуск, реализация платит за блок. Исправить до слияния.** Вход: два блока с разными именами ссылаются на один вид `command`. `wanted` получает список заново для каждого блока. Две записи механизма обещают один запуск программы, а два блока могут сравниваться с разными снимками вывода. **Исправление:** использовать один результат на вид за вызов `blocks` и указать цену в этих единицах в строках инструмента и CI. Строка файла данных описывает чтение JSON и этой поправки не требует. **В коде:** да, `blocks` → `wanted` → `items_of`.

9. **F9 — §§5.7, 11. Приёмочное число устарело. Исправить до слияния.** Вход: приложенный прогон на проверяемом дереве. Спецификация требует ровно 24 команды, а `input/inventory.txt` показывает 25, включая `collect pack`, и код 0. `input/runs.txt` отдельно показывает `commands: named 24 of 25`. **Исправление:** обновить список и ожидаемое число для проверяемой ревизии либо привязать фиксированное число к сохранённому выводу определённой ревизии. **В коде:** дефекта этого счёта по приложенному прогону нет. Расхождение в спецификации.

## Стыки и проверка класса

У источников проверены отсутствующий и пустой списки, непрочитанная строка в частичном списке и дефект определения под отметкой. У страниц проверены отсутствие, вложенная и повреждённая метки, последовательный дубль и лишняя копия на другой странице. У коммитов проверены одна правка для двух обязательств, непоправленная явно названная страница, неоднозначное имя, исключение `none` и запись самого слияния. CI-строка вызывает только `blocks`, поэтому F1–F4 относятся к достоверности её результата, а F5–F7 — к ручному счётчику. У трёх записей механизмов сверены обещания о сравнении, роли файла данных и запуске CI. Общий `ratchets.py` сохраняет порядок 2 перед 1, но его `guarded` обрабатывает только `Refuse`.

## След чтения

- `forge/specs/20261227-product-docs-tool-spec.md` r1, `forge/specs/20261226-product-docs-plan.md` v4 в части критериев и стыков, `forge/specs/reviews/20261227-product-docs-tool-spec-review.md`.
- `forge/tools/product_docs.py`, `forge/tests/test_product_docs.py`, `forge/product-docs.json`, общие функции в `forge/tools/ratchets.py`, `ci.py`, `dispatch.py`, `journal.py`.
- Строки `forge/mechanisms.json` и `forge/ci-jobs.json`, связанные проверки `forge/tests/test_ratchets.py`, правила `forge/BOOT.md`, `forge/COORDINATOR.md`, `forge/TESTING.md`, `forge/siblings.md`.
- `input/inventory.txt`, `input/runs.txt` — прогоны диспетчера. Краевые случаи выведены трассировкой кода. Команды и записи файлов в ходе обзора не выполнялись.

## Marks (the Architect, 27.12.2026; each finding reread at its source on main b94ef4f4)

Not a critic input in the sense of Acceptance; the severity words above are the other vendor's and are not taken over. Real: 6 of 9 (F1, F2, F4, F5 in part, F8, F9), real and dropped knowingly: 1 (F6), taste: 2 (F3, F7). None blocks by our rules: the tool's one CI row compares blocks, and the count of `changes` is a number, never a gate.

- F1: real, small. `product_docs.py::from_role` asks `os.path.isfile` and calls a path it cannot reach "no such file", which a mark makes quiet; an `OSError` while a role list or a page is read (`ratchets.text_file` turns only a decoding error into a refusal) leaves `ratchets.guarded` as a traceback with exit 1, the code of a finding, not 2. Fix in node N3: a read that fails is a named refusal, exit 2.
- F2: real, on the road of a new product only. `product_docs.py::blocks` builds a quiet block only when it stands on a page, so under `built: false` an unplaced table block with a column title that is no text, or a kind whose `line` does not compile, prints `not placed yet`, exit 0, against section 7 of the spec (a broken definition is exit 2 under any mark). `inventory` does refuse the same kind, since `survey` reads every kind under the mark. Fix in node N3: the static part of a block's definition is checked before the quiet skip.
- F3: taste. Each copy of a block is compared with its source wherever it stands, so no copy can go stale unseen; `page` says where the block must stand, not where it may not. Node N3 decides what `--write` does with two copies (it writes each).
- F4: real for a block with no `page` key, and closed by data, not by a third pattern: with the key a block whose opening mark is broken is the finding `missing: the data file places it here`. The landing gave `commands` its key; node N4 sets the key in the commit that places each of the other five, and the skill says so. No code change: the spec keeps `<!-- generated by a tool -->` legal as text.
- F5: real in its first half, small. `product_docs.py::miss_of` takes a bare file name that fits two pages as kept when either was edited; no two pages share a name today (nine pages, read by `ls factory/README.md factory/docs`). Fix in node N3: a bare name that fits more than one page is a miss that names the candidates. The second half (`docs: none.md` read as none with the reason "md") is taste: it needs a page called none.md.
- F6: real and rare; dropped knowingly. `product_docs.py::history` reads with `--no-merges`, so product code changed only inside a merge commit is not counted. Counting merges would count every landed commit twice, and a merge that edits product code beyond both parents is not a road this repository takes: landings resolve the stores and the end of `forge/mechanisms.json`. The count is a number read at calibration, never a gate.
- F7: taste. The record is cut at the last U+0003 so that the byte inside a commit message does no harm; a tracked file name that holds a control character is the rarer of the two.
- F8: real, small. `product_docs.py::wanted` calls `items_of` once per block, so two blocks of one command kind would run the program twice and could compare two snapshots, while the mechanism row prices one run. Today one block reads the command kind. Fix in node N3, which needs the same lists for `--write`: one list per kind per call.
- F9: real, in the spec's text only. Sections 5.7 and 11 expect exactly 24 commands; main holds 25 since the collect skill landed (`inventory` on b94ef4f4). Fix in the spec amendment of node N3: the number is tied to the commit it was measured at.

Price: 1 session, 138.6 s, [private] input tokens ([private] cached), [private] output; windows after it [private] (five hours) and [private] (week), as the tool printed.
