# Step 3, the fix of finding S1: the Lead's check inside the border

Base: d2293ef3, the head the fourth verdict read (`forge/specs/reviews/20261225-step3-code-r4.md`, `fit_with_fixes`, 0 blocking). Fix: 6d532bf0, builder t-11054EEQ on the builder's default tier. Diff: 2 files, code +1 -1, tests +5 -4.

Border: 0. The diff changes one expression in `free/story_rows.go::recordable` (the text goes through `strings.ToValidUTF8` before the NUL is dropped) and one row of `TestStoryWordsFileFault`. No new function, branch, state or write path. It is the verdict's fix line word for word; `s.Check(kept)` stays.

- fixed: S1 -- `story_rows.go::recordable`; the test row expects the reply's words with U+FFFD in the record's row and, new in this round, in the brief (`bugReplies`).
- one road: fit -- no project, language or runner name.
- factory node: fit -- no new node; a free request has no record.
- otherwise: fit -- valid UTF-8 is unchanged byte for byte (`ToValidUTF8` returns its input); bad bytes become U+FFFD and are recorded as words.
- VARIETY: fit -- an unknown byte no longer takes a reply out of the brief.
- architecture: fit -- the record's one writer is unchanged.
- DUPLICATION AND CONSISTENCY: none -- the one home of the masking is `recordable`.
- CODE QUALITY: fit -- one line; the six Go checks print 0 findings.
- tests: fit -- the row was red before the change (the builder's hand-back); the brief assertion is new and closes the verdict's input.
- class completeness: the verdict walked the surface (row kinds, encoding, line ends, zero-width characters, file fault); this fix closes its one open item.
- security: fit -- masking runs after the replacement; a secret beside a bad byte is still read by `Redacted` and `OneLine`.
- unproven: one U+FFFD per run of several bad bytes is the standard library's behaviour, not pinned by a row.

The Lead's run on 6d532bf0 (the step branch `w/story-flow-step3`): `cd factory && go build ./... && go vet ./... && go test -count=1 ./...` exit 0, 18 packages ok; `go_checks.py` fmt, cognitive, crap, errcheck, dead, staticcheck 0 findings each; `universality.py` exit 0, no new site; `size_ratchet.py`: tests 34842 lines, product 42247 lines (ratio 0.82).
