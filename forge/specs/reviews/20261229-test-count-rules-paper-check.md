# The five rules on fewer tests, applied on paper to the fifth pass (t-11547CWD, 29.12.2026)

**Answer.** Read with the mended wording below, the rules bring story-1 from 80 tests to **43** and story-2 from 119 to **53**; no bug loses its only red test. Read as the plan words them now, they are not safe: rule 1 can delete the only red tests of two bugs in each story, one of the two major, and rules 1 and 2 give two readers different lists. The time falls by about 30 % and 40 % (estimate), nearly all of it from the waits after a lost connection and very little from the number of tests.

Verdicts on the rules as the plan words them:
- rule 1 (a server rule once, on the API): blocker -- "one test on the screen" allows a reader to drop the only place where a bug shows (F1, F2); failure_class: spec
- rule 2 (lists are not multiplied): fit_with_fixes -- it joins along the wrong list: different faults of one button in one test mix major bugs (F3), and it contradicts rule 1 (F1)
- rule 3 (values as data of one test): fit_with_fixes -- silent on a value that is let in, on the time limit and on an action that uses up its start (F4, F5)
- rule 4 (a small bug is an assert): fit_with_fixes -- it would turn the ordinary-path tests red for low bugs (F6)
- rule 5 (the list at the second stop): fit_with_fixes -- it covers only a test added to the list, not one split, joined or dropped, and no story without that stop (F7)
- class completeness: all 43 + 64 code places walked, each red of both builds followed to its new place; axes: place, fault, value, role, level, state left behind, time limit, own-red-or-shared
- otherwise: tried a product without screens or a server, a run without the second stop, a product whose code cannot be read; the first two break the present wording (F7, F8), the third had no answer and has one in the mended rule 1
- one road: the mended wording names no language, tool or product
- probe: none -- a reading of texts and finished tests; no run allowed
- replacement texts: rules 1 to 5 re-read; not re-read: none

## Sums

A test is one run of a body (a parameter row counts); a body is one `test(` place in the code. "After" follows the table at the end and is exact under it.

| | tests now | tests after | bodies now | bodies after |
|---|---|---|---|---|
| story-1 api | 21 | 11 | 12 | 11 |
| story-1 e2e | 59 | 32 | 31 | 27 |
| **story-1** | **80** | **43** | **43** | **38** |
| story-2 api | 30 | 12 | 18 | 12 |
| story-2 e2e | 89 | 41 | 46 | 38 |
| **story-2** | **119** | **53** | **64** | **50** |

How far the present wording lets readers part (estimate, from the places named):
- fewest, about 39 and 47: every fault of a button in one test, focus inside the ordinary-path tests;
- most, about 51 and 65: "the same start" read as "the same screen", so C5, C6, C18, C23, C26, C39, C42 and D11 to D13, D20, D24, D33, D37, D47, D48, D56, D62 keep separate runs.

## Time (estimate)

Sums of test times on the seeded build, all of them read from the run output: 391 s and 807 s.

| | story-1 | story-2 |
|---|---|---|
| tests that go | -33 s | -199 s (156 of them five rows of D57) |
| the three places pressed first, then one common wait (C29, D57, D58) | about -80 s | about -123 s |
| left | about 280 s | about 485 s |

- Joining values saves almost nothing: each red value still waits its full 5 seconds. The api tests that go save about 7 s in both stories together.
- So the success line "not more than 45 and 60 tests" can be met by loops that save no time and no money. Put the time of the run, and the seconds spent waiting, beside the count.
- With `retries: 1` in the project's settings a joined red test repeats all its values.

## Bugs

**With the mended rules: none loses its only red test.** Every bug marked major or critical that has a red test today also keeps a test which no other bug turns red.

**With the present wording these could go, without a word:**

| bug | only red tests | how it goes |
|---|---|---|
| story-1 bug 07, story-2 BUG-06, major: the stock message vanishes on the book page | C16, C22 "page"; D28 "book page" | rule 1 keeps "one test on the screen"; the card and the wishlist are green |
| story-1 bug 10: the cart field refuses silently | C36 "0", "1.5" | rule 1 sends allowed values to the API; "21", the stock refusal, is green |
| story-2 BUG-20: 0 in the cart field gives no message | D42 "zero" | the same; "above stock" is green |
| story-1 bug 13, one face of it: the book stays saved after a lost answer | C29 "after the server, wishlist" | rule 2: a missing cell "is no gap"; the card and the page are green |

Two more stand on one row each and must not be taken for repeats: story-1 bug 01 (C43 "other books") and story-2 BUG-01 (D16 "another book"), both critical, red on the seeded build only.

BUG-26 of story-2 has no red test today and gets none.

**What gets thinner, with no red lost today:**
- an add completed after the page is gone is shown at one button, not three (D57). If the repair is written at each button apart, two of them are unwatched;
- roles: guest or signed-in only (C1, D1), no admin (D23);
- a book deleted meanwhile at the page and the wishlist (D31); a cut connection on the cart (D48).

**Bugs that share a red test after the joins**, told apart only by the words of the failed check, so each check must name its place or value:

| test | bugs |
|---|---|
| C5 | 03 and 04 (already together today) |
| D20 | BUG-27, BUG-28 |
| D35 | BUG-09, BUG-17 (as today; D7 is red for BUG-09 alone) |
| D37 | BUG-17, BUG-29 |
| D42 | BUG-03, BUG-20 (D41 is red for BUG-03 alone) |

When one of two is mended, such a test stays red: the fix is seen in the output, not in the colour.

## Findings

All eight are to be mended before the texts are written; F1 and F2 block.

1. **F1, blocks. Rules 1 and 2 contradict each other on a refusal.** Rule 1: one test on the screen, "not a test for each button". Rule 2: all faults of a button that has its own code. The stock refusal is both. Input: the three "stock message stays readable" tests; a rule 1 reader keeps the card, and a major bug is gone.
2. **F2, blocks. Rule 1 does not know that a field can have a rule of its own.** The server refuses 1.5 correctly (C2, D2 green) while the page turns it into another number (C14, D21 red). "Allowed values are checked once, on the API" cuts C14, D21, C36 and D42 to one value, and does not say which.
3. **F3. Rule 2 joins along the wrong list.** By button, the page test of story-2 is red for BUG-06, BUG-07 and BUG-29 together, and the wishlist test of story-1 for 13 and 14; mending one major bug never turns the test green. By fault, with the buttons as steps, there are a few tests more (43 and 53 against about 39 and 47), a red nearly always means one bug, and three places share one 30-second wait.
4. **F4. Rule 3 and a value that is let in.** "A separate run if the value spoils the state": on a faulty product every bad value spoils it (1.5 becomes 15 in the cart), so a strict reader splits C14, C36, D42 again. `test-code` already has the answer: read the state after each value and put it back.
5. **F5. Rule 3 and the time limit.** The project stops a test after 30 s. D21 as one test needs about 39 s, D42 33 s, D47 34 s: the last values would never run, and the output would say "timeout". Nor is the opposite edge named: a sign-in that merges and a placed order use up their start, so C28, C38, C43, D38, D53 keep two runs.
   - Values that go in together are a third case. In D15 each book has its own line in the result, so one sign-in serves all; in C28 one general notice would answer for both books, so they stay apart. If one value breaks the whole request, all are red, and a run of each alone has to find the cause.
6. **F6. Rule 4 has two gaps.**
   - Read literally, the focus check (minor) joins C13, C20, D19 and D59. These are the tests of the ordinary path; they would be red until a low bug is mended, and a real break there would change nothing in the colour.
   - "Small" is not said by whom or when. By the stories' own marks 16 of story-1's 24 bugs are minor. Whether a test already walks the place is the better question, for any bug.
   - Its carrier does not fit: W-905CWD speaks of invalid values, not of small bugs.
7. **F7. Rule 5 covers one direction.** A tester who cannot join, or drops a test, says nothing. A story entered at the tests has no second stop. "What each proves" has to be the expected results, else the list is a list of titles.
8. **F8. The words "server", "API", "screen" and "button"** do not fit a library, a command line or a device. The mended texts say place, lowest level and shared part.

In a joined test every check that can be red must be non-stopping, or the first red hides the rest. Under that condition nothing in the table waits behind a red. Today C18, C22, C23, C36, D21, D28 to D30, D37, D42, D57 and D58 hold a stopping check.

## Mended wording

**1. A shared rule is tried once.** A rule that one shared part of the product holds (a limit, the allowed values) is tried with all its values once, at the lowest level that shows it. Each place that handles the answer with work of its own gets one refusal: the reason is shown, it can be read, nothing was changed. A place that itself changes or checks what is entered holds a rule of its own, and its classes of values are tried there. Say from the code or from a look whether the work is shared; where you could not tell, treat the place as having its own.

**2. Lists are not multiplied.** Each place with work of its own has one test of its ordinary path. A fault is one test that walks these places, a step for each, with a record of its own and a message that names the place. Faults with the same expected result are values of one test (rule 3); faults with different expected results are different tests. A pair of place and fault that is left out is no gap when you name the check that shows it and the code or the look that says the place has no work of its own there.

**3. Values are data of one test.** Values of different classes are tried one after another in one test when the action and the kind of expected result are the same. Each value gets a fresh record, or the state is put back after it, also when the product wrongly let it in. Each check names its value and does not stop the rest, and the test's time limit is long enough for every value to fail. When the action uses up the start (it can be done only once from there), the values go in together if the result shows each of them apart; if it does not, each value keeps a run of its own.

**4. A bug first looks for a test that is already there.** Before a new test is written for a bug, look for one that already walks that place in that state: the bug becomes a check in it that does not stop the rest. Two exceptions. The only test of an ordinary path takes no check known to be red; small bugs with the same action and expected result then share one test, the places as steps. And a bug that loses data or money, or blocks the use, keeps at least one test that no other known bug turns red.

**5. The person sees the list of tests with the plan.** It says how many there are and, for each, which expected results it proves and which values and places it carries. A test that is later added, split, joined or dropped is named with its reason where the work is reported. Where the work has no such stop, the list stands in the report.

One place where two readers can still part: sold out (C19, D26) and full stock (C22, D28) may be read as one fault. I kept two, since sold out also marks and disables the button; joined, the sums are 42 and 52.

Traced on one input of each kind:

| input | result |
|---|---|
| stock refusal at three buttons | one test, the page still red |
| 1.5 in the page field, green on the API | stays, as a value |
| lost answer at the wishlist | stays, as a step |
| focus after a keyboard add | one test of three places, ordinary path green |
| sign-in with a lowered and with a sold-out book, one general notice | two runs |
| sign-in with books held in five ways, each with its own line | one run |

## Sentences on the pages that contradict the rules

`automate.md`:

| sentence | what to do |
|---|---|
| "you choose how many tests carry them" | change: the plan's list says how many, a departure has a reason (rule 5) |
| "Parametrise when setup and action are the same: the data and the expected value are the parameter's data, and each row names the case or cases it proves" | change: data of one test; a run of its own only by rule 3 |
| "a value of another equivalence class is never extra, as a parameter of the same test" | keep the first half; "as data of the same test" |
| "then one test for it, added and never multiplied by another list" | change: a step of the fault's test (rule 2) |
| "Another stays when it stands at another place or another way in that can stay broken after the first is mended" | change: it stays as a step with its own message |
| "the values of other equivalence classes stay as parameters of the one test, red together" | change: as data |
| "a parameter row counted as one unless its value is of another class" (How checked) | the exception goes: a row is asked why it is not data |
| "a parameter whose value is of another class, an edge of a range among them, is no finding, also when one cause turns all of them red" (critic) | change: the value is no finding, its separate run is one unless rule 3 allows it |
| "are one parametrised test with five parameter names" (example) | change: one test with five named values |

`test-code.md`:

| sentence | what to do |
|---|---|
| "One setup and action is one parametrised test whose parameter id names the case or cases the row proves" | change: one test whose checks name the case and the value |
| "Values are parameters of one test where setup and action must run again for each" | change: the action always runs again, so this half always wins over rule 3; put rule 3's exception here |
| "a negative number, zero and a text are three parameters of one test" | change: three values in one test |
| "that is neither another place nor a value of another class" (How checked) | change: such a red stays as a step or a value, not as a test |
| "One setup and action, four cases, one parametrised test" and its code | change the example to a loop with named checks, or say why each row needs its own profile |

To keep, since the mended rules rest on them: "then the state is read again after each and put back when a value was let in"; "each invalid value goes in alone, with the rest valid"; "Split by the failure you would diagnose, never by the count of Thens".

## Every code place

"Rule" is the mended rule. A place with 0 after has joined another or gone. Now and after are tests.

### Story-1

| id | now | after | what | rule |
|---|---|---|---|---|
| C1 | 2 | 1 | stays; the second kind of shopper goes (one shared function) | R1 |
| C2 | 8 | 1 | stays: seven values as data; "999 over a stock of 5" goes, C1 holds it | R3, R1 |
| C3 | 1 | 1 | stays, the only home of the 999 limit | R1 |
| C4 | 1 | 1 | stays | R3 |
| C5 | 2 | 1 | stays: new line, line already there, last copy (C6) as data | R3 |
| C6 | 1 | 0 | joins C5 as a value | R3 |
| C7 | 1 | 1 | stays | - |
| C8 | 1 | 1 | stays | - |
| C9 | 1 | 1 | stays; takes C33 as steps: quote, decline, order | R3 |
| C10 | 1 | 1 | stays (another kind of account) | - |
| C11 | 1 | 1 | stays | - |
| C12 | 1 | 1 | stays, red alone | - |
| C13 | 1 | 1 | stays, ordinary path of the page | R2 |
| C14 | 4 | 1 | stays: 0, -1, 1.5, abc and 1000 (C24) as data; the field has a rule of its own | R3 |
| C15 | 1 | 1 | stays: another action, another result | - |
| C16 | 1 | 0 | joins C22, step "page" | R2 |
| C17 | 1 | 1 | stays, ordinary path of the card | R2 |
| C18 | 2 | 1 | stays: two addresses as data | R3 |
| C19 | 1 | 1 | stays; takes the sold-out half of C21 as its third place | R2 |
| C20 | 2 | 1 | stays, ordinary path of the wishlist; "1 already there" goes, C1 holds the sum | R1 |
| C21 | 1 | 0 | splits: full line joins C22, sold out joins C19 | R2 |
| C22 | 6 | 1 | stays: full stock at page, card, wishlist as steps; three 999 rows go, C3 holds them | R1, R2 |
| C23 | 3 | 1 | stays: three places as steps, not inside C13, C17, C20 | R2, R4 |
| C24 | 1 | 0 | joins C14 as a value | R3 |
| C25 | 1 | 1 | stays, red alone | - |
| C26 | 2 | 1 | stays: two widths as data | R3 |
| C27 | 1 | 1 | stays, red alone | - |
| C28 | 2 | 2 | stays 2: the sign-in uses up the start | R3 |
| C29 | 9 | 3 | stays 3: error, cut before, cut after; the three places are steps of each | R2 |
| C30 | 1 | 1 | stays, red alone | - |
| C31 | 1 | 1 | stays | - |
| C32 | 1 | 1 | stays | - |
| C33 | 1 | 0 | joins C9 on api (price change, order content, stock); page total is C34's | R1 |
| C34 | 1 | 1 | stays | - |
| C35 | 1 | 1 | stays, red alone | - |
| C36 | 3 | 1 | stays: three values as data, line put back each time | R3 |
| C37 | 1 | 1 | stays, red alone | - |
| C38 | 2 | 2 | stays 2: the order uses up the start | R3 |
| C39 | 2 | 1 | stays: two actions as steps, a new stale line for each | R3 |
| C40 | 1 | 1 | stays, red alone | - |
| C41 | 1 | 1 | stays | - |
| C42 | 2 | 1 | stays: error and lost connection as data | R3 |
| C43 | 2 | 2 | stays 2: another start, and the sign-in uses it up; the only red of bug 01 | R3 |

### Story-2

| id | now | after | what | rule |
|---|---|---|---|---|
| D1 | 2 | 1 | stays; second kind of shopper goes | R1 |
| D2 | 5 | 1 | stays: seven values as data with D3 | R3 |
| D3 | 1 | 0 | joins D2 as two values | R3 |
| D4 | 2 | 0 | goes: 1 is held by D19, 999 by D44 (green) | R1 |
| D5 | 1 | 1 | stays, the only home of the 999 limit; assert that the first add of 999 was accepted | R1 |
| D6 | 1 | 1 | stays | R3 |
| D7 | 1 | 1 | stays | - |
| D8 | 1 | 1 | stays | - |
| D9 | 1 | 1 | stays, red alone | - |
| D10 | 1 | 1 | stays, red alone | - |
| D11 | 1 | 1 | stays: first add, line already there (D12), stock 3 (D13) as data | R3 |
| D12 | 1 | 0 | joins D11 as a value | R3 |
| D13 | 1 | 0 | joins D11 as a value | R3 |
| D14 | 1 | 0 | goes: D5 and D11 together | R1 |
| D15 | 6 | 1 | stays: five books in one sign-in, plus D16's; "equal" goes (class already tried) | R3 |
| D16 | 2 | 0 | "another book" joins D15 and must stay (the only red of BUG-01); "nothing" goes, D17's first step | R3 |
| D17 | 1 | 1 | stays | - |
| D18 | 1 | 1 | stays | - |
| D19 | 1 | 1 | stays, ordinary path of the page | R2 |
| D20 | 1 | 1 | stays: takes D27 and D64, three places as steps | R2, R4 |
| D21 | 7 | 1 | stays: six values as data; "above stock" goes, D28 holds it on this page | R3, R1 |
| D22 | 1 | 1 | stays: another action, another result | - |
| D23 | 3 | 1 | stays, ordinary path of the card; two roles go (one handler, one service) | R1 |
| D24 | 2 | 1 | stays: two addresses as data | R3 |
| D25 | 1 | 1 | stays, red alone | - |
| D26 | 1 | 1 | stays; takes D61 and two values of D31 as steps | R2 |
| D27 | 1 | 0 | joins D20, step "card" | R2 |
| D28 | 3 | 1 | stays: three places as steps; takes D60's asserts | R2 |
| D29 | 3 | 1 | stays: three places as steps, D30's words asserted there | R2 |
| D30 | 3 | 0 | joins D29 as two more asserts | R4 |
| D31 | 4 | 0 | card "deleted" and "zeroed" join D26; page and wishlist go (D1, D28) | R1 |
| D32 | 1 | 0 | goes, D5 holds it | R1 |
| D33 | 2 | 1 | stays: two places as steps | R2 |
| D34 | 1 | 1 | stays, red alone | - |
| D35 | 1 | 1 | stays | - |
| D36 | 1 | 0 | joins D37 "quote" as two asserts | R4 |
| D37 | 2 | 1 | stays: quote, then order, as steps | R2 |
| D38 | 2 | 2 | stays 2: the order uses up the start | R3 |
| D39 | 1 | 1 | stays | - |
| D40 | 1 | 1 | stays | - |
| D41 | 1 | 1 | stays | - |
| D42 | 5 | 1 | stays: five values as data, line put back each time | R3 |
| D43 | 1 | 1 | stays | - |
| D44 | 1 | 1 | stays | - |
| D45 | 1 | 1 | stays | - |
| D46 | 1 | 1 | stays (another screen, another action) | - |
| D47 | 2 | 1 | stays: two actions as steps, a new stale line for each | R3 |
| D48 | 4 | 2 | stays 2: cart (one fault, one catch), wishlist (two faults as data) | R2, R3 |
| D49 | 1 | 1 | stays, the green ordinary path | - |
| D50 | 1 | 1 | stays | - |
| D51 | 1 | 1 | stays; takes D52's add | R4 |
| D52 | 1 | 0 | joins D51 as one more step | R4 |
| D53 | 2 | 2 | stays 2: the sign-in uses up the start | R3 |
| D54 | 1 | 1 | stays, red alone | - |
| D55 | 1 | 1 | stays | - |
| D56 | 3 | 1 | stays: three screens open before the sign-out, pressed in turn | R2 |
| D57 | 9 | 2 | stays 2: "page stays" at three places as steps; "page is gone" by a new tab at one; five rows go | R2 |
| D58 | 3 | 1 | stays: three places, watched in one wait | R2 |
| D59 | 1 | 1 | stays, ordinary path of the wishlist | R2 |
| D60 | 1 | 0 | joins D28, step "wishlist" | R2 |
| D61 | 1 | 0 | joins D26, step "wishlist" | R2 |
| D62 | 2 | 1 | stays: error and cut as data | R3 |
| D63 | 1 | 1 | stays, red alone | - |
| D64 | 1 | 0 | joins D20, step "wishlist" | R2 |

## Spot-checks

- Places, tests and reds: counted by script from the run output of both builds, 43 and 64 places, 80 and 119 tests, chromium. They agree with `tests-needed`.
- The Lead's "no bug that would lose its only test was found" holds for the mended wording and does not hold for the present one (table above).
- D4's 999 may go: D44 puts 999 copies in the cart and its sum is right, green on both builds. D5 alone would not do, since it is red.
- Severity: read from the bug files' own severity lines.
- Each sentence quoted from the two pages was found exactly once by a search for its words.
- W-907CWD calls -1, 0 and text "valid parameters of one test". Data inside one test keeps the values; if she meant separate runs, rule 3 needs her word.
- The Lead's guess is 41 and 59, mine 43 and 53; the plan does not list his joins, so the difference is not traced.

## Trail

- Read whole: the plan, `tests-needed`, `automate.md`, `test-code.md`, all 18 test files of outcomes c and d, `playwright.config.ts` of the framework copy. In part: the row 11 review of c and d, the heads of the bug files, owner words W-899 to W-909 and W-938.
- By script: times and colours per place from `tests-seeded.txt` and `tests-unseeded.txt`; failed checks per red from `tests-both.txt`; the sums from the table below the findings.
- Not opened: product code (what `tests-needed` says of shared and own code is taken from it), the seeds folder, patch.diff, leak.txt, stand-check. No test, no stand, no edit besides this file.
