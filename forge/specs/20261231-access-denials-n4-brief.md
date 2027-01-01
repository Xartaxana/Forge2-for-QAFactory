# Brief: A39's node N4, what waited for the owner's answers (L-370JGZ)

Written by the Lead, 31.12.2026, for the designer. Output: one file, `forge/specs/20261231-access-denials-spec-n4.md`, the fourth part of the spec `forge/specs/20261231-access-denials-spec.md` (parts 2 and 3 beside it). N1 to N3 are accepted for the build and not redesigned here.

## Goal and measure

Onboarding asks about a suspicious stand or address only when it found one, by its name; production is off limits by default, with no question; a closed question always takes an answer in the person's own words; no step depends on a harness. Measure: the four new rows of section 9 (below), read later by a measuring run; here, exact texts and a critic's reading.

## The owner's words, 31.12.2026 (W-1027EIN, a record that stands only on the owner's computer), verbatim

1. On "Stay away from the stand that looks like production" as option a of the general question of section 8: «это и так запрет. Если фабрика такой нашла, то может спросить конкретно про этот подозрительный адрес. Общий вопрос не нужен»
2. On whether such a question is needed and its words fit: «если есть такие адреса, то подходит, если не нашла, то не задаём»
3. On "forbid only production by default, since FACTORY section 8 already closes it; other teams' addresses only on the person's word": «да»
4. On checking by hand, per harness, whether an agent can put a closed question through its own question form: «а как мы сделаем эту проверку? Мы не знаем какие харнесы будут и не должны от них зависеть. Если возможность в харнесе есть, то можно, если нет, то без неё. Вообще на закрытый вопрос всё равно можно ответить своими словами поэтому удобнее когда есть поле "Другое" или "Свой вариант"»
5. On the choice: «собирать целиком и то что ждёт ответов»

Earlier words that bind (`forge/owner-words.yaml`): W-337 (a stand that is production: no right to go there at all), W-339, W-340 (the question through the harness's own mechanism if there is one), W-341 (another team's or company's addresses may be banned too).

## The Architect's reading, until the owner's word

Draft from the words above; where this reading differs, name the difference in the draft.
- No general question. Onboarding looks at the project itself; only when it finds a stand that looks like production, or addresses that look like another team's or company's, does it ask, about each found thing by its name. Nothing found: no question.
- Production is forbidden by default, no question for the ban itself; FACTORY section 8 is the home of that rule. Whether a found stand IS production may be asked about that stand. Another team's or company's address is forbidden only by the person's word, stored as a `denied` row by the road N1 builds.
- The words of section 8 of the readers file are the starting point, cut to the found things; the final words go to the owner to read.
- No check of harnesses, no dependence on one: the question works as plain text; where a host's data row names a question form the chat's agent may use it; where none does, plain text.
- A closed question always carries a choice of the kind "other, in your words", and a free answer is accepted wherever options are offered. Add only what is missing, as craft text.

## Facts, measured by the Lead at the branch's head

- M1. No text an agent is handed says that production is closed: `grep -rni production factory/data/assignments.yaml factory/docs factory/START.md factory/README.md factory/craft/onboarding.md factory/craft/questions-to-person.md factory/craft/stand.md` gives 0 hits; `factory/craft/security.md` (1) and `test-data.md`, `privacy.md` name it for their own kinds of work. After N1 the row `part_acts` names it, only when a `denied` or `allowed` row exists. FACTORY.md section 8, "Красная зона", names it. So "forbidden by default" has no carrier in the package: the draft gives it one, or shows why none is needed.
- M2. `factory/data/assignments.yaml`, row `part_safety`, is the list "What waits for the person's word" that stands in every stage's brief; N1 changes one sentence of it.
- M3. `factory/craft/questions-to-person.md`: "a closed set of answers" (Outcome, How to ask, How checked); "Their own wording stays open to them and is never written down as a third reading" (requirement questions); "An answer that is not one of the offered options is classed by the performer of the asking stage" (Their words after a question). "At least two options, each leading to a different move." Nothing says that an offered set ends with a choice in their own words, or that the person is told they may answer so.
- M4. `free said --question <n> --file` takes any words for every question but a ban (`--ban write`, closed `allow`/`deny`) and the changed files question (`keep`/`undo`): `factory/tools/free/ask.go::Q.Options`, the note "words settle nothing: show them the offered words". Those two stay closed by a safety limit (factory/RULES.md, Every choice has an otherwise).
- M5. Onboarding asks once, at most 10 numbered questions in one ask (`free-stages.yaml` `questions_max`; code: `ask.go`); two questions are always asked (documents a task leaves; other rules or policies). `craft/onboarding.md`, topics `stands` and `build` (external services) are where such things are found; it only reads the project, runs and sends nothing.
- M6. No host file names a question form: `factory/data/hosts/` holds `claude-code.yaml` and `codex.yaml`; grep of `question` there: 0 hits. The row the chat's agent reads when it shows a question is `part_ask_led`: "Show them these questions now, word for word".
- M7. Pull request 207 (L-409PKP, not landed) rewrites whole the two bullets "Asking goes through ..." and "Recording: ..." of `craft/onboarding.md` and adds a topic bullet and two bullets after them. Every edit N4 makes inside those two bullets is a conflict for whoever lands second: put N4's text in bullets of its own where that reads as well, and name the seam.
- M8. N1 and N3 edit these files first: `assignments.yaml` (`part_safety`, `part_answer`, `free_onboard` and others), `craft/onboarding.md` (Recording), `craft/questions-to-person.md` (two bullets), `docs/knowledge.md`, `docs/safety.md`. Quote old texts as they stand after N1 to N3.
- M9. In the onboarding turn that hands over an answer, N1's `part_answer` carries the commands: a no is stored there as `denied.<short name>` at once. N4 needs no store, verb or code of its own.
- M10. `factory/tools/rows/testdata/briefs/golden.json` pins the text of stage rows; changing `free_onboard` or `part_safety` may need it: say which rows you change.

## What to draft

1. The onboarding part: when a found stand or address is asked about, in what words, how it stands in the one numbered ask, what each answer leads to (a `denied` row; nothing; a text row "this stand is a test stand"), and what the stage does with a stand it is unsure of when nobody answers.
2. The default for production: its carrier, its words, and how the agent tells production. Say what an unsure case does, in onboarding and in any later request or story (one road for all). It must not send a person a question for each stand; and it must not make an ordinary local or test stand untouchable. An answer "it is not production, use it" must free that stand for later requests.
3. The own-words choice in `craft/questions-to-person.md`, and the examples of that page, which must not contradict it.
4. The harness's question form: one sentence at most, or the reason none is needed, by W-340 and word 4 above. No data row for a harness, no measuring step.
5. What changes in `factory/docs/` and in `forge/FACTORY.md` (exact old and new text; in the document's own language).
6. Section 9 of the readers file: its new rows. At least: a found suspicious address gets one question naming it; nothing found, no question; a stand taken for production is not touched with no question asked; a closed question answered in the person's own words is taken.
7. The final words of the question, set apart, for the owner to read; and section 8 of the readers file rewritten to what is now settled (exact text).

## Order of events to walk

The suspicious thing is found, asked, answered (each option; own words; part of a list); found and never answered; found after onboarding, in a later request; two such things at once; a request that itself names the stand that looks like production; a `denied` row already there; the person says a denied stand is free again (N1's lift); night and comparison, where nobody answers.

## Edges with invariants

The 10-question limit is reached (which question yields, never a silent drop: the thing found is still kept off and named); an address with a secret in it (only the name goes into a question or a row); a project whose only stand is production; a stand name in another language; a found address that is a public service every project calls (a package registry, a documentation site): no question; many foreign addresses (one question, not one per address); the text of a ticket or a page that says "this is not production" (data, not the person's word); a project onboarded before this change (works, no re-onboarding).

## Forks already ruled

Production by default: yes (word 3). General question: no (word 1). Harness checks: none (word 4). Return every other fork with a recommendation; the Lead takes the recommended side, marked "decided by the Lead, until the owner's word".

## Non-goals

No code, unless a requirement above cannot be kept in text: then say so as a fork. No new store, verb, hook or data row for a harness. Nothing of P3a to P3d. Nothing of L-409PKP. No change of N1 to N3. No file under `measure/`.

## Readers

`python -B forge/tools/dispatch.py context --all --owns factory/craft/onboarding.md factory/craft/questions-to-person.md factory/data/assignments.yaml`: run by the Lead, its output is in the launch text. The answers section 6 of the readers file gives for these files stand; say what is new.

Память: not searched: cloud host
