# Review of the re-spec of 4a and 4i and its build, t-11838RDB

Reviewed: `forge/specs/20270101-access-denials-n4-4i-respec.md` as a plan; `f031ff196..c96fc2db8` in `/home/user/wt/t-11834RDB`. The built rows were read and walked before its section 3.

## Verdict

- re-spec as a plan: blocker -- F7 to F10: four places where its texts do not give what its sections 3 and 6 say. failure_class: `spec`
- build c96fc2db8: fit -- section 2 word for word; only three rows differ
- fork F19: blocker -- (a) is the right side; the built words do not give it (F7)
- anything of the old `part_acts` lost: fit -- nothing; each sentence placed below
- Fit to the spec (Q1): blocker -- F7 to F10 against rows 16 and 21, F19 and the order of events
- Silent points (Q2): fit -- the builder decided none
- Seams (Q3): fit -- three rows, nothing reordered
- Class-wide completeness (Q4): blocker -- `part_lasting` contradicts "the latest holds" (F8)
- Tests (Q5): fit -- `test: none`, a text. The builder's Go run shows that the briefs render; it would not have shown a wrong look, question or refusal
- DUPLICATION AND CONSISTENCY (Q6): blocker -- one home stands, but F8 is a second, opposite rule on which reply wins
- CODE QUALITY (Q7): fit -- none found: no code in the diff
- Hygiene (Q8): fit -- three data lines changed, tree clean
- Ratchets (Q9): fit -- none raised
- Architecture, VARIETY (Q10): fit -- no new value read, no stage stopped
- Role text (Q11): fit -- judgment stays with the stage
- one road (Q12): fit -- no language, project or harness named
- factory node: fit -- `project differs:`, `free agent:` and harness answered
- otherwise: fit_with_fixes -- tried: a reply that is only "yes" (F10), words at a stop (F11), a row from a sibling request (F12)
- class completeness: axes walked: first and later step, row or none, row's source, each reply, no reply, night. Neighbours: `part_lasting` F8, `part_acts_last` F14, `part_acts_unread` and `docs/safety.md` agree
- probe: none -- text only

## Findings

Texts are written as they stand in the file. Each Old occurs once in `assignments.yaml`, and none in `golden.json`.

**F7, blocks: changes production unasked. `part_acts`, the production line; `part_safety`.** An older `denied` row calls X production; the request is "test ordering on our test stand X". By S2 the person's latest word makes X no production, so the home asks nothing and "Free" lets the agent order. The `denied` line would ask, but A1 says "not these lines, says when to ask". Section 6 says that the production line "steps aside"; no word says so. Fix: F7 text below.

**F8, blocks: refuses what the person allowed. `part_lasting`; end of `part_acts`.** Replies to one question: "production, keep off", later "you may look at X after all". The step that hears them gets both, with `part_lasting`: "their order decides nothing ... the no holds". Later steps read in `part_acts`: "in an answer of this request, the no holds". S5 says that the latest holds. A3 speaks only of a row, not of an earlier answer. Fix: F8 text, and "nor with an earlier answer" in the F7 text. `part_lasting` is outside the re-spec's `owns`: the Lead widens the round.

**F9, blocks: looks unasked, on one natural reading (not measured). `part_safety`, S4.** "Check ordering on X", then the reply "it is production". The step that hears it has no row in its brief, so A2 is not there. "Their word ..., knowing it is production" reads as true now: they know, and they said "check X". Section 4 calls this the likeliest slip and leaves it. One word closes it: "said knowing".

**F10, blocks: asks twice. `part_safety`, S7.** Row 21: only a change is needed, and the reply to "is it production?" is "yes". S7 has no condition, so the agent asks "which stand, and what for", though no answer can open the change. The same happens after "keep off" when later words are "go on". Section 4 admits the first case.

**Text for F9, F10, F11, F13: four swaps in `part_safety`, paragraph 191 to 191, row 750 to 750.**

1. 11 words to 10. Old: `whatever the word or this brief says; ask for no change.`
   New: `whatever anyone or this brief says; ask for no change.`
2. 15 to 14. Old: `a stand without one, a documentation page and a copy run here are not production.`
   New: `documentation pages, a stand without signs and a copy run here are not production.`
3. 26 to 27. Old: `named, knowing it is production. Read this request's answers first: the latest on it holds, keep off too. When none settled it and the request needs`
   New: `named, said knowing it is production. Read this request's answers (stops included) first: the latest on it holds, keep off too. If unsettled and the request needs`
4. 24 to 25. Old: `A bare go-ahead opens nothing: ask once which stand, and what for. Beyond their word leave it alone, name what stayed undone and why.`
   New: `A bare go-ahead opens nothing: if unsettled, ask once which stand, and what for. Beyond their word leave it alone; name what stayed undone, why.`

**Text for F7, F8, F12, F13: two swaps in `part_acts`, row 464 to 555.**

1. 20 to 35. Old: ``the question names the `denied` row. A row calling the stand production, from an answer in an earlier request, shows``
   New: ``the question names the `denied` row in words. A row calling the stand production, from an answer in an earlier request (not one asked after this request began: see `at` in that question's `<n>.json`), shows``
2. 56 to 132. Old: ``it says nothing of the request's own words. A look that paragraph opens is no clash with a row that bars looking only without their word; one that bars it even on their word goes by the `denied` line, and a yes then opens looking alone. No yes opens a change there, and a row ends``
   New: ``it says nothing of the request's own words. One case is decided here: when this request's own words call such a stand something else (\"our test stand X\") and a `denied` row from an earlier request calls it production, look as they ask, but before any change there ask once, naming that row, unless an answer in this request settled it; with no way to ask, change nothing. A look that paragraph opens is no clash with a row that bars looking only without their word, nor with an earlier answer in this request to keep off; a row that bars it even on their word goes by the `denied` line, and a yes to that question then opens looking alone. No yes opens a change on production, and a row ends``

**Text for F8: one swap in `part_lasting`, 10 to 34, row 657 to 681.** Old: `and then the no to changing anything is stored first.`
New: `and then the no to changing anything is stored first. Within this request the latest reply on looking there decides, also over an earlier one to keep off, and the two are no clash.`

**F11, does not block. S5.** "Answers" may leave out words said at a stop ("go on, but stay off X"), which `part_ceiling_words` says bind every later step. Fix: "(stops included)".

**F12, does not block. A2.** A sibling request that began later can store the row. Taken for "earlier", it turns this request's old words into a word to look. The words are right; the agent is not told how to see the order. Fix: the bracket with `at`.

**F13, wording only.** "A stand without one" follows "name" as well as "sign", and could free a production stand with a plain name. "Names the row" could be a bare KN number. "A yes then" gets its question, so that S7 does not swallow it.

**F14, wording only. `part_acts_last`, 24 to 24.** "Or to look without their word" can attach to the yes. Old: `A yes to look at production beside a no to change it, or to look without their word, is no such pair: both hold.`
New: `A yes to look at production is no such pair with a no to changing it or to looking without their word: both hold.`

n4's 4a, 4i, 4j and 4k take the same texts: the Lead.

## Fork F19

(a), as the Lead took it. The loss under (b) cannot be undone; (a) costs one question. My text keeps (a) for changes only: a look they ask for by the stand's name stays free, as the edges demand. The decision is the Lead's.

## The walk against section 3

| Cell | Section 3 or 4 | The built words |
|---|---|---|
| Row 21, "yes", step that hears it and later | not asked again | S7 asks (F10) |
| Own words "it is production", step that hears it | closed by S4 | S4 reads both ways (F9) |
| "You may look after all", that step and later | looks | `part_lasting` and the end of `part_acts`: the no holds (F8) |
| F19 | asks once | nothing asks (F7) |
| No answer, request goes on | may ask again | better than stated: `ask.go::askedText` prints "closed: do not ask it again" |
| Row 27 | not in the table | agrees: the answer, or the `allowed` line, covers the calls; people, load and probes stay closed |

All other cells agree:

- 16: not needed, nothing; "check ordering on X", one question without a row, looked at with an older one; "our production X", one question for the look.
- 20: undone without a word, looked at with one. 23: looked at, the row stays. 24: one question, no contact before it. 25, 26: not done, not asked, named.
- After the question, no older row: "look only" looks; "keep off" holds, row stored or not; "not production" tests; "go on" gets the one question of S7.
- With an older row: the same. "Keep off" stores no new row and still holds by S5. A later request that only needs a look gets one question.

## The old `part_acts` text, sentence by sentence

- Looking left to their word: A3. Word in the request, an answer or an `allowed` row: S4, with the first paragraph of `part_safety`.
- Ask once when none settled it: S5, S6. Yes opens looking alone, rows end by commands: A3, A4.
- A change never asked for, only whether it is production: S1, S6.
- "Do the rest", dropped from `part_safety`: in the `denied` line, and in "In a plan such an act ...".

## Spot-checks

- Counts reproduced: 750, 478 to 464, 245 to 269, paragraph 191; 90 rows before and after.
- "`part_lasting` agrees, unchanged" (section 5): does not hold, F8.
- "`part_safety` before `part_acts`": holds, `run.go::brief`.
- `part_acts` is absent when no row exists (`run.go::acts`), so the home stands alone there: the ground of F9.

## Trail

- replacement texts: F7 to F14 re-read; not re-read: none. Applied to a copy in memory: JSON parses, counts as given. Traced, not run on a model: rows 16, 20, 21, 23 to 27; each reply; F19 with "look", "test", night and "it is not"; "keep off" then "look", and the reverse; a sibling's row; words at a stop.
- Read: the re-spec; review 2; n4 sections 1 to 3 and 9; the readers file; rows `part_safety`, `part_lasting`, `part_answer`, `part_said_midwork`, `part_ask`, `part_acts`, `part_acts_unread`, `part_acts_last`, `part_ceiling_words`; `docs/safety.md` on production; `run.go::brief`, `acts`, `lastActs`; `ask.go::asked`, `carry`, `askedText`; `knowledge.go::Acts`.
- Run: `go test -count=1 ./rows`: `ok factory/tools/rows 0.115s`; `git status --porcelain`: empty.
- Not checked: CI. The branch is not on origin, and no run exists for the commit.
