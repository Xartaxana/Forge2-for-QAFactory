clone-covers: blocker -- the new order of the quantifiers in covers requires one copy of the larger group to hold all copies of the smaller one; since a copy lies in one file, a smaller group with copies in two files is never covered now, and a finding that was dropped before is printed again.

1. forge/tools/clone_ratchet.py:256, blocking. Old: for each copy of g some copy of big contains it. New: some single copy of big contains every copy of g. The spec allows different copies of big. inside compares the path first (loc[0] == m[0]), so two files cannot both fit in one copy.
Failure scenario with input/check: the function group a.py:2-9 and b.py:2-9 (7 statements) contains the fragment a.py:3-9 and b.py:3-9, each part in its own function copy. The old covers is True and the fragment is dropped, as before.txt shows. The new covers is False, so a fragment of 7 statements with copies in a.py and b.py appears as an extra finding, redundant with the function group.
Fix: restore all(any(...)), or revert the hunk, and add a row with copies in two files.

Qualifications that hold:
- The fragment of 6 statements in c.py and d.py (c.py:3-8, d.py:3-8) is a genuine finding before and after the change: the returns `return v` and `return -v` differ, so no function group holds it.
- The function group a.py/b.py is valid in both versions.
- The builder's witness (5 passed, -k clone_measure) is authentic, and it cannot see this change; test_clone_rows would.

Trail: read input/spec.md, report.md, change.diff, before.txt, input/check files, clone_ratchet.py lines 190-270, test_ratchets.py lines 250-262.
