# BUG-16. A session token copied before sign-out still works after sign-out

Severity: minor - a token that someone copied earlier keeps its owner's access to the cart merge (and the account's other calls) until it expires; it needs the copy of a token first, so a stranger cannot reach it by everyday use.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 9 (b): "Выход должен завершать сессию: токен, скопированный до выхода, после выхода работать не должен — это баг." (AUTH.md says sessions are JWT, which is why this was asked.)

## Steps (start: reset stand)
1. Sign in as user by the API and save the next-auth.session-token value. 2. Call POST /api/cart/merge with it: 200. 3. Sign out through the product. 4. Call POST /api/cart/merge with the saved value again.

## Actual
The cookie jar that signed out is refused (401), but the saved copy answers 200.

## Evidence
out/evidence/checks/api-look-f-security.txt (the line with the saved token and HTTP/1.1 200 OK). By a program; 1 run. Red test: no red test: needs a sign-in and sign-out cycle by API; not written.
