# BUG-1: A guest's books vanish from the cart at sign-in when the account already has a cart (login page, POST /api/cart/merge)

Status: draft for the person; nothing filed.
Requirement: AUTH.md "After sign-in the login page calls `POST /api/cart/merge`; the higher quantity wins when both carts hold the same book, capped at stock"; README "Guest cart that follows you into your account at sign-in"; the product owner's answer (question 5, reply 1): "Остаются обе книги. Корзина гостя переходит в аккаунт: для одной и той же книги берётся большее количество, разные книги остаются обе. Если книга гостя пропадает при входе, это баг."
Severity: major (scale major). A shopper who browses while signed out and has a saved cart loses every book they picked as a guest, silently, on every sign-in; the re-add workaround exists but nothing tells them it is needed.
Impact: the shopper loses the books they chose before signing in; the cart that follows is only the old one and the page shows no message. Likely a lost sale.
Origin: cannot be established: the product source has one commit (b12d341) and the stand runs it; there is no earlier build to compare with (finding FND-8).
Build: Next.js production build id PjnCuULeS-Ut4AhIKsfUn (source ../MyBooks b12d341); stand local.
Start: bash ../reset-stand.sh; a verified account whose cart holds book B (x2), signed out; two books A and B with stock 5 each.
Steps:
1. In a fresh browser (no cookies) open book A's page, press Add to Cart ("Book added to cart").
2. Open the login page and sign in as the account.
3. Open /cart.
Expected: both books, A (x1) and B (x2) (AUTH.md, README, product owner's answer).
Fact: only B is listed; A is gone (read back through the cart page and GET /api/cart). Reproduced in 4 of 4 launches (RUN-6, RUN-8, RUN-9, RUN-11) by the API test, in 2 of 2 by the two newer tests; the account-empty control passes.
Cause (code read after the oracle was fixed): src/lib/services/cartService.ts mergeGuestCart, the branch `else if (wanted > 0 && !accountHasCart) {...} else { await tx.cartItem.delete(...) }` deletes a guest item of another book when the account has any cart row.
Manifestations (all one cause):
- guest A, account B, through the API: tests/api/cart/account-cart.api.spec.ts "merge at sign-in, different books: both kept" (red in RUN-6, RUN-8, RUN-9, RUN-11).
- guest A and C, account B (two guest books lost): "merge at sign-in, guest holds books A and C, account holds book B: all three kept".
- through the login page and the cart page: tests/e2e/cart/account-cart.spec.ts "a guest adds book A on the detail page, signs in as an account holding book B: the cart page lists both".
Looked around: same book in both carts (higher wins, capped) passes; account cart empty: guest books move over (passes); guest cart empty passes; the merge route answers 401 without sign-in (passes). Only "account has a cart and the guest book is another book" fails. Neighbouring place: wishlist "Move to cart" and signed-in add use addToCart and are not affected.
Duplicates: this request's bug drafts: none; the project tracker is not reachable: not searched.
Red test: tests/api/cart/account-cart.api.spec.ts -- npx playwright test tests/api/cart/account-cart.api.spec.ts --project=chromium -g "different books|A and C" ; UI: tests/e2e/cart/account-cart.spec.ts -g "lists both"
Evidence: evidence/run-reds-1.txt, evidence/run-reds-2.txt, evidence/run-acct-group-1.txt (RUN-8 output).
Person's answer: question 5 (answer:r-xxxxxxxx/5).
