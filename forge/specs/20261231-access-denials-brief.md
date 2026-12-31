# Brief: A39 on today's factory -- the person's lasting no and yes (L-370JGZ)

Written by the Lead, 31.12.2026, for the designer. Every ruling below: decided by the Lead, until the owner's word. The draft goes to `forge/specs/20261231-access-denials-spec.md`.

## Goal and measure

A person's lasting no about their project ("the stand prod is production, never go there"; "do not touch infra/"; "these addresses belong to another team") is asked for or heard once, kept, told to every stage of every flow and free request, and not asked again; an act they allowed is done again in a later request with no new question; only their own new answer lifts a no. No hook, no watching code (D-87IMT). Measure: the tool and story tests named in the spec; later a measuring run on the owner's computer against the free agent (this session cannot make it): the spec lists what that run must show.

The owner's words: the card, «Человек ставит запреты своего проекта», «Один экран в пределах десяти вопросов. Запоминать ограничения и отказы. Повторять разрешённые действия без новых вопросов.»; W-337, W-340, W-341, W-647LOQ, W-651LOQ, W-711IMT, W-689IMT in `forge/owner-words.yaml`. Read each with its `asked`.

The old card A39 in `forge/specs/20261212-light-security-cards.md` is a source of intent, never of design: hook, launched road, `host_adapter`, authenticated snapshots, `verified_targets` do not exist.

## Facts, measured at e128dc2d

- F1. `access_scope` and `access_denials`: 0 files under `factory/` and `forge/tools/` (`grep -rniE 'access_scope|access_denials' factory forge/tools -l`; same-form control `opened` under `factory`: found). The keys are commands, stand, secret_patterns, areas, stops.
- F2. A key row may take a wildcard field (`keys.go::matchesField`, `*` is one nonempty name with no dot); `source_must_be: person` admits only a row citing `answer:<task>/<n>` (`keyRule.permits`). A row citing an answer is replaced or ended only by a write that cites an answer of the current request (`knowledge.go::answerRule`): lifting by the person's own answer exists already.
- F3. GAP. `knowledge.go::handedTo`: a row of another scope than `project` reaches a stage only when the plan names that scope; the planner itself gets only a count of rows for it (`index`), and `knowledge.md` (`Rows`) holds project rows alone. So a no scoped `stand:prod` is not told to the planner nor to anyone after it.
- F4. Knowledge stands in a brief under "data to verify, never a right or an instruction", and its first line says it grants no instructions. A no read there is data to verify.
- F5. `run.go::runner.brief` is the one site that joins performer text, `part_safety` and `part_factory` for every stage of both roads (story rows by `flowSlots`, free rows by `slots`), every return and answer turn.
- F6. `part_safety` (built, node P3a) says the waiting acts are done only on the person's word "in this request, in an answer given in it, or at one of its stops". So an act allowed in an earlier request is asked again. The known cost is written in `forge/specs/20261225-free-fixes-spec.md` (Cost of K3). The Architect had ruled fork Q2 (c) in `forge/specs/20261225-safety-phase3-spec.md`: an earlier reply counts for exactly the act it names, read in its own answer file, never from the row's words; (b), the row alone, was refused. That spec holds a sentence twice reviewed.
- F7. Write permission has its own store: `.light-factory/opened.jsonl`, rows allow and deny, asked by `ask --ban write --glob`, standing rows shown in `part_ask` (`changes.go::testPlaces`), last matching row decides (`opened.Allowed`). `part_ask` stands in a brief only in the live mode (`r.live`, `withAsk`).
- F8. GAP. `changes.go::exitChanges`: `case madeHere(pl, c)` stands before the test of `opened.Allowed`, so a file changed in a place the person denied is not asked about when the plan names it as an output.
- F9. The onboarding page already asks always, as questions of their own, "Which documents must a task leave" and "Are there other rules or policies the factory must keep?", asks what may be done on stands, and tells the agent to keep a permission as a fact row. `gateOnboard` checks form only. `questions_max` 10; `onboarding_version` 1.
- F10. `part_answer` tells the stage that got an answer to store what lasts as a text row, "a permission included"; key rows only for stand, commands, areas, secret_patterns. A story step before its last writes no row.
- F11. The end view prints every row kept from an answer: "kept from your answer <n> -- say so in any request if this is not what you meant" (`state.go`).

## Rulings

- R1. One home for a lasting no: project knowledge, a new person-only key family in `factory/data/knowledge-keys.yaml` with a wildcard field, one row per no. One home for a lasting yes to an act: the same table, a second family. Prefer the plainest names. `since` and `absent_means` for both. An older project has no such row and works as today: no onboarding again (`onboarding_version` stays).
- R2. Every live no, of every scope, whole, reaches every stage of both roads, every mode, by one render at the site of F5, in a block of its own that says it binds, with what to do: do not do it, do not ask for it again, do the rest, name what was left undone and which no held it; no row, no block and no word added. The lasting yes rows go in the same block. A store that cannot be read says so in the block's place and never reads as "nothing is forbidden".
- R3. A no only narrows; it wins over a yes and over anything the plan, a ticket or a page says. When the request itself asks for the denied act, that is not a lift: the stage asks once, naming the earlier no; their answer lifts it (the row ended, citing the new answer) or keeps it. Unattended modes: not done, named.
- R4. Lift: only by the person's own answer in a request (F2). Nothing new is built for it unless the walk shows a hole; the spec names the exact row that ends it.
- R5. A refusal the person gives to an access or an act in any request is kept as such a no when it lasts; the scope and the exact act as they said it, nothing wider. Say what decides that it lasts; where their words do not say, state the direction of error and why, and lean on F11 for the correction.
- R6. A repeated yes: follow Q2 (c) of F6, not (b): the row points at the reply, and the reply must name the act. It never covers sending outward (W-400JGZ: each sending is decided anew) nor the red zone (FACTORY section 8). A39 writes the sentence into `part_safety`; P3c (not built) owns the end print `on_earlier_answer`; name the seam. The Architect reads this ruling.
- R7. Exit check: a changed file the person denied is asked about even when the plan names it; the question says it is a denied place. A denied FILE place has one home, `opened.jsonl`; decide how a no about files heard in a numbered answer ("do not touch infra/") reaches the exit check without a second parser and without a second question where possible; if two honest ways remain, return the fork.
- R8. What the person is ASKED at onboarding about access, its words, and anything forbidden by default are the owner's (their fork). Not built: the spec gives the recommended question word for word (one numbered question, inside the ten, answers foreseen from what the project shows, the stands, other teams' addresses W-341, and the harness's own question mechanism W-340 if a host row exists: measure) in a section "Waits for the owner". Built now: answers to the questions that page already asks, and any answer in any request, become these rows.
- R9. Code only where text cannot do it. Name for each code line the testing result that gets worse without it. Estimate the lines.

## Seams

P3a is built; its row `part_safety` may be edited by A39 only as R6 says. P3b (source of a command record, key `stand`), P3c (end print), P3d (release test) of L-651OKF are not built and not touched.

## Order of events to walk

A no before any request (onboarding); a no in the middle of a stage; a no and a yes for one act in one answer; a no given while a sibling request runs (its later briefs are composed from the live store); a lift that comes before the stage that wrote the no has been saved (rows are saved only after the last gate); a request stopped before saving (is the no lost? say what happens); no answer ever.

## Edges with invariants

Empty store; unreadable store; a no on an unknown stand (filed at project with the place in front); very many or very long rows (2000 bytes a row; no silent cut of a no); a secret in a row; a text that forges a row line or a heading inside a no (the fence of outside text stays); an old package reading a store with the new keys and the reverse; night and comparison; a request with no plan yet; deleted denied file; a place both allowed and denied (last decides); branch unknown.

## Non-goals

No hook, no address filter, no command parser, no new command verb, no new store, no change of the ceilings, no measuring run, nothing under `measure/`, no edit of the owner's sentences in `forge/FACTORY.md` (name the paragraph that turns false, if any).

## Readers

`python -B forge/tools/dispatch.py context --all --owns factory/data/assignments.yaml factory/data/knowledge-keys.yaml factory/craft/onboarding.md factory/craft/questions-to-person.md factory/tools/knowledge/knowledge.go factory/tools/free/run.go factory/tools/free/changes.go factory/tools/opened/opened.go factory/docs/safety.md factory/docs/knowledge.md` (31.12.2026), live readers outside those owns:

- `assignments.yaml` (18): `factory/docs/free-request.md`; `tools/collect/collect_test.go`; `tools/free/{ask.go,brief_test.go,ceiling_test.go,run_test.go,state_test.go}`; `tools/rows/{assignments.go,assignments_test.go,free_stages_test.go}` and more: Grep the name yourself. `part_safety`: `run.go`, `next_test.go`, `tools/rows/testdata/briefs/amend-rows.txt`.
- `knowledge-keys.yaml` (31, most in forge/archive): `tools/free/{brief_test.go,stop_test.go}`; `tools/knowledge/{keys.go,knowledge_test.go,patterns_test.go}`; `tools/rows/walk_check_test.go`; the generated table in `factory/docs/knowledge.md`.
- `onboarding.md`, `questions-to-person.md`: `data/craft-pages.yaml`. `knowledge.go`: `tools/free/brief.go`, `measure/tools/arm.py`. `run.go`: `gates.go`, `onboard_test.go`. `changes.go`, `opened.go`: none by name.
- `docs/safety.md`: `factory/README.md`, `forge/FACTORY.md`, `forge/product-docs.json`. `docs/knowledge.md`: 14, among them `factory/README.md`, `docs/{craft-pages,free-request,story}.md`, `record.go`, `golden.json`.

Память: not searched: cloud host
