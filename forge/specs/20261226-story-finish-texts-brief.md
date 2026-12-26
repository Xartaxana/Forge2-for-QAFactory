# Brief to the designer: the deep look in the stage `product` and three text fixes (cards L-359JGZ, L-673CWD)

Source: `forge/specs/reviews/20261226-story-finish-analysis.md`, items A2 and A3, section 1 points 3 and 4. The owner said yes to building them (W-835CWD, cited by id). Her standing word W-794CWD: we do not build a harness and we still do not want much code. Her word W-834CWD: the performers of a story do not talk to each other, everything passes through the story record.

One draft, two nodes with disjoint text passages; one builder will build both, since both write `factory/data/assignments.yaml`.

## Node A. The deep look in the stage `product` (L-359JGZ)

**Goal.** The story's product look uses the craft page `deep-look`, as the free request's performer does. Both free requests of the repeated pass found the two-orders-at-once bug (card 25) and card 9; no story found card 25.

**Facts (the Lead's, with their carrier).**
- the free request hands its planner and worker the page `deep-look` | `factory/data/free-stages.yaml`, row `free_plan` | `"test_page":"deep-look","view_page":"manual-pass"`
- the story's `product` row hands `stand`, `test-data`, `exploration`, `questions-to-person` | `factory/data/stages.yaml`, row `product`, cell `craft` | read by the Lead
- the story's `plan` and `tests` texts already send their performer to `%(task)s/pages/%(test_page)s.md` | `factory/data/assignments.yaml`, `performer` rows of `plan` and `tests`; the filler `story_brief.go::storyOwn` (`test_page`: `r.table[0].TestPage`) | read by the Lead
- the product performer's text asks for "a first look as a user would, a row per look as you make it" and names no page for it | the `performer` row of `product` | read by the Lead
- node S1-10 as written in `forge/specs/20261224-story-flow-part-S1-later.md` is another thing: a separate `explore` launch before the gate of `reds`, on a finding `kind: goal` (estimate 40 code lines); a stub row `explore`/`reds` stands in `assignments.yaml`
- the measured price of a story is a floor per launch (analysis, section 1 point 2), so a new launch is the dear way

**Direction the Lead gives.** The page reaches the performer of `product` inside its own launch, by data and text; no new launch, no new brief kind. S1-10's separate launch is not built now. If the draft finds that the page cannot do its work without code, or that the separate launch is needed for what the pass showed, return it as a fork with the cost of each side. Say what happens to the stub row `explore`/`reds` (kept idle, or removed with its readers).

**The draft must say:** where the page is named (the row's `craft` cell, the performer's text, or both, one home); how the looks are recorded so that the report's "looked beyond the requirements" part can list them (`forge/FACTORY.md` section 9: each look a row, "found nothing" too, with a reason); what the stage's gate reads of it, if anything (no new predicate); how deep it goes against the stage's price (the page is long: say what the stage is told to take from it).

## Node B. Three text fixes, no code (L-673CWD)

1. **A question is asked at the stage that met it, not kept for the report's list.** Case: F4 of `measure/runs/20261225-story-thin-2/README.md` (story 1 kept five questions for the end of the report although it had asked six while it went; story 2 kept three). Today's texts that send a question to the end: the `product` performer's "prepare it for the report stage in two `findings` rows ... Do not wait for the answer"; `part_story`: "what it sends to `questions_open` is, before the report stage, a `findings` row with `kind` `question`"; `part_ask_bug` already asks at once. Keep what is right in them: nothing waits for an answer in a comparison or night run, and a question nobody can be asked is still shown at the end.
2. **The report and the bug files hold no requirement or check number and no word of the factory.** Case: F5 of the same file; `forge/specs/reviews/20261226-thin-pass-2-judging.md` section 4 (REQ- and CHK- numbers, "record", "every stage", "No critic has read this work", a path under `.work/free/`). The report performer's own text orders one of them: "Say in one line that no critic has read this work when none has." The honest content of that line must stay in the story's terms (what was not checked by a second reader), factory/RULES.md, Delivery and reporting. Item 4 of the track (the critic, drafted apart) will change who has read the work: write the line so it holds with and without a critic.
3. **A red whose cause cannot be established is put to the person as "bug or not".** Case: card 18 of story 2: `forge/specs/recon/20261226-thin-pass-2-lost-roots.md` (RED-11, cause "not established", "Not judged a bug"; nobody was asked). The door exists: `factory free ask --bug` (`part_ask_bug`).

**For each fix the draft names** the one home of the rule (a craft page under `factory/craft/` or a row of `factory/data/assignments.yaml`; the cheapest place to meet it, one home per rule), the sentence as it must read, the sentences it replaces, and every other place that says the same thing or the opposite (a case-insensitive search with a positive control, its pattern and hit count). Texts are terse: every run pays for them (factory/RULES.md, Writing factory code).

## For both nodes

- `project differs:` and `free agent:` answers, the `otherwise:` table, the variety walk, the invariants touched (factory/RULES.md by heading).
- An estimate of nonblank code lines (expected 0 for node B) and of words added to data; `test:` lines: which existing test pins each changed text (`story_brief_test.go` holds the briefs), strongest first.
- Free request texts change only where a rule is shared by both roads; say which.
- English, no Cyrillic in `factory/`.

## Not in scope

The cost node (item 1: `groups_max`, the `tests` launch); the critic (item 4); stops; a new section or field of the record.

## Readers

`forge/specs/recon/20261226-story-finish-readers.md`. The draft quotes it and answers every reader of a file it changes.

## Память

not searched: cloud host (`forge/tools/memory.py find` is refused there).
