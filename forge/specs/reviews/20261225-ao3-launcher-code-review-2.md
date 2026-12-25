# Re-review: the four fixes of the ao3 launcher (94aa39ee on 4ae0c7bc)

critic t-11038WZE, 25.12.2026. Scope: the fix diff against findings 1 to 4 of `20261225-ao3-launcher-code-review.md`.

verdict: fit -- all four fixes carry the verdict's text, no price moved, no fix remains

## Findings: none

1. runbook step 7: fixed -- the verdict's block word for word; the here-string, extracted as it stands, compiles. On a made-up arm folder it stops with `no transcript found`, or prints the quoted `curl` of a subagent transcript, also with a BOM in front. 56 lines. PowerShell itself was not run.
2. `card_values_why`, `env_why`: fixed -- `load_card` refuses `model` as `5`, `True`, `['a']`, `{'a': 1}`, `stand.script` as `5`, `['a']`, and `stand.root: 5` with "must be text"; `env` with the key `1`, `NO` or null, or the value `5` or null, with `env must be a non-empty map of NAME to text`. `prepare` on a `model: 5` card stops before any folder is made. `model: null` is refused before `.lower()`.
3. `price.read_rows`: fixed -- UTF-16 gives `ratchets.Refuse`, `not UTF-8 text`; `session_money` answers `unmeasured: rates refused (...)`. The same for big-endian, UTF-32, a Latin-1 byte in a comment and a bad byte in the last row. None gave a number.
4. docstring of `leaks`: fixed -- the verdict's sentence, text only.

## Verdict lines

logic beyond the four fixes: none -- each changed code line is the verdict's text; the rest is the four asked rows
Tests: fit -- the four rows fail on the old code and pass on the new; no duplicate
cards: fit -- 21 cards (19 free-path and D-4, two project) load to the same dict
prices: fit -- see Measured
seams: fit -- `env_why` also reads `launch.endpoints`; `test_seeded.py` 372 passed, as in the first review
one road: fit -- no project, language or case name enters the code
factory node: none -- no `factory/` file changes
otherwise: fit -- no new list or fork; tried: the wrong types and encodings above
VARIETY: fit -- a wrong type refuses before a clone; a broken rates file leaves the money unmeasured and stops no stage
Architecture: fit -- no record field changes; `session_money` already caught this `Refuse`
DUPLICATION AND CONSISTENCY: none found -- grepped `read_rows`, `except.*Refuse` over `measure/tools`; the check sits in the one shared reader
CODE QUALITY: fit -- complexity by my count: `card_values_why` 12, `leaks` 18 (builder: 14; unchanged by the diff), limit 20
class completeness: walked value type, null, YAML booleans, encodings; the builder's named siblings go to the next node by the Lead's ruling
Ratchets: not measured -- `gh run list --branch w/t-11036WZE` printed no run

## Measured

- First review's frozen transcripts, 26 files: 48.9920333 USD before and after. Today's, 28 files: 53.3496631 USD before and after. The full `session_money` answers are byte-equal.
- Other damage forms of the rates file: the same answers as before.

## Probe

`mutate_once.py` on my clone `mut`, three runs (the cap), tree clean after.
1. `except UnicodeDecodeError` -> `except KeyError`: `outcome: killed`.
2. `if v is not None and` -> `if v is None and`: control 28 passed, then rows fail on assertions. My filter cut the `outcome:` line; "killed" is read from the failures.
3. `type(n) is str and` dropped: `outcome: invalid` (`--old` did not match exactly once). The red run covers this place.

Red run, not a mutant: the new test files on the old code: `4 failed, 366 passed`, exactly the four new rows.

## Trail

Read: the header, the first review, the diff (before the runs), the functions around it in `arm.py` and `price.py`.

Run, in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-launch-3`: `loads.py`, `fz.py`, `rates.py`, `rates2.py`, `more.py`, `hsrun.py`, `yn.py`.
- DoD command in the worktree: `386 passed in 31.78s` (84 + 286 + 16; the old commit collects 382). The first review's 392 for this command does not fit; cause not found.
- `test_seeded.py`: `372 passed in 16.65s`; the worktree's `git status --porcelain` is empty.
