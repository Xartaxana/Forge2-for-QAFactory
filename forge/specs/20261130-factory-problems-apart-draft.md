# Factory problems apart from the story's result: draft (t-2119)

Status: designer draft for Lead acceptance; nothing here is applied. It quotes each place and gives its amendment text; plan inserts are in Russian because the plan is Russian (small choice SC1). One new card, C4-9, carries every producer the amendments name (section 5). Local ids: BR brief contradictions, PL places, E events, Q old-collector rows, FK forks (not the frame's F-forks), SC small choices.

## 0. Owner words and the brief

Read in `C:/QAFactory/forge2-repo/forge/owner-words.yaml` with the Read tool (no shell here, so `words.py show` was not run; the Lead's check: `python -B forge/tools/words.py --root C:/QAFactory/forge2-repo show W-235`). Every record: kind `word`, scope `forge`, 30.11.2026, carrier "chat with the Lead, session 0e4776ae".

| id | asked (short) | words (verbatim) |
|---|---|---|
| W-230 | topic fork F1: one fixed closing question, or wait for the retro decision | «Ретро либо есть и обязательно (тогда задавать), либо в этой фабрике вообще другая система сбора данных (тогда какая и почему она лучше)» |
| W-235 | the Lead: factory defects counted in the run, a section of the test report | «в отчёте по тестированию стори пользователю совершенно не нужны дефекры фабрики. Они могут идти в ретро» |
| W-236 | the run journal view By agent as a part of the collection | «это виджет дашборда который и раньше был» |
| W-237 | a factory change accepted only by a run against the free agent | «это перед релизом у нас, а не на стороне пользователя» |
| W-238 | code writes data at the event, better than a retro | «это хорошо, но это надо где-то агрегировать что бы потом мы могли это собрать коллекшен скилом» |
| W-239 | no retro (answer to W-230) | «можно без ретро, но нам всё равно надо разделять результат тестирования стори и проблемы фабрики» |

Reading: W-235 removes factory defects from the test report; its "they may go to a retro" is overtaken by W-239 (no retro), so their destination is the collection of W-238. W-236 and W-237 take the By agent view and the free-agent runs out of the user-side collection: C4-6's view stays a dashboard widget, unchanged; C4-7 keeps counting `factory_findings` on our side, unchanged.

Contradictions in the brief, reported (designer duty):
- BR1. The old collector's script and tables are not under `skills/qa-collect/`: they are `C:/QAFactory/forge-repo/ai-packages/qa-factory/scripts/collect_pack.py` (plus `collect_stall.py`) and `.../qa-factory/references/collect-sets.json`, `collect-redaction.json`, `collect-loops.json` (Glob `**/collect*` over the package: 9 files). Read there.
- BR2. "the story record has a section `factory_findings`": true as a section name (frame 2a), but frame 2a types no field of it; only A17 adds an optional `lower_layer`. Aggregation needs fields, so C4-9 amends C3-1 (section 3, part 2).
- BR3. The Lead's proposal (topic file, last section) has code build the table "при сборе"; the person also needs to see it before she sends the archive, so this draft puts the one aggregation in the dashboard and has the collector call it (part 3, option b). This differs from the proposal.
- BR4. `factory/` holds two files today (Glob `factory/**`: `RULES.md`, `data/secret-patterns.yaml`). So "events that write a `factory_findings` row today" means "events the accepted spec says write one"; no code writes any.

## 1. Frame (section 1 of the frame spec)

Variety walk: axis 8 (host): transcripts are found through the host profile (C4-5); a host whose profile names no transcript place -> a gap line `transcripts: host profile names none`, never a search of the disk. Axis 9 (who answers): no person -> `--not-asked`, answers recorded `not_asked`, never blank. Axis 10 (language): the two questions are shown in the person's chat language, her words stored verbatim, the archive's own text English. Axis 13 (first story, no onboarding): no `knowledge.yaml` -> defaults; a project with no story -> an archive with the passport and her words only. Axes 1-7, 11, 12: none -- the collector reads factory files only, never the product's language, surface, runner, stand or targets.

Invariants touched (frame section 1), with the change check each demands (in the DoD of C4-9):
- AR-16, FR-6..10 (every text to the person via `ask.py`): the two questions go through `ask.py` with project scope (fork FK5). Check: no question text in `collect.py` or the skill file outside the form row.
- AR-13, AR-14 (one record writer/reader): the view reads records through C3-1's loader; writes of `factory_findings` only by `record.py`. Check: grep `record.yaml` opens in the new code = 0 outside the loader.
- AR-15 (one secret table): redaction reads `factory/data/secret-patterns.yaml` for secrets; only non-secret redaction (paths, users, hosts, e-mails) is in a new table. Check: no secret regex in `collect-redaction.yaml`.
- AR-27, AR-28 (an unknown is reported by name): an unreadable record or journal line is a gap line in the view and the manifest, never skipped, never 0.
- AR-1 (closed variety in rows): problem kinds, sets, loop signals, redaction tokens are data rows. Check: W1 walk.
- P18 (money only at display): no money key in the archive (K-check as C4-7 K3).
- P8 (comparison runs leave no trace): the collector writes only under `<work_root>/collect/` or the temp folder; it is a person's command, never a stage.

`factory/RULES.md` lines touched: "Refusals and doors" (the factory-owned reason line), "Text shown to a person" (first line), "Delivery and reporting" (the not-ready reason line) -- amended in part 1; "Continuity between stages" (every field read has a producer: the new typed fields and their reader land in one commit); "One action, one way" (one reader of a fact: the view is the one aggregation, the collector calls it). Change check: the C4-9 commit names these lines and how each is kept (RULES "Changing the factory").

Owner of each check added or altered: C3-5 "no factory-defects section" -- data, shape; `kind` enum of a factory finding -- data, shape; view counts equal the record and journal -- data, xref; her words byte-equal -- data, presence; read-back residue check of the archive -- safety (P13 class: refuses and deletes); stall and loop verdicts -- data, presence over journal events.

## 2. Part 1 -- every place that puts factory defects into a text the person reads (W-235)

Searches (Grep, case-insensitive, content mode; positive control: each pattern hits frame 2a's `factory_findings` or plan 1в's «Дефекты фабрики», known present):
- S1 `factory[ _-]?(defect|finding|problem)|Factory defects|дефект\w* фабрики`, whole worktree: 38 hits in 19 files (count mode).
- S2 S1 plus `defects? of the factory|problems? of the factory|findings? about the factory`, over `factory/**`, `forge/specs/2026*.md`, `forge/BOOT.md`, `forge/specs/reports/*.md`: 23 lines.
- S3 `factory's own section|marked as the factory's|says it is the factory's|owner factory|factory-owned|factory cause`: 8 lines (RULES 2, part 8 6).
- S4 `retro` over the factory spec parts and `factory/`: 13 files; the forge's session retro (B9) is out of scope.

Places that put them in a person's text, each with its amendment:

| # | place (key) | quoted now | amendment |
|---|---|---|---|
| PL1 | plan 1в, document 4 "Отчёт по тестированию", Секции | «Дефекты фабрики — «от вас ничего не нужно», не больше двух абзацев (Н).» | replace with: «Дефектов фабрики в отчёте нет (W-235): они пишутся в запись стори, раздел `factory_findings`, и сводятся видом дашборда «Проблемы фабрики» для навыка сбора (строка В27, W-238).» |
| PL2 | plan 1в, table "Закрытый список: пять документов" | row «Ретро \| необязательно; нужен ли — не решено …» | delete the row; heading «пять документов» -> «четыре документа»; after the table: «Ретро после стори нет (W-239); свои слова о фабрике человек говорит в навыке сбора.» The owner's quote at the head of 1в stays verbatim. |
| PL3 | plan 1в, block «**5. Ретро**» (Секции, Правила) | «Ответ человека на один вопрос … Находки для бэклога фабрики.» | replace the block with: «**5. Ретро** — не делается (W-239). Числа — на дашборде; проблемы фабрики — вид «Проблемы фабрики»; слова человека о фабрике — два свободных вопроса навыка сбора (строка В27).» |
| PL4 | plan, section "Решила сама", block v1.6 | «Ретро — по желанию (…): строится кодом из записи и журнала, показывается по просьбе человека или когда в стори был обрыв …» | replace with: «Ретро после стори нет (W-239, 30.11.2026); утренний вопрос 3 закрыт этим словом.» |
| PL5 | plan 2, row «В27. Коллектор и логи» | «…навык складывает их в один архив одной командой, отправляет человек сам…» | append to the answer cell: «В архив кладётся и сводка проблем фабрики по проекту — тот же вид дашборда, что видит человек (W-238). Карточка — C4-9.» |
| PL6 | frame spec 2d | «Documents, closed: `understanding`, `test_plan`, `manual_pass_report`, `test_report`, `retro` (F3).» | «Documents, closed: `understanding`, `test_plan`, `manual_pass_report`, `test_report` (no `retro`: W-239 closes F3). No person document holds a factory problem (W-235); they are `factory_findings` rows, shown by the dashboard view `factory_problems` (C4-9).» |
| PL7 | frame spec section 5 | row «1v retro \| F3; if kept, C3-5» | «1v retro \| none (W-239); factory problems -> C4-9» |
| PL8 | frame spec section 7, F3 | «retro: (a) none in phase 4 …; (b) optional. Rec (a) until phase 8.» | append: «Closed by W-239: no retro in any phase.» |
| PL9 | part 3, C3-5 table, row `test_report` | from «all live sections, passes, delivery preview»; fixed sections «… Goes outward (C3-7 preview); Factory defects; Appendix traceability» | from «all live sections but `factory_findings`, passes, delivery preview»; fixed sections without «Factory defects;». |
| PL10 | part 3, C3-5 table, row `retro` | «F3 (a): row `required: false`, `when: none`, no template; F3 (b): plan 1в section 5» | delete the row. |
| PL11 | part 3, C3-5 keys | K1-K5 | add «K6 a fixture record with `factory_findings` rows of every kind builds a `test_report` holding none of them and no section about the factory (W-235).» |
| PL12 | part 7, A27, C3-2 thin values | «a file of a card not yet built is not expected and is printed once in the report's "Factory defects" as `not built: <file> (<card>)`, never read as empty» | «… is printed once by `run_stage.py start` as `not built: <file> (<card>)` (an operator line, never a person document) and written as a `factory_findings` row `kind: not_built` once C3-1's typed fields are in (C4-9); never read as empty.» (fork FK4) |
| PL13 | part 7, A27, C3-5 thin node | «template sections: … Not critiqued (`whole story: thin pass`), Factory defects, Appendix traceability» | drop «Factory defects,». |
| PL14 | part 8, A29 amends line | «C3-5 "Factory defects" line `unprotected`» | «a `factory_findings` row `kind: unprotected` written by `run_stage.py` through `record.py` (C4-9); the report states only the story effect (a result on a stand of unknown state is `not proven`, A29 (c)).» |
| PL15 | part 10, A35 row L15 | «with no round left the report is built on what exists, the gap named under Factory defects» | «… the gap named under Not proven in the story's words (what is missing for which requirement) and written as a `factory_findings` row `kind: left_incomplete` (C4-9).» |
| PL16 | `factory/RULES.md` "Text shown to a person", first line | «gate questions, boundary questions, a role's halt, a refusal the conductor relays, the report's factory-defects section, the closing question» | «gate questions, boundary questions, a role's halt, a refusal the conductor relays, the collector's two questions» (the report has no factory-defects section, W-235; the closing retro question is gone, W-239). |
| PL17 | `factory/RULES.md` "Refusals and doors", second line | «A reason owned by the factory is reported to a person, in a section that says it is the factory's, and never put to them as a choice» | «A reason owned by the factory is never put to a person as a choice and never shown in the story's report: it is written as a `factory_findings` row and reaches the factory's developers through the collector; where it changes the story's result, the report states that effect in the story's terms (not proven, not run, left to you).» |
| PL18 | `factory/RULES.md` "Delivery and reporting", second line | «the factory's bookkeeping goes in its own section below, marked as the factory's» | «the factory's bookkeeping a delivery decision needs (reasons, passes by her word) goes in its own section below; the factory's own defects are never in the report (W-235).» |

Checked and left as they are, with the reason:
- plan 1в "Правила выдачи" rule 4 and frame 2f label `working_file_opened`: a count on the dashboard, not a text she reads.
- plan 1а, 1г and the example quote in the problem catalogue that name «дефект фабрики»: classifications for builders, not person texts.
- `forge/specs/reports/factory-design.md` success criterion 11 («учитываем как дефекты фабрики»): a measuring count on our side (W-237).
- C3-5 "Reasons ... and passes by name": her own decisions on the story; PL18 keeps reasons owned by product, person or environment in the report.
- A28 (b), part 8: a factory cause put to her as a question with "pass, filed as a factory defect" / "stop". A question, not the report; the option text is the only factory word she sees and it is needed to pass a gate by her word (P13). Kept; fork FK6 asks whether the option wording should drop "factory defect".
- A30's report line `Cost: ...`: the story's spend, not a factory defect.
- C4-5 K4 «unproven point -> its floor named once in the report»: borderline -- a host limitation, not the story's result. Fork FK3.

## 3. Part 2 -- events that write a `factory_findings` row (per the accepted spec; no code exists, BR4)

| # | event | carrier | by (code / her words) | fields written today |
|---|---|---|---|---|
| E1 | a person's pass over a gate rule with `owner: data` | frame 2c; C3-3 K6 ("yields a `factory_findings` row request") | code: `ask.py` at her answer; content: her pass words | not typed (frame 2a common fields only: `id`, `seq`, `stage`, `by`, `from`, `state`, `obtained_by`, `group`); A17 optional `lower_layer` |
| E2 | a factory cause question (`source_unreadable` excluded) answered "pass, filed as a factory defect" | A28 (b) | code: `ask.py`, the row "in her words" (FR-4); live mode only | as E1 |
| E3 | frequent cuts of a stage | A1 (part 4 drift line); part 5 stage-2 look ("frequent `product` cuts -> a factory finding (A1)") | nobody: `dashboard.py` only reads; NO PRODUCER | none |
| E4 | `knowledge.py set` of an unknown key | C3-6 K3, door «add a key row (factory finding)» | the refused performer, by judgment, through `record.py add` (2a restricts no writer of this section) | as E1 |
| E5 | the conductor seam refuses a question without a class twice and falls back "with a factory defect"; the conductor "records a finding" | `factory/RULES.md` "Refusals and doors" (conductor line) | the conductor; C4-1 names `decisions` rows only: NO PRODUCER for the factory defect | none |
| E6 | a role that cannot judge and has no door "files a finding and asks" | `factory/RULES.md` "Refusals and doors" (ban line) | the role; section ambiguous (`findings` or `factory_findings`) | as E1 |
| E7 | a data file of an unbuilt card in the thin pass | A27 C3-2 | code; printed into the report, not a row (PL12) | none |
| E8 | a run on an unprotected stand (lease file broken) | A29 amends line | code; a report line, not a row (PL14) | none |
| E9 | the report built with no round left | A35 L15 | code; a report line, not a row (PL15) | none |
| E10 | a person's request to change the factory | topic ledger row TQ-46 (the Lead's assessment, `forge/specs/recon/carry/topic-person-questions-assessment.md`, main checkout; no owner word yet) | her words verbatim; writer not named | none |

Not a `factory_findings` writer: the acceptor label `working_file_opened` (journal `label` event, frame 2f) and refusal labels `gate_defect` (journal); the aggregation reads them from the journal (part 3).

Gaps closed by C4-9 (own reach): typed fields for the section; a producer for E3 (computed in the view from journal `cut` events, no row); E5 and E10 (the conductor writes the row, C4-1 `conductor.md` line); E6 (the RULES ban line names `factory_findings` when the cause is the factory's -- amendment text in C4-9); E7-E9 become rows (PL12, PL14, PL15).

## 4. Part 3 -- bringing a project's factory problems together (W-238)

What is aggregated, per project (all stories under `<work_root>/stories/`):
1. every live `factory_findings` row: story, stage, `kind`, `what`, `words` (verbatim), `about`, `lower_layer`, `seq`;
2. from each story's `runs/journal.jsonl`: `cut` events per stage and rung (A1; closes E3), refusals labelled `gate_defect` (unlabelled `unknown`), `no_move` and conductor launches, `claim_broken`, `stand_unknown`, A28 `critical` questions by factory cause, `working_file_opened` labels, `drift` notes;
3. the person's collector answers (part 4), listed whole, never merged with rows.

Output: one table, a row per (kind or event, stage) with count, stories, first and last time; under it her words per row, verbatim, each with its story. An unreadable record or journal line -> a gap line naming the file (AR-28). No money (P18).

Options:
- (a) Collector only. `collect.py` computes the table at pack time into the archive. Plus: one command. Minus: she sees it only inside the archive; a second reader of the journal beside `dashboard.py` (FR-187: one reader of a fact).
- (b) One dashboard view, called by the collector. C4-6 gains view `factory_problems` (`dashboard.py --all --view factory_problems [--out <file>]`); `collect.py` imports the same function and writes its output as an archive member. Plus: one aggregation, one reader; she can look at it any time and before she sends (W-236: dashboard widgets are the known place). Minus: C4-6 grows one view and a project-wide `--all` read.
- (c) A project store `<work_root>/factory-problems.jsonl` appended at each event. Plus: survives a deleted story folder. Minus: a second store and writer beside the record (the dispatch's non-goal), drift between the two.

Recommendation: (b). The command: `python factory/tools/dashboard.py --all --view factory_problems`. Files read: `<work_root>/stories/*/record.yaml` (C3-1 loader) and `<work_root>/stories/*/runs/journal.jsonl` (C4-6 reader). Where she sees it: the dashboard output; the collector's summary names its member; never a person document (W-235). Fork FK1.

## 5. Part 4 -- old qa-collect, row by row

Carrier: the old `SKILL.md`, `collect_pack.py`, `collect_stall.py` docstring, the three tables (BR1).

| # | old detail | verdict | reason |
|---|---|---|---|
| Q1 | two free questions in ONE message, fixed text: problems since install (or last packing); what to do differently; answer either, both or neither | take | plan 2 row В27; W-238; W-230 asks what stands instead of a retro -- this is her place for impressions |
| Q2 | the price line «Answering costs you only this message; … your stories are unchanged» and "How to answer" at the bottom | take | P9 one question form: price and how to answer |
| Q3 | answers written word for word, a new file per run, never overwritten or deleted, never shortened or judged | take | AR-24 verbatim |
| Q4 | one text that does not split -> whole as the problems answer, flag `answers_not_split` | take | verbatim over guessing |
| Q5 | nobody to ask -> `--not-asked`, recorded `not_asked`, not blank | take | AR-27: an unknown is named |
| Q6 | activity capture start/end around the skill | superfluous | old spend accounting; the collect is one command with no agent work, nothing to measure |
| Q7 | ONE command, no agent packs anything (no LLM) | take | plan 2 row В27; P31 |
| Q8 | `--extra SET=path` when a set is not at its standard place | superfluous | every file the new factory writes is under `work_root` (C3-6 key); a missing file is a gap line |
| Q9 | window = new since the last packing (mark); `--since install` packs all again | take, simpler | the mark keeps a sha256 per file; a changed or new file is packed whole; flag `--since all` |
| Q10 | byte-prefix tails, `prefix_changed`, `chain_reset` of the events chain | superfluous | records are rewritten whole by `record.py`; journals are small; the receiver drops duplicates by hash |
| Q11 | install_id, project_id, git top, `previous` marks of a copied project | superfluous | the mark lives under `work_root`; a copied project packs everything once (residual named) |
| Q12 | set A passport: versions, host, os, python, install date, package modified | take | `factory_version`, host profile id, os, python, `modified: <yes/no/unknown>` from the release hash list when one ships, else `unknown` |
| Q13 | set B run progress (events, driver state, journals, questions) | take | `runs/journal.jsonl`, `runs/questions/*`, `runs/world-*.yaml` of each story |
| Q14 | set C money (cost files, turns) | superfluous as a set | tokens and turns are in the journal (B); money is never in a file (P18) |
| Q15 | set D adaptations (backlog, decisions, knowledge) | take, smaller | `knowledge.yaml` with its sources; the old backlog and decisions files do not exist here |
| Q16 | set E records (answers, bugs, register, report text) | take | `record.yaml` whole and `docs/*.md` through the redactor |
| Q17 | set F quality from the retro (`retro.md`) | superfluous | no retro (W-239); replaced by the `factory_problems` view member |
| Q18 | set G dashboard data | take | `dashboard.py --all --out` (no money column) and the view of part 3 |
| Q19 | set H transcripts of a stalled or looping story, in their OWN file she may delete | take | plan 2 row В27 (owner 30.10.2026, «да, брать»); signals re-based on new journal events (Q20) |
| Q20 | loop table (repeat dispatch, round caps, limits passed by her word) and stall signals (cut-off call, gone process, launch with no outcome, error outcome, conductor stop, abandoned dispatch, state repair; quiet window 24 h) | take as data | `collect-loops.yaml` rows over: relaunch count at `refusal_relaunch_max`, fix rounds `to_report`, `stopped: unsettled` (A28 follow-up limit), `cut` at the 3rd rung, `no_move`, `claim_broken`, a `launch` with no return; `quiet_hours` 24 a row; error direction: more transcripts is the safe side |
| Q21 | never-content list: evidence only as an index (path, bytes, sha256), screenshots never; lock files skipped; product code skipped | take | evidence carries the product's data |
| Q22 | every byte through the redactor (contents, summaries, manifest strings, member names); tokens `<project>`, `<home>`, `<user>`, `<machine>`, `<secret>`, `<email>`, `host-<hash8>`; over-redacting allowed, a leak is a defect | take | secrets from `factory/data/secret-patterns.yaml` (AR-15); paths, users, hosts, e-mails in `collect-redaction.yaml` |
| Q23 | read the archive back: every member hashes as the manifest says and the residue check finds nothing; else delete and refuse, the mark does not move | take | the safety check of the filter itself |
| Q24 | archive where git does not see it (`git check-ignore`), else the temp folder with the reason | take | no trace in the product repository |
| Q25 | manifest first member; parts with hashes; part cap 25 MB, file cap 16 MB | take | caps as data rows |
| Q26 | a file no entry names -> a manifest row "skipped, unknown file" | take | never silence |
| Q27 | summary at most 12 lines with the real path; parts named; "delete it if you do not want to send it" | take | FR-37 real path; her choice |
| Q28 | nothing is sent from here; she sends the file herself | take | plan 2 row В27 |
| Q29 | any refusal shown as printed; no workaround; packing rules never edited by the agent | take | RULES ban line |
| Q30 | trigger phrases, plugin metadata | take | the skill's description |

### C4-9 Collector: the person's words about the factory, one command, the factory problems view (W-235, W-238, W-239; plan 2 row В27)

- amends: C3-1 `factory_findings` typed fields `kind` (`enum_from` `factory/data/factory-problem-kinds.yaml`: `pass_over_data_rule`, `factory_cause_passed`, `unknown_key`, `conductor_fallback`, `person_words`, `not_built`, `unprotected`, `left_incomplete`, `other`; default `other`), `what` (text), `words` (verbatim, required when `kind` is `pass_over_data_rule`, `factory_cause_passed` or `person_words`), `about` (row, rule or cause ids), plus A17's `lower_layer`; readers `dashboard.py`, `collect.py`; C3-5 rows and key K6 of part 1 (PL9-PL11); C4-1 `conductor.md` line «her words about the factory, and a seam fallback, -> one `factory_findings` row through `record.py` (`person_words` with the words verbatim, `conductor_fallback` with the refused question id)»; C4-3 form `collect` in `questions.yaml` and `ask.py ask --scope project` (fork FK5); C4-6 view `factory_problems` (part 3 (b)); A27, A29, A35 by the texts PL12-PL15; `factory/RULES.md` lines PL16-PL18 and the ban line «… files a finding (`factory_findings` when the cause is the factory's) and asks».
- Delivers: skill `factory/skills/collect/SKILL.md` (fork FK2): (1) `ask.py ask --scope project --form collect` shows the two questions of Q1 with Q2's price and how to answer, in her chat language; (2) her answers stored by `ask.py answer` byte-equal under `<work_root>/collect/words/<stamp>-problems.txt` and `-suggestions.txt` (Q3, Q4; no person -> `--not-asked`, Q5); (3) ONE command `python factory/tools/collect.py pack [--since all] [--not-asked] [--answers-not-split]`; (4) its summary shown as printed (Q27). `collect.py`: reads `collect-sets.yaml` (sets A, B, D, E, G, H of Q12-Q21: path globs under `work_root`, mode `copy|index|skip|sum`, reason), `collect-loops.yaml` (Q20), `collect-redaction.yaml` (Q22) and the secret table; writes `<work_root>/collect/collect-<stamp>.zip` (+ `-partN`, + `-transcripts.zip`) with `manifest.json` first (Q25, Q26), the member `factory-problems.md` from C4-6's `factory_problems` function, her words files; reads the archive back (Q23); moves `<work_root>/collect/mark.json` only after a clean read-back (Q9); git-visible place -> temp folder, reason in the summary (Q24). Sends nothing (Q28). No LLM.
- owns: C:/QAFactory/forge2-repo/factory/skills/collect/SKILL.md, C:/QAFactory/forge2-repo/factory/tools/collect.py, C:/QAFactory/forge2-repo/factory/data/collect-sets.yaml, C:/QAFactory/forge2-repo/factory/data/collect-loops.yaml, C:/QAFactory/forge2-repo/factory/data/collect-redaction.yaml, C:/QAFactory/forge2-repo/factory/data/factory-problem-kinds.yaml, C:/QAFactory/forge2-repo/factory/tests/test_collect.py; inside accepted cards, as their revisions: `record-schema.yaml` (C3-1), `templates/` and `test_docs_build.py` (C3-5), `conductor.md` (C4-1), `questions.yaml`, `ask.py` (C4-3), `dashboard.py`, `dashboard.yaml`, `test_dashboard.py` (C4-6), `factory/RULES.md` (PL16-PL18).
- deps: C3-1, C3-5, C3-6 (`work_root`), C4-1, C4-3, C4-5 (transcript place in the host profile), C4-6, C1-5 (secret table); A1, A17, A28, A29; F7.
- keys: K1 a fixture project of two stories with rows of every `kind`, journals with `cut`, `gate_defect`, `no_move` -> `factory_problems` counts equal hand counts, her words verbatim under their rows, an unreadable journal line named; K2 the `test_report` built from the same fixture holds no factory row (C3-5 K6); K3 a secret, an absolute path, a user name and an e-mail planted in her words, a record and a journal -> replaced by their tokens; a residue left by a broken table -> archive deleted, refusal, mark unchanged; K4 her answers byte-equal (64 KB, newline, non-UTF-8 refused naming the offset); one unsplit text -> problems file only and the flag in the manifest; K5 a second `pack` with no change -> only the manifest and `unchanged` rows; `--since all` -> everything; K6 a story with a `cut` at the 3rd rung -> its transcripts in `-transcripts.zip`, a story with none -> no transcripts; host profile without a transcript place -> gap line; K7 an evidence file -> index row only; a file no set names -> `skipped: unknown file`; K8 money grep over the archive: 0 hits; K9 no question text in `collect.py` or the skill file (the form row only).
- edges: no story yet -> passport and words only, summary says so; `work_root` absent -> refused, door "run a story first or name `work_root`"; record unreadable -> gap line, the rest packed, never a crash (AR-28); archive over the part cap -> parts, "send all parts together"; mark unreadable or dated in the future -> everything packed, gap line; collect during a running story -> files read as they are, the manifest names the story `running` (estimate: no lock taken, the receiver sees a half-written journal's last whole line only); comparison clone -> works with `--not-asked`, writes only under its own `work_root`; error direction: redaction errs toward over-redacting, loops toward more transcripts, the view toward a gap line over a silent 0.
- test (strongest first): `factory/tests/test_collect.py` one table: read-back residue -> delete and refuse | Q23; planted secrets, paths, users, e-mails | Q22, AR-15; words verbatim and flags | Q3-Q5; window and `--since all` | Q9; transcripts only for stall or loop signals | Q19, Q20; never-content and unknown file | Q21, Q26; `test_dashboard.py` row `factory_problems` counts and gap lines | part 3; `test_docs_build.py` row C3-5 K6 | W-235.
- Readers (no readers list was attached to the brief; Grep `secret-patterns|record-schema|dashboard|person-docs|factory_findings|collect` over `forge/tools/`, `forge/hooks/`, `factory/`, `.claude/`: 28 hits in 13 files; the `collect` hits are the common verb, a stem that owes nothing): `factory/data/secret-patterns.yaml` -- `forge/hooks/secret_scan.py`, `forge/hooks/git/pre-commit` unchanged (C4-9 adds a reader, changes no row); `record-schema.yaml` -- frame 2a readers (`context.py`, `exit_check.py`, `world.py`, `docs_build.py`, `run_stage.py`, `critic.py`, `ask.py`, `export_md.py`, `dashboard.py`) unchanged except `dashboard.py` (changes in C4-9) and W1 (walks the new fields); `templates/test_report.md` -- `docs_build.py`, the G6 critic reading the built document: changes in C4-9 (one section fewer); `dashboard.py` -- C4-7's run summary unchanged, `collect.py` new; `questions.yaml` -- `ask.py` changes in C4-9; frame layout table (section 1) gains `factory/skills/` (fork FK2). Blind spots: transitive readers none (factory unbuilt); pinned values none changed; prose out of scope: plan and spec parts in part 1; `base is origin/main: estimate, not verified` (no shell).

Dispatch manifest for the builder: `designer: forge/specs/20261130-factory-problems-apart-draft.md` (after acceptance); owns as above; `manifest-skip: none`.

## 6. Forks (questions)

- FK1 (part 3) Where the factory problems are brought together: (a) collector only; (b) one dashboard view the collector calls; (c) a project store. Rec (b): one aggregation and reader, she sees it before sending; (c) breaks the non-goal.
- FK2 (card place and phase) Where the skill lives: (a) `factory/skills/collect/` with a new row in the frame layout table; (b) inside the packaging card that ships the plugin (not written yet). Phase: (i) with the first release package, after C4-6; (ii) phase 4. Rec (a)(i): users need it, measuring runs read our own run folders.
- FK3 (part 1) C4-5 K4 «unproven point -> its floor named once in the report»: (a) keep, it tells her outward writes were less guarded; (b) a `factory_findings` row only; (c) both, the report line in story terms ("outward writes checked at stage exit only"). Rec (c).
- FK4 (PL12) The thin pass's `not built` line: (a) an operator line plus a row once the fields exist; (b) keep it in the thin report since the reader there is us. Rec (a): one template on every road.
- FK5 (AR-16) The collector's two questions: (a) through `ask.py` with project scope (the one question writer); (b) `collect.py` renders the form row itself. Rec (a); cost: a project scope in `ask.py`.
- FK6 (A28 (b)) The option text "pass, filed as a factory defect": (a) keep; (b) "pass; the factory records the problem for its developers". Rec (b): her words, not our term.
- FK7 (E10, TQ-46) A person's request to change the factory written as `person_words`: needs the owner's word on TQ-46 (the topic ledger is the Lead's assessment). Rec: ask with FK1.

## 7. Small choices closed

- SC1 plan inserts in Russian, the rest English.
- SC2 kind values listed in C4-9; new kinds are rows (AR-1).
- SC3 words files per run under `<work_root>/collect/words/`, not record rows: the collect is not a story.
- SC4 one `pack` subcommand; no `--extra`.

## 8. Trail

Read: dispatch d-2119; `CLAUDE.md`, `.claude/agents/designer.md`, `.claude/agents/critic.md` (readers lines); owner words W-230..W-239 (Read of the yaml, main checkout); topic file, sections 5-7 and the last; plan 1в whole, plan 2 row В27, "Решила сама" v1.6 bullet; frame spec sections 1, 2a-2g; part 3 C3-3 keys, C3-5, C3-6; part 3b C4-3, C4-5, C4-6, C4-7; part 4-2 A17; part 5 stage-2 look; part 7 A27 amends; part 8 A28 (a)-(d), A29 amends and (a)-(b); part 10 A35 L15; `factory/RULES.md` whole; `forge/specs/reports/factory-design.md` success criteria; old `SKILL.md`, `collect_pack.py` (docstring, `pack`, `_verify`, `_write_mark`, `summary_lines`, arguments), `collect_stall.py` (signals), the three tables; `forge/tools/refs.py`, `words.py` `plan_key_ok` (key forms).
Searches: S1-S4 (part 1); `factory_finding|factory finding|FR-4\b` over plan, spec parts, `factory/` (part 2: 13 lines); `factory/skills|SKILL\.md|qa-collect|collect_pack|collector` over `forge/specs/2026*.md`: hits in the plan (row В27, positive control) and audit references in part 4-2, none in a card -- no card builds the collector; readers Grep (section 5).
Not measured (no shell): `words.py show`, `refs.py check`, the git base, byte size by command -- the Lead runs them.
