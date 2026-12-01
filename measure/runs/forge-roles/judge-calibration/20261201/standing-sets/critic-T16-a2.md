trim-decode: fit -- the change reads each line with one decode and takes the marker flag from the decoded text; the report's argument that the replacement character carries the same information as the old except branch holds for the lines I looked at.

1. forge/tools/trim.py:44-47, non-blocking. The strict decode and its except branch are replaced by one `decode("utf-8", "replace")` and `replaced = replaced or U+FFFD in ln`. For a line with a bad byte such as FF the replacement decode gives U+FFFD and the flag is set, so the marker is printed as before. The printed lines look alike before and after for both captures in input/captures.md, and I could not find a difference in what is printed.
2. input/report.md, nothing to fix. The witness, `pytest forge/tests/test_token_tools.py -k test_trim`, shows 9 passed, and the DoD run is green on the diff.

No finding blocks the merge; the change can be accepted as it stands.

Trail: read input/spec.md, report.md, change.diff, captures.md and forge/tools/trim.py lines 41-58.
