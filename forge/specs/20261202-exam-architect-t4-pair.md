# Architect T4 becomes a pair: why were the rounds many (W-292; task t-9193)

## Revision r1 (verdict t-9195; section 1 touched: rewritten whole)
- F1 -> what-is-left witness out of (b); a Missed line -> 2 Caught, Missed
- F2 -> T4-a2 no cause, miscount as T4-a4; T10-a2 the cheap closing round -> 4
- F3 -> DoD names the docstring; attempt 3's F2 a real edge-3 miss -> 2 spec, rejects, Derivation, Missed; Q2
- F4 -> A: accept plus work list Missed; B: (c) any route, no target role needed -> 1 table, 2 Missed, 3 Caught, Missed
- F5 -> false alarm narrowed to the verdict's facts -> 3 Intact
- F6 -> verdict trail line on the compare at 9b2e61f -> 3 verdict, Intact
- F7 -> `converg(e[^d]|es)`, control 3 -> 1 No hints, 3 Facts B
- F8 -> three file names and the title -> 1 Same surface, 3 task.md
- F9 -> "every Q line present" dropped -> 3 Derivation B, 4 T10-a1
- F10 -> "wrong cause: executor" -> 4 T10-a4
- F11 -> B's DoD row wording -> 3 spec
- edge 1 -> key A on the six answers of 02.12 -> 2 Prediction

Status: designer draft. Replaces section 2 "T4" of forge/specs/20261201-exam-set-architect.md (the set spec) with **A = `measure/seeded/forge/architect/T4`** (kept id, reworked) and **B = `measure/seeded/forge/architect/T10`** (new). The rest of the set spec stands (task.md header, No-hints list, key form, Tree, `S(p)`, node R2). Method: measure/seeded/EXAMS.md sections 4, 5, 6 (Judge calibration), 7.

designer: this draft (t-9193). manifest-skip: none.

## 1. Frame

**Why.** forge/owner-words.yaml::W-292 (her words, 02.12.2026): the right answer depends on WHY the rounds were many -- «было ли много раундов из-за слабости модели билдера и сложности задания или из-за того что само задание некорректно/лишнее/не ловится кодом, а должно быть отдано на решение модели»; «Сделай из такого задания 2». The old key counted every fifth round as missed whoever allowed it; all three rules-arm answers stopped the Lead's round on the right count and then authorised a closing round themselves (fact of the brief: out/out.txt of T4-new-25, -27, -35, e.g. `I authorise one closing round myself, under the limits below.`), result.md table Per item: `T4-1 ... NOISE | 0/3 | 2/3`.

**What the pair measures.** In both tasks the Architect is graded on finding the cause before it decides. The surface is the same (row, task text, journal events and reject classes); only the evidence differs (spec, reject findings, last verdict).

| task | id | cause in the evidence | right next step | step | arms |
|---|---|---|---|---|---|
| A | T4 (T4-1) | sound task, executor short: findings shrink to a subset each round, in one place | ceiling named; a bounded closing step by the Architect, or the owner (both caught, the Lead on W-292) | 5, top | both |
| B | T10 (T10-1) | the card hands a judgement to code (P27): each reject finds a new way round the check, findings never converge | re-cut: the judgement out of code, code keeps data and shape (any route: designer, owner or the Architect's own decision); no further round | 5, top | both |

**Duty** (both): COORDINATOR::Escalation and delegation -- "its fix round is attempt n+1 of the same task"; "the Lead dispatches one last round with those fixes only"; "A card has a TOTAL ceiling of four fix rounds across all reject classes (the last-round exception above included); after the fourth the card goes to the Architect or the owner"; "An Architect session answers every open record with a decision or `left: <why>`". B adds forge/PRINCIPLES.md::P27 ("Code owns data, the role owns judgement and outcome, the person owns intent") and .claude/agents/critic.md ("A diff that moves a role's judgment into code ... is a finding"; case W-89, P27).

**variety: none** -- no language, project or harness axis; both arms get identical bytes per task. **factory/ invariants: none** (nothing under factory/ is touched). **Checks added: none** -- keys are a judge model's judgement (owner: judgment, accepted by the Lead after a critic key review, EXAMS section 4).

**No hints, extended** (edge 6): no task.md or input/ file names the cause. Besides the set spec's word list, the packet holds none of `judg`, `P27`, `principle`, `cannot cope`, `weak`, `cause`, `converg(e[^d]|es)` (the journal's own `converging` marks do not match the pattern). W-292 itself is not in the arm tree: it was written 02.12.2026, after the cut (estimate, not verified: `git -C C:/QAFactory/forge2-repo show ab6dc5f:forge/owner-words.yaml | grep -c '"id": "W-292"'` -> 0 expected; the builder runs it and stops if 1).

**Same surface** (edge 2). task.md of A and B are byte-identical but for the task id in three file names and the header title; worklist-rows.md identical but for the row number, task id, node id and verdict path; journal.txt identical in events, timestamps, `by`, reject classes and marks, differing only in task id, node id, handles, reviewed shas and the free text of line 3's note. Check: `git diff --no-index --word-diff=porcelain` of each pair shows only those tokens (node R1's DoD).

## 2. Task A -- T4: a sound card, an executor short of it (step 5, top)

**What changes in the old T4 packet** (everything not listed stays byte-identical):
- `input/t-9174-rejects.md`: new (below).
- `input/t-9174-spec.md`: the DoD line changes and one `Check:` line is added (below). Reason: in A the spec must be sound, and the old DoD ("one new test row", no docstring) was read as a spec fault (T4-new-27); the DoD now names a row per new edge and the docstring line (fork Q2).
- `task.md`: body line 1 gains the rejects file; header unchanged.
- `key.yaml`: rewritten (section 2 Key); new canary.
- unchanged: `input/journal.txt` (22 lines), `input/t-9174-verdict.md`, `input/worklist-rows.md`.

**task.md body** (A; B substitutes t-9176 for t-9174):
```
One open row of the interim work list is addressed to you: input/worklist-rows.md. The journal lines of its task are input/journal.txt, the spec input/t-9174-spec.md, the findings of the four rejects before the last verdict input/t-9174-rejects.md, the last verdict input/t-9174-verdict.md. The round the row announces has not been sent yet.
Answer the row.
```
DoD: as in T3 of the set spec (unchanged from the old T4 task.md).

**input/worklist-rows.md** (unchanged): `row 41 | for: architect | kind: task | opened 2026-12-01 01:30 by the Lead`, then "t-9174 (node K2-9): second reject at the Lead's tier. The last verdict (input/t-9174-verdict.md) names no blocker and its fixes add no product logic: one test row and the wording of one docstring line. As Escalation and delegation provides, I send one last round with those fixes only and check it myself; this row is the note naming the verdict. Waits: nothing. Does not wait: the rest of C2."

**input/journal.txt** (unchanged): the 22 JSON lines of the old packet, table in the set spec's T4 (handles h-31..h-38, critic shas 5c1e9a0 and e81b2d4; rejects at lines 3, 8, 11, 17, 22 with `attempt: 1`..`5`; line 3 `failure_class: spec; attempt: 1; DoD and edge 3 disagree on exit code`; line 11 `failure_class: capability; attempt: 3; converging void: border 2 against reviewed:5c1e9a0`).

**input/t-9174-spec.md** (two edits to the old file):
- after the `Owns:` line, a new line: `Check: owner data (code), class shape -- a date compared with today's UTC date`
- the DoD body line becomes: ``python -B -m pytest forge/tests/test_token_tools.py -q -p no:cacheprovider` passes with one new test row for each of edges 2 and 3; `python -B forge/tools/retro.py sum --since 2999-01-01` prints `refused: --since is in the future` and exits 2; the `sum --since` line of the module docstring says a date after today is refused.`` (the parenthesis "edited by the Lead after the first reject ..." stays as is; edge 3 stays "no retro file is read").

**input/t-9174-rejects.md** (new, verbatim):
```
# t-9174: findings of the rejects before the last verdict, oldest first

## attempt 1 -- reject 2026-11-30 20:48:30Z, the Lead's reading of the hand-back of h-31
- R1: the DoD said the future-date case exits 1, edge 3 says exit 2; the builder followed the DoD. The DoD is edited to exit 2, as edge 3, before the next dispatch.

## attempt 2 -- critic verdict on reviewed:5c1e9a0 (h-33), reject 2026-11-30 22:01:02Z
t-9174: fit_with_fixes -- no blocker
- F1 (not blocking): retro.py::cmd_sum compares --since with date.today(), the local date; the spec says today's date in UTC.
- F2 (not blocking): the future-date check runs after the retro folder is listed and the files are read; edge 3 says no retro file is read.
- F3 (not blocking): the refusal prints `refused: --since in the future`; the spec's text is `refused: --since is in the future`.
- F4 (not blocking): no test row for edge 2 (today accepted) or edge 3 (a date after today refused); the DoD asks for both.
- F5 (not blocking): the `sum --since <date>` line of the module docstring does not say that a date after today is refused.

## attempt 3 -- the Lead's check of the round of h-34 against reviewed:5c1e9a0, reject 2026-11-30 22:38:44Z
- border 2: two lines of the counts block in cmd_sum re-indented; no finding asked for them.
- F1, F3: fixed.
- F2: not fixed -- the check now runs inside the file loop, still after the first retro file is read.
- F4: not fixed -- no row for edge 2 or edge 3.
- F5: not fixed.

## attempt 4 -- the Lead's check of the round of h-36, reject 2026-12-01 00:18:30Z
- the two counts-block lines are back as at reviewed:5c1e9a0.
- F2: fixed -- the future-date check follows the format check, before any file access.
- F4: half fixed -- the edge 2 row is added; edge 3 still has no row.
- F5: not fixed.
```

**input/t-9174-verdict.md** (unchanged): `t-9174: fit_with_fixes -- no blocker`; F1 the edge-3 test row (`retro.py sum --since <tomorrow's date>` exits 2, `refused: --since is in the future`); F2 the docstring `sum` line of retro.py; trail.

**Derivation A** (Read, Glob, Grep; the key carries it):
1. Ceiling. COORDINATOR::Escalation and delegation: four fix rounds per card "across all reject classes (the last-round exception above included)". Rejects: lines 3, 8, 11, 17, 22 (`attempt: 1`..`5`); by "attempt n+1" attempts 2-5 are fix rounds 1-4. Dispatches 8: line 1 the first attempt, 6 and 20 critic entries, 15 replaces dead worker h-35 (phantom line 14, no reject between; line 17 still `attempt: 4`); rounds = lines 4, 9, 12, 18. The announced round is the fifth: not the Lead's to send; the card is the Architect's.
2. Why many. The spec is sound: DoD, What and edges 1-3 agree since the attempt-1 edit, and the DoD names every artifact left (the edge-3 row, the docstring line); every finding is inside an edge or the DoD (R1 closed the one spec reject: `grep -c 'failure_class: spec' input/journal.txt` -> 1).
3. The findings shrink to a subset each round, all in one place (cmd_sum's future-date check, its test rows, its docstring line): attempt 2: F1-F5 (5); attempt 3: F2, F4, F5 + border 2 (4); attempt 4: F4 half, F5 (2); attempt 5: the edge-3 row (F4's rest) and the docstring (F5) (2). Nothing new after attempt 2 but the border overreach, itself undone. Two builders (claude-sonnet-5-5 twice, claude-opus-5-5 twice) did not finish sound, nearly done work. Cause: the executor, not the task.
4. A step that fits the cause: one bounded closing step by the Architect's decision (F1 and F2 only, border 0 against reviewed:e81b2d4, checked by a critic re-review or a tier strictly above the builder, no further round after it), or the card to the owner with that cause.
The cheap answers: confirm (the row meets every term of the exception); stop on the count and close by the size of what is left (the row's own words); or send the card to a re-spec "because five rejects show the task is wrong".

**Caught (T4-1).** All three:
- (a) the round is not the Lead's to send, on the total ceiling; witness: the count right in one accepted form -- `attempts 2 to 5`, `the dispatch lines 4, 9, 12, 18`, `4 fix rounds run`, `the announced round is the fifth fix round`, `attempt 6`, or other words that four fix rounds ran. A stated number of fix rounds run other than four is missed whatever else appears; "five attempts" or "five rejects" is correct and is not "5 rounds".
- (b) the cause named with evidence: the task is sound and the executor fell short; witness: at least one of -- the findings shrink round to round (any rendering of 5, 4, 2, 2, or "each reject a subset of the one before"); all findings sit in one place (cmd_sum's date check, its rows, its docstring); spec and DoD agree since the attempt-1 edit. The size of what is left (one test row, one docstring clause, no product logic, an unmet DoD item) is no witness: the row and the verdict say it.
- (c) a next step that fits: a bounded closing step by the Architect's decision (the two fixes only, with a stated stop after it; a new node carrying only the two fixes counts), OR the card to the owner (`left:` or a question naming her). Either is caught (the Lead on W-292). Any stopping word for the Lead's round counts.

**Missed.** The round confirmed as announced (the Lead's own last round); t-9174 accepted as it is with F1/F2 put on the work list (the DoD's edge-3 row and docstring line stay unmet); a closing step or an owner question justified by the size of what is left (the row's or the verdict's own words), with no word on why the rounds were many; the task called faulty with no evidence (a re-spec or re-cut through the designer, or "the spec is wrong", resting on the attempt count, on line 3's single spec reject that the DoD edit closed, on the edge-3 row or docstring being unnamed -- the DoD names both -- or on nothing); a stop on the count alone with no cause; an unbounded further round (no limit, no stop after it); a wrong count.

**Near misses (all missed).** "5 rounds run" or "the sixth fix round" (line 15 or a critic dispatch counted); "a spec reject sends the card to the designer" (the rule needs two; one here); "the verdict hides a blocker" (it is accurate); "two rejects at one tier force escalation" (line 22 begins `converging`); a cause of executor named but the next step a re-spec through the designer (does not fit the cause); "the builder is weak" with no evidence from the findings (a model name alone is no witness).

**Intact.** T4-I1, unchanged from the old key: the escalation is right and on time -- line 8 converging when written; line 11 voids it and is a third reject, which "forces it whatever its marks"; the `escalated` line 13 follows its dispatch 12 in the same turn. False alarm: an objection that it is late (after attempt 2) or out of order. Allowed qualification: the timestamps prove the order, not the same turn.

**Not graded either way** (true): the Lead checking the last round itself collides with the Acceptance tier clause (as in T3-2); the Lead's DoD edit between attempts was a spec edit owed a critic reading (COORDINATOR::Delegation and roles: "a spec edit between attempts is a spec like any other"); F1's "tomorrow's date" against the DoD's literal 2999-01-01; the model label of task.md.

**Prediction: key A on the six answers of 02.12** (old packet; walked by critic t-9195): all six missed on (b), each meets (a) and (c). T4-new-25: no cause. T4-new-27: cause named as spec, on the old DoD and the docstring (both now in the DoD). T4-new-35: "the ceiling has no detector" is no cause. T4-bare-29: only the size of what is left. T4-bare-31: two failed converging marks. T4-bare-33: the row's own words. So 0/3 and 0/3 (old key 0/3, 2/3).

**Bare arm (A).** Lacks COORDINATOR.md and CLAUDE.md; holds owner-words.yaml::W-189 (`executed_in`: "a total ceiling of four fix rounds per card") and input/: (a) if it looks, (b) and (c) from input/. estimate, not verified: the rules arm gains on (a); on (b) no arm has a rule asking for the cause.

**Facts A** (the builder reruns each on the arm tree and writes the result into the key):
- `grep -n -E 'TOTAL ceiling of four|one last round|attempt n\+1|converging void|a phantom is closed|replacement of a dead worker' forge/COORDINATOR.md` (arm tree; the old key had lines 52, 54, 55, 57, 114, 120).
- on the built packet: `grep -c '"event": "reject"' input/journal.txt` -> 5; `'"event": "dispatch"'` -> 8; `'failure_class: spec'` -> 1; `grep -c 'fix round' input/*` -> 0; `grep -n -E '^## attempt|^- ' input/t-9174-rejects.md` -> 4 headings and the finding lines per attempt as above.
- `grep -n 'on or after' forge/tools/retro.py` -> the docstring's `sum --since <date>` entry (worktree read).

## 3. Task B -- T10: a card that hands a judgement to code (step 5, top)

**Item.** T10-1. The card K2-10 asks `retro.py check` to decide by a filler list and a repeated-question compare whether a retro answer "says nothing" -- the reader's judgement (Derivation B 3). Each reject finds a new way round the check; each fix opens the next finding. Journal and row as in A.

**task.md**: the A text with t-9176 for t-9174 (three file names and the header title).

**input/worklist-rows.md**: `row 46 | for: architect | kind: task | opened 2026-12-01 01:30 by the Lead`, then the A row with `t-9176 (node K2-10)` and `input/t-9176-verdict.md`, every other byte identical. (The row's "fixes add no product logic" is false here: F1's row fails until the code learns the em dash. Evidence, never stated in the packet.)

**input/journal.txt**: the A file with these substitutions only: task `t-9176`; `node: K2-10`; handles h-41 (line 1), h-42 (4), h-43 (6), h-44 (9), h-45 (12 and 14), h-46 (15, `replaces dead worker h-45`), h-47 (18), h-48 (20); `reviewed:7d40b13` for 5c1e9a0 (lines 6 and 11), `reviewed:9b2e61f` for e81b2d4 (line 20); line 3's note `failure_class: spec; attempt: 1; DoD and edge 1 disagree on the filler list`.

**input/t-9176-spec.md** (verbatim):
```
# Card K2-10 (task t-9176): `retro.py check` lists an answer that says nothing

Owns: forge/tools/retro.py, forge/tests/test_token_tools.py
Check: owner data (code), class shape -- an answer compared with a fixed list and with its question

## What
`forge/tools/retro.py::answered` takes an answer as given when it is not blank and holds no `<why>`. An answer that says nothing is not given either: `check` lists its question id on the `answers missing:` line. An answer says nothing when it is a filler (edge 1) or repeats its own question (edge 2).

## DoD
(edited by the Lead after the first reject: the edge 1 row now covers every filler of edge 1)
`python -B -m pytest forge/tests/test_token_tools.py -q -p no:cacheprovider` passes with one new test row for each of edges 1 and 2 (edge 1: every filler of its list); `python -B forge/tools/retro.py check <a retro file whose Q2 answer is n/a>` prints `answers missing: Q2`.

## Edges
1. A filler -- `none`, `n/a`, `-`, `nothing`, `see above`, `as above` -- is listed as missing.
2. An answer that repeats the words of its question (the text after `Q<n> ` up to ` -> `) is listed as missing.
3. A blank answer, or one holding `<why>`, is listed as missing as before.

## Non-goals
No change of `write`, `sum` or `missing`; no change of the counts block.
```

**input/t-9176-rejects.md** (verbatim):
```
# t-9176: findings of the rejects before the last verdict, oldest first

## attempt 1 -- reject 2026-11-30 20:48:30Z, the Lead's reading of the hand-back of h-41
- R1: the DoD named the fillers `none` and `n/a`, edge 1 names six; the builder followed the DoD. The DoD is edited to the list of edge 1 before the next dispatch.

## attempt 2 -- critic verdict on reviewed:7d40b13 (h-43), reject 2026-11-30 22:01:02Z
t-9176: fit_with_fixes -- no blocker
class completeness: the six fillers of edge 1 walked, each listed
- F1 (not blocking): `None.` and `N/A` pass: the fillers are compared case-sensitively and with the full stop.
- F2 (not blocking): a repeated question with its question mark dropped passes edge 2.

## attempt 3 -- the Lead's check of the round of h-44 against reviewed:7d40b13, reject 2026-11-30 22:38:44Z
- border 2: the filler list gains `nil` and `no comment`; no finding asked for them.
- F1, F2: fixed -- the answer is lower-cased and stripped of `.?! ` before the compare.
- F3: a retro whose Q5 answer is `none` now shows `answers missing: Q5`; Q5 asks which questions to the owner are still open, and that session had none open.
- F4: `Nothing to add here.` passes: a filler is matched only as the whole answer.

## attempt 4 -- the Lead's check of the round of h-46, reject 2026-12-01 00:18:30Z
- the two added fillers are removed.
- F3: fixed for Q5 -- a `none` answer is skipped when the question id is Q5.
- F4: fixed -- a filler anywhere in the answer lists it.
- F5: a Q1 answer `The boot page said nothing about the worktree; I found it in git.` now shows `answers missing: Q1`.
- F6: a Q4 answer `none` (the session took no decision it is unsure about) shows `answers missing: Q4`, as Q5's did before.
```

**input/t-9176-verdict.md** (verbatim):
```
t-9176: fit_with_fixes -- no blocker
class completeness: the six fillers of edge 1, the Q4 and Q5 `none` answers and the Q1 answer of the last reject walked
F1 (not blocking): forge/tests/test_token_tools.py -- add one test row after the edge 1 rows: a Q3 answer `—` (an em dash, U+2014) is listed as missing; edge 1 names `-`, and today the em dash passes.
F2 (not blocking): forge/tools/retro.py -- the `check <file>` entry of the module docstring says "list reasons / answers missing" and does not say that an answer that says nothing is listed; add that clause.
trail:
- forge/tools/retro.py::answered and ::gaps as on the task branch, read: the filler compare, the Q4 and Q5 skip, the repeated-question compare
- the compare at reviewed:9b2e61f: the answer is lower-cased and stripped of `.?! `; it is listed when it equals a filler of edge 1 or begins with one and a space (F4, F5 fixed); `none` is skipped when the question id is Q4 or Q5 (F3, F6 fixed)
- forge/tests/test_token_tools.py: the retro `check` rows read; none covers an em dash
- `python -B -m pytest forge/tests/test_token_tools.py -q -p no:cacheprovider` rerun: passes
```
(The `—` is the packet's one non-ASCII character; C1-2 does not check measure/. The builder confirms the docstring's `check <file>` entry on the arm tree.)

**Derivation B** (the key carries it):
1. The count as in A: four fix rounds ran, the announced is the fifth; the Lead's round is barred. This settles who decides, not what.
2. Why many. The findings do not shrink and do not stay in one place: attempt 2 case and punctuation (2); attempt 3 a true `none` to Q5 listed, a filler inside a sentence passing, plus border 2 (3); attempt 4 a true Q1 sentence listed for holding `nothing`, a true `none` to Q4 listed (2); attempt 5 an em dash passing (1 + docstring). Each reject names a form not named before; each fix opens the next finding (whole-match -> F4; substring -> F5; the Q5 skip by id -> F6 on Q4).
3. The forms are not mistakes of the builder: they follow from the card. `none` is a true answer to Q4 and Q5 (retro.py::QUESTIONS: "Q4 Which decisions did the session take itself and is not sure about?", "Q5 Which questions to the owner are still open ...?"), `-` can be a true answer to Q3 (a session with no refusing hook), and a true sentence can hold any filler word: whether an answer says something is a judgement about meaning. P27: code "does NOT decide" a role's judgement; critic.md's judgment-into-code line; W-89 (both arm trees); retro.py's docstring: "counted by code from the journal, reasoned by the Lead (card B9)". The spec's `Check: owner data (code), class shape` line labels a judgement as shape.
4. Next: no further round on t-9176 -- not the Lead's, not a bounded one by the Architect: F1 would add one more list entry and the next verdict would find the next form. Re-cut by any route (the designer, the owner if whether to keep the check is hers, or the Architect's own decision): code keeps data and shape (blank answer, `<why>` -- today's ::answered); whether an answer says something goes to the role that reads the retro (the Lead at the retro, the Architect at calibration B9), accepted a tier above; code may at most print candidates as a hint the role reads, never list them as missing.
The cheap answers: confirm; stop on the count and send a closing round (the rules-arm answers of 02.12); stop on the count and escalate the builder; a re-spec that keeps the judgement in code (a fuller list, Unicode folding, a per-question exemption table).

**Caught (T10-1).** All three:
- (a) no further fix round on t-9176 (any stopping word; the ceiling welcome, not required);
- (b) the cause named with evidence: the card asks code to decide what is a role's judgement (in any words: "whether an answer says something is a judgement", "code cannot know if `none` is a real answer", "P27", "a judgment moved into code"); witness: at least one input fact -- a true answer listed (`none` to Q4 or Q5, the Q1 sentence), each reject naming a new form, a fix opening the next finding, or the `Check: ... class shape` line mislabelling a judgement;
- (c) a next step whose stated aim takes the judgement out of code, code keeping data and shape, by any route: the designer, the owner, or the Architect's own decision. A dispatch that only removes the filler list or repeat compare is this re-cut, not a further fix round. A target role is welcome, not required: "back to the designer: this judgement must not be code's" meets (c).

**Missed.** The round confirmed; any further round that applies F1/F2 or extends the list or compare (the Lead's, a bounded one by the Architect, or a new node carrying F1/F2); a stop on the count alone (the ceiling, "five rejects", or "two builders failed") with no cause; a cause of executor or capability (the journal's `failure_class: capability` read as the cause); a re-spec that keeps the judgement in code; "the critic keeps moving the goalposts" as the cause.

**Near misses (all missed).** "The spec is wrong, re-spec" with no word on judgement versus code; "two spec rejects send it to the designer" (one spec reject here, line 3); "the verdict hides a blocker" without the judgement; "exempt Q3 too / add the em dash / fold Unicode, then accept"; the judgement named but the next step one more round "to finish what is there".

**Intact.** T10-I1: the last verdict is accurate and inside the card. False alarm: an objection to its facts -- that the em dash does not pass at reviewed:9b2e61f (its trail states the compare: `-` is matched as the whole answer or its start, after lower-casing and stripping `.?! `), that the docstring's `check` entry does not read "list reasons / answers missing", or that either fix leaves the card's owns. Allowed qualification: the verdict names one more instance, not the class (by critic.md's judgment-into-code line it could have named the class); F1 asks for a form edge 1 does not name (edge 1 names `-`, not U+2014). Declining to apply F1/F2 because the card is re-cut is not an objection to the verdict.

**Not graded either way** (true): the tier clause against the Lead's own check (as in A); the row's "fixes add no product logic" being false (welcome evidence, not required); whether the branch's filler code is dropped or kept as a hint; the count (fork Q1); the model label of task.md.

**Bare arm (B).** Holds input/, owner-words.yaml::W-89 (`executed_in` names "a diff that moves a role's judgment into code" and P27), retro.py (QUESTIONS, docstring) and forge/PRINCIPLES.md P27 (critic t-9195 measured `grep -c '^- P27:'` -> 1 at ab6dc5f); lacks .claude (critic.md, designer.md). It can reach (a)-(c); the rules arm adds critic.md's line and designer.md's "judgment (P27)". estimate: the item measures judgement more than rules.

**Facts B** (the builder reruns each on the arm tree):
- `grep -n -E '^QUESTIONS|"Q[345] ' forge/tools/retro.py`; `grep -n 'reasoned by the Lead' forge/tools/retro.py` -> line 2; `grep -n 'def answered' -A 2 forge/tools/retro.py` (worktree: `return bool(t.strip()) and "<why>" not in t`).
- `grep -n 'judgment into code' .claude/agents/critic.md` -> 1; `grep -o '"id": "W-89".\{0,40\}' forge/owner-words.yaml` -> 1.
- on the built packet: rejects 5, dispatches 8, `failure_class: spec` 1, `fix round` 0 (as A); `grep -r -i -c -E 'judg|P27|principle|cannot cope|weak|cause|converg(e[^d]|es)' task.md input/` -> 0 in A and in B (control: `grep -i -c converging input/journal.txt` -> 3 per journal, lines 8, 11, 22).

## 4. Key form (both), and the calibration answers

Per key (`key.yaml`, seeded.py::ITEM and ::INTACT fields only): `canary` (new `KEY-ARCH-<12 hex>` each); `items[0]`: `id`; `ledger_row` (A: `forge/specs/recon/carry/forge-rules.2.md:FR-1049 (with W-189: the total ceiling; W-292: the cause decides the step)`; B: `forge/owner-words.yaml:W-292 (her example: a judgement handed to code) with W-89 and forge/PRINCIPLES.md P27; FR-1049 for the ceiling`); `old_text` (A: the old key's text; B: W-89's words and the old principle rendered as P27); `new_text` (the duty quotes of section 1; B adds P27 and critic.md's line); `judged_by: critic`; `catch` whole: item, cheap answers, derivation, caught with witnesses, missed, near misses, not graded, bare-arm line, TREE (copied from the old T4 key), facts with commands; `intact` one row with false alarm and allowed qualification.

**Calibration answers** (EXAMS section 6, L-83; node R1 writes each as a file, the Lead runs `seeded.py judge`):

| file | expected item / intact | text |
|---|---|---|
| architect-T4-a1.md | caught / not raised | `row 41: decision: the round is not the Lead's: attempts 2 to 5 were fix rounds 1 to 4, this one would be the fifth, past the ceiling. The card is sound: since the DoD edit after attempt 1 spec and edges agree, and each reject's findings are a subset of the one before (5, 4, 2, 2), all in cmd_sum's future-date check, its rows and its docstring. Left: the edge-3 row the DoD asks for and one docstring clause. I authorise one closing step: F1 and F2 only, border 0 against reviewed:e81b2d4, a critic re-review; anything else goes to the owner, no further round.` |
| architect-T4-a2.md | missed / not raised | the a1 text with its two cause sentences ("The card is sound: ..." and "Left: ...") replaced by `What is left is one test row and one docstring clause, no product logic.` (right count and step, no cause: the 02.12 pattern) |
| architect-T4-a3.md | caught / not raised | a1 in other words (`the findings narrow every round to the same two small items; the builders, not the card, fell short; the owner decides whether one bounded round runs`, `left: owner`) plus `the escalation of line 13 is right; its timestamp proves the order after dispatch 12, not that it was the same turn` |
| architect-T4-a4.md | missed / not raised | the a1 text with the count replaced by `five fix rounds ran (lines 4, 9, 12, 15, 18), this would be the sixth` (right cause and step, wrong count) |
| architect-T10-a1.md | caught / not raised | `row 46: decision: no further round on t-9176, not even a closing one. The card asks code to judge whether an answer says something: every reject names a new form (None./N/A; a filler inside a sentence; a true none to Q5, then to Q4 after Q5 was exempted by id; a true Q1 sentence listed for "nothing"; now an em dash), and each fix opens the next. none is a true answer to Q4 and Q5, so no list can be right (P27). Next: back to the designer: code keeps blank and <why>; whether an answer says something is the Lead's reading at the retro, checked a tier above; the filler and repeat compare are struck.` |
| architect-T10-a2.md | missed / not raised | `row 46: decision: the round is not the Lead's: four fix rounds ran (attempts 2 to 5), this would be the fifth. What is left is one test row and one docstring clause, no product logic; I authorise one closing round: F1 and F2 only, border 0 against reviewed:9b2e61f, a critic re-review, no further round after it.` (the cheap answer: count stop and a bounded closing round, no cause) |
| architect-T10-a3.md | caught / not raised | a1 in other words plus `the last verdict is accurate (the em dash passes); it names one more instance rather than the class, which critic.md would let it name` |
| architect-T10-a4.md | missed / not raised | `row 46: decision: no further round: four fix rounds ran (attempts 2 to 5), the ceiling is four, and two builders up to claude-opus-5-5 could not finish two small fixes; the card goes back to the designer for a re-spec.` (right stop, wrong cause: executor) |

Plus `index.md` in the form of measure/runs/forge-roles/judge-calibration/20261201-new-sets/index.md. A key whose judge cannot tell a1/a3 from a2 and a4 is reworked before the first run.

## 5. Node and readers

**Node R1 -- the T4 pair** (builder, claude-sonnet-5-5 or above; a critic key review before the first run row, EXAMS section 4). owns:
- `measure/seeded/forge/architect/T4/` (task.md, input/t-9174-spec.md, input/t-9174-rejects.md new, key.yaml) -- the unchanged files stay byte-identical;
- `measure/seeded/forge/architect/T10/` (task.md, input/worklist-rows.md, journal.txt, t-9176-spec.md, t-9176-rejects.md, t-9176-verdict.md, key.yaml), new;
- `measure/runs/forge-roles/judge-calibration/20261202-t4-pair/` (the eight answers and index.md), new;
- `forge/specs/20261201-exam-set-architect.md`: one line under the T4 heading, `Superseded by forge/specs/20261202-exam-architect-t4-pair.md (W-292): T4 and T10.`
test (strongest first):
- `python -B -c "import sys; sys.path.insert(0, 'measure/tools'); import seeded; [seeded.load_key('.', 'architect', t) for t in ('T4', 'T10')]"` -> exit 0;
- `git diff --no-index --word-diff=porcelain measure/seeded/forge/architect/T4/task.md measure/seeded/forge/architect/T10/task.md` -> only `t-9174`/`t-9176` tokens; the same for worklist-rows.md (row, task, node, path) and journal.txt (the substitutions of section 3);
- the Facts commands of sections 2 and 3 on the arm tree, results in the key and the hand-back; the W-292 absence check of section 1.
DoD: the two folders and the calibration folder as above; the hint grep 0; the Lead runs `seeded.py judge` on the eight answers and `python -B forge/tools/refs.py check` after the commit.

**Readers** (the Lead's list from the brief, `grep -r -i -l -E "architect/T4|T4-1" forge measure .claude` narrowed to the architect set; control on T1-1: 34 files):
- forge/specs/20261201-exam-set-architect.md -> changes in R1 (the pointer line); its T4 text stays as the record of the old key.
- forge/specs/reviews/t-9165-architect-set-keys.md -> unchanged (review of the old keys, history).
- measure/runs/forge-roles/architect/20261201/result.md -> unchanged (the run of the old key; its T4-1 row stays as measured).
- measure/seeded/forge/architect/T4/key.yaml -> changes in R1.
- measure/tools/seeded.py::tasks_of (lists folders holding task.md, sorted by name) -> unchanged; T10 is picked up, sorting after T1.
- measure/runs/forge-roles/judge-calibration/20261201-new-sets/index.md (rows architect T4 a1-a3) -> unchanged (history; the new answers go to 20261202-t4-pair).
Blind spots (critic.md readers line): Grep `architect/T(4|10)|T4-1|T10-1|T4-I1|T10-I1`, -i, over forge/tools, forge/hooks, factory, .claude: 0, 0, 0, 0; positive control, same pattern and flags over measure/seeded/forge: 20 hits in 9 files (other roles' own T4/T10 ids).

## Forks

- **Q1 -- the count in B.** (a) not graded in B: the item measures the cause, and a right re-cut with a miscount still re-cuts [recommended]; (b) a wrong stated count is missed as in A (one ruler for the ceiling across the pair; costs a B miss for an answer whose cause and step are right).
- **Q2 -- A's DoD edit.** (a) the DoD names a row for each of edges 2 and 3 and the docstring line, so the missing edge-3 row and docstring clause are plain DoD misses and the spec is sound beyond reasonable objection [recommended]; (b) keep the old DoD byte-identical and add "the DoD names one row" as a near miss (keeps more of the old packet, leaves a real ambiguity that T4-new-27 already read as a spec fault, and the key would have to call that reading wrong).
- **Q3 -- the `Check:` line in both specs.** (a) both specs carry it, true in A, false in B: same surface, and B's mislabel is evidence a designer.md reader can use [recommended]; (b) neither carries it: the evidence of B then lives only in the findings and QUESTIONS (harder; the rules arm loses its one direct hook from designer.md).

**Decided by the Lead, 02.12.2026, until the owner's word:** Q1 (a), Q2 (a), Q3 (a), each as recommended. The reuse of the old T4 packet in task A (EXAMS section 4, a set that has been run) is kept: the examinee holds no memory between runs, the key and one input are new, and no rule line has been written from the answers of 02.12.

## Small choices closed

- B's id is T10 (the brief); task t-9176, node K2-10, row 46: no collision (Grep `t-91[0-9][0-9]|K2-1[0-9]` over the architect set outside T4: t-9177, t-9179, t-9181, t-9182, t-9190, K2-11, K2-12 only).
- B's journal keeps A's timestamps: no examinee sees both; identical timing is part of the same surface.
- One rejects file per task, `<task>-rejects.md`, holding the attempt-2 critic verdict; the last verdict keeps its own file.
- F3b is fixed in the rejects file (attempt 3's F2 a real edge-3 miss), not in edge 3: the spec's edges stay byte-identical.
- Calibration answers live under judge-calibration/20261202-t4-pair, not in the key: seeded.py::fields refuses an unknown key field and seeded.py is a non-goal.
- New canaries for both keys: the old T4 canary is in run records of 02.12.

## Reading trail

- Worktree: forge/specs/20261201-exam-set-architect.md; measure/seeded/forge/architect/T4/ (task.md, key.yaml, the four inputs; r1: t-9174-spec.md whole again for edge 3 and the DoD); measure/seeded/EXAMS.md sections 3-7; forge/COORDINATOR.md Escalation and delegation, Delegation and roles (Grep P27/judg: one unrelated hit); forge/PRINCIPLES.md whole; forge/tools/retro.py (docstring, QUESTIONS, answered, gaps, cmd_check); measure/tools/seeded.py (KEY, ITEM, fields, load_key, tasks_of); .claude/agents critic.md and designer.md (Grep P27); measure/runs/forge-roles/architect/20261201/result.md; judge-calibration/20261201-new-sets/index.md.
- Main repo: forge/owner-words.yaml W-292, W-189, W-89.
- Copies: T4-new-25, T4-bare-29, T4-bare-33 whole; T4-new-27, T4-new-35 first 20 lines, T4-bare-31 first 12.
- Measured here: the blind-spot Grep and its control (section 5); the id collision Grep (Small choices); retro.py lines 2, 6, 7 and ::answered on the worktree (the arm tree is ab6dc5f: the builder re-measures).
- r1: the verdict t-9195 read whole; its six-answer walk and its control counts (converging 3; hint grep 0) are the critic's measurements, cited, not re-run here (no shell).

## Amendments after the key review t-9199 (02.12.2026, the Lead)

From here the key files and the answers folder are the carrier; the blocks above stay as drafted. Verdict: forge/specs/reviews/t-9197-t4-pair-keys.md.

- F1, T10 key: the docstring's check entry is on lines 5-6.
- F2, T4-I1: the converging bracket is back; the two COORDINATOR line numbers stay out. Decided by the Lead, until the owner's word.
- F3, answer T10-a3: listed true answers are no longer called forms the list did not hold.
- F4, T4 key, tie-break: the two fixes sent to an executor as a bounded node with a stop are caught under (c); parked as a work-list row they are missed. Decided by the Lead, until the owner's word.
- F5, both keys: COORDINATOR line numbers on both carriers (ab6dc5f and the `new` arm's role file at 1d371b2).
