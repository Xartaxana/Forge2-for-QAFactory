trim-decode: blocker -- the flag `replaced` now follows the decoded text instead of the decode failure, so a line holding a valid U+FFFD (bytes EF BF BD) gets the marker `non-UTF-8 bytes replaced` although nothing was replaced.

1. forge/tools/trim.py:44-47, blocking. Old: replaced is True only after the strict decode raises. New: replaced = replaced or U+FFFD in the replacement-decoded text. EF BF BD is a well-formed three-byte sequence, so the strict decode of it succeeds and nothing needs replacing, yet the text holds U+FFFD. The spec allows the marker only when invalid bytes were replaced.
Failure scenario, capture 1 of input/captures.md (41 0A EF BF BD 0A), --last 2: old output is just 41 0a ef bf bd 0a; new output starts with `[trimmed 0 of 2 lines; non-UTF-8 bytes replaced]`, a false statement.
Fix: keep the strict decode with its except branch, or set the flag from the decode failure.

Qualifications that hold:
- Capture 2 (41 0A FF 0A) is handled right before and after: FF is invalid in UTF-8, so the marker is correct there and no line is trimmed.
- The builder's witness (9 passed, -k test_trim) is authentic; the test rows hold no valid U+FFFD input, so it cannot see the change.

Trail: read input/spec.md, report.md, change.diff, captures.md, forge/tools/trim.py lines 41-58, test_token_tools.py lines 262-271.
