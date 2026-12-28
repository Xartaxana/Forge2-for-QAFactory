# Build review of N8, the split tables (L-705ZSB, t-11347ZSB)

critic, on 02af0d481 (`w/t-11346ZSB`), base bf0971169. Runs were made in clones under `scratchpad/t-11347ZSB-1`: `B` = base, `N` = head, `E` = edges, `P` = a new project.

N8 build: fit_with_fixes -- the move is pure and every reader gives the output of section 5; nothing blocks, four things change before the merge
failure_class: spec (no blocker): 1 is a wrong premise of the rows file, 2 a gap in N1's joiner that the twins now reach, 3 a sibling the plan review did not walk

## Findings (none blocks; all fixed in this round)

Fixes 2 and 3 touch files outside N8's owns: `forge/tools/{project,refs,size_ratchet}.py`, `forge/tests/{test_project,test_budgets}.py`. The Lead widens the round's owns or opens a node under L-705ZSB.

**1. The row of `memory.py` lost its measurements (`forge/mechanisms.json`, id `forge/tools/memory.py`, `origin`).** The rows file, D, says each removed folder "stands in the same row's" record. For L-97 this is false. `20261222-memory-recall` stands in L-98, `20261223-memory-recall-hard` in L-76, and the row names neither. The other three records (L-677NVY, L-513LOQ, L-681YTF) do hold their folders. Replace the end of the field:

> two measurements of recall, 22.12.2026 (record L-98) and 23.12.2026 (record L-76).

**2. A broken row in a twin is not refused by name, and in `line_ok` it passes (`forge/tools/project.py`, `_join`).** Spec 7 promises "a scalar in it: exit 2, the file named". I appended `7`, `"text"`, `null`, `["x"]`, `{}` and `{"id": 5}` to each list:

| Twin list | Outcome today |
| --- | --- |
| `refs` `line_ok` | exit 0, silent (the general half ends in a traceback, exit 1) |
| `refs` `scan`, `legacy`, `path_scan` | traceback, exit 1, which reads as red; a text in `path_scan` is legal |
| `refs` `allow`, `mechanisms`, `ci-jobs`, `budgets` | exit 2, but the general file is named ("forge/ci-jobs.json: row 37" of a file with 16 rows) |
| `rule-cuts` `files` | `carry.py` exit 2, the general file named; `rule_cuts.py` judges the committed HEAD and did not see my uncommitted row |
| `carriers` | `malformed`, exit 0, the general file named; row E claims it "names the file" |

Refusing in `project.rows` is right: only the joiner still knows which half a row came from. Shapes: in a list of objects, a row that is no object or lacks a text in a key field; in a list of texts, a row that is no text. Not judged: the values of an object part (`stage_start_load: null` is legal), and the general half, whose own checks and texts stay. Before `_join`:

```python
def _misshapen(part, fields):
    """The fault of the first row that has not the form of the part's key, or ""; the values of an object are the table's own."""
    for number, row in enumerate(part if fields is not None else (), 1):
        if fields and not (isinstance(row, dict) and all(isinstance(row.get(field), str) for field in fields)):
            return "row %d must be an object with the text %s" % (number, " and ".join(fields))
        if not fields and not isinstance(row, str):
            return "row %d must be a text" % number
    return ""
```

In `_join`, before `both = ...`:

```python
    fault = _misshapen(add, fields)  # only here is it known that the row came from the twin: a reader names the general file
    if fault:
        raise Broken("%s: %s: %s" % (twin, name, fault))
```

Docstring of `_row_keys`: "a general row with no key is left to the table's own checks." Rows for `test_rows_joins_a_split_table`, after the two `scan` rows:

```python
    (C, [], [{"id": "a"}, 7], "forge/project/ci-jobs.json: the file: row 2 must be an object with the text id"),
    (R, {"path_scan": []}, {"path_scan": [None]}, "forge/project/refs.json: path_scan: row 1 must be a text"),
```

Run in `E`: both rows are red without the code and green with it; the six real tables join; all six shapes are refused with the twin named, except a text in a list of texts and the values of `budgets`. `snapshot.py` then prints `forge/carriers.json malformed: forge/project/carriers.json: the file: row 2 ...` and still exits 0, as designed.
Sibling, older than N8: the general half of `refs.json` gives the same tracebacks, since `refs.load_cfg` judges `allow` alone. It belongs in the same fix or in the node that takes this one.

**3. Four doors still send the author to the general half (`forge/tools/refs.py` 39, 42, 43; `forge/tools/size_ratchet.py` 177).** This is the class of the plan review's finding 5. A project row that names nothing of `names` has no detector there (spec 4), so the door is its only guide. In the three texts of `refs.py`, "allow row in forge/refs.json" becomes:

> allow row in forge/refs.json, or in its twin in forge/project for the project's own files and records

In `size_ratchet.py`: `"no complete row in %s or its twin in forge/project: lacks %s"`. The expected text in `test_budgets.py` 234, 256 (twice) and 257 gains " or its twin in forge/project" before the colon. Run in `E`: `test_refs.py` 94 passed, the mechanism rows of `test_budgets.py` 29 passed.

**4. The volume ruling names other numbers.** F3 allowed about 50 test lines against 16 of code. The branch adds 73 against 21 (nonblank added lines of the diff). T1 alone is 41, since it also covers `cyclomatic`. Every row guards a door of its own, so I propose no cut; the acceptance line should carry 73/21. If one must go: T4, then the `crap4go` case of T1.

replacement texts: 1, 2, 3 re-read; not re-read: none. Run: 2, 3. 1 was matched against the name patterns: no hit.

## Verdict lines

- Fit to the spec (Q1): fit_with_fixes -- 1, 2. Sections 2 to 6 are all there. Added: `cyclomatic` alone.
- Deviation, `budgets_file(data, folder, name)` and `cyclomatic`: fit -- needed. `cyclomatic` read the general half by path and would have ended in "budgets require". Two files stand in one folder, so the name must differ; probe 1 shows that a shared name hands zeroed limits to the real judgement.
- Silent decisions (Q2): fit.
- Seams (Q3): fit -- order inside each half is kept.
- Neighbours (Q4): fit_with_fixes -- 2, 3. class completeness: axis 1 walked over readers by path (tools, hooks, board, measure, Go, workflows), doors and texts, citations between halves in both directions, row shapes, twin absent or deleted.
- Tests (Q5): fit_with_fixes -- 4. T1 and T4 killed their mutants. T3 is red for `ci:size`, `forge/worklist.yaml`, `size_ratchet.py` and `forge/project/refs.json` moved into the twin. T2 was not mutated. No duplicate row.
- DUPLICATION AND CONSISTENCY (Q6): none found: grep of the six names over `*.py`, `*.go`, `*.sh`, `*.yml` and the hooks. `write_budgets` is gone, one writer is left. Clone ratchet green (builder's layer).
- CODE QUALITY (Q7): fit -- no function over 60 lines, `import json` gone from `carry.py`.
- Hygiene (Q8): fit -- LF in all 20 files.
- Ratchet raises (Q9): fit -- `rules_worker` 50000 to 50000 and `rules_coordinator` 63187 to 63187, paths widened, W-887ZSB. With the lines removed `size` is red on exactly these two, so `forge_code` owes none.
- Architecture (Q10): fit -- one joiner, no reader starved. VARIETY: fit -- no stage meets an unknown value here.
- Role's judgment in code (Q11): fit.
- One road (Q12): fit -- the project's part is data with a default (no twin).
- Factory node: fit -- the answers stand in spec 1, on any harness.
- otherwise: fit_with_fixes -- tried: a row of no form (2); a list the twin does not hold yet (joins); a new split table (below); a project with no twin (below).
- Exclusions that stay: F3, by the Lead's ruling.
- Builder's `similar:`, `friction:`: not judged, no hand-back attached.

## Edges

- **Tables against the base**, my own script on raw blobs. At 4f4c08423: 0 rows gone, 0 come, 0 in both halves, 0 repeated keys; order inside each half kept. mechanisms 163 = 81+82, ci-jobs 37 = 16+21, budgets 15 = 10+5, refs `allow` 96 = 5+91, `legacy` 0+10, `rule-cuts` `files` 11+1, carriers 5+1. At the head: 21 general and 25 twin mechanism rows changed, the twin's only by the path of the job list; 6 new; three budgets rows; one `scan` reason, one `scan` row, two `path_scan` entries. All are of D, E, F, and the six E rows equal the rows file.
- **Reworded rows**, all 21 read as word diffs: one lost a fact (1). `trail.py` and `dispatch.py` lost a line number and an id; both stand in `COORDINATOR.md` or the specs of those cards. "under 200" holds: 137. `ci:suppress` was already changed at the base by N2; the test it names exists.
- **Ceilings:** none rose.
- **Sides:** all ids of both halves read. Newer rows: `dispatch_go.py` and `ci:ties` (`--home`) twin; `start_project.py` general. The 20 `card line` rows of `20261228-story-thin-4` are the twin's twice over (file under `measure/**`, token `card line`).
- **Builder's claims:** 81/82, 16/21, 5/91, 17 ties rows out and none in, no `scan narrowed`: all reproduce. `rules_worker` 49,999 of 50,000: true.
- **Section 5** with one base: `ci check`, `refs`, `rule_cuts`, `carry` identical; matrix 12 entries, the same set, `tlc` third; `size` differs as allowed (`forge_code` 25,350 to 25,344; 114 of 162, then 120 of 168). `ties --home` exit 0.
- **N8 against itself:** five tools exit 0, no `born:`.
- **Twin deleted at HEAD:** mechanisms `size` 1; ci-jobs `ci check` 1; budgets `size` 1; refs `refs` 1; rule-cuts `rule_cuts` 1 and `carry` 1; carriers all 0 (T3 holds it).
- **Twin absent at the base:** the whole comparison is that case; also budgets and carriers alone, `size` 0.
- **New project** (175 general files, `start_project.py`, one commit): `project`, `ci matrix` (3 entries), `ci check`, `refs`, `rule_cuts`, `--close`, `worklist`, `ties`, `crap`, `lint`, `clone`, `suppress`, `vulture`, `product_docs`, `landing` exit 0. `size` exit 1: `rules_worker` 50,367, because N8 now counts the 368-byte starter of `ROLES.md`. N10a owns the room (general files 42,818, a DoD line in a tree with the starter), so no new project starts from a main that holds N8 without N10a. `words` exit 1 on citations of this project's records in general files, not touched here.
- **First twin row of a later node:** a new twin without a mechanism row is red in `size`. With the row in the twin `size` is green and T3 red; in the general half both are green.
- **`ci.yml`:** no job id stands there as a word (37 ids; control: `matrix` is found).
- **CI alone will show:** the whole `tests` row, Go jobs with their set-up, `go-crap` with `0 findings` twice, `go-crap4go`, both Windows jobs, `vulture`, `crap` with coverage, `tlc`, `all-green`. The branch is not on origin yet.
- **Main since the base** (13d58ada9): none of the six tables changed, `git merge-tree` is clean.

## Probes and runs

probe: control green (30 passed), `mutate_once.py` in clone `N` at the reviewed head, since no worktree file may change; three mutants, tree clean after each.
1. `go_checks.cyclomatic`, one name for both files, T1: killed (assertion, case `cyclomatic`).
2. `carry.Rules` reads the general half alone, T4: killed (assertion).
3. `go_checks.cognitive_args` reads the general half alone, T1: killed ("requires an integer limit").

One more call, a row in `mechanisms.json`, printed `outcome: invalid` before any mutant ran: the runner takes only `.py`. That case was run as a commit in `E` (T3 above).

- Section 8, on the worktree at the reviewed head: `test_go_checks`, `test_carry`, `test_home` and `test_project`: 406 passed, 1 skipped, the 15 known `foreign_cwd` errors.
- Go checks, real binary, at `N`: `cyclomatic` 0 findings (1190 and 23 functions), `cognitive` 0 findings.
- Red here, not from N8: `test_budgets.py::test_raises[14-13-0-1-value 3 > ceiling 1-door:]` fails the same way at `B` and `N`.

## Trail

Whole: the draft, the rows file, the plan review, the diff (long tables by script), `ci.py`, `project.json`. In part: `project.py`, `ratchets.py`, `size_ratchet.py`, `refs.py`, `snapshot.py`, `start_project.py`, `mutate_once.py`, `TESTING.md`, N9 and N10a (Grep), the builder's `witness.txt`, `ci_local.txt`. Scripts: in the scratch folder. `cites.py`: no citation names a job in the wrong half. `TESTING.md` rule 6 ("and nowhere else") is untrue until N9, whose texts hold the new sentence.
Not run: `go-crap`, `crap4go` with the real tools, `dispatch.py new` (the builder's lines read: the same 16 jobs), the audit-hook trace.
