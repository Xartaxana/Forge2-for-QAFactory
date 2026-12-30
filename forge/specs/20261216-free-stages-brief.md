# Brief to the designer: revision 4 of the free-request plan, a free request as stages started by code

Written by the Lead 16.12.2026 on the owner's word W-604LOQ ("переносим ... весь сработавший механизм"). The Lead's plan shown to the owner: `measure/runs/phase4/free-path/road/result.md` (section 2 is the mechanism, section 7 the next step).

## What to draft

One plan file: how the factory carries a free request through the four stages the spike measured (plan, executor, up to two checkers, last stage), started by code, with the task record between them. It replaces the road of commands the agent itself calls (`forge/specs/20261215-free-road-architect-answer.md`, section 4) and the self-check plan `forge/specs/20261215-selfcheck-actions-plan.md` where they differ: say for each of their parts whether it stays, changes or goes, with the reason. The reference behaviour is the mock `measure/free-path/road/stages.py` at its defaults (`--checker second-led`, `--executor free`); the plan describes what the factory builds to do the same, never the mock's code.

The plan must hold, each as its own section:

1. The stages and what each agent is given and writes (result.md section 2, items 1-5), in the factory's terms: which existing factory parts are reused (the record, `context --free`, the craft index `factory/data/craft-pages.yaml`, project knowledge, collect) and what is new.
2. What code does between stages: starting a fresh agent, handing pages one at a time to a checker, carrying each page reply word for word to the last stage, the gates of form with one return. Provision 8 of forge/BOOT.md holds: code knows no harness, the way a fresh agent is started is a host-profile data row. A host that cannot start an agent from code is an edge the plan answers (BOOT: "the agent leads the same flow itself").
3. What is data, not code: the routes (`answer`, `work`, `work_checked`), the limit of two checkers, about three pages a checker, the rule "a testing request always has `deep-look` with a checker", the briefs' texts.
4. The record sections each stage writes and who the writer is (FACTORY.md section 6).
5. The eight duties of W-574LOQ, one line each: which stage and which gate carries it.
6. Cost: measured 3.8-4.5x the free agent's cost and 3.3-4.1x its time (r37-r43); the goal of 2x is not met; say where the plan expects to save and how that is measured.
7. Nodes in build order, each with files, expected behaviour, a test and the measured run that accepts it (forge/BOOT.md, The yardstick): task U3 by the series of three, and the second measured task on requirements gathering (W-604LOQ; its design is a separate work, name it as a dependency only).
8. `project differs:` and `free agent:` answers (factory/RULES.md, Universality across projects).

## Ruled already (do not return these as forks)

Owner's words, read each through `python -B forge/tools/words.py` or in `forge/owner-words.yaml`: W-574LOQ (the eight duties), W-585LOQ (one road sized by the plan), W-586LOQ (the goal; no tuning to the measured defects), W-587LOQ (stages started by code; gates configurable), W-588LOQ (at most two checkers), W-589LOQ..W-593LOQ (the planner decides which stages run; doubt goes to collect verbatim with masking), W-594LOQ (the planner composes the page groups; three is advice), W-595LOQ, W-596LOQ (one executor for the whole request), W-598LOQ (a reason for an unmade look is free text, never judged by code), W-600LOQ (pages one at a time; no words about checkers to the executor), W-601LOQ (no repeat at the last stage; a fact a request learned is in project knowledge), W-602LOQ (checkers get project knowledge; `deep-look` always with a checker of a testing request), W-603LOQ and W-604LOQ (the manual-pass wording, landed by t-10366LOQ).

## Return as forks (questions with a recommendation, never decided by you)

- The three elements taken out of the checker's brief and not ruled yet (result.md section 5; work-list record L-468LOQ).
- Anything in the Architect's answer or the self-check plan that the measured mechanism contradicts and no owner's word settles.
- How a stage is started on a host with no way to start an agent from code.
- Whatever else you cannot decide from the given files.

## Facts (claim | carrier | value)

- The measured mechanism delivers all three seeded defects of U3 in 2 of 3 runs, four series in a row | `measure/runs/phase4/free-path/road/result.md` section 3 | r31-r33, r34-r36, r38-r40, r41-r43: 2 of 3 each.
- Cost and time of the last seven runs are under the 5x ceiling | the same table | 3.8-4.5 times the free agent's cost; 498-618 s against 152.
- A checker given the stage brief with the record pointer, knowledge, time allowance and unmade list found the third defect in 0 of 3 probes where the second tester's brief found it in 3 of 3 | `measure/runs/phase4/free-path/road/notes.md`, entries "Итог пробы причины" and "Итог пробы «k»" | 0 of 3 and 3 of 3.
- The last stage lost a checker's finding when it read the checker's file with cut lines | notes.md, entry on r28 | r28.
- The led executor costs 6.1-6.7x the free agent | result.md section 4 | r17, r19, r20.

## Given

`measure/runs/phase4/free-path/road/result.md`; `measure/runs/phase4/free-path/road/notes.md` (the notebook; read the entries the facts name, the rest by search); `measure/free-path/road/stages.py`; `forge/specs/20261215-free-road-architect-answer.md`; `forge/specs/20261215-selfcheck-actions-plan.md`; `forge/FACTORY.md` sections 2, 6, 7; `forge/BOOT.md`; `factory/RULES.md`; `forge/owner-words.yaml` (the records named above).

## Edges the draft answers

- A request the planner routes `answer` or `work`: no checkers run; what of the eight duties still holds and who carries it.
- A checker group with one page, with more than three, with a page id the index lacks.
- A stage agent that dies or returns nothing; a gate that still finds problems after the one return.
- A question to the person raised at any stage: where it waits and what goes on meanwhile (BOOT provision 7; FACTORY.md section 4).
- A host with no agent launch from code; a project with no stand, no screens, no tracker.
- A second request in the same project: what project knowledge it starts with.

## Form

One draft file at the `handoff:` path, at most 40,000 bytes; if it does not fit, return `decomposable:` with the split. English. References by key (W-, L-, card ids, `path::symbol`), never by line number. Forks as a numbered list with a recommendation each. End with the reading trail and the lines `similar:` and `friction:`.
