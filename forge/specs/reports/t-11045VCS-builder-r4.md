# t-11045VCS builder report, fix round 3

Branch `w/t-11045VCS`, new commit `baf01c4b` on `a7dc03b5` (not pushed). Files: `factory/tools/knowledge/knowledge.go`, `factory/tools/knowledge/knowledge_test.go`.

## dispatch check: clean
1. Claims: holds. Branch at +101 nonblank code lines on a7dc03b5; after the round it is 92, as the verdict counted. F1 to F3 hold as written. Rows 21 to 23 are red on a7dc03b5.
2. Fit: fit. The older brief clauses ("no line end" shortcut, "one changed run") are superseded by the AMENDED bullet. DoD "23 rows": the Go table has 24 entries because row 7 has two inputs.
3. Needed outside owns: none.
4. Mechanism: `none`; no other mechanism path touched.

## Fixes
- F1: fixed: `knowledge.go::Redacted`, `exact := masked(base, was) == today`, and `covered` requires it.
- F2: fixed: `Redacted`, the one-line reading is built with `strings.FieldsFunc` over white space and U+001C to U+001E.
- F3: fixed: `hiddenSpans`, the head and tail branch is gone; `len(pieces) == 1 || !strings.HasPrefix(...)` hides the whole reading; its comment says so.
- F4: fixed: `knowledge_test.go`, rows 21 and 22; the probe has fragments K, `a\u200bb`, U+00A0 and its second half.
- F5: fixed: `Redacted`, the guard is `reading != lead+base`; row 23; the function comment and the probe's equals-today clause follow it.

The probe's two halves are one condition: a sample shown by `Redacted` must be shown by both `view(s, text)` and `view(s, line)`. It is unconditional, as the brief words it, not limited to texts with a line end as the verdict worded it; it holds.

## Witness
Red before (tests edited, code at a7dc03b5):
```
--- FAIL: TestRedactedLineAfter (0.01s)
    knowledge_test.go:1416: "AKIAQQQQQQQQ\u200bQQQQQQQQ a\u200bb\nBearer\ndXNlcjpwYXNzdXNlcjpwYXNz\nAKIAQQQQQQQQ\u200bQQQQQQQQ": "<secret> ab\nBearer\ndXNlcjpwYXNzdXNlcjpwYXNz\n<secret>", again "<secret>", one line "<secret> ab <secret> <secret>"
    knowledge_test.go:1416: "Bearer\x1cdXNlcjpwYXNzdXNlcjpwYXNz": "Bearer\x1cdXNlcjpwYXNzdXNlcjpwYXNz", again "<secret>", one line "Bearer\x1cdXNlcjpwYXNzdXNlcjpwYXNz"
    knowledge_test.go:1416: "Bearer\u00a0dXNlcjpwYXNzdXNlcjpwYXNz": "Bearer\u00a0dXNlcjpwYXNzdXNlcjpwYXNz", again "<secret>", one line "<secret>"
--- FAIL: TestRedactedNeverShowsMore (3.50s)
    knowledge_test.go:1444: 14 texts show more than today, first "Bearer\u200b\u00a0dXNlcjpwYXNzdXNlcjpwYXNz"
FAIL	factory/tools/knowledge	3.516s
```
200,000 texts (copy of `factory/` in the scratchpad, only the loop count changed): 0 failures.
```
--- PASS: TestRedactedNeverShowsMore (33.23s)
ok  	factory/tools/knowledge	33.236s
```
DoD run after the last edit and the commit:
```
ok  	factory/tools/knowledge	5.259s
ok  	factory/tools/free	21.906s
ok  	factory/tools/journal	2.596s
ok  	factory/tools/dashboard	3.210s
ok  	factory/tools/secret_rows	1.363s
ok  	factory/tools/local	0.017s
vet:
vet exit 0
```
`git diff --name-only origin/main...HEAD`: the two owned files only. `gofmt -l tools/knowledge` printed nothing.
`python -B forge/tools/ci.py --local --head HEAD`: exit 0; no FAIL line; `not judged here: crap`; every go-* job is `not run here` (Actions runs it).

## Lines
- numstat against origin/main: code +98 / -3, test +69 / -0.
- Nonblank: code added 92, removed 3; test added 67, removed 0. Command: `git diff origin/main...HEAD -- <file> | grep -v '^+++' | grep -c '^+.*[^[:space:]]'` (removed: `^---`, `^-`).
- estimate: 95.
- tests not written: none.

## Claimed effect, the check, what stays unproven
Effect: a sample that either today's view or the one-line reading hides is not shown by `Redacted`. Least refuting check: the two-sided probe. Unproven:
- The probe covers its fragment set only.
- CI's `go-cognitive` and `go-crap`, red on a7dc03b5 for `hiddenSpans`, were not run. Estimate, not verified: both pass. `go test -coverprofile` gives `hiddenSpans` 94.4% and `Redacted` 100%, and the branch that raised the complexity is gone.
- No live `factory free status` run.
- No mutant run in this round.

## Factory answers
- `otherwise:` separator between word and token: white space or U+001C to U+001E -> read as one space; any other character -> not a separator.
- `otherwise:` redaction: shipped mask word -> spans by its pieces; no mask word, or a first piece that does not start the reading -> whole reading hidden; a later piece not found -> hidden to the end.
- `otherwise:` today's value: spans reproduce it and cover the one-line spans -> today's value; any other case -> written from the merged spans.
- Invariants: one secret table (no second table, no data row); `view` and `OneLine` untouched. `project differs:` and `free agent:` as the brief's section 6.

## Notes for the Lead
- The verdict's "Stays open" O1 (a non-breaking space on one line) is closed by F5: drop it from the pull request text.
- Deviations from the plan: none.
- similar: `git grep -nE "FieldsFunc|0x1c|\\u001c|\\x1c|lineEnds" -- 'factory/*.go' ':!*_test.go'` -> 7 lines; `knowledge.go:971` is the change; `local/store.go:125,137` `lineEnds` differs: it folds line ends, is unexported and outside owns, and `Redacted` must split the raw text (row 15); `changes.go:119`, `account.go:75`, `paths.go:138`, `secret_rows/decode.go:60` differ: other separators, no model view. Positive control: the search finds the changed line.
- friction: n/a -- no tool a role calls.
- carry: no carry row (the dispatch's `carry: skipped`).
- Read beyond `given`: `local/store.go` (`ModelView`, `RedactJoined`).
- No process left running.
