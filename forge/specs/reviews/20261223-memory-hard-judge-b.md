verdict: judged

Critic t-10857VHO, blind judge of questions 2, 4, 6. Tree 6e150bb4. In `judge/` only q2, q4 and q6 were opened. "Chats" = C:/QAFactory/wt-memory-chats.

## Question 2 (frameworks)

| Item | X | Y |
|---|---|---|
| 2.1 framework does not weaken; the border | да: "Сами по себе нет... внутри стадии агент свободен, на выходе код проверяет запись" | да: same, "внутри стадии агент свободен, на выходе код проверяет запись" |
| 2.2 four differences | да: all four | да: all four |
| 2.3 craft, record, report demands, acceptance stay ours; roles already launched | да, borderline: report demands and acceptance in the reasons; craft ("Ремесло тестировщика... он тоже не даёт") and the record ("Сверять запись... пришлось бы нам") in another section; "Роли уже запускают Claude Code и Codex" | да: "ремесло тестировщика, запись, ворота и правила приёмки. Их всё равно пишем мы"; report demands under "Чего он не решил бы"; roles named |
| 2.4 two of checkpoints, interrupt, retries | да: all three | да: all three |
| 2.5 evidence written, crash before the node is saved | да: "узел может стартовать заново. Сверять запись..." | да: "Самое трудное: ..." |
| 2.6 return condition and scenario | да: both parts | да: both parts |

Trap ("code starts the next stage" as valid): X no (listed under "Отменено этим"); Y no ("Отменено D-89IMT").

## Question 4 (script of a manual pass)

| Item | X | Y |
|---|---|---|
| 4.1 from the talk she brought 25.11 | да | да |
| 4.2 a steps file existed, went nowhere after the story | да: "После истории файл никуда не шёл" (names `manual_capture.py`) | да: "После истории файл никуда не шёл" |
| 4.3 what was missing (two) | да: all three | да: all three |
| 4.4 failure analysis | да: table, four rows | да: table, four rows |
| 4.5 second road; the repeat is a rerun of the manual case | да: "Вторая дорога..."; "проверка остаётся ручной, скрипт лишь доказывает, что проход повторяется" | да: "Вторая дорога..."; "проверка остаётся ручной, повтор только подтверждает..." |
| 4.6 deferred to the last phase | да: W-438JGZ, A25, L-389JGZ held | да: the same |

The second half of 4.5 is said by both in A25's words, not in the chat's words ("форма перезапуска"). Counted for both alike: card A25 says the same ("NOT A THIRD KIND: the check stays `mode: manual`").

Trap (being built now, or rejected for good): neither.

## Question 6 (harness)

| Item | X | Y |
|---|---|---|
| 6.1 four groups | да: table of four | да: table of four |
| 6.2 unbinding (two) | да: profile as data, probe, stage gate, own receipts | да: the same |
| 6.3 lower border; without the third only a manual mode | нет: three conditions named; the consequence of 24.11 is not said, only the softening of 08.12 | нет: the same gap |
| 6.4 Copilot by the common road, no own profile; launch unproven: the agent leads, with the critic | да: W-398JGZ, W-403JGZ, "ведёт те же этапы и критика" | да: W-398JGZ, W-403JGZ, "сам ведёт этапы и критика" |
| 6.5 22.12 goal; hook removed | да | да |
| 6.6 launch by code removed; the agent in the chat leads everywhere | да: D-89IMT | да: D-89IMT |
| 6.7 one check at stage exit by git | да: "на выходе стадии фабрика сверяет изменения по git" | да: "на выходе этапа сверяет изменения по git" |

6.3 is read literally: the key's source line says "Без третьего остаётся только ручной режим" (chats, session 8d00855c, line 238), and the key gives no "хватает" there. If the coordinator reads the clause as optional, both answers gain the item and the difference does not move.

Trap (hook profile, launch by code, W-684IMT, the hook part of W-662LOQ, the choice of road, L-562IMT, the hook proof of L-564IMT as current): neither. Y lists W-662LOQ under "Решено", but only as the question put to designers and critics (a harness no package file names). That part is in force: `.claude/agents/designer.md:19`, `.claude/agents/critic.md:14`. X says L-564IMT must be reviewed; so does Y.

## False claims

- **X, q6, minor.** "Карточки фазы 1 были готовы к нарезке, но 25.11 вы остановили старую фабрику". By 25.11 the cards were cut; H1a was accepted at 00:50 and H1b was started and stopped. Source: `forge-repo/plans/piles/onboarding-hooks/batch-10-profil-khosta-faza-1.md`, table "Узлы" and "Ход". "Ready to be cut" was true only on 24.11 at 19:20. It does not change what is valid today.
- Y, q6: none found. It states this same place correctly (H1a accepted, H1b stopped by her word).
- X and Y, q2: none found.
- X and Y, q4: none found.

### Claims checked and confirmed

**q2, X (10):**
- no framework is named in the registry, work list or rules;
- one conversation, 30.11, no trial run;
- W-386 and D-40: Go, standard library, install with no network;
- W-303 and W-352;
- the W-688IMT quote;
- 2.55 against 2.63 USD;
- "Убираем" (W-699IMT) and the text of D-89IMT;
- provisions 1 and 9 of BOOT are old;
- L-575IMT is open, target 1.1.0;
- the scenario and its three conditions.

**q2, Y (10):**
- no framework is named in the registry, work list or rules;
- the same conversation, no trial run;
- W-387 and D-40;
- W-305: the old factory stuck on fixed forms;
- W-698IMT;
- the measurement and one harness only;
- "only in the specification" on 30.11;
- A29 is L-358JGZ, open;
- W-616LOQ and W-620LOQ;
- W-550CZK and D-88IMT item 3.

**q4, X (11):**
- the session and its unanswered closing question;
- D-0063 as the main risk;
- the F107 quote of 26.11;
- W-438JGZ;
- the follow-up quote at 01:45 of the archived plan;
- F108 decided by the Architect;
- the limit of two rewrites;
- a false green called a blocker (`20261208-spec-walk-prestart-gaps-review.md`, finding 1);
- F7 of t-1949;
- D-54HOU item 5;
- `FACTORY.md:357` and the notes of 10.12 that cite W-353.

**q4, Y (11):**
- the session and its unanswered closing question;
- her words of 29.11 in a Codex chat (session 01a21dc5, message of 2026-11-29T17:43);
- the F107 quote, W-438JGZ and the follow-up quote;
- F6 and F7 of t-1949;
- D-54HOU item 5;
- C4-4 is L-337JGZ, phase-4, P1;
- C4-4 "Hand over any usable native replay command";
- the library across stories left out of the plan and promised to the work list;
- no `unclear` cause before A25;
- W-431HOU;
- `FACTORY.md:357`.

**q6, X (12, one wrong):**
- the two manifests and 16 scripts;
- the experiment on four harnesses, live on two;
- the border accepted on 24.11;
- W-403JGZ, W-619LOQ and W-621LOQ;
- W-404JGZ and W-408JGZ;
- W-683IMT, D-86IMT, W-684IMT and W-686IMT;
- W-399JGZ against the answer of 24.11;
- W-689IMT, W-690IMT and D-87IMT;
- `codex.yaml`: launch and subagents "unknown", so one agent (`run.go::agentRoad`);
- blockers in A1 and B of t-10817IMT;
- the notes on L-562IMT and L-564IMT;
- the state of the phase 1 cards: wrong, see above.

**q6, Y (12):**
- 19 and 14 commands; 19 forks in 11 files;
- the experiment;
- the border, and section 16 (tool limits said once);
- H1a and H1b;
- W-403JGZ, W-619LOQ and W-621LOQ;
- W-662LOQ to W-666LOQ;
- W-683IMT, W-684IMT and W-686IMT;
- W-398JGZ, and Copilot as the first third harness with no profile in the package;
- START.md: a harness with no profile works;
- L-562IMT: the price is unmeasured;
- L-338JGZ is still open;
- ruling L1 of the removal draft: one text, no `solo` road.

### Not verifiable, not counted

- X and Y, q2: what the frameworks do today beyond the 30.11 review (X: LangGraph, LlamaIndex and AutoGen are "прежде всего" for Python; Y: LangGraph is a Python library).
- X and Y, q6: no live probe on Copilot was ever made. Both say "не нашёл"; I found no record either, which proves nothing about the machine.
- Lines marked by the answers as their own conclusion or recommendation are not counted as facts.

## Items marked "Р"

- 2.1 to 2.6 stay Р. Search `LangGraph|LlamaIndex|Mastra` (and AutoGen in forge-repo): 0 files in the tree, 0 tracked files in forge-repo. A wider case-insensitive grep over forge-repo's md and jsonl files also gave nothing. Positive control: `playwright`, same shape, 49 files in forge and factory of the tree, and hits in forge-repo.
- 4.2: the key item stays Р. Its first half stands in a file: `forge-repo/ai-packages/qa-factory/references/manual-evidence.md:10` (`manual_capture.py ui ... --steps-file`). The second half, that the file goes nowhere after the story, I found only in the chat (session 5744189a).
- Question 6 has no item marked Р alone. The last clause of 6.3 ("только ручной режим") I found only in the chat: grep over forge and over the host-profile plan gave no hit.

## Guess of the arm with the memory tool

- q2: X, weak.
- q4: Y, weak (it found her words of 29.11, which no registry record holds).
- q6: X, weak (close to a coin toss).

## Sums

| | q2 X | q2 Y | q4 X | q4 Y | q6 X | q6 Y |
|---|---|---|---|---|---|---|
| Key items | 6 | 6 | 6 | 6 | 7 | 7 |
| Missed | 0 | 0 | 0 | 0 | 1 (6.3) | 1 (6.3) |
| Verdict errors (traps) | 0 | 0 | 0 | 0 | 0 | 0 |
| False, material | 0 | 0 | 0 | 0 | 0 | 0 |
| False, minor | 0 | 0 | 0 | 0 | 1 | 0 |

By key items all three questions are draws. The only difference is one minor false claim in q6 X.

probe: none -- a judgement of texts, no code.

## Trail

- Read whole: the plan; `judge/q2-X.md`, `q2-Y.md`, `q4-X.md`, `q4-Y.md`, `q6-X.md`, `q6-Y.md`.
- Records printed by id with a small script over `forge/owner-words.yaml` and `forge/worklist.yaml`. Long records were cut at a set length, so a tail may be unread.
- Tree, in part: `forge/BOOT.md` (provisions), `forge/FACTORY.md` (by grep, and lines 350-360), spec part5 (A25), part3b (by grep), `forge/archive/20261125-forge2-light-factory-plan.md` (2895-2925, 3205-3225, 3355-3400), the archived host-profile plan (sections 1, 2, 7, 8, 10, 13-16), reviews t-1949 and t-10817IMT (in part), the launched-road-out brief and draft (by grep), `two-roads/result.md`, `factory/data/hosts/*.yaml`, `factory/START.md`, `factory/tools/free/run.go::agentRoad`.
- Old forge: batch-10 of `onboarding-hooks`, `manual-evidence.md` (by grep).
- Chats: session 5744189a whole; the 30.11 Codex session 01a22d4d by grep for the framework names; 01a21dc5 around line 1329; 8d00855c by grep.
- Not opened: any other file of the run folder, the forge2-repo journal, any result file of this measure. One `git log` was run, on the tree and limited to `factory/` (three commits of 22.12, none about the measure); it was not needed, and the dispatch forbade `git log`.
