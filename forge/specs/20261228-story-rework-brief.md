# Rework of the story after the fourth thin pass: the brief for the designer (L-714CWD, L-698CWD)

The owner, 28.12.2026 (W-896CWD): not merged now, first a small rework. The work goes into branch `w/story-road` (worktree `C:/QAFactory/forge2-wt/story-road`, head d90cc67d7); draft PR 344 stays a draft.

End state: a story that loses no holding requirement under another fault's label, says what it left out and what a bug kept it from checking, writes about as many tests as it needs, and starts only by its own command. Success is read off the next pass, which the owner has not ordered yet: row 5 not below the free agent's in both stories, tests nearer 50 than 96, price within five times the free agent's (the fourth pass: 5.63 and 5.67), no result of rows 1 to 4 and 6 lower.

Facts, each with its carrier:
- The verdict and the numbers: `forge/specs/reviews/20261228-thin-pass-4-stage2-pass-line.md`.
- Lost requirements: `forge/specs/reviews/20261228-thin-pass-4-lost-requirements.md` (t-11407CWD). One label for a row of several facts: 7 of 14 and 9 of 18 losses. Read and left out in silence: 6 and 6.
- Tests: `forge/specs/reviews/20261228-thin-pass-4-tests-needed.md` (t-11408CWD). Needed 51 of 96 and 44 of 65; the excess is parameter rows (35 and 15). Both plans held about the same number of expected results.
- Prices per stage: `forge/specs/reviews/20261228-thin-pass-4-stage2-rows8-10.md`, Row 9.
- The three roots only one story found came from the second tester, none from the plan: `measure/runs/20261228-story-thin-4/README.md`.

Память: лишние тесты; команда стори; метка требования / extra tests; story command; one label -- W-893CWD replaces W-627LOQ (the factory decides story or free by itself) and closes the choice W-628LOQ kept as a node (L-495LOQ); W-861CWD, W-863CWD, D-149CWD and L-697CWD on extra tests stand: a test is judged by the expected results its asserts prove, not by a count; none on one label per requirement row.

## The items

1. **The command (W-893CWD).** The story runs only by its own command (`qa-story`, already in `factory/data/craft-pages.yaml`). By the ordinary command every request goes free: its text neither chooses the story nor asks which of the two is meant. The story command's `about` and `entry` lines also stop inviting an agent to choose it from the person's words. Every text that says otherwise goes with it: START.md, README.md, `docs/story.md`, the golden files. A harness with no commands needs its road to the story too: the person names it.
2. **Corrected lists (W-894CWD).** When the requirement list or the check plan changes after the person's reply, the story shows the changes only, once more, and waits, also when that reply said to go on. A lift of the stops for good (`stops.*` in project knowledge) stays as it is. Rule which code or text holds this: in the fourth pass one leading agent closed the stop itself by `free said ... --option go_on`.
3. **One fact, one label.** A requirement whose behaviour holds is never shown broken for another fault. The label stands per behaviour: either the row is split when a bug breaks one part of it, or the report names the part that holds and the part that is broken, each with its own word. Choose one, with its cost.
4. **What was left out.** The source step says which behaviours it read in a source and left out of the requirements, and why (another feature, out of the story's reach), in few rows, not one each. The plan's critic already asks whether a source says something no requirement holds; its answer must show in its closing row.
5. **What a bug kept from being checked.** The report names every expected result not checked because of a bug, with the bug, and says whether a test or a written case waits for the fix; where neither exists, the tester writes the case. An unrun part inside a row of the summary counts as unrun in the section on what was not checked. When one road is closed by a bug and another known road leads to the same place, the check goes by the other.
6. **Number of tests.** Two texts contradict each other: `craft/test-code.md` ("each invalid value is its own parameter") and `craft/automate.md` ("none extra"). Values one rule of the product refuses alike are one test, still showing each value's failure by name. The "wrong change" that saves a test is one the code or a look shows, not one that can be imagined. The critic weighs surplus as it weighs gaps: an extra row can be sent back, and a missing row of a value an existing test's rule covers is no gap. The planner names the project's own lower tests that already hold a rule. These pages also serve the free request: say what changes for it.
7. **What the plan did not see.** Two checkouts of one cart, a line removed in another open tab, the return to an interrupted act after a detour. The plan's text already asks for the act twice, two at once and another state. Say why it did not reach these, and change the smallest thing, in general words that fit any product; no list made from this product. No change is a legal answer, with its reason.
8. **Small faults.** L-711CWD (the report step's text contradicts itself on `plan.json`); L-712CWD (`save.json` is older than the last reply); a revised check whose expected results get new numbers loses its results in the join (story-2's CHK-47 and CHK-48: check that it is so first).
9. **The machine's shared tools.** thin4-story-2 ran the project's own browser install, which removed two shared browser builds, and wrote over a file in the shared temporary folder. The free road already names acts that wait for the person's word: say whether the story's steps carry that text and whether it covers this.
10. **Price.** Without the last round after the answers the stories would stand at 4.85 and 4.86 times. Name what in items 1 to 9 costs more and what costs less on every run, and one cut worth making that loses no result.

## Limits

- Texts first; code only where a text cannot hold it. The owner wants little code (W-794CWD), and the branch already stands at about 2,500 net lines.
- Universal: no word of this product, of its language or of its runner enters `factory/`.
- No second road for an act that has one; a rule stands in one home.
- The next pass and the merge are the owner's.
- `craft` page changes reach the free request: its behaviour changes only by items 1 and 6.
- What the designer cannot settle comes back as a fork with options, never decided.
