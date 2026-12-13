# Re-review: L-438PKP fix round (builder t-10244PKP, commit 989040c6 on 7429d769)

critic t-10245PKP, 12.12.2026. Carried: the fix diff l438-fix.diff, review r0 (20261212-start-print-l438-review.md, F1-F9), the builder's report l438f-report.md, and forge/TESTING.md. Witness from the scratch clone /tmp/claude-0/s/677096537136/scratchpad/t-10245PKP-1/r on w/t-10244PKP.

## Verdict lines

- commit 989040c6: blocker -- one finding blocks the merge: N1, two stale docstrings. It needs a docstring-only fix round (two lines). Everything else is fixed. failure_class: capability. r0 named the "Cut order" paragraph by name, and the commit message says "docstrings ... fixed".
- per r0 finding: F1 fixed; F2 fixed; F3 fixed; F4 partly fixed (the module "Cut order" paragraph is not, see N1); F5 does not exist in r0 (r0 named an "F5" in its class-completeness line, but the text has no F5; that is r0's own slip), so the builder reading it as part of F4 is right; F6 fixed; F7 met (TESTING.md Layer-3 line `worklist.unclosed_cards` stands on the Lead branch, table kept); F8 fixed; F9 met.
- Lead ruling F9: met. The names are shown without `origin/` and only `refs/remotes/origin/*` refs count. Both lines are cut FIRST (render cut 0, and fit walks `range(-1, 5)`). Each cut form keeps its count and names a command (seam note 2).
- `worklist.py unclosed` (new subcommand): fit (in scope). The ruling and the fix DoD ask for "a command that prints the selection". No existing command printed it (r0 F3), so the door is needed. It is 10 lines and complexity 5, it reads the same `unclosed_cards` with the same `journal.load(root)` that compose reads, and it has a door row. Its sibling, the module usage docstring, is in N1.
- dispatch_line -> journal import: fit. `load_tools` loads journal lazily through the one helper `HIO.tool_module`, inside plan's try, so G1 holds. It adds no new failure mode: dispatch.py already imports journal at module level (dispatch.py:40 `import journal`), and HIO.journal writes through journal.py's CLI. So a broken journal.py already meant no line was written, and only the told text changes. The note format is unchanged (test_dispatch_line rows green). The TASK comment ("not imported") still holds, because that one stays module-level.
- complexity: fit. unclosed_cards is 19 against crap_limit 20 (budgets.json). That is within bounds, with nesting 2 and 21 lines, so it is not a finding. Headroom is 1. The next change there should take the node map out into a helper.
- one road: fit. There is one `node:` grammar, journal.py NODE_RE. The writer (dispatch_line) and the reader (worklist.unclosed_cards) both read it. The written id alphabet equals the read alphabet, so the round trip is exact.
- DUPLICATION AND CONSISTENCY: fit. I found no other node parser: I grepped forge/*.py outside tests for `compile(.*node` and `node:\s`. Positive control: the same grep shape for `reviewed:\s` finds dispatch_line.py:39. The cut forms follow the t-9651 form (count plus command), like cut_open, cut_work and nb_parts.
- CODE QUALITY: blocker -- N1. No function is over 60 lines or 3 nesting levels. Complexity: render 8, fit 8, merged_text 7, cards_text 5, listing 4, cmd_unclosed 5, plan 10, load_tools 1.
- tests: fit_with_fixes -- N2 (not blocking). Traced kills (no runner): the F6a mutant `s == "open"` is killed by the new pending row (journal.states gives `{'t-2': 'pending'}` for a dispatch followed by a return). Cut-group mutants: `cut >= 1` for mb/cc, or `range(5)` in fit, are killed by the asserts that the cut form is present and `OPENFULL` is present, and by the assert that the full cards line is in the start text. Dropping the main/HEAD exclusion gives 8 instead of 7 and is killed. The new rows each name the review finding as their `expected from:`. No duplicate rows. Each file builds its world once.
- VARIETY: fit. On an unknown, the git or tool line is the same text in the full and cut forms (`unknown -- <why>`). It is never a 0 and never a crash. A dispatch line with no task or a null note is skipped, as journal.states does.
- architecture: n/a -- the diff is forge-only, so no factory AR-n is touched. The commit carries `axis 1: covered` and `tier: builder`.
- factory node: n/a -- no factory/ path in the diff.
- ratchets: no CI run, because the branch is local and not pushed, so the PR's all-green is the judge. No budgets.json row is touched. mechanisms.json cost 742 = `grep -c . forge/hooks/session_start.py` 742.
- class completeness: I walked the twin parser and writer, the cut-form neighbours (cut_open, cut_work, nb_parts, worktrees), render/fit callers (session_start.py fit and bad-boot, test_hooks.py:1239-1268), the docstring siblings (module header (8c) and Cut order, render, fit, mb_parts, listing, dispatch_line header, worklist usage) and mechanisms.json. The leftovers are N1 and seam note 3.
- probe: none -- forge 2 has no mutation runner with `--root` (`ls forge/tools | grep -iE "mut|probe"` printed nothing; the same command for `trim` found trim.py). The mutants above are traced.

## New findings

N1 (blocks merge; capability). Stale docstrings in the same class as r0 F4.
- (a) forge/hooks/session_start.py, module docstring, the "Cut order" paragraph (about line 30) still says "Cut order: the open list is cut first, then the work list line ...". Since F9 the two L-438PKP lines go first. The (8c) paragraph of the same docstring now says "cut FIRST (render cut 0, before the open list)", so the header contradicts itself. Scenario: a builder who changes the cut order works from the header and puts a new piece ahead of "the open list ... first". r0 F4 named this paragraph.
- (b) forge/tools/worklist.py, the module usage docstring (lines 5-19), lists `list | view | line | check | reseal | ids`. It leaves out the new `unclosed` that the start text's cut form points readers to. Someone who looks the command up in the tool's own usage does not find it.

Fix: add "the merged-branches and cards lines first (counts kept)" ahead of "the open list" in (a), and add `| unclosed` (the cards to close or note) to the usage line in (b). Optional in the same round: the dispatch_line.py header says "an unloadable role table", and it could add "or node grammar".

N2 (not blocking; the builder's snag, confirmed). forge/tests/test_start_tools.py test_cards_line_and_cap: the cap row depends on the sizes of REFUSED (694 B) and WHERE (823 B). I measured that world: cut -1 gives 9576 bytes and cut 0 gives 8801 bytes against CAP 9500. The margin is 76 bytes. If either constant shrinks by 77 bytes or more, the row goes red with no defect behind it. The red is loud, never vacuous. Fix: size `boot` from a measured `sst.emitted(sst.render(dict(p, boot=""), -1))` so that the full text overflows CAP by a fixed amount, for example 200 B.

## Seam and class notes

1. render's cut numbering moved: -1 is now "none" and 0 cuts mb/cc. forge/tests/test_hooks.py:1252 (`render(dict(p, work=""), 0)`, comment "nothing cut") stays true, because its p has no mb/cc keys. The comment is now loose, but it is outside the owns and passes as is, so it is not a finding.
2. The merged cut form names `git branch -r --merged refs/remotes/origin/main`. On this repo that command prints 20 lines for the count 19: it also prints `origin/main`, and `origin/HEAD` where that ref exists. Its output is a superset by those refs, which a reader can see. I note it and do not count it as a finding.
3. A second remote's merged branches are no longer counted: names are scoped to `refs/remotes/origin/`. This closes r0's seam note.

## Spot-checks

- F1 "the NODE regex lives once": reproduced (grep above, with its control). The rows `node: L-1.`, `(node: L-1)` and `subnode: L-1` are in the unclosed table.
- F2: the row holds a dispatch with no task and one with `note: None`. The code guards `isinstance(..., str)` on both.
- F9 on the real main checkout (merged_text only, read-only): the full form is `merged branches on origin: 19 (last fetch): claude/land-0809-1796848820, ... and 14 more`, and the cut form is `merged branches on origin: 19 [cut: names; git branch -r --merged refs/remotes/origin/main]` (91 B, under the 120 B cut-line norm of t-9651).
- `worklist.py unclosed` in the clone prints the same 4 cards as the start line.
- Builder claim "docstrings fixed": not reproduced (N1).

## Trail

Read: CLAUDE.md, critic.md, c-l438f.prompt, b-l438f.prompt (owns include dispatch_line.py and journal.py), l438f-report.md, l438-fix.diff (whole), r0 review (whole), TESTING.md lines 33 and 38. In the clone: dispatch_line.py 1-60 and 105-200, _io.py tool_module and journal, session_start.py docstring 1-33 and compose 794-812, worklist.py 1-21 and 331-351, journal.py load/files/jdir, test_hooks.py 1225-1270.

```
$ git clone -q /home/user/Forge2-for-QAFactory r; git fetch -q ... w/t-10244PKP:w/t-10244PKP; git checkout -q w/t-10244PKP
989040c fix round of L-438PKP: one node: grammar, counts kept, lines cut first, ROWS_MAX
$ python -B -m pytest -q forge/tests/test_start_tools.py forge/tests/test_worklist.py forge/tests/test_dispatch_line.py
289 passed in 13.46s
$ echo '{"source":"resume"}' | python -B forge/hooks/session_start.py | grep -E 'merged branches|cards to close'
merged branches on origin: 0 (last fetch)
cards to close or note: 4: L-10 (last accept t-10132PKP 2026-12-11), L-219HOU (last accept t-10022JGZ 2026-12-10), L-415PKP (last accept t-10222PKP 2026-12-12), L-424PKP (last accept t-10201PKP 2026-12-12)
$ (same hook) | wc -c
9014
$ python -B forge/tools/worklist.py unclosed; echo rc=$?
L-10 (last accept t-10132PKP 2026-12-11) / L-219HOU ... / L-415PKP ... / L-424PKP ...   rc=0
$ FORGE_CI_LOCAL=1 python -B forge/tools/crap_ratchet.py --list | grep ...
unclosed_cards 19; cmd_unclosed 5; merged_text 7; cards_text 5; listing 4; mb_parts 1; render 8; fit 8; plan 10; load_tools 1   (crap_limit ceiling 20)
$ grep -c . forge/hooks/session_start.py
742
$ cap-row world: emitted(render(p, c)) for c in -1, 0, 1
-1 9576 | 0 8801 | 1 8848 ; REFUSED 694 WHERE 823 CAP 9500
$ journal.states([dispatch t-2 node: L-1, return t-2])
{'t-2': 'pending'}
$ grep -n "Cut order" forge/hooks/session_start.py
30: ... Cut order: the open list is cut first, then the work list line, ...
$ git diff --numstat 7429d769 989040c6
9 4 dispatch_line.py; 30 23 session_start.py; 1 1 mechanisms.json; 12 9 test_start_tools.py; 23 0 test_worklist.py; 3 0 journal.py; 15 6 worklist.py
$ git status --porcelain   (clone, after all runs)
(empty)
```

Nothing written outside this file and the scratch folder t-10245PKP-1.
