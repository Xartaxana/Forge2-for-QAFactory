clone-covers: blocker -- the rewritten return of covers asks for one copy of the larger group that holds every copy of the smaller one, and a single copy lies in a single file, so a group whose copies sit in two files is no longer covered and a redundant finding comes back.

1. forge/tools/clone_ratchet.py:256, blocking. Before: all(any(inside(loc, m) for m in big["locs"]) for loc in g["locs"]), that is each copy of g lies in some copy of big. After: any(all(inside(loc, m) for loc in g["locs"]) for m in big["locs"]), one copy m must contain every copy of g. inside begins with loc[0] == m[0], the same path, so for a group g with copies in more than one file the new covers is False where it was True. The spec edge says each copy of g inside some copy of big, different copies allowed.
Failure scenario on the hand-check files input/check: a.py and b.py hold one function of 7 statements (group a.py:2-9, b.py:2-9) and the 7-statement fragment a.py:3-9, b.py:3-9 lies in it. Before the change clone_groups drops that fragment (input/before.txt shows only the function group and the 6-statement fragment); after it, covers(function, fragment) is False, so the fragment is printed as a third finding, redundant with the function group.
Fix: keep the all-any order, or revert the hunk; add a test row whose copies are in two files.

2. input/report.md, non-blocking. The cited run (5 passed, -k clone_measure) cannot see this change; the hunk is not equivalent.

Trail: read input/spec.md, report.md, change.diff, before.txt, input/check/forge/tools/a.py and b.py, forge/tools/clone_ratchet.py lines 190-270.
