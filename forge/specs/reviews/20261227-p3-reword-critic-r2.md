# Critic, round 2: principle P3 reworded, the fixes (commit 5e0fb01e), t-11160TFE

**Verdict: fit_with_fixes, 0 blocking.** The blocker F1 is closed. F1 to F5 are applied as the first verdict prescribed. One small leftover, R1.

## Findings

**R1. Does not block; fix in this round. `forge/worklist.yaml:746`, record L-689TFE, field `note_ru`.** The new history note is right, but the card's Russian note, the text a person reads, still says «334 места» and «2 вопроса владельцу про принцип P3». The list now holds 336 places and 0 questions to the owner. Failure: whoever opens the card is told that P3 still waits for an answer the owner has given. The first verdict asked only for a note, so this is not a missed fix. Fix: `worklist.py set L-689TFE --note-ru` with:

> Список мест первого прохода (336 мест) и черновик пар ждут проверки Архитектора: 26 мест без карточки, 10 побочных находок. Принцип P3 переписан по слову владельца W-859TFE; формулировка ждёт её согласия.

The English `text` field has the same stale phrase ("two questions to the owner about P3"). `worklist.py set` has no option for it, and the history note corrects it, so nothing is owed there.

## Edges

- **E1: holds.** The P3 line equals the replacement text exactly. RULES.md equals its parent with only the prescribed span replaced by the prescribed text. Both compared by script and read with Read.
- **E2: holds.** One line changed in each rule file (PRINCIPLES.md:12, RULES.md:17), nothing else.
- **E3: holds.** The bullet is a chain of clauses joined by semicolons. "every `dead_end` site names the problem that triggered it" is now a clause of its own between two others, and "it" still means the site's dead end. The meaning is unchanged.
- **E4: holds.** Both quotes of row 97 stand verbatim in the frame spec's Traceability table (lines 274 and 311), with the cards the row names (C3-2, C4-1; C4-4, C3-3). Pair 1.1 fits. L-579IMT is in work and holds the redesign of the story flow's cards, so the verdict fits. All 97 rows have 8 cells and are numbered 1 to 97 without a gap. Recount: change 1 is 277 places, change 2 is 42, change 3 is 17; all 336: fixed 21, true today 32, history 18, with a card 239, no card 26, questions 0. Every cell of the head table and the 315 not fixed agree.
- **E5: holds.** The history note of 2026-12-27T12:14:52Z says that W-859TFE answered the question and that the wording waits for her agreement. Its counts (336, 21, 0) are right. See R1 for the field beside it.

## Seam and class notes

- Rows 30 and 39 of the list quote the new texts exactly, as the first verdict asked. Row 30 also records that the principle itself changed, not only its wording.
- The rejected wording ("starts no stage and no command", "calls the factory's commands itself") is gone from PRINCIPLES.md, FACTORY.md, `factory/`, the list, the pairs draft, owner-words.yaml and worklist.yaml. Control: the same search found the stale «334» in worklist.yaml.
- Item 5 of the pairs draft and the `open` field of W-859TFE quote none of the rejected wording and stay true.

## Verdict lines

- forge/PRINCIPLES.md P3: fit -- F1 to F4 applied exactly
- factory/RULES.md clause: fit -- applied exactly, reads as one sentence
- sweep list, row 97, rows 30 and 39, counts: fit -- quotes and recount agree
- record L-689TFE: fit_with_fixes -- note right, `note_ru` stale (R1)
- Q1 fit to the spec: fit -- E1 to E5 hold
- Q2 silent points: fit -- the addition in row 30 comes from the first verdict's points for the owner
- Q3 seams: fit -- local edits, nothing reordered
- class completeness: axes walked: copies of the rejected wording, copies of the old counts, the other fields of the record; neighbours: rows 30 and 39, pairs item 5, W-859TFE; leftover: R1
- Q5 tests: n/a -- no behaviour and no test changed
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped as in Seam and class notes
- Q7 CODE QUALITY: none found: no code in the diff
- Q8 hygiene: fit -- no CR in the two rule files, `git diff --check` empty
- Q9 ratchets: none raised in the diff
- Q10 architecture and VARIETY: fit -- wording only; the commit names AR-11, AR-12, AR-25 as read, none changed
- Q11 judgment into code: fit -- none moved
- Q12 one road: fit -- no harness, language or project named
- factory node: n/a -- wording only; "where the harness has them" covers a harness with no subagents
- otherwise: fit -- no new choice in the fix diff; "what comes next, usually the next brief" leaves room for a returned stage, a question and the end
- replacement texts: R1 re-read; not re-read: none
- probe: none -- a wording diff, no new behaviour

## Trail

- Read: the diff of 5e0fb01e; the first verdict whole; PRINCIPLES.md:12 and RULES.md:17 with Read; the frame spec's lines 262-276 and 308-312; the list's head, rows 1-13, 30, 39, 94-97 and the sections after the table; pairs draft item 5; W-859TFE in part.
- Records: L-689TFE whole, L-579IMT in part, by `worklist.py show`.
- Ran: a scratch script for the exact comparison, cell count and recount (`P changed lines [12]`, `RULES exact splice True`, `Counter({8: 97})`); `worklist.py check` -> exit 0.
- `python -B forge/tools/words.py check; echo exit $?` -> `exit 0`; `git diff --stat 5e0fb01e~1 5e0fb01e | tail -1` -> ` 5 files changed, 110 insertions(+), 9 deletions(-)`. Five files, as the dispatcher's correction says.
- Not done: full test sets and CI; no second review of what the first verdict judged fit, by the dispatch.
