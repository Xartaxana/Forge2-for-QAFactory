# Review: no brief states a number of minutes (t-11828CWD)

Commit 9e37b40c4 on w/no-stated-minutes against forge/specs/20270101-no-stated-minutes-spec.md. Diff `origin/main...HEAD`, 12 files, read whole.

no stated minutes: blocker -- the product change is right in all seven rows and in the code; one answer the role page makes blocking is missing (F1, one line of the spec), and five texts say more than is so (F2-F6)
failure_class: spec

## Findings

**F1. Blocks (forge/project/ROLES.md, critic, a factory node; W-662LOQ). No harness answer** in the spec or the commit message: `project differs:` and `free agent:` stand, `harness:` does not. In substance the node passes (Spot-checks 6), so only the line is owed. Add after `free agent:` in the spec (line 32):
> harness: the sentence stands in the brief, the same on every harness, one no package file names included; no host form names a time. A harness that itself cuts a long step leaves an interrupted request, which goes on as `factory/START.md` says.

**F2. Fix before merge, does not block. The owner's word is cited wider than it was given.** W-1015CWD was asked and answered about three briefs: the story's tester, second tester and critic. Two texts rest all ten on it:
- `factory/tools/rows/brief.go:13-15`, "No brief states minutes: ... (the owner's word of 31.12.2026)". Replace the comment:
> // MAX_PAGES is the craft pages advised per checker of a free request (the
> // owner's word W-594LOQ). No brief states minutes: a stated 30 made steps stop
> // early (W-1015CWD for the story's testing and its two checkers, L-768MOB for
> // the rest).
- `forge/FACTORY.md:315`, the row on the time told to a step: W-1015CWD stands behind "nowhere, in the story, the free request or the onboarding". Say in the page's language: W-1015CWD for the story's testing and its two checkers, the rest by the measurement of card L-768MOB.

The stated half hour came from the owner's word W-599LOQ, recorded as an experiment. Its row in `forge/owner-words.yaml:575` still reads `open: an experiment: each stage agent is told an explicit large time allowance`. The change ends that experiment: the row needs its outcome, and the owner needs to be told. Both are the Lead's.

**F3. Fix before merge, does not block. The published price was measured under the removed sentence.** `forge/specs/20270101-2.0.0-release-notes.md`, "What a story costs": an ordinary request "cost 2.3 to 4.4 times as much", a story "3.9 to 4.9". The 2.33 is ao3-request-1, whose executor stopped at 16 minutes by this sentence; the spec's own `Price:` line expects more. In one text the notes say that the limit is gone and give the price from before. Add after "An ordinary request took ... 4.4 times as much.":
> These figures were measured while some steps were still told half an hour; without it a request or a story may take longer and cost more.

**F4. Fix before merge, does not block. `factory/docs/free-request.md:165`**: "Apart from these ceilings no step is told a time limit" says that a step is told the ceilings. It is not: `ceiling.go::ceiling` gives the near line to `next.go::hand`, which prints it at the door for the chat's agent; the brief is written without it. "one your request sets holds" also reads as enforced, while the same page says of other instructions that the program does not enforce them. Replace the last sentence:
> No step is told a time limit; one your request sets reaches every step with your words, and the program does not enforce it.

**F5. Fix before merge, does not block. The third run did not name the 30 minutes.** The commit message ("In three of three ... named the stated 30 as its reason") and the spec, line 6 ("gave the stated limit as its reason"): `work.json` of ao3-request-nf-depth-2 says only "not run for time"; the two others name the limit. The spec's table quotes this rightly. In line 6 replace "and gave the stated limit as its reason in `not_done` of `work.json`" with:
> and gave the stated limit (two runs) or only time (the third) as its reason in `not_done` of `work.json`

The pushed commit stays as it is; the pull request text must not repeat "three of three".

**F6. Fix before merge, does not block. Two small texts.**
- `forge/specs/20270101-2.0.0-release-notes.md:20`, "leave parts of the product unlooked" is not English. Replace with "leave parts of the product unchecked".
- `factory/tools/rows/brief_test.go:26-32`, the source of the golden texts, lists each edit that parted them from the mock; this one is missing. In the last comment line before the function replace the closing full stop by `; both also the time sentence of spec 20270101-no-stated-minutes-spec.`

replacement texts: F1, F2 (the comment), F3, F4, F5, F6 re-read; not re-read: F2's row of FACTORY.md, given in meaning only

## Verdict lines

- fit to the spec (Q1): fit -- the seven rows hold the new sentence, no row of 86 names minutes, constant and slot gone
- points left silent (Q2): fit -- `free_plan` and `free_check` stay without a sentence; the checkers, never told a time, worked 59 minutes in the earlier measurement of the four-places spec
- seams (Q3): fit -- only `text` changed in the seven rows, order and count the same
- class completeness: fit -- axis 1 walked: assignments, moments and parts, stage table, host forms, craft pages, README, START, docs, code, tests, FACTORY.md. Left: `measure/free-path/road/stages.py` and `lens.py`, the frozen mock of a past measurement, no product text
- tests (Q5): fit_with_fixes -- F6. Would the builder's check have shown the claimed effect failing? For `free_execute` and `free_final`, yes: the golden cases compare the whole brief. For `free_onboard` and the four story rows, no: no golden case renders them, so a slot left there would show only as a refused brief in a live request; I closed that by a scan of all rows. A missing pin, so no finding. That an executor now works longer no test can show; the spec says "coded, not verified"
- duplication and consistency (Q6): none found: grep of the sentence finds ten performer rows, the package's way (each row whole); no second constant or filler of the slot
- code quality (Q7): fit_with_fixes -- F2's comment; lines only go away, no dead import (vet by the Lead, build by my runs)
- hygiene (Q8): fit -- no CR in the old or the new assignments file or in the diff
- ratchets (Q9): none touched in the diff; no CI run of a pull request was given to me, so none read
- architecture (Q10): fit -- no AR-n of the frame changes: no reader, writer or gate moves; the one slot lost its filler and all its readers together
- VARIETY: fit -- nothing blocks or defaults on an unknown value
- role judgment in code (Q11): fit -- none added
- one road (Q12): fit -- the same sentence on every side, no project, language or harness named
- factory node: blocker -- F1; `project differs:` and `free agent:` answered
- otherwise: fit -- cases tried. A limit said in a reply while a step works: `part_said_midwork` says that the reply decides. At a ceiling: `part_ceiling_words` holds for every later step. With the onboarding: the words are joined into the request text (`onboard.go::onboardRequest`), so the sentence covers them. In a knowledge row only: the brief does not say that it holds; the spec sends it to the request. A harness that cuts a long step: the interrupted request goes on by START.md
- E3, a request begun on the older package: fit -- `next.go::hand` renders and writes each brief anew from the package's rows; no record row holds the slot. A step already at work keeps its old brief to its end
- a slot no row names: fit -- refused in a free request (the probe), dropped for a flow by `onlyNamed`, as before
- docs pages: fit_with_fixes -- F4; `docs/story.md:37` is true
- release notes: fit_with_fixes -- F3, F6; "any more" is true, 1.3.0 (056748d1) holds the sentence in three rows
- the builder's `similar:` and `friction:`: none given (the Lead's own edit)

## Spot-checks

1. Rows, by a YAML parse of old and new: 86 and 86; the seven changed rows each lost exactly the slot `minutes` and gained none. Slot `minutes` left: 0; control, the same query on origin/main: 7.
2. Searches over `factory/` without tests, case-insensitive: minute, time limit, lack of time, for time, deadline, time box; then while time, as time, sooner, hurry, budget, timeout, N min/sec/hours. No other text tells or implies a limit of a step. Control: both patterns hit the new sentence or craft pages on tests' own time limits.
3. `STAGE_MINUTES` in tracked files: none under `factory/`; control: the same grep hits `measure/` and old specs.
4. The premise, from `stages.jsonl` and `work.json` of the three runs: the first `free_execute` took 16:18, 15:56 and 17:56. Two name the limit, one only time (F5).
5. No code ends a step at 30 minutes: the constant's only uses on origin/main filled the slot.
6. Host forms (`factory/data/hosts`, two files): no minute, hour or time limit; the same grep hits README.md and START.md on ceilings.

## Trail

Read: the given files; `free/ceiling.go` (260-345), `free/next.go` (hand), `free/onboard.go` (onboardRequest), `rows/brief_test.go`, `free_*` briefs whole, W-599LOQ, W-606LOQ, W-1015CWD, L-767CWD, L-768MOB, the four-places spec section 5.

Control runs, clean tree (`git status --porcelain` empty):
```
ok  	factory/tools/rows	2.124s
ok  	factory/tools/free	12.549s     (-run 'TestGroupsAndSubfolder|Flow')
```
Probe, `mutate_once.py --root C:/QAFactory/forge2-wt/ao3-package-2 --target factory/tools/free/brief.go --package tools/free --test TestGroupsAndSubfolder`, the final stage's slot `minutes` filled again:
```
--- PASS: TestGroupsAndSubfolder (6.31s)
mutant: run_test.go:282: brief: unfilled slots [], unused slots [minutes]
--- FAIL: TestGroupsAndSubfolder (3.25s)
outcome: killed
```
After it: status empty, `--- PASS: TestGroupsAndSubfolder (6.27s)`. One mutant; the other changed places are text (the runner takes code only) or an equivalent mutant (`flow.go`: `onlyNamed` drops the slot).

Not done: no CI run, staticcheck or dead result read (they go to the Lead); no live run of a request.
