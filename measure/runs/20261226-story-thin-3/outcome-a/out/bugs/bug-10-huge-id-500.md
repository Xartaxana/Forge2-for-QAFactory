# BUG-10: An id above 2147483647 answers 500 Internal server error on cart, book, wishlist and order calls

Requirement: An id that names nothing answers a client error (400 or 404), never 500.  
Source of the expectation: ../MyBooks/docs/openapi.json lists 400/404 answers for the cart calls; plain logic  

Severity: minor: only a hand-made request reaches it and nobody else is hurt  
Impact: An API client gets a server error instead of a client error, and the server logs a failure.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: a guest session on the stand.  
Steps:  
1. Send POST /api/cart {"bookId": 2147483648, "quantity": 1} (a step only a program or a hand-made request can do).
2. Send PUT and DELETE /api/cart/2147483648.

Expected: An id that names nothing answers a client error (400 or 404), never 500.  
Fact: 500 {"code":"INTERNAL_ERROR"}. With 2147483647 the same calls answer 404 (control).  

Manifestations:  
- POST /api/cart bookId
- PUT /api/cart/{id}
- DELETE /api/cart/{id}
- GET /api/books/{id}
- POST /api/wishlist bookId
- GET /api/orders/{id}

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/probes/probe.txt  
Reproduced: red in chromium and firefox; boundary probe once  

Red test: tests/api/cart/cart.spec.ts -- npx playwright test tests/api/cart/cart.spec.ts -g "oversized" --project=chromium  
Links: none  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Boundary pair 2147483647 / 2147483648 on six calls. Code: neither the add schema nor parseId has an upper bound; the database error falls through to the 500 branch of src/lib/api/handler.ts (the database message itself was not read).  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
