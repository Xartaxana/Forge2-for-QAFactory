# Code review: story road, node A2, the walk (t-11216JHC, of t-11208JHC)

Judged at 89ccae561 against part A sections 1 to 5, 7, 9, A2. F1, F2 and F3 block; one patch mends all: `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11216JHC-1/fix.diff` (sha256 0b1057d4bc3a...).

## Verdict

node A2 (the walk): blocker -- an answer reaches the step after the person's consent (F1); one wrong page id ends the story (F2); failure_class: spec, both; fit with the patch
story.md and its code.map row: blocker -- one false sentence (F3); the map row is right
fit to the spec (Q1): fit_with_fixes -- as written, but sections 4 and 5 disagree (F1)
silent points (Q2): fit_with_fixes -- questions 1 and 2 below
seams (Q3): fit -- additive
class completeness: walked callers of the changed functions, refusals of `next` past a gate (only F2 cannot be lifted), free-request.md, knowledge.md, craft-pages.md (nothing became false)
tests (Q5): fit_with_fixes -- F4, F5
duplication and consistency (Q6): fit_with_fixes -- question 3, F5; `go-clone` 0 findings
code quality (Q7): fit_with_fixes -- F6; cognitive, vet, staticcheck 0 findings
one road (Q12): fit -- entered by the rows' keys; no `"story` in non-test Go of `tools/free`
factory node: fit -- `project differs:` and `free agent:` answered in part A section 9; no harness read
otherwise: blocker -- tried: unknown, empty and gone flow, page 0, 9, x, checker 0, 9, record unread: each has its door; an unknown added page has none (F2)
architecture (Q10): fit_with_fixes -- the commits name no AR number; VARIETY: F2 stops a stage on an unknown value
ratchets (Q9), line ends (Q8): fit
replacement texts: patch and spec lines re-read, code run; not re-read: none

## Findings

**F1. `next.go:135`: the person agrees before their answer is taken in. Blocks.** Run: the step asks "Which tax?", the person answers while it works, `next`. The stop opens on the old list; `go_on`; only then the step gets the answer, adds a requirement, and the person is stopped again. `said` had promised "the stage gets it when it ends". It happens with a good form too. Patch: `asked(st, k, first)`; at a stop only a question still **open** waits for the gate.

**F2. `flow.go:97`: an added page the index lacks ends the request. Blocks.** Run: `added_pages` names page `nope`; the gate returns it once, then writes a debt; the person says `go_on`; `next`: `brief: page nope of ...: is missing`, every time. No step is in flight, so the record's writer refuses and sends back to `next`; only `stop` is left. Patch: such a page is left out, the debt stands.

**F3. `story.md`, "Your agreement holds". Blocks.** Run: the plan step replaced the agreed REQ-1; the second stop says nothing of it. Patch: "before the work goes past the stop", and that a later change opens no stop. Added: `without` at the first stop drops the second too; an early answer goes to the step first; F2's page.

**F4. Three places no row would catch. Fix before merge.** `p < 1` in `saidPart` (page 0 would panic), `TestsProduct: true` (the tester's part on runs), `held` in `flowSlots` (which replies a brief counts). Rows for the first two are in the patch. The third is not written; it would only misprint "not taken in".

**F5. One fixture twice. Fix before merge.** `stopWorld` beside `addRows`; the git set-up in `tracked` and `flowWorld`; `refused` beside `refusedWith`. Patched.

**F6. Slots nobody reads. Fix before merge.** `id` and `checker` of `flowSlots`: part C leaves both out on purpose. Cut.

## The four questions

1. **Section 5 is right**, for a reply that is already there. The person then agrees to a list that holds it, and the one return stays for the form. Section 4 is right for a question still open: form first, then one message with both.
2. **Right, all three.** Bare `--page`: a free checker's reply always names its checker. An unknown checker number: the plan's gate names it, and a page read by the other checker is better than a lost one. `known: none` is true, with the way on.
3. **Yes.** `planOf` and `storyPlan` each loaded the record and called `flowPlan`. In the patch `storyPlan` alone fills the plan. `portions`, `parts` and `turns` do different work.
4. One sentence false (F3), one missing (`without`). The rest holds against runs or code.

## Pieces, least useful first

| piece | nonblank lines | lost without it | becomes |
|---|---|---|---|
| slots `id`, `checker` | 3 | nothing | 0, patched |
| `handOut`: replies checked again for a flow | 4 | nothing: the next part was refused without them | 0, patched |
| `planOf`, `loadStory`, `flowPlan`, `storyPlan` | 53 | the plan of a flow | 36 with F2's fix, patched |
| first `asked` at a stop | 5 | F1 | 3, and 3 in `ask.go`, patched |
| `asksRecord` | 7 | a checker's row shipped with no asks passes unseen | 1, if A6's walk test holds it; not patched |
| part and count in `status` | 6 | the person sees "testing" through three parts | keep |
| `returnDue` and stubs | 19 | A4's place | A4 decides |
| `knownFlow` | 18 | a mistyped word starts an ordinary request | keep |
| `core`: file names in place of read pages | 24 | about 25,000 tokens a later brief (spec's estimate) | keep |
| `saidPart`, `saidStep` | 68 | a step's reply cannot be given | keep |
| `turns`, `replyIn`, `partText`, `flowSlots`, `onlyNamed` | 106 | parts and briefs; most of `replyIn` is old | keep |

**Total: 24 code lines net**, both fixes included; tests one line fewer, with one new row and two new checks. `asksRecord` would add 6. About 2,519 against 2,300: this node does not close the gap of 219.

Spec lines to change with the patch (owner: the Lead): part A sections 4 and 5, "leaves out its first `asked`" becomes "leaves it out while a question of the step is open"; section 4, `flowPlan` becomes `storyPlan`, slots `id` and `checker` go; section 9, "`added_pages` page with no file" becomes "left out; the debt names it".

## Edges, by run

Real `factory free` commands of an installed package, with the story rows, rule T6 and its line in `due.go` (A6), and a stand-in for `factory record` (N4) added.

- Whole story, start to `done`, with one returned step and a report cut and handed again: walks, with the patch too.
- A cut before every row each `next` wrote: 27 cuts, the same rows each time; again with the patch.
- A question open beside a stop, form failing: one return, then one message with both.
- A ceiling between two parts: `go_on` hands part 2. Night, comparison, `without`: stops carried, no print.

## Trail

- DoD run in a clean clone: ok (42.7 s). With the patch: whole `./tools/free` once, ok (195 s); after its last two cuts (slots, `handOut`) only the flow, stop, story, ask, said, reply, checker and page tests, ok (54 s).
- Red before: `an answer before the stop` and `added pages` fail on the old code.
- F4 is by reading. My mistake: three runs of `mutate_once.py` named a test prefix, all ended `invalid` at the control, and the cap counts them.
- Not checked: CI (`gh` finds no host in my clone), the builder's `similar:` and `friction:` lines (not given).

probe: none -- the cap of three runs was spent with no mutant run
