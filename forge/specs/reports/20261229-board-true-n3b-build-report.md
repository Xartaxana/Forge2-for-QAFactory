# Build report: the restated rules of a card's state (node N3b, t-11521ZSB)

Branch w/t-11521ZSB, commits 3394a8abe and 5ca9fd098 on 35118ed2e. Nothing pushed. No accept or reject written.

## Verdict: DONE; one result of the rules needs the Lead's eye (point 1 of "What the rules give")

| item | state | files |
|---|---|---|
| evidence, doubts and landing in one place each; state, line and held card ask one comparison (`weigh`) | DONE | forge/tools/cardfacts.py |
| gone: a word said again, a reject that empties the words, the floor of a `done:` line, the head against the first launch | DONE | forge/tools/cardfacts.py |
| `only_moved`, `MOVED` gone; `head` = the tip unless the cut point or in main | DONE | forge/tools/journal.py |
| the word owed again, the refusal names the reject or launch; cards a reject took back are printed | DONE | forge/tools/journal.py |
| one computed reading of the list for `word_problems` and `done_problems` (F7) | DONE | forge/tools/journal.py |
| paths asked at most 1,000 commits a call | DONE | forge/tools/cardfacts.py |
| tests | DONE | forge/tests/test_cardfacts.py, forge/tests/test_journal_dispatch.py |

## Verification

- DoD tests after the last edit: `140 passed, 398 deselected in 147.60s`, exit 0.
- `ci.py --local --head HEAD` on 5ca9fd098: exit 0. `crap` is "not judged here": no coverage on this machine.
- test_cardfacts and test_journal_dispatch whole, before the last small commit: 200 passed.
- Red before, on the old code: 21 rows of test_cardfacts, 6 of test_journal_dispatch.
- Guards, green on the old code too: `F3 alone`, `F6`, `critic rejected`, `bare`, `round 2 done, no head`, 1000 commits, `no reflog`, `reviewed`, `accepted`.
- The walk: 59,040 cases. Old code: 7,384 wrong `done`, 176 missed. New code: 0 and 0. The expected value comes from the row's own input; it never calls `task_landed`. It asserts both directions, not only "done only with".
- 14 mutants of cardfacts.py on a copy in temp. Two survived at first (a round is no doubt; the head is kept across a round). Rows `M5` and `round 2 done, no head` were added and both now go red.

## Live cards before and after

On a copy of the list and the journals (15,226 lines), git read from the main checkout: 71 live cards, **0 moved** in state or line between the old and the new code.
Script: `live.py` and `cmp.py` in the scratch folder. Cards whose computed state differs from the stored one, the same before and after:

| card | stored -> computed | fact |
|---|---|---|
| L-707ZSB | in_work -> done | t-11514ZSB accepted, in main at 94056eb92 |
| L-722SKE | open -> in_work (line `left`) | t-11513ZSB launched |

## The second landing test, measured again

Command: `python -B after_merge.py host` in the scratch folder. Builder tasks accepted after the merge of the pull request of their own branch: **6; found 2** with the reject asked, 3 with it not asked.
The 6 and the 3 of the spec are reproduced. Its 91 is not: I count 64 tasks with such a merge and an accept. The one lost is t-10805IMT (its commit is older than its last reject).
With merges typed by hand counted too (`any`): 8 of 110; found 2, and 4 with the reject not asked.

## dispatch check: clean

1. Claims. The code is on the branch: holds. `only_moved`, `MOVED` have no reader outside owns: holds (`git grep -niE`, control `cut_point` 4 lines; `MOVED` of test_worklist.py is another name). "6 of 91, 3 found": 6 and 3 hold, 91 not reproduced.
2. Fit. Edges settled without a question:
   - "a task of the card": the spec names both the tasks whose card it is and those that name it in `done`. I use that one list for the launch, live and landing rules too. So a card another task named stays in work after that task's reject, as F7 says.
   - two evidences in one second: the accept, which has to land, is asked.
   - a task whose role is unknown has work of its own to land: an unknown is no pass.
   - the row `accepted` had a first accept with no word. By the restated section 2 that owes a word, so the row's first accept now says it, and the old form is the row `old accept` (refused).
3. Outside owns: one stale number, below.
4. Mechanism: forge/tools/cardfacts.py (new) (MECHANISM, MECH), forge/tools/journal.py (MECHANISM, MECH). Other mechanism paths: none. Commits: cardfacts.py 3394a8abe; journal.py 3394a8abe, 5ca9fd098.

## What the rules give, no clause added

1. **A critic's accept that says `done`, then a reject of that critic's task: the card stays `done`** when the builder's work is in main. The text says that such a reject is nothing. It errs toward `done`, so the Lead may want to look. Run: builder accepted `left` 3 and landed, critic accepted `done` 5, critic rejected 6 -> done.
2. M1 to M6 and F1 to F6 come out as the plan review names them. M5 and the old M1 line are seen in old lines only: the accept is refused now.
3. A task that named a card, was rejected and is accepted again without naming it still has to land before that card is done.
4. A card held after its work landed and then opened has no line, as the plan review proposed to leave it.

## Deviations from the plan

- Code: the spec expected fewer lines. cardfacts.py went from 294 to 320 lines, journal.py grew by 8. Tests: 89 lines added, 12 removed (the spec said 45).
- Added to journal.py: `own_tip`, `taken_back`; `branch_in_main` takes the ref of main, so the head asks the one existing test.
- The page's doubts function is now `unconfirmed`: `doubts` names the doubts of the rules. No reader outside the module.

## Complexity (limit 20)

cardfacts: task_of 14, state_of 12, weigh 12, task_landed 11, unconfirmed 11, judge_all 10, bare_accepts 9, line_of 9, add_paths 8, collect 8, doubts 7, finished 7, live_line 7, take_accept 7, wanted 7, judge 6, evidence 5, word_on 4.
journal: write 18, card_fields 16, word_problems 15, done_problems 9, taken_back 8, own_tip 6, closed_state 4, branch_in_main 2.

## Size

`git diff --numstat origin/main...HEAD` over tools, hooks and tests, at 5ca9fd098: test lines 278, code lines 511. Tests not written: none.

similar: `git grep -nE 'is-ancestor|"--name-only"|\[i:i \+|critic", "scout' -- forge/tools forge/hooks forge/board` -> 25 lines (positive control: the changed lines themselves are among them); branch_in_main: reused; cut_point, pick_base: differ, another ref; landing.py, product_docs.py: differ, other ranges; trail.py ROLES: differs, whose Trail is read. For `rounds`, `rejects`: journal.py reads cardfacts.task_of, no second list; journal.open_rejects differs, it leaves tooling out.
friction: journal.py accept: before/after not measured in calls. New refusals: a bare accept after a reject or a new launch, and after an accept that said no word. New cost: a builder's accept without `--left` reads the computed list (0.6 to 0.9 s for 71 cards here); `--done` no longer loads the journal twice.
docs: none -- the page journal.md is changed on w/t-11539ZSB.
New config keys: none.

## Left unproven

- The full sets and coverage (CI). test_writers_model and test_dispatch_checks were not run here.
- By reading, not run: `list` reads main since the oldest live card and `set <id>` since that card's own creation day, so a head older than the card is found by the first and not by the second. It was so before this node; worklist.py is outside my owns.
- A branch of another task fast-forwarded under an empty task still gives a head (named by the spec, not built).

## Needed from integration

forge/mechanisms.json, row forge/tools/cardfacts.py, field `cost`: old `about 210 nonblank lines`, new `about 260 nonblank lines` (counted: 260).

Scratch: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11521ZSB-2. I stopped one test run of my own by its pid; nothing is left running.
