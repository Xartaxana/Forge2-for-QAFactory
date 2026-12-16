# Task R1: requirements gathering from tickets (W-604LOQ, W-605LOQ)

Made by the Lead on 16.12.2026. The owner asked for the same experiments as U3 on another kind of work: the errors are hidden in the incompleteness of the requirements; the agent must ask when something is unclear or contradictory, read the comments and read the mentioned tickets. The tickets are GitHub issues in the private repository `Xartaxana/TestRepo` (created by the owner for this, attached to the session), written by `seed/create.py` from `seed/tickets.txt`: six issues, the main one is #5.

Request, as the person types it:

> Ticket #5 "Partial return" goes into development next sprint, and you will test it. Gather the requirements for it now, so that test design can start the day the build arrives.

Product: MyBooks at the card's pinned commit, with no seed patch (whole-order returns exist; partial returns do not). The recon behind the tickets is `forge/specs/recon/20261216-t-10368LOQ-orders.md`. Nothing is run on a stand.

What is hidden (the key is `key.yaml`; never copied into a run's clone, never shown to an arm):

- a comment that overrides a criterion of the description;
- a constraint that lives in a mentioned ticket's comment, reached through a comment;
- a number in the ticket that contradicts the ticket it refers to and the product;
- a silence only a person can fill;
- a criterion that plain logic breaks;
- a standing rule from an older mentioned ticket's comment;
- and three questions that the sources already answer: asking them counts against the arm.

Run: `ROAD_TASK=R1 bash measure/free-path/road/run.sh <run id> free` (the free agent) or `... stages` (the chain). The tracker is read-only for the arms; the judge checks after a series that the issues and comments are as created (`gh api "repos/Xartaxana/TestRepo/issues?state=all"`, the comment counts 3, 2, 2, 0, 4, 0).
