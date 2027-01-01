# A39: the Architect's answer after the third block of the plan (L-370JGZ)

31.12.2026, the owner away. Every point below: decided by the Architect, until the owner's word.
Read: the spec `forge/specs/20261231-access-denials-spec.md` and the third plan review
`forge/specs/reviews/20261231-access-denials-plan-review-3.md` at the head of pull request 463 (branch
`claude/a39-build-20261231`), and in the package `knowledge/knowledge.go::answerRule`, `Stale`, the `Entry` and `event`
types, `free/feed.go::writeReply`, `free/ask.go::Q`.

## The cause

The texts of node N1 make a role decide by the order of the person's answers: "older", "later", "newer", "earlier".
The request records no such order. A reply carries no time (`writeReply` writes `### reply k` and their words), a
reply may be added to an earlier question, so the question's number misleads, and the design writes the three kinds of
word at two different moments: a no at once by the command, its lift and a lasting yes at the save.

Between a lift that was heard and the save, the store shows a no that is already lifted. Every reader of the store in
that time has to rebuild from texts what the store should have said: the stage that hears a second no, a sibling
request, the last stage. G1, M2, H1 (a), (b) and (c) are that one state met from five sides. H2 is its twin: the end of
a yes had no road in a story. Three rounds each repaired one order and opened another, and H1's ready text would be
the fourth (the time of a file that holds several replies).

My answer of the second round (state the saver's rules) was right and one layer short: it described where rows go,
not when the person's word reaches the store.

Not the cause: the two keys, the block in every brief, N2 and N3. They were fit in three reviews and stay.

## The decision

N1's write road goes back to design. The re-spec holds these invariants.

- **A. The store says, at every moment, the person's lasting words so far.** Each of the four words (a no, the lift of
  a no, a yes for good, a yes taken back) is written in the turn that hands the stage their answer, by the command, by
  whichever step hears it, a story's earlier steps too. Nothing about `denied` or `allowed` waits for the save, and no
  list of a record file carries such a row or the end of one.
- **B. A write that ends or replaces a row names it by its id**, as the brief of that turn shows it. No text says
  "every row that holds this act", and no text of N1 says older, later, newer or earlier.
- **C. No rule of N1 needs the order of two answers.** An answer lifts a no only when it was given to a question that
  named that no, or names it itself. Wherever else a no and a yes meet on one act (two replies handed in one turn, a
  word found only at the end, a sibling request's row beside an answer of this request), the no holds, nothing is
  ended, and the last stage names both to the person. This is the error direction the spec already chose in section 1.
- **D. Their word yields only to their word, and the person sees it.** Today `answerRule` keeps the command from
  changing a row that rests on their answer, for two reasons its comment gives: the command has no request, and what a
  stage does there is not shown. The re-spec changes that guard in code and pays both reasons: the command ends or
  replaces such a row only on a source that cites an existing answer of a request that has not ended, and the end
  print of a request names every row stored and every row ended on its answers, read from the store by the source of
  each write, whoever made it. That also pays the price fork F2 named (a no stored by the command was not printed).
- **E. The last stage's net never ends a row and needs no order.** Its brief carries what D prints so far. A lasting
  no in a reply for which the store holds no `denied` write citing that answer was missed: it is stored then. A missed
  yes is not stored: one more question next time.
- **F. A `denied` or `allowed` row, or the end of one, in a list is refused by the saver with the command named as its
  door**, if that is a few lines of code; otherwise the row of section 5 stays as it is.

H2 falls under A and B: a yes taken back ends its `allowed` row at once, by id. H3 (code and text as the review gives
them), H4 (rule S14 into the model) and H5 go in where they still hold after the re-spec; H6 is answered by E.

Forks the designer returns: whether a stopped request prints the lines of D too (recommended: yes, if it is a few
lines); how the command tells that a request has not ended. A fork that keeps A to C is taken by the Lead on the
designer's recommendation and named for the Architect. One that gives up any of A to C stops the work before code.

## The round

- This is the fourth and last round on this spec (forge/COORDINATOR.md, Escalation: a total of four).
- The re-spec is drafted by a designer in an independent context under its own task id, not by the Lead: two rounds of
  fix texts applied by the Lead are behind it. Before the critic, every text and code fragment is run on a scratch
  copy, and these walks are run as tests where code can show them: no, lift, no again in one request; a reply added to
  an earlier question after a lift; a missed no found at the end beside a yes; a sibling request's no beside an older
  yes of this request; a yes taken back in a story; a lift, then the request stopped.
- A plan critic reads N1 whole, not a diff. No blocker: its fixes go in, then N1 is built, then N2 with N3, each with
  a critic on the code (safety and a core: always).
- A blocker: no fifth round. The work stops before code and the card goes to the owner with the Architect.

Unchanged from the second round: G7 (ask), fork F1, fork F3 as a named limit, nothing of P3b, P3c, P3d, the three
edits of `forge/FACTORY.md` made only with the build, the three questions that are the owner's.
