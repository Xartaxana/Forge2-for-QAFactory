# Re-review of the fixes (t-10982CWD; critic t-10986CWD)

Reviewed: d00f15c8 on e791cbf5, against the first verdict (t-10984CWD).

calibration rows commit: fit -- all three fixes are in, nothing blocks

## Verdict lines

- F1, rows K18 and K19: fit -- fixed; the new boundary stands in both rows, character for character
- F2, commit message: fit -- fixed; the `rule-reworded:` line equals the verdict's, rule_cuts.py exits 0
- F3, PR1 test: fit -- fixed; both history entries and the count 8 are as given
- nothing beyond the fixes: fit -- `calibration.md` at e791cbf5 plus the replacement gives the committed bytes; the test file adds only the two entries, the 8 and one source comment, which is true
- Tests: fit -- each new row fails when its rule is broken; no new test or duplicate
- commit message: fit -- axis block and `tier: claude-sonnet-5-6` present, English, no non-ASCII byte. One axis line is enough: `forge/siblings.md` holds one axis, and e791cbf5 also carried one line, so nothing was shortened. Its claim (one wording, reader unchanged) is true
- One road, Factory node, VARIETY, Architecture: n/a -- no code, `factory/` path or AR-n in the diff
- otherwise: fit -- the one choice is the boundary day: a run ended on 24.12.2026 is only named, a later one is a finding
- DUPLICATION AND CONSISTENCY: none found: the old boundary text occurs twice in the base, both replaced
- CODE QUALITY: none found: fixture data only
- class completeness: axis 1 walked; neighbours K18 and K19 agree
- ratchet raises and exclusions: none
- probe: none through the runner -- the dispatch forbids edits of the worktree; two mutants ran on a scratch byte copy instead

## Findings

None.

## Trail

Read: the diff, both messages, the first verdict, rows K18 and K19 (Read tool), `priority` in `measure/tools/calibration.py`, `forge/siblings.md`.

In the worktree (`git status --porcelain` empty at start and end):

```
python -B -m pytest forge/tests/test_calibration.py -q -p no:cacheprovider   exit 0
9 passed in 1.96s
python -B forge/tools/rule_cuts.py   exit 0
reworded (by line): "2 accepts of the window whose note holds" -> "one accept of the window whose note holds"
cuts: 1 fragments, 0 ids gone, 1 covered
```

Scratch copy `scratchpad/t-10986CWD-1`, the PR1 test alone, with the test file of e791cbf5 for contrast:

| reader | new test | old test |
|---|---|---|
| unbroken (control) | passed | passed |
| rule 5 dropped (`from != to`) | failed: `2 of 3 ['L-1 P1->P1', 'L-2 P1->P3']` | passed |
| rule 4 dropped (`h.get("to")`) | failed: TypeError, None sorted beside a string | passed |

A first scratch run was invalid (import error, copy incomplete) and is not counted. The scratch reader was restored and equals the worktree's by sha256.

Not checked: the builder's hand-back was not given; `git ls-remote origin w/t-10982CWD` printed nothing, so there is no CI run to read.
