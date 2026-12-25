# Re-review: arm.py reads usage through usage_line, fix round 1

critic t-11035WZE, 25.12.2026. Reviewed: the fix diff `9217be41..d530f0ac` on `w/t-11025WZE`, against findings 1 and 2 of `20261225-arm-usage-reader-code-review.md`.

**Verdict: fit_with_fixes.** failure_class: spec (the first review's text did not name the two forms below; the builder did what it said). Blocking findings: 0. No price changes.

- Fix 1, session id: **fixed** as written. One sibling is left (finding A).
- Fix 2, changed `usage_line.py`: **fixed** as written. A reader that raises, or returns a wrong tuple of three, is left (finding B).
- Logic beyond the verdict: **none**. Both product changes are the asked ones, plus two test additions.

## Findings

Both: fix before merge, in this round; neither blocks, because no price is wrong and no paid run is lost.

A. **`measure/tools/arm.py:1627`, `answer`: a session id that is not text ends in a traceback.**
   - Measured with the test harness stub: the result line gives `["x"]`, `{"x": 1}` or `5`; `launch` and `recount` pass, then `answer` stops with `TypeError: expected str, bytes or os.PathLike object, not list` (dict, int). The harness is not started.
   - Exact text: `if not session_id or not isinstance(session_id, str):`. The refusal below it stays.
   - Test: one row, `answer` with a list id returns 2 and says `no session`.

B. **`measure/tools/arm.py:1472`, `line_call`: a `message_use` that raises, or returns three values of other types, is a traceback.** The builder's `otherwise` line is a fix of this round: it is the surface of finding 2 (a changed reader).
   - Measured: a renamed helper gives NameError; a new required argument, or `message_use = None`, gives TypeError; three values with usage None or in another order give AttributeError; a list as key or None as model gives TypeError.
   - Today's reader does not raise: 10,000 random JSON objects, no exception. So this needs a change of `usage_line.py`.
   - Exact behaviour: replace the call and the form check in `line_call` with `got = use_of(reader, doc)`, and put above it:

```python
def use_of(reader, doc):
    """message_use(doc) in the form line_call reads; a reader that raises or answers another form is a refusal that names it."""
    try:
        got = reader.message_use(doc)
    except Exception as e:  # any failure is the same refusal, as in by_path
        raise Refuse("forge/hooks/usage_line.py: message_use failed (%s: %s); door: make arm.py::use_of call it" % (type(e).__name__, e))
    if got is reader.BAD or got is reader.SKIP:
        return got
    if not (isinstance(got, tuple) and len(got) == 3 and isinstance(got[0], (str, tuple, type(None))) and isinstance(got[1], str) and isinstance(got[2], dict)):
        raise Refuse("forge/hooks/usage_line.py: message_use returned an unknown form; door: make arm.py::use_of read it")
    return got
```

   - Test: two more rows in `test_a_changed_usage_reader_is_refused_by_name`: a `message_use` that raises, and one returning `("key", "model", None)`.

A and B were tried together on a copy: every variant above refuses by name, `answer` returns 2, all prices stay the same, and the DoD files give 311 passed.

## Measured

| Case | 9217be41 | d530f0ac |
|---|---|---|
| `stage_session` id a list / an object | TypeError | `unmeasured: no transcript of session <list>` / `<dict>` |
| result line id a list / an object, `launch` and `recount` | not run | same text, `run.json` written |
| missing text id (`S1`) | not run | `unmeasured: no transcript of session S1` |
| no `message_use`, no `SKIP`, no `BAD` | traceback (first review; `SKIP` not run) | refused, file and name given |
| pair, dict, None, 4 values, `(use, why)` | traceback (first review) | refused, file named |
| file absent, syntax error | refused | refused, as before |

End to end, `recount` with a reader lacking `message_use` prints `refused: ...` and returns 2.

**Prices.** The rows of `money.py` (the note's and the extra ones): the outputs of both commits differ only in the two session rows; `not as wanted` 2 before, 0 now. Real transcripts, equal in total, per file and in token sums: the first review's frozen copy (17 files, 278 calls, 34.7828318 USD) and today's (23 files, 364 calls, 43.5334533 USD); `why` is None.

## Verdict lines

- Tests: fit_with_fixes -- the new rows kill all three mutants; A and B add three rows.
- Siblings: `session_totals` compares by equality only; `total_usage` and `run_row` pass the id on; `launch` and `recount` ran with list, dict and int ids. Only `answer` is left (A).
- One road: fit. Architecture: fit (AR-27 served). Factory node: not applicable.
- DUPLICATION AND CONSISTENCY: none found -- `shown` and `Refuse` are reused; read: the diff and `by_path`.
- CODE QUALITY: fit -- no long function, no dead branch.
- otherwise: fit_with_fixes -- tried int, list, dict and None ids (A); a raising reader and wrong member types (B).
- VARIETY: fit_with_fixes -- an unknown id voids one price; the tracebacks of A and B remain.
- Ratchets: not measured -- no CI run was read; the diff touches no ratchet file.
- class completeness: walked id type, missing names, return form, member types, raising, absent or broken file.

## Probe

`mutate_once.py --root <clone>`; every control run was green, and the clone was clean after.
1. `isinstance(s, str)` check dropped: `outcome: killed` (TypeError in the list row).
2. `message_use` dropped from the name check: `outcome: killed`.
3. `len(got) == 3` dropped: `outcome: killed`.

## Trail

Read: the header; the first review; the fix diff; arm.py `result_of` to `main`, `by_path`, `shown`, `harness_argv`; `usage_line.py`; the launch tests in `test_score.py`.

Scripts in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-n1-2` (`money.py`, `real.py`, `loader.py` are copies from the first review):
- `python -B money.py <old|new|fix>`; `python -B real.py <old|new|fix> <frozen> <out>`, compared with `cmp`.
- `python -B loader.py`, `loader2.py`, `loader2_fix.py`, `fuzz.py new`; `patch.py` (the trial of A and B).
- `e2e`: a clone with two scratch tests that print and do not assert.
- DoD in the worktree: `311 passed in 29.23s`; `git status --porcelain` empty.

Not checked: the builder's red-before run (three failures) and its complexity numbers.
