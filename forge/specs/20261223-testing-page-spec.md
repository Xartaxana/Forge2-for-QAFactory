# The dashboard's Testing page on free requests (L-608IMT)

Owner's words: W-749IMT (build it before the release), W-557AMX and W-558AMX (the old page's look, as far as the record gives data), W-688IMT (less code, no code per harness). What the runs hold and what they do not: `forge/specs/recon/20261223-testing-page-data.md`. The old form: `forge/specs/recon/20261213-t-10248AMX-old-dashboard-map.md`, Testing.

Outcome: a person opens the page and sees, per request that tested the product, what was looked at and how deep, the bugs and who found them, the tests by level and result, the verdict, what was not checked and why, what waits for them. The page decides nothing and writes nothing.

project differs: levels, severity words and places are the project's, shown as written, never mapped to ours. free agent: a free agent leaves prose only; nothing across requests.

## N1. The page (`tools/dashboard`, `data/dashboard.yaml`)

New file `testing.go`. It reads, for every request of the capture's spans, `free/<id>/plan.json`, `work.json`, `checks/<n>.md`, `save.json` through `s.ReadBounded(…, journal.MaxRecord)`. A request is on the page when its plan answers `tests_product` true; the others are one counted line.

1. **Cards**: requests that tested; bugs; tests passed / failed / not run; questions open; verdicts by word.
2. **Traffic light**: the existing donut over autotests: passed (green), failed (red), not run (amber). **Pyramid**: one bar per level, in the order of first appearance, width by count, coloured by the same three; under it one plain bar "looked at by hand" with the sum of looks. Neither is drawn when no request names tests: the line says "not recorded".
3. **Requests**: one tab for all (ticket, request, state, verdict, bugs, tests, questions) and one per request, newest first, as `by_request` does it. A request's tab holds:
   - the verdict and its reason;
   - What was checked: a row per target of the plan: name, weight, a column per tester (executor, checker 1, checker 2 …) with the number of looks, or `-` with the `not_looked` reason in the title and in the row under it;
   - Bugs: title, severity, found by, confirmed, file;
   - Tests by level: level, new or existing, passed, failed, not run, the run's file;
   - Not checked: what, why, what it waits for (`work.json::not_done` when `save.json` has no `not_checked`);
   - Questions open: each whole.

Rules.
- An absent field is "not recorded", never 0 and never an empty table. Records of 1.1.0 have no verdict, severity, tests or `not_checked`: the page shows the rest of them.
- The count of bugs over requests: per ticket, the union by `file`, the newest request's row wins; a file one request names for two bugs is told apart by its title; a bug whose file is gone from the project is left out of the count (the runs: two requests of LOCAL-1 with 6 and 6 rows are 6 bugs, one was merged into another and its file deleted). A request's own tab shows its rows as recorded.
- Questions of a ticket: those of its newest finished request.
- State: finished, waits for you, or open; from the journal's end and the last row of `stages.jsonl`.
- Any text goes through `s.RedactText`; a cell is one line, cut at 200 characters, whole in its title; questions and reasons are not cut. A file is shown as recorded, no link (the page's CSP and place do not change).
- A file that is missing, over the bound, not JSON, or of a wrong type: that part says "cannot be read: <why>", the page is built.
- Testing becomes the tab shown first. The Factory tab stays as it is.

The checkers' account is read by one function: `free/gates.go::blockAccount`, `accountEntries`, `looked` move to a leaf package `tools/account` that both `free` and `dashboard` import (dashboard cannot import free). N1 creates the package with the code moved word for word and its tests; N2 makes `free` use it and deletes its copy.

## N2. The facts that stand only in prose (`tools/free`, `data/assignments.yaml`)

`save.json` gets four things, written by the last stage (`performer free_final` and `part_final_again`):

```
"verdict": {"word": "ready | not ready | not decided", "why": "<one sentence: what decides it>"},
"defects": [{… , "severity": "<the word the bug's file gives, by the project's scale>"}],
"tests": [{"level": "<the project's word: unit, api, e2e …>", "origin": "new | existing", "passed": 0, "failed": 0, "not_run": 0, "run": "<the file with the run's output>"}],
"not_checked": [{"what": "<…>", "why": "<…>", "waits_for": "environment | person | nothing"}]
```

- `tests`: autotests run in this request, one row per level and origin, the last run counts; `[]` when none was run. Looks by hand are counted in the targets already and are not repeated here.
- `not_checked` merges the executor's `not_done` and the testers' `not_looked` that no other tester made good; it is what the answer names as not checked.
- The gate T4 (`gateSave`), only when the plan answers `tests_product` true: `verdict.word` is one of the three words; each defect has a severity that is not blank; `tests` and `not_checked` are lists; the three counts are whole numbers from 0; `waits_for` is one of the three. No check of the project's own words. When the plan answers false nothing new is asked.
- The brief says each field once, in the JSON it already shows, and that the numbers are the answer's own numbers.

## Edges

No free request; no request that tested; one request; two tickets; a request with no ticket; a running request with a plan and nothing else; a finished 1.1.0 record; a plan with 0 or 30 targets; a target named by a tester and not by the plan (left out); 0, 1, 3 checkers; a checker's file with no targets block; `looks` 0, 1.5, "3", null; a level of 80 characters, two levels that differ in case (shown apart); counts 0/0/0; a defect with no file, a file outside the project, a deleted file; texts with `<script>`, quotes, U+200B in a secret, Cyrillic; `save.json` null, `[]`, over the bound; a duplicate key.

## Tests

A table over small records for the rows above; one page over the shapes of the two runs of LOCAL-1 (rewritten small, no project text copied) with the numbers of the recon: looks 34, 13, 8; found by 2 and 6; 6 bugs over two requests. Gate rows of N2 at and beyond each limit. The page driven in a browser before it is accepted.

Estimate: N1 about 260 nonblank Go lines, N2 about 45 added and 40 moved out.
