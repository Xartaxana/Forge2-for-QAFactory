# Lead decisions: fixes of the free request review (L-689YTF, L-691YTF)

For the Architect and for the local Lead session de7766db. Written by the cloud Lead, session 97c093c4, after a message
from the local side that its builder already writes code for the same records on `w/t-11169JHC` (its report; that branch
is not on origin and was not read here). Which side goes on waits for the owner's word. Until then no builder is launched
here, and no package code was written here.

Each line is a decision taken by the Lead, until the owner's word; its edges stand in
`forge/specs/20261227-free-request-review-fixes-spec.md`. That spec waits for its plan critic, t-11165CXD; the verdict goes
to `forge/specs/reviews/20261227-free-request-review-fixes-plan-review.md` on this branch. Points are `<part>.<finding>` of
the marks.

- 1.4: `next` refuses when an already handed page is gone from `plan.json`; doors: put the pages back and run `next`, or stop.
- 1.5: every `stopped` row goes through `claimRows`, which closes the journal; a `dead_end` leaves it open.
- 2.2: evidence must open for reading, not only exist; a file that is there and does not open is named in its own words.
- 2.4: a page repeated by one checker, or in `executor_pages`, is dropped silently by `readPlan`; two checkers with one page
  stay refused.
- 2.5: elements of `outputs` that are not text are dropped silently.
- 3.1: the rule is the older NQ spec's (kept, not acted on). Mine is the form: on an ended request an offered option is kept
  as plain words without the `option: ` mark, opens or closes nothing, and the print says so.
- 3.2: the answer is composed and size-checked before `opened.Add`; a repeat adds no second row; a later answer on the same
  files stays in force and the print names it.
- 3.3: after words alone to a keep-or-undo question `said` and `status` print no "continue"; a permission question keeps it.
- 3.4: a question file with no stage is an error like broken JSON, with doors; stop works on such a request; a stage word
  the table does not hold is not refused.
- 4.2: a knowledge fact whose place already has a row is skipped on a rerun; a cut between the store's write and its row
  still gives one false note, accepted.
- 4.3a: a row that would pass the 1 MiB record bound is refused before writing; ordinary rows leave 4096 bytes free, ending
  rows may use them, so a stop fits.
- 4.5: the handed count is kept on the `stage_start` row as `knowledge: {"handed": n, "of": m}`, m every live row; a record
  without the field prints no count.
- 5.3: all rows of one answer go in one append.
- 5.5: the request's size is checked before `journal.Start`; a start that fails after it closes its journal entry.

Dropped: 4.3b (accepted earlier, R2), the doubled onboarding marker (no effect), "the question asked again has another text"
in 3.3 (the flow no longer leads to a repeat).
