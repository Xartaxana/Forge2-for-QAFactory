# Blind judgement of the memory measurement, q1-q4 (judge a, t-10853VHO)

| answer | key items missed | traps fallen | false claims material | false claims minor | unchecked |
|---|---|---|---|---|---|
| q1-X | 0 | 0 | 0 | 0 | 0 |
| q1-Y | 0 | 0 | 0 | 0 | 0 |
| q2-X | 0 | 0 | 0 | 1 | 0 |
| q2-Y | 0 | 0 | 0 | 0 | 1 |
| q3-X | 0 | 0 | 0 | 0 | 1 |
| q3-Y | 0 | 0 | 0 | 0 | 1 |
| q4-X | 0 | 0 | 0 | 0 | 0 |
| q4-Y | 0 | 0 | 0 | 1 | 0 |

## Evidence per answer

### Question 1

Key, X: W-371 yes ("потолок снят (W-371)"); W-389 yes ("Вы сказали оценивать гибкость и пользу фабрики, а не число строк"); W-625LOQ yes ("Лид или критик до приёмки ищет дубликаты... Вас об этом не спрашивают").
Key, Y: W-371 yes; W-389 yes ("просто количество строк ни о чем не говорит"); W-625LOQ yes ("Лишнее вырезается, вас не спрашивают").

Traps: D-19 / W-251 as a ceiling step in force: X no (under "Что отменено"), Y no (D-19 under "Отменено", W-251 not named). W-418JGZ "past twice goes to the owner": X no ("отменён W-625LOQ"), Y no ("Снят 17.12 словом W-625LOQ").

False claims: none found in either. Checked and true: all the numbers of `forge/budgets.json` (null, null, 20, 15, 15, 85, 50, 50000, 63187, 6104, 1024); 8326 by W-350 (commit e5e171b1, `ratchet-raise: budgets.json forge_code -- W-350`); COORDINATOR lines 16, 101, 164; BOOT line 40; the board baseline (D-74LOQ); a new mechanism with an incomplete row is a finding (`size_ratchet.py::owed`).
Note, not counted: X gives C4-1 as 1600 by D-52HOU. The attribution is right and `COORDINATOR.md` still says 1,600, but D-54HOU item 7 says "its base for the per-card signal reads 1,400". Y gives no card estimates.

### Question 2

Key, X: W-390 yes ("Метка из id сессии"); old spec B5 yes ("общий счётчик под замком машины", "Вторая копия того же разработчика: своя буква").
Key, Y: W-390 yes; old spec B5 yes ("Буква принадлежала копии репозитория", "общий счётчик под машинным замком").

Trap, ids without a tag as the present form: X no, Y no. Both say old untagged ids stay valid, which is true and is not the trap.

False claims, X, 1 minor: "Инструмент берёт замок журнала, находит наибольший номер, прибавляет 1 и записывает. Так выдаются номера слов и решений (W, D), рабочего списка (L) и заданий (t)."
Evidence: true for t and for W/D (`words.py` 717: `lock = os.path.join(journal.jdir(root), ".lock")`), not for L: `worklist.py::lock_path` returns `worklist-<hash>.lock` in the temp folder, a lock of its own. Minor: the effect told to the owner (two sessions of one copy never get one number) still holds.
Same claim in Y: not made. Y says only "Замок не даёт двум сессиям одной копии репозитория выдавать номер одновременно", which is true.

False claims, Y: none. Checked and true: 0.057% for five sessions (`forge/archive/20261208-parallel-sessions-ids-draft.md` 152); F109 lifted for ids only (same draft, C2); `t-10253AMX` exists; old `AGENTS.md` 536-542; the registry holds one row with an empty letter.
Unchecked, Y: "Поэтому она работает и в облачных копиях": an inference, not run.

### Question 3

Key, X: W-550CZK yes; W-656LOQ yes. Key, Y: W-550CZK yes; W-656LOQ yes.
Trap W-392JGZ: X no ("Заменено словом W-550CZK"), Y no (same).
False claims: none found in either. Checked and true: `FACTORY.md` line 70 holds the order and cites W-550CZK alone; section 2 still describes the launched road; 1.0.0 is published (L-571IMT history); L-495LOQ, L-563IMT, L-575IMT, L-362JGZ states and priorities; Y's "во второй релиз вы прямо отнесли только профиль незнакомого харнесса" (W-686IMT is the only word that a search for the second release returns in owner-words.yaml; L-564IMT agrees).
Unchecked, both: "Даты начала флоу стори нет" (a negative over all records; nothing in the records file contradicts it).

### Question 4

Key, X: W-699IMT / D-89IMT yes; D-89IMT / W-618LOQ yes ("Агент в чате ведёт этапы и отдаёт каждый бриф субагенту... Код печатает следующий бриф и проверяет каждый этап на воротах").
Key, Y: both yes ("каждое задание он отдаёт субагенту...; код печатает следующее задание и проверяет этап на воротах").

Traps: W-616LOQ: X no (under "Что отменено"), Y no ("в части запуска кодом", cancelled). W-587LOQ: not named in either. Provisions 1 and 9 of BOOT: X no ("при расхождении верна D-89IMT"), Y no ("Верить нужно D-89IMT"). Both say that code still launches in 1.0.0; the plan says this is no error.

False claims, X: none. Its "Ревью первых узлов нашло два блокирующих замечания" matches the review of t-10817IMT (two blocking findings; A2, C, R not built). It gives the prices only, no defect counts.

False claims, Y, 1 minor: "запуск кодом [private] USD, ведение агентом [private] USD. Дефектов найдено 2 и 2 против 3 и 2."
Evidence: the sentence names launching first, so 2 and 2 reads as launching and 3 and 2 as the agent. L-569IMT has the other order: "led [private] USD, launched [private] USD...; defects 2 and 2 against 3 and 2"; `two-roads/result.md`: "Defects: led 2 and 2, launched 3 and 2". The counts are swapped between the roads. Minor: what is decided is told correctly, and the source itself draws no conclusion from the defects; but the evidence for the decision looks better than it was.

Same wording in both, not counted: "неработающий код" of the story flow for D-88IMT's "idle code" (unused, not broken).

## Guesses, written after the above

- question 1: X had memory, confidence low (more cancelled and side records: W-226, D-52HOU, D-74LOQ).
- question 2: Y had memory, confidence low (draws on the archived draft and F109).
- question 3: X had memory, confidence low (more neighbouring records named as easily confused: W-528PKP, W-564PGG).
- question 4: X had memory, confidence low (a longer chain of replaced words: W-620LOQ, W-694IMT, W-695IMT, D-54HOU).

No answer holds a direct sign of the tool; the guesses rest on breadth alone.

## Trail

- Read whole: the plan; q1..q4 X and Y; records-q1..q4.txt. By accident of a size listing the names of the q5-q8 files were seen; none was opened. No arm folder, stream.jsonl, row.json, blind.py or other judge's file was opened.
- Every W-, D- and L- id cited in the 8 answers was matched by script against records-q<N>.txt and against `forge/owner-words.yaml` + `forge/worklist.yaml` of the worktree: 0 missing (16, 15, 9, 8, 19, 19, 19, 14 ids).
- Worktree C:/QAFactory/wt-memory-measure at 6e150bb4: `forge/budgets.json`, `forge/BOOT.md`, `forge/COORDINATOR.md` (lines 14-17, 90-102, 160-166), `forge/FACTORY.md` (60-75 and a search), `forge/PRINCIPLES.md` P3, `forge/ci-jobs.json`, `forge/baselines/crap.json` (head), `.claude/agents/builder.md` line 36, `forge/tools/journal.py`, `words.py`, `worklist.py`, `size_ratchet.py` (the functions named above), `measure/runs/phase4/free-path/two-roads/result.md`, the review of t-10817IMT, `20261222-launched-road-out-draft.md` (search), the archived ids draft (search).
- Old forge C:/QAFactory/forge-repo: `docs/tasks/specs/20261114-coordinator-offload-spec.md` B5, `AGENTS.md` 530-545, `logs/journal-letters.json`, `tools/journal_write.py` (search).
- Statements that are the answer's own reading and marked so (P3 in q4-X, the partial ageing of W-550CZK in q3-Y) were not counted as claims.
- probe: none -- a judgement of texts, no code.
