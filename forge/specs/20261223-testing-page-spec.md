# The dashboard's Testing page on free requests (L-608IMT)

Version 2, after the plan review `forge/specs/reviews/20261223-testing-page-plan-review.md` (all 18 findings taken; its texts are written in here).

Owner's words: W-749IMT (build it before the release), W-557AMX and W-558AMX (the old page's look, as far as the record gives data), W-688IMT (less code, no code per harness). What the runs hold and what they do not: `forge/specs/recon/20261223-testing-page-data.md`. The old form: `forge/specs/recon/20261213-t-10248AMX-old-dashboard-map.md`, Testing.

Outcome: a person opens the page and sees, per request that tested the product, what was looked at and how deep, the bugs and who found them, the tests by level and result, the verdict, what was not checked and why, what waits for them; and over the project, every bug once. The page decides nothing and writes nothing.

project differs: levels and severity words are the project's, shown as written; one it does not name is blank and shown "not recorded"; the verdict words are the factory's default, the project's own wording stands in `why`.
harness: the page reads the journal and the record only, so an unknown harness gets the whole page (`dashboard/capture.go::Capture` makes a span per `free_start` before any transcript is read).
free agent: a free agent leaves prose only; nothing across requests.

## N0. One reader of the testers' account

`free/gates.go`'s `namedBlock`, `accountEntries`, `looked`, `sameTarget` (with what they need) move to `tools/journal`, which already holds the one reader both sides share (`journal.StageRows`), and `free` uses them there. One commit, no copy, no new package, no behaviour change.

## N1. The page (`tools/dashboard`, `data/dashboard.yaml`)

New file `testing.go`. For every request of the capture's spans it reads `free/<id>/plan.json`, `work.json`, `checks/<n>.md`, `save.json` through `s.ReadBounded(…, journal.MaxRecord)`. A request is on the page when its plan answers `tests_product` true. One line counts the others apart: did not test, project onboarding (`onboard.json`), plan missing or unreadable.

**Tab "All"**
- Two cards: requests that tested; bugs of the project.
- Requests, newest first, one row each: request, ticket, state, verdict, bugs, tests passed / failed / not run, questions open.
- Bugs of the project, one row each: title, severity, found by, confirmed, requests that name it, file. Joined by `file` with its `#anchor` over the whole project; the ticket takes no part. For each file, all rows of the newest request that names it count, its older rows do not; `found_by` comes from the oldest request that names the file. A row whose file lies under `free/<id>/`, or that has no usable file, counts by itself and the note says such rows may repeat between requests. Rows whose file is gone are one line: "N more: the file is gone".
- Tests, verdicts, questions and looks are never summed over requests.

**A tab per request**
- The first words of the request; two cards: the verdict with its reason ("no verdict asked or recorded" when absent) and the open questions.
- The traffic light (the existing donut: passed green, failed red, not run amber) and the pyramid (a bar per level, the last level of the record on top, width by count, the same three colours), side by side. Not drawn when there are no tests or all counts are 0.
- What was checked: a row per target of the plan: name, weight, a column per tester (executor, checker 1, checker 2 …) with its looks, or `-` and the `not_looked` reason in a row under it. A target only a tester names is a row after the plan's, weight "added". 0 targets: "no targets recorded".
- Bugs as recorded: title, severity, found by, confirmed, file.
- Tests by level: level, new or existing, passed, failed, not run, the run's file.
- Not checked: what, why, what it waits for. Absent: "not recorded; see the answer" with the answer's path. `work.json::not_done` is not used in its place: later testers may have looked.
- Questions open, each whole.

Rules
- An absent field is "not recorded", a null count too; never 0, never an empty table.
- State: the last row of one of `state.go::stateKinds`: finished, stopped, waits for you, open.
- Any text goes through `s.RedactText`; a cell is one line, cut at 200 characters, whole in its title; questions and reasons are not cut. A file is shown as recorded, no link.
- A file that is missing is "not recorded": a running request and one on route `work` never have some of them. A file over the bound, not JSON or not an object: that part says "cannot be read: <why>", the page is built. The bugs card says for how many requests the bugs are unknown.
- `looks` that `looked` refuses is `-`; 1.5 is shown as written; of a duplicate key the last wins, as `encoding/json` reads it. `check:1` is shown as "checker 1".
- Testing is the tab shown first; the page's label and `placeholder_testing` change with it. The Factory tab stays.

Markup: `page.go`'s template hard-codes `name="rq"` and `id="rq-N"`, `tab` holds one table and `Page.Views` all go to Cost. The ids and the group take the view's id as prefix, a tab holds several tables and notes, the page holds the Testing views apart. `page_test.go`'s "Cost checked" row changes.

## N2. The facts that stand only in prose (`tools/free`, `data/assignments.yaml`)

`save.json` gets, from the last stage (`performer free_final` and `part_final_again`):

```
"verdict": {"word": "ready | ready after your checks | not ready | not decided", "why": "<one sentence: what decides it>"},
"defects": [{… , "severity": "<the word the bug's file gives; `not set` when the file says so>"}],
"tests": [{"level": "<the project's word: unit, api, e2e …>", "origin": "new | existing", "passed": 0, "failed": 0, "not_run": 0, "run": "<the file with the run's output>"}],
"not_checked": [{"what": "<…>", "why": "<…>", "waits_for": "environment | person | nothing"}]
```

- `verdict` is left out when the request asks for none.
- `tests`: autotests run in this request, a row per level and origin, from the lowest level up; per test its latest result in this request counts; new: a test written in this request; a count nobody recorded is null. Nothing is rerun to fill a field.
- `not_checked`: what the answer names as not checked.
- The gate T4 checks only the form of what is present: a wrong type, a negative or fractional count, a `verdict.word` outside the four. An absent field, a null count, another `waits_for` or level is no problem. A record written by the old brief closes as before.
- The numbers are the answer's own numbers; the brief says each field once, in the JSON it already shows.

## Order

t-10897IMT merged, then N0, then N1 and N2, then L-623IMT (the story's code leaves). N2 also owns `rows/testdata/briefs/golden.json` and `amend-rows.txt`.

## Edges, beyond the rules above

No free request; none that tested; one; a running request with a plan and nothing else; a finished 1.1.0 record; 30 targets; 0, 1, 3 checkers; a checker's file with no block; a level of 80 characters, two that differ in case (shown apart); a defect outside the project; three defects in one file, named again by a second request; texts with `<script>`, quotes, U+200B in a secret, Cyrillic; `save.json` null, `[]`, over the bound.

## Tests

A table over small records for the rows above. One page over the shapes of the two runs (rewritten small, no project text copied), with two different tickets: looks 34, 13, 8; found by 2 and 6; 6 bugs over two requests; `found_by` of the shared files is the checker's. Gate rows of N2 at and beyond each limit. The page is driven in a browser on the two runs' folders before it is accepted.

Estimate: N1 about 230 nonblank Go lines, N2 about 25, N0 about 0.
