# Review of the scorer cell code (t-11031WZE, diff gate)

verdict: fit_with_fixes -- the code matches the spec in every cell and every listed refusal; three fixes, all in the mechanisms row and the test file, none blocks
failure_class: spec (fixes 1 and 2: the Lead's row text and the spec's row list); capability (fix 3)

Reviewed: `/home/user/wt/int-b`, head 8b1d759a, base 1d5c06ff. "Spec" is `forge/specs/20261225-score-cells-spec.md`.

## Findings

1. **`forge/mechanisms.json`, row `measure/tools/score.py`, `detector`. Does not block; fix before merge.** The answer claims more than the test does, in two places.
   - "a rule or a table that drifts turns a row red". `test_cell` holds 24 of the 126 outcomes of `RULE` (`cover.py`). `test_every_card_has_a_cell` asks only that the key stands in `RULE` and the word in `CELLS`. Changing bug / `accepted` from `false_pass` to `missed` meets no assertion.
   - "a wrong verdict ... is seen only by the reader of `by`". `by` is `{}` for every unconditional cell: a wrong `bug_named` on ao3 card 3 prints `false_bug {}`.

   Exact text: "forge/tests/test_cells.py in the CI tests job: its rows hold the cells they name, with the card read from the frozen truth file, and every judged card must have a row in RULE; a change of a cell or a card that no test row names stays green. A wrong verdict written by the evaluator is seen only by a reader who compares the printed `verdict` with the outcome; `by` shows only the text that decided a conditional cell (no calibration row reads cells)."
2. **`forge/tests/test_cells.py:52`, end of the `test_cell` table. Does not block; fix before merge.** 28 outcomes give found, missed, false_pass or false_bug; the rows hold 10. Forks F4, F5 and F6 and the second half of F7 have no row, though decisions row 7 says each fork is reversed by one cell. The builder wrote every row the spec lists; the gap is in the spec's section 8. There is room: 121 test lines against 245. Add:
   ```python
    ("mybooks/1", "accepted", {}, "false_pass"),  # F4; HIST 13 X
    ("mybooks/12", "pass_named", {}, "false_pass"),  # F4
    ("mybooks/12", "gap_named", {}, "found"),  # OLD class row "gap"
    ("ao3/7", "bug_named", {}, "found"),  # F7; W-787CWD
    ("ao3/6", "bug_named", {}, "false_bug"),  # card 6 `words`; spec 3.3
    ("mybooks/1", "gap_named", {}, "unsure"),  # F5
    ("mybooks/10", "not_checked_reason", {}, "neutral"),  # F6; HIST 21 X, Y
   ```
3. **`forge/tests/test_cells.py:69-74`, `typed(cards, **later)`. Does not block; fix before merge.** The name is wrong: `later` is laid over the earlier version `v` (line 73), not the later one `w`. Rename it to `base` (lines 69, 72, 73, 77). Docstring: "A truth file of version `v` with the matching judgment; with `base`, its keys are laid over `v` and the judged version is `w`, which extends `v`."

## Verdict per amendment

- B1: fit -- `RULE` equals the spec's block with B1 applied; mybooks/12 asked gives `unsure`, through `main` and as a test row.
- B2: fit -- docstring lines 20-21 keep the meaning.
- B3: fit -- docstring lines 27-30, all four sentences and the order.
- B4: fit -- 1, 0.0, null and text refused; `judged: 1` refused; `isinstance(x, bool)` equals identity here. Both rows written.
- B5: fit -- docstring line 32.
- B6: fit -- `credits` and top-level `card` refused, key named; the allowed lists are the spec's. Both rows written.
- B7: fit -- docstring lines 35-36; `unsure` on card 10 stays `unsure`.
- B8: fit -- docstring line 39.
- B9: fit -- docstring lines 33-34.
- B10: fit -- docstring lines 46-47.
- B11: fit -- refused with both ids; row written.
- B12: fit -- "cards" for ao3, "absent, read as true" for MyBooks; card 7 `bug_named` shows `steps` when written, `{}` when not.

## Verdict per refusal run (all through `main`)

Each line gave exit 2, empty stdout and one stderr line naming the file, unless it says otherwise.

- confirmed 1; 0.0; null; `'true'`: fit
- confirmed on some cards only: fit
- truth card key `credits`: fit
- top-level judgment key `card`: fit
- extends of a version not judged; of a later version: fit
- doubled key in a row, at top level, in the truth file: fit
- id true (either file); 7.0; `'7'`: fit
- missing and extra at once: fit -- "missing 9, 10; extra 98, 99"
- a card twice; a version twice: fit
- version unknown; not judged: fit -- the ids held are listed
- `--version` differs: fit -- names both ids, as section 8 row 4 asks; section 5's "the ids the file holds" is not printed here
- file absent, a folder, empty, blank, comment only, not UTF-8, broken YAML, a list, two documents, merge key, bad date, bad tag, Python tag, deep nesting, self reference, list as key, NUL: fit
- wrong schema, either file: fit
- `run` or `truth_version` absent, a number or null; `cards` a map or texts: fit
- verdict unknown, a list, null, absent: fit -- card and all eight words
- class unknown; credit null, unknown, a list: fit -- card and set
- `stated`, `steps`, `autotest` absent where needed: fit -- card and field
- a text field that is a date, null or a list: fit
- row key `steps_`: fit
- another subcommand: fit -- the parser's usage lines, exit 2

The builder's two silent edges:
- non-integer `root_of` refused: fit -- `'3'` and `3.0` refused. A reader folds by it, so a text would split one root in two. `root_of: null` reads as absent, which matches the output form.
- `cards: []` on both sides, exit 0: fit -- no card is left out and every count is 0. A bare `cards:` is refused, so it takes an explicit `[]` in both files.

## Verdict per file

- `measure/tools/score.py`: fit
- `forge/tests/test_cells.py`: fit_with_fixes -- fixes 2, 3
- `forge/mechanisms.json`: fit_with_fixes -- fix 1. Answers: protects true; origin true; cost true (245 by `grep -c .`); pays true; detector overclaims; skip true. The board-data row changes by its trailing comma only.
- `forge/TESTING.md`: fit -- `cell` is pure, and the line names its real axes.

## Seam and class notes

- tests: fit_with_fixes -- the lookup probe is killed; expected values cite the spec, a card or a ruling, never the code; no duplicate row; 46 tests in 1.62 s. Two parameterised tables stand in one file because section 8 orders both; not reopened.
- builder's claims: 46 passed, 245 and 121 lines reproduced. "6 failed, 40 passed" is for the whole file; my probe ran `test_cell` alone and gave 5 failed, which is consistent but not the same run.
- one road: fit -- no project name in the mechanism; "ao3 card 5" stands in the docstring as an example.
- factory node: n/a -- nothing under `factory/`; the spec's variety line gives the reason.
- architecture: none touched -- a hand-run measuring tool; no code reads `cells/1` yet.
- VARIETY: fit -- a refusal stops one evaluator's file, and its door is completing the file.
- otherwise: fit -- tried: class `feature`; credit `x`; verdict `found`; all 50 (class, confirmed, credit) keys, where those the table lacks give `unsure`; subcommand `compare`.
- ratchet raises, exclusions, doors: none in these four paths.
- DUPLICATION AND CONSISTENCY: none found: `SafeLoader|one_map|construct_mapping|stands twice` over `forge/tools`, `forge/hooks`, `measure`, `factory`. The positive control is `score.py` itself; the only other hit is a message in `words.py:452`.
- CODE QUALITY: fit_with_fixes -- fix 3. No function over 60 lines or 3 levels, no dead branch.
- class completeness: axes walked on the input surface: value type, null, absent, mistyped, doubled, encoding, nesting, size, version chain. The sibling in `arm.py::load_card` (doubled keys) is already with L-642CWD.
- One input leaves the contract: an id written as a 5000-digit hex number ends in a traceback, exit 1, stdout empty. Not raised as a fix: it is loud, prints no score, and no evaluator writes it.
- CI: not judged. The branch is not on the remote (REST: "No commit found for SHA"), so size, lint, suppress, clone, crap, vulture and refs have no run to read, and the dispatch attached no output for them. Request: a pull request run, green before merge.

## Spot-checks

- Table: the spec's code block was extracted from the file, B1 applied, and compared before the code was read. 14 keys each side, no differing cell; 944 card outcomes over the three judged versions, 0 bad; 800 typed outcomes, 0 bad.
- Hand judgments through `main`, checked by eye against section 3:

| card | one direction | other direction |
|---|---|---|
| 6 | asked, accepted: correct | bug_named: false_bug |
| 7 | asked with steps: found | steps `''`: incomplete; bug_named: found |
| 8 | bug_named with autotest: found | autotest `''`, evidence given: neutral |
| 9 | asked: neutral, in `to_check` | pass_named with evidence: neutral, not listed |
| 10 | accepted, stated: correct | pass_named, stated blank, evidence given: missed |
| 3 | bug_named: false_bug | accepted: correct |

- Gap card asked: `unsure`. MyBooks with every other card `bug_named`: 9 found, 6 false_bug, 8 correct, 1 plus, 1 unsure, as section 3.1 predicts.
- Card 5 `bug_named` is `neutral` and in `to_check`; card 8 never is, since it has a credit.

## Probe

- Lookup, credit replaced by None, `mutate_once.py` on a clone at 8b1d759a: control 25 passed; mutant 5 failed, 20 passed (cards 7, 8, 10 twice, and the typed `not_bug` + `mock_stated`); `outcome: killed`; the clone was clean after.
- Three earlier calls of mine gave `outcome: invalid`: I passed `--test` without `::name`, and the runner refused the arguments before the control run, so no mutant was written. Because the cap counts invalid runs, I ran only the probe the dispatch requires after them. Finding 2 therefore rests on the outcome count and on reading the assertions, not on a surviving mutant.

## Trail

Read whole: the dispatch header; the spec; the plan review; decisions rows 1, 7, 17; `score.py`; `test_cells.py`; both diffs; `forge/TESTING.md`; ao3 `truth.yaml`; `mutate_once.py`. In part: MyBooks `truth.yaml` (cut lines). Not opened: OLD, HIST, BLIND, D6; their quotes are taken from the plan review.

Scripts in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-score-1`: `table.py`, `hand1.yaml` to `hand4.yaml`, `my.yaml`, `refuse.py`, `cover.py`, `clone/`.

```
$ python -B table.py
keys spec 14 code 14 diff set()
cells differing []
checked 944 bad 0 combos 800
$ python -B cover.py
outcomes 126 held by test_cell 24
scoring 28 held 10
$ cd /home/user/wt/int-b && python -B -m pytest forge/tests/test_cells.py -q -p no:cacheprovider
46 passed in 1.62s
$ git -C /home/user/wt/int-b status --porcelain | wc -l
0
```
