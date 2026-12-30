reviewed:25f89818
# Re-review t-11035JHC round 2: card C1, measure/tools/tree_tools.py (L-130)

Fix diff: `git diff dd906a64 25f89818 -- measure/tools/tree_tools.py forge/tests/test_tree_tools.py forge/mechanisms.json`, read against 20261225-tree-tools-review.md.

## Round-1 findings
- F1 server/discover: fixed. It answers `{}` (tree_tools.py:236), which E3 shows over a real pipe; the test asserts it.
- F2 byte cap on Grep and Glob: fixed. One `clip` (:60) serves all three tools. A 5 MB Grep in content mode with head_limit 0 now gives 100,042 bytes and a cut note. Rows sit at the cap and one past it for Read, Grep and Glob (the 800 names of exactly 100,000 bytes).
- F3 negative numbers: fixed, as an error result (choice 1). The error comes back at -1 for -A, -B, -C, head_limit, and `-A 1` with `-C -1`. At 0 the reply is right (E3).
- F4a file link to outside: fixed as a row. It is skipped on this machine. Its first real run is the PR's CI `tests` job on ubuntu-latest, and that is not verified (no PR, no remote branch). A weakness is R2.
- F4b root that is itself a link: fixed. The pipe row starts the server through a junction alias and asserts `events[0]["root"] == tree`. Round 1's abspath mutant now fails that assert and every relative call; I traced this by reading and did not rerun it, since the probe budget went to the new behaviour.
- F4c count caps: fixed. Rows at 2000/2001 (Read), 1000/1001 (Glob) and 250/251 (Grep).
- F5 Read cap and isolation: fixed. Every tool goes through the child (:209). The Read row with `cap=0.001` holds it (probe 3 killed). A 400 MB Read with limit 1 took 2.7 s in the child.
- F6 test shape: fixed. The world is module-scoped and there is one parametrised table. Test time is the new finding R1.
- F7 enum: fixed. `MODES` feeds the check and the schema, and the pipe row asserts the enum.
- F8 I7 named: fixed in the mechanisms row. The row's "247 nonblank lines" matches `grep -c .`.

## Builder's choices
- 1 negative numbers refused: fit. It is the Lead's decision, and it is the safe direction: no silent wrong answer, and the session goes on. It replaces my clamp text.
- 2 Read keeps `(cut: lines a-b of N shown)`: fit. Each note names the road to continue: Read has `offset`, and Grep and Glob have none, so a count is what they can say. The byte rule is still one rule.
- 3 a single row of exactly 100,000 bytes is reported as cut: fit. The rule counts each row's newline, so the row plus its line end is 100,001 bytes. E3 shows 99,999 not cut, and 100,000 and 100,001 cut. The note errs toward claiming a cut and never hides one.
- 4 `context(flags, head_limit)`: fit. It is 5 lines, and its docstring says it also refuses head_limit. It keeps the old `-A 0` with `-C 3` reading as 3, which was not changed in this round.
- 5 SEARCH_CAP renamed TOOL_CAP and `--search` renamed `--tool`: fit. A search for `SEARCH_CAP|--search\b|TOOL_CAP|--tool"` (case-insensitive, *.py/md/json) found no reader outside tree_tools.py besides an archive draft's unrelated `--search` and my round-1 review.
- 6 the file-link row skipped here: fit_with_fixes. The skip is narrow (OSError from `os.symlink` only) and will run on ubuntu CI. Its asserts are weak (R2).

## Verdict
fit_with_fixes -- no blocker; R1 and R2 are fixed in this round and do not block the merge.

R1 (fix in this round) forge/tests/test_tree_tools.py:42-47, :92 -- the file runs past forge/TESTING.md's 10 s for a new file. I measured 17 passed, 1 skipped in 11.15 s here; the builder measured 13-20 s. The cause is that each `use` now starts a child python (E3: 10 Reads over a pipe took 1.5 s with server start), across about 35 calls, plus a 2 s wait in the pathological row. Failure scenario: the file keeps being too slow for its budget, and every row added later pays the child start again. Fix: `use` takes `child=False`, and when that is false it calls `tree_tools.run_tool(root, name, args)` through `answer` by monkeypatching `tree_tools.call` (pytest `monkeypatch`, `lambda root, name, args, cap: tree_tools.run_tool(root, name, args)`). Only the cap row and the pipe row keep the child. Lower the pathological row's `cap=2` to `cap=1`. My estimate of the result is under 5 s, not verified.

R2 (fix in this round) forge/tests/test_tree_tools.py:86-87 -- `"leak.txt" not in <reply>` also passes when Grep or Glob returns an error text, so the row does not show that the tool worked. Failure scenario: a change makes Grep raise on links. The reply `error: ...` then passes the row, while Grep is broken for the tree. Fix: assert `use(tree, "Grep", pattern="needle")[0] == "in.txt"`; per the fixture's docstring, no test writes its own needle. For Glob, assert that `"in.txt"` is among the reply's lines and `"leak.txt"` is not.

## Spot-checks (E3, scratchpad/t-11035JHC-1/emp3.py, run_tool in process)
- Read: 2000 lines are not cut and 2001 are; a one-row file of 99,999 bytes is not cut, while 100,000 and 100,001 bytes give 100,050 with `the last one in part`; limit and offset at 0 and -1 fall back to the defaults.
- Glob: 1000 files give no note, 1001 give `(cut: 1000 of 1001 shown, 100000 bytes at most)`.
- Grep in content mode: the default and 250 give the 250-of-251 note; 251 and 0 give everything; 1 gives `cut: 1 of 251`; -1 gives the error; `head_limit=None` gives an int() error result (null is outside the schema, so an error is right).
- The pipe: `{"jsonrpc": "2.0", "id": 0, "result": {}}` for server/discover.

## Probe
- `git status --porcelain` was empty before probe 1 and after probe 3 (HEAD 25f89818).
- probe 1: clip `if size > MAX_BYTES:` changed to `> MAX_BYTES + 1`, test `test_byte_cap_at_and_beyond`. Control 1 passed, mutant 1 failed. outcome: killed.
- probe 2: context `< 0:` changed to `< -1:`, test `test_head_limit_and_context_at_zero_and_below`. Control passed; the mutant failed on an AssertionError (`'(cut: 0 of 1 shown, ...)' != 'error: head_limit...'`). outcome: killed.
- probe 3: `call` given `if name == "Read": return run_tool(...)`, test `test_pathological_pattern_ends_within_the_cap`. Control passed; the mutant failed at :94 (`'stopped after' in '1\tneedle inside'`). outcome: killed.

## Trail
- Read: the fix diff (tree_tools.py, test_tree_tools.py, mechanisms.json); commit 25f89818's message; forge/TESTING.md line on 10 s; a grep for renamed-name readers.
- `pytest forge/tests/test_tree_tools.py -q -p no:cacheprovider --durations=8` gave `17 passed, 1 skipped in 11.15s`. The slowest were count_caps 2.54 s, pathological 2.02 s, byte_cap 1.97 s, head_limit 1.09 s and pipe 0.92 s.
- `gh pr list --head w/t-11033JHC --state all` gave `[]`, and `git ls-remote origin w/t-11033JHC` printed nothing, so there is no CI run to read.
- `grep -c .`: tree_tools.py 247, test_tree_tools.py 169.
