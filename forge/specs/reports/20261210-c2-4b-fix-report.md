# Fix report t-10068PKP (C2-4 second half), round after review 20261210-c2-4b-pages-review.md

Fixes (page:line at the new tree)
- F1 fixed: perturbations.yaml:1-end, JSON (`schema`, `note`, `axes`), two-space indent; header comments dropped, one `note` string.
- F2 fixed: stand.md:22 "Never switch a branch of a product or tests repository"; the K1 anchor run is in the witness (control `zz no such rule` absent).
- F3 fixed: deep-look.md:7 one sentence (techniques chosen by surface and risk, none owed by count); :13 "For each request and field you take, judge which axis fits the surface."
- F4 fixed: deep-look.md Examples: requirement 'more than 4 seats is refused with a message'.
- F5 fixed: stand.md:16 new line, control and requirement quote, (amend:A33).
- F6 fixed: stand.md:18 "The stand is wrong" sentence dropped.
- F7 fixed: exploration.md:18 cut sentence dropped; "handed or asked with what you saw, never dug into here".
- F8 fixed: perturbations.yaml request_failure kinds, the json's own words.
- F9 fixed: "a client call may not fail on an error status".
- F10 fixed: deep-look.md:22 manual-pass pointer dropped.
- F11 fixed: stand.md:22 keeps amend:A35 alone; stand.md:8 amend:A9 dropped, refs:A29 kept, (Lead rules the id for A9 edges, review Q3).
- F12 fixed: stand.md:19 run-unique tag sentence tagged (amend:A33) apart from refs:A30, slices:A9. Tell the test-code owner (test-code.md:23 lacks it).
- F13 fixed: deep-look.md:16 "in the page itself, not in a summary of it".
- Ruling applied: stand.md:13 and :14 (parallel_max, questions pointer) end (card:C2-4).

Runs
json.load perturbations.yaml: 4 axes, each with subject (request_failure, keyboard_input, reload_mid_operation, session_transition).
witness (scratchpad t-10068PKP-1/witness.py, not committed): RESULT PASS; anchors `second route` 1, `generated name` 1, `never switch a branch` 1, control `zz no such rule` 0; negative control fails as expected. refs.py check: refs: green.

Needed from integration: forge/mechanisms.json row for factory/data/perturbations.yaml:
{"id": "factory/data/perturbations.yaml", "protects": "the deep look breaks the flow the way the world breaks it (failed request, keyed input, reload mid-save, guest-to-account merge) with one oracle per axis, not by what the code does.", "origin": "A26, card C2-4, perturbations.json of the old package.", "cost": "about 45 lines of data, read whole with the deep-look page.", "pays": "the performer of explore and reds stages, the critic judging their rows.", "detector": "a caught bug the deep look would have found and did not, read at calibration; json.load plus 4 axes with subject in the card witness.", "skip": "a project's own axes are knowledge entries beside it; an axis is added by a commit naming the caught bug."}
