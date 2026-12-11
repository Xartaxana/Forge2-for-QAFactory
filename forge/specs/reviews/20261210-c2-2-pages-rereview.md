# Re-review t-10079PKP: C2-2 fix round, b845336..0da2b37, branch w/t-10065PKP

## Verdict lines

- overall: blocker -- 15 of 16 fixed as prescribed; F7 changed beyond: the new sentence moves the onboarding-gap question to the first-need stage, which contradicts card rule (6) and TQ-71 (R1). 1 blocking finding; failure_class: capability
- F1: fixed -- "a source it cannot read" has left the factory-owned list. The page now says "the three answers of the next rule hold in every mode, none of them a pass". This matches A28 (b): `source_unreadable` keeps FR-50's three answers, none a pass
- F2: fixed -- "'Ready once you finish the checks left with you' is never given while a failure or a product gap stands", the verdict's text verbatim
- F3: fixed -- the regression-list defect sentence is verbatim, and kind 1 is still listed
- F4: fixed -- (a) the whose-gap Good form now offers pass / stop with price lines and what was tried, and every price word is from the W-233 list ("a record only", "nothing more", "goes to the report as open", "nothing runs", "not ready"). (b) The stand option (a) now ends "the story: waits.". (c) The non-approval option (c) has a "you: your work outside: ..." line. (d) Weak forms were added to the stand and non-approval examples
- F5: fixed -- the verdict's sentence verbatim, replacing the "probe proved unreachable" sentence
- F6: fixed -- L64 and L65 are cut to the card's words. L39's last sentence is deleted (L82 still carries it), and so is L16's comments clause. L41 and L79 are merged (L41 kept, `amend:A31` added). L55 and L69 are merged into L69 with `slices:A4, amend:A31`
- F7: changed beyond -- see R1
- F8: fixed -- the verdict's sentence verbatim
- F9: fixed -- "a closed set of answers, the price under each option; how to answer, last". The page also says "for example in three lines"
- F10: fixed -- the page cites `factory/data/source-outcomes.yaml` and the inline list is gone. The Examples sources line (requirements L140) still shows the words
- F11: fixed -- "any other is controlled at first use and recorded there" (there = the project's knowledge)
- F12: fixed (first option) -- "they hold by default" is gone, and the norms are now "shown at the stop as assumptions are shown: her answer confirms them". This agrees with questions "silence adopts nothing"
- F13: fixed -- the coverage-design sentence was added to requirements L16
- F14: fixed -- commit 0da2b37's message names refs:D2, refs:D3, A31 L12 matrix form and the "Factory defects" section. If the branch is squashed, the landing commit must keep these names (note, not a finding)
- F15: fixed -- "ask one blocking question, at once" and "is a blocking question". `grep -i critical` over the three pages returns 0 lines; control: `grep -c -i blocking` on requirements.md returns 3
- F16: fixed -- How to ask gains "Before it sends a question, the asker reads its outgoing text for form-field names, plugin paths, dispatch ids and internal row ids not explained at first mention". These are RULES Text shown to a person's words. The tag `(card:C2-2)` is the Lead's ruling
- new rules beyond the verdict: one (R1). The other added text is the verdict's own wording, tags (the Lead's rulings), or example content that applies L18's "write what you tried"
- probe: none -- docs-only gate, no new behaviour
- class completeness: I walked the onboarding / first-stop axis over the three pages (`grep -i "first-need|first need|onboarding|first stop"`, 1 hit, questions L22 = R1). I walked the price-word axis over every changed option line in Examples. I walked the duplicate axis over the requirements bullets that F6 touched

## Findings

**R1 (blocks; F7 changed beyond)** questions.md:22, the added sentence: "A gap known since onboarding is asked with the sources its entry applies, at the gap's first-need stage (C4-12)."
Source: card rule (6) (C2-2, part2b) reads "a gap known since onboarding (its entry `applies` `sources` and the gap's first-need stage, C4-12) or the first look ... is named at the first stop, asked with the understanding, never after stages ran on it". Here `applies` is a field of the onboarding entry, and `sources` is the stage id it applies to. C4-12 (part3b, onboarding LOOK step) writes "an entry `applies` `sources` and `else`". TQ-71 says "a gap known since onboarding is named at the first stop, so stages are not sent back".
The fix reads `sources` as documents and moves the question to the first-need stage. That contradicts the same bullet's first sentence ("never after stages have run on it") and the card.
Input -> wrong output: onboarding recorded "no stand" with first need at the run stage -> the asker following this page asks at the run stage, after sources and plan ran on it. The card wants it named at the first stop.
Fix (questions.md:22, as F7 prescribed, next to the first-look gap): "A gap known since the start (a missing stand, access or tool, seen at the first look, or known since onboarding: its entry applies to the sources stage and to the gap's first-need stage, C4-12) is named at the first stop and asked together with the understanding, never after stages have run on it." Delete the separate onboarding sentence.

## Seam and class notes

- The F6 merge puts a `slices:A4` sentence into "Where bugs hide in requirements", which is an A31-carried section. The verdict prescribed this merge, so it is not a finding.
- The access rule gains `amend:A28`. This is a tag, which is the Lead's ruling.

## Spot-checks

- A28 (b) for F1: part8, "`source_unreadable` -> FR-50's three answers ... (`source_unreadable` keeps FR-50's three, none a pass); the form and the `questions` page say so". The page matches.
- RULES Text shown to a person for F16: "the asker reads its outgoing text for form-field names, plugin paths, dispatch ids, and internal row ids not explained at first mention, before it sends (the `questions` page)". The page matches.
- English only: `LC_ALL=C grep -c -P '[^\x00-\x7F]'` returns 0 for each page.

## Trail

- Read: the dispatch; the verdict 20261210-c2-2-pages-review.md (whole); the fix report (whole); `git diff b845336..0da2b37 -- factory/craft` (whole, 3 files, +29 -24); `git log -1 --format=%B 0da2b37`.
- Greps: part2b card rule (6); part3b `applies` (C4-12 LOOK step: "an entry `applies` `sources` and `else`"); topic-person-questions.md TQ-71; RULES.md "outgoing text"; part8 `source_unreadable`; `grep -i critical` and the `blocking` control; the non-ASCII count; the onboarding/first-stop axis grep.
- `git status --porcelain` in the builder tree: empty. I changed no git state.
