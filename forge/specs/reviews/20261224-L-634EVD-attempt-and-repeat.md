# t-10925EVD: review of 5a07fd2c (L-634EVD, and F1-F3 of t-10924EVD)

Reviewed: `git show 5a07fd2c` in /home/user/wt/L-634EVD, clean before and after.

## Verdict lines

- **whole commit: fit_with_fixes** -- nothing blocks; two small fixes for this round (G1, G2)
- A1 (attempt number): fit_with_fixes -- counts as specified on every edge; on an unreadable journal line the number is stored with no warning (G2)
- A2 (repeat hint): fit_with_fixes -- written, shown, exit 0 on every edge; it also fires when one launch is written twice, and then prescribes a false reject (G1)
- F1 (variable reader): fit -- the three missed forms are seen, growth is bounded
- F2 (row for the exit while loading): fit -- the row is there and green
- F3 (dead branch, docstring): fit -- both corrected
- tests: fit -- probe killed; rows come from the spec's edges; no duplicate row; the row for G1 is missing because the spec did not name the case
- one road: fit -- hook and hand call print the same line from `journal.py`; no language, project or host name added
- factory node: n/a -- nothing under `factory/`
- VARIETY: fit -- nothing is refused or handed to a person
- architecture: fit -- `journal.py` stays the one writer; the commit names no AR-n, and I found none broken
- DUPLICATION AND CONSISTENCY: none found: read `scan`, `states`, `open_rejects`, `dispatch.retry_lines`, `calibration.tries`. `reject_attempt` reuses `scan`. `repeat_line` has its own walk, justified: `scan` does not reset on `escalated` and does not skip a critic
- CODE QUALITY: none found: both new functions are short; the complexity figures are the Lead's
- rule text: fit -- both changed sentences of COORDINATOR.md match the code
- class completeness: axis 1 walked: `HIO.journal` has one `dispatch` caller, the hook; the hand call goes through the same `judge`

## Findings

**G1. Does not block; fix before merge. `forge/tools/journal.py::repeat_line`.**
Surface: which earlier line counts as another dispatch. The hint also fires when the hook has written the line and the Lead writes the same launch by hand.

Input: `role:builder handle:aa02` in the journal, then the same handle again. Output: "a returned attempt is not counted ... write its reject, re-prepare ...". Followed as written, this records a reject of work nobody returned, and A1 counts it toward the ceiling of four.

This is about half of the real cases. Replaying the journal, 54 dispatch lines beginning `role:` get the hint; 26 of them carry a handle the task already had. Of those 26, 24 came 3 to 14 s after the first line, the other two after 160 s and 764 s.

Fix: keep the handle of the open dispatch beside its role, and print nothing when the new line has the same handle. Tried in a scratch copy: 28 hints remain, none with a repeated handle, and the two DoD files pass (99). The price: a fix round sent to the same live agent with no reject gets no hint. Add one row: `[B]`, then a launch with B's handle, no hint.

The spec's wording allows the present behaviour, so this is a gap of the spec. The `origin` text in `forge/mechanisms.json` ("51 repeat dispatches of one role with no reject between") should say that about half were one launch written twice.

**G2. Does not block; fix before merge. `forge/tools/journal.py::judge`, the line `if bad and not held and a.event in ("prepare", "dispatch")`.**
Surface: an unreadable journal line. Input: a cut-off reject line of the task in another session's file, then a reject. Output: `"attempt": 1` and no warning, while a dispatch on the same journal prints `judged on an incomplete journal: unparsable line 1 in s0.jsonl`. The number may be too low and nothing says so. The mark rule for a second reject (`vet_reject`) reads the same journal and is silent too.

Fix: add `"reject"` to that tuple. Tried in the scratch copy: the line is printed, the reject is written, the DoD files pass.

## Answers

**1. Is the repair possible as written?** Yes for returned work. Walked on a clone with the real hook and tools:

| step | result |
|---|---|
| dispatch, return, re-prepare, dispatch | written, hint shown, exit 0 |
| reject | written, `attempt: 1` |
| `dispatch.py new --task` | accepted |
| the dispatch line again | written, no hint |

The re-prepare cannot be skipped: without it the dispatch is refused with "is closed: prepare it first". The hint gives the steps in the right order. From the second return on, the reject needs its mark, and `journal.py` says so itself.

For a dead worker the hint says what the line should carry, but not what to do now that it is written without it. Writing it again with `replaces:` works and prints no hint. No fix asked.

**2. Readers.** None breaks.
- Run on a journal holding the new field: `journal.py open`, `read` and `rejects`, `retro.py write`, `calibration.py journal`. All exit 0.
- By reading: `retry_lines` takes causes from `scan` and never sees the field. `archive.py` uses only the journal's lock.
- Merge driver: `.gitattributes` gives it only to `worklist.yaml` and `owner-words.yaml`, so journals are not touched.
- `seeded.py`: its `attempt` is a function of its own. I did not run it, nor `session_start.py`.
- The old rule text ("attempt: <n>", "counted by hand") is matched by no code. It stands only in old specs and exam sheets.

**3. F1 forms and growth.** They hold.
- All three forms of F1 (b) are True; on be4ca53f all three are False.
- Growth: k = 24 takes 0.00 s, k = 2000 takes 0.38 s, a chain of 1,999 variables 0.36 s, 20,000 uses of one variable 0.19 s.
- Known price, as announced: with `D="... new"; $D; D="... check"; $D f` the section is not told.
- One new miss from the cut at 500: a value with more than 500 characters before `dispatch.py new` is no longer seen. I know of no real command like that, and a later direct call still delivers. Long values with the script at the start are still seen, also when the cut falls inside a quote. No fix asked.

## Edges walked

| edge | result |
|---|---|
| tooling reject | no `attempt` field |
| reject after an escalated line | the count goes on (3) |
| reject after an accept | written, `attempt: 1`, "already closed by" shown |
| late reject on a closed task | written with its number and the same tail |
| critic between two builder dispatches | hint (test row; the probe breaks it) |
| critic dispatch; `replaces:`; first dispatch | no hint |
| return between | hint stays |
| hand call | same line on stdout, exit 0 |

## Claims checked

- "36 of 675 non-tooling rejects with no attempt token": reproduced, 36 of 675. Of the other 639, the typed number equals the counted one in 594 and differs in 45.
- "51 repeat dispatches": I get 54 with my reading of a repeat, 2 of them with `replaces:`. The last days are 19.12 (18) and 20.12 (1), so "none after 19.12" is off by one line in my reading. Half are duplicates, see G1.

## Trail

- `python -B -m pytest forge/tests/test_dispatch_line.py forge/tests/test_journal_dispatch.py -q -p no:cacheprovider` in /home/user/wt/L-634EVD -> `99 passed in 13.63s`
- `test_hooks.py -k form_` there -> `18 passed, 359 deselected in 3.10s`
- Probe: `mutate_once.py --root /home/user/wt/L-634EVD --target forge/tools/journal.py`, in `repeat_line` `!= "critic" else live` -> `!= "critic" else None`, test `test_a_repeat_dispatch_is_written_and_hinted`: row `prior1` (critic between) fails at its assertion, `1 failed, 9 passed`, `outcome: killed`. `git status --porcelain` prints nothing after it.
- Read: the diff; `journal.py` `load`, `states`, `scan`, `vet_*`, `judge`, `write`; `dispatch_line.py`; `retry_lines`, `runs_new`; `retro.py` counters; `calibration.py` `tries` to `rejects`.
- Scripts and clones: /tmp/claude-0/s/687701159048/scratchpad/t-10925EVD-1 (`replay.py`, `rep2.py`, `gap.py`, `walk.sh`, `f1.py`, `patch.py`, `patch2.py`; the tried fix is the diff in `fix`). No line was written to the real journal.
- Not checked: Windows, Codex, CI of 5a07fd2c (`gh run list --commit` printed nothing).
