# Why the factory's tests pass by the project's means and are too many (L-697CWD, 27.12.2026)

Asked by the owner's words W-861CWD and W-859CWD. Read by the Lead, session de7766db, in the records and transcripts of
thin pass 3 (`measure/runs/20261226-story-thin-3/README.md`): run folders `thin3-request-1`, `thin3-story-1b`,
`thin3-story-2` on the owner's computer (`.light-factory/free/<request>/` and `harness/raw-*.jsonl`). A script listed the
files each worker's tool calls name; a second search by bare words (`automate`, `test-code`, `BEST_PRAC`, `pages/`) was
the control, and it found the pages the same workers did open. The seeds and the traps were not opened. One request and
two stories: a direction, not a rate.

## The request (r-89cd1e10)

1. **The executor had the pages by name and opened neither.** `plan.json` gives the action `write-test` the pages
   `automate`, `test-code`, `test-data`. The executor's tool calls open `bug.md`, `report.md`, `questions-to-person.md`
   and no other page. `bug.md` is the page its brief orders read "before you write the first bug"; the pages of an action
   are only offered ("read a page when its action comes").
2. **The project's rules reached it as one knowledge row.** KN-19 retells `TEST_AUTOMATION_BEST_PRACTICES.md` and does not
   name `expectUrl`; no worker of the request opened the file itself. The plan lists it among `sources`. The executor did
   print `BasePage.ts`, where `expectUrl` stands, and still checked the address directly: seeing the member was not
   enough here either, so the search of one's own files and the checker carry the weight.
3. **No checker was asked about the tests.** The two checker groups are `deep-look, manual-pass` and `api-and-contract,
   concurrency, test-design`; `automate` and `test-code` are in none. The planner is told to take the checkers' pages from
   the actions that examine "the subject of the request itself", and it read the written tests as no part of it. Neither
   check file has a row about the tests' code.
4. **12 of the 33 tests were written after the last checker**: `work.json` counts 21 by the executor; the last stage added
   the files `cart-session` and `cart-consumers`, the answer turn the rest. The last stage's brief says nothing of how a
   test is written; it opened `bug.md` and `report.md` only. Of the three breaks of row 11 sign (c) one is in
   `cart-session` (sign-in by raw ids), two are the executor's (sign-out, the address check).

## The stories (r-4f2b1d76, r-70499e3a)

5. **One tests row per check.** 57 of 59 and 46 of 47 rows of the record name one check; the plans hold 58 and 69 checks
   marked auto. The number of tests is settled in the plan, one check for each surface and state, and the tests stage
   carries it over.
6. **Nobody weighed the number.** Both tests stages opened `test-code.md`, neither opened `automate.md`, where the number
   is decided. The tests critic's brief asks whether each test shows its check and can fail, not whether it is needed; no
   finding of either record speaks of merging, folding or the framework's members (the search printed notes only).
7. **The craft gave no end to parameters.** It says to parametrise one setup and action, and nothing says when one more
   row adds nothing. Three screens by two ways to lose a session made six red tests of one cause in story-1b; adding from
   a filtered list, four; simultaneous adds, five.
8. **Reading was not enough for the framework's members.** Story-2 opened the project's rules and `test-code.md` whole and
   still passed by `expectUrl` and the sign-out member. The page said "searched for before writing" and gave no move that
   would show the miss.

## What was changed (branch w/tests-by-practice)

- `automate.md`: a test is judged by the expected results its asserts prove, not by the count of checks (W-863CWD); it
  is extra when other tests at the same or a lower level assert all it asserts and no wrong change turns it red alone; one cause, one red.
  `test-code.md`: open the rules, base classes and surface objects first, use the smallest member, search your own files
  at the end. Both also as questions to oneself, which on `test-code` are the critic's criteria too; on `automate` the
  number of tests is also a critic line. Pointers from `red-analysis.md` and `check-selection.md`; `bug.md` accepts the
  red run's output in place of a folded test.
- The free request's briefs: the executor and the last stage read the two pages and the project's own rules before the
  first test; one checker group always holds `test-code` when the plan writes tests; a checker's row may be a flaw of what
  the first tester wrote; the last stage puts such a flaw right.
- Calibration row K18 counts the plans that write tests and give no checker `test-code`. It reads only the plan; extra
  tests and passed-by members are read by rows 7 and 11 (c) of the next comparison.

project differs: how many tests -- the person's or the project's word is followed; where the project's test rules and
classes stand and what they are called -- the performer finds them; a project with none -- its existing tests are
followed and that is said; a surface with no screens -- the page speaks of any interface.
free agent: no worse: the same rights and tools, two pages read and one checking step more, only when autotests are
written. Harness: text of pages and briefs only, no harness named.

Siblings: `levels.md` (merge candidates) says when to join checks and stays; `test-design.md` chooses examples for looks
and tests alike and is not narrowed, since fewer looks would lose bugs; `regression.md`, `test-case.md`: nothing on the
number of tests.

## For the plan of the story on the request's road

The story branch's own briefs were not touched. They need two things the pages alone do not give: the tests critic is
asked whether each test is needed and whether the framework's members are used, and the plan does not fix one test per
check.

## Decided by the Lead, for the Architect's check

1. The plan rule "one checker group holds `test-code`" is brief text with a count in K18, not a gate in code. Reverse: a
   third tied page in `factory/data/free-stages.yaml`, about 25 lines of Go.
2. Only `test-code` goes to the checker, not `automate` too: one page more costs one more checking step, and the question
   about extra tests stands on `test-code`.
3. The last stage may still write tests. Forbidding it would leave the checkers' own bugs without a failing test.
4. Of the three values at an edge two become rows of a test and the third stays a look (critic's finding F1): no wrong
   edge turns the third red alone. The page's example lost two rows.
5. Reds of one cause are folded to one before hand-over; a second needs a said reason.
6. The Architect's measure, by the expected results the asserts prove, stands with one addition: the same expected result
   alone does not make a test extra (two edges of one range share it and fail apart), so the wrong change stays the test.
7. The seven fixes of the last verdict were checked by the Lead as a last round of wording, with no fourth critic pass.

## What is not proved

The change of behaviour is proved only by a live run. Owed: one free request with the factory on the seeded MyBooks stand
(the task and the answers table of thin pass 3), read by row 7 by roots, row 11 sign (c), K18 and the count of tests.
Price of the last such run: [private] USD and 58 minutes, judging apart; the new checking step and the pages read add to it
(estimate, not verified: about 1 USD). It is not started: it needs the owner's word.
