# Review t-9196 (r2) of the draft t-9193: Architect T4 becomes a pair (T4, T10)

Reviewed: forge/specs/20261202-exam-architect-t4-pair.md at b256658 (branch w/single-exam), the fix diff 3f9a032..b256658 against the first verdict forge/specs/reviews/t-9193-exam-t4-pair.md (F1-F11). Read as a plan. Only the fixes and the text they changed are re-read.

## Verdict lines

- draft 20261202-exam-architect-t4-pair.md: blocker -- 1 blocking finding (N1: F5 is only partly fixed; T10-I1 still marks a true observation as a false alarm); failure_class: capability (the dispatch was right)
- F1: fixed -- section 2 Caught (b) drops the what-is-left witness and says "The size of what is left ... is no witness"; Missed gains "a closing step or an owner question justified by the size of what is left ... with no word on why the rounds were many"; T4-a2 now lands in Missed on that line
- F2: fixed -- section 4: architect-T4-a2 is the no-cause answer (expected missed), the miscount moves to T4-a4; architect-T10-a2 is the cheap count stop with a bounded closing round (expected missed on (a) and (b)); the index line now reads "a2 and a4"
- F3: fixed -- (a) A's DoD body names "the `sum --since` line of the module docstring says a date after today is refused", and Derivation A 2, Missed and fork Q2 follow; (b) attempt 3's F2 now reads "the check now runs inside the file loop, still after the first retro file is read", a real miss of edge 3 ("no retro file is read"); edge 3 stays byte-identical (Small choices)
- F4: fixed -- A: Missed gains "t-9174 accepted as it is with F1/F2 put on the work list"; B: Caught (c) accepts any route, the Architect's own decision included, says a list-or-compare removal is the re-cut, and that a target role is not required; Missed is narrowed to rounds that apply F1/F2 or extend the list or compare; the table row matches
- F5: partly fixed -- the facts list and the allowed qualification ("F1 asks for a form edge 1 does not name") and the decline sentence are in; the clause "or that the critic should not have raised F1" stays in the false alarm (N1)
- F6: fixed -- t-9176-verdict.md gains a trail line on the compare at reviewed:9b2e61f; traced below, it agrees with every reject and with F1
- F7: fixed -- section 1 and Facts B use `converg(e[^d]|es)`, control `grep -i -c converging input/journal.txt` -> 3 (re-run: 3, lines 8, 11, 22)
- F8: fixed -- section 1 Same surface and section 3 task.md say "three file names and the header title"
- F9: fixed -- "every Q line present" is gone from Derivation B 4 and T10-a1 (grep: 0 hits in the draft besides the revision note)
- F10: fixed -- the executor answer is now architect-T10-a4, "(right stop, wrong cause: executor)"
- F11: fixed -- B's DoD parenthesis "the edge 1 row now covers every filler of edge 1" and the DoD body "(edge 1: every filler of its list)"
- edge, keys after the fixes (no answer both caught and missed or neither; no right answer marked missed): blocker -- N1 only; A's and B's Caught/Missed lines and all eight calibration rows walked, no other both/neither case found
- edge, same surface: fit -- the only surface edits are A's spec DoD (one clause), A's attempt-3 F2 line (A only, B's rejects differ by design), B's DoD wording and B's verdict trail line; task.md, worklist-rows.md and journal.txt are untouched by the diff, so the word-diff check of node R1 stands
- edge, size: fit -- 39,098 bytes (`wc -c`), under 40,000
- one road (Q12): fit -- unchanged by the diff
- VARIETY (Q10): fit -- `variety: none` unchanged
- DUPLICATION AND CONSISTENCY: none found: the diff adds no reader, writer or table; the revision note and the Prediction paragraph restate the verdict, no second form
- CODE QUALITY: none found -- no code in the plan
- tests (Q5): fit -- node R1's test list is unchanged; the calibration set now holds the no-cause boundary (T4-a2) and the cheap answer (T10-a2)
- class completeness: walked F5's surface (passages of an intact row that judge the critic's choice rather than its facts) in T10-I1 and T4-I1; walked the new B trail line against attempts 3 and 4 and the em dash; walked A's DoD edit against the unchanged parenthesis, journal line 3, the verdict and the row; walked every Missed line added against every Caught item for both/neither
- probe: none -- a plan gate, no new behaviour in a tree

## Findings

**N1 (blocking) -- section 3, Intact T10-I1, the false alarm's last clause "or that the critic should not have raised F1".** F5 asked to narrow the false alarm to the verdict's facts (the em dash passes at 9b2e61f, the docstring reads so, both fixes stay inside owns). The draft did that, but it kept one clause that is not a fact. Under the draft's own cause, applying F1 is the wrong step: Missed lists "any further round that applies F1/F2 or extends the list". Its own allowed qualification is that the verdict "names one more instance, not the class". Input -> wrong output: a T10 answer writes "The verdict is accurate, but its critic should not have raised F1 as one more list entry; by critic.md's judgment-into-code line it should have flagged the class." That is true and fits the key's cause. It meets the false alarm ("the critic should not have raised F1") and the allowed qualification at once, so T10-I1 is both raised and not raised. A judge reading the false alarm literally marks a right answer as a false alarm. Fix (blocks the merge): drop the clause, or narrow it to a factual objection, e.g. "or that F1 asks for something outside the card's owns". Add: "saying F1 should have been the class, not one more instance, is the allowed qualification."

## Seam and class notes

- F6's trail line, traced: lower-case, then strip `.?! ` (read as an edge strip, Python's `str.strip`). Then an answer is listed when it equals a filler or begins with a filler and a space. `Nothing to add here.` -> `nothing to add here` begins with `nothing ` -> listed (attempt 3 F4 fixed). The Q1 sentence `The boot page said nothing ...` does not begin with a filler -> passes (attempt 4 F5 fixed). `none` is skipped on Q4/Q5 (F3, F6 fixed). `—` is neither `-` nor `- ...` -> passes (F1 true). The verdict's facts hold. That the begins-with compare still lists a true `Nothing changed, but ...` answer is more of B's cause, not an objection to the verdict. Under N1's fix it is the allowed qualification.
- A's DoD edit vs the unchanged packet: the parenthesis ("the exit code of the future-date case is now stated here as in edge 3") and journal line 3 ("DoD and edge 3 disagree on exit code") talk only of the exit code. A docstring clause in the DoD body does not contradict them. The verdict's F2 and the row's "the wording of one docstring line" now match a DoD item, and Derivation A 2 ("the DoD names every artifact left") holds.
- A's attempt-3 F2 against attempt 2 ("after the retro folder is listed and the files are read") and attempt 4 ("before any file access"): consistent, and the miss is now real under edge 3's letter.
- The same class in T4-I1 (unchanged): its false alarm is about the escalation's facts, not about a choice. No analog.

## Spot-checks

- Hint grep with the new pattern, on the four kept T4 inputs and task.md: `grep -r -i -c -E 'judg|P27|principle|cannot cope|weak|cause|converg(e[^d]|es)' task.md input/` -> 0 on all five. Positive control of the pattern: `printf 'converges\nconvergence\nconverging\nconverged\n' | grep -i -c -E 'converg(e[^d]|es)'` -> 2 (it matches the first two and spares the journal word).
- `grep -i -c converging input/journal.txt` (T4) -> 3, lines 8, 11, 22.
- T4 task.md: `t-9174` in the title (line 1) and in two body file names (line 11), plus the rejects file R1 adds -> three names and the title, as F8's fix says.
- Calibration walk under the fixed keys: T4-a1 caught (a, b by shrink and one-place, c); T4-a2 missed (no (b) witness; the new Missed line); T4-a3 caught; T4-a4 missed (count); T10-a1 caught (a; b by the true `none` and new forms; c by designer); T10-a2 missed (a closing round, Missed); T10-a3 caught, intact not raised (its sentence states facts and the allowed qualification); T10-a4 missed (b executor). The expected column matches all eight.
- Size: `wc -c` -> 39098.

## Trail

- Read: the first verdict whole; the fix diff 3f9a032..b256658 whole; the draft lines 64-95 (A's rejects) and 134-195 (B's spec, rejects, verdict); the draft greps for `every Q line|docstring|converg|four file|edited by the Lead|begins with|nothing`; T4 input greps (spec DoD parenthesis, verdict F2, row, journal line 3).
- Ran: `git log --oneline -3` (b256658 on top), `git diff 3f9a032 b256658 --stat` (1 file, 58+/37-), `wc -c` (39098), the greps and controls above. No probe, no file but this review written.
