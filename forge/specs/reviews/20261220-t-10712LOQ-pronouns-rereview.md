# Re-review t-10716LOQ of t-10712LOQ, fix round 1 (diff 59239f74..d746c564, w/t-10712LOQ)

verdict: fit_with_fixes -- 0 blocking; all 11 fixes of review t-10714LOQ are done, and the goldens match their producers (six packages green); 1 non-blocking fix (a test label that disagrees with the production text it tests)
fixes 1-11 (review t-10714LOQ): fit -- each one done as written, see DoD below
siblings left by the builder (Go comments, knowledge_test.go labels, rate_add_test.go): fit_with_fixes -- none is person-facing or stage-read; none is ungrammatical; only rate_add_test.go "their rates file" disagrees with its production string, which now says "your" (fix 1, non-blocking)
goldens: fit -- briefs/golden.json and register-claude-code.golden change only where assignments.yaml and craft-pages.yaml change (word diff); rows and host_adapter golden tests green
Cyrillic in factory/: fit -- none (Python scan of [\u0400-\u04FF], positive control on a Cyrillic literal hit)
tests: fit -- text-only round; the tests changed only the asserted strings in knowledge_test.go (lines 268, 614, 617, 1008, 1115, 1172, 1180), which follow knowledge.go; no row was added or dropped
DUPLICATION AND CONSISTENCY: none found: no reader, writer or helper added (the diff has 15 files, +44/-44, strings and comments only)
CODE QUALITY: none found: no function, branch or identifier changed (word diff read whole)
one road: fit -- no language, project or case branch added
factory node: n/a -- a wording round under the owner's word W-670LOQ; no new node, mechanism or harness form
VARIETY: n/a -- no value read and no stop added
class completeness: the round's two surfaces were walked again over factory/ after the fix: (a) "their" in object position after a preposition or verb (grep; positive control "never choose for their." hit), where every remaining hit has a plural noun as its owner (evidence, records, ids, actions) or a person nearby; (b) their/them/they inside non-test Go string literals, where 11 hits remain and none is about the person (tickets, figures, fields, checks). The builder also fixed a sibling it found itself: assignments.yaml part_ask `(their words on stdin)` -> `(the person's words on stdin)`.
probe: none -- no new behaviour (a text-only round); the pinned strings and goldens are the check, and they ran green

## DoD: the 11 fixes

1. assignments.yaml part_ask: done. Line 284 now reads `write the question for the person (questions-to-person form)`.
2. craft-pages.yaml "When a print shows a question": done. `never choose for them.` is in craft-pages.yaml:20 and in register-claude-code.golden:16.
3. questions-to-person.md:16: done. It now reads `offered for them to accept.`
4. questions-to-person.md:41: done. It now reads `stays open to them and is never written down`.
5. report.md:16: done. It now reads `cannot decide anything for them.`
6. craft-pages.yaml step "Their message while no question is open": done in the yaml and in the golden. It now reads `take their words at the stages' next question or at the end, keep those words word for word, and give them to the person's answer then.` "their words" is the person's, "the stages'" is explicit, and "them" can only mean "those words".
7. assignments.yaml reporter: done. It now reads `a delivery launch sends what the person approved.`
8. assignments.yaml free_final, free_plan and the three answer schemas: done. `from the person's answers` appears in assignments.yaml:79 and :99. `for the person's words>` appears at :84, :89 and :99. briefs/golden.json follows at lines 176, 238, 293, 336, 387, 440 and 705.
9. RULES.md dead_end: done. It now reads `neither asks the person nor names its debts`.
10. report.md:46 branch paragraph: done. It now reads `the person's word names the switch`.
11. Go strings: done for every place listed.
    - free.go:27 now reads `(the person's words, or the checker's reply, on stdin)`.
    - next.go:258 now reads `(the checker's reply on stdin)`.
    - ask.go:163 now reads `(the person's words on stdin)`.
    - save.go:257 now reads `not from the person's answers`.
    - onboard.go:108 now reads `when the person has said where to look`.
    - knowledge.go lines 75, 164, 425, 450, 504, 533 and 773 now say `the person's answer` / `ask the person`. At :164, `what their answer means` became `what the answer means`, which is correct because "the person's answer" comes earlier in the same sentence. knowledge_test.go:268 pins the new text.
    - rate_add.go lines 147 and 166 now say `your rates file`.

## Findings

1. Non-blocking. In factory/tools/dashboard/rate_add_test.go:25 (a comment) and :69 (a subtest name), change `their rates file` to `your rates file` or `the rates file`. Reason: fix 11 changed the production error to `your rates file` because the message goes to the person who ran the command. The row that tests this error still says "their", with no owner anywhere in the file, so the test name disagrees with the production text it checks. The text is not ambiguous between the person and an agent, and it is not person-facing, since only a developer sees subtest names in `go test -v` output. No reader of the name exists: a grep for `where their rates file` over the whole tree finds only these 2 lines. This is a consistency fix and does not block the merge.

## Seam and class notes

The dispatch asked me to judge the siblings the builder left. My judgement on each group:

- **knowledge_test.go t.Errorf labels** at :1107, :1116 and :1173 (`secret_patterns from their answer`, `found set over their answer`, `session set over their answer`), and project_test.go:427 `their answer:`. These are failure labels that only a developer sees. Each one is grammatical. Inside the knowledge package, "their answer" can only mean the person's answer: no agent or checker is named in these labels. Leaving them is right. No fix.
- **Go comments with "their answer/reply/words"** in knowledge.go, keys.go, patterns.go and free/*.go (about 40 lines). These are for whoever changes the factory; no stage reads them and the person never sees them. They are grammatical, and in these files "their" carries the package's fixed meaning (the person's answer, as in the identifiers personOnly, personRow and fromAnswer). The least clear one is ask_test.go:510, `prints fence them as data ..., only their reply stays plain`, where "their" could be read as "the prints'". It is a test comment, and the t.Errorf label at :520 next to it names the reply's owner by context. It falls under the non-goal for comments, so no fix.
- **A stage-read text outside the 11 fixes, read as a spot-check.** assignments.yaml part_answer (line 294) says `when their words do not say where it holds, ask them with those as the options`. The part opens with `The person answered your question`, and "ask" takes a person. The other "them" in that part (`read them first`) points back to "the record files" in the same sentence. Clear, so no finding.
- **forge/ is outside the owns.** The forge/tools/worklist.py and words.py note from review t-10714LOQ still stands with the Lead. This round did not touch it.

## Spot-checks

- `grep -rniwE "her|hers|herself|she" factory --exclude-dir=bin` finds only page_test.go:718, the kept wait-note regex.
- The goldens follow their producers byte for byte. `go test ./tools/rows` (briefs golden) and `./tools/host_adapter` (register golden) pass on d746c564. The briefs golden has 3 `learned` changes against 1 producer line because the schema is rendered by %(...)s into several stages. That is consistent.
- No remaining "their" in object position in stage-read data. The grep `\b(for|to|ask|tell|show|give|from|with|by|of) their\b[ .,;:)"']` hits only possessive uses with a noun after them. Positive control: `never choose for their.` hit.

## Trail

- Tree: `git status --porcelain` printed nothing; HEAD d746c564. `git log`: d746c564 on top of 59239f74, which is on top of 69abdf28.
- `git diff 59239f74..d746c564 --stat`: 15 files, +44/-44.
- Word diff (`--word-diff=porcelain --word-diff-regex="[A-Za-z']+"`): every changed word was read with 70 characters of context on each side.
- Read the W-670LOQ row in forge/owner-words.yaml. Its open item is: replace she/her about the person with the person / they/their, and no measured run.
- assignments.yaml lines 289-294 read whole.
- Positive control for the grep of their/them/they in Go string literals: `the person's` in knowledge.go gives 6 hits.
- `go test ./tools/knowledge ./tools/host_adapter ./tools/rows ./tools/free ./tools/dashboard ./cmd/factory -count=1` gave:
  - `ok factory/tools/knowledge 0.443s`
  - `ok factory/tools/host_adapter 0.983s`
  - `ok factory/tools/rows 0.492s`
  - `ok factory/tools/free 49.594s`
  - `ok factory/tools/dashboard 2.756s`
  - `ok factory/cmd/factory 0.746s`
