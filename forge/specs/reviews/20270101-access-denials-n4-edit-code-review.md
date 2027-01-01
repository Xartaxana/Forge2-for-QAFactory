# Code review of the N4 edit of 01.01.2027 (A39), t-11835RDB

Reviewed: `git diff 14bf292f2 ba58e1e90` in `/home/user/wt/t-11834RDB`, 8 files, and the briefs its rows make. n4 = `forge/specs/20261231-access-denials-spec-n4.md`. Row numbers are those of the readers file.

## Verdict

- N4 edit as built: blocker -- built word for word, but two of the spec's own texts let a brief contradict itself on production (F1, F2). failure_class: `spec`, not the builder's work. F1 and F2 block; F3 and F4 are fixed before merge in the same round
- Question 1, word for word: fit -- every marked passage is there, no spec mark, nothing else differs
- Question 2, the brief as read: blocker -- rows 20 and 23 can fail where a `denied` row exists (F1); row 25 has a hole in the definition (F2)
- Question 3, the five reported places: fit_with_fixes -- 1, 2 and 3 are real (F1, F3); 4 and 5 are settled
- Question 4, siblings: fit_with_fixes -- `docs/safety.md` (F3); `forge/FACTORY.md` only follows F2 (F4)
- plan review's replacement texts: blocker -- its `part_acts` text (4i) is wrong in one clause and silent in two cases (F1); the others hold
- Fit to the spec (Q1): blocker -- the edge "every text a stage reads agrees" fails (F1)
- Silent points (Q2): fit -- the builder chose nothing of its own and reported what it saw
- Seams (Q3): fit -- replacements in place, nothing reordered
- Class completeness (Q4): fit_with_fixes -- F3, F4
- Tests (Q5): fit -- text only, `test: none` by the spec. In words: no, the builder's check would not have shown the claimed effect failing. Green packages show that the rows load and render; only a measuring run on rows 14 to 27 shows behaviour
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- one home per rule is kept, but `part_acts` restates the ask of `part_safety` with another condition (F1)
- CODE QUALITY (Q7): fit -- none found: no code in the diff (`git diff --stat`: 5 pages, 2 docs, 1 data file)
- Hygiene (Q8): fit -- line counts of all 8 files unchanged
- Ratchets (Q9): fit -- no ratchet file in the diff; no CI run of a pull request was read, the layer is the report's Witness
- Architecture (Q10): fit_with_fixes -- AR-9, a ban names its door: the look has a door in `part_safety` which `part_acts` shuts (F1)
- VARIETY: fit -- an unknown stand, act or word is judged by the stage; no code blocks; doubt costs one question or one named gap
- Judgment in code (Q11): fit -- none moved
- one road (Q12): fit -- no language, product or harness named; every route gets the same rows
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in n4
- otherwise: fit_with_fixes -- cases tried: a stand only the person calls production (F2); a look needed but not asked for, with a row (F1); "keep off" (kept, not asked again after F1); a saved search (left, named); a reply outside the letters (read by meaning); a mode nobody foresaw (left, named)
- class completeness: axes walked: stand, address, mode, route, who answers, state of the store, old row against new word, two rows at once; neighbours: all part rows, the craft pages, docs, README, START, `forge/FACTORY.md`
- probe: none -- text only, no new code behaviour; the dispatch owes none

## Findings

**F1, blocks. `part_acts`, line on `denied` (`factory/data/assignments.yaml`, kind `part_acts`).** An "it is production" row is live in every brief after that answer. Four inputs go wrong:

1. "Our X shows a wrong price, find out why" (the builder's place 2). `part_safety`: ask once. `part_acts`: "do not ask about it ... Only when the request itself asks for this act". Result: no question, the work undone. Spec 2.3 wants one question.
2. A story, "check ordering on X"; step 2 asks, the reply is "production, look only", a row is kept. At step 5 `part_safety` is satisfied ("neither it nor an answer in it"), but `part_acts` still asks "when the request does not say that it is". Result: the same question again at each fresh step. The builder did not report this one.
3. Row 23, "from now on": the `denied` row and an `allowed` row for looking are both live. The block ends "Where a no and a yes meet on one act ... the no holds". The row's words "without their word" do settle it, but only on a close reading. A weaker model refuses the look or asks; at night (row 20) it leaves it undone.
4. The builder's place 1: a yes for good to a look, "then each no it named is ended". Followed, the row "changing anything" is ended, against `part_lasting` and row 23.

Old: `On production a yes opens looking alone; a change there is never asked for, only whether the stand is production, when the request does not say that it is. With no way to ask, it stays undone.`

New: `With no way to ask, it stays undone. Production: a row that closes looking only without their word leaves looking to that word. Their word to look at or test that stand, named, in this request, in an answer of it or behind an `allowed` row, is enough and is no clash with the `denied` row: look, with no question. When the request needs a look there that it does not ask for, and no such word and no answer in it settled that, ask once, as above. A yes opens looking alone, and a row is ended only as the commands that come with the answer say. A change there is never asked for: when the request needs one, ask only whether the stand is production, and only when neither the request nor an answer in it says so.`

Same cause, in `part_lasting`, whose end also says "the no holds". Old: `For good, it is an `allowed` row for looking and changing nothing; it ends` New: `For good, it is an `allowed` row for looking and changing nothing, which stands beside that no without a clash; it ends`

Both: no new rule (2.2, 2.3, rows 20, 21, 23). Cost: 103 and 8 words, the first only where rows exist.

**F2, blocks. `part_safety`, the definition (kind `part_safety`).** "A stand is production when the **project** calls it that ... or gives its address to real users"; "a stand with no sign ... [is] not production". Input: "order a book on our production X", where nothing in the project marks X. By the letter X has no sign, so it is an ordinary stand and the order is placed. This is the one path I found to a change on production, and the dispatch's first edge forbids it. The fix belongs where the definition stands; the counts stay 750 and 191.

- Old: `when the project calls it that, in any language, or gives its address to real users,` New: `when the person or project calls it that, in any language, or gives real users its address,`
- Old: `any act not plainly a read.` New: `anything not plainly a read.`

No new rule (rows 16, 25; 2.3 "That one is production after all").

**F3, before merge. `factory/docs/safety.md`.** No new rule in either.
- "What you forbade for good" (the builder's place 3) denies the needed look. Old: `and not to ask again, unless a request itself asks for it.` New: `and not to ask again, unless a request itself asks for it, or needs a look at production that you left to your word.`
- "Production", to follow F2. Old: `The agent takes a stand for production when your project calls it that or gives its address to real users.` New: `The agent takes a stand for production when you or your project call it that, or when its address is given to real users.`

**F4, before merge, the Lead's file. `forge/FACTORY.md` section 8, "Как агент узнаёт прод", to follow F2.** Old: `стенд, который так называет сам проект или адрес которого дают настоящим пользователям,` New: `стенд, который так называете вы или сам проект либо адрес которого дают настоящим пользователям,` No new rule.

The same Old and New go into n4 4a, 4g, 4i and 4j, so the spec and the build stay equal.

## The five reported places

1. **Real**, F1 input 4.
2. **Real**, F1 input 1. The error is safe: no contact.
3. **Real**, a false sentence in a document: F3.
4. **Settled.** "never changed, whatever the word **or this brief says**; ask for no change" names this conflict and stands before it. At worst a needless question, whose yes opens nothing.
5. **Settled.** Option a, in the same question, says "I look at it only when you ask me to", and onboarding reads only.

## Seam and class notes

Rows walked on the whole brief:

| Row | As built | With the fixes |
|---|---|---|
| 14, 27 | right: both halves kept as `allowed`, "only some" gives both rows; results and bugs stay out; `security` keeps probes out | same |
| 16 | right with no row; with a row, the needed look is not asked for (F1) | right |
| 18 | right: the text row is marked (their answer) and outranks the sign | same |
| 20 | right with no row; with one, the look may be refused (F1) | right |
| 21 | right: a bare "yes" opens nothing, "it is not" ends the row | same |
| 23 | at risk with one row or two (F1) | right |
| 24, 26 | right | same |
| 25 | right when the project marks the stand, else F2 | right |

- Night and comparison: `part_ask` is absent, `part_safety` and `part_acts` stay; "with no way to ask, leave it undone" closes each question.
- Onboarding: it reads only; the two bullets and "Recording" agree with each other and with `part_lasting`.
- Not a fix: `docs/safety.md` says that the agent asks "only whether it may look" when the request calls the stand production, while `part_safety` offers three answers there, "not production" among them. It is still one question, and no answer leads to a wrong act.
- Not a fix: `no-environment.md`, "one that reaches production is not run", could be read of a partner's live address. `part_safety` defines production by "its own database and services", and n4 4f leaves the line on purpose. To be watched in row 27.

## Spot-checks

- Word for word: 4a, 4j's line, the second onboarding bullet and the two document paragraphs each found once, whole, by fixed string taken from the spec at ba58e1e90. A word diff of all 8 files shows no changed run outside the spec's texts (three, across a line end or an escaped quote, read by eye).
- Rows: 90 before, 90 after; only `part_safety`, `part_lasting`, `part_acts` differ. `01.01.2027` in `factory/`: 0 lines; control, n4 itself holds it.
- Counts by `str.split()` on the decoded row: `part_safety` 750, its production paragraph 191, both today and with F2 put in.
- Each Old of F1 to F4 occurs once in its row or file. `golden.json` holds none of those in the rows; control `You are the planner`: 3.
- Siblings: `\bprod(uction)?\b`, case-insensitive: 0 lines in README, START, `docs/free-request.md`, `docs/story.md`; control, `docs/safety.md`: 1 line.

replacement texts: F1 to F4 re-read in place; not re-read: none. F1 and F2 were traced on: a look asked for, with one row and with two; a look only needed, first step and later step; "keep off", then a later step; an order, with and without "production" said; "it is not"; "go on"; night with and without a word; a row that forbids looking even on their word (general rule: one question naming it). Read by me, not run on a model.

## Trail

- Whole: n4, the readers file, the plan review, the build report, `factory/RULES.md`, `forge/project/ROLES.md` (critic), `craft/onboarding.md`; the rows `part_safety`, `part_acts`, `part_acts_unread`, `part_acts_last`, `part_lasting`, `part_answer`, `part_said_midwork`, `part_ask`, `part_ask_led`, `part_ask_list`, `part_answer_list`.
- In part: the light-factory spec, section 1; the other rows, pages and docs by search; `forge/FACTORY.md` by search, with the bullets on production read whole; `run.go` (brief order, `acts`, `lastActs`).
- Run: `go test -count=1 ./tools/rows` from `factory/`: `ok factory/tools/rows 0.155s`. `git status --porcelain` in the tree: empty.
- Not checked: how a model behaves over these texts; the CI run of a pull request.
