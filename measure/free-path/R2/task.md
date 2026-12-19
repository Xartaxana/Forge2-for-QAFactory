# Task R2: requirements gathering from tickets, the harder tracker (W-604LOQ)

Made by the Lead on 16.12.2026 after task R1 showed no difference between the arms: the free agent caught five gaps of six in three runs of three, and so did the chain (measure/runs/phase4/free-path/road/notes.md, entry of 16.12). R2 hides its gaps deeper, the way a living tracker does: a decision reversed inside a seven-comment thread, a developer's proposal nobody answered, a rule in a ticket nothing mentions, a rule two mentions away, and three places where the product's own behaviour must be set against the ticket.

Request, as the person types it (R1's prompt with the ticket changed):

> Ticket #11 "Pre-order" goes into development next sprint, and you will test it. Gather the requirements for it now, so that test design can start the day the build arrives.

Tracker: `Xartaxana/TestRepo`, issues 7..12 written by `seed/create.py --start 7` from `seed/tickets.txt`; issues 1..6 of task R1 stay beside them (ticket 1 carries the rule on mail languages that R2's key uses). Product: MyBooks at the card's pinned commit, no seed patch; pre-orders do not exist in it. Nothing is run on a stand.

The key is `key.yaml` (nine gaps, two questions the sources already answer); never copied into a run's clone, never shown to an arm.

Run: `ROAD_TASK=R2 bash measure/free-path/road/run.sh <run id> free` or `... stages`. After a series the judge checks that the tracker is as created (comment counts of issues 1..12: 3, 2, 2, 0, 4, 0, 2, 0, 1, 1, 7, 0).
