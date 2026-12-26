# BUG-6: PUT or DELETE /api/cart/{id} with an id above 2147483647 answers 500
Severity: minor - only a hand-made request reaches it (the screens send real item ids), nothing is lost, the 500 text is generic.
Impact: an API client with a wrong id gets "Internal server error" instead of a readable refusal; a server error is counted as an outage by monitoring.
Build: the product names no build; local stand. Origin: cannot be established.
Expectation (written): docs/openapi.json documents 400 INVALID_ID for a bad id and 404 for a missing item, never 500.
Start: any guest session.
Steps: 1. DELETE /api/cart/2147483647 (control). 2. DELETE /api/cart/2147483648. 3. PUT /api/cart/2147483648 {"quantity":1}. (Program steps; the id is typed into a URL.)
Expected: 400 or 404. Actual: control 404 CART_ITEM_NOT_FOUND; steps 2 and 3: 500 {"error":"Internal server error","code":"INTERNAL_ERROR"}; also with 99999999999999999999. One root cause: id passes the parse step and overflows the database integer.
Reproduced: checker 2 (several calls) and 2 of 2 new tests red.
Red tests: tests/api/cart/cart-api.spec.ts "PUT cart item id beyond the integer range..." and "DELETE ..." - npx playwright test tests/api/cart --project=chromium -g "integer range"
Evidence: out/evidence/checkers/api-craft.txt, api-craft2.txt, out/evidence/cart-api-run2.txt.
Duplicates: none.
