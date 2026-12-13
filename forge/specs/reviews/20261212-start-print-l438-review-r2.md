# Re-review r2 (tier): L-438PKP last wording round (commit 8810ca65 on 989040c6, w/t-10246PKP)

critic t-10247PKP, 13.12.2026. Carried: the diff l438-last.diff and review r1 (N1 a, b, N2). Witness from the scratch clone /tmp/claude-0/s/677096537136/scratchpad/t-10247PKP-1/r on w/t-10246PKP.

## Verdict lines

- commit 8810ca65: fit -- N1 a, N1 b and N2 are fixed. The diff holds three docstring lines and the one test only. No findings block.
- N1 (a) session_start.py "Cut order": fixed. The paragraph now reads "Cut order: the merged-branches and cards lines first (counts kept), then the open list, ...". That is r1's fix text word for word, and it agrees with (8c) "cut FIRST (render cut 0, before the open list ...)", with render's docstring ("0 the merged-branches and cards lines ... first") and with fit's docstring. The header no longer contradicts itself.
- N1 (b) worklist.py usage: fixed. The usage line is now `check [--base REF] | reseal --reason R | ids | unclosed (the cards to close or note)`. The command exists (worklist.py cmd_unclosed and its dispatch-table key "unclosed"), and the start text's cut form names it.
- N1 optional (dispatch_line.py header "or node grammar"): fit. The sentence claims no more than the body does: plan() catches a load_tools() failure, where load_tools returns load_roles() and journal's NODE_RE, and returns "role table or node grammar not loadable", None. So no line is written and a note is told.
- N2 tests (cap row): fixed. `boot` is now sized from a measured `emitted(render(p with boot "", -1))`, and the row asserts that the full form is exactly CAP + 200. The "-1" for the join newline is correct, because the join skips an empty boot and adds one `\n` when boot is non-empty. The assert pins this, so a wrong offset would go red. I measured it: base 2375, full 9700, cut 0 8925, cut 1 8972, CAP 9500. The cut-0 margin is now about 575 B whatever REFUSED and WHERE weigh. If they ever grow past CAP + 200 on their own, the count goes negative, boot becomes "", and the equality assert goes red loudly, never vacuously. Killing power is kept: with the mutant `cut >= 1` for mb/cc, cut 0 is 9700 > CAP, so fit takes cut 1 and OPENFULL is gone, and the row kills it. I traced this; no runner. The expected values come from card L-438PKP DoD (2), the 9500 cap and r1 N2. No new row and no duplicate.
- scope (docstrings and the one test only): fit. `git diff --numstat 989040c6 8810ca65` shows 1/1 in dispatch_line.py, 1/1 in session_start.py, 1/1 in worklist.py (each a docstring line) and 4/1 in test_start_tools.py (test_cards_line_and_cap). There is no code logic.
- DUPLICATION AND CONSISTENCY: none found. The diff adds no reader, writer or helper. I grepped `Cut order|cut first|cut FIRST` and `worklist.py unclosed|ids | unclosed` over forge/*.py and *.md outside tests: the hits are session_start.py:21, :30, :452, :467 and worklist.py:16, and all of them agree.
- CODE QUALITY: none found. The diff contains no function body.
- one road / VARIETY / architecture / factory node: n/a. These are forge-only wording and a test sizing change. No mechanism, no unknown-value path and no factory path is touched.
- hygiene: fit. Every touched file is LF, so no CRLF was lost (`git show 8810ca65 | grep -c $'\r'` prints 0). Cyrillic: 0 in the diff and 0 in the commit message (Python `[Ѐ-ӿ]`; positive control "Привет" gives 6). The commit carries `axis 1: covered` and `tier: builder`.
- class completeness: I walked the cut-order prose siblings (module (8c), Cut order, render, fit docstrings, cards_text docstring) and the usage siblings (worklist usage, the cut-form command text session_start.py:467). No leftovers.
- probe: none -- this is a wording round. The only behaviour change is the test's world sizing, its kill is traced above, and forge 2 has no mutation runner with `--root`.

## Work list (not another round)

None new. r1 seam note 1 stays as it was: the test_hooks.py:1252 comment "nothing cut" is loose but true, and it is outside these owns.

## Trail

Read: CLAUDE.md, critic.md, c-l438l.prompt, l438-last.diff, r1 review (whole). In the clone: session_start.py 1-35 (grep), 693-735; dispatch_line.py 25-34, 84-110; worklist.py 1-20; test_start_tools.py 355-372.

```
$ git clone -q /home/user/Forge2-for-QAFactory r; git fetch -q origin w/t-10246PKP:w/t-10246PKP; git checkout -q w/t-10246PKP; git log --oneline -3
8810ca6 L-438PKP last wording round: Cut order docstring, worklist usage unclosed, dispatch_line header, cap row sized from a measured render
989040c fix round of L-438PKP: one node: grammar, counts kept, lines cut first, ROWS_MAX
7429d76 session start prints merged origin branches and cards to close or note (L-438PKP, W-554PKP)
$ git diff --numstat 989040c6 8810ca65
1 1 forge/hooks/dispatch_line.py | 1 1 forge/hooks/session_start.py | 4 1 forge/tests/test_start_tools.py | 1 1 forge/tools/worklist.py
$ diff (git diff 989040c6 8810ca65, index lines dropped) vs l438-last.diff
SAME_DIFF
$ python -B -m pytest -q forge/tests/test_start_tools.py forge/tests/test_worklist.py forge/tests/test_dispatch_line.py
289 passed in 15.12s
$ cap-row world (boot sized as the test does)
base 2375 full 9700 cut0 8925 cut1 8972 CAP 9500
$ git status --porcelain   (clone, after all runs)
(empty)
```

Nothing written outside this file and the scratch folder t-10247PKP-1.
