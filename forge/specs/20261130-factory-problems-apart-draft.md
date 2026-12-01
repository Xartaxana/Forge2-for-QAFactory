# Factory problems apart from the story's result: draft r4 (t-2119)

Status: designer draft r4 for Lead acceptance; nothing is applied. Places quoted with amendments; plan inserts Russian (SC1). New cards (5b): C4-11 (the secret table's one parser, no deps), C4-10 (table rows, the forge hook switched; before C4-9), C4-9 (every other producer). Parts 3, 4 and C4-9 are in `forge/specs/20261130-collector-card-draft.md` (the collector file). Ids: BR (6), PL (24), E (11), V (18), Q (33), R (21), AD (17), FK (FK1-FK6, FK8-FK10 the Lead's, FK10 with D-8; FK7 and the view sub-question the owner's, W-242, W-241), SC (12). Not the frame's F-forks.

## Revision r4

Last round (d-2119h): review 3 (`forge/specs/reviews/t-2119-factory-problems-apart-3.md`) and the Architect's D-8 on FK10. Section 1 is touched only in its secret-table lines, so by rule a full rewrite; outside the head, BR5 and sections 1, 5b, 6-10 the text is r3's (6da78d1) byte for byte; r3's block is in git there.
- N9, D-8 (2) -> C4-10 Delivers, owns (fixture), keys K2, K3, K6, DoD K1-K6, Readers -> 5b.
- D-8 (1), (4), N13 -> node C4-11, no deps, before C3-2, C3-6, C4-4, C4-5; K1 pins its imports -> 5b, section 1, SC12; collector C4-9 deps.
- D-8 (3), N10 -> FK10's reason names the dependency; C4-11 owns the C1-5 edge sentence -> section 6, 5b.
- N11 -> collector R1, AD9, AD13. N12 -> collector C4-9 (C4-1 `no_move`), K12.

## 0. Owner words and the brief

Read in `C:/QAFactory/forge2-repo/forge/owner-words.yaml` with the Read tool (no shell; the critic's `words.py show` found the table byte-equal; check: `python -B forge/tools/words.py --root C:/QAFactory/forge2-repo show W-235`). Every record: kind `word`, scope `forge`, carrier "chat with the Lead, session 0e4776ae", dated 30.11.2026 (W-240..W-242: 01.12.2026, read in the same file at the coordinator's message).

| id | asked (short) | words (verbatim) |
|---|---|---|
| W-230 | topic fork F1: one fixed closing question, or wait for the retro decision | «Ретро либо есть и обязательно (тогда задавать), либо в этой фабрике вообще другая система сбора данных (тогда какая и почему она лучше)» |
| W-235 | the Lead: factory defects counted in the run, a section of the test report | «в отчёте по тестированию стори пользователю совершенно не нужны дефекры фабрики. Они могут идти в ретро» |
| W-236 | the run journal view By agent as a part of the collection | «это виджет дашборда который и раньше был» |
| W-237 | a factory change accepted only by a run against the free agent | «это перед релизом у нас, а не на стороне пользователя» |
| W-238 | code writes data at the event, better than a retro | «это хорошо, но это надо где-то агрегировать что бы потом мы могли это собрать коллекшен скилом» |
| W-239 | no retro (answer to W-230) | «можно без ретро, но нам всё равно надо разделять результат тестирования стори и проблемы фабрики» |
| W-240 (01.12) | three points: the section leaves the report; problems stay in the story records, brought together by code, no second store; the collector gets a card, its two free questions instead of a retro | «ок» |
| W-241 (01.12) | does the person see the factory-problems table on the dashboard (the Lead: yes) | «ок, на старом дашборде уже было продумано как это отображать» |
| W-242 (01.12) | TQ-46: her request to change the factory written verbatim as a factory finding, never an offer to edit the factory | «да» |

Reading: W-235 removes factory defects from the test report; its "they may go to a retro" is overtaken by W-239 (no retro), so their destination is the collection of W-238. W-236 and W-237 take the By agent view and the free-agent runs out of the user-side collection: C4-6's By agent view stays a dashboard widget, unchanged; C4-7 keeps counting `factory_findings` on our side, unchanged. W-236 is not read as a word on the new view (critic, FK1 note).

Contradictions in the brief, reported (designer duty):
- BR1. The old collector's script and tables are not under `skills/qa-collect/`: they are `C:/QAFactory/forge-repo/ai-packages/qa-factory/scripts/collect_pack.py` (plus `collect_stall.py`, `machine_facts.py`) and `.../qa-factory/references/collect-sets.json`, `collect-redaction.json`, `collect-loops.json`. Read there.
- BR2. "the story record has a section `factory_findings`": true as a section name (frame 2a), but frame 2a types no field of it; only A17 adds an optional `lower_layer`. Aggregation needs fields, so C4-9 amends C3-1.
- BR3. The Lead's earlier proposal (topic file, last section) had code build the table "при сборе"; the Lead's FK1 (b) puts the one aggregation in the dashboard and the collector packs it. Settled by the Lead.
- BR4. `factory/` holds two files today (Glob `factory/**`: `RULES.md`, `data/secret-patterns.yaml`). So "events that write a `factory_findings` row today" means "events the accepted spec says write one"; no code writes any.
- BR5. A builder reads one document (designer rule, Size and fix rounds), yet the dispatch allows the split: each of the C4-9, C4-10 and C4-11 builders gets the files its card cites (the manifest at the end of the collector file).
- BR6. FK3 (c) names C4-5 K4 only; A6's report line and C3-5's English-template line are the same class (a factory gap shown to her), so the decision is applied to them too (PL20, PL21; Fix the class).

## 1. Frame (section 1 of the frame spec)

Variety walk: axis 8 (host): transcripts are found through the host profile (C4-5); a host whose profile names no transcript place -> a gap line `transcripts: host profile names none`, never a search of the disk. Axis 9 (who answers): no person -> `--not-asked`, answers recorded `not_asked`, never blank. Axis 10 (language): the two questions are shown in the person's chat language, her words stored verbatim, the archive's own text English; a missing chat-language version -> English with a story-terms line and a `template_missing` row (PL20, PL21). Axis 13 (first story, no onboarding): no `knowledge.yaml` -> defaults; a project with no story -> an archive with the passport and her words only. A project's own secret format: a `secret_patterns` knowledge row, empty by default, read by every reader through one parser (C4-11; AR-1, One road). Axes 1-7, 11, 12: none -- the collector reads factory files only, never the product's language, surface, runner, stand or targets.

Invariants touched (frame section 1), with the change check each demands (in the DoD of C4-9, collector file):
- AR-16, FR-6..10 (every text to the person via `ask.py`): the two questions go through `ask.py` with project scope (FK5 (a)). Check: no question text in `collect.py` or the skill file outside the form row.
- AR-13, AR-14 (one record writer/reader): the view reads records through C3-1's loader; writes of `factory_findings` only by `record.py`. Check: `record.yaml` opened only by the loader in new code.
- AR-15 (one secret table): every secret class of the old redactor lands in `factory/data/secret-patterns.yaml` through C4-10 (rows) and C4-11 (its parser), both before C4-9 (R1-R10, R12, R21; 5b); factory code and `secret_scan.py` read it, factory code the project's rows too, only through C4-11's parser; non-secret redaction (paths, users, hosts, e-mails, decoding limits) is in `collect-redaction.yaml`. Check: no secret regex there; no reader opens the table but the parser (C4-10 K6); `secret_scan.py` passes the widened table and C4-10's own commit (K4); C4-9 adds no row.
- AR-27, AR-28 (an unknown is reported by name): an unreadable record or journal line is a gap line in the view and the manifest, never skipped, never 0.
- AR-1 (closed variety in rows): problem kinds, sets, loop signals, redaction tokens and limits are data rows. Check: W1 walk.
- P18 (money only at display): no money key in the archive (K8, as C4-7 K3).
- P8 (comparison runs leave no trace): the collector writes only under `<work_root>/collect/` or the temp folder; it is a person's command, never a stage.

`factory/RULES.md` lines touched: "Refusals and doors" (the factory-owned reason line, PL17; the ban line, C4-9), "Text shown to a person" (first line, PL16), "Delivery and reporting" (the not-ready reason line, PL18; the third line's last clause, PL19), "Continuity between stages" (every field read has a producer: the typed fields, the `no_move` journal line, their writers and readers land in one commit), "One action, one way" (one reader of a fact: the view is the one aggregation, the collector packs its output and recounts nothing). C4-10, C4-11: "Writing factory code" (a regex proved in a test), "Universality across projects" (variety in data: project rows come as the `knowledge` argument; the `secret_patterns` key row with its default and producer in one commit is C3-6's amended text, not these cards'), "Refusals and doors" (a false red's door), "One action, one way" (one reader of the table). Change check: the C4-9, C4-10 and C4-11 commits name these lines and how each is kept (RULES "Changing the factory").

Owner of each check added or altered: C3-5 "no factory-defects section" -- data, shape; `kind` enum of a factory finding -- data, shape; the view's new figure equals the record -- data, xref; her words byte-equal -- data, presence; read-back residue check of the archive -- safety (P13: refuses and deletes); the new secret rows in the table every secret hook reads -- safety (P13: a false red is a refusal with a door; C4-10); a malformed project secret row -> refusal -- data, shape (C4-11); the parser's import list pinned -- data, shape (C4-11 K1); one parser by its marker -- data, presence (C4-10 K6); one `no_move` journal line per entry into the state -- data, presence; a packing table unreadable -> refusal -- safety; the `*.jsonl` last-newline boundary -- data, presence; stall and loop verdicts -- data, presence over journal events; story-terms report lines (PL15, PL20, PL21, PL23) -- judgment of the C3-5 critic (G6) over the built document, accepted by the Lead (P27).

## 2. Part 1 -- every place that puts factory defects into a text the person reads (W-235)

Searches (Grep, case-insensitive, content mode; positive control: each pattern hits frame 2a's `factory_findings` or plan 1в's «Дефекты фабрики», known present):
- S1 `factory[ _-]?(defect|finding|problem)|Factory defects|дефект\w* фабрики`, whole worktree: 38 hits in 19 files (count mode, r1).
- S2 S1 plus `defects? of the factory|problems? of the factory|findings? about the factory`, over `factory/**`, `forge/specs/2026*.md`, `forge/BOOT.md`, `forge/specs/reports/*.md`: 23 lines (r1).
- S3 `factory's own section|marked as the factory's|says it is the factory's|owner factory|factory-owned|factory cause`: 8 lines (RULES 2, part 8 6) (r1).
- S4 `retro` over the factory spec parts and `factory/`: 13 files; the forge's session retro (B9) is out of scope (r1).
- S5 (r2) `template_missing|no template for|no <lang> template` over `forge/specs/`, `-o`: part 4 A6 and part 3 C3-5 (positive control: the review file t-2119 hits).
- S6 (r2) the critic's surface "text a person reads": RULES whole read for "report"; plan `цена видна на дашборде`: 1 line; part 8 `filed as a factory defect`: 1 line; part 3b `floor named once in the report`: 1 line (C4-5 K4).

Places that put them in a person's text, each with its amendment. Applied by: PL16-PL19 by the C4-9 builder (`factory/RULES.md`); the rest by the Lead at acceptance (plan and spec texts, forge documents) (SC8).

| # | place (key) | quoted now | amendment |
|---|---|---|---|
| PL1 | plan 1в, document 4 "Отчёт по тестированию", Секции | «Дефекты фабрики — «от вас ничего не нужно», не больше двух абзацев (Н).» | replace with: «Дефектов фабрики в отчёте нет (W-235): они пишутся в запись стори, раздел `factory_findings`, и сводятся видом дашборда «Проблемы фабрики» для навыка сбора (строка В27, W-238).» |
| PL2 | plan 1в, table "Закрытый список: пять документов" | row «Ретро \| необязательно; нужен ли — не решено …» | delete the row; heading «пять документов» -> «четыре документа»; after the table: «Ретро после стори нет (W-239); свои слова о фабрике человек говорит в навыке сбора.» The owner's quote at the head of 1в stays verbatim. |
| PL3 | plan 1в, block «**5. Ретро**» (Секции, Правила) | «Ответ человека на один вопрос … Находки для бэклога фабрики.» | replace the block with: «**5. Ретро** — не делается (W-239). Числа — на дашборде; проблемы фабрики — вид «Проблемы фабрики»; слова человека о фабрике — два свободных вопроса навыка сбора (строка В27).» |
| PL4 | plan, section "Решила сама", block v1.6 | «Ретро — по желанию (…): строится кодом из записи и журнала, показывается по просьбе человека или когда в стори был обрыв …» | replace with: «Ретро после стори нет (W-239, 30.11.2026); утренний вопрос 3 закрыт этим словом.» |
| PL5 | plan 2, row «В27. Коллектор и логи» | «…навык складывает их в один архив одной командой, отправляет человек сам…» | append to the answer cell: «В архив кладётся и сводка проблем фабрики по проекту — вид дашборда «Проблемы фабрики» (W-238). Карточка — C4-9.» |
| PL6 | frame spec 2d | «Documents, closed: `understanding`, `test_plan`, `manual_pass_report`, `test_report`, `retro` (F3).» | «Documents, closed: `understanding`, `test_plan`, `manual_pass_report`, `test_report` (no `retro`: W-239 closes F3). No person document holds a factory problem (W-235); they are `factory_findings` rows, shown by the dashboard view `factory_problems` (C4-9).» |
| PL7 | frame spec section 5 | row «1v retro \| F3; if kept, C3-5» | «1v retro \| none (W-239); factory problems -> C4-9» |
| PL8 | frame spec section 7, F3 | «retro: (a) none in phase 4 …; (b) optional. Rec (a) until phase 8.» | append: «Closed by W-239: no retro in any phase.» |
| PL9 | part 3, C3-5 table, row `test_report` | from «all live sections, passes, delivery preview»; fixed sections «… Goes outward (C3-7 preview); Factory defects; Appendix traceability» | from «all live sections but `factory_findings`, passes, delivery preview»; fixed sections without «Factory defects;». |
| PL10 | part 3, C3-5 table, row `retro` | «F3 (a): row `required: false`, `when: none`, no template; F3 (b): plan 1в section 5» | delete the row. |
| PL11 | part 3, C3-5 keys | K1-K5 | add «K6 a fixture record with `factory_findings` rows of every kind builds a `test_report` holding none of them and no section about the factory (W-235).» |
| PL12 | part 7, A27, C3-2 thin values | «a file of a card not yet built is not expected and is printed once in the report's "Factory defects" as `not built: <file> (<card>)`, never read as empty» | «… is printed once by `run_stage.py start` as `not built: <file> (<card>)` (an operator line, never a person document) and written as a `factory_findings` row `kind: not_built` once C3-1's typed fields are in (C4-9); never read as empty.» (FK4 (a)) |
| PL13 | part 7, A27, C3-5 thin node | «template sections: … Not critiqued (`whole story: thin pass`), Factory defects, Appendix traceability» | drop «Factory defects,». |
| PL14 | part 8, A29 amends line | «C3-5 "Factory defects" line `unprotected`» | «a `factory_findings` row `kind: unprotected` written by `run_stage.py` through `record.py` (C4-9); the report states only the story effect (a result on a stand of unknown state is `not proven`, A29 (c)).» |
| PL15 | part 10, A35 row L15 | «with no round left the report is built on what exists, the gap named under Factory defects» | «… the gap named under Not proven in the story's words (what is missing for which requirement) and written as a `factory_findings` row `kind: left_incomplete` by `docs_build.py` (C4-9).» |
| PL16 | `factory/RULES.md` "Text shown to a person", first line | «gate questions, boundary questions, a role's halt, a refusal the conductor relays, the report's factory-defects section, the closing question» | «gate questions, boundary questions, a role's halt, a refusal the conductor relays, the collector's two questions» (no factory-defects section, W-235; no closing retro question, W-239). |
| PL17 | `factory/RULES.md` "Refusals and doors", second line | «A reason owned by the factory is reported to a person, in a section that says it is the factory's, and never put to them as a choice» | «A reason owned by the factory is never put to a person as a choice and never shown in the story's report: it is written as a `factory_findings` row and reaches the factory's developers through the collector; where it changes the story's result, the report states that effect in the story's terms (not proven, not run, left to you); a person's request to change the factory is written verbatim as a `factory_findings` row `kind: person_words`, and a person is never offered an edit of the factory (W-242).» |
| PL18 | `factory/RULES.md` "Delivery and reporting", second line | «the factory's bookkeeping goes in its own section below, marked as the factory's» | «the factory's bookkeeping a delivery decision needs (reasons, passes by her word) goes in its own section below; the factory's own defects are never in the report (W-235).» |
| PL19 | `factory/RULES.md` "Delivery and reporting", third line, last clause (F1) | «every finding, bug or gap reaches the report under its own owner» | «every product, person or environment finding, bug or gap reaches the report under its own owner; a factory-owned one is a `factory_findings` row that reaches the factory's developers through the collector, and the report states only its effect on the story (W-235).» |
| PL20 | part 4, A6 Delivers (F2) | «a report line "asked in English: no template for <lang>" -- never silently; the missing template is a finding `template_missing`» | «a report line "asked in English: this question has no <lang> version yet" -- never silently; the missing template is a `factory_findings` row `kind: template_missing` written by `ask.py` through `record.py` (C4-9)». The journal line `unknown: no template for <lang>` stays (no person reads it). |
| PL21 | part 3, C3-5 edges (F2) | «English template, line "template in English: no <lang> template" (F4)» | «English template, line "in English: this document has no <lang> version yet" (F4) and a `factory_findings` row `kind: template_missing` written by `docs_build.py` through `record.py` (C4-9)» |
| PL22 | plan, the open-items line on the dashboard (F11) | «Содержание дашборда словом владельца не задано: известно только, что цена видна на дашборде и в ретро (P18).» | «Содержание дашборда словом владельца не задано: известно только, что цена видна на дашборде (P18); ретро нет (W-239).» |
| PL23 | part 3b, C4-5 keys, K4 (FK3 (c)) | «K4 unproven point -> its floor named once in the report» | «K4 unproven point -> a `factory_findings` row `kind: floor_unproven` naming the point and its floor (written by `docs_build.py` through `record.py`, C4-9) and one report line in story terms only: what was checked less for this story (e.g. "outward writes were checked at stage exit only"), never the floor, the hook or the factory» |
| PL24 | part 8, A28 (b) options (FK6 (b)) | «the others -> "pass, filed as a factory defect" (FR-4: the `passes` row plus a `factory_findings` row in her words) / "stop"» | «the others -> "pass; the factory records the problem for its developers" (FR-4: the `passes` row plus a `factory_findings` row `kind: factory_cause_passed` in her words) / "stop"» |

Checked and left as they are, with the reason:
- plan 1в "Правила выдачи" rule 4 and frame 2f label `working_file_opened`: a count on the dashboard, not a text she reads.
- plan 1а, 1г and the example quote in the problem catalogue that name «дефект фабрики»: classifications for builders, not person texts.
- `forge/specs/reports/factory-design.md` success criterion 11 («учитываем как дефекты фабрики»): a measuring count on our side (W-237).
- C3-5 "Reasons ... and passes by name": her own decisions on the story; PL18 keeps reasons owned by product, person or environment in the report.
- A30's report line `Cost: ...`: the story's spend, not a factory defect.
- the v1.6 record's «утренний вопрос 3 (ретро — по желанию)»: history of a morning question (critic F11), kept; PL4 records its closing.

## 3. Part 2 -- events that write a `factory_findings` row (per the accepted spec; no code exists, BR4)

| # | event | carrier | by (code / her words) | fields written today |
|---|---|---|---|---|
| E1 | a person's pass over a gate rule with `owner: data` | frame 2c; C3-3 K6 ("yields a `factory_findings` row request") | code: `ask.py` at her answer; content: her pass words | not typed (frame 2a common fields only: `id`, `seq`, `stage`, `by`, `from`, `state`, `obtained_by`, `group`); A17 optional `lower_layer` |
| E2 | a factory cause question (`source_unreadable` excluded) answered with the pass option | A28 (b) | code: `ask.py`, the row "in her words" (FR-4); live mode only | as E1 |
| E3 | frequent cuts of a stage | A1 (part 4 drift line: "frequent cuts of a stage -> factory finding"); part 5 stage-2 look | NO PRODUCER: `dashboard.py` only reads | none |
| E4 | `knowledge.py set` of an unknown key | C3-6 K3: refused, door «add a key row (factory finding)» | NO PRODUCER: the door's text only, no writer named | none |
| E5 | the conductor seam refuses a question without a class twice and falls back "with a factory defect"; the conductor "records a finding" | `factory/RULES.md` "Refusals and doors" (conductor line) | the conductor; C4-1 names `decisions` rows only: NO PRODUCER for the factory defect | none |
| E6 | a role that cannot judge and has no door "files a finding and asks" | `factory/RULES.md` "Refusals and doors" (ban line) | the role; section ambiguous (`findings` or `factory_findings`) | as E1 |
| E7 | a data file of an unbuilt card in the thin pass | A27 C3-2 | code; printed into the report, not a row (PL12) | none |
| E8 | a run on an unprotected stand (lease file broken) | A29 amends line | code; a report line, not a row (PL14) | none |
| E9 | the report built with no round left | A35 L15 | code; a report line, not a row (PL15) | none |
| E10 | a person's request to change the factory | topic ledger row TQ-46, taken by the owner (W-242 «да») | NO PRODUCER in the accepted spec: her words verbatim, writer not named | none |
| E11 | a form or document sent in English for want of a chat-language version | A6 Delivers («the missing template is a finding `template_missing`»); C3-5 edge (F4) | code (`ask.py`, `docs_build.py`); "a finding", not typed, no writer | none |

Events with no producer: E3, E4, E5, E10 (four; E11 names code but no writer). Not a `factory_findings` writer: the acceptor label `working_file_opened` (journal `label` event, frame 2f) and refusal labels `gate_defect` (journal); the view shows them through C4-6's existing figures (part 3).

Gaps closed by C4-9 (own reach; texts in the collector file, 5a): typed fields for the section; E3 -- shown by A1's existing figure in the view, no row (A1's clause amended); E4 -- the C3-6 K3 door names the refused performer writing `kind: unknown_key` through `record.py`; E5 -- `conductor.md` line, `kind: conductor_fallback`; E6 -- the RULES ban line names `factory_findings` when the cause is the factory's; E7-E9 -- rows `not_built`, `unprotected` (`run_stage.py`), `left_incomplete` (`docs_build.py`); E11 -- `template_missing` by `ask.py` and `docs_build.py`; FK3's C4-5 K4 -- `floor_unproven` by `docs_build.py`. E10 -- the conductor writes one row `kind: person_words`, her words verbatim, through `record.py` (`conductor.md` line, W-242); with no story open, verbatim through `collect.py words` to `<work_root>/collect/words/` (N6); no option of any form offers her an edit of the factory (C4-3).

## 4-5. Parts 3, 4 and card C4-9 (collector file)

In the collector file: part 3 (the view `factory_problems`, W-238, W-241, FK1 (b); V1-V18), part 4 (Q1-Q33, R1-R21, AD1-AD17) and card C4-9 (K1-K12, Readers, the builder's manifest).

## 5b. Cards C4-11 and C4-10 (N1; FK8 (a); FK10 (a) with D-8)

In the secret-parser file `forge/specs/20261130-secret-parser-draft.md`: card C4-11 (the one parser, early, no deps) and card C4-10 (the table revised, the forge hook switched), moved there whole.

## 6. Forks closed (the Lead's decisions, dispatches d-2119d and d-2119f; the owner's words W-241, W-242)

- FK1 -> (b) one dashboard view the collector calls. Reason: one aggregation and one reader (RULES "One action, one way"; FR-187); (a) puts a second reader of the journal in `collect.py`, (c) adds a second store and writer (the dispatch's non-goal). Per F4 it reuses C4-6's `--all` and `--out` and recounts nothing C4-6 shows (part 3). Its sub-question is answered by the owner: W-241 «ок, на старом дашборде уже было продумано как это отображать» -- the view is on her dashboard, its display carried from the old one (part 3, table V).
- FK7 -> decided by the owner, W-242 «да» (TQ-46): her request to change the factory is written verbatim as a `factory_findings` row `kind: person_words` by the conductor, and she is never offered an edit of the factory (PL17, E10, C4-9). W-231 is untouched: installing something on her side is her environment, not the factory.
- FK2 -> (a)(i): `factory/skills/collect/`, a new row in the frame layout table, shipped with the first release package after C4-6. Reason: the frame layout holds factory parts; plan row В27; users need it, our measuring runs read our own run folders.
- FK3 -> (c): a `factory_findings` row, plus a report line only in story terms (what was checked less for this story), never in factory terms (PL23). Reason: W-235 and PL17 -- the story effect stays, the factory fact goes to a row. Applied to the same class in A6 and C3-5 (PL20, PL21; BR6).
- FK4 -> (a): the thin pass's `not built` line is an operator line plus a row (PL12). Reason: (b) keeps factory text in a test report, which W-235 forbids; the reader "us" does not change the document's kind.
- FK5 -> (a): the two questions through `ask.py` with project scope. Reason: AR-16 (every text to the person via `ask.py`); cost: a project scope in `ask.py`.
- FK6 -> (b): the option reads in her words, "pass; the factory records the problem for its developers" (PL24). Reason: her words, not our term (P9; FR-3).

- FK8 -> (a), the Lead (d-2119f), as review 2 recommends: the project's own secrets (old `secret_content_patterns`, named secret values) are a knowledge key `secret_patterns` plus key `stand`'s secret values, read by every factory reader through one parser, C4-11, before C4-9 (5b). Reason: a project token format leaks through C4-5 `secrets`, A25 replay and A9 masking as through the archive; a collector-only read is a second road (P31).
- FK10 -> (a), the Lead after r3 and the Architect's D-8 (four conditions): one parser, `factory/tools/secret_rows.py`, its own early node C4-11 (standard library only, imports pinned); `secret_scan.py` calls it with no project behind its kept API (C4-10). Reason: RULES "One action, one way" and C1-5 "No second pattern list anywhere" -- two parsers of the one table drift on a new kind or rule. The new dependency, named: the forge's live secret gate now runs factory code (no forge hook imports anything of `factory/` today, review 3 N10; the hook read only the factory's data file), so a change to `secret_rows.py` changes the gate; hence C4-11 extends C1-5's edge to it (`secret_rows.py.next`, placed by the Lead). Cost: two `.next` placements.
- FK9 -> (a), the Lead (d-2119f), as review 2 recommends: keep the hashed `project_id` (Q11). Reason: W-238 gathers a project's archives over time and `<project>` redaction removes every other link; the residual (confirming the hash) helps only someone who knows the remote, and the archive comes to us.

## 7. Fork open for the Lead

None open: FK10 is closed in section 6 (D-8).

## 8. Small choices closed

- SC1 plan inserts in Russian, the rest English.
- SC2 kind values listed in C4-9; new kinds are rows (AR-1).
- SC3 words files per run under `<work_root>/collect/words/`, not record rows: the collect is not a story.
- SC4 two subcommands: `pack`, and `words` for her words with no story open (N6); no `--extra`.
- SC5 a secret match is replaced by `<secret>` at text level; no JSON walk (over-redacting allowed).
- SC6 the bearer row's minimum is 20 characters, not the old 8 (prose "Bearer authentication" must not refuse a commit); residual named in R3.
- SC7 test secrets are assembled at run time, never stored as literals (the secret hooks scan the tests too).
- SC8 PL16-PL19 are applied by the C4-9 builder (`factory/`); the plan and spec texts by the Lead at acceptance.
- SC9 the node ids C4-10, C4-11 are the next free C4 ids (C1-6 is taken); the Lead may renumber.
- SC10 the loader is a new `factory/tools/secret_rows.py`: its readers span hooks and tools; `rows.py` keeps its duties.
- SC11 a file skipped by R21 leaves path and reason, no hash (a hash of a short secret file confirms a guess).
- SC12 `load` takes the project's rows and `stand` values from its caller (C3-6's reader, A9's resolver) and looks nothing up, so the parser stays standard library only (D-8 (1)); a lazy factory import inside `load` would not.

## 9. Trail

Read (r1): dispatch d-2119; `CLAUDE.md`, `.claude/agents/designer.md`, `.claude/agents/critic.md` (readers lines); owner words W-230..W-239; topic file, sections 5-7 and the last; plan 1в whole, plan 2 row В27, "Решила сама" v1.6 bullet; frame sections 1, 2a-2g; part 3 C3-3 keys, C3-5, C3-6; part 3b C4-3, C4-5, C4-6, C4-7; part 4-2 A17; part 5 stage-2 look; part 7 A27; part 8 A28, A29; part 10 A35 L15; `factory/RULES.md` whole; `forge/specs/reports/factory-design.md` success criteria; old `SKILL.md`, `collect_pack.py`, `collect_stall.py`, the three tables; `forge/tools/refs.py`, `words.py` `plan_key_ok`.
Read (r2): dispatch d-2119d whole; `CLAUDE.md`, `.claude/agents/designer.md`; the review t-2119 whole; the r1 draft whole; owner words W-230..W-239 in the main checkout's yaml (Read); `factory/RULES.md` whole; `factory/data/secret-patterns.yaml` whole (16 rows); old `references/collect-redaction.json` whole; old `collect_pack.py` docstring, `_REFUSAL_TAIL`, `_redactor`, `_entries`; old `machine_facts.py` `CATEGORIES`, `REQUIRED_KEYS`, `LIMIT_KEYS`, `secret_values`, `_excerpt` and its caller (`not_utf8` skip); `forge/hooks/secret_scan.py` (`KEYS`, `check_row`: kind outside `path_glob|token_regex` refuses the table; `--staged|--range`); part 3b C4-5 keys and Delivers, C4-6 Delivers and edges; part 4 A1 drift line, A6 whole; part 3 C3-5 edges, C3-6 K3; part 4-2 A9 edges (masking by the table); part 8 A28 (b); part 2 C1-5 (the one table, its readers); plan open-items dashboard line; topic ledger row TQ-46. At the coordinator's message: owner words W-240..W-242 (Read); old `scripts/factory_dashboard.py` around the headings "Factory findings — cost capture", "Factory health" (the `factory_health` cards), "The factory at a glance" with its three widgets, the block id `findings`, the deferred-decisions table, `_fb_row_html`, `age_weeks_of`; old `references/metrics/factory.md` whole (F01-F09); `references/metrics-contract.md` head (statuses).
Searches (r2; Grep, positive control named): S5, S6 (section 2); `W-23[05-9]` over the owner-words yaml (the first `id: W-23[0-9]` pattern found nothing: the yaml is JSON-shaped, `"id": "W-235"`; the corrected pattern hit 5 lines, the control); `secret-patterns` over `forge/tools`, `forge/hooks`, `factory`, `.claude`: 8 hits in 4 files; `secret_scan` outside `forge/specs`: 6 files; `excerpt` over old `machine_facts.py`; `host-probe\.json|UNPROVEN` over spec parts: part 3b only; readers Grep (collector file 5a).
Measured facts added: the secret table has 16 rows (Read); a row kind outside `path_glob|token_regex` refuses the whole table (Read of `check_row`).
Not measured (no shell): `words.py show`, `refs.py check`, the git base, byte sizes by command, the critic's three-sample probe re-run -- the Lead runs them (`python -B forge/tools/refs.py check`; `wc -c` of both files).
Read (r3): dispatch d-2119f; reviews 1 and 2 whole; both r2 drafts whole; `secret_scan.py` whole; `secret-patterns.yaml` whole (16 rows); the critic's `probe2119.py`; `factory/RULES.md` whole; part 2 C1-5; part 3 C3-6; part 3b C4-1 (Delivers, `no_move` edges, owns), C4-6; part 4-2 A9; old `collect_pack.py` at `secret_file_pattern`; old `factory_dashboard.py` footer; old `metrics/factory.md` F02.
Searches (r3; Grep): token-key lines over `forge/` minus specs (`refs.json` 24 lines, ten with an 8+ value; one each in `test_refs.py`, `retro.py`, `test_hooks.py`); `://` in `test_hooks.py` (two user-and-password URLs); review 1 for the R1, R2, R4 shapes: one line, three matches (control for the drafts' self-scan: 0 hits after r3, while the same pattern hits the `test_hooks.py` URLs); readers Grep (5b); `C4-8|C4-10` and the next free A id over spec parts (C4-10 free); `secret_file_pattern` over old scripts.
Measured facts added (r3): the hit list's lines; key `stand` holds secret names (A9); `work_root` defaults to `.light-factory` (C3-6).
Read (r4): dispatch d-2119h; review 3 whole; D-8 and its reasons in the Architect queue, section L-36 (a `decision`, not her word; `words.py show D-8` not run, no shell); both r3 drafts whole; `secret_scan.py` imports, `TABLE`, `DOOR`, `Cannot`, `load_table`, the schema line (Grep); `test_hooks.py` `test_git_launches_hook_interpreter` (Read: the fixture copies `forge/hooks` to `<repo>/forge/hooks`); C1-5's placement edge (part 2, Grep). Searches (r4; Grep, case-insensitive): `secret-patterns/1` over the worktree: 6 in 4 files (`secret_scan.py` 2, `test_hooks.py` 2, the table 1, review 3 1; `factory/tools/`, `factory/hooks/` absent) -- K6's control holds at this base; `import secret_scan` over `forge/`: `pre-commit`, `pre-push`, `test_hooks.py` and review 3 (control for N9's three callers); `C1-6|C1-7` over spec parts: 211 hits (taken); `C4-11` or the id after it over `forge/`: 4, recon only (free, as C4-10 was). Not measured: `refs.py check`, `wc -c` -- the Lead runs them.

## 10. Questions for the owner (last)

None. r2's two were answered (W-241: the view is on her dashboard; W-242: TQ-46, one reading). r3 and r4 found none; FK10 is closed (section 6).
