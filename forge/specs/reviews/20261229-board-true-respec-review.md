# Review of the restated rules of a card's state (t-11542ZSB)

Plan gate: a16f5196d on w/t-11521ZSB (section 2, "Rules of `judge`", N3b). Decisions below are proposals; the Lead decides.

restated rules: blocker -- two kinds of events and one comparison hold, but the landing is asked of one kind of evidence only, and by a test an old round passes (F1, F2); a critic's word is both heard and not heard (F3)
failure_class: spec
node N3b: fit_with_fixes -- its walk asserts what rule 2 does not say (F1); outcomes missing for three kinds of old rows (F8)

No fix below adds a clause for one order: F1 and F5 remove a condition, F2 to F4 and F6 use one notion in more places.

## Findings

Numbers are times. "Landed" = the accepted tip is in main.

**F1. A `done:` line excuses unlanded code. Blocks.** Rule 2, "when that evidence is an accept", and its last sentence.
t-1 launched 1; line in main 3; t-1 accepted `done` 5, not landed: the older line is newer than every doubt, so **done**. Also: t-1 accepted `left` 3, not landed; line 5: **done**. N3b's walk asserts "with the accepted tasks landed", so it fails on the rule it tests.

**F2. The second landing test takes an old round's commit. Blocks.** "Committed later than the task's newest round".
t-1 launched 1, its commit reaches main 2, rejected 3, the Lead fixes without a launch, accepted `done` 5 with a new head, not merged: the commit of round 1 names the task, so **done**. How the old round gets in: inside another branch. Today w/t-11539ZSB holds 221c78973 and three more commits of t-11521ZSB. A second pull request of the same branch: 0 of 74 seen. A fix after a reject with no launch is common: 124 of 726 accepts of builder tasks (the last event before the accept, critics' and scouts' launches aside, is a reject).

**F3. A critic's accept with a word. Blocks.** The second bullet hears any `left`; the third says a critic's accept says nothing. By section 2 any role may give both flags, and 6 of the 11 `left` in the journal are critics'.
Builder accepted `left` "the review", landed; critic accepted `done`: its task has no branch and mostly no `owns` (1,095 of 1,397 prepares), so it never lands. The card stays in work under "not yet in the main version", which is false.

**F4. A designer's reject is no doubt, though its launch is. Fix before merge.**
t-1 builder 1, t-2 designer 2, t-1 accepted `done` 3, landed, t-2 rejected 5: **done**, the reject hidden. With t-2 launched after 3 and rejected: in work with **no line**.

**F5. "Every builder task accepted since *said*" errs both ways. Fix before merge.**
- t-0 accepted, then rejected for good, t-1 accepted `done` and landed: t-0 was accepted and never lands, so the card is stuck. The row `rejected earlier task` wants done.
- t-1 accepted `left` 3, not merged; held 4; opened 5; t-2 accepted `done` 7, landed: **done** without t-1's code. Whether code is in main does not depend on *said*.

**F6. The line. Fix before merge.** A bare accept wins whenever it is newest: a critic's, or a second one with nothing between, turns "Left: ..." or "not yet in main" into "What is left was not said". A newest `done:` line with a landing missing has no line. For a held card the hold is newer than all evidence, so "done and in main, on hold" of section 5 never shows by the text.

**F7. The word that cannot be given. Fix before merge.** `journal.py`: `word_problems` reads the stored state, `done_problems` the computed one.
t-2 rejected 5; t-1 accepted `done` 6, landed, the card computed done; t-2 fixed and accepted 7: bare is refused (word owed), `--done` is refused (card is done), only a false `--left` passes.
Also: t-1 said `done` of its card and L-b, was rejected, and is accepted again naming only its own. L-b stays in work as "rejected" and nobody was told. No accept in the journal names two cards yet.

**F8. N3b's list of rows. Fix before merge.** Three rows of `test_cardfacts.py` change and are not named: `accepted again` and `said again` (a bare accept after a reject), `round 2 no head` (its line). `old head` turns to done with the check it guards: name that outcome (0 of 8 recorded heads are older than the launch). M7's guards are not asked for.

**F9. "Done, not yet in the main version" is false for a lost landing** (3 of 91). Fix in N4: the page can only say that it did not find it.

## Edges

1. Wrong done: F1, F2, F4, F5. Script, every legal order of up to six events of two work tasks, a critic's task, a `done:` line and one state set by hand: with two builders 8,198 of 213,444 sequences end in a wrong `done` by the text, 0 by R1; with a designer second (259,331) 0 by R1. Left: a sibling's branch fast-forwarded under an empty task (named by the spec); a foreign commit that names the task and touches its owns; a rebase that makes an old commit or `done:` line young.
2. Ordinary roads.
   - Reject, fix by the Lead: F2. Critic between: right, but for F3 and F6. Second accept: right, line F6.
   - Accept after the merge: the second test. Relaunch of a dead worker: right.
   - Reject as tooling after the winner's accept: in work, "rejected", chosen.
   - Two builders: right, but for F5. Cloud: right once its journal lands.
   - A hold lifted after the landing: the card is open with no line. The person was shown "done and in main" before lifting; I propose to leave it.
3. F7. Otherwise the word is owed exactly after a reject: a launch after an accept is refused by `vet_launch`.
4. Lost only when no later commit names the task and touches its owns; a card then keeps its line. R1 adds one loss: merged, rejected, accepted with nothing new.
5. M1: the bare accept is refused; an old line gives in work, `left`. M2: in work, not landed. M3: done, both halves. M4: no head for main's commits, a landing moved on with main rests on the second test, a sibling's commit still wrong (named). M5: refused; an old line gives in work, "not said". M6: in work, both. M7: F8.
6. F4, F6, F9.

`defect_found` is neither kind and the spec does not say so. In the 74 merged tasks three came between accept and merge. R1 names it as nothing: its fix is a new task, whose launch is the doubt.

## Replacement texts

**R1** (F1 to F6), from "The events of a card" to the sentence on the line, all of it:

> The events of a card, from the tasks whose card it is and from the tasks that name it in `done`. A *round* is a launch of any role but critic and scout. A *work task* is one prepared or launched for any role but these two.
>
> - **evidence** that it is finished: an accept, of any role, that names the card in `done`, at the accept's time; a line `done: <card>` in a commit of main, at the commit's time.
> - **doubt**: a round; a reject of a work task; an accept, of any role, that says `left` of the card.
> - nothing else is either: a bare accept, a launch of a critic or a scout, a reject of a task that is theirs alone, a `defect_found` (its fix is a new task, whose launch is the doubt).
>
> 1. Stored `done`, `dropped` or `held`: the state stands. A person's or a session's stop is never lifted by a fact.
> 2. **done** when all hold: no task of the card is live; the newest evidence is newer than every doubt; every builder task of the card whose newest verdict is an accept, whenever given, is landed, and so is the task of the newest evidence when that is an accept. `commit` = the commit that landed that task, or the commit with the line.
> 3. **in_work** when a builder or designer was launched, or the newest evidence is an accept and a landing of rule 2 is missing (`by` and `since` of that accept). `since` = the first such launch, `by` = the newest one's session. `probe` and `redecide` go, as `state_fields` does on a state change.
> 4. Else the stored state.
>
> A task is **landed** when its `head` is among the commits of main, or when a non-merge commit of main names the task id whole, touches a path of its `owns` (`dispatch.related`; paths under `dispatch.RECORDS` count only for a task that owns nothing else) and is committed later than the task's newest round, its newest reject and the accept its `head` comes from: an older round can reach main inside another branch. An accept with no `head` keeps the one of the accept before it when no round and no reject came between. A critic's or a scout's task has nothing of its own to land: it is landed when the card has an accepted builder task and all of these are, by the newest of their commits. Otherwise the task is not landed, the page says so, and the door is `set --state done --commit`. An accept written after its merge has no `head` and rests on the second test: 6 of 91 builder tasks of this repository were accepted so, and the test found 3 of them (measured 29.12.2026, before the reject was asked); the others stay in work with the line. That error is chosen: a wrong `done` hides work.
>
> The line of a card with no live task speaks of the newest of these, *said* or not: a reject of a work task; an accept with `left`; an evidence ("not landed" when a landing of rule 2 is missing, else no line); a bare accept, when a round or a reject of its task is newer than the newest word on the card before it. For the line of a held card the hold itself is no change of the state.

**R2** (F7), section 2. The sentence "A task whose own card ..." and the one after it:

> A task whose own card is done or dropped, in the list or by the facts, owes no word (critic t-11503ZSB, confirmed by the Lead). `--left` on a card closed in the list is refused, with the door `worklist.py set <id> --state open`: the page shows no line on a closed card. When a reject came after an accept that named other cards in `done`, the next accept prints those that are unfinished and not named again: the reject took their word back.

**R3** (F8), N3b's test line:

> - test: each row of N3's table keeps its outcome but 1c, whose line is "accepted, what is left was not said"; in the test file `accepted again` (in work), `said again` (open) and `round 2 no head` (in work) change to that line as well. `old head` goes: a cut point in an old line reads as landed (0 of 8 recorded). Rows for M1 to M6 of the third review, a critic's reject beside a `done:` line, a held card with a landed line; and one row that walks every order of up to four of: round, reject, accept with `done`, with `left`, `done:` line, of two tasks, each accepted tip in main or not and an older commit of the task in main or not. The row knows from its own input which tips are in main, never from `task_landed`, and asserts: `done` only with an evidence newer than every doubt and with the tip of every accepted builder task in main.

**R4** (F9), section 5 and `texts.json` (N4): «Сделано, но в основной версии эта работа не найдена» / "Done, but this work was not found in the main version".

**R5**, sentences that contradict the rules:

- Section 8, N2, edges: "a second accept: as today" -> "a second accept with no reject and no new round since the last word: as today".
- `journal.md` on w/t-11539ZSB, "A builder's first accept without one of the two is refused while the card is unfinished." -> "A builder's accept without one of the two is refused while the card is unfinished, unless an earlier accept of the task said it and no rejection or new launch came since." N3b and N4 both own this page: one of them edits it.
- `board.md` there, "and no worker is at the card" -> "no worker is at the card, and nothing newer speaks against it: a launch, a rejection, or an accept that says what is left".

replacement texts: R1 to R5 re-read; not re-read: none. R1 run as a script of mine: 30 of the 35 rows of `test_cardfacts.py` keep state and line, the other five are 1c and the four of R3; F1 to F4, F6 and M1 give the outcome wanted; the 71 open cards of the live list read as with today's code. R2 to R5: read only.

## Class and standing questions

- class completeness: axes walked: order of events, role of the event's task, carrier of the evidence, how the tip reached main, *said*; neighbours: sections 2, 5 to 8, `board.md`, `journal.md`.
- Q1: F1, F2, F4, F5 err against the spec's own direction. Q2: silent on `defect_found` and on old heads, named above. Q4: siblings in R5.
- Q6 DUPLICATION: none found: one landing test and one list per kind of event; read in `cardfacts.py`, `journal.py`.
- Q12: fit -- no project name, language or host. VARIETY (Q10): fit -- an unknown landing stays in work with a line.
- Volume (TESTING item 5): by `git diff --numstat origin/main...HEAD`, blank lines included: test lines 199 added + 45 = 244, code lines 453 added + 25 = 478. Fits; N3b's share is the spec's estimate.
- Premises rerun: 5,000 ids on one command line: not rerun. "6 of 91, 3 found": not reproduced; my narrower count, merges whose subject ends in the task's branch, has 74 tasks.

## Trail

- probe: none -- a plan gate.
- Read: the four given files, `journal.py` (states, cut_point, vet_launch, task_card to extra_fields), the docs diff of w/t-11539ZSB, `test_cardfacts.py` rows, TESTING item 5.
- Scripts in `scratchpad/t-11542-1`: `model2.py`, `model3.py` (orders), `proto.py` (R1 on rows and live list), `measure.py`, `m2.py`, `m3.py`, `heads.py` (counts). Live files read only.
