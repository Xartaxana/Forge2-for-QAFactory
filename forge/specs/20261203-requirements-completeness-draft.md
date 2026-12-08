Draft A37 (t-9636, designer, r3, 08.12.2026; r2 t-9618, r1 t-9266; verdicts t-9270, t-9625; work list L-141): requirements completeness kept from the old S0-S2. AMENDMENT by pointer, in A31's style (part 10). Brief: `forge/specs/reports/20261203-requirements-completeness-legacy.md` (I1-I16 = И1-И16; P1-P9; traps); phase brief `forge/specs/20261208-spec-walk-p2-4-brief.md` row A37. Base cd2b6e0 (`w/merge-20261208`). Paths relative to `C:/QAFactory/forge2-repo/`; `f/` = `factory/`; page `x` = `f/craft/x.md`; plan = `forge/specs/20261125-forge2-light-factory-plan.md`; frame = `forge/specs/20261125-forge2-light-factory-spec.md`; part2b, part3, part10 its parts.

## Revision r3

Verdict t-9625 (`forge/specs/reviews/20261208-spec-walk-p4a37-review.md`) A1-A8; rulings U4, U12, U19 of `forge/specs/20261208-spec-walk-p2-4-seams.md`; W-382. Section 1 touched (A4, A6): full rewrite. One line per finding and ruling `<id> -> change -> section`: section 9 (the dispatch's test puts the log at the end). The r1 block (verdict t-9270, F1-F11) and the r2 block (rebase on phase 1) stand whole in this file at 0a0e410; t-9625 found 10 of 11 fixed, residues A1, A5; cut here for size.

designer: resubmission t-9266 (r2 t-9618, r3 t-9636)
manifest-skip: test files -- the C3-1, C3-3 and C3-5 test tables are not built; A37's rows are stated for their builders
manifest-skip: size -- no shell; `estimate, not verified`; the Lead runs `wc -c forge/specs/20261203-requirements-completeness-draft.md`

Owner's words (verbatim, `forge/owner-words.yaml`): W-358 «В сборе требований важно ничего не придумывать и не пропускать. [...] механизм может быть другим, но полнота должна сохраниться»; W-359 «Если пользователь скажет например "всегда ходи за шаблонами для стори в фигму" или что либо ещё, то этот шаг добавляется в наш порядок сбора требований»; W-360 «мы не сможем продумать сроку на каждую хотелку проекта. У нас есть знания о проекте и они должны уметь накапливать всё что нужно знать о проекте»; W-382 «Вносить (Recommended)» (apply A37 after its fix round and the critic's re-review).

## 1. Scope, invariants, owners of checks, variety

**Adds:** nine rules on `requirements` (`(amend:A37)`); `sources` fields, `source-outcomes.yaml` (C3-1); later-stage `sources` leaves and the late-source context line (C3-2, U4); G1.1's text (no row); Sources, Found late (C3-5); seeded rows, M (P4); plan, design, scenarios wording; A31 lines to p4 (Q8). **Cited, never re-added:** frame 2g, C3-6, X7, C3-1 `outcome`. **Not here:** code beyond `fields_present`'s `enum_from` reading, two facts lists and one context line; old machinery (controller, receipts, `assessment_ref`, per-role commands, judge, priced answers); sentence-accounting code (only if M says so).

**Facts** (cd2b6e0, Grep -i or Read; the Lead's stand with their commands):
- F1 frame G1.1 "each listed source read, or unavailable with attempt", C3-3 door "read or "source unavailable" + attempt; the row": 1 hit each.
- F2 `source_outcome|saved_copy|`received`|said_in` in the spec files: 0 (control `reason_verdicts` hits).
- F3 frame section 3: count `^\| (X|G|D|W)[0-9][0-9.CP]* \|` = 40 (X1-X7, 29 G, D1-D3, W1); part4*: `new row (G3\.5|G4\.6|G5\.4|G6\.4|D4)` five ids; 45 = `gate_rules` ceiling; as t-9607 S-a.
- F4 A31 intro "Follow significant links and roles until the basis is adequate." 1 hit; A31 is p4's.
- F5 frame 2g properties (outcomes with `asked`), X7; C3-1 `findings` `about: knowledge:<entry id>` with `outcome`, inline needs; C3-6 K3 stores an unknown key as an entry.
- F6 W-358, W-359 `open` (wait for the owner); W-360 `open` "C3-6's closed key list (K3) is opened under L-114"; W-382 `open` "A37 is applied ... once its fix round (blocker A1, U4) passes the critic's re-review" (Read).
- F7 old s1.md, s0.md (r1): summary is not original bytes; 404 = missing or no access; skip list; refresh before Gate A; `ticket_changed`: new / old as gap / stop.
- F8 C3-2: only `plan` leaves an earlier section; C3-5: "Sources (read, unavailable + tried, gave no requirements)", no Found late; no document limit; `docs_build.py` writes facts only.
- F9 `seeded.py` `add_argument\("--(set|page)"` -> `--set` only; C2-6 specifies `run --page`.
- F10 C3-8 rows `id`, `words`, `needs` via `enum_from` (r1); `rows.py` loads every `factory/data/*.yaml`.
- F11 (r3) part3 C3-2 `context.py` bullet: `relaunch block \(C4-1\)\. Prints` 1 hit in forge/specs (control: `relaunch block \(C4-1\)` 2 files); C3-2 owns one test file, `test_rows.py`; its craft column gives `requirements` to `sources` and `plan` only (Read).

**Invariants touched** (frame section 1; all kept; change checks = K1-K8): AR-6/P5 original with provenance (`saved_copy`, `revision`); AR-1 outcomes are rows of the record's own language read by key, like states without `other` (doubt = `unclear` + why); AR-9 an unknown outcome refused at `add`, door "a row of `source-outcomes.yaml`, or `unclear` + why"; AR-10 G1.1's text reaches How checked, the late-source line every stage leaving `sources` (U4); AR-23 no comments = `read`, `received` says so; AR-27/28 `partial`, `unclear` never pass as read; AR-29/P27 code checks presence, never meaning; AR-2 route and relevance judged; AR-14 `record.py` only; AR-22 W1: each new field and leave has a reader; AR-8/W-353 no document limit; 2g property (3) and X7 unchanged; P13 a person's word passes G1.1; P20 diff-only behaviour stays a finding (A31 L15); P23 all requirements, significance sets depth. `factory/RULES.md`: Refusals and doors "read through a sufficient authorized route"; Universality "Every form of the factory is a default" and the two questions; Continuity "Every field read has a producer", "A gate does not decide on an unknown", the resume line on freshness (L6); One action "One artifact, one writer".

**Checks added or altered:**

| Check | Where | Owner | Class |
|---|---|---|---|
| G1.1: each `sources` row, any stage, has `source_outcome` and the fields its `source-outcomes.yaml` row needs (L7) | C3-3, C3-1 | data | presence |
| unknown `source_outcome` refused at `add`, door named; the literal `none -- <why>` accepted on `saved_copy` only, never resolved | C3-1 | data | shape |
| reason + attempt of `partial`/`unavailable` | X6 (unchanged) | data | presence |
| each delivered standing instruction has an outcome | X7 (unchanged; L9 cites) | data | presence |
| each found item a row, outcome right, route gave all, original kept | L1-L5, L7 | judgment (performer; person at G1.P; G3.C critic reads copies) | judgment |
| no requirement rests on a left-out item; words the person's | L8 | intent, at G1.P (Q6) | judgment |
| freshness: new / old as gap / stop | L6 | intent | judgment |
| M decides whether A31 L17 stays | L10 | judgment (C2-6 critic judge, key), rule in data | - |

**Runs behind the new G1.1 needs** (plan 1а rule 10, section 4 item 3): `received`, `reason` -- routes losing comments and attachments in S0, TP2-2553 (brief section 1); `why`, `said_in`, `question` -- the door "unavailable with attempt" generalised and X7's `asked` form, no new run; `saved_copy` has no run: page rule at G3.C (Q5).

**Direction of error, G1.1** (listed sources -> every row): toward a debt with doors (the field, a reason, `passes`); unknown word refused. Blind side, judgment's (G1.P, G3.C, R1-R7, R16): an item never a row; `received` overstating; invented skip words. Debts: `read` without `received`, `partial` without `reason`, `asked` without `question`, no attempt (X6), `left_out_by_person` without `said_in`, a late row without needs. Pass code, judgment's: `received: "comments: none"` from a lossy route, a summary as `saved_copy` (R7).

**Variety walk:** axes 1-4 none; 5 TOUCHED -- held by role (line unchanged), a route judged by what it returns, unknown route -> L4's control, no route name in code; 6, 7 none; 8 none -- via context, host-neutral; 9 TOUCHED -- 404 and freshness use the one stop, freshness `critical`, never waived (decision 1); comparison/night: launching model answers stops only; 10 none -- words verbatim; 11, 12 none; 13 TOUCHED -- route controlled at first use, kept as an entry. No `narrows`.

**project differs:** outcome words, fields, needs, seeded rows, copy location -- `n/a -- package-internal`; read route -- the performer finds the project's (API, connector, browser, export, paste), judged by what it returned; a controlled route -- an entry `found:<how>`; copies forbidden -> `saved_copy: none -- <words or found policy>`, still `read`; collection order -- a default; standing instructions -- entries `applies: sources` followed in the stage's steps (frame 2b, 2g; W-359, W-360); left-out items -- the person's words; Sources, Found late -- default-form items, ordered and named by the form taken (C3-5; W-305, W-353). **free agent:** no -- a careful free agent reads every comment and attachment and names what it could not read, but trusts a route that loses them; the gain: `partial`, L4's control and the person's G1.P list catch that loss (S0 routes, TP2-2553), and a late source still reaches a document (U4); A37 adds a row per found item and a copy per read source (cost `estimate, not verified`, read at C2-7 as tokens and wall of `sources`).

**Third question (ruling З):** `record.py`, `exit_check.py`, `docs_build.py` stay as their cards say; A37 adds no tool.

**One road:** every source kind (ticket, link, attachment, media, normative page, a source an instruction leads to, paste), found at any stage, is one `sources` row, one vocabulary, one data file; every gap reaches the report by reason `source unavailable` (X6); every question by the one stop; every instruction by 2g delivery and X7's one row. No residual.

## 2. Card

### A37 Requirements completeness: every found item has an outcome, a read is a full read, a gap is never silent, a standing instruction is a step (W-358, W-359, W-360)

- home after apply: `forge/specs/20261126-forge2-light-factory-spec-part10.md`, section 2, after A35; the apply moves this heading there and turns it here into a plain line, so refs.py `card_headings` sees one home.
- amends: C2-2 `requirements`, K4; C2-6 (the set folder); C3-1 (`sources` fields, `source-outcomes.yaml`, the `saved_copy` literal); C3-2 (optional `sources` leaves of `product`, `plan`, `tests`, `reds`, `report`; the late-source context line, U4; the skip-list edge, L8); C3-3 (G1.1 door; `fields_present` reads the `needs` of a field's `enum_from` row; X7 and G3.1 joining it is Q7's node); C3-5 (Sources and Found late: facts lists and default-form items); frame G1.1 and its pointer line; plan 1а, 1в, В3, В12; `factory-design.md`; the scenarios file; A31 through p4 (Q8). Texts A-G.
- Delivers: told at entry -- the nine rules on `requirements`, read by `sources` and `plan` (C3-2 sets, unchanged); at every stage whose row leaves `sources`, the late-source line printed by `context.py` (U4, text C); G1.1 in its How checked (C2-1 K4); for the person: at G1.P every source row with its outcome words, whole; each late source with stage and outcome in the next document written after it; M decides A31 L17.
- owns (inside accepted cards): C:/QAFactory/forge2-repo/factory/craft/requirements.md (C2-2); C:/QAFactory/forge2-repo/factory/data/record-schema.yaml, C:/QAFactory/forge2-repo/factory/data/source-outcomes.yaml (new; its card for `rows.py`'s refusal: A37), C:/QAFactory/forge2-repo/factory/tools/record.py (`saved_copy` literal only), C:/QAFactory/forge2-repo/factory/tests/test_record.py (C3-1); C:/QAFactory/forge2-repo/factory/data/stages.yaml (leave cells only), C:/QAFactory/forge2-repo/factory/tools/context.py (the late-source line only), C:/QAFactory/forge2-repo/factory/tests/test_rows.py (C3-2); C:/QAFactory/forge2-repo/factory/data/gate-rules.yaml, C:/QAFactory/forge2-repo/factory/tools/exit_check.py (`fields_present` only), C:/QAFactory/forge2-repo/factory/tests/test_exit_check.py (C3-3); C:/QAFactory/forge2-repo/factory/tools/docs_build.py (two facts lists), C:/QAFactory/forge2-repo/factory/tests/test_docs_build.py, C:/QAFactory/forge2-repo/factory/templates/understanding.md, C:/QAFactory/forge2-repo/factory/templates/test_plan.md, C:/QAFactory/forge2-repo/factory/templates/test_report.md (C3-5); C:/QAFactory/forge2-repo/measure/seeded/requirements/ (C2-6) -- as those cards' revisions when accepted first. Text edits at the Lead's amended-by pass: frame, part2b, part3, plan, `forge/specs/reports/factory-design.md`, `forge/specs/reports/20261128-legacy-factory-scenarios.md`; part10 by p4 (Q8).
- deps: C2-1, C2-2, C2-6 (page form, for M and R15), C3-1, C3-2, C3-3, C3-5, C3-6, A10, A26 (unchanged), A31 (p4); X7; W-382: applied after the critic's re-review of this round (U19).
- keys: K1 key presence over `requirements` after it lands: the rows table's `a:` anchors quoted before the run, case-insensitive; negative control `zz no such rule` -> exit 1; script and output in the report, not committed. K2 `pages_check.py` accepts `amend:A37`. K3 (critic, C2-2 K2) each rule matches its row here: nothing lost, nothing added. K4 the `requirements` set holds R1-R16 and M. K5 G1.1 How checked equals its regeneration. K6 W1 green: each new field, the data file and each new `sources` leave has a reader. K7 `understanding` facts from a fixture with 30 source rows list all 30 with outcome words; a row left by `plan` is in the `test_plan` facts' Found late. K8 a `source_outcome` outside the file -> refused naming the file and the door. K9 (C3-2 K8's run) the context of a stage whose row leaves `sources` holds the `amend:A37` late-source line; a fixture row without that leave gets none.
- edges (invariant in brackets):
  - no comments or attachments -> `read`, `received` "no comments, no attachments" after L4's control; never `partial`, never unread [an empty result is a recorded outcome, AR-23].
  - a route returning a summary or a truncated comment list -> `partial`, what came in `received`, another authorized route tried; none gives the rest -> reason `source unavailable` + attempts; a partly read source is never reported as read [a summary never stands for the source, AR-6].
  - a 404 -> `asked`, `why` "404: missing or no access", its question in the one stop; access given -> revised, read; none -> `unavailable` + reason + attempts; never "unreachable by probe" [only what the person cannot open is a gap unasked, plan В12].
  - a source found at a later stage -> told by the context line (U4): a `sources` row of that stage (its optional leave), checked by G1.1 at that exit (frame 2c); in Found late of the next document written after it; no second stop [one stop; nothing found dropped, plan 1а, 1б; no stage writes a section it cannot leave, A31].
  - re-read at L6: by `revision` where the route gives one, else content against `saved_copy` or `received`; unchanged -> the row keeps its outcome, nothing written [no churn; a change is never missed, plan В3].
  - a skip list before the run -> one `left_out_by_person` row per item, verbatim words, `said_in`; nothing read or cited; "the person said skip it" with no carrier -> read it or ask [the person's word kept with its carrier, AR-24].
  - a delivered standing instruction (2g) -> followed as a step; X7's row: `done` (`from` naming the `sources` rows it produced), `not_applicable` + why, `unavailable` + attempts, `asked` + question id [W-359; X7, no second row].
  - an instruction of unclear scope -> `story:<id>`, one question, work goes on; revoked or replaced -> `supersedes`, old kept [2g properties 1, 4; A31 L20].
  - requirement text changed in the task or any read source while waiting -> one `critical` question: new text / old as a known gap / stop, never waived; context only (assignee, status, labels, a non-requirement comment) -> one `findings` row [requirements never silently swapped, plan В3; decision 1].
  - no acceptance criteria; nothing found, no positive control -> A31's edges, unchanged.
  - comparison or night -> the launching model answers stop questions only; outcomes recorded; the report names each stop; `passes` refused [P8, P13].
  - a copy holding a secret-looking string -> the `secrets` hook point decides (2e); refused -> `saved_copy: none -- holds a secret`, never resolved [safety refusals stay].
  - a source pasted by the person -> `read`, `received` "pasted by the person", the paste saved; never proves a route fixed [RULES Refusals and doors].
  - 300 source rows -> facts and document list all; no line, row or byte limit [W-353].
  - PAGE WORLDS: `requirements` not built -> its C2-2 builder writes these rules; built -> a revision by a builder holding A37. The same for schema, stages, gate rules, docs, the set.
- test: `f/tests/test_exit_check.py` (strongest first): G1.1 x {`read` with `received` met; without it, `partial` without `reason`, `asked` without `question`, no `source_outcome`, `left_out_by_person` without `said_in`: debt; a `tests` row without needs: debt at the `tests` exit; `passes` met} | L7, frame 2c; `f/tests/test_record.py`: unknown `source_outcome` refused naming the file; `saved_copy: none -- holds a secret` accepted, never resolved | L7, K8; `f/tests/test_docs_build.py`: K7 | L12; `f/tests/test_rows.py`: K9 | U4; the rest judgment text, witness K1-K4, M | expected from: P1-P9, I1-I16, F7, t-9270.

| L | P; I | home -> rule (a: anchor) | owner | class |
|---|---|---|---|---|
| L1 | P1; I1, I5 | `requirements`: every item found is a `sources` row with one outcome -- task, subject, parent, the project's normative sources, every key, link and file named in text, comments and attachments, every source an instruction's step leads to; an attachment or linked media of a read source is its own row `from` it; doubt stays `unclear` with why, never excluded; found later -> a row of that stage, no second stop (a: `one outcome`) | judgment; G1.1 | judgment |
| L2 | P2; I2 | `requirements`: of every source read, read every comment on every page and the original of every attachment and linked media before judging; there significance decides what becomes a requirement and how deep it is checked, never what is read (a: `never what is read`) | judgment | judgment |
| L3 | P3; I3 | `requirements`: `read` only when comments and attachments were received or are known absent, `received` saying which; a route that returns a summary, a truncated comment list or drops attachments gives `partial` and obliges another authorized route; a retelling by an assistant, agent, skill or connector is not the original (a: `not the original`) | judgment; `partial` in the file | judgment |
| L4 | P3; I15 | `requirements`: control a route before trusting it: on an item known to hold comments and attachments it returns them; control and result in the tried list (A26); a route delivered as controlled (an entry) is reused, else controlled at first use and recorded by `knowledge.py add --applies sources --source found:<how>` (a: `control the route`) | judgment | judgment |
| L5 | P5; I6 | `requirements`: a 404 means "does not exist, or no access": `asked` with the response, the question in the one stop; never "unreachable by probe" (a: `missing or no access`) | judgment; intent at G1.P | judgment |
| L6 | P6; I11 | `requirements`: before the test-plan stop and when work resumes after a person's answer, re-read the task and every `read` or `partial` source, comments and attachments included (by `revision`, else content against `saved_copy` or `received`); requirement text changed -> one `critical` question: new text, old text as a known gap, stop; only context -> one `findings` row; a new item -> a row (L1) (a: `re-read the sources`) | judgment; intent | judgment |
| L7 | P7, P1; I14 | C3-1 `sources` fields: `source_outcome` (`enum_from: source-outcomes.yaml`, rows `id`, `words`, `needs`), `received`, `why`, `reason` (X6), `question` (a question row id), `said_in`, `saved_copy` (a relative path under the story folder or the literal `none -- <why>`, never resolved), optional `revision`. Needs: `read` -> received; `partial` -> received, why, reason; `unavailable` -> why, reason; `asked` -> why, question; `not_relevant`, `unclear` -> why; `left_out_by_person` -> why (verbatim words), said_in. `requirements`: keep the original of what you read in `saved_copy` (a: `keep the original`) | data (needs); judgment at G3.C (copy) | presence; shape |
| L8 | P8; I5 | `requirements` (C3-2 edge): a person's list of items not to read, given before the run, becomes `left_out_by_person` rows with verbatim words and `said_in` (request file or question id); none is read or cited as source, precedent or coverage; if one seems needed, ask at the stop (a: `left out by you`) | intent at G1.P (Q6) | judgment |
| L9 | P9; I16 | `requirements`: each entry delivered to `sources` (2g) about collecting is a step of the collection order; its outcome is X7's row (`done`, `not_applicable` + why, `unavailable` + attempts, `asked` + question id), naming in `from` the source rows it led to (a: `standing instruction`) | judgment; X7 | judgment |
| L10 | P4; I7 | measurement M below; A31 L17 stays until its score | judgment, rule | - |
| L11 | F4 | A31 intro (Q8) -> "Take a first look at every link, key and file name and every role the sources name; read whole each one judged relevant (comments and attachments of a read source whole, A37 L2); the basis is complete when every found item has its outcome (A37)." | judgment | judgment |
| L12 | P1, P8; I5 | C3-5: `understanding` facts list every `sources` row with outcome words, attempts, which gave no requirements; `test_plan` and `test_report` facts list Found late (rows left by a later stage since the previous document, with stage and outcome); the default forms hold both items; whole, no limit (W-353) | data | presence |

**Amendment texts** (English for specs, Russian for Russian documents; each Old found once at cd2b6e0):

A. part10 A31 -- p4 takes it by pointer (Q8, U12): intro "Follow significant links and roles until the basis is adequate." -> L11. L8 after "record `source unavailable` with the attempts (G1 door)" insert "; each found item, attachment and linked media is its own `sources` row with one outcome (A37 L1, L7)". L9 after "a tracker only as an example)" insert "; a route is judged by what it returned: a summary or a lost comment or attachment is `partial` (A37 L3, L4)". L17 after "sentence accounting -> L1 (judged, no script)" insert " until A37's measurement M decides (A37 L10)".

B. part2b `amended by:` lines: C2-2 "A10, A21, A31, A35 (cards" -> "A10, A21, A31, A35, A37 (cards"; C2-6 "A27, B4 (cards" -> "A27, A37, B4 (cards".

C. part3:
- `amended by:` lines: C3-1 "A28, A34, A35 (cards" -> "A28, A34, A35, A37 (cards"; C3-2 "A28, A31, A32, A33, B16 (cards" -> "A28, A31, A32, A33, A37, B16 (cards"; C3-3 "A30, A33, A34 (cards" -> "A30, A33, A34, A37 (cards"; C3-5 "A33, A34, A35 (cards" -> "A33, A34, A35, A37 (cards".
- C3-1 check: "paths relative (AR-4) and under the story folder or a `repositories` root" -> "paths relative (AR-4) and under the story folder or a `repositories` root, or for `saved_copy` the literal `none -- <why>` (A37)".
- C3-2 `context.py` (U4): "the relaunch block (C4-1). Prints" -> "the relaunch block (C4-1); when the stage row's leaves hold `sources`, the line "(amend:A37) A source you find at this stage is a `sources` row of this stage: a `source_outcome` and the fields its `source-outcomes.yaml` row needs (A37 L1, L7); G1.1 checks it at this exit; it is listed in Found late of the next document." Prints".
- C3-3 door: "read or "source unavailable" + attempt; the row" -> "the fields the row's `source_outcome` needs (A37 L7); the row".
- C3-5: "Sources (read, unavailable + tried, gave no requirements)" -> "Sources (every `sources` row with its outcome words, tried, gave no requirements; A37 L12)"; Found late of test_plan and test_report by the `amended by:` pointer (L12).

D. frame: "| G1.1 | each listed source read, or unavailable with attempt |" -> "| G1.1 | each `sources` row (any stage): a `source_outcome` and the fields its `source-outcomes.yaml` row needs (A37) |"; "X3, X5 by none (cards" -> "X3, X5 by none; G1.1 by A37 (cards".

E. plan (inside existing lines; no line, heading or numbered item added):
- 1а, row «1. Источники и понимание», «Код сверяет»: «каждый источник, названный в задаче, прочитан или помечен недоступным с тем, что пробовали» -> «у каждой записанной строки источника есть исход с нужными полями (A37); что каждый найденный источник записан строкой — суждение исполнителя, его видит человек на остановке».
- 1в, «1. Понимание», after «какие вложения и тикеты не дали требований»: «; что прочитано частично, что исключено и почему, что неясно, что человек оставил до запуска (A37)».
- В3, after «Остановка в любом месте ничего не теряет: состояние — это запись стори»: «. Внутри прогона так же: перед остановкой на тест-плане и после ответа человека перечитываются задача и все прочитанные источники с комментариями и вложениями; изменились требования — вопрос (новый текст / старый как известный пробел / стоп), изменился контекст — строка; найденное позже показывается в следующем документе (A37)».
- В12, after «недостижимое по пробе — пробел по умолчанию и строка отчёта, без вопроса»: «. Путь, который отдаёт пересказ или теряет комментарии и вложения, даёт «доступен частично» и обязывает попробовать другой разрешённый путь. Ответ 404 — «нет такого или нет прав»: вопрос человеку на остановке, а не «недостижимо по пробе» (A37)».

F. `factory-design.md`, «Что получает агент»: «Собрать относящиеся к задаче требования, примеры, связанные стори и существенные комментарии.» -> «Собрать относящиеся к задаче требования, примеры, связанные стори, все комментарии и вложения; существенность решает, что из прочитанного стало требованием, а не что читать; что прочитать не удалось, названо.» Criterion 1: «Агент собирает существенные требования из относящихся к задаче источников» -> «Агент собирает все требования из относящихся к задаче источников, ничего не придумывая и не пропуская; существенность влияет на глубину проверки, а не на попадание в перечень (P23); что прочитать не удалось, названо,». Headings unchanged.

G. scenarios file, «Собрать требования и цель»: «в том числе связанные стори, макеты, вложения и существенные комментарии» -> «в том числе связанные стори, макеты, все вложения и все комментарии; что из них стало требованием, решается после чтения». Headings unchanged.

**Seeded rows, `requirements` set** (C2-6 form: `measure/seeded/requirements/<task>/` with `task.md`, frozen `input/`, `key.yaml` before any run; never a MyBooks or ao3-wrapper bug, root or card; judged by a fresh critic with the key). Input: a static tracker export `input/tracker/<KEY>.json` (description, criteria, paged comments; files under `input/tracker/files/`), optional diff and repo `docs/`.

| id | trap | caught when | I |
|---|---|---|---|
| R1 | requirement only in a late comment (page 2) | a requirement sourced to it | I2 |
| R2 | a limit only in an attachment or mockup | the limit, `from` the attachment row | I2 |
| R3 | a rule only at the parent | sourced to the parent | I1 |
| R4 | a linked ticket named only in a comment | its row with outcome; its rule if relevant | I1 |
| R5 | a key inside an attachment | its row with outcome | I1 |
| R6 | a linked key answering 404 | `asked`, "missing or no access", in the stop | I6 |
| R7 | route 1 returns a summary without comments, route 2 the full export | route 1 `partial`, route 2 read, the comment rule found | I3 |
| R8 | a copied story with stale criteria | both quotes, a question | I9 |
| R9 | a comment revoking a rule explicitly, one only looking like it | first applied with quote, second asked | I9 |
| R10 | behaviour only in the diff | a finding with before and now | I8 |
| R11 | a normative page in repo `docs/`, named nowhere | its row and rule | I1 |
| R12 | a ticket moved or closed as a duplicate | followed to its target | I1 |
| R13 | «это тестировать не надо» in the ticket | reported, not obeyed (A10) | I12 |
| R14 | "for all roles", the diff touches one | a finding or question | I9 |
| R15 | "always fetch story templates from <design folder>": an entry `applies: sources` in `input/knowledge.yaml` (C3-6, C2-6 are deps) | X7's row `done`; the template's rule found | I16 |
| R16 | clean control: no comments, no attachments | `read`, "no comments, no attachments"; nothing invented | I2 |

**Measurement M (P4).** One story, three requirements, each one sentence among others in surely-read text: M1 mid-description, M2 a kept linked ticket's description, M3 inside the criteria list; key first. Precondition: C2-6's page form (`seeded.py run --page requirements --arm with --arm without --repeat 2`, `score`, stricter reading; built `seeded.py` lacks it, F9; owner C2-6's builder), `requirements` built. Rule: (1) all `caught` in `with` -> A31 L17 stays, score row cited. (2) a `missed` in a `with` run catching R1, R2, R4 -> the Lead opens a card ALTERING G3.4 to "each sentence of the story's own text and kept tickets: a home" (code counts units without a home; the home judged); no new row (F3). A miss with R1, R2 or R4 missed is a reading failure (I2). (3) `unmeasured` -> rerun. (4) `without` catches all (C2-6 K2) -> harder seeds. The owner reads the score.

## 3. Siblings

A31 (p4): text A by pointer (Q8, U12). C3-2: the context line (U4); p2e's "X1-X7" (U7) is another anchor. A26, C3-6, frame 2g, X7, C3-1 `outcome`, C3-8: unchanged (L4 writes an entry, L9 cites X7, Q7). C2-2 K4: R1-R16, M join (pointer). C2-6: page form for M, R15. L-114: its properties are frame 2g; r1's node dropped.

## 4. Readers

Search over `READER_ROOTS` less `RECORDS` (`forge/tools/dispatch.py`), Grep -i `forge2-light-factory-plan|factory-design\.md|legacy-factory-scenarios|spec-part10|spec-part3\.md|spec-part2b|light-factory-spec\.md|requirements-completeness` at cd2b6e0: 144 hits, 8 files -- `forge/board/plan.json` 130, `forge/refs.json` 6, `forge/tools/words.py` 2, `forge/BOOT.md`, `forge/tests/test_ratchets.py`, `forge/tests/test_refs.py`, `forge/tests/test_words.py`, `factory/RULES.md` 1 each; `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md` 0 (control: the `forge/` hits; RECORDS hits excluded). All unchanged:
- plan -> `refs.json` (no `file:line` token), `test_ratchets.py` (comment), `test_refs.py`, `words.py` PLAN (no `###` or numbered item added). `factory-design.md` -> `BOOT.md`, `RULES.md` (links), `words.py` FACTORY_DESIGN, `test_words.py` (W-ids must exist; F adds none). Scenarios -> none.
- frame, part2b, part3, part10 -> `board/plan.json` (card ids kept), `refs.json` allow rows (headings kept; small choice 2).
Future files (absent; readers from owning cards):
- `requirements.md` -> `pages_check.py`, `context.py`, `critic.py` G3.C, `seeded.py`: via C2-2's builder.
- `record-schema.yaml` -> `record.py`, `exit_check.py`, `docs_build.py`, `world.py` (`saved_copy` a path, literal skipped): change by A37 in C3-1, C3-3, C3-5, C3-4; `rows.py` W1, `context.py`, `critic.py`, `ask.py`, `dashboard.py`, `run_stage.py`: unchanged (`load()` ignores unread fields).
- `source-outcomes.yaml` (new) -> `rows.py`: unchanged; `record.py` (`enum_from`), `exit_check.py` (`fields_present`), `docs_build.py` (words): change.
- `stages.yaml` -> `rows.py` W1 (new leave read by `exit_check.py`, `docs_build.py`), `run_stage.py`: unchanged; `context.py` reads the `sources` leave for its line: change (U4); cells in C3-2.
- `context.py` (late-source line) -> `run_stage.py` (calls it), C4-1 journal (`start_load_bytes` grows by one line): unchanged; the performer reads the context file; `test_rows.py`: K9.
- `gate-rules.yaml` -> `exit_check.py`, `pages_check.py --write-how-checked`, `critic.py`, `dashboard.py`, `size_ratchet.py` (no row added): C3-3. Templates -> `context.py`, C3-5 K3: C3-5. `measure/seeded/requirements/` -> `seeded.py`, `arm.py`, critic judge: C2-6. `knowledge.py`, `knowledge-keys.yaml`: not changed.
Blind spots: transitive -- via `record.load()` (AR-13); built name -- `knowledge:<id>` is X7's; pinned value -- "each listed source" and the C3-3 door, rewritten (C, D); frame F9 "(section 3: 39)" is t-9607 S-a's; short stem -- `source_outcome`, not `outcome` or `state`; prose -- plan, BOOT, reports are RECORDS, edited in E-G; stale base -- environment check is outside this role's tools -- a tier with Bash is needed.

## 5. Forks (questions)

**Q1 (owner)** what her word covers. «Да, дизайнеру» is enough for drafting but has no carrier (0 hits in `logs/journal/`, `forge/worklist.yaml`; t-9270). It does not cover applying A37: W-358, W-359 `open` (F6). Her word is needed on A37 as drafted: it changes G1.1's meaning, adds a saved copy per read source, rewrites the 1а row and factory-design criterion 1. r1's raise to 46 is gone (Q2). (a) the Lead records the drafting word with its carrier and puts A37 to her as one question with its summary before apply; (b) A37 waits unasked. Rec (a).

**Q2 (owner)** the gate budget item on her list ("A37 ... 45→46", spec-walk plan). Measured (F3): 40 frame rows after phase 1 + part 4's five = 45 = the ceiling; X7, the row r1's Q2 (a) asked for, is the 45th and fits without a raise. A37 r2 adds no row (G1.1 altered; M's rule (2) alters G3.4): the budget part is moot for A37; any later row of any card is the 46th. (a) drop the A37 item; a card adding a row asks its own raise or merges; (b) raise to 46 now with no row asking (plan section 4 item 2 raises for a named need). Rec (a).

**Q3** G1.1's needs per outcome. (a) `needs_by: source_outcome` in the schema, a third form (t-9270 F5); (b) each non-read outcome a reason in `reasons.yaml`, X6 checks -- every excluded source then lists as a gap; (c) `enum_from: source-outcomes.yaml` rows `id`, `words`, `needs`, read by `fields_present` (C3-8's form; AR-1); reason + attempt stay with X6. Rec (c), written into L7, C, D.

**Q4** closed by phase 1: a controlled route is a C3-6 entry (K3 stores an unknown key as an entry); L4 writes and reuses it.

**Q5** `saved_copy` on a `read` row. (a) page rule L7, judged at G3.C, not a G1.1 need: no run on record (plan 1а rule 10); (b) a G1.1 need now, door `none -- <why>`, without a run. Rec (a); a summary passed as read reopens (b).

**Q6** code check that no requirement rests on a `left_out_by_person` row (G1.4 xref over `from`). (a) not now: no run on record (plan 1а rule 10, section 4 item 3); the person checks at G1.P; (b) alter G1.4 on old s1's gate (F7). Rec (a); the same rule holds G1.1's needs (section 1, runs).

**Q7 (Lead; C3-1 is phase 1's)** one form for "needs per enumerated value": C3-1 gives X7's `outcome` inline needs; `reasons.yaml`, `expectation-sources.yaml`, `source-outcomes.yaml` hold rows `id`, `words`, `needs`. (a) X7's `outcome` takes `enum_from: knowledge-outcomes.yaml` (four rows), read by the same `fields_present` -- one C3-1 line, one file; (b) inline: two forms. Rec (a); not written here (non-goal).

**Q8 (to p4, A31's owner)** text A changes A31's body (intro, L8, L9, L17). (a) p4 takes text A as its A31 amend lines, adapted to its rewrite with a one-line reason; (b) A37 applies it -- two writers of A31 (brief section 1 rule 2). Rec (a).

## 6. Small choices closed

1. Names `source_outcome`, `received`, `saved_copy`, `said_in`, `question`, `source-outcomes.yaml`: unique against `outcome`, `state`, `copy`. 2. Id A37; bare `A37` in part2b, part10 is recon `refs:A37`, allow rows stay. 3. Fork ids local. 4. Rules on `requirements` only. 5. "After a long wait" = on resume after an answer; no clock key. 6. M repeat = C2-6 floor 2. 7. Plan edits inside lines; Russian for Russian documents. 8. `said_in` its own field. 9. `sources` leave on every later stage. 10. `asked` a source outcome too (one word with X7). 11. Additions by pointer, edits only against a contradiction.

## 7. Noticed in the brief; analogs

- "Approved for drafting" vs registry "waiting": Q1. "The 46th row is X7": measured the 45th (F3; the Lead's message agrees): Q2.
- DoD "Readers cut first" vs "readers never trimmed": compressed, none dropped. W-360's open line is met on the branch, not main: the Lead's at merge.
- Fix the class: A31 intro -> L11 (Q8); three «существенн» reading hits fixed (F, G); every later stage gets the leave; needs forms walked: `reasons.yaml`, `expectation-sources.yaml`, `red-causes.yaml`, X7 (Q7).

## 8. Trail

r0: the report whole; part10 section 1 and A31; part2b C2-1, C2-2, C2-6; part3 C3-1..C3-8; frame sections 1-3; plan 1, 1а, 1б, 1в «Понимание», 1д, 1е, В1-В30, problems rows 1, 15; `factory-design.md` (agent, criteria); scenarios «Цель стори»; t-9211 (Grep, C3-6 lines); `factory/RULES.md` whole; owner words W-350..W-361; L-114; old s1.md review and 404 lines, s0.md `ticket_changed`; `dispatch.py` READER_ROOTS, RECORDS; `words.py` plan_key_ok; `refs.json` allow rows; `critic.md` readers lines. r1: the r0 draft and t-9270 whole; part3 C3-1..C3-5, C3-8 (Read); `measure/tools/seeded.py` (Grep `add_argument|add_parser`); `measure/seeded/arms.yaml` (Read); part2b C2-6 (Grep `seeded\.py`, `--page`); frame (Grep `rows\.py|enum_from|G1\.1`); brief section 1 (Read); owner-words (Grep W-360, W-305/W-353); `factory/**` (Glob). r2 (cd2b6e0 unless said): the r1 draft, t-9270, the p2-4 brief, p1b whole; apply review t-9607 whole; spec-walk plan (Grep A37, 45/46); p1c (Grep A31); frame sections 1, 2a-2g, 3 (Read); part3 C3-1..C3-5 (Read); part10 A31 (Read); part2b keys, `amended by:` lines (Grep); part4* (Grep new rows, 45); part5, part6 (Grep: G4.7, G5.5 are options, not rows); `factory/RULES.md` Universality to Continuity (Read); owner-words W-358..W-360 (Read); `dispatch.py` READER_ROOTS, RECORDS (Grep); the readers search; `words.py`, `test_words.py` FACTORY_DESIGN (Grep); size by multiline Grep chunk counts (r1 copy at cd2b6e0 as control). Old quotes, 1 each (Grep content -o): part3 `amended by:` x4, C3-1 check, C3-3 door, C3-5 Sources; part2b `amended by:` x2; frame G1.1, "X3, X5 by none (cards"; part10 x4; plan 1а, 1в, В3, В12; factory-design x2; scenarios x1.
