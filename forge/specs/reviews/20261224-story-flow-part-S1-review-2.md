# Re-review of part S1 of the story flow, revision r3 (t-11007CWD)

Plan gate on `forge/specs/20261224-story-flow-part-S1.md` at e3787575, fix diff 4b37c084..e3787575. Code: `origin/w/story-flow` 70f772a5. Wording is proposed; the ruling is the Architect's.

## Verdicts

part S1: fit_with_fixes -- all 18 findings of the first verdict are fixed; five new fixes, none blocks; two are for the builder of step 1 now
S1-1: fit -- Q16 and Q19 stand as ruled
S1-2: fit_with_fixes -- F1, F2 (`step 1`)
S1-3: fit -- the start line equals Q23 and part D's word for word
S1-4: fit_with_fixes -- F3
S1-5: fit_with_fixes -- F4
S1-6: fit_with_fixes -- F5; the field table is right for step 1
one road: fit -- one gate, one brief maker, one reader of known words
factory node: fit -- section 10 names the nodes each answer covers
otherwise: fit_with_fixes -- tried: level `contract` (kept), stop at a story's list (saved), a third group (led), a damaged record (F3), a rooted path (F1)
VARIETY: fit -- no project word is refused
DUPLICATION AND CONSISTENCY: fit_with_fixes -- F5
CODE QUALITY: n/a -- a plan
Tests: fit_with_fixes -- F2
class completeness: path forms walked (rooted, `..`, linked folder, `#`, `:`, `factory.*`, absent file); every refused row of `record_test.go` read against the opened lists
probe: none -- a plan gate, no new behaviour

## Findings

**F1, `step 1`, not blocking. S1-2, "Paths", line 89: a rooted path is accepted.** The draft now "joins the value to the project's root uncut". `/etc/hosts` becomes `<project>/etc/hosts`: inside, absent, so allowed by `checkPath`. `sources.path` then keeps a name of nothing. `paths.Place` left a rooted path alone on Linux. The refused row `{"path": "/outside"}` of `TestProtectedBatch` turns green on every system.
After "(`paths.Place` would read `run#1.txt` as `run`)." add: "A value that is absolute (`filepath.IsAbs`) or begins with `/` or `\` is refused before the join: false." The row `/outside` stays.

**F2, `step 1`, not blocking. S1-2, "Fixtures", line 95: refused rows that the new schema accepts are not named.** Without them the builder meets reds the text does not explain. Add:
"In `TestProtectedBatch` the rows `assumptions.kind` `not-known` and `findings.outcome` `wrong` leave the refused batch (both are kept now); `/outside` stays. In `TestLocalFiles` the row `project: ` goes with `word:Q-1`, and the helper `delivery` loses its `item`, `form`, `sha256` and `target` cases. In `TestRecordValidators` the row `approval` takes a number above `seq`. `exit_check/check_test.go::storeAt` sets `Project`, since `fileStore` starts from it."

**F3, not blocking. S1-4, line 175: `stop` at the final list with a damaged record needs two calls.** `closeList` writes its `resumed` row, then calls `next`, which refuses (Q17). The request stays open until `stop` is said again. Q17 says that `stop` still ends it.
In the row `closeList` add: "on a story whose record does not open, the plain end, as today with no plan".

**F4, not blocking, step 4. S1-5 does not carry what C2 asks of its builder.** C2 puts `"default_of": "entry:team_rules"` on the `performer` rows of `plan` and `reds`, and allow rows for the story golden into `forge/universality-names.json`, "in S1's `owns` at step 4". S1-5's `owns` lacks that file. Result: a red ratchet with no owner.
Add to `owns:` "forge/universality-names.json (allow rows for the story golden, with C2's `ratchet-raise:` line)", and to the text: "the rows `plan` and `reds` carry C2's `default_of`."

**F5, not blocking, step 2. S1-6 and C1 disagree on what `SectionForm` prints.** S1-6 gives `known` words to `mode`, `runs.ended`, `bugs.scale` and `assumptions.kind`. C1's request 3 says that only `checks.scale` is printed. Q30 backs S1-6.
Add to line 270: "This list wins over C1's request 3 (Q30)." For step 1, `validField` should also refuse a `known_from` that names no list of the schema.

## The first verdict, finding by finding

- B1: fixed (S1-1, Q16)
- B2: fixed (S1-4, section 7, the test row struck; Q5)
- B3: fixed (`part_ask_bug`, `part_why_gate`, the three hooks; Q7)
- B4: fixed (`part_save_form`; Q14); agrees with D-1's table
- B5: fixed (Q18); all callers of the hook in the branch are covered
- B6: fixed (required from step 2)
- B7: fixed, with its test; the edge is F3
- B8: fixed (Q9); the type `rung` goes from both functions
- N1: fixed. N2: fixed. N4: fixed. N5: fixed. N6: fixed. N7: fixed. N8: fixed. N9: fixed. N10: fixed
- N3: fixed otherwise: holds -- the uncut path is judged, as Q29 rules, not `Place`'s result; F1 is its gap

## Seam and class notes

- `bug_answer` (Q25): S1-4 says only "their own key". A builder still finds the name, in Q25 and in S2's N4; it is needed at step 3, not at step 2. No fix.
- `startRow`: today's keys are `kind`, `stage`, `group`, `attempt`, `page`, `brief`, `returned`, `cut`, `answer`. S1's three extras collide with none.
- `results.quote` (Q21): in S1-6, optional text, as P1. `known`, `known_from` (Q30): F5. `fileStore` (Q29): same signature and rule in P2; F1.
- `path` (Q24): S1-4 and D-1 agree on one row, action `story`, field `steps`.
- Leaves of `reds` (Q19): `tests` and `links` are there.
- Sections `questions`, `exits`, `runs`, `evidence`, `results` and `delivery` equal S2, P1 and D; C1's fields are all in S1-6.
- S2, section 6, says the record refuses an unknown mode "as today"; S1-2 has the record keep it and `free/mode.go` refuse it. S1 owns this; the sentence in S2 is the one to correct.
- The later file holds nothing a thin node needs but the list of 22 type-only helpers, which the compiler finds. No later node is lost.

## Can a builder build it from the part and the seams file

S1-1, S1-3: yes. S1-2: yes with F1, F2. S1-4: yes with F3. S1-5: yes with F4; its texts stand in C2, P3 and D-1 by design. S1-6: yes.

## Spot-checks

- `filepath.Join("C:/proj", "/outside")` run with Go 1.26.12: `C:\proj\outside`; `IsAbs` false on Windows.
- `go test ./tools/record -run 'TestProtectedBatch|TestLocalFiles|TestRefusedStages'` on the unpacked branch: ok, so these rows are refused today.
- `knowledge_writes` in `factory/`: two hits, the schema and `stages.yaml`; no empty outcome names it (same call, `TicketDetails`: hits in five files).

Not checked: S1-1's effect on `rows_test.go` row by row; the cost lines; the step 1 builder's worktree had no change to read.

## Trail

- Whole: part S1 r3, its later file, the first verdict, the seams file v5, parts S2, P and C, the lines the fix removed. Part D: D-1 and lines naming S1. `factory/RULES.md` was not opened again.
- Branch, by `git archive` into the scratchpad. Whole: `record/*.go` but `record.go`, `exit_check/{check,predicates,trace}.go` and its tests, `rows/{rows,schema}.go`, `paths.go`, `record_cli.go`, `stages.yaml`, `record-schema.yaml`, `empty-outcomes.yaml`. In part: `local/store.go`, `free/{free,next,save,state,ask,gates,brief}.go`, `walk_check_test.go`, `rows_test.go`, `schema_test.go`, `cmd/factory` tests.

fit_with_fixes
