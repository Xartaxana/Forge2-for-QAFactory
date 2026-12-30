# t-11506ZSB, node N1: build report

Head `e5094c8cfd525e725bca994112ab49cf0be568e9`, branch `w/t-11506ZSB`, not pushed.

## dispatch check
1. holds: 37 uncovered sentences with all rows applied (36 here, the 37th is the row left).
2. conflict: the final texts do not fit two byte ceilings (edge 10 against "take the wording as it stands"). Handled by "leave the line".
3. none. `.codex/agents`: no record id, no dated word (control: `builder.toml` matches `owner|builder`). No test, tool or hook holds the reworded phrases I searched (control: `COORDINATOR` is found in `forge/tests`).
4. dispatch `mechanism:` line: not printed. All 13 changed files are mechanism paths (`CLAUDE.md`, `.claude/agents/`, `.claude/skills/`, `forge/*.md`, `forge/project/*.md`), commit e5094c8cf.

## Items
- DONE: section 2 without CLOUD.md and the journal row.
- DONE: moved principle texts on `forge/project/PRINCIPLES.md`; origin lines in `forge/rule-origins.md`.
- NOT DONE: CLAUDE.md row "Write only your dispatch's owns". With it `rules_worker` is 50009 > 50000. It keeps `owner's word 24.11.2026` (no id).
- NOT DONE: the new Release line of `forge/project/COORDINATOR.md` (about 420 bytes). With it `rules_coordinator` is 63515 > 63187; room left is 92. Its text is in the spec, section 8, N1.

## Verification (after the last edit)
- `words.py check`: exit 0, 38 principle citations.
- `rule_cuts.py --base origin/main`: exit 0, `36 fragments, 0 ids gone, 36 covered`.
- `size_ratchet.py --base origin/main`: exit 0; rules_worker 49981, rules_coordinator 63095.
- the DoD `git grep`: prints nothing (control: 76 matching lines in `rule-origins.md`).
- `refs.py check`: green.

## Edges
1 no id left: the grep. 2 meaning kept: wording taken from the spec; the critic judges. 3, 4 commit lines: `rule_cuts.py`. 5 `D-` before `W-`: `words.py check`. 6, 7 origin lines and new keys: read in the diff; no tool checks them. 8 moved text verbatim: script, true for the whole line. 9 P1, P10, P11, P12: one line each on the general page. 10 ceilings: the two lines above; none raised. 11 no `- P<n>:` of a general principle on the project page: script, none.

## Questions
Which text is shortened so the two lines fit: 9 bytes in the worker set, about 330 in the coordinator set? The Release line may also wait for N4, whose check it names.

## Other
Beyond `given`: `forge/tools/rule_cuts.py`, `forge/budgets.json`, `dispatch.py::MECHANISM`.
Tests: none, rule text.
similar: n/a -- no code.
friction: n/a -- no tool a role calls.
snag: a `rule-reworded` new gist that crosses a `;` is refused as "new gist names no new text" -> two extra gate runs -> the refusal says a gist lies in one sentence.
Deviation: a script of mine garbled the commit message file once; I rewrote it whole, and the head carries the clean message.
