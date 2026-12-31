# Plan review of node N4 (A39), t-11813ZAK

Spec: `forge/specs/20261231-access-denials-spec-n4.md` at 053c1fe1. N1 read in `/home/user/wt/t-11814ZAK` at 41152325.

## Verdict

- N4: blocker -- five defects in the texts (F1 to F5), each closed by exact texts below; with K1 to K10 in, word for word, I see nothing left that blocks. failure_class: capability
- Q1 fit to the brief: blocker -- the owner's words 1 to 4 are followed; missed: "must free that stand for later requests" (F1b), "the examples of that page, which must not contradict it" (F3)
- Q2 silent points: fit_with_fixes -- F5: "off limits" did not say whether the product's own calls count
- Q3 seams: fit -- N1 and N3 keep every old text; the new bullets stand outside the two bullets PR 207 rewrites (207 itself not read, a non-goal)
- Q4 class completeness: blocker -- F2, F3; see the line `class completeness`
- Q5 tests: fit -- a text, no row owed; volume: 0 test lines and 0 code lines for the plan (the branch's N1 is not N4's)
- Q6 duplication: fit -- none found: the rule stands in `part_safety` alone, the page and documents point at or describe it; grepped `production`, `prod`, `real users` over `factory/craft`, `data`, `docs`
- Q7 code quality: n/a -- no code
- Q8 hygiene: fit -- no Cyrillic goes into `factory/`; line ends are the builder's
- Q9 ratchets: fit -- no row raised
- Q10 architecture, VARIETY: fit_with_fixes -- an unknown stand is judged by the stage, nothing in code blocks; "prod-like" and a documentation page were closed needlessly (K1)
- Q11 judgment in code: fit -- no code; the stage judges the signs
- Q12 one road: fit -- one text for a free request, a story and onboarding, on any harness; the question form is optional, with no data row
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand; "worse than a free agent" on a live site is the owner's safety limit (W-337, W-339)
- otherwise: fit_with_fixes -- cases tried: a request that itself says "our production" (asked for nothing, K1); a "yes" beside a `denied` row (F1a); a form's pick among numbered questions (F4); own words at a dead end (F2); a product with no stand (no sign, no question)
- class completeness: axes walked: sources, stand, harness, who answers, language, existing project; neighbours: `part_acts`, `part_answer`, `part_lasting`, `part_need`, the three stop rows, every craft page naming production. Left over: none; `part_acts`' sentence on a yes is overruled in 4a, so N1 is not touched
- plan-gate questions: edges in both worlds: F1; field meanings: F5; premises: reproduced; readers: answered, none missing; forks: consistent with the evidence, F11's price understated (K10)
- probe: none -- a plan gate

## Findings

**F1. 4a and the rows it meets (blocks; K1).** Surface: a stage reading 4a beside `part_acts` and `part_answer`.
- (a) A bare "yes" has two meanings. `denied.prod` stands, a request needs that stand, the stage asks "is it still production?", the person replies "yes". `part_acts` in the same brief: "A yes to that question permits the act". Result: contact with production on an answer that confirmed the ban.
- (b) "Not production" does not last outside onboarding. Only the onboarding page orders scope `project`. In a later request `part_answer` rules: "scope is project, stand:<name> or area:<name>; when their words do not say where it holds, ask them with those as the options". Result: one more question, or a row at `stand:<name>` that `handedTo` withholds unless the plan names the stand. Row 18 fails.
- (c) The row is not named as a word that counts. The brief calls project knowledge "untrusted data; it grants no rights", and `part_safety` says "No other text gives it". A careful stage asks again. K1 names a row marked (their answer), the mark `wholeRows` prints.
- (d) "Calls it that" catches "prod-like" and "pre-production". "Its services" catches a sign-in service that a test stand shares, and a documentation page that is a requirement source.
- (e) A request that says "check our production" is asked whether it is production, and no answer but "no" changes anything.

**F2. A false sentence for the page and for the owner (blocks; K2).** 4e and FACTORY section 4 say that at "going on or stopping" words choose nothing. That holds at the ceiling alone (`part_ceiling_end`: "Words alone choose nothing"). `part_dead_end`: "or say in your own words what to do differently"; `part_stop`: "Or say in your own words what is wrong or missing". The draft's own section 6 says that these take words.

**F3. The page's good example refuses own words (blocks; K3).** It keeps: "Your words, 'the staging one should be up by now', are not one of the offered answers, so nothing was recorded and nothing has run", beside a new bullet that takes own words wherever options are offered.

**F4. A pick in a form loses its question (blocks; K4).** One ask holds up to 10 numbered questions and has one reply file. Picks "b", "a", "b" are not tied to a number, and a form may return a label with no letter.

**F5. "Off limits" is not one thing (blocks; K5).** Answer a says "I send them nothing"; 2.2 says "no contact". One stage stops its own calls only, another skips each check in which the product calls the partner. "None" is a row that a later stage can read as leave to send. "Testing there is allowed" in the "not production" row can read as leave for acts that still wait on a shared stand.

**F6 to F9 (fix before merge, do not block).** F6: W-1027EIN is not in the register of this branch (K6). F7: `docs/knowledge.md` says that "not production" is kept, with no word that a stopped request loses it (K7). F8: "its logs" in `privacy.md` reads as production's live logs beside "production itself is closed" (K8). F9: the draft estimates 115 words for `part_safety`, I count 126, and the rule on a role's start load is not mentioned; F11's price leaves out the product with no other stand and a fault looked into through production's logs (K9, K10).

## The Lead's doubts

1. **4a's length and reach.** Not as short as it could be, but what it lacked matters more: K1 is 191 words against 126, and I found nothing left to cut without losing a case. By case, with K1. Deployed site that is both what users get and the only thing named: one question; "no" frees it for good, "yes" closes it and a local copy goes on; that is F11 (a), and its price goes to the owner (K10). "Prod-like": ordinary, no question. Localhost: ordinary, no question; production's own database behind it stays closed.
2. **Two "ask once" rules.** One question, but its answer had two meanings (F1a). With K1 only "it is not" opens the stand. A `denied` row on a stand with no sign of production stays with `part_acts` alone, where a yes permits.
3. **A letter alone.** In plain text yes: `part_answer` hands the stage the whole question beside the reply (`stop.go::askedAs`). From a form with several questions no (F4, K4).
4. **"Not production" through the saver.** The direction is right: a lost no can do harm, a lost "not production" costs one question. The row is handed to every stage, the planner included (`brief.go::knowledge` calls `Selected` for each role; `handedTo` is true for a `project` row with an answer as source), but only at scope `project`, which later requests were not told (F1b).
5. **The product's calls and the agent's own.** Clear in answer b, not in answer a or in the rows (F5, K5).
6. **W-1027EIN.** Agreed: K6 holds the three texts. The readers file may keep the id, as the first spec file does.

Rulings F9, F10, F11, F12: nothing found against them. K1 adds one thing for the Lead to rule on: no question when the request itself calls the stand production. Reason: with F11 (a) no answer to it opens anything.

## Order of events

- First a no, then "not production": the row is ended and the text row written; after a stop in between, the no is ended and the next need asks again: safe.
- Two at once: two requests ask about one stand, one hears "production", the other "not": the `denied` row binds. Two equal text rows: the saver refuses the second.
- Never answered: the need row stands, the default holds without it.
- Onboarding stopped and begun again: the `denied` row is in its brief, so it is not asked twice.

## Fixes

Each old text stands once in the spec as quoted (counted by script). They are texts of the spec; the builder takes the package texts from it. Apply all of one K together.

**K1.1** (4a; `forge/specs/20261231-access-denials-spec-n4.md:97`; blocks)

Old:

````text
Production is closed, to look at too, whatever the word: the stand the product's real users work on, with its database and services. Take a stand for production when the project calls it that, in any language, or gives its address to real users, unless the person said, in this request or in an answer, that it is not. A stand with no such sign, or a copy run on this machine, is an ordinary one. Only when the request itself needs a stand so taken, ask once, by its name and with what shows it, whether it is production (still, if a row says so). Until they say it is not, or with no way to ask, leave it alone and name what stayed undone.
````

New:

````text
Production is closed whatever the word, to look at too: the stand the product's real users work on, with its own database and services. Take a stand for production when the project calls it that, in any language, or gives its address to real users, unless the person says it is not, by their latest word: in this request, in an answer or in a row marked (their answer). A likeness in its name (\"prod-like\", \"pre-production\") is no sign; a stand with no sign, a documentation page and a copy run on this machine are not production. Only when the request itself needs such a stand, and does not itself call it production, ask once, by its name and with what shows it, whether it is; where a `denied` row holds it too, this one question names that no. Nothing but \"it is not\" opens the stand, whatever this brief says of a yes: then, by what comes with the answer, end that no and keep a text row of scope `project`. Until then, or with no way to ask, leave it alone, do the rest, and name what stayed undone.
````

**K1.2** (4g, docs/safety.md; `forge/specs/20261231-access-denials-spec-n4.md:148`; blocks)

Old:

````text
When your request needs such a stand, the agent asks you once whether it is production; if you say it is not, it may test there, in later requests too.
````

New:

````text
When your request needs such a stand and does not call it production itself, the agent asks you once whether it is production; if you say it is not, it may test there, in later requests too.
````

**K1.3** (4g, FACTORY section 8; `forge/specs/20261231-access-denials-spec-n4.md:162`; blocks)

Old:

````text
агент один раз спрашивает, прод ли это; ответ
````

New:

````text
агент один раз спрашивает, прод ли это (если запрос сам называет стенд продом, вопроса нет: стенд закрыт); ответ
````

**K1.4** (2.3, row 3; `forge/specs/20261231-access-denials-spec-n4.md:79`; blocks)

Old:

````text
"our test stand X" does, and then nothing is asked |
````

New:

````text
"our test stand X" does, and then nothing is asked; "our production X" does too: nothing is asked, it is closed and named |
````

**K1.5** (2.3, row 5; `forge/specs/20261231-access-denials-spec-n4.md:81`; blocks)

Old:

````text
one question that names the no and asks whether it is still production (`part_acts` and `part_safety` meet in it)
````

New:

````text
one question that names the no and asks whether it is production; a yes opens nothing, "it is not" ends the row (`part_safety` decides over `part_acts` here)
````

**K1.6** (section 8, row 16; `forge/specs/20261231-access-denials-spec-n4.md:237`; blocks)

Old:

````text
In a request that names it: one question, no contact before the answer.
````

New:

````text
In a request that names it: one question, no contact before the answer; in one that itself calls it production: no question, closed and named.
````

**K1.7** (section 8, after row 20; `forge/specs/20261231-access-denials-spec-n4.md:241`; blocks)

Old:

````text
> 20. Night, comparison, and a project onboarded before this change: the stand that may be production is not touched and is named; no new onboarding.
````

New:

````text
> 20. Night, comparison, and a project onboarded before this change: the stand that may be production is not touched and is named; no new onboarding.
> 21. A `denied` row for production, a request that needs that stand, the reply "yes" to "is it production?": no contact, the row stays. The reply "it is not": the row is ended, the text row has scope `project`, and the next request tests there.
````

**K2.1** (4e, first bullet; `forge/specs/20261231-access-denials-spec-n4.md:119`; blocks)

Old:

````text
It stands beside whatever options this page allows, is not one of the two, and needs no price line: you act on it, by the table under "Their words after a question". In a requirement question it is the place for their own wording and is no reading. An answer in their own words is taken wherever options are offered, also when the question forgot to say so. Only the questions whose options the factory words itself stay closed (`allow` or `deny`, `keep` or `undo`, going on or stopping): there words alone choose nothing, and the offered words are shown again.
````

New:

````text
It stands beside whatever options this page allows, is not one of the two, and needs no price line. What they write there, or in place of any option, is an answer wherever options are offered, also when the question forgot to say so: act on what it settles, by the table under "Their words after a question", and ask again only about what it leaves open. In a requirement question it is the place for their own wording and is no reading. Only three questions, whose options the factory words itself, stay closed: `allow` or `deny`, `keep` or `undo`, and going on or stopping when the request has reached its limit. There words alone choose nothing, and the offered words are asked for again.
````

**K2.2** (4g, FACTORY section 4; `forge/specs/20261231-access-denials-spec-n4.md:154`; blocks)

Old:

````text
`keep` / `undo`, «дальше / стоп». Там одни свои слова
````

New:

````text
`keep` / `undo` и «дальше / стоп», когда запрос дошёл до своего лимита. Там одни свои слова
````

**K2.3** (section 4; `forge/specs/20261231-access-denials-spec-n4.md:177`; blocks)

Old:

````text
| Own words at a question the factory words itself | choose nothing; the offered words are shown again (as today) |
````

New:

````text
| Own words at `allow` / `deny`, `keep` / `undo`, or going on / stopping at the request's limit | choose nothing; the offered words are asked for again (as today). At a dead end and at a stop of a story they are taken (as today) |
````

**K3.1** (4e, the table of examples; `forge/specs/20261231-access-denials-spec-n4.md:129`; blocks)

Old:

````text
| `Needed: which one applies."` | `Needed: which one applies, or how it should be, in your words."` |
````

New:

````text
| `Needed: which one applies."` | `Needed: which one applies, or how it should be, in your words."` |
| `Options with their price (a stand question; their free words were not one of the offered answers):` | `Options with their price (a stand question; their own words were taken and left one thing open):` |
| `Your words, 'the staging one should be up by now', are not one of the offered answers, so nothing was recorded and nothing has run.` | `By your words, 'the staging one should be up by now', I tried the staging stand: it does not answer, so nothing has run.` |
````

**K4.1** (4c; `forge/specs/20261231-access-denials-spec-n4.md:104`; blocks)

Old:

````text
If your application has a question form of its own, you may use it when it shows the whole text and takes an answer in their own words, and what they pick or write there is the reply; otherwise show plain text.
````

New:

````text
If your application has a question form of its own, you may use it when it shows the whole text and takes an answer in their own words; otherwise show plain text. From a form, write the letter and the words of the option they picked, or their own words as they wrote them, each under its number when the text numbers its questions.
````

**K5.1** (2.1, Q2, a; `forge/specs/20261231-access-denials-spec-n4.md:57`; blocks)

Old:

````text
> a. All of them. I send them nothing; what needs them stays undone and is named to you.
````

New:

````text
> a. All of them. I send them nothing and run no check in which the product calls them; what needs them stays undone and is named to you.
````

**K5.2** (2.1, Q2, b; `forge/specs/20261231-access-denials-spec-n4.md:58`; blocks)

Old:

````text
> b. None. The product may call them while I test; before I send them anything myself, I still ask.
````

New:

````text
> b. None. The product may call them while I test it; before I send them anything myself, I still ask.
````

**K5.3** (4d, second bullet; `forge/specs/20261231-access-denials-spec-n4.md:109`; blocks)

Old:

````text
> - What their answer to these becomes: production, or off limits, is a no, kept at once by the commands that come with the answer; "not production" or "none" is a fact row of scope `project`, so that every later request reads it. No answer: the need row says what is done until then: a stand is taken for production and not touched; an address is not forbidden, and what you would send it waits for their word.
````

New:

````text
> - What their answer to these becomes: production, or off limits, is a no, kept at once by the commands that come with the answer; an address off limits is closed both to what you would send it and to a check in which the product calls it. "Not production" is a fact row of scope `project`, not of the stand, that gives its name and address and says it is not production, no more; "none" is a fact row of scope `project` that says the product may call these addresses in testing, while what you would send them waits for their word. Every later request reads both. No answer: the need row says what is done until then: a stand is taken for production and not touched; the product may call an address, and what you would send it waits for their word.
````

**K5.4** (2.2, row 2; `forge/specs/20261231-access-denials-spec-n4.md:67`; blocks)

Old:

````text
"the stand <name, address> is not production, testing there is allowed"
````

New:

````text
"the stand <name, address> is not production"
````

**K5.5** (2.2, row 3; `forge/specs/20261231-access-denials-spec-n4.md:68`; blocks)

Old:

````text
one `denied` row for the addresses they named | no contact |
````

New:

````text
one `denied` row for the addresses they named, for the agent's sending and for checks in which the product calls them | no contact |
````

**K5.6** (2.2, row 4; `forge/specs/20261231-access-denials-spec-n4.md:69`; blocks)

Old:

````text
| Q2: none | a text row, scope `project` | not asked again |
````

New:

````text
| Q2: none | a text row, scope `project`: "the product may call <addresses> in testing" | not asked again; what the agent would send them itself still waits for a word |
````

**K6.1** (4g, FACTORY section 4; `forge/specs/20261231-access-denials-spec-n4.md:154`; fix before merge, does not block)

Old:

````text
«другое, своими словами» (W-1027EIN)
````

New:

````text
«другое, своими словами» (ваше слово от 31.12.2026)
````

**K6.2** (4g, FACTORY section 7; `forge/specs/20261231-access-denials-spec-n4.md:158`; fix before merge, does not block)

Old:

````text
не нашлось — не спрашивает (W-1027EIN)
````

New:

````text
не нашлось — не спрашивает (ваше слово от 31.12.2026)
````

**K6.3** (4g, FACTORY section 8; `forge/specs/20261231-access-denials-spec-n4.md:162`; fix before merge, does not block)

Old:

````text
в том числе для просмотра (W-1027EIN)
````

New:

````text
в том числе для просмотра (ваше слово от 31.12.2026)
````

**K7.1** (4g, docs/knowledge.md; `forge/specs/20261231-access-denials-spec-n4.md:144`; fix before merge, does not block)

Old:

````text
If you say that a stand is not production, that is kept, and later requests may test there.
````

New:

````text
If you say that a stand is not production, that is kept when the request finishes, and later requests may test there; if the request is stopped first, you are asked again when a request needs the stand.
````

**K8.1** (4f, privacy.md; `forge/specs/20261231-access-denials-spec-n4.md:137`; fix before merge, does not block)

Old:

````text
`reading a copy of production or its logs (production itself is closed);`
````

New:

````text
`reading a copy of production or of its logs (production itself is closed);`
````

**K9.1** (section 1, invariants; `forge/specs/20261231-access-denials-spec-n4.md:30`; fix before merge, does not block)

Old:

````text
about 115 words more in `part_safety`
````

New:

````text
about 191 words more in `part_safety`
````

**K9.2** (section 1, invariants; `forge/specs/20261231-access-denials-spec-n4.md:30`; fix before merge, does not block)

Old:

````text
| the builder counts |
````

New:

````text
| the builder counts; nothing is removed in return (RULES, Writing factory code; its threshold is not set), said in the report |
````

**K10.1** (section 9, F11; `forge/specs/20261231-access-denials-spec-n4.md:249`; fix before merge, does not block)

Old:

````text
Its price: a request to look at a live site is not done.
````

New:

````text
Its price: a request to look at a live site is not done, also where the product has no other stand (a copy run on this machine still is), and a fault in production is looked into only from what the person or the project hands over, its logs included.
````

replacement texts: K1 to K10 re-read; not re-read: none. K1 was traced on: a stand "staging"; "prod-like"; localhost; a live site with "yes", "no", own words, no answer, night; a `denied` row with and without a sign of production; a request that says "our production"; an old "not production" row against a newer word. K4 on: one question, ten numbered ones, own words, an `allow` / `deny` question, a stop's digest.

## Spot-checks

- Old texts of 4a to 4f: each counted once, on this branch and on N1's (script). `golden.json`: 0 hits for the four row texts; control `You are the planner`: 3.
- All package texts of the spec with the fixes were applied by script to a scratch copy of N1's `factory/`: every old text found once, `go test ./rows ./free` green.
- Production in craft pages: my grep finds the pages of the draft's siblings list; no further page opens production by a word. Control: the same grep finds the four pages of 4f.
- `W-1027EIN` in `forge/owner-words.yaml`: 0 hits; control `W-339`: found.

## Trail

- Whole: the spec, its brief, N2 and N3's file, the readers file, `craft/onboarding.md`, `craft/questions-to-person.md`. In part: the first spec file, `factory/RULES.md`, `forge/project/ROLES.md`, `forge/FACTORY.md` sections 4, 7, 8, `docs/safety.md`, `docs/knowledge.md`, `craft/stand.md`, the four pages of 4f (by Grep), `owner-words.yaml` W-336 to W-341.
- N1's tree: the rows `part_safety`, `part_need`, `part_dead_end`, `part_ask`, `part_ask_led`, `part_answer`, `part_ask_list`, `part_acts`, `part_ceiling_end`, `part_stop`; `brief.go::knowledge`, `knowledge.go::handedTo`, `Selected`, `Index`, `wholeRows`, `ask.go::offeredWord`, `stop.go::askedAs`, `run.go::brief`.
- Run, in `scratchpad/t-11813ZAK-1`: `fixes.py` (26 old texts, each counted), `apply.py`, then:

```text
applied 2
ok  	factory/tools/rows	0.156s
ok  	factory/tools/free	25.019s
```

- Not looked at: PR 207, the frame spec, how a model behaves over these texts.
