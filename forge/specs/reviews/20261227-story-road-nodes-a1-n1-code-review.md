# Code review: story road, nodes A1 and N1 (t-11186JHC, of t-11183JHC)

Diff `d48109653..515feaccd`, read against part A section 2 and A1, part B section 3 and N1, seams S1 to S13 (main checkout, 38da7e52f). Nothing blocks the merge; one fix round, six fixes. Files named without a folder are in `factory/tools/rows/`.

A ready patch for F1 to F4 and cuts 1 to 3: `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11186JHC-1/fix.diff` (sha256 30807fcf..., 10 lines in, 20 out, `git apply -p2`, applies to 515feaccd). On it `go test ./tools/rows` is ok, `go vet` and `gofmt -l` are clean.

## Verdict

node A1 (rows): fit_with_fixes -- every refusal, `Walk`, `Flows` and the reading with no `flows` are as written; two flow words break the bookkeeping (F1), one refusal text is untrue (F2), one old test will go red at A6 (F3)
node N1 (schema and reader): fit_with_fixes -- the data matches section 3 in all 71 fields and 17 sections; the form's open words read as if `text` were one of them (F4)
fit to the spec (Q1): fit -- each refusal of the key table and of section 3 was run; no unknown passes
silent points (Q2): fit -- null reads as absent, see the edges; no harm found
seams (Q3): fit -- additive; no file of another node touched
class completeness: walked `seen` and all its key forms, every refusal text against its body, every whole-table reader outside `rows`, every type of the schema; siblings are in F1 to F6
tests (Q5): fit_with_fixes -- two mutants killed, seven rows add no case (cut 4)
duplication and consistency (Q6): none found: the reader goes through `read`, `whole` and `identifier` of `rows.go`; grep for a schema reader and for sorted key names over `factory/tools` and `factory/cmd` finds only this file
code quality (Q7): fit -- longest function 35 lines (`FreeStages`), nesting 2; no dead branch; go-dead's eight names are the later nodes'
one road (Q12): fit -- no Go file names a story, a step or a section; the flow is a data row
factory node: fit -- `project differs:` package-internal, open words in the schema; `free agent:` read at the start only, no price for a free request; no harness is read
otherwise: fit_with_fixes -- `flows` was given the words `moment` and `checkers` (F1), a mix alone (F2), a third checker (read, `GroupsMax` 3); an unknown word gives an empty `Walk`; an unknown section, field, type is refused with the known ones; a word outside `known` is offered as the performer's own
architecture (Q10): fit -- one table, one reader each; the readers of `core`, `checkers`, `stop`, `asks`, `back` are A2 to A4 and N3, of `shown`, `one_of`, `known` N2; VARIETY: nothing blocks a request on an unknown value
ratchets: no row added or raised (Q9); line ends unchanged, LF (Q8)
size (W-625LOQ): little can go -- 8 lines of code and 10 test rows, below

## Findings

**F1. `free_stages.go:136` and `:321`: a flow's rows share key space with the moments and the checkers row.** `seen` keeps `<flow>/<id>` beside `moment/<m>` and `checkers/<flow>`. Three wrong outputs, each run:

- `flows ["moment"]`, a step with the moment `start`, a checkers row with `"back":"start"`: accepted, `Back` names no row. With the flow named `steps` the same table is refused. The return after the check would have no step to go to.
- `flows ["moment"]`, row `go`, a later moment `go`: refused, `invalid or repeated moment "go"`, though it stands once.
- `flows ["checkers"]`, row `checkers`, then the only checkers row: refused, `a second row with checkers in one flow`.

Fix: the key is `"row/"+flow+"/"+id` in both places. One test row (`moment`), red before the fix: `(see): back belongs: <nil>`. Not blocking: the shipped word is `story`. failure_class: capability.

**F2. `free_stages.go:115`: the refusal says what is not so.** `flows ["t"]` and a row `runs_on ["t","a"]`: `flows (t): no row runs on it`. A row does, in a mix, and the row is not named, as the spec asks. Cut 1 removes the check, and the answer becomes `row 2 (w): route word "t" is outside the first row's list`. If the check stays, write `no row runs on it alone`. Not blocking. failure_class: capability.

**F3. `free_stages_test.go:76`: `TestShippedFreeStages` counts the whole shipped table as 5.** With the five story rows added it goes red (run), and A6 does not own this file (part A section 10). Fix now, one expression: `len(Walk(got, "")) != 5`. It says what the test means, the free walk. Green over the present table and over one with story rows. Not blocking. failure_class: spec.

**F4. `schema.go:142`: an open field's line hides where the words begin.** `- mode: text, auto, manual, person, or your own word`: the type reads as the first word of the list, and code would keep `"mode":"text"` as the tester's own word, then ask it a link. The closed form has its label (`one of:`). Fix: `, known: ` before the words; the test's line changes with it. Not blocking. failure_class: spec (the wording was left open).

**F5. Part C of the spec, `{REC}`, line 49 on: nobody tells a performer what the form's type words mean, or the shape of the file.** The brief of `story_test` will print `- expected: expected -- what the assert proves`; part C holds no `CHK-`, no `refs`, no `"rows"` (search over the file; the same search finds `factory record` on 4 lines). Every step's first `add` would be a guess. It is not this diff's fault and needs no Go: the text is node C1's. Fix by the Lead in part C now, before "The sections you write:":

> The file is `{"rows": [{"section": "<name>", "fields": {"<field>": <value>}}]}`; the row of an empty section is `{"section": "<name>", "none": "<why>"}`. Below, `ref` takes one row id and `refs` a list of them; `expected` takes a list of expected results, such as `CHK-3.2`, the second of `then` in CHK-3; `list` and `files` take a list, `count` a whole number, the rest one text.

Not blocking for these nodes; owed before C1 is built. failure_class: spec.

**F6. `forge/mechanisms.json:124`: the row claims more than there is.** "so no section or field name is a literal in the brief's form or the writer": no writer exists yet, and N2's proof rule names `ended`, `result`, `output` by design. Fix: "..., so the brief's form is printed from it and names no section or field in code". Not blocking. failure_class: capability.

## Size

Written 312 nonblank against 177. The estimate was wrong, not the code. A1's 179: 20 comment lines, about 27 of types, 16 for `Walk` and `Flows`, the rest nearly all refusals. The key table orders some twenty, and one costs two lines before its test row. N1's 133: 13 comment lines, about 32 of types, 57 for the reader and its checks, 30 for `Form`. The one struct for the five keys and the one word check are already the short form.

Can go, in the patch:

- **Cut 1**, 4 code lines, 2 test rows: `flows` refused when repeated (`:111`) or with no row (`:115`). No case needs them: `Flows` reads the rows, so a repeated or empty word is never offered and `--flow` refuses it. A misspelt one still fails at its row, by name. The spec's cell for `flows` becomes: "a word that is no identifier, or is in the first row's `runs_on`".
- **Cut 2**, 2 lines, one a comment: checker ids compared in the list itself, not through `seen` (`:173`, `:175`, `:180`). It also takes one key form out of F1.
- **Cut 3**, 2 code lines, 1 test row: `unknown writer` (`schema.go:101`). No spec line asks for it, and the only two tool fields are guarded by `TestSchemaForm` over the shipped file (mutant 3).

Can go, not in the patch, weakest first:

- **Cut 4**, 7 test rows. Lines 204, 205, 208 of `free_stages_test.go` (`test_page`, `view_page`, `questions_max` on a flow's row): the refusing code is old, its rows stand at `free_stages_test.go:35`, `:34`, `:42`. Line 222 repeats 221, 223 repeats 224, 252 repeats 251; line 32 of `schema_test.go` repeats 31: same branch, same input class.

Cannot go: `lastFree` (an onboarding row last among the free rows would pass), the refusal of a second checkers row, of a repeated moment, of `back`, `stop` beside checkers, the five-key refusal on a free row, `TestFreeStagesNoFlows` (the only row test that reads `page` and `questions_max` as values), the ref and needs checks. Each guards a paid run and is ordered by the spec. `names` stays: section 9 wants the known names.

## Edges

| edge | result, by run unless a line is named |
|---|---|
| no `flows` | 27 inputs over the base and the new reader: same verdict and text but for the new keys. A new key with a value is still refused, by a better text; null or `"back":""` is now absent |
| flow row first | refused, also with no `flows` declared (then by `test_page`) |
| onboarding last of the free rows, flow behind | refused; with a free row behind the flow, accepted |
| two routes in one row | refused at the row; a word twice in a row too |
| second checkers row | refused in a flow, accepted in another flow |
| `groups_max` on a flow row | refused, with 1 as with 2; checkers alone do not stand in for the planner's limit |
| repeated moment | refused in one core, from row to checker, across flows |
| `back` to a free row, itself, a later row, another flow | refused, each |
| strict reader | unknown and repeated keys refused at the row, the portion, the checker, the field; a null element of `core`, `checkers`, `stop` refused |
| null for `checkers`, `stop`, `asks`, `back` | absent, as `core` and `flows` (accepted); the same reading as the old keys, no harm found |
| readers outside `rows` | below |
| `Form`, five steps | read whole: no tool field; `send_back` only in the check, `answers` only in the test; 940, 2,056, 4,300, 422, 739 bytes; an unknown step gives "" |

**Whole-table readers.** With `flows` and five story rows in a copy of the shipped table, `collect` and `dashboard` pass their tests. In `free`, `roleOf` over the whole table makes `free_final` an executor and `routeSets` takes the checkers' number as the planner's limit (3 for 2). Over `Walk(table, "")` both are as today. That is A2's work and stands in its table; the shipped file holds no such row before A6.

**Data against section 3, by script.** Prefix, steps, needs, type, known, one_of, steps of a field, shown: equal in every cell. `added_pages` shows step, checker and page by the section's own sentence. Seven empty or "as in `runs`" cells got words; they are right.

## Spot-checks

- The Lead's `go test ./tools/rows`: repeated in a copy of 515feaccd, ok.
- No CI run exists for `w/t-11183JHC` (`gh run list --branch`: empty; the same command with no branch lists runs). go-crap and go-cognitive have judged nothing: a draft pull request is owed before the accept.

## Trail

Read whole: the diff, `free_stages.go`, `schema.go`, both tests, `record-schema.yaml`, `walk_check_test.go` to line 140, part A sections 1, 2, 8 to 10, 13, 14, part B sections 1 to 5, 9 to 17, the seams S2 to S5, S7 to S13, `local/json.go`. In part: `free/{brief,gates,ask,entry,next,onboard,state}.go` at the table's reads, `dashboard/numbers.go`, `collect/pack.go`, part C by search and its `{REC}`.

Probes in `scratchpad/t-11186JHC-1` (`probe_test.go`; outputs `base.txt`, `new.txt`, `fix.txt`), none in the worktree: status there is empty. Mutants by `mutate_once.py --root` on a copy with a repository of its own, control green before each:

- `TestFreeStagesFlows`, `i == last` to `i == len(raw)-1`: outcome invalid (unused variable); the edge was walked by a run instead
- `TestFreeStagesFlows`, `!seen[flow+"/"+row.Back]` to `!seen[row.Back]`: outcome killed (`back` to `one`)
- `TestSchemaForm`, the `tool` filter dropped: outcome killed

After the patch the 27 no-flows inputs read the same; of the flow inputs only F1's three and F2's one changed, each to the right answer.

replacement texts: F1 to F6, cuts 1 to 3 re-read; not re-read: none
