# A check says why it is an autotest, a walk by hand or a person's (L-744CWD)

Source: the owner's word W-974CWD ("do all the improvements we discussed"), said after the Lead's line that code would
refuse a plan without reasons if the briefs alone did not bring them. Builds on L-741CWD, in main since pull request 408.

## Facts

- `factory/data/record-schema.yaml`, section `checks`: `needs` is `[["requirements","what","then","level","mode"], ["requirements","not_checked"]]`; `mode_why` is a known text field outside it, "why this way, by What to automate".
- `factory/tools/record/fields.go::needs` runs on every row added or revised, and refuses one that holds no whole alternative: `needs a+b, or c+d; or none and why`. It knows no field by name.
- Checks are written at `story_plan`, `story_plan_check` and `story_test`. Only the planner's brief asks for `mode_why`; the second reader's reads it and orders flips of `mode`; the tester gets the field's own words in the form (`%(form)s`).
- The three stories before L-741CWD had no such field. thin6-story-2, running, is the first with it: the share of its checks that carry a reason is written here. It decides nothing about the build, which is the owner's word (W-974CWD); it says how often the refusal will be met. Counted on the record at its second stop, 29.12.2026: 38 of 38 checks carry one (33 `auto`, 5 `manual`).

## The change

`needs` of `checks` becomes `[["requirements","what","then","level","mode","mode_why"], ["requirements","not_checked"]]`. `fields.go::tied` refuses a revise that changes `mode` and brings no `mode_why`: "mode_why: mode changed; write mode_why beside it, the reason for this mode"; else the old reason would stand under the new way. The field's `says` becomes "why this way, by What to automate of `pages/automate.md` in the request's folder", since the tester adds checks before that page is handed to him. The second reader's brief, after "as cheaply becomes `manual`": "; with a changed `mode` goes its new reason in `mode_why`". Rows of checks in the Go tests get a `mode_why`. `factory/docs/story.md`, "The record and its links": "A check that does not say why it is automated, walked by hand or left to a person is refused when it is written."

estimate: 4 lines of code.

## Error direction and awkward inputs

- It errs to a refusal, met at once by whoever writes the row, with the field named; one more text ends it. No dead end: any text passes, and whether it is a good reason is judged by the reader of the plan for the planner's rows; the second reader's own and the tester's are read by no one after them but the story's critic, who may drop a test.
- A story begun on an older package and carried on with this one: its old checks are read as they are and hold no gate by themselves; a gate that orders a revise of one (a reworded requirement) then meets the reason too, in the same call.
- `not_checked` rows need none.
- An empty or blank text: as every other needed text field.

project differs: the reason is free text in the project's language. free agent: not touched, a free request has no `checks`. harness: any; the refusal is in the factory's own record program and reads nothing of a harness.

## Acceptance

- A check without `mode_why` is refused and the refusal names it; with it, it goes in; a revise of `mode` alone is refused, with its reason it goes in, a revise of another field needs nothing; a `not_checked` row goes in without; an old check is read, and its story passes its gate.
- One row in the record test at the door of `Add`; the narrow tests of record, rows and free.

Plan critic: t-11624CWD, `forge/specs/reviews/20261229-mode-reason-needed-plan-review.md`, blocker; all six findings are in the text above.
