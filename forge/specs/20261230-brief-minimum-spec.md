# Spec: `--memory` and the minimum of a brief, printed before the launch (row F28)

designer: C:/QAFactory/forge2-repo/forge/specs/20261230-brief-minimum-spec.md (draft of t-11733QAK, 30.12.2026)
Brief: `forge/specs/20261230-brief-minimum-brief.md`; row F28 of `forge/specs/20261230-retro-sweep-decisions.md`.

Память: шаблон брифа; минимум брифа; строка памяти / brief template; minimum of a brief; memory line -- W-318 (02.12.2026: the mandatory line in every card), W-991EIN; no earlier template of a brief

## Revision r1 (the Lead, 30.12.2026, before the critic)

- base -> w/t-11696QAK got three wordings after this draft (14ed43bb8): the form print is 9,465 bytes, REQUIREMENTS' head line is longer -> 2.2
- fork 1 -> (a), English words only -> 4

## Revision r2 (the Lead, 30.12.2026, after `forge/specs/reviews/20261230-brief-minimum-plan-review.md`, fit_with_fixes)

F1 -> the base and its check -> 2. F2 -> `memory_rows`, no `if` in `header` -> 2.3. F3 -> the pointer of the form print and the memory line of the minimum -> 2.1, 2.2. F4 -> P1's second form carries the word -> 2.4, 2.5 (K20). F5 -> P3 says what it looked for -> 2.4. F6 -> `refusal` deleted -> 2, 2.3. F7 -> the field `pays` -> 2.5. F8 -> `MEMORY_WORD` stays where it is, test row 8 cut -> 2.1, 2.8. F9 -> two lines, not three -> 2.3. F10 -> the numbers -> 2.2, 7.

## 1. What changes

One node, one builder. Four pieces, all in `forge/tools/dispatch.py`:

1. `new --role designer` takes `--memory` and refuses a call without a sound one.
2. The header carries it as the row `memory line:`.
3. One constant holds the minimum of a brief; it is printed by `new --help`, under a designer's flag refusal and after a designer's issued header.
4. A builder's `new` prints one line when no edge names an order of events.

F28 (d) is closed by reading: the skill `idea-goal` already holds the goal document's skeleton with the memory line. Nothing is built there.

- variety: none -- a tool of the forge; no axis of the factory's frame spec is touched, no path under `factory/`.
- One road: the project's language reaches the ask by the key `chat_language` alone, as today.
- Axis 1: covered -- a flag, a refusal, a constant and a print in an existing tool; no hook, file, CI row or store.
- Checks and whom they serve: `--memory` is a presence check (data, code judges); whether the search was good is not judged. The order line is a fact, never a verdict.
- Direction of error: a designer's call with no sound line is never issued; a sound line with a poor search passes. The order line may print where an order is named in other words (cost: one line) and may stay silent where a word is used in another sense.

**When the dispatcher meets the minimum.** With no hook allowed, the first moment code sees a designer's dispatch is the call of `new`, and the brief file usually stands by then. So:

- before the brief: the form that `budget.py` prints at a session's FIRST `new` of any role (often a scout's) names where the minimum is printed (`new --help`). When the designer's `new` is the session's first, this comes after the brief is written;
- before the launch, always: a call without `--memory` is refused and prints the minimum. No id exists yet, so the brief is completed at no cost;
- a first call that is already sound gets the minimum after the issued header, still before the launch.

**A repeat of `new --task` for a designer** (a fix round, a cut worker) asks for `--memory` again and prints the same, as `--unknowns` and `--otherwise` do. `dispatch.py header <task>` gives the earlier row; its text after `memory line: ` passes back as it stands.

## 2. The node

- **owns:** `forge/tools/dispatch.py`, `forge/tests/test_dispatch_checks.py`, `forge/tests/test_dispatch_paths.py`, `forge/tests/test_dispatch_go.py`, `forge/tests/test_dispatch_line.py`, `forge/docs/roles.md`, `forge/calibration.md`, `forge/mechanisms.json`
- **base:** `w/t-11723QAK` with origin/main merged in (14ed43bb8 stands there). Check first: `MEMORY_WORD` stands in `dispatch.py`, and the head line of REQUIREMENTS holds ``(`not judged`: `new` does not check it)``. Either absent: hand back a question.
- **non-goals:** no template file, no new page, no hook, no CI row, no new row in `forge/mechanisms.json`, no change of `idea-goal`, `journal.py`, `budget.py`, `retro.py`, `forge/COORDINATOR.md` or `forge/CLOUD.md`, no raise of a ceiling or of the 9,500 bytes of the form print, no check of the other headings.

### 2.1 Constants

Place `ORDER_ASK` above `ROLE_CLAUSES`:

```python
ORDER_ASK = "what comes first, what if two come at once, what if one never comes"  # the critic's clause, the minimum, the builder's line
```

In `ROLE_CLAUSES["critic"]` the same words become `ORDER_ASK`; the printed clause stays byte-identical.

Place these before `REQUIREMENTS` (`MEMORY_WORD` stays where it is: only functions read it):

```python
ORDER_WORDS = ("first", "before", "after", "while", "until", "then", "order", "twice", "at once", "never comes")
ORDER = re.compile(r"\b(?:%s)\b" % "|".join(ORDER_WORDS), re.I)
# W-991EIN: a minimum, never a limit; the one copy
BRIEF_MINIMUM = (
    "a designer's brief holds at least, in any order and form (a minimum, never a limit; only --memory is checked):",
    "  - the goal and its measure",
    "  - the facts with their commands",
    "  - the memory line, the same text as --memory: what the search found, or `not searched: <why>`",
    "  - the readers of every touched file",
    "  - the forks already ruled",
    "  - the order of events: " + ORDER_ASK,
    "  - the edges with their invariants",
    "  - the non-goals",
)
```

- `NAMES` gains `"memory line"` at its end; `ONCE` gains `"memory"` at its end. `main` then adds the flag by its loop over `ONCE`, and a repeat is refused by `Once`.
- **The row is named `memory line:`, not `memory:`.** Every designer launch text up to today holds the fact line `memory: before the draft the LEAD runs ...`. `retro.py::HEADER` is built from `NAMES`, so a name `memory` would turn that old line into a header line and change the counts of old sessions on a recount.

### 2.2 REQUIREMENTS: room by the byte

The form print stands at 9,465 bytes and must stay under 9,500 (9,432 measured on `w/t-11696QAK`, 9,465 counted by the critic after 14ed43bb8). The minimum itself therefore does NOT go into REQUIREMENTS or `form_text`. Four edits, word for word:

| now | becomes | bytes |
|---|---|---|
| ``requirements of `dispatch.py new`, before the first attempt (`not judged`: `new` does not check it):`` | ``requirements of `dispatch.py new` (`not judged`: `new` does not check it):`` | -26 |
| `(absent: a fact line, no refusal)` in the `--changes` line | `(absent: a fact line)` | -12 |
| `absent: a fact line, no refusal` in the `--docs` line | `absent: a fact line` | -12 |
| ``- a designer needs --unknowns `<property> | <how to measure>` or `none -- <why>` `` | ``- a designer needs --memory and --unknowns `<property> | <how to measure>` or `none -- <why>`; the least a brief holds: `new --help` `` | the rest |

`, --memory` in the line built from `ONCE` adds 10. Measured at the plan review: 9,477. The judge is `test_form_once_a_session_beside_a_cap_warning`. If it is red, shorten `(Co-Authored-By and the like)` to `(Co-Authored-By etc.)` (-8); still red: hand back a question, never raise the limit. The new line is ASCII and under the 200 characters its test allows.

### 2.3 Functions

- **`memory_text(a)`** (new, beside `unknowns_problems`) returns `(line, sound)`. `text` is `(getattr(a, "memory", None) or "").strip()`; `body` is `text` less an opening `MEMORY_WORD`, stripped.
  - `body` begins with `not searched` (any case, whole words): the line is `MEMORY_WORD + " " + body`; it is sound when `re.match(r"not searched:\s*\S", body, re.I)`.
  - otherwise the line is `text`; it is sound when `text` begins with `MEMORY_WORD` (exact case) and `body` is not empty.
  - Why the word is put before `not searched`: the draft carries this line, and `journal.py::memory_verdict` looks for the word at the start of a line. `forge/CLOUD.md` already asks for that form.
- **`memory_problems(a)`** (new): `[]` for another role or a sound line; else one problem, text P1 of 2.4. It holds the language table that `memory_lines` holds today, moved, not copied.
- **`form_problems`**: `"memory": getattr(a, "memory", None)` joins its `flags` dict, so a newline is refused as for the other one-line flags.
- **`header_gaps(a, bases)`** (new) returns what `check` would say of the header at the next attempt, so that a designer's call hears it all at once:

```python
    a.module_duty, task = "", "(not issued: refused)"
    h = parse(header(a, task, owns_forms(a, task, bases)[0], a.dod, None))[0]
    return [p for n in NAMES if n != "unknowns" for p in problems(n, h, a.role, bases, a.root, a.project)] + reach(h, a.root, bases)[1]
```

  `unknowns` is left out because `unknowns_problems` has already said it in better words.
- **`refused_text(a, bad, soft, bases)`** (new): `refusal_text(bad + soft) + a.flags`. For a designer with a readable project file it first adds `header_gaps(a, bases)` to the problems, and puts the lines of `BRIEF_MINIMUM` under the text.
- **`new`**: after the project keys are read, `if a.project: bad += memory_problems(a)` (the ask needs `chat_language`). The two lines that wrap a DoD in backticks (`if a.dod and not TICKS.search(a.dod)` and its body) move above `if bad or soft:`, else `header_gaps` would call a plain DoD missing. The branch prints `refused_text(...)`. Exit codes stay: 2 with a flag problem, 1 with soft ones alone. Invariant of the place: every refusal here stands before the lock, so nothing is written and no id is taken.
- **`memory_rows(a)`** (new, beside `memory_text`): `line = memory_text(a)[0]`, then `return ["memory line: " + line] if line else []`. **`header`**: after the `otherwise` row and above `docs:` (a test holds `docs:` next to `duties:`), for ANY role, `rows += memory_rows(a)`. No `if` in `header`: it stands at 19 of 20.
- **`refusal`** is deleted: only a test called it. That test (`test_dispatch_line.py::test_new_refusal_and_missing_values_name_both`) calls `dispatch.refusal_text(dispatch.form_problems(...))` with the same argument.
- **`problems`**: the role table gains `"memory line": None`, so a header without the row is never `missing:`; `check`, `header <task>` and every header already stored stay as they are.
- **`memory_lines`**: for a designer it returns text P2 and then the lines of `BRIEF_MINIMUM`; for another role `[]`.
- **`order_lines(a)`** (new, joined to `fact_lines`): text P3 when the role is `builder`, `a.edges` is not blank and `ORDER.search(a.edges)` finds nothing; else `[]`. With no edges `missing: edges` is said already.
- **`main`**: the epilog of `new` is `"\n".join(REQUIREMENTS + BRIEF_MINIMUM)`.
- **The module docstring**: `[--memory X]` in the usage line, and one line: `new` of a designer needs --memory (exit 2 without a sound one, with both forms, the search command and BRIEF_MINIMUM); the header holds it as `memory line:`.

### 2.4 The exact printed texts

P1, the refusal, one line. It opens with `missing: memory` when the flag is absent or blank, else with `--memory is neither of its two forms`. For `chat_language` ru:

```text
missing: memory -- before the draft the LEAD runs `python -B forge/tools/memory.py find --ru "<term>; <term>" --en "<term>; <term>"` and gives what it found as --memory "Память: <ru> / <en> -- <found | ничего>", or --memory "Память: not searched: <why>"; the same line stands in the brief's facts
```

For `en` and for another language, the command and the label vary exactly as in today's `memory_lines`: `--ru none` with `none / <en> -- <found | nothing>`, and the added words `(--ru takes the terms in the chat language, de)`.

P2, after a designer's issued header, before the minimum:

```text
the draft carries the text of `memory line:` above at the start of a line of its own (journal.py looks for `Память:` there at the return)
```

P3, for a builder:

```text
order of events: the edges hold none of the words first, before, after, while, until, then, order, twice, at once, never comes -- do they say what comes first, what if two come at once, what if one never comes? (a fact, nothing is refused)
```

None of the new fact lines begins with a name of `NAMES` and a colon, so `parse` and `check` of a whole launch text are not changed by them.

### 2.5 Pages

- **`forge/docs/roles.md`**, "How a task reaches a worker", a paragraph of its own after the one that ends "as in `builder: t-1ABC ...` ... with `journal.py --event dispatch`.":

> A request for a designer also needs `--memory`: the line with what a search of [the memory](memory.md) found, or `not searched: <why>`. Without it the request is refused. The refusal prints the search command and the least that the brief, the text a designer works from, should hold. For a builder, `dispatch.py` prints a reminder when the edges name no order of events; it refuses nothing for that.

- **`forge/calibration.md`**, row K20. Now: ``and the line `dispatch.py new --role designer` prints: the Lead runs the search and puts the line `Память: ...`, in the form that print gives, in the brief's facts, the draft carries that line;`` Becomes: ``and `dispatch.py new --role designer`, which refuses a call with no `--memory` and prints the search command: the Lead runs the search and puts the line `Память: ...`, in a form that refusal gives, in `--memory` and in the brief's facts, the draft carries that line;`` The page is in the rule set: if `rule_cuts.py` names a cut, the commit carries `rule-reworded: "<old gist>" -- "<new gist>"`.
- **`forge/mechanisms.json`**, the row of `forge/tools/memory.py`, field `skip`. Now: `none: nothing refuses; nobody is made to run it, the start line, the idea-goal skill and the designer's dispatch line name it.` Becomes: ``--memory "not searched: <why>": a designer's dispatch is refused without a memory line, but nothing makes anyone run the search; the start line, the idea-goal skill and that refusal name it.`` (inner quotes escaped as JSON asks). Field `pays` becomes: `the Lead and the Architect on the owner's machine; a designer's dispatch needs its result or a written reason for no search.`

### 2.6 Edges, each with its invariant

| edge | what happens | invariant |
|---|---|---|
| designer: flag absent, empty or blank | exit 2, P1 with `missing: memory`, then the minimum | no designer header without a line |
| the word with nothing after it; `not searched`, `not searched:`, the same after the word | exit 2, P1 with `neither of its two forms` | a reason or a result is always there |
| the word in another case (`память:`) or not first; any other text | refused the same way | the net at the return looks for the exact word |
| a line in the form of another chat language | sound: it begins with the word | the queries and the result are not judged |
| the unfilled label `Память: <ru> / <en> ...` | passes, as the brief rules | presence only |
| a newline in it | exit 2, `--memory holds a newline; a one-line value takes none` | a header row is one line |
| the flag twice | exit 2, `--memory given twice; it takes one value` (argparse) | no value is lost silently |
| the flag given for another role | the row is printed, nothing is judged, nothing refused: as `--unknowns` does | no builder, critic or scout is refused by this change |
| designer: `--memory`, `--otherwise` and `--edges` all missing | one refusal names all three | never refused twice for what could be told at once |
| the project file broken | its own refusal, no memory ask (the command depends on a key of that file) | a guess of the language is never printed |
| an owns held by another task, the journal busy | told at the next attempt, as today: it is judged under the lock | the lock is not taken for a refused call |
| no `memory.py`, no archive, an empty search | `not searched: <why>`, or the line with `ничего` / `nothing` | there is always a way through |
| two sessions prepare at once | unchanged: no new state is read or written | the journal lock |
| a header stored before this change | `check`, `header <task>` and the hooks read it as before | old headers stay readable |
| a Cyrillic argument | the header file is written as UTF-8 bytes, stdout is UTF-8 by `reconfigure` | the row equals the argument |

Note on the last row: the journal holds no memory text (the prepare line has role, owns, DoD, work, note). No field is added, since nobody would read it; K20 counts the files.

### 2.7 otherwise

- the two forms of the line -> any other text is refused with both forms and the command
- the headings of the minimum -> more, fewer or others pass unread
- the words of an order of events -> other words cost one printed line, never a refusal
- `chat_language` -> a language outside ru and en gets the general form that names it, as today
- the state of the project file -> broken: its own refusal, the memory ask comes at the next call

### 2.8 Tests, strongest first

In `test_dispatch_checks.py` the helper `go` gains `memory=("--memory", "not searched: a test")`, added to the arguments when the role is `designer`. The other calls that launch a designer get the pair beside `--unknowns`, on the same line: `test_role_section_follows_the_header`; `test_dispatch_go.py` (its one `args =` line); `test_dispatch_paths.py::test_duties_mech_and_signing_clause` and `::test_duties_per_role_and_cloud`.

- test: 1. `test_memory_flag`, one table (role, arguments, exit, the row or none). expected from: 2.6.
  - refused, exit 2, P1 once, every line of `BRIEF_MINIMUM` in the output, no `s1.jsonl` written: designer with no flag; `""`; the bare word; the word and `not searched:`; `not searched`; `память: a / b -- c`; `a / b -- c`
  - refused as a newline: `Память: a\nb`
  - passed, the exact row in the output: `Память: a / b -- c`; `not searched: cloud host` (row `memory line: Память: not searched: cloud host`); `Память: not searched: x`
  - builder with `anything`: exit 0, row `memory line: anything`; builder with no flag: exit 0, no row
- test: 2. `test_a_designer_hears_everything_at_once`: no `--memory`, no `--otherwise`, `--edges ""` (BASE cut, as `test_otherwise_line` does): one output holds `missing: memory`, `missing: otherwise` and `missing: edges`, exit 2. expected from: the brief, Edges.
- test: 3. `test_memory_line_in_the_chat_language` (kept, now with `memory=()`): P1 whole for ru, en, de.
- test: 4. `test_order_of_events_line`: a builder with BASE's `e` prints P3 once; `two at once`, `BEFORE the lock`: none; `reorder` alone: printed (whole words); a critic with `e`: none. expected from: F28 (c), 2.3.
- test: 5. `test_memory_line_is_for_a_designer` (changed): a sound designer's output holds P2 and every line of the minimum once, a builder's neither.
- test: 6. in `test_form_prints_the_section_or_the_reason`: the help holds `"\n".join(BRIEF_MINIMUM)`, its lines are ASCII; `form` keeps its exact text.
- test: 7. in `test_check_names_unknowns_missing_for_a_designer_only`: `memory` is not in the output (a header with no row).

Guarded already, no new row: a repeated flag (`test_unjoined_flags_once_and_one_line` walks `ONCE`), the size of the form print (`test_hooks.py`), the words of the critic's clause (`CLAUSES`).

### 2.9 DoD

`python -B -m pytest forge/tests/test_dispatch_checks.py -q` and `python -B -m pytest forge/tests/test_dispatch_go.py forge/tests/test_dispatch_paths.py forge/tests/test_hooks.py -q -k "toolchain or duties or unjoined or form or retry or header"` green; then `python -B forge/tools/ci.py --local --head HEAD` after the commit.

By hand, once, from PowerShell in a scratch root: a designer's `new` with a Cyrillic `--memory`, then `header <task>` shows the same line.

**Estimate** (not measured): 60 to 70 code lines added in `dispatch.py`, about 12 removed; 35 to 45 test lines, about 6 of them edits of existing ones; 3 prose edits. Command for the Lead: `git diff --numstat <base>..HEAD`.

## 3. Who reads what changes

The brief's search printed 249 files that name the tool. Those that read a header, its names or the changed texts:

| reader | verdict |
|---|---|
| `forge/tools/journal.py` (`parse`, `header_path`, `candidate`, `NEW`, `MEMORY_WORD`, `memory_verdict`) | unchanged: `MEMORY_WORD` keeps its name and module; the second net stays |
| `forge/hooks/budget.py` | unchanged in code: reads `role:`, `handoff:`, `task:`; prints `form_text`, whose text changes by 2.2 |
| `forge/hooks/dispatch_line.py` | unchanged: reads `ROLES` and the `task:` line |
| `forge/hooks/session_start.py` | unchanged: `section`, `PAGE`, `FORM` |
| `forge/tools/retro.py` (`HEADER` from `NAMES`) | changes for new launches only: the row counts as a header line. A designer's launch has 2 prose lines after the header where the old fact line was 1 (the indented headings are not counted); a builder's may have 1 more |
| `forge/tools/calibration.py`, `cardfacts.py`, `product_docs.py` | unchanged: they use the path helpers, not the header |
| `forge/tools/other_vendor.py` | unchanged: a search for `dispatch`, `headers`, `unknowns` in it found nothing |
| `forge/tools/dispatch_go.py` (the project's module) | unchanged: gets role, root, DoD and owns |
| `forge/COORDINATOR.md`, Dispatch form | unchanged: 10 bytes free; its list of what `new` refuses stays true but does not name this refusal, REQUIREMENTS under it does |
| `forge/CLOUD.md`, `forge/project/PAGES.md` (their `Память:` bullets) | unchanged: `not searched: cloud host` is one of the two forms |
| `.claude/skills/idea-goal/SKILL.md`, `.claude/agents/designer.md` | unchanged |
| `forge/docs/road.md`, `journal.md`, `session.md`, `memory.md`, `project.md`, `README.md` | unchanged: read or searched, no sentence becomes untrue |
| `forge/docs/roles.md`, `forge/calibration.md`, `forge/mechanisms.json` | change by 2.5 |
| tests that launch a designer | change by 2.8 |

Who else writes the word `Память:`: the Lead in the brief and the flag, the designer in the draft, the Architect in a goal document (`idea-goal`). Who else prints `memory line:`: `journal.py` at a return (`memory line: present`); it is a print, not a header, and no reader mixes the two.

## 4. Forks

1. **Which languages the order words cover.** The factory's people may write edges in the chat language; the list is English.
   - (a) recommended: English only, the same for every project; an edge in another language costs one printed line that says which words were looked for. Measured: no header stored on this machine holds a Cyrillic letter.
   - (b) a word list per `chat_language`: about 6 more code lines and a list to keep.

   Ruled by the Lead: (a). The line is a fact with the words it looked for; a list per language is kept for no measured case.

## 5. Small choices closed here

- The row is `memory line:` and not `memory:` (2.1).
- The minimum is not in `form`: that text is the hook's print and has no room. `new --help` holds it whole.
- A designer's flag refusal also names what the header check would say (`header_gaps`). The brief asks for it; it covers the older pair `--unknowns` and `--otherwise` too.
- `at once` and `never comes` join the brief's eight words: they are the words of our own question.
- The minimum is printed with every designer flag refusal, not only one about the memory line: one condition less.
- `--memory` is asked again at a repeat; no value is taken from the stored header, which is a cache of one machine.

## 6. What the brief says otherwise

- "the header file and the journal hold it unbroken": the journal holds no memory text, before or after (2.6).
- `test_start_tools.py` is named among the tests that build a designer header: a search of it for `designer` and `dispatch.main` found none; its hits on `dispatch.py` are retro fixtures. It is not in owns.
- `form` is offered as an earlier moment: it can only point to the minimum (2.2).

## 7. Reading trail

- Read: the dispatch header, the brief, the decision table (F14 to F29), `forge/TESTING.md`, `forge/docs/roles.md`; in `w/t-11723QAK` `dispatch.py` (constants, parse to check, form_problems to owns_forms, form_text, fact lines, prepared to main), `journal.py::memory_line` and `memory_verdict`, `budget.py::form_line`, `retro.py::prose_count`, `session_start.py::rules_text`, `rule_cuts.py` (docstring) with `rule-cuts.json`, `COORDINATOR.md` (Dispatch form), `CLOUD.md`, `calibration.md` rows K3 to K27, `test_dispatch_checks.py`, `test_dispatch_paths.py`, `test_dispatch_line.py` (header store), `test_token_tools.py` (BASE, run).
- In `w/t-11696QAK`: REQUIREMENTS, and the test of the form print in `test_hooks.py`.
- Searches (Grep): importers and callers of `dispatch.` over `*.py`; `Память`, `unknowns`, `dispatch.py new` over the forge's pages, tools, hooks and tests; a Cyrillic letter in `logs/journal/headers/*.txt`: 0 files, with the positive control `forge/specs/20261230-*.md`: 18 files, same pattern.
- Not measured by the designer (no shell): the ceilings, the 249 files, the line counts (`estimate`). The form print was measured at the plan review: 9,465 before, 9,477 after.
