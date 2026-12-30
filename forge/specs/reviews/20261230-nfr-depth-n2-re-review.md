# Re-review t-11689EZU: the fix of the nine findings (24fb3b92 to 0df03955)

F1 to F9: fit -- all closed as prescribed
docs/story.md, the sentence on the second stop: fit
expected list of 13 files: fit -- equals the measured diff
paragraph on W-986EZU: fit_with_fixes -- two repeats named without her word (G2)
note at the end of the depth spec: fit -- matches the built texts, says what was not run
outcomes.py: fit_with_fixes -- an onboarding's bare name passes silently (G1)
overall: fit_with_fixes. Nothing blocks.

## The nine
All closed. F1: `assumptions` is shown at the stop, and `story_test` does not load it. F2: the key takes any type, from a person's answer only. F3: `factory knowledge list` prints every live row. F4: 13 factory files and 4 of `measure`, as measured. F6: both forms of a name masked. The rest as prescribed.

## Findings

**G1. fix before merge. The onboarding's name is neither masked nor named.** `outcomes.py`, `RUNS` and `LEFT` (first pattern). Input `ao3-onboard-depth-1` in a report: unchanged, exit 0, and the judge knows the changed arm. Not blocking: the copies can be made again free. Both places, OLD `ao3-(?:free|request|story)(?:-depth)?` NEW:

    ao3-(?:free|request|story|onboard)(?:-depth)?

No test sees `-depth`. In `test_an_outcome_holds_no_word_of_its_arm` (no new row): OLD `by qa-story in ao3-story-1: ` NEW `by qa-story in ao3-story-1, after ao3-onboard-depth-1: `; OLD `("qa-story", "ao3-story-1", ` NEW `("qa-story", "ao3-story-1", "depth-1", `.

**G2. fix before merge. Two repeats do not say "the owner's word".** `depth-runbook.md`:
(a) step 2 offers `main`'s arm again with "its price asked first". OLD `(its price` / `asked first)` NEW:

    (a third paid run: the owner's word first, W-986EZU)

(b) step 4 calls N6 steps 1 to 6, and N6 step 5 makes a bad store row "a reason to repeat the run"; its price limit is not named either. Add at the end of step 4:

       A row of the store that fails step 5 there, a void run, or a stop by step 6 below: the onboarding is repeated only at the
       owner's word (W-986EZU). `money.price` over 20 USD: stop, no story is run, the Architect is told.

**G3. fix before merge. The command of step 8 is not found as written.** `depth-runbook.md`, step 8: `factory` is not on the window's path; `after.ps1` calls the program in the clone. OLD `` `factory record load --task <id> --section findings,checks` in `$w`, read only, `` NEW:

    `Push-Location $w; & ./.light-factory/factory/bin/windows-amd64/factory.exe record load --task <the folder's name under .light-factory/free> --section findings,checks; Pop-Location`, read only,

**G4. fix before merge. The list of origins leaves out two that the page has.** `assignments.yaml`, `story_plan`, item 8. A depth named in the request, or taken from what the project does, has no word and is bent to "their answer" or "by default". OLD `(their answer, the project's own rule and its place, or by default)` NEW:

    (this request, their answer, the project's own rule or practice and its place, or by default)

**G5. fix before merge. The second reader is not told where the types stand.** `assignments.yaml`, `story_plan_check`, step 2. Its page asks for every type "in the plan"; only the planner's brief names the place. A missing type may land in a finding, which the stop does not show; a changed depth may stay old in the checks. After `and of its `How checked`.` add:

     Its line on non-functional types is held against the `assumptions` row that begins `Non-functional types:`, which the person sees at the stop, and against `what` of the checks, which is all the tester gets: what is missing or changed is put right in both.

## Questions
Q1 spec fit: fit. Q2 silent points: fit_with_fixes (G4). Q3 seams: fit, additive.
Q4 siblings: fit_with_fixes -- `story_plan_check` is G5; the others named in the dispatch agree.
Q5 tests: fit_with_fixes -- `-depth` has no check (G1).
Q6 duplication: none found: the texts of all story steps read for a second rule on types.
Q7 quality: none found: two regexes. Q8: not rechecked. Q9: no ratchet row.
Q10 architecture: fit -- planner to report walked. VARIETY: fit, an unknown depth stops nothing.
Q11: fit, none moved. Q12 one road: fit, no language or project branch.
factory node: fit -- `project differs:` and `free agent:` stand in the spec by the first verdict; no harness is named.
otherwise: tried a depth said in the request (G4); a type put aside with a requirement (`not_checked` and one question); an unknown area (kept as text).

class completeness: every step that reads or shows the types; every repeat and every run name in both runbooks.
replacement texts: G1 to G5 re-read; not re-read: none. G1, G4, G5 applied to a scratch copy, tests ok; G1 on nine inputs, `ao3-wrapper` and `ao3-onboard.md` stay whole. G2, G3 not run: no PowerShell here.
probe: none -- `mutate_once.py` answered `invalid` (it takes no target under `measure/ao3-wrapper`). On the scratch copy, G1's test against today's `outcomes.py`: 1 failed (`depth-1` in the report), 5 passed; with G1: 6 passed.

## Trail
Read: the given files, `depth-runbook.md`, `outcomes.py`, the fix diff, the story steps' texts, schema and stages (story parts), `knowledge.go` (in part), N6 of spec 20261229. Not read: the type pages.

    go -C factory test ./tools/pages_check ./tools/rows        -> ok, ok (cached)
    pytest measure/tests/test_ao3_run.py                       -> 6 passed
    git diff --stat 3b86647e 0df03955 -- factory               -> 13 files
    scratch copy with G4, G5: pages_check, rows, free, record  -> ok, ok, ok, ok

CI of 0df03955 when read: in progress.
