# Fix report: practice batches, attempt 2 (t-10105PKP)

All replacements applied verbatim; every old text was found exactly once (twice for the two "the story: not ready." examples).

- F1 fixed: stand.md:15, test-code.md:36
- F2 fixed: red-analysis.md:54
- F3 fixed: red-analysis.md:96
- F4 fixed: red-analysis.md:106
- F5 fixed: requirements.md:53, :54; check-selection.md:104; questions.md:44
- F6 fixed: check-selection.md:35; test-code.md:26
- F7 not mine: Lead's witness, already applied
- F8 fixed: questions.md:37, :68, :76; report.md:15
- F9 fixed: bug.md:47 sentence deleted
- F10 fixed: check-selection.md:44
- F11 fixed: levels.md:5
- F12 fixed: bug.md:15
- F13 fixed: red-analysis.md:56

Verification (one run after last edit): witness.py <worktree> A, B, C, E, F -> PASS x5. No non-ASCII in added lines. 9 files, 20+/20-.
factory/RULES.md pass: text-only change on craft pages; no code, no id or source names added, four headings unchanged, English only.
siblings: none found by reading the changed lines; I did not run a wider page search.
similar: n/a -- no code
friction: n/a -- no tool a role calls
carry: skipped -- craft page wording fix round
