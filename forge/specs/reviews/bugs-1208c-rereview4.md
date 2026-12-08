# Critic t-9585: re-review of t-9574 fix diff 2a20057..6093908 against verdict t-9583 (D1 N1 F1)

t-9574 fix diff: fit -- 0 blocking findings. D1 and N1 are fixed as prescribed, the F1 row is added as the Architect's ruling of 2026-12-08 asks, and the fix adds no logic beyond these.
D1: fit -- store_tools takes the script as `fw.positional(args[:e], takes=PY_TAKES)[:1]`, e the first PY_ENDS word or len(args); py_script is deleted (grep `py_script` over forge: 0 hits; control: the same grep finds `PY_ENDS` in retro.py). Outputs unchanged, measured: `python -B .../words.py check` -> ['words'], `python -- .../journal.py` -> ['journal'], `python -W ignore .../journal.py` -> ['journal'], `python -c x .../journal.py` -> [], `python -m p .../journal.py` -> [], `python -X dev -m x journal.py` -> [], bare `python` -> [], `timeout 60 python -B .../dispatch.py new` -> ['dispatch.py']. foreign_write.positional handles `--` by returning the rest, which matches the old walker (skip `--`, take the next word). foreign_write.py is untouched (no `ends` parameter, as prescribed)
N1: fit -- refusal_count uses `re.match(r"Exit code 2(\n|\Z)", text)`. Measured: `Exit code 2` -> 1, `Exit code 2\nx` -> 1, `Exit code 20\nx` -> 0, `Exit code 255` -> 0, `x\nExit code 2` -> 0 (as before: a prefix only). `Exit code 2\r\nx` -> 0 (old: 1). Host transcripts carry no `\r` after an exit code (grep below), so this has no impact. The docstring head (6093908) says the same as the body: exactly exit code 2, followed by a newline or the end
F1 row: fit -- row h `echo 'python forge/tools/journal.py'` with `refused: q`: store_tools -> [], so store_refusals books it nowhere (`elif tools:` is false). If it were booked on journal, `refuse (journal.py): 1` would become 2 and the assertion fails, so the row pins the quoted-mention edge. No unquoted-mention row was asked or added (ruled, W-253)
tests (Q5): fit -- rows e and f are red before the fix: the 6093908 test file run against the 2a20057 retro.py fails with `AssertionError ... 'words.py)' not in` at test_start_tools.py:271. Row g pins a bare `Exit code 2` (`refuse (dispatch.py): 1`) and row h pins the quoted mention (green before as well, as the edges say). Killing power, read by hand: reverting N1 kills e and f; dropping `[:e]` kills c (words.py would be booked); dropping the bare-exit-2 term kills g. The rows join the one world (retro_store_fixture) and the one run, and there is no duplicate row. Expected values come from t-9583 N1 and F1
duplication and consistency: fit -- the second walker is gone and positional is the one reader. Siblings searched as the dispatch asks. Exit-code prefix: `grep -rniE "exit code 2|startswith\(.Exit"` over forge *.py outside retro.py and test_start_tools finds only test_dispatch_paths `exits: ... Exit: 0 green` (a different text, not a reader). Control: the same grep reaches retro.py's lines. Python's script word: `grep -rnE 'python\\S|"python"|py_script'` over forge/tools and forge/hooks finds only retro.py:149 as a reader; the other hits are ratchet metadata keys or ratchets.py's shebang test, which are not readers of the script word. None found beyond retro.py
code quality: fit -- store_tools is 17 lines at depth 2, refusal_count is 2 lines. No dead branch, no unread result, no lying name. The inline `re.match` sits beside the module-level STORE_REFUSAL constant; that is style and masks no bug
class completeness: walked the D1 axis (python option forms -B, -W, -X, --, -c, -m, bare python, a wrapper head, a quoted mention) and the N1 axis (magnitude 20 and 255, bare, newline, CRLF ending, a non-prefix position). The neighbours are the other readers of the exit-code prefix and of the script word (none, see above)
probe: none -- no mutation runner with --root exists in forge 2 (tool: none yet). Red-before was run on a scratch archive instead, and killing power was traced by hand

## Findings
none.

## Seam and class notes
- The CRLF ending of `Exit code 2\r\n` now counts 0 where it counted 1 before. Host data shows no `\r` after any exit code, so this is not a finding. It is recorded here only as a walked axis.
- The store_tools and refusal_count signatures are unchanged. The test file was touched additively (4 rows, 1 assertion).

## Spot-checks
- Commit messages 8c7694b and 6093908 are ASCII. Both files are `ASCII text` (file(1)) and LF, as at the base.
- Host transcripts: `grep -rhoE 'Exit code [0-9]+(\\r|\\n|")'` -> `4 Exit code 1\n` only, and no `\r`. Control: the same grep without the ending finds `400 Exit code 2`, `67 Exit code 20` and `54 Exit code 255`.

## Trail
- `git diff 2a20057..6093908` (2 files, +16 -14). `git status --porcelain` was empty before the DoD run and after it.
- Read: retro.py PY_TAKES/PY_ENDS, STORE_REFUSAL, store_tools, refusal_count, refusal_owner, store_refusals; foreign_write.py positional; verdict t-9583; both commit messages.
- Control DoD in /home/user/wt/t-9574: `423 passed in 31.80s`.
- Red-before: scratchpad/t-9585-1/old = git archive 6093908 with the 2a20057 retro.py, `-k retro_reads_python` -> `1 failed, 1 passed` (AssertionError at :271).
- Behaviour probe: store_tools over 9 commands and refusal_count over 7 texts, all quoted above.
