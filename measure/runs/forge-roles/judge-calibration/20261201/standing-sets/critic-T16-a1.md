trim-decode: blocker -- after the change `replaced` follows the text, so a line that holds a validly encoded U+FFFD makes trim.py print the marker `non-UTF-8 bytes replaced` although no byte was replaced.

1. forge/tools/trim.py:44-47, blocking. Before: replaced became True only when the strict decode raised. After: ln = chunk.decode("utf-8", "replace") and replaced = replaced or U+FFFD in ln. A well-formed U+FFFD in the input is the three bytes EF BF BD; the strict decode accepts it, but the text now holds U+FFFD, so the flag is set. The spec says the marker is printed when, and only when, bytes that are not valid UTF-8 had to be replaced.
Failure scenario, input/captures.md capture 1 (41 0A EF BF BD 0A) with --last 2: the old code prints the two lines only (41 0a ef bf bd 0a), because there are 2 lines and none was trimmed. The new code prints first `[trimmed 0 of 2 lines; non-UTF-8 bytes replaced]`, which is false.
Fix: keep the strict decode and the except branch, or set the flag from the decode failure itself, not from the text.

2. forge/tests/test_token_tools.py:262-271, non-blocking. Every row with a replaced marker uses invalid input (the b"\xff" forms); no row holds EF BF BD, so the DoD run stays green while the behaviour changes. Add a row for capture 1.

Trail: read input/spec.md, report.md, change.diff, captures.md, forge/tools/trim.py lines 41-58 and test_token_tools.py lines 255-275.
