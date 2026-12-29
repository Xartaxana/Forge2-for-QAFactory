# BUG-26: Sign-in cuts or drops guest cart books without telling the shopper

Severity: minor: the shopper can see the cart before paying, only when stock dropped meanwhile; severity set by the product owner
Expected, source: product owner's answer r-xxxxxxxx/1: "cutting to stock and dropping a sold-out book at sign-in is right, but the shopper must learn that the cart changed".
Impact: the shopper may order fewer books than chosen without noticing.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: guest with 5 copies of book A and 1 of book B; account cart empty.

Steps:
1. An admin sets the stock of A to 2 and of B to 0.
2. Sign in.
3. Open Cart.

Expected: a notice that A was reduced and B removed.
Fact: A is 2, B is gone; only "Successfully logged in!".
Breaks at: step 2.
Evidence: out/evidence/bug-26.png, tests-item13-6-rules.txt, p4.txt
Also seen (out/evidence/owner-rules-looks.txt): the same when the account cart already holds the book; and when the only guest book is sold out.
Red test: tests/e2e/cart/cart-rules.spec.ts "sign-in tells the shopper that the cart was changed"
Look around: BUG-01 is a different loss (account cart not empty).
Code place: cartService.ts mergeGuestCart returns only a count.
