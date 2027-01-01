# Plan review, fourth and last round: the person's lasting no and yes (A39), t-11796JKZ

Spec at 4d7b1948e, N1 read whole. **Overall: blocker**: 2 blocking findings, both in one text of N1 (`part_lasting`); 3 that do not block. failure_class: `spec`. None of N1's code has a finding. Both blockers have an exact text below, run on a scratch copy, with no new design; whether they go in without a fifth round is for the Architect and the owner to say.

- N1: blocker -- J1 (breaks A and C), J2 (breaks A); J3, J5 do not block
- N2: fit -- H3's case is in the code; walked by reading, with N1's block run on an allow before a cut deny
- N3: fit_with_fixes -- J4

Neither blocker is a new class: both come from one reply being handed to a stage twice (W1 of the respec brief), met this time together with a second answer.

Standing questions:

- Q1 fit to the answer: blocker -- A (J1, J2), C (J1). B, D, E, F hold
- Q2 silent points go the safe way: blocker -- J2
- Q3 seams: fit -- P3b, P3c, P3d untouched
- Q4 class completeness: fit_with_fixes -- J4, a twin of `part_answer` left out
- Q5 tests: fit -- six rows, each at a door
- Q6 duplication: fit -- none found: one home for the commands, `writtenNotes` reused; grepped `Cited(`, `writtenNotes(`
- Q7 code quality: fit -- none found: vet clean, functions short
- Q10 VARIETY: fit -- an unknown stand, branch or request state is kept or read as "not open"
- Q12 one road: fit_with_fixes -- J4
- factory node: fit -- `project differs:`, `free agent:` and the harness answer stand
- otherwise: blocker -- cases tried: no and named lift in one turn (J1); a yes heard again after it was taken back (J2); a taking back nobody heard (J3)
- volume: fit -- N1 and N2 add 232 nonblank code lines (measured) against about 132 test lines (estimate); 0 of either on the branch

class completeness: walked `part_answer`, `part_said_midwork`, the list reply (`withList`), returns and cut turns, `part_acts`, `part_acts_unread`, `part_acts_last`, gate and saver, `free_execute`, `free_final`, `free_onboard`, `story_report`, both craft pages. Neighbours: two answers in one turn, one answer in two turns, an older row for the same act, a sibling request.

## Findings

**J1. Blocks. A lift the person gave to the very question that named the no is not carried out.** Surface: two replies in one turn. `part_lasting` says a lift ends the row "when the question named that no", and then: "When replies handed to you together say a no and a yes to one act, their order decides nothing: end no row". The second sentence has no exception for the first.

It is the ordinary road:
1. While a step works the person adds "never restart qa". `said` prints it; the step stores `denied.restart qa`.
2. The request needs the restart, so the step asks, as `part_acts` orders: "You said never to restart qa. Restart it from now on?" Reply: "yes, from now on you may".
3. `next` hands both in one turn, since printing by `said` does not count as handed (`late`, `partition`).

Run (`TestZZNoThenNamedLiftOneTurn`): the brief holds both replies and the sentence twice. By it the row stays, and they are asked again in the next request. Section 5 does not list it. C lets such an answer lift; its "wherever else" begins after that. Safe side, but their word does not reach the store.

Old, once in the spec: `their order decides nothing: end no row, store what is missing of the two, and name both in your last message; the no holds.` New:

> their order decides nothing. First end the row of each no that the yes lifts by the rule above (its question named that no, or the reply names it); any other yes ends no row. Then run the status command again and store what is missing of the two, a no by its count of replies and lines. Where a no then stands beside a yes, name both in your last message: the no holds. When such replies say a yes for good and its taking back, and neither is done yet, store the yes, then end it and each other `allowed` row they take back, on the answer that takes it back, and name both: they are asked again when it is needed.

**J2. Blocks. A yes that was taken back comes back, with no mistake by any stage.** Surface: one reply in two turns, beside an older row. The yes is stored only when "no live `allowed` row holds it", so a yes said beside an older one leaves no line under its own answer, and the count cannot tell that it was dealt with.

1. An old request left `allowed.restart qa`.
2. In the reply to the final list (answer 1): "as always, you may restart qa from now on". Not stored: a live row holds it.
3. The step asks something; answer 2: "ask me each time from now on". The old row is ended.
4. The gate returns the step. Its brief holds answer 1 again (`withList` puts the list reply into every later brief of that step) and not answer 2.

Run (`TestZZListReplyAgain`): in step 4 the status shows 0 lines kept from answer 1 and no `allowed` row is live. By the text the yes is stored again, and the command takes it. The next request acts without asking. This is H2's outcome on the unsafe side; the print shows it only afterwards.

- Old `only when their own words reach beyond this request and no live `allowed` row holds it: factory`, new `only when their own words reach beyond this request, even beside another answer's `allowed` row: factory`.
- Old `the same stale command, with the id of that `allowed` row.`, new `the same stale command, with the id of that `allowed` row, once for each row whose act they take back.`

**J3. Fix before merge, not blocking (N1). A taking back that every stage missed is passed over in silence.** `part_acts_last` says of what it does not carry out: "they are asked again when it is needed". For a missed taking back that is false: the `allowed` row stays live and nobody asks. E forbids ending it there, so it must be named. Old `A yes that nobody stored you do not store, and in this look you end no row: they are asked again when it is needed.` New:

> A yes that nobody stored you do not store: they are asked again when it is needed. In this look you end no row either: when a reply lifts a no or takes back a yes, and that row is still live with no line above for that reply, name the row in words in your last message, say that it still stands, and that they can say it again in any request.

**J4. Fix before merge, not blocking (N3). One page still tells stages to keep a permission as a row.** `factory/craft/questions-to-person.md`, "Where their answer acts". N1 drops "a permission" from the same list in `part_answer`; this twin keeps it, two sentences before 3b's new text says the opposite. A text row of a permission is refused by nobody. Add to 3b: old `a rule, a permission, a setting), write that row`, new `a rule, a setting), write that row` (one hit).

**J5. Fix before merge, not blocking (N1, section 5 and 2.2).** Limits (2) and (3) say less than happens, and one limit is not on the safe side.
- Old `**Known limits, each on the safe side.**`, new `**Known limits, each on the safe side but (5).**`
- Old `(2) A missed no that another answer lifted is stored at the end (invariant E).`, new `(2) A no that was missed, or not stored since another row held it, and that another answer lifted, is stored at the end or when its reply is handed again (invariant E).`
- Old `(3) Words passed and then the list closed with `stop` are handed to nobody`, new `(3) Words passed and then, before `next`, the request stopped or its list closed are handed to nobody`.
- After (4) add: `(5) A yes taken back that every stage missed leaves its `allowed` row live: the last stage names it, and they can say it again.`
- After the known limits, since the first file has almost no room left under its cap, two walks more:

> **Two walks beside the eleven of 2.2.** (12) A no (1) heard at work and stored; the same step asks, naming it; a lift (2); both handed in one turn: the row is ended, a yes stored, the no not stored again, for one reply has one line. (13) An old yes; a yes again (1); "ask me each time" (2); reply 1 handed once more: both yes rows are ended, and reply 1 shows its line, so nothing is stored.

replacement texts: J1 to J5 re-read; not re-read: none. J1 to J3 were put into a scratch copy: they render, and the suite gives the same single red. Their commands were run (`TestZZFixedOrders`): no and named lift; the same with a second no in answer 1 (stored: two replies, one line); two yes rows taken back, answer 1 still shown. Walked by reading: a no and a yes that names no no (both stored, nothing ended); an older no lifted while a new no stands beside it (the new one is stored and holds); a yes and its taking back both new, in either order (both rows end). Not measured: a model's behaviour over any of these texts.

## The walks, the forks, H1 to H6

- Architect's walks: no, lift, no again; the reply added later; the missed no beside a yes; the sibling's no; the taking back in a story; the lift, then stop: each right when every answer has its own turn. The double hearing: right for one answer alone; J1 and J2 when a second answer comes between.
- F6 keeps A to C. F7 keeps them: what cannot be read is not open. F8 keeps them, and is what makes J1's text work: a count needs no order.
- Limits (1), (2), (4) are truly on the safe side; (3) too, as far as the stop's print shows such words as not taken in (read).
- H1: (a) closed by F8; (b) stays by the Architect's choice (E); (c) closed. H2: closed when heard; open in J2, and in J3 when missed. H3: closed in N1 and N2. H4, H5: closed. H6: accepted, by E.
- Residual, no change asked: a sibling ends the named no before the lift arrives, the person then says no again, and the lift is handed a second time; a stage could end the new no. The print names it.

## Spot-checks

- The Lead's "green but for one test": reproduced on my copy; the red is `ask_test.go:98`, the unfilled slot `lasting`.
- `lead-1/base` equals `factory/` in the checkout; HEAD is 0 commits behind `origin/main`.
- The Lead left a checker's brief out: run, both checkers of the test story hold the block, and only the report step can hold the last look.
- N3: 18 old texts counted by script, each found where the spec says.

probe: none -- a plan gate; every experiment ran on scratch copies.

## Trail

- Read: the answer, the three spec files, both briefs, the three reviews, `factory/RULES.md`, `forge/project/ROLES.md` (critic, Worker duties). Of the frame spec only the headings and a grep for the invariants: N1's invariant table was not checked against it.
- Code: the whole diff `base` to `w` but for `assignments.yaml`, whose rows were read rendered; `ask.go`, `next.go`, `run.go`, `state.go`, `save.go`, `free.go`, `stop.go`, `knowledge.go`, `cli.go` in part; `answers.go` whole.
- Experiments: `/tmp/claude-0/-home-user-Forge2-for-QAFactory/e7d1e38c-953e-5140-9188-221e6402413f/scratchpad/t-11796JKZ-1`: `w` (as written), `f` (with J1 to J3), `fix.py`, `tools/free/zz_critic_test.go` in both. `go test ./free -run ZZ -v`: all pass. `go test ./...` in each: one FAIL, the test above.
