# BUG-02: Simultaneous adds of one book are answered 201 but not all counted; first adds answer "Already exists" (not tried by hand)

Severity: major: quantity silently lost, but it needs near-simultaneous requests (two tabs or devices, or a retrying client), hard to reach by hand
Expected, source: plain logic and the API description "Add a book. Quantity is added to what is already in the cart." (/api/openapi).
Impact: the shopper is told each copy was added and receives fewer; or gets the meaningless error "Already exists".
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: guest with "The Great Gatsby" x1 in the cart. Comes out only by a program (requests in the same instant).

Steps:
1. Send 5 POST /api/cart {"bookId":1,"quantity":1} at once with the same cookie.
2. GET /api/cart.
3. Send 5 such requests at once for a book not yet in the cart.

Expected: step 2: quantity 6. Step 3: all accepted, quantity 5.
Fact: step 2: five 201, quantity 2 to 4 (three runs: 4, 2, 2). Step 3: several 409 {"error":"Already exists"}.
Breaks at: concurrency; sequential adds sum correctly.
Evidence: out/evidence/api-parallel-adds.txt
Also seen (evidence out/evidence/concurrency.txt, C3): setting a line to 5 while adding 1 loses the set value in 11 of 20 tries, both calls reporting success; an add crossing a removal was refused 404 once in 20; a set crossing a removal sometimes answers NOT_FOUND instead of CART_ITEM_NOT_FOUND. No test for these three.
Red test: tests/api/cart/cart.spec.ts "simultaneous adds of one book are all counted"
Links and look around: Stock limit held in every run (never above stock). One root cause: read-then-write in addToCart.
Code place: cartService.ts addToCart: findFirst, then update `quantity: inCart + quantity`.
