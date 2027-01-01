# Re-review of the fixes (L-768MOB, t-11836MOB)

e90aa6cd4..ed3a71e0d: blocker -- F1 misses a look that is a whole expected result; F2 leaves two lines that still move the word
failure_class: spec (the first review's words)

AS = `factory/data/assignments.yaml`.

- F1: not fixed: N1, N2.
- F2: not fixed: N3.
- F3: fixed, but brought N4.
- F4: fixed in the briefs; siblings left: N5. The Lead's addition is sound.
- F5: fixed.
- F6: fixed.
- F7: fixed.
- F8: fixed.
- F9: fixed.

## New faults

**N1. Blocks. AS:403.** "Take it out of the expected result it was part of" has no road when the look is the whole result.
- Case, r-fbf57226: CHK-30 (performance, a quick look) has one expected result, proving REQ-139 and REQ-5. Unmade, it stays `not run`, and `trace.go` (`word`) gives both functional requirements "not proven".
- The same brief says "what is left out gets `not run`" and "what the person agreed to you change only by their answer": the tester is told both.
- Fix, from "Where they do not, take it out" to "what was made.": "Where they do not, name it in a `findings` row that begins `Look not made:`, `about` the check, with the type, the look and why, and before you write the result take it out of `then`, never out of `what`: what stays in `then` is what you saw. An expected result that held nothing else goes whole, with its entry in `proves` and each requirement only that entry named; a check left with none is ended. Do so only while another expected result proves each requirement it served; where none does, it stays, `not run` with why. This needs no answer of the person: the report tells them."

**N2. Fix before merge. AS:414, question 4.** The critic asks only whether the reason holds. An unmade functional step can hide in the row while its requirement reads "holds".
- Fix, after "does the reason hold, and was it tried?": " Of a `Look not made:` row also: is it a look of a non-functional type, and do no requirement's words ask for it? Else it goes back, to be made or to stand as an expected result `not run`."

**N3. Blocks. `factory/craft/report.md:44`; AS:419, `questions_open`.** The exception stands only after the four lines.
- Case 1: a quick look on a main part is unmade. The word is "the first line that fits", and line 44 fits. Another author reads on: two words.
- Case 2: a phone look at default depth is a `person` check, `not run`. AS:419 makes that "ready after your checks"; the page does not.
- Fix, line 44, after "did not agree to skip it": " (a look of a non-functional type that nobody made counts here only when the request asks for that type or a requirement's words ask for that look)".
- Fix, AS:419, after "unless a graver line fits": " or only looks are left that by your page do not move the word".

**N4. Fix before merge. AS:419.** The tester's row says rotation was not made; the second tester then makes it, with a file, and cannot end that row.
- Fix, before the full stop of "Not made are ... `Look not made:`": ", but for each that such a result or finding shows made".

**N5. Fix before merge.**
- `factory/craft/check-selection.md:93`: "at that depth in a check" becomes "at that depth and the lighter ones in a check".
- `factory/craft/report.md:36`: "every look of that depth has a file" becomes "every look of that depth and the lighter ones has a file".

## Edges

Type asked by the request: the row reaches the report, which may move the word. Look asked by a requirement: `not run`; N2 guards it. No types: clean. Look left out by the plan: reported with why.

class completeness: every role of both flows walked; gaps N1-N5.
Tests (Q5): fit. Duplication (Q6): N3. Code quality (Q7): fit, comments only.
probe: none -- texts only; the dispatch forbids runs.
replacement texts: N1-N5 re-read, traced on CHK-29, CHK-30, REQ-135 and a `person` look; no live run.
Trail: diff, AS briefs, both pages, `factory/tools/record`, r-fbf57226. CI not read.
