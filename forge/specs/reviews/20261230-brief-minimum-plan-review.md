# Plan review: the minimum of a brief and `--memory` (row F28)

critic: t-11735QAK, 30.12.2026. Under review: `forge/specs/20261230-brief-minimum-spec.md` with its r1 block, against its brief and row F28.
Code judged by: `w/t-11723QAK` (b2899572d) merged with 14ed43bb8, in a scratch clone where I built the spec word for word (the "prototype").

section 1, What changes: fit -- the three moments are honest; the refusal is the first-round moment the owner asked for
section 2, The node (code, texts, edges): fit_with_fixes -- F1 to F6, F8
section 2.5, Pages: fit_with_fixes -- F4 (K20), F7
section 2.8 and 2.9, Tests and DoD: fit_with_fixes -- F8, F9
section 3, Readers: fit -- 661 stored headers read the same before and after
sections 4 to 7: fit_with_fixes -- F10

VERDICT: fit_with_fixes -- 0 blocking, 10 fixes in the text of the spec before the builder starts

## Findings

Every fix is to the spec file, before dispatch; none blocks.

**F1. The base check passes on the wrong base (2, "base").** It looks for lines that begin `- not judged: `. `w/t-11723QAK` alone has 6 of them, without 14ed43bb8. There the head line and the attribution line differ from the "now" column of 2.2. Replace the base bullet with:

> - **base:** `w/t-11723QAK` with origin/main merged in (14ed43bb8 stands there). Check first: `MEMORY_WORD` stands in `dispatch.py`, and the head line of REQUIREMENTS holds ``(`not judged`: `new` does not check it)``. Either absent: hand back a question.

**F2. `header` reaches complexity 20, the limit (2.3, `header`).** It is 19 now; the `if` makes it 20 (`crap_ratchet.py --local --list` on the prototype). In CI the score is c * c * (1 - covered)^3 + c, so at 20 one uncovered line is red. Replace the bullet with:

> - **`memory_rows(a)`** (new, beside `memory_text`): `line = memory_text(a)[0]`, then `return ["memory line: " + line] if line else []`. **`header`**: after the `otherwise` row and above `docs:`, for ANY role, `rows += memory_rows(a)`. No `if` in `header`: it stands at 19 of 20.

**F3. The form print points at text that is not there (2.2, row 4).** It says of `--memory` "its forms and the brief's minimum: `new --help`", but the help holds no form: the minimum there says "in the form the refusal prints". The same words hang in the air after an issued header, where no refusal was printed. Two replacements:

> ``- a designer needs --memory and --unknowns `<property> | <how to measure>` or `none -- <why>`; the least a brief holds: `new --help` ``

> ``"  - the memory line, the same text as --memory: what the search found, or `not searched: <why>`",``

With them the form print measures 9,477 bytes; the spec's own wording measures 9,488 (its estimate: 9,487).

**F4. The second form as printed gives a line nobody counts (2.4 P1; 2.5 K20).** P1 offers `--memory "not searched: <why>"` and says "the same line stands in the brief's facts". Copied so, the brief's line lacks `Память:`, and K20 counts that word in the files of `forge/specs/`. `forge/CLOUD.md` already writes the word before `not searched`. The bare form stays accepted (the brief's fork 3); only the print changes. End of P1:

> `... or --memory "Память: not searched: <why>"; the same line stands in the brief's facts`

K20 becomes:

> ``and `dispatch.py new --role designer`, which refuses a call with no `--memory` and prints the search command: the Lead runs the search and puts the line `Память: ...`, in a form that refusal gives, in `--memory` and in the brief's facts, the draft carries that line;``

**F5. P3 claims more than its check (2.4).** The code looks for words, not for an order. `one arrives later than the other` names an order and would be told "no edge names one". Replace with:

> `order of events: the edges hold none of the words first, before, after, while, until, then, order, twice, at once, never comes -- do they say what comes first, what if two come at once, what if one never comes? (a fact, nothing is refused)`

**F6. A dead twin stays beside the new refusal builder (2.3).** `dispatch.py::refusal` has one caller, a test (`test_dispatch_line.py::test_new_refusal_and_missing_values_name_both`). With `refused_text` its docstring ("the text refusing the flags of `new`") becomes untrue. Add to 2.3, and the test file to owns:

> - **`refusal`** is deleted: only a test called it. That test calls `dispatch.refusal_text(dispatch.form_problems(...))` with the same argument.

**F7. A sentence becomes false (2.5, `forge/mechanisms.json`).** The `memory.py` row says in `pays`: "no dispatch depends on it". After the change a designer's dispatch does. Add:

> field `pays`: `the Lead and the Architect on the owner's machine; a designer's dispatch needs its result or a written reason for no search.`

**F8. Larger than the need.** Cut two things:
- the move of `MEMORY_WORD` (2.1): only functions read it, so it may stay where it is; the move adds a merge seam with no gain;
- test row 8 (a child process): `store_header` writes UTF-8 bytes, `test_docs_given_is_a_header_line` already reads a stored row back, and the DoD's PowerShell run covers the console.

**F9. "The three lines that wrap a DoD" are two (2.3, `new`).** The third neighbour is `a.dod = with_ci_run(...)`, which may stay. Replace "The three lines that wrap a DoD in backticks move" with:

> The two lines that wrap a DoD in backticks (`if a.dod and not TICKS.search(a.dod)` and its body) move

**F10. Contradictions left by r1 (7, last bullet).** It says "the net +57 bytes" and "9,432"; 2.2 says +22 and 9,465. Replace the bullet with:

> - Not measured by the designer (no shell): the ceilings, the 249 files, the line counts (`estimate`). The form print was measured at the plan review: 9,465 before, 9,477 after.

and in 2.2 "Net +22, so 9,487: `estimate`, counted by hand" with "Measured at the plan review: 9,477".

## The dispatch's questions

- **The owner's word (a minimum, never a limit): held.** Only the flag is judged; the brief file is never opened. More, fewer or other headings pass.
- **Any reader of a header broken: no.** `check` and `parse`, old code against prototype, over all 661 stored headers: 0 differ. Positive control: a header with the new row does parse to it.
- **A builder, critic or scout refused: no.** In the narrow runs on the prototype every failing row was a designer's, in tests the spec names.
- **The form print: fits**, 9,477 with F3, under 9,500; 23 bytes stay.
- **Larger than the need:**
  - `header_gaps`: keep. It is 3 lines and the brief's own edge asks for it. Run: a designer's call with only `--role` heard 9 problems at once.
  - `refused_text`: keep. It holds `new` at complexity 16; F6 removes its twin.
  - Three print places: the refusal is the owner's first round; the print after the header is F28 (b), word for word; the help costs one expression and is what the form print points at. The one after the header adds 10 lines to a designer's launch text: the row's price, not a defect.

## Q1 to Q12 of a plan

- Q1 fit to the spec: fit_with_fixes -- F28 (a) to (d) each have a place; an unknown never passes as found
- Q2 silent decisions: fit -- a broken project file gets its own refusal and no guess of the language
- Q3 seams: fit_with_fixes -- F8 (the move); `NAMES` and `ONCE` grow at the end
- Q4 class: fit -- the siblings `--unknowns` and `--otherwise` are heard in the same refusal
- Q5 tests: fit_with_fixes -- F8. Sums: the branch adds 91 test lines and 159 code lines over main; the plan about 45 and 73 (estimate; the prototype added 73 code lines). 136 against 232: carried
- Q6 duplication: fit_with_fixes -- F6; the language table is moved, not copied
- Q7 code quality: fit_with_fixes -- F2; no new function over 15 lines
- Q8 hygiene: fit -- the touched files are LF
- Q9 ratchets: fit -- no ceiling raised; F2 keeps `crap` off its limit
- Q10 architecture, VARIETY: fit -- a tool of the forge, no frame invariant; on an unknown value there is always a way through (`not searched: <why>`)
- Q11 judgment in code: fit -- presence and form are judged, the quality of a search is not
- Q12 one road: fit -- the language enters by `chat_language` alone, with a general form for any other; the English word list only prints
- factory node: n/a -- no path under `factory/`, so no `project differs:` or `free agent:` answer is owed
- otherwise: fit -- tried: `Memory: x` -> refused with both forms, the printed form then passes; `later` in an edge -> one line; `de` -> the general form; a broken project file -> its own refusal; a failed search -> `not searched: <why>`

## Order of events

First: the refusal comes before any id, so the brief can still change. Two at once: no new state; the journal lock is as before. One that never comes: no archive, or a cloud host -> `not searched: <why>`. A repeat with `--task` asks again; the stored row passes back as it stands.

class completeness: the surface is a one-line flag value. Walked: empty, blank, the bare word, no reason, other case, not first, a newline, a repeat, other role, Cyrillic through Git Bash and PowerShell (unchanged; PowerShell drops inner double quotes, as for every flag). An unfilled label passes: ruled by the brief.

replacement texts: F1 to F7, F9, F10 re-read; not re-read: none. Run in the prototype: F2, F3, F4 (P1), F5, F6. Inputs: a designer with `Memory: x` and with `Память: not searched: cloud host`; a builder with `empty input` and with `two at once`.

probe: none -- a plan; no diff to break

## Spot-checks

- 9,465 bytes before: reproduced (the test's own context, printed).
- "No header stored holds a Cyrillic letter": reproduced, 662 files, 0. Of 164 builder headers 52 would get P3.
- Failing tests on the prototype are the designer rows of `test_fact_lines`, `test_otherwise_line`, the two memory tests, `test_changes_none_named_is_for_a_builder`, `test_role_section_follows_the_header`, `test_dispatch_go.py` and the two `duties` tests: all covered by 2.8.
- No script launches a designer: `--unknowns` in tracked files outside specs, tests and logs stands only in `dispatch.py` (3 lines, which is the control).

## Trail

- Read: the dispatch header, the spec, the brief, F28; `dispatch.py` (constants to `check`, `form_problems` to `clash_of`, fact lines, `prepared` to `main`); `journal.py::memory_line`, `memory_verdict`; `budget.py::form_line`; `retro.py::prose_count`; `forge/TESTING.md` to layer 3; `COORDINATOR.md` Dispatch form; `roles.md`, "How a task reaches a worker"; K20; the `memory.py` row of `mechanisms.json`; the designer rows of the tests.
- Run in the clone: `pytest test_hooks.py -k test_form_once_a_session_beside` -> `CTX 9465`, `9488` (spec), `9477` (F3), 1 passed each.
- `pytest test_dispatch_checks.py -k "memory or otherwise or none_named or fact_lines or role_section or unknowns"` -> 18 failed, 44 passed (designer rows without the flag, as expected).
- `pytest` of paths, go, journal_dispatch, line with `-k "duties or duty or unjoined or form or designer or joined"` -> 3 failed, 41 passed (the same reason).
- `-k "retry or wide"` 26 passed; `-k "docs or ci_only or battery"` 19 passed. After F2 to F6: `-k refusal` 2 passed; `-k "form_once or form_prints or unjoined"` 11 passed.
- `crap_ratchet.py --local --list`: `header` 19 -> 20 (spec) -> 19 (F2); `new` 15 -> 16.
- Not run: whole test files (the machine is shared); the edited designer tests of 2.8.
