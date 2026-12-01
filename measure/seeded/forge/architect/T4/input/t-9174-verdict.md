t-9174: fit_with_fixes -- no blocker
class completeness: none -- one date check in one command; the other commands of retro.py take no date
F1 (not blocking): forge/tests/test_token_tools.py -- add one test row after the `--since yesterday` assertion: `retro.py sum --since <tomorrow's date>` exits 2 and prints `refused: --since is in the future` (edge 3 has no test row).
F2 (not blocking): forge/tools/retro.py:7 -- the `sum --since <date>` line of the module docstring says "on or after YYYY-MM-DD" and does not say that a date after today is refused; add that clause.
trail:
- forge/tools/retro.py::cmd_sum as on the task branch, read; the future-date check at its top matches edge 3 and exits 2
- forge/tests/test_token_tools.py: the retro `sum` rows read; none covers a future date
- `python -B -m pytest forge/tests/test_token_tools.py -q -p no:cacheprovider` rerun: passes
