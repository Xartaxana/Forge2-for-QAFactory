# Tools round 3: the exact texts of items 4, 5 and 6 (25.12.2026)

Written by the coordinator of the cloud track "tools round 3" (an Architect session by its actual model). One task, one moment: the builder applies these texts verbatim, the critic reads them. Records: L-653BVV (item 4), L-643JEE (item 5), L-126 (item 6).

## T1. The statement lesson (L-653BVV)

Where and why there. COORDINATOR, Cost of a mechanism, orders the places: a hint a tool already prints; a test; a section a tool prints at the moment of the move; the role's file; a start file. The lesson is about how a statement is WRITTEN, so its moment is the writing of a dispatch: the section `Dispatch form` of `forge/COORDINATOR.md`, which `dispatch.py` prints at a session's first `new` (third place). The same sentence is then QUOTED, never restated, by the hint `dispatch.py new` already prints after a reject of cause spec (first place): the session of the case saw that hint five times and it named no cause.

T1a. `forge/COORDINATOR.md`, section `Dispatch form`: one new line right after the line that begins `- A spec names its edges:`. Exact text:

```
- A statement for code that reads a language it does not own (a shell command, a path, a pattern, another tool's format) states a model of that language and the invariant with its allowed error direction, checked against the real interpreter from the first round (a differential run); a list of commands, forms or marks is never complete and is no statement. (case: t-10994AQF, five rejects of cause spec on lists)
```

T1b. `forge/tools/dispatch.py`: `SPEC_RULES` gets a third row, place `Dispatch form`, pieces `A statement for code that reads a language it does not own` and `a list of commands, forms or marks is never complete and is no statement`. `spec_line(causes)` returns, when the count n of cause spec is 1 or more, TWO lines: the row it returns today (row 0 for n == 1, row 1 for n >= 2), then the third row, both in the form `SPEC_LINE`. For n == 0 it returns `[]` as today. The module docstring's sentence about `one retry: line quoting forge/COORDINATOR.md by section` says two lines.

T1c. `forge/tests/test_dispatch_paths.py`: `test_spec_quotes_stand_in_coordinator` already walks every row of `SPEC_RULES`, so it guards the new quote with no edit; the tests that count or order the `of cause spec` lines are amended to the two lines, and one row asserts the new line's text for n == 1 and for n == 2.

Mechanism answers (COORDINATOR, Cost of a mechanism). Protects: a card that parses a foreign language is stated as a model, not a list. Origin: session 26fa1600, t-10994AQF, 10 of 36 dispatches and five spec rejects. Cost: about 420 bytes of the coordinator's rule budget, read once per session at the first dispatch; one more hint line at a retry after a spec reject. Pays: the coordinator. Detector: the registered one of the neighbouring rule, two `reject` lines of cause spec on one task (COORDINATOR, Delegation and roles). Skip: discipline for the rule; the quote is on the path of every re-prepare after a spec reject.

Not proven: a rule text is coded, not verified, until a fresh coordinator session writes a statement of this kind with the line in its context.

## T2. forge/CLOUD.md (L-643JEE)

The five things of L-643JEE against the page and the start print, measured 25.12.2026 on main 10403a39:

| thing | where it is named now |
|---|---|
| the clone is shallow and pre-push refuses it | `forge/CLOUD.md`, First command; the start print's `cloud start:` line (`unshallow`) |
| `forge/ci-requirements.txt` is not installed, local lint is red | `forge/CLOUD.md`, First command (Python 3.12 environment) |
| `memory.py find` is refused | `forge/CLOUD.md`, What the host lacks |
| a records commit cherry-picks into a pull request branch only after every earlier one | NOT named: the page gives the road by merge, the hazard has no word |
| GitHub reads a pull request as behind once main's work list moves | `forge/CLOUD.md`, Work list and pull requests, first line |

T2a. `forge/CLOUD.md`, section `Work list and pull requests`, the second bullet (it begins `- A work-list change travels in its work's pull request`): append one sentence at its end, after `(clone, `set`, commit, fetch back).`. Exact text of the sentence:

```
A records commit is never cherry-picked into another branch: a store commit applies only on top of every earlier one, in order (retro 0d704ee3); merge the branch instead.
```

## T3. forge/calibration.md row R1 (L-126)

T3a. In row R1 the passage

```
the roles it prints as `due:` are run as participants of set `main`: per model first `seeded.py run --set main --role <a participant> --model <id> --arm bare --repeat 3`, then, once a rerun of it launches no run, `seeded.py run --set main --role <role> --model <id> --arm new --arm bare` (EXAMS.md section 6); an edit between exams is never blocked (tool: S11-7)
```

becomes

```
the roles it prints as `due:` are run as participants of set `main` by the protocol of `measure/seeded/EXAMS.md` section 6 (Part B steps 3 to 5), which holds the commands; an edit between exams is never blocked (tool: S11-7)
```

Nothing else of the row or the file changes. `measure/seeded/EXAMS.md` is not edited (another session holds it). The commands leave `forge/calibration.md` and stay in their one home: if the rule-cut check asks for a line naming the cut, the commit message carries it in the form that check prints.
