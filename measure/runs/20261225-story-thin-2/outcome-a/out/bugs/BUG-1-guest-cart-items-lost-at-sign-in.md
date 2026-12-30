# BUG-1: Guest cart items are silently deleted at sign-in when the account cart already holds any other book
Severity: major - a shopper loses chosen items without any message and the sign-in reports success; only those with a non-empty account cart are hit, which is a common state (returning customer), and the item is easy to re-add.
Build: the product names no build; local stand, API http://localhost:3001/api. Origin: cannot be established (no earlier build).
Expectation (written): README "Guest cart that follows you into your account at sign-in"; docs/AUTH.md "After sign-in the login page calls POST /api/cart/merge; the higher quantity wins when both carts hold the same book, capped at stock."
Start: stand reset; user@bookstore.com account cart empty.
Steps:
1. Signed in as the user, add "Dune" (id 13) x1 to the cart; sign out.
2. As a guest add "1984" (id 3) x3 (or "Ariel" id 36).
3. Sign in as the same user (login page calls POST /api/cart/merge).
4. Open the cart.
Expected: Dune x1 and 1984 x3.
Actual: only Dune x1. The merge answers {"merged":1} (success) yet the guest item is gone. With an empty account cart both guest items are kept; with the same book in both the higher quantity wins (works); a different book is dropped. Reproduced 3/3 (curl, evidence/api-merge.txt, api-merge2.txt: guest 3x2, 13x4, 36x5 -> account kept 3x5, 13x4, 36 lost) and by the automated test.
Cause (code): cartService.mergeGuestCart: `else if (wanted > 0 && !accountHasCart) {...move} else { delete }`.
Also walked by hand through the real Login page by checker 1 (account cart Dune x1 made in the UI, signed out, guest added 1984 from a home card, signed in: nav "Cart 1", /cart shows only Dune, no message): evidence/checkers/walk-guest-add-150ms.png, walk-cart-after-login.png.
Who has seen it: the first tester (API, 3/3, and the automated test) and a second tester through the browser (1/1). Confirmed by a second person's run on the same stand.
Impact: a returning customer who browsed as a guest and then signs in loses the chosen books without a word.
Look around (also): a failing merge (500) is a separate question, see questions.md Q3.
Red test: tests/api/cart/cart-api.spec.ts "guest items are kept when the account cart already holds another book"; command: npx playwright test tests/api/cart --project=chromium
Evidence: out/evidence/api-merge.txt, api-merge2.txt, cart-api-run.txt
Look around: same-book merge, empty account cart, stock cap - fine. Duplicates: not searched, no tracker.
