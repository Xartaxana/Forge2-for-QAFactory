# Re-review: the fix round on BOOT.md and the factory principles (commit 0496a6bf6)

boot-steps: fit_with_fixes -- F1 to F4 are fixed word for word; the sentence added to P26 is true, but its tail leaves open which original decides for the rest of P26 (F5, does not block)

## Findings of the first review

- F1: fixed. P21 holds the prescribed text once, whole; it agrees with FACTORY.md section 3, gate table, row 6.
- F2: fixed. P17 and P21 end with the prescribed tails, in the page's form; both words' dates match their records.
- F3: fixed. BOOT.md provision 4 holds the prescribed text; boot_page 6078 of 6104, rules_coordinator 63185 of 63187.
- F4: fixed. The cell of the plan row holds the prescribed text; it agrees with P17, and no other line of FACTORY.md says who picks the level.

## The sentence added to P26

- "a goal, not built": true. The package has no recorder (Trail).
- "today the tester saves the evidence": true. The tester's brief in factory/data/assignments.yaml: "Evidence and the output of runs go to the place `delivery` names"; factory/craft/manual-pass.md: proof is a file made by the project's capture command.
- "card A25": true by the card's note of 31.12.2026 (L-389JGZ: P26 "is kept as a goal that this card carries"). Its spec text covers only the replay file.
- No contradiction with the rest of P26: that part states the goal.

## New finding

**F5. P26, the tail, does not block.** forge/project/PRINCIPLES.md, last sentence of P26. By "How this page is read", a line that names the owner's words at its end has those words as its original. P26 was not reworded, yet it now names W-1035EIN there with no scope. In doubt about "typed character by character", a reader is sent to a word silent on it, not to the old Russian text. Replace "(the owner's word W-1035EIN of 01.01.2027; card A25)" with:

> (card A25; for this sentence the owner's word W-1035EIN of 01.01.2027 decides, for the rest of the line the old Russian text)

## Notes for the Lead

- The `open` field of W-1035EIN says the P26 sentence and the fourth outcome wait for her word after the answer, and that both files land after her yes to the final lines.
- W-1035EIN is not in this branch's owner-words.yaml; it must land with or before these lines.
- class completeness: the tails of the three changed principles, the level wording across FACTORY.md.
- replacement texts: F5 re-read; not re-read: none
- probe: none -- docs only

## Trail

- Read: the fix diff whole; the first review, BOOT.md, PRINCIPLES.md; FACTORY.md section 3; manual-pass.md and tester's brief (evidence lines); card A25 (L-389JGZ, spec part 5); W-1035EIN, W-781IMT.
- Script, prescribed texts against the files: F1 1, F2 True True, F3 1, F4 1 (case-sensitive).
- `git grep -niE "recorder|surprise:|evidence\.(py|go)|capture command" -- factory`: four lines, all `capture command` (the positive control), no recorder.
- `python -B forge/tools/size_ratchet.py`: exit 0.
