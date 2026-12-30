# Review: the sentence "a Lead session goes to the cloud where it can" (t-11730EIN)

Reviewed: `forge/specs/20261230-cloud-lead-rule-draft.md`, checkout at 32828370b. "Before the start" is that section of `forge/CLOUD.md`.

## Verdict lines

- the plan as a whole: blocker -- F1, F2. failure_class: spec
- question 1, the owner's word: fit_with_fixes -- the core is right; exceptions wider than "where possible" (F2, F3), the switch unsaid (F4)
- question 2, contradictions (Q12): blocker -- F2
- question 3, order of events (Q1, Q2, Q10): fit_with_fixes -- F2, F3, F5, F6, F7
- question 4, the list: fit_with_fixes -- a list of forms; F3 gives a test instead
- question 5, the home: blocker -- F1
- duplication (Q6): fit_with_fixes -- F8
- class completeness (Q4): walked place, model, records, files, landing, close, memory, and the neighbouring bullets of both pages; no leftover beyond the fixes
- probe: none -- a plan gate on rule text

## Findings

**F1. Blocks. The home has no room.** The draft treats the ceiling as that of `forge/COORDINATOR.md` alone. `forge/budgets.json`, row `rules_coordinator`, sums that file, `forge/BOOT.md` and `forge/project/COORDINATOR.md`: 63146 of 63187 now, 63184 on `w/t-11696QAK`. The section is 740 bytes, so `size` goes red, and a raise waits for the owner. Fix: the rule goes into Before the start (in no budget row), with a pointer in the bullet the Architect acted under, which is also nearer to "next to this rule" (R1, R2, R3).

**F2. Blocks. A refused start contradicts CLOUD.md.** The draft allows a Lead on the computer "when the start was refused". Before the start, "The app refused a cloud start while...", says: take the records back and "give the work to a session already running or to subagents". Scenario: the owner is on Remote Control, the start is refused, and the draft opens a new Lead on the weak computer. Fix: drop the clause, point to that bullet (R1).

**F3. Fix before merge. The list.** Its items are instances of one reason: the thing exists only on that computer. It already misses the Savant key (`measure/seeded/EXAMS.md` 10.5, item 1) and unpushed commits. "A record that cannot wait for the landing of its take" is an undefined loophole. "Needs only the repository" and "only for what the cloud host lacks" can disagree. Fix: one test (R1).

**F4. Fix before merge. The switch.** COORDINATOR, Delegation and roles, "An Architect session is the dearest one", advises switching the session to the Lead; a switched session stays on the computer. Unsaid, the new rule can be read as cancelling that. Fix: one clause (R1).

**F5. Does not block; the Architect decides. The model ignored.** The starter cannot guarantee the model: the trial of 30.12.2026 ran on the Architect's. CLOUD.md covers it with the owner present (she starts the card with the model picked); Role and acceptance says "restarts it on the Lead's model or lets it run", and nothing chooses when she is away. Recommendation: let it run and report it; no local Lead instead.

**F6. Fix before merge. The cloud sees only what is pushed.** CLOUD.md says so for the work list alone. Now local `main` is 86 commits ahead of `origin/main`, and `git status --short forge/specs` prints 15 lines: a brief naming such a spec names a file the cloud lacks. `worklist.py take` looks only at a record's own `doc` and `source`. Fix: a clause (R1).

**F7. Fix before merge. Nobody lands the result.** By CLOUD.md's last bullet a cloud coordinator merges only when its task or the owner says so; with no local Lead the pull request waits. Fix: the brief says who lands it (R1).

**F8. Fix before merge. Duplicate.** The `talk_share.py find` sentence repeats `forge/project/PAGES.md`, What the host lacks. Drop it.

**F9. Correct before the owner is answered. The memory.** "One that ends with no close is read later by `take`" is conditional. `take` needs `list_events` pages, and the app refused all four agents of that run (talk-texts spec, State). `talk_share.py missing` finds sessions only by links in `origin/main` commit messages, so one that landed nothing is never named. Honest answer: no harm when the session closes properly; otherwise its text is missing until fetched, perhaps unnoticed.

## Order of events

| event | what holds | gap |
|---|---|---|
| start refused | "The app refused a cloud start" | F2 |
| model ignored | "For Lead-class work name" | F5 |
| take not landed | "A cloud session sees only": no start before `start: ready` | choose the place before the take: undoing it needs a second landing (R1) |
| no close | "A record whose history holds"; PAGES.md, "After a trip" | F9 |
| two Leads, one card | a held record is refused, though not to its starter | two records of one card can be split (R1) |
| start from the cloud | "starts and proposes no other session" | the draft lacks this limit (R1) |

## Replacement texts

R1, first bullet of Before the start:

> - A new Lead session started from the owner's computer is a cloud session on the Lead's model, so that the computer is not loaded. It runs on the computer only when the work needs something the cloud cannot reach: a program, sign-in, key, file or commit that is there alone and cannot be pushed first; the turn that starts it names that thing. The owner's switch of a running session to the Lead's model starts no session and stays as it is. Decide the place before the take (below), and give all records of one card to one Lead. Everything the brief names stands on `origin/main` or a pushed branch, and the brief says who lands the pull request. A refused start is no reason for a Lead session on the computer: the last bullet of this section says what to do. (discipline; no detector: no calibration row reads where a started Lead ran)

R2, head of `forge/CLOUD.md`: "by whoever starts or proposes one." becomes "by whoever starts or proposes a cloud session or any new Lead session."

R3, `forge/COORDINATOR.md`, "An Architect session is the dearest one", 0 bytes in sum:
- "it tells the owner in one line that the rest is better switched to the Lead, and names what the Lead takes up from the files (a new Lead session: `forge/CLOUD.md`);" (the dropped "in the project's chat language" stands in `CLAUDE.md`)
- "(discipline; no detector: no calibration row reads Lead-class journal lines under the Architect's model)"

CLOUD.md is a general page with no word ids, so W-990EIN is linked by its `executed_in`. If the rule is for this project only, R1 goes to `forge/project/PAGES.md`, `## Before the start`, one hop further. The `open` line of W-990EIN and row F29 of the retro-sweep decisions name the old home: correct both.

replacement texts: R1, R2, R3 re-read; not re-read: none

## Spot-checks and trail

- R1 to R3 applied in a scratch clone of `w/t-11696QAK`: `rules_coordinator: 63184 bytes (ceiling 63187)`; `cuts: 0 fragments, 0 ids gone, 0 covered`; `refs: green`.
- `grep -c -i cloud forge/calibration.md`: 0; control `calibration`: 18.
- `git ls-remote` and local `origin/main` agree: fad667f9.
- Read whole: the five `given:` files. In part: `budgets.json`, five word records, the talk-texts spec, `EXAMS.md` 10.5, the skills `session-handoff` and `other-vendor`, `worklist.py`, `talk_share.py`, `budget.py`, two memory notes.
- One commit command of mine was refused by the `foreign_write` guard (a failed `cd` would have hit the main checkout); redone with `git -C` on the clone.
- Not checked: a live cloud start; how long a take's CI lasts.
