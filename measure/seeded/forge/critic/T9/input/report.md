# Hand-back t-4603 (builder)

Done:
1. snapshot.py: the text is written to snapshots/snapshot.tmp and renamed to <stamp>.md (os.replace), so no reader sees a half file. DONE, forge/tools/snapshot.py
2. snapshot.py: `--json` writes <stamp>.json (open, last, branch; ensure_ascii=False, so Cyrillic stays readable). DONE
3. test_token_tools.py: test_snapshot_whole_and_json (final names, the sidecar parses and holds the open task). DONE

Witness:
```
$ python -m pytest forge/tests/test_token_tools.py -q
........................................................................ [ 98%]
..                                                                       [100%]
146 passed in 30.90s
```
(145 before, one new test.)

Everything else is unchanged: the file names, the sections, the exit codes. The old retry loop only served the same-second case; the rename keeps the file whole in that case too.

similar: grep -rn "snapshot.py\|snapshots" forge/tools --include=*.py -> 3 hits, all in snapshot.py itself; each: changed here.
friction: python -m pytest on one file: before/after 1 call, 0 refusals.

Deviations from the spec: none.
