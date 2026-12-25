# BUG-5: Adds of one book made at the same moment are lost or answered "Already exists" (double click on the home card; parallel requests lose adds)

Status: draft for the person; nothing filed.
Requirement: the product owner's confirmed norm (question 2, reply: "Подтверждаю все пять"), point 4: "двойной клик или два быстрых добавления не теряют и не удваивают добавление сверх сделанных кликов".
Severity: minor (scale medium). A quick double click on the home card gives an error toast beside the success toast and fewer copies than clicks; with parallel requests, accepted adds are not stored. The shopper can see the quantity and correct it; by hand only the double click on the home card reaches it.
Impact: a shopper who double clicks Add to Cart on a home card sees "Already exists" and gets 1 copy for 2 clicks; two tabs or an API client adding at once get answers 201 for adds that the cart does not hold (6 accepted, 3 stored).
Origin: cannot be established (single commit).
Build: Next.js production build id PjnCuULeS-Ut4AhIKsfUn (b12d341); stand local.
Start: fresh guest (no cookies), book 3 "1984" stock 15 (hand); a signed-in account with an empty cart and a book with stock 15 (requests).
Steps (by hand): 1. Open the home page. 2. Double click Add to Cart on the first card.
Steps (program, not by hand): send 6 POST /api/cart {bookId, quantity 1} at once with one cookie jar.
Expected: every accepted add is stored; two clicks give 2 copies or at least no error and nothing lost.
Fact: by hand: POST answers 201 and 409 {"error":"Already exists","code":"CONFLICT"}, toasts "Already exists" and "Book added to cart", cart holds 1 (evidence/chk8-dblclick-home.txt). Requests, signed-in, 5 trials: statuses all 201 stored 3; 201,201 + four 409 stored 2; 409,201 + 409s stored 1; again 2; again 1. Guest, 2 parallel first adds, 5 of 5: 201 + 409, stored 1 (and once in the test run 201,201 stored 1). Control: 6 sequential adds, 5 of 5 stored 6, all 201.
Cause: src/lib/services/cartService.ts addToCart reads the row (findFirst), then updates with `quantity: inCart + quantity` or creates; no atomic upsert/increment: two requests read the same quantity (lost update, answers 201 for a not-stored add) or both try to create (a unique-constraint violation, mapped by src/lib/api/handler.ts line 71 to 409 "Already exists").
Manifestations: (a) second simultaneous first add -> 409 "Already exists" (home card double click, guest and signed-in); (b) several simultaneous adds accepted with 201 but stored fewer (signed-in, 5 trials; once for a guest in an earlier ad hoc trial: five accepted, quantity 4).
Looked around: detail page double click: the button is disabled while adding, one POST (EVD-3), fine; the same read-then-write pattern in updateCartItem (quantity set, not incremented: not affected by this symptom).
Duplicates: this request's drafts: none; tracker not reachable: not searched.
Red test: tests/api/cart/account-cart.api.spec.ts -- npx playwright test tests/api/cart/account-cart.api.spec.ts --project=chromium -g "simultaneous". Not a hand test: no test can click faster than the product's own double click; the home-card double click was walked by hand (chk8).
Evidence: evidence/chk8-dblclick-home.txt, evidence/chk8-parallel-api.txt, evidence/probe-reds.txt, evidence/run-reds-1.txt, evidence/run-reds-2.txt. Reproduced 5 of 5 (guest) and 5 of 5 with a lost add or 409 (signed-in) in the probe; 2 of 2 runs of both tests.
Person's answer: question 2 (norm 4).
