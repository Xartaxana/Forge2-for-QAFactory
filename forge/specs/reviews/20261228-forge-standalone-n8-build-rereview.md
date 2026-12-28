# Re-review of the N8 fix round (L-705ZSB, t-11349ZSB)

critic, on 08ae969b6 against 02af0d481. Runs were made in clones under `scratchpad/t-11349ZSB-1`.

N8 fix round: fit_with_fixes -- findings 1 to 3 stand word for word, nothing beside them; two small fixes, neither blocks
failure_class: none (no blocker)

- 1: fixed: `forge/mechanisms.json`, row `forge/tools/memory.py`; L-98 and L-76 hold the two folders.
- 2: fixed: `forge/tools/project.py` (`_misshapen`, `_join`, a docstring), two rows in `test_project.py`.
- 3: fixed: `forge/tools/refs.py` 39, 42, 43; `size_ratchet.py` 177; `test_budgets.py`.
- 4: no code owed.

## Findings (fix before the merge, neither blocks)

**A. Two refusals still name the general half alone (axis 1; the first review missed them).** `forge/tools/rule_cuts.py:261` prints "W-188 is listed in forge/rule-cuts.json not_confirming". That list is empty; W-188 stands in the twin. New text:

> "cannot confirm: %s is listed in not_confirming of %s or its twin in forge/project; cite the owner's word on this cut"

`forge/tools/carry.py:229`: "(not in the files of %s; door:" becomes "(not in the files of %s or its twin in forge/project; door:". Expected texts follow in `test_rule_cuts.py` 112, 265 and `test_carry.py` 236.

**B. No row checks that every key field is asked for (`test_project.py`, after the `path_scan` row).** With `all` changed to `any` in `_misshapen` the table stays green, and an `allow` row with no token is again refused under the general file's name. New row:

```python
    (R, {"allow": []}, {"allow": [{"file": "f"}]}, "forge/project/refs.json: allow: row 1 must be an object with the text file and token"),
```

replacement texts: A, B re-read; not re-read: none. Both run in a clone: `test_carry`, `test_rule_cuts`, `test_project` 372 passed; row B is red on the old `project.py`.

## The Lead's proposal on the general half

Agreed: leave it. One case is silent: a bad general `line_ok` row after rows that already cover every line citation is never read (`refs: green`, exit 0; shown with `7` and `{}`). It hides nothing: the row allows nothing, and the first uncovered citation ends in the traceback.

| General half, bad row last | What the reader sees |
| --- | --- |
| `refs`, with a twin, or without one and with a card | `allow` exit 2, named; the other eight lists traceback, exit 1 |
| `refs`, no twin, no card or record | `allow` exit 2; the rest exit 0, "no cards yet: not judged" |
| `ci-jobs`, `mechanisms`, `rule-cuts` | exit 2, named |
| `carriers` | "malformed", exit 0, by design |

## Edges

- **`_misshapen`:** the six real tables join. 15 parts by six shapes: all refused by the twin's name, except a text in a list of texts and the values of `budgets`.
- **Callers:** `ci.py`, `ratchets.py`, `snapshot.py` all catch `Broken`; only tests call without a catch.
- **Door texts, project with no twin:** true. A new `forge/project/refs.json` with one `allow` row silenced its finding.

## Verdict lines

- Q1, Q2, Q3, Q7, Q8 (LF), Q10 with VARIETY, Q11, Q12, factory node: fit. Q9: no raise.
- Q4: fit_with_fixes -- A. class completeness: axis 1 walked over texts naming the six files, by name and by constant.
- Q5: fit_with_fixes -- B. Both new rows are red on the old code ("DID NOT RAISE Broken").
- Q6: none found: `_row` in the same file refuses extra fields, so it cannot serve.
- otherwise: fit -- tried: no twin, a bad row in either half, an object part.

## Probes and trail

probe: control green (21 passed), `mutate_once.py`, clone `O`: `all` to `any` survived (B); the general half judged instead of the twin killed; the text branch narrowed killed.

- `test_project`, `test_budgets`, `test_refs`: 245 passed, 1 failed, the known `test_raises` case.
- `size`, `refs` (base 02af0d481), `ties --home`, `project check`: exit 0.
- CI of pull request 357 at the branch head e4bef3b69: success (run 52245375041).
- Read: the diff, the first review, `project.py`, the list readers. The draft spec: by Grep only.
