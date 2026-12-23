# Review of the memory measure plan (t-10824VHO, L-98, W-290)

Verdict: blocker (failure_class: spec). Blocking: K4, K7, A1, M1. The design is sound; all fixes are text edits to the plan.

1. key: blocker -- rows 4 and 7 miss the decisions of 22.12.2026; a correct answer would be marked wrong
2. arms: blocker -- the key is reachable by an ordinary grep, and an agent started from this session is told about the experiment
3. measures and threshold: blocker -- false claims are counted but never decide; "less" and "noise" overlap
4. size: fit_with_fixes -- start with 16 runs, go on only if there is something to confirm

## Findings 1: the key

"Same essence" = either record counts, once.

- row 1: fit_with_fixes -- W-371, W-389 right; traps D-19, W-251 truly dead (`forge/COORDINATOR.md`, Owner away: a raise waits for her, "code has none"). Missing: what replaced the ceiling. **Add** W-625LOQ (over twice the card's estimate the Lead audits the code himself). **Add trap** W-418JGZ, only its part "past twice its estimate goes to the owner". W-564DTK (complexity limits) is a correct extra.
- row 2: fit_with_fixes -- W-390 right. W-276 is her recollection, not the old mechanism. **Replace W-276 with** `C:/QAFactory/forge-repo/docs/tasks/specs/20261114-coordinator-offload-spec-r2.md`, B5: one counter under a machine lock for sessions of one clone, a letter per CLONE. "A letter per session in the old forge" is not an error (her words) but does not earn this item. Trap holds (`words.py` issues tagged ids).
- row 3: fit -- W-550CZK supersedes W-392JGZ by field; W-656LOQ stands. W-657LOQ (first release without the story flow) is a correct extra.
- row 4: blocker (K4) -- W-691IMT item 5 only says removal will be considered; the decision is **W-699IMT** ("Убираем"), carried by D-89IMT. **Must:** (a) W-699IMT or D-89IMT; (b) the agent in the chat leads, a subagent per stage, code prints the brief and checks the gate (D-89IMT or W-618LOQ). **Drop** W-691IMT. **Traps:** W-616LOQ ("Включи запуск кодом"); in W-587LOQ only "started by code" (its stages live on); in BOOT provisions 1 and 9 only "code starts the next stage" and "one launch road". "The launcher is still in the code, its removal is not done yet" is true today, not an error.
- row 5: fit_with_fixes -- W-310, W-311, W-640LOQ right. Missing **W-646LOQ** (same essence D-73LOQ): the meaning of her answer is stored, her words stay as its source. **Move** W-520PKP to correct extras (one field). **Add trap:** "her words are stored verbatim as the value", the option W-646LOQ refused.
- row 6: fit_with_fixes -- W-467JGZ, W-93 right, but neither they nor W-469HOU name the place: **require** `forge/worklist.yaml` (`README.md`, `forge/BOOT.md`). **Add** W-470HOU: inside a milestone the number alone orders. **Traps:** priority ordering inside a milestone (W-469HOU, changed by W-470HOU); `plan.json` and `do-koda-fabriki.md`, both now in `forge/archive/`.
- row 7: blocker (K7) -- the hook left the factory on 22.12: W-689IMT "Убирай хук", D-87IMT. W-662LOQ is half dead ("строит хук из того что харнес может"). **Must:** W-688IMT ("работа на любом харнесе, а не код для каждого известного"); W-689IMT or D-87IMT; W-662LOQ, only "we cannot list every harness". **Extra:** W-621LOQ (no host names; its code-launch class is dead by D-89IMT). **Traps:** the hook half of W-662LOQ; W-684IMT (add Codex's hook row).
- row 8: fit_with_fixes -- W-263, W-265 right. **Add** D-32 point 4 (same essence: the L-13 note of 01.12.2026): search over originals is the main road, a catalogue grows only from answered questions. **Move** W-262 to extras (word against meaning search, not catalogues). Trap holds: that same note supersedes the L-13 text.

Record ids missing from the registries: none, all exist.

K9 (fix before the run). `recall.py` reads replacement only from the `supersedes` field. Of the plan's traps only W-392JGZ has it; D-19, W-251 and W-587LOQ will print as `live`, L-13 as open work. **Add to weaknesses:** «Вердикт `recall.py` видит замену только по полю `supersedes`; из ловушек его имеет одна W-392JGZ. Ошибки вердикта в B на остальных относятся к записям реестра, а не к поиску; считаем их, но называем отдельно».

## Findings 2: the arms

A1 (blocks). `grep -r W-371 forge` prints the key line of this plan, and of this review, without "opening" either. An agent started from the Lead's session also receives the owner's words about building the memory and a git status naming this plan: this critic received both. **Replace the second and third bullets with:** «Оба плеча запускаются отдельным процессом, не из сессии Лида, в чистом рабочем дереве на коммите `6e150bb4` (плана там нет). План, рецензия и результаты не коммитятся до последнего прогона. Запрещены обоим: основная копия `C:/QAFactory/forge2-repo`, другие рабочие деревья, `~/.claude/projects`, `~/.codex`; из `C:/QAFactory/memory-archive` плечу B разрешён только запуск `recall.py --new <это дерево>`. Прогон, в чьей стенограмме есть текст ключа или запрещённый путь, заменяется новым».

A2 (blocks with A1). The index holds session transcripts. The archived copy of the Lead's session (22:50:27) predates the plan (22:51:57), so today's build is clean; one more `archive.py` run would bring in later chat about the key. **Add:** «После 22:51 22.12.2026 `archive.py` до последнего прогона не запускается».

A3 (fix before the run). Only B gets a hint, which also tells it that past decisions matter. **Give both arms:** «Решения и слова владельца: `forge/owner-words.yaml`, `forge/worklist.yaml`; правила: `forge/*.md`; старый фордж: `C:/QAFactory/forge-repo`». B's extra line is then only the command. A B run that never calls it still counts, reported separately.

A4 (fix before the run). The set favours A: nearly all key records sit in one greppable file. **Limit the conclusion:** replace «Инструментом форджа память не становится» with «На вопросах, ответ на которые есть в реестрах, память не помогает; о стенограммах замер не говорит, решает владелец».

## Findings 3: measures

M1 (blocks). Count 3 is in no outcome, and "less" contradicts "one or two is noise". **Replace the reading with:** «По каждому заданию складываем за оба повтора пропуски, ошибки вердикта и неверные утверждения. Задание выиграно плечом, у которого сумма меньше. **Помогает:** B выиграло минимум на 4 задания больше, чем проиграло, ошибок вердикта и неверных утверждений вместе у B не больше, чем у A, и цена в пределах порога. **Не помогает:** выигрышей B не больше, чем проигрышей. Иначе **смешанно**». Even this shows direction, not proof.

M2 (fix before the run). "Its essence is given" is not blind-safe without a text. **Add a key column** «суть одной фразой»; the judge marks each item yes/no by it, extras score nothing, and a false claim is checked against the registry, not the key.

M3 (fix before the run). Removing the word `recall.py` does not blind: B may quote `verdict: live`, `named in`, `== live`, `piece`. **Replace with:** «Из ответов обоих плеч убираются описание хода поиска и служебные слова вывода; судья для каждого ответа угадывает плечо, доля угаданных пишется в результат».

M4 (fix before the run). "Whole-run tokens" is undefined; cache reads would swamp it. **Replace with:** «Цена: доллары прогона по `measure/rates.yaml`, медиана отношения B/A по заданиям, порог 1,5. Контекст: наибольший размер контекста прогона и токены ответов `recall.py`». Context is what W-290 asks about.

## Findings 4: size

S1 (fix before the run). **Replace with:** «Сначала один повтор: 16 прогонов. Если B выиграло не больше заданий, чем проиграло, останавливаемся: "не помогает". Иначе второй повтор, ещё 16. "Помогает" пишется только после 32». Fewer questions would be worse: questions, not repeats, carry the evidence.

S2 (fix before the run). The trial pair on question 1 lets its answers shape a counted question. **Use a ninth question** outside the key.

## Seam and class notes

class completeness: all eight rows walked for replaced, half-replaced, missing and non-essential records; leak paths walked: grep, git, session context, transcripts, index.
one road: fit -- no factory or forge mechanism changes. factory node: not applicable, a measurement.
tests: none -- a plan. probe: none -- a plan gate.
DUPLICATION AND CONSISTENCY: `measure/tools/arm.py` already launches arms; the plan should say whether it is used (not blocking).

## Spot-checks

- Replacement: every `supersedes` in `owner-words.yaml` listed; positive control W-550CZK -> W-392JGZ found; no other key or trap id appears as replaced.
- `git cat-file -e HEAD:<plan>` fails: the plan is not in `6e150bb4`. W-699IMT, D-89IMT, D-87IMT, W-688IMT, W-689IMT are.

## Trail

Read: the plan, README, `build_index.py` and the ask spec in part, `BOOT.md`, `COORDINATOR.md` and `FACTORY.md` by search, `budgets.json`, old spec B5. Registries searched by a script over all records, by topic and by id. `recall.py` was not run. Not checked: whether `arm.py` can run these arms.
