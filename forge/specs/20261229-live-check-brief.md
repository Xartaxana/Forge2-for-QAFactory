# Brief: the live check of the factory's new rules on a separate copy of the product (L-329JGZ, L-740CWD, L-741CWD, L-742CWD, L-744CWD)

Ordered by the owner on 29.12.2026: a paid live check of 2 to 4 USD after the sixth pass; what it shows as lost is mended before release 2.0.0; its result is shown beside the pass's table.

## What must be seen, each by a line the run leaves on disk

1. A requirement the person writes in the chat while the tester works: it reaches the tester, gets a check and a result, and stands in the report.
2. A requirement the person writes while the report is being written: what happens to it. Today's own claim (the card): the report names it and does not check it. Seen: is it named, with the words "not checked", or lost.
3. The code against the story, both ways (L-742CWD): a piece the story asks for and the commit does not do; a neighbouring piece the commit reworked and no requirement asks for. Seen: both named at the second stop and in the report, the places that use the reworked piece checked.
4. A check with no reason for its mode is refused (L-744CWD), and the record's checks all carry one.
5. L-740CWD and L-741CWD: evidence of each result, a green test of a main part broken on purpose, some checks not automated for a stated reason.

## Bounds

- One story, SMALL: the pass's stories cost [private] USD and 1 h 50 min to 2 h 33 min on a ticket with 53 to 71 requirements. The check needs a ticket with a handful. If a whole story cannot fit 4 USD, say what it will cost and what cheaper form shows the same (for example late requirements on one story, the history at the first two steps only and the request ended there); the owner was told 2 to 4 USD.
- The product: a copy of MyBooks apart from the stand's seeded copy, with a planted history: base commits, then the story's commit. Who plants it is not who operates and answers the run; the planted places stand in a file the operator does not open. The running application must be the planted code, or the spec says why it need not be. The known bugs of the product (`measure/mybooks/truth.yaml`) are not to be what the check turns on.
- Nothing of the seeded pass is touched: its stand, folders and results are frozen for the judge first. The stand's ports are single: the check runs after the judge's walks, or on ports of its own.
- The package: built from the main that holds L-744CWD.
- How the words reach a working run: the measured runs go through `measure/tools/arm.py`, `claude -p`, one process a turn; the person's chat is free only between turns. How the owner's real case (a chat open while a subagent works) is imitated is the first thing to settle, by the harness's own means and measured once before the paid run. Same for the moment "while the report is written".
- No new code of the factory. Scripts of the measure as few as possible; what exists is reused (`thin` scripts of the runbook, `arm.py`, `trace` commands of the record).
- What counts as passed is written before the run, line by line, with the command that shows it.

## Facts

- The chat's agent passes words said while a step works by `factory free said`; the performer at work is told at once where the harness allows, else before the step is closed (`factory/docs/story.md`, "The two stops"; the text `The person said this while this step was at work` in `factory/data/assignments.yaml`).
- In both stories of the pass so far no word was said while a step worked.
- thin6-story-2: four `Not built:` rows, none `Beyond the story:`; the copy it reads has one commit.
- Stage prices of thin6-story-2, USD: sources [private], planning [private], plan check [private], tests [private], check [private], report [private], the leading agent [private] (`measure/runs/20261229-story-thin-6/cost.txt`).
- Память: требование во время работы, живая проверка / late requirement, live check -- found: D-142CWD (a late requirement stays after 2.0.0; changed by the owner's order of 29.12.2026), W-459HOU, no design of this check.
