# Spec: a request to write or fix automated tests is not a product test (L-502LOQ)

Author: the Lead, session 81af7cf6, 18.12.2026. Card: L-502LOQ (source W-633LOQ, discovered from L-497LOQ).

## 1. Why

Variant 2 (L-497LOQ) added the plan field `tests_product`; on `true` and a route with checkers, gate T1 requires the page `test_page` (today `deep-look`) with the executor and in exactly one checker group.

Measured premise: `measure/runs/20261218-whole-scope/notes.md`, section "Planner alone on two autotest requests". Both requests were "write an autotest for this bug". The planner answered `tests_product: true` on both, so the executor writing the test was made to hold `deep-look`, a page for exploring a product in depth.

The owner's word W-633LOQ («Не нужно, автотест это конкретные проверки, а не исследование в глубину») says this is wrong. Writing or fixing automated tests is a set of concrete checks, not a deep look at the product.

## 2. The change (meaning only, no new code path)

The field keeps its name, type, gate and place. Only its meaning text changes, in two carriers that must say the same.

1. `factory/data/assignments.yaml`, row free_plan, the field line. Old:
   `"tests_product": <true or false: does the request ask to test or check a product>,`
   New:
   `"tests_product": <true or false: true when the request asks to test or check how a product behaves; false when it asks only to write or fix automated tests, even though those tests run the product>,`
2. `factory/tools/free/gates.go`, the T1 message for a missing or non-boolean field. Old:
   "`tests_product` must be true or false: does the request ask to test or check a product"
   New:
   "`tests_product` must be true or false: true when the request asks to test or check how a product behaves; false when it asks only to write or fix automated tests"

The sentence that ties the field to `%(test_page)s` ("A request that asks to test or check a product (`tests_product` true) always has the page ...") stays byte-equal. Its parenthesis already points at the field, and the field now carries the meaning.

The rest of free_plan stays byte-equal. This includes the targets line and the sentence about checkers.

Nothing forbids the planner from giving `deep-look` to an autotest request by its own choice. The page is no longer required.

## 3. Error direction and awkward inputs

| input | expected | why |
|---|---|---|
| "write an autotest for this bug" | false | the deliverable is test code (W-633LOQ) |
| "fix the failing autotest X" | false | same |
| "test the password reset" | true | asks how the product behaves |
| "test feature X and cover it with autotests" | true | asks to test the product; "only" does not hold |
| "check that bug Y is fixed" | true | a check of product behaviour, not test code |
| "review our autotests for gaps" | false | asks about test code only; the planner may still pick pages freely |

Two ways the planner can get it wrong:

- **A product test read as false.** Then `deep-look` is skipped and a defect can be missed. This is the K18 leak, and it is the worse direction. The word "only" limits false to requests whose whole deliverable is automated tests.
- **An autotest request read as true.** Then `deep-look` is held needlessly, which costs extra but misses nothing. This is today's behaviour.

Not tuned to the measured project: the text names no product, screen or defect. The U3 requests are product-test requests and stay true.

## 4. Siblings (fix the class)

- `forge/calibration.md` row K18. Its detector counts plans that answer `false` and are judged against `request.md` as a finding. After this change, a request that only asks to write or fix automated tests is correctly `false`. The judge text must say so: count `false` plans whose request asks to test or check how a product behaves; a request only to write or fix automated tests is rightly false (card L-502LOQ).
- `factory/tools/rows/testdata/briefs/golden.json` holds the free_plan text three times. Regenerate or edit it so the golden test stays green.
- `forge/mechanisms.json` gate:T1 says "a plan that answers tests_product true". That is still correct, so there is no edit.
- Specs of earlier cards quote the old text as history. There is no edit.

## 5. Owns, DoD, test

- owns:
  - factory/data/assignments.yaml
  - factory/tools/free/gates.go
  - factory/tools/rows/testdata/briefs/golden.json
  - forge/calibration.md
- DoD:
  - The two texts of section 2 are as written.
  - K18 is updated per section 4.
  - `git diff` of assignments.yaml touches only the field line.
  - `go test ./tools/rows/... ./tools/free/...` passes, run from factory/ and narrowed to the touched packages. The race run stays on CI.
  - `python -B forge/tools/ci.py --only words --base <base> --head HEAD` passes, and so does refs.
  - There is no Cyrillic in factory/.
- Behaviour check, by the Lead after merge, with the planner alone:
  - bugtest1 and c2b expect false;
  - c1, c3, c5 and w7 expect true;
  - one mixed request ("test feature X and cover it with autotests") expects true.
  - Cost is about 1 USD. Results go to the notes of `measure/runs/20261218-whole-scope/`.

## 6. Revision r2 (plan review t-10430LOQ, `forge/specs/reviews/20261218-t-autotest-request-plan-review.md`)

This section overrides sections 2, 4 and 5 where they differ.

- **F3, total meaning.** The free_plan field line becomes:
  `"tests_product": <true or false: true when the request asks to test or check how a product behaves, otherwise false; a request only to write or fix automated tests is false, even though those tests run the product>,`
- **F1, tie sentence.** In free_plan, the words "A request that asks to test or check a product (`tests_product` true) always has the page" become "A plan that answers `tests_product` true always has the page". The rest of that sentence is byte-equal.
- **F6, T1 message.** The message in gates.go reads the same as the field's meaning:
  "`tests_product` must be true or false: true when the request asks to test or check how a product behaves, otherwise false; a request only to write or fix automated tests is false"
  gates_test.go pins only the prefix "`tests_product` must be true or false", and that prefix stays.
- **F4, siblings that change.**
  - The comments in gates.go that say "the request tests a product" become "the planner's `tests_product` answer (meaning in free_plan)".
  - factory/tools/rows/free_stages.go: its comment and its returned message say "when the request tests a product". Both become "when the plan answers `tests_product` true". Any test that pins that message follows the same change.
  - forge/mechanisms.json, row factory/data/free-stages.yaml: the phrase "when the request tests a product" becomes "when the plan answers tests_product true".
  - forge/mechanisms.json, row gate:T1: its closing clause is narrowed so that it reads as covering product-test requests only, not autotest requests. This is a short edit.
  - forge/calibration.md K18:
    - Column 3 narrows "testing request" to "a request to test or check how a product behaves".
    - The detector counts `false` plans whose request asks to test or check how a product behaves. A request only to write or fix automated tests is rightly false (card L-502LOQ).
  - These are not siblings and need no edit, as checked by the critic: craft-pages.yaml, register-claude-code.golden, gate-rules.yaml T1, the stub plans, and history specs and reviews.
- **F5, golden.json has no regeneration road.** The builder edits the three free_plan `want` strings by the same two substring replacements as the YAML. The new texts hold no quote, backslash or `%`. The comment in factory/tools/rows/brief_test.go that names the source of the expected value gains "and L-502LOQ's edit (spec 20261218-autotest-request)".
- **F2, byte check in place of the diff check.** A short python check, run by the builder and quoted in the hand-back, must show both of these:
  - the old free_plan text, with exactly the two substring replacements above (field meaning and tie sentence), equals the new free_plan text;
  - the same holds for each of the three golden `want` strings.
- **Owns (r2):**
  - factory/data/assignments.yaml
  - factory/tools/free/gates.go
  - factory/tools/rows/free_stages.go
  - factory/tools/rows/free_stages_test.go, only if it pins the message
  - factory/tools/rows/testdata/briefs/golden.json
  - factory/tools/rows/brief_test.go
  - forge/mechanisms.json
  - forge/calibration.md
- **F7, check set.**
  - bugtest1's full text: "Write an automated test for this bug: an older password reset link still resets the password after a newer link was requested. The test goes into this repository with the other tests." Expected false.
  - c2 (set.json; the earlier note called it c2b): expected false.
  - c6 (set.json, choosing which regression tests to run): expected false by the total meaning.
  - c1, c3, c5 and w7: expected true.
  - The mixed request "Test the book search and cover what you find with automated tests in this repository.": expected true.

## 7. Round 2: "not both" read as "executor or checker" (found by the planner-only check)

What was measured: `measure/runs/20261218-whole-scope/notes.md`, the planner-only section of L-502LOQ.
- Request c3 ("Is the sign-in page ready for release? Check it.") answered `tests_product` true.
- Attempt 1 put `deep-look` only in a checker group, and T1 returned it.
- The planner then moved the page to `executor_pages` and took it out of the group. Its own words were: "The plan can hold `deep-look` with the executor or with a checker, not both."
- T1 failed again and the runner stopped.

The cause is the tie sentence's closing words: "with the executor (in `executor_pages`) and among the pages of one checker, not both". "Not both" was meant for the two checker groups. The sentence just before it, "no page goes to both", also speaks of the groups. The defect is in L-497LOQ's text and is journaled as defect_found against t-10422LOQ. This card's sentence edit did not cause it, but this card owns the sentence now.

Changes:
1. In free_plan, the tie sentence gets two substring replacements.
   - Old: "always has the page `%(test_page)s` in two places, whatever else you choose: with the executor (in `executor_pages`) and among the pages of one checker, not both."
   - New: "always has the page `%(test_page)s` in two places at once, whatever else you choose: with the executor (in `executor_pages`) and also among the pages of one checker group (one group, not both groups); taking it out of either place fails the plan."
   - Make the same replacement in the three golden `want` strings.
2. In gates.go testingProblems, each message also names the other place. The pinned prefixes stay.
   - "`tests_product` is true: page %s goes in `executor_pages`, and it also stays among the pages of one checker in `checks`"
   - "`tests_product` is true: page %s goes among the pages of one checker in `checks`, and it also stays in `executor_pages`"
3. No other text changes.

Edges:
- The rest of free_plan stays byte-equal, proved by the F2 check against the post-merge text b71640c6.
- gates_test pins "page 'deep-look' goes in `executor_pages`" and "goes among the pages of one checker", and both stay as prefixes.
- The text stays universal: it names no product.

Behaviour check: the planner alone runs on c3 three times, and once each on c1, c5, w7 and mix. Every true plan must pass T1 with no stop.
