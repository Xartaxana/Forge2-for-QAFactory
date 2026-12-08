# Spec walk: the reference (etalon) replaces the before-state -- designer draft (t-9673; r2 t-9678, 08.12.2026)

## Revision r2 (verdict t-9676; Olds at HEAD 5f60daf)

- 1 -> the person's door tagged "decided by the Lead 08.12, the owner may cancel; P13" (Lead ruling R4 (a)); W-384 stays on the concept and on "already runs" -> P3, P10, P16, P21, P22; class sibling P4 (door cited on F76 alone) -> P4
- 2 -> closed outside the draft: W-384, W-385 on board item L-114 (5f60daf); P23 keeps only the A15 title -> section 3
- 3 -> "nothing written" narrows to another product; a write to the project's own earlier build on its stand follows the ordinary permission check -> P4
- 4 -> recursive Glob: `factory/` holds RULES.md and data/secret-patterns.yaml, no literal -> section 3 blind spots, F5
- 5 -> «эталон» homonym (free-agent baseline) row, unchanged; it sits under «Что затронуто», not «3. Фордж-2» as the review says -> section 3
- 6 -> "W-384, W-385" on the no-compatibility clause; W-385 `executed_in` -> P3, P10, P16, P22, sections 0, 3, fork R3
- 7 -> "builds or launches no reference unasked" -> P7; sibling P10
- edge "no draft pointer" -> applied text names no fork id; the door's home is the rulings row -> P3, P4, P10, P16, P21, P22
- Olds -> each re-quoted at HEAD, found once -> F8 (F9 folded in)
- r2 -> sections 7, 8 rewritten; section 1 untouched (its "builds no old version unasked" is this draft's own answer, not applied text)

Owner's word W-384 (`forge/owner-words.yaml`, carrier: chat with the Lead, session 339087cb, 08.12.2026), verbatim:
«Делается, только если старая версия уже где-то запущена - мы не поддерживаем старую версию фабрики и совместимость не нужна
Или это про старую версию приложения с которой мы сравниваем? Тогда это лучше называть не старой, а эталонной. Это может быть старая версия, может быть чужая с которой надо повторить поведение или дизайн или что-то ещё. Это не обязательное поведение, но может служить источником ожидаемого результата в некоторых проектах или в стори с апгрейтом, миграцией или рефакторингом»

## 0. Manifest, apply node, contradictions in the brief

Apply node (the Lead applies the passages of section 2, as with the other spec-walk drafts):
- owns: forge/specs/20261125-forge2-light-factory-spec-part4-2.md, forge/specs/20261125-forge2-light-factory-spec-part3.md, forge/specs/20261125-forge2-light-factory-spec-part4-3.md, forge/specs/20261126-forge2-light-factory-spec-part10.md, forge/specs/20261125-forge2-light-factory-plan.md, forge/specs/recon/20261208-spec-walk-rulings.md, forge/board/plan.json; plus W-384 and W-385 `executed_in` through `forge/tools/words.py` (the store's tool, the Lead).
- DoD: `python -B forge/tools/refs.py check` green.
- test (strongest first):
  1. `grep -c -i -E 'keep_as_before|before_from|earlier_commit|neighbour_stand|before-state' forge/specs/*light-factory-spec*.md` -> 0 in every file (expected from: W-384, edge "the old name stays nowhere but history sections").
  2. `python -B forge/tools/refs.py check` -> green.
  3. `grep -c -E 'как раньше|«как было»' forge/specs/20261125-forge2-light-factory-plan.md` -> 3 (today 9; the 3 left are history: the owner's verbatim question В6, a table of a dated 26.11 record, the variants table of the 28.11 record).
  4. `grep -c 'reference_from' <part4-2>` -> 3 lines (A15 amends, Delivers, keys); in `<part3>` -> 1 (C3-8 Delivers).
  5. `grep -c -i 'as before' forge/specs/*light-factory-spec*.md` -> 9 lines in total, all the English false friends of section 3 (part3 2, part3b 1, part5 1, part6 2, part7 1, part8 2).
- designer: forge/specs/20261208-spec-walk-reference-draft.md (this draft, once accepted).
- manifest-skip: test file -- no code; the greps above are the witness. manifest-skip: builder -- the Lead applies text passages.

Contradictions noticed in the brief (each answered here, none closed silently):
1. Brief: "plan ... 11 hits of the same grep". Measured 0, case-insensitive (control: part 4-2 gives 7, the brief's number); the plan's concept lines are Russian: `как раньше|«как было»` gives 9, plus В3 by reading (F1, F3). The Lead's 11: `estimate, not verified`; the Lead runs `grep -c -i -E 'keep_as_before|before_from|earlier_commit|before-state|as before' forge/specs/20261125-forge2-light-factory-plan.md`.
2. Brief: "building or running a reference: only where the project already runs one or the person names how". W-384's first sentence says only "if the old version is already running somewhere". The person's door (P13) is the Lead's ruling R4 (a), tagged "decided by the Lead, the owner may cancel" in every passage (r2).
3. Brief: "the factory keeps no compatibility with its own old versions". `factory/RULES.md` (Universality across projects, "Every config key has a default") keeps "migration fills missing keys ... so a project onboarded on an older version runs without re-onboarding". Settled by W-385: the migration stays (fork R3 (a)).
4. Brief targets "C3-1 expectation field (part3)" and "C2-3 check-selection ladder (part2b)": neither card body holds the old names (Read: C3-1 Delivers names `expectations` with `requirement`, kind, `readiness`, `group`; C2-3 names no ladder). Both amends live in A15's `amends:` line (renamed in P2) and in A31 L14 (the page rule, P12). No passage in C3-1 or C2-3.
5. A31's heading says "the before-state is demanded"; W-384 says the reference "is not an obligatory behaviour". Fixed in P11 (the class of the defect: a demand for an optional source).
6. Of the brief's per-part counts only part4-2 (7), part3 (1 of 3), part10 (2) are this concept (F2).

## 1. Frame

**Goal.** One concept, one name: a reference (etalon) is an optional source of the expected result -- an earlier version of the product, another application whose behaviour or design is repeated, or anything else the project names; used where the project or the story (upgrade, migration, refactoring) has one; never obligatory. P20 stays: the expected result never comes from the product's current code.

**Rename map** (factory record language and spec prose; the Russian plan and board use «эталон»):

| old | new | kind | live readers (all renamed here) |
|---|---|---|---|
| "as before" / "before-state" (concept prose) | "reference" (first mention per card: "reference (etalon)") | prose | A15, C3-8, A31 heading, A31 L14, L15, F76 |
| `keep_as_before` | `reference` | expectation kind (C3-8 `expectation-sources.yaml`) | A15, C3-8; unbuilt code readers: `record.py` enum_from, `exit_check.py` G3.1, `docs_build.py`, C2-2 page by citation |
| `before_from` | `reference_from` | `needs` field of that kind (A15 amends C3-8, C3-1) | A15; unbuilt: `record-schema.yaml`, `exit_check.py` G3.1 |
| `earlier_commit_env` | `running_reference` | ladder rung 1 | A15, F76 restatement, rulings row |
| `neighbour_stand` | folded into `running_reference` (fork R2) | ladder rung 2 | A15 |
| `history`, `other: <words>` | unchanged | rungs | A15 |
| plan «как было», «сохранить как раньше», «старая система» | «эталон» | Russian prose | plan sections 1в, 2 (В3, В6), 5, «Решила сама»; board A15 title |

**Invariants touched** (frame section 1; `factory/RULES.md`), with the change check:
- P20, FR-58 (expectation never from code): kept word for word in A15 edges and C3-8 -> check: P3 keeps "(P20)" and the current-code edge.
- AR-6, P5 (authorized route, provenance): a reference from another product is read by an authorized route, its `sources` row keeps provenance, nothing is written to it -> check: P3/P4 name AR-6.
- AR-1 (kinds and rungs carry `other`, never refused, provisional X6): `other: <words>` kept -> check: P3 keeps "never refused; provisional through X6".
- P13 (a person's word passes any gate): the person's word naming how to run a reference is the door of rung 1 -> check: P3, P21, P22 say it.
- Axis 13 ("no state from the old factory"): consistent with "no compatibility with its own earlier versions" -> check: P3 says it once, as out of scope.
- RULES Universality ("Every form ... is a default"; "Every factory node answers `project differs:` and `free agent:`"): A15 and C3-8 answer both -> check: P6, P7, P9.
- RULES Continuity ("removing, renaming or rewording a producer removes or re-homes its readers in the same commit"): every reader of the renamed literals is in section 3 and changes in this one apply commit -> check: test 1 above.
- RULES "Every config key has a default" (migration of a project's keys): untouched under fork R3 (a).

**Variety walk** (frame section 1 axes):
- axis 1, 2, 3, 6, 8, 9, 10, 11, 12: variety: none -- the reference touches no command, surface, runner, destination, host, stop, language, grouping or craft scope.
- axis 4 (readiness): variety: none -- "code not written yet" is readiness; a reference may still exist (another app), the ladder runs the same.
- axis 5 (source routes): held by role -- the reference is reached by any authorized route (AR-6); unknown value -> attempt recorded, the next rung, then a question.
- axis 7 (stand): held by key|role -- a running reference is an environment the project already runs (its stand keys or knowledge entries) or one the person names; unknown -> no build, the next rung.
- axis 13 (first story, no old-factory state): held by key -- W-384 adds no compatibility with the factory's earlier versions; unchanged.
- narrows: none.

**Checks this draft alters** (owner, class):
- G3.1 row "`reference` without `reference_from` -> debt naming the field": a rename of the old row; owner data (code: `exit_check.py`), class presence.
- G3.C "a reference resting on the code under test, or copied where the story departs on purpose": owner judgment (the critic, accepted at G3.P by the person), class judgment (P27). Not new: C3-8 K3 already returns an `other` resting on the code (P20); the departure clause is A15's edge.
- No new gate row (ceiling 45 kept), no new card, no new field beyond the rename.

**Direction of error.** The kind `reference` now covers more than an earlier version, so G3.1's presence check meets more expectations by shape: errs toward passing at code level; the meaning (is this source a fair reference for this story) stays the critic's at G3.C and the person's at G3.P. A story with no reference owes nothing (errs toward not demanding). Adversarial inputs that stay returned: `reference_from: running_reference` whose environment is the build under test (P20, G3.C); another product's design copied where the story asks for a redesign (A15 edge, G3.C); `other: <words>` resting on the current code (C3-8 K3); a reference the factory would have to build (F76: no build unasked, the expectation says so).

**project differs:** (this draft as a factory node) what the reference is and where it lives -> the project's knowledge or the story's words found by the performer, else the person's answer; how it is run -> the environment the project runs or the person's word; kind, field and rung names -> n/a -- package-internal (record language, ruling Д).
**free agent:** no -- a free agent asks the same question ("like what?"), uses what it can reach and builds no old version unasked.

**One road.** Every reference (an earlier version, another application, a golden file, a design) takes the same kind, field and ladder; nothing branches on what the reference is.

## 2. Passages (target file and card, Old, New)

Each Old is quoted exactly and was found once in its file (section 6, F8). Card headings are quoted as fragments so this file holds no card heading.

**P1** part4-2, card A15, heading. Old fragment: `"As before": where the before-state comes from`
New: `Reference (etalon): an optional source of the expected result`

**P2** part4-2, A15 `amends:`. Old:
```
- amends: C3-8 `keep_as_before` needs + `before_from`; C3-1 expectation field; C2-3 `check-selection.md` ladder (`amend:A15`).
```
New:
```
- amends: C3-8 `reference` needs + `reference_from`; C3-1 expectation field; C2-3 `check-selection.md` ladder (`amend:A15`).
```

**P3** part4-2, A15 Delivers (the whole line). Old:
```
- Delivers: an expectation `keep_as_before` names `before_from` from the ladder, tried in order with each attempt recorded: `earlier_commit_env` (F76), `neighbour_stand`, `history` (VCS history, old cases, old bugs, recordings), `other: <words>` (the project's own baseline -- a golden file, a staging snapshot, a found entry with its link -- naming the source and why it is reliable; never refused; provisional through X6; ruling Д); none reached -> a question to the person (form `critical` when the check is blocked), kind `person_word` after the answer. G3.1: `keep_as_before` without `before_from` -> debt naming the field. "Was so but looks like a bug" stays a question (C3-8).
```
New:
```
- Delivers: a reference (etalon, W-384) is an optional source of the expected result: an earlier version of the product, another application whose behaviour or design the story repeats, or anything else the project names; it is used where the project or the story (an upgrade, a migration, a refactoring) has one and is never an obligatory behaviour. An expectation of kind `reference` names `reference_from` from the ladder, tried in order with each attempt recorded: `running_reference` (an environment that already runs the reference -- a neighbour stand on the earlier build, the other application's live instance; F76), `history` (VCS history, old cases, old bugs, recordings), `other: <words>` (the project's own reference -- a golden file, a staging snapshot, a design file, a found entry with its link -- naming the source and why it is reliable; never refused; provisional through X6; ruling Д); none reached -> a question to the person (form `critical` when the check is blocked), kind `person_word` after the answer. The reference itself (which version or product, by which route) is a `sources` row with its provenance (AR-6), cited by the expectation. The factory builds or launches no reference itself: only one the project already runs (F76, W-384), or one the person names how to run (decided by the Lead 08.12, the owner may cancel; P13); it keeps no compatibility with its own earlier versions (W-384, W-385: out of scope). G3.1: `reference` without `reference_from` -> debt naming the field. "So in the reference but looks like a bug" stays a question (C3-8).
```

**P4** part4-2, A15 edges. Old:
```
- edges: all rungs fail and no answer -> kind `none` (no literal check); the before-state read from the product's current code -> never (P20).
```
New:
```
- edges: no reference in the project or the story -> no ladder is owed: the expectation takes another kind of C3-8, none -> a question, then kind `none` (invariant: a reference is never an obligatory behaviour); a named reference no rung reaches and no answer -> kind `none` (no literal check); the reference read from the product's current code -> never (P20; invariant: the expected result never comes from the code under test); a reference the story departs from on purpose (a redesign, a fix of the reference's own bug) -> the story's requirement wins, the difference is named in the expectation's words, never copied silently (invariant: the story's requirement outranks a reference); another product as reference -> read through an authorized route with provenance kept (AR-6), nothing written to it (invariant: the factory writes nothing to another product); the project's own earlier build on its stand -> a write to it (an order placed to read a total) follows the ordinary permission check, as any write; a reference no environment runs -> not built or launched (F76, W-384) unless the person names how (decided by the Lead 08.12, the owner may cancel; P13), and the expectation says which rung was taken and why.
```

**P5** part4-2, A15 keys. Old:
```
- keys: C3-8 K-new `keep_as_before` without `before_from` -> G3.1 debt; K-new `before_from: other: <words>` -> G3.1 met, provisional (X6).
```
New:
```
- keys: C3-8 K-new `reference` without `reference_from` -> G3.1 debt; K-new `reference_from: other: <words>` -> G3.1 met, provisional (X6); K-new a story whose expectations hold no `reference` row -> no debt from this card.
```

**P6** part4-2, A15 project differs. Old:
```
- project differs: where the before-state lives -> the ladder, or `other` naming the project's source; rung names -> n/a -- package-internal (record language, ruling Д).
```
New:
```
- project differs: whether a reference exists and what it is (an earlier version of the product, another application, a design, a golden file) -> the project's knowledge or the story's words, found by the performer, else the person's answer when a check needs it; where it lives -> the ladder, or `other` naming the project's source; how a reference is run -> the environment the project already runs, or the person's word naming how; rung names -> n/a -- package-internal (record language, ruling Д).
```

**P7** part4-2, A15 free agent. Old:
```
- free agent: no -- a free agent also asks where "as before" comes from; the card records the answer and never takes it from the current code.
```
New:
```
- free agent: no -- a free agent also asks where the expected result of a "keep it like X" story comes from, reads X only where it can reach it and builds or launches no reference unasked; the card records the answer and never takes it from the current code.
```
A15 `test:` and `amended by:` lines: unchanged.

**P8** part3, card C3-8 Delivers. Old fragment:
```
`keep_as_before` (old system, "keep as it was"; "was so but looks like a bug" is a question, not a kind)
```
New:
```
`reference` (a reference, A15, W-384: an earlier version of the product, another application whose behaviour or design the story repeats, or anything else the project names; optional, used where the project or the story has one; needs `reference_from`; "so in the reference but looks like a bug" is a question, not a kind; a reference the story departs from on purpose yields to the story's requirement, the difference named)
```

**P9** part3, C3-8 project differs. Old:
```
- project differs: kinds -> the factory's record language with `other`; the project's own oracle words go in `other` or in the requirement's source.
```
New:
```
- project differs: kinds -> the factory's record language with `other`; the project's own oracle words go in `other` or in the requirement's source; whether a reference exists and what it is -> the project's or the story's own, found by the performer or named by the person (A15); none -> the other kinds, never a demand for one.
```

**P10** part4-3, fork F76. Old fragment: `-- breaks V3. Rec (a).`
New:
```
-- breaks V3. Rec (a). Restated by W-384 (08.12, the owner's word): the earlier commit is one case of a reference (etalon, A15), an optional source of the expected result; rung 1 reads `running_reference` and is used only where an environment already runs the reference (W-384) or the person names how to run it (decided by the Lead 08.12, the owner may cancel; P13); the factory builds or launches no reference unasked and keeps no compatibility with its own earlier versions (W-384, W-385: out of scope).
```
(The F76 question text stays as asked: history of the fork.)

**P11** part10, card A31 heading. Old fragment: `the before-state is demanded`
New: `a reference the story rests on is named`

**P12** part10, A31 table row L14. Old fragment:
```
an as-before check names its working base -- which answer counts as working -- because a refusal answers the same twice; a base the stand cannot give is a precondition, never as before,
```
New:
```
a check against a reference names its working base -- which answer counts as working -- because a refusal answers the same on both sides; a base the stand cannot give is a precondition, never a match with the reference,
```
(Anchor `working base` kept.)

**P13** part10, A31 table row L15. Old fragment: `write before (A15 ladder) and now as a finding`
New: `write before (the earlier version as reference, A15 ladder) and now as a finding`
(Anchor `before and now` kept: "before" here is the earlier behaviour the diff shows, now named as a reference.)

**P14** plan, section «1в. Что выдаётся человеку», test-plan bullet. Old fragment:
```
основание — «как было» по старой версии (Н: эталон старой версии; И: профиль «паритет»)
```
New:
```
основание — эталон, если он есть: старая версия, чужое приложение или другое, что назовёт проект (W-384; Н: эталон старой версии; И: профиль «паритет»)
```

**P15** plan, section 1в, table of carried items. Old:
```
| старая версия как эталон | тест-план, основание «как было» |
```
New:
```
| старая версия как эталон | тест-план, основание «эталон» (W-384: старая версия, чужое приложение или другое, что назовёт проект) |
```

**P16** plan, section 2, row В3. Old fragment:
```
Развёрнутое проверяется на месте; старую версию ради сравнения фабрика сама не собирает.
```
New:
```
Развёрнутое проверяется на месте; эталон (старую версию, чужое приложение) фабрика сама не собирает и не запускает: берёт его там, где он уже запущен (F76, W-384), или так, как назовёт человек (решил Lead 08.12, владелец может отменить; P13); совместимость со своими старыми версиями фабрика не держит (W-384, W-385).
```

**P17** plan, section 2, row В6, middle column, first fragment. Old:
```
явное требование / старая система «сохранить как раньше» / подтверждённый прецедент
```
New:
```
явное требование / эталон, если он есть (старая версия, чужое приложение, поведение или дизайн которого надо повторить, или другое, что назовёт проект; не обязателен, W-384) / подтверждённый прецедент
```

**P18** plan, row В6, second fragment. Old:
```
В старой системе «так было» и «так было, но похоже на ошибку» различаются: второе — вопрос человеку с обоими наблюдениями, а не ожидание
```
New:
```
В эталоне «так в эталоне» и «так в эталоне, но похоже на ошибку» различаются: второе — вопрос человеку с обоими наблюдениями, а не ожидание; если стори намеренно отходит от эталона (редизайн), побеждает требование стори, а разница названа
```
(Right column of В6 unchanged: it records what was carried and what was new.)

**P19** plan, section «5. Каталог проблем», row 6, right column. Old: `источник «сохранить как раньше» (В6)`
New: `источник «эталон» (В6, W-384)`

**P20** plan, section «Решила сама», ideal-test-factory bullet. Old: `«как было» добывается лестницей, иначе вопрос человеку;`
New: `эталон, если стори на него опирается, добывается лестницей, иначе вопрос человеку (W-384);`

**P21** plan, section «Решила сама», list «Фабрика:». Old:
```
- F76, «как было»: старую версию фабрика сама не собирает, смотрит только там, где она уже запущена.
```
New:
```
- F76, эталон (W-384): эталон — старую версию продукта, чужое приложение — фабрика сама не собирает и не запускает; берёт его только там, где он уже запущен, или так, как назовёт человек (решил Lead 08.12, владелец может отменить; P13).
```

**P22** forge/specs/recon/20261208-spec-walk-rulings.md, ruling "part 2 row 142". Old fragment:
```
**kept-hard**, reason plan V3 "the factory does not build the old version itself" (the Lead's ruling of fork F76 (a), 25.11, carried in part 4-3); the door already stands: an environment the person or the project runs on the earlier commit opens rung 1.
```
New:
```
**kept-hard**, restated by W-384 (08.12): the earlier commit is one case of a reference (etalon, A15), an optional source of the expected result -- an earlier version of the product, another application whose behaviour or design is repeated, or anything else the project names; the factory builds or launches no reference itself (plan V3, the Lead's ruling of fork F76 (a), 25.11, carried in part 4-3); rung 1 `running_reference` opens on an environment the project or the person already runs (W-384), or on the person's word naming how to run it (decided by the Lead 08.12, the owner may cancel; P13); the factory keeps no compatibility with its own earlier versions (out of scope, W-384, W-385).
```
(The row's leading quote of F76 stays: it quotes the fork as applied.)

**P23** forge/board/plan.json, item A15 `title`. Old: `Устанавливать исходное состояние для требования «как раньше»`
New: `Брать ожидаемый результат из эталона, когда он есть`

## 3. Readers table (file, card, Old -> New)

Every reader of the renamed names and of the concept, from the brief's grep, the Russian search and the A15 id search:

| file | card / place | Old | New |
|---|---|---|---|
| part4-2 | A15 heading, amends, Delivers, edges, keys, project differs, free agent | `keep_as_before`, `before_from`, `earlier_commit_env`, `neighbour_stand`, before-state, "as before" | P1-P7 |
| part4-2 | A15 test; A21 edge naming A15 by id | -- | unchanged (no old name; the id stays) |
| part3 | C3-8 Delivers, project differs | `keep_as_before` (old system ...) | P8, P9 |
| part3 | C3-1 Delivers (`expectations` section) | no old name; field carried by A15 amends | unchanged |
| part3 | C3-2 "Stops" bullet ("asked as before"); C3-5 `docs_build.py facts` ("computed as before") | English phrase, other sense | unchanged |
| part3 | C3-5 `manual_pass_report` row ("how it was + source") | the expected-result column of any kind, not this concept | unchanged (C3-5 is the five-projects designer's card: named, not touched) |
| part2b | C2-3 body; C2-1 digest `refs:A15`, `slices:A15` | no old name; `slices:A15` is the slices ledger's row (FLAKY), not this card | unchanged |
| part3b | C4-9 Readers ("state as before") | other sense | unchanged |
| part4-3 | F76 | earlier commit, old version | P10 (appended; question kept) |
| part4-3 | section 4 index "C2-3 <- ... A15", "C3-8 <- ... A15" | ids | unchanged |
| part4 | revision line naming A15 byte-identical in r0 | history | unchanged |
| part5 | A24 ("C4-1 as before r1"); Trail (F70-F76 read) | other sense; trail | unchanged |
| part6 | A26 edges ("the exit as before"); section 6 ("counted as before"); `slices:A15` homes | other sense; slices ledger | unchanged |
| part7 | fork F170 ("resolves as before") | other sense | unchanged |
| part8 | A28 edges ("counted as before"); A30 project differs ("reds as before") | other sense | unchanged |
| part10 | A31 heading, L14, L15 | before-state is demanded; as-before check; before (A15 ladder) | P11, P12, P13 |
| part10 | A31 amends, deps, K4; A32 deps; section line naming A15 | ids, `amend:A15` | unchanged |
| plan | 1в test-plan bullet; 1в carried-items table; В3; В6 (two fragments); section 5 row 6; «Решила сама» two bullets | «как было», «сохранить как раньше», «старая система», «старую версию» | P14-P21 |
| plan | catalog item 6 "Кода ещё нет или эталон — старая версия" (and its board copy) | already the new word; the old version is one case of a reference | unchanged |
| plan | 1в manual pass "как было и откуда это известно" | the expected-result column, not this concept | unchanged |
| plan | «Что затронуто», «Где живёт суждение»: «сверяется с эталоном — запуском свободного агента» | the free-agent baseline, other sense | unchanged |
| plan | «Ответы владельца» (В6 question verbatim); dated records 25.11-28.11 (incl. the 28.11 variants row "указан «как раньше», но старый контур недоступен") | history, owner's words verbatim | unchanged |
| recon rulings | "part 2 row 142" | kept-hard on plan V3 | P22 |
| recon rulings-2 | rows 118, 119, 142 and the row-142 note | builder's table at d860a4a (history; the Lead's ruling above decides) | unchanged |
| recon / reviews / t-9212 inventory / carry ledgers | quotes of A15 | history | unchanged |
| forge/board/plan.json | item A15 title | «как раньше» | P23 |
| forge/board/plan.json | catalog ref "6. Кода нет или эталон — старая версия" | copy of the plan catalog title | unchanged |
| forge/owner-words.yaml | W-384 `executed_in` | [] | the apply commit, by the Lead through `words.py` |
| factory/data/expectation-sources.yaml (C3-8, unbuilt) | kind `reference` | -- | built from P8; readers `record.py` (enum_from), `exit_check.py` G3.1, `docs_build.py` checklist and report, C2-2 page: all unbuilt, written from the renamed text |
| factory/data/record-schema.yaml (C3-1, unbuilt) | `expectations` field `reference_from` | -- | built from A15 amends (P2) |
| factory/craft/check-selection.md (C2-3, A31, unbuilt) | `amend:A15` rule, L14 rule | -- | built from P3, P12 |

**Readers search** (scope `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`; run wider: the whole repo less `forge/specs/**`, `forge/owner-words.yaml`, `forge/worklist.yaml`, `logs/**`), Grep -i, pattern `keep_as_before|before_from|earlier_commit|neighbour_stand|before-state|как раньше`: 1 hit, `forge/board/plan.json` (P23). Positive control, same tool and filters with `keep_as_before|W-384|как раньше` over the repo less `forge/specs/**` and `logs/**`: 4 (owner-words.yaml 3, plan.json 1). Pattern `before-state|earlier commit|\bA15\b|etalon` in the same scope: 3 hits -- `forge/COORDINATOR.md` twice (`fr:A15`, an old-forge rule id, not this card), `forge/board/plan.json` once (P23).

Blind spots (critic.md, Review form and plan gate):
- transitive readers: none -- `factory/` holds only `RULES.md` (Glob `factory/*`), no code reads the literals.
- a built path or name: the four literals have no built reader (search above: 0 outside records and the board).
- a pinned VALUE: the literals are the pinned values; working tree: 0 in reader roots; base: environment check is outside this role's tools -- a tier with Bash is needed.
- a short stem: "A15" -> 3 hits named above; "before" is a common word and owes nothing; "reference" collides with "rows by reference" and the old package folder `references/` (fork R1).
- prose out of scope: the plan and the board are answered here; records stay history.
- stale base: `base <sha8> is origin/main: unknown` -- environment check is outside this role's tools -- a tier with Bash is needed.

## 4. Edges of the brief, each with its home

- One name across spec, plan and record fields; every reader listed; the old name only in history -> rename map, section 3, test 1 and 3.
- The reference is optional: absent -> other sources, then a question -> P4 first edge, P9, P11.
- A reference that differs on purpose -> the story wins, the difference named -> P3 (via C3-8 P8), P4, P18.
- Another product as reference -> authorized route, provenance (AR-6), nothing written -> P3, P4.
- Building or running a reference only where the project runs one or the person names how, said with its reason -> P3, P4, P10, P16, P21, P22.
- `project differs:` and `free agent:` for A15 -> P6, P7.
- Every Old exact and found once; passage form; under 40,000 bytes; forks with recommendations -> sections 2, 6, 9.

## 5. Small choices closed

1. The reference's identity and route live in the existing `sources` row (C3-1, AR-6), cited by the expectation: no new field.
2. History stays: dated plan records, «Ответы владельца», the owner's verbatim В6 question, recon and review files, rulings-2's builder table, F76's question text (P10 appends instead of rewriting).
3. «Решила сама» is read as the plan's body (decisions in force), so P20 and P21 reword it.
4. The plan's catalog title "эталон — старая версия" and its board copy already use the new word: unchanged.
5. The manual-pass "how it was" column (the plan's section 1в, C3-5) is the expected result of any kind, not this concept: unchanged.
6. Page anchors `working base` (L14) and `before and now` (L15) kept, so the pages check is unaffected.
7. A15's `test:` line unchanged: its G3.1 rows follow the C3-8 names at build.
8. The English "as before" in other senses (nine lines, section 3) unchanged.
9. The board title is a one-line edit; the board's writer `forge/board/serve.py` keeps one entry per line, so the diff is that line.
10. The English name is "reference", first mention per card "reference (etalon)"; the Russian texts use «эталон» (fork R1 holds the alternative).

## 6. Facts and trail

Facts measured by this designer (Grep tool, ripgrep; Read):
- F1. Grep -i `keep_as_before|before_from|earlier_commit|before-state|as before` over `forge/specs`, count per part: part3 3, part3b 1, part4-2 7, part5 1, part10 2, part6 2, part7 1, part8 2 -- equal to the brief; the plan: 0 (the brief: 11). Control: the same call gives part4-2 7.
- F2. Of those, this concept: part4-2 7 (A15), part3 1 (C3-8), part10 2 (A31 heading, L14). The other 9 are read one by one: the English phrase in other senses.
- F3. Grep `как раньше|«как было»` on the plan: 9 lines -- 6 in the body (1в twice, В6, section 5, «Решила сама» twice), 3 history (the owner's В6 question, a 26.11 record table, the 28.11 variants table). The В3 row ("старую версию ради сравнения") found by reading section 2 whole.
- F4. Readers search and control: section 3.
- F5. Glob `factory/*` -> `factory/RULES.md` only.
- F6. Grep -i `neighbour_stand|neighbour stand|earlier_commit` over `forge/`: live only in part4-2 (A15); else the t-9212 inventory, rulings-2 and one review (records).
- F7. Card heading uniqueness: Grep `^### (<the 27 ids this draft names>) ` over `forge/specs` -> 27 headings, one per id; this file holds no card heading (headings quoted as fragments).
- F8. Each Old's uniqueness: the spec fragments of P10, P11, P13 and P9 by Grep count (1 each); the plan fragments of P14-P21 by one Grep with `-o` (each once); the whole-line Olds of P2-P7 by reading A15 (each field once in the card); P8, P12, P22, P23 by Read and Grep (one line each).
- F9. The p2e draft's A15 passages are already applied: HEAD's A15 Delivers carries its `other: <words>` text (Read), so this draft's Olds are HEAD text.
- F10. `factory/RULES.md` "Every config key has a default" holds the migration clause quoted in contradiction 3 (Read).

Trail (read whole or in part): `forge/owner-words.yaml` W-378..W-384; part4-2 A14 tail and A15 whole; part3 C3-1 whole, C3-8 whole, forks F41-F43, frame gaps; part2b C2-3 whole; part3b C4-9 Readers bullet; part4-3 F75, F76, F90, section 4 index; part10 A31 whole (common edges, rows L1-L20), L17; part5, part6, part7, part8 hit lines; the frame spec section 1 (invariants, variety walk); `factory/RULES.md` Universality, One action, Continuity, Changing the factory; the plan's header, sections 1в (test plan, manual pass, carried items), 2 (В1-В30 rows), 5, «Решила сама» (two bullets), the 28.11 variants table, headings list; `forge/specs/recon/20261208-spec-walk-rulings.md` whole; rulings-2 rows 118, 119, 142 and note; the p2e draft A15 passages; the open spec-walk drafts' hit lines (l14, p1a, p1b, p1c, p2c, p3c: all other senses); `forge/board/plan.json` A15, C3-8, A31 items and catalog ref; `forge/board/serve.py` save; `forge/tools/dispatch.py` READER_ROOTS, RECORDS; `forge/tools/refs.py` header and key_findings; `forge/refs.json`; `.claude/agents/critic.md` readers-search line.

## 7. Siblings and overlap

- Designer t-9671 (the person-questions draft; C4-3, C2-2, A29): no shared passage; its hits of "as before" are other senses.
- The five-projects designer (C3-5, C3-6, C3-7, C4-8, A2, A22, A27, C4-4, A35): no passage here touches those cards; near miss named: C3-5's `manual_pass_report` "how it was" column is left unchanged (small choice 5).
- Critic t-9670: no shared passage expected.

## 8. Hand-back lines

- verification: `python -B forge/tools/refs.py check` not run -- environment check is outside this role's tools -- a tier with Bash is needed; the Lead runs it and `wc -c` on this file.
- similar: the same "obligatory before-state" reading may sit in A8 (the diff read whole at `plan`) and A4 `beyond` (behaviour only the diff states); read, both name the diff, not a reference: no passage.
- friction: the brief's ASCII grep cannot see the Russian plan (0 against 11); a Russian search was needed (contradiction 1).

## 9. Forks (questions for the Lead; recommendation first)

**R1** (the English name). (a) kind `reference`, field `reference_from`, rung `running_reference`, prose "reference (etalon)"; Russian «эталон» -- plain English for `factory/` texts; cost: the word also stands in "rows by reference" (a context mechanism, about seven spec files) and the old package folder `references/`, so a search for the concept uses the literals or "a reference (etalon". (b) `etalon`, `etalon_from`, `running_etalon` -- the owner's own word, unique to grep; cost: not plain English in a package written in English. Rec (a); the passages are written for (a).

**R2** (rung `neighbour_stand`). (a) fold it into rung 1 `running_reference` ("an environment that already runs the reference -- a neighbour stand on the earlier build, the other application's live instance") -- one road for every running reference; cost: one rung fewer, the literal has no reader but A15. (b) keep `neighbour_stand` as rung 2 after `running_reference` -- two rungs for one kind of source (a running instance). Rec (a); P3 is written for (a); for (b) P3 inserts `` `neighbour_stand`, `` after the rung-1 parenthesis.

**R3** (the compatibility clause vs `factory/RULES.md` migration). (a) W-384's "совместимость не нужна" read in its context (she first read the question as about an old factory version): the factory never builds or runs its own earlier version and keeps no compatibility machinery for factory versions; RULES' migration of a project's config keys ("a project onboarded on an older version runs without re-onboarding") stays -- no change to RULES. (b) all compatibility out of scope: the RULES clause and frame axis 13 lose their migration words -- an owner-level change; the owner's word is needed. Rec (a); the passages say only "keeps no compatibility with its own earlier versions".

**R4** (who opens a reference no environment runs). (a) the person's word naming how to run it opens rung 1 (P13: her word passes any gate); the factory never builds or launches one unasked -- the brief's line. (b) only an environment that already runs it (W-384's first sentence read literally); a person who wants an old build runs it herself, then rung 1 applies. Rec (a); the passages are written for (a); for (b) delete "or one the person names how to run" (P3), "unless the person names how" (P4), and the person clauses of P10, P16, P21, P22.

## 10. Lead rulings (08.12.2026; decided by the Lead, the owner may cancel)

- R1 (a), R2 (a), R4 (a) as recommended.
- R3: (a) by the owner's word W-385 (keep the config-key migration line of `factory/RULES.md` and frame axis 13).
