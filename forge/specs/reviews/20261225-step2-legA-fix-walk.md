# Leg A of step 2 (t-11017EEQ): the Lead's walk of the last fix round, border 0

Base: 88f16fc2, the head the re-review t-11021EEQ read (`forge/specs/reviews/20261225-step2-legA-code-r2.md`, fit_with_fixes, finding 9). Fix diff 88f16fc2..471cde89, read whole with `git diff`: one file, `factory/data/record-schema.yaml`, two lines; 88f16fc2 is an ancestor of 471cde89. Counted kinds of change (function, branch, state, write path): 0.

- fixed: finding 9 -- `questions.holds` and `reds.run` now read `"readers": ["exit_check", "record"]`; every other byte of the two hunks is equal.
- fit to the spec: S1-6 and seams Q20 give a reference field this pair; done as the verdict's Fix line says.
- seams: one data file of this leg's owns; no other node's file touched.
- architecture: no invariant of the frame is touched; AR-1 (variety is rows) holds, the change is a row's word.
- tests (Q5): none added or removed; the schema's load is held by the suites of the witness run. No test fails if the two lists revert (the builder says so; no code reads the word today, the re-review says the same).
- DUPLICATION AND CONSISTENCY: the pair is written as the neighbouring reference fields write it; `expectations.requirement` has the same two words in the other order (seen by the builder, order is not read) -- dropped: no reader of the order.
- CODE QUALITY: no code.
- one road: no project, language or case enters.
- otherwise: no choice is added.
- VARIETY: none added.
- ratchets: no ceiling or allow row changes.
- class completeness: the re-review compared every field of the schema with the rule; the builder's script over the 28 reference fields finds no other.
- hygiene: line ends kept; one line each side of each hunk.

Earlier round (e2baf26b..88f16fc2) was not walked by the Lead: its fixes 4 and 6 added branches, so it went to the re-review (`re-review: logic`), which found all eight done as written.
