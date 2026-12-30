# BUG-5: One cart submitted twice at once creates two orders, charges twice and takes stock twice (not reproduced by hand)
Severity: major - money is charged twice and stock is taken twice, but it needs two submits at the same instant (two tabs, or a client retry after a timeout; the Place Order button disables itself on one page), so it is one step below critical.
Impact: a customer who double-submits checkout pays for two orders and the shop loses stock for copies nobody asked for.
Build: the product names no build; local stand. Origin: cannot be established.
Expectation (plain logic, no written source): a cart is consumed once - one order, one charge, one stock decrement. The UI disabling the button shows the same intent.
Start: stand reset; user signed in; cart holds book 5 x1 (earlier run: book 9 "Fahrenheit 451" x2, stock 7).
Steps: 1. Fill the cart. 2. Send two POST /api/orders (card 4242 4242 4242 4242, STANDARD) at the same instant - program step; the page cannot send two (two tabs on /checkout pressing Place Order together: not tried by hand). 3. Read /api/orders and the book stock.
Expected: one 201, the other refused; one order.
Actual: both 201. Checker 1: book 9 x2, two submits: 2 orders, stock 7 -> 3 (4 copies for a 2-copy cart); book 5 x1, three submits: [201,201,201], 3 orders, stock 6 -> 3. Reproduced 2 of 2 by checker 1; the new test is red 1 of 1 ("orders created from one cart by two parallel submits", expected 1).
Cause (code read by checker 1): OrderService.createOrder quotes the cart, charges, and clears the cart at the end, with no lock or cart check inside the transaction.
Held: two buyers racing for the last copy gave one 201 and one 400 (1 attempt, no known-bad control; narrow window not excluded).
Red test: tests/api/cart/cart-api.spec.ts "one cart submitted twice at once makes one order" - npx playwright test tests/api/cart --project=chromium -g "twice at once"
Evidence: out/evidence/checkers/concurrency-observations.txt (C1 and repeat), out/evidence/cart-api-run2.txt.
Duplicates: none in this work; no tracker. Related but a different cause: BUG-4 (cart add).
