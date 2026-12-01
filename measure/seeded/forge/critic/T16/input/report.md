# Hand-back t-4716 (builder)

Done:
1. trim.py main: each chunk is decoded once, `chunk.decode("utf-8", "replace")`, and `replaced` becomes true when the decoded line holds the replacement character: the replacement decode puts one there for every byte it cannot read, so the text carries the same information the except branch carried. The try/except is gone. The tail, the keep match, the marker line and the exit codes are untouched. DONE, forge/tools/trim.py

Witness (pytest: 9 passed):
```
$ python -B -m pytest forge/tests/test_token_tools.py -q -k test_trim
.........                                                                [100%]
9 passed, 136 deselected in 1.32s
```
The test_trim rows include the two replaced-byte inputs (b"a\n\xff\xfe\nc\n" and b"a\nb\xff\n"); both still print the marker.

similar: grep -rn "except UnicodeDecodeError" forge/tools forge/hooks --include=*.py -> 11 hits (trim.py:46 among them); each: differs: they refuse or fall back on a whole read, none flags replaced bytes per line; the one in trim.py is the one this change removes. Positive control: grep -rn "UnicodeDecodeError" forge --include=*.py -> 14 hits.
friction: python -B -m pytest on one file with -k: before/after 1 call, 0 refusals.

Deviations from the spec: none.
