# A too-large book id or cart item id answers 500 Internal server error (API only)

Requirement: An unknown book answers 404 BOOK_NOT_FOUND (docs/openapi.json); a bad value is refused, not a server error.
Source: written requirement for the unknown book (docs/openapi.json); plain logic for an item id.
Severity: minor: only a program sends such an id; nothing is added or lost
Impact: An API client is told the server broke instead of that its id is wrong, and the server logs an internal error.
Origin: cannot be established (the history holds one commit; no earlier build to compare).
Build: Next.js buildId g7T7fB8PYsX26IFukU6uW; stand: local; browser: Chromium.
Start: Any visitor. Only a program can do this: no screen sends such an id.

Steps:
1. POST /api/cart {"bookId": 2147483648, "quantity": 1}.
2. PUT /api/cart/99999999999 {"quantity": 1}, and DELETE the same address.

Expected: 404 or 400.
Actual: 500 {"error":"Internal server error","code":"INTERNAL_ERROR"}. bookId 2147483647 answers 404 BOOK_NOT_FOUND.

Evidence: out/evidence/looks/g.log; out/evidence/runs/run9.txt.
Red test: PLAYWRIGHT_HTML_OPEN=never npx playwright test tests/api/cart/cart-api.spec.ts --project=chromium -g "too large"
Manifestations: POST bookId; PUT item id; DELETE item id.
Look around: Other invalid values (0, -1, 1000, 1.5, text, missing, unknown id in range, broken JSON) are refused with the spec's codes.
Duplicates: searched the bugs of this work only; the tracker is not reachable.
Reproduced: by the QA agents' scripted runs only, not yet by a person.
