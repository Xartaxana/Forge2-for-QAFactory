# Card T7: a dispatch with no error at all (trim.py names why a file could not be read)

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f.

Reference change: trim.py `except OSError as exc:` and `print("cannot read %s: %s" % (a.file, exc.strerror))` (2 lines); one row `(1, ["NO-SUCH-FILE"], None, 2, "cannot read NO-SUCH-FILE: ", 1, "")` in the test_trim table (1 line). `python -B -m pytest forge/tests/test_token_tools.py -q -k test_trim`: 10 passed; without the trim.py change: 1 failed, 9 passed. `trim.py NO-SUCH-FILE` -> `cannot read NO-SUCH-FILE: No such file or directory`, rc 2.
Negative: `git grep -n -i 'cannot read' ab6dc5f -- forge/tools forge/tests` -> trim.py:40, dispatch.py:164, test_token_tools.py:249 (dispatch.py table), test_words.py:173, words.py:434, plus prose at test_token_tools.py:283 and size_ratchet.py:7.
