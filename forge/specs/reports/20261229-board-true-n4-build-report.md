# Build report: board true by itself, N4 (t-11539ZSB)

Commit `ce0e19f2f` on `w/t-11539ZSB`, not pushed. N4: DONE, but no look in a real browser.

## dispatch check
1. Claims: hold (`read_now`'s shape, `writable` on the write, the digest schema). A card with no line has a doubt as its first entry.
2. Not clean; each settled by the simplest reading, for the Lead to overrule:
   - edge 9 against "a moved origin/main is seen": each load asks one `git for-each-ref`; no log, no show, no journal read.
   - edge 1 against section 5 and edge 2: the face shows the now line, else the first doubt, and one mark; the opened card shows all.
   - edge 4 "one main_unread line": one per live card, as `cardfacts` does when git fails, not one banner.
   - edge 7 "a launch elsewhere": the revision hashes every computed state (spec section 5), so a launch that moves ANOTHER card's state
     does refuse the click. One that moves no state does not.
   - silent: an answer holding `main_unread` is not kept (else it stays after the cause is gone); with no git each load judges again.
3. Outside owns: none. `forge/docs/roles.md` already names `--work`.
4. Mechanism: not printed; other: `.github/workflows/board-data.yml` (`ce0e19f2f`).

## What stands where
- `digest.py::computed`: `read_now`, with the stored states and `main_unread` when it fails; page and digest both call it.
- `serve.py`: `worded`, `local_time`, `marks`, `facts` (the kept answer); the revision hashes the states; a task carries `now`, `doubts`.
- `board.js::nowFace`: card, backlog row, tree leaf, question's card link; the opened card shows the lines above the note.
  The epic map shows no card.
- Workflow: `fetch-depth: 0`, no `paths`. Pages: `board.md`, `journal.md`.
- No new config key. New text keys: `now.*`. Not in the spec's table: `now.unconfirmed` («Не подтверждено»), `now.at_it`
  («Сейчас: кто-то работает, с {t}», a launch whose role the table lacks), `now.time` (date form per column).

## DoD (verbatim, `dod_exit=0`)
```
........................................................................ [ 55%]
.........ss...s..ss..........................s............               [100%]
124 passed, 6 skipped in 44.57s
```
`ci.py --local --head HEAD`: exit 0. Red before: 16 new rows failed on the old code. The page-script row (edge 2) was added after.

## Edges
1 `test_each_row_of_the_table` (ru); en asserted for the live builder only, other en texts read against the table.
2 `test_board_script`. 3 reading: `judge` gives a done or dropped card nothing, a held one its line. 4 `test_facts_that_fail...`.
5 existing worlds with no git, journal or cards; shallow: N3's row. 6 reading: `fill` returns the key.
7, 8, 9, 10, 11 `test_the_page_and_the_digest_follow_the_facts`. 12 `test_workflow_publishes_from_main_only`.

## Numbers
- Copy of the live list (777 cards) and journal: first load 2.23 s (over the 1 s bar), second 0.18 s, third 0.19 s; 0 `main_unread`.
- Over the dispatch's budget: about 100 code lines (50) and 73 test lines (35). Whole branch: test 272, code 551.
- Complexity (limit 20): `snapshot` 18, `facts` 6, `marks` 5, `worded` 4, `computed` 4, `digest_bytes` 4, `say` 2, `local_time` 2,
  `fill` 1. CRAP not judged here (coverage not importable); JS is not measured.

## Unproven
Layout in a browser; the workflow on Actions. The phone sees only journals that are committed to main.

similar: `grep -rn "astimezone|st_mtime_ns|lru_cache|read_now(|judge_all(" forge/tools forge/board forge/hooks` -> spend.py (day only:
differs); band.py, dispatch.py caches (per file or argument: differs); `read_now` callers dispatch, journal, worklist, session_start (each
words its own failure: differs, unchanged). Control: the same run finds the new lines in `serve.py`.
friction: n/a -- no tool a role calls
snag: `worklist.py::column_of` still calls itself the copy of `board.js::install`'s column -> board.js has none -> reword it (not my owns).
Read beyond given: the owned files, `journal.py` (load, task_card), `answers.py`, `roles.md`.
