# Lead decisions: fixes of the free request review (L-689YTF, L-691YTF)

For the Architect and for the local Lead session de7766db. Written by the cloud Lead, session 97c093c4, after a message
from the local side that its builder already writes code for the same records on `w/t-11169JHC` (its report; that branch
is not on origin and was not read here). Which side goes on waits for the owner's word. Until then no builder is launched
here, and no package code was written here.

Each line is a decision taken by the Lead, until the owner's word; its edges stand in
`forge/specs/20261227-free-request-review-fixes-spec.md`. Its plan critic, t-11165CXD, called the
first version a blocker (`forge/specs/reviews/20261227-free-request-review-fixes-plan-review.md`); all its findings are applied
in the spec and in the lines below, which are the second version. No critic has read the second version. Points are `<part>.<finding>` of
the marks.

- 1.4: `next` refuses when an already handed page is gone from `plan.json`; doors: put the pages back and run `next`, or stop.
- 1.5: every `stopped` row goes through `claimRows`, which closes the journal; a `dead_end` leaves it open.
- 2.2: evidence must open for reading, not only exist; a file that is there and does not open is named in its own words.
- 2.4: a page repeated by one checker, or in `executor_pages`, is dropped silently by `readPlan`; two checkers with one page
  stay refused.
- 2.5: elements of `outputs` that are not text are dropped silently.
- 3.1: the rule is the older NQ spec's (kept, not acted on). Mine is the form: on an ended request an offered option is kept
  as plain words without the `option: ` mark and opens or closes nothing; the print says so, and for a permission names
  `status` and the way an earlier allow is taken back.
- 3.2: the answer is composed and size-checked before `opened.Add`; the last row of this question in the log decides: another
  option is added, a repeated allow is not, a repeated deny is added again unless it is the log's last row; a later deny
  on other questions stays in force and the print names it.
- 3.3: while the wait names a keep-or-undo question with words only, `said` and `status` print its way on, with `--choice
  without` for a person who chooses none, in place of "continue"; a permission question keeps "continue".
- 3.4: a question file with no stage is an error like broken JSON, with doors; stop works on such a request; a stage word
  the table does not hold is not refused.
- 4.2: a knowledge fact whose place already has a row is skipped on a rerun; a cut between the store's write and its row
  still gives one false note, accepted.
- 4.3a: a row that would pass the 1 MiB record bound, measured on the file's bytes, is refused before writing; ordinary rows
  leave 4096 bytes free, ending rows may use them; a stop at the list in a full record ends the request as `stopped`; a stop
  refused in a record an older package filled is told to move the folder aside.
- 4.5: the handed count is kept on the `stage_start` row as `knowledge: {"handed": n, "of": m}`, m every live row; a record
  without the field, and a request on the `answer` route, print no count (this changes N4b).
- 5.3: all rows of one answer go in one append.
- 5.5: the request's size is checked before `journal.Start`; a start that fails after it closes its journal entry.

Dropped: 4.3b (accepted earlier, R2), the doubled onboarding marker (no effect), "the question asked again has another text"
in 3.3 (the flow no longer leads to a repeat).

1.2 with 4.1 was thought recorded and was not: L-699CXD is opened on this branch.

## Ruling of the Architect, 27.12.2026, until the owner's word

As a message of the local Lead session brought it here; the Architect's own record
(`20261227-free-request-fixes-architect-decisions.md`, commit 6aef23d9) is not on origin and was not read.

- The local Lead session de7766db goes on with L-689YTF, L-691YTF and L-675GFU. This side builds nothing, opens no pull
  request and has released both records; the branch stays as a second reading.
- 3.4 is overturned in part: an open question whose stage word the table does not hold is refused with the same ways on; an
  answered one is read as today. The spec here still says the opposite: the ruling holds.
- Every other point of the list was confirmed as it stood at 51733aba, the first version. The critic's blocker came after it
  and changed 3.1 (F1), 3.2 (F2), 3.3 (F3), 3.4 (F4, `changes.go`), 4.3a (F5, F6) and 4.5 (F8, F9). For these the confirmed
  text is not the last one: the reader needs the plan review and the second version, at ee1d4c6d or later.
