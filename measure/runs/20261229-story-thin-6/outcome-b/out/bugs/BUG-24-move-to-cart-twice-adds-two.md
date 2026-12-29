# BUG-24: Two presses on wishlist "Move to cart" put two copies in the cart

Severity: minor: an unwanted second copy is visible in the cart and can be removed; severity set by the product owner
Expected, source: product owner's answer r-xxxxxxxx/1: "two presses on Move to cart, also on a slow network, must put one copy in the cart" (minor).
Impact: the shopper can pay for a copy they did not want.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: signed in, one saved book not in the cart; add request delayed 1 s (by program).

Steps:
1. Open Wishlist.
2. Press Move to cart, and press it again 0.3 s later.

Expected: 1 copy.
Fact: 2 copies and two "Moved to cart" messages.
Breaks at: the second press; the button stays enabled. A double click with 75 ms between clicks and no delay gave 1 copy in one run here (owner-rules-evidence.txt) and 2 in an earlier one (p3.txt).
Evidence: out/evidence/bug-24-slow.txt, bug-24.png, p3.txt (## wishlist-move-dbl), tests-item13-6-rules.txt
Also seen (out/evidence/owner-rules-looks.txt): a double click without added delay gave one copy and an "Already exists" message beside "Moved to cart" in one run, one copy and only the success message with 100 ms between clicks. One press (control): one copy.
Red test: tests/e2e/cart/cart-rules.spec.ts "two presses on Move to cart put one copy in the cart"
Look around: Two clicks on Add to Cart adding two copies is correct per the owner.
Code place: WishlistPage.tsx moveToCart: no in-progress guard.
