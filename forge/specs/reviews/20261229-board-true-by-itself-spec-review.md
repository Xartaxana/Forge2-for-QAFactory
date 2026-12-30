# t-11487ZSB review: the plan of a board true by itself (draft 1)

Plan gate, Q numbers as in the critic's rules. Tools read at 9e4efec6b, equal to origin/main 372afb6c8 in forge/tools, hooks and board. A prototype of `judge` ran over a copy of the live list (800 records, 78 live) and the journals (14,934 lines).

## Verdict

- the plan: blocker -- fixes 1 to 5 block; the choice itself (computed at the read) holds
- failure_class: capability
- N1: fit | N2: blocker (4) | N3: blocker (1, 2, 3) | N4: blocker (5)

- Q1 fit to the owner's word: blocker -- fix 1 shows unfinished work as done
- Q2 silent points: blocker -- a landing nobody can see is skipped, so an unknown passes (fix 1); a shallow clone is read as whole (fix 6)
- Q3 seams: fit -- order N1 to N4 stands; N3 after w/t-11484ZSB
- Q4 class completeness: fit_with_fixes -- walked: worklist, journal, dispatch, serve, digest, session_start (fixes 3, 5, 7)
- Q5 test tables: fit_with_fixes -- fix 8
- Q6 duplication: fit_with_fixes -- rule 2's search exists as `dispatch.py::landed`, whose own text warns that the commit may only mention the task; reuse `related` and `RECORDS`
- Q7 code quality: fit -- a plan; the cuts below
- Q8 hygiene: n/a -- no diff
- Q9 ratchets: n/a -- no diff
- Q10 VARIETY: fit_with_fixes -- the refusal of a second builder has no door (fix 7); no frame spec exists
- Q11 judgment in code: fit -- the acceptor judges, code joins
- Q12 one road: fit -- nothing is in `factory/`; no project name in code or page texts
- class completeness: axis 1 as in Q4; leftover: none
- probe: none -- a plan gate
- replacement texts: 1 to 8 re-read; not re-read: none

## The three questions

**1. Truth.** With `node:` lines counted, five open cards move to "in work", and none is being worked on:

| card | why the move is false |
|---|---|
| L-10 | one designer on 11.12; two later notes say it is not started |
| L-275JGZ | a rejected draft of 10.12; later moved past 2.0.0 |
| L-646CWD | a runbook text of 25.12; now waits for the owner's word |
| L-667CWD | a designer on 25.12; the part left has nobody |
| L-714CWD | the Lead wrote "open by intent" on 29.12, after every launch |

With `work` lines alone, 0 of 78 move. No live card can become done yet: the journals hold no such word, and main holds no `done:` line.

**2. What must still be remembered.** Three things. The `done: L-n` line for work with no task: of 252 cards other than questions closed since 20.12, 46 have no task tied and 25 only non-builder tasks (tied by `node:`, by commit or by note; a tie nobody wrote is not counted). The cards one branch finishes besides its own (fix 4). A `set` to clear each "not confirmed" line (fix 7). The gate G2 is a fourth special check. Her word speaks for F5 (b); the decision is the Lead's.

**3. The smallest form.** A computed `done` is enough. Settling other cards does not bound the read of main: the window starts at the oldest live card, 30.11, either way. No tool cuts a journal today. A false `done`, once stored, is never lifted (rule 1). M2 is over the plan's own bar, whose "otherwise" is a command at the session's end, again a thing to remember. After the cuts: about 190 lines instead of 250 (estimate).

## Findings

1. **A false done** (section 3, rule 2). Blocks. "The oldest commit that names the task and touches a file other than the stores" is met by a review. Real input: t-11438CWD, had its accept said done. Result: L-714CWD done at 637a07cbf, a review committed 29 seconds before that builder was launched. Its code is on w/story-road, 80 files, not in main. The same holds for t-11424CWD and t-11431CWD. The fallback is needed, though: t-11466ZSB landed by a rebuilt branch, and its tip 79012c7b6 is not in main. So section 2's claim that `head` survives PR 377 is false. Also, "every task that has a `head`" skips an earlier builder task with no branch.
2. **Old `node:` lines** (section 3, `collect`). Blocks. See the table above.
3. **Settling** (sections 1, 3, M2). Blocks: the plan contradicts its own measure. Settling the one record being written must stay. Without it, `set --state open` on a card stored open but shown in work changes nothing.
4. **One task, several cards** (section 2). Blocks. Of 15 cards in work, 12 have no live task. Six of those are finished by another card's branch: L-63, L-654OKF, L-706ZSB (w/l-654), L-495LOQ, L-662CWD (the story), L-723SKE (t-11481ZSB). `--card done` cannot name them.
5. **The page's lines** (section 5). Blocks. A returned task counts as live, so two of today's five would read "code is being written" after the worker has finished (t-11484ZSB, t-11486ZSB). An accept with no word has no line (L-727SKE, L-728SKE). The six doubts have no text. Stored times are UTC: 23:57 is 00:57 the next day for the owner.
6. **A shallow clone** (`mainline`). Does not block. Git answers with part of the history and no error, so landed work reads as waiting. Cloud clones start shallow (forge/CLOUD.md).
7. **What can go.** Does not block. `named` marks 14 of 78 cards on day one, 12 by specs and reviews alone. `waits_closed` read from all texts marks three, and one of them really waited. The second-builder refusal would have met 1 of the 161 cards that builder launches name by `node:`, and `clash_of` already refuses shared files.
8. **Tests and measures.** Does not block. N3 falls to about 80 code lines against 90 of tests. Whole branch: 194 test lines against 250 code lines before the cuts, about 170 against 190 after (the plan's share, estimates; no branch is cut yet, so it adds none).

F4 (a) agrees with the evidence: of the 12 idle cards, only L-120 is not really in work. Edge 7: her `open` after an accept stands; her hold stands through a landing, and text 5 now says so.

## Ready texts

**1.** Section 3, rule 2, whole:

> 2. **done** when all hold: the newest word on the card is `done`; no task of the card is live; the task that said it, and every builder task of the card accepted since *said*, is landed. A task is landed when its `head` is among the commits of main, or when a non-merge commit of main, committed later than the task's newest launch, names the task id whole and touches a path of its `owns` (`dispatch.related`; paths under `dispatch.RECORDS` count only for a task that owns nothing else). Otherwise it is not landed, and the page says so; the door is `set --state done --commit`. `commit` = the `head`, or that commit, of the task that said it.

In section 2, "so the landing test does not depend on the branch name (PR 377 was `w/n4-clean`), on whether" becomes "so the landing test does not depend on whether", and after that paragraph: "A branch rebuilt before its merge (PR 377) loses the `head`; rule 2's second test finds it."

**2.** Section 3, `collect`, last sentence:

> The card is the `work` field alone. A `node:` is not read: on 29.12 it moved five live cards, none of them worked on.

Row 16, the doubt `no_word` and the `node:` clause of M4 go. M4 expects: no card moves but by a `work`, `done` or `done:` line.

**3.** The last paragraph of section 1:

> A computed `done` is not stored for its own sake. `worklist.py` stores the computed state of the one record it is writing, before its checks, so that they judge what the page shows.

Section 3, `writable`, first sentence: "`writable(root, session, rid)` settles the record `rid` being written, whatever its computed state, and no other." The sentence on two clones goes. In section 6, `words.py`: "until that card is written". M1, otherwise: "over 1 s in the server or `list`: done cards are stored too". M2, expected: "at most 0.5 s over today's 0.93 to 1.15 s (estimate); git is asked for that one card, since its *said*". M2, otherwise: "git is read only for a write with `--state`; the settling never becomes a command of its own".

**4.** Section 2, the accept flags:

> - `--done L-n[,L-n]`: nothing of these cards is left once this work is in main. It may name cards other than the task's own: one branch often finishes several.
> - `--left "<what is left>"`: of the task's own card, at most 200 characters, in the chat language.
>
> A builder's accept is refused unless `--done` names the task's card or `--left` is given. Both are legal together, except when `--done` names that card. An absent, closed or question card in `--done` is refused. The refusal says: "the merge is not something left: code sees it". The field `done` is a list. The word on a card is the newest accept that names it in `done`, or that says `left` for a task whose `work` it is.

Rule 4 begins: "**in_work** when a builder or designer was launched, or the newest word is `done` and not landed (`by` and `since` of that accept)". Elsewhere `--card done` becomes `--done`, and the field `card` becomes `done`.

**5.** Section 5, the table of `now`. Times are shown in the local time of the machine that serves the page.

| case | ru | en |
|---|---|---|
| a live task, by the role of its newest launch | «Сейчас: идёт работа / готовится решение / идёт проверка / собираются сведения, с {t}» | "Now: being built / being designed / being checked / facts being gathered, since {t}" |
| returned, not accepted | «Работа сдана {t}, ждёт приёмки» | "Handed in {t}, waiting to be accepted" |
| `left` | «Принято {t}. Осталось: {left}» | "Accepted {t}. Left: {left}" |
| accepted, no word | «Принято {t}. Что осталось, не сказано» | "Accepted {t}. What is left was not said" |
| done, not landed | «Сделано, но ещё не вошло в основную версию» | "Done, not yet in the main version" |
| done and landed, card held | «Сделано и вошло в основную версию; карточка на паузе» | "Done and in the main version; the card is on hold" |
| rejected, nothing live | «Результат отклонён {t}, сейчас никто не работает» | "The result was rejected {t}; nobody is working on it now" |
| `named` | «{t} в основную версию вошло изменение с этой карточкой. Закончена ли она, не сказано» | "A change naming this card reached the main version {t}. Whether it is finished was not said" |
| `waits_closed` | «{id}, которую ждёт эта карточка, закрыта» | "{id}, which this card waits for, is closed" |
| `main_unread` | «Историю проекта прочитать не удалось: готовность не проверена» | "The project's history could not be read: readiness was not checked" |

**6.** `mainline`, added: "A shallow clone (`rev-parse --is-shallow-repository`) gives `why`, as a git failure does: no landing is judged."

**7.** The doubts are three: `named` (the commit touches a path outside `dispatch.RECORDS` and `logs/`; 2 of 78 today), `waits_closed` (a record named in the card's condition only) and `main_unread`. `held_running` goes: the live line stands on a held card too. `date_passed` goes: the date is already shown as the condition. The start line and `unclosed` list closed milestones only. The refusal of a second builder goes; edge 3 becomes "a second builder passes, `clash_of` refuses shared files, the page shows both". The refusal at `new` prints at most five cards in work, by queue order, with no search for this session's own.

**8.** N3's table: rows 16 and 17's date go. Added, strongest first: "`done` said, a review commit names the task, the code is not in main -> in_work"; "an earlier builder task of the card is not landed -> in_work"; "round 1 landed, relaunched and accepted, round 2 not -> in_work"; "another card's task names this one in `--done`, landed -> done". The real-repository test drops "a `set` of ANOTHER card stores it" and rebuilds the branch before the merge. To keep to the volume rule, cut rows 11 and 7 first.

## Spot-checks

- 927 launch lines since 20.12 with no whole card id: reproduced, now of 1,549.
- Two cards `in_work` with stage `idea`: reproduced, L-63 and L-705ZSB.
- Section 6's open question: aaae2528e is not in origin/main; the tools do not differ.
- Readers: the search re-run (positive control `read_store` in worklist.py, 17 hits) finds no reader missing from the table; journal.py's hit is a path in the id seed.
- Time: journal 0.08 s, joining 0.04 s, main's log 0.18 to 0.21 s for 5,524 commits.
- The amended rules (1, 2, 4), as a prototype: 21 of 21 rows as wanted; the draft's rules fail four of those they can express (review commit, unlanded earlier task, report path, second round). L-705ZSB, said done by t-11466ZSB, still closes at 684e7eaca.
- The second landing test alone finds 116 of 345 builders accepted since 20.12, the draft's 142. With merges of `w/<task>` it is 224. For the other 121 the `head` was never kept, so how often a landed card would wait falsely is not measured; read it a week after N2.

## Trail

Read: the spec and the report whole; worklist.py (state, set, view, check), journal.py (states, judge, write), dispatch.py (new, prepared, collect, landed), dispatch_line.py, serve.py (snapshot), digest.py, board-data.yml; CLOUD.md, TESTING.md item 5 and K26 by search.
Run in scratchpad/t-11487ZSB-1: p1 to p10, judge.py. The live list's sha1 was e798f44a before and after.
