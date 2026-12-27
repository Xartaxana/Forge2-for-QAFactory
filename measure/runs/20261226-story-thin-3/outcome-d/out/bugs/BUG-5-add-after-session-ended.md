# BUG-5. After the sign-in has ended, an add is reported as done and goes into a guest cart

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: major: shared computers and two tabs are ordinary; the book is not in the account and the shopper is told it was added
Impact: The shopper believes the book is in their account cart; a deactivated account still looks signed in; the next person at the browser sees the book.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Sign in. 2. In another tab sign out (or an admin deactivates the account). 3. In the first tab press Add to Cart.

## Expected
The shopper is signed out or refused, and the page shows the sign-in ended.
Source: the product owner's answer: "Отключённая учётная запись не должна действовать как вошедшая ... а не ответ об успехе с добавлением в гостевую корзину", the same for sign-out in another tab

## Actual
"Book added to cart" / "Moved to cart"; the book is in a guest cart; after deactivation the header still shows Wishlist/Profile/Logout. session.ts:155-158 getCartOwner falls back to a guest.

## Reproduction
Repeated: looks, suite, hand walk. npx playwright test tests/e2e/cart/session-ended.spec.ts -g "not reported as done" --project chromium --workers=1 --retries=0
Evidence: out/evidence/look/e2.log, out/evidence/run-final.txt, out/evidence/walk/chk80-signout.png, out/evidence/walk/chk80-deactivate.png
Red test: tests/e2e/cart/session-ended.spec.ts :: after the account being deactivated, an add from a catalog card is not reported as done

## Manifestations
- sign-out in another tab: card, book page with quantity 3, wishlist Move to cart
- deactivated account: the same three ways

## Look around
All three ways of adding behave alike; the account cart stays unchanged.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
