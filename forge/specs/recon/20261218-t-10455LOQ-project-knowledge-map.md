# Scout t-10455LOQ: project knowledge, design vs built (final message, verbatim)

Saved by the Lead, session 81af7cf6, 18.12.2026. Spot checks by the Lead: knowledge.go::personOnly text "which this version cannot record" (line read); ask.go has 0 case-insensitive hits of "knowledge" with 50 hits of "question" as the positive control; factory/data/stages.yaml has 0 hits of "onboard"; L-360JGZ state open.

RECON MAP: project knowledge (task t-10455LOQ, read-only, 18.12.2026). Facts only, no priorities.

## 1. Requirements (carrier in brackets)
R1 One store file `.light-factory/knowledge.yaml`, written by one tool [FACTORY.md §7 "Знания проекта", first bullet].
R2 Onboarding: look at the project; one message of at most 10 questions (other project rules, one access screen); the rest asked at first need; answers remembered [FACTORY.md §7 "Первое знакомство"; §15 table row "Вопросов в онбординге" (cites stages.yaml, row onboard); §16 item 9; owner-words W-393JGZ, W-494PKP (card C4-12 agreed 10.12), W-313 (standard onboarding question on other rules), W-304 (old 6-question start set as starting point), W-504PKP (ask mode per NFR type at onboarding), W-520PKP (show areas found at onboarding).]
R3 Free request: planner gets knowledge index, names rows; rights rows always; pointer to knowledge.md; new facts saved with area, no duplicates [FACTORY.md §7 "Знания в свободном запросе"; free-stages plan §1 table, §4, §5 item 7].
R4 Precedence: person's answer > found project practice > factory default [FACTORY.md §7 "Старшинство"].
R5 Project practice is a link, re-read each use; ask only where practice contradicts testing logic [FACTORY.md §7 "Практика проекта принимается"].
R6 Foreign text is data; keys like "where may I write" change only by the person's own answer [FACTORY.md §7 "Чужой текст"].
R7 Every stage knows how to read/add knowledge, through the tool [FACTORY.md §7 "Что исполнитель знает"; W-407JGZ; W-582PGG].
R8 Agent records new person instructions itself via the tool; no road per answer [FACTORY.md §7 "Ваши новые указания"; W-405JGZ].
R9 Areas: a key or fact may be bound to an area named in the project's own words; history reads common + own area; area values active only after the person confirms the understanding [FACTORY.md §7 "Области проекта"; W-520PKP; L-420PKP].
R10 Stale marking; found practice cannot displace a person's answer [FACTORY.md §7 "Устаревшее"; L-418PKP].
R11 Repository documents stay English until the person says otherwise; onboarding does not ask [FACTORY.md §7 "Язык документов"; W-453JGZ; W-381].
R12 raise_permission: default false, asked at first need, option (a) [owner-words W-24 and W-127, both open; plan V13].
R13 Free request gates: T4 needs text and source per row [free-stages plan §1 table, §2 gates].

## 2. Status (BUILT / PARTLY / NOT BUILT)
R1 BUILT. factory/tools/knowledge/knowledge.go::const file ("knowledge.yaml"), ::save, ::read; cli: factory/tools/knowledge/cli.go::Run, ::runAdd, ::runSet, ::runStale, ::runGet.
R2 NOT BUILT. Positive-control grep (?i)onboard|онбординг over factory/ (non-test) hits only: data/assignments.yaml (performer row, stage "onboard", no question number), data/craft-pages.yaml (reason "onboarding: card C4-12"), craft/questions-to-person.md, tools/record/fields.go::about (closed tag list). No onboarding code, no "10 questions" cap anywhere in factory/ (grep of "ten questions|at most ten|десять вопрос" over the repo finds only docs). data/stages.yaml has no onboard row, contrary to FACTORY §15. Card C4-12 is agreed (owner W-494PKP), work-list L-169JGZ state done; the build record is L-360JGZ (open).
R3 PARTLY. Read side: tools/free/brief.go::knowledge (knowledge.Index, Context, Selected); tools/free/record.go (knowledge.md copy via knowledge.Rows); tools/free/gates.go::droppedKnowledge; tools/free/run.go (T1 knowledge ids). Write side: tools/free/save.go::knowledge, ::writeFact, ::factReason (text, source, area check, dedupe). Missing: no path to create an area (save.go::factReason refuses an area not already live: "areas are made at onboarding with the person", and onboarding is absent); rights rows exist only if a person writer exists (see R4).
R4 NOT BUILT (writer). tools/knowledge/knowledge.go::sessionObservation and ::validateNew accept only by=session with a source not starting "answer:"; ::personOnly message "is set only by the person's authenticated answer, which this version cannot record" is returned by cli.go::runSet for person keys. 15 rows in data/knowledge-keys.yaml have source_must_be person: ticket_prefix, access_scope, access_denials, verified_targets, work_root, repositories, docs_place, evidence_place, hook_registration, raise_permission, who_answers, doc_language, secret_patterns, caps, mock_base. Result: answers given by the person are not remembered in knowledge.
R5 NOT BUILT as far as located. knowledge.go Entry has a Link field (cli `add --link`, stores bytes as a file); no code found that re-reads a project document at each use. Not verified in depth.
R6 PARTLY. knowledge.go::dataFence exists; "only the person changes such keys" cannot be enforced while R4 is absent.
R7 PARTLY. free brief slot knowledge (brief.go::knowledge, brief.go lines building f.out["knowledge"] and knowledge_field for part_knowledge_field). Per-stage "how to read/add" line not verified outside the free request.
R8 PARTLY. session writers exist (cli runAdd/runSet; save.go::writeFact with source "found:<source>"). The person-instruction path is absent (R4).
R9 PARTLY. knowledge.go::Areas, cli.go --area flag, knowledge_test.go::TestScopedValues. Missing: onboarding shows and confirms areas; confirmation gate for area values not located.
R10 PARTLY. knowledge.go::stale, ::validateHistory ("stale" kind), cli.go::runStale; knowledge.go::canSupersede exists (rule body not read). L-418PKP (open): no command to retire an entry without a successor; supersede rights between found and person entries unstated.
R11 PARTLY. data/knowledge-keys.yaml doc_language default "en", source person, readers free and ask. Default is always in force because no person writer exists.
R12 PARTLY. raise_permission row exists (default false, readers free, run_stage); no writer (R4). Owner option (a) open in W-24/W-127.
R13 BUILT in part: gates.go::knowledgeRowProblems checks text and source and area-not-empty; free/save.go writes only rows that pass factReason.

## 3. Open work-list records on project knowledge (state from the `state` field of forge/worklist.yaml, read by id)
- L-13 open: factory knowledge store per W-228 (topic ledgers, typed pointers; "no vector base").
- L-150 open: one fields_present reading for needs; X7 inline needs about knowledge join it.
- L-207JGZ open (idea): automation.selection knowledge key, not built.
- L-228JGZ open (milestone phase-5 "Фаза 5 · Знания ...").
- L-326JGZ open (build): save knowledge about the tested project.
- L-360JGZ open (build): run onboarding and reuse answers at the next launch (the main unbuilt item of R2/R4).
- L-409PKP open (idea): NFR goal document; one onboarding question for all types, depth per type.
- L-418PKP open (bug-factory): C3-6 has no retire without successor; supersede rights between found and person entries unstated.
- L-420PKP open (idea): areas on entries, keys, environments; onboarding shows areas.
- L-422PKP open (idea): P32 (W-521PKP): factory supplies blocks, project knowledge included, to any path.
- L-426PKP open (measure): comparison runs with the same knowledge.
- L-428PKP open (measure): arm free+pages+knowledge.
- L-432ROH open (build): A47 free assignment; agent checks project knowledge.
- L-434ROH open (build): retain durable knowledge (R7-R9 of L-427PKP).
- L-450PGG open (task): knowledge refuses secret_patterns from the agent; no person-only writer in piece 2.
- L-451PGG open (question): Lead's rulings pending owner word, incl. a corrupt knowledge file (d1).
- L-456PGG open (task): stand.lease_place is person-only but knowledge-keys.yaml has one source per row.
- L-460PGG open (task): record/fields.go::about holds the closed tag set knowledge, plan, onboard in code.
- L-461PGG open (task): one confined root-file reader, used by knowledge.
- L-474LOQ open (task): free stages hand every agent all knowledge; areas should bind.
- L-476LOQ open (task): free-stages gaps: rights rows can never reach a real store (person-row writer owed).
Owner words still open (state field not read for each): W-5 and W-108 (their open text says "not carded", now stale against L-169JGZ), W-24 and W-127 (raise_permission), W-228, W-304, W-310, W-311, W-313, W-317, W-318 (adoption amendment L-113, state not read).
Closed on knowledge, for contrast: L-169JGZ, L-405PKP, L-413PKP, L-417PKP, L-421PKP, L-429PKP, L-454PGG, L-114 (see §5).

## 4. Free request: knowledge use today
- Reads: planner gets the index; executor, checkers and final stage get the named rows plus the knowledge.md pointer (brief.go::knowledge). Agent-led path: owner word W-521PKP and L-473LOQ say knowledge is not given there (not verified in code).
- Writes: after free_final, save.go::writeFact calls knowledge.Add with by=session, source "found:<executor source>", applies all, scope project. Work route: work.json learned rows (save.go lines reading "learned"; plan §5 item 7 marks this unmeasured).
- Person answers: ask.go writes questions/<n>.json and questions/<n>.answer.md in the record folder (ask.go::ask, ::writeQuestion, ::questionsOf, ::saidQuestion). Positive control: same -i grep for knowledge in ask.go returns no knowledge call. Answers are not remembered across requests.
- No onboarding writes new knowledge; no code writes a person's answer as knowledge.

## 5. Contradictions
C1 FACTORY.md §7 bullets "Ваши новые указания агент записывает сам" and "Старшинство: ответ человека" vs knowledge.go::personOnly and cli.go::runSet refusing every person-source key (data/knowledge-keys.yaml, 15 rows).
C2 FACTORY.md §15 table ("Вопросов в онбординге ... stages.yaml, строка onboard") vs data/stages.yaml (no onboard row) and data/assignments.yaml (onboard row, no number).
C3 save.go::factReason ("areas are made at onboarding with the person") vs no onboarding code; FACTORY §7 "Новое знание из запроса сохраняется с областью" then cannot be met for a new area.
C4 worklist L-114 state "done" vs owner-words W-316, W-318, W-322 open notes ("not amended yet (L-114)", "waits for the forge memory"). Not verified which is current.
C5 owner-words W-5/W-108 open text "onboarding is phase 5, not carded" vs W-393JGZ, W-494PKP and worklist L-169JGZ (done): card now agreed.
C6 owner-words W-548ROH (12.12: keep only lasting knowledge, not per feature, phase or story) vs save.go::writeFact, which writes each found fact per request. Tension, not checked further.
C7 free-stages plan §3/§10 plans a key launch_tool_config in knowledge-keys.yaml; the key is absent from the file (grep). Planned, not built.

## Not done
- Did not read the full free-stages plan, brief.go, knowledge.go::canSupersede and ::Areas bodies, or spec part3b (C3-6/C4-12 card text): used grep excerpts and section headers.
- Did not check runtime behaviour, only code and data.
- Did not read measure/free-path/*/key.yaml, seeds or answers (non-goal).
- Checker knowledge in the current build (W-602LOQ) not verified beyond brief.go's knowledge_field branch.
- L-113 and other open owner-word states not read.

## Trail
Grep (?i)knowledge|onboard|KN-|знани|онбординг|область|area over forge/FACTORY.md, forge/owner-words.yaml, forge/worklist.yaml, forge/specs/20261216-free-stages-plan.md, factory/ (files_with_matches). Grep multiline "id": "[^"]+"[^\n]{0,400}?(?i:знани|knowledge|онбординг|onboard|область|\barea) over owner-words.yaml. Read owner-words.yaml lines 6, 101, 197, 210, 300-329, 346, 365, 388, 392, 411, 422-430, 482-483, 530, 538-558, 589, 628-664. Read FACTORY.md 255-276, 316-323, 400-408. Read factory/data/knowledge-keys.yaml; factory/data/assignments.yaml 25-49. Grep ^func over factory/tools/knowledge (names). Read knowledge.go 120-124, 139-211, 306-335, 577-589; cli.go 223-250; free/save.go 152-203. Grep (?i)onboard|onboarding over factory/ non-test (positive control: hits in assignments.yaml). Grep (?i)knowledge over factory/tools/free non-test; Grep knowledge.(Add|Areas|...) callers. Grep (?i)onboard|knowledge over factory/data/stages.yaml. Grep (?i)learned in factory/tools/free. Grep "id": "L-..." and "state" over forge/worklist.yaml (persisted output file), and multiline id/kind/topic/text previews for the listed ids. Grep launch_tool_config over knowledge-keys.yaml and free-stages plan. Grep ten questions|at most ten|десять вопрос|C4-12|C3-6 over repository (files).
