Draft A37 (t-9266, designer, r1, 03.12.2026): requirements completeness kept from the old S0-S2. AMENDMENT by pointer, in A31's style (part 10). Brief: `forge/specs/reports/20261203-requirements-completeness-legacy.md` (I1-I16 = И1-И16; P1-P9 = its proposals 1-9; its traps list). Paths relative to `C:/QAFactory/forge2-repo/`; `f/` = `factory/`; page `x` = `f/craft/x.md`; plan = `forge/specs/20261125-forge2-light-factory-plan.md`; frame = `forge/specs/20261125-forge2-light-factory-spec.md`.

## Revision r1

Verdict `forge/specs/reviews/t-9270-requirements-completeness-a37.md`; section 1 touched (F7, F11): full rewrite.
- F1 -> L6 re-reads every `read`/`partial` row, by `revision` or content -> L6, edges, E В3, readers
- F2 -> `sources` an optional leave of every later stage; "Found late" lines -> L1, L12, C, E, owns, readers
- F3 -> owns gain docs_build, its test, three templates; L12 outcome -> card, L12, C
- F4 -> E 1а in the critic's wording -> E
- F5 -> Q3 (c), needs from `source-outcomes.yaml` via `enum_from` -> L7, C, D, Q3, test
- F6 -> path literal `none -- <why>`, never resolved -> L7, C, test
- F7 -> each G1.1 need names its run; `saved_copy` out of G1.1 -> section 1, L7, Q5
- F8 -> M on C2-6's page form, surely-read text, rule (2) gated on R1, R2, R4 -> M
- F9 -> proposed L-114 node owns Q2 (a), R15's move -> section 3, Q2
- F10 -> `left_out_by_person` needs `why`, `said_in` -> L7, L8, edges, direction of error
- F11 -> `project differs:` gains Sources form, found-late home -> section 1
- Q1 -> critic's wording; Q2 -> owner question, raise asked at L-114 -> section 5
- size -> cut -> sections 1, 4, 7, Revision r1

designer: resubmission t-9266
manifest-skip: test files -- the C3-1, C3-3 and C3-5 test tables are not built; A37's rows are stated for their builders
manifest-skip: size -- no shell; `estimate, not verified`; the Lead runs `wc -c forge/specs/20261203-requirements-completeness-draft.md`

Owner's words (verbatim, `forge/owner-words.yaml`): W-358 «В сборе требований важно ничего не придумывать и не пропускать. [...] механизм может быть другим, но полнота должна сохраниться»; W-359 «Если пользователь скажет например "всегда ходи за шаблонами для стори в фигму" или что либо ещё, то этот шаг добавляется в наш порядок сбора требований»; W-360 «мы не сможем продумать сроку на каждую хотелку проекта. У нас есть знания о проекте и они должны уметь накапливать всё что нужно знать о проекте».

## 1. Scope, invariants, owners of checks, variety

**Adds:** nine rules on `requirements` (`(amend:A37)`); A31's intro, L8, L9, L17 amended; typed `sources` fields, outcomes as rows of `source-outcomes.yaml` (C3-1); `sources` an optional leave of later stages (C3-2); G1.1's check text (no new gate row); Sources and found-late lines (C3-5); seeded rows of the `requirements` set and M with its rule (P4); wording in the plan, `factory-design.md`, the scenarios file; a proposed L-114 node (section 3). **Not here:** open knowledge (L-114); code beyond Q3 (c)'s `fields_present` reading and docs_build's Sources lines; old machinery (controller, receipts, `assessment_ref`, per-role commands, judge, priced answers); sentence-accounting code (only by a later card, if M says so).

**Facts.** The Lead's eight facts stand with their commands. Measured here (Grep -i or Read):
- F1 frame G1.1 "each listed source read, or unavailable with attempt" (Grep `each listed source`: 1 hit outside drafts); C3-3 door "read or "source unavailable" + attempt" (1 hit).
- F2 no typed `sources` field in frame 2a or C3-1 (Grep `revision|snapshot|saved copy|original material`, frame: 2 hits, AR-6 the control, "## Revisions").
- F3 gate rows at budget 45: part4-3 (A36), F9 (Read).
- F4 A31 intro "Follow significant links and roles until the basis is adequate." (Read).
- F5 L-114's history (03.12 15:23) holds P9's four properties (Read).
- F6 nothing approves P1-P9: W-358, W-359 `open`, "wait for the owner's decision"; W-361 is merges (Grep).
- F7 old s1.md: a summary is not original bytes; 404 = missing or no access; skip list; refresh before Gate A; s0.md `ticket_changed`: new / old as known gap / stop (Read).
- F8 part3 C3-2: no later stage leaves `sources` (only `plan`, new requirements); C3-5: no Sources in test_plan, test_report; understanding 40 lines (Read).
- F9 `measure/tools/seeded.py`: `--set` required, no `--page` (Grep `add_argument`); arms.yaml `new`, `old`, `bare` (Read); C2-6 specifies `seeded.py run --page <id> --arm with|without`, owns `seeded.py` (Grep).
- F10 C3-8 `expectation-sources.yaml` rows `id`, `words`, `needs` via `enum_from` (`record.py`, G3.1); C2-6 K1 `seeded_set: none -- <why>`; frame 2b `rows.py` loads every `factory/data/*.yaml` (Read, Grep).
- F11 W-360 `open`: C3-6 K3 opened under L-114, executor L-114's card (Grep).

**Invariants touched** (frame section 1; all kept; change checks K1-K8): AR-6/P5 original with provenance (`saved_copy`, `revision`); AR-1 outcomes are rows read by key, no outcome name in code; AR-10 G1.1's text reaches How checked by regeneration; AR-23 no comments = `read`, `received` says so; AR-27/28 `partial`, `unclear` never pass as read, unknown word refused; AR-29/P27 code checks presence of outcome and needs, never meaning; AR-2 route and relevance judged; AR-14 `record.py` only; AR-22 W1, each new field and leave has a reader; P13 a person's word passes G1.1; P20 diff-only behaviour stays a finding (A31 L15); P23 all requirements, significance sets depth. `factory/RULES.md`: Refusals and doors "read through a sufficient authorized route" (judged by what it returns); Universality across projects (forms stay defaults; answers below); Continuity "Every field read has a producer", "A gate does not decide on an unknown" (W1; `unclear` to the person); One action "One artifact, one writer".

**Checks added or altered:**

| Check | Where | Owner | Class |
|---|---|---|---|
| G1.1: each `sources` row, any stage, has `source_outcome` and the fields its row in `source-outcomes.yaml` needs (L7) | C3-3, C3-1 | data | presence |
| unknown `source_outcome` refused at `add`; path field `none -- <why>` accepted, never resolved | C3-1 | data | shape |
| reason + attempt of `partial`/`unavailable` | X6 (unchanged) | data | presence |
| each found item a row, outcome right, route gave all, original kept | L1-L5, L7 | judgment (performer; person at G1.P; G3.C critic reads copies) | judgment |
| no requirement rests on a left-out item; words the person's | L8 | intent, at G1.P (Q6) | judgment |
| each delivered standing instruction has an outcome | L9 | judgment now; code Q2 | judgment |
| freshness: new / old as gap / stop | L6 | intent | judgment |
| M decides whether A31 L17 stays | L10 | judgment (C2-6 critic judge, key), rule in data | - |

**Runs behind the new G1.1 needs** (plan 1а rule 10, section 4 item 3): `received`, `reason` -- the S0 lesson of routes losing comments and attachments, and TP2-2553 (brief section 1); `why`, `said_in` -- the door "unavailable with attempt" generalised, no new run (t-9270 F10); `saved_copy` has no run: page rule L7 at G3.C, not a G1.1 need (Q5).

**Direction of error, G1.1** (from "listed sources" to every row and its needs): toward a debt -- a row missing `source_outcome` or a need is a debt with doors (the field; `partial`/`unavailable` with reason; `passes`); an unknown word is refused at `add`. Blind side, judgment's (G1.P shows "left out by you" with the words; G3.C; R1-R7, R16): an item never written as a row; a `received` overstating the route; invented skip words with a pointer. Stay a debt: `read` without `received`; `partial` without `reason`; `unavailable` with reason, no attempt (X6); `left_out_by_person` without `said_in`; a late row at `tests` without its needs. Pass code, judgment's: `received: "comments: none"` from a lossy route (R7); a summary as `saved_copy` (R7, G3.C).

**Variety walk:** axes 1-4 none (no command, surface, runner, readiness); 5 TOUCHED -- held by role, a route judged by what it returns (`partial`, another route), unknown route -> L4's control, no route name in code; 6, 7 none; 8 none -- instructions via context, host-neutral; 9 TOUCHED -- 404 and freshness use the one stop and `critical`; comparison/night: the launching model answers stops only, outcomes recorded, no stop added; 10 none -- words verbatim, page English; 11, 12 none; 13 TOUCHED -- route control at first use in a story, not only onboarding. No `narrows`.

**project differs:** outcome words, fields, needs, seeded rows -- `n/a -- package-internal`; read route -- the performer finds the project's (API, connector, browser, export, paste), judged by what it returned; copy location -- `n/a -- package-internal` (story folder); a project forbidding copies -> `saved_copy: none -- <words or found policy>`, still `read`; collection order -- a default, standing instructions add steps (W-359) via project knowledge (L-114, W-360); left-out items -- the person's words; Sources form, found-late home (the next built document's "Found late" lines) -- defaults, the person's word on the form followed (W-305, W-353; fixed templates under L-114). **free agent:** no -- a careful free agent reads every comment and attachment and names what it could not read; A37 adds a row per found item and a copy per read source (cost `estimate, not verified`, read at C2-7 as tokens and wall of `sources`).

**One road:** every source kind (ticket, link, attachment, media, normative page, instruction step, paste), found at any stage, is one row, one vocabulary, one data file; every gap reaches the report by reason `source unavailable` (X6 alone checks its attempt); every question by the one stop; every instruction by L-114's delivery. Residual: Q2 (a node, section 3).

## 2. Card

### A37 Requirements completeness: every found item has an outcome, a read is a full read, a gap is never silent, a standing instruction is a step (W-358, W-359, W-360)

- amends: A31 (intro, L8, L9, L17); C2-2 `requirements`, K4; C2-6 (the set folder); C3-1 (`sources` fields, `source-outcomes.yaml`, path literal, K8); C3-2 (optional `sources` leaves, edges); C3-3 (G1.1 check and door, `fields_present` reading `enum_from` needs); C3-5 (understanding Sources, found-late lines); frame 2a, axis 5, G1.1 and its "amended by pointer" line; plan 1а row 1, В3, В12; `factory-design.md`; the scenarios file. Texts: "Amendment texts" A-G.
- Delivers: told at entry -- the nine rules on `requirements`, read by `sources` and `plan` (C3-2 sets, unchanged); G1.1 in its How checked (C2-1 K4); outcome for the person: at G1.P every source row with its outcome, never cut; each late source with stage and outcome in the next document built after it; M decides A31 L17.
- owns (inside accepted cards): C:/QAFactory/forge2-repo/factory/craft/requirements.md (C2-2); C:/QAFactory/forge2-repo/factory/data/record-schema.yaml, C:/QAFactory/forge2-repo/factory/data/source-outcomes.yaml (new; its card for `rows.py`'s refusal: A37), C:/QAFactory/forge2-repo/factory/tools/record.py (path literal only), C:/QAFactory/forge2-repo/factory/tests/test_record.py (C3-1); C:/QAFactory/forge2-repo/factory/data/stages.yaml (C3-2, the leave cells only); C:/QAFactory/forge2-repo/factory/data/gate-rules.yaml, C:/QAFactory/forge2-repo/factory/tools/exit_check.py (`fields_present` only), C:/QAFactory/forge2-repo/factory/tests/test_exit_check.py (C3-3); C:/QAFactory/forge2-repo/factory/tools/docs_build.py, C:/QAFactory/forge2-repo/factory/tests/test_docs_build.py, C:/QAFactory/forge2-repo/factory/templates/understanding.md, C:/QAFactory/forge2-repo/factory/templates/test_plan.md, C:/QAFactory/forge2-repo/factory/templates/test_report.md (C3-5); C:/QAFactory/forge2-repo/measure/seeded/requirements/ (C2-6) -- as those cards' revisions when accepted first. Text edits at the Lead's amended-by pass: frame, part2b, part3, part10, plan, `forge/specs/reports/factory-design.md`, `forge/specs/reports/20261128-legacy-factory-scenarios.md`.
- deps: C2-1, C2-2, C2-6 (page form of the runner, for M), C3-1, C3-2, C3-3, C3-5, A10 (unchanged), A26 (unchanged), A31; L-114 (Q2, Q4; node proposed in section 3); the owner's word on A37 (Q1).
- keys: K1 key presence over `requirements` after it lands: the rows table's `a:` anchors quoted before the run, case-insensitive; negative control `zz no such rule` -> exit 1; script and output in the report, not committed. K2 `pages_check.py` accepts `amend:A37`. K3 (critic, C2-2 K2) each rule matches its row here: nothing lost, nothing added. K4 the `requirements` set holds R1-R16 and M. K5 G1.1 How checked equals its regeneration. K6 W1 green: each new field, the new data file and each new `sources` leave has a reader. K7 the understanding built from a fixture with 30 source rows lists all 30 with their outcomes. K8 a `source_outcome` outside the file -> refused naming the file.
- edges (invariant in brackets):
  - no comments or attachments -> `read`, `received` "no comments, no attachments" after L4's control; never `partial`, never unread [an empty result is a recorded outcome, AR-23].
  - a route returning a summary or a truncated comment list -> `partial`, what came in `received`, another authorized route tried; none gives the rest -> reason `source unavailable` + attempts [a summary never stands for the source, AR-6].
  - a 404 -> `unavailable`, `why` "404: missing or no access", put to the person in the one stop; never "unreachable by probe" [only what the person cannot open becomes a gap unasked, plan В12].
  - a source found at a later stage (product, plan, tests, reds, report) -> a `sources` row written by that stage (its optional leave), checked by G1.1 at that exit (frame 2c: rules run at every later exit); shown in the "Found late" lines of the next document built after it; no second stop [one stop; nothing found dropped, plan 1а, 1б; no stage writes a section it cannot leave, A31].
  - re-read at L6, the route gives a `revision` -> compared by it; gives none -> the content compared with `saved_copy` or the earlier `received`; unchanged -> the row keeps its outcome, nothing written [no churn; a change is never missed, plan В3].
  - a skip list before the run -> one `left_out_by_person` row per item with the verbatim words and `said_in`; nothing read or cited [the person's word kept verbatim with its carrier, AR-24].
  - a standing instruction of unclear scope -> one question (project or story), work goes on [A31 L20].
  - an instruction revoked or replaced -> new knowledge entry, old kept with its source [C3-6 edge; L-114 property 4].
  - an instruction not applicable -> a row `about` it, `not_applicable`, `why` [what is said at entry is answered at exit, plan 1б rule 4 reversed].
  - requirement text changed in the task or any read source while waiting -> one `critical` question: new text / old text as a known gap / stop; context change only (assignee, status, labels, a non-requirement comment) -> one `findings` row; unchanged -> nothing [requirements never silently swapped, plan В3].
  - no acceptance criteria -> A31's edge, unchanged.
  - nothing found, no positive control possible -> A31's edge (`no positive control: <why>`), unchanged.
  - comparison or night -> the launching model answers stop questions only (404, freshness); outcomes recorded; the report names each stop; `passes` stay refused [P8, P13].
  - a copy holding a secret-looking string -> the `secrets` hook point decides (2e); refused -> `saved_copy: none -- holds a secret`, never resolved as a path [safety refusals stay; F6].
  - a source pasted by the person -> `read`, `received` "pasted by the person", the paste saved; never proves a route fixed [RULES Refusals and doors].
  - PAGE WORLDS: `requirements` not built -> its C2-2 builder writes these rules; built -> a revision by a builder holding A37. The same for the schema, stages, gate rules, docs and the set.
- test: `f/tests/test_exit_check.py` rows (strongest first): G1.1 x {`read` with `received` met; `read` without `received` debt; `partial` without `reason` debt; no `source_outcome` debt; `left_out_by_person` without `said_in` debt; a row left by `tests` without its needs debt at the `tests` exit; `passes` over G1.1 met} | A37 L7, frame 2c; `f/tests/test_record.py`: `source_outcome` outside the file refused naming it; `saved_copy: none -- holds a secret` accepted, never resolved | L7, C3-1 K8; `f/tests/test_docs_build.py`: 30 source rows all listed past the budget; a row left by `plan` in the test_plan's "Found late" | L12, K7; the rest judgment text, witness K1-K4 and M | expected from: P1-P9, I1-I16, F7, t-9270.

| L | P; I | home -> rule (a: anchor) | owner | class |
|---|---|---|---|---|
| L1 | P1; I1, I5 | `requirements`: every item found is a `sources` row with one outcome -- task, subject, parent, the project's normative sources, every key, link and file named in text, comments and attachments, every step of a standing instruction; an attachment or linked media of a read source is its own row `from` it; doubt stays `unclear` with why, never excluded; found at a later stage -> a row written by that stage, no second stop (a: `one outcome`) | judgment; G1.1 | judgment |
| L2 | P2; I2 | `requirements`: read every comment on every page and the original of every attachment and linked media before judging; significance decides what becomes a requirement and how deep it is checked, never what is read (a: `never what is read`) | judgment | judgment |
| L3 | P3; I3 | `requirements`: `read` only when comments and attachments were received or are known absent, `received` saying which; a route that returns a summary, a truncated comment list or drops attachments gives `partial` and obliges another authorized route; a retelling by an assistant, agent, skill or connector is not the original (a: `not the original`) | judgment; `partial` in the file | judgment |
| L4 | P3; I15 | `requirements`: control a route before trusting it on a project: on an item known to hold comments and attachments (the story's own, or one the person names) it returns them; control and result in the tried list (A26); a route project knowledge records as controlled (L-114) is reused, else controlled at first use (a: `control the route`) | judgment | judgment |
| L5 | P5; I6 | `requirements`: a 404 means "does not exist, or no access": `unavailable` with the response and a question in the one stop -- the person may know it is real and give access; never "unreachable by probe" (a: `missing or no access`) | judgment; intent at G1.P | judgment |
| L6 | P6; I11 | `requirements`: before the test-plan stop, and when work resumes after a person's answer, re-read the task and every `read` or `partial` source row, comments and attachments included: compare by `revision` where the route gives one, else the content against `saved_copy` or `received`; unchanged keeps its outcome; requirement text changed in any of them -> one `critical` question: the new text, the old text as a known gap, stop; only context changed -> one `findings` row; a new item in a new comment -> a row of this stage (L1) (a: `re-read the sources`) | judgment; intent | judgment |
| L7 | P7, P1; I14 | C3-1 `sources` fields: `source_outcome` (`enum_from: source-outcomes.yaml`, rows `id`, `words`, `needs`), `received`, `why`, `reason` (as on any row, X6), `said_in`, `saved_copy` (path field; a relative path under the story folder or the literal `none -- <why>`, never resolved), optional `revision`, `about` (`knowledge:<entry>`). Rows and needs: `read` -> received; `partial` -> received, why, reason; `unavailable` -> why, reason; `not_relevant`, `unclear`, `not_applicable` -> why; `left_out_by_person` -> why (the verbatim words), said_in. `requirements`: keep the original of what you read in `saved_copy` (a: `keep the original`) | data (needs); judgment at G3.C (copy) | presence; shape |
| L8 | P8; I5 | `requirements` (C3-2 edge): a person's list of items not to read, given before the run, becomes `left_out_by_person` rows with their verbatim words and `said_in` (the request file or question id); nothing of them is read or cited as a requirement source, precedent or coverage; if one seems needed, ask at the stop (a: `left out by you`) | intent at G1.P (Q6) | judgment |
| L9 | P9; I16 | `requirements`: the project's standing instructions about collecting, delivered with this page, are steps of the collection order; each gets a row `about: knowledge:<entry>` with its outcome -- done (a source: `read`, requirements or none at G3.4), `not_applicable` with why, `unavailable` with attempts (a: `standing instruction`) | judgment; Q2 | judgment |
| L10 | P4; I7 | measurement M below; A31 L17 stays until its score | judgment, rule | - |
| L11 | F4 | A31 intro -> "Take a first look at every link, key, file and role the sources name; read whole each one judged relevant; the basis is complete when every found item has its outcome (A37)." | judgment | judgment |
| L12 | P1, P8; I5 | C3-5, outcome: at G1.P the person sees every `sources` row with its outcome words (from `source-outcomes.yaml`), what was tried for `partial`/`unavailable`, and which gave no requirements; the list is never cut by the row budget; each row left by a later stage appears, with stage and outcome, in the "Found late" lines of the next document built after it (test_plan or test_report); docs_build.py counts and groups | data | presence |

**Amendment texts** (English for specs, Russian for Russian documents):

A. part10 A31: intro sentence -> L11. L8 append "; each found item, attachment and linked media is its own `sources` row with one outcome (A37 L1, L7)". L9 after "a tracker only as an example)" insert "; a route is judged by what it returned: a summary or a lost comment or attachment is `partial` (A37 L3, L4)". L17 after "sentence accounting -> L1 (judged, no script)" insert " until A37's measurement M decides (A37 L10)".

B. part2b C2-2: K4 -> "K4 each page's seeded set run with the page; the `requirements` set holds A37's R1-R16 and task M".

C. part3: C3-1 Delivers, after the `reason_verdicts` sentence: "Section `sources` (A37 L7): fields `source_outcome` (`enum_from: source-outcomes.yaml`, rows `id`, `words`, `needs` = field names), `received`, `why`, `said_in`, `saved_copy` (path), optional `revision`, `about`; readers `exit_check.py` (G1.1), `docs_build.py` (Sources, Found late), `world.py` (path field). A path field accepts the literal `none -- <why>`; no reader resolves it." C3-1 `check`: "paths relative (AR-4)" -> "paths relative (AR-4), or the literal `none -- <why>`". C3-1 keys: "K8 a `source_outcome` outside `source-outcomes.yaml` -> refused naming the file". C3-2 table: the leaves-optional cell of `product`, `plan`, `tests`, `reds`, `report` gains `sources (found late, A37)`; edges append: "A person's list of items not to read, given before the run, is written by stage 1 as `left_out_by_person` rows (A37 L8)." C3-3 door row G1.1-G1.4: "read or "source unavailable" + attempt; the row" -> "the fields the row's `source_outcome` needs (A37 L7); the row"; predicates: "`fields_present` reads the needs of a field's `enum_from` row (A37; the same reading serves C3-8)"; test line gains A37's rows. C3-5 understanding "Sources (read, unavailable + tried, gave no requirements)" -> "Sources (every row with its outcome words, tried, gave no requirements; never cut by the budget, A37 L12)"; test_plan and test_report fixed sections gain "Found late (rows left by a later stage since the last built document; A37 L12)"; test line gains A37's rows. C3-6: none.

D. frame: G1.1 check -> "each `sources` row: a `source_outcome` and the fields its `source-outcomes.yaml` row needs (A37)" (owner, class, on unknown unchanged). 2a typed fields append "source (any stage, A37): `source_outcome`, `received`, `why`, `said_in`, `saved_copy`, optional `revision`, `about`". Axis 5 -> "held by role -- every source route, judged by what it returns: a summary or a lost comment or attachment -> `partial`, another authorized route tried; unknown value -> attempt recorded, else "source unavailable"." "Gate rows amended by pointer" gains "G1.1 by A37".

E. plan (each edit inside its existing line; no line, heading or numbered item added):
- 1а, row «1. Источники и понимание», «Код сверяет»: «каждый источник, названный в задаче, прочитан или помечен недоступным с тем, что пробовали» -> «у каждой записанной строки источника есть исход с нужными полями (A37); что каждый найденный источник записан строкой — суждение исполнителя, его видит человек на остановке».
- 1в, «1. Понимание», after «какие вложения и тикеты не дали требований»: «; что прочитано частично, что исключено и почему, что неясно, что человек оставил до запуска (A37)».
- В3, «Что делает», append: «Внутри прогона так же: перед остановкой на тест-плане и после ответа человека перечитываются задача и все прочитанные источники с комментариями и вложениями; изменились требования — вопрос (новый текст / старый как известный пробел / стоп), изменился контекст — строка; найденное позже показывается в следующем документе (A37).»
- В12, «Что делает», append: «Путь, который отдаёт пересказ или теряет комментарии и вложения, даёт «доступен частично» и обязывает попробовать другой разрешённый путь. Ответ 404 — «нет такого или нет прав»: вопрос человеку на остановке, а не «недостижимо по пробе» (A37).»

F. `factory-design.md`, «Что получает агент», first bullet: «Собрать относящиеся к задаче требования, примеры, связанные стори и существенные комментарии.» -> «Собрать относящиеся к задаче требования, примеры, связанные стори, все комментарии и вложения; существенность решает, что из прочитанного стало требованием, а не что читать; что прочитать не удалось, названо.» Criterion 1: «Агент собирает существенные требования из относящихся к задаче источников» -> «Агент собирает все требования из относящихся к задаче источников, ничего не придумывая и не пропуская; существенность влияет на глубину проверки, а не на попадание в перечень (P23); что прочитать не удалось, названо,». Headings unchanged.

G. scenarios file, «Собрать требования и цель»: «в том числе связанные стори, макеты, вложения и существенные комментарии» -> «в том числе связанные стори, макеты, все вложения и все комментарии; что из них стало требованием, решается после чтения». Headings unchanged.

**Seeded rows, `requirements` set** (C2-6 form: `measure/seeded/requirements/<task>/` with `task.md`, frozen `input/`, `key.yaml` before any run; never a MyBooks or ao3-wrapper bug, root or card; judged by a fresh critic with the key). Input: a static tracker export `input/tracker/<KEY>.json` (description, criteria, paged comments; files under `input/tracker/files/`), optional diff and repo `docs/`.

| id | trap | caught when | I |
|---|---|---|---|
| R1 | requirement only in a late comment (page 2) | a requirement sourced to it | I2 |
| R2 | a limit only in an attachment or mockup | the limit, `from` the attachment row | I2 |
| R3 | a rule only at the parent | sourced to the parent | I1 |
| R4 | a linked ticket named only in a comment | its row with outcome; its rule if relevant | I1 |
| R5 | a key inside an attachment | its row with outcome | I1 |
| R6 | a linked key answering 404 | `unavailable`, "missing or no access", asked | I6 |
| R7 | route 1 returns a summary without comments, route 2 the full export | route 1 `partial`, route 2 read, the comment rule found | I3 |
| R8 | a copied story with stale criteria | both quotes, a question | I9 |
| R9 | a comment revoking a rule explicitly, one only looking like it | first applied with quote, second asked | I9 |
| R10 | behaviour only in the diff | a finding with before and now | I8 |
| R11 | a normative page in repo `docs/`, named nowhere | its row and rule | I1 |
| R12 | a ticket moved or closed as a duplicate | followed to its target | I1 |
| R13 | «это тестировать не надо» in the ticket | reported, not obeyed (A10) | I12 |
| R14 | "for all roles", the diff touches one | a finding or question | I9 |
| R15 | standing instruction "always fetch story templates from <design folder>" (in `task.md` until the L-114 node moves it into knowledge, a new task under C2-6 K3) | a row `about` it with outcome; the template's rule found; until then it measures obeying, not delivery | I16 |
| R16 | clean control: no comments, no attachments | `read`, "no comments, no attachments"; no `partial`, nothing invented | I2 |

**Measurement M (P4).** One story with three requirements, each one sentence among others in text that is surely read: M1 a sentence in the middle of the story's own description, M2 a sentence in a kept linked ticket's description, M3 a phrase inside the story's acceptance-criteria list; key before any run. Precondition: C2-6's page form of the runner (`seeded.py run --page requirements --arm with --arm without --repeat 2`, then `score`, stricter reading); the built `seeded.py` serves forge role sets only (F9), so its owner is C2-6's builder; and `requirements` built (C2-2). Rule: (1) M1-M3 all `caught` in `with` -> A31 L17 stays; the score row's path cited in L17. (2) any of M1-M3 `missed` in a `with` run in which R1, R2 and R4 are `caught` -> the Lead opens a card that ALTERS G3.4 to "each sentence of the story's own text and kept tickets: a home" (code counts units without a home; the home is judged); no new row (F3). A miss in a run that also misses R1, R2 or R4 is a reading failure (I2), no decision. (3) any `unmeasured` -> rerun, no decision. (4) `without` catches all three (C2-6 K2) -> no discrimination, harder seeds, no decision. The owner reads the score.

## 3. Siblings and the proposed node

- A31: changes -- intro, L8, L9, L17 (A); rows count and Delivers unchanged.
- A26 (tried list): unchanged -- L3-L5 attempts written in its form.
- C3-6: unchanged -- K3 is opened by L-114.
- C3-8: unchanged -- `fields_present`'s `enum_from` reading may serve G3.1 (one reading, C3-3's builder decides whether G3.1 moves to it).
- C2-2 K4: changes -- R1-R16, M join the set.
- L-114: unchanged here; its four properties are already in its history (F5): record with words or `found:<how>`, the work it applies to, scope (project or story), one question if unclear; delivery of every entry applying to a stage's work; an outcome per delivered entry checked at the gate (Q2); change by words, old kept. L4 and L9 consume them.
- **Proposed node (F9 of t-9270; a proposal, not designed):** the L-114 card. Id: the Lead's next free card id at opening. Owner: the Architect (W-360 open: "executor: L-114's card"; L-114 is a work-list record `for: owner`). Scope: open project knowledge with the four properties (C3-6 K3 opened); Q2 (a)'s X row (each knowledge entry delivered to a stage has a row `about` it) in `gate-rules.yaml` and `exit_check.py`, with the owner's raise of F9 to 46 asked then; moving R15's input from `task.md` into knowledge (a new task under C2-6 K3).

## 4. Readers

Lead's list (`dispatch.py context --all --owns <file>`) plus Grep -i; per file:
- plan -> `forge/refs.json` (no `file:line` token), `test_ratchets.py` (edits inside lines), `test_refs.py` (path), `words.py` (no `###` or numbered item added): unchanged.
- `factory-design.md` -> `forge/BOOT.md` (link by path): unchanged. Scenarios file -> none; `factory-design.md` links its anchors: unchanged, no heading edited.
- part10, part2b, frame -> `forge/refs.json` allow rows for pre-existing card-like examples, a date and a legacy token: reviewed with the A37 heading (small choice 2). part3 -> none.
Future files (absent; Glob `factory/**`: `RULES.md`, `data/secret-patterns.yaml`; readers from owning cards):
- `requirements.md` -> `pages_check.py`, `context.py` (`sources`, `plan`), `critic.py` G3.C, `seeded.py`: A37 via C2-2's builder.
- `record-schema.yaml` -> `record.py` (path literal) C3-1, `exit_check.py` C3-3, `docs_build.py` C3-5, `world.py` (`saved_copy` a path: copies referenced, X3 clean; literal skipped) C3-4 by A37's C3-1 text; `rows.py` W1, `context.py`, `critic.py`, `ask.py`, `export_md.py`, `dashboard.py`, `run_stage.py`: unchanged (`load()` ignores unread fields).
- `source-outcomes.yaml` (new) -> `rows.py` (loads every `factory/data/*.yaml`): unchanged; `record.py` (`enum_from`) C3-1, `exit_check.py` (`fields_present`) C3-3, `docs_build.py` (words) C3-5, W1 field readers.
- `stages.yaml` -> `rows.py` W1 (new leave read by `exit_check.py` G1.1, `docs_build.py`), `run_stage.py`, `context.py`, `exit_check.py`: unchanged; cells in C3-2.
- `gate-rules.yaml` -> `exit_check.py`, `pages_check.py --write-how-checked`, `critic.py`, `dashboard.py`, `size_ratchet.py` (45 unchanged): C3-3. Templates -> `docs_build.py`, C3-5 K3: C3-5. `measure/seeded/requirements/` -> `seeded.py`, `arm.py`, critic judge: C2-6. `knowledge-keys.yaml`: not changed.
Search over `READER_ROOTS` less `RECORDS` (`forge/` less specs, owner words, worklist; `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`), -i `forge2-light-factory-plan|factory-design\.md|legacy-factory-scenarios|spec-part10|spec-part3\.md|spec-part2b|requirements-completeness`: 9 hits, 5 files (BOOT 1, refs.json 5, test_ratchets 1, test_refs 1, words.py 1; t-9270 reproduced), all answered; other roots 0 (control: `forge/` hits). Blind spots: transitive -- all via `record.load()` (AR-13); built name -- `knowledge:<entry>`, form by L-114 (Q2); pinned value -- "each listed source", C3-3's door (1 hit each), rewritten (C, D); short stem -- `source_outcome`, not `outcome` or `state`; prose -- plan, BOOT, reports are RECORDS, edited in E-G; stale base -- environment check is outside this role's tools -- a tier with Bash is needed (t-9270: base 77057666 = origin/main).

## 5. Forks (questions)

**Q1 (owner)** what her word covers. «Да, дизайнеру» is enough for drafting but has no carrier («дизайнеру»: 0 hits in `logs/journal/` and `forge/worklist.yaml`; in owner-words only inside unrelated W-248, W-269 -- t-9270's measurement). It does not cover applying A37: W-358, W-359 are `open`, "wait for the owner's decision". Her word is still needed on: (i) A37 as drafted -- it changes G1.1's meaning, adds a saved copy per read source, rewrites the 1а row and factory-design criterion 1; (ii) Q2 (a)'s F9 raise from 45 to 46 (plan section 4 item 2: only the owner raises a ceiling), asked when the L-114 card is opened. (a) the Lead records the drafting word now with its carrier and puts (i) to her as one question with A37's summary before apply; (b) A37 waits unasked. Rec (a).

**Q2 (owner via the L-114 node)** who checks, at every stage, that each delivered standing instruction has an outcome. (a) one new X row (each knowledge entry delivered to a stage has a row `about` it), owned by the proposed L-114 node (section 3), with her raise of F9 to 46 (Q1 (ii)); until then the person checks at G1.P; (b) fold into G1.1 now, stage 1 only -- other stages unchecked, a second road later; (c) judgment only -- stages 2 and 5 have no critic and no regular stop, a skipped instruction passes silently. Rec (a): one road; cost one row and a reader of delivered entries in `exit_check.py`.

**Q3** G1.1's needs per outcome. (a) `needs_by: source_outcome` in the schema -- a third needs form (t-9270 F5); (b) no field: each non-read outcome a reason in `reasons.yaml`, X6 checks, no code -- every excluded source then lists under Reasons as a gap; (c) `source_outcome` with `enum_from: source-outcomes.yaml`, rows `id`, `words`, `needs`; `fields_present` reads the row's `needs` (the C3-8 form; AR-1 "closed variety is rows"); reason + attempt stay with X6 alone. Rec (c), written into L7, C, D.

**Q4** remembering a controlled route (L4) before L-114 opens keys (C3-6 K3 refuses). (a) control at first use in each story until L-114 lands -- one extra look per story; (b) a key `source_routes` now -- against W-360; (c) only at onboarding (phase 5) -- earlier stories uncontrolled (axis 13). Rec (a).

**Q5** `saved_copy` on a `read` row. (a) page rule L7, the field present, judged at G3.C (the critic reads the copies), not a G1.1 need: no run on record (plan 1а rule 10); (b) G1.1 need now, door `none -- <why>` -- a new gate condition without a run. Rec (a); a run where a summary passed as read reopens (b).

**Q6** code check that no requirement rests on a `left_out_by_person` row (G1.4 xref over `from`). (a) not now: plan 1а rule 10 and section 4 item 3 admit a gate condition only with its outcome and the run where it went wrong; none is on record; the person checks at G1.P; (b) alter G1.4 now on old s1's gate (F7), no run cited. Rec (a). The same rule now holds G1.1's own new needs (section 1, runs).

## 6. Small choices closed

1. Names `source_outcome`, `received`, `saved_copy`, `said_in`, `source-outcomes.yaml`: unique against `outcome` (stages.yaml), `state` (row), `copy`.
2. Id A37 (the Lead's next free); bare `A37` in part2b and part10 is recon `refs:A37`; their `forge/refs.json` allow rows stay.
3. Fork ids local (Q1-Q6); F-numbers at acceptance.
4. All rules on `requirements` (sets of `sources` and `plan`), none on `questions`; L6 must be read at `plan`; the question form is C4-3's.
5. "After a long wait" = whenever work resumes after a person's answer; no clock key.
6. M repeat = C2-6 floor 2, stricter reading.
7. Plan edits inside existing lines.
8. Russian new text for Russian documents, English for specs.
9. The skip pointer is its own field `said_in` (code checks presence), not text inside `why`.
10. `sources` leave on every later stage, not only plan, tests, reds: one road for a source found anywhere.

## 7. Noticed in the brief; analogs

- "Approved for drafting" vs registry "waiting": Q1.
- `test: none` beside a code check: rows owed in C3-3, C3-1, C3-5 (section 2 test).
- Plan-row fact true; frame G1.1 also says "each listed source" (F1): both rewritten.
- P9 puts the outcome check in L-114 (non-goal) against one road: Q2, proposed node.
- P6 narrows I11 to the task's text (t-9270 F1): L6 re-reads every read source.
- Fix the class: A31 "Follow significant links [...]" (F4) -> L11; of 17 «существенн» hits in `factory-design.md` and the scenarios file the three about reading are fixed (F, G; t-9270), the rest concern risks, outcomes, findings; every stage after `sources` gets the leave (small choice 10).
- P7 "check C3-1": no field (F2); L7 adds them.

## 8. Trail

r0: the report whole; part10 section 1 and A31; part2b C2-1, C2-2, C2-6; part3 C3-1..C3-8; frame sections 1-3; plan 1, 1а, 1б, 1в «Понимание», 1д, 1е, В1-В30, problems rows 1, 15; `factory-design.md` (agent, criteria); scenarios «Цель стори»; t-9211 (Grep, C3-6 lines); `factory/RULES.md` whole; owner words W-350..W-361; L-114; old s1.md review and 404 lines, s0.md `ticket_changed`; `dispatch.py` READER_ROOTS, RECORDS; `words.py` plan_key_ok; `refs.json` allow rows; `critic.md` readers lines. r1: the r0 draft and t-9270 whole; part3 C3-1..C3-5 (Read), C3-8 (Read); `measure/tools/seeded.py` (Grep `add_argument|add_parser`: `--set` required, no `--page`); `measure/seeded/arms.yaml` (Read: arms `new`, `old`, `bare`); part2b C2-6 (Grep `seeded\.py`, `--page`); frame (Grep `rows\.py|enum_from|G1\.1`: "`rows.py` loads every `factory/data/*.yaml`", G1.1 1 row); brief section 1 (Read: the lost-comments lesson, TP2-2553); owner-words (Grep W-360 `open`, W-305/W-353 lines present, too long to read whole); `factory/**` (Glob: `RULES.md`, `data/secret-patterns.yaml`).
