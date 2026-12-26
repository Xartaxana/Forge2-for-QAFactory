# Re-review: the fix round of the story's critic, first half (t-11116PEF, 133dcbb5..b05e3ff8)

Verdict: fit_with_fixes (0 blocking, 1 not blocking: R1). F1, F2 and F3 are done as prescribed and do what their findings ask.

## Findings

**R1. For a finding a critic has already revised, the refusal sends the performer to a row id the record refuses (fix, not blocking; `factory/tools/record/edit.go:146`, sibling `:162`).**
Surface: the door named by the refusal, for a superseded row. FND-1 `open` was revised by a critic to FND-7 `fixed`. Run:

```
from FND-1  | MayWrite: from: FND-1 is a critic's finding, ... in a findings row whose about is FND-1
about FND-1 | Add: refused: row 1: about: expected about; door: check record-schema.yaml and use existing references
about FND-7 | Add: [FND-8]
```

`about` takes live rows only (`fields.go:64-70, 84`), so the named door fails, against 1.5 "The door a refusal names is usable". The gap comes from the text the first review prescribed, not from the builder. Not blocking: nothing is lost or wrongly written, and `record load` shows the newer row. `criticsRow` has the same end and the same gap on a performer's revise or stale of FND-1, so both change together.

Fix, the same ending in both strings (lines 146 and 162). OLD: `findings row whose about is %s", id, id)` NEW: `findings row whose about is %s, or the row that replaced it", id, id)`
The spec's 4.3, the second and third performer rows: OLD `in a findings row whose about is <id>"` NEW `in a findings row whose about is <id>, or the row that replaced it"`. No test changes: `TestMayWrite` compares other words of both texts.

## Verdict lines

F1: fit_with_fixes -- the prescribed code, comment and test row, letter for letter; a performer's add or revise whose `from` names a marked row is refused, so no new row can be withdrawn by a critic's revise; R1 is the text for a superseded row
F2: fit -- a critic's stale of a marked, unmarked or superseded row is refused; its revise of a marked row passes; the ending of the text is the prescribed one
F3: fit -- `stale` and `revise` are driven through the CLI on an unmarked row; the mutant with the revise id emptied dies here; the ignored `stale` refusal is the builder's run
superseded row that had a mark (the builder's note): fit -- refusing is right: without the branch `Add` refuses the same row ("name a live row id"), so no legal input is lost; only the door's words need R1
border, what the diff adds beyond the prescribed: fit -- nothing: no function, state or write path; one loop with one refusal, one condition, two texts, test rows
spec edit of 4.3: fit_with_fixes -- the third performer row and the critic row give the code's two refusals word for word, `<id>` and `<the list>` standing for the values, and the paragraph names the true reason; R1 changes both places. "A stale of any row" leaves out an unknown id, which `Stale` refuses, as the paragraph above the table says
tests (Q5): fit -- one row per new behaviour, no duplicate; red-before lines are assertion failures; three mutants killed
duplication and code quality (Q6, Q7): fit -- `index` and `Text` reused; nesting 3, `criticFields` 16 lines; the new comment is true
VARIETY: fit -- an unknown id is not judged here and gets the words of `Add`, `Revise` or `Stale`
one road (Q12): fit -- no language, runner, project or host name in the diff
factory node: fit -- the fix changes none of the three answers of 1.6
ratchets (Q9): fit -- no row added or raised; no CI run was read

class completeness: the cascade both ways. Critic to performer: an explicit `from` is refused (F1). An edge the code derives from a field (`history.go`, `primaryRefs`) goes to requirements, checks, runs, evidence or a launch only; the schema types those fields, so none can reach a finding. A chain through a middle row needs a first row resting on a marked one, now refused. Performer to critic: a critic's `from` is refused, unchanged. The stale verb: F2. Refusal texts naming `about`: three, lines 146 and 162 in R1; line 151 names no id and is right.

otherwise: empty `from` -- passes, row written; an id the record lacks -- `MayWrite` passes, `Add` refuses with "name a live row id"; an unmarked row -- passes, written; an id of the same batch -- passes, written, and cannot be marked, since a performer's mark is refused; several drafts with the bad one second -- the whole batch refused, nothing written; a superseded marked row -- refused, R1; a mark written by a performer in an older story -- treated as a critic's, as settled point 2 of the first review; a critic that wants to drop its own mistake -- revise the mark, the refusal says so.

replacement texts: R1 re-read; not re-read: none. The code half was run in a scratch clone: `./tools/record` and `./cmd/factory` ok, gofmt clean. Inputs: live and superseded marked row in `from`, performer's revise of a superseded row.

## Trail

Read: the first verdict, the fix diff, the diff of the critic spec; `edit.go` and `history.go` whole; `fields.go`, `record_cli.go`, `record-schema.yaml` and the critic spec (1.5 to 4.3) in part.
- Scratch clone at b05e3ff8, status clean: `go test ./tools/record ./cmd/factory` ok, ok; `go vet` and `gofmt -l` print nothing.
- Probes, `mutate_once.py --root <clone>`, each control green: F1 condition disabled, `TestMayWrite` "want "from: FND-1", got <nil>", `outcome: killed`; F2 condition dropped, `TestMayWrite` "want "a critic changes nothing", got <nil>", `outcome: killed`; revise id emptied in `writeRecord`, `TestRecordByACritic` "exit 0: ["FND-2"]", `outcome: killed`.
- The edge runs above: a throwaway test in the clone, removed after; clone and builder's worktree clean at the end.
- Not re-run: `go_checks.py cognitive` and `staticcheck` (the builder's 0 findings).
