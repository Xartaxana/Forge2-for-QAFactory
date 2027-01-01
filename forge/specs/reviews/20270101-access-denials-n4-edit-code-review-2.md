# Re-review of the N4 edit's fix round, t-11836RDB

Reviewed: 5d8bc5699..449ba417a, and 14bf292f2..5d8bc5699 for FACTORY.md and n4.

## Verdict

- fix round: blocker -- built word for word, but F1's text lets a later step look at production after "keep off" (F5). failure_class: `spec`
- Question 1, F1 to F4 in place: fit -- each New once in its place and in n4
- Question 2, the brief afresh: blocker -- F5; no way to a change on production found
- Question 3, anything else changed: fit -- only the six replacements; n4 also names the review
- Tests (Q5): fit -- `test: none` by the spec
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- F5
- CODE QUALITY (Q7): fit -- none found: no code
- one road (Q12): fit -- nothing named
- factory node: fit -- n4's answers hold
- otherwise: fit_with_fixes -- tried: a bare "yes", a row forbidding a look even on their word (F5)
- class completeness: axes: step, row's source, each reply, night; neighbours: `part_acts_unread`, `docs/safety.md` agree, `part_acts_last` F6
- probe: none -- text only

## Findings

**F5, blocks. `part_acts`, line on `denied` (`factory/data/assignments.yaml`; n4 4i).** Input: a story, "check ordering on X", X not called production. Step 2 asks; the reply is "production, keep off"; the row is kept: no change, no look "without their word". At step 5 the row leaves looking to their word, and "their word to look at or **test that stand, named, in this request** ... is enough ... look, with no question". So it looks at a stand the person just closed; `part_safety`'s "knowing it is production" is dropped. Same path: the reply "it is production, but go on" (row 24) gives a look, not the one question.

Old: `Their word to look at or test that stand, named, in this request, in an answer of it or behind an `allowed` row, is enough and is no clash with the `denied` row: look, with no question. When the request needs a look there that it does not ask for, and no such word and no answer in it settled that, ask once, as above.`

New: `Their word to look at or test that stand, named, in this request, in an answer of it or behind an `allowed` row for looking there, is enough and is no clash with such a row: look, with no question. But when that `denied` row comes from an answer of this request, the request's own words are that word only if they call the stand production. An answer in this request to keep off closes looking, with no second question, until a later one opens it. When the request needs a look there with no such word, and no answer in it settled that, ask once, as above.`

Rows show their source (`knowledge.go::Acts`). No new rule (rows 16, 24).

**F6, not blocking. `part_acts_last`, its end.** The last message would say "the no holds" of a look they allowed; no act goes wrong. Old: `the no holds until they lift it.` New: `the no holds until they lift it. A yes to look at production beside a no to change it, or to look without their word, is no such pair: both hold.`

## Rows walked

No row: all right. With a `denied` row:

- 16: first step right, later step F5; 24: F5 when the words were a reply
- 20: undone without a word, looked at with one
- 21: "yes" opens no change, "it is not" ends the row
- 23: right, now and "from now on"; 25, 26: not done, no question

"Look only", later step: looked at, not asked again. No answer lost.

## Trail

- replacement texts: F5, F6 re-read; not re-read: none. F5 traced, not run on a model: each reply, then a later step; an older row with "look at X" and with a look only needed; an `allowed` row; night.
- Read: first review, n4 1 to 3, rows 14 to 27, fix report, `run.go::acts`.
- Run: a count of each Old and New; `part_safety` 750 words, paragraph 191; `go test -count=1 ./tools/rows`: `ok factory/tools/rows 0.116s`; tree clean.
- Not checked: CI.
