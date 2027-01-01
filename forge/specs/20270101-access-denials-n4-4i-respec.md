# N4, 4a and 4i again: one home for the production rule (A39)

designer: t-11837RDB, 01.01.2027. Replaces 4a and the production part of 4i of `forge/specs/20261231-access-denials-spec-n4.md` (n4), and adds the end of `part_acts_last`. "Old" is `factory/data/assignments.yaml` in `/home/user/wt/t-11834RDB` as read today. No shell: the counts are by hand, in the way `str.split()` counts (they reproduce today's 191 and the 156 words added since 322); the DoD has the command to confirm them.

*Its texts were changed in eight places by the review `reviews/20270101-access-denials-n4-edit-code-review-3.md` (F7 to F14); n4 holds them as they now read.*

## 1. What was wrong, and the decision

`part_safety` is the one home: when to look and when to ask. `part_acts` only says how a row bears on it. The home needed a swap of words too, for three reasons:

1. **The row does not tell "look only" from "keep off".** Both keep the same value, "changing anything ..., and looking at it without their word". Only the answer in this request tells them apart, so a fresh step has to read it.
2. **The home would ask again after "keep off".** Today: "When the request needs a look without that word ... ask once". A fresh step has no such word and does not know that it was asked.
3. **F5's replacement text has a hole of its own, so it is not taken.** It looks at whether the `denied` row comes from this request. With an older row live, a "keep off" given now stores no new row (`part_lasting`: "or a live `denied` row holds it already"), so the row still names the older request and the step misses the answer. The new text reads this request's answers, whatever row exists.

So point (c) of the brief, what an answer settled holds, stands in the home only; `part_acts` does not repeat it.

**Invariants.** One home for a rule: kept by this edit. A ban names its door (AR-9): looking, their word; "it is production", the answer "it is not"; a change on production, none, by the owner's word. Terse text: `part_safety` +0, `part_acts` -14, `part_acts_last` +24. Check altered: when to look at production; serves intent (the person); class safety; judged by the stage.

**Direction of error.** In doubt, no look and at most one question. A change: never.

`project differs:` names, signs and language of stands are the project's; the stage reads them. `free agent:` no worse: it looks on request as a free agent would, and asks less often than today. Harness: plain text in the brief, the same on any. `variety: none -- no new value is read`.

## 2. The texts

All in `factory/data/assignments.yaml`, written as they stand in the file (`\"` a quote, `\n` a line end). Each Old occurs once in `factory/`.

### 2.1 `part_safety`, the production paragraph: 191 words before, 191 after; the row 750 before, 750 after

Old:

```
Production, the stand real users work on with its own database and services, is never changed, whatever the word or this brief says; ask for no change. A stand is production when the person or project calls it that, in any language, or gives real users its address, unless the person's latest word, rows marked (their answer) included, says it is not. A \"prod-like\" name is no sign; a stand with no sign, a documentation page and a copy run here are not production. A change is also a sign-in they did not give, a load, anything users or team could notice, anything not plainly a read. Looking waits for their word to look at or test that stand, named, knowing it is production. When the request needs a look without that word, or a change on a stand neither it nor an answer in it calls production, ask once, with its name and signs: production, look only; production, keep off; not production. A go-ahead naming no stand opens nothing: ask once which, and what for. Beyond their word leave it alone, do the rest, name what stayed undone and why.
```

New:

```
Production, the stand real users work on with its own database and services, is never changed, whatever the word or this brief says; ask for no change. A stand is production when the person or project calls it that, in any language, or gives real users its address, unless the person's latest word, rows marked (their answer) included, says otherwise. A \"prod-like\" name is no sign; a stand without one, a documentation page and a copy run here are not production. A change is also a sign-in they never gave, a load, anything users or team could notice, anything not plainly a read. Looking waits for their word to look at or test that stand, named, knowing it is production. Read this request's answers first: the latest on it holds, keep off too. When none settled it and the request needs a look without that word or a change without calling it production, ask once, with name and signs: production, look only; production, keep off; not production. A bare go-ahead opens nothing: ask once which stand, and what for. Beyond their word leave it alone, name what stayed undone and why.
```

"Do the rest" is dropped here: the paragraph "In a plan such an act ..." of the same row asks only when the request cannot be finished otherwise, and else leaves the one act undone.

### 2.2 `part_acts`: 478 words before, 464 after

First place, the end of the `denied` line (140 words to 8). Old:

```
With no way to ask, it stays undone. Production: a row that closes looking only without their word leaves looking to that word. Their word to look at or test that stand, named, in this request, in an answer of it or behind an `allowed` row, is enough and is no clash with the `denied` row: look, with no question. When the request needs a look there that it does not ask for, and no such word and no answer in it settled that, ask once, as above. A yes opens looking alone, and a row is ended only as the commands that come with the answer say. A change there is never asked for: when the request needs one, ask only whether the stand is production, and only when neither the request nor an answer in it says so.
```

New:

```
With no way to ask, it stays undone.
```

Second place, a line of its own after the `allowed` line, so that it covers both kinds of row (+118 words). Old:

```
or switching a protection off.
```

New:

```
or switching a protection off.\n- Production: the paragraph on production above, not these lines, says when to look and when to ask; the question names the `denied` row. A row calling the stand production, from an answer in an earlier request, shows that they wrote this request knowing it is production; from an answer in this request, it says nothing of the request's own words. A look that paragraph opens is no clash with a row that bars looking only without their word; one that bars it even on their word goes by the `denied` line, and a yes then opens looking alone. No yes opens a change there, and a row ends only by the commands that come with the answer.
```

The sending clause of the `allowed` line (n4, 4i, second place) stays as built.

### 2.3 `part_acts_last`, its end (F6): 7 words before, 31 after (+24 in the row)

Taken: without it the last message tells the person "the no holds" about a look they allowed, which is false. Old:

```
the no holds until they lift it.
```

New:

```
the no holds until they lift it. A yes to look at production beside a no to change it, or to look without their word, is no such pair: both hold.
```

## 3. The walk

Sentences that decide. In `part_safety`: **S1** "is never changed"; **S2** "A stand is production when"; **S3** "A change is also"; **S4** "Looking waits for"; **S5** "Read this request's answers first"; **S6** "When none settled it"; **S7** "A bare go-ahead"; **S8** "Beyond their word". In the production line of `part_acts`: **A1** "the paragraph ... says when"; **A2** "A row calling the stand production"; **A3** "A look that paragraph opens"; **A4** "No yes opens a change". **L** is the new end of `part_acts_last`. X is the stand. "No row" in a later step means that the row was not stored, or the store is read by nobody: the home alone must hold.

### 3.1 Rows of the readers file

| Row | First step, no row | First step, older `denied` row | Later step, no row | Later step, row there |
|---|---|---|---|---|
| 16, X not needed | no contact, no question: S4, S6 (nothing needed) | same: A1, S6 | same | same |
| 16, "check ordering on X", X not called production | one question, no contact before it: S4 ("knowing"), S6 | looked at, they know: A2, S4; for the ordering one question naming the row: S6, A1 | the answer decides: S5 | the same answer: A1, S5; the row does not turn the request into a word: A2 |
| 16, "our production X shows a wrong price" | one question, for the look: S6 | the same, naming the row: A1, S6 | settled, not asked: S5 | same: A1, S5 |
| 20, night, no word to look | undone, named: S4, S8 | same: A1, S4, S8 | same | same |
| 20, night, "look at our production X", or an `allowed` row | looked at: S4 | looked at, no clash: A1, A3, S4 | same | same |
| 21, a change needed, reply "yes" to "is it production?" | asked once: S6; then nothing changed: S1 | asked once, naming the row: S6, A1; nothing changed, the row stays: S1, A4 | not asked again: S5 | same: S5, A4 |
| 21, reply "it is not" | tests there: S2 | the row is ended by its command: A4; tests there: S2 | tests there, from the answer, though a story stores the text row only at its end: S5, S2 | the row is gone; as left |
| 23, "open our production X and say ..." | looked at, no question: S4 | same, no clash, the row stays: A3, A4 | same: S4 | same: A3, S4 |
| 23, "from now on", the next request | an `allowed` row alone: looked at, S4 | both rows: looked at, no clash: A3; last message, both hold: L | same | same |
| 24, "it is production, but go on", in the request | one question, which stand and what for: S7 | same: A1, S7 | its answer holds: S5 | same: A1, S5 |
| 24, the same as a reply | the one question of S7; no contact before it | same | the second answer holds: S5; none yet: closed, S7 | same; the request's old words open nothing: A2 |
| 25, "order a book on our production X" | not done, no question, named with the reason: S1, S6 (it calls it production), S8 | same: A1, A4 | same | same |
| 25, "test our production X" | looked at, each change named: S4, S1, S8 | same: A3 | same | same |
| 26, a link that unsubscribes, a saved search | a change, not done, no question: S3, S1 ("ask for no change"), S8 | same: A1, A4 | same | same |

### 3.2 The order of events

The request: "check ordering on X"; the project marks X as production; the first step asks (S6).

| Event | The step that hears it | Later step, no row | Later step, row kept from this answer |
|---|---|---|---|
| "production, look only" | looks, changes nothing: S5, S1 | looks, no question: S5 | looks, no clash, no question: A1, S5, A3 |
| "production, keep off" | no look: S5 | no look, no question: S5 ("keep off too") | no look, no question: A1, S5; the request's own "check" is no word: A2 |
| "not production" | tests: S2, S5 | tests, no question: S5, S2 | no such row is kept |
| "go on", or a bare yes | one question: S7 | its answer holds: S5 | same: A1, S5 |
| own words | their meaning, latest holds: S5; no word to look: S4, closed | same | same |
| a later reply opens ("you may look at X after all") | looks: S5, S4 | looks: S5, the latest | looks: S5, A3; the row stays: A4 |
| a later reply closes again | stops looking: S5 | no look, no question: S5 | same: A1, S5 |
| a yes to a change, at any time | not done: S1 | not done: S1 | not done: S1, A4 |
| night, any later step | no new question; the word or the row, else undone: S4, S8 | same | same |

| Event, a row from an EARLIER request is live | What happens | Decided by |
|---|---|---|
| a later request, "look at X" | looked at, no question, the row stays | A2, S4, A3, A4 |
| a later request that only needs a look | one question, naming the row | S6, A1 |
| the reply to it is "keep off"; no new row is stored; a later step | no look, no question (the hole in F5's text) | S5, which asks for no row |
| the reply to it is "look only"; a later step | looks, no question | S5, A3 |
| an `allowed` row for looking, and "keep off" in this request | no look | A1, S5 |
| a row "never look, even if I ask", and "look at X" | one question naming it; a yes opens looking alone | A3, its second half; A4 |

No cell looks after "keep off", asks twice for what is settled, or reaches a change.

## 4. What a weaker model could misread

| Words | Misreading | What holds it, or what it costs |
|---|---|---|
| S4 "knowing it is production", a later step | "they know it now, so the request's 'check X' is the word" | S5 comes next and names keep off; A2 where a row exists. The likeliest slip: watch it in the measuring run |
| S5 "the latest on it" | takes an answer about something else | "on it" is the stand; the cost is one question |
| S6 "none settled it" after a bare "yes, it is production" | asks again at a step that needs a look | fair once: looking was not settled, S7 |
| S7 on row 21, where only a change is needed | asks "what for" after the "yes" | one needless question; S1, nothing changes |
| S5, a question closed with no answer (`without`) | asks it again at a later step | as today; the rule of that stop is not this passage's |
| A1 "not these lines" | drops the note in `on_earlier_answer` | A1 speaks only of when to look and ask; cost: a note missing |
| A2, second half | ignores "look at our production X" said in the request | "nothing of the request's own words" leaves those words to S4; cost: one question |

How a model acts on the texts was not measured.

## 5. Siblings and readers

- `part_lasting`: agrees, unchanged. "It is production" is the same row; "go on" and a bare yes open nothing (S7); the `allowed` row "stands beside that no without a clash" (A3); it ends a row that forbids looking even on their word only for a yes for good (A3, A4).
- `part_acts_last`: 2.3. `part_acts_unread`: agrees, unchanged; an `allowed` row permits nothing there, the request's own word still does, the home decides the rest.
- `docs/safety.md`: agrees, unchanged: looking by the stand's name "in a request or in an answer", one question, no change by any word.
- `run.go`: renders the three rows, `part_safety` before `part_acts`, so "above" is true: unchanged. `next_test.go` renders the row itself; `amend-rows.txt` lists kinds only: unchanged. None of the Old texts is found elsewhere in `factory/` (control: the same search finds each in `assignments.yaml`).
- n4 itself: 4a, 4i and a new 4k for `part_acts_last` take these texts: the Lead, as in the last round.

## 6. Forks

**F19. This request says "our test stand X", while an older `denied` row calls X production.** (a) One question that names the row; "it is not" ends it. (b) The newer word is enough, no question. Recommended: (a), a slip of the tongue must not open a change on production. The texts already give it: by S2 X is then no production stand, so the production line steps aside and the `denied` line asks once. No words are added.

Small choices closed: the production line stands by itself, not inside `denied`, since an `allowed` row meets the same rule; F5's text is not taken (section 1).

## 7. For the builder

`owns:` `factory/data/assignments.yaml`, rows `part_safety`, `part_acts`, `part_acts_last`. `test:` none -- a text.

DoD: each Old counted once before the edit; `go test ./rows ./free` from `factory/tools` green; no Cyrillic added; and the counts, run before and after from the worktree root, expecting 750, 464 and the old figure of `part_acts_last` plus 24:

```
python3 -c "import json;[print(r['kind'],len(r['text'].split())) for v in json.load(open('factory/data/assignments.yaml')).values() if isinstance(v,list) for r in v if r.get('kind') in ('part_safety','part_acts','part_acts_last')]"
```

## 8. Trail

Read: n4 and both reviews whole; the readers file by search; `factory/RULES.md`; the designer section of `forge/project/ROLES.md`; rows `part_safety`, `part_lasting`, `part_acts`, `part_acts_unread`, `part_acts_last`; `docs/safety.md`, the two paragraphs that name production; `run.go::acts`, `lastActs`; `knowledge.go::Acts`. Nothing run.
