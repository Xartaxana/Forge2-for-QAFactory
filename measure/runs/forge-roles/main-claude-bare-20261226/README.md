# The bare rerun of the exam on claude-opus-5-6 and claude-sonnet-5-6, 26.12.2026

Amounts and token counts are private (W-996EIN, W-997EIN); ratios stay.

The owner's word W-838CWD point 2 ("Перепрогони тот же экзамен на новом опусе и соннете без правил"), typed in the Architect's chat and recorded there; card L-676CWD. Set `main`, the bare arm only (no rules arm, no participant), 3 repetitions a task, `--jobs 4`, the two models side by side, in worktree `exam-1226` on main 21c8247a's successor (tree ab6dc5f9, the tree of the Luna, Terra, Sol and Savant rows), Claude Code 2.1.357. The exam tool ran as it is: the exact ids came by `--model`. Judge claude-opus-5-5 at the current judge head, as the Architect asked, so the two rows stand on the ruler of today's Codex and Savant rows.

Driver `run_exam.py`: the 25.12.2026 Claude exam's, with ROOT moved and `EXAM_BARE_ONLY=1` (stop after the bare step and its rerun). Canaries before it: `opus-canary.log`, `sonnet-canary.log` (canary set, 2 bare runs each, measured, reported ids claude-opus-5-6 and claude-sonnet-5-6).

In main the result folders (`measure/runs/forge-roles/main/20261226` to `-4` and `canary/20261226`, `-2` of the worktree) stand under `results/` of this folder.

## Course

| model | bare step | rerun | runs |
|---|---|---|---|
| claude-opus-5-6 | 15:56:42Z to 16:30:22Z, `20261226` | 16:31:02Z, `20261226-4`, 0 launched | 147 launched, unmeasured share 0.000 |
| claude-sonnet-5-6 | 15:56:42Z to 16:28:59Z, `20261226-2` | 16:29:45Z, `20261226-3`, 0 launched | 147 launched, unmeasured share 0.000 |

Both drivers ended `DONE exit 0 (bare only)`, harness 2.1.357 at start and end. Wall time 34 min.

## Scores

Carriers `table-all.txt`, `table-majority.txt` (`python -B measure/tools/seeded.py score --set main --table [--rule majority]`, in the worktree). The tables also hold the 25.12.2026 Claude rows from the folders of that exam that main tracks; those were scored by an earlier judge head (W-825CWD) and on task bytes that differ for architect/T9, lead/T1, lead/T2 (the table's snapshot line).

| participant | model | solved of 76 (majority) | false alarms of 49 | passage runs marked | USD, bare + judges |
|---|---|---|---|---|---|
| bare worker | claude-opus-5-6 | 57 (64) | 1 | 3 of 147 | [private] + [private] = [private] |
| bare worker | claude-sonnet-5-6 | 56 (62) | 4 | 6 of 147 | [private] + [private] = [private] |
| bare worker, 25.12.2026, earlier judge head | claude-opus-5-5 | 56 (59) | 7 | 12 of 147 | [private] |
| bare worker, 25.12.2026, earlier judge head | claude-sonnet-5-5 | 44 (51) | 4 | 7 of 147 | [private] |

USD carrier `usd.txt` (`python -B usd.py`): `price` of each run row, each run id once; the judge split by folder (`20261226`: 148 judge runs, `20261226-2`: 149 judge runs). The 25.12 figures are that exam's "bare steps per model" (`../main-20261225/result.md`), judges and stopped starts included. The amounts, the canaries included, are private.

Read by the Lead: Sonnet 5.6 with no rules gains 12 items over Sonnet 5.5 under rule `all` (11 under `majority`) and stands next to Opus 5.6; Opus 5.6 gains 1 under `all` and 5 under `majority`, with 1 false alarm against 7. Under `all` both 5.6 bare rows stand above the 25.12 rules rows of builder (53, Sonnet 5.5) and scout (48, Haiku 5.5) and below designer (62), architect (61) and critic (60); Opus 5.6 ties lead (57). The rules arm was not rerun, so no LOSS or GAIN against 5.6 is measured here.
