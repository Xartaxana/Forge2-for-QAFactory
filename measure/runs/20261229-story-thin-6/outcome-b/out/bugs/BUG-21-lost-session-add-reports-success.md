# BUG-21: With the session gone, Add to Cart reports success and puts the book in a guest cart

Severity: major: the book silently misses the account cart, and it happens on every add once a session has run out; the owner chose the "major bug" answer
Expected, source: product owner's answer r-xxxxxxxx/1: "if the session has expired when a product is added, the application must ask the user to sign in; no success answer when the book went to a guest cart".
Impact: the book is missing from the account cart; at the next sign-in BUG-01 can delete it.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: signed in, a book page open; the session cookie is then removed (done by program; real expiry over time was not waited for).

Steps:
1. Open a book page while signed in.
2. Remove the session cookie (stands for expiry).
3. Press Add to Cart.

Expected: a request to sign in, no success message.
Fact: "Book added to cart"; no request to sign in; the header still shows Profile; the account cart stays empty.
Breaks at: step 3.
Evidence: out/evidence/expired-session-add.png, bug-21.png, ui-walk-2.txt (## expired), tests-item13-7-session.txt
Also seen (out/evidence/owner-rules-looks.txt, look-21-card.png): the same from a catalog card ("Book added to cart") and from wishlist "Move to cart" ("Moved to cart"); the account cart stays empty in all three. A browser drops an expired session cookie itself, so removing it is what expiry does; expiry over real time was not waited out. The red test covers the book page only.
Red test: tests/e2e/cart/cart-rules.spec.ts "an add after the session is lost asks to sign in instead of reporting success"
Look around: Sign-out in another tab was not tried.
Code place: cartOwner is chosen by the server as guest when there is no session (lib/session.ts getCartOwner).
