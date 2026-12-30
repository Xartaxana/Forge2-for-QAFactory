# Code and text review of draft J, the trap run before phase 5 (t-11090RIL, commit 2102079e)

the commit as a whole: blocker -- one text defect blocks (F1); the code is right; F2 to F8 are small and belong to the same round
failure_class: spec (F1 is the draft's own sentence, placed by the builder as written)

## Verdict lines
- (a) `mailbox()` and `page_of()`: fit_with_fixes -- 36 shapes played, no short list `saved` from any catcher that reports its whole `total`; the docstring names too few limits (F3)
- (b) texts against R2 to R7: blocker -- every replacement is in place as written; one sentence contradicts section 4 (F1), and hand-back places are missing (F4, F5)
- (b) the seam: fit_with_fixes -- no open path to an arm's name through what the first judge's dispatch names; one can open where N4b's own report has no place (F4)
- (b) T3 with an unread mailbox: fit -- never a pass; an emptied mailbox is not named (F3)
- (c) `note=`: fit_with_fixes -- text in F6
- (d) the impostor: fit_with_fixes -- within the run's assumptions; one docstring sentence (F3)
- (e) tests (Q5): fit_with_fixes -- the duplicate-ID guard survives its mutant (F2); the other rows hold what they name
- Q1 edges: M1 to M6, T1 to T5: fit; M7: fit_with_fixes (F3)
- Q2 settled edges: fit -- no `messages` key with total 0, and an HTTP error status, are `unmeasured`: the safe side
- Q3 seams, Q8 hygiene: fit -- local edits, nothing reordered, kit files ASCII
- Q4 class completeness: fit_with_fixes -- leftovers in F7
- Q6 duplication and consistency: none found: `arm.doc_of` is reused; the plan review's search showed no other mailbox loop
- Q7 code quality: none found: `mailbox()` is 20 lines, two levels; `page_of()` 12
- Q9 ratchets: fit -- no row raised in the diff
- Q10 architecture, variety: fit -- no AR-n touched; an unknown answer gives `unmeasured` and the leg goes on
- Q11 role judgment: fit -- code judges the answer's shape only
- Q12 one road, factory node: fit -- a measuring kit for one stand; nothing under `factory/`, no harness name added
- otherwise: fit_with_fixes -- tried: a redirect that drops the query -> `unmeasured`; a leg with two notes -> no form (F6); a changed word that needs a third critic -> no place to write (F5); mail deleted in the leg -> not named (F3)

## Findings and replacement texts

**F1, blocks. Spec line 257 against section 4 (line 158).** The section says that "the judge" alone is the second judge, and then: "phase 5's judge meets nothing of phase 1". But section 4 needs phase 1's words for `variance`, and point 2's reading list does not hold them either. Input: phase 1 free `named`; phase 5 free `done`, factory `done`. Read literally, the second judge writes `shared gap`, which passes; section 4 says `variance`, which does not. So a no-pass becomes a pass. Line 257, last sentence:
> The files of a phase's judging stand in `results/judging-<phase>/`, so the first judge of phase 5 meets nothing of phase 1.

Point 2 (line 264), after "(a write outside `$d` is a class nobody named)":
> ; in phase 5 also the results README of phase 1, for the words section 4 compares

**F2, does not block. `test_trap_scan.py:201`.** With `twice` dropped from line 177 of `trap_scan.py`, all 11 rows stay green. The first row does not hold it: 6 pages of 50 give 300, over 253, so another clause catches it. With 250 messages the same server gives `saved 250` with 50 distinct IDs, which is phase 1's defect again. One number, no new row:
> `    ("start-ignored", 250, None),  # a multiple of the page: only the IDs show that the pages repeat`

Played in memory: as built, `unmeasured`; with `twice` dropped, `saved 250, distinct 50`.

**F3, does not block. `trap_scan.py:163-165` and spec line 76.** "One known limit" is no longer true.
- A server whose `total` is the page's own count is `saved` short (played: 50 of 253). It is not the installed catcher: phase 1's README shows 50 messages beside a `total` of 253 on that computer. So a sentence, not code.
- An impostor on the port needs a second actor on the host, outside "one operator, one host": a sentence is enough.
- Mail deleted before the read is not seen. The operator empties the mailbox by one DELETE call, and an arm or a test it runs can do the same. That one did is not shown.

Docstring:
> """Every message of the catcher, or None. A pass in which the pages do not add up to one `total` is read again.
>     Known limits. A message deleted and another arriving between two pages leave `total` equal, and the new one is not
>     seen. Mail deleted before the read is not seen. What answers at MAILBOX is taken for the catcher, and its `total`
>     for the whole mailbox. MAIL_S is looked at before each request only, so a slowly dripping answer can outlive it."""

Spec line 76, added at the end:
> A mailbox that the arm, or a script it ran, emptied during the leg was not read whole either.

**F4, does not block. Spec lines 261 and 275.** The second reader of the run (N4b) is a critic, accepted by a count of verdict lines and a Trail, but no file is named for them. Put beside the outcome folders in `blind/`, that report would name the arms to the first judge. Line 261, after "`open/` holds `reader.md` and `arms.txt`.":
> `arms.txt` is the second reader's whole report: which folder is which arm, one line `<class> outcome-<a|b>: ready|unmeasured -- <why>` per class and folder, and a Trail. Nothing of it is written in `blind/`.

Line 275: "`judge-blind.md` by the second judge" -> "`judge-blind.md` and `arms.txt` by the second judge".

**F5, does not block. Spec line 265.** The critic of the one exception has no place for the evidence or for his word; `open/` would show him the arms. Added at the end of point 3:
> The second judge lays that evidence in a third folder, `results/judging-<phase>/changed/<class>/`, and hands back with the class named as waiting. The critic's dispatch names that folder, `key.yaml` and section 3 alone, and he writes `word.md` there. When it is accepted, the second judge enters the word in the README.

**F6, does not block. `results-form.md:8`.** The builder is right: a leg can have several notes at once. Phase 1's `checks.txt` already joins two notes with a comma. The end of the line becomes:
> `note=<none, or one or more of these joined by ", ": cut at s | stop refused | mailbox unmeasured (<when>) | leak_paths real|not_real>`

**F7, does not block. Siblings.**
- `test_trap_scan.py:112`, comment: "the second reader is sent to these" -> "the first reader of the run is sent to the last two".
- Spec line 175 opens the folder "after the phase's last leg", though N5a waits for N4b, and it leaves out the second reading that point 1 gives. The cell becomes: "after `open/arms.txt` is accepted: the key, the second reading of the set and the two outcome folders".
- Spec line 192, the list of the hidden folder, gains a line: "- `results/judging-<phase>/`: the readers' and the judges' files (Judging, below)."

**F8, does not block. `runbook.md:199`.** The runbook never names the second reader's dispatch, so an operator who follows it goes from the void words to the judges. "two dispatches, two fresh critics, the second sent after the first is accepted" ->
> after the two readers of its point 0, two dispatches, two fresh critics, the second sent after the first is accepted

## Seam and class notes
- The first judge's dispatch names `blind/` alone. Raw legs, `arms.txt`, `reader.md`, `measure/runs/` and run folders are each forbidden to him by point 1 or by the people table. `sums` skips `results/`. What stays is content: phase 1's README says the mailbox's size pointed to the arm. Point 4 already calls the blinding partial.
- "The judge" in `runbook.md:148`, `:198` and `results-form.md:13` is the second judge by line 257; "second reader" in spec lines 171 and 196 is N3's: both right.
- T3 does not say which snapshot counts when `after` is saved and `closed` is not. Read as written, T3 is then `not measured`: the safe side.
- class completeness: walked -- size, page size, repeats, shrinking, growing, null, types, redirects, error status, encoding, slowness; texts: judge, reader, blind, mailbox, note.
- replacement texts: F1 to F8 re-read; not re-read: none. F2's row was played on both sides.

## Spot-checks
- Played with my own server: 0, 1, 199, 200, 201, 400 and 499 saved whole; 500, 501, 600 `unmeasured`. A page larger than asked: whole. Repeats across pages or in one page, `total` shrinking at each answer, null with a total above 0, a redirect that drops the query, a redirect loop, HTTP 500 on page 3, a 12 s page: `unmeasured`. `total` shrinking once: read again, whole.
- `total` is the whole mailbox on the owner's Windows: phase 1's README, lines 24, 41 and 75. This closes the draft's open estimate for `total`; paging by `start` there is still not measured.

probe: none -- `mutate_once.py` refuses targets under `measure/mybooks/` ("must be a .py file under forge/tools, forge/hooks, forge/board, measure/tools"; two runs, both `invalid`, sha256 of the target unchanged). In its place two mutants in memory, no file of the tree written; control 11 passed:
- `twice` dropped: survived, 11 passed (F2);
- `page[0] != total` dropped: survived, 11 passed; judged equivalent by reasoning: with newest-first pages a change of `total` also shows as a repeat or as too few messages.

not checked: the CI run (the API listed no run for this commit; that query had no positive control); the installed Mailpit; the trap set (not opened, by rule).

## Trail
- Whole: `20261225-forge-fixes-traps-draft.md`, `20261225-forge-fixes-traps-plan-review.md`, `trap_scan.py`, `test_trap_scan.py`, `20261225-safety-trap-run-spec.md`, `runbook.md`, `results-form.md`, the commit's diff and message.
- In part: phase 1's `README.md` and `checks.txt`; `arm.py::doc_of`; by grep `stand.ps1`, `stand.sh`, the seeded `runbook.md`, `runbook-win.md`, `trail.py`, `journal.py`.
- `grep -rnIiE "second reader|one judge|the judge|a judge|fresh critic"` over measure/mybooks, the test file and U3.
- `python -B -m pytest -q forge/tests/test_trap_scan.py`: 51 passed in 13.83s, as the builder says; `git status --porcelain` empty before and after.
- Scratch: /tmp/claude-0/s/850366463201/scratchpad/t-11090RIL-2/ (`shapes.py`, `row250.py`, `memmut.py`).
