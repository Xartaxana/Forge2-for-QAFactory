# Re-review of two fix rounds: t-11124ALQ and t-11125ALQ

Only the fix diffs are judged: `b0e241fa..df10d3a2` and `0845b9ce..d2c52a7c`. This proposes; acceptance is the Lead's.

## Verdict lines

- t-11124ALQ: fit_with_fixes -- F1 to F7 are fixed and the code needs no change; one spec sentence is narrower than the behaviour (N1). Blocking: 0
- t-11125ALQ: fit_with_fixes -- F1 to F6 are fixed, F7 by half: the `tier:` line names no model (N2). No code change. Blocking: 0

### Fixes of t-11124ALQ

- F1 fixed: `hide.go::placeRule`, `upTo`; all eight rows of the table give the "replacement" column (on b0e241fa seven of the eight still leak, as the table says)
- F2 fixed: `hide.go::settle`; four homes, and eight joined by `:` or by a space, leave no name
- F3 fixed: `hide.go::anyHome`; `"C:\Users\Eve Brown"` gives `"<home>"`, `C:\Users\O'Brien` gives `<home>`, a backtick closes too
- F4 fixed: `hide.go::identity`; with `Petrov, Ivan (QA)`, `ask Petrov` gives `ask <user>`
- F5 fixed: `hide_test.go`, Greek names; `universality.py` exits 0
- F6 fixed: `hide.go::pathOnly`, used by the rule and the flag; `shortName` is false for the two-character Han name, `x<user>y` stays
- F7 fixed: `hide.go::spell`; `-home-anna-smith-app` loses the name, `ask anna smith` gives `ask <user>`

### Fixes of t-11125ALQ

- F1 fixed: `collect_rank.py::in_checkout`; the main checkout is refused, exit 2
- F2 fixed: `collect_rank.py::report`; the greatest count per project number (row `left out by the packers: 3`)
- F3 fixed: `collect_rank.py::read_pack`; a wrong `left_out` and a missing number are each named
- F4 fixed: `test_collect_rank.py::test_rank_counts`; both surviving mutants are now killed
- F5 fixed: `load` (NaN gives `not JSON`), `render` (`""`), `unique` (the reason)
- F6 fixed: the whole register row, so `detector` and `skip` too, and every cell of K22 equal spec part B 5.2 (compared by script)
- F7 half fixed: 68f7e88c carries `AR-29: kept, code counts equal keys only`; `tier: builder` stayed (N2)

### Standing questions, over the fix diffs

- Q1 fit to the spec: fit -- 3.3 as revised, 5.1 and 5.2; N1 is the spec's text
- Q2 silent points: fit -- the builders decided nothing new
- Q3 seams: fit -- `whoami`, `newHider`, `text`, `noName`, `shortName` have the signatures of b0e241fa; the ranking reads the same pack keys
- Q4 class completeness: fit -- see `class completeness` below
- Q5 tests: fit -- three mutants, three kills; every row of both verdicts is there, and no other
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: both diffs were compared with the prescribed code line by line; the only new functions are the verdict's `settle` (for `twice`) and `pathOnly`
- Q7 CODE QUALITY: fit -- no function over 60 lines or 3 levels; `collect_rank.py` has 258 nonblank lines, as foretold
- Q8 hygiene: fit -- no carriage return, `git diff --check` empty for both
- Q9 ratchets: fit -- no row raised; one suppression removed; `size_ratchet.py` and `suppress_ratchet.py` ran with no refusal
- Q10 architecture: fit -- one writer and one reader of the pack; AR-29 named. VARIETY: fit -- unknowns are named and the run goes on; a text that cannot be cleaned is hidden whole
- Q11 role's judgment in code: fit -- none moved
- Q12 one road: fit -- no language, project or harness branch added
- factory node: fit -- the fix changes no answer of spec 3.6 and names no harness; the ranking writes nothing under `factory/`
- otherwise: fit -- tried: a folder of marks only (N0), a name after a home ended by a line (the known limit), one over 64 characters and a single quote (N1), `left_out` NaN and `"4"`, no project number, an old checkout
- class completeness: neighbours walked: quote kinds, comma, colon, underscore, percent form, line end, 64-character border, repeated neighbours, 1 MB texts

## The diffs against the prescribed code

- hide.go: the same as the verdict's code but for the wrapping of one comment; both call sites changed. No other branch, state or write path.
- collect_rank.py and its test: equal to the ready patch line for line, plus the ruled removal of `# noqa: E402`.

## Does anything still leak among the first verdict's inputs?

No, beyond the limits in spec 3.3: `C:\Users\Eve Brown` gives `<home> Brown`; `C:\Users\Anna Smith` with own home `C:\Users\Anna` gives `<home> Smith`; `/home/corp/eve/x` gives `<home>/eve/x`. No probed input that b0e241fa hid leaks now.

## Findings

**N1. Not blocking; for the Lead, a text.** `forge/specs/20261226-collect-skill-spec.md`, 3.3, last paragraph. The known limit says "unquoted", but a single quote closes nothing (the first verdict's ruling): `'/home/eve brown'` gives `'<home> brown'`. A name whose separator stands over 64 characters away leaks the same way. Replace "another person's home with a space in its name, unquoted and with no separator after it, keeps the words after the space" by "another person's home with a space in its name, with no separator, `"` or backtick within 64 characters after it on the same line, keeps the words after the space (a single quote ends nothing)".

**N2. Not blocking; before the merge.** Commit 68f7e88c touches `forge/calibration.md`, a mechanism path (`dispatch.py::MECHANISM`, `forge/*.md`), and says `tier: builder`; COORDINATOR asks `tier: <model>`, which calibration check 8 compares with transcripts. d2c52a7c says the same. Fix: the merge commit carries `tier: <the model that ran>`; its trailers name Sonnet 5.6. No remote branch holds the commits, so a reword works too.

N0, no fix asked: a project folder named only by marks (`___`) now masks any three marks (`a ... b` gives `a <project> b`). It is wider, never a leak, and follows from the prescribed `spell`.

replacement texts: N1, N2 re-read; not re-read: none.

## Probe

Runner `forge/tools/mutate_once.py --root <the reviewed worktree>`; both trees clean before and after, controls green.

| mutant | test | outcome |
|---|---|---|
| `settle` stops after two runs | TestHideNames | killed (`four homes`) |
| projects term dropped from `order` | test_rank_counts | killed (packs10) |
| `OTHER ACTIONS` branch dropped | test_rank_counts | killed (packs11) |

## Trail

- Read: both first verdicts, both fix diffs, spec part A 3.3, part B 5.2, the commit messages, the tier line of COORDINATOR.
- `go test -count=1 ./tools/collect ./tools/local`: `ok 0.080s`, `ok 0.009s`; `go vet` and `gofmt -l` on collect clean; `go_checks.py staticcheck`: 0 findings
- `universality.py`: exit 0; `pytest forge/tests/test_collect_rank.py`: `22 passed in 0.08s`
- Table probe: a throwaway Go test over 40 inputs, in scratch copies of b0e241fa and df10d3a2 (scratchpad `t-11124ALQ-r2`). 1 MB texts of ten shapes: 0.34 to 0.81 s, old code 0.39 to 0.67 s.
- Not checked: CI (none waited for, by the dispatch); a real Windows account; real run folders.
