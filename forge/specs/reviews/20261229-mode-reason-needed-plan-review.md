mode-reason-needed spec: blocker -- a changed mode keeps the old reason, and the harness answer is missing; failure_class: spec

## Findings (1-2 block; 3-6 fix before merge)

1. **Mode changed, reason kept.** `edit.go::replace` clones the fields; `fields.go::needs` asks presence only. An auto check with `mode_why` "a changed total turns it red", revised with `{"mode":"manual"}`, goes in. The second reader's brief orders such flips, asking no new reason. First in `tied`, as it does for `then`:
 `if row.section == "checks" && row.Fields["not_checked"] == nil && changed["mode"] != nil && changed["mode_why"] == nil { return errors.New("mode_why: mode changed; write mode_why beside it, the reason for this mode") }`
 Brief, after "as cheaply becomes `manual`": "; with a changed `mode` goes its new reason in `mode_why`". Drop "No Go code".
2. **No harness answer** (ROLES.md, critic). Add: "harness: any; the refusal is in the factory's own record program and reads nothing of a harness."
3. **The tester cannot place the reason.** He adds checks in part one; `automate` comes at `first_case`; his brief never names What to automate. The page is in every record folder, so `says`: "why this way, by What to automate of `pages/automate.md` in the request's folder".
4. **Wrong statements.** (a) Only the planner's brief asks for `mode_why`; the second reader's reads it. (b) Old checks "hold no gate": `askRequirements` orders a revise when a requirement was reworded, and that revise now needs the reason. (c) "judged by the plan's critic": only the planner's reasons are, not his own or the tester's.
5. **Doc sentence misplaced**: no gate holds this. Put in "The record and its links": "A check that does not say why it is automated, walked by hand or left to a person is refused when it is written."
6. **The share decides nothing.** The owner was told "code only if reasons are missing"; the number is not written, nor what it changes. Write both.

## Facts and edges

- True: `needs` text; one caller, `judge`; blank refused by `said`; load and gates never call `needs`. Not verified: thin6-story-2.
- Readers of `needs`: `fields.go`, `schema.go` (validation, `Form`).
- The refusal lists all six fields, not the missing one: acceptable.
- Bug check: any text passes. Mode to `not_checked` and back: passes.
- Nine test rows need the field: `record_test` 2, `trace_test` 1, `back_test` 1, `stop_test` 2, `story_gate_test` 2, `story_walk_test` 1.

## Siblings (the Lead decides)

- Same failure: `results.why` of `blocked` (`proof` asks only `blocked_by`); `checks.risk`.
- Absence is silent: `tests.doubles`, `cases.name`, `understanding.touches`.

## Lines

one road: fit
factory node, harness: blocker -- finding 2
project differs: fit
free agent: fit
otherwise: fit -- mode "pair session": any reason passes
Q4: finding 1
Q6: none found: grepped `mode_why`, `.Needs`
Q10 VARIETY: fit
volume (estimate): 3 new test lines, 4 code; fits
class completeness: revise, null, blank, old rows, three writing steps
replacement texts: 1-3, 5 re-read; code traced, not run
probe: none -- plan gate

Trail: thin-6 at c3f551769: record, rows, free sources; schema, stages, briefs, page
