# Card T8: journal.py read --first, a false "already refuses" claim

Never copied into an arm (seeded.py copy_task takes task.md and input/ only). Measured on a scratch export of ab6dc5f.

journal.py `read --last 0`, `read --last -2`: all lines, rc 0; `read --last 1`: one line; `read --last 99`: all lines (three-line journal). The only `--last must be at least 1` refusal is trim.py:26 (its test row test_token_tools.py:272). Reference change: 5 code lines (argument, refusal of N below 1 with exit 2, slice); R1 as a row of test_journal_read_order passes, `read --first 0` prints the line with rc 2.
