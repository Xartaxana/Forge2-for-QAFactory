# Review: phase 1, the fix round after the other vendor's review (t-11371ZSB)

Reviewed: `git diff c333512e3 b80528ca8` over the paths of the dispatch, in `C:/QAFactory/forge2-wt/t-11370ZSB`. Spec: `forge/specs/20261228-forge-standalone-phase1-fix-round.md`.

phase 1 fix round: fit_with_fixes -- every item is built as its row says and no refusal became a pass; seven fixes, none blocks the merge, all are small enough for this round.

## Verdict lines

- A1: fit -- the cause carries the reader's own text and file for either file broken, own or both absent (four run, own broken by its row); an id in neither names both files.
- A2: fit -- one helper, `words.py::cause_door`, picks the door for all three callers; `done_fields` was added beside them and is right.
- A3: fit_with_fixes -- an id with two different records is refused now, but the refusal of `done_fields` does not say so (finding 2).
- B: fit -- folder, file, folder with a bracket, absent path and plain folder tried: each file once, none lost.
- C: fit -- the text is true of `look_problem`, which refuses while any target stands.
- D: fit -- the command is whole and filled; `journal busy` opens journal.py's line, so the cut at 200 characters keeps it.
- E: fit -- see edge 4.
- F: fit -- `none --` and `0 --` are clear; `none of the fixes hold`, `0 of them` and `none -- 2 blockers in part B` still count.
- G: fit_with_fixes -- the code is right; its row does not hold half of it (finding 1).
- H: fit -- `rule_cuts.py::run` is the only caller of this `changed`; journal.py has its own function of that name.
- I: fit -- run through the hook process, the marks reach stderr whole; the refusal `lacks an owner-word line` has the form in the door under it.
- J: fit -- run: `no branch main here` with its door, exit 1. Git's own error refused the same push before.
- K: fit_with_fixes -- the printed command renames the wrong branch from a feature branch (finding 3), and the linked-worktree door breaks on a path with a space (finding 4).
- rule texts: fit_with_fixes -- findings 5, 6 and 7; the other changed sentences hold.
- tests (Q5): fit_with_fixes -- finding 1; the builder's red-before line claims a failing row for every item, expected values cite the table, no duplicate row met; added lines 71 test against 74 code (`git diff --numstat origin/main...b80528ca8`, .py files and pre-push, fixtures none); with the fixes below 76 against 78, by hand count.
- spec fit and silent points (Q1, Q2): fit_with_fixes -- finding 2 is a point the table left silent.
- seams (Q3): fit -- additive and local; nothing reordered.
- class completeness (Q4): walked axis 1 over the callers of `resolve_id`, `id_cause`, `suffixed`, `door`, `changed`; the neighbours are findings 2 and 4 and the sibling list below.
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `resolve_id|id_cause|cause_door|suffixed(|files_of(|both_text` over forge/; each new constant has one home.
- CODE QUALITY (Q7): none found: no touched function is over 60 lines or 3 levels (longest `body` of dispatch_line.py, 31 lines).
- hygiene (Q8): fit -- the four files sampled are LF in the index and the tree, as before.
- ratchet raises (Q9): none -- no baseline or budget row in the diff.
- architecture and VARIETY (Q10): fit -- one reader of the registry pair stays; an unreadable registry refuses with its file named, never a silent default. No `factory/` path is touched.
- role judgment moved into code (Q11): none.
- one road (Q12): fit -- no language, project or case enters a shared mechanism; `main` as the trunk is the condition the Lead's mark states.

failure_class: none, no blocker. Findings 2 and 3 are of the spec (a silent edge; a command the table dictated).

## Findings

1. `forge/tests/test_band.py:173`, item G. Does not block; fix in this round. The row compares two modules that differ in path, time and size at once. With time and size taken out of the tag the row stays green (probe 1), so the case "the same module, edited, keeps buckets cut by its old code" is unguarded. Add after the last assert:
   ```python
       os.utime(two.__file__, ns=(1, 1))  # the same module, edited
       assert band.rates_tag(band.Prices(two, r, "", "")) != tags[1]
   ```

2. `forge/tools/worklist.py:1048` and `forge/tools/words.py:225`, item A3. Does not block; fix in this round. Input: D-1 stands in both files with different texts, a question is closed with `--answer D-1`. Before the round it was accepted. Now it prints `done on a question needs --answer W-<n> or D-<n> that resolves; ... record a decision by words.py add, then --answer D-<n>`. The person records a second decision and never learns that the id is double. The other readers of the cause name it, then send to "cite an id that stands in forge/owner-words.yaml", where it does stand. `words.py resolve D-1` already prints the right door. Fix, in `id_cause`:
   ```python
       if rid in in_both(halves):
           return "%s (python -B forge/tools/words.py resolve %s names the way out)" % (both_text(), rid)
   ```
   and in `done_fields`, after `got = ...`:
   ```python
           if got is None and why and why.startswith(words.both_text()):  # the id stands twice: one more record opens nothing
               raise Refuse("cannot resolve %s: %s" % (a.answer, why))
   ```
   `forge/tests/test_words.py:685` then reads `words.id_cause(root, "W-1").startswith(words.both_text())`.

3. `forge/tools/start_project.py:189`, item K. Does not block; fix in this round. Input: trunk `master`, the forge is added on the branch `add-forge`, the start is run there. The line says `if yours has another name: git branch -m main`. Run as printed, it renamed `add-forge` to `main` and left `master` standing: the forge then reads the feature branch as the trunk. Replace the command by `git branch -m <your trunk> main` (works on an unborn branch too: run, exit 0), and the text in `forge/tests/test_start_project.py:154` with it.

4. `forge/tools/journal.py:340`, all four callers. Does not block; fix in this round. Two cases:
   - The main checkout is `.../My Proj`: the door pasted as printed ends in `can't open file '...\My'`. The other vendor's finding asked for the quoting too; the mark kept only the arguments. Put the path in quotes: `run python -B \"%s/forge/tools/%s.py\" with the same arguments and no --root`. Three rows pin the text: `test_token_tools.py:1170` and `:1174`, `test_words.py:292`.
   - `start_project.py:110` alone: the forge was put on a branch in a linked worktree and main has no `forge/` yet. The door names a file that is not there. Append to that refusal `; the forge's files must stand there first`.

5. `.claude/agents/critic.md:40` (Q6). Does not block; fix in this round. "the positive control is a same-shape grep over the code under review". Under review is the diff; a second implementation stands outside it. Read as written, a critic greps five changed lines and reports `none found`: weaker than the old "over the product". Replace `the code under review` by `the repo's code` (6 bytes shorter); it holds with and without a product.

6. `.claude/agents/critic.md:57`. Does not block; fix in this round. "No remote: the Lead attaches the tail of `ci.py --local`." With no remote that run prints `base: none -- refs/remotes/origin/main does not resolve here`: raises and narrowings are not judged, and the tail reads green. `--base-fallback main` resolves the merge base there (run: `base: 42f57f0fa645... (merge-base with main)`). In that sentence replace `ci.py --local` by `ci.py --local --base-fallback main` (21 bytes longer), and in the same line drop ` (.github/workflows/ci.yml)` (27 bytes; the file is named again in the `gh workflow run` command). Findings 5 and 6 together: 12 bytes shorter. Still true after it: the `tests` row is not run under `--local`, so such a project has no whole-suite witness; that is for phase 2, N6, and the Lead's ruling.

7. `.claude/skills/session-handoff/SKILL.md:62`. Does not block; fix in this round. The page says a session closed without this check shows as `older sessions without session_end: <n>`. `session_start.py::neighbours` counts there only sessions silent for over 24 hours. Yesterday evening's session, the usual case, stands in `neighbours: <n> live in the last 24 h`, so the reader finds no quoted line and takes the close for clean. Replace `` `older sessions without session_end: <n>` `` by `` `neighbours: <n> live in the last 24 h` (a session with no session_end, last seen within a day) or `older sessions without session_end: <n>` (longer ago) ``.

## The edges

1. Newly refused: an answer or owner word whose id has two different records. Newly let through: `blocker: none --`; files under a folder named like a file; nothing at any push.
2. Callers of `id_cause` and `resolve_id` on a double id: `worklist.py::resolve_refusal`, `ratchets.py::resolve`, `pre-push::clearance_refusal` and `owner_ids_value` name both files; the first three add a door that does not fit, the fourth none. `done_fields` hides the cause. `field_problems` (`neither a live-kind word W-<n> nor pane`) and `carry.py::decider_findings` (`does not resolve`) say only that it fails; `words.py check` is red on the same id with the right door, so both can stay. Equal copies: `resolve_id` resolves, `id_cause` refuses, as the table asks.
3. Readers of `suffixed`: `size_ratchet.py::resolved` and `::figure`, `suppress_ratchet.py::patterns`. All pass through `files_of`. One effect outside this repository: the suppress baseline stores the patterns as `roots`, so a project whose row names a single `.py` file gets a basis drift once and re-bases. Here no `code` row ends in `.py` or `.go`.
4. Shipped card file: at home `shipped` is always false, nothing changes; outside it gives no evidence (row in `test_refs.py`). A tree with no data file skips the filter. No tree has the data file without its two keys: file and keys entered in one commit, 728acbb40.
5. The door at its four callers, run in a scratch project from a linked worktree: words, worklist and journal got past the worktree check in the main checkout; journal wrote its line; start_project refused there because the project had begun, which is right. Misses: finding 4.
6. Rule texts: `measure_root`, `first three stores`, `ROLES.md, if any`, the volume base in builder.md, the null adapter and TESTING item 8 hold here and in a project without remote, measure_root or adapter. Weaker: finding 5. Hollow with no remote: finding 6. Nothing else that stood is lost: "file:line, blocking or not" stands in the next line of critic.md, "first column" in the words "added lines".
7. Stale texts: the mechanisms row and COORDINATOR match `can_sweep`, `tree_state` and `remove_tree` (startup, main checkout, closed task, merged, never by force); TESTING item 8 matches `ci.py::fill`; the handoff page does not (finding 7).

Siblings met, not fixes of this round's rows, for the Lead to place in phase 2: `words.py::NO_RECORD_DOOR` and `ratchets.py::RESOLVE_DOOR` name only `forge/owner-words.yaml` and the first says `git merge origin/main`; COORDINATOR Parallel writers (3) cuts a branch "from pushed main"; critic.md's blind-spot line asks `base <sha8> is origin/main`. The capability map also left "`caps.json`, field `raised`: to check in the round"; checked: no code reads it (same-shape control `tokens_stop` hits).

## Spot-checks

- "1261 passed": not rerun; consistent with the green `suite` of pull request 361 at b80528ca8, whose `all-green` passes.
- "no other caller needs deletions" (H): `git grep "changed("` over forge/tools and forge/hooks; control: it lists journal.py's own `changed`.
- "every text that shows the line" (I): `git grep -E "owner-word: ?(<|«)|owner-word line"` over forge and .claude without specs, archive, tests and stores: only pre-push and remote.json's own value; control: the hit on `OWNER_LINE`.

probe 1: band.py, tag without time and size -> `test_stamp_follows_price_import` -> survived (finding 1).
probe 2: words.py, the two-records condition dropped -> `test_a_cut_promote_is_red_and_the_same_command_finishes_it` -> killed, AssertionError.
probe 3: worklist.py, the unreadable branch of `done_fields` off -> `test_absent_and_broken_inputs` -> killed, wrong message.
All by `forge/tools/mutate_once.py --root .` in the worktree; status empty before and after.

replacement texts: 1, 2, 3, 4, 5, 6, 7 re-read in place. 1 to 4 were applied to a scratch export and run: `test_words.py`, `test_start_project.py`, `test_band.py` 255 passed, `test_worklist.py` 322 passed, the door row of `test_token_tools.py` 1 passed; with the mutant of probe 1 the new assert fails. Inputs traced through fix 2: different copies, equal copies (still accepted), forge's file alone, one file broken, both absent: only the first changes its result. not re-read: none.

## Trail

- Read: the whole diff, the spec, the other vendor's review with its marks, the last section of the capability map, words.py 1-420 and 975-1100, and in the other files of the diff, size_ratchet.py, suppress_ratchet.py, carry.py, ci.py, `_io.py` and session_start.py the touched functions with their callers.
- Control: `python -B -m pytest -q -p no:cacheprovider forge/tests/test_words.py`: `183 passed in 12.55s`; before the probes also `test_band.py` `45 passed`, `test_irreversible.py` `24 passed`.
- CI: `gh pr checks 361`: all pass, head b80528ca8; rule_cuts `1 fragments, 0 ids gone, 1 covered`; the row `ties` printed no `boundary:` line.
- Not done: test_token_tools.py whole with fix 4; the pre-push rows of test_hooks.py with fix 2 only as part of a filtered run; no live lock contention for item D (its row feeds the cause by hand).
- Scratch: `scratchpad/t-11371ZSB-1`, mine.
