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
