# Review of nodes M1 and M2 (t-11211JHC), w/t-11209JHC at 24c3a8650

M1: blocker -- the runbook unblinds the judge and leaves a story's questions with no reply; failure_class: spec (part M's text, copied faithfully)
M2: fit_with_fixes -- figures right on every case asked; 88 net lines do the work of 53; one wait counts as work

Patches over 24c3a8650, independent, in `C:/Users/i_mas/AppData/Local/Temp/claude/s/236103067267/scratchpad/t-11211JHC-1/`: `texts.patch` (F1-F7), `smaller-stage-cost.patch` (F8, F9). With both: 27 passed.

## Findings

M1, `runbook.md`, "The fourth pass":
- F1, blocks. `trace.txt` goes into the outcome folder "after each story" and tells the arm; the standing list does not keep it from the judge, so rows 1 to 11 are read unblinded. Fix: kept in `$res`, copied in after row 11; `brief-cost.txt` stays out too.
- F2, blocks. "Questions" gives `factory-tests-allow.md` and its two neighbours to `thin-request-1` alone; a story's "any other" question is "named as open". A live story that asks for the right to write tests waits and gets nothing. Fix: a story is answered as the request is.
- F3, fix before run 1. `forge2-wt/story-road` is today the live worktree of `w/story-road`: `git worktree add` fails ("already exists", reproduced), and the next line packs that branch, not main. Fix: `story-road-package`.
- F4, fix before run 1. "Until L-662CWD is built a story run on this stand is void"; it is open, and part C's tester text ("say which build it is") does not carry D-122CWD: both stories are void beforehand. Owner: the Lead, L-662CWD, with node C1; the patch adds the condition.
- F5, not blocking. `brief-cost.txt` names no run, so two stories' lines look alike; `factory` is not on PATH, `<id>` has no source; nothing says when to switch the build.
- F6, not blocking. Part M section 1 asks for the collect pack before any cleaning; the runbook omits it.

M1, `calibration.md`:
- F7, not blocking. K24 has its neighbours' form and its grep can fire on a bad line. It names no first catcher, which the paragraph below promises, and grep alone never shows a missing line. Fix: both added.

M2, `stage_cost.py`:
- F8, fix in this round: size, table below.
- F9, not blocking, `seconds_of`: a ceiling stop between two portions writes `dead_end` with no group, so the wait counts as work: 1801.0 s for 10.0 s. In the same patch, with a test line.

No fix asked: one worker with briefs of two steps leaves all `unmeasured`, as the plain table does.

## Pieces of M2, least useful first

| piece | lines | goes |
|---|---|---|
| `Part`, its `read_text`, import | 3 | all |
| `lines_of` | 2 | all |
| `figures`: a reason for each figure | 9 | all; one reason a hand-out |
| `calls_by_brief`: prices merged a second time | 15 | all |
| `handouts`: `lost`, `wrong`, second reading of transcripts | 30 | 5 |
| `seconds_of`: own stage and group | 11 | 2 |
| `cut` | 12 | becomes `place`, 12 |
| `said_in` | 8 | stays |

Net 88 to 53. A step's calls are shared out by brief, so sums hold by construction. Both outputs on thin3-request-1 stay byte-equal.

## Checked

- Own line for each of three portions, a return after the check, two checkers (one with two pages): yes, on built rows, both versions.
- Brief named twice, two at once, call before the first, message in two transcripts, wait: right or `unmeasured`.
- Without `--briefs`: byte-equal to main's.
- Not run: the record commands (no CLI yet), ratchets on the patch.

Spec, silent points, seams (Q1-Q3): F6, F9; else fit
Tests (Q5): fit -- expected values by hand; no row to cut
DUPLICATION AND CONSISTENCY (Q6): `calls_by_brief` repeats the merge of `calls_by_owner` (F8)
CODE QUALITY (Q7): F8
Hygiene, ratchets (Q8, Q9): LF kept, none raised
Architecture, VARIETY (Q10): no AR-n; unknown gives `unmeasured`
Judgment in code (Q11): none
One road (Q12): fit -- measuring files only
Node answers: fit -- not in the package
otherwise: a ceiling stop (F9), a permission question (F2), a step the leader did (says so)
class completeness: standing lines on mode, trial, questions, blinding, void, names; readers of `user_text` unchanged; K rows read by id
replacement texts: F1-F9 re-read; not re-read: none

## Trail

Control `test_briefs` 2 passed, then `mutate_once.py`, `measure/mybooks` admitted in memory (L-654OKF): repeated-brief guard dropped, killed; sum check off, killed; in the patch, `lost` dropped, killed. DoD: 27 passed.
