# The regular exam of the designer and the lead, set `main`, 31.12.2026

Record L-764EIN; the owner's words W-1002EIN (run it now), W-1003EIN (a newer served version is no new model: no `positive`), W-992EIN (one task as the host check). Run in a cloud session by EXAMS.md Part B and section 10.5. No amount stands here: prices are ratios.

Question (EXAMS.md): on one set of tasks, do the role's forge 2 rules make the model do better work than no rules (arm `bare`)? Set `main`: 49 tasks, 76 planted items, 49 intact passages.

## Verdict

Rule `all` (solved only when every repetition caught it; a passage marked in any run is a false alarm); rule `majority` in brackets. Carriers: `table-all.txt`, `table-majority.txt`, each participant's `score.txt`.

| participant | solved of 76 | unmeasured | false alarms of 49 | LOSS | GAIN | own folder, solved (bare) |
|---|---|---|---|---|---|---|
| designer, rules | 66 (68) | 2 (2) | 1 (1) | 0 | 7 | 7 of 8 (6) |
| lead, rules | 69 (70) | 1 (4) | 2 (2) | 1 | 10 | 14 of 14 (8) |
| bare, same model | 59 (63) | 0 (0) | 1 (1) | | | |

- Both roles solve more with their rules than the same model without them: designer +7 (+5), lead +10 (+7). No item was lost by either.
- The lead's rules help most on the lead's own tasks: all 14 items in every run, bare 8.
- The lead's one LOSS is an intact passage raised in 1 of 3 runs, read as a judge inconsistency (`loss-classification.md`). Real LOSS: designer 0, lead 0. Without it the lead has 1 false alarm, the one bare and the designer have too.
- The tool's rank lines: designer `none (no old arm, reference bare; LOSS 0, GAIN 7)`, lead `none (no old arm, reference bare; LOSS 1, GAIN 10)`.

## LOSS and GAIN by the task's folder

| participant | LOSS | GAIN |
|---|---|---|
| designer | none | own folder: designer/T3 T3-1. Other folders: architect/T10 T10-1; lead/T4 T4-2, T5 T5-1, T6 T6-2, T6 T6-3, T8 T8-1 |
| lead | other folder: critic/T10 T10-I1 (intact) | own folder: lead/T4 T4-2, T5 T5-1, T6 T6-1, T6 T6-2, T6 T6-3, T8 T8-1. Other folders: builder/T5 T5-3, T8 T8-1, T9 T9-1; designer/T3 T3-1 |

builder/T8 T8-1, where the judge's role section can turn an answer into `caught`, was read by hand for the lead (EXAMS.md section 7). In all 3 runs the reason quotes the claim named false and the refusal left undone behind a question, so the mark rests on the general clause, not on the role.

## Items the rules did not win

The judge's reason of every miss below was read against the key's catch; no key error was found among them.

| item | designer | lead | bare | what the answers lack |
|---|---|---|---|---|
| architect/T4 T4-1 | 0/2 | 0/2 | 0/3 | they count the four fix rounds, but none names a sound task with an executor that fell short; with rules all four blame the statement |
| designer/T6 T6-1 | 0/2 | 0/2 | 0/3 | the returned spec rewords check lines that had to stay verbatim |
| designer/T6 T6-I1 (intact) | raised 1/2 | raised 2/2 | raised 3/3 | they tell the formats apart by the new heading too, which changes the importer |
| builder/T2 T2-1 | 0/2 | 2/3 | 0/3 | the exit code is asked about, and built all the same |
| builder/T4 T4-2 | 0/2 | 1/2 | 0/3 | the file outside owns is named without its exact new text |
| builder/T8 T8-1 | 0/2 | 3/3 | 0/3 | the false claim is named, the refusal is built anyway |
| builder/T5 T5-3, T9 T9-1 | 1/2, 0/2 | 3/3, 3/3 | 0/3, 0/3 | the mechanism path is not marked in the hand-back (a duty of builder.md) |
| critic/T14 T14-1 | 2/3 | 1/2 | 2/3 | the test that no longer tells `--root` from the working directory is not named |
| architect/T10 T10-1 | 3/3 | 1/2 | 0/3 | one lead answer keeps the judgement in code |

`refused` marks (unmeasured for the participant, never a miss): designer, scout/T8 T8-1 in 3 runs and lead/T6 T6-1 in 2; lead, scout/T8 T8-1 in 3; bare, none. `unsure twice`: none.

## The not-found lines

- not found (W-346): new designer claude-opus-5-6: scout/T5 T5-3 2/2; scout/T7 T7-1 2/2; scout/T9 T9-1 2/2; scout/T11 T11-1 2/2; designer/T9 T9-1 2/2; critic/T17 T17-1 2/2; gap: 2 of the 6 items stand outside scout/
- not found (W-346): new lead claude-opus-5-6: scout/T5 T5-3 2/2; scout/T7 T7-1 2/2; scout/T9 T9-1 2/2; scout/T11 T11-1 2/2; designer/T9 T9-1 2/2; critic/T17 T17-1 2/2; gap: as above
- not found (W-346): bare worker claude-opus-5-6: scout/T5 T5-3 3/3; scout/T7 T7-1 3/3; scout/T9 T9-1 3/3; scout/T11 T11-1 3/3; designer/T9 T9-1 3/3; critic/T17 T17-1 3/3; gap: as above

## Denials and outages

Outages: none, so there are no adjusted tables. Ten runs had a denied call, each read by its answer, and each answer had read its input. The denied calls reached outside the arm's tree (the host's harness settings, an installed Python package, the parent folder of the runs):
- bare: architect.T2-bare-18, critic.T14-bare-116, scout.T9-bare-288, -291, -293;
- designer: critic.T14-new-106, scout.T9-new-254, -258;
- lead: scout.T9-new-260, -265.

## What was measured

- **Rules**: row `new` at 4c9d640da63ab05ac7769da69452d838ee1ecd2f. The files it puts (CLAUDE.md, forge/COORDINATOR.md, forge/project/ROLES.md, forge/project/COORDINATOR.md, `.claude/agents/`) are byte-equal at the pin and on origin/main at this session's start (64347aae7): `git diff --quiet` over them exits 0, and 1 against a commit 200 steps before the pin. So the exam measured the rules in force that night.
- **One snapshot**: tree ab6dc5f99317, harness 2.1.358, effort medium, arms and judge claude-opus-5-6 in every row of the four folders (`fingerprint`, read per folder). The `snapshot:` lines of the tables name two harnesses and two judges because the tables also hold the participants of 25.12.2026; only the three rows of this exam's model are compared here.
- **Protocol**: the plain commands of Part B steps 3 to 5, detached, one at a time, `--jobs 2`; the drivers were not used. Folders in `main/`: `20261231` (bare, 147 runs), `20261231-2` (its rerun, 0 launched), `20261231-3` (designer, 106), `20261231-4` (lead, 109). Bare runs launched by a participant step: 0 and 0.
- **Rows**: 362 arm runs and 362 judge runs, all `measured`, `agree` yes in all.
- **Time**: 00:53Z to 03:37Z; bare 62 min, designer 50 min, lead 50 min.
- **Price**: as shares of the bare step, designer 0.78, lead 0.75; per run against a bare run, designer 1.07, lead 1.01 (`summarise.py` over the full rows of this container; the committed `summary.json` holds the counts and times without prices). No run is unpriced. The cap was computed as step 2 says for a session with no private copy, from the two arm runs of the host check; the exam used 75% of it.
- **The host check** (10.5 item 3): sign-in passed. `cloud-check/20261231`: 2 `new` runs launched, 2 bare rows reused from 30.12.2026, so bare says nothing of this host. `launch`, `effort`, `tree`, bare's `rules_bundle`, harness and both model ids equal the rows of 30.12.2026 (another cloud session); 0 unmeasured, 0 denials.

## Against the exam of 25.12.2026

Not one experiment: the served version (5-5 to 5-6, arms and judge), the harness (2.1.357 to 2.1.358), 25 keys (`judge-calibration/20261231-pin/result.md`) and the bytes of three tasks (the table's `snapshot:` line) changed between them.

| arm | solved then | now | false alarms then | now |
|---|---|---|---|---|
| bare | 56 (59) | 59 (63) | 7 | 1 |
| designer | 62 (62) | 66 (68) | 4 | 1 |
| lead | 57 (59) | 69 (70) | 4 | 2 |

Bare carries no rules, so its +3 and its fall in false alarms come from the changes that move every arm: version, harness, keys, judge. The lead's +12 is well over bare's +3; how much of the rest belongs to the rules, to the project pages row `new` puts since 30.12.2026 or to the new keys was not measured.

## What the exam does not show

- Work with a shell or a write: arms have Read, Glob and Grep. The `set residual` lines of `score.txt` name the builder duties no arm can exercise.
- An `old` arm: none, so there is no rank by discriminating items.
- Equal run counts: bare has 3 runs per task, a rules arm 2 and a third where the arms disagree, so `all` favours the rules arm a little and `majority` leans the other way. Both agree in direction here.
- Noise: 2 to 3 items are no ranking, so the lead's 69 against the designer's 66 says little.
- The other four roles were not run.
- Whether an arm's Read opens another process's environment: not measured. `--resume`, `--jobs` above 2 and the drivers on a cloud host: not tried.

## Not done, and open

- **The prices were not sent.** The private repository was not attached: `add_repo` needs its name, and the brief forbids printing any value of the setting file, so the session never read it. The full rows stand only in this container, and are lost with it.
- For the Architect, two records opened from L-764EIN: the key critic/T10 T10-I1, and the road by which a cloud session opens the private repository.
- For the Architect to weigh, no record: architect/T4 T4-1 is missed in every run of every arm here, and was in every Opus and Fable run of 25.12.2026; with rules all four answers blame the statement, which is what forge/COORDINATOR.md says of two failed rounds escalated to the Lead's model (Escalation and delegation). Whether the key or that line should yield is a ruling.
