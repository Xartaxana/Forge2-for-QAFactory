# Spec: a card's state follows from the facts (29.12.2026)

Designer, t-11486ZSB, on the owner's word W-933ZSB: «Борда должна быть актуальной без необходимости специальных проверок».
Accepted by the Lead with the texts 1 to 8 of the critic's verdict t-11487ZSB
(`forge/specs/reviews/20261229-board-true-by-itself-spec-review.md`), which stand below. Base read: aaae2528e. `estimate` marks what was not measured; section 9 gives the Lead the commands.

**Rulings of the Lead, 29.12.2026, until the owner's word:** F1 (a), F2 (a), F3 (a), F4 (a), F5 (a), F6 (a), F7 (a). F5 against the
critic's reading: the gate G2 falls on the session that writes the owner's word, at that moment, and code cannot rewrite what a card means.
**Measured by the Lead the same night:** M1 0.21 to 0.55 s for 5,233 commits since 30.11.2026 (the oldest of 78 live cards), under the 1 s that would ask for more; one read of the
journal (14,932 lines) 0.16 s. M2: 0.93 to 1.15 s before any computing, over the bar of 0.6 s. M3: 12 of 12 landings of 28.12 were fetched within 4 to 19 s of the merge.

## 1. The cause and the choice

Three separate breaks, each seen in the carriers:

1. **The launch does not know its card.** `dispatch_line.py` copies a typed `node: <id>` into the journal. L-705ZSB was
   launched as `node: N4` by three different phases, and session 6b3c9fe1 used `node: N4` for other work, so such a line can never be
   tied to a card afterwards. 927 of 1545 launch lines since 20.12.2026 name no card.
2. **Nothing reads the facts into the state.** A state changes only when someone runs `worklist.py set --state`.
3. **The page hides even a state set by hand.** `worklist.py::column_of` puts a card that is `in_work` with stage
   `idea` in the column "idea". L-705ZSB was set `in_work` on 28.12 at 23:57 and carries stage `idea`, so the
   board still shows it as an idea. Two live cards stand so (Grep, section 11).

**Choice: the state is COMPUTED when it is read, by one function every reader shares. It is not written at the
launch.** Reasons:

| | written at the event | computed at the read |
|---|---|---|
| a landing by the host's button, or from another machine | no code of ours runs: a sweep is needed | the next read after a fetch sees it |
| list busy, a reader holding the file, a hand edit, an open conflict | the write is lost, or the launch hook waits | no write takes place |
| a linked worktree or another clone | refused, or a merge conflict in the state | the journal lines merge, being append-only |
| the time added to a launch | a list write in the hook | none in the hook |
| the cost | small | every reader must call the one function (section 6 lists them) |

A computed `done` is not stored for its own sake. `worklist.py` stores the computed state of the one record it is writing, before its checks, so that they judge what the page shows. A write that says nothing of the state (a note, a repeat, a priority, a place) keeps no computed `in_work`: it would make its writer the holder of a card nobody took (review t-11530ZSB, F3).

`variety: none -- the forge has no frame spec; nothing here is in factory/` (the role rules of ROLES.md, designer,
are about factory nodes and ask nothing more). Language: page texts are in both columns of `texts.json`, and an agent's text
for the owner is judged by the existing `not_in_chat_language`. No project name, branch name or host is built in,
except `main`, which `journal.branch_in_main` already assumes.

## 2. The facts, and who produces each

| fact | carrier | producer | node |
|---|---|---|---|
| this task moves this card | field `work` of the `prepare` line | `dispatch.py new --work` | N2 |
| a worker was launched, by which session, in which role | the `dispatch` line, joined by task id | `dispatch_line.py`, UNCHANGED | - |
| which cards are finished, or what is left | field `done` (a list of ids) or `left` (text) of the `accept` line | `journal.py --event accept` | N2 |
| which commit was accepted | field `head` of the `accept` line: the tip of `w/<task>` at that moment, absent when that tip is the branch's cut point or in main already | `journal.py`, by code | N2, N3 |
| it is in main | `head` is among the commits of main | git | N3 reads |
| work with no launch is finished | a line `done: L-n[, L-n]` in a commit message of main | whoever commits | N3 reads |

`head` is a commit id, so the landing test does not depend on whether
the branch still exists, on the machine, or on who pressed the button. A branch rebuilt before its merge (PR 377) loses the `head`; rule 2's second test finds it.

**No typed word is needed at the launch itself.** The hook writes the task id as today; the card was tied to it at
`dispatch.py new`, a step the journal already refuses to skip (`vet_launch`: a launch of an unprepared id is refused).

**`dispatch.py new` with no card is refused**, only where the list exists and holds a live queued card:

- `--work L-n` names the card. `--work "none -- <why>"` is legal for work that moves no card (a calibration, a retro).
- With `--task <id>` and no `--work`, the value of that task's newest `prepare` line is taken. A builder takes its own newest value, else a card another role named: another role's `none` is no answer for the builder.
- The refusal prints at most five cards in work, by queue order, each as a ready flag:
  `--work L-705ZSB   Forge как отдельный фреймворк`.
- The flag is not `--card`: that one names a row of the carry ledgers (`carry_line`), another store.
- A card that is absent, done, dropped or held is refused, with the door `worklist.py set <id> --state open`; for a
  hold whose last state entry carries a `W-` id or `pane`, the door says to ask the owner first. A second builder on a card passes:
  `clash_of` refuses shared files, the page shows both.

**`accept` of a builder's task whose `prepare` line has a card is refused without one of two flags**:

- `--done L-n[,L-n]`: nothing of these cards is left once this work is in main. It may name cards other than the task's own: one branch often finishes several.
- `--left "<what is left>"`: of the task's own card, at most 200 characters, in the chat language.

A builder's accept is refused unless `--done` names the task's card or `--left` is given. The word is owed again whenever a new round of the task (a launch of any role but critic and scout) or a reject of it is newer than its last word; only an accept with nothing between it and the word before it may be bare. Both are legal together, except when `--done` names that card. An absent, closed or question card in `--done` is refused. The refusal says: "the merge is not something left: code sees it". A task whose own card is done or dropped, in the list or by the facts, owes no word (critic t-11503ZSB, confirmed by the Lead). `--left` on a card closed in the list is refused, with the door `worklist.py set <id> --state open`: the page shows no line on a closed card. When a reject came after an accept that named other cards in `done`, the next accept prints those that are unfinished and not named again: the reject took their word back. The field `done` is a list. The word on a card is the newest accept that names it in `done`, or that says `left` for a task whose `work` it is.

For other roles both flags are optional. This is the one judgment code cannot make. It is asked where a verdict is given anyway, by a refusal, so
nobody has to remember it. One accept of a many-node card says `--left`; the last says `--done`.

## 3. The function

New module `forge/tools/cardfacts.py`: no writes, no store read.

- `collect(entries)` -> `{card: [task]}`, one pass over the loaded journal. A task holds: id, role, launch time,
  session, live or not (`journal.states`: open or pending), last verdict and its time, `done`, `left`, `head`. The
  card of a task is `journal.task_card`: the `work` of its newest builder `prepare`, else of its newest `prepare` of another role. A `node:` is not read: on 29.12 it moved five live cards, none of them worked on.
- `mainline(root, since)` -> `(commits, why)`: one `git log --since` over `origin/main`, or `main` when that ref is
  absent: sha, commit time, message. `since` is the creation day of the oldest live card. A shallow clone (`rev-parse --is-shallow-repository`)
  gives `why`, as a git failure does: no landing is judged.
- `judge(rec, tasks, commits, records)` -> `(fields, now)`. `fields`: the state fields that differ from the
  store. `now`: what the page says (section 5).

Rules of `judge`, restated 29.12.2026 after the third review: the first text named orders of events one by one, and each round found another.
*Said* = the time of the last history entry that changed the state (`from` differs from `to`, no `field` key), else `created`. An entry
written from the facts is no such change. Only events later than *said* count for the state.

The events of a card, from the tasks whose card it is and from the tasks that name it in `done`. A *round* is a launch of any role but critic and scout. A *work task* is one prepared or launched for any role but these two.

- **evidence** that it is finished: an accept, of any role, that names the card in `done`, at the accept's time; a line `done: <card>` in a commit of main, at the commit's time.
- **doubt**: a round; a reject of a work task; an accept, of any role, that says `left` of the card.
- nothing else is either: a bare accept, a launch of a critic or a scout, a reject of a task that is theirs alone, a `defect_found` (its fix is a new task, whose launch is the doubt).

1. Stored `done`, `dropped` or `held`: the state stands. A person's or a session's stop is never lifted by a fact.
2. **done** when all hold: no task of the card is live; the newest evidence is newer than every doubt; every builder task of the card whose newest verdict is an accept, whenever given, is landed, and so is the task of the newest evidence when that is an accept. `commit` = the commit that landed that task, or the commit with the line.
3. **in_work** when a builder or designer was launched, or the newest evidence is an accept and a landing of rule 2 is missing (`by` and `since` of that accept). `since` = the first such launch, `by` = the newest one's session. `probe` and `redecide` go, as `state_fields` does on a state change.
4. Else the stored state.

A task is **landed** when its `head` is among the commits of main, or when a non-merge commit of main names the task id whole, touches a path of its `owns` (`dispatch.related`; paths under `dispatch.RECORDS` count only for a task that owns nothing else) and is committed later than the task's newest round, its newest reject and the accept its `head` comes from: an older round can reach main inside another branch. An accept with no `head` keeps the one of the accept before it when no round and no reject came between. A critic's or a scout's task has nothing of its own to land: it is landed when the card has an accepted builder task and all of these are, by the newest of their commits. Otherwise the task is not landed, the page says so, and the door is `set --state done --commit`. An accept written after its merge has no `head` and rests on the second test: 6 of 64 builder tasks merged by a pull request of their own branch were accepted so, and the test finds 2 of them (measured 29.12.2026; 3 with the reject not asked); the others stay in work with the line. That error is chosen: a wrong `done` hides work.

The line of a card with no live task speaks of the newest of these, *said* or not: a reject of a work task; an accept with `left`; an evidence ("not landed" when a landing of rule 2 is missing, else no line); a bare accept, when a round or a reject of its task is newer than the newest word on the card before it. For the line of a held card the hold itself is no change of the state.

Known and left as they are (re-review t-11543ZSB, findings 4 to 6; decided by the Lead): a critic's accept with `done` stays evidence after a reject of that critic's own task,
which no journal here holds; a critic's bare accept after such a reject hides an older line, the state stays right; a head older than the
day its card was created is found by the list and not when the card is judged alone, an error on the safe side.

Ids are matched whole, by `worklist.whole_id`'s guard. For the few commits that name a live card or are needed by rule 2, the
touched files come from one `git show --name-only` call; with no such commit there is no call.

In `worklist.py`:

- `read_now(root, loaded=None)` -> `(data, nows, error)`: `read_store`, then `judge` over the records that are not
  closed. `loaded` is a journal already read.
- `writable(root, session, rid)` settles the record `rid` being written, whatever its computed state, and no other. So `hold_refused`, `set_gap`
  and the owner's `--state` of L-732ZSB judge the true state and need no change. An `in_work` with no live task is
  settled with `by` = the writing session, so an idle card needs no take-over (stored only where the write itself names the state); one with a live task keeps its
  holder. The history entry is dated by the fact, not the clock: `by the facts: t-11466ZSB accepted, in main at 60d387d2a`.
- `column_of`: `in_work` is the column "in work" whatever the stage; an open card with stage `in_work` (none live
  today) shows as `specified`.

## 4. What goes

| what of 27.12.2026 and before | fate | why |
|---|---|---|
| `unclosed_cards` (20 code lines) and its rows in `test_unclosed_cards` | goes | it listed cards that the accept now closes |
| G1 of `named_and_left`: a record closed in this change is named by a card | goes from the gate | computed on the page as "not confirmed" (section 5); nobody is made to write `--note "checked"` |
| H1, the line `names it:` of `set --state done` | goes, with `naming` | the same fact, on the card itself |
| G2: a new owner's word or decision names a card | stays (fork F5) | a word changes what the card means; no fact of the work shows it |
| H2 (`words.py add`), H3 (`closed_milestones`), R1 to R6 | stay | not about the state of a card |
| K26 of `forge/calibration.md` | stays as the detector | its reading is the measure of this spec, never a duty the board depends on |

`worklist.py unclosed` and the start line `cards to close or note` keep their names and list closed milestones only.

## 5. What the page shows

`now` becomes one line on the card's face and in the opened card, ABOVE the note, plus the lines "not confirmed" in
the opened card and one mark on the face. The server words it from `texts.json`; the key names are the builder's.

| case | ru | en |
|---|---|---|
| a live task, by the role of its newest launch | «Сейчас: идёт работа / готовится решение / идёт проверка / собираются сведения, с {t}» | "Now: being built / being designed / being checked / facts being gathered, since {t}" |
| returned, not accepted | «Работа сдана {t}, ждёт приёмки» | "Handed in {t}, waiting to be accepted" |
| `left` | «Принято {t}. Осталось: {left}» | "Accepted {t}. Left: {left}" |
| accepted, no word | «Принято {t}. Что осталось, не сказано» | "Accepted {t}. What is left was not said" |
| done, not landed | «Сделано, но в основной версии эта работа не найдена» | "Done, but this work was not found in the main version" |
| done and landed, card held | «Сделано и вошло в основную версию; карточка на паузе» | "Done and in the main version; the card is on hold" |
| rejected, nothing live | «Результат отклонён {t}, сейчас никто не работает» | "The result was rejected {t}; nobody is working on it now" |
| `named` | «{t} в основную версию вошло изменение с этой карточкой. Закончена ли она, не сказано» | "A change naming this card reached the main version {t}. Whether it is finished was not said" |
| `waits_closed` | «{id}, которую ждёт эта карточка, закрыта» | "{id}, which this card waits for, is closed" |
| `main_unread` | «Историю проекта прочитать не удалось: готовность не проверена» | "The project's history could not be read: readiness was not checked" |

Times are shown in the local time of the machine that serves the page. The doubts are three, each later than the card's newest history
entry, so one `set` of any kind clears it: `named` (a non-merge commit of main names the card, has no `done:` line for it and touches a path
outside `dispatch.RECORDS` and `logs/`), `waits_closed` (a record named in the card's condition only is closed) and `main_unread`.

A condition in words only gets no line: no fact can show it (edge 13). The history of notes stays off the page: it
is the agents' text, in English. `left` is the text that moves with the work. The note stays below, as the card's own text.

The `revision` in `serve.py::snapshot` also hashes the computed states (not the texts of `now`): a click on a card whose state moved
meanwhile is refused as stale, as for a changed list, and a launch elsewhere does not refuse it.

`board-data.yml`: the phone's queue is made from the same function, so the checkout takes `fetch-depth: 0` and
the `paths:` filter goes; a landing that did not touch the list must publish too. "unchanged" already ends such a run early.

## 6. Who else reads

The Lead's list (`scratchpad/readers-board.txt`): 16 files name board.js, 35 serve.py, 145 worklist.py, 40 dispatch_line.py, 222
journal.py. All `forge/archive/**` files on it are records: unchanged. Own Grep for the blind spots, pattern
`read_store|sealed_store|import worklist|tool_module\("worklist"\)|column_of|condition_of` and `worklist\.yaml` (31
hits in 23 files of tools, hooks, board, measure, .github), positive control `read_store` in worklist.py.

| reader | outcome |
|---|---|
| `worklist.py` list, view, line, show, unclosed, set, owner-set | N3: `read_now` or the settled `writable`; `show` prints the computed record |
| `worklist.py check` | the form rules read the STORE; `left_behind` gets the computed head, so a card with a live launch gives an info line, never a red nobody may lift |
| `session_start.py` `takes`, `cards_text`; its worktree sweep | N3: `read_now` with the loaded journal; the sweep is unchanged (`head` outlives the branch) |
| `serve.py`, `digest.py` | N4; `read_work` still hashes the bytes it parsed |
| `dispatch.py new` | N2, by `read_store`; by `read_now` once N3 is in |
| `words.py` (H2; open cards citing a superseded id) | unchanged: reads the store; it can name a card that is done but not yet stored, until that card is written |
| `memory.py`, `calibration.py` PR1, `check_coverage.py`, `refs.py`, `landing.py`, `install.py`, `start_project.py`, `carry.py`, `forge_build.py` | unchanged: texts, ids, history of priority or an empty list, no state |
| `replay.py`, `models/writers/*` | N2, N3: its `new` call gets `--work "none -- replay"`; the replay test must stay green. Settling only records no other session holds keeps the model's `HoldRule` |
| readers of the `prepare` and `accept` lines (`journal.scan`, `dispatch.collect`, `retro.py`) | unchanged: they take named keys; new keys are not read |
| `.claude/settings.json`, `foreign_write.py` | unchanged: no new hook; `--by pane` is judged as before |

Blind spots: transitive: `answers.py` shows the view it is given, unchanged. Built names: `refs.py` runs `worklist.py ids`, unchanged. Pinned values: `test_column_of` pins
(`in_work`, `idea`) -> `idea` and (`open`, `in_work`) -> `in_work`; both rows change; `test_start_tools.py` pins the cut
form of the start line twice, kept. Prose: `forge/docs/board.md`, `journal.md` (N4). Stale base: is aaae2528e
origin/main? Not measured, no shell; the branch w/t-11484ZSB (80ecae1bd) lands before N3.

## 7. Edges

| edge | outcome |
|---|---|
| 1 a launch with no card | refused at `new`; `none -- <why>` passes and moves nothing |
| 2 held by the owner's word | the state stands, through a landing too; `new` refuses; the line of an earlier live task stands on the card |
| 3 another session has it in work | a second builder passes, `clash_of` refuses shared files, the page shows both; `set` is refused as today |
| 4 a critic or scout on a card not started | the state stays; the page says who is at it |
| 5 many nodes | in work from the first builder or designer until an accept names it in `--done` and all is in main |
| 6 rejected or dead | stays in work, the page says nobody works; `set --state open` puts it back, and it stays back until the next launch (fork F4) |
| 7 the Lead's own work | `done: L-n` in the commit closes it at the landing; a bare mention gives `named`; before the commit no fact exists |
| 8 the host's button, another machine, a merge by hand | seen at the first read after a fetch (fork F6) |
| 9 a commit names a card it does not finish | the state stays, `named` until the next `set` |
| 10 a cloud session | its launches are in its branch's journal: seen on its own board at once, on the main one after it lands. Until then the state the handing session set stands (fork F7) |
| 11 two writers; a reader on Windows | the lock as today; N1 retries the replace |
| 12 a hand edit; an open conflict | a hand-edited list is read and computed as today, only writes refuse; a conflict is the reader's error text as today |
| 13 a condition | on a record: `waits_closed`; a date is shown as the condition; only words: nothing |
| 14 time | hook: nothing. `new`: one list read. Page and `list`: one journal read and one or two git calls; estimate under 0.5 s; bar in section 9 |
| 15 no journal, no git, no list | no facts: the stored state; `new` asks for no card where there is no list |

Not reached, said plainly: a card that other work made needless and that no commit, record or launch names (the two
exam cards of 29.12). No fact ties it to what replaced it. Fork F5 keeps the one gate that catches it when a word names it.

Direction of error: a missed fact leaves the card in work or open with a line saying so. A wrong `done` hides work, so
`done` needs a verdict AND the landing. The facts now decide instead of advise; the adversarial inputs are rows 1 to 8 and 13 of N3's table.

New checks (class; the owner it serves): `--work` present: presence, data. The card's state at `new`: xref, data. `--done` or `--left`: presence held by code, its truth a judgment of the
acceptor, read by the critic of the round and by K26.

## 8. Nodes

One at a time, in this order; N3 is cut after w/t-11484ZSB is in main. Code lines are nonblank, estimates.

### N1. A write of a store survives a reader (code 14, tests 14)

- owns: `forge/tools/words.py`, `forge/tools/worklist.py`, `forge/tests/test_words.py`, `forge/tests/test_worklist.py`
- `words.replace_file(path, raw)`: writes `path + ".tmp"`, then `os.replace` with waits 0.05, 0.2, 1 s on
  `PermissionError` (the form of `memory.py`); on the last failure removes the `.tmp` and raises. `worklist.save` and the
  one writer in `words.py` call it; both tools end with exit 2 and `<file> is held open by another program; nothing written, run it again`.
- edges: a success on the third try; a failure leaves the old bytes and no `.tmp`; the lock is released.
- test: | replace refused twice, then free | written, exit 0 | ; | refused always | exit 2, old bytes, no `.tmp` | ; for each of the two stores.
- DoD: `python -B -m pytest forge/tests/test_words.py forge/tests/test_worklist.py -q`

### N2. The launch and the accept carry the card (code 50, tests 50)

- owns: `forge/tools/dispatch.py`, `forge/tools/journal.py`, `forge/tools/replay.py`, `forge/tests/test_dispatch_checks.py`, `forge/tests/test_journal_dispatch.py`
- Section 2 whole. `--work` joins `ONCE`; the problems join `form_problems`, so one call names all. `extra_fields` writes `work`,
  `done`, `left`, `head`; `head` is `rev-parse --verify -q refs/heads/w/<task>`, absent when there is no branch. The accept's check stands
  before the witness run, so a refused accept costs no test run. REQUIREMENTS gains one line for each flag. `worklist` is imported inside the functions (it imports `journal`).
- edges: a list that cannot be read: `new` refuses with the reader's own text; an accept of a task prepared before
  this node, or with `none`: no flag asked; a second accept with no reject and no new round since the last word: as today; a critic's prepare on a builder's task does not erase `work`.
- test, `new`, strongest first:

| input | outcome |
|---|---|
| no `--work`, a live card in the list | exit 2, no `prepare` line, a ready flag printed |
| a held, a done, an absent card | exit 2, its door |
| `--task` with no `--work` | the earlier value is written |
| `none -- why`; `none`; no list in the root | written; refused; written with no field |

- test, `accept`:

| input | outcome |
|---|---|
| a builder's task with a card, no flag | exit 2, no line, the `--run` command not run |
| `--done` with its card and another live one | the line holds both ids and `head` = the tip of `w/<task>` |
| `--done` with another card alone; with `--left` beside | refused; exit 0 |
| `--left` in the wrong language; 201 characters; `--left` beside `--done` of its own card | exit 2 |
| `--done` with an absent, a closed, a question card | exit 2 |
| a scout's accept; a task with no card | exit 0 with no flag |

- DoD: `python -B -m pytest forge/tests/test_dispatch_checks.py forge/tests/test_dispatch_paths.py forge/tests/test_journal_dispatch.py forge/tests/test_token_tools.py forge/tests/test_writers_model.py -q`

### N3. The state is computed (code +85, -45; tests 80)

- owns: `forge/tools/cardfacts.py` (new), `forge/tools/worklist.py`, `forge/hooks/session_start.py`, `forge/mechanisms.json`,
  `forge/tests/test_cardfacts.py` (new), `forge/tests/test_worklist.py`, `forge/tests/test_start_tools.py`; and `forge/tools/dispatch.py` for one call
  (`read_store` -> `read_now`)
- Sections 3, 4 and the doubts of section 5. One row in `mechanisms.json` for the module: origin W-933ZSB, detector K26; the row of
  `worklist.py` loses G1. The answers by axis of `forge/siblings.md` go in the commit.
- edges: every date compares as the stored text (`...Z`, UTC); a commit's time is turned into that form first; an unreadable journal line is
  skipped, as `states` does; `spent()` in the start hook: the line says `not collected`, as now.
- test, one parametrized table of `judge`, strongest first:

| facts | state; now |
|---|---|
| 1 accepted with `done`, `head` in main | done, `commit` = head |
| 1a `done` said, a review commit names the task, the code is not in main | in_work |
| 1b an earlier builder task of the card is not landed | in_work |
| 1c round 1 landed, relaunched and accepted, round 2 not | in_work |
| 1d another card's task names this one in `--done`, landed | done |
| 2 row 1, `head` not in main | in_work; waits for landing |
| 3 row 1 with another task of the card live | in_work |
| 4 `done`, then a later accept with `left` | in_work; the left text |
| 5 held, a live builder | held; the live line |
| 6 `set --state open` later than the launch and the accept | open |
| 8 git gave nothing, or a shallow clone, `done` said | in_work; `main_unread` |
| 9 a builder launched | in_work, `by` and `since` of the launch, no `probe` |
| 10 a critic or a scout launched | open; who is at it |
| 12 the only task rejected | in_work; nobody works |
| 13 `done: L-70` in main: a card whose id goes on after these digits; card L-70 | open; done |
| 14 a commit names the card with a source file; with the list only | open and `named`; open, no doubt |
| 15 the `head` is not in main (a rebuilt branch), a later commit names the task and touches its owns | done, that commit |
| 17 its condition names a closed record | as stored; `waits_closed` |

- test, in one real repository: accept, rebuild the branch, merge it, delete it -> `list` shows done; a `set --note` by another session on a live card is refused, on an idle one passes; `check --base` with a new word
  naming a live card exits 0 with an info line.
- DoD: `python -B -m pytest forge/tests/test_cardfacts.py forge/tests/test_worklist.py forge/tests/test_start_tools.py forge/tests/test_writers_model.py -q`, and in the
  hand-back `worklist.py list --all` before and after on a copy of the live store and journal: every card whose state moved, one line each with
  its fact. The Lead reads that table before the merge.

### N3b. The restated rules (code +25, -60; tests 45)

The third review (t-11537ZSB) found two more wrong `done` and proposed a clause for each. They are not taken; the code follows the restated rules above, and what served the old list goes.

- owns: `forge/tools/cardfacts.py`, `forge/tools/journal.py`, `forge/tests/test_cardfacts.py`, `forge/tests/test_journal_dispatch.py` (`journal.md` is N4's)
- `cardfacts.py`: the evidence and the doubts of a card are computed in one place each; `state_of`, `line_of` and `held_landed` ask them. Gone: a word said again after a
  reject, a reject that empties a task's words, the special floor of a `done:` line, the check of a head against the task's first launch. One name for the roles whose launch is no round.
- `journal.py`: `only_moved` and `MOVED` go. `head` = the tip, unless it equals `cut_point` or is an ancestor of `refs/heads/main` or `refs/remotes/origin/main`. `word_problems` asks
  for the word by the rule of section 2; the refusal says which reject or launch made it owed.
- `add_paths` asks git in calls of at most 1,000 commits: with 5,000 ids the command line is too long on Windows and every card read "history not read" (measured).
- edges: equal times (a doubt at the same second as the evidence wins); a task that names two cards in `done`; a rival attempt rejected after the winner's accept (stays in work until a
  `set`, chosen); a reject of cause tooling counts as any reject; a line in main, then a new launch that dies; old journal lines: accepts with no word, a `head` that is a cut point.
- `refused at the accept` (F7 of the review t-11542ZSB): `word_problems` and `done_problems` read one computed state.
- a branch of another task fast-forwarded under a task with no commit of its own still gives a head: named, not built.
- test: each row of N3's table keeps its outcome but 1c, whose line is "accepted, what is left was not said"; in the test file `accepted again` (in work), `said again` (open) and `round 2 no head` (in work) change to that line as well. `old head` goes: a cut point in an old line reads as landed (0 of 8 recorded). Rows for M1 to M6 of the third review, a critic's reject beside a `done:` line, a held card with a landed line; and one row that walks every order of up to four of: round, reject, accept with `done`, with `left`, `done:` line, of two tasks, each accepted tip in main or not and an older commit of the task in main or not. The row knows from its own input which tips are in main, never from `task_landed`, and asserts: `done` only with an evidence newer than every doubt and with the tip of every accepted builder task in main.
- DoD: `python -B -m pytest forge/tests/test_cardfacts.py forge/tests/test_journal_dispatch.py forge/tests/test_worklist.py -q -k "judge or accept or cut or card or read_now or settle"`, and the table of live cards
  before and after on a copy: each card whose state or line moved, with its fact.

### N4. The page (code 50, tests 35)

- owns: `forge/board/serve.py`, `forge/board/board.js`, `forge/board/board.css`, `forge/board/texts.json`, `forge/board/digest.py`,
  `.github/workflows/board-data.yml`, `forge/docs/board.md`, `forge/docs/journal.md`, `forge/docs/roles.md` (its `dispatch.py new` with no `--work`), `forge/tests/test_serve.py`,
  `forge/tests/test_board_digest.py` (it reads the workflow too), `forge/tests/test_home.py` (its row that reads `board-data.yml`)
- Section 5. Both text columns. `board.md`: the states follow from the work, what "not confirmed" means, who may still set a state by hand.
- edges: a text column that lacks the new keys shows the key, as today; facts that fail to load must not blank the page: stored states and
  one `main_unread` line.
- test: a card with a live builder comes back in column `in_work` with its line, in ru and en; the revision changes with a computed state
  and not with a new `left`; the digest gives the same column as the page.
- DoD: `python -B -m pytest forge/tests/test_serve.py forge/tests/test_board_digest.py forge/tests/test_home.py -q`; the Lead opens the page and looks at one card of each row of section 5.

Total: about 190 lines added, 45 removed, 170 of tests (estimates). The spec is done when, a week after N4, K26 reads at most two of ten, and no
card with a launch stands in "idea" or "spec ready".

## 9. Measurements for the Lead

| # | command | expected | otherwise |
|---|---|---|---|
| M1 | `Measure-Command { git log origin/main --since=<creation day of the oldest live card> --format='%H%x1f%cI%x1f%B%x1e' \| Out-Null }` | under 0.3 s | over 1 s in the server or `list`: done cards are stored too |
| M2 | time of `python -B forge/tools/worklist.py set <id> --note x` on a COPY of the live list with its journal | at most 0.5 s over today's 0.93 to 1.15 s (estimate); git is asked for that one card, since its *said* | git is read only for a write with `--state`; the settling never becomes a command of its own |
| M3 | `git reflog show --date=iso origin/main -20` beside the commit times of the same merges | minutes between a merge and its fetch | hours: fork F6 is answered yes |
| M4 | after N3, the before and after table of its DoD | no card moves but by a `work`, `done` or `done:` line | back to the designer |

## 10. Forks

- **F1. How does a launch find its card?** (a) `--work`, refused without it, with ready flags; (b) the last card of this session, in silence;
  (c) the plan file named in `given`. Recommended: (a). (b) puts work on a wrong card that nobody sees; (c) one plan serves many cards.
- **F2. Who says a card is finished?** (a) the accept of a builder is refused without `done` or `left`; (b) all its tasks landed means done.
  Recommended: (a). With (b) L-705ZSB would have closed after its first node.
- **F3. Column of a card in work whose stage is `idea`.** (a) "in work"; (b) "idea", as today, a deliberate row of `test_column_of`.
  Recommended: (a): it is what the owner complained of. She sees the change.
- **F4. A card whose work was rejected or stopped.** (a) stays in work, the page says nobody works; (b) returns to its old column after N
  days. Recommended: (a). A fix round usually follows, and N would be a guess.
- **F5. G2, the push gate on a new owner's word that names a card.** (a) stays; (b) becomes a "not confirmed" line. Recommended: (a) until K26 is
  read twice: a word changes the meaning, and only a reader can say how. It is the last special check left; (b) costs about 6 lines.
- **F6. Does the board fetch from the host?** (a) no: it shows main as last fetched; (b) `serve.py` runs `git fetch origin main` in the background at
  a page load, at most once in five minutes (about 10 lines). Recommended: by M3; (a) if a fetch follows within minutes.
- **F7. A cloud session's progress on the main board before it lands.** (a) not shown; (b) the journals of fetched branches are read by `git show`.
  Recommended: (a); (b) is a read per branch at every load.

Small choices closed here: the flag's name `--work`; `left` at most 200 characters; five cards in the refusal; a module of its own
(worklist.py is past 2200 lines); a designer's launch starts a card, a critic's does not; the word `done:` in a commit; the notes'
history stays off the page.

## 11. Reading trail

Read whole: dispatch_line.py, session_start.py, serve.py, digest.py, board.md, check_coverage.py, board-data.yml, the spec of 27.12.2026, the readers list.
Read in part: worklist.py (state, set, view, check, base), journal.py (load, states, accept, write), dispatch.py (new, prepared, landed, collect),
board.js (install, card, board, show, load), worklist.py of w/t-11484ZSB (owner-set). By Grep only: calibration.md (K26), COORDINATOR.md and session-handoff (lines
that name the list), Worklist.tla (operator names), joint.json, ties of refs, landing, retro, replay.
Measured by Grep on forge/worklist.yaml: 78 live records (`"state": "(open|in_work|held)"` after `created`); 2 with state `in_work` and stage `idea`; 0 open with
stage `in_work`. `node: N4` on lines of sessions 3ddd721b, 6b3c9fe1 and, as `N4a`, 81af7cf6. The Lead's facts are cited as given. No shell: no time and no
test run is mine.
