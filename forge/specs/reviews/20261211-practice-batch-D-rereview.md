# Re-review: craft practice batch D, fix round (t-10115PKP)

Reviewed: w/t-10109PKP at 352fa9d (worktree /home/user/wt/t-10109PKP), fix diff 2bed4f1..352fa9d (check-selection.md, deep-look.md, manual-pass.md; 10+/10-), against the verdict forge/specs/reviews/20261211-practice-batch-D-review.md (F1-F6 replacement texts) and the builder's sibling report (5 hits of "requirements are silent").

overall: blocker -- 0 open findings in the fix diff (F1-F6 all fixed verbatim); 4 blocking sibling hits of the F1 class (S1, S2, S4, S5) and 1 non-blocking (S3), each with a replacement text below for the Lead to apply; failure_class: spec (D1 and the first review did not list these siblings; the builder found and named all five). Proposal, the decision is the Lead's: once the five texts are applied, a mechanical close is enough (the grep in the trail shows 0 hits of "requirements are silent" over factory/craft, and witness G and D PASS), no third critic round.

## Verdict lines

- F1: fixed -- deep-look.md:12, second sentence now "Where the requirements and those sources are silent, ..." (same text as the finding)
- F2: fixed -- check-selection.md:63, the "Edges of input" bullet is word for word the F2 text
- F3: fixed -- deep-look.md:58-62, all five lines word for word the F3 block (a must-hold per scenario, "buying or adding")
- F4: fixed -- deep-look.md:14, "the oracle decides, never what the code happens to do"
- F5: fixed -- manual-pass.md:25, word for word the F5 text (stand at hand, cut by the bug page, clean start, worst effect)
- F6: fixed -- deep-look.md:38, word for word the F6 last sentence
- F7, F8: not in the fix diff, which is correct: F7 is a record for the Lead (correct the spec amendment line to "Examples") and F8 is a line in the builder's report; both stay open with the Lead
- S1 questions.md:15: F1 class, blocks -- see S1
- S2 exploration.md:12: F1 class, blocks -- see S2
- S3 exploration.md:26: F1 class (it is the page's Good example), does not block alone -- see S3
- S4 red-analysis.md:25: F1 class, blocks -- see S4
- S5 manual-pass.md:14: F1 class, blocks -- see S5
- duplication and consistency: none found in the fix diff: the replacement texts were compared with the finding texts by script, and the fix adds no second home. Grepped "requirements are silent", "silent on", "requirement it breaks" over factory/craft
- code quality: none found: no code in the diff
- tests: fit -- witness G and D reran PASS on 352fa9d. G checks the F1/F3/F4/F6 phrases are present and the old ones gone; it does not cover F2 or F5 (checked here by script, all six True)
- class completeness: the five builder hits were walked, plus the neighbour axis "the requirement it breaks" in the same sentences and pages. Analogs outside the five: manual-pass.md:26 (in batch D's page; text proposed in the class notes) and bug.md:5 (the summary line; bug.md:22 already says "the expectation it breaks and its source"). manual-pass.md:21 ("A requirement silent on the time is no reason to doubt") is not the class: it widens, it does not narrow
- one road: fit -- text only
- probe: none -- docs-only gate, craft wording, no behaviour to mutate

## Findings (sibling hits)

The test for each hit is one input: the story is silent, the product's docs say "more than 4 seats is refused with a message", and the page silently clamps to 4. The craft's oracle rule (exploration.md:11, deep-look.md:12, requirements.md:54 "spec ... precedent", questions.md:44) quotes the docs, so this is a breach. A hit is F1 class when, on that input, it gives a different outcome (ask the person, or "never a bug").

S1 (blocks; questions.md, outside batch D owns, executor: Lead) questions.md:15 -- "what a requirement means when the requirements are silent or contradict each other or the code" is on the ask-only list. On the input above it makes the docs-answered value something the person owns, while :44 on the same page asks only when "requirements and the other named sources" are silent. Replace that clause with:
"what a requirement means when the requirements and the other named sources are silent or contradict each other or the code"

S2 (blocks; exploration.md, outside owns, executor: Lead) exploration.md:12 -- it directly follows :11 "The oracle is the requirement or another named source ...", so it has the same structure as F1. On the input it sends the clamp to questions instead of a row against the quoted docs. Replace the second sentence with:
"When the requirements and the other named sources are silent on what you see, or it looks suspicious, ask through the `questions` page: it is no bug yet, and no test rests on it before the answer."

S3 (does not block alone; same round, executor: Lead) exploration.md:26 -- this is the Good row that a model copies. It shows a look that checked only the requirements and then asked. Once S2 is fixed, the rule line governs. Replace the last clause of the quoted row with:
"The full class shows no waiting-list link and the requirements and the other named sources are silent on a full class -- asked."

S4 (blocks; red-analysis.md, outside owns, executor: Lead) red-analysis.md:25 -- this is the page's only statement of where an expectation comes from (:23 says only "an oracle settled before you read"). "a bug, with the requirement it breaks; ... or a place the requirements are silent on, which is a question for the person, never a bug" makes the docs breach in the input "never a bug". In requirements.md:54's words, "requirement" is only one of the oracle words; spec and precedent are the others. Replace the sentence "Then say which it is: ... never a bug." with:
"Then say which it is: a bug, with the requirement or other named source it breaks, quoted; not a bug, with the words you saw; or a place the requirements and the other named sources are silent on, which is a question for the person, never a bug."
The next sentence ("an expectation the factory derived itself is no requirement") stays: a self-derived expectation is not a named source.

S5 (blocks; manual-pass.md, a batch D page) manual-pass.md:14 -- "Where the requirements are silent, record the question and go on." On the input the doubt becomes a question, not a breach to cut and repeat by :25. Replace with:
"Where the requirements and the other named sources are silent, record the question and go on."

## Seam and class notes

- Analog in the same page as S5 (Lead's call whether to widen the round; not ruled as a hit, by the non-goals): manual-pass.md:26 "is confirmed by holding the requirement it breaks". On the input, a docs-only breach has no requirement to hold. Proposed: "is confirmed by holding the requirement or other named source it breaks, quoted,".
- bug.md:5 "it names the requirement it breaks" is the page's one-line summary. bug.md:22 ("the expectation it breaks and its source, quoted") governs and is broad, so no fix is proposed; it is named for the Lead.
- Wording: S1-S5 use "the other named sources" as questions.md:44 does, and deep-look.md:12 uses "those sources" (F1, where the list sits in the sentence before). Both forms point to requirements.md as the place to look.
- Seams: the fix touches three pages in place, adds or removes no bullets, reorders nothing, and keeps LF endings (CR count 0 on all three).

## Spot-checks

- All six F texts were taken from the review by regex and searched in the worktree pages: F1-F6 True. Positive control: the extracted texts are present in the review (assert).
- Old forms are gone: grep "requirements are silent" over factory/craft gives exactly the 5 builder hits and none on deep-look. Positive control: "requirements and those sources are silent" hits deep-look.md:12.
- questions.md, exploration.md and red-analysis.md are unchanged by batch D (`git diff --quiet 58c368c 352fa9d` exit 0). The hits come from base, not from this branch.
- red-analysis.md has no oracle-source line: grep oracle|named source|expectation hits :14, :23, :25, :47, :49, :59, :63, :101, and none of them lists sources.
- Worktree `git status --porcelain`: empty.

## Trail

- Read: the verdict under fix (whole); `git diff 2bed4f1..352fa9d` (whole); questions.md:15 and :43-51, exploration.md:11-12 and :20-28, red-analysis.md:23-25, manual-pass.md:14, :21, :26, bug.md:5 and :22, requirements.md:53-55 (oracle lines); witness.py REQ/GONE for G.
- Ran: `git log --oneline -3` (head 352fa9d); `git status --porcelain` (empty); the script comparing F1-F6 texts (6 True); `grep -rniE "requirements are silent"` (5 hits) with its control (1 hit); `grep -rniE "requirement it breaks|requirements? (are|is) silent|silent on"` (10 hits, walked above); CR count (0, 0, 0).
- Witness: `python -B .../edits-1/witness.py /home/user/wt/t-10109PKP G` -> `PASS` exit=0; same with D -> `PASS` exit=0.
