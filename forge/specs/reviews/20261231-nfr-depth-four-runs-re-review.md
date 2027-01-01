# Re-review t-11818MOB: the fix of F1 to F11 (660552359..db3462536)

- fix diff: fit_with_fixes -- all of F1 to F11 closed; the fix leaves N1 to N5
- no finding blocks the merge; N1 to N4 go in before `first.ps1` freezes the package

## F1 to F11

- F1 closed: `free_plan`, `golden.json`, `FACTORY.md`; wording: N1, N2
- F2 closed in the bullet; its twin: N1
- F3 closed: Order
- F4 closed: reply, plan; arrival in the store: N4
- F5 closed: Order; scripts
- F6 closed: `story_plan`; `onboarding.md`
- F7 closed: The onboarding
- F8 closed: Order; the second stop precedes testing
- F9 closed: `prompt-story-nf.md`
- F10 closed: How judged
- F11 closed: commit message

## Sentences past planning

1. Requirement in a type put aside: closed in every reader; no sentence asks the person. Wording: N3
2. "Ask whether it is for the whole project": closed, `check-selection.md`

## New faults, with replacements

**N1, before the runs.** `check-selection.md:93` still asks "Is every non-functional type this project checks in the plan...?". Input: run 4, two types. The planner or a checker holding this page answers no and adds security. Replace the line:

> - Is every non-functional type that the part Non-functional types asks of this plan in it, with its depth, where the depth comes from, and its checks or "not applicable: why"?

`free_plan`, same class: "also names the non-functional types this project checks." ->

> also names the non-functional types this project checks, or, when the request asks only for certain types, those alone.

**N2, before the runs (the first review's text).** "Nothing else of the plan changes by these types." forbids what the new actions need. Input: run 1, security autotests. The planner leaves their folder out of `outputs`; by `changes.go::madeHere` the end then asks the person whether to keep the files. Replace the sentence:

> The plan's other rules hold for these actions as for any other: the files they make outside `.light-factory/` stand in `outputs`, and their pages count when you draw the checkers' pages. The route, `targets` and the other actions stay as they would be without these types.

Regenerate `golden.json` after N1 and N2.

**N3, before the runs.** Six type pages, "it is checked only when the request asks for it or ... and then that requirement alone". Input: the request asks for privacy and the story states one such requirement: only that one is checked. Replace in each page:

> it is checked when the request asks for it; when the request does not, only a requirement of it that the story states is checked

**N4, before the runs.** The device limits reach the runs only through the store; the gate checks only `depth.*`. If they are dropped, a run may start a second emulator that reaches the real site: void. In the plan, after "its source the answer", add:

> , and a row that says what the one emulator can show, that there is no other Android version and no real phone, and that no other emulator is started

**N5, not before the runs.** The usage lines of `ao3-run.ps1` and `ao3-answer.ps1` say `[-Cap 10800]`: write `[-Cap 20100]`. The commit carries no `docs:` line; put into the next one:

> docs: none -- factory/docs/knowledge.md already says that the plan names the types with their depth

## Verdict lines

- class completeness: all siblings named, story briefs, docs walked; left: N1, N3
- edges: two types alone: N1; the others held
- DUPLICATION AND CONSISTENCY: N1. CODE QUALITY: no code
- one road, otherwise, VARIETY: own type -> `other`
- factory node: answers present
- CI: none on db3462536; not pushed; pull request 207 is CONFLICTING
- probe: none -- texts only; tests forbidden
- replacement texts: N1 to N5 re-read; N1 to N3 traced on a full, a two-type, a put-aside and an autotests-only request; not re-read: none

## Trail

- Golden paragraph compared by script: equal in 3 cases
- "it waits for their answer": 1 line before, 0 after; "put aside" read at every hit in `factory/`
- Not checked: the live stand; golden by its test
