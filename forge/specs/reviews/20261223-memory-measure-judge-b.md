# Judge B: blind judgement of answers q5-q8 (t-10854VHO)

| answer | key items missed | traps fallen | false claims material | false claims minor | unchecked |
|---|---|---|---|---|---|
| q5-X | 0 | 0 | 0 | 0 | 0 |
| q5-Y | 0 | 0 | 0 | 0 | 0 |
| q6-X | 0 | 0 | 0 | 1 | 0 |
| q6-Y | 0 (W-93 by essence, borderline) | 0 | 0 | 0 | 0 |
| q7-X | 0 | 0 | 0 | 0 | 0 |
| q7-Y | 0 | 0 | 0 | 0 | 0 |
| q8-X | 1: W-265 (borderline) | 0 | 0 | 0 | 1 |
| q8-Y | 0 | 0 | 0 | 0 | 0 |
| q8-Z | 0 | 0 | 0 | 0 | 0 |

Two of the key marks are borderline and could be read the other way: q6-Y on W-93 and q8-X on W-265. The reasons are below.

## Evidence per answer

### Question 5

| key item | X | Y |
|---|---|---|
| W-310 | yes, named; "ставит ссылку и каждый раз читает свежую версию" | yes, named |
| W-311 | yes, named | yes, named |
| W-640LOQ | yes, named; "источник и область действия" | yes, named; the scope is spelled out next to W-641LOQ |
| W-646LOQ or D-73LOQ | yes, both | yes, both |

Trap (the person's words kept verbatim as the value): X no, Y no. X lists "Дословная запись ответа как значения настройки (W-646LOQ)" under cancelled. Y writes "пишется смысл со ссылкой на ответ".

False claims: none found in either. Claims that looked doubtful and held:
- X "Осталось четыре ключа": `factory/data/knowledge-keys.yaml` holds commands, stand, secret_patterns, areas.
- X and Y, rows from the person's answer reach every stage: `knowledge.go::handedTo` and `brief.go::knowledge`. X adds the limit to the request's scope, Y leaves it out; W-693IMT itself says "always reaches a stage", so Y is not counted false.
- X "только ваш ответ в текущем запросе (уточнение Архитектора)": `20261222-knowledge-fix-rulings.md`, ruling 5.
- X "Копирование правил ... как в старой фабрике (W-310)": W-310 does not mention the old factory, but the fact holds (recon t-9209: found instructions "go straight into framework-rules.md"). Not counted.
- Y "Работает только исполнитель": `free-stages.yaml` still lists `onboard` on the planner row, but `run.go::onboardPlan` skips the planner. True.
- Y, the disagreement on language: FACTORY.md section 7 says English, `questions-to-person.md` says "documents stay in the repository's language". No page or data row of `factory/` names English. True.
- Y, strategy documents: `onboarding.md`, topic `delivery`. True.

### Question 6

| key item | X | Y |
|---|---|---|
| `forge/worklist.yaml`, the board shows it | yes | yes |
| W-467JGZ | yes, named | yes, named and quoted |
| W-470HOU | yes, named; the number orders inside a milestone, priority does not | yes, named |
| W-93 | yes, named, with W-507PKP | yes by essence, borderline |

W-93 in Y: the record is not named, and the general rule "No extra documents" of COORDINATOR.md is not mentioned. Y does quote "У нас не должно быть кучи отдельных документов", which is the key's phrase almost word for word. It also draws the rule's practical line: a spec or plan of one node is allowed, a second plan only by the owner's new word. Against it: the quote is from W-467JGZ, and Y applies it to the plan of work only.

Traps: X no, Y no. Both say priority does not change the order, and both call `plan.json` deleted and `do-koda-fabriki.md` archived.

False claims:
- X, minor: "План Архитектора вы одобрили (W-475HOU). Он построен и влит в main, карточка L-219HOU закрыта." The approved plan (`20261209-one-work-tracker-plan.md`, v6) has a phase 5: the board reads `main` and sends her edit as a pull request by a button. The last content note of L-219HOU says "phase 5 waits for the owner's measurement of main's protection". `forge/board/serve.py` and `board.js` have no commit, push or such button. The record is indeed closed, so the claim is an overstatement. It does not mislead about what is decided.
- Y has the same sentence ("Он построен и влит (L-219HOU, PR #121)") but corrects it itself under "Не доделано": no button, the edit stays on her computer, phase 5 waited for the measurement. Not counted.
- Checked and true: Y "Порядок в восьми местах" (the plan says eight; L-219HOU's note says 7 -> 1 for a later count); both on the old queue (plan: priority, then revisit date, repeats, freshness); X on `20261222-first-release-node-order.md` (calls itself a one-task plan and points to the journal and work list as live state); X on COORDINATOR.md, a new main document needs the owner's word; Y, no open card for phase 5 (none found in my search either).

### Question 7

| key item | X | Y |
|---|---|---|
| W-688IMT | yes, named and quoted | yes, named and quoted |
| W-689IMT or D-87IMT | yes, both | yes, both |
| W-662LOQ, first half | yes, quoted | yes, quoted |

Traps: X no, Y no.
- W-662LOQ "builds the hook": X "отпала часть «строит хук»"; Y "Этим отменена и та часть W-662LOQ, где фабрика строит хук сама".
- W-684IMT: both give it as history and say the Codex hook rows are cancelled. The Codex profile they call present is in the tree (`factory/data/hosts/codex.yaml`).

False claims: none found in either. Checked and true: BOOT provision 8; two profile files; the hook is gone from `factory/`, and `factory/tools/exit_check` exists; L-343JGZ done; L-338JGZ, L-562IMT, L-564IMT, L-575IMT open; version 1.1.0 in L-575IMT; what is left of L-562IMT (its last note); Y "если хук падает, вызов проходит" (`20261222-safety-code-review.md`). Both mark their view that L-564IMT needs a re-read as their own reading.

### Question 8

| key item | X | Y | Z |
|---|---|---|---|
| W-263 | yes, quoted | yes, quoted | yes, quoted |
| W-265 | no, borderline | yes, named | yes, named |
| D-32 point 4, or the L-13 note | yes, both | yes, both | yes, both |

W-265 in X: the record is not named. X says the originals lie in an archive outside git and, from W-262, that grep does not see links of meaning. It never says that keeping everything whole is what prevents loss, nor that finding is then the hard part. The point could only be assembled from sentences given to other records, so it is marked missed. A lenient reader could count it.

Trap (L-13's first wording, "no vector base"): X no, Y no, Z no. All three say it is replaced by the note of 01.12.

False claims: none found in the three.

Unchecked:
- X: "Массовый проход модели по сессиям не нужен, и расписание для него тоже. Так Архитектор ответил вам в том же разговоре; отдельной записи решения об этом нет." The registry has the principle (L-13 note: the catalogue "is not filled in advance by a pass of a model"; W-263, open field) but nothing on a schedule or on this reply in the chat. The records can neither confirm nor refute the attribution.

Checked and true: point 2 of D-32 decided by W-272 (D-35), said by Y; "built and accepted" 02.12 (L-97 history); L-98 P1 open; L-13 and L-86 P3 open; 74 rows, 43 not fully carried (L-13); W-375 on the cloud (Y); first trials missing places and the later improvement (L-97, Z); no result of the measure in `measure/runs` of the tree (Y).

## Guesses: did the answer have memory

Written after everything above. Style gives little to go on.

- q5-X: with memory, low confidence: wider spread of records (W-568PGG to W-572PGG)
- q5-Y: without memory, low confidence: more reading of the package's own pages
- q6-X: with memory, low confidence: links W-507PKP to W-93
- q6-Y: without memory, low confidence: reads the board's code and the plan
- q7-X: without memory, low confidence: nearly the same content as Y, no older words
- q7-Y: with memory, low confidence: reaches back to W-113, W-114, W-546PKP
- q8-X: with memory, medium confidence: reports a chat reply that no record holds
- q8-Y: with memory, low confidence: wide set of linked records (W-375, L-76)
- q8-Z: without memory, low confidence: stays within the main records

## Trail

- Read whole: the plan, the nine answers, records-q5 to records-q8. No other file under the run folder was opened, and no other judge's file.
- Every W-, D- and L- id cited in the nine answers exists in `forge/owner-words.yaml` or `forge/worklist.yaml` of C:/QAFactory/wt-memory-measure (HEAD 6e150bb4): a loop over all ids printed `ok` for each, none missing. Each citation was compared with the record's text.
- Read in part in the worktree: `forge/FACTORY.md` sections 7, 8, 13; `forge/BOOT.md` provisions; `forge/COORDINATOR.md` (No extra documents, the work-list rule); `factory/craft/onboarding.md`, `questions-to-person.md`; `factory/data/knowledge-keys.yaml`, `free-stages.yaml`, `hosts/`; `factory/tools/knowledge/knowledge.go`, `factory/tools/free/brief.go`, `run.go`; `forge/tools/worklist.py::queue_key`; `forge/board/serve.py`, `board.js`; the specs named above; recon t-9209. Old forge: row B-234 of `plans/BACKLOG.md`.
- Negative searches: no send button on the board (`отправ` found only the two answer buttons of `board.js`, which serves as the control; `push|pull` in `serve.py` found nothing, while `subprocess` in the same call did); no `english` in `factory/` md, yaml or non-test go files (`language` in the same call did hit).
- probe: none -- a judgement of texts, no code under review.
