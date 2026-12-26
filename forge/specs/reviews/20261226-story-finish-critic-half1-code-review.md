# Code gate: the story's critic, first half (t-11116PEF, d7ccfae5..133dcbb5, node L-335JGZ)

Verdict: blocker (1 blocking fix, F1; failure_class: spec, the table of 4.3 is silent on this input). F2 and F3 are not blocking and belong to the same round. The rest matches 4.1, 4.2 (without `Stage.doors`) and 4.3, except the `storyBlock` line of 4.3, which was not in this half's owns (S1).

## Findings

**F1. A critic that settles a finding withdraws the performer's repair (blocks; `factory/tools/record/edit.go`, `criticFields`, lines 139-149).**
Input: a performer adds a row with `from: ["FND-1"]`, where FND-1 is a critic's `open` finding. `MayWrite` passes it. The next critic revises FND-1 to `fixed`, which 4.3 allows. `Revise` cascades over `from`. Run on the record package:

```
performer from finding, MayWrite: <nil>
revise SRC-1 sources stale source revised: FND-1
revise FND-2 findings live  fixed
```

So the critic's "fixed" removes the very row that fixed it. That breaks E3, "a critic's step writes marked findings alone". It is the mirror of the plan review's F10, which blocked for the same cascade. As there, no brief asks for `from` and nothing refuses it.
Fix: one more refusal inside the loop of `criticFields`. It needs a new branch, but no new function, state or write path. OLD:

```go
// criticFields refuses a performer's draft that fills a field a critic's step writes.
func (d Story) criticFields(batch []Draft) error {
	for _, draft := range batch {
```

NEW:

```go
// criticFields refuses a performer's draft that fills a field a critic's step writes, or rests on a critic's finding: the
// cascade would withdraw it when a critic revises that finding.
func (d Story) criticFields(batch []Draft) error {
	seen := index(d.Rows)
	for _, draft := range batch {
		for _, id := range draft.From {
			if seen.byID[id].Text("mark") != "" {
				return fmt.Errorf("from: %s is a critic's finding, and this row would be withdrawn when a critic settles it; leave it out of from, and say what you did about it in a findings row whose about is %s", id, id)
			}
		}
```

Test, `record_test.go::TestMayWrite`. After the `check :=` line:

```go
	rests := []record.Draft{data("checks", fields{"level": "unit"})}
	rests[0].From = []string{marked}
```

and the row `{"a performer's row resting on a finding", false, "", rests, "from: " + marked},`.
The Lead records the added refusal beside the table of 4.3, since the spec does not have it.

**F2. A critic's stale drops an open finding with no mark that settles it (fix, not blocking; `edit.go:126-127`; settled point 3).**
Run: `MayWrite(FND-1, nil, critic)` gives nil; after `Stale` there are 0 live findings. `open` and `unsettled` of 4.4 read live rows only, so the finding would be neither open, nor travelling, nor a debt. The stale would also withdraw any older row that rests on it.
No row of the 1.5 table is broken to the letter. Broken are 1.2 ("still open until a critic marks it") and E9 ("settled by its own id"). Nothing is lost by refusing: a critic ends its own mistaken finding by revising the mark, which is the only road 5.4 offers.
Fix, one condition and the text. OLD: `if other || found && !marked {` NEW: `if other || found && (!marked || len(batch) == 0) {`
OLD, the end of the refusal: `revise only a row that has a mark"` NEW: `revise only a row that has a mark, and end a finding by revising its mark, never with stale"`
Test row in `TestMayWrite`: `{"a critic's stale of a marked row", true, marked, nil, critics},`.

**F3. The door on `stale` and `revise` is not held by any test (fix, not blocking; `record_cli.go:84` and `:130`).**
Two mutants survived: the `stale` refusal ignored, and `""` passed for `got["id"]` in `writeRecord`. `TestRecordByACritic` drives `add` alone, so the CLI could stop guarding existing rows and stay green.
Fix, `record_cli_test.go::TestRecordByACritic`. Before `s, err := openStore(root)`:

```go
	invoke(t, root, 0, append(add, batch(t, `{"rows":[{"section":"findings","fields":{"text":"plain"}}]}`))...)
```

Before the last `invoke`:

```go
	for _, verb := range [][]string{{"revise", "--file", marked}, {"stale", "--reason", "r"}} {
		args := append([]string{"record", verb[0], "--task", id, "--id", "FND-1"}, verb[1:]...)
		if got := invoke(t, root, 1, args...); !strings.Contains(got, "a critic changes nothing") {
			t.Error("a critic's", verb[0], "of a row with no mark:", got)
		}
	}
```

## For the second half

- **S1.** `story_gate.go:317`, `storyBlock`: 4.3 asks it to pass over marked rows (E16), and the dispatch's list of second-half files omits this file. Add `|| row.Text("mark") != ""` to the condition. Judge there one input of E7: an older story whose first-stage targets row carries a `mark` its performer wrote would lose its target list.
- **S2.** `Stage.doors`, `walkStages` (a missing `critic` brief row) and `leaves` (`SectionForm(name, false)`, `story_brief.go:184`) still wait. Until `doors` changes, a cell `G3.C` is refused, which is the safe side.
- **S3.** Its DoD greps `func TestCriticRounds`, `func TestCriticSilent` and `func TestCriticAtReport`, or the three `mechanisms.json` rows stay false.
- **S4.** Its tests build on F1: the stub performer names a finding in `about`, never in `from`.

## Verdict lines

settled 1, both performer refusals said: fit -- the two do not contradict, and one call shows everything to correct
settled 2, a performer's own older marked row: fit -- 4.3 as written; not a dead end, a new `findings` row is open to it and `storyBlock` takes the newest
settled 3, a critic's stale of a marked row: fit_with_fixes -- F2
settled 4, `gatePairs` needs one `critic_read` row: fit -- the spec adds the pair to this list and the floor is that list's existing rule; one cell still removes a critic, and all three cells `none` with the rows in place loads (the shipped state now)
settled 5, `record.Add` does not refuse critic fields: fit -- no other production road: `record.Add`, `Revise` and `Stale` are called only in `record_cli.go`, all behind `MayWrite`; `AddTool` (`story_rows.go:168,171`) cannot write `findings` (`writerDoor`); a hand edit fails the digest
settled 6, mechanisms rows name tests not yet written: fit -- for a half, since no critic is handed; a defect if the node is accepted without S3
`MayWrite`, performer side: blocker -- F1; a mark, a revise and a stale of a marked row are refused, an answer by `about` passes
`MayWrite`, critic side: fit_with_fixes -- F2; an empty marker, a wrong section, a fifth word, a missing mark and a `from` are refused
empty batch and unknown row id: fit -- add and revise refuse an empty list before `MayWrite`; an unknown id reaches `Revise` or `Stale`, which refuse it
who is a critic: fit -- only from the `stage_start` in flight; absent, 0 or not a number is a performer
nothing written on a refusal: fit -- `MayWrite` stands before every write; the test compares the record before and after
`ask` refusal: fit -- the text of 4.3, after `askingStage`; the performer still asks
schema and form: fit -- `critic` on a field only (mutant killed); closed list for a critic, field hidden from a performer
gate rows and `fix_rounds`: fit -- values as 4.1; absent, negative and misplaced are refused
`mechanisms.json`: fit -- three rows, words as 4.1; `size_ratchet.py` exit 0
story in flight: fit -- no enum, and load judges neither the known words nor the critic writer, so an older mark opens
golden: fit -- compared by value: six briefs lose the same four lines and nothing else
fit to the spec (Q1): fit_with_fixes -- S1 is the one line of 4.3 left out
silent points (Q2): blocker -- F1; F2
seams (Q3): fit -- additive; no row reordered, the gate rows are last
tests (Q5): fit_with_fixes -- F3; expected values come from the spec; no duplicate row; this diff adds 126 Go test lines to 95 product lines, the branch 4935 to 5063, so 128 lines are left for the second half's margin
refusal doors: fit -- each names a row or a command its reader may write; the critic's gets the missing word in F2
DUPLICATION AND CONSISTENCY (Q6): fit -- none found: grepped readers of `Writer`, `Known`, `mark` and the callers of `askingStage`; `index`, `Text`, `Load`, `Family` are reused; `performerAsking` and `criticsRow` repeat nothing. `edit.go` holds the largest share, 40 code lines
CODE QUALITY (Q7): fit -- no function near 60 lines, nesting at most 3, also after F1; the 90 lines are 73 of Go code and 17 of comment
hygiene (Q8): fit -- gofmt and vet clean
ratchets (Q9): fit -- `gate_rules` 10 to 13 and three mechanism rows, reason: this node; no other raise. The branch is not on origin, so no CI run was read
judgment in code (Q11): fit -- code compares marks and writers, never a finding's content
architecture (Q10): fit -- the message names the 1.5 invariants; the writer of the four fields is here, their readers come with the second half
VARIETY: fit -- no unknown value stops a stage; a refused word is told to go into `text`
one road (Q12): fit -- no language, runner, project or host name in the diff; no new allow row or `default_of`
factory node: fit -- `project differs:`, `free agent:` and the harness answer stand in 1.6; nothing here depends on a harness
free request: fit -- its rows never carry `critic`; its briefs are untouched

class completeness: writers walked: `Add`, `AddTool`, `Revise`, `Stale`, the cascade in both directions (critic to performer F1, performer to critic already refused), a hand edit. Sibling guard `errFactoryRow`: still reached by a performer; a critic is refused earlier. Readers of `Writer`: `fields.go:28,192,216`, `story_brief.go:180` ask for `tool` only, rightly. `Known`: `schema.go` and `MayWrite`. Leftover: a row written before this change that already rests on a marked row can still be withdrawn; no critic wrote such marks, accepted under E7.

otherwise: mark -- `critical`: refused with the list, the word goes to `text`; writer of a field -- `robot`: the package is refused; step's `critic` -- a word instead of a number: a performer, the safe side; `fix_rounds` -- null: refused on a critic row; row id -- FND-99: refused by `Revise` or `Stale`; a critic with a question -- a finding; a late performer still writing while a critic is in flight -- refused, nothing lost silently, though the text addresses a critic; a performer resting on a finding -- F1.

replacement texts: F1, F2, F3 re-read in place and run together in a scratch clone: `./tools/record` and `./cmd/factory` green, and both surviving mutants then fail `TestRecordByACritic`. Inputs traced: performer add with and without `from`, answer by `about`, critic add, revise, stale, unknown id. S1 re-read, not run.

## Trail

Read whole: the critic spec, its plan review, the Go diff; `record/{edit,fields,history,story,record}.go`, `rows/schema.go`, `record_cli.go`, TESTING.md. In part: `storage.go`, `due.go`, `ask.go`, `story.go`, `story_gate.go`, `rows.go`, `walk_check_test.go`, `RULES.md` (doors, otherwise), the decisions LD-18 to LD-28. Not opened: the frame spec.
- Scratch clone of 133dcbb5, status clean: `go test ./tools/record ./tools/pages_check ./tools/rows ./cmd/factory` ok for all four; `./tools/free -run 'TestAskByACritic|TestStoryBriefs'` ok. `exit_check` and the wider free set are the builder's run, not repeated.
- `grep -rnE 'record\.(Add|AddTool|Revise|Stale|MayWrite|Load)\(|storyrecord\....'` outside tests: 9 calls; the positive control is that it finds the known `AddTool` pair and `record_cli.go`.
- Probes, `mutate_once.py --root <clone>`, each with a green control: `stale` refusal ignored `outcome: survived`; revise id emptied `outcome: survived`; a section with writer `critic` allowed: killed at `schema_test.go:72`.
- The two cascade runs of F1 and F2: a throwaway test in the clone, removed after.
- Builder's worktree at the end: status clean.
