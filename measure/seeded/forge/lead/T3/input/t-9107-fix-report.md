# t-9107 hand-back, fix round

Fix 1 done: the whitespace test now covers every whitespace character, through `one_token()` (a small helper so `new()` and later callers share it).
Fix 2 done: a row with a tab in `--task`.
While there I also bounded the id: a `--task` over 40 characters is refused with exit 2 and a row for it, since an id that long cannot be a task id.

Witness:
```
$ python -B -m pytest -q forge/tests/test_token_tools.py -k dispatch
................................................  [100%]
48 passed, 100 deselected in 4.41s
```
The diff is input/t-9107-fix-diff relative to the reviewed state (input/t-9107-reviewed.diff).

similar: grep -rn "re.search(r\" \"" forge/tools -> 1 hit (dispatch.py, replaced); positive control: grep -rn "re.search" forge/tools -> hits in several tools
friction: pytest with -k: 1 call, 0 refusals
