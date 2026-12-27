# Second review: story road, node A2 (t-11228JHC, of t-11208JHC)

Judged: `c89cc61aa..2b72fa623`, and the part A lines of 7bf1cc8f1. Nothing blocks. Three texts need a fix before the merge: one sentence of `story.md` (patch `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11228JHC-1/fix2.diff`, no code line added or removed) and two places of part A.

## F1 to F6

- **F1 closed**, `ask.go:715`, `next.go:135`. Run: an answer given while the step worked goes to the step first, then one stop. Left: N1, a text.
- **F2 closed**, `flow.go:83`. Run: three unknown pages on three steps, a good one beside two of them. Old code: `page nope ... is missing` at the second step. New: the good page is handed, the walk reaches `done`. The gate reads the record itself (`story_gate.go`, `askAddedPages`), so it still names the page.
- **F3 closed**, `story.md`, the two stops. The new words about a later change and `without` hold.
- **F4 closed** for the two rows asked for: page 0 and `## Runs`, both in `flow_test.go`. The third (`held`) was never asked for.
- **F5 closed**: `stopWorld` uses `addRows`, `repository` is one function, `refused` uses `refusedWith`.
- **F6 closed in code**, not in part A: N2.

## Verdict

node A2, this round: fit_with_fixes -- N1 to N3, texts only; failure_class: none blocks (the three are spec)
replyNote (2b72fa623): fit -- prints what the old lines printed; whole roads compared, see the trail
story.md: fit_with_fixes -- N1; the other changed sentences hold
part A sections 4, 5, 9: fit_with_fixes -- N1, N2, N3; the row of section 9 holds (only `story_plan` may write `added_pages`)
fit to the spec (Q1): fit_with_fixes -- the code does what section 5 orders; section 4 is behind the code
silent points (Q2): fit -- an unknown page is dropped from the hand-out, never from the gate or the debt
seams (Q3): fit
class completeness: walked all callers of `asked` (`gateHanded`, `gate`, `changes`), readers of `r.added` (`parts` alone), of `ExecutorPages` and `Checks` (`brief.go`, `save.go`, `stageGroups`, `handOut`, `holds`), of `planOf` (`exitChanges`, `closeList`, `saidPart`); one neighbour found, N1
tests (Q5): fit -- three probes killed; the branch's tests grow by no line (36 added, 37 removed)
duplication and consistency (Q6): fit -- none found: grep `story.Load`, `newRunner(`, `flowPlan`, `loadStory`; `storyPlan` alone fills the plan
code quality (Q7): fit -- `replyNote` is one short function, its name true
ratchets (Q9), line ends (Q8): fit -- no ratchet row in the diff; LF before and after
architecture (Q10), VARIETY: fit -- no AR number named, as in the first round; an unknown page no longer stops a stage
one road (Q12): fit -- the new branches ask `st.Stop` and `st.Flow`, no flow's word
factory node: fit -- answers of section 9 unchanged; no harness read
otherwise: fit -- tried: unknown page (dropped, debt), one answer beside an open question (N1, nothing lost), `without` there (answer still delivered), unread record (refused, nothing written)
CI run 52156963682 on 2b72fa623: only `go-dead` is red, 26 functions, all in `tools/record` and `story_gate.go`; `all-green` is red through it
replacement texts: N1, N2, N3 re-read; not re-read: none

## Findings

**N1. An early answer does not always go first. Fix before merge, does not block.** Run: the step asks two questions, the person answers one while it works, `next`. The stop and the second question open; the first answer reaches the step only after the person's `go_on`; it adds a requirement, and the person is stopped again. `story.md` says "an answer given before the stop goes to the step first", and section 5 says "the person agrees to a list that holds it". Nothing is lost and the consent does not hold for the new row.

The code is right to wait: if it delivered at once, a person who answers two questions one by one at a stop would start a step turn after the first. So the texts change.

- `story.md`: in the patch.
- Part A section 5, after "the person agrees to a list that holds it.": "Beside a question still open its answer turn comes after the stop, and the stop opens again if the list no longer stands."

**N2. Part A section 4 still lists the slots `id` and `checker`. Fix before merge, does not block.** The code no longer fills them (`flow.go:175-176`). A performer row written by that line would fail at its brief: `RenderBrief` refuses a slot nobody fills. Part C names neither today. The text becomes: "`targets` (one line a target: name, weight), and the shared `runs` and `need`."

**N3. Part A section 4 still gives `handOut` the flow's check. Fix before merge, does not block.** `next.go:297` runs it for a free request alone, over `r.plan.Checks`. Take `handOut` out of the list "take their count and names from `parts`". The other sentence becomes: "`hand` prints its "Before that, give the reply" line under the same condition, never at a return, an answer turn or a cut. `handOut` checks all replies before the last brief of a free request alone: a flow's next part is not handed without them."

Owner of N2, N3 and the section 5 line: the Lead.

## Pieces, changed rows only

| piece | first review | now |
|---|---|---|
| slots `id`, `checker`; the second check in `handOut` | 7 lines | gone |
| `planOf`, `loadStory`, `flowPlan`, `storyPlan` | 53 lines | `planOf`, `storyPlan`; one load, one filler |
| first `asked` at a stop | 5 lines | one case in `asked`, one argument |

Code of the round: 49 nonblank lines added, 69 removed, comments included. `asksRecord` waits for A6, as the first review said.

## Edges, by run

Old (`c89cc61aa`) and new code, the same scenarios.

| edge | result |
|---|---|
| answer before the stop / still open / one of each | step first / one message with both / N1 |
| one of each, then `without` | both open ones carried, the answer still goes to the step |
| a stop on a free request's row | the table is refused: "belong to a row of a flow only" |
| record unread | `planOf` gives the refusal with both doors; `next` refuses, nothing written (test `a record unread`) |
| last stage of a free request, a checker's reply gone | the same refusal in old and new, with the `said` command |

## Trail

- Read: both commits, `flow.go`, `stop.go`, `story_gate.go` whole; `next.go`, `run.go`, `ask.go` around every caller; part A sections 4 to 10.
- `replyNote`: the prints of `next` in old and new code compared (95 logged blocks, row lists included), over eight stub roads of the free request, a checker cut at each page, a flow with a part, a last part, a cut, a return, an answer turn, both checkers. The only difference is F1's own case. "Before that" stands 14 times in each.
- Probes, `mutate_once.py`, control green each time: `case first:` in `asked`: killed (`an answer before the stop`); the index filter in `storyPlan`: killed (`added pages`); `replyDue` turned over in `replyNote`: killed (`TestFlowWalkFromStartToDone`).
- Final run on the clean clone, my scenarios removed: `go vet`, then `go test ./tools/free -run 'Flow|Stop|Said|Page|Checker|Next|Walk'`: ok, 123.3 s.
- By reading only: that the two F4 rows fail without their code. Not checked: the builder's `similar:` and `friction:` lines (not given).
