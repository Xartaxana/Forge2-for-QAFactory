# Build report: the state is computed (node N3, t-11521ZSB)

Branch w/t-11521ZSB, commits 27e004536 and 55aeb9b3c on 1c9c1fda0. Nothing pushed. No accept or reject written.

## Verdict: DONE, with the decisions below for the critic

| item | state | files |
|---|---|---|
| section 3: collect, mainline, judge; read_now; writable settles one record; column_of | DONE | forge/tools/cardfacts.py (new), forge/tools/worklist.py |
| section 4: unclosed_cards, G1, H1 gone; G2, H2, H3 stay | DONE | worklist.py, forge/hooks/session_start.py |
| section 5: doubts and lines as data in `now`, no page text | DONE | cardfacts.py |
| section 6: list, view, line, show, unclosed, set, owner-set, repeat, check, start hook, dispatch.py new | DONE | worklist.py, session_start.py, forge/tools/dispatch.py |
| section 7 edges | DONE | see edges below |
| mechanisms.json rows | NOT DONE (held by another task) | rows below |

## Verification

- DoD command: `486 passed, 2 skipped in 1064.24s`, exit 0. It was started on 27e004536.
- After it I moved the one-repository test from test_cardfacts.py to test_worklist.py and removed one `noqa` comment. Rerun of the moved test plus test_cardfacts: 24 passed.
- Readers: test_serve.py 59 passed; test_board_digest.py + test_dispatch_checks.py `-k "digest or work or column"` 7 passed (137 deselected).
- Red before: test_cardfacts.py failed with `No module named 'cardfacts'`. No mutation probe.
- `ci.py --local --head HEAD`, full run after the first commit: FAIL lint, FAIL size; all other rows ok or not run here; crap "not judged" (no coverage). Lint fixed in 55aeb9b3c. Second run: lint ok, suppress ok, size red only for the missing mechanisms row of cardfacts.py (its last rows were cut by my 170 s timeout; they were ok in the full run).

## Table: list --all before and after, copy of the live store and journal (origin/main = 1c9c1fda0)

780 lines each; one differs.

| card | before -> after | fact |
|---|---|---|
| L-722SKE | open -> in_work (line: live) | by the facts: t-11513ZSB launched, 2026-12-29T03:25:24Z; by 3ddd721b |

Lines on other cards (state unmoved): L-677CWD, L-687VTL, L-714CWD `named`; L-698CWD, L-705ZSB, L-734ZSB `live`; L-707ZSB `returned`.

Time: read_now 1.58 s on the clone (journal 0.27, git log of 5388 commits 0.7-0.9, show of 22 commits 0.3-0.4, judge 0.2). This is over the spec's 0.5 s estimate for one listing. `set` pays about the same for one card. Not measured: the start hook.

## dispatch check

1. Claims: `holds` for N1/N2 in main (journal.py::extra_fields writes done, left, head; live prepare lines carry work), owner-set landed (worklist.py::cmd_owner_set), size red for the missing row. The other branch's two functions were not checked, only left alone.
2. Fit: three conflicts that I resolved instead of returning them as questions (a deviation from the role rule):
   - "said = last state change" against "the history entry is dated by the fact": a card settled in_work by an accept would never become done. An entry written `by the facts:` lets its own second count again; a hand entry stays strict.
   - Edge 15 "at most two git calls" against the spec's `rev-parse --is-shallow-repository`: a listing makes rev-parse, log, and show when some commit needs paths. So up to three.
   - "an idle in_work is settled by the writer" against the holder rule of the writers model: it applies only to a card that is not stored in_work. A stored holder stands.
3. Outside owns: the lines below.
4. Mechanism line of the dispatch: not printed. Paths touched: forge/tools/cardfacts.py, worklist.py, dispatch.py, forge/hooks/session_start.py (27e004536; worklist.py also 55aeb9b3c).

## Decisions on points the spec left silent

- A `head` committed before the task's first launch is not a landing (edge 2: a branch with nothing committed has main's commit as head). Rows `old head` and `1`.
- A newer `left` beats an older `done:` line (edge 2). Row `left after line`.
- A question card is never done by facts (its done needs an answer). Row `question`.
- main_unread is put on every card judged when history cannot be read (edge 6).
- The start hook's neighbour rows print `takes ?` on a spent budget; the cards line says `not collected: start budget`.

## Where today's code differs from the spec

- H1's `names it:` was printed by owner-set too (show_naming); both calls are gone.
- words.py uses worklist.named_by (H2), so it stays; waits_text and naming are gone.
- section 6 `dispatch.py new ... by read_now`: the one call is in dispatch.py::work_of.

## Left unproven, and left as it was

- `worklist.py take` still judges the stored state: it can take a card that another session's live launch holds by facts. Not in section 6. Needs a decision.
- journal.py::closed_state and done_problems read the stored store: a card done by facts but not yet written still owes a word at accept.
- The page (serve.py, board.js, digest) is node N4. board.js still has the old column rule in its comment's sense until then; serve.py takes column_of, so a STORED in_work idea card now shows "in work".
- Shallow clone and `main` without origin/main: the judge rows cover `commits = None`; no test builds such a clone.

## Battery git-child

| case | answer |
|---|---|
| inherited GIT_DIR / GIT_WORK_TREE, subfolder cwd | journal.git_rc drops every GIT_*; `-C root` |
| external diff, colour | --name-only runs no diff tool; --no-color on log and show |
| diff.relative | --no-relative |
| GIT_LITERAL_PATHSPECS | dropped with GIT_*; no pathspec is passed |
| .gitmodules, diff.ignoreSubmodules | --ignore-submodules=none |
| log.showSignature, output encoding | --no-show-signature; --encoding=UTF-8 |

No test row for these: not applicable to the budget's table; the flags are unproven by test.

## Complexity (crap_ratchet --local --list; limit 20; coverage not measured here)

cardfacts: line_of 19, doubts 18, task_of 17, state_of 14, done_by 11, landing 9, add_paths 8, collect 8, task_landed 8, judge_all 7, mainline 7, wanted 7, judge 6, later_than_said 6, newest_word 6, touches 6, commit 3, texts 3, record_path 1, stamp 1.
worklist: left_behind 13, cmd_set.run 11, named_and_left 11, writable 8, cmd_owner_set.run 7, cmd_repeat.run 7, column_of 6, settle 6, cmd_unclosed 5, read_now 5, store_or_none 4, cmd_show 3, session_of 3, given_session 2.
session_start: neighbours 20 (as before), cards_text 7, compose 7, takes 5, read_list 3, nb_parts 2, mb_parts 1. dispatch: work_of 6.
line_of, doubts and task_of are close to the limit; with partial coverage CI's crap row could red them.

## Tests and size

Added lines: test 144 (74 + 65 + 5), code 364. Over the dispatch's "80" estimate, under the code lines. Removed with their behaviour: test_unclosed_cards, test_unclosed_command_prints_the_selection, the G1 rows.

similar: `git grep -nE "\"log\"|\"show\", |is-shallow" -- forge/tools forge/hooks` -> landing.py, calibration.py, product_docs.py, pre-push, cloud_start.sh, dispatch.py::landed, worklist.py::newest_naming/git_list; each differs: another range or question, none judges a card. Reused: journal.git_rc/git_text/states/task_card/ROLE_NOTE, dispatch.related and RECORDS, words.CLOSED.
friction: worklist.py: before/after not measured: no transcript of calls to compare.
docs: none -- the pages change with node N4.

## Needed from integration

forge/mechanisms.json, new row (required by the `size` row):

{"id": "forge/tools/cardfacts.py", "protects": "the board is true without a check: a card's state follows from the launches, the accepts and main, computed by one judge every reader shares", "origin": "W-933ZSB; 28.12.2026: a card with work launched still stood as an idea", "cost": "about 210 nonblank lines and 23 table rows; per listing one journal read and up to three git calls, 1.6 s measured with the journal", "pays": "no role types a state after a launch or a landing, and no sweep of the board", "detector": "calibration row K26 (forge/calibration.md), the ten open cards with the oldest last change", "skip": "no job of its own: it runs inside worklist.py, the start hook and dispatch.py new; its rows run under ci:tests"}

forge/mechanisms.json, row forge/tools/worklist.py, field protects:
- old: `; an open card that a closed record or a new owner's word or decision names is looked at in the same change (check --base, named_and_left)`
- new: `; an open card that a new owner's word or decision names is looked at in the same change (check --base, named_and_left)`

forge/TESTING.md:
- old: delete the line `` - `worklist.unclosed_cards`: the join of a dispatch's node, its accept, an open task of that node and the card's history dates; rows by those combinations. ``
- old: `` - `worklist.named_and_left`: one card by its state, the field that names an id, the id's borders, the named record's state on both sides, and what changed in the card; rows by those combinations. ``
- new: `` - `worklist.named_and_left`: one card by its computed state, the id's borders, and what changed in the card; rows by those combinations. ``
- add: `` - `cardfacts.judge`: one card by its stored state, its tasks' journal lines and the commits of main; rows by those combinations. ``

forge/rule-origins.md:
- old: delete `` - "`worklist.unclosed_cards`" (case: L-438PKP) ``
- add: `` - "`cardfacts.judge`" (case: W-933ZSB) `` (the Lead's call whether a general page may cite it)

forge/hooks/dispatch_line.py::load_tools docstring:
- old: `the writer here and the reader worklist.unclosed_cards), through the one import helper.`
- new: `the writer here; journal.py holds it), through the one import helper.`

forge/tools/journal.py, comment above NODE_RE:
- old: `# (HIO.tool_module) and worklist.unclosed_cards reads it with the same; \`\b\`, so \`subnode:\` is no field; the id ends at a dot or a paren`
- new: `# (HIO.tool_module); \`\b\`, so \`subnode:\` is no field; the id ends at a dot or a paren`

## Needed beyond the given files

journal.py (git_rc, load, ROLE_NOTE, extra_fields), words.py::named_by, the three test files of test_writers_model and start tools, budgets.json.

carry: skipped by the dispatch. No process of mine is left running. Scratch copies: C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11521ZSB-1.
snag: test_worklist + start tools + writers model take 14-18 min on this machine -> one DoD run is a third of a builder's wall cap -> split the DoD set or cut the slowest rows.
