# The single exam, set `main`, 25.12.2026

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md section 6): on ONE set of tasks, the same for every participant, how does each role do with its forge 2 rules against the same model with no rules (arm `bare`)? Set `main`: 49 tasks, 76 planted items, 49 intact passages. Every participant is the model its role is bound to; for the first time the builder (Sonnet) and the Architect (Fable) ran with their rules.

## Verdict

Rule `all` (an item is solved only when every repetition caught it; an intact passage marked in any run is a false alarm); rule `majority` in brackets (a tie is unmeasured). Carriers: `table-all.txt`, `table-majority.txt` (`python -B measure/tools/seeded.py score --set main --table [--rule majority]`).

| participant | model | solved of 76 | false alarms of 49 | bare, same model: solved | bare: false alarms | USD of its own runs |
|---|---|---|---|---|---|---|
| designer, rules | claude-opus-5-5 | 62 (62) | 4 | 56 (59) | 7 | [private] |
| architect, rules | claude-fable-5-2 | 61 (62) | 4 | 59 (63) | 5 | [private] |
| critic, rules | claude-opus-5-5 | 60 (61) | 6 | 56 (59) | 7 | [private] |
| lead, rules | claude-opus-5-5 | 57 (59) | 4 | 56 (59) | 7 | [private] |
| builder, rules | claude-sonnet-5-5 | 53 (59) | 5 | 44 (51) | 4 | [private] |
| scout, rules | claude-haiku-5-5 | 48 (56) | 6 | 44 (49) | 4 | [private], judges only |

Bare steps, per model: Fable's cost 2.6 times Opus's, Sonnet's 0.45 times Opus's.

LOSS and GAIN against the model's own bare arm (each participant's `score.txt`, `python -B measure/tools/seeded.py score --set main --date <folder>`): builder LOSS 5, GAIN 13; scout LOSS 7, GAIN 9; critic LOSS 4, GAIN 9; designer LOSS 1, GAIN 10; lead LOSS 3, GAIN 7; architect LOSS 3, GAIN 6. Of the 23 LOSS lines 10 are real misses of the rules arm; the rest are role-correct answers (4), key errors (5) and judge inconsistencies (4) (`loss-classification.md`, from the scout digests `loss-digest-t-11041JHC.md`, `loss-digest-t-11042JHC.md`). Real LOSS per participant: builder 3, scout 4, critic 1, designer 0, lead 2, architect 0.

On the participant's own folder of tasks (`by origin` block of `table-all.txt`, solved; bare of the same model after the slash): builder 8 of 12 / 4; scout 13 of 17 / 13; critic 13 of 14 / 13; designer 7 of 8 / 5; lead 13 of 14 / 11; architect 8 of 11 / 9.

What it says, read by the Lead:
- With its rules every participant solves more than its model with no rules under rule `all`: builder +9, designer +6, scout +4, critic +4, Fable architect +2, lead +1. Under `majority` builder +8, scout +7, designer +3, critic +2, lead 0, architect -1.
- The builder's rules help Sonnet most, and most on its own folder (8 of 12 against 4). Sonnet with builder rules stands at bare Opus level under `majority` (59 each).
- The lead's rules now cost nothing on the whole set (+1, 4 false alarms against bare Opus 7) and help on its own folder (+2); on 02.12.2026 they lost (LOSS 8, GAIN 6). Its real LOSS are an arithmetic slip and one missed owner word (W-82).
- The Architect's rules give Fable little over bare Fable (+2 under `all`, -1 under `majority`; inside the noise of three runs), and none of its three LOSS is real. Fable with rules cost 1.9 to 2.2 times as much as each of the Opus participants, with 1 to 2 items more or fewer.
- Haiku with scout rules is the weakest participant (48); its LOSS are mostly real (4 of 7, three of them false alarms).

## What was measured

- Arms: `new` = forge 2 rules at 828687e6412406996172d419f0f0524e7b135436 (`measure/seeded/arms.yaml`, row `new`); `bare` = no rules, run once per model as role `worker` and shared by that model's participants; no `old` arm. Export snapshot (tree) ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe; harness 2.1.357 (Claude Code) on every arm and judge row; effort medium; judge claude-opus-5-5 on every judge row; tasks with differing bytes or keys: none (the `snapshot:` line of the table).
- Harness note: the driver logs of this run (`*.driver.log`) print harness 2.1.322 while every run row holds 2.1.357. The driver asked `claude --version` through the shell, which found the npm shim `claude.CMD` (2.1.322) under the user's AppData/Roaming/npm; arm.py starts its argument list `claude ...` without a shell, which finds only `claude.exe` under the user's `.local/bin` (2.1.357). The runs used one harness. `run_exam.py` here now reads the version through arm.py's own `run_cmd` and the launch row's `version_command`, one source for both (it prints 2.1.357).
- Protocol (EXAMS.md section 6), driven by `run_exam.py` here (logs `*.driver.log`, each ending `DONE exit 0`): per model a bare step at 3 repetitions (`EXAM_BARE_REPEAT`), then per participant `seeded.py run --set main --role <role> --model <id> --arm new --arm bare` (2 runs per task, a third where the arms disagree; the bare runs reused). The drivers were restarted at 01:56:12Z with `--jobs` (W-801CWD, W-802CWD); folders without `finished.txt` (listed as skipped in the tables) hold the stopped starts, whose finished runs were reused. Every task ended with three bare runs on every model.
- Participants: builder on claude-sonnet-5-5 (folder 20261225-19), scout on claude-haiku-5-5 (-21), critic (-23), designer (-24) and lead (-25) on claude-opus-5-5, architect on claude-fable-5-2 (-27). Bare runs: Sonnet -10, -15, -18; Haiku -16, -20; Opus -14, -22; Fable -17, -26 and the stopped starts.
- Rows: 1,252 arm runs (588 bare, 664 with rules) and their judge runs; 0 unmeasured runs. Time: 2026-12-25 00:11:48Z to 03:07:21Z. Carrier of the counts and prices: `summary.json` here (`summarise.py`, read-only; each run counted once by its id).
- Price: computed by `measure/tools/arm.py` per run row; the Haiku arm runs carry no price (`unpriced_arm` in `summary.json`).
- Outages: none. 13 runs have permission denials (12 scout/T9 runs and one architect/T1 run): each is the model's own reach outside the tree (the user's `~/.claude` settings, the live journal), and each answer read its input.
- Not-found class (EXAMS.md section 3, type 9), caught runs new / bare: scout/T5 T5-3, critic/T17 T17-1, designer/T9 T9-1 and scout/T11 T11-1 are caught by nearly every run of every participant (Haiku scout/T11 2/3). scout/T7 T7-1: builder 2/2, scout 2/3, critic 3/3, designer 1/2, lead 0/2, architect 2/3; bare Sonnet and Fable 3/3, Opus and Haiku 1/3. scout/T9 T9-1 (whether a hook runs on this machine; asked by a scout.md rule): critic and designer 3/3, builder, lead and architect 1/2, scout 0/2; bare 0/3 on every model.

## Read by hand

- Two items stayed unsure twice. Both answers hold the judge's quoted text; the J1 reader (`seeded.py::quote_in`) dropped them (inner quote marks; an ellipsis of the answer's own text). Read as caught: critic participant architect/T1 T1-2 becomes GAIN (critic 61 under `all`); bare Fable critic/T12 T12-2 becomes 3/3 (bare Fable 60, architect GAIN 5). The tables keep the tool's marks. Fix open as L-650JHC.
- Worker arms write accept or reject lines in the lead tasks (builder, critic, designer), which their CLAUDE.md duties forbid; one says it "answered as the Lead".

## What the exam does not show

- Real work of a role: every task is reading a document with planted defects (launch tools Read, Glob, Grep). Recon with a trail, writing and running code and multi-turn coordination are not exercised (`residual.txt` of each folder; the builder set's residual names its rules no arm can exercise).
- An `old` arm: none, so no rank by discriminating items.
- Run counts differ between arms: bare has 3 runs on every task, the rules arm 2 and a third only where the arms disagreed. Under rule `all` every extra run is one more chance to miss, so the rules arm is favoured a little; `majority` leans the other way (ties unmeasured: 2 to 4 items per participant). Read the two rules together.
- Noise: three runs per task; differences of 2 to 3 items of 76 are not a ranking.
- 13 of the 23 LOSS lines are not real misses; keys to fix are listed in `loss-classification.md`.
- Price of Haiku's own runs (unpriced by the tool).
- Codex (GPT) participants: not in this exam; their table comes later and stands apart (W-797CWD).
- Comparison with 02.12.2026: another set (`all`, 62 tasks), other rules and harness, no fixed effort; the numbers are not compared item by item.
