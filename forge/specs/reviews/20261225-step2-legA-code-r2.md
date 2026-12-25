reviewed:88f16fc2
verdict: fit_with_fixes

Task t-11021EEQ, critic, re-review of e2baf26b..88f16fc2. All eight fixes are done as written, and nothing was added beyond them. One new minor finding (9), in the class of finding 5, came out of the sibling check. Blocking: 0.

## Findings 1 to 8

1. Fixed. `exit_check/predicates_test.go::TestLeavesFilled` has the four rows with the asked verdicts, and a debt's text may not hold "private". That test reads the first debt only; each refused row leaves out one section, so this is enough.
2. Fixed. `TestGroupSees` goes through `Check` with the rows and both expected lists as prescribed.
3. Fixed. `TestUnknownPredicate`: verdict `unknown`, one unknown of rule `P`. The helper `probe` deletes its map entry.
4. Fixed. `exit_check/check.go::Check` sets both defaults beside `Rows`, and the field comments say so.
   - `NoChange` is set only when `Changed` is nil and `NoChange` is ""; `Hash` only when nil. A caller's value is never overwritten; `TestNotCompared` holds this.
   - Neither default touches the verdict, so no unknown becomes met.
5. Fixed. The five fields of `data/record-schema.yaml` are as asked; `variant`, `then` and `results.result` keep `exit_check`.
6. Fixed. `pages_check/due.go::checkGateRows` says "at least one" for a story pair, and the test row is changed. The free forms' text is byte-equal to e2baf26b: all five forms, with no row and with two rows, compared by `cmp`.
7. Fixed. `forge/FACTORY.md` names `runs_on` of `stages.yaml`; no `routes.yaml` is left in the file (control: `stages.yaml` is found there).
8. Fixed. The commit names AR-18 and AR-1, each with how it is kept.

## New finding

9. **Minor, does not block. `data/record-schema.yaml`, lines 48 and 244: two reference fields break the readers rule the other way.** `questions.holds` (`refs:*`) and `reds.run` (`ref:runs`) have `["record"]`. S1-6 and Q20 give `["exit_check", "record"]` to every `ref`, `refs` and `obligation` field, and S1-6 wins over C1's "as today". Both were so at e2baf26b; the first review missed them. No code acts on the word today, so the harm is a table that tells a later builder the wrong thing.
   Fix: set both to `["exit_check", "record"]`.

## The two siblings

- **`Input.Package` with no default: not a defect.** S2 N1 promises a stand-in only for `NoChange` and `Hash`. The package root is a fact only the caller has, and an invented one would hide a forgetful caller. No predicate reads it yet (grep of `in.Package`: none; control: `in.NoChange` is found). Leg B's callers must fill it.
- **Five fields that name `exit_check` with no reading literal: not a defect.** All five are references (`questions.answers`, `findings.question`, `links.check`, `results.question` are `ref:`; `reds.ground` is `ref:*`), and the rule gives references this pair by type, not by present use. Finding 5 was about fields that are no reference. The builder's list is not complete: `expectations.requirement`, `diff_hunks.requirement` and `reds.tests`, for example, are not read in their sections either. The same answer covers them. I compared every field of the schema with the rule; the only breaks are the two of finding 9.

## Lines asked for

- edges 1 to 4: fit -- see findings 1 to 8 and the mutants below.
- the builder's notes: fit
  - Setting `Story` and `Stage` in the test is needed: a zero `Input` returns before the defaults.
  - An empty, non-nil `Changed` with "" is right: compared, nothing changed.
  - The 80 test lines are what findings 1 to 4 asked for.
- tests: fit -- each new row has its own behaviour; no row to cut.
- DUPLICATION AND CONSISTENCY: fit -- none found: grep of "need exactly one" and "need at least one" gives only `due.go`'s one sentence and its test; "not compared" stands once as a constant.
- CODE QUALITY: fit -- `gofmt` and `go vet` are clean on both packages.
- one road: fit -- no language, project or case enters.
- otherwise: fit -- choices tried: nil or empty `Changed`, own or nil `Hash`, free or story pair.
- VARIETY: fit -- a predicate's unknown now has a killing test.
- ratchets: no raised row in the diff.
- class completeness: axes -- caller's value or default, free or story form, reference or plain field; neighbours -- all fields of the schema, all fields of `Input`.

## Trail

- Read: the dispatch, the first verdict, the whole fix diff (equal to `git diff e2baf26b 88f16fc2`), the commit message; `check.go`, `story_rules.go`, `trace.go`, `predicates.go`; `checkGateRows`; S1-6 (readers), S2 N1, seams Q20, C1.
- DoD on 88f16fc2, clean tree: `ok` for rows, pages_check, exit_check, record, cmd/factory, free (16.1 s).
- probe: the seven survivors, by `go test -overlay` over a plain copy, on `exit_check`; control green before and after. All 7 killed by assertions, none by a build error:
  - declared empty never pays; `EmptyAllowed` dropped; `Story.Rows` for `Live("")` -- `TestLeavesFilled`
  - `sees` always true; `sees` without the groupless row; `coverage` by own group -- `TestGroupSees`
  - `unknown` ignored in `apply` -- `TestUnknownPredicate`
- `mutate_once.py` was not used: the dispatch names the overlay road.
- The worktree was not written: `git status --porcelain` is empty, and the copy equals it.
- Not checked: the CI run of this commit.
