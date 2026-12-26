# BUG-4: Parallel adds of one book to the cart are answered "created" but not all are counted (not reproduced by hand)
Severity: minor - the buyer ends with fewer copies than the shop confirmed, and the stock limit can be passed by the same race; it needs two tabs or a script (the book page button is disabled while an add runs), and the copies are easy to re-add.
Impact: a customer who adds from two tabs at once (or a client that retries) is told "added" and finds a lower quantity in the cart; with a new book, 3 of 4 parallel adds are answered 409 "Already exists", a text a person cannot act on.
Build: the product names no build; local stand http://localhost:3001. Origin: cannot be established (no earlier build).
Expectation (plain logic, no written source): an add answered 201 is in the cart; otherwise it is refused in readable words.
Start: stand reset; a guest cookie session; book 3 "1984" (stock 15, seed value).
Steps: 1. Add 1984 x1 to the cart. 2. Send four POST /api/cart {bookId:3, quantity:1} at the same instant (two tabs of the same browser, or a script - a program step, not walked by hand: not tried by hand, the double click on the page button is guarded). 3. Read GET /api/cart.
Expected: quantity 5 (four 201 answers), or refusals in words.
Actual: all four answer 201; quantity is 3 (automated run: "4 of 4 parallel adds were answered 201", expected 5, received 3). Checker 1: book not in cart: [201, 409, 409, 409] "Already exists", quantity 1; book in cart: [201 x4], quantity +1 only; stock 5, qty 2, two parallel +3: both 201, final 5 (one add lost, no refusal).
Cause (one root cause, code read): CartService.addToCart reads the cart item and writes afterwards, not atomic.
Reproduced: 3 of 3 by checker 1 and 1 of 1 by the new test (same stand).
Red test: tests/api/cart/cart-api.spec.ts "parallel adds of one book: every accepted add is counted in the cart" - npx playwright test tests/api/cart --project=chromium -g "parallel adds"
Evidence: out/evidence/checkers/deep-look-observations.txt (L5), out/evidence/cart-api-run2.txt.
Duplicates: this work's bugs, none; no tracker reachable. Look around: quantity PUT in parallel not measured.
