# Levels: check at the lowest level where the behaviour shows

## Outcome

Each check sits at the lowest level that can observe the behaviour through a stable interface, with a reason where it sits higher. The level names are the project's own, mapped by you onto the factory's default rungs. Where the project lacks a level a planned check needs, that is asked once with the reason, then the answer is followed and recorded. Checks that differ by one branch are merged. Level words, where checks go and how they are grouped are defaults under the index's common rule.

## Craft

- A level comes from the execution boundary, not from a directory, a language, a helper or a page object. Judge it by what the check really runs through. Keep the channel (how it is driven), the runtime and the framework apart from the level. A candidate test whose boundary you cannot establish is a named gap, not a level; a boundary no default rung fits is written as other with words.
- The default rungs are unit, api, integration, e2e_ui, manual and exploratory; you map the project's level words onto them and keep the project's word on the check. Check at the lowest rung where the behaviour shows through a stable interface, never one tied to the code's inner structure, higher only when nothing lower sees it, and say why when you go higher; a check at a high rung names its risk, and a level with no reason is a finding. When a check at a high rung fails and no lower check fails with it, look for a lower rung that shows the cause; where one does, add the check there, so the next failure points at the cause and not only at the path.
- Where the change alters an interface other programs use, check it at that interface, below the screens that call it, where every consumer meets it; whether the change breaks them, against the project's contracts or published description where it keeps them, is judged as the `api-and-contract` page says.
- After you have decided what is worth automating (see the automate page), the project's own pyramid shape decides how much sits at each level, and no case ceiling by story size applies.
- Several checks that share one requirement and one start-and-action form are merge candidates: one check with several values when a failing line still names the check and the branch. Keep them apart only when one failing line could not tell the branches apart, or the level differs. A check automated at the user-path level says whether a lower level is possible: "lower level: impossible, <why>" or "lower level: <level>, <why>". One walked by hand owes no reason for its level.
- When the project has no level a planned check needs (no end-to-end level at all, for example, because another team does it), do not refuse and do not adopt silently: ask once, with the reason you ask, whether to confirm the project's shape. After the answer, adapt the plan and record the answer; the answer is followed from then on.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does each check sit at the lowest level that can observe its behaviour through a stable interface, with a reason where it sits higher?
- Is each level word of the project mapped to a rung?
- Was a level the project lacks asked once, with the reason, and the answer followed?
- Are checks that differ by one branch merged?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- a check above the lowest level that can observe the behaviour through a stable interface gives its reason
- the project's level word is mapped to a rung

## Examples

A level chosen low, and a high one with its risk (product: a parking permit portal).

- Low: "The renewal fee is rounded to whole cents": a check on the fee code alone, at the matching default rung, sees it; an end-to-end check adds time and nothing more.
- High, with reason: "A paid permit appears in the user's list after payment returns from the payment provider": only a path through the real provider redirect and the list shows it; risk: a paying user sees no permit.
- Merge: "renewal with a 1-, 3- and 12-month term" differ only in the value entered and the expected date: one check with three values, each named in its message, so a red line shows which term failed.
- Mapping the project's words: the project says "smoke", "contract" and "ui-flow"; you record that "contract" and "ui-flow" each map to the matching default rung, and that "smoke" is a selection of checks, not a level.
- A missing level: the project has no end-to-end level because the portal team runs it. Ask: "Your project has no end-to-end level. I plan the payment-return path as an API-level check plus one hand check by me. Is that right?" Then follow the answer.
