# Brief: L-460WAS, spec-class rejects -- count the two streams apart and print what the dispatcher missed

Node: L-460WAS. Owner's word 15.12.2026 in chat: "сливай 110 и запускай починку", on the shape below (the Architect's reply of the same day: a split counter and prints in `dispatch.py new`). Base: main after PR 110 (it holds `retry_lines` and `retry_rule` in forge/tools/dispatch.py).

## Why

Calibration 2 read 66 of 220 rejects of 08..15.12.2026 with cause `spec`. The split (measure/runs/20261215-calibration-2/spec_rejects_by_role.out) shows two streams under one label:
- 40 are designer drafts returned by the plan critic -- the designed draft-critic-fix cycle, not a dispatcher defect;
- 26 are builder tasks whose statement was wrong -- the stream to shrink.

Kinds read from the reject notes by keywords (an estimate, kinds overlap): the Lead's own ruling or edit between attempts 20 (builder 9); siblings or second homes the statement did not list 18 (builder 7); owns too narrow or a wrong piece boundary 7 (builder 7); a word that arrived after the draft 4 (designer 4); a base-judged CI job missing from the DoD 2 (builder 2); `project differs` / `free agent` answers missing 2 (builder 2). The CI-job kind is undercounted: such a miss usually shows as a red CI run, not as a reject (this session: two red runs, `suppress` and `rule-cuts`, neither a reject line).

## Items (the designer turns each into a node a weaker model can build: file, function, behaviour, test rows)

1. **Calibration: two streams.** The reading of check 3 (forge/calibration.md, row 3) and the report counts spec-class rejects of designer tasks and of builder tasks apart; the builder count is the number L-460WAS tracks. Decide where the split lives: a sentence in row 3's weekly reading (no tool: row 3 is `none yet`) or a small reader. The role of a task is read from its `prepare`/`dispatch` lines (measure/runs/20261215-calibration-2/spec_rejects_by_role.py reads it by a regex over the line; 132 of 977 dispatch lines carry no role, L-463WAS: say how the split treats them).
2. **`dispatch.py new`: CI jobs a narrow DoD does not run.** For a builder dispatch with owns, print one line naming the built jobs of forge/ci-jobs.json that run locally (`local` not false) and whose command the DoD text does not name, with the one command that runs them all against main. Facts: ci.py has no path filter, every job runs on every change; the base reaches a job as `FORGE_BASE` (ci.py::job_env), read by ratchets.py and refs.py; 13 tools import ratchets. A print, never a refusal, no exit-code change.
3. **`dispatch.py new`: a re-prepare after a spec reject.** `retry_lines` already prints the count and causes of earlier rejects and the evidence rule. When the causes hold `spec`, add one line: the statement amended since the reject is read by a critic as a plan, or goes to the designer after the second (forge/COORDINATOR.md, Delegation and roles: a spec edit between attempts is a spec like any other; Escalation and delegation: two spec rejects send the card to the designer). Quote the rule by its section, not by a line number; no new rule text.
4. **forge/mechanisms.json**: the dispatch.py row's `protects` and `detector` name L-460WAS and the calibration row that reads the builder stream.

## Dropped, with reason

- A print of readers outside the owns: `dispatch.py new` already prints `readers: <file>: N outside owns` (context_lines; in the tool since before the window), and the 7 owns-too-narrow rejects happened with it in place. Another print would not help; the designer may propose something else for this kind or return it as a question.
- A mandatory checklist form at dispatch: three of the five checklist points are judgment; a form would be filled for its own sake.

## Non-goals

- L-461WAS (a local gate run without `--base` judges less than CI): another node; item 2 only prints, it does not change a tool's default base. Name the seam.
- L-463WAS (dispatch lines with no role): another node.
- No new rule line in COORDINATOR.md or CLAUDE.md: the rule budgets have 13 and 25 bytes left.
- No refusal and no exit-code change in `dispatch.py new`.

## Facts (command | result)

- spec rejects by role | `python -B measure/runs/20261215-calibration-2/spec_rejects_by_role.py` | `spec rejects in the window: 66 {'designer': 40, 'builder': 26}`
- jobs run locally | `forge/ci-jobs.json` rows without `"local": false` | lint, clone, crap, size, universality, pages, suppress, w1 (not_built), secrets, words, rule-cuts, worklist, carry, refs, rates
- base passed to jobs | `grep -ln FORGE_BASE forge/tools/*.py` | forge/tools/ci.py, forge/tools/ratchets.py, forge/tools/refs.py
- `prepared` complexity | crap_limit 20; `prepared` stood at 19 after PR 110 node 1
- live readers outside archive, specs, logs and runs | `grep -rli -F <name> . ` less those folders | dispatch.py 58, test_dispatch_paths.py 2, calibration.md 16, mechanisms.json 7; full list: `python -B forge/tools/dispatch.py context --all --owns forge/tools/dispatch.py forge/tests/test_dispatch_paths.py forge/calibration.md forge/mechanisms.json` (dispatch.py 212, test_dispatch_paths.py 30, calibration.md 59, mechanisms.json 52 with archive and specs)

## Edges the draft must decide

- a DoD with no backticked command; a DoD that names a job by its tool path instead of `ci.py --only <id>`; a not_built row; a role other than builder; no owns
- a task whose rejects are all `tooling` (no attempt) or mix `spec` with `capability`; a reject with no `cause` field (older lines read `failure_class:` from the note)
- the cap on printed ids (the list holds 14 local jobs)
- the calibration split when a task has no role on any line
