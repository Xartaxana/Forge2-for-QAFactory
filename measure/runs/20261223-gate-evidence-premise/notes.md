# Premise of the stricter T2 and T4 gates, measured on real records (23.12.2026)

Question: if the work gate (T2) refuses a done action with no evidence file and a skipped action with no reason, and the final gate (T4) refuses a defect with no file, how many of the real request records kept on this machine would have been refused?

Records: every `work.json` and `save.json` under a `.light-factory` folder of `C:/QAFactory`, listed by

`find /c/QAFactory -maxdepth 9 \( -name work.json -o -name save.json \) -path "*.light-factory*" -not -path "*/node_modules/*"`

12 files in six project folders of `C:/QAFactory/mybooks-runs` (roads1-launched, roads1-led, roads2-launched, roads2-led, walk11-claude, walk11-codex): six requests, one `work.json` and one `save.json` each. The folders are outside this repository; the list is not kept.

Counted by `python -B measure/runs/20261223-gate-evidence-premise/count.py <list file>`:

| what | count |
|---|---:|
| `work.json` files | 6 |
| done rows | 40 |
| done rows with no `evidence` key, a non-list or an empty list | 0 |
| evidence items | 71 |
| evidence items that are a file today | 71 |
| evidence items that are a folder, missing or no string | 0 |
| `not_done` rows | 8 |
| `not_done` rows with no `what` or no `why` | 0 |
| `save.json` files | 6 |
| defects | 14 |
| defects with no `file` | 0 |

Result: the stricter gates would have refused none of the six requests. The executors and the final stages already write what the rule lines of `factory/data/gate-rules.yaml` ask; the gap is in the gate, which does not notice when they do not.

Limits: six requests of one product (MyBooks), two harnesses, one model family. It shows the form is natural to the agents measured, not that every agent keeps it.

Control of the gap itself: the outside review's test (`forge/specs/reviews/20261223-astra-release1-audit-test.go.txt`), run through a Go overlay against this repository's `factory/` at commit ceaafff9: 4 control cases pass, 7 cases that ought to be refused are accepted.
