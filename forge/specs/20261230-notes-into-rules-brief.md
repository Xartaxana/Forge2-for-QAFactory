# Brief: what stood only in the app's notes (row F32; W-993EIN, W-995EIN)

Память: `words.py` and the registries: W-993EIN (a wait held her chat, 01.12.2026), W-994EIN, W-995EIN; `memory.py find --ru "заметки"`: nothing more that rules these four points.

## Task
Draft the four small pieces ruled in row F32 of forge/specs/20261230-retro-sweep-decisions.md (`git show main:`): (a) a sentence that a foreground wait on background work holds the owner's chat; (b) the line printed after a commit in the main checkout; (c) one clause in forge/CLOUD.md, Before the start; (d) one line in the skill session-handoff.

## Facts, measured by the Lead
- `CLAUDE.md`, Worker duties: "A wait has a cap, at most 3600 s, and a named condition; no loop waits on nothing." Row `rules_worker` 49,997 of 50,000 bytes; `rules_coordinator` 63,146 of 63,187 before the texts of W-990EIN land, 63,184 after; `boot_page` 6,068 of 6,104. No ceiling is raised, and (a) adds no byte to `rules_coordinator`.
- Places code prints to a coordinator at the moment it could wait: the answer of `dispatch.py new`, the dispatch hook, `to_main.py` (its usage line says "from the main checkout, in the background"), `budget.py` lines. The order of cheap places: COORDINATOR.md, Cost of a mechanism, "A lesson is written where it is cheapest to meet".
- The commit gate: `forge/hooks/git/pre-commit` prints `gates: ok (1 checks)`; it runs before the commit exists. There is no post-commit hook. The one rule for the main checkout is in `forge/hooks/hio.py`.
- `forge/CLOUD.md`, Before the start, item 1 is the model sentence. The skill's step on carriers is `## 3. What only this chat knows`.
- Readers: the list in the Lead's file ctx32.txt (`given`).

## Edges the draft must decide
- (a) who meets it: a coordinator, not a worker with no owner in its chat; what it does instead (ends the turn; the host wakes it).
- (b) a commit in a linked worktree prints nothing; a refused commit prints nothing; a merge commit; a cloud host, where the only checkout is the session's own; a crash of the new code never blocks a commit; the line says when to run the check, since the gate prints before the commit stands.
- (d) discipline, said as such, with its detector or `no detector`.
- The printed form of `dispatch.py` stays under 9,500 bytes (9,477 after the row F28).

## Done means
One draft, forge/specs/20261230-notes-into-rules-spec.md: the exact texts with their places and byte changes, the code of (b) with its test, `forge/mechanisms.json` when a row changes, owns, DoD, estimate. The texts of (a), (c) and (d) go to the Architect before they are written: put them together at the top.
