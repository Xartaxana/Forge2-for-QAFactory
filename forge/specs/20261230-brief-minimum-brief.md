# Brief: the minimum of a brief, printed before the work (row F28)

For the designer; the draft goes to `forge/specs/20261230-brief-minimum-spec.md`. The Lead, 30.12.2026.

## Goal and its measure

The dispatcher of a designer meets the minimum of a brief, the memory line in it, before the launch and not after the designer's work. The owner's word W-991EIN: why only at the return and not in the first round; make the minimum of a brief a template, a minimum and never a limit, for three moves (the Architect on an idea, a dispatch to a designer, a dispatch to a builder). Measure: after the build a designer header without a memory line cannot be written (today row K20 counts the line in 38 of 130 new plans, specs and briefs), and the weekly reading of K20 rises.

The row whole: `forge/specs/20261230-retro-sweep-decisions.md`, F28 (section "Added by the owner's words of the same evening").

## Facts

- (d) of the row is closed by reading: `.claude/skills/idea-goal/SKILL.md`, "Document template", holds the goal document's headings as a skeleton, the line `Память: <query ru> / <query en> -- <found | nothing>` under the facts, and its self-check asks for it. | Read of the file | nothing to build; the spec says so in one line
- `--unknowns` is the model of the refusal: `dispatch.py` NAMES, ONCE, REQUIREMENTS, `unknowns_problems`, `unknowns_lines`, the header row, the `required` rule by role. | `grep -n unknowns forge/tools/dispatch.py` | 18 lines
- `memory_lines` prints the search command and the form of the note at every designer `new`, by the project's `chat_language`; `MEMORY_WORD = "Память:"` is its one constant; `journal.py::memory_verdict` looks for the word at the start of a line of the draft (F23, on w/t-11723QAK). | the code at w/t-11723QAK | as said
- Builders' headers on this machine: 164, all with `edges:`; 113 hold one of the words first, before, after, while, until, then, order, twice (any case). | a script over `logs/journal/headers/*.txt` | 113 of 164: a wide word list, not a verdict on the 51
- Ceilings: `rules_coordinator` 63,177 of 63,187 bytes, so the page forge/COORDINATOR.md takes no new sentence; `rules_worker` 49,997 of 50,000. | `size_ratchet.py` | a ceiling is not raised
- The tests that build a designer header with the shared helper: `forge/tests/test_dispatch_checks.py` (DES, `go(...)`, 9 rows), `test_dispatch_paths.py`, `test_dispatch_go.py`, `test_start_tools.py`. | `git grep -n '"designer"' -- forge/tests` | the helper gives the flag once

## The memory line

Память: шаблон брифа; минимум брифа; строка памяти / brief template; minimum of a brief; memory line -- W-318 (02.12.2026: the mandatory line in every card), W-991EIN; no earlier template of a brief

## Readers of every touched file

`python -B forge/tools/dispatch.py context --all --owns forge/tools/dispatch.py` prints 249 files that name the tool; those that read a header or its keys: `forge/tools/journal.py` (parse, header_path, memory_verdict), `forge/hooks/dispatch_line.py`, `forge/hooks/budget.py` (handoff), `forge/tools/calibration.py`, `forge/tools/other_vendor.py` (the task text), the tests above. The pages that tell of a header: `forge/docs/roles.md`, `forge/docs/road.md`, `forge/docs/journal.md`, `forge/COORDINATOR.md` (Dispatch form). Say of each: unchanged, or changes how.

## Forks already ruled

1. A minimum and never a limit: nothing of the print is checked but the memory line; a brief may hold more, in any order, in any form.
2. The refusal is for `--role designer` alone, in `new` alone; a header already written stays readable (`header <task>`, `check`, the hook) without the key.
3. Two accepted forms: the line that begins with `MEMORY_WORD`, or `not searched: <why>` with a reason. Whether the search was good is not judged.
4. The headings, one line each: the goal and its measure; the facts with their commands; the memory line; the readers of every touched file; the forks already ruled; the order of events (what comes first, two at once, one that never comes); the edges with their invariants; the non-goals. One constant in the code; no second copy on a page.
5. The builder's line about an order of events is a report, never a refusal; it says what was looked for, so a wrong "none" costs one line.
6. F23 stays as the second net.

## The order of events

What comes first: the brief file is written BEFORE `dispatch.py new` is called (its path stands in `given`), so a minimum printed only with the issued header comes after the brief is written: the draft must say at which earlier moment the dispatcher meets it (the refusal of the first attempt, `form`, `new --help`), and what a repeat of `new` for the same task (a fix round, `--task`) asks and prints. Two at once: two sessions preparing at the same time change nothing here (the journal lock). One that never comes: a dispatcher with no `memory.py` result (the tool absent in a project, the search empty, a machine with no archive) still has a way through.

## Edges with their invariants

- The flag absent, empty, a newline in it, twice; the word in another case; the word with nothing after it; `not searched` with no reason; a line in the form of another chat language (`<query> / <en> -- <found | nothing>`; `chat_language` en: `none / <en>`).
- The flag given for another role: say what happens, as `--unknowns` does.
- No dispatch of a builder, critic or scout is refused by this change; no dispatch of a designer is refused twice for two things it could be told at once.
- A Windows console and the Cyrillic word in an argument: the header file and the journal hold it unbroken.

## Non-goals

No template file, no new page, no change of the skill `idea-goal`, no check of the other headings, no hook, no new CI row, no raise of a ceiling.
