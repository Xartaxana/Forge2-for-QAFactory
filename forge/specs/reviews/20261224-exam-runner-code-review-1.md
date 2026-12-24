# Code review 1: exam runner fixes, N6, N3, N2 (t-10970JEE)

Reviewed: `git diff 9f3989e9..25f811fa -- measure forge/tests` (5 files, +137 -19) against spec r1 (20261224-exam-runner-fixes-spec.md, section 1 and cards N6, N3, N2).

## Verdict

- N6 = L-578PUV (arm.py, one effort on the prepared road): fit -- every bullet and edge of the card reproduced on control values; the mutant is killed.
- N3 = L-122 (seeded.py, day folders only): fit -- strays, suffixes, files and an absent base behave as the card says; old exams score byte for byte the same; the mutant is killed.
- N2 = L-125 (seeded.py, the drop list in rules_bundle): fit_with_fixes -- the code is right on every edge tried; the tests do not hold the ALWAYS half of it (finding 1).
- The diff as the first part of the runner pull request: fit_with_fixes. 0 blocking, 1 non-blocking (fix in this round).

## Findings

1. **N2: no test holds the ALWAYS and host_paths half of the drop list. Non-blocking, fix before merge.** Place: `forge/tests/test_seeded.py::test_the_drop_list_is_in_the_fingerprint`, guarding `measure/tools/seeded.py::build`.
   - Surface: the content of the digest entry `\0drops`.
   - Mutant: `json.dumps(sorted(set(dropping)))` replaced by `json.dumps(sorted(set(row["remove"])))`: both rows still pass, `outcome: survived`.
   - Input that goes wrong under it: someone adds a path to `ALWAYS`, or changes `host_paths.settings`. Every new tree differs from the earlier ones, `rules_bundle` does not move, and `reusable` takes a bare run made on another tree. This is the defect L-125 names ("the ALWAYS drops and a row's remove list are in no field"), against I-d. EXAMS.md section 6 now promises "ALWAYS and the row's `remove`".
   - The code today is correct: with `ALWAYS + ("zz",)`, and with another `host_paths.settings`, `rules_bundle` alone moves (my probe).
   - Exact fix, in the same test, with no new row: build a fourth tree from `dict(doc, host_paths=dict(doc["host_paths"], settings="other.json"))` and the same row with `remove=paths`, and assert `arm.compare(one, four) == "rules_bundle"`.
   - Origin: the card's edge "a changed ALWAYS, host_paths.settings or host_paths.skills moves every arm's digest" got no test row in the spec, so the builder followed the spec.
   - Neighbours walked: order, duplicates, a nested path, the `<role>` placeholder, a path already in ALWAYS (table below): all correct.

**Landing condition, not a finding.** The Lead's ruling on F1 (a) holds only when N1, N2 and N5 land in one pull request. This diff must not be merged alone: N2 ends reuse now, N5 would end it a second time, and N1's changed cwd would have no fingerprint field to show it.

## Control values

N6, `effort_why` against `seeded.check_effort`: 100 pairs (10 level lists x 10 efforts: empty, blank, padded, wrong case, Cyrillic, a quote mark, a trailing newline, non-string levels). Refusal texts compared whole: 0 differ. `None`, `[]` and `"x"` as `launch` give `launch is not a map`; a tuple or a string as levels gives the levels message; an effort that is a list or None gives the third message and no traceback.

N6 end to end, with a fake harness that writes its argv and env. The parent shell held both names in upper case plus `claude_effort` and `Claude_Code_Effort_Level`:

| action | argv after the card's list | effort names in the child | exit |
|---|---|---|---|
| launch, effort high | `--effort high --model m --mcp-config m` | none | 0 |
| answer | the same, then `--resume S1` | none | 0 |
| answer of an old launched record | `--model m --mcp-config m --resume S0` | none | 0 |
| launch of a record with effort absent, null or `""` | not started; no `harness/`, no reset-stand.sh | - | 2 |
| recount of the old launched record | - | - | 0 |

`env_dropped` lists all four names beside the token names. `compare` of a row with no effort against one with it gives `effort`; two old rows compare equal. The exam road's fingerprint has the same eight fields as before.

N3, a base holding real days, `-old`, `judge-calibration`, `2026120`, `20261204-`, a name ending in a newline, Arabic-digit names, FILES named `20261210` and `20261210-2`, `result.md` and a broken link: `days_of` returns the day folders only, `20261202-13` after `20261202-2`. An absent base, or a base that is a file, gives `[]`. `claim_dir` steps past the two files to `-3`. `day_of` refuses the suffix, the newline and the non-ASCII digits with the unchanged text (the old `\d` let the last one in).

N3 on the committed bases: `all` 14 of 14 entries are days, critic 4 of 4, scout 4 of 4, builder 3 of 3; no real exam folder is lost. `score` and `score --table` for `all`, `critic` and `scout`, run by the old code and by the new over the same records: six outputs, identical hashes, exit 0.

N2, one `build` of row `new` against a changed one (fields that moved):

| change | moved |
|---|---|
| none; or a path already in ALWAYS | none |
| `remove` + forge/BOOT.md; `["a"]`; `["a","a/b"]` | rules_bundle, three different digests |
| ALWAYS + one path; another host_paths.settings | rules_bundle |

`["a","b"]` against `["b","a","b"]` is equal (the builder's row 2). Collision: `digest` writes name, NUL, 32 hash bytes; the entry's name opens with NUL and no path can hold one, so no overlay file makes the same entry. In source it is the two characters backslash and `0` (bytes read).

## Mutants (forge/tools/mutate_once.py, on a clean clone at 25f811fa, control green first)

| node | change | outcome |
|---|---|---|
| N6 | `harness_env`: `without_effort(full)` becomes `dict(full)` | killed, by an assertion on the leaked names |
| N3 | `days_of`: the `isdir` clause dropped | killed, `20261210` listed |
| N2 | `build`: `dropping` becomes `row["remove"]` in the digest | survived (finding 1) |

## Standing questions

critic.md defines no Q1-Q12 list; its text ties a subject only to Q5, Q10 and Q12, so the rest are answered by subject.

- fit to the spec: fit -- each behaviour bullet and edge of the three cards read against the code; error direction safe: unknown effort refused before any launch, an unknown entry is no day, a needless digest move costs one run.
- tests (Q5): fit_with_fixes -- finding 1. Expected values come from the spec rows and are named in the tests. The builder's third build in each N2 row is a good deviation: without it row 2 was green before the edit. Red-before lines are assertion failures, not import errors. No duplicate row, no process per check; new test lines 38 against 38 code (P) and 21 against 10 (D1, whose DoD asked for all four rows).
- class completeness: axes walked: other callers of `days_of` (`prior_rows`, `latest`, `latest_rows`; `judge_models` through `prior_rows`), all fed by the one filter; other harness launches of arm.py (`run_cmd` for exam, judge and version sessions; `segment` for launch and answer), both through `without_effort`; other digests of the rules (the judge's parts say `none`: no tree). `arm_env` for `install_factory` keeps the two names, as the card rules: no model starts there. forge/tools: no lister of a result base (Grep `forge-roles` and `listdir|iterdir|glob(`; the control hit seeded.py). `lens.py` is ruled out by F5.
- duplication and consistency: one pair, already owned: `seeded.check_effort` and `arm.effort_why` hold one rule twice until D3 (spec N4, "N6's tail") makes the first call the second. The parity run shows D3 can do that with no text change. Else none found (Grep `effort_level|CLAUDE_EFFORT|"--effort|check_effort` over *.py, *.go, *.yaml); clone ratchet: ok.
- code quality: none found -- highest complexity `launch_card` 11 and `effort_why` 10 (limit 20), no nesting over 3, no dead branch, no lying name.
- seams: fit -- edits are local and nothing is reordered; `arm_env` and the argv order pinned by test_score.py are untouched; LF kept; `noqa` in seeded.py 3 before and 3 after; HEAD_DIGEST equal at base and head (`cd72a921...`).
- architecture (Q10): AR-27 (an unknown is said, never passed) is the invariant touched; the spec names it, the commit bodies do not (no input goes wrong, so not counted). Producer and reader both walked: fingerprint effort is written by `draft_print` and read by `harness_argv`, `launch_prepared`, `compare`; `rules_bundle` is written by `build` and read by `reusable` and, as the allowed field, by `mismatch`.
- variety: fit -- no `factory/` path; an unknown effort is refused with its door ("prepare the arm again"), as I-a asks.
- one road (Q12): fit -- no project or case name enters. The two env names stood in `run_cmd` before and are now one constant. `--effort` joins `--model` and `--mcp-config`, already written into `harness_argv`.
- factory node, package hygiene: not applicable -- no package file.
- otherwise: tried at each choice: a level unknown to the list (refused, named); a `launch` of another type (refused); a record with null effort (refused); a folder like a day with a suffix (ignored); an overlapping `remove` (another digest, one spare run). `launch_card` refuses the two forms the card names; `--Effort`, or an effort inside a `-c` string or a `--settings` JSON, passes it. No committed card has one, and the spec names two forms only, so this is no finding.
- ratchet raises, exclusions, allow rows: none in the diff.
- EXAMS.md: the four changed sentences (Part B step 10, section 6, section 9, section 10.2) are the spec's and true against the code; section 6 rests on finding 1 to stay true.
- commit bodies: true -- N2 "moves rules_bundle of every arm" (the entry is added for every row, ALWAYS is never empty); "old launched records still answer and recount" (shown); 350 and 279 passed agree with my 629 over the three files. N3's body states no reuse effect; none exists (rows, head and tables equal).
- `similar:` and `friction:` lines of both reports: agree with the diff.

## Not checked

- A live harness: `--effort` with `--resume` together; whether a settings file of the work clone or the user's home can set an effort past the flag. Owed run of card N6, on the owner's computer.
- Windows folding of env names (only mixed-case names on Linux).
- `crap`, `universality`, `suppress`: judged by CI. The pull request query for this branch returned no row, so I read no CI run.
- `ci.py --local` here fails `lint` (pyflakes absent, not installed) and `worklist`. The builder's run had `worklist` ok; here its tail says "commit not found locally" for shas such as 7ad02744, and forge/worklist.yaml is not in this diff. The cause is an estimate: missing objects of this clone.

## Trail

- Read: the dispatch header; spec r1 whole; both builder reports; the full diff and three commit bodies; seeded.py `check_effort`, `load_arms` (part), `always` to `build`, `claim_dir` to `spec_for`, `reusable`, `reuse`, `mismatch`, `latest` to `latest_rows`, `score`; arm.py `parsed`, `read_strict`, `fingerprint`, `compare`, `load_card`, `launch_card`, `draft_print`, `prepare`, `launch_effort` to `harness_env`, `run_row` to `main`, part of `install_factory`; mutate_once.py. The plan review was not re-read (its findings are in r1).
- Run: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_arm_prepare.py forge/tests/test_score.py -q -p no:cacheprovider` in /home/user/wt/runner, twice: `629 passed in 42.09s`, `629 passed in 42.91s`.
- Run: three mutants, two probe scripts, the six score pairs, `crap_ratchet.py --local --list` under python3.12, `ci.py --local --head HEAD`.
- Probe folder: scratchpad/t-10970JEE-1 (`clone`, `base`, `probe`). The reviewed tree was clean before this file was written.
