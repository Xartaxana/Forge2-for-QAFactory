# Plan re-review: the story's four places, version 2 (t-11807CWD, L-767CWD)

Spec: `forge/specs/20261231-story-four-places-spec.md` at 17927e0b2, sha256 `dead721c0c28`. No code exists; nothing was run but reads.

story-four-places plan v2: fit_with_fixes -- 0 blocking; 9 fixes to take into the text before the build (N1-N8, N10), 1 in section 5 (N9)

## F1 to F13

- F1: closed in the brief's sense, not on the page: N3
- F2: closed; two words of the bullet: N6
- F3: closed for doubt and place; its last sentence overshoots: N1
- F4: closed; one `otherwise:` answer is not what the text says: N2
- F5: closed; wording and list: N9
- F6: closed
- F7: closed in substance; the words have no antecedent there: N7
- F8: closed
- F9: closed in 3a; 3b opens the same hole: N5
- F10, F11, F12: closed
- F13: closed; one more reader: N10

## New findings (all: fix before merge)

**N1. `part_ask`, last sentence (from F3). High.** "What may be changed, sent or reached is only what was allowed for that very thing" makes everything forbidden unless allowed. The same brief says the opposite twice: `part_safety` calls "an edit the asked-for work needs" and the testing's own steps free, and `part_ask` says "Where changes are allowed, write without asking", where an allow is a pattern. Input: `docs/**` allowed, a new `docs/x.md`: by this sentence one asks again, the very fault section 2 mends. Also "Such a question" ties the documents to doubtful cases only. Replace the last two sentences:
> A question about behaviour names the documents you looked in. A permission is no such rule: leave to change, send or reach one thing is not leave for another that its words do not cover.

**N2. 4e, 4f against `otherwise:`. Medium.** The spec says a set pause of another kind stays when named; 4e says each stands "only where something must stay or must not come". Input: a pause between calls because the server limits them. Not blocking: the tester may answer the finding with why. In 4e:
> Each stands only where something must stay or must not come, or for a need other than waiting (a limit on calls, say); before what must come, wait for that thing itself. Name each that stays with what it watches for, or with that need.

In 4f the bracket becomes:
> (no such pause: the short step of a loop that looks for the thing itself, or one with a named need other than waiting, a limit on calls say)

**N3. 1d and `requirements.md` (from F1). Medium.** In place 1d reads "never several joined in one, whether it is new or changed", that is, "no matter whether". Take it out of there and put after "what later steps do with the result.":
> Whether they are new or changed is said once in `understanding` for all alike, and in a row only where one differs; a behaviour that holds everywhere is still a requirement.

The page's new line has no such guard ("what is the same for all" fits a behaviour or a damage), and its Outcome and How checked still ask newness of each, which brings the 114 sentences back. The line becomes:
> When nearly all are new or changed alike, that is said once, beside the list, and in an entry only where it differs.

Outcome, "whether it is new or changed." gets ", said there or once for all alike". How checked:
> Is each requirement one verifiable statement, its source quoted as written, with the damage if it is broken, and is it said, there or once for all alike, whether it is new or changed?

**N4. 1b. Medium.** It follows "the place the request or the person gives, else the project's own practice", and names one exception only (one file). Input: a project that keeps requirements in `docs/req/`: the last sentence sends them beside the report, against the spec's `project differs:`. Replace the opening:
> Where the request, the person or the project gives the requirements no place, they get a file of their own beside the report, also when the request names the report alone, unless the person asks for one file: that list is long and the report names it.

**N5. 3a, 3b. Medium.** 3b tells the tester to add the row with no guard: the plan leaves a folder with product code out, the tester adds it, and changed code there is no longer asked about. 3b, second half:
> when the request wants them elsewhere and no row names it, add one, `doc` `evidence`, for a folder of these alone, never one that holds product code.

Place: after 1b and 3a the old "Where nobody has allowed writing there yet" points at the evidence folder. Put both after "the second reader asks for it.".

**N6. 4a. Medium.** "One the person named" is wider than `main` in both plans ("named as mattering most"): ten screens named in a free request would be ten main parts. "Drawn, listed or hidden" leaves out a part with no screen. Write "(one the person named as mattering most, else the one the rest leans on)" and "what is drawn, listed, hidden or answered there".

**N7. 4d, the `send_back` list. Low.** "No such test" follows "an assert hides another" and points at nothing. Replace:
> when no test sees the ordinary path of a `main` target at the place itself and no row says why,

**N8. `automate.md`, neighbours of 4a. Low.** Outcome and the disposition bullet say a walk by hand "needs no reason"; 4a now wants one. Outcome: "which needs no reason, save at a main place no test sees;". Bullet: "walked by the agent, which needs no reason (save at a main place no test sees), unless".

**N9. Section 5 only. Low.** "One the request sets holds" is followed by "lack of time alone is no reason": with a limit set, it is one. Second sentence:
> Short of such a limit, lack of time is no reason to leave a target or a check undone.

The list of who keeps the minutes leaves out `free_onboard` and `free_final`; the code comment needs both.

**N10. Readers. Low.** `docs/story.md` says of the report step "it changes no other step's rows"; 1c has it revise a `delivery` row (the code allows it). Add "but the place of a result". In `trace_test.go` the later `d.Chain()[1]` moves down a line too, not only `want`.

## Edges asked

1. Above.
2. N1, N3, N7, N9 come from the first review's words; N2, N4, N5, N6 from the author's or from both together.
3. Every anchor stands exactly once (counted by script). Misread in place: 1d (N3), 1b and 3a (N5), 4d (N7). 4b, 4c, 1c, step 6, the questions page: read well.
4. 4a agrees with the four reasons: the test's reason is the later work likely to break it; with none, the check stays by hand with why, and the reader does not turn it back. A free request that wants no tests owes none: "nobody said otherwise", and How checked takes that as the reason.
5. Not yet: N1.
6. Two files: 1b, 1c and step 6 agree. One file by the person's wish: the list is a part of the report, and step 6 prints over that part alone. One file by the plan's mistake: 1c parts them. A place of the project's own: N4.

Siblings: `test-code.md` "no sleep, no hard-coded time" agrees with 4e. `part_final_again` sends to step 6 and `part_check_return` keeps "One you do not agree with stays": no change needed. `free_plan` has the same `main` as the story (N6).

## Section 5 on its own

fit_with_fixes -- N9. It can wait: no other section leans on it. Dropping the slot from three rows breaks nothing: `flow.go::onlyNamed` drops a slot the row does not name.

## Verdict lines

- one road: fit_with_fixes -- N6 (a part with no screen)
- factory node: fit_with_fixes -- harness, `project differs:`, `free agent:` answered; N4 makes the second true
- otherwise: fit_with_fixes -- tried: a pause for a call limit (N2), a requirements place of the project's own (N4), a doubtful reply (asked), an unknown `delivery` word (kept), a request with no tests (owes none)
- VARIETY: fit -- no unknown value stops a stage
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- N3, N8
- tests: fit -- about 14 test lines to 14 of code (estimates; the branch is not cut, so 0 on both sides)
- class completeness: axes walked: briefs, turn texts, pages with Outcome and How checked, docs, free road; leftovers: none
- replacement texts: N1-N10 re-read; N1, N2 (4f), N4, N7 and the page line of N3 set in place by script, the rest by eye; not re-read: none
- probe: none -- plan gate, no code

## Trail

- Read: the spec and its diff, the first review, rows 36, 63-69, 19, 71-73, 80, 81, 84, 85, `automate.md`, `report.md`, `story.md`, `story_gate.go`; in part `requirements.md`, `questions-to-person.md`, `test-code.md`, `trace.go`, `trace_test.go`, `flow.go`, `run.go`, `edit.go`, `RULES.md`; `FACTORY.md` by search only.
- `run.go`: `part_safety` and `part_ask` end the same brief. `edit.go::own`: `delivery` may be revised by the report step.
- Search for "minutes" over all rows: ten performers carry the slot, seven of them the story's sentence.
- Not re-measured: the numbers of the run, taken from the first review.
