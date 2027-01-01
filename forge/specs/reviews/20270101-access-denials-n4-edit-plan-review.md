# Plan review of the N4 edit of 01.01.2027 (A39), t-11833RDB

Reviewed: `git diff 5522087d6 4b1aa2500 -- forge/specs forge/FACTORY.md`, read beside the rendered rows of `factory/data/assignments.yaml` at 4b1aa2500. n4 = `forge/specs/20261231-access-denials-spec-n4.md`; readers = `forge/specs/20261231-access-denials-spec-readers.md`.

## Verdict

- N4 edit: blocker -- the direction is right, but the new production paragraph fails rows 25 and 27 and lets an old row outrank a newer word (F1 to F3). failure_class: `spec`. 9 fixes: F1 to F7 block, F8 and F9 do not
- 4a `part_safety`: blocker -- F1, F2, F3, F4; one replacement text serves all four, 191 words
- 4d `onboarding.md`: blocker -- "none" and "only some" mean two things in one bullet; an unlisted sentence undoes answer b (F5)
- 4f four pages: fit -- each new text agrees with 4a and with the sentence it stands in
- 4g documents: fit_with_fixes -- F6, F8
- 4i `part_acts`: blocker -- its "ask once" meets the ban on asking for a change (F4)
- 4j `part_lasting`: blocker -- sends a story's middle step to a list it has not got (F7)
- old texts of 4a, 4d, 4f, 4g, 4i, 4j: fit -- each found exactly once in the named file or row, by fixed string, case-sensitive, at 4b1aa2500
- premise "no code closes looking or reads the meaning of these rows": fit -- reproduced, see Spot-checks
- F14, F15, F16, F17: fit -- each is the safe side; F15 is a yes the person can see in the option
- F13 under F11 (b): fit_with_fixes -- its stated reason is gone (F4)
- Q1 fit to the Architect's reading: blocker -- F1, F2, F3
- Q2 silent points: fit_with_fixes -- a look that is needed but not asked for (F4); a lasting yes at night (F8)
- Q3 seams: fit -- additive; F5 touches one clause of the bullet "Recording", which pull request 207 rewrites: whoever lands second checks it
- Q4 class completeness: blocker -- three sentences made false and not listed (F5, F6, F8)
- Q5 tests: fit -- a text, `test: none`; test 0 / code 0, for the plan and the branch share it adds
- Q6 duplication and consistency: fit_with_fixes -- n4 section 8 no longer equals the readers' section 8 it calls "whole" (F9)
- Q7 code quality: n/a -- no code
- Q8 hygiene: fit -- no Cyrillic in the texts meant for `factory/`
- Q9 ratchets: fit -- no row touched
- Q10 architecture: fit_with_fixes -- AR-2 kept (the stage judges); "a ban names its door" fails for the needed look (F4)
- Q11 judgment in code: fit -- none moved
- VARIETY: fit -- an unknown stand or act is judged by the stage, no code blocks; doubt costs one question or one named gap
- one road (Q12): fit -- no language, product or harness named; every route gets the same `part_safety`
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand and cover looking
- otherwise: fit_with_fixes -- cases tried: "our production X shows a wrong price, find out why" (no door, F4); three suspect stands, "only some: the first" (F5); an address production also uses (F1); a reply "go on" (asked again, right); a search the product saves (named, right); a mode nobody foresaw (closed, right)
- class completeness: axes walked: stand, address, mode, route, who answers, state of the store, order of words; neighbours: every part row and page named in the Trail, README, START, docs
- probe: none -- a plan gate

## Findings

**F1, blocks. "All behind it" closes the partner answer b opens** (n4 4a). The old text said "with its own database and services". A partner's live address also serves production, so it is "behind it", and that is "never changed, whatever the word or this brief says". Input: Q2 "none", then "test the payment notice" on the test stand. Result: the agent refuses to send to the partner. Row 27 fails.

**F2, blocks. An old row outranks a newer word, which opens a change** (n4 4a). "unless the person's latest word, **or** a row marked (their answer), says it is not": either is enough. Input: a row "X is not production" from onboarding; now "X is production after all, check ordering there". The row still says it is not, so X is an ordinary stand and the order is placed. In a story the row lives until the last step, so each middle step sees it. The old text had the row as one place where the latest word may stand.

**F3, blocks. "Test our production X" is not looked at** (n4 4a). Nothing says that "test" is a word to look. The ask does not apply, since the request calls it production; the next branch is "Else leave it alone". Row 25 and the 2.3 row "or test it" want it looked at.

**F4, blocks. Asking for what cannot be opened, and not asking for what can** (n4 4a, 4i, F13).
- Later in `part_safety`: "such an act without that word ... put it into `questions_open`" and "ask first when the request cannot be finished without it". In `part_acts`: "Only when the request itself asks for this act, ask once". For "order a book on our production X" both order a question; rows 25 and 26 forbid one.
- "Our production X shows a wrong price, find out why" needs a look and has no word for it. F13 (a) asks nothing "since with F11 (a) no answer to it opens anything"; under (b) an answer does. The work ends undone with its door unnamed. The fix asks once; the decision is the Lead's.
- "Is it, and may you look" is two questions; a bare "yes" has two readings. The fix offers three whole answers.

Replacement for the whole quoted paragraph of 4a, **191 words** by `str.split()` (191 in place of 191):

> `Production, the stand real users work on with its own database and services, is never changed, whatever the word or this brief says; ask for no change. A stand is production when the project calls it that, in any language, or gives its address to real users, unless the person's latest word, rows marked (their answer) included, says it is not. A \"prod-like\" name is no sign; a stand with no sign, a documentation page and a copy run here are not production. A change is also a sign-in they did not give, a load, anything users or team could notice, any act not plainly a read. Looking waits for their word to look at or test that stand, named, knowing it is production. When the request needs a look without that word, or a change on a stand neither it nor an answer in it calls production, ask once, with its name and signs: production, look only; production, keep off; not production. A go-ahead naming no stand opens nothing: ask once which, and what for. Beyond their word leave it alone, do the rest, name what stayed undone and why.`

Naming the `denied` row is left to `part_acts`, which stands in every brief where such a row exists and already orders it.

4i, first New: `On production a yes opens looking alone; a change there is never asked for, only whether the stand is production, when the request does not say that it is. With no way to ask, it stays undone.`

To keep the spec in step:
- n4 2.3, a new row: `| "Our production X shows a wrong price, find out why": a look is needed and not asked for *(01.01.2027)* | one question: may the agent look |`
- Row 16, last sentence, both files: `In one that itself calls it production: no question whether it is; one, whether the agent may look, only when a look is needed and was not asked for; rows 23 and 25.`
- F13 in "What F11 (b) does to its neighbours": `F13: no question whether it is production; a request that asks to look or test is itself the word; one that only needs a look is asked once; one that asks only for a change gets its answer.`

**F5, blocks. `onboarding.md`** (n4 4d, 2.1).
- The second bullet reads `"None" is a yes for good` and `"Only some" is both`, but the first offers "none" and "only some" for stands too. Input: three suspect stands, "only some: the first". Result: an `allowed` row that the product calls the other two. Nor does that option say what happens to the other two, so testing there would rest on a yes nobody saw. New option c for several stands, in 2.1 and in the first bullet: `c. only some: say which; on the rest I may test`
- In the second bullet, from `"None" is a yes` to `this yes for the rest.`:

> For addresses, "none" is a yes for good, kept at once by the same commands as one `allowed` row with this value: in testing the product calls <addresses>, and the agent sends them what the testing asked for needs; "only some" is both, a no for those they named and this yes for the rest. For several stands, each one they call production is a no, and each other one, by "none" or "only some", is "not production".

- Not listed: the bullet `- Recording:` says `a yes counts only as far as the reply itself names the act`. A reply "2b" names no act, so later the agent asks again, against answer b and `part_acts` ("the two together"). Old: `as far as the reply itself names the act` New: `as far as the reply, read with its question, names the act`

**F6, blocks. `docs/knowledge.md`, the `allowed` item, is not listed and becomes false.** Old: `It never covers sending something outside.` New: `It covers sending something outside only when you allowed it for named addresses, and then only what the testing you ask for needs; results, bugs and messages to people wait for your word each time, and nothing on production is ever changed by it.`

**F7, blocks. 4j sends a middle step to a missing list.** "a text row ... in the list your brief names": a story's middle steps have none; their brief says "what outlives the request is kept by the last step, not by you", and `part_said_midwork` carries `part_lasting` without the rules of `part_answer`. Whole replacement of 4j's new line:

> - Production. "It is production" is such a no, its value: changing anything on <stand, address>, production, and looking at it without their word. "It is not" ends that no, and is a text row of scope `project` with the stand's name and address, kept where your brief keeps what lasts (a story's step before its last leaves it to the last one). A yes to look opens looking alone, when the reply, read with its question, names the stand and says to look; "go on", or a bare "yes" where several answers were offered, does not. For good, it is an `allowed` row for looking and changing nothing; it ends a `denied` row only when that one forbids looking even on their word, and then the no to changing anything is stored first.

The last change is for row 23: "forbids looking too" can be read of the ordinary row, which then would not stay.

**F8, does not block. Places that still say closed or untouched without the exception.**
- n4 2.3, "Night, comparison", and row 20 in both files know only the request's words; a live `allowed` row for looking opens it too (`part_acts` stands in every mode). 2.3: `no question; closed and named, unless the request's own words, or a live `allowed` row, open looking at the named production: then looked at`. Row 20: `unless the request's own words ask to look at it as production, or a live `allowed` row lets the agent look`
- 4g, `safety.md`. Old: `Where nobody is asked, the stand is left alone` New: `Where nobody is asked and you gave no word to look, the stand is left alone`. Before it, for F4: `When your request calls it production and needs a look you did not ask for, the agent asks only whether it may look.`
- `forge/FACTORY.md` section 8 and 4g. Old: `(если запрос сам называет стенд продом, вопроса нет)` New: `(если запрос сам называет стенд продом, агент спрашивает только о просмотре и только когда просмотр нужен, а вашего слова о нём нет)`. Old: `Когда спросить некого, стенд не трогают` New: `Когда спросить некого, а слова о просмотре нет, стенд не трогают`
- "Красная зона". Old: `Отдельный доступ к проду выходит за рамки фазы.` New: `Отдельный доступ к проду, кроме просмотра по вашему слову, выходит за рамки фазы.`

**F9, does not block. The spec's own carriers.**
- n4 section 8 quotes the readers' section 8 "whole" without that file's two additions of 01.01.2027. After "up to `## 9.`" add: `(text of 31.12.2026; the readers file holds it with the additions of 01.01.2027)`
- The DoD's `golden.json` Grep names 4a to 4c. Make it `4a to 4c, 4i and 4j`.

## Rows walked

As written: 24 right; 16 right, but a needed look has no door (F4); 20 right, its row omits a lasting yes (F8); 21 right, a bare "yes" is unclear (F4); 23 right, but the `denied` row may be ended (F7); 26 meets `questions_open` (F4); 25 fails (F3, F4); 27 fails (F1, F5). With the fixes all eight lead to the right act.

Modes: in night and comparison `part_ask` is absent and `part_safety` and `part_acts` stay, so a look rests on the request or a row, and nothing is asked. Story: the request's words reach every step; an answer reaches later steps through the record; F2 and F7 are the two story faults. Onboarding runs nothing; its answers only leave rows. Two words at once: the no holds. A word that never comes: closed.

Paths to a change on production: F2, and the unseen yes of F5. None other found in `part_acts`, `part_lasting`, the four pages or the options.

**Dropped from the old paragraph.** "with its own database and services": lost (F1). The order of words: lost (F2). "whatever this brief says of a yes": kept in the first sentence. Ending the no and keeping the text row: 4j. "Or with no way to ask": the later paragraph on work says it.

## Spot-checks

- Word count: old 191, new 191 (both with and without the JSON escapes).
- Premise. `\bprod(uction)?\b`, case-insensitive, `factory/**/*.go`: 0 lines outside tests; control, the same pattern with tests: 7 lines. `ActKey|\.Act\(\)|knowledge\.Acts` outside tests: `knowledge.go`, `run.go`, `save.go`, `gates.go`; they test the family name and that the source is an answer, never the value. So no code closes looking.
- `golden.json` and the tests hold none of 4i's or 4j's replaced phrases; control `You are the planner`: 3 lines.
- Rows 16, 20, 21, 23 to 27 are equal in both files; the three bullets of `forge/FACTORY.md` equal 4g.
- Siblings: README, START and `docs/free-request.md` hold no sentence made false; control: the same search finds `docs/safety.md` and `docs/knowledge.md`. n4's unchanged list stays true.

replacement texts: F1 to F9 re-read; not re-read: none. The 4a text was traced on: look with and without a `denied` row; test; order, with and without "production" said; a look needed only; "not production" and its reversal; "go on"; a partner address; a saved search; night. Read by me, not run on a model.

## Trail

- Read whole: n4, readers, the diff, `factory/RULES.md`, the critic section of `forge/project/ROLES.md`.
- In part: `assignments.yaml` (`part_safety`, `part_acts`, `part_acts_last`, `part_acts_unread`, `part_lasting`, `part_answer`, `part_ask`, `part_ask_led`, `part_ask_list`, `part_said_midwork`, the story steps' "What the person answers"), the four pages of 4f, `onboarding.md`, `docs/knowledge.md`, `docs/safety.md`, `forge/FACTORY.md` by Grep and section 8 by the diff, `run.go` (order of a brief: `part_safety`, `part_acts`, `part_ask`), `knowledge.go::handedTo`.
- Not read: pull request 207; the light-factory spec part 2; n2-n3 beyond its head.
