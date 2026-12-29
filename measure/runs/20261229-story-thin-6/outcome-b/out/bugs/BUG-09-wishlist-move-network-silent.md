# BUG-09: "Move to cart" on the wishlist does nothing and says nothing when the network fails

Severity: minor: needs a connection failure; the book stays in the wishlist
Expected, source: plain logic; the catalog and book page show "Failed to add book to cart" for the same failure.
Impact: the shopper may think the book is in the cart.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: signed-in user with a saved book; the add request aborted (program-injected).

Steps:
1. Open Wishlist.
2. Press Move to cart.

Expected: an error message.
Fact: no message; unhandled "Failed to fetch" page error.
Breaks at: the failing request.
Evidence: out/evidence/ui-walk-2.txt (## wishlist)
Also: when only the removal from the wishlist fails (500), it says "Moved to cart" and the book is back in the wishlist after a reload (out/evidence/p3.txt). No test for this form.
Red test: no red test: left out of this pass to keep one failure test per cause; steps above.
Links and look around: Move over the stock limit does show the message and keeps the book.
Code place: WishlistPage.tsx moveToCart: no try/catch.
