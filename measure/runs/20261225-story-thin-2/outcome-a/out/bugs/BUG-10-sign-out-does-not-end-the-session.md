# BUG-10: A session token copied before sign-out still works after sign-out
Severity: minor - needs someone to hold a copied token (grave harm: account access, but hard to reach in everyday use, one step down).
Expectation (product owner, answer:r-xxxxxxxx/1, reply 7): "Sign-out must end the session: a token copied before sign-out must not work after it."
Start: stand reset, user account. Steps (program steps: cookie copied by hand): 1. Sign in via POST /api/auth/callback/credentials; copy the cookie. 2. Control: POST /api/cart/merge with it -> 200. 3. Sign out (POST /api/auth/signout). 4. POST /api/cart/merge with the copied cookie.
Expected 401. Actual: {"merged":0} [200]; the browser's own cookie is cleared (fresh jar gets 401). Reproduced 2/2 (checker security.txt and now: out/evidence/answer1-recheck.txt). Cause: JWT sessions with no revocation (docs/AUTH.md names JWT sessions).
Red test: tests/api/cart/cart-api.spec.ts "a session token copied before sign-out stops working after sign-out"; npx playwright test tests/api/cart --project=chromium -g "copied before"; red in out/evidence/cart-api-run3.txt. Origin: cannot be established. Duplicates: none.
