# Re-review of N7's fixes (t-11345ZSB)

n7 review fixes, d5068e62e..8a9d1ee66 (t-11342ZSB): fit_with_fixes -- R1, not blocking; F1 to F3 and the fixture stand as ordered
failure_class: spec (R1 comes from the first review's ready text, applied word for word)
class completeness: axis 1 walked: every `json.dump(s)` call in `forge/tools`, `forge/hooks`, `forge/board`; both baseline writers carry the fix; the writers of the other tracked stores (`words`, `worklist`, `journal`, `archive`'s index) kept the letters already

- F1 fixed: `start_project.py:168-169`, `test_start_project.py:111-112,131`
- F2 fixed: `test_start_project.py:73-75`
- F3 fixed: `ratchets.py:485`, `suppress_ratchet.py:113`, `test_ties.py:91-102`; it brings R1
- fixture `clean_env` fixed: `test_start_project.py:19`; nothing else is in the diff

## Finding

**R1. Fix in this round, not blocking. `--update` can empty a baseline.** `ratchets.py:484`, `suppress_ratchet.py:112`. Input: `ties.json` with half of a surrogate pair written as an escape (code D83C) in a row's `reason`, or in a name's `value` there and in `project.json`; `project.py check` does not name it. One file is cleaned, then `ties.py --update`. Before F3: exit 0, the row leaves. Now: `cannot judge: UnicodeEncodeError`, exit 2, and the file has 0 bytes (388 before); with `--record`, a cut file. The file is opened for writing before the text is encoded. Rare, and git holds the old file: not blocking.

In both files, in place of the `with open` line:

```python
    with open(path, "w", encoding="utf-8", errors="backslashreplace", newline="\n") as fh:  # half of a surrogate pair stays an escape
```

Row: in `test_ties.py:91` the value becomes `"хлеб" + chr(0xD83C)`. Red without the fix, green with it.

replacement texts: R1 re-read and run (`test_ties.py` 20 passed, `test_quality_ratchets.py` 9). Inputs: plain, Cyrillic, half a pair, through both writers; the four baselines keep their bytes. Not re-read: none.

## Edges

- **Fault at this run's own folder:** at each of the three folders exit 1, `written: none; remove what is written, then run again`. The next run exits 0.
- **Fault inside `worklist.create_empty`, after the open:** 10 bytes stand, the line names `forge/worklist.yaml if it stands`; the next run refuses with that file, and after its removal exits 0.
- **A path that is both:** none; `FOLDERS` and `TARGETS` share no entry.
- **Bytes:** `crap`, `suppress`, `ties`, `vulture`: each written by the real `_shrink` (one stale row added in memory) and the real `update_with_record` (scan and basis answered from the file) equals the committed bytes, line ends as LF. Only `ties.json` holds non-ASCII (14 bytes).
- **Reader with another encoding:** none found; `ratchets.read_json` decodes UTF-8. A search for `open` with no encoding hit other calls only.
- **FORGE_BASE at an absent commit:** head 44 passed; d5068e62e 1 failed (the walk, `not a commit here`).

## Standing questions

- Q1, Q2: fit but R1. Q3: fit. Q4: twins fixed together.
- Tests (Q5): fit; every changed assert is red with the old code, F2's by the first review's probe 3 (not rerun).
- DUPLICATION AND CONSISTENCY (Q6): none found: grepped `json.dump`, `_shrink`, `update_with_record`.
- CODE QUALITY (Q7): R1 only. Q8: no package file. Q9: none raised.
- Architecture (Q10): one form for both writers. VARIETY: R1. Q11: none. One road (Q12): fit.
- otherwise: fit_with_fixes -- tried: a folder fault, a half-written target, half a pair (R1).

## Probes (`mutate_once.py`, clean clone, control green)

1. `start_project.py`, the `in TARGETS` condition dropped: `outcome: killed`.
2. `ratchets.py::_shrink`, `ensure_ascii=False` dropped: `outcome: killed`.
3. `suppress_ratchet.py::update_with_record`, the same: `outcome: killed`.

## Trail

`test_start_project.py` and `test_ties.py`: head 44 passed; new tests on the old tools 10 failed, 34 passed (F1: 8 write rows and the folder row; F3: the baseline row), each at its assert. Clones and scripts: `scratchpad/t-11345ZSB-1`. The worktree is clean at 8a9d1ee66. Not checked: CI (the first review found no run), Linux.
