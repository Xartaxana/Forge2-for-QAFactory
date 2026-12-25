# Re-review: the applied rule texts (t-10998AQF)

Reviewed: commit dcbd5f62 (base origin/main 1d5c06ff), against the six replacement texts of `20261225-t-10998AQF-rule-texts-review.md`. No finding blocks.

B1: fit -- byte for byte, right after "Each fix carries file:line"; answers finding 1 (an added sentence has its questions, a correction is read again, "none" has a form)
B2-1: fit_with_fixes -- byte for byte, in place; answers findings 2 and 3, but "never cut for the count" collides with a fix round that is ordered to cut rows (finding 1 below, does not block)
B2-2: fit -- byte for byte, in place; answers finding 4 (tests already on the branch count, the case has no unsourced numbers)
B2-3: fit -- byte for byte, in place; answers finding 4 (a fresh branch with 0 code lines is no conflict: "the code the branch will carry")
B2d: fit -- both replacements byte for byte, in place; answers finding 5, the bullet has one unit, the branch
B3: fit_with_fixes -- byte for byte, right after "Two failed attempts on one tier"; answers finding 6, but the closing pointer leaves out a section that also settles the question (finding 2 below, does not block)
fork: fit -- consistent with forge/TESTING.md item 5: the limit is not lifted, the row is reported (as a question) and the dispatcher decides before the branch is accepted; only who takes the row out changes
sums: fit -- recounted on dcbd5f62: rules_worker 47,257 of 50,000, rules_coordinator 62,217 of 63,187; with the two fixes below 47,293 and 62,239
replacement texts: 1, 2 re-read; not re-read: none
class completeness: the bullets before and after each applied text, plus every line on volume and rejects in the role files and COORDINATOR.md; two neighbours collide (findings 1, 2)
probe: none -- rule texts, no code

## Findings

Both come from the first review's own texts, not from the Lead's application.

**1. `.claude/agents/builder.md:9` (B2-1). Fix in this round, does not block.**
The text: "a test on the branch before your dispatch is never cut for the count". The neighbours: critic.md, "A branch over the volume rule is a finding that names the rows to cut", and COORDINATOR.md Acceptance, "A fix round runs in a FRESH worker".
Scenario: the critic names two rows to cut; the fix round goes to a fresh builder; for it those rows stood on the branch before its dispatch, so its role text forbids the ordered cut. It returns a conflict (a lost round) or leaves the branch over the limit.

OLD (once in the file, 69 bytes): `a test on the branch before your dispatch is never cut for the count,`
NEW (105 bytes, +36):

```
a test on the branch before your dispatch is never cut for the count unless the dispatch orders that cut,
```

Re-read in place, against the same questions: a builder still cuts nobody's tests on its own; the ordered cut passes; the next clause (a DoD-named row, a defect's row 1) is untouched.

**2. `forge/COORDINATOR.md:53` (B3). Fix in this round, does not block.**
The text: whether a critic reads the fixed text "is settled by Acceptance and Critic gate". A third section settles it too: Delegation and roles, "A spec that changes the meaning of a field, condition or gate has ... its text read by a critic as a plan (a spec edit between attempts is a spec like any other)".
Scenario: a blocker on a draft that changes a gate's meaning, fixes that leave the architecture alone. Critic gate alone says the Lead checks them; Delegation and roles asks for a critic. A Lead who follows the pointer accepts without one.

OLD (once in the file, 41 bytes): `is settled by Acceptance and Critic gate.`
NEW (63 bytes, +22):

```
is settled by Acceptance, Critic gate and Delegation and roles.
```

Re-read in place: it still permits nothing and restates no rule; the three names are section headings of the file.

## Seam and class notes

- B1 and its neighbours: the new verdict line needs no new section, and the review order below it stands.
- B2-1 and critic.md "Judge the report's `tests not written:`": the last listed row goes first, so the stronger rows stay. Consistent.
- B3 and the lines on rejects (`converging`, `last round`, two rejects with `failure_class: spec`, Typed facts): none contradicts it; `journal.py` takes the four causes the text relies on.
- fork: until the answer the branch may stand over the limit. That is a pending question, not an accepted state.
- DUPLICATION AND CONSISTENCY: none found beyond findings 1 and 2. CODE QUALITY, VARIETY, one road, factory node, otherwise: n/a, forge rule texts, no code.

## Spot-checks

- Byte comparison: each file rebuilt from origin/main plus the review's blocks at the draft's OLD strings and anchors equals the file at dcbd5f62, whole. So nothing else changed in the four files either. Each OLD and anchor stood exactly once.
- `rules-applied.diff` equals `git show dcbd5f62`.
- `refs.py check` and `rule_cuts.py`, re-run on the commit: as the Lead attached. `ci.py` not re-run; taken from the Lead's layer.
- Not proven: no live run of a role on these texts.

## Trail

Read: the diff, the first review, the draft, TESTING.md, builder.md and designer.md whole; critic.md Review form and the volume lines; COORDINATOR.md Acceptance (fix rounds on), Critic gate, Escalation, and its lines on rejects and volume; `journal.py` lines on `cause`.

```
review [650, 1000, 219, 88, 87, 586]
.claude/agents/critic.md expected==applied True bytes 18127
forge/COORDINATOR.md expected==applied True bytes 56149
.claude/agents/builder.md expected==applied True bytes 10725
.claude/agents/designer.md expected==applied True bytes 8017
rules_worker: 47257 bytes (ceiling 50000)
rules_coordinator: 62217 bytes (ceiling 63187)
refs: green
cuts: 0 fragments, 0 ids gone, 0 covered
```
