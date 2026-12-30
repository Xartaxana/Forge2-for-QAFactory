# BUG-14: Ids above 2147483647 give HTTP 500 instead of a 4xx on cart and book endpoints (API only)

Requirement: plain logic - invalid input is answered with a 4xx; the same API answers 404 for 2147483647 and 400 for other bad ids (openapi lists 404 for unknown ids).
Severity: low - only a hand-made API call reaches it; no data is touched, and nobody is hurt.
Impact: a client or scanner that sends a large id gets a server error that looks like an outage.
Origin: cannot be established. Build: unknown, stand: local.
Steps: send POST /api/cart with bookId 2147483648; PUT /api/cart/2147483648; DELETE /api/cart/2147483648; GET /api/books/2147483648. Expected 4xx (404 or 400). Actual: 500 each. Control: 2147483647 returns 404.
Evidence: out/evidence/checks/d12-api.out. Reproduced 4 of 4 endpoints by checker 1. No red test written (low priority; the four calls are listed above).
Links: none. Duplicates: none.
