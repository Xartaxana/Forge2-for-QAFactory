# Build report t-11495ZSB: the launch and the accept carry the card (node N2)

Branch `w/t-11495ZSB`, commits 63eb08e52 and 42823d4d1 on 89b94ef09. Not pushed.

## dispatch check

1. Claims. `journal.py::write` at complexity 18: holds. Callers of `new` need the flag where a list exists: holds; `replay.py` is the one tool that calls it. "`test_writers_model.py::test_traces[nosession]` and `test_dispatch_line.py::test_header_is_stored_and_reprinted` are red before the change": not seen, both files passed with the change (before it they were not run).
2. **Conflict, a question for you.** Edge 6 says an accept of "a builder's **or designer's**" task with a card is refused with no flag. Spec section 2 says "a builder's task", and "For other roles both flags are optional". I built the builder only. If the designer is meant: `journal.py::ASKED = ("builder", "designer")`, the REQUIREMENTS line, the docstring and one test row.
3. Outside owns: none.
4. Mechanism: `not printed` in the dispatch. Touched: `forge/tools/dispatch.py`, `journal.py` (both commits), `replay.py` (63eb08e52).

## Plan

- `new --work`, refusals, inheritance, `work` on the prepare line: DONE (`dispatch.py`).
- `accept --done/--left/head`, checked before the witness run: DONE (`journal.py`), designer excepted as above.
- REQUIREMENTS lines: DONE. `replay.py` passes `--work "none -- replay"`: DONE.
- Test tables: DONE (`test_dispatch_checks.py`, `test_journal_dispatch.py`).
- `carry:` skipped, as dispatched (spec section 4).

## Choices where the spec is silent

- The accept reads the card from the newest **builder** prepare, so a critic's prepare cannot erase it.
- `--task` with no `--work` takes the newest prepare that holds `work`. So a critic's explicit `--work none` would pass to the next builder re-prepare that omits the flag.
- An inherited card is judged like a typed one: a critic re-prepare on a closed or held card needs `--work "none -- <why>"`.
- `--work` naming a question card or a milestone passes (the spec lists absent, held, done, dropped).
- Ready flags show cards in work; with none in work, open ones. Order is `worklist.queue_key`.
- `--done` on a held card passes; "question card" is kind `question`.
- `--done` or `--left` on a task with no card is judged and written as given.
- `--left` is judged by `worklist.text_problems`, so a newline or a line-number reference is refused too (beyond the spec). The secret table also reads `--left`.

New config keys: none.

## Verification (after the last edit)

DoD, two calls side by side:
```
452 passed in 261.71s (0:04:21)   exit 0   (dispatch_checks, dispatch_paths, journal_dispatch)
320 passed in 343.70s (0:05:43)   exit 0   (writers_model, token_tools)
```
Also `test_dispatch_line.py` and `test_dispatch_go.py`: `79 passed in 44.52s`.
`python -B forge/tools/ci.py --local --head HEAD` after the last commit: exit 0 (go, tlc and release-tree jobs `not run here`).

Red before (new tests on a clone with the base tools, `-k "card or a_second_prepare"`): `28 failed, 2 passed, 234 deselected`.

`git diff --numstat origin/main...HEAD`: test lines 101 added; code lines 150 added.

Complexity (`crap_ratchet.py --local --list`): write 18, prepared 19 (one argument added, no branch), card_fields 8, word_problems 9, done_problems 10, left_problems 4, task_card 9, extra_fields 4, vet_b18 7, vet_secret 4, journal main 8, form_problems 9, work_of 6, missing_work 10, card_problems 8, earlier_work 7, held_by_word 4.

## Claim, refuting check, unproven

Claim: where the list holds a live queued card no task is prepared without a card or a reason, and a builder's first accept of a carded task names what is left. Check: `dispatch.py new` with no `--work` in a scratch copy of this repository must exit 2 and write no line. Unproven: the whole test set (CI), Linux, the refusal text on the live list (not exercised), no row for the five-flag cap, the newline or the line-number refusal. Once merged, every `new` in the main checkout owes `--work`.

Callers outside owns that break: none among the files run. `forge/docs/roles.md` shows a `new` example with no `--work`; it still works in a project with no live card.

similar: `grep -rnE 'get\("event"\) == "prepare"|== "prepare"' forge/tools forge/hooks` -> collect, prepared_owns, blocker_lines, scan, judge (positive control: the new lines hit); each: differs, they read owns or role, none reads `work`.
similar: `grep -nE 'def text_(check|problems)' forge/tools/worklist.py` -> text_problems: reused.
similar: `grep -rnE '"held".*"done".*"dropped"|not_in_chat_language\(|get\("history"' forge/tools forge/hooks` -> STATES, not_in_chat_language (reused), hold_refused (last note, another question: differs), queue_key and is_queued (reused).

friction: `dispatch.py new`: before 1 call; after 1 call with `--work`, or 1 refusal and a second call without it. `journal.py --event accept` of a carded builder task: the same. Not measured on real sessions.

Needed beyond `given`: worklist.py, words.py, the spec's review, ROLES.md, TESTING.md, the live list (read only).
