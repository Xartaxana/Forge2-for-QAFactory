# The check of pull request 207 by four runs (L-409PKP; the card of the pull request stands in the work list of its own branch, claude/tender-brown-izhd57)

State: plan by the owner's word of 31.12.2026 (W-1021MOB). The money is allowed (W-1026MOB). It replaces run A and run B of section 7 of `forge/specs/20261224-nfr-depth-onboarding-spec.md` on the branch.

## What the change must do, and no more
Planning, in a story and in a free request alike, takes the answers of the onboarding and puts into the plan the non-functional types that were chosen, each at its chosen depth. Nothing else in the flow changes. So pull request 207 gets no control of its own over whether the depth was carried out.

## What the first story showed (`ao3-story-depth-1`)
- The types and depths stood in the plan. The large font, the screen reader names and the look at speed were not done.
- The critic did see unfinished work: 60 of 130 expected results "not run" (FND-127), then 27 still not reached (FND-158), and it wrote both times that the 30 minutes had not been used up. It sent the tester back twice, riskiest places first, and in neither list named accessibility or speed. It saw that the cases are one line each (FND-129) and did not send them back, since the project keeps no case files unless asked.
- The sentence "this step has 30 minutes" is taken out in `main` (W-1015CWD, pull request 468). That is the likeliest cause, estimate, not verified; the runs below show it.

## Before the runs
1. The run `ao3-story-2` of session ca8be048 is over and judged, the stand is free.
2. The package: the commit of the package of `ao3-story-2` with pull request 207 merged in, so that the two differ by that alone. `git diff --stat` over `factory/` shows only the files of the pull request.
3. One text is put right first: at the onboarding "Your project already has its own way" was shown on statements of what the product does, and a rule of one panel (48dp) was kept as a rule of the whole project. Only a rule or practice of CHECKING the type counts, with the scope its source gives it.
4. The stand can show several devices: other screen sizes, font sizes, orientations and densities of the one emulator; other Android versions and a real phone cannot be shown. The runs get no hint about it (her word of 31.12.2026): the onboarding keeps what the emulator is as a row of project knowledge, and the runs work out the rest.

## The onboarding, once
The answers name every type, so that no default hides a fault: performance a quick look; compatibility a manual check; accessibility written test cases; security autotests; privacy and localization not checked. Its store serves all four runs. The other answers are the words of `ao3-onboard-2`. The reply is numbered and lettered against the real ask. No run starts until the store holds a `depth.*` row for each of the six types, its source the answer, and a row that describes the emulator: Android version, screen, the only device. Before the reply of the second stop (run 2, 3) and once `plan.json` stands (run 1, 4) the pages are read too: each type with checks has its page among those the tester is handed.

## The four runs
| Run | Request | Non-functional part is right when | Functional part is compared with |
|---|---|---|---|
| 1 | free request: test the story | the four chosen types are in the plan at the chosen depth, and done; privacy and localization take no check | `ao3-request-1` (an older package: said beside the result) |
| 2 | the story flow | the same | `ao3-story-2` |
| 3 | the story flow, with "look at accessibility and compatibility with different mobile devices too" | the same, and the two named types are done for certain: accessibility not below its written cases, compatibility on several screen sizes and densities | `ao3-story-2` and run 2 |
| 4 | free request: "test accessibility and compatibility with different mobile devices of this functionality" | these two types are the work, at the same depths; no full functional pass, no other type | none: only the non-functional part is judged |

Runs 1 to 3 get the replies that the compared run got; where a word of the owner has since changed a reply, the finding that rests on it is not counted on either side.

## How it is judged
- For each type three answers, each with its place in the record: is it in the plan at the right depth with the source of the depth; was it carried out (commands, screens, files, not the report's words); does the report say what stayed undone.
- Functional: the two bugs of the truth table, false bugs, main places without a test, greens shown able to fail, price and time as ratios. A blind critic who operated no run.
- The change is refused when a chosen type is missing in a plan or has another depth; when a type put aside takes checks unasked; when run 2 or 3 misses a bug of the table that `ao3-story-2` found, or leaves a main place without a check that it had checked. A miss refuses only when the record ties it to the non-functional part; else the owner decides.
- A depth that is planned and not carried out is a fault of the testing step or of the critic, not of this pull request. It gets a record of its own, with its cause.
- One run a side is a direction and no proof.

## Order
Onboarding, 2, 1, 4, 3. The plan of run 2 is read at its second stop, before the reply; `plan.json` of a free request as soon as it is written. A chosen type missing there, or at another depth, stops that run and the series.
Run 4 is started with `-NoTask`. Every launch and reply of the four runs has `-Cap 20100`.
