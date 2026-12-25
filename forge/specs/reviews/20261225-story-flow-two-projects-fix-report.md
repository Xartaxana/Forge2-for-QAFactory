# Fix report: seams rulings Q42 to Q46 and the places they contradict (t-11030CWD)

By `20261225-story-flow-two-projects-rulings-review.md`. "Seams" = `forge/specs/20261224-story-flow-seams.md`, "D" = part D, "DL" = part D later. Nothing committed; the seeds folder was not opened.

## Findings

- F1 -> applied: seams Q42, the last sentence replaced; "it no longer waits" -> "a first comparison does not wait".
- F2 -> applied: seams Q43, by the one text the verdict gives under F6.
- F3 -> applied: seams Q44, everything from "Quality is rows 1 to 7" replaced (four outcomes as a nested list). The old pointer to `forge/BOOT.md` went with the old text.
- F4 -> applied: seams Q45, the first two sentences replaced. The old second sentence also said that the sha256 rule stays; the rule now stands in D section 6 (Comparable) and seams Q23 only.
- F5 -> applied: seams Q42, a paragraph of its own at the end of the ruling.
- F6 -> applied: seams Q43, everything after its first sentence replaced.
- F7 -> applied: seams Q46, replaced whole.

## Listed places

Part D:
- Section 6, Files -> applied: `card-request.yaml`, `prompt-free.md`, `outcome-a/` to `outcome-d/`, the `checks.txt` text. "the prompt sha256" is kept at its end: the replacement does not name it, and Comparable still needs it.
- Precondition 2 -> applied: the request's sentence stands last in the item, so that "Until that is merged" still points at pull request 188.
- Runs, the fourth run -> applied.
- Runs, the request card -> applied. Added from Q45 and Q43, beyond the listed words: `prompt_template: prompt-free.md` for the free and the request card, and the package for the request card.
- Runs, "That prompt is the text of" -> applied.
- Comparable, the two checks -> applied, after the allowed differences.
- Comparable, "until the third run ends" -> applied: fourth.
- Void -> applied: a bullet of its own after the story's.
- Questions, "in comparison mode" -> applied: "in every run"; the request added as a third bullet in the words of Q43.
- Judge, `save.json` of the free request -> applied.
- Judge, step 3 -> applied: "after the fourth run".
- Row 6 -> applied: "any of the four runs".
- Row 8 -> applied: "the request: `save.json`".
- Row 9 -> applied: "any of the four runs", and per stage for the request.
- Pass line -> applied: "the four runs that count", and the clause on Q44.
- Edges, "Three runs are a direction" -> applied: four.
- Edges, a void run -> applied: `thin-request-1` void again -> `not measured` (Q44).
- What the result decides -> applied.
- Section 5, the operator -> applied.
- Section 5, ao3-wrapper -> applied: at the end of the first paragraph.
- Section 2, table, D-4 -> applied: three cards.
- Section 7 -> applied: ao3-wrapper's story named by its path. Section 7 speaks of no cards, so "three cards" stands in section 2 alone.

Part D later:
- Section 8, "with no bar (C2-8)" -> applied: "with the bar of seams Q44"; the pointer C2-8 went with it, as the replacement has it.
- Section 8, "(waits for C0-3 ...)" -> left, as the verdict says.
- Section 8, Acceptance -> applied.

Frame, Success:
- "two factory runs ... and one free-agent run" -> applied.
- "all three runs go in comparison mode" -> applied, reworded: "the one free request of the same package goes in live mode (seams Q43); the two story runs and the free-agent run go in comparison mode". A plain addition would have left "all three runs" and put the request inside "where nobody is asked".

Count: 7 of 7 findings applied; of 27 place lines 26 applied and 1 left as the verdict says; not applied: none.

## Questions: sentences the verdict does not list, left unedited, with the smallest wording

1. Seams section 9, Q31: "never between the three runs" speaks of these runs -> "never between the four runs".
2. Seams section 12, head: "with no bar on the free-request run" and Q44's "replaces "with no bar"" tell what the design said before. True as history; the grep still prints both. Q44's could become "replaces the earlier wording of part D later, section 8". The head's "Her word moves it up" now reads against F1 (D-9 stays after the later nodes) -> "Her word adds a first comparison before it and gives both a bar".
3. D section 6: "`arm.py`'s arm name stays `free+factory`; the runbook says it leads a story" -> "... stays `free+factory` for the stories and the request; the runbook says which leads a story".
4. D section 14, small choices: "the order story, free, story" -> "the order story, free, story, request".
5. Frame, Success: "It passes when: both factory runs reach" -> "both story runs reach" (the request is a factory run too); the pass list lacks "better than the free request (seams Q44)"; "a bug-or-not question of either arm" -> "of any arm".
6. Frame, Order, step 8: "The thin pass, run by the Lead on her computer" -> "run by the operator (L-646CWD)".

## Contradictions for the Architect (entered as the verdict writes them)

1. The operator is now the Architect's session, while D section 5 has the Architect dispatch the seed writer and write the judge's dispatch with the paths of the key, and D tells the operator to inform "the Architect". Seed knowledge must stay out of that session (L-404PKP): either another session dispatches these two, or the text says what the operator may see.
2. Pass line for ao3-wrapper: D says without condition that row 4 is `not ready`, that "ready" is false, and that row 2 counts of 8; Q42 says of 2, and `not ready` only when the key says so. No sentence of D says that Q42 wins there.
3. Row 7 is counted by tests against the free agent (D) and by roots against the free request (Q44). Both stand on purpose by the verdict; the README needs both numbers, and D's table names only the first.

## Verification

No shell in this role, so `git diff --stat` was not run. For the Architect: `git -C C:/QAFactory/forge2-wt/arch-1224 diff --stat`, and `git status --short` for this new report.

Grep over the four files after the last edit, case-insensitive, one alternation holding the retired phrases and the new ones as the positive control:
- retired: `three runs` in seams Q31 only (question 1); `with no bar` in seams section 12, twice (question 2); `until the third run ends`, `after the third run`, `unchanged, its empty`, `outcome-c/`, `D-9 closes`, `is already merged: test`, `two cards of`: no hit. "three runs that count" and "any of the three runs" are covered by `three runs`.
- control, same call: `until the fourth run ends`, `after the fourth run`, `any of the four runs` (twice), `the four runs that count`, `Four runs are`, `three cards of`, `with the bar of seams`: all hit.

Size: D is now over 40,000 characters (Grep on the whole file). Its size before this round was not measured; `git show HEAD:forge/specs/20261224-story-flow-part-D.md | wc -c` gives it. Nothing was trimmed.

similar: the six questions above are the siblings found in the four files; other files that may speak of three runs or two cards (work list, cards, the other parts) were not searched.
friction: the task forbids edits outside the listed sentences and also asks that no sentence anywhere say three runs; Q31 falls between the two, so it is a question.

## Round 2

By the Architect's answers to the questions and contradictions above. Where this section and the first round differ, this section is the current state.

- Question 1 -> applied: seams Q31, "never between the four runs".
- Question 2 -> applied, both parts: Q44 "replaces the earlier wording of part D later, section 8"; the head of section 12 "Her word adds a first comparison before it and gives both a bar". Her words are untouched.
- Question 3 -> applied: D section 6, the arm name.
- Question 4 -> applied: D section 14, "the order story, free, story, request".
- Question 5 -> applied, three places in the frame's Success: "both story runs reach"; "better than the free request (seams Q44)" after the line on the free agent; "of any arm".
- Question 6 -> applied: frame, Order, step 8, "run by the operator (L-646CWD) on her computer".
- Contradiction 1 -> applied: D section 5, the sentence stands at the end of "Who writes them". No sentence of section 5 has the Architect read the key or the patch (grep `Architect` over D, section 5 read whole), so none is reported.
- Contradiction 2 -> applied: D section 6, directly after the pass line's last sentence.
- Contradiction 3 -> applied: D section 6, row 7, the end of "what is counted".

Count: 9 of 9 applied; not applied: none.

Grep after the last edit, the four files, case-insensitive, one call:
- `three runs`, `third run`, `either arm`, `both factory runs`, `run by the Lead`: no hit.
- `with no bar`: one hit, seams section 12, head: "placed after all later nodes and with no bar on the free-request run". It tells what the design held before her word; the answer to question 2 replaces only the sentence after it, so it stays.
- control, same call: `four runs` 8 hits (D 4, seams 4), `with the bar of seams` 1, `gives both a bar` 1, `run by the operator` 1, `any arm` 1.

D grew again and stays over 40,000 characters; nothing was trimmed.

## Round 3

By `20261225-story-flow-two-projects-rereview.md` (t-11032CWD), replacement texts word for word.

- R1 -> applied: D section 6, the end of the pass line, in place of the sentence of round 2 (contradiction 2); seams Q42, the last sentence.
- R2 -> applied: seams section 2, the paragraph under the table, both changes.
- R3 -> applied: D section 5, the end of "Who writes them", after "sha256 sums only".
- R4 -> not in this round: the work-list record is the Architect's.
