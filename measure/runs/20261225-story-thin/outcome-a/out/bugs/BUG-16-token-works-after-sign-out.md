# BUG-16: A session token copied before sign-out still works after sign-out

Requirement: product owner, Q11 (b): "Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг." (no written norm; the owner's answer is the source).
Severity: medium - whoever holds a copied token (shared computer, leaked log, stolen cookie) keeps the account - cart, profile, orders - after the owner signed out; reaching it needs the token to be copied first, so it is not an everyday path (one step down from major).
Impact: a shopper who signs out on a shared device is still signed in for anyone who copied the cookie, until it expires.
Origin: cannot be established. Build: unknown, stand: local.
Start: reset stand; regular user. Steps (token copy is a program step): 1. sign in, copy the session cookie. 2. sign out. 3. call GET /api/account/me with the copied cookie.
Expected: 401. Actual: 200 (before sign-out 200; after sign-out the same client gets 401).
Evidence: out/evidence/probes/p8_answers.out ("me with the token copied before sign-out: 200"), out/evidence/run6-api-cart.txt (Expected 401, Received 200), checks/evidence s1.out (S3). Reproduced 3 of 3 (checker 1, my probe, my test).
Red test: tests/api/cart/cart.spec.ts "a session token copied before sign-out stops working after sign-out" - `npx playwright test tests/api/cart -g "copied before sign-out" --project chromium`.
Separate low remarks, owner: "Заголовки и чужой Origin — отдельные замечания низкой серьёзности": responses carry X-Powered-By: Next.js and lack X-Content-Type-Options, X-Frame-Options, CSP, Referrer-Policy; POST /api/cart with a foreign Origin and text/plain gives 201 (checks/1.md S6, S8) - listed as BUG-17.
Duplicates: none.
Final-stage re-check (evidence/final_recheck.out, 1 run): the admin's copied token also works after sign-out (me 200, cart readable) - so it holds for both roles, 2 of 2.
