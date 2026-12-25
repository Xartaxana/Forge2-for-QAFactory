# Third review of the story flow's frame plan, v3: the changed paragraphs only (t-10979CWD)

Plan gate on the diff f73d11cf..b229ee70 of forge/specs/20261224-story-flow-frame-plan.md, against R1 to R9 of t-10971CWD. "The branch" is w/story-flow at 779925c7. Fixes are proposals; the decision stays the Architect's.

## Verdict

frame plan v3: blocker -- six of nine fixed; three sentences still send S1 and S2 the wrong way (X1 to X3)
failure_class: spec
1 findings R1 to R9: blocker -- R1 and R2 fixed in part, R8 fixed with one wrong sentence, the rest fixed
2 contradictions: blocker -- X1 (F2 and the S1 row against spine 2), X2 (Success against spine 4, the thin rule and the shipped mode), X3 (`otherwise:` against FACTORY.md section 4); none with W-608LOQ; W-533PKP is quoted rightly but has no road
3 can the five work: fit_with_fixes -- P, C and D yes; S1 after X1, S2 after X2 and X3
one road: blocker -- X1: one reader or two is again said both ways
factory node: fit -- `project differs:`, `free agent:` and the harness answer stand
VARIETY: blocker -- X3: an unforeseen answer is discarded
otherwise: blocker -- cases tried: "approve, but drop check 3" at a stop (lost, X3); a bug-or-not question in comparison mode (no road, X2); a second request on one ticket (held); a change that cannot be read (held)
DUPLICATION AND CONSISTENCY: blocker -- X1
CODE QUALITY: n/a -- no code
tests: n/a -- no code and no test
class completeness: walked -- every changed sentence against spine, parts table, forks and order; the class is "a ruling changed in one place and left in another"
probe: none -- a plan gate, no new behaviour

## R1 to R9

- R1: fixed in part -- spine 2 and the "Frozen now" paragraph are right; F2 and the S1 row keep the old ruling (X1).
- R2: fixed in part -- the key, the same seeded build, the same set of bugs and the story's choice are in Success; the mode's exception has no mechanism and no owner (X2).
- R3, R4, R5, R6, R7, R9: fixed -- "Thin and later" (it omits the road X2 needs); spine 3; What stands, the sections paragraph and Shared files; F6; the "Rules of FACTORY.md" paragraph; the budget paragraph.
- R8: fixed, but the new `otherwise:` has a wrong clause (X3).

## Findings that block

**X1. The old ruling still stands in two places (S1).** Spine 2: each table has its own fields, the free table and its reader stay, only the leader's view is one. F2 still says "Two tables, one row form, one reader". The S1 row of the parts table still says "the two tables' one row form and the story's rows".
- F2, change to: "Two tables, each with its own fields and reader; the leader reads both into one stage type (W-608LOQ; B1, R1)."
- S1 row, change to: "the one stage type the leader reads both tables into, and the story's rows".

**X2. Her answer cannot reach a factory run (S2, D).** Success passes a bug-or-not question to the owner and returns her answer, in comparison mode. In the shipped mode `ask.go::asked` closes every open question as `carried` when the asking stage ends, and `partition` never hands on a reply to a carried question. Input: the factory asks about the kind-2 seed, she answers yes. Output: no later stage sees it, while the free agent gets its answer. Spine 4 ("in comparison and night nobody is asked") and the thin rule ("every stop ... later") tell S2 to build nothing here; no part is named.
- Add to "Thin and later", after "the seeds and their key.": "Also thin, and S2's: in the story's comparison mode a bug-or-not question holds no work and is not closed as carried; the operator passes it on, the answer recorded by `said` goes into the next brief, and one unanswered by the report is named there; a free request's comparison mode is unchanged."
- Add to spine 4, after "nobody is asked and the state is named": "(one exception, the bug-or-not question: Success)".
- Or, cheaper: her answers go to the judge only, for both arms, and Success says so.

**X3. Free words at a stop are thrown away (S2).** The last paragraph of Parts, writers and seams says "an answer at a stop outside the closed options is no answer and the stop stands". FACTORY.md section 4 says otherwise: free words never pass a gate, but the executor of the asking stage reads them and assigns a kind (an option, edits, go back, stop, a remark). By the frame, "approve, but drop check 3" is lost; factory/RULES.md (Every choice has an otherwise) forbids that.
- Change to: "free words at a stop never pass it, but are kept and read by the asking stage's executor as an option, edits, going back, a stop or a remark; where they seem to approve, one question asks again".

## Findings that do not block (same edit)

- X4. Success, "kept from the runs": L-404PKP also keeps the seed from the operator, and Order makes the Lead the operator. A key or patch in D's draft would be read by her. Change to: "kept from the runs and from their operator; D's draft names the kinds only, and a seed writer who is not the Lead writes the patches and the key" (the card A27 already asks for this).
- X5. Success, "until her word D proposes one": add "and no run starts without her word" (A27: no fallback story is measured).
- X6. Spine 3 rules a second request "never a continuation", while the branch's record header has a field `follows` (refused today by `storage.go::checkHeader`), and no field for the ticket. S1's take-back list should say `follows` is dropped and the ticket field added.

## Answer to question 3

Not quite: P, C and D can go on; S1 needs X1. The single missing sentence is X2's: how the owner's bug-or-not answer enters a comparison run. X3 replaces a wrong one.

## Spot-checks

- `rows.go::checkRouteStages`, `record/storage.go::openFile`: as the plan says.
- Tool-only sections, by a script over `record-schema.yaml`: the five the plan names.
- Negative, `knowledge_writes` in the branch's Go files: 0 hits; control, `"runs"` over the same files: found.
- The quotes of W-533PKP (less its leading "4") and W-608LOQ match.

## Trail

- Read: the diff, plan v3, the second verdict, the two words, L-404PKP; in part FACTORY.md sections 4 and 5, the card A27, architect-queue-5; the branch's `rows.go`, `storage.go`, `story.go` and data files; the main checkout's `free/ask.go`, `mode.go`.
- Commands: `git diff f73d11cf b229ee70 -- <plan>`; `words.py show <id>`. No test, no probe.
