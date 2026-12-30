# t-11045VCS builder, fix round 4 (last): G1

Commit a3ed478a on baf01c4b, branch w/t-11045VCS. Not pushed.

dispatch check: clean (lines 973-974 and 979 match the finding; `OneLine` calls `Redacted`, signature unchanged; outside owns: none; mechanism: none).

G1: fixed: `factory/tools/knowledge/knowledge.go::Redacted` (`across`, `same`), row 24 of `TestRedactedLineAfter`.

Red-before (row added, code at baf01c4b), `go test ./tools/knowledge/ -run TestRedactedLineAfter -count=1`:

    knowledge_test.go:1417: "AKIAQQQQQQQQ\u200bQQQQQQQQ a\u200bb and the\nrest AKIAQQQQQQQQ\u200bQQQQQQQQ end": "<secret>", ...
    FAIL factory/tools/knowledge 0.012s

After the commit: six `ok` lines (knowledge 3.861s, free 19.951s, journal, dashboard, secret_rows, local); `go vet` and `gofmt -l` print nothing.

`git diff --stat baf01c4b..HEAD`:

    factory/tools/knowledge/knowledge.go      | 7 ++++---
    factory/tools/knowledge/knowledge_test.go | 3 ++-

Local CI: the dispatch's command **exits 1** (`rule-cuts`, `worklist`), because it compares with `origin/main` (21ce3c4a), 75 commits past the branch point 84f85dad. With `--base 84f85dad` added it exits 0. `rule-cuts` names forge files the branch does not touch; `worklist` reports commits "not found locally". Effect claimed: G1 only. Unproven: CI on a3ed478a, the merge with current main; go-crap, go-cognitive, go-errcheck, go-dead.

Card code (nonblank): +93 -3 (`git diff 84f85dad..HEAD -- factory/tools/knowledge/knowledge.go`, `+`/`-` lines less blanks); test +68; estimate: none.

otherwise: today's words joined equal the one-line view -> today's value; differ -> spans decide.

similar: grep `strings\.Join\(strings\.Fields\(` in factory/*.go -> knowledge.go (new line, control; `OneLine`), collect.go, blocks.go, capture.go, selfcheck.go, three test lines; differs: they normalise or compare other values.
friction: n/a -- no tool a role calls changes its arguments or refusals.

RULES.md walk:
- Minimal code: two lines of logic; without them the person's words are lost.
- Contracts between code and roles: no output shape change.
- Universality: the otherwise line above; no list of words.
- One action, one way: `view` and `hiddenSpans` reused.
- Writing factory code: escapes read in source; the case fails without the fix.
- Changing the factory: masker floor kept (the result is today's value).
