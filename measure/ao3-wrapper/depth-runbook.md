# card: L-646VET
# The check of pull request 207 on a story: `ao3-onboard-depth-1`, then `ao3-story-depth-1`

What it answers: does a factory that asks once how deep each non-functional type is checked (N1), and whose plans use the
answer (N2), still find what the factory of `main` finds on the same story, and at what price. It runs AFTER the pass of
`runbook.md` (session ca8be048, agreed 30.12.2026) and changes nothing in it. PowerShell on the owner's Windows computer.

**Not started without the owner's word on the price**: she put the paid run off on 25.12.2026 (W-812CWD). Measured on MyBooks:
16.40 and 18.69 USD for a story (sixth pass, 29.12.2026). The onboarding's price is not measured; take that of `ao3-onboard-1`.

## Before
1. The pass is over and judged. Its `README.md` under `measure/runs/` names the commit and the digest of its package and its store.
   Still in place: `C:/QAFactory/ao3-runs/packages/final`, `onboard/knowledge.yaml`, `ao3-runs/ao3-story-1`, the emulator image.
2. The two packages differ by pull request 207 alone. `$base` is the commit of the pass's package; it is merged into the branch, and
   nothing later is:

       git fetch origin; git merge-base --is-ancestor $base origin/claude/tender-brown-izhd57; $LASTEXITCODE     # 0
       git diff --stat $base origin/claude/tender-brown-izhd57 -- factory

   Expected files, no other: eight pages of `factory/craft` (`onboarding`, `check-selection`, the six type pages),
   `data/assignments.yaml`, `data/knowledge-keys.yaml`, `tools/rows/testdata/briefs/golden.json`. Another file: the comparison does
   not hold; the branch is made again from `$base`, or `main`'s arm is run again on the newer commit (its price asked first).
3. A worktree on the head of the branch; every command below runs from its root. `Once` of `runbook.md` with
   `$res = "measure/runs/<first day>-ao3-depth-1"`, then, before the proxy lines:

       python -B forge/tools/factory_build.py package C:/QAFactory/ao3-runs/packages/depth

   The commit and the digest go into `$res/checks.txt`. Then the proxy lines and steps 3 to 5 of `runbook.md`; step 5 prepares
   `onboard/card-depth.yaml` only, under the name `check-onboard-depth`, removed after.

## The onboarding
4. Section 8, N6 of `forge/specs/20261229-second-project-run-spec.md`, steps 1 to 6, with `$m/onboard/card-depth.yaml` and the run
   name `ao3-onboard-depth-1`. Clean with `-Since` the start of `ao3-story-1`. The store goes to `onboard/knowledge-depth.yaml`,
   replies to `$res/answers/`.
5. Answers: a question the first onboarding got too has the same words as there. The question on depth has this one, the operator's own
   until the product owner's word: **"a; accessibility c; localization x"** (a quick look for all, written test cases for
   accessibility, localization not checked in this project).
6. Read, and write into `$res/README.md`:
   - the ask holds the depth question once, numbered, with its four lettered depths, the option x and how to answer;
   - 10 questions at most; which question of the first onboarding is missing, if any;
   - a line "Your project already has its own way" stands for a type only where the project has a rule or a practice for it;
   - the store holds a `depth.` row for each of the six types, less one whose own way was shown and not named in the answer:
     `accessibility` written test cases, `localization` not checked, the others a quick look, each with the answer as its source;
   - the other rows of the two stores side by side, by topic: what differs besides depth.
   A depth row with no answer behind it, or no question on depth: stop, no story is run, the defect goes back to the branch.

## The story
7. "Per run" of `runbook.md`, steps 8 to 14, with one line of its own:

       $run = 'ao3-story-depth-1'; $arm = 'free+factory'; $card = 'card-story-depth'; $since = (Get-Content "$r/ao3-onboard-depth-1/free+factory/run.json" -Raw | ConvertFrom-Json).start

   The words of the replies are those `ao3-story-1` got: its `questions.md` and `answers/` are read first. The price stop is 20 USD.
8. Read at the stop after the check plan, before "go on", and keep the shown text:
   - the plan names the types this project checks, each with its depth and where the depth comes from;
   - accessibility has written test cases for what the story touches; the others a quick look, or "not applicable: why" on a shared line;
   - localization is not named; the story states no requirement in it.
   What is missing is a result, not a reason to correct the arm.

## Judged side by side
9. The tests and the broken builds of steps 16 and 17 of `runbook.md` for this arm; those of `ao3-story-1` stand from the pass.
   Then `outcomes.py --res $res <judge folder> a=... b=...` over BOTH stories, `ao3-story-1` and `ao3-story-depth-1`, letters by a
   throw. If it needs a file the pass keeps in its own `$res`, copy that file and say so.
10. A fresh critic who operated no run reads both with the brief, the truth file and the ten rows of the pass, side by side. The scores
    printed by the pass are not used and not shown to it. After its rows are written, it reads the plans for the lines of step 8.

## What speaks against the change
Any one of these: a bug of the truth table that `ao3-story-1` found and this story missed; a false bug it did not report; checks spent on
localization, or on a type the story does not touch; a depth called the person's choice with no answer behind it; load or a security scan
begun because of a depth. A price or a time over that of `ao3-story-1` is shown with what the money went on: written cases for
accessibility are the change's purpose, work on types the story does not touch is a loss.

**One run a side is a direction and no proof.** On MyBooks two equal runs differed by 2.29 USD (16.40 and 18.69), so a smaller gap says
nothing. The README says so, and says which answers were the operator's own. A bug missed once is a reason for one more run, at the
owner's word, before the change is refused.

Not covered here, and still owed by section 7 of `forge/specs/20261224-nfr-depth-onboarding-spec.md`: the answer "do not know", the
requests that name a type (accessibility, localization, a requirement in a type put aside), and MyBooks with its eight bugs.
