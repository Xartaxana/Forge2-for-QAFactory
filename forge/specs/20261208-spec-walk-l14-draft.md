# Spec walk L-14: 28 person-questions details into C2-2, C4-3, RULES -- designer draft r2 (t-9661, t-9671; 08.12.2026)

## Revision r2

By review t-9668 (`forge/specs/reviews/20261208-spec-walk-l14-review.md`); rulings F1-F3 (a) stand. Full rewrite (section 1 touched).
- 1 -> executor in every fixed option; K10 -> L14-5, L14-6, L14-10
- 2 -> held checks closed by the frame 2c reason, by the asking stage's performer -> L14-5, section 9 F2
- 3a -> `person_does`: `ask.py` writes a follow-up at once -> L14-5, K11
- 3b -> `person_runs`: the performer sets `executable_where` -> L14-5, K11
- 3c -> the report undo claim dropped -> L14-5, choice 8
- 4 -> G6.P label, `rows`, remarks by `ask.py` -> L14-6, L14-7, section 6
- 5 -> A29 (b), (c) and K4 carry `go_on_without`; no-lease relaunch -> F2-a..F2-c, fork F4
- 6 -> `project differs:` / `free agent:` for C4-1, C3-1, C4-6, A29 -> section 1
- 7 -> "approve" only over empty gap lists and verdict `yes`; regression handover no gap -> L14-6, K13
- 8 -> one batch, an entry per question with its own `form` -> L14-8, K17
- 9 -> an explained row id no break; tokens from existing tables; "plugin paths" -> L14-8, K15
- 10 -> no `enum_from`: `class` as text, as A28's `cause` -> F1-b, sections 1, 6, choice 10
- 11 -> `--text`, `--by` added -> L14-5
- 12 -> taken: no role name in price words -> L14-1 (8), choice 12

Olds counted with Grep in the working tree at dd7906d (284e587 plus a journal commit, `.git/logs/HEAD`): 20 Olds, 1 hit each in its target. U1-U33 bind (U5, U29, U32 kept). No heading, card id or gate row changes (45 untouched).

## 1. Scope, invariants, variety, checks

Scope: 27 of 28 details land in C2-2 (part2b: 10 ids) and C4-3 (part3b: 17 ids); TQ-46 is already applied (RULES Refusals and doors, C4-1 outline, C4-3 K9): `factory/RULES.md` gets no edit. Outside the two cards (section 5): C4-1, C3-1, C4-6 (F1 (a)) and A29 (F2 (a)).

Frame invariants touched and how kept: P9 (no internal names: the page widens the banned list, code advice only, F13 (a); no role name in price words); P13 (`go_on_without` is never a `passes` row; a write into her repository runs only on her option alone); P5 with W-234 (a story decision holds to the run's end; an accepted environment fact lives in project knowledge); P22 (free words to the conductor, code reads offered tokens only); P21 (what she runs herself is left to her, named); AR-27 (approval never turns a verdict into `yes`; an unknown delivery stays `unknown`); D-38 (G6.P never waived: labels only).

`factory/RULES.md` lines touched (none edited; each change check in the C4-3 test rows):
- Text shown to a person: offered tokens only; the presence check -> `ask.py` advice over token lists from existing tables, the message always goes out (row "shape breaks shown and journaled").
- Refusals and doors: a factory reason is never a choice; the "person-owned table" gets its home (`questions.yaml` `person_classes`); environment options on `environment` causes only, factory causes keep A28 (b); each new refusal names a door the asker holds (rows "one option left", "executor missing").
- Contracts between code and roles: no phrase list reads her words (the remark is the conductor's judgment); a write option counts only from its id (row "write option from a sentence").
- Universality: a class or cause the table lacks -> `other`, never refused; `project differs:` / `free agent:` below.
- Closed variety lives in data: `person_classes` has one reader (`ask.py`; `record.py` stores `class` as text); the price words have no code reader (W-233): their home is the page.
- Continuity: producers -- `class`, `executor`, `change`, `undo`: the asker or the row; the entry, the follow-up, `shape_breaks`, the G6.P label, `rows`, remarks: `ask.py`; `option: remark`: the conductor; `executable_where`, closing reasons: the asking stage's performer; the no-lease relaunch: `run_stage.py`; readers in section 6.
- One artifact, one writer: knowledge entries only through `knowledge.py`; question rows only through `ask.py`.

Variety walk (frame section 1 axes): 6 -- touched: G6.P labels, `delivery_blocked`; destination and form stay key `accept_target` (C3-7); 7 -- touched: environment options (make it / I make it / I run it / accept / accept always); a busy or unknown stand gains "go on without it"; a stand raise stays key `raise_permission`; 9 -- touched: forms, options, classes; unknown class or cause -> `other`; 10 -- not touched: price words in `chat_language` by the asker (A6); 1-5, 8, 11-13 -- not touched: no value read differently. narrows: none.

Checks added or altered (owner served, class):

| check | card | owner | class |
|---|---|---|---|
| a role-written option with no `executor` is not offered; every fixed option names one | C4-3 | data | presence |
| fewer than two role-written options -> refused with a door (F3) | C4-3 | data | presence |
| `factory_does` offered only with `change` and `undo` | C4-3 | data | presence |
| a write into her repository counts only from `--option` or its label alone | C4-3 | data | safety (P13) |
| `accept_always` entry only from a tool-written answer; none in comparison or night | C4-3 | data | safety (P13) |
| outgoing text shape advice, journaled, never a refusal | C4-3 | data | shape |
| `class` a table row or `other` | C4-3 | data | shape |
| G6.P label from the facts lists and verdict; their items in `rows` | C4-3 | data | presence |
| two options make different moves; nothing asked after the answer that was computable before; price words true | C2-2, C4-3 | judgment (the asker; the critic per C2-2 K2; the Lead per part 8's cost-words row) | judgment (P27) |
| remark or follow-up | C4-3, C4-1 (F1) | judgment (the conductor; the person reads every remark at G6.P) | judgment (P27) |
| which held checks need the missing thing on `go_on_without` | C4-3, A29 | judgment (the performer; the critic at its gate) | judgment (P27) |

Error direction and adversarial inputs (new roles of `ask.py`, the conductor and `run_stage.py`): L14-14.

`project differs:` -- C2-2: L14-3; C4-3: L14-13; C4-1 (F1-a), C3-1 (F1-b), C4-6 (F1-c): n/a -- package-internal (a remark row, typed question fields, a dashboard share; the class list is C4-3's); A29 (F2-a..F2-c): a busy or unknown stand -> her option to go on without it where the cause is `environment`; comparison and night stop as before (Ж). `free agent:` -- C2-2, C4-3 unchanged (the pages add craft a free agent lacks; it keeps no typed answer; the new options keep her choices typed, her words whole); C4-1, C3-1, C4-6, A29 unchanged (a free agent keeps no remark row, typed field, dashboard or lease).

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
| 17 | an option only with its executor named | C4-3 | L14-4, L14-5, L14-6 | partly: RULES "everything decided has an executor"; C4-3 `executor` on answers |
| 38 | an answer nobody executes is not offered | C4-3 | L14-5 | with TQ-17 |
| 57 | every gap stop offers "go on without it", naming what stays unverified | C4-3; A29 | L14-5; F2-a..F2-c | partly: A28 (b) factory causes |
| 8 | environment gap answers: make it / I make it / I run it / accept | C4-3 | L14-5 | partly: C4-3 "an install on her side" (W-231) |
| 33 | the same, the old stand-gap card | C4-3 | L14-5 | with TQ-8 |
| 26 | "the factory does it" shows the exact command or change | C4-3 | L14-5 | no |
| 37 | a repository-write word read only alone; undo told | C4-3 | L14-5 | partly: RULES code reads offered tokens |
| 34 | accept always: project knowledge, "ask again" withdraws (W-234) | C4-3 | L14-5 | no |
| 48 | everything she decides in one message | C4-3 | L14-8 | partly: C4-3 `--batch` |
| 54 | repair and compute first; nothing computable asked after the answer | C4-3 | L14-8 | partly: frame 2c ORDER |
| 52 | no-option words re-asked only for scope, oracle, stand; else a remark shown before delivery | C4-3 (+C4-1, F1) | L14-6, L14-7; F1-a | partly: C4-3 conductor V4 class; A28 (a) |
| 24 | a breaking question is still shown; breaks journaled, share a number | C4-3 (+C4-6, F1) | L14-8; F1-c | partly: RULES presence check; F13 (a) |
| 43 | a question names one person class; the table | C4-3 | L14-4 | partly: RULES names a table that exists nowhere (Grep, trail) |
| 32 | "deliver with known gaps" over a verdict not yes | C4-3 | L14-6 | no |
| 44 | "approve" / "approve as is" over open items in her words | C4-3 | L14-6 | no (W-55's five outcomes stay) |
| 59 | delivery cannot go on -> closed question with prices, never a promise | C4-3 | L14-6 | partly: C3-7 item states |
| 60 | a bug found by reading code: file / not needed / prove it by a run | C4-3 | L14-6 | partly: A28 (d) G5.P |
| 46 | her request to change the factory is a finding; never offered an edit | -- | none | yes: RULES Refusals and doors (the W-242 sentence, quote checked by t-9668); C4-1 conductor outline; C4-3 Delivers and K9 |

Count: the assessment's section 2 heads "7 details" but holds 6 ids; its total 28 holds with 6 (7+6+5+5+4+1).

## 3. Part 2b passages (C2-2)

**L14-1** C2-2 Delivers, the questions rules (new bullet after the `questions`/`report`/`requirements` bullet). Old: "the unknown named (AR-27, AR-28)."
New: the Old, then a new bullet:
"- `questions`, rules of the person-questions topic (L-14; sources: the old-path quote of each TQ row of `forge/specs/recon/carry/topic-person-questions.md`; W-231..W-234): (1) the factory's own traffic -- hand-offs between stages, the journal, records, a tool's refusal to a role -- never reaches the person; she hears one sentence or one question (TQ-2); (2) several items of one kind are ONE question: one answer for all, the exceptions named (TQ-6); (3) never in a question's body, beside what RULES Text shown to a person lists: a refusal id, an exit code, raw HTML, a stack trace, a slash or plugin command, a settings path (TQ-18); (4) a row id is explained where it first appears: "TS-14 (the import size limit)" (TQ-19); (5) a stage name never stands alone: "the test plan (stage 3)" (TQ-21); (6) a gap known since onboarding or the first look (a missing stand, access, tool) is named at the first stop, asked with the understanding, never after stages ran on it; a question on which much depends may still be asked at any moment (TQ-71, W-232); (7) at least two options, each leading to a different move; a question where no option changes anything is not asked -- it is a report line; the factory's own skip is never offered for her to accept; an option is written only when the asker can say who acts on it (TQ-16, TQ-17, TQ-38; D-39); (8) every option carries three price lines -- what the factory does, what is left to you, what happens to the story -- worded only from this closed list (W-233): the factory: nothing runs / a record only / a factory command runs, no agent works / one more pass by the factory (<what>) / <stages> run again / the factory reviews it itself; you: nothing more / this answer / your work outside: <what> / checks left with you: <which>; the story: stays unverified: <what> / goes to the report as open / delivery ready / not ready / ready after your checks / waits / unchanged / not known; a cost nobody measured is one of these words, never a number; no factory role name stands in a price line (TQ-15, TQ-41, P9); (9) `## Examples` holds three worked pairs, a weak text and its good form each: a question that names whose gap it is; options with their price lines; an answer at a stop that was not approval (TQ-23)."

**L14-2** C2-2 edges. Old: "no freeze commit yet -> the page is not written"
New: "a vocabulary no code reads (the price words of `questions`, W-233) -> the page is its one home, no data file holds a copy and no code checks it; a later code reader moves it to a data file in the same change; no freeze commit yet -> the page is not written"

**L14-3** C2-2 project differs. Old: "- project differs: forms of requirements, questions and report"
New: "- project differs: the question rules, the price words and the examples -> the factory's own stop language (C4-3 project differs), written in `chat_language` by the asker (A6); an example's tracker or runner -> an example only; forms of requirements, questions and report"

## 4. Part 3b passages (C4-3)

**L14-4** C4-3 Delivers, fields and the class table. Old: "common fields `id`, `form`, `text`, `tried`, `options` (each with cost to factory, person, story), `doc_ids`, `holds`, `addressee` (plan V8);"
New: "common fields `id`, `form`, `text`, `tried`, `class`, `options` (each with its `executor` and its cost to factory, person, story, worded from the closed price list of the `questions` craft page, W-233; no code check of the words), `doc_ids`, `holds`, `addressee` (plan V8); PERSON CLASSES, the one table of what only a person decides (`questions.yaml` `person_classes`, the table RULES Refusals and doors names): `access`, `requirement_intent`, `money`, `risk`, `outward_write`, `team_agreement`, `taste`, `stop_word`; a fixed form carries its class in its row (`approve`: `stop_word`; `bug_or_not`: `requirement_intent`), a `critical` or `conductor` question names one, `collect` names none (her own call, C4-9); a class not in the table -> asked as `other: <words>`, printed `class <words> not in the table: asked as other`, never refused; a `critical` with no class -> asked, the miss a shape break (below); a `conductor` question with no class -> C4-1's seam refusal and fallback;"

**L14-5** C4-3 Delivers, options. Old: "an install on her side stays an option (W-231)."
New: the Old, then: "OPTIONS (code's part; wording is the `questions` page's): every option names its `executor` -- a stage id (its performer, relaunched with the answer, C4-1's relaunch block), `run_stage.py` (a move such as `stopped`), `ask.py`, `conductor` or `person` -- a fixed option in its `questions.yaml` row, a role-written one in the batch; a role-written option with none is not offered (`ask.py` prints `option <id> not offered: no executor` to the asker); a question left with fewer than two role-written options is refused: `refused: fewer than two moves; door: write it as a report line (a findings row), or name the executor of the missing move`; options a form or cause row fixes stand as written (A28's comparison rows offer `stop` alone). GO ON WITHOUT IT: every `critical` cause owned by `product`, `person` or `environment` carries the option `go_on_without` (executor the asking stage; its story line names what stays unverified; A29 (b) `stand_busy` and (c) `stand_unknown` owned by `environment` included); on it the asking stage's performer, relaunched with the answer, closes each held check or obligation needing what is missing by the frame 2c reason "person decided not to check" (words: the answer id and what stays unverified), an X4 place by `outcome: not_done` (A26), never a `passes` row; the other held rows go on (C4-1 `held`); factory causes keep A28 (b)'s options. ENVIRONMENT GAP (W-231): cause row `env_missing` (owner `environment`, no ways owed): `factory_does` (executor the asking stage: its performer runs the shown `change` verbatim; offered only when the batch gives `change`, the exact command or diff -- the project's or the environment's, never a factory script -- and `undo`, how to reverse it, each on its own line; never in `mode: comparison|night`), `person_does` (executor `person`: she makes it; `ask.py` at once writes the follow-up `follows: <qid>`, unsettled "waiting for your change", options `done` (executor the asking stage) and `go_on_without`, so the held rows wait on a question she can answer, A28 (a)), `person_runs` (executor the asking stage: its performer sets each held check's `executable_where` to her place: not run here, left to her, C4-4, C3-5 Left to you; P21), `go_on_without` labelled "accept: the case stays not passed and is reported so" (holds for this story to the end of the run, P5), `accept_always` (executor `ask.py`, W-234: it writes `knowledge.py add --text "<gap>: <subject>" --source answer:<qid> --by ask.py --applies <the asking stage> --scope project`, then the asking stage acts as on `go_on_without`; later stories receive the entry and do not ask while the subject is unchanged; her "ask again", confirmed by one question `about: knowledge:<entry id>` as the waiver's free-words road, writes an entry with `--supersedes`; never in `mode: comparison|night`); a stand raise keeps key `raise_permission` (C3-6). An option that makes the factory write into her repository (`factory_does` there, a commit, a stash) counts only from `--option <id>` or a reply that is its label alone: the conductor never classes free words into it, and the label inside a longer sentence is free words; the `undo` line stays in the answer row."

**L14-6** C4-3 Delivers, G6.P, delivery and the bug draft without a run. Old: "`approve` (doc id; V4 options approved / fixes / partial / intent changed / stop);"
New: "`approve` (doc id; V4 options approved / fixes / partial / intent changed / stop; at G6.P, before any delivery, `ask.py ask --form approve` reads the facts (`docs_build.py facts`, C3-5) and the story's live `decisions` rows `option: remark` (`record.py`): `approved` reads "approve" when the verdict is `yes` and Not proven, Open questions, rows awaiting the person's decision and "awaiting your word" are empty (the standing regression handover in Left to you is no known gap), else "approve as is: deliver with the known gaps"; `rows` names every item of those lists, her answer recorded over each with her words; every remark printed verbatim before the options; the verdict stays as computed (an approval never turns `no` into `yes`); `stop` reads "do not deliver: the report stays, nothing goes out"; a delivery that cannot go on after G6.P is a closed question, never a promise: cause `delivery_blocked` (owner `environment`), asked by the delivering performer for an item the destination closed (C3-7 state `refused`), options `retry` (after her fix; executor the delivering performer), `go_on_without` ("do not deliver this item: it stays in the report with its reason"; executor the delivering performer, the row left `refused`), `stop` (executor `run_stage.py`); an `unknown` item keeps C3-7's recheck road, never a blind retry; a factory tool failing on the way is A28's `tool_error`, never offered as a choice; in `bug_or_not` a bug draft that rests on no run of its own (a `source_quote` only, A28 (d)) carries a third answer `prove_by_run` (executor `reds`) beside filing it and not needed: its row's V4 class is `fixes`, so the `reds` performer is relaunched with her words for that draft and it returns to G5.P with its run or `not repeatable: <why>`);"

**L14-7** C4-3 Delivers, free words. Old: "a free-words answer with no option -> V4 class by the conductor (C4-1), never guessed by code."
New: the Old, then: "Words that carry no option or class are followed up (one follow-up per answer, A28 (c); the chain bound is A28's) only when they change the scope, the oracle (what counts as right) or the stand, the follow-up naming the open part; any other such words are a REMARK: the conductor writes a `decisions` row `option: remark` naming the answer (C4-1), the words reach the executor verbatim with no rework of their own, and the G6.P question prints every remark of the story verbatim (`ask.py`, above); a blocking question answered by a remark alone stays open, its own decision followed up as A28 (a) says."

**L14-8** C4-3 one message per stop and shape advice (new bullet before Modes). Old: "- Modes: `live`: message printed for the session to show verbatim; wait measured (`stop_wait`)."
New: "- One message per stop: before a stop the factory repairs what is its own and computes every fact code can give (frame 2c ORDER: exit rules, critic, after_critic rules, then the stop); everything she decides there -- the stop's document and every open question due at it -- goes out in one `ask.py ask --batch` call: the batch holds one entry per question, each with its own `form` (an entry's `form` over `--form`), one question row each, one message, one `docs_given` event; after her answer nothing is asked that could have been asked before the stop (the asker's rule, judged, no code check); a fact her answer itself brought may be asked. SHAPE ADVICE: before a message goes out `ask.py` runs the presence check of RULES Text shown to a person over its body -- form-field names (`record-schema.yaml` `fields`), plugin paths (the factory package's root), dispatch ids (the story journal's `launch` ids), internal row ids (a `record-schema.yaml` `prefix` with its number) not explained at first mention (an id followed by its words in brackets is no break, the `questions` page) -- each token list from its existing table, never a second pattern list; and the `class` presence; the message goes out whatever it finds, never a refusal on wording (F13 (a)); the `docs_given` event of that message (K4) carries `form` and `shape_breaks` (the rule ids found, empty when none), so the share of breaking questions is counted from the journal (C4-6).
- Modes: `live`: message printed for the session to show verbatim; wait measured (`stop_wait`)."

**L14-9** C4-3 deps. Old: "- deps: C3-1, C3-5, C4-6 (`docs_given`); F1, F2, F13; N6, N7, N9 (no root question in comparison/night)."
New: "- deps: C3-1, C3-5 (facts read at G6.P), C3-6 (`knowledge.py add`, entries), C3-7 (item state `refused`), C4-4 (`executable_where`), C4-6 (`docs_given`); F1, F2, F13; N6, N7, N9 (no root question in comparison/night)."

**L14-10** C4-3 keys. Old: "no option text of any form offers an edit of the factory."
New: the Old, then: " K10 a role-written option with no `executor` -> not offered, printed; one option left -> refused with its door; A28's comparison `stop`-only row -> asked; every fixed option (the A28, A29 and L-14 rows) names its executor in its row; K11 `env_missing` -> five options, `factory_does` only with `change` and `undo`; in comparison no `factory_does`, no `accept_always`; `accept_always` -> one project entry with `answer:<qid>` the next story receives; a confirmed "ask again" -> an entry with `--supersedes`; `person_does` -> a follow-up `follows: <qid>` at once; `person_runs` -> the held checks' `executable_where` set, listed in Left to you; `go_on_without` -> each held check closed by "person decided not to check" with the answer id, no `passes` row; K12 the `factory_does` label inside a sentence -> free words; K13 G6.P with an open or "awaiting your word" item -> "approve as is: deliver with the known gaps", items in `rows`; only the regression handover left, verdict `yes` -> "approve"; two remarks -> both printed verbatim; K14 a `source_quote`-only draft offers `prove_by_run` -> `reds` relaunched for it; K15 a body with an unexplained row id -> shown, named in `shape_breaks`; "TS-14 (the import size limit)" -> no break; class `frobnicate` -> `other`; K16 a remark -> a `decisions` row `option: remark`, printed at G6.P; K17 G3.P `approve` plus two `critical` entries in one batch -> three question rows, one message, one `docs_given` event."

**L14-11** C4-3 edges. Old: "a revocation of a revoked pass -> no-op, named."
New: the Old, then: " A `factory_does` batch with `change` and no `undo` -> not offered, printed `option factory_does not offered: no undo`; an `accept_always` whose entry write fails -> the answer stays stored, the story goes on as `go_on_without`, the failed write printed (her answer is never lost); `delivery_blocked` in comparison or night -> never asked (no outward target, C3-7); a story that stops before G6.P -> its remarks stay as answer rows and `decisions` rows, printed at the next G6.P."

**L14-12** C4-3 test. Old: "battery on `--words` (empty, 64 KB/65 KB, non-UTF-8, quotes and newlines) | rule 11."
New: the Old, then "; rows {write option from a sentence, `accept_always` entry only from a tool-written answer and not in comparison, executor missing, every fixed option's executor, one option left, fixed `stop`-only row asked, `env_missing` options x modes, `person_does` follow-up, `person_runs` place set, `go_on_without` closed by the reason, supersede by "ask again", G6.P labels, `rows` and remarks, `prove_by_run`, one batch of three forms, shape breaks shown and journaled, explained row id no break, class `other`} | L-14; W-231, W-234."

**L14-13** C4-3 project differs. Old: "`comparison|night` -> no pass or outward option, the stop named in the report (Ж)."
New: the Old, then "; person classes and causes -> the factory's own table, a class or cause it lacks -> `other` (Д); price words -> the `questions` page's list, written in `chat_language` by the asker (A6); an environment change -> her choice among make it, I make it, I run it, accept, accept always (W-231, W-234), a stand raise by key `raise_permission`; what is open at delivery -> her "approve as is" over the named items; the destination -> `accept_target` (C3-7), unchanged."

**L14-14** C4-3 error direction. Old: "a free-words "stop asking me" unconfirmed; a performer's revocation."
New: the Old, then: " L-14 options, classes and remarks: toward asking and keeping her words -- a dropped option or a refused question is printed to the asker with its door, a fixed row is never dropped, a shape break never holds a message, a project entry exists only from a tool-written answer, a remark is printed at G6.P, "approve" only over empty gap lists. Adversarial inputs: a performer's batch naming `executor: person` for a move nobody makes (offered; the page's rule and the critic judge it, residual named); a destructive `change` (shown verbatim with its `undo`, run only on her option alone; X5 and the hooks still guard the write); "yes, and commit it too" (free words: never `factory_does`); a performer's `found:` entry claiming "accept always" (ranked below her word, C3-6, never her answer); a performer closing on `go_on_without` a check that needs nothing missing (a named reason the critic reads, residual named)."

## 5. Clauses outside the two cards (F1 (a), F2 (a))

**F1-a** part3b C4-1 conductor outline (remark producer). Old: "judge an `other` reason or a free-words answer's V4 class)"
New: "judge an `other` reason or a free-words answer's V4 class, or a remark: words with no class that change neither scope, oracle nor stand, written as one `decisions` row `option: remark` naming the answer, C4-3)"

**F1-b** part3 C3-1 Delivers (question row fields). Old: "`empty-outcomes.yaml`: `kind`, `section`, `words` (one row per required section, AR-23)."
New: "`questions` (C4-3): fields `class` (text: a `person_classes` row id or `other: <words>`, written and checked by `ask.py` as A28's `cause` is) and per option `executor`, `change`, `undo`. `empty-outcomes.yaml`: `kind`, `section`, `words` (one row per required section, AR-23)."

**F1-c** part3b C4-6 dashboard (`shape_breaks` reader). Old: "docs given (count, bytes)"
New: "docs given (count, bytes; for `ask.py` messages the share whose `shape_breaks` is not empty, by form)"

**F2-a** part8 A29 (b), the `stand_busy` options. Old: ""wait 30 minutes more" / "the holder is gone: release" / "stop"; comparison/night -> `stopped`, named."
New: ""wait 30 minutes more" / "the holder is gone: release" / "go on without the stand" (C4-3 `go_on_without`: `run_stage.py` relaunches the waiting target with no lease, a `stand: none` move with the block line `go on without the stand: answer <qid>`; the performer closes each check needing the stand by the reason "person decided not to check") / "stop"; comparison/night -> `stopped`, named."

**F2-b** part8 A29 (c), the `stand_unknown` options. Old: "options "I have reset it" / "it is fine as it is" (her words journaled -> `known`) / "stop"; comparison/night -> `stopped`, named."
New: "options "I have reset it" / "it is fine as it is" (her words journaled -> `known`) / "go on without the stand" (owner `environment` only; as in (b), the state stays `unknown`) / "stop"; comparison/night -> `stopped`, named."

**F2-c** part8 A29 keys K4. Old: "no question at 1800 s, `critical stand_busy` at 1801;"
New: "no question at 1800 s, `critical stand_busy` at 1801; answered "go on without the stand" -> the target relaunched with no lease and the block line, no `stand_wait`, the holder untouched;"

## 6. Readers

No readers list came with the brief; this one is mine. Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, pattern `(?i)spec-part2b|spec-part3b|spec-part3\.md|spec-part8|questions\.yaml|craft/questions|ask\.py|conductor\.md`: 34 hits in 2 files (`forge/board/plan.json` 30, card -> source file; `forge/refs.json` 4, legacy token rows); 0 in `factory/`, `.claude/`, `measure/tools/`, `.github/`, `CLAUDE.md`, `AGENTS.md` (control: that glob with `(?i)rules|claude`, 66 hits in 16 files). New names `person_classes|env_missing|delivery_blocked|prove_by_run|go_on_without|accept_always|shape_breaks`: 35 hits, only this draft and its review (the control).

| file changed | reader | answer |
|---|---|---|
| part2b, part3b, part3, part8 | `forge/board/plan.json` | unchanged: no card added or renamed |
| same | `forge/refs.json` legacy rows | unchanged: none removed; new tokens are card ids and L-14 (`forge/worklist.yaml`) |
| same | `forge/board/check_coverage.py` | unchanged: headings untouched |
| `factory/data/questions.yaml` (C4-3; A29's two cause rows) | `ask.py` (C4-3) | changes: this draft; the one reader |
| | `factory/craft/conductor.md` (C4-1) | changes in F1-a (remark) |
| | `run_stage.py` (C4-1) at `at_stop` | unchanged: G6.P ids keep their V4 moves (labels set by `ask.py`); `prove_by_run`'s row carries V4 class `fixes`; critical options move by A28 (a) and frame 2a `held` |
| | `run_stage.py` raising `cut`, `tool_error`, `stand_busy`, `stand_unknown` (A1, A28, A29) | factory rows unchanged; changes in F2-a..F2-c: `go_on_without` on `stand_busy` and environment-owned `stand_unknown`, the no-lease relaunch |
| question row in the record (C3-1 schema) | `record.py` | changes in F1-b (`class` as text, option `executor`, `change`, `undo`); no `enum_from` |
| `docs_build.py facts` output (C3-5) | `ask.py` at G6.P (new); critic, report performer | producer unchanged; `ask.py` reads the four lists and the verdict |
| `decisions` rows `option: remark` (writer the conductor, F1-a) | `ask.py` at G6.P through `record.py` | changes: L14-6 |
| check `executable_where` (new writer on `person_runs`: the asking stage's performer) | `run_tests.py` (C4-4), facts Left to you | unchanged |
| reason rows "person decided not to check" (new writer on `go_on_without`) | `exit_check.py` (a named reason closes the debt), facts Reasons | unchanged |
| `docs_given` event (C4-6 journal) | `dashboard.py` (C4-6) | changes in F1-c; `journal.py write --json` takes the two fields as written |
| knowledge entries | `knowledge.py add` / `applicable` (C3-6) | unchanged tool; new caller `ask.py`; each entry owes the receiving stage an X7 row per story |
| `factory/craft/questions.md` (C2-2) | `context.py` craft sets (C3-2; A31: `sources`, `plan`, `tests`, `reds`), critics G3/G4 (F12) | unchanged reading; nine rules more |
| report "left to you" (C3-5) | the report performer, critic G6.C | unchanged: no undo item (choice 8); her own run comes by `executable_where` |

Blind spots (`.claude/agents/critic.md`, Review form and plan gate): transitive -- performers and `run_stage.py` reach `questions.yaml` only through `ask.py`; built path -- `templates/<chat_language>/` per form: new causes are role-asked with a rows file (A6), a code-built form with no template keeps A6's `template_missing` road; pinned value -- the V4 list "approved / fixes / partial / intent changed / stop" stays (`fixes / partial`: 1 hit, part3b), `follow_up_max` 2 stays (the `person_does` follow-up counts), gate count 45 stays; short stem -- `class` owes nothing; prose out of scope -- the plan's V4, W-55's open line (five outcomes kept); stale base -- whether dd7906d is origin/main: environment check is outside this role's tools -- a tier with Bash is needed.

## 7. Small choices closed

1. Field `class`, table `person_classes` (RULES and C4-1 say "class"; the assessment's "kind" is the same).
2. `collect` names no class: her own call (C4-9).
3. "approve as is" / "deliver with the known gaps" is a label of `approved`, "do not deliver" of `stop`: no new option id, `run_stage.py` moves as before.
4. "retry" sits on the delivery-failure question (TQ-59), not at G6.P, where nothing is sent yet.
5. `delivery_blocked` covers `refused` items only: C3-7 forbids a blind retry of an `unknown` one.
6. `prove_by_run` only for drafts on no run (a source quote); a run marked "by the agent's word, no proof" keeps W-383's road.
7. Page rules carry TQ ids in plain text; no new id form for `pages_check.py` (C2-1: `refs:`, `slices:`, `amend:` only).
8. The undo is shown in the option before acting and kept in the answer row; no report item (TQ-37 "undo told" is met before acting).
9. `env_missing` owes no ways (A28 K6).
10. `class` is text `ask.py` writes and checks, as A28's `cause`: every applied `enum_from` names a whole file; a key form is a second road.
11. `stand_unknown` owned by `factory` (after a cut) gets no `go_on_without` (the general rule's owners only).
12. "one more pass by the factory (<what>)", "the factory reviews it itself" replace "one more session of <role>", "the conductor looks at it" (P9; W-233 fixes no wording).

## 8. Trail

Read (r1, r2): review t-9668 whole (r2); the assessment whole; the ledger whole; the apply brief; seams U1-U33 whole; the p2f draft (passage form); part2b C2-1, C2-2 whole; part3b C4-1, C4-2, C4-3, C4-4 whole, C4-6 Delivers; part3 C3-1 Delivers, C3-5 facts lists, C3-6 (keys, entries, `add` CLI), C3-7 whole; part4 A3-A6; part5 A25 Delivers; part6 A26 ANSWERS line; part8 A28, A29 whole; part10 A31 whole; frame axes 1-13, P13 line, 2a table and its "awaiting your word" line, 2b, 2c fields and Reasons, 2d, F13, G6.P row; `factory/RULES.md` whole; `forge/PRINCIPLES.md` P5, P21; W-24, W-55, W-214, W-229..W-243, W-377 in `forge/owner-words.yaml`; L-14 in `forge/worklist.yaml`; `forge/tools/refs.py` head and patterns; `forge/tools/dispatch.py` READER_ROOTS, RECORDS; `.claude/agents/critic.md` blind-spot line; `.git/HEAD`, `.git/logs/HEAD`.

Searches (Grep, case-insensitive where marked; each negative with a positive control of the same call):
- r2: every Old of sections 3-5 at dd7906d: 1 hit each (part2b 3 in one call; part3b 5 + 8 in two calls; part3 1; part8 2 + 1).
- r2: `person decided not to check`: the frame's Reasons line (part10 cites it); `enum_from`: whole-file forms only; `add --` in part3: the C3-6 CLI (`--text`, `--source`, `--by`, `--applies`, `--scope`, `--supersedes`); `awaiting your word|awaiting the person's decision`: frame, C4-1, C3-5, A30 (b).
- r2: readers search and new names: section 6.
- r1: `(?i)go on without|deliver with known gaps|approve as is|prove it by a run|by a run\b|one answer for all|exceptions named|at least two options|nothing runs|a record only|cost words|price words` over spec parts: only "by a run" (part4, another sense) and "cost words" (part 8's check row) -- the control is those two hits.
- r1: `(?i)known gaps|over every open|open items|not deliver|do_not_deliver|cannot deliver|delivery (is )?impossible`: only part2b's "open items" (control).
- r1: `(?i)requirement intent|person-owned table|person_owned|team agreement|...` outside recon: RULES "person-owned table" and COORDINATOR (another sense): the table exists nowhere (control: RULES hit).
- r1: `(?i)end of the run|accept always|ask again|raise_permission`: C3-6 `raise_permission`, part3b and part8 "ask again" (other sense); no accept-always road.
- r1: `questions\.yaml` in specs: 28 hits, 12 files (readers walked in section 6).
- r1: `(?i)form-field|internal names|text check|outgoing|F13`: F13 (a) in the frame, no outgoing-text check in C4-3.

Not done: no shell -- `wc -c` and `python -B forge/tools/refs.py check` are the Lead's; no git command.

## 9. Forks (F1-F3 ruled by the Lead 08.12.2026, the owner may cancel; F4 new)

- **F1** (TQ-52, TQ-24; producer and reader rules): the remark's producer (C4-1), the question fields' schema (C3-1), the share's reader (C4-6). (a) Apply F1-a..F1-c (recommended: three one-clause edits; nothing implied). (b) The two cards now, the clauses on phase 5's amended-by pass (cost: a producer and two readers by implication only, a one-road defect). (c) No conductor row: `ask.py` lists every no-option answer at G6.P (cost: answers that moved work listed too; F1-b, F1-c still needed). RULING: (a).
- **F2** (TQ-57 against A29's option lists). (a) The general rule covers `stand_busy` and `stand_unknown`: both gain `go_on_without` (recommended: she is never locked in). (b) Rows that fix their options keep them (cost: two environment stops with no way past but waiting or stopping). RULING: (a) -- "checks needing the stand become `not_done`". r2 reading (finding 2): such a check closes by the frame 2c reason "person decided not to check", an X4 place by `outcome: not_done`; `stand_unknown` only when owned by `environment` (choice 11). Text: L14-5, F2-a..F2-c.
- **F3** (TQ-16, TQ-17 as code). (a) Refuse a question with fewer than two options, with a door the asker holds; an option with no executor dropped, printed (recommended: a door-naming refusal is no block, RULES Universality). (b) Advice only: asked, counted as a shape break (cost: empty questions reach her). RULING: (a). Text: L14-5, K10.
- **F4** (finding 5: who closes the stand checks when the launch cannot take its lease). (a) `run_stage.py` relaunches the target with no lease (a `stand: none` move, block line); the performer closes the checks needing the stand (recommended: the performer judges which, as on every `go_on_without`; one road; residual: a performer still touching the stand is told by its block line, read by the critic). (b) `ask.py` closes every held check by the reason, no launch (cost: code cannot tell which checks need the stand, so unit checks close too; a second closing road). Text: F2-a..F2-c for (a); (b) replaces F2-a's parenthesis by "(`ask.py` closes every held check by the reason "person decided not to check")" and drops F2-c's relaunch clause.

No fork on an owner word: W-231 (the factory may do it; she may forbid, allow or do it herself), W-232 (asked with the understanding, any time when much depends), W-233 (price words on the page), W-234 (project fact; story decision to run end), W-242 (TQ-46, applied) are kept as written.

- Lead ruling 08.12.2026: F4 (a).
