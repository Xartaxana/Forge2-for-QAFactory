# fill_prompt history: did a measured run take its prompt from the broken function (L-641CWD)

card: L-641CWD. Checked 25.12.2026. Until commit 653aee09 `measure/tools/arm.py::fill_prompt` cut the template by five
equal signs wherever they stood; a head that quotes them was sent as the prompt. `check.py` computes both readings of every
template version any card under measure/ ever named (all refs of the repository, full history up to the date of the fix) and compares their sha256
with the `prompt` value of every run row kept under measure/runs and measure/free-path (the sha256 of the filled prompt).

    python -B measure/runs/20261225-fill-prompt-history/check.py

## Output

```
broken arm.py versions whose load_card is asked: 34
templates any card ever named: 8

| template | version | commits (date) | cards that named it | broken load_card accepts | old reading | new reading | kept files with the old sha |
|---|---|---|---|---|---|---|---|
| measure/ao3-wrapper/free-prompt.md | 5ba5613d8d | bc86e44a 2026-12-24 | measure/ao3-wrapper/project.yaml | project.yaml: 0 of 34 | 88bc25cb598c | b0fce74b2506 | none |
| measure/free-path/U3/prompt.md | 301afbb329 | 04283878 2026-12-15 | measure/free-path/U3/card.yaml | card.yaml: 34 of 34 | 31dc888f457b | 7336f38d6e0f | none |
| measure/mybooks/free-prompt.md | 3384163bb6 | f04ea1a4 2026-12-10 | measure/mybooks/project.yaml | project.yaml: 0 of 34 | 39958c9e2c8b | 82dec24c22de | none |

kept run rows (a `prompt` sha256 under measure/runs and measure/free-path): 29 in 29 files
  equal to a new reading: 29
  equal to an old reading only: 0
  not matched (neither reading; not clean): 0
positive control of the sha search: 7336f38d6e0f (a kept row's sha) found in 41 files
positive control of load_card: 50 of 58 card versions are accepted by some broken version

verdict: no kept run row carries a prompt of the old reading (29 rows checked, 3 template versions differ)
```

## Reading of the table

- `measure/mybooks/project.yaml` and `measure/ao3-wrapper/project.yaml`: no broken arm.py version accepts the card as
  committed (at HEAD the refusal is ``field `sources` absent or unknown``). A copy filled in by hand outside the repository
  could have been accepted; the repository cannot show that.
- `measure/free-path/U3/prompt.md`, version 301afbb329: the card was loadable. The version was committed at 04283878
  (15.12.2026 16:21:59 UTC) and fixed at dbfdc964 (16:33:58 UTC); 04283878 is on other branches, not in the history of
  HEAD, so deleting those branches drops this row from the table. No kept row carries its old reading.
- All 29 kept rows equal the new reading of a template version.

## Not proven here

Rows of the role exams (`measure/runs/forge-roles`) carry no `prompt` sha and are not among the 29; their runner, `seeded.py`, does not call `fill_prompt`.

A run whose rows are not in the repository cannot be judged from it: any arm folder left under a `copies_root`, a run
launched after the fix from a branch that did not hold it, and a run made with a hand-filled project.yaml (its prompt_values are unknown here, so the sha in the table need not match).
On the owner's computer (PowerShell; copies_root of the Windows U3 runbook and of the ao3-wrapper card), search the sent
prompts for words that only the old reading holds; no output means none of the arms found there got it:

    Get-ChildItem C:\QAFactory\mybooks-runs, C:\QAFactory\ao3-runs -Recurse -Filter prompt.md | Select-String -Pattern 'runs/free-prompt-final\.md', 'lines goes to the agent verbatim', 'lines \(task\.md\); the note below'

Positive control, the same command with `-Pattern 'You are the only QA engineer'`, must list the arms that exist there.
The cloud copies_root of the U3 card (/home/user/mybooks-runs) belongs to a past cloud session and is not reachable.
The past ao3-wrapper run of 24.11.2026 (C:\QAFactory\ao3-stand) predates fill_prompt (added at 06a53fd3, 15.12.2026).

verdict: no kept run row carries a prompt of the old reading (29 rows checked, 3 template versions differ)
