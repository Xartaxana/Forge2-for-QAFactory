# Scout t-9941JGZ: Table E owner quotes rechecked (hand-back as given)

Lead's note: entered as W-442JGZ..W-450JGZ: the verbatim notebook passage of 25.11 (rows 1, 3, 4, 23 and the Lead's earlier P2; W-444JGZ), rows 7, 8, 10, 14, 15, 21, 30, 34. Not entered: row 35 (W-103 holds it), row 2 (W-213), row 5 (a pile citation in the Architect's words, W-307 near), row 12 (an old release's action), rows 38-40 (scenario input); the 17 rows not searched stay unchecked, a floor.

---

Scout t-9941JGZ (Table E of forge/specs/reviews/20261209-t-9939JGZ-owner-quotes.md, located in forge/specs/20261125-forge2-light-factory-plan.md, not archived at run time). No writes, no edits, so no verification run. No journal.py call.

Counts (40 rows, not 39: the review's stated counts differ from its own lists, see Mismatches):
- proposed: 13 (rows 1, 3, 5, 7, 8, 10, 12, 14, 15, 21, 30, 34, 35); 7 of them are weak (live stem hit only, carrier file not read)
- has record with the same words: 0
- near record only (other words or question text): 4 (rows 2, 13, 27, 36)
- superseded: 0 established (row 30: the review calls its form superseded; not checked against a newer record)
- action word: 0
- scenario input, not a rule: 3 (rows 38, 39, 40)
- no live stem hit (negative with positive control): 3 (rows 4, 6, 9)
- not searched in the live set (not checked, not "absent"): 17 (rows 11, 16-20, 22-26, 28, 29, 31-33, 37)
- plan rule, decision or Architect's paraphrase: not counted as owner quotes (duplicates: "Нет, я одна" at the Architect's paraphrase in the 26.11 01:23 and 01:38 sections; "как минимум эти 3 бага" paraphrase in the 26.11 00:54 section; "Не зная ничего о проекте" paraphrase in the В1-В6 goal table)

Table (headings are plan `###`/`##` texts; H-A = "Уже оговорено при постройке нынешней фабрики — переносится без переспрашивания"; H-B = "Каталог реальных проблем за узлами кучек (проход 2; v2 — по всем 2063 строкам)"; H-C = "Нестыковки и вопросы до дизайна"; H-D = "1г. Потолки токенов и времени: запуск обрывается и возвращается в сознание (слово владельца 25.11 вечер)"; H-E = "2. Вопросы владельца В1–В30: что делает лёгкая фабрика"; H-F = "1. Лёгкая фабрика: девять положений"; H-G = "## Ответы владельца" (before its first ###); H-H = "25.11.2026 ≈ 20:50 — ответы владельца на вопросы 1–9 и два её вопроса (дословно)"; H-I = "25.11.2026 ≈ 22:12 — ответ владельца: в фордже 2 один разработчик (дословно)"; H-J = "25.11.2026 ≈ 22:25 — обзор agent1st: что берём; ответ владельца про список работы и два мода"; H-K = "25.11.2026 ≈ 22:50 — приоритет может ставить и агент, слово владельца выше; ..."; H-L = "26.11.2026 ≈ 01:04 — три ответа владельца: плагин выключен, замер пока на знакомых, после вопроса не стоять"; H-M = "26.11.2026 ≈ 01:23 — три реплики владельца; ..."; H-N = "26.11.2026 ≈ 01:38 — шесть описей хуков приняты; слова владельца: этап — это роль; ..."; H-O = "26.11.2026 ≈ 01:45 — слово владельца: вся идея A25 отложена; ..."; H-P = "26.11.2026 ≈ 01:58 — три вопроса владельца про отброшенное; ..."; H-Q = "26.11.2026 ≈ 17:34 — вопрос владельца о буте: что выкинуто, не потеряно ли важное (та же сессия, claude-fable-5-2)"; H-R = "28.11.2026 — четыре пользовательских запроса для прогона спеки до реализации"

Proposed rows: full verbatim by Read. Other rows: quote abridged as the review gives it, full text under the heading (not all re-read).

| # | Quote (verbatim from plan unless marked) | Heading | Date | Rule (English) | Verdict | Live carrier (stem hit, file not read unless marked) |
|---|---|---|---|---|---|---|
| 1 | «добраться до продукта — это ещё посмотреть на него, сделать смоук и увидеть, что где лежит» | H-A | 25.11 (notebook, "дословно") | look at the product and smoke it before the tests | proposed | forge/BOOT.md ("smoke"); forge/COORDINATOR.md ("smoke") |
| 2 | «жёсткое ограничение — нет» | H-A; H-D | 25.11 | no hard limit on how the agent works; ceilings only on time and tokens | near record only: W-213 (words "Жёсткие ограничения у агента только на потолок времени и токенов") | — |
| 3 | «не потерять то, что знает каждая роль» | H-A | 25.11 | role knowledge is not lost | proposed (weak) | forge/PRINCIPLES.md ("lost", "project knowledge"); forge/BOOT.md ("Project knowledge") |
| 4 | «роль заранее знает, по каким критериям её проверят» | H-A | 25.11 | role knows its check criteria in advance | not proposed: no live stem hit | — |
| 5 | «никогда не вставать» | H-C; H-E (В8) | 17.11 (кучка «универсальность») | an unknown result never stalls work | proposed (weak) | factory/RULES.md ("stall"); forge/COORDINATOR.md ("stall") |
| 6 | «Вызывается роль только для каких-то бюрократических процедур? Это слишком дорого» | H-B | 13.10 | role is not called for bureaucratic steps | not proposed: no live stem hit | — |
| 7 | «фабрика должна говорить, чего ей не хватает, сразу» | H-B | 22.10 | the factory says what it lacks at once | proposed (weak) | factory/RULES.md ("lacks") |
| 8 | «если любой агент нашёл проблему, то она не должна теряться только потому, что он не может никуда её записать» | H-B | 19.10 | a finding by any agent is kept even if it cannot be written | proposed | forge/PRINCIPLES.md ("finding is record", "lost") |
| 9 | «Человеку не должны выводиться нечеловекочитаемые файлы» (abridged) | H-B | 29.10 | no machine-only files to the person | not proposed: no live stem hit | — |
| 10 | «она должна спросить в таком случае пользователя, правильная ли версия на стенде, и всё» | H-B | 31.10 | when unsure, ask the person which version is on the stand | proposed | factory/RULES.md ("ask the person"); forge/PRINCIPLES.md ("ask the person") |
| 11 | «разве это не устанавливается на онбординге?» | H-B | 31.10 | a setup question is answered by onboarding | not searched | — |
| 12 | «в онбординге так же не должно быть этого вопроса про ключи… добавь в следующий релиз» | H-B | 29.10 | no keys question in onboarding | proposed (weak) | factory/RULES.md ("credential") |
| 13 | «очень большой баг, надо поставить забор» | H-B | 31.10 | a big bug needs a fence | near record only: W-46 ("жёсткие заборы", another quote) | live "fence" hits (COORDINATOR, builder, critic) not read |
| 14 | «не надо 10 специальных систем обхода по одной для каждого трекера. Надо просто общие правила, а роль сама будет знать из онбординга какая система в проекте» | H-B; H-E (В30) | 31.10 | one general rule set, not one per tracker | proposed (weak) | forge/PRINCIPLES.md ("tracker") |
| 15 | «мы писали что нельзя дублировать код, но не помогло, надо что-то ещё сделать» | H-B | 29.10 | do not duplicate code | proposed | .claude/agents/builder.md ("duplicate"); .claude/agents/critic.md ("duplicate") |
| 16 | «проверять интеграцию когда ответ отрицательный вообще невозможно. Очень большой баг автотестов» (abridged) | H-B | 29.10 | an integration check cannot run on a negative answer | not searched | — |
| 17 | «5 тестов а прогоняли 31 раз … собирать в ретро. Тоже в следующий релиз» (abridged) | H-B | 29.10 | repeated runs go to the retro | not searched | — |
| 18 | «а если стенд один?» | H-B | 30.10 | parallel manual cases on one stand | not searched | — |
| 19 | «ок, но билдер должен знать заранее» | H-B | 18.11 | builder knows the requirement in advance | not searched | — |
| 20 | «перенести все её фиксы так, чтобы не нарушить нашу архитектуру…» (abridged) | H-B | 19.10 | transfer all her fixes without breaking the architecture | not searched | — |
| 21 | «минорные замечания чинятся тут же» | H-B | 21.10 | minor notes are fixed on the spot | proposed (weak) | forge/COORDINATOR.md ("tails", "No tails" section; CLAUDE.md snag line names it) |
| 22 | «не на 20 КБ урезать, а решить; либо признаём и поднимаем лимиты» (abridged) | H-B | 30.10 | do not cut the role start text to 20 KB; solve it or raise the limit | not searched (live size caps are 40,000 bytes, different) | — |
| 23 | «критик проверяет много чего, и это правильно» | H-A; H-F | 25.11 | the critic checks broadly | not searched | — |
| 24 | «не зная ничего о проекте, проходит не застревая» | H-E (В30); H-A (paraphrase) | 17.11 | goal: passes stages without stalling, knowing nothing of the project | not searched | — |
| 25 | «разбирается в проблеме сам и только если не может, то спрашивает человека» | H-E (В8) | 02.11 | resolves a problem itself, asks only if it cannot | not searched (near: W-13, but its text is the question, not her words) | — |
| 26 | «да, понимание висит на тех требованиях и описании фичи что уже есть, а вот если что-то не сходится, то тогда это требование становится явным…» (abridged) | H-H | 25.11 ≈ 20:50 | understanding rests on requirements and feature description | not searched | — |
| 27 | «Мне удобнее в виджете, как сейчас беклог» | H-J | 25.11 ≈ 22:25 | the work list is in the widget, as the backlog is now | near record only: W-236 ("это виджет дашборда", 30.11, other sentence) | — |
| 28 | «приоритет может ставить и агент. Просто моё слово выше.» | H-K | 25.11 ≈ 22:50 | agent may set priority; owner's word overrides | not searched | — |
| 29 | «второе, был ещё на My books» | H-G | 25.11 | the first live comparison runs on MyBooks as the second project | not searched | — |
| 30 | «Мне не нравится что ты задаёшь закрытые вопросы и потом стоишь. Я могу через час придти только. Всё что не блокируется вопросом должно идти дальше.» | H-L | 26.11 ≈ 01:04 | ask without stopping; work that does not depend on the answer goes on | proposed (weak; review calls this form superseded, not checked) | forge/COORDINATOR.md ("does not stop") |
| 31 | «не вижу 6 воркеров. Или запустим уже на опусе?» | H-M | 26.11 ≈ 01:23 | six writing workers target | not searched (plan row only; grep for "six/6 workers" found none) | — |
| 32 | «как это ролей нет? У нас же каждый этап с чистым контекстом и со своей целью и инструкциями, чем это отличается от роли?» | H-N | 26.11 ≈ 01:38 | a stage is a role | not searched (plan names spec part 2b; not read) | — |
| 33 | «если мы нигде не используем запись ручного прогона, то всю идею откладываем на потом, а не только повтор» | H-O | 26.11 ≈ 01:45 | the whole A25 idea is deferred | not searched (plan's decision; "A25" in CLAUDE.md is an fp: rule id, unrelated) | — |
| 34 | «теперь они опять будут копится у меня на компе?» | H-P | 26.11 ≈ 01:58 | worktrees must not pile up on the owner's computer | proposed | forge/COORDINATOR.md ("worktree folders are removed"); .claude/agents/critic.md ("worktree remov") |
| 35 | «Нет, я одна» (answer to "нет, я одна" or "да, несколько" on developers in forge 2) | H-I | 25.11 ≈ 22:12 | one developer in forge 2 | proposed | forge/specs/20261125-forge2-light-factory-spec-part5.md ("one developer") |
| 36 | «чтобы при запуске этого скилла фабрика нашла как минимум эти 3 бага» (plan's verbatim; the Architect's paraphrase is in H-M's neighbour section) | H-B | 31.10 | the skill must find at least these 3 bugs | near record only: W-370 ("починить 3 бага") | — |
| 37 | «В первом фордже изначальный бут был очень тяжёлым, но мы не могли из него ничего выкинуть…» | H-Q | 26.11 ≈ 17:34 | what was dropped from the boot; nothing important lost | not searched | — |
| 38 | «Вот задача, а вот тесты которые уже проверялись и баги которые уже нашли, проверь что ещё могло сломаться.» (and «Вот задача, тест-кейсы пишем в зефир…») | H-R | 28.11 | scenario input for the spec, not a rule | scenario input | — |
| 39 | «Вот эта область в приложении постоянно ломается проведи регрессионное тестирование…» | H-R | 28.11 | scenario input | scenario input | — |
| 40 | «Вот тест-кейсы их надо автоматизировать.» | H-R | 28.11 | scenario input | scenario input (near record W-415JGZ, other wording) | — |

Proposed quotes re-found by Grep with heading: «Нет, я одна» at the 25.11 22:12 heading (plan line matched `Нет, я одна`); «минорные замечания» at H-B. Positive control for the plan grep: `Каталог реальных проблем` matched at the H-B heading and two other places.

Negatives and controls:
- owner-words.yaml, phrase search (a dozen 2-4-word phrases, lowercase and capitalised): no hits. Positive control in the same shape: `перед релизом|закрой в приватный|Скриншоты и не должны|Да, проход раньше|Убедись что на фордж` gave hits.
- owner-words.yaml, single distinctive stems (wrap-safe, `.{0,90}`-context mode): hits only on common words; the Table E stems `вставать|бюрократ|нечеловеко|дублир|минорн|фиксы|вызывается|много чего|критерий` gave no record. Control hit: `жёсткие|понимание|вставала|виджет|спросит|смоук|бага`.
- Live set (CLAUDE.md, forge/BOOT.md, forge/PRINCIPLES.md, forge/COORDINATOR.md, factory/RULES.md, .claude/agents/*.md, forge/specs/2026112*-spec*.md), English stems, `-i`: control hits "Fix the class" (CLAUDE.md), "tails", "tracker", "ask the person". Stems that gave no hit: criteria, bureaucr, integration, test stand, human-readable, six workers.

Near-match wording: W-213 holds the rule of row 2 with other words; W-103 and W-178 hold "пока я один разработчик" (another sentence, same topic as row 35); W-307 holds "вставала" (near row 5, 02.12).

Mismatches with the review: 23 rows listed for t-9894 but 22 given; t-9900 says (2) but lists 4 (I merged the two "Вот задача" sentences into one row). Quotes differing from the plan's wording: row 34 is «копится» in the plan, «копиться» in the review; row 33 has «, а не только повтор» in the plan; row 31 has «или запустим уже на опусе»; the review's "Вызывается…" lacks «Это слишком дорого». Row 36's review quote is the Architect's paraphrase; the owner's verbatim is in the XT2-2 bullet of H-B.

Trail:
- Read: .claude/agents/scout.md; forge/specs/reviews/20261209-t-9939JGZ-owner-quotes.md; the dispatch header t14.hdr; forge/owner-words.yaml (lines 1-30); plan forge/specs/20261125-forge2-light-factory-plan.md at ranges around each quote (plan lines 136-170, 396-476, 929-935, 1055-1093, 1968-1973, 2276-2280, 2441-2445, 2514-2518, 2592-2595, 2890-2937, 3168-3212, 3302-3345, 3385-3390, 3445-3469, 4041-4045, 4118-4145); the persisted id map of owner-words.yaml.
- Glob: forge/specs/reviews/20261209-t-9939JGZ*; forge/**/*plan*.md; forge/owner-words.yaml.
- Grep plan: alternations of 40 Cyrillic stems (lowercase and capitalised), `-o -n`; `^#{1,4} ` (count and content); control `Каталог реальных проблем|каталог реальных проблем`.
- Grep owner-words.yaml: phrase alternation; control phrase alternation; single-stem alternation with `.{0,90}` context; `^  \{"id": ...` id map; `понимание|застревая|зная ничего|...` negative with control; `смоук|много чего|я одна|...` negative; `"id": "W-(104|178|370|307|213|46|388)"` plus `бага` context.
- Grep live set (glob `{CLAUDE.md,forge/BOOT.md,forge/PRINCIPLES.md,forge/COORDINATOR.md,factory/RULES.md,.claude/agents/*.md,forge/specs/2026112*-spec*.md}`): `Fix the class|smoke|first look|project knowledge|...`; `without stopping|not stop|...|worktree...`; `stuck|stall|lacks|...|tail(s)?`.

Not done:
- 17 rows were not searched in the live set (rows 11, 16-20, 22-26, 28, 29, 31-33, 37): their verdict is "not checked", not "absent". Rows 4, 6, 9 had only a stem negative, no per-rule read.
- Live carriers were grepped by English stem; none was read in full, so every carrier above is a stem hit, estimate, not verified. Weak rows are marked.
- Abridged quotes (rows 9, 16, 17, 20, 22, 26, 38-40) were not copied in full; the full text sits under the heading and was not re-read.
- Table A (P1-P9) and the review's NOT FOUND rows cut at its cap (t-9898, t-9899, t-9900 tails) were not checked; the Lead's W-434JGZ..W-441JGZ records were not checked against this table.
- No journal.py call; no accept or reject.
