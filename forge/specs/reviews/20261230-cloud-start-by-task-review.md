# Review: a cloud Lead started by a one-time scheduled task (row F35, t-11760QAK)

Under review: `w/cloud-start-20261230`, commit 7739ee11b, against its base 4b7616088. Not reviewed: the registry lines W-998EIN and W-999EIN.

forge/CLOUD.md, Before the start: blocker -- with no standing yes and the owner away the reader has no next step (F1); an owner who is there gets two opposite orders (F2)
forge/calibration.md, K28: fit_with_fixes -- it would end the detour also for the case it never tries (F5)
forge/rule-origins.md: fit -- both new lines name the right records and the bullet's key words are unchanged
class completeness: walked the other four bullets of Before the start, First command, Role and acceptance, K26, K27; the leftover is F2, in the second bullet, fixed by R2 in this round
failure_class: spec

## Findings
All are "fix before merge"; F1 and F2 block.

- **F1. Blocks. CLOUD.md, last bullet, "where there is none, ask once and keep the answer".** Another forge, 02:00, no record, owner asleep: the Lead asks and nobody answers. The fallback covers only "cannot be created, or shows no run", so the text neither closes the road nor sends the work elsewhere; an answer "no" has no branch either. Fix: R1, "until it is a yes, this road is closed", and the fallback opens with "This road closed".
- **F2. Blocks. The last bullet against the second.** The call ignores the model and leaves a card while the owner is there. Second bullet: tell the owner to start the card. Last bullet: withdraw the card, make a task. Row F35 bounds the task by "when the start call leaves a card, or the owner is away", so the second bullet yields where the yes stands and keeps its order where it does not. Fix: R2; the choice is the Lead's to confirm.
- **F3. CLOUD.md, "make sure it can no longer start".** No way is given, and the same paragraph says only the owner can delete the entry, so the reader is left guessing. The host's answers hold an `enabled` field, but a task that has fired also reads `false`, with an ended reason: "off" alone does not prove it never ran, the empty list of runs does. No wait is named either. Fix: R1 (switch off, read back, runs empty; otherwise "not known", which the fourth bullet already answers). Switching off was never tried, so it joins "Not measured". Ten minutes is my estimate from one measurement: the Lead may set another number.
- **F4. CLOUD.md, "the take (above) comes before it".** After a refused start the take already stands; the reader cannot tell whether to take again or to take back first. Nor does the text say that the due time is in UTC (the probe's was). Fix: R1.
- **F5. K28, the ending.** The trial runs only in a turn the owner wrote. The first sentence of the bullet says starts in other turns were refused, so two good readings prove nothing for a start with the owner away; "the usual call is the first road again" would remove the task there too. Fix: R3 keeps it for that case. The bullet's detector says the call "comes back as the first road", though by the bullet it is still tried first whenever the owner is there: cut in R1.
- **F6. K28, three gaps.** "A scheduled task was ever used for one" lets a forge with the yes but no use yet skip the owner's condition: tie it to the yes. A brief with no records also needs its role line (third bullet). Whether a `not read` week breaks "two in a row" is not said. Fix: R3.
- **F7. Length.** Cut from "Not measured": subagents, a message, the stop hook. No step depends on them, and they stand in the decisions file. R1 is still longer than the text it replaces: the added words are the missing answers of F1, F3 and F4.

## Replacement texts
**R1.** forge/CLOUD.md, last bullet of Before the start, from "When a start is refused or has left a card" to the end of the bullet:

> When a start is refused or has left a card, or the work must begin while the owner is away, a session on the owner's computer starts the cloud Lead by a one-time scheduled task of the host. This needs the owner's standing yes, a `word` record in forge/owner-words.yaml; with none there, ask once and record the answer: until it is a yes, this road is closed. With the take (above) landed (one made for the refused start stands), withdraw a card that was left and create the task: the host's remote trigger, `run_once_at` a few minutes ahead (UTC, by a clock just read), the Lead's model in the model field, this repository as its source, the default environment, no connectors, the whole brief as its text. Name it in the report: only the owner can delete its entry in the owner's account. It sends its starter no note: read its run log, the model first. Measured once, 30.12.2026: it began 21 s after its due time, on the Lead's model. Not measured: creating it over Remote Control or in a turn the owner did not write, switching it off, a session of many turns. This road closed, or the task refused: with the owner there to click it, a card; else take the records back (above) and give the work to a session already running or to subagents. No run ten minutes after the due time: switch the task off, and do the same only when it reads back as off and its list of runs is empty; else its start is not known (above) and the work stays its own. (detector: calibration check K28 tries the usual start call) A card is a start only when the owner is there to click it. (case: a card left while the owner slept)

**R2.** forge/CLOUD.md, second bullet, in place of "When the call answers that the model was ignored, tell the owner at once, in one line: start the card with the Lead's model picked.":

> When the call answers that the model was ignored and leaves a card, take the road of the last bullet; where that road is closed and the owner is there, tell the owner at once, in one line: start the card with the Lead's model picked.

**R3.** forge/calibration.md, K28, last column, from "weekly reading" up to " (tool: none, by hand)":

> weekly reading, where the host has a start call for cloud sessions and the owner's yes to the scheduled task stands: in a turn the owner wrote on the computer, one start call with the Lead's model named and a one-line brief (say your model and stop; `records: none`, `role: lead`); written down: the day, whether the session began with no click in the time the call's answer names, its model by its first events. A card it left is withdrawn. No such turn before the reading closes: `K28: not read: no owner's turn`, which neither counts nor breaks a run of readings. Two in a row that began with no card on the named model: the usual call is the first road again in a turn the owner wrote, and the Architect rewords that bullet; a start with the owner away is not tried here, so the task stays for it. Cost: one short cloud session a week

replacement texts: R1, R2, R3 re-read; not re-read: none. Traced by reading: owner away with the yes (task); away without it (closed, work to subagents); card left, owner there, with the yes (task) and without it (click); task refused; a host with no such task (as refused); no run and shown off; no run and not shown off (records stay).

## Seam and class notes
- Fit to the spec (Q1): F35 (1) and (2) are both present; the ending of (2) is F5, and it is F35's own wording, so the Architect should see R3.
- Builder's choices (Q2): the two added sentences are right in substance. The standing yes as a record is needed, since a release carries neither registry; its missing branch is F1. The entry left in the account is needed for the report.
- Seams (Q3): the edits are local and nothing is reordered.
- A task that fires late: covered for a brief with records, because First command leaves a record marked `taken back` alone once that has landed on `origin/main`. A brief with `records: none` has no such guard, hence the "shown off" condition in R1.
- The first bullet (a left card is a refused start, withdraw it) agrees with the last one.
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- F2; no second text on this road in a rule file (grep below)
- CODE QUALITY (Q7): none found: no code in the diff
- Hygiene (Q8): fit -- forge/CLOUD.md has no CR before or after
- Ratchets (Q9): none raised in the diff; the CI run was not seen (below)
- Architecture (Q10): none -- rule texts; no AR-n touched
- VARIETY: blocker -- F1, an unknown answer stops the work
- Judgment into code (Q11): fit -- no code
- One road (Q12): fit -- the host's tool is named as the host's, and a host without it falls to "refused"
- factory node: n/a -- the forge's own pages
- otherwise: blocker -- cases tried: yes, no or no answer (F1); card or no card, owner there or away (F2); fired, not fired, late (F3); reading made or not made (F6)
- Tests (Q5): none owed -- no behaviour in code

probe: none -- rule texts only, no new behaviour in code

## Spot-checks
- "Measured once": reproduced from the starter session's calls. The task was created 17:19:44Z with `run_once_at` 17:23:30Z, and its run log was read at 17:25Z. The 21 s and the model are as the decisions file records them; I did not re-derive them.
- The host's answers carry `enabled`, `ended_reason` (`run_once_fired` on a fired task) and `next_run_at`. That session made only the calls `list`, `create`, `list_runs` and `get_run_log`: none switched a task off.
- No other rule text on this road: `git grep -iE "cloud (start|session|lead)|start call|scheduled task"` outside logs, specs and the registries. Positive control: it finds K28 and the COORDINATOR pointer. The COORDINATOR pointer and forge/docs/session.md stay true.

## Trail
- Read: forge/CLOUD.md whole; forge/calibration.md, its head and K17 to K28; rows F32 and F35 with the rulings; `take_problem`, `take_one` and `take_lines` of worklist.py.
- `words.py check` exit 0 on the branch. With R1 to R3 applied in a scratch clone: `words.py check` exit 0, `refs.py check` exit 0 (`refs: green`).
- Needed before landing: `gh pr list --head w/cloud-start-20261230` prints nothing, so no CI run exists for this commit; it needs a draft pull request.
