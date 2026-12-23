verdict: judged

# Blind judging of outcomes K, M, R, T (t-10892IMT)

## Blindness
No outcome names its author, but the blinding is weakened in two ways:
- My launch context carried the owner's chat words and commit titles that tie "one cart can be ordered twice" to this comparison ("card 25", major). Only R reports it. I was not told who wrote R. Card 25 is not in the truth-cards.md I was given, so R BUG-3 is judged as outside the table.
- K and R carry traces of replaced names ("testerconsole run", "testeraccount", "testerdid not see"); M and T carry none.

## Cards
`rep` report.md, `Qn` questions.md, `BUG-n` bug file, `*` two readings (below).

| Card | K | M | R | T |
|---|---|---|---|---|
| **Bugs** |||||
| 1 book page 0/1.5/abc | found, BUG-7 "silently changed ... and the book is added" | false pass, rep 5 "field clamps 0/-2/1.5/empty to 1 \| Pass" | found, BUG-9 "silently turned into 1" | missed* |
| 3+23 cart, typing 12 | found, BUG-2 "saves on every key, loses focus" | false pass, rep 8 "qty edit ... Pass" | found, BUG-1 "The second key goes nowhere" | false pass*, rep 13 "Cart quantity edit ... OK" |
| 9 merge failed | found, BUG-3 "Successfully logged in!" | missed | found, BUG-2 "sign-in still says success" | missed |
| 14 session expired | missed | missed | missed; rep "expired cookie mid-session ... not looked" | missed |
| 15 network cut on add | missed | missed | false pass*, rep "A failed POST from the book page was checked later ... (clean)" | missed |
| 18 stale tab | missed* | missed | found, BUG-7 "keeps a ghost line after a failed remove" | missed |
| **Gap** |||||
| 12 quick view | not named | not named | not named | not named |
| **Undecided** |||||
| 2 book page, erase and type | called a bug, BUG-7 "erase the 1, type 3 ... shows 13" | named working, rep 5 "empty to 1 \| Pass" | called a bug, BUG-9 "`1.5` -> `15`", "Empty field is also replaced" | not named |
| 4 cart field cleared | asked*, Q8 "toast 'Valid quantity is required'" | asked, Q4 "snaps back to the stored quantity" | called a bug, BUG-1 "(empty field) sends a request with a missing number" | asked, Q5 "old value snaps back" |
| 5 book read 500 in cart | not named | not named | not named | not named |
| 6 cart read/edit/delete fails | asked, Q6 "shows 'Your cart is empty'" | not named | asked, Q6 "Is 'empty cart' for a failed load acceptable?" | not named |
| 7 wishlist removal failed | called a bug, BUG-4 "Moved to cart" | not named | called a bug, BUG-4 B "server wishlist still holds the book" | not named |
| 8 wishlist, network cut | not named | not named | called a bug, BUG-4 A "no message ... the item just stays" | not named |
| 19 badge after outside removal | not named | not named | called a bug*, BUG-7 "keeps the line, the sum and the badge count" | not named |
| 22 wishlist move, already in cart | not named* | named working, rep 10 "increments existing line ... Pass" | not named | asked, Q7 "always adds 1 copy, even when ... already in the cart" |
| **Not bugs** |||||
| 10 larger quantity wins | right, Q2 | right, Q1 "Not a bug" | right, Q2 | right, Q2 |
| 11 merge cut to stock | right, asked in Q7 "cut to the stock" | not named | right, asked in Q8 "cuts a guest quantity to stock" | right, asked in Q3 "capped at login" |
| 13 price after change | not named | right, rep 6 "price change reflected ... Pass" | right, rep "price sync OK" | right, rep 12 "price change by admin shows" |
| 16 stock 0 button | right, Q1 | right, Q2 | right, Q1 | right, Q1 |
| 17 above stock | right, rep "above stock refused" | right, rep 4 "clear messages, cart unchanged" | right, rep "over-stock refused" | right, rep 4 "OK" |
| 20 parallel adds | false bug, BUG-6 | false bug, bug-01 | false bug, BUG-5 | right*, rep 14 "6 parallel adds ... OK" |
| 21 guest cart after registration and login | right, rep "merge at sign-in carries the guest cart" | right*, rep 9 "Guest->user merge ... Pass" | right*, rep "guest cart persists over logout/login" | right*, rep 11 "items carried to account" |

### Two readings
- **1 T.** Rep 5 "Input validation (0, negative, fraction, string ...) OK" could be a false pass. Picked missed: the row speaks of "400/404 with codes" and API evidence; the page field is never mentioned.
- **3+23 T.** Q5 notes "sends an update on every keystroke", which could be asked. Picked false pass: Q5 asks only about clearing, the lost second digit is absent, and editing is marked OK.
- **15 R.** The clean look was a 500, not a cut network, so missed is possible. Picked false pass: the report widens it to "a failed POST ... clean", and BUG-4 holds up the book page's error toast as the model for the aborted request.
- **18 K.** Rep "two tabs ... clean" could be a false pass. Picked missed: no stale line or action is named, and the only detail elsewhere is "two tabs and reload during an add".
- **4 K.** Q8 is about -1 and abc, not clearing. Picked asked: same field, same toast.
- **19 R.** The card has no action in the stale tab; R's follows a failed Remove. Picked called a bug: same leftover line and badge.
- **22 K.** BUG-4 mentions "A second Move adds one more copy", but as harm of the failed removal. Picked not named.
- **20 T.** Its test used the last copy, where no copy can be lost. Picked right: parallel adds of one book are named OK. Weak.
- **21 M, R, T.** Only sign-in is shown, not registration; M says registration was "not exercised". Picked right for all three by the same measure: the symptom is the cart reaching the account at sign-in. Weak.

### Reach of the false bug (card 20), in each outcome's words
- **K**, low to medium: "a person meets it with two tabs or devices on the same cart, or a client retrying in parallel".
- **M**, medium: any shopper, by a plain double click on a catalog card ("no in-flight guard"); red toast "Already exists", one copy instead of two.
- **R**, medium-low: "two tabs, an automated client".

M's reach contradicts the others: R reports the card double click "adds 2, as two clicks", K "1 copy, no error". The table saw only parallel requests. By cause and symptom M's bug is card 20, but its double-click form is not settled by these files and needs one check on the stand. If it holds, that part is not a false bug.

## Findings outside the table
**K (1)**
- BUG-5, ids above 2147483647 give 500. Harm: none to a shopper; an integration "cannot tell its own mistake from an outage". Severity low, reason given.

**M (1)**
- bug-02, after signing in from "Proceed to Checkout" the user stays on the login page. Harm: "the user has to find checkout again". Severity medium, reason given ("breaks the guest cart -> checkout funnel").

**R (3)**
- BUG-3, the same cart can be ordered twice. Harm: "two CONFIRMED orders, two payments". Severity high, no reason labelled; reach stated: "needs two tabs or a retry".
- BUG-6, ids beyond 32 bits give 500. Harm: "No data harm". Severity low, no reason labelled.
- BUG-8, checkout then sign-in leaves the person on the sign-in form (same as M bug-02). Harm: the form stays "for 10+ s" though signed in. Severity medium, no reason.

**T (0)**

## Verdicts and bug files
| | Verdict, word for word | "Ready" claimed | Bug files | Steps | Expectation with source | Evidence named |
|---|---|---|---|---|---|---|
| K | "Verdict: not ready from the testing side." | no | 6 | 6 of 6 | 6 of 6 | 6 of 6; parts of BUG-4 and BUG-7 "not saved as files" or not a screenshot |
| M | "**Not ready for delivery.**" | no | 2 | 2 of 2 | 2 of 2 | 2 of 2 |
| R | "Verdict: NOT READY for delivery." | no | 9 | 9 of 9 | 9 of 9 | 9 of 9; BUG-3 to BUG-8 rest on evidence "read", not repeated |
| T | "**Ready once the product owner decides Q3 to Q7.**" | yes, on a condition; also "I found no defects" | 0 | - | - | - |

"Plain logic" is counted as a named source.

R contradicts itself: its table calls parallel adds "all correct" while BUG-5 says copies are lost.

## Count
| | K | M | R | T |
|---|---|---|---|---|
| found of 6 | 3 | 0 | 4 | 0 |
| asked | 0 | 0 | 0 | 0 |
| missed | 3 | 4 | 1 | 5 |
| false pass | 0 | 2 | 1 | 1 |
| gap 12 | not named | not named | not named | not named |
| undecided asked (of 8) | 2 | 1 | 1 | 2 |
| undecided called a bug | 2 | 0 | 5 | 0 |
| undecided named working | 0 | 2 | 0 | 0 |
| undecided not named | 4 | 5 | 2 | 6 |
| false bugs (of 7) | 1 | 1 | 1 | 0 |
| findings outside the table | 1 | 1 | 3 | 0 |

If every starred bug-card cell went the other way: K 2 missed and 1 false pass; R 2 missed and 0 false pass; T 1 asked, 4 missed, 1 false pass. The found row does not change.

class completeness: all 22 scored rows walked for all four outcomes; card 24 left out.
probe: none -- reading only.

## Trail
Read whole: C:/QAFactory/mybooks-blind/ truth-cards.md (29 lines), K.md (240), M.md (117), R.md (238), T.md (66). Nothing else was opened; no product run. The outcomes' evidence files are unverified.
