# Build report: board conditions (card L-749ZSB), task t-11662ZSB

Commit `aaea7936e` on `w/t-11662ZSB` (worktree `C:/QAFactory/forge2-wt/t-11662ZSB`), not pushed.

## dispatch check

1. Claims.
   - `held_fields` is shared by `set`, `held`, `owner-set`, and `owner-set` sets `probe_who = "owner"`: holds.
   - Writers of a condition are "set, add, owner-set, take, the page": false for `add` and `take`. `add` has no `--probe-*` flag; `take` only writes `in_work`.
   - Readers of the now lines are "serve.py, worklist.py list and show, the digest": false. `cmd_list` reads the stored list, `cmd_show` drops the `nows` of `read_now`, and `digest.py` reads them only for `main_unread`. `serve.py` is the only reader that prints a line.
   - No reader outside owns and given has to change: holds.
2. Fit: conflict. Spec B says "The page and `worklist.py` print it where the other lines go", but `worklist.py` prints no lines anywhere. QUESTION for the Lead: should `show` (or `list`) start to print the lines, or is the sentence dropped from the spec? This part is not implemented. The non-goal keeps the words of `list`.
   - Silent edge, outcomes the same: a milestone's `L-` id counts as a card of the list.
3. Outside owns: none.
4. Mechanism paths: `forge/tools/worklist.py`, `forge/tools/cardfacts.py` (both in the dispatch's `mechanism:` line), commit `aaea7936e`. No other.

## Items

- A, lead's condition names a card: DONE. `forge/tools/worklist.py::condition_problems`, called by `set_checks` only. `held_fields` is unchanged, so the store is not read again and `owner-set` is not judged.
- B, `waits_for` on the page: DONE. `forge/tools/cardfacts.py::waits_for`, `forge/board/serve.py::worded`, `texts.json`.
- B, printed by `worklist.py`: NOT DONE (the question above).
- C, column name and idea mark: DONE. `serve.py::card` (`task["idea"]`), `board.js::card`, `texts.json`. `board.css` is not changed: the mark uses the existing `tag` class.
- Page `forge/docs/board.md`: DONE.
- Screenshots: the Lead's. The mark has not been looked at in a browser.

## Effect, check, unproven

- Effect: a `set` with `--probe-who lead` whose words name no other open card exits 2 and writes nothing. An open card for the Architect or the owner with no condition and no other line says whom it waits for.
- Least refuting check: the two test commands below.
- Unproven: how the mark and line look; a card named wrongly (the spec's "Not done").

## Verification (after the last edit)

- `pytest forge/tests/test_cardfacts.py forge/tests/test_serve.py`: `129 passed in 156.88s`.
- `pytest forge/tests/test_worklist.py`: `350 passed in 1963.31s`.
- `product_docs.py blocks`: `6 compared, 0 different`.
- `ci.py --local --head HEAD`: `exit 0`, no FAIL row. `crap` is not judged here (coverage not importable); the rows with `local: false` were not run.
- Red before the code: 2 `test_judge` rows and the serve test failed, and 9 worklist cases failed. The serve test was then folded into `test_snapshot_from_store` to fit the budget; its final two asserts were not run red on their own.

## Test budget (whole branch from main)

- Raw `git diff --numstat`: tests 59 added, code 42 in `tools` and `hooks`, plus 5 in `forge/board`. Raw, tests are over.
- Without lines reworded in place (estimate: per hunk, added minus removed): tests 24, code 25 in `tools` and `hooks`, plus 3 in `board`. I judged by this count.
- `tests not written: a serve row for the Architect's words -- over budget`. `test_judge` checks `who`, and the texts test checks that the key exists. No test draws the mark in `board.js`.
- Old rows that set a lead's condition with no id now name a card. The held record of `test_take_leaves_out` now uses `ci:tests`.

## Complexity (`crap_ratchet.py --local --list`, limit 20)

`condition_problems` 16, `set_checks` 15, `cardfacts.judge` 7, `waits_for` 5, `serve.worded` 5, `serve.card` 10.

## Lines

- `similar: grep ID_RE.findall|finditer in tools, board, hooks -> cardfacts.commit, cardfacts.waits_closed, the new one; each: reused (ID_RE), differs: they read after the write. grep get("for") -> worklist and digest counters/filters; differs: none words a line.`
- `friction: worklist.py set: a lead's condition with no open card was 1 call, taken; now 1 refusal (exit 2, the door names three ways) and a second call.`
- `carry: skipped -- no carried mechanism is built`
- `snag: test_worklist.py took 1963 s here beside another run -> a builder's one verification run nearly fills the wall cap -> split the file or let the DoD name a -k selection.`

## Read beyond given

`forge/board/digest.py`, `forge/TESTING.md`, the three test files, `forge/tools/crap_ratchet.py` (head).

No process of mine is left running. No new config key.
