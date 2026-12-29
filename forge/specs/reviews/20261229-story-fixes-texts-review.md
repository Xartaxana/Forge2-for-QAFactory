# Review of the texts of the story fixes (t-11572CWD, 29.12.2026)

Tree `C:/QAFactory/forge2-wt/story-road`, read at 14ee1e56e. HEAD moved to baddb197e during the reading; that commit touches only `forge/` and `logs/`.

## Verdict lines

- role rule (af38e5b0a): blocker -- it does make the owner's example one test, but it also joins different faults (F1) and weakens "only their own" (F2). `failure_class: spec`
- texts of part A: fit_with_fixes -- F7, F10, F11
- briefs changed by N1 to N4: fit_with_fixes -- F8, F9
- otherwise: fit_with_fixes -- cases tried are listed below; F3, F4, F6 and F11 come from them
- one road (Q12): fit -- no language, runner or project decides a rule; F3 restores the lost clause on a framework without parameters
- project differs / free agent / harness: fit_with_fixes -- F3; the free road gets the role rule, because `free_execute` and `free_final` read `automate` and `test-code` whole; nothing depends on a harness
- VARIETY (Q10): fit -- nothing new blocks or passes on an unknown value. The commit names no AR; no field or producer is touched
- DUPLICATION AND CONSISTENCY (Q6): fit_with_fixes -- the role rule has one home, `test-code`; three pages point there or repeat it; F1, F5 and F6 are the contradictions
- CODE QUALITY (Q7): none found: no code in this scope
- tests (Q5): n/a -- text
- docs: fit -- `docs/story.md`, `docs/safety.md` and START agree with the briefs (their changed lines read, not the whole pages)
- class completeness: axes walked: role, value, state, fault, place, account, known red, parallel work; pages automate, test-code, test-design, check-selection, levels, test-data, test-case, api-and-contract, security, and the criteria in craft-pages.yaml
- probe: none -- texts, no new behaviour

## Findings

**F1. BLOCKS (spec). The exception takes away the rule it stands in.** `craft/automate.md`, "Lists are not multiplied":
"Faults with the same expected result are values of one test; those with different ones are different tests, unless the steps are the same and only the value, the role or the state differs: then the expected result is part of the row".
`craft/test-code.md`, role bullet: "The same holds for one action from several states or settings."
Two faults of one button nearly always have the same steps and another state. Input: "add to cart" when the book is sold out, and when the cart already holds the full stock. Before: two tests, as the spec settled ("Sold out and full stock stay two faults: their expected results differ"). Now: one. The paper check's F3 refused this joining: it put major bugs of different causes into one test.
The page's own example breaks too: "'a payment refused leaves the balance unchanged' stays its own test, because its setup and fixture differ". The owner spoke of roles only.
Replacement in `automate`: "those with different ones are different tests, also at one place. The same steps taken by several roles are one test whatever each role gets, as the `test-code` page says."
In `test-code` the sentence on states and settings goes (F3's text leaves it out). Values keep their own bullet; repeated state transitions keep the transition table of the catalog.
In the critic's line, both files (`automate.md`, `craft-pages.yaml`), "also when only the role or the expected result differs," becomes "also when only the role, or the value and what it is to give, differs,".

**F2. BLOCKS (spec). The member's row cannot see a leak.** `test-code`: "neither asserts the whole list or its count, which others on the stand change." The requirement is "only their own data". Input: the product returns the member's records plus records with no owner. The first record is there, the other account's is not: green on a broken product. The reason given does not hold for an account made for this test, since nobody else changes its list; the same page asks "equality for an exact value". Replacement: in F3.

**F3. Fix before merge (spec). What the role bullet leaves out.**
- *The control.* "Another expected result is no reason for a second test body; other steps are." The page also asks a refusal for "the same credentials making an allowed call", and `check-selection` for "an allowed call by the same account". That call is one more step in the guest's row only: a worker splits the test or drops the control. A guest with no account has no "same account" at all.
- *Two roles with one result.* "A second value of a class already tried is surplus." Input: a guest and a suspended member are both refused. The critic may now answer `drop`, while `test-design` says "Every deny cell is a check".
- *A known red.* `automate`: "The only test of an ordinary path takes no check known to be red". Input: the guest gets in, a known bug. A reader may pull that row out, though each row is a run with its own colour.
- *No parameters.* The earlier clause for a framework without them went with TC-2.
- *A role nobody has an account for, and an action that changes data,* are not named.

The whole bullet, replaced:

"- The same steps taken by several roles are one parametrised test, also when each role ends with another result: a row is the role, its account (none for a guest who is not signed in) and what it is to get (a guest is refused, a member gets their own records, an admin everyone's). Where the framework has no parameters, use its own way that keeps each role's name and failure apart; where the person or the project wants a test for each role, it is so. Another expected result is no reason for a second test body; other steps are, but the control of a refused row is not: that row asserts the reason the product names, or an allowed call by the same account (for a guest, something open to everyone), and that nothing was shown or changed. Each role the product tells apart is a class of its own, also when two get the same result. Each role is a run of its own, in its own signed-in state, so one red hides no other, and a row known to be red stays here. A role you can get no account for keeps its row, and its result is said as not run, with what would give it. What tells the rows apart is made for the test: a record of the member's and one of another account's; where the action changes something, each row has records of its own. The member's row asserts that the first is there and the second is not, the admin's that both are. Where the member's account was made for this test, its row also asserts that nothing else is in the list; no row asserts a list or a count that others on the stand change."

**F4. Fix before merge (spec). `check-selection` is left behind, and it is the planner's page.** "Check an access rule per role the product distinguishes, as parameters of one check where enough". "Where enough" lets the planner split again, and the allowed call has no answer for a guest. Replacement: "For a guest with no account the allowed call is something open to everyone. Check an access rule per role the product distinguishes, as one check with a row a role, each with its own expected result;".

**F5. Fix before merge (spec). `test-code`, "One setup and action", still gives a way to split.** "a differing set of Thens is a consolidated scenario or a test kept apart for another setup, surface or fixture". Another signed-in account is another fixture to many readers. After "said in words" add: " (another role signed in is none of these: the bullet on roles, below)".

**F6. Fix before merge (spec). The admin's row has no permitted account.** `test-data`: "With neither, create an account with a generated name; never a global admin." The role bullet needs an admin. A careful tester leaves that row out. Replacement for the last words: "never a global admin, but for the admin's own row in a check of what each role gets: that account is the project's or the person's to give."

**F7. Fix before merge (spec). The second reader plans by the weaker row, against the person's words.** `story_plan_check`, step 3: "So is a requirement weaker than the person's words, or a row against an answer of theirs." "So is" can be read as "is never changed" or as "is a question". Read as a question (the plan's intent), step 5 adds: "With no way to ask, a doubt stays an `Open question:` row and the plan goes by what stands". With the stop lifted, the weaker row is what gets tested, while the same brief says "What the person answers decides". Replacement: "A requirement weaker than the person's words, or a row against an answer of theirs, is such a question too: until they reply add the row that says their words in full, with the request or the answer as its source, and check that one; the weaker row stays."

**F8. Fix before merge (spec, N2 against the older brief). Two orders for one change.** `part_said_midwork`: "a changed plan with the `findings` row that begins `Plan changed:`". `story_plan_check`: "what they asked for needs no `Plan changed:` row". Input: words that arrive while the second reader works. Without the row the critic, who reads those rows, does not learn of the change. After "and names `question %(n)s`" add: ", also where your brief asks for no such row".

**F9. Fix before merge (spec, AS-22 against N1). `drop` goes back, and the return does not say how to do it.** Critic: "Put every `join` and `drop` into one finding". `part_check_return` speaks only of "When a test joins another". Input: a dropped test. Its links point at a test that is gone, and nobody checks that the named tests assert everything it did. After "keeps its test: say so." add: " When a test is dropped, first see in the files that the tests named assert all it asserts; then give them its links, end its row, and say it in the same `Tests changed:` row. What they do not assert keeps its test."
The same gap for tests added after the report: in `part_answer_list` of `story_test`, after "not the whole set.", add: " A test added, joined or dropped for an answer is said in the `findings` row that begins `Tests changed:`."

**F10. Fix before merge (spec). The list the person sees has no place for a role, and its count differs from the report's.** Schema, `planned_tests`: "its name, the numbers of `then` it proves, its values and places". The owner's example counts as 1 in "autotests proposed", and as 3 in the report's run, since "a row of a parametrised test counts as a test". Replace "its values and places;" with "its values, roles and places, and how many runs when more than one;". In `links.assert`: "its value, role or place". In `automate`, How many tests: "the values, roles and places it carries".

**F11. Fix before merge (spec). Two lines leave the act or the case open.**
- `part_safety`: "The product's own code from anywhere but what this request, the project or the person gave" names no act, though the list is of "acts". Replacement of its start: "The product's own code: looking for it, fetching or reading it anywhere but in what this request, …".
- `second_tester`: "with a user, records and a browser or device of your own". Input: the project gave one account. "In turn" stands only on `test-data`, which this brief does not carry. Replacement: "…of your own; where one has to serve several, take turns, as `%(task)s/pages/test-data.md` says under Names and isolation."

## What holds

- **Do the pages agree on the owner's example?** On one test: yes, on every page a planner, second reader, tester, critic and free executor reads. What is left is F1 to F6. The planner's and second reader's briefs do not carry the bullet itself, but `test-design` states the rule there whole ("the cells of one action are rows of one test"), so nobody depends on a page he lacks.
- **One sign-in per role, own user for whoever works at once:** no clash; each run uses the saved state, and F3 gives a changing row its records.
- **Sent-back repair, whole set once, no run in the report:** first_run, first_bug, the return and the report say the same.
- **What is dropped, surplus, missing (W-954CWD):** the critic is asked all three. `Compared:` has its writer (second reader) and reader (critic). `Tests changed:` has the tester, the critic and the report.
- **A free request with no plan list:** `automate` covers it (whoever writes the tests makes the list; it stands in the report).

## Otherwise: a case each choice does not name

| choice | case | what happens |
|---|---|---|
| role, value | an order's state | by F1's text: a value, a fault or a transition table, by its meaning |
| `drop` | half covered by others | F9: what is not asserted elsewhere keeps its test |
| who ends with what | a role with no account | F3: kept, not run, said |
| words during work | no way to send | `next` hands them over: holds |
| own user | one account | F11 |

replacement texts: F1 to F11 re-read in place; not re-read: none. F3 was read on five inputs: the owner's list, a cancel that changes data, two refused roles, a known red guest row, an admin with no account.

## Trail

- Read whole: the spec of part A, `RULES.md`, ROLES `## critic`, `automate`, `test-code`, all story rows and return, stop and midwork parts of `assignments.yaml`, `record-schema.yaml`, `free-stages.yaml`, the commit af38e5b0a.
- Read in part: `test-data`, `check-selection`, `test-design`, `levels`, `test-case`, the free rows, `craft-pages.yaml`, the plan, the paper check, owner words W-894 to W-960.
- Search `grep -rniE "\brole(s)?\b"` and `"same steps|same action|parametri|parameter"` over `craft/`; control: both find the known lines in `check-selection` and `test-design`.
- Rendered 27 briefs in a scratch copy (`TestShippedStoryWalk`, ok). The role bullet stands in the tester's part 2 and the critic's brief; "the cells of one action" in the planner's and second reader's; the isolation rule in the tester's part 2 alone.
- All replacement texts but the last one of F9 were put into the scratch copy, then one run: `go test ./tools/rows ./tools/pages_check ./tools/record`: ok, ok, ok. `go test ./tools/free -run "TestShippedStoryWalk|TestFactoryPartInEveryBrief"`: ok; the new role bullet stands in the re-rendered briefs of the tester and the critic.
- Nothing was written in the tree under review.
