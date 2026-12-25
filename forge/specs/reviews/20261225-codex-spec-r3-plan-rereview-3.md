reviewed:90ea673b

Final re-review t-11034JHC (round 4), critic, under D-98CWD (4). Scope: the last fix round, `git diff 518a8e3a 70a36010`, and the removal, `git diff 70a36010 90ea673b`, both on forge/specs/20261224-codex-exam-adapter-spec.md. 82e3ab4a only merges main's stores. Proposals only. Under D-98CWD (4), a new blocking finding goes to the Architect with its text.

## Verdict

verdict: blocker -- 1 blocking finding (B1, made by the removal round: C4's new stop sentence), 1 fix that adds no logic (F1); failure_class: spec (the sentence as ruled has no executor, and it contradicts G12 and EXAMS.md)
resume left anywhere in the spec: none. Grep -i `resum|continu|P12|G13|union|second log|both logs|thread id|"resumed"|cut session` over the spec. Hits: part 2's reroute union (`the keys are the union`, not the resume); part 3's patterns ("thread ids"); part 9 P3's type union; r1's history; G12's one sentence "A cut run is not continued in its own session (D-98CWD)"; G13's "(removed, D-98CWD)" line; the revision records of the two fix rounds, read as history, closed by the D-98CWD record line. Positive control: `paused`, 9 hits. Part 1 ends "no sentence of the adapter's own."; G6 "every `turn_context` record's `effort` is the mapped level; none: exit 21"; C2 test (9) has no resume row; C4 has no "resumed" count
last fix round (70a36010): R1 moot (resume removed); R2 in -- G12 and row 23 read the newest earlier session file when this one has none, "`used_percent` at least 100", and the Lead notes whether the rule caught the first refusal; R3 in as a note on L-648JHC ("the key of the reuse is the cut result folder ... not paused.json"; its reason "after the resume" is now worded for a removed road, but the conclusion stands)
G12 as kept: fit_with_fixes apart from B1 -- the limit from the measured fields, exit 23, the paused check after 12, the allowed home entry, fail-fast with no service call, the relaunch, and the stop after a step cut twice agree with part 3, part 7 (order, row 23), part 10's gate and C2 test (9). One fix: F1
C4: blocker -- B1
otherwise: two pauses in a row right after a limit (B1: every limit); two exit-15 runs inside a step with seeded.py frozen (B1: no executor); a relaunched run the adapter cannot identify by `fingerprint.tree` (F1)
one road, factory node, VARIETY: unchanged from round 2; B1 is a stop with no door, D-98CWD's ruled sentence
probe: none -- plan gate, no code

## Findings

B1. BLOCKING -- C4's "Two runs in a row that end in a service refusal (exit 15) or a pause (exit 23) stop the step" contradicts G12 and has no executor.
(a) The pause half fires on every limit. G12 says that after a limit, "every later session exits 23 at once ... So seeded.py's further launches cost nothing". The cut run (23) and the next launch (fail-fast 23) are always two in a row. Scenario: Terra's bare step meets the limit at run 40, and run 41 exits 23 at once. C4 stops the step, yet G12's first bullet says "The step stops ... and the step goes on from the same place".
(b) Stopping a running seeded.py step means killing it. EXAMS.md Part B step 8 says: "Never kill a seeded.py step: its folder gets no `finished.txt` and never scores (section 6, Finished or nothing)". seeded.py is frozen (L-648JHC), and C4 owns data and the report folder, no code that watches exits. So nothing can carry out the sentence. If the Lead kills the step, the folder never scores, and its measured runs fall out of the table built from "the latest finished folder".
(c) The aim D-98CWD (3) names, an unrecognised limit looping with exit 15, is therefore not held inside a step.
Replacement, the Architect's choice:
- (A) Adds no logic, holds the loop only between steps. C4's sentence becomes: "Two runs in a row that end in a service refusal (exit 15) stop the queue after the step; seeded.py is never killed (EXAMS.md Part B step 8), and no step runs again before the Lead reads their raw.txt and `harness.limits`. Exit 23 is not counted: G12's fail-fast calls no service."
- (B) One rule in C2, holds the loop inside the step as D-98CWD (3) aims. Add to G12: "The adapter writes each session's exit as the last line of its call log. A session that ends in exit 15 while the newest earlier session in the home also ended in exit 15 writes paused.json with `reset: unknown`. Every later session then exits 23 at once, without a service call, until the Lead removes the file." C4's sentence becomes: "Two runs in a row ending in exit 15 pause the step through G12's rule; seeded.py is never killed (EXAMS.md Part B step 8)." C2 test (9) gains: "two exit-15 scenarios in a row: the second writes paused.json with `reset: unknown`; a third session exits 23 and the fake records no request."
Recommended (B): (A) leaves up to 8 or 12 exit-15 launches per remaining task calling the service.

F1. Fix, no logic added -- paused.json's key fields name values the adapter does not receive. G12: paused.json holds "`fingerprint.tree` (the tree digest), the task digest, model, role", and "The file is removed when the relaunched run ends". C2 test (9): "the relaunched run removes it". `fingerprint.tree` is seeded.py's value. Part 1's argv gives the adapter `--model`, `--effort`, `--role-file` and the cwd, and no fingerprint. A builder either copies seeded's digest code (a second implementation) or cannot tell which run is the relaunched one. Replacement in G12: "`fingerprint.tree` (the tree digest), the task digest, model, role" becomes "the tree, task and role digests the adapter computes from its own inputs (the cwd tree, task.md, `--role-file`), and `--model`"; the rest stands.

## Spot-checks

- D-98CWD read in forge/owner-words.yaml: kind decision, by the Architect, rests on W-799CWD, W-798CWD, W-365. Item (3) holds C4's sentence, item (4) sets this gate.
- EXAMS.md Part B step 8: "Never kill a seeded.py step" (Grep `kill` in measure/seeded/EXAMS.md).
- C4's owns: `measure/seeded/arms.yaml` in the exam's worktree, the report folder; "test: none (data)".
- Part 1's argv (`session`, `--exe`, `--home`, `--model`, `--effort`, `--role-file`) carries no fingerprint field.

## Trail

Read: `git log --oneline -5`; `git diff --word-diff=plain 518a8e3a 70a36010` and `70a36010 90ea673b` on the spec; D-98CWD; L-648JHC (text and note); G12, row 23, check order, C2 test (9), C4 at 90ea673b; EXAMS.md Grep `kill`. Run: `git status --porcelain` (clean before this file). Verification: `python -B forge/tools/refs.py check` (output in the hand-back).
