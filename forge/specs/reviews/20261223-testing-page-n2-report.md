# N2 build report (t-10902IMT, L-608IMT): commit e837cf73 on w/t-10902IMT, not pushed

N2: DONE.

dispatch check: clean. Claims hold (`part_final_again` already says "write save.json whole again"; `notLists`, `rowName`, `obj`, `list`, `str` exist); parts fit; nothing needed outside owns (one optional comment below); mechanism: `factory/data/assignments.yaml` (MECH), commit e837cf73, no other.

## New brief text (`performer`/`free_final` item 3)
In the JSON:
```
"verdict": {"word": "ready | ready after your checks | not ready | not decided", "why": "<one sentence: what decides it>"},
"defects": [{"title": "<...>", "severity": "<the word the bug's file gives; `not set` when the file says so>", ...
"tests": [{"level": "<the project's word for the test level>", "origin": "new | existing", "passed": <number or null>, "failed": <number or null>, "not_run": <number or null>, "run": "<the file with the run's output>"}],
"not_checked": [{"what": "<...>", "why": "<...>", "waits_for": "environment | person | nothing"}],
```
After it: "`verdict`, `severity`, `tests` and `not_checked` say what the answer says, with its numbers: nothing is rerun to fill them. Leave `verdict` out when the request asks for none. `tests`: the autotests run in this request, a row per level and origin, from the lowest level up; a test counts once, by its latest result in this request; `new` is a test written in this request; a count nobody recorded is null. `not_checked`: what the answer names as not checked."
`part_final_again` item 4: "In `tests` a test not run again keeps its latest result."

Deviations: no level examples (no level list in shipped data); counts read `<number or null>`, not the spec's `0`, so nobody copies a zero. The four words are a Go slice in `gates.go`, not a data table.

## Gate rows (`TestGates`)
Old-brief record closes ("T4 valid", renamed); all fields at their limits close (0, null count, absent counts, another `waits_for` and level, null severity). Refused: unknown word; verdict a string; count -1, 1.5, "2"; `tests`, `not_checked` not lists; row a text or a number; severity a number. With the check removed 10 rows fail (the two passing rows pass either way); file restored by byte copy. Absent file, empty, not JSON, over 1 MiB: existing T4 rows. Duplicate and unknown keys: not applicable (`encoding/json`: last wins, unknown ignored).
The `onepage` stub writes the new fields; its walk ends `done` with no debt.

## Counts
- `gates.go`: 35 nonblank code lines added (39 with comments), 1 removed; estimate: 25. Count: `git diff -U0 -- factory/tools/free/gates.go | grep "^+[^+]" | grep -v "^+[[:space:]]*$" | grep -vc "^+[[:space:]]*//"`. Tests: 16 lines.
- Brief bytes: `free_final` 6937 -> 7921, `part_final_again` 1567 -> 1624. RULES asks added start load to remove as much; nothing removed.
- New config keys: none.

## Final run (after the last edit)
```
go vet: clean
ok factory/tools/free 120.3s; rows (cached); pages_check (cached); cmd/factory 20.4s
cognitive: 0 findings; errcheck: 0; dead: 0
universality.py exit 0; size_ratchet.py exit 0
```
(universality and size ran after the cognitive refactor, which was the last code edit.) Also green: collect, exit_check, dashboard. `tools/journal` fails `TestStoriesAndUnwritable` (symlink privilege) here and on a clean HEAD export alike.

project differs: levels and severity are any text, the project's; an unrecorded count is null; verdict words are the factory's default, the project's wording goes in `why`; no verdict asked, no field; the gate accepts any `waits_for`.
free agent: no worse; the stage adds only fields repeating its answer.
similar: `grep -rn "math.Trunc" factory/tools` -> 3; `dashboard/testing.go` differs: decides what to draw, not owned; `onboard.go` differs: question number from 1. `grep -rn "must be an object"` -> only the new one (control: the Trunc search); list check reused (`notLists`).
friction: not measured: no live run of the last stage.
carry: L-608IMT -- none

Unproven: that a live model fills the fields truthfully and passes T4 first time.
Needed from integration (optional): `factory/tools/rows/brief_test.go`, golden comment: add "and L-608IMT's N2 edit" (golden.json FINAL was edited by a scratch script).
Beyond `given`: dashboard/testing.go, RULES-named tests, `forge/universality-names.json`, `forge/TESTING.md`.
