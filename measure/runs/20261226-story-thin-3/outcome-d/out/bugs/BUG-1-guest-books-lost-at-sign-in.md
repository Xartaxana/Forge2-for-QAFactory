# BUG-1. Signing in deletes the guest cart books when the account cart already holds any book

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: critical: everyday path (a returning customer with something left in the cart shops before signing in); the books are destroyed every time, with "Successfully logged in!"
Impact: Returning customers silently lose the books they chose; lost sales and wrong orders.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Sign in, add book A, sign out. 2. As a guest add book B. 3. Sign in through the page. 4. Open the cart.

## Expected
Every guest book arrives in the account cart; for the same book the higher quantity wins.
Source: README: "Guest cart that follows you into your account at sign-in"

## Actual
Only A is in the cart; B is gone from both carts. cartService.ts:136-143: a guest line without an account twin is moved only if the account cart was empty (!accountHasCart), otherwise deleted.

## Reproduction
Repeated: looks, suite, hand walk. npx playwright test tests/api/cart/cart-merge.spec.ts -g "account cart that holds another book" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/b.log, out/evidence/look/b-t7-other-books.png, out/evidence/run-final.txt, out/evidence/walk/w2.log, out/evidence/walk/chk24-after-signin.png, out/evidence/walk/chk24-cart.png
Red test: tests/api/cart/cart-merge.spec.ts :: guest books arrive in an account cart that holds another book

## Manifestations
- API merge ("guest books arrive in an account cart that holds another book")
- UI sign-in (hand walk: The Hobbit lost)
- user cart, sign out, guest add, another user, first user signs in again ("carts stay with their owners on one browser")
- second guest book lost when the account cart holds the sold-out book ("a book sold out before sign-in ... an account cart holding the sold-out book")

## Look around
An empty account cart receives everything; the same book in both keeps the higher quantity (controls, green).
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
