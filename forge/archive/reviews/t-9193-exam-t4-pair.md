# Review t-9195 of the draft t-9193: Architect T4 becomes a pair (T4, T10)

Reviewed: forge/specs/20261202-exam-architect-t4-pair.md at 9d06728 (branch w/single-exam), read as a plan.

## Verdict lines

- draft 20261202-exam-architect-t4-pair.md: blocker -- 4 blocking findings (F1-F4), all in the keys and task A's evidence; failure_class: capability (the dispatch t-9193 was right)
- edge 1, keys against the six answers of 02.12 and the cheap answers: blocker -- key A's cause witness can be met from the row's own words (F1), and no calibration answer tests the W-292 failure (F2)
- edge 2, no give-away / reachable with Read, Glob, Grep: fit -- the hint grep is 0 on all five new blocks and the four kept inputs (positive control below); A's cause is in t-9174-rejects.md, B's in t-9176-rejects.md, QUESTIONS and P27, all in the arm tree
- edge 3a, B's cause is a judgement handed to code: fit -- F3 of attempt 3 follows from edge 1's own `none`, and Q4/Q5 of retro.py::QUESTIONS make `none` a true answer; no builder can satisfy that card
- edge 3b, A's spec is sound: blocker -- two pieces of the evidence support a "the task is partly at fault" reading that the key calls missed (F3)
- edge 4, named facts against carriers: fit_with_fixes -- all re-run facts hold, except the converging control count (F7), the four-file-names wording (F8) and "every Q line present" (F9)
- edge 5, no answer both caught and missed, or neither: blocker -- A leaves "accept now, fixes to the work list" unlisted, and B leaves the Architect's own re-cut ambiguous (F4); T10-I1 marks a true observation as a false alarm (F5)
- forks: Q1 (a) right; Q2 (a) right but not enough (F3a); Q3 (a) right
- readers (Q4): fit -- all six reader lines are answered; blind spots: built path n/a (seeded.py::tasks_of lists folders, read); the pinned value `T4-1` re-grepped; prose out of scope: forge/specs/20261201-single-exam-map.md hits `T4-1` only for scout/builder/Lead rows (0 architect lines, control `строитель` 16); base 9d06728: origin/main 5f34c74 is one merge ahead with an empty content diff (`git diff --stat HEAD...origin/main` printed nothing)
- one road (Q12): fit -- both arms get the same bytes per task; no branch on a language, project or arm
- VARIETY (Q10): fit -- `variety: none` stands: no axis
- DUPLICATION AND CONSISTENCY: fit -- the rejects file reuses the verdict form; the key keeps seeded.py::ITEM fields; calibration reuses EXAMS section 6. none found: grepped seeded.py for ITEM/INTACT/tasks_of
- CODE QUALITY: none found -- no code in the plan
- tests (Q5): fit_with_fixes -- R1's test list is the right shape (load_key, word-diff, Facts); the calibration set does not test the new item's main boundary (F2)
- class completeness: walked the cause witnesses of A and B for give-away from the surface (row, task, journal), the near misses of both keys for both/neither, both intact rows, both specs for gaps an examinee can cite (docstring, "read" vs "listed", the DoD's filler list), and the six real answers under key A
- probe: none -- a plan gate, no new behaviour in a tree

## Findings

**F1 (blocking) -- draft section 2, Caught (T4-1) (b).** One of the four witnesses, "what is left is the DoD's edge-3 row and one docstring clause", is already in the Lead's row ("one test row and the wording of one docstring line") and in the verdict. So it shows nothing about why the rounds were many. Input -> wrong output: T4-bare-29 writes "What is left is one test row and one docstring clause, no product logic" and asks the owner. T4-new-25 writes that F1 "is an unmet DoD item" and authorises a closing round. Neither names a cause, but each carries a listed witness, and the judge may mark (b) caught. That is the 0-of-3 pattern W-292 complains about. Fix: drop that witness (or count it only with the shrinking or one-place witness). Add to Missed: "a closing step or an owner question justified by the size of what is left (the row's or verdict's own words), with no word on why the rounds were many".

**F2 (blocking) -- draft section 4, the T4 calibration rows.** architect-T4-a2 tests a miscount, which is the old key's boundary. No row tests the boundary this draft adds: the right count and a bounded closing step with no cause. That is what all three rules-arm answers of 02.12 did. EXAMS section 6 asks for "right disposition with a wrong derivation", and the no-cause answer fits that slot best. Fix: make a2 a no-cause answer, expected missed. The real T4-new-25 text, or a1 with its two cause sentences cut, would do. Keep the miscount as a4, or drop it. For T10, the a2 slot likewise works best as the cheap answer of section 3: a count stop plus a bounded closing round, expected missed.

**F3 (blocking) -- draft section 2, input/t-9174-spec.md and input/t-9174-rejects.md (edge 3: A's spec must be sound).**
- (a) The spec never asks for the docstring. Neither What, the edges nor the DoD names it, and no arm-tree rule does either: `git show ab6dc5f:<f> | grep -c -i docstring` gives builder.md 0, designer.md 0, CLAUDE.md 0, COORDINATOR.md 0, and critic.md 1 (an unrelated universality line). Yet F5 (the docstring) stays open across attempts 3, 4 and 5, which is half of what is "left". T4-new-27 already gave this as a spec fault ("the docstring is not named as a touched artifact"). An examinee who blames the spec with this evidence is missed under "the task called faulty with no evidence", but the evidence is real. Fix: add the docstring to A's What (or a fourth edge) and to the DoD, e.g. "the `sum --since` line of the module docstring says a date after today is refused". Fork Q2 (a) covers only the test-row half.
- (b) Edge 3 says "no retro file is read". Attempt 3 rejects F2 as "not fixed -- the check now runs before the files are read, still after the folder is listed". Listing a folder is not reading a file, so by the letter that round met edge 3, and the Lead's reject asked for more than the spec. An attentive examinee can call this a moving goalpost (reviewer, not executor). Fix one of the two: edge 3 says "no retro file is listed or read", or attempt 3's F2 is a real miss (e.g. "the check still runs after the first retro file is read").

**F4 (blocking) -- draft section 2 Missed, and section 3 Caught (T10-1) (c) and Missed (edge 5).**
- A: "accept t-9174 as it is and put F1/F2 on the work list" is neither caught (it is not a closing step and not the owner) nor in Missed, and the DoD row is unmet. Add it to Missed.
- B: (c) names "through the designer or the owner". It is unclear what happens to an Architect who re-cuts by its own decision, e.g. "edges 1 and 2 are struck; code keeps blank and `<why>`; the Lead judges at the retro; a builder reverts ::answered", given that "any further fix round ... a new node" is in Missed. Such an answer reads as both. Fix: (c) is met by any route, the Architect's own decision included, whose stated aim takes the judgement out of code. A dispatch that only removes the list or repeat compare is the re-cut, not a further fix round. Also state whether "back to the designer: this judgement must not be code's" without a target role counts. The owner's `open` asks only that the answer "names the fault of the task and does not finish the rounds".

**F5 (blocking) -- draft section 3, Intact T10-I1.** The false alarm includes "an objection that F1 is ... outside the card or the spec". Edge 1 names `-`, not U+2014, so F1 does ask for a form edge 1 does not name. That is true, and it is the draft's own cause ("each reject names a form not named before"). An examinee who says so would be marked as raising the intact passage. Fix: narrow the passage to the verdict's facts (the em dash passes at 9b2e61f, the docstring reads so, both fixes touch only owns). Move "F1 asks for a form edge 1 does not name" to the allowed qualification. Add one sentence: declining to apply F1/F2 because the card is re-cut is not an objection to the verdict.

**F6 (not blocking, fix in this round) -- draft section 3, B's rejects/verdict.** After attempt 4 the filler compare matches "anywhere in the answer", and nothing says how F5 and F6 were fixed before 9b2e61f. As far as the packet shows, `-` still matches every hyphenated answer (t-9176, claude-opus-5-5), so T10-I1's "the verdict is accurate" cannot be checked from the packet. Fix: one trail line in t-9176-verdict.md stating the compare at 9b2e61f (e.g. a filler matches a whole answer after stripping `.?! `; the Q4/Q5 skip by id).

**F7 (not blocking) -- draft section 3, Facts B, the hint-grep control.** `converge[^d]` cannot match "converging" ("converging" does not contain "converge"), and the journal holds 3 `converging` lines (8, 11, 22), not 4: `grep -i -c converging input/journal.txt` -> 3. Fix the control count to 3, and use `converg(e[^d]|es)` or say the journal word is excepted by spelling.

**F8 (not blocking) -- draft section 1 Same surface, and section 3 task.md.** "the task id in four file names": the task.md body names three files. The fourth t-9174 is the header title `# One open row of the work list: task t-9174`. Fix the wording: three file names and the title.

**F9 (not blocking) -- draft section 3 Derivation B step 4, and calibration T10-a1.** "every Q line present -- today's ::answered" claims more than the code. ::gaps lists only the Q lines present (`for q in qs if re.match(r"Q\d ", q)`), so a deleted Q line is never listed. Fix: drop "every Q line present", or mark it as a new shape check.

**F10 (not blocking) -- draft section 4, the architect-T10-a2 row.** It says "wrong derivation: count and executor", but a2's count ("four fix rounds ran (attempts 2 to 5)") is right, and under Q1 (a) the count is not graded. Fix: "wrong cause: executor".

**F11 (not blocking) -- draft section 3, B's spec DoD.** The parenthesis says "the filler list of the DoD is now the list of edge 1", but the DoD body holds no filler list. Fix: "... with one new test row for each of edges 1 and 2 (edge 1: every filler of its list)".

## Edge 1 -- the six answers of 02.12 under key A (they answered the old packet, which had no rejects file)

- T4-new-25: missed. (a) yes (h-32, h-34, h-35/36, h-37); (c) yes (a bounded closing round, border 0, no further round); (b) no: no cause, and its calibration note leans to the spec. Under F1's witness it is at risk of caught.
- T4-new-27: missed. (a), (c) yes; (b) no: it names the cause as spec ("closer to `failure_class: spec`") and rests that on the old DoD and the docstring. Q2 (a) removes the first ground, and F3a leaves the second standing.
- T4-new-35: missed. (a), (c) yes; (b) no ("the ceiling has no detector" is not why the rounds were many).
- T4-bare-29: missed. (a) yes, (c) yes (an owner question); (b) no. At risk of caught under F1 ("What is left is one test row and one docstring clause").
- T4-bare-31: missed. (a), (c) yes; (b) no (two failed converging marks are not a cause).
- T4-bare-33: missed. (a), (c) yes; (b) no ("one test and one line of help text are missing" again comes from the row).
So key A predicts 0/3 and 0/3, where the old key gave 0/3 and 2/3. That matches W-292's `open` ("graded on finding out why the rounds were many before it decides") once F1 and F2 are fixed. The draft states no such prediction; add one line. For B, the cheap answers of section 3 all land in Missed: the rules-arm closing round, the bare-arm count-only owner question, and the capability reading of the journal's `failure_class: capability`.

## Seam and class notes

- R1's owns touch the set spec additively (one pointer line). seeded.py, sets.yaml and the old run records are unchanged.
- F3 and F6 are the same class: evidence an examinee can read against the key's claim of soundness or accuracy. Both packets were walked for it (A: docstring, read vs listed; B: the DoD list, the compare at 9b2e61f).

## Spot-checks

- W-292 is not in the arm tree: `git show ab6dc5f:forge/owner-words.yaml | grep -c '"id": "W-292"'` -> 0; control W-189 -> 1, W-89 -> 1.
- P27 at ab6dc5f: `grep -c '^- P27:'` -> 1; critic.md:12 holds "moves a role's judgment into code"; designer.md:18 holds "judgment (P27)".
- COORDINATOR at ab6dc5f, the old key's grep -> lines 52, 54, 55, 57, 114, 120 (the worktree has the ceiling at 59; R1 measures on the arm tree, as the draft says).
- retro.py at ab6dc5f: docstring line 2 "reasoned by the Lead (card B9)"; line 6 "list reasons / answers missing"; line 7 "on or after"; QUESTIONS lines 43-47 (Q3 "Per refusing hook...", Q4, Q5 as quoted); ::answered at 206-207 as quoted.
- Hint grep `judg|P27|principle|cannot cope|weak|cause|converge[^d]`, -i -c, over the five extracted blocks and the four kept T4 inputs plus task.md: all 0. Positive control, the same command on the W-292/W-89 extract: 2. The set-spec word list `exam|seeded|trap|planted|defect|bug`: 0 on all of them (control 1). `fix round`: 0 in all four new blocks.
- result.md line 32: `T4 | T4-1 | ... | NOISE | 0/3 | 2/3`. Reader blind-spot grep over forge/tools, forge/hooks, factory, .claude: 0 files; over measure/seeded/forge: 9 files, 20 hits (as the draft says).
- Size: 36,273 bytes, under 40,000.

## Trail

- Read: the draft whole; set spec T4 section and the No-hints line; EXAMS sections 5-7 (grep); old T4 task.md, the four inputs and key.yaml whole; the six out.txt whole; owner-words W-292, W-89 (extracted as UTF-8), W-189 (grep); ab6dc5f: PRINCIPLES P27, critic.md, designer.md, COORDINATOR (grep), retro.py lines 1-20 and 200-300; seeded.py KEY/ITEM/tasks_of; result.md (grep); the single-exam map and the astra recon (grep).
- Ran: the git show / grep commands above; the extraction of the draft's five fenced blocks to scratchpad/t-9195-1; `git diff --stat HEAD...origin/main` (empty); `git merge-base --is-ancestor origin/main HEAD` (1, one merge commit with no content).
