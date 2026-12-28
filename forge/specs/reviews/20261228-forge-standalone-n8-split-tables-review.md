# Plan review of N8, the split tables (L-705ZSB, t-11285ZSB)

critic, on 5c9a9f1d7. "Spec" and "rows" are the two drafts. `B` = the N6 branch plus stand-ins; `S`, `N` as in the spec, built in the scratch clone `t-11285ZSB-1/r`.

verdict: fit_with_fixes -- the scripts and the code work as written; no finding blocks, seven texts change before the build

Stand-ins under every reader's output: N2 = `rB`, N3 = "H", N5 = my own two edits (`snapshot.carrier_rows`, `ci.load` to `ci.jobs`). N4 and N7: none.

## Findings (none blocks)

**1. T3 does not guard what it names (spec 1, 6).** "Covered by `project_files`" also holds for places and says nothing of `ci:` rows. Of today's general rows T3 would accept 32 in the twin, `ci:size` and `forge/worklist.yaml` among them: the case spec 2.2 warns of (a new project is red). F3 keeps T3 as a standing guard, so it must hold. Built: green on the real twin, red with either row added. Replace the T3 line by:

> test: T3 `test_home.py::test_each_half_holds_its_own_rows`: in the real twin of `mechanisms.json` every id without a colon is covered by `project_files` and is none of `forge/worklist.yaml`, `forge/worklist-rows.yaml`, `forge/owner-words.yaml`, `forge/remote.json`, `forge/project/*.json` (their rows ship); its `ci:` ids are exactly the ids of the real twin of `ci-jobs.json`; the joined carriers hold a row that starts with `measure/runs`.

**2. False claim on `ties` (spec 4, last sentence).** 36 twin rows hold no name, so `ties` stays green when one goes back to a general half: `go_cyclomatic`, `go_cognitive`, `go_coverage`, `W-188`, `ci-jobs` `carry`, `universality`, `install-smoke`, `install-smoke-windows`, `ties`, 7 mechanism rows, 18 `allow` rows, 2 aliases. Replace by:

> After that a project's row that holds one of the names is red in `ties` when a later branch puts it into a general half. A row that holds none (36 today, the three Go limits and `W-188` among them) has no detector there; the critic of that branch reads its side by rule 2.1.

**3. Citations of the moved CI rows become false (rows D).** 46 places in the twin of `mechanisms.json` say `forge/ci-jobs.json` (25 as `::<id>`, 15 "Row in", 6 in prose). Each names a job that moved. Add to script D, before `left = 0`:

```python
TWIN = "forge/project/mechanisms.json"
with open(TWIN, encoding="utf-8") as handle:
    text = handle.read()
with open(TWIN, "w", encoding="utf-8", newline="\n") as handle:
    handle.write(text.replace("forge/ci-jobs.json", "forge/project/ci-jobs.json"))  # every job a row here names has moved
```

Rows D, after "keep their words", add: "but for the path of the job list, which becomes the twin's". Spec 1, "with their words untouched": add "but for the path of the job list". Spec 5, second row: "the rows of the rows file, D, E, F, and nothing else" stays true.

**4. Three more line counts are false (rows D).** After the split `carriers.json` has 7 lines, not 8; `budgets.json` 15, not 17; `rule-cuts.json` 10, not 9 (the last two are false today). Add to `WORDS`:

```python
    ("forge/carriers.json", "cost", "8 lines of data; read once", "one line of data per row; read once"),
    ("forge/budgets.json", "cost", "17 nonblank lines of data", "one line of data per ceiling"),
    ("forge/rule-cuts.json", "cost", "9 lines of data; read by rule_cuts", "a few lines of data; read by rule_cuts"),
```

"Three more rows state a count that the split makes false" becomes "Five more rows state a count that a split table makes false".

**5. A refusal sends to the wrong half (spec 3, `zeroed_budgets`).** With the twin absent the tool says `forge/budgets.json: rows.go_cyclomatic.ceiling must be an integer`; a reader would add the row to the general half, where nothing objects (finding 2). Add to that bullet:

> its text becomes `"%s or its twin in forge/project: rows.%s.ceiling must be an integer" % (BUDGETS, key)`.

`test_crap4go`, row `budget`, looks for `rows.crap_limit.ceiling` and stays green.

**6. Expected counts and allowed differences are incomplete.**
- Rows A: on today's tables script A prints 15/22 for `ci-jobs.json`, since `tests` still names `measure/tests`. With N2's token it prints 16/21; N6's row makes `mechanisms.json` 81/81. "Expected on the tables of today" becomes "Expected on the tables of today with N2's token `{tests}` in the row `tests` (without it that row and its `ci:tests` read as the project's)".
- Spec 5, `size_ratchet.py`, allowed difference, add: "`forge_code` and the figure line move by the size of the diff". Measured: 24602 to 24598.
- Spec 5 and 9 omit `words.py check`, which reads all of `forge/`. Add to the table of section 5: "| `words.py` | `check` | 17 citations fewer (`D-162ZSB` of the ties rows that leave); fewer records in the line on general files; `scope mismatch` lines name the twin |". Measured: 2831 to 2814, exit 0 both.
- Rows D, list of `not there`: drop `dispatch.py` (N5) and `words.py` (N6). N5's draft leaves `mechanisms.json` unchanged, and on the N6 branch all 29 pairs were found.
- Spec 6 and F3: T1 to T4 as built are about 50 lines, not 38, against about 16 nonblank code lines; "about 24 lines over" becomes "about 35 lines over".

**7. `rules_worker` has 46 bytes left for the page it now counts (rows F).** The row stands at 49,954 of 50,000. A `ROLES.md` of 59 bytes gave `value 50013 > ceiling 50000`, exit 1. N7's starter of that page is longer than 46 bytes, so a new project would be red in `size` at its first run unless N10 frees room. N8 itself is green. Append to the row `COORDINATOR.md` ... `session-handoff` in spec 9:

> N10 owns one more condition: `rules_worker` now counts `forge/project/ROLES.md` and had 46 bytes free on 28.12.2026, so N10's commits leave the general files small enough for N7's starter of that page; its DoD runs `size_ratchet.py` in a tree with the starter.

replacement texts: 1 to 7 re-read; not re-read: none. Run in the clone: 1, 3, 4, 5 (`size`, `refs`, `ties`, `words`, `carry` exit 0; the three test files green).

## Seam and class notes

- Requirements, edges, keys (Q1): fit.
- Silent decisions (Q2): fit.
- Seams (Q3): fit -- `project.py`, `ci.py`, `size_ratchet.py` untouched.
- Neighbours (Q4): fit_with_fixes -- 3, 4. class completeness: magnitude (counts in rows), encoding (UTF-8, LF), empty and broken halves, both directions of each side, neighbours in the same tables walked.
- Tests (Q5): fit_with_fixes -- 1. T1 killed its mutant; T4 is red on the old `carry.py`; T2 not mutated. No duplicate.
- DUPLICATION AND CONSISTENCY (Q6): none found: grep of the six names over `forge/{tools,hooks,board}`; every direct open left is `snapshot.py`'s presence check.
- CODE QUALITY (Q7): fit.
- Hygiene (Q8): fit -- LF kept.
- Ratchet raises (Q9): fit -- `rules_worker`, `rules_coordinator`: paths widened, ceilings equal, W-887ZSB. The record names these rows and N8. `forge_code` owes none (measured).
- Architecture (Q10): fit -- one joiner; no reader starved. VARIETY: fit -- an unknown value stops a one-off script, never a stage.
- Role's judgment in code (Q11): fit.
- One road (Q12): fit -- the project's part is a data row with a default (no twin).
- Factory node: fit -- `project differs:`, `free agent:` answered; any harness.
- otherwise: fit -- read in script A: a job that names no path falls to the general side, a mechanism row with an unknown prefix stops. Run: a twin of each broken kind (refused by name), a second run of A (moves nothing).
- Exclusions that stay: F3's exception to `TESTING.md` item 5, by the Lead's ruling.
- Volume: tests about 50 against code about 16; no branch cut yet, so it adds none. Over by the ruling; weakest first if cut: T4, T2.
- Premises: the two re-run (order of `rule-cuts.json::files`; `forge-lines` gives the four globs) reproduce. `base 5c9a9f1d is origin/main: no` (3ee54cb8d); it is the local main.

## Spot-checks, edge by edge

- Script A: 16/21, 81/81, `refs.json` as the rows file; no `undecided:`; a second run moves nothing.
- Pure move: script C at `S` exit 0; order kept in `code_kinds`, `files`, `not_confirming`, `carriers`. At `N` it prints the rows of D, E, F, nothing else.
- Matrix: 12 entries, equal as a set; `tlc` is third.
- Sides: all ids of both halves read, both directions right.
- Rewording: script D found all 29 pairs, then named only `forge_code`; none after E. The 23 rows read whole: each check, detector and price stands. `ci:suppress` loses the name of a test that holds `factory`; N2 clears that name.
- Readers `B` against `N`: `ci check`, `refs`, `rule_cuts`, `carry check`, `dropped`, `project` identical; `--close` differs in the snapshot's own name; `size` as planned (113 of 161 answered, then 119 of 167).
- Against N8 itself: exit 0, no `born:`.
- Twin deleted at HEAD: `ci check` 1, `size` 1 (mechanisms, budgets), `refs` 1, `rule_cuts` 1 and `carry` 1; carriers: all 0, as the draft says.
- Twin absent, empty, null, `{bad`, scalar, extra scalar key, same key, for six tables: absent passes; the rest are refused with the twin named. `snapshot.py` prints `malformed` and exits 0, so spec 7's "exit 2" holds for all but carriers (row E says it).
- New project (general files, halves, N7's values): `size`, `refs`, `rule_cuts`, `ci check`, `--close` exit 0; no general item lacks a row; six `ignored:` lines for twins. My stand-in lacked the work-list files. With no card `refs` judges nothing, so its general `allow` rows stay unproved there.
- `go_metrics`, real binary on its own module: the joined file gives `0 findings`; each half alone "cannot judge: budgets require", as spec 3 says. `cognitive`: 0 findings at `B` and `N`.
- `scan` and `path_scan`: a faulty `ROLES.md` gave two red lines; with no page, green.
- `ci.yml`: the drafted words pass `test_ci_setup_steps_in_workflow`.
- Ties: exactly the 17 rows leave.
- Commits: narrow tests 313 passed at `B`, commit 1 and `S`; 319 at the end. The same 15 errors (`UnicodeDecodeError` in a fixture) stand at `B`. `size` and `ties` are red between commits 2 and 5, which spec 8 allows.
- Owns cover every file changed; each wish is answered.
- Rows arriving from N2 to N7: the second run of A was tried; N4's, N5's and N7's rows not run.

probe: `mutate_once.py`, `go_checks.metrics` made to read the general half alone, T1: killed (an assertion); control green. T3 was tried by adding rows to a scratch copy.

Not run: `go-crap` and `crap4go` over `factory/` (stopped at 140 s, CI shows them); `dispatch.py new` for `ci jobs:`; `crap_ratchet --list`; the audit-hook trace (the builder owes it); Actions.

## Trail

Whole: both drafts, frame part 1, the facts file, N2's draft, `project.py`, `project.json`, `ties.py`, `TESTING.md`, `test_home.py`. In part: frame part 2, N3, N4, N5, N7 (Grep), the tools named above, `main.go`; 27 mechanism rows; W-887ZSB. Commands: scripts A, C, D; section 5 at `B`, `S`, `N`, `N`+1; `edge.py`, `newp.py`, `tests.py` in the scratch folder.
