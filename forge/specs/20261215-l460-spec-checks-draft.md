# Draft: L-460WAS -- spec-class rejects in two streams, and two prints in `dispatch.py new`

task: t-10321WAS (designer). Brief: forge/specs/20261215-l460-spec-checks-brief.md. Node: L-460WAS. Base: main after PR 110 (`retry_lines`, `retry_rule` in forge/tools/dispatch.py, read in this checkout).
Status: draft for Lead acceptance; four forks in section 5, each with a recommendation the nodes are written on.

## 0. Builder dispatch manifest (one builder, nodes N1-N4)

- role: builder; designer: forge/specs/20261215-l460-spec-checks-draft.md (once accepted)
- owns: `forge/tools/dispatch.py`, `forge/tests/test_dispatch_paths.py`, `forge/calibration.md`, `forge/mechanisms.json`
- given: this draft; the brief; forge/tools/ci.py; forge/ci-jobs.json; forge/tools/journal.py (read only)
- non-goals: L-461WAS (tool default bases), L-463WAS (dispatch lines with no role); no line added to or reworded in forge/COORDINATOR.md or CLAUDE.md; no refusal and no exit-code change in `dispatch.py new`; no edit of ci.py or journal.py (unless the Lead rules fork Q1-B or Q2-B, which widen owns)
- DoD: `python -B -m pytest forge/tests/test_dispatch_paths.py -q -k "ci_jobs or retry or spec_quotes"`; then, reported in the hand-back, `FORGE_CI_LOCAL=1 python -B forge/tools/ci.py --base main --head HEAD` (crap, suppress, lint, size, refs, words, rule-cuts are the jobs this change can red)
- test: lines stand strongest first in each node's table; write them top-down and stop when the test lines reach the node's code lines
- manifest-skip: none

## 1. Frame

### 1.1 Variety and factory questions
variety: none -- no `factory/` path is touched; dispatch.py, calibration.md and mechanisms.json are forge-only.
project differs / free agent: n/a -- not a factory node (factory/RULES.md, Universality across projects, binds factory nodes).

### 1.2 Invariants touched (each with the change check written into the DoD or a test row)
- I1 `dispatch.py new` exit codes and refusals are unchanged (module docstring `Exit:` line): every new print is a list of strings returned by a helper; a test row asserts exit 0 and a written `prepare` line on the not-read list edge (N2 row T2).
- I2 the context lines and their siblings are "facts, never a verdict" (dispatch.py::context_lines docstring, module docstring): each print below says what two texts hold, never whether the dispatch is good.
- I3 `prepared` stays at complexity 19 or below (crap_limit 20, forge/budgets.json): the only edits in `prepared` add terms to an existing list concatenation, no branch; the builder reports `prepared` from `crap_ratchet.py --list` (CRAP_CLAUSE).
- I4 retro.py books a dispatch.py refusal from any output line starting `refus` (retro.py::STORE_REFUSAL `^refus`, multiline): no new line starts with `refus`; a test row asserts it (N2 row T2).
- I5 the suppress baseline holds `forge/tools/dispatch.py::noqa::x8` and dispatch.py holds 8 `noqa` today (Grep, section 8): the new code holds no `noqa` word, in code or comment; the suppress job in the DoD's ci.py run checks it.
- I6 one road for the job list: the list is read only through `ci.load(os.path.join(root, ci.LIST_REL))` and `ci.Refuse`, as crap_ratchet.py already does (crap_ratchet.py lines read in section 8); no second JSON reader of forge/ci-jobs.json.
- I7 one road for a reject's cause and role: `journal.scan` (already read by retry_lines and `journal.py rejects`); no second parse of reject lines.
- I8 rule text has one home: the spec line quotes forge/COORDINATOR.md by section and a guard test fails when the quoted pieces leave their section (N3 row R9); no new rule text anywhere.

### 1.3 Owner and class of each check added or altered
| check | owner | class |
|---|---|---|
| N2 `ci jobs:` line (DoD text against the job list) | data (code) | xref |
| N3 spec `retry:` line (journal causes against two COORDINATOR sections) | data (code); the quoted rule is intent (the owner's rule text, unchanged) | xref |
| N3 guard test (quoted pieces stand in their section) | data (code) | xref |
| N1 row 3 split (spec rejects by role, weekly) | judgment (the Architect's calibration reading, a tier above the Lead) | judgment (P27) on a counted base |
| N4 mechanisms row answers | data (code: size_ratchet owed) | shape |

### 1.4 Direction of error (no function moves from advice to gate; written because two prints are new advice)
- N2 errs toward printing: a job run in the DoD by another spelling (no `forge/tools/` path, a `cd` then a bare name) is listed as not named; cost: one id too many in a line nobody must act on. It errs silent in these named cases: a job named by its tool path but run without `--base` (counted as named; that gap is L-461WAS's); `ci.py --list <other file>` (read as the default list); an argparse abbreviation `--onl lint` or `--o lint` (ci.py accepts it, the reader takes `lint` as a positional and reads a run of all); a misspelt id `--only Lint` (names no row: the other rows stay listed, `Lint` is not); a job's tool path inside a backticked span that does not run it. A ci.py run or a path in prose outside backticks names nothing (only spans are read), so prose errs toward printing.
- N3 errs silent on reject lines with no `cause` field (89 lines, all of 27.11-01.12.2026, estimate in section 8): their cause reads `?`, shown in the existing retry line, never counted as spec (fork Q2).
- N1 keeps an unknown role apart: never folded into builder or designer, so the tracked number can only be too low by the builder tasks inside the third count (a builder task whose reject closed a critic dispatched under its own id, e.g. t-9940JGZ; or a role-less line), which is written beside it.

### 1.5 Adversarial inputs (outside input: the DoD text, the job list, journal causes)
DoD: empty or absent; no backticks; Windows backslashes; `--only=lint`; `--only lint --only crap` (argparse keeps the last); `--only "lint"`; `ci.py check`/`ci.py matrix`; `ci.py` in prose. Job list: absent, not UTF-8, not JSON, `[]`, a `local: false` row, a `not_built` row, a built command that is all interpreter and `{token}`, 20 and 21 local rows. Causes: `None`, `7`, `"?"`, `"SPEC"`, `"tooling"` only, spec mixed with capability.

### 1.6 Seams
- L-461WAS: the printed command passes `--base main --head HEAD` explicitly, so it does not depend on any tool default; L-461WAS changes defaults and may align the one constant `dispatch.py::CI_RUN` in its own node. A job named by its tool path without `--base` counts as named here (section 1.4).
- L-463WAS: dispatch lines with no role make journal.scan print `?`; N1 counts them apart; L-463WAS shrinks that count.

## 2. Nodes

### N1 -- calibration row 3 counts spec-class rejects in two streams (file: forge/calibration.md, row `| 3 |`)

Decision (brief item 1): a sentence in row 3's weekly reading, no tool. Reasons: row 3 is `tool: none yet` and read by hand; one road exists for the role of a reject (`journal.py rejects <task>`, journal.py::scan); a new reader would be a new mechanism with its own row for a number read once a week (CLAUDE.md, One experiment before machinery).

Behaviour, two cell edits and one measurement:
1. Column "outcome protected": append, before the closing ` |`, the text
   `; builder tasks rejected because their statement was wrong (cause spec) not falling between readings (L-460WAS)`
2. Column "how it runs now": replace the closing `(tool: none yet; `journal.py rejects` not built)` with
   `; spec-class rejects (cause spec) are counted in two streams by the role `journal.py rejects <task>` prints for each reject (the role of the dispatch it closed, journal.py::scan): designer (a draft the plan critic returned, the designed draft-critic-fix cycle) and builder (a statement that was wrong); the builder count is the number L-460WAS tracks; a reject whose role prints another role, `none` or `?` is a third count written beside the two, never folded into either (`critic`: the Lead's reject after a critic dispatched under the task's own id, mostly designer-cycle rejects; `none`/`?`: L-463WAS); baseline, window 08..15.12.2026 by this count: <B> builder, <D> designer, <O> other, of <T> (tool: none yet for the weekly reading; `journal.py rejects <task>` prints one task's rejects with cause and role)`
   The old text says `journal.py rejects` is not built; journal.py holds `rejects <task>` (journal.py::show_rejects, its docstring line `journal.py [--root D] rejects <task>`): the stale clause is fixed in this round (Fix the class: same artifact).
3. `<B> <D> <O> <T>`: measured by the builder in the main checkout (read only) by this command, its output pasted into the hand-back:
   `python -B -c "import sys,collections as c;sys.path[:0]=['forge/tools'];import journal as j;e=j.load('.')[0];t={(x[1],x[2]):x[4].get('ts','')[:10] for x in e if x[4]};print(c.Counter(r[3] or 'none' for s in j.scan(e).values() for r in s['rej'] if r[2]=='spec' and '2026-12-08'<=t[r[0],r[1]]<='2026-12-15'))"`
   O is the sum of every key other than `builder` and `designer`; T the sum of all. The builder writes the measuring time (UTC) beside the four numbers: the window's last day is still being written. Reading 2's 26 of 66 was a regex reading of the first role-bearing line per task (measure/runs/20261215-calibration-2/spec_rejects_by_role.py), so it is not the baseline; the row names only the scan number.
4. The rule-cuts gate reads forge/calibration.md (forge/rule-cuts.json `files`): the replaced clause may count as a cut; when `python -B forge/tools/rule_cuts.py --base main` reports one, the commit carries the line it asks for, e.g. `rule-reworded: "journal.py rejects not built" -- "journal.py rejects <task> prints one task's rejects"`.

Edges: a task with no role on any line -> its rejects print `?` (dispatch with no role note and no prepare) or `none` (no open dispatch) -> third count (invariant: the tracked builder number is never inflated by unknowns); a reject of critic or scout role -> third count; in the window 13 of 16 such rejects are `critic` (12 designer tasks of 09.12, one builder task t-9940JGZ), the designer cycle, not role-less lines.

Test rows (checks, no pytest):
| # | check | expected |
|---|---|---|
| C1 | `python -B forge/tools/rule_cuts.py --base main` | exit 0 (with the commit line of step 4 when it asks) |
| C2 | `python -B forge/tools/refs.py check` | exit 0 (L-460WAS, L-463WAS resolve) |
| C3 | Grep `^\| 3 \|.*L-460WAS.*L-463WAS` in forge/calibration.md | 1 line |
| C4 | Grep `^\| 3 \|.*rejects` not built` in forge/calibration.md | 0 hits; positive control, same shape: Grep `^\| 3 \|.*tool: none yet` -> 1 hit |

### N2 -- `dispatch.py new`: the local CI jobs a DoD does not name (file: forge/tools/dispatch.py)

New module constants (place them beside `EVIDENCE`/`RETRY_MAX`):
```
CI_RUN = "FORGE_CI_LOCAL=1 python -B forge/tools/ci.py --base main --head HEAD"  # L-460WAS; --head fills {range} (ci.py::fill)
CI_LINE = ("ci jobs: %d of %d built local jobs of forge/ci-jobs.json are not named in the DoD: %s -- CI runs every job on every "
           "change (ci.py has no path filter); all of them against main: `%s` (a fact, nothing is refused)")
CI_TAKES = ("--base", "--head", "--base-fallback", "--only", "--list", "--github-output")  # ci.py options that take a value
```
and in `SHOWN` add `"jobs": 20`.

New functions (each a helper; none in `prepared`):
- `dispatch.py::job_key(command)` -> str: the command's words with leading `python`, `python3`, `-B` dropped, then the words up to (not including) the first word holding `{`, joined by one space. `python -B forge/tools/worklist.py check --base {base}` -> `forge/tools/worklist.py check --base`; `go -C factory run ./cmd/factory pages_check` -> unchanged; `python -B {x}` -> `""`.
- `dispatch.py::ci_named(spans)` -> `(every, ids)`: the shell split is the repo's one shell reader, `foreign_write().events(span)` (as dispatch.py::env_prefix uses it; quotes honoured). For each `("seg", words, _)` event: drop leading words matching `ENVWORD` (VAR=value) and the interpreter words `python`, `python3`, `-B`; the segment is a ci.py run when its first remaining word ends with `ci.py` (`/ci.py` or equal); `args` = the words after it. `foreign_write().positional(args, takes=CI_TAKES)` with `CI_TAKES = ("--base", "--head", "--base-fallback", "--only", "--list", "--github-output")`: a first positional `matrix` or `check` -> the run names nothing (those subcommands run no job); else the LAST value of `--only` (a 3-line loop over `args`, both `--only X` and `--only=X`; `long_opt` returns the first, so it is not used) names that id; no `--only` -> `every = True`.
- `dispatch.py::ci_lines(root, dod, owns)` -> list of 0 or 1 lines:
  1. `owns` empty -> `[]`.
  2. `import ci` inside the function (late, as `size_ratchet` in `mechanism_paths`; a module-level import after `sys.path.insert` would need a `noqa`, I5). Then `ci.load(os.path.join(root, ci.LIST_REL))`; `except ci.Refuse as exc` -> `["ci jobs not printed: %s" % exc]`. No broad `except`, no `noqa`.
  3. `rows` = loaded rows with `state == "built"` and `r.get("local", True) is not False`.
  4. `spans` = the backticked spans of `(dod or "")` (dispatch.py::TICKS, as `wide` reads them), each with `\` replaced by `/`; `flat` = the spans joined by one space, whitespace collapsed (`" ".join(text.split())`). Prose outside backticks is not read (a path named in prose names no job). `prepared` wraps a DoD with no backticks, so a non-empty DoD always has a span; an absent DoD (`--dod` not given: `a.dod` is None) gives no span.
  5. `every, ids = ci_named(spans)`; `left` = `[]` if `every`, else the ids of `rows`, in file order, that are not in `ids` and whose `job_key` is non-empty and not a substring of `flat` (an empty key never names a job).
  6. `left` empty -> `[]`; else `[CI_LINE % (len(left), len(rows), ", ".join(capped(left, "jobs", False, "and %d more")), CI_RUN)]`.
- Call site, `dispatch.py::prepared`: the line `for line in list(ctx) + retry_lines(a.root, loaded[0], task):` becomes `for line in list(ctx) + retry_lines(a.root, loaded[0], task) + ci_lines(a.root, dod, a.owns):` -- no new branch (I3). `dod` is the already wrapped DoD of `prepared`.
- Module docstring: after the line starting "`new` of a task with earlier non-tooling rejects", add: "`new` with owns prints one `ci jobs:` line naming the built local jobs of forge/ci-jobs.json its DoD does not name, with the one ci.py command that runs them against main (a fact, no refusal)."

Exact line, list = lint, worklist, pages local and built:
`ci jobs: 3 of 3 built local jobs of forge/ci-jobs.json are not named in the DoD: lint, worklist, pages -- CI runs every job on every change (ci.py has no path filter); all of them against main: `FORGE_CI_LOCAL=1 python -B forge/tools/ci.py --base main --head HEAD` (a fact, nothing is refused)`

Why a fact and not a verdict: it is the set difference between two texts, the rows of forge/ci-jobs.json and the DoD string, plus the code fact that ci.py::run_all runs every built row with no path filter; it does not say the DoD is insufficient, and nothing is refused.

Edges decided (each with its invariant):
- DoD with no backticked command: `prepared` wraps it into one span; that span is read -> I1 (no new refusal).
- absent DoD (`--dod` not given, `a.dod` None): `(dod or "")` gives no span, every local job is listed beside the existing `missing: DoD` line; no crash (T15).
- empty/absent DoD -> every local job is listed (errs toward printing).
- job named by its tool path (`python -B forge/tools/lint_ratchet.py`) -> named; base not judged here (seam L-461WAS).
- `ci.py --only <id>` -> that id named; `--only=a --only b` -> only `b`; `ci.py` with no `--only` -> all named, no line; `ci.py check|matrix` -> none named.
- `not_built` row (w1) and `local: false` rows (tests, go-*, factory-build, vulture) -> never listed and not in M (ci.py does not run them locally).
- role: the condition is owns, any role (one road: owns is the area a commit writes and CI judges commits; by the Dispatch form only a builder carries owns). No owns -> no line.
- list absent, not UTF-8 or malformed -> one `ci jobs not printed: <ci.Refuse text>` line, exit unchanged (I1); never silent (a false "all named" is impossible).
- forge/tools/ci.py itself missing -> the ImportError propagates as for `import journal` (a broken tree, not a list edge); no broad `except` (I5).
- `[]` list or every job named -> no line.
- cap: at most 20 ids (`SHOWN["jobs"]`), then `and <n> more`; the counts `N of M` are always whole. The list holds 14 local built jobs today.

Test rows (forge/tests/test_dispatch_paths.py: T1-T9, T11-T15 in one parametrized `test_ci_jobs_line`, T10 in `test_ci_jobs_no_owns`, so the DoD's `-k ci_jobs` selects them; in-process `dispatch.main(["--root", str(root)] + BASE-with-changes)` with capsys, as `retry_run`). Fixture `JOBS` written to `<tmp>/forge/ci-jobs.json`: `tests` (built, local false, `python -B -m pytest forge/tests -q`), `lint` (`python -B forge/tools/lint_ratchet.py`), `worklist` (`python -B forge/tools/worklist.py check --base {base}`), `pages` (`go -C factory run ./cmd/factory pages_check`), `w1` (not_built, `python -B factory/tools/rows.py walk`); every row has `card` `C`. Owns `x/a.py` (put empty).
| # | input | expected |
|---|---|---|
| T1 | builder, DoD `` `python -B -m pytest forge/tests/test_x.py -k a` `` | the exact line above appears once; exit 0 |
| T2 | builder, no `forge/ci-jobs.json` | a line starting `ci jobs not printed: `; exit 0; `"event": "prepare"` written; no output line starts with `refus` |
| T3 | DoD `` `python -B forge/tools/ci.py --only lint --base main` `` | `2 of 3` and `: worklist, pages --` |
| T4 | DoD `` `python -B forge/tools/ci.py --only=lint --only worklist` `` | `: lint, pages --` |
| T5 | DoD `` `FORGE_CI_LOCAL=1 python -B forge/tools/ci.py --base main --head HEAD` `` | no line starting `ci jobs` |
| T6 | DoD `` `python -B forge/tools/ci.py check --base main` `` | `3 of 3` |
| T7 | DoD `` `python -B forge\tools\lint_ratchet.py`; `python -B forge/tools/worklist.py check --base main` `` | `1 of 3` and `: pages --` |
| T8 | DoD `` `python -B forge/tools/worklist.py list` `` | `3 of 3` (a different subcommand names no job) |
| T9 | critic with owns `x/a.py`, DoD as T1 | the T1 line (owns, not role, decides) |
| T10 | `dispatch.ci_lines(root, "x", [])` | `[]` |
| T11 | 20 local jobs `j0..j19`, DoD names none | `j19 --`, no `more` |
| T12 | 21 local jobs `j0..j20` | `21 of 21`, `j19, and 1 more --`, no `j20` |
| T13 | list `{bad` | `ci jobs not printed: ` and `not valid JSON` |
| T14 | one built row `python -B {x}` | its id listed |
| T15 | builder, no `--dod` at all | `missing: DoD` and `3 of 3` in the output; exit 1; no `"event": "prepare"` line written (I1 on the absent-DoD edge, F1 of t-10322WAS) |
| T16 | DoD `` `python -B "forge/tools/ci.py" --only lint` `` (a quoted path) | `2 of 3` and `: worklist, pages --` |
When the budget binds, T13 is cut first (same `except ci.Refuse` branch as T2).
(The backslash in T7 is written with Edit or Write, never a heredoc: CLAUDE.md Worker duties.)

### N3 -- `dispatch.py new`: the rule on an amended statement after a spec reject (file: forge/tools/dispatch.py)

New constants beside `RETRY_MAX`:
```
SPEC_LINE = 'retry: %d of cause spec -- forge/COORDINATOR.md, %s: "%s"'
SPEC_RULES = (("Delegation and roles", ("A spec that changes the meaning of a field, condition or gate has",
                                        "its text read by a critic as a plan (a spec edit between attempts is a spec like any other)")),
              ("Escalation and delegation", ("After two rejects with `failure_class: spec` in the reject note on one task the spec was "
                                             "wrong, not the work: the card goes back to the designer for a re-spec under its own task id",
                                             "not to another fix round")))  # quoted, never restated: N3 row R9 guards the pieces
```
New function `dispatch.py::spec_line(causes)` -> list of 0 or 1 lines: `n = sum(1 for c in causes if c == "spec")`; `n == 0` -> `[]`; else `section, pieces = SPEC_RULES[0 if n == 1 else 1]` and `[SPEC_LINE % (n, section, " ... ".join(pieces))]`.
`dispatch.py::retry_lines` body: its return becomes `[<the existing retry: line>] + retry_rule(root) + spec_line(causes)` (after the rule block: the existing line says "read the rule below", which is the evidence page's rule, so the COORDINATOR quote must not stand directly under it); signature unchanged; the existing `causes` list already drops tooling.
Module docstring: extend the sentence starting "`new` of a task with earlier non-tooling rejects" with ", and after a reject of cause spec one `retry:` line quoting forge/COORDINATOR.md by section".

Exact lines:
- n = 1: `retry: 1 of cause spec -- forge/COORDINATOR.md, Delegation and roles: "A spec that changes the meaning of a field, condition or gate has ... its text read by a critic as a plan (a spec edit between attempts is a spec like any other)"`
- n >= 2 (here 2): `retry: 2 of cause spec -- forge/COORDINATOR.md, Escalation and delegation: "After two rejects with `failure_class: spec` in the reject note on one task the spec was wrong, not the work: the card goes back to the designer for a re-spec under its own task id ... not to another fix round"`

Why a fact and not a verdict: the count is read from the journal's cause fields; the rest is the rule's own words with their section; the line does not say whether the Lead amended the statement, whether the amendment changes a meaning, or what to do next.

Edges decided:
- all rejects tooling -> `retry_lines` returns `[]` before `spec_line` (tooling is no attempt, t-10313WAS) -> no line.
- spec mixed with capability -> n counts spec only; the existing line still lists every cause.
- cause `None`, `7`, `"?"`, `"SPEC"` -> not spec (exact match, as the tooling filter); shown in the existing line (fork Q2 for `?`).
- every role: the line prints whatever role is re-prepared (one road, as the existing retry line). A designer task's draft rejects are the designed cycle; the quote's own words name the card, and the reader judges (fork Q3 holds the builder-only option).
- the quoted pieces leave their section -> R9 fails in CI, never a stale quote printed silently.
- a refused `new` shows no retry line: unchanged (a freshly issued id has no rejects).

Test rows (`want` is substrings, `unwanted` must be absent). R3-R7 are NOT new rows: their inputs already stand in the existing table of `test_retry_lines_on_reprepare` (rows (spec, capability), (tooling, tooling), (capability), (tooling, spec), (None, 7)); the builder adds the R-column strings to those five rows. New rows only for R1, R2, R8, in the same table; R10 is an index assert added to R2's row; R9 is its own function `test_spec_quotes_stand_in_coordinator`. The DoD's `-k retry or spec_quotes` selects all of them:
| # | causes | want | unwanted |
|---|---|---|---|
| R1 | spec, spec | `retry: 2 of cause spec -- forge/COORDINATOR.md, Escalation and delegation: "After two rejects` | `Delegation and roles:` |
| R2 | spec | `retry: 1 of cause spec -- forge/COORDINATOR.md, Delegation and roles: "A spec that changes` | `Escalation and delegation` |
| R3 | spec, capability | `retry: 2 earlier`, `retry: 1 of cause spec` | `retry: 2 of cause spec` |
| R4 | capability, capability | `retry: 2 earlier` | `of cause spec` |
| R5 | tooling, tooling | -- | `retry:` |
| R6 | tooling, spec | `retry: 1 earlier`, `retry: 1 of cause spec` | -- |
| R7 | None, "?" | `retry: 2 earlier` | `of cause spec` |
| R8 | spec x3 | `retry: 3 of cause spec`, `Escalation and delegation` | -- |
| R9 | `test_spec_quotes_stand_in_coordinator`: for each `(section, pieces)` of `dispatch.SPEC_RULES`, the text of `os.path.join(dispatch.ROOT, "forge/COORDINATOR.md")` between the line `## <section>` and the next line starting `## ` holds every piece | all hold |
| R10 | spec (R2) | the spec line's index is after the last line starting `  ` (the rule block) | -- |

### N4 -- forge/mechanisms.json, row `"id": "forge/tools/dispatch.py"`

- `protects`: replace the final `(t-10313WAS).` with `(t-10313WAS); a dispatch with owns prints the local CI jobs its DoD does not name, and a re-prepare after a reject of cause spec prints the forge/COORDINATOR.md rule on the amended statement, facts and never a refusal (L-460WAS).`
- `detector`: replace the final `the retry lines: calibration check K17.` with `the retry lines: calibration check K17; the L-460WAS prints: calibration check 3, its count of builder spec-class rejects (a CI job a DoD missed shows more often as a red run than as a reject, which that count does not see).`
- `cost`: replace `417 nonblank lines of code` with the count measured after N2 and N3 by `python -B -c "print(sum(1 for l in open('forge/tools/dispatch.py', encoding='utf-8') if l.strip()))"`, and append `; one read of forge/ci-jobs.json per new with owns` before the closing ` (commits ...)`.
- Every other field and row byte-identical.

Test rows:
| # | check | expected |
|---|---|---|
| M1 | `python -B -c "import json;r=[x for x in json.load(open('forge/mechanisms.json',encoding='utf-8'))['rows'] if x['id']=='forge/tools/dispatch.py'][0];print('L-460WAS' in r['protects'],'check 3' in r['detector'])"` | `True True` |
| M2 | `FORGE_CI_LOCAL=1 python -B forge/tools/size_ratchet.py --base main` | no `no complete row` line; exit 0 |

## 3. The brief's edges, each decided

| edge | decision | invariant |
|---|---|---|
| DoD with no backticked command | wrapped by prepared into one span, read | I1 |
| DoD absent (`--dod` not given) | no span: every local job listed beside `missing: DoD`, exit 1 unchanged | I1 (T15) |
| job named by tool path, not `ci.py --only` | named; base not judged (L-461WAS) | errs silent only there, named in 1.4 |
| not_built row | never listed, not counted | ci.py runs built rows only |
| role other than builder | owns decides, any role | one road (designer.md, One road) |
| no owns | no line | nothing written, nothing judged |
| rejects all tooling | no retry line, no spec line | tooling is no attempt (t-10313WAS) |
| spec mixed with capability | spec counted alone | the existing line lists every cause |
| reject with no `cause` field | `?`, not spec (fork Q2) | I7 one cause reader |
| cap on printed ids | 20, then `and <n> more`; counts whole | SHOWN caps, one `capped` |
| calibration task with no role on any line | third count, never folded | the tracked number is never inflated |

## 4. Readers of every touched file

Lead's list (brief, Facts): dispatch.py 58, test_dispatch_paths.py 2, calibration.md 16, mechanisms.json 7. My Grep over READER_ROOTS less RECORDS, also less forge/archive/ (files, case-insensitive) gives other numbers (section 8); the brief's command is not reconciled (it counted outside READER_ROOTS or lines; estimate, the Lead's shell can run `python -B forge/tools/dispatch.py context --all --owns <four files>`).

forge/tools/dispatch.py, pattern `dispatch\.py`, 18 live files:
- forge/tests/test_dispatch_paths.py -- changes in N2, N3.
- forge/mechanisms.json -- changes in N4.
- forge/calibration.md (K17 names `dispatch.py new`) -- unchanged: K17 counts opens of the evidence page; the new lines name forge/COORDINATOR.md, not that page.
- forge/tools/retro.py (imports dispatch for EVIDENCE and foreign_write; books `^refus` lines of dispatch.py output) -- unchanged; I4 holds by T2.
- forge/tools/journal.py (late `import dispatch` for related/entry; names dispatch.py in vet_launch) -- unchanged.
- forge/tests/test_token_tools.py (imports DUTIES, BASE) -- unchanged.
- forge/tests/test_start_tools.py (retro rows quoting dispatch.py commands) -- unchanged.
- forge/tests/test_dispatch_line.py, forge/hooks/dispatch_line.py (the hook's door text) -- unchanged.
- forge/tests/test_hooks.py, forge/hooks/budget.py (name the tool in text) -- unchanged.
- forge/tools/size_ratchet.py (MECH list) -- unchanged.
- forge/baselines/suppress.json (`dispatch.py::noqa::x8`) -- unchanged by I5.
- CLAUDE.md, forge/COORDINATOR.md, .claude/agents/builder.md, .claude/agents/designer.md -- unchanged (non-goal; they name the tool, not the new lines).
- forge/tools/dispatch.py itself -- N2, N3.

forge/tests/test_dispatch_paths.py, pattern `test_dispatch_paths`, 2 files: forge/baselines/suppress.json (`::noqa` x1) -- unchanged: new tests add no `noqa`; forge/owner-words.yaml -- a record, unchanged.

forge/calibration.md, pattern `calibration\.md`, 11 files: .claude/skills/boot-diet, session-handoff, session-retro SKILL.md; forge/COORDINATOR.md; forge/mechanisms.json (31 citations of checks; after N4 it cites check 3 -- changes in N4); forge/rule-cuts.json (the file is in the rule set -- N1 step 4); forge/tests/test_carry.py, forge/tests/test_rule_cuts.py; forge/worklist-rows.yaml; forge/owner-words.yaml, forge/worklist.yaml (records) -- all unchanged: none reads row 3's text by content.

forge/mechanisms.json, pattern `mechanisms\.json`, 7 files: .claude/agents/builder.md, factory/RULES.md, forge/COORDINATOR.md (rule text) -- unchanged; forge/tools/size_ratchet.py (owed: completeness of the six answers) -- unchanged, M2 checks it; forge/tests/test_budgets.py (fixtures) -- unchanged; forge/worklist.yaml (record) -- unchanged.

Read-only dependency added: forge/COORDINATOR.md gains a code reader (dispatch.py::SPEC_RULES quotes two bullets of Escalation and delegation and Delegation and roles; R9 guards them): a later rewording or cut of those bullets reds forge/tests until SPEC_RULES changes in the same commit. forge/tools/ci.py gains a reader (dispatch.py reads `load`, `LIST_REL`, `Refuse`; crap_ratchet.py reads the same three) -- a rename there reds T1/T2.

Blind spots (critic.md, plan gate):
- transitive readers: retro.py reads `new` output through transcripts (`^refus`, `Exit code 2`) -- I1, I4; the Lead and the worker read the output -- two new line forms, prefixes `ci jobs` and `retry:`.
- built path or name: `ci.LIST_REL` builds `forge/ci-jobs.json`; Grep `ci-jobs` over READER_ROOTS less RECORDS is not needed for a read-only use; the file is unchanged.
- pinned value changed: `SHOWN` gains `jobs` (reader: `capped` only, Grep `SHOWN\[` -> dispatch.py only); `retry_lines` signature unchanged; `prepared` complexity pinned at 19 by crap_limit 20 -- I3.
- short stem: module name `ci`; Grep `^\s*import ci\b` over forge/ and measure/ finds forge/tools/crap_ratchet.py and forge/tests/test_ratchets.py (positive control: both are real importers); dispatch.py inserts its own folder at sys.path[0], so `import ci` is forge/tools/ci.py.
- prose out of scope: forge/specs, forge/archive drafts and reviews name dispatch.py output -- records, unchanged.
- stale base: `base <sha8> is origin/main` -- environment check is outside this role's tools -- a tier with Bash is needed.

## 5. Forks (questions, each with a recommendation; the nodes are written on the recommendation)

- Q1 (N2) The printed command form. A (recommended): `FORGE_CI_LOCAL=1 python -B forge/tools/ci.py --base main --head HEAD`, the form CRAP_CLAUSE and pre-push already use; it runs in the Bash tool on every host; if the Lead copies it into a DoD, `envs` (L-101) warns at the next `new` that cmd.exe fails on it, and the DoD witness (`journal.dod_command`, first span) would fail on Windows. B: a `--local` flag on ci.py::main feeding `skipped_here` (one predicate, flag or env), so the printed command has no prefix and is DoD-safe on Windows; cost: owns widen to forge/tools/ci.py and its test (about 6 code lines, 2 rows), and the sibling CRAP_CLAUSE (`FORGE_CI_LOCAL=1 ... crap_ratchet.py --list`) then joins the same class and needs the same flag on crap_ratchet.py to be fixed in the round.
- Q2 (N3) A reject line with no `cause` field (pre-01.12.2026 lines carry `failure_class:` in the note only). A (recommended): read the cause only through journal.scan (I7); such a cause shows as `?` in the existing line and is not counted as spec; 89 such lines exist, all from 27.11-01.12.2026 (estimate, section 8), so a re-prepare of such a task is rare. B: journal.scan falls back to the note's `failure_class: <one of CAUSES>` when the field is absent -- one road for every reader (retry_lines, `journal.py rejects`, B18); cost: owns widen to forge/tools/journal.py and its test, and `journal.py rejects` prints a class instead of `?` for old lines.
- Q3 (N3) Role scope of the spec line. A (recommended, one road): every role, as the existing retry line. B: builder re-prepares only (designer drafts returned by the critic are the designed cycle, 40 of 66); cost: a role branch the One road section asks to justify by the owner's word or a data row; the designer stream would get no quote of the Escalation rule.
- Q4 (dropped item, brief) The 7 owns-too-narrow builder rejects happened with `readers:` already printed. No node proposed; recommendation: at reading 3, read those 7 reject notes against their dispatch's `readers:` lines to see whether the reader was printed and missed or never printed (one experiment before machinery); a print follows only from that result.

## 6. Small choices closed (no design weight)
- `--head HEAD` in CI_RUN: without it ci.py::fill leaves `{range}` empty and the secrets job prints `not judged here`.
- `--base main`, not `origin/main`: the worktree branch is cut from local main; L-461WAS may align the one constant.
- the id cap 20 lives in `SHOWN` and goes through `capped` (one capping road with the context lines).
- the quotes are constants guarded by R9 instead of a live read of COORDINATOR.md: the sentences are 300-700 characters, a live read would print whole bullets.
- `local` read as `r.get("local", True) is not False` beside ci.py: ci.py has no "runs locally" predicate apart from `skipped_here`, which mixes in the env.
- the spec line prefix is `retry:` so it groups with the existing retry line.
- the DoD shell split reuses `foreign_write().events` and `positional` (F9 of t-10322WAS): a third regex reader of DoD commands is not added; `wide` stays a regex over spans, as before.
- the local predicate `r.get("local", True) is not False` restates the first term of ci.py::skipped_here; one predicate for both readers goes with the ci.py flag of L-461WAS (seam, F10 of t-10322WAS).

## 7. Contradictions and analogs (reported, not widened)
- Brief item 3 says the amended statement "is read by a critic as a plan"; forge/COORDINATOR.md (Delegation and roles) scopes that to a spec that changes a meaning of a field, condition or gate. The line quotes the scope and does not widen it.
- forge/COORDINATOR.md (Escalation and delegation) names `failure_class: spec` in the reject note as the marker; since 01.12.2026 the carrier is the `cause` field (journal.py refuses a reject without `--cause`). The line counts the field and quotes the rule verbatim; a rule edit is a non-goal (rule budgets) -- analog for the Lead.
- calibration row 3 said `journal.py rejects` is not built; it is: fixed in N1.
- Analog of Q1: CRAP_CLAUSE prints an env-prefixed command (same class as the cmd.exe case of L-101).
- The brief's live reader counts (dispatch.py 58 ...) do not match my file counts under READER_ROOTS less RECORDS (18 ...); different scopes, not reconciled.

## 8. Facts added by the designer (Grep or Read; no shell) and reading trail

| fact | carrier / command | result |
|---|---|---|
| dispatch.py holds 8 `noqa` | Grep `noqa` forge/tools/dispatch.py | 8 lines (41, 42 E402; 6 BLE001) |
| suppress baseline for dispatch.py | Read forge/baselines/suppress.json | `forge/tools/dispatch.py::noqa::x8` |
| suppress counts the word `noqa` | Read forge/tools/suppress_ratchet.py | `PYTHON_MARKERS {"noqa": r"\bnoqa\b", ...}` |
| retro books `^refus` lines | Grep forge/tools/retro.py | `STORE_REFUSAL = re.compile(r"^refus", re.M | re.I)` |
| crap_ratchet reads the list through ci | Grep `ci\.` forge/tools/crap_ratchet.py | `ci.load(os.path.join(root, ci.LIST_REL))`, `except ci.Refuse` |
| ci.py runs every built row, no path filter | Read forge/tools/ci.py::run_all | loop over all rows, `state != "built"` and `--only` the only skips |
| `{range}` needs `--head` | Read ci.py::fill | `rng = (...) if head else None`; token with no value -> exit 3 |
| reject lines in logs/journal/*.jsonl | Grep count `"event": "reject"` | 395 in 10 files |
| of them with a `cause` field | Grep count `"event": "reject".*"cause": ` | 306 in 9 files -> 89 without |
| cause-less lines are old | Grep content, files 0e4776ae (to 01.12 14:09 t-9141, then `cause` from 14:26) and 90d4afc4 (27.11) | estimate, not verified line by line: interleaving inside 0e4776ae not excluded |
| spec rejects by cause field | Grep count `"cause": "spec"` with reject | 87 |
| row 3 text stale | Read forge/calibration.md row 3; journal.py docstring and show_rejects | `journal.py rejects` not built vs `journal.py [--root D] rejects <task>` |
| quoted pieces verbatim | Read forge/COORDINATOR.md, sections Escalation and delegation, Delegation and roles | both pieces of each pair found in their section |
| calibration.md is a rule-cuts file | Read forge/rule-cuts.json | `files` holds `forge/calibration.md` |
| scan's per-reject role | Read journal.py::scan | `(file, n, cause or "?", role of the closed dispatch or None)` |
| readers | Grep `dispatch\.py` / `calibration\.md` / `mechanisms\.json` / `test_dispatch_paths`, -i, globs forge/ (less specs, archive), factory/, .claude/, measure/tools/, .github/, CLAUDE.md, AGENTS.md | 18 / 11 / 7 / 2 live files |
| no hook reads calibration.md by a built path | Grep `"calibration` in forge/tools, forge/hooks, measure/tools | session_start.py reads the journal only (positive control: the same Grep finds session_start.py lines) |

Trail: brief; spec_rejects_by_role.out and .py; dispatch.py (header, prepared, retry_lines, context_lines, wide, envs, capped); ci.py whole; ci-jobs.json; journal.py scan, builder_rejects, dod_command, show_rejects; calibration.md; mechanisms.json; COORDINATOR.md sections Escalation and delegation, Delegation and roles, Dispatch form; test_dispatch_paths.py (retry rows, wide, context, new rows); test_token_tools.py BASE, seeded, run; suppress_ratchet.py head; suppress.json; rule_cuts.py head; rule-cuts.json; budgets.json; worklist.yaml L-460WAS..L-463WAS; ci.yml list and matrix jobs; critic.md readers lines; designer.md; siblings.md (axis 1 one road).

## 9. Lead rulings on the forks (15.12.2026, decided by the Lead, technical)

- Q1: A. The printed command keeps the env prefix, the form CRAP_CLAUSE prints (pre-push sets the same variable in the child env, not as a prefix); the print is advice, not a DoD line, and `envs` (L-101) already warns when a DoD carries the prefix. The flag on ci.py (B) and its sibling on crap_ratchet.py belong with L-461WAS (tool defaults of the local gates), named there as the seam.
- Q2: A. One cause reader (journal.scan); old cause-less lines read `?`.
- Q3: A. Every role, as the existing retry line; the quoted words carry their own scope.
- Q4: as recommended: no node now; reading 3 reads the 7 owns-too-narrow rejects against their dispatch's `readers:` lines (an item for the calibration-3 brief, written in L-460WAS's note).

## 10. Round r1 (15.12.2026): the plan review t-10322WAS applied by the Lead

Blocking F1 (absent DoD) fixed in N2 steps 4-5, T15, edges; F2 (third count mostly `critic` rejects) in 1.4 and N1 step 2; F3 seam written on L-461WAS; F4 rows folded into the existing table; F5 silent cases named in 1.4; F6 spec line after the rule block; F7 COORDINATOR.md reader named; F8 test function names bound to the DoD -k; F9 the shell split reuses foreign_write events and positional (CI_SEG and CI_ONLY dropped), row T16; F10 named as the L-461WAS seam. Fix diff: `git diff b2d29174 -- forge/specs/20261215-l460-spec-checks-draft.md`.
