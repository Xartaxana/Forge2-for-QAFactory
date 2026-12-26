# Common rating of the exam on set `main`, 26.12.2026

One table over the exam runs of 25-26.12.2026 on the short set `main`: 49 tasks, 76 planted items, 49 intact passages. A row is copied from its carrier and not recounted here. "Solved" is by rule `all`, with rule `majority` in brackets; false alarms are of 49.

## Rows with role rules

| place | participant | model | solved of 76 | false alarms | bare, same model: solved | bare: false alarms | carrier |
|---|---|---|---|---|---|---|---|
| 1 | designer | claude-opus-5-5 | 62 (62) | 4 | 56 (59) | 7 | `main-20261225/result.md` |
| 2 | architect | claude-fable-5-2 | 61 (62) | 4 | 59 (63) | 5 | `main-20261225/result.md` |
| 3 | critic | claude-opus-5-5 | 60 (61) | 6 | 56 (59) | 7 | `main-20261225/result.md` |
| 4 | scout | gpt-6.2-sol | 58 (59) | 3 | 51 (55) | 2 | `main-codex-sol-20261226/README.md` |
| 5 | lead | claude-opus-5-5 | 57 (59) | 4 | 56 (59) | 7 | `main-20261225/result.md` |
| 6 | scout | subq-savant-1.5 | 54 (56) | 3 | 45 (55) | 2 | `main-savant-20261225/README.md` |
| 7 | builder | claude-sonnet-5-5 | 53 (59) | 5 | 44 (51) | 4 | `main-20261225/result.md` |
| 8 | scout | gpt-6.1-terra | 49 (49) | 3 | 41 (45) | 2 | `main-codex-terra-20261225/README.md` |
| 9 | scout | claude-haiku-5-5 | 48 (56) | 6 | 44 (49) | 4 | `main-20261225/result.md` |
| 10 | scout | gpt-6-luna | 30 (35) | 3 | 21 (33) | 1 | `main-codex-20261225/README.md` |

## Models with no rules (the bare worker), by solved

claude-fable-5-2 59; claude-opus-5-5 56; gpt-6.2-sol 51; subq-savant-1.5 45; claude-sonnet-5-5 44; claude-haiku-5-5 44; gpt-6.1-terra 41; gpt-6-luna 21. This list compares models on one task set with no role text; the table above compares a model together with the rules of its role.

## How to read it

- The role differs by row, so a place in the first table is not a place of a model alone: the Claude rows ran in the roles they hold in the forge, every outside model ran with the scout's rules.
- gpt-6.1-terra and gpt-6.2-sol ran as scout, which is not the role the owner named for them (W-365, W-833CWD: Terra the builder, Sol the critic and the designer). Their role runs are postponed (W-836CWD); until then these two rows say how the models do under the scout's rules only.
- The Claude rows were scored under an earlier judge head than the outside models' rows and are not re-judged (W-825CWD).
- subq-snap-1.3 is left out: the provider refused the calls (D-141CWD).
- Codex rows: the model is as requested, the serving model is not reported (W-797CWD).
- Tokens, limits used and the cut runs of each outside model stand in that model's carrier.
