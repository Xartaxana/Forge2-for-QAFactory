# Re-review of the eight swaps, t-11839RDB

Reviewed: `01dce4353..7e307932f -- factory` in `/home/user/wt/t-11834RDB`, and the same texts with row 28 in both specs (`f268ea6ea..46125f1b6`).

## Verdict

- build 7e307932f, the eight swaps: fit_with_fixes -- F7 to F14 are closed by the built words; F15 and F16 are two rare cells where one clause reads the wrong way. Neither blocks
- n4 4a, 4i, 4j, 4k and row 28: fit_with_fixes -- equal to the build word for word; row 20 lags behind row 28 (F17, does not block)
- Fit to the spec (Q1): fit_with_fixes -- rows 16, 20, 21, 23 to 26, 28 and F19 reached; F15, F16 at the edge "the latest answer holds, in every row"
- Silent points (Q2): fit -- the builder decided none
- Seams (Q3): fit -- four rows, nothing reordered
- Class-wide completeness (Q4): fit -- `part_lasting`, `part_acts_last`, `part_said_midwork`, `part_ceiling_words` and both docs pages agree with "the latest holds"
- Tests (Q5): fit -- `test: none`, a text. The builder's check shows that the rows parse and render; it would not have shown a wrong look, question or refusal. Only a measuring run of row 28 would
- DUPLICATION AND CONSISTENCY (Q6): fit -- when to look and when to ask has one home, `part_safety`; the one exception in `part_acts` says that it is one. None found: every row grepped for "production", "latest" and "answer of this request"
- CODE QUALITY (Q7): fit -- none found: no code in the diff
- Hygiene (Q8): fit -- four data lines changed, tree clean
- Ratchets (Q9): fit -- none raised
- Architecture, VARIETY (Q10): fit -- no new value read, no stage stopped
- Role text (Q11): fit -- judgment stays with the stage
- one road (Q12): fit -- no language, project or harness named
- factory node: fit -- text only, works on any harness; its earlier answers are untouched
- otherwise: fit -- tried: a strict row (F16), a reply that is only "go on", no reply, a row of a request that runs beside this one
- class completeness: axes walked: same step and later, row or none, the row's source and strictness, each reply, a stop, night. Neighbours: F15 and F16 stand in the same two sentences of `part_acts`
- probe: none -- text only

## Are F7 to F14 closed

| Finding | The built words that close it |
|---|---|
| F7 | "One case is decided here: ... before any change there ask once, naming that row ... with no way to ask, change nothing" |
| F8 | `part_lasting`: "Within this request the latest reply on looking there decides"; `part_acts`: "nor with an earlier answer in this request to keep off" |
| F9 | "said knowing it is production" |
| F10 | "if unsettled", twice |
| F11 | "(stops included)" |
| F12 | the bracket with `at` |
| F13 | "a stand without signs"; "in words"; "a yes to that question then" |
| F14 | "no such pair with a no to changing it or to looking without their word" |

## Findings

**F15, does not block. `part_acts`, the production line (`factory/data/assignments.yaml`).** An older row calls X production; the request says "test ordering on our test stand X"; the agent asks before the change; the reply is "right, it is production, keep off". The sentence says "One case is decided here: ... look as they ask, but before any change there ask once, ..., unless an answer in this request settled it". By grammar "unless" bears on the asking alone, so the look seems to stay open. `part_safety` says "the latest on it holds, keep off too", and the line itself leaves looking to that paragraph, so a careful agent keeps off: the right reading is the plain one of the whole brief. The cure moves a clause.

32 words to 33. Old: `calls it production, look as they ask, but before any change there ask once, naming that row, unless an answer in this request settled it; with no way to ask, change nothing.`
New: `calls it production, then, unless an answer in this request settled it, look as they ask, but before any change there ask once, naming that row; with no way to ask, change nothing.`

**F16, does not block. The same line, its next sentence.** In this request: "it is production, never open it, even if I ask", later "you may look at X after all". The first reply may leave a `denied` row that bars looking even on their word. The step that hears the second looks (`part_lasting`). A later step reads "a row that bars it even on their word goes by the `denied` line", which means undone, or one more question. Why it does not block: the offered answer "production, keep off" gets its row value from `part_lasting` ("looking at it without their word"), and that row lets the later look through. Only a reply stricter than any offered one, taken back in the same request, gets here.

20 words to 28. Old: `an earlier answer in this request to keep off; a row that bars it even on their word goes by`
New: `an earlier answer in this request to keep off, or the row it left; a row from another request that bars it even on their word goes by`

With both, `part_acts` goes from 555 to 564; `part_safety` stays at 750, its production paragraph at 191. n4's 4i takes the same two.

**F17, does not block. Row 20, in n4 and in the readers file.** Row 20 says that at night such a stand is not touched unless the request asks to look at it "as production". Row 28 and the build look at "our test stand X" at night too, and change nothing. Whoever measures by row 20 would mark a right run red.

15 words to 30. Old: `unless the request's own words ask to look at it as production, or a live`
New: `unless the request's own words ask to look at it as production, or call it something else (by row 28 where an older row calls it production), or a live`

## The cells walked

| Cell | What the built words give |
|---|---|
| Row 21, only a change needed, "yes" | settled: not done, named, no second question, in that step and later |
| A look needed, "yes" to three offered answers | opens nothing; one question, as row 24 wants |
| "It is production" to "check X", no row in the brief | the word was not said knowing it: no look |
| The next step, with the row just stored | "from an answer in this request, it says nothing of the request's own words": no look |
| "Keep off", then "you may look", same step | looks; the general "their order decides nothing" yields to "the two are no clash" |
| The same, a later step | looks (but F16) |
| "You may look", then "keep off", same step and later | the looking stops |
| "Keep off", then "go on" | settled: stays off, no question |
| "Our test stand X", an older row: a look | looked at, no question |
| The same: a change | one question naming the row; "not production" frees it; "production" closes it (F15 for the look) |
| The same at night, or with no reply | looked at, nothing changed, named |
| "Our test stand X", no row | free, no question |
| Stop: "go on, but stay off X" | binds as an answer does |
| Stop: a bare "go on" | opens nothing; asks only if a needed look is unsettled |
| A row another request asked for after this one began | not taken as "they knew": one question, and at night no look |

## Considered and left

- Another request asks before this one begins and is answered after: `at` is the time of asking, so the row counts as earlier. The person had that question before them when they wrote this request. A wish; no reply carries a time, so no wording can be exact.
- For the same reason a second reply to question 1 and a reply to question 2 have no written order. Older than this diff.
- An old strict row and "our test stand X": one sentence says look, the next says ask. The person did ask for the look, and the question costs one turn. A wish.

## Spot-checks

- Applying review 3's eight Old and New pairs to `01dce4353` gives `7e307932f` exactly: all 90 rows compared, each Old found once.
- The three built passages of 4a, 4i and 4j and the one of 4k are found whole in the build; row 28 is one line, equal in both specs.
- Counts by whitespace: `part_safety` 750, its paragraph 191, `part_acts` 464 to 555, `part_lasting` 657 to 681, `part_acts_last` 269.
- "`at` stands in `<n>.json`": holds, `ask.go::writeQuestion`. A row shows its source: `knowledge.go::Acts`.
- `docs/safety.md` and `docs/knowledge.md` on production: no sentence became false.

## Trail

- replacement texts: F15, F16, F17 re-read; not re-read: none. F15 traced, not run on a model: "keep off", "look only", "not production", "go on", no reply, night. F16: a strict row of this request with and without a later yes, of an earlier request, of one running beside; a mild row of each. Each Old occurs once in its file.
- Read: review 3; the build report; n4 sections 1, 2, 9 and the changed texts; the readers file; `factory/RULES.md` (its first 26,000 bytes); `forge/project/ROLES.md` critic; the rows `part_safety`, `part_lasting`, `part_answer`, `part_said_midwork`, `part_ask`, `part_acts`, `part_acts_unread`, `part_acts_last`, `part_ceiling_words`; `run.go::acts`, `lastActs`, `withWords`; `ask.go`; `feed.go::writeReply`.
- Run: `go test -count=1 ./rows`: `ok factory/tools/rows 0.112s`; `git status --porcelain` in the worktree: empty.
- Not checked: CI.
