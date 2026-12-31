# Third review of the live check's fixes (t-11691CWD)

twelve texts, 677dfa401 to 5f0c732db: fit_with_fixes -- all twelve stand as written and mend G1 to G7; one sentence, the tester's order for a requirement taken back (R21, mine), is loose: H1, fix before merge, not blocking

The paid run need not wait for H1, unless its script has the person take back or replace a requirement; R29 is one line and can go in first.

## Findings

**H1. The tester's order for an older requirement lets a joined test go whole, and meets the sentence on changed words.** Fix before merge, not blocking. `factory/data/assignments.yaml`, the `story_test` part `part_answer_list` (line 506). Surface: what hangs on an ended requirement. Three inputs:
- A joined test asserts three requirements; the person takes one back. "Its tests are changed to that word or dropped" allows dropping the test whole. For expected results the record links to it, the gate then says "has no link" (`askLinks`), so that loss is seen. Asserts of an existing project test that no link names go unseen. The rule "What they do not assert keeps its test" stands only in the brief for the check's return (line 478), which this step does not get. Nor does the sentence say to run the changed test.
- The reply says "the limit is 12, not 10". One sentence orders the requirement "revised first", with its check, case and test; two sentences on, an older requirement "that a later word of theirs goes against" "is ended". Both roads can end in a true record, but the second throws away checks and tests that only needed a new value.
- A bug rests on the dropped requirement. The sentence ends the requirement and its checks and does not name the bug, while the risk sentence says a bug "stays". The gate names the leftover only when the bug's `rests_on` or its `reds` row names an ended row; it does not order the bug ended.

It does not block: a careful tester reads it rightly, the gate shows the recorded leftovers, and every test changed or dropped is told in `Tests changed:`.

R29, `factory/data/assignments.yaml`:
```diff
-An older requirement that a later word of theirs goes against or takes back is ended, with the checks on it alone; its tests are changed to that word or dropped.
+An older requirement they take back, or one that a requirement added since goes against, is ended, with the checks and the bugs that rest on it alone; in its tests only what asserts it is taken out or changed to their word, and they are run; a test that asserts nothing else is dropped.
```

## The second verdict's findings

- G1: mended; one definition in the list of kinds, the third line points to it, a refusal stands in the first line (R17, R18, R19 in place)
- G2: mended; the report's author has "or that they take back with nothing in its place" and names the tests that guard it (R20), the person's page says so (R22); the tester's half is there and loose: H1
- G3: mended; step 6 excepts "what step 1 says of a later word" (R23)
- G4: mended in both briefs; the bug stays through a yes and a no (R24, R25)
- G5: mended; "but for the evidence of a bug you found yourself" (R26); the schema lets `story_report` add `evidence`
- G6: mended; a bug the criteria allow in so many words is already accepted, one they say nothing of is not (R27)
- G7: mended; the requirement itself now names the place opened and how many it stands for, so the print and the report carry the bound (R28)
- G8: mended; row 1 no longer says "or a try that failed", AR-1, AR-10 and AR-14 are named, `otherwise:` has refused, accepted in part and unanswered

## Edges

- each sentence with its neighbours, no two orders that contradict: holds for eleven; R21 against "a requirement whose words the answer changes is revised first": H1. In the report's brief step 1, step 3 and step 6 agree: the print's counts stand, and the later word is said beside them
- an older requirement ended with the checks on it alone: holds; a shared check is not ended, and `--open` prints it as "CHK-n names REQ-n, which was ended: revise it, or end it too" (`Dangling`, `askRefs`), so the tester takes the dead requirement out of it
- a risk refused in the reply to the closing list: holds. The tester changes no row but the finding on that answer; the bug and the failed result stay. The second report reads the first line of the word: "not ready from the testing side"; `save.json` gets `not ready` with the refusal as `why`, the bug still in `defects`, and the question leaves `questions_open` as answered. "Either makes the word `ready after your checks`, unless a graver line fits" agrees
- a green test that guards a requirement taken back, tests already joined: at the report stage holds, the test is named and nothing is changed; at the tester's stage: H1
- no late word and no unmet requirement: holds. R20 and R23 speak only of a later word, R26 only frees a row, R17 to R19 and R27 ask for nothing when no such bug stands; no added row, print or question for the report's author
- the free request's briefs, the same reply: holds. Refused: the defect stays and the executor brings the verdict in line; the closing reader takes the "changed part of the verdict" to the product and writes `save.json` whole; both take the word from `report.md`

## Seam and class notes

- fit to the spec (Q1): fit; that a refusal gives "not ready" is the Lead's ruling, not judged here.
- silent points (Q2): fit; a part accepted and no answer are covered by "for all of these not accepted yet".
- seams (Q3): fit; three package files, only the ordered fragments changed.
- class completeness: walked what hangs on an ended requirement (check alone, check shared, test alone, test joined, link, bug), the way it ends (taken back, replaced by the author's row, words changed by the reply), the moment (report, reply, second report), the story beside the free request; open: H1.
- tests (Q5): fit; no test in the diff and none owed: words only, no new behaviour in code.
- DUPLICATION AND CONSISTENCY (Q6): none found: grep for the risk and for "took its place" over `factory/` finds one definition, in `report.md`, and pointers to it in the briefs.
- CODE QUALITY (Q7): none found: the diff holds no code.
- hygiene (Q8): `diff --check` clean. Ratchets (Q9): no row in the diff.
- architecture (Q10): fit; no schema, gate or reader changed. VARIETY: no unknown value blocks, defaults or stops.
- roles and code (Q11): fit; judgement stays with the author and the tester.
- one road (Q12): fit; no project, language or harness is named.
- factory node: fit; `project differs:`, `free agent:` and the harness line stand in the builder's report.
- otherwise: tried: a risk accepted in part, one refused, one unanswered, a requirement dropped as the answer to a risk (H1, third input), criteria silent on medium bugs.

probe: none -- the diff holds words only, no new behaviour in code

replacement texts: R29 re-read in place; not re-read: none. Traced: taken back with a test of its own (dropped); taken back with a joined test (its assert goes, the rest runs); replaced by the author's row, with a shared check (the check stays and the gate asks to revise it); words changed by the reply (revised by the earlier sentence, nothing ended); a risk accepted (bug stays); no such word (nothing to do). Not tried on a live agent.

## Spot-checks

- R17 to R28: a script read the twelve fences: each `-` stood once at 677dfa401, each `+` stands once at 5f0c732db. No file under `factory/` differs between 5f0c732db and the worktree's HEAD 9f83301a6.
- R29's `-` stands once at 5f0c732db; with R29 put in, in an own clone: `ok factory/tools/rows 20.833s`.

## Trail

- Read whole: the second verdict, `report.md`, the briefs of the report, both answer lists, both second-report parts, the check's return. In part: `story.md` (from "Pages in parts" to the end), the plan's steps 1 to 4, the second reader's steps 1 and 2, `free_final` (its lines on the verdict), `record-schema.yaml`, `edit.go`, `trace.go`, `fields.go`, `story_gate.go`, `test-code.md`, `automate.md`, `forge/project/ROLES.md` (critic).
- `factory/RULES.md` and `forge/FACTORY.md`: searched for the verdict and open questions, not read whole; `RULES.md` keeps "the verdict has four words", which the twelve texts keep.
- Not done: the whole test set (the Lead's); a wider run of `factory/tools/free` in the clone had not ended when this was written, so nothing here rests on it; a story run.
