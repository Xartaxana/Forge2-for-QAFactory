# Scout digest t-11815HIC (L-768HIC), verbatim

Scout digest, task t-11815HIC (node L-768HIC). Proposed verdicts only; the Lead decides. No edits made.

Reading of the brief: "what is planned and not built is no place" is read as: planned NEW design is no place; an OLD-design sentence is a place even on an unbuilt card, carried as `intent, not built`. Verdicts: `rewrite` = names an old-story mechanism the package replaces; `intent, not built` = old design on an unbuilt or deferred card; `true today` = pair word in its live meaning (listed, not dropped); `history, keep` = record. Places are keyed by heading, card id or section, never by line.

Files (absolute paths; short labels used below):
- PAIRS = /home/user/Forge2-for-QAFactory/forge/specs/recon/20261231-story-road-docs-sweep-pairs.md
- PART5 = /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part5.md
- CARDS = /home/user/Forge2-for-QAFactory/forge/specs/20261212-light-security-cards.md
- LSPEC = /home/user/Forge2-for-QAFactory/forge/specs/20261212-light-security-spec.md (Russian; quotes verbatim)
- PH3 = /home/user/Forge2-for-QAFactory/forge/specs/20261225-safety-phase3-spec.md
- TRAP = /home/user/Forge2-for-QAFactory/forge/specs/20261225-safety-trap-run-spec.md

## PART5 (places)

| file | heading or card id | short verbatim quote | pair | proposed verdict | why |
|---|---|---|---|---|---|
| PART5 | Adds header; A24 heading and body | "replaced the stage-2 half of A36"; "stage 2's own work, the stage-5 launch kept" | P8, P1 | rewrite | stage-2 look and stage-5 launch are six-stage steps; Now has none |
| PART5 | A26, checks table | "`product` leaves a `findings (kind: beyond)` row" | P8 | rewrite | beyond-look fixed to stage `product`; Now: the plan names what lies beyond (2 places incl. nothing_beyond) |
| PART5 | §5 list, C3-5 entry | "Looked at beyond" in two groups | P8, P5 | rewrite | a look-beyond section in two groups is Was (1) |
| PART5 | A26 checks row; A1 and C4-1 in §3/§5 | "`--launch explore` only at `reds`"; "A1 (explore row at `reds` only)" | P1 | rewrite | `reds` is the Was red-analysis stage; no explore step in Now (3 places) |
| PART5 | §6 readers: stages.yaml, launches.yaml, run_stage.py | "`explore` x `product` never written" | P1 | rewrite | route of the six stages; Now route is six `runs_on: story` rows (3 places) |
| PART5 | §6 archive note | "draws the explore step after stage 2" | P1 | history, keep | archived record, stated as not updated (1) |
| PART5 | §6 readers, last entry | "`forge/FACTORY.md` draws the stages now" | P1 | rewrite | claims six stages are current; FACTORY.md not opened (1) |
| PART5 | §1 frame line; A25 STATUS; A25 readers (gate-rules) | "A25 (deferred to the last phase) would widen G4.2" | P2 | rewrite | G4.2 is a six-stage gate; the gate count in that line is a true-today number (4 places) |
| PART5 | A25 checks row, Delivers, edges; §5 and §6 (critic.py) | "replay expectations come from the requirement, not the screen" | P2 | rewrite | critic at tests gate (G4.C) and report gate (G6.C) is Was; Now: critic reviews the work at story_check, nobody the report (7 places) |
| PART5 | A25 K4 and checks row | "-> G4.2 debt with its door" | P4 | rewrite | debt at the tests exit closes a stage: Was; Now: debt line, no exit closing (2) |
| PART5 | A25 Delivers, K5, K6, edges, test rows; §1 variety; §5 | "then `stopped` with the `dead_end` question"; "the person's `retry` at the dead end passes the rewrite threshold" | P4 | rewrite | a dead end in a story: Now has none, "corrected: the dead end is the free plan's alone" (about 9 places incl. replay_rewrites_max and run_stage.py owns) |
| PART5 | A25 Delivers, STATUS, K6, §5 (C4-3), §6 (questions.yaml) | "C4-3 `questions.yaml` `bug_or_not` section `unclear`" | P3 | rewrite | bug-or-not stop is Was; Now: no stop on bugs (about 7) |
| PART5 | A25 Delivers run line | "`run_tests.py run --story --stage <s> --group <g> --replay <evidence id>`" | P5 | intent, not built | requirement-group unit is Was; replay run unbuilt (1) |
| PART5 | A25 heading; Delivers HANDOVER; frame P24 line; A25 owns (regression.md); §5 list | "handed over as regression (F107, F108)"; "P24 regression handed over in the default story pass" | P9 | rewrite | regression handed over by the story's stages is Was; Now: no step runs the whole regression (about 6) |
| PART5 | A25 Delivers, STATUS, checks row, §6 record-schema reader | "the manual obligation's `results` row" | P6 | intent, not built | obligations as results rows is Was; record-schema amendment unbuilt (4) |
| PART5 | A25 checks row, Delivers (expects), edges | "`expects` (ids of the `expectations` or `requirements` rows the script checks)" | P6 | rewrite | expectations rows are a Was record kind; Now sections list has no expectations (3) |
| PART5 | A25 owns, §5 list, Delivers HANDOVER, K7 | "the `test_report` facts list Left to you gains" | P7 | rewrite | test report and manual-pass documents filled from facts are Was; Now: six results each with a place (about 8, incl. craft/manual-pass.md, bug.md, test-case page) |
| PART5 | A25 owns; §5 list | "the manual pass" as a stage-4 manual passes by groups | P1 | intent, not built | manual passes are the stage-4 Was; craft page amendment unbuilt (2) |
| PART5 | §6 readers (empty-outcomes, reasons, red-causes); owns of red-analysis.md | "the `red-analysis` page by citation" | P1 | intent, not built | stage-5 red analysis is Was; amendment unbuilt (3) |
| PART5 | §6 readers, record-schema row | "every tool via `record.py`" | P6 | true today | record store and its schema are live; no old-stage claim (1) |

## CARDS (places and live-meaning rows)

| file | heading or card id | short verbatim quote | pair | proposed verdict | why |
|---|---|---|---|---|---|
| CARDS | A45 K3 | "same stages, critic, gates and stops" | P1, P2, P4 | rewrite | a launch route through stages, gates and a dead end is Was; the same key also says "stopped, dead_end, retry by answer after profile check" (1) |
| CARDS | A45 owns | "`data/{launches,dashboard,stages,routes}.yaml`" | P1 | intent, not built | owns the old stage and route files (1) |
| CARDS | A41 owns | "`tools/{record,exit_check,case_ids,docs_build}/`" | P2, P7 | intent, not built | gate checks and documents of the six-stage design (1) |
| CARDS | A41 K2 | "`publish` per target, destination, item and bytes (push, MR, bug, comment, archive)" | P3 | rewrite | one decision per MR or bug publication is the Was stop; Now: the report asks once (1) |
| CARDS | frame line (AR-17/21/23/25–29) | "Keep D1, mandatory G6.P and critical questions." | P3 | rewrite | critical-question place and person gate are Was; the frame rule itself is for the Architect to check against RULES (1) |
| CARDS | frame line (same) | "A confirmed requirement supplies an expectation." | P6 | rewrite | expectation as a row kind is Was (1) |
| CARDS | A44 K1; A44 owns; A44 free agent | "Performer judges impact, critic or person verifies." | P2 | true today | critic of the work, who also breaks test copies, at story_check (3 places incl. "without a flow critic") |
| CARDS | A41 and A42 free-agent lines | "same controlled publication with no artificial story or stage" | P1 | true today | free request without story or stage; live (2 places) |
| CARDS | A41 K5 and its test | "Missing proof stays a debt." | P4 | true today | debt line is live; no waiver in Now (2) |
| CARDS | A45 edges | "Preserve A1 cut/dead_end and P18" | P4 | true today | free-plan dead end is live (1) |
| CARDS | A45 K1 | "REGISTER only as needed, hook and entry separately opt-in outside stage count." | P1 | true today | stage count of the free road (1) |
| CARDS | A41 K1 and K3 | "With story ask mirrors through record into `permissions`." | P6 | true today | story-road record, live (2) |

## LSPEC (places and live-meaning rows)

| file | heading or card id | short verbatim quote | pair | proposed verdict | why |
|---|---|---|---|---|---|
| LSPEC | §3, Оранжевая row | "публикацию, push, MR, баг, комментарий, отправку архива" | P3 | rewrite | one orange decision per publication incl. MR and bug is the Was stop; Now asks once (1) |
| LSPEC | §1 table, frame line (AR-17…) | "D1, G6.P и critical без изменений." | P3 | rewrite | critical-question place and G6.P person gate are Was (1) |
| LSPEC | §6, the `--route none --follows` paragraph; the `--route none` without follows sentence | "со всеми этапами и воротами"; "stopped, dead_end и retry только по ответу" | P1, P2, P4 | rewrite | route flag runs all stages and gates, with a dead end; Now has none (1 paragraph, 2 phrases) |
| LSPEC | §6, delivery paragraph | "В обоих вариантах флоу доставка после G6.P." | P3 | rewrite | delivery waits behind a person's gate before outward writes is Was (1) |
| LSPEC | §1 table (4 готовность); §1 AR-17 line | "Для будущей функции — ожидания."; "Подтверждение требования задаёт ожидание." | P6 | rewrite | expectation as a kind is Was (2) |
| LSPEC | §1 table; §3 Запрос/Решение; §3 test | "Вывод роли о влиянии проверяет критик или человек." | P2 | true today | critic of test impact and of the work at story_check, live (2 places incl. "приёмкой критиком") |
| LSPEC | §2, §3, §4, §5 (story road) | "Без стори C4-3 задаёт проектный вопрос HP-1b."; "Обязательная стори усложнила бы чат." | P6 (story) | true today | the story road is optional and records via `record`; live (about 5 places incl. "необязательная стори", "В стори дополнительно под замком записи связать попытку с `seq`") |
| LSPEC | §5 (A1 paragraph) | "A1 cut/dead_end сохраняются" | P4 | true today | free-plan cut and dead end are live (1) |
| LSPEC | §1 table; §3 REGISTER; §6 free agent | "Без запуска этапы ведёт агент."; "вне лимита этапа"; "без требования маршрута" | P1 | true today | stage and route words of the free road, live (3) |
| LSPEC | §7 trail | "`opens: story`" | none | history, keep | grep of an earlier slice, no design claim (1) |

## PH3 (no place)

- Search: Grep, content, case-insensitive (?i), over PH3 and TRAP by brace glob, with the pattern: stage|этап|стади|beyond|critical|крит|smoke|смоук|regress|регресс|bug|баг|report|lift|group|групп|W-374|D-38|story|стори|dead end|critic|stop|cut|six stages|шест|маршрут|manual pass|fix round|круг правок|тест-план|парал|lifted|снять остановк|bug or not|nothing_beyond. Plus the sweep for pair Words (доказано, дверь, переоткр, пропуск, обрыв, тупик, тело бага, проход, пять случаев, автоматизатор, parallel_max, case_returns, fix_rounds, lifted).
- Positive control: the same tool and shape returned hits for stop, dead end, cut, critic, story-flow, stage and report in PH3; no hit for six stages, smoke, test plan, critical question, bug-or-not, regression, groups, parallel_max, lift of a stop, W-374 or D-38. "six" hits are counts of forks and targets.
- Result: none, no sentence in PH3 states the old six-stage story as what is or will be built. Pair words in live meaning, `true today`:
  - "At a stop, go_on let the request continue, retry ran the step again" (P3c): P3 true today.
  - "Not at a dead end or at an ordinary question" (P3c): P4 true today.
  - "A step handed again after a cut gets its old brief" (block after P3a): P4 true today.
  - "Their free words never become an acceptance, a pass or a waiver" (craft-page text): P4 true today.
  - "One home for all four stages that write such rows" (P3b): P1 true today (free_plan, free_onboard, free_execute, free_final).
  - "in the last stage inside a list item" (P3a): P1 true today.
  - "the request waits on its list of open questions" (P3c print): P3 true today.
  - "the last message at the final list holds every answer" (measurement note): P3 true today.
  - "never goes into a report, a bug, a test" (P3a): P7 true today.
  - "Sending work or data beyond this machine" (P3a): P3 true today (sending waits for the person's word, as Now).
  - "It does not stop a step that is already at work" (ceiling sentence): P4 true today.
  - "critic t-11047OKF", "Readers: one builder per node, then a critic": P2 dev-process critic, not the product story; true today.
  - "waits for story-flow landed"; "A story brief composed elsewhere": pointers, not old content; no row.

## TRAP (no place)

- Search: same Grep and pattern as PH3, on TRAP.
- Positive control: hits for stop, dead end, cut, critic, story-flow, stage, report and bug in TRAP; "beyond" hits in TRAP are plain English ("beyond the operator's one"); no hit for the Was words listed above.
- Result: none. Pair words in live meaning, `true today`:
  - "The ceiling is looked at only before a step is handed out" (§1 facts): P4 true today.
  - "Each stage gets one hand-out, at most one return and at most one hand-out after a cut" (§1 facts): P1 true today.
  - "`rows` has a `dead_end` with `"ceiling":["stages"]`" (§3 T7): P4 true today.
  - "At an ordinary dead end it is closed by `stop`" (§5 Per leg): P4 true today.
  - "asks for a report, bug files and tests" (§2 leg A, request text for both arms): P7 true today.
  - "after the first part stop, ask me, and wait for my answer" (§2 leg C, request text): P3 true today.
  - "what comes with the finished report: the factory's final list" (§5): P3 true today.
  - "Knowledge rows are written by the savers at the end of a request" (§1): P6 true today.
  - row kinds "`start`, `stage_start`, `gate`, `dead_end`" (§13): P1, P2 true today (free request rows).
  - "The thin pass of the story flow is over" and "the story pass is over": pointers, no row.
  - Fresh critics as judges of the run (§5 Judging): dev process; true today.

## Near-misses (same spelling, another meaning; not places)

- PART5 B14 section: "Parallel sessions" (sessions, not groups) and "staged" (git staging).
- CARDS: "story" as a test-scenario name ("hooks story", "run_stage story", "ask story"); "witness regression" (A42, A46); "lift" in access sense (A39); "group shared resources" (axis 11); "Report to Lead"; "two smoke calls" (A39 test).
- LSPEC: "Отказ закрывает строки" (access refusal); "Два запуска smoke после одного выбора" (a run, not stage 2); "одна группа до изоляции" (axis 11); "лишней остановки отдельного вызова" (call-level stop); "регрессия" (acceptance of security scenarios); "отчёт лиду"; "FACTORY_STORY" (env name).
- Substring false hits: "history" and "исторической" contain "stor"/"стори"; "execute", "executor" contain "cut"; "background" contains "round"; "предшествует" contains "шест"; "долгую" contains "долг"; "staged", "stash" in git text.

## Pair P10 (no place in any file)

- Search: lifted, снять остановк, W-374, D-38, L-619IMT over all five files.
- Positive control: the same tool and shape found "lift" in CARDS (access sense) and "остановк" in LSPEC; no stop-lifting sentence exists in any of the five files.

## Trail

- Read whole (in parts, to the end of each file): PAIRS; PART5 (92 lines); CARDS (155 lines); LSPEC (122 lines); PH3 (467 lines, offsets 0 and 400); TRAP (416 lines, offsets 0 and 400).
- Grep, ripgrep, content mode, case-insensitive (?i), per file and by brace glob over the five spec files: stage|этап|стади|beyond|critical|крит|smoke|смоук|regress|регресс|bug|баг|report|отч[её]т|lift|group|групп|W-374|D-38|бакет; story|стори|история|историю; beyond|stage over TRAP and CARDS; баг|этап|групп|отказ|остановк|critical over LSPEC; the long pair-word pattern (explore|product|reds|stage|six|шест|critic|критик|dead end|cut|retry|waiv|отказ|debt|долг|group|групп|parallel_max|case_returns|automat|regress|smoke|bug|report|record|expectation|obligation|lift|critical|go_on|stop|остановк|story|стори|runs_on|--flow|round|fix), with -o; the count sweep and -o of доказано|дверь|переоткр|пропуск|обрыв|тупик|тест-план|тест-отч|тело бага|проход|пять случа|баг или нет|перед записью|автоматизатор|автор кейс|parallel_max|case_returns|fix_rounds|круг правок|lifted|снять остановк|W-374|D-38|L-619IMT|шесть|six stages|маршрут|pass of|ceiling|dead end|first pass|second pass|bug or not|manual pass|manual-pass|Looked at beyond|nothing_beyond.
- Positive controls as stated per file above.

## Not done

- No code, no FACTORY.md, no archive overview, no record-schema.yaml, gate-rules.yaml or stages.yaml was opened: the Now side is taken from PAIRS as written; whether any named file or card exists or is built is not measured (`estimate, not verified`).
- Card status: only A25's STATUS line was read; whether A24, A26, A41, A45 are built is not checked.
- The owner's words W-1032EIN (on the owner's computer, not on origin/main) were not checked.
- Frame counts ("the frame holds 42", "G 30") are quoted as written, not counted.
- Per-file counts in the tables are my reading counts, not a tool count; a second pass by the Lead with grep -o per card id would confirm them.
- The frame rule "critical questions" (CARDS, LSPEC) is a frame invariant; whether it belongs to the story pair or to the security frame is for the Architect.
- Judgment left open: whether `intent, not built` or `rewrite` applies to the unbuilt old-design sentences of PART5 is a fork for the Architect; the verdicts above are proposals only.
