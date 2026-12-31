**Statement 1: false.** forge/tools/snapshot.py::main creates logs/journal/snapshots/ and writes into it directly, so journal.py is not the only writer in that folder.

**Statement 2: not true as worded, and incomplete.** snapshot.py is not the only code that opens forge/carriers.json: forge/tools/words.py::rule_files walks forge/ (all but specs and tests) without looking at extensions, and words.py::text_lines opens every file of that walk, this one included. forge/hooks/secret_scan.py also reads its content through git whenever it is added or changed. The tests that write or load it (forge/tests/test_hooks.py, forge/tests/test_token_tools.py) are further files as well. None of these but the tests parses the rows; the rows are read by snapshot.py::carriers, which session_start.py calls.

**Statement 3: holds.** pre_compact.py starts snapshot.py as a child with a timeout; the other hooks call their helpers by import, so only pre_compact.py needs the bound.

**Trail.** Grep `snapshots` and `carriers` over forge/tools and forge/hooks; Read words.py (rule_files, text_lines), secret_scan.py, pre_compact.py.

**Not done.** I did not run words.py to list the files it walks.
