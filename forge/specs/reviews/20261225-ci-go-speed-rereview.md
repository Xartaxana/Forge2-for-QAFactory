# Re-review of L-669CWD: the fix round of F1 to F3, head 49bf3656, task t-11077VOP

verdict: fit_with_fixes -- the blocker F1 is closed; two sentences of the records still need correcting (G1, G2), neither blocks

## Findings

G1 (does not block; fix with the new rows). `measure/runs/20261225-ci-go-speed/README.md:135-136`, the last paragraph. The forecast "a go-windows job between about 95 and 150 s is to be expected" rests on three `tools/free` times (39, 65, 75 s) that all had the tests' TMP and TEMP on drive D, the withdrawn form. A reader takes it as the forecast for the landed form. The arms of section 3 with those folders on drive C took 66.9 and 94.5 s. Replace the paragraph with:
```
Windows runners differ: with the tests' temp folders on drive D (the withdrawn form) `tools/free` alone took 39 s (first
probe), 65 s (run 51837362765) and 75 s (second probe) on three runners. With them on drive C, where the change leaves
them, the two probes took 67 s and 94 s, but there the build cache and Go's temp folder stood on drive C too. So these
numbers give no forecast for the landed form; its own runs do.
```

G2 (does not block; fix in the same edit). `forge/specs/20261225-ci-go-speed-lead-decisions.md:73-74`, end of D6: "its price is what the tests' temp folders on the fast drive gave (the numbers in the README, section 4)". Section 4 holds no such number, and new rows will not give it cleanly: the probes moved all the folders at once, and two CI runs stand on different runners (README section 3 says the first half itself). Replace from "its price" to the end of the item with:
```
its price was not measured apart: the probes moved all the folders at once
  (README, section 3), and two CI runs stand on different runners.
```

## Edges

R1: fixed: `.github/workflows/ci.yml:79` and the head comment, both equal to the replacement text of F1 character for character. The step writes GOTMPDIR and GOCACHE only; TMP and TEMP occur in the workflows only in that comment. `test_ci_setup_steps_in_workflow` is green.
R2: fixed: D3. Neither line means no pin and the runner's own Go; the false claim stands only as a named, corrected error.
R3: fixed: README sections 3 and 4, except G1. No `AFTER_ROWS`; the row of 51837362765 is marked "withdrawn after review"; section 3 says the change moves only the build cache and Go's temp folder.
R4: fixed: D6 and means (c), except G2. D6 says what was false, names the test, `questionFile` and a2bfecbe, and what is kept. The one "accident" left is the withdrawn claim, called false in the next sentence.
R5: fit -- the workflow diff is one comment and one `run:` line that writes two variables fewer; no new step, function, branch, variable or job.

## Standing lines

class completeness: walked the other places that could still tell the old story: "What the measurement showed" (corrected), means (c), D3, D6, README sections 3 and 4 (G1), both workflow files. Pull request 287 is still a draft with its placeholder body; that body itself says it is replaced, so no claim there is wrong yet.
Tests (Q5): fit -- no test changed, and no new behaviour to test.
Duplication (Q6), code quality (Q7), ratchets (Q9): none found: read every changed line; no ratchet row touched.
Hygiene (Q8): fit -- no CR in the added lines, no character outside ASCII in the three files.
One road (Q12), otherwise: fit -- no new choice; the step stays keyed on the runner.
residuals: none; G1 and G2 are fixes of this round.
replacement texts: G1, G2 re-read; not re-read: none.
probe: none -- the fix adds no new behaviour, and a workflow step has no local test that runs it.

## Trail

- Read: the first review; `git diff 0da08e38 697653c8` for the workflow, the decisions and the README; both documents whole; the stat of dbeefc36 (stores only).
- `git diff --stat 697653c8 49bf3656` over ci.yml, go_checks.py, ci-jobs.json, stub_test.go, the README folder and the decisions file: empty, so the merge changed none of them. `git diff origin/main 49bf3656 -- forge/ci-jobs.json | wc -c` -> 0.
- `python -B -m pytest forge/tests/test_ratchets.py forge/tests/test_go_checks.py -q -p no:cacheprovider` at 49bf3656 -> `323 passed in 9.01s`. The tree had one modified file, the session's journal.
- `grep -c "TMP=\|TEMP=" .github/workflows/ci.yml` -> 0, no lines. The task expected the GOTMPDIR line to count; it does not, because `GOTMPDIR=` holds `TMPDIR=`, not `TMP=`. Positive control, the same grep on the file at 0da08e38 -> 1 (line 78, the old step). `grep -c "GOTMPDIR="` at the head -> 1 (line 79).
- Not judged: the CI runs of 49bf3656 (51839169538, 51839169529) were in progress when read; whether the go-windows job stays under 150 s in the landed form is theirs to show.
