# The single exam, set `all`, 02.12.2026 (L-102)

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

Question (measure/seeded/EXAMS.md section 6, the owner's words W-291 to W-293): on ONE set of tasks, the same for every participant, with one common total, how does each role do with its forge 2 rules against the same model with no rules (arm `bare`), and how do the models compare with no rules? Set `all`: the tasks of the six role folders, 62 tasks, 88 planted items, 61 intact passages.

## Verdict

Rule `all` (an item is solved only when every repetition caught it; an intact passage marked in any run is a false alarm); rule `majority` in brackets (a tie is unmeasured). Carriers: `table-all.txt`, `table-majority.txt` (both `python -B measure/tools/seeded.py score --set all --table [--rule majority]`).

| participant | model | solved of 88 | false alarms of 61 | USD of its own runs |
|---|---|---|---|---|
| designer, rules | claude-opus-5-5 | 72 (73) | 7 | [private] |
| bare | claude-fable-5-2 | 70 (74) | 7 | [private] |
| critic, rules | claude-opus-5-5 | 69 (71) | 6 | [private] |
| lead, rules | claude-opus-5-5 | 68 (71) | 8 | [private] |
| bare | claude-opus-5-5 | 68 (74) | 6 | [private] |
| scout, rules | claude-sonnet-5-5 | 62 (67) | 6 | [private] |
| scout, rules | claude-haiku-5-5 | 60 (64) | 7 | [private], judges only |
| bare | claude-haiku-5-5 | 54 (62) | 5 | [private], judges only |
| bare | claude-sonnet-5-5 | 51 (63) | 6 | [private] |

LOSS and GAIN against the model's own bare arm (each participant's `score.txt`, `python -B measure/tools/seeded.py score --set all --date <folder>`): scout Sonnet LOSS 5, GAIN 16; scout Haiku LOSS 6, GAIN 10; critic LOSS 6, GAIN 7; designer LOSS 4, GAIN 7; lead LOSS 8, GAIN 6. Rank: none for every participant (no old arm, the reference is bare).

On the participant's own folder of tasks (`by origin` block of `table-all.txt`, solved; bare of the same model after the slash): scout Sonnet 17 of 19 / 15; scout Haiku 16 of 19 / 15; critic 15 of 16 / 15; designer 7 of 8 / 4; lead 15 of 16 / 13.

What it says, read by the Lead:
- The scout's rules help both small models: Sonnet +11, Haiku +6 items. With rules Haiku stands level with Sonnet (60 against 62; 2 items of 88 is inside the noise of three runs). The owner bound the scout to Haiku on this (W-344, PR 58, merged).
- Bare Sonnet below bare Haiku under rule `all` (51 against 54) is instability, not blindness: by single runs Sonnet caught 180 of 264, Haiku 183 of 264, and by majority Sonnet is ahead (63 against 62).
- On Opus the role rules add little on the whole set: designer +4, critic +1, lead 0 against bare 68; by majority every Opus participant with rules is below bare (71 to 73 against 74). On their own tasks the rules do help the designer (+3) and the lead (+2).
- The lead's rules cost more than they give here (LOSS 8 against GAIN 6; 8 false alarms against bare 6). This is the measurement behind L-103 (the coordinator rules that raise false alarms).
- Bare Fable and bare Opus stand level (70 against 68, 74 each by majority); Fable cost 2.4 times as much on the same 186 runs.

## What was measured

- Arms: `new` = forge 2 rules at 1d371b221831ef2d02b50e39146f479b09163548 (`measure/seeded/arms.yaml`, row `new`); `bare` = no rules, built once per model as the role `worker` and shared by that model's participants (`as_role: worker`, `reuse: true`); no `old` arm. Export snapshot (tree) ab6dc5f99317a4e949e2c4a7273f7968a9f64dbe; harness 2.1.328 (Claude Code) on every arm row; judge claude-opus-5-5 on every judge row; tasks with differing bytes or keys: none (the `snapshot:` line of the table).
- Protocol (EXAMS.md section 6): per model first `seeded.py run --set all --role <first participant> --model <id> --arm bare --repeat 3`, rerun until a rerun launches no run (every model: the first rerun launched 0); then per participant `seeded.py run --set all --role <role> --model <id> --arm new --arm bare` (2 runs per task, a third on both arms where they disagree; every participant reused the bare runs and launched 0 bare runs). Driver: `run_exam.py` here, its logs `*.driver.log` here.
- Participants: scout on claude-sonnet-5-5 and on claude-haiku-5-5; critic, designer and lead on claude-opus-5-5. The Architect participant (claude-fable-5-2 with rules) was not run: the Fable usage limits do not cover it (W-320); Fable ran the bare step only, and its driver was stopped by the Lead after that step (`claude-fable-5-2.driver.log`); open as L-115.
- Result folders under `measure/runs/forge-roles/all/`: bare 20261202 (Sonnet), 20261202-2 (Haiku), 20261202-3 (Fable), 20261202-4 (Opus); confirming reruns 20261202-5, -7, -9, -13 (0 runs launched each); participants 20261202-6 (scout Sonnet), -8 (scout Haiku), -10 (critic), -11 (designer), -12 (lead).
- Rows: 1,432 arm runs (744 bare, 688 with rules) and their judge runs; 0 unmeasured runs, 0 unmeasured catches. Time: 2026-12-02 07:40:17Z to 16:20:43Z. Carrier of the counts and prices: `summary.json` here (`summarise.py`, read-only over each folder's own runs by the stamp in `finished.txt`).
- Price: computed by `measure/tools/arm.py` per run row. The Haiku arm runs carry no price (the tool has no per-call usage for that model: `unpriced_arm` in `summary.json`); the Haiku figures above are the judge runs only.

## What the exam does not show

- Real work of a role: every task is reading a document with planted defects (launch tools Read, Glob, Grep). Long repository recon with a trail, writing code, running tests and multi-turn coordination are not exercised (`residual.txt` of each folder). The scout on Haiku is proved on catching defects, not on recon; the acceptor's spot check of every scout digest keeps covering that.
- The Architect with rules: not run (W-320, L-115).
- An `old` arm: none, so no rank by discriminating items.
- Run counts differ between arms: bare has 3 runs on every task, the rules arm 2 and a third only where the arms disagreed (2.2 runs per task on average). Under rule `all` every extra run is one more chance to miss, so the rules arm is favoured a little against bare; rule `majority` leans the other way (a 1:1 tie in 2 runs is unmeasured: 2 to 5 items per participant). Read the two rules together.
- Noise: three runs per task; differences of 2 to 3 items of 88 are not a ranking.
- 39 of the 88 items have an estimated step, not a measured one (`estimated` column of the `by step` block; sets.yaml `sets.all.estimated`).
- Price of Haiku's own runs (unpriced by the tool).
- Effort: this run passed no `--effort` (the harness default); later runs fix one effort in arms.yaml `launch.effort` (W-363), so these numbers are not compared with them.
