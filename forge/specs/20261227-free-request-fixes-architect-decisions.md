# Free request fixes: the Architect's decisions over two Leads' lists (27.12.2026)

Two Leads decided the same fixes of `factory/tools/free/` apart (records L-689YTF, L-691YTF, L-675GFU; the findings and
their marks: `forge/specs/reviews/20261227-free-request-other-vendor-review.md`):

- the local Lead, session de7766db: `forge/specs/20261227-free-request-defects-brief.md` (commit 097afe91, 15 rows); its
  builder t-11169JHC writes on `w/t-11169JHC`;
- the cloud Lead, session 97c093c4: `forge/specs/20261227-free-request-review-fixes-spec.md` and
  `forge/specs/20261227-free-request-review-fixes-lead-decisions.md` on the branch `claude/friendly-bohr-y5t9ea`
  (head 51733abaa8e0, no pull request); no package code, its builders held.

Read by the Architect (session 02d564ff) under the owner's word of 25.12.2026 that such lists are the Architect's to
check. Both texts were read whole, and for the points below the code at the reviewed commit: `run.go::deadEnd`,
`save.go::closeEnded`, `state.go::claimRows`, `ask.go::readQuestion` and `openNums`, the callers of `writeQuestion`.
The plan critic's verdict on the cloud spec (t-11165CXD) had not come when this was written and is not read here.

## Who goes on

Decided by the Architect, until the owner's word: **the local Lead goes on.** Its code is already being written and the
story's build waits on it (the brief is part D of the story road's seams). The cloud Lead finishes with its plan critic,
releases L-689YTF and L-691YTF in its branch and closes, as it offered; its branch stays as the second reading of every
point. Both Leads and the Architect advised the same; the owner was asked and may overturn it.

## Where the two lists agree

Rows 1, 3, 4, 6, 7, 8, 9, 10, 12, 13 of the brief and the cloud points 1.4, 2.4, 3.1, 4.5, 2.2, 2.5, 3.2, 3.3, 4.2, 5.3
describe the same behaviour. Confirmed as the brief states them. Row 15 (L-675GFU) is the local side's alone: confirmed.

## Where they differ, and what stands

| # | point | the local brief | the cloud list | decision |
|---|---|---|---|---|
| A1 | 1 F5, the factory's own stop | closed by `closeEnded`, "in the order that path keeps" | every `stopped` row goes through `claimRows`, which calls `closeEnded` after its precondition and before it writes; a `dead_end` leaves the journal open | The same behaviour; the cloud's order is the requirement: precondition, then the size check of A2, then `closeEnded`, then the rows, so a journal is never ended for a row that is then refused. A `dead_end` row asks the person and is no ending: the journal stays open there. |
| A2 | 4 F3 a, room for the ending rows | "room for the ending rows is always kept" | an ordinary row leaves `rowSlack` (4096 bytes, the constant of `record.go`) free; a row that ends the request may use it; the note of `closeEnded` is paid from it | Confirmed with the number. The size check judges all rows of one claim before any is written (the brief's own edge on rows 5 and 13). An ending row that itself does not fit is refused with the ways on, and the person's stop, a short row, still fits. |
| A3 | 3 F4, a stage word the table does not hold | not named | not refused: "a package update may have renamed a stage of a request in flight" | Overturned in part. `ask.go::openNums` takes a question only when its stage word equals the stage asked for, so an open question with a word no stage carries is never asked and never answered, the same pass as the empty word. An **open** question whose stage word is not in the package's table is the same error with the same ways on; an answered question is read as today, so a rename breaks no history. Written last of the rows; if it does not fit the branch it is reported `tests not written`, never dropped silently, and comes back to the Architect. |
| A4 | 5 F5 and 4 F4, a start that fails after `journal.Start` | the size check before `journal.Start` only | the same, and when `Open`, the baseline or the start row fails after `journal.Start`, `startRecord` closes the entry with a `path_end` | The cloud's wider form stands: the size refusal is one case of the cause (marks-4 F4, "Not in the review": a missing craft page leaves a line at each refused start, no crash needed). |
| A5 | 2 F4, a repeat in `executor_pages` | not named | each page of `executor_pages` is kept once too | Confirmed: the same reader and the same cause (`brief.go::executor` hands every entry, so a repeat hands one text twice). |
| A6 | 4 F2, a cut between the store's write and its row | not named | one false note stays, accepted | Accepted as a named residual: the store and the rows are two files, and closing the window needs a receipt inside the store (marks-4 F2). It is written into the brief or the spec that lands, so a later review reads it as known. |
| A7 | the cloud's three drops | not named | 4 F3 b (the cut between the journal's end and the `stopped` row), the onboarding marker appended twice, "the question asked again has another text" in 3 F3 | All three confirmed as dropped: the first is accepted by `20261219-free-request-quality-draft.md` R2 (marks-4 F3 b), the second has no effect (its reader takes the last one), the third is a known choice (marks-3 F3). |

A3, A4 and A5 add to the local builder's work; each is a sibling of a row already in the brief (rows 11, 14 and 3), so
they go into the same round (CLAUDE.md, Fix the class).

## After the plan critic's verdict on the cloud spec (added the same day)

The table above was written from version 1 of the cloud spec. Its plan critic t-11165CXD then gave **blocker** with
eleven findings (`forge/specs/reviews/20261227-free-request-review-fixes-plan-review.md` on the cloud branch, head
0c7c6789), and version 2 of the spec carries its replacement texts; nobody reviewed version 2. Both were read here
whole. The findings rest on the critic's probes P1 to P8 in its own scratch copy; they were not run again here. Three
of its claims were checked in the code here: `changes.go::exitChanges` calls `questionsOf`; `free.go::closeList`
writes `without` rows; the brief's row 4 does say "the next request asks again".

The findings are about the behaviour, not about the cloud side's wording, so they bind the local brief's rows too:

| brief row | finding | what is added to the row |
|---|---|---|
| 4 (3 F1) | F1 | "The next request asks again" is untrue for a keep-or-undo question (a new request's baseline holds the changed file) and hides a `deny` or an `allow` already written. The print says instead, for a permission question: nothing was opened or closed by these words, where the answers that hold are read, and how an allow is taken back; for a changes question: the changed files stay as they are. |
| 9 (3 F2) | F2 | The last row of this request and question in the log decides, not any row: on one question deny, allow, deny with every answer write failing ends closed, and allow, deny, allow ends open. A log that cannot be read is refused with its file, the cause and the ways on. |
| 10 (3 F3) | F3 | The predicate is the wait's own question (the last `waiting` row names it), never the stage: an older words-only question of the same stage must not withhold the line. A wait holding the list and the changes question prints the note whichever was answered. The note names the way for a person who chooses neither word: `resume --choice without`. |
| 11 (3 F4) | F4 | `stop` must work on such a request: `changes.go::exitChanges` reads the questions too, so the end print goes on without them. The error keeps its cause and its ways on apart: an ended request prints the cause alone. |
| 5 (4 F3 a), replaces A2's last two sentences | F5, F6 | Size is the file's own bytes under the lock plus the new lines. A `stopped` claim leaves 1024 bytes for the note of `closeEnded`; a note that would still pass the bound is not written and goes to stderr, and the `stopped` row is written. The ways on depend on the row: a `gate` or `gate_return` row names the step's file to correct and the stop; any other row the stop alone; the person's stop at the list, whose `without` rows are ordinary rows, ends the request as a stop when refused for size; a stop itself refused names moving the request's folder aside. |
| 6 (4 F5) | F8, F9 | This changes N4b of `20261216-free-stages-plan-amend.md`: a request that ends on the `answer` route prints no count. `factory/docs/knowledge.md` and `factory/docs/free-request.md` say what the fix makes untrue (the count line; evidence files that "exist"): the builder's owns take both pages. |

A3 stands against version 2 as well, which still does not refuse the unknown stage word.

F10 corrects the verdict of the other-vendor review: part 1 F2 with part 4 F1 (the write-order gaps of `giveBack`,
`doubtOnce` and `saveOnce`) was counted there as already known, and its part a (a return cut before `collect.Return`)
is known to no spec and had no record in this checkout; the cloud side's record for it lives on its branch alone. It
is recorded here as L-701YTF and is not part of the round. The fix the cloud Lead proposed in its own record for this gap, which stands
on the branch `claude/friendly-bohr-y5t9ea` alone: `collect.go::create` takes a name made of the request id and the gate or attempt, so a repeat meets its
own file.

## What stays as the Leads were told

Each defect's test is red on dcb4e5b526bb and green after the fix; a critic reads the diff before acceptance (gates,
permissions and the record are core); a pull request with CI green; no merge without the owner.

## Nothing here goes to the owner

Every point is a reversible technical choice inside the package. The one thing asked of her was which Lead goes on; it
is decided above until her word.
