# Hand-back t-4602 (builder)

Done:
1. retro.py: `missing --last N`, the N newest names; the count line is the whole list; N below 1 refused exit 2. DONE, forge/tools/retro.py
2. test_token_tools.py: three new tests (the option, the refusal, the count line). DONE

Witness:
```
$ python -m pytest forge/tests/test_token_tools.py -q
........................................................................ [ 97%]
....                                                                     [100%]
148 passed in 27.04s
```
145 passed before, 3 new tests, 148 now.

Sample run (three sessions without a retro file):
```
$ python -B forge/tools/retro.py missing --last 2
missing: 3
s1
s2
```

similar: grep -rn "def cmd_missing\|miss\[" forge/tools --include=*.py -> 2 hits, both in forge/tools/retro.py; each: changed here.
friction: python -m pytest on one file: before/after 1 call, 0 refusals.

Deviations from the spec: none.
