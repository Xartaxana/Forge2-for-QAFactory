# Spec walk L-14: the 28 taken person-questions details into C2-2, C4-3 and RULES -- designer draft (t-9661, 08.12.2026)

Brief: dispatch t-9661 (L-14). Source: `forge/specs/recon/carry/topic-person-questions-assessment.md` sections 1-6 (28 details, 22 rules), each row read with its ledger row in `forge/specs/recon/carry/topic-person-questions.md` (old source quotes); section 7 stays out (W-377). Every Old was counted with Grep in the working tree at HEAD 5fd7bfe (d860a4a plus a merge of w/t-9658 and journal commits, per `.git/logs/HEAD`): 1 hit each; whether that merge touched part2b or part3b: `estimate, not verified` -- the Lead runs `git diff --stat d860a4a HEAD -- forge/specs/*part2b.md forge/specs/*part3b.md`. U1-U33 bind; U29 (an answer is written at once) and U32 (her answer row reopens a stopped target) are kept. No heading, card id or gate row changes (45 untouched).

## 1. Scope, invariants, variety, checks

Scope: 28 details -> 27 land in two cards (C2-2 part2b: 10 ids; C4-3 part3b: 17 ids); TQ-46 is already in the applied text (RULES Refusals and doors, C4-1 conductor outline, C4-3 Delivers and K9) and gets no passage, so `factory/RULES.md` gets no edit. Three clauses outside the two cards (C4-1, C3-1, C4-6) are needed by the producer and reader rules; they stand in section 5 under fork F1, applied only if the Lead takes F1 (a).

Frame invariants touched and how kept: P9 (one question form, no internal names: the page rules widen the banned list, code advice only, F13 (a)); P13 (her word passes any gate: `go_on_without` is never a `passes` row; a write into her repository runs only on her option alone); P5 with W-234 (a story decision holds to the end of the run; an environment fact she accepts always lives in project knowledge); P22 (free words go to the conductor, code reads offered tokens only); P21 (what she runs herself is left to her and named); AR-27 (approval never turns a verdict into `yes`; an unknown delivery stays `unknown`); D-38 (G6.P never waived: untouched, its labels only change).

`factory/RULES.md` lines touched (none edited; the builder's change check of each, in the C4-3 test rows):
- Text shown to a person: one form; code reads back only offered tokens; the presence check on outgoing text -> `ask.py` runs it as advice, the message always goes out (test row "shape breaks shown and journaled").
- Refusals and doors: a factory reason is never a choice; a question carries a class of "the factory's person-owned table" -> that table gets its one home (`questions.yaml` `person_classes`); environment options only on `environment` causes, factory causes keep A28 (b); each new refusal names a door the asker holds (test rows "one option left", "executor missing").
- Contracts between code and roles: no phrase list reads her words -> the remark is the conductor's judgment; a write option counts only from its id (test row "write option from a sentence").
- Universality: a class or cause the table lacks -> `other`, never refused; `project differs:` and `free agent:` per card below.
- Closed variety lives in data: `person_classes` is a data row with one reader (`ask.py`); the price words have no code reader (W-233: no code check), so their one home is the page, never copied to data (the RULES line governs values code reads; C2-1's "cited from its data file" applies where a data file exists).
- Continuity: every field read has a producer -- `class` (the asker or the form row), option `executor`, `change`, `undo` (the asker or the row), the `accept_always` entry (`ask.py` through `knowledge.py add`), `option: remark` (the conductor, F1), `shape_breaks` (`ask.py`); readers in section 6.
- One artifact, one writer: knowledge entries only through `knowledge.py`; question rows only through `ask.py`.

Variety walk (frame section 1 axes): 6 -- touched: G6.P labels and the `delivery_blocked` question; destination and form stay key `accept_target` (C3-7); 7 -- touched: environment options (make it / I make it / I run it / accept / accept always); a stand raise stays key `raise_permission`; 9 -- touched: question forms, options, classes; unknown class or cause -> `other`; 10 -- not touched: price words are written in `chat_language` by the asker (A6); 1-5, 8, 11-13 -- not touched: no value of these axes is read differently. narrows: none.

Checks added or altered (owner served, class):

| check | card | owner | class |
|---|---|---|---|
| a role-written option with no `executor` is not offered | C4-3 | data | presence |
| fewer than two role-written options -> refused with a door (F3) | C4-3 | data | presence |
| `factory_does` offered only with `change` and `undo` | C4-3 | data | presence |
| a write into her repository counts only from `--option` or its label alone | C4-3 | data | safety (P13) |
| `accept_always` entry only from a tool-written answer; none in comparison or night | C4-3 | data | safety (P13) |
| outgoing text shape advice, journaled, never a refusal | C4-3 | data | shape |
| `class` a table row or `other` | C4-3 | data | shape |
| G6.P label from open items and verdict; open items in `rows` | C4-3 | data | presence |
| two options make different moves; nothing asked after the answer that was computable before; price words true | C2-2, C4-3 | judgment (the asker; the critic per C2-2 K2; the Lead per part 8's cost-words row) | judgment (P27) |
| remark or follow-up | C4-3, C4-1 (F1) | judgment (the conductor; the person reads every remark at G6.P) | judgment (P27) |

Error direction and adversarial inputs (`ask.py` now drops options, refuses a question, writes a project entry; the conductor files remarks): passage L14-14.

`project differs:` -- L14-3 (C2-2), L14-13 (C4-3). `free agent:` -- both unchanged: the pages still add craft a free agent lacks; a free agent still keeps no typed answer, and the new options keep her choices typed and her words whole.

## 2. The 28 details (detail -> target -> passage -> covered already)

| TQ | detail (English) | target | passage | covered already |
|---|---|---|---|---|
| 2 | the factory's own traffic never reaches her; she hears one sentence or one question | C2-2 page | L14-1 (1) | partly: C4-3 K2 (documents only) |
| 6 | N items of one kind are ONE question, one answer, exceptions named | C2-2 page | L14-1 (2) | no |
| 18 | never in a body: refusal ids, exit codes, raw HTML, traces, slash or plugin commands, settings paths | C2-2 page | L14-1 (3) | partly: RULES Text shown to a person (four kinds) |
| 19 | a row id explained at first mention | C2-2 page | L14-1 (4) | no |
| 21 | a stage name never alone | C2-2 page | L14-1 (5) | partly: C2-2 Delivers (pages only) |
| 23 | three worked examples | C2-2 page | L14-1 (9) | no |
| 71 | a gap known early is named at the first stop | C2-2 page | L14-1 (6) | partly: A5 sources table |
| 15 | three price lines, closed words | C2-2 page; C4-3 pointer | L14-1 (8); L14-4 | partly: C4-3 `options` cost (free text) |
| 41 | the price words per line (factory / you / story) | C2-2 page | L14-1 (8) | with TQ-15 |
| 16 | at least two options, different moves; no-change question is a message; own skip never offered | C2-2 page; C4-3 code half | L14-1 (7); L14-5 | partly: RULES Refusals and doors (own skip) |
| 17 | an option only with its executor named | C4-3 | L14-4, L14-5 | partly: RULES "everything decided has an executor"; C4-3 `executor` on answers |
| 38 | an answer nobody executes is not offered | C4-3 | L14-5 | with TQ-17 |
| 57 | every gap stop offers "go on without it", naming what stays unverified | C4-3 | L14-5 | partly: A28 (b) factory causes |
| 8 | environment gap answers: make it / I make it / I run it / accept | C4-3 | L14-5 | partly: C4-3 "an install on her side" (W-231) |
| 33 | the same, the old stand-gap card | C4-3 | L14-5 | with TQ-8 |
| 26 | "the factory does it" shows the exact command or change | C4-3 | L14-5 | no |
| 37 | a repository-write word read only alone; undo told | C4-3 | L14-5 | partly: RULES code reads offered tokens |
| 34 | accept always: project knowledge, "ask again" withdraws (W-234) | C4-3 | L14-5 | no |
| 48 | everything she decides in one message | C4-3 | L14-8 | partly: C4-3 `--batch` |
| 54 | repair and compute first; nothing computable asked after the answer | C4-3 | L14-8 | partly: frame 2c ORDER |
| 52 | no-option words re-asked only for scope, oracle, stand; else a remark shown before delivery | C4-3 (+C4-1, F1) | L14-7; F1-a | partly: C4-3 conductor V4 class; A28 (a) |
| 24 | a breaking question is still shown; breaks journaled, share a number | C4-3 (+C4-6, F1) | L14-8; F1-c | partly: RULES presence check; F13 (a) |
| 43 | a question names one person class; the table | C4-3 | L14-4 | partly: RULES names a table that exists nowhere (Grep, section 9) |
| 32 | "deliver with known gaps" over a verdict not yes | C4-3 | L14-6 | no |
| 44 | "approve" / "approve as is" over open items in her words | C4-3 | L14-6 | no (W-55's five outcomes stay) |
| 59 | delivery cannot go on -> closed question with prices, never a promise | C4-3 | L14-6 | partly: C3-7 item states |
| 60 | a bug found by reading code: file / not needed / prove it by a run | C4-3 | L14-6 | partly: A28 (d) G5.P |
| 46 | her request to change the factory is a finding; never offered an edit | -- | none | yes: RULES Refusals and doors ("a person's request to change the factory is written verbatim as a `factory_findings` row `kind: person_words`, and a person is never offered an edit of the factory (W-242)"); C4-1 conductor outline; C4-3 Delivers (W-242) and K9 |

Count: section 2 of the assessment heads "7 details" but its rows hold 6 ids (TQ-15, 41, 16, 17, 38, 57); the file's total 28 holds with 6 (7+6+5+5+4+1).

## 3. Part 2b passages (C2-2)

**L14-1** C2-2 Delivers, the questions rules (new bullet after the `questions`/`report`/`requirements` bullet). Old: "the unknown named (AR-27, AR-28)."
New: the Old, then a new bullet:
"- `questions`, rules of the person-questions topic (L-14; source lines: the old-path quote of each TQ row of `forge/specs/recon/carry/topic-person-questions.md` named in `forge/specs/recon/carry/topic-person-questions-assessment.md` sections 1-3; the person's agreements W-231..W-234): (1) the factory's own traffic -- hand-offs between stages, the journal, records, a tool's refusal to a role -- never reaches the person; she hears one sentence or one question (TQ-2); (2) several items of one kind are ONE question: one answer for all, the exceptions named (TQ-6); (3) never in a question's body, beside what RULES Text shown to a person lists: a refusal id, an exit code, raw HTML, a stack trace, a slash or plugin command, a settings path (TQ-18); (4) a row id is explained where it first appears: "TS-14 (the import size limit)" (TQ-19); (5) a stage name never stands alone: "the test plan (stage 3)" (TQ-21); (6) a gap known since onboarding or the first look (a missing stand, access, tool) is named at the first stop, asked with the understanding, never after stages ran on it; a question on which much depends may still be asked at any moment (TQ-71, W-232); (7) at least two options, each leading to a different move; a question where no option changes anything is not asked -- it is a report line; the factory's own skip is never offered for her to accept (TQ-16); (8) every option carries three price lines -- what the factory does, what is left to you, what happens to the story -- worded only from this closed list (W-233): the factory: nothing runs / a record only / a factory command runs, no agent works / one more session of <role> / <stages> run again / the conductor looks at it; you: nothing more / this answer / your work outside: <what> / checks left with you: <which>; the story: stays unverified: <what> / goes to the report as open / delivery ready / not ready / ready after your checks / waits / unchanged / not known; a cost nobody measured is one of these words, never a number (TQ-15, TQ-41); (9) `## Examples` holds three worked pairs, a weak text and its good form each: a question that names whose gap it is; options with their price lines; an answer at a stop that was not approval (TQ-23)."

**L14-2** C2-2 edges. Old: "no freeze commit yet -> the page is not written"
New: "a vocabulary no code reads (the price words of `questions`, W-233) -> the page is its one home, no data file holds a copy and no code checks it; a later code reader moves it to a data file in the same change; no freeze commit yet -> the page is not written"

**L14-3** C2-2 project differs. Old: "- project differs: forms of requirements, questions and report"
New: "- project differs: the question rules, the price words and the examples -> the factory's own stop language (C4-3 project differs), written in `chat_language` by the asker (A6); an example's tracker or runner -> an example only; forms of requirements, questions and report"

## 4. Part 3b passages (C4-3)

**L14-4** C4-3 Delivers, fields and the class table. Old: "common fields `id`, `form`, `text`, `tried`, `options` (each with cost to factory, person, story), `doc_ids`, `holds`, `addressee` (plan V8);"
New: "common fields `id`, `form`, `text`, `tried`, `class`, `options` (each with its `executor` and its cost to factory, person, story, worded from the closed price list of the `questions` craft page, W-233; no code check of the words), `doc_ids`, `holds`, `addressee` (plan V8); PERSON CLASSES, the one table of what only a person decides (`questions.yaml` `person_classes`, the table RULES Refusals and doors names): `access`, `requirement_intent`, `money`, `risk`, `outward_write`, `team_agreement`, `taste`, `stop_word`; a fixed form carries its class in its row (`approve`: `stop_word`; `bug_or_not`: `requirement_intent`), a `critical` or `conductor` question names one, `collect` names none (her own call, C4-9); a class not in the table -> asked as `other: <words>`, printed `class <words> not in the table: asked as other`, never refused; a `critical` with no class -> asked, the miss a shape break (below); a `conductor` question with no class -> C4-1's seam refusal and fallback;"

**L14-5** C4-3 Delivers, options. Old: "an install on her side stays an option (W-231)."
New: the Old, then: "OPTIONS (code's part; how to word them is the `questions` page's): every option names its `executor` (a stage id, `conductor`, `ask.py` or `person`) -- a fixed option in its `questions.yaml` row, a role-written one in the batch; a role-written option with none is not offered (`ask.py` prints `option <id> not offered: no executor` to the asker); a question left with fewer than two role-written options is refused: `refused: fewer than two moves; door: write it as a report line (a findings row), or name the executor of the missing move`; options a form or cause row fixes stand as written (A28's comparison rows offer `stop` alone). GO ON WITHOUT IT: every `critical` cause owned by `product`, `person` or `environment` carries the option `go_on_without` (executor the asking stage; its story line names what stays unverified; A29's `stand_busy` and `stand_unknown` included); on it the held rows get the asking stage's outcome `not_done` with the answer id as the reason, never a `passes` row, and the report shows them not proven; factory causes keep A28 (b)'s options. ENVIRONMENT GAP (W-231): cause row `env_missing` (owner `environment`, no ways owed): `factory_does` (the factory makes the shown change; offered only when the batch gives `change`, the exact command or diff -- the project's or the environment's, never a factory script -- and `undo`, how to reverse it, each shown on its own line; never in `mode: comparison|night`), `person_does` (she makes it; the held rows wait for her next answer), `person_runs` (she runs the case where the piece exists; reported not run here and left to her, P21), `go_on_without` labelled "accept: the case stays not passed and is reported so" (holds for this story to the end of the run, P5), `accept_always` (W-234: `ask.py` writes `knowledge.py add --scope project --source answer:<qid> --applies <the asking stage>` naming the gap and its subject, then acts as `go_on_without`; later stories receive the entry and do not ask while the subject is unchanged; her "ask again", confirmed by one question `about: knowledge:<entry id>` as the waiver's free-words road, writes an entry with `--supersedes`; never in `mode: comparison|night`); a stand raise keeps key `raise_permission` (C3-6). An option that makes the factory write into her repository (`factory_does` there, a commit, a stash) counts only from `--option <id>` or a reply that is its label alone: the conductor never classes free words into it, and the label inside a longer sentence is free words; the `undo` line stays in the answer row, and the report's "left to you" names the change with it."

**L14-6** C4-3 Delivers, G6.P, delivery and the bug draft without a run. Old: "`approve` (doc id; V4 options approved / fixes / partial / intent changed / stop);"
New: "`approve` (doc id; V4 options approved / fixes / partial / intent changed / stop; at G6.P, before any delivery, `approved` reads "approve" when the facts show nothing not proven, open or left to her and the verdict is ready, else "approve as is: deliver with the known gaps" -- the question names every open item it shows in its `rows`, so her answer is recorded over each with her words; the verdict stays as computed (an approval never turns `no` into `yes`) -- and `stop` reads "do not deliver: the report stays, nothing goes out"; a delivery that cannot go on after G6.P is a closed question, never a promise: cause `delivery_blocked` (owner `environment`), asked by the delivering performer for an item the destination closed (C3-7 state `refused`), options `retry` (after her fix), `go_on_without` ("do not deliver this item: it stays in the report with its reason"), `stop`; an `unknown` item keeps C3-7's recheck road, never a blind retry; a factory tool failing on the way is A28's `tool_error`, never offered as a choice; in `bug_or_not` a bug draft that rests on no run of its own (a `source_quote` only, A28 (d)) carries a third answer `prove_by_run` beside filing it and not needed: its row's V4 class is `fixes`, so the `reds` performer is relaunched with her words for that draft and it returns to G5.P with its run or `not repeatable: <why>`);"

**L14-7** C4-3 Delivers, free words. Old: "a free-words answer with no option -> V4 class by the conductor (C4-1), never guessed by code."
New: the Old, then: "Words that carry no option or class are followed up (one follow-up per answer, A28 (c); the chain bound is A28's) only when they change the scope, the oracle (what counts as right) or the stand, the follow-up naming the open part; any other such words are a REMARK: the conductor writes a `decisions` row `option: remark` naming the answer (C4-1), the words reach the executor verbatim with no rework of their own, and the G6.P message lists every remark of the story verbatim before its options; a blocking question answered by a remark alone stays open, its own decision followed up as A28 (a) says."

**L14-8** C4-3 one message per stop and shape advice (new bullet before Modes). Old: "- Modes: `live`: message printed for the session to show verbatim; wait measured (`stop_wait`)."
New: "- One message per stop: before a stop the factory repairs what is its own and computes every fact code can give (frame 2c ORDER: exit rules, critic, after_critic rules, then the stop); everything she decides there -- the stop's document and every open question due at it -- goes out in one `ask.py ask --batch` message, never one message per question; after her answer nothing is asked that could have been asked before the stop (the asker's rule, judged, no code check); a fact her answer itself brought may be asked. SHAPE ADVICE: before a message goes out `ask.py` runs the presence check of RULES Text shown to a person over its body (form-field names, factory paths, dispatch ids, internal row ids) and the `class` presence; the message goes out whatever it finds, never a refusal on wording (F13 (a)); the `docs_given` event of that message (K4) carries `form` and `shape_breaks` (the rule ids found, empty when none), so the share of breaking questions is counted from the journal (C4-6).
- Modes: `live`: message printed for the session to show verbatim; wait measured (`stop_wait`)."

**L14-9** C4-3 deps. Old: "- deps: C3-1, C3-5, C4-6 (`docs_given`); F1, F2, F13; N6, N7, N9 (no root question in comparison/night)."
New: "- deps: C3-1, C3-5, C3-6 (`knowledge.py add`, entries), C3-7 (item state `refused`), C4-6 (`docs_given`); F1, F2, F13; N6, N7, N9 (no root question in comparison/night)."

**L14-10** C4-3 keys. Old: "no option text of any form offers an edit of the factory."
New: the Old, then: " K10 a role-written option with no `executor` -> not offered, printed; one option left -> refused with its door; A28's comparison `stop`-only row -> asked; K11 `env_missing` -> its five options, `factory_does` only with `change` and `undo`; in comparison no `factory_does`, no `accept_always`; `accept_always` -> one project entry with `answer:<qid>` the next story receives; a confirmed "ask again" -> an entry with `--supersedes`; K12 the `factory_does` label inside a sentence -> free words; K13 G6.P with an open item -> "approve as is: deliver with the known gaps", items in `rows`; nothing open, verdict ready -> "approve"; K14 a `source_quote`-only draft offers `prove_by_run` -> `reds` relaunched for it; K15 a body with an internal row id -> shown, named in `shape_breaks`; class `frobnicate` -> `other`; K16 a remark -> a `decisions` row `option: remark`, listed at G6.P."

**L14-11** C4-3 edges. Old: "a revocation of a revoked pass -> no-op, named."
New: the Old, then: " A `factory_does` batch with `change` and no `undo` -> not offered, printed `option factory_does not offered: no undo`; an `accept_always` whose entry write fails -> the answer stays stored, the story goes on as `go_on_without`, the failed write printed (her answer is never lost); `delivery_blocked` in comparison or night -> never asked (no outward target, C3-7); a story that stops before G6.P -> its remarks stay as answer rows and `decisions` rows, shown at the next G6.P."

**L14-12** C4-3 test. Old: "battery on `--words` (empty, 64 KB/65 KB, non-UTF-8, quotes and newlines) | rule 11."
New: the Old, then "; rows {write option from a sentence, `accept_always` entry only from a tool-written answer and not in comparison, executor missing, one option left, fixed `stop`-only row asked, `env_missing` options x modes, supersede by "ask again", G6.P labels and `rows`, `prove_by_run`, shape breaks shown and journaled, class `other`, remark listed} | L-14; W-231, W-234."

**L14-13** C4-3 project differs. Old: "`comparison|night` -> no pass or outward option, the stop named in the report (Ж)."
New: the Old, then "; person classes and causes -> the factory's own table, a class or cause it lacks -> `other` (Д); price words -> the `questions` page's list, written in `chat_language` by the asker (A6); an environment change -> her choice among make it, I make it, I run it, accept, accept always (W-231, W-234), a stand raise by key `raise_permission`; what is open at delivery -> her "approve as is" over the named items; the destination -> `accept_target` (C3-7), unchanged."

**L14-14** C4-3 error direction. Old: "a free-words "stop asking me" unconfirmed; a performer's revocation."
New: the Old, then: " L-14 options, classes and remarks: toward asking and keeping her words -- a dropped option or a refused question is printed to the asker with its door, a fixed row is never dropped, a shape break never holds a message, a project entry exists only from a tool-written answer, a remark is listed at G6.P. Adversarial inputs: a performer's batch naming `executor: person` for a move nobody makes (offered; the page's rule and the critic judge it, residual named); a destructive `change` (shown verbatim with its `undo`, run only on her option alone; X5 and the hooks still guard the write); "yes, and commit it too" (free words: never `factory_does`); a performer's `found:` entry claiming "accept always" (ranked below her word, C3-6, and never counted as her answer)."

## 5. Clauses outside the two cards (only under fork F1 (a))

**F1-a** part3b C4-1 conductor outline, the producer of the remark row. Old: "judge an `other` reason or a free-words answer's V4 class)"
New: "judge an `other` reason or a free-words answer's V4 class, or a remark: words with no class that change neither scope, oracle nor stand, written as one `decisions` row `option: remark` naming the answer, C4-3)"

**F1-b** part3 C3-1 Delivers, the record fields of a question row. Old: "`empty-outcomes.yaml`: `kind`, `section`, `words` (one row per required section, AR-23)."
New: "`questions` (C4-3): typed fields `class` (`enum_from: factory/data/questions.yaml` `person_classes`; `other: <words>` accepted, never refused) and per option `executor`, `change`, `undo`. `empty-outcomes.yaml`: `kind`, `section`, `words` (one row per required section, AR-23)."
(Counted once in part3 by Grep.)

**F1-c** part3b C4-6 dashboard, the reader of `shape_breaks`. Old: "docs given (count, bytes)"
New: "docs given (count, bytes; for `ask.py` messages the share whose `shape_breaks` is not empty, by form)"

## 6. Readers

No readers list was attached to the brief; the list below is mine. Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS` (`forge/` less `forge/specs/`, `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md`), pattern `(?i)spec-part2b|spec-part3b|questions\.yaml|craft/questions|ask\.py|conductor\.md`: 19 hits in 2 files (`forge/board/plan.json` 17: card -> source file; `forge/refs.json` 2: legacy token rows of part2b and part3b); 0 in the other roots (control: the same call finds `forge/`'s 19). New names `person_classes|env_missing|delivery_blocked|prove_by_run|go_on_without|accept_always|shape_breaks`: 0 hits repo-wide (control: `fixes / partial` in the same call, 1 hit in part3b).

| file changed | reader | answer |
|---|---|---|
| part2b, part3b (spec text) | `forge/board/plan.json` | unchanged: no card added or renamed |
| part2b, part3b | `forge/refs.json` legacy rows | unchanged: no legacy token removed; new tokens are existing card ids (A6, A28, A29, C3-6, C3-7, C4-1, C4-6, C4-9) and L-14 (one row in `forge/worklist.yaml`) |
| part2b, part3b | `forge/board/check_coverage.py` | unchanged: headings untouched |
| `factory/data/questions.yaml` (C4-3) | `ask.py` (C4-3) | changes: this draft |
| | `factory/craft/conductor.md` (C4-1) | changes in F1-a (remark); classes free words from the options as before |
| | `run_stage.py` (C4-1) at `at_stop` | unchanged: G6.P ids keep their V4 moves (labels only); `prove_by_run`'s row carries V4 class `fixes`; critical options move by A28 (a) and frame 2a `held` |
| | `run_stage.py` raising `cut`, `tool_error`, `stand_busy`, `stand_unknown` (A1, A28, A29) | factory rows unchanged; A29's environment rows gain `go_on_without` only by F2 (a) |
| question row in the record (C3-1 schema) | `record.py` | changes in F1-b (`class`, option `executor`, `change`, `undo`) |
| | `docs_build.py facts` (C3-5) | unchanged: "Open questions" reads questions as before; remarks are in the G6.P message, not the facts |
| `docs_given` event (C4-6 journal) | `dashboard.py` (C4-6) | changes in F1-c; `journal.py write --json` takes the two fields as written |
| knowledge entries | `knowledge.py add` / `applicable` (C3-6) | unchanged tool; new caller `ask.py`; each entry owes the receiving stage an X7 outcome row per story |
| `factory/craft/questions.md` (C2-2) | `context.py` craft sets (C3-2; A31: `sources`, `plan`, `tests`, `reds`), critics G3/G4 (F12) | unchanged reading; the page grows by nine rules (start load, RULES Writing factory code: added tersely) |
| report "left to you" (C3-5) | the report performer, critic G6.C | unchanged item; it names a change the factory made with its `undo` and a case she runs herself |

Blind spots of the readers search (`.claude/agents/critic.md`, Review form and plan gate): transitive readers -- performers and `run_stage.py` reach `questions.yaml` only through `ask.py` (named above); built path or name -- `templates/<chat_language>/` per form: the new causes are role-asked with a rows file (A6), a code-built form without a template keeps A6's `template_missing` road; pinned value -- the V4 option list "approved / fixes / partial / intent changed / stop" stays (`fixes / partial`: 1 hit, part3b), `follow_up_max` 2 stays, gate count 45 stays; short stem -- `class` is a common word, owes nothing; prose out of scope -- the plan's V4 and W-55's open line (five outcomes kept); stale base -- `base d860a4a is origin/main`: environment check is outside this role's tools -- a tier with Bash is needed (HEAD here is 5fd7bfe, header line).

## 7. Forks

- **F1** (TQ-52, TQ-24; the producer and reader rules). The remark needs its producer in the conductor outline (C4-1), the new question fields need the record schema (C3-1), the "share is a number" needs a dashboard reader (C4-6) -- three cards outside the brief's C2-2/C4-3/RULES. (a) Apply F1-a..F1-c as written (recommended: three one-clause edits, part3b and part3, applying group B; nothing implied). (b) Land only the two cards now, the three clauses on phase 5's amended-by pass (cost: until then a producer and two readers exist only by implication, which the one-road rule counts as a spec defect). (c) Drop the conductor row: `ask.py` lists every no-option answer at G6.P (cost: answers that already moved work are listed too; F1-b, F1-c still needed).
- **F2** (TQ-57 against A29's applied option lists). A29 gives `stand_busy` ("wait 30 minutes more / the holder is gone: release / stop") and `stand_unknown` their options. (a) The general rule covers them: both gain `go_on_without` (recommended: TQ-57's reason, she is never locked in; checks needing the stand become `not_done`). (b) Causes whose row fixes its options keep them (cost: two environment stops with no way past but waiting or stopping). Text: L14-5 is written for (a); (b) replaces "A29's `stand_busy` and `stand_unknown` included" by "a cause row that fixes its options keeps them".
- **F3** (TQ-16, TQ-17 as code). The ledger proposed refusing a question with fewer than two options; the assessment's TQ-24 reason is that code never hinders acting. (a) Refuse with a door the asker holds (recommended: such a question asks her nothing; a door-naming refusal is no block, RULES Universality); a role-written option with no executor is dropped with a printed line. (b) Advice only: asked, counted as a shape break (cost: empty questions reach her; TQ-16 and TQ-38 kept only as page rules). Text: L14-5 and K10 are written for (a); (b) replaces the refusal clause by "is asked, the miss a shape break" and K10's "refused with its door" by "asked, named in `shape_breaks`".

No fork on a contradiction with an owner word: W-231 (the factory may do it on her word), W-232 (asked with the understanding, any time when much depends), W-233 (price words on the page), W-234 (project fact, story decision to run end), W-242 (TQ-46, applied) are each kept as written.

## 8. Small choices closed

1. The class field is `class` and the table `person_classes` (RULES and C4-1 already say "class"; the assessment's "kind" is the same thing).
2. `collect` names no class: the collector's two questions ask her words about the factory, at her own call (C4-9).
3. "approve as is" and "deliver with the known gaps" are one label of `approved` at G6.P, and "do not deliver" the label of `stop`: no new option id, so `run_stage.py` moves as before.
4. "retry" sits on the delivery-failure question (TQ-59's ledger list), not at G6.P, where nothing has been sent yet.
5. `delivery_blocked` covers only `refused` items: C3-7 forbids a blind retry of an `unknown` one.
6. `prove_by_run` only for drafts resting on no run (a source quote): drafts with a run marked "by the agent's word, no proof" keep W-383's road.
7. Page rules carry their TQ ids in plain text; no new id form for `pages_check.py` (C2-1 accepts `refs:`, `slices:`, `amend:` only).
8. The undo of a change made on her word is shown in the option before acting and named in "left to you" after: no new facts item.
9. `env_missing` owes no ways (A28 K6: an `environment` cause asks with no `tried`).

## 9. Trail

Read: the assessment whole; the ledger whole; the apply brief; seams U1-U33 whole; the p2f draft (passage form); part2b C2-1, C2-2 whole; part3b C4-1, C4-2, C4-3 whole, C4-6 Delivers; part3 C3-1 Delivers, C3-6 (keys, entries, CLI), C3-7 whole; part4 A3-A6; part5 A25 Delivers; part6 A26 ANSWERS line; part8 A28 whole, A29 (a)-(b); part10 A31 whole; frame axes 1-13, P13 line, 2a table, 2b, 2c fields, 2d, F13, G6.P row; `factory/RULES.md` whole; `forge/PRINCIPLES.md` P5; W-24, W-55, W-214, W-229..W-243, W-377 in `forge/owner-words.yaml`; L-14 in `forge/worklist.yaml`; `forge/tools/refs.py` head and patterns; `forge/tools/dispatch.py` READER_ROOTS; `.claude/agents/critic.md` blind-spot line; `.git/HEAD`, `.git/logs/HEAD`.

Searches (Grep, case-insensitive where marked; each negative with a positive control of the same call):
- every Old of sections 3-5: 1 hit each (part2b: 4 patterns in one call; part3b: 5 + 8 patterns in two calls; part3 F1-b anchor: 1 hit).
- `(?i)go on without|deliver with known gaps|approve as is|prove it by a run|by a run\b|one answer for all|exceptions named|at least two options|nothing runs|a record only|cost words|price words` over spec parts: only "by a run" (part4, another sense) and "cost words" (part 8's check row) -- the control is those two hits.
- `(?i)known gaps|over every open|open items|not deliver|do_not_deliver|cannot deliver|delivery (is )?impossible`: only part2b's "open items" (control).
- `(?i)requirement intent|person-owned table|person_owned|team agreement|...` outside recon: RULES "person-owned table" and COORDINATOR (another sense): the table exists nowhere (control: RULES hit).
- `(?i)end of the run|accept always|ask again|raise_permission`: C3-6 `raise_permission`, part3b and part8 "ask again" (other sense); no accept-always road.
- `questions\.yaml` in specs: 28 hits, 12 files (readers walked in section 6).
- readers search and new names: section 6.
- `(?i)form-field|internal names|text check|outgoing|F13`: F13 (a) in the frame, no outgoing-text check in C4-3.

Not done: no shell -- `wc -c` and `python -B forge/tools/refs.py check` are the Lead's; no git command. Old quotes may shift by critics t-9659 (part3b) and t-9660 (part2b): each Old is a whole clause, quoted long enough to stay unique.

## 10. Lead rulings on the forks (08.12.2026; decided by the Lead, the owner may cancel)

- F1: (a) -- the three one-clause edits F1-a..F1-c land with the two cards (one road: a producer and its readers in the text, not by implication).
- F2: (a) -- A29's `stand_busy` and `stand_unknown` gain `go_on_without`; checks needing the stand become `not_done` (the person is never locked in).
- F3: (a) -- a question with fewer than two options is refused with a door the asker holds; a role-written option with no executor is dropped with a printed line.
