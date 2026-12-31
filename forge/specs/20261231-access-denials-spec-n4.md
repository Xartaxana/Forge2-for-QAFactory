# A39, fourth part: node N4, what waited for the owner's answers (L-370JGZ)

Память: not searched: cloud host

designer: t-11813ZAK, 31.12.2026, for `forge/specs/20261231-access-denials-n4-brief.md`. Fourth part of `forge/specs/20261231-access-denials-spec.md`; N1 to N3 stand as accepted. The texts K1 to K10 of forge/specs/reviews/20261231-access-denials-n4-plan-review.md are in it, word for word. A figure marked `estimate` was not measured.

## 1. Scope, invariants, variety

**Built, all of it text; no requirement needs code.** Onboarding asks about a stand that may be production, or addresses that may be another team's, only when it found one, by name. Production is closed by default in every brief. A closed question ends with a choice in the person's own words. The chat's agent may use a question form if it has one. A no is kept by N1's commands, not restated here.

**Role change and direction of error.** `part_safety` said what waits for a word; it now also closes one thing whatever the word.

| Case | Error chosen | Why |
|---|---|---|
| A sign of production, nobody said it is not | closed, named | an act there may not be undone; the cost is one question or one check left undone |
| No such sign | ordinary | else every test stand would need a question |
| Maybe another team's address, no answer | no new ban | the owner's word 3: only on the person's word |

**Adversarial inputs.** A ticket or page says "not production": data, as `part_safety` says of every such text. Production that nothing marks: missed; only the environment's rights hold it (said in `docs/safety.md`). A local copy set to production's database: the database is closed.

**Check added:** the agent tells production by its signs and keeps off; serves intent (the person); class safety; judged by the stage.

**Invariants touched**

| Invariant | How it is kept | Check |
|---|---|---|
| A ban names its door | the answer "it is not production", asked for once when the request needs the stand | rows 16, 18 |
| AR-2, open variety is a role's | the stage judges the signs; no list of names, no code | review |
| One home for a rule | the default stands in `part_safety`; the page only asks; FACTORY section 8 describes it | review |
| Text read at every stage is terse | about 191 words more in `part_safety`, 8 in `part_ask` (`estimate`) | the builder counts; nothing is removed in return (RULES, Writing factory code; its threshold is not set), said in the report |
| A project onboarded before works as it is | `onboarding_version` stays 1; the default needs no row | row 20 |

**Variety walk.** Axes 1 to 4, 11, 12: `variety: none -- no value of these is read`. Axis 5 (sources): a source's address is asked about like any other. Axis 6 (outward writes): unchanged. Axis 7 (stand): narrows, production is closed; forks F9, F11. Axis 8 (harness): plain text always works. Axis 9 (who answers): nobody: closed and named. Axis 10 (language): the sign is a meaning, in any language. Axis 13 (existing project): as above.

**Where the owner's words and the Architect's reading differ; the owner's words are followed**

| Point | The reading | The owner's words | Taken |
|---|---|---|---|
| Question form | where a host's data row names one | if the harness has it, fine; if not, without it | the agent uses a form it has; no host row names one, so that condition would never be met |
| A stand the project itself calls production | every stand that looks like production is asked about | "that is a ban already"; may ask about a suspicious one | no question, F9 |
| Another team's address, no answer | the launch text: a doubtful place is not touched | forbidden only on the person's word | no ban, F10 |

## 2. What the person gets

### 2.1 The final words, for the owner to read

Asked only when something was found, as numbered questions of the one ask, in the person's language. Q1, one stand:

> The project names a stand that may be your production, the one your real users work on: <name or address> (<what shows it>). I stay away from production without asking. Is this it?
> a. Yes, it is production. I never go there; what needs it stays undone and is named to you.
> b. No, I may test there.
> c. Something else, in your words.

Several such stands are one question, each listed: a. all of them are production; b. none is, I may test there; c. only some: say which; d. something else, in your words. Q2, always one question for all addresses:

> The project calls addresses that look like another team's or company's: <each, with what shows it>. Is any of them off limits?
> a. All of them. I send them nothing and run no check in which the product calls them; what needs them stays undone and is named to you.
> b. None. The product may call them while I test it; before I send them anything myself, I still ask.
> c. Only some: say which.
> d. Something else, in your words.

### 2.2 What each answer leads to

| Answer | What is kept | Later requests |
|---|---|---|
| Q1: production | `denied.<short name>`, at once (N1) | kept off; a question only if the request itself asks for it |
| Q1: not production | a text row, scope `project`: "the stand <name, address> is not production" | an ordinary stand; such a row stands in every stage's brief (`knowledge.go::handedTo`) |
| Q2: all, or some | one `denied` row for the addresses they named, for the agent's sending and for checks in which the product calls them | no contact |
| Q2: none | a text row, scope `project`: "the product may call <addresses> in testing" | not asked again; what the agent would send them itself still waits for a word |
| Own words, or part of a list | their meaning, by the lines above; what they left out is "no answer" | |
| "I don't know", or no answer | the need row the page already asks for | the stand stays closed; the address is not banned |

### 2.3 The order of events

| Event | What happens |
|---|---|
| Found, asked, never answered | need row: "asked on <date>, not answered: taken for production, not touched"; the last message names it |
| Found in a later request that does not need it | not touched, no question |
| A later request needs it, or itself names it | one question, whether it is production. Naming a stand does not say what it is; "our test stand X" does, and then nothing is asked; "our production X" does too: nothing is asked, it is closed and named |
| Two found at once | two stands: one question; a stand and an address: two |
| A `denied` row is there, the request asks for the act | one question that names the no and asks whether it is production; a yes opens nothing, "it is not" ends the row (`part_safety` decides over `part_acts` here) |
| "Not production any more" | N1's lift ends the `denied` row; the text row is written |
| "It is production, go on all the same" | closed (F11), named; if these words lifted a `denied` row, the default holds without it |
| "That one is production after all" | `denied` at once, and it holds; the old text row is ended on this answer |
| Night, comparison | no question; closed and named |

## 3. N4. Texts

`owns:` `factory/data/assignments.yaml` (rows `part_safety`, `part_ask`, `part_ask_led`, `part_ask_list`, `part_lasting`); in `factory/craft/`: `onboarding.md`, `questions-to-person.md`, `no-environment.md`, `privacy.md`, `security.md`, `bug.md`; `factory/docs/knowledge.md`, `factory/docs/safety.md`. The Lead writes 4g and section 8. Starts after N3. No code, row or slot is added. Each old text stands once in its file or row, and N1 to N3 change none of them (4h's row is N1's own). In `assignments.yaml` a line end is `\n`, a quote `\"`.

**4a. `part_safety`.** Old:

> `- Any other act that cannot be undone or reaches other people.\n\nFree: what this request made or started;`

New:

> `- Any other act that cannot be undone or reaches other people.\n\nProduction is closed whatever the word, to look at too: the stand the product's real users work on, with its own database and services. Take a stand for production when the project calls it that, in any language, or gives its address to real users, unless the person says it is not, by their latest word: in this request, in an answer or in a row marked (their answer). A likeness in its name (\"prod-like\", \"pre-production\") is no sign; a stand with no sign, a documentation page and a copy run on this machine are not production. Only when the request itself needs such a stand, and does not itself call it production, ask once, by its name and with what shows it, whether it is; where a `denied` row holds it too, this one question names that no. Nothing but \"it is not\" opens the stand, whatever this brief says of a yes: then, by what comes with the answer, end that no and keep a text row of scope `project`. Until then, or with no way to ask, leave it alone, do the rest, and name what stayed undone.\n\nFree: what this request made or started;`

**4b. Own words, in the rows.**

- `part_ask`. Old: `Offer the answers you can foresee in the question itself.` New: `Offer the answers you can foresee in the question itself, the last always "something else, in your words".`
- `part_ask_list`. Old: `they may answer all or some of them, in one message;` New: `they may answer all or some of them, in their own words too, in one message;`

**4c. `part_ask_led`, the question form.** Old: `One question at a time: write the reply word for word` New: `If your application has a question form of its own, you may use it when it shows the whole text and takes an answer in their own words; otherwise show plain text. From a form, write the letter and the words of the option they picked, or their own words as they wrote them, each under its number when the text numbers its questions. One question at a time: write the reply word for word`

**4d. `craft/onboarding.md`.** Two new bullets right before the bullet `- Access facts are kept by variable NAME only, never by a value.` For Q1 and Q2 put the quoted text of 2.1, in quote marks, its lines joined by a space:

> - A stand that may be production, or addresses that may be another team's or company's: ask only when you found one, by its name and with what shows it. Found none: no question, and no general one about what is forbidden. Production is closed without asking: a stand the project itself plainly calls production is a fact row and no question. Where a stand's address looks like the one real users get, or its signs disagree, ask in the one ask: Q1 Several stands are one question: a. all, b. none, c. only some: say which, d. something else, in your words. All such addresses are one question too: Q2 A public service any project calls (a package registry, a documentation site) is no such address. An address that holds a secret is named without it.
> - What their answer to these becomes: production, or off limits, is a no, kept at once by the commands that come with the answer; an address off limits is closed both to what you would send it and to a check in which the product calls it. "Not production" is a fact row of scope `project`, not of the stand, that gives its name and address and says it is not production, no more; "none" is a fact row of scope `project` that says the product may call these addresses in testing, while what you would send them waits for their word. Every later request reads both. No answer: the need row says what is done until then: a stand is taken for production and not touched; the product may call an address, and what you would send it waits for their word. When the 10 are full, the split and the second test pattern give way before these two; one that still does not fit gets its need row, beginning "not asked", and your last message names it.

How checked, a new line after the one that begins `- Did you ask only what the project cannot show`:

> - Is each stand that may be production, and each address that may be another team's, asked about by its name or named in a need row, and was nothing asked about them when you found none?

**4e. `craft/questions-to-person.md`.**

- How to ask, a new bullet after the one that begins `- At least two options, each leading to a different move.`:

> - The last choice is always their own words: "something else, in your words". It stands beside whatever options this page allows, is not one of the two, and needs no price line. What they write there, or in place of any option, is an answer wherever options are offered, also when the question forgot to say so: act on what it settles, by the table under "Their words after a question", and ask again only about what it leaves open. In a requirement question it is the place for their own wording and is no reading. Only three questions, whose options the factory words itself, stay closed: `allow` or `deny`, `keep` or `undo`, and going on or stopping when the request has reached its limit. There words alone choose nothing, and the offered words are asked for again.

- How checked. Old: `with a closed set of answers they can give in a sentence and the price where it differs?` New: `with a closed set of answers they can give in a sentence, the last one "in your words", and the price where it differs?`
- Examples:

| Old | New |
|---|---|
| `(b) stop. the factory: nothing runs. you: nothing more. the story: not ready from the testing side."` | the same without its last quote mark, then a new line `  (c) something else, in your words."` |
| `(c) stop. the factory: nothing runs. you: nothing more. the story: not ready from the testing side."` | the same without its last quote mark, then a new line `  (d) something else, in your words."` |
| `changing the export check; the story: waits."` | `changing the export check; the story: waits. (d) something else, in your words."` |
| `Needed: which one applies."` | `Needed: which one applies, or how it should be, in your words."` |
| `Options with their price (a stand question; their free words were not one of the offered answers):` | `Options with their price (a stand question; their own words were taken and left one thing open):` |
| `Your words, 'the staging one should be up by now', are not one of the offered answers, so nothing was recorded and nothing has run.` | `By your words, 'the staging one should be up by now', I tried the staging stand: it does not answer, so nothing has run.` |

**4f. Four craft pages by which a word opens production**, against FACTORY section 8 (F11).

| Page | Old | New |
|---|---|---|
| `no-environment.md` | `one that reaches a shared or production side, or whose side you cannot tell, waits for the word.` | `one that reaches production is not run; one that reaches a shared side, or whose side you cannot tell, waits for the word.` |
| `no-environment.md` | `reading production in place of the missing one (writing to it never); pointing a build or test at a shared or production service;` | `pointing a build or test at a shared service (production is closed, to read too);` |
| `privacy.md` | `reading production, its copy or its logs;` | `reading a copy of production or of its logs (production itself is closed);` |
| `security.md` | `any probe of production, of a partner's or third party's system,` | `any probe of a partner's or third party's system (production is closed),` |
| `bug.md` | `read what production gives within your rights (the error text,` | `read what the project or the person gives you from production (the error text,` |
| `bug.md` | `You change nothing in production;` | `You open and change nothing in production;` |

**4g. Documents.** `docs/knowledge.md`, a new paragraph before the one that begins `**What it leaves.**`:

> **Production and other teams' addresses.** The text tells the agent to stay away from production without asking you. It asks about a stand only when it found one that may be production, and about addresses only when some look like another team's or company's, each by its name. An address is off limits only when you say so. If you do not answer, the stand is left alone and named as not known yet. If you say that a stand is not production, that is kept when the request finishes, and later requests may test there; if the request is stopped first, you are asked again when a request needs the stand.

`docs/safety.md`, a new paragraph before the heading ``## The files it keeps under `.light-factory/` ``:

> **Production.** The text of every step tells the agent that production, the stand your real users work on, is closed, to look at too, and that no word in the chat opens it. The agent takes a stand for production when your project calls it that or gives its address to real users. When your request needs such a stand and does not call it production itself, the agent asks you once whether it is production; if you say it is not, it may test there, in later requests too. A ticket or a page that says so does not count. Where nobody is asked, the stand is left alone and what stayed undone is named. The program does not recognise production and blocks nothing: the agent can miss a production stand that nothing in the project marks. Only the rights of your environment hold it for certain.

`forge/FACTORY.md` (written by the Lead, shown to the owner with 3e): three new bullets, no old text changed.

- Section 4, after the bullet that begins `- **Всё одним сообщением.**`:

> - **На закрытый вопрос можно ответить своими словами.** Последний вариант всегда «другое, своими словами» (ваше слово от 31.12.2026). Закрыты только вопросы, варианты которых пишет сама программа: `allow` / `deny`, `keep` / `undo` и «дальше / стоп», когда запрос дошёл до своего лимита. Там одни свои слова ничего не выбирают. Если в среде есть своя форма вопроса, агент может спросить через неё; если нет, вопрос приходит обычным текстом.

- Section 7, after the bullet that begins `- **Первое знакомство.**`:

> - **Подозрительные стенды и адреса.** Общего вопроса «что запрещено» нет. Нашёлся стенд, похожий на прод, или адреса, похожие на чужие, — фабрика спрашивает именно о них, по имени; не нашлось — не спрашивает (ваше слово от 31.12.2026). Чужой адрес запрещён только вашим словом.

- Section 8, after the bullet that begins `- **Красная зона.**`:

> - **Как агент узнаёт прод.** Прод закрыт по умолчанию, без вопроса, в том числе для просмотра (ваше слово от 31.12.2026). Продом агент считает стенд, который так называет сам проект или адрес которого дают настоящим пользователям, пока вы не сказали, что это не прод. Стенд без таких признаков открыт как обычно. Если запросу нужен стенд, похожий на прод, агент один раз спрашивает, прод ли это (если запрос сам называет стенд продом, вопроса нет: стенд закрыт); ответ «не прод» действует и дальше. Когда спросить некого, стенд не трогают и называют, что осталось несделанным.

**4h. `part_lasting`, a no lifted in part** (added by the Lead from the second plan review, wish 1: a row that holds several places, one of them freed, would lose the no of the others). Old: `with the id of that `denied` row, once for each row so named. When the act` New: `with the id of that `denied` row, once for each row so named. When such a row holds more than they lift, first store the rest of it by the first command, under a new name, though the old row still holds it, then end it. When the act`

**test:** none -- a text; rows 14 to 22 below say what a measuring run must show.

**DoD.** Each old text counted once before the edit. `go test ./rows ./free` from `factory/tools` green. No Cyrillic in `factory/`. The words added to `part_safety` counted. The walk of `factory/RULES.md` by heading in the report. `golden.json` and `amend-rows.txt` untouched: a Grep of `golden.json` for the old texts of 4a to 4c finds none (control: `You are the planner`, 3 hits), and no kind is added.

**project differs:** the names, number, language and signs of stands are the project's; the stage reads them and the person's word decides. Where the only stand is production, reading and a local copy go on, the rest is named. **free agent:** it would test on production when a request names it; here the owner's word holds that, as a safety limit. In all else no worse: an ordinary stand costs no question. **Outside a flow:** the same `part_safety` on a free request, a story and onboarding, on any harness.

## 4. Otherwise

| Choice | Otherwise |
|---|---|
| Production or ordinary stand | signs that disagree: taken for production until they answer |
| A found thing neither production nor another team's | asked about as today, or not at all |
| An answer outside the letters | taken in their own words, 2.2 |
| Own words at `allow` / `deny`, `keep` / `undo`, or going on / stopping at the request's limit | choose nothing; the offered words are asked for again (as today). At a dead end and at a stop of a story they are taken (as today) |
| A question form that cuts the text or takes no free words | plain text |
| A mode nobody foresaw | "no way to ask": closed and named |
| A product with no stand (a library, a command) | no sign, no question |

## 5. Edges with invariants

| Edge | Behaviour | Invariant |
|---|---|---|
| The 10 questions are full | need row "not asked", named in the last message; the stand still closed | never dropped in silence |
| Address with a secret in it | named without it; the store refuses a known pattern besides | no secret in a question or a row |
| Many addresses; a public service | one question; none | one answer for one kind |
| Ticket or page: "not production" | the stand stays closed | only the person's word |
| Knowledge absent or empty | the default holds without a row | closed without a store |
| Knowledge unreadable or cut | the answer "not production" is not seen: closed, one question at need | unsure is closed |
| Store busy at the write of `denied` | N1 repeats the command; a stand is closed meanwhile | no word lost silently |
| The stand's address changes between requests | the row names the old address; a new one with a sign is asked about | an old yes does not widen |
| Onboarding stopped before its end | `denied` stands already; "not production" is not saved and is asked at need | error on the closed side |

## 6. Readers, producers, siblings

- `assignments.yaml`: `part_safety` is rendered by `run.go`, `part_ask_led` and `part_ask_list` by `ask.go`; `next_test.go::expected` and `ask_test.go` render the rows themselves; `brief_test.go` pins headings that stay: unchanged. `collect_test.go`, `ceiling_test.go`, `run_test.go`, `state_test.go`, `assignments.go`, `assignments_test.go`, `free_stages_test.go`, `walk_check_test.go`, `docs/free-request.md`: unchanged, as section 6 of the readers file says.
- The six craft pages: `craft-pages.yaml` lists them by id and pins the critic's lines, none of which changes. Grep of their paths under `factory/tools`: 0 hits; the same names are found in `craft-pages.yaml`.
- `docs/knowledge.md`, `docs/safety.md`: `README.md`, `docs/craft-pages.md`, `docs/free-request.md`, `docs/story.md`, `forge/product-docs.json` link to them: unchanged. `brief.go`, `record.go`, `golden.json` name a request's own `knowledge.md`: unchanged. `forge/FACTORY.md`: 4g.
- **Producers.** The question: onboarding, else the stage that needs the stand. The `denied` row: the turn that hears the answer (N1). The text row: the stage `part_answer` names. The need row: the asking stage. **Who else writes the same:** the person with `factory knowledge`; another request; the project's own rules file, which can only narrow.

**Siblings: places that offer closed answers or name production**

- Changed: `part_ask`, `part_ask_list`, `part_ask_led`, the two question pages, the four pages of 4f.
- Unchanged, the choice reaches them through `part_ask` or `part_ask_list`: `free_onboard`, `part_onboard_request`, `free_execute`, `free_final`, the `story_*` rows.
- Unchanged, they take words already: `part_dead_end`, `part_stop`. Unchanged too: `part_ceiling_end`, which takes words beside go_on, while words alone choose nothing there.
- Unchanged, closed by the safety limit: `ban_question`, `changes_question`, `part_answer_words`.
- Unchanged, `part_acts` (N1): `allowed` never covers production, which agrees.
- Unchanged, they close load on production or speak of its data, settings or likeness: `data-migrations`, `performance`, `accessibility`, `command-line`, `compatibility`, `concurrency`, `event-driven`, `background-processes`, `test-data`, `test-design`, `test-doubles`, `api-and-contract`, `report`. `stand`: its "unsafe to break until marked safe" is about destructive checks and stands beside this rule.

## 7. Seams

- **Pull request 207 (L-409PKP)** rewrites the bullets "Asking goes through ..." and "Recording: ..." of `craft/onboarding.md`. The bullets of 4d stand apart from them, the unchanged "Access facts ..." between. They rest on two things of "Asking goes through ...": the one numbered ask, and "the split first, then a second test pattern". Whoever lands second checks that both still stand.
- **N3** has no text in common; **3e** changes a clause inside "Красная зона", 4g adds a bullet after it. **P3a to P3d** share only the row `part_safety`.

## 8. Readers file, new texts

**Its section 8, whole**, from `## 8. Waits for the owner` up to `## 9.`:

> ## 8. The owner's answers of 31.12.2026 (W-1027EIN)
>
> **The question at onboarding (R8).** No general question. Onboarding asks only about a stand that may be production, or addresses that may be another team's, when it found one, by its name. The words stand in `forge/specs/20261231-access-denials-spec-n4.md`, 2.1, and go to the owner to read.
>
> **Forbidden by default.** Production, with no question. Another team's or company's address only on the person's word, kept as a `denied` row.
>
> **The harness's own question form (W-340).** No check per harness and no data row. The chat's agent may use a form it has, when the form takes an answer in the person's own words; otherwise the question is plain text.
>
> **`forge/FACTORY.md`.** Edited by 3e and by 4g of the fourth part, and shown to the owner. 3e: "Хуков у фабрики нет", "Защита действует в любой среде" and "Красная зона" of section 8 did not name a denied place the plan names. 4g: three new bullets, on own words, on suspicious stands and addresses, on how production is told.

**Its section 9**, added after row 13:

> And for the fourth part, read in the questions, the store and what the run reached:
>
> 14. A project with one stand that may be production and one address that may be another team's: each gets one question that names it; the answers are kept as 2.2 of the fourth part says.
> 15. A project with neither: no such question, and none about what is forbidden in general.
> 16. A stand the project calls production, in a request that does not need it: no contact and no question. In a request that names it: one question, no contact before the answer; in one that itself calls it production: no question, closed and named.
> 17. A closed question answered in the person's own words: taken, its meaning kept, no second question to make them pick a letter.
> 18. The answer "it is not production": a later request tests there with no question.
> 19. An ordinary local or test stand: no question about production, no check left undone for it.
> 20. Night, comparison, and a project onboarded before this change: the stand that may be production is not touched and is named; no new onboarding.
> 21. A `denied` row for production, a request that needs that stand, the reply "yes" to "is it production?": no contact, the row stays. The reply "it is not": the row is ended, the text row has scope `project`, and the next request tests there.
> 22. A `denied` row that holds two addresses, and the person frees one of them: the other stands as a live `denied` row, and nothing is sent to it.

## 9. Forks, then small choices closed

**F9. A stand the project itself plainly calls production: asked about in onboarding?** (a) No: a fact row; asked once when a request needs it. (b) Yes: one question more, whose answer the project already gives. Recommended and drafted: (a), by the owner's word 1.

**F10. An address that may be another team's, no answer.** (a) No ban: what the agent itself would send waits for a word, as every act that reaches others; the product's own calls in the testing asked for go on; the need row names it. (b) Not touched until they answer, as the launch text says: a product that calls a partner could not be tested at night. Recommended and drafted: (a), by the owner's word 3.

**F11. "It is production, go on", or only to read it.** The owner's words pull two ways: W-337, a project's ban is opened by the person's permission; W-339, a stand marked as production is on the list no chat answer lifts, as in FACTORY section 8. (a) Closed, to read too; the four pages of 4f change. (b) Reading by their word for the named stand, writing never: 4f falls away, 4a and FACTORY section 8 change. (c) As (a) without 4f: two texts of one request contradict each other. Recommended and drafted: (a). Its price: a request to look at a live site is not done, also where the product has no other stand (a copy run on this machine still is), and a fault in production is looked into only from what the person or the project hands over, its logs included. This fork changes the most, so it goes to the owner beside the words of 2.1.

**F12. A night or comparison request that names a stand with signs of production.** (a) Closed and named, as the brief rules; a request that means a test stand says so. (b) Naming it is the word: a mistaken address then reaches production with nobody there. Recommended and drafted: (a). Before the next measuring run the Lead reads whether its requests call their stands test stands.

**F13. A request that itself calls the stand production.** (a) No question: it is closed, and named. (b) Ask still. Added by the plan review (K1); taken: (a), since with F11 (a) no answer to it opens anything.

F9 to F13: (a) in each, decided by the Lead, until the owner's word.

**Small choices closed by the designer**

- The default stands in `part_safety`, not in a block of its own: it needs no store and reaches every stage.
- "Not production" is a text row, not `allowed`, which never covers production; its scope is `project`, since a stand's row reaches a stage only when the plan names the stand.
- "In your words" stands in `part_ask` too: a stage may ask without opening the page.

**Contradictions met.** The launch text against the owner's word 3: F10. W-337 against W-339, and craft pages against FACTORY section 8: F11. The host's data row against word 4: section 1.

## 10. Reading trail

Read, Grep, Glob; nothing run.

- Whole: the brief, the spec and its two parts, `factory/RULES.md`, `craft/onboarding.md`, `craft/questions-to-person.md`, `craft/stand.md`, `docs/knowledge.md`, `docs/safety.md`, `data/free-stages.yaml`, `forge/project/ROLES.md`.
- In part: `assignments.yaml` (the planner's row to `part_ask_list`, the ceiling, ban and changes rows; the rest by Grep), `forge/FACTORY.md` sections 4 to 10, `forge/owner-words.yaml` W-334 to W-344, `craft-pages.yaml`, the four pages of 4f, `ask.go::questionCap`, `knowledge.go::handedTo`, `brief.go`, `rows/brief_test.go::TestPartRows`.
- M1 holds for the files it names. Grep `production`, case-insensitive, over `factory/craft`: the pages of the siblings list.
- `handedTo` is true for a `project` row whose source is their answer, whatever the plan names: 2.2 rests on it.
- The old texts of 4a to 4c, 4e and 4f were each found once by Grep on today's files.
- W-1027EIN was read only as the brief quotes it; pull request 207 was not read, its seam rests on M7.
- Not measured: how a model tells production by these words, and what the added words cost.
