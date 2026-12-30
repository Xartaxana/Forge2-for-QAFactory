# BUG-1: A book in the guest cart disappears at sign-in when the account cart already holds a different book

Status: draft, waiting for the person's decision. Nothing was filed anywhere.

- Requirement: README "Guest cart that follows you into your account at sign-in"; openapi `POST /api/cart/merge` "Move the guest cart into the signed-in user cart. The higher quantity wins, capped at stock."; AUTH.md "After sign-in the login page calls `POST /api/cart/merge`; the higher quantity wins when both carts hold the same book, capped at stock."
- Expectation source: the product owner's answer (question 6): "Остаются обе книги. Корзина гостя переходит в аккаунт: для одной и той же книги берётся большее количество, разные книги остаются обе. Если книга гостя пропадает при входе, это баг." (both books stay; for the same book the higher quantity; a guest book that vanishes at sign-in is a bug). The written docs do not say what happens to a guest book the account cart lacks; the owner's answer settles it.
- Severity: major. A returning customer who browses as a guest and adds books, then signs in to an account that already has a cart, loses every guest book that is not already in the account cart. It is silent (no message, the sign-in succeeds with "Successfully logged in!") and it happens every time in that everyday flow. No money is lost and the books can be added again, but nobody is told to do so; the sale of those books is lost. Not critical: no payment or account data is hurt.
- Impact: the customer loses the books they picked as a guest and does not know it; they go to checkout with an incomplete cart or leave.
- Origin: cannot be established. The product source has one commit and no earlier build can be run, so the same steps could not be tried before the story's change. The behaviour is a deliberate branch in the code, `mergeGuestCart` in ../MyBooks/src/lib/services/cartService.ts: line 124 `const accountHasCart = (await tx.cartItem.count({ where: { userId } })) > 0` and line 136 `} else if (wanted > 0 && !accountHasCart) {` (otherwise the guest line is deleted, line 141-142). That is the cause named in code; the expectation does not come from the code.
- Build: MyBooks source commit a1ee5d3fe82c06f8d77c7c97611858bf540d352c, Next.js BUILD_ID PjnCuULeS-Ut4AhIKsfUn (read again from the stand's .next/BUILD_ID). Stand: local (http://localhost:3001).
- Seen by: the tests stage (4 reproductions on the same stand with fresh data each time: RUN-5, RUN-6, and the two diagnostic tests of RUN-7) and again by hand by the report stage (1 of 1). Nobody outside this run, no second stand.

## Start
The stand is at its fixed starting set (`bash ../reset-stand.sh`). The regular user account (USER_EMAIL in ./.env) has an empty cart. Two books exist with stock of at least 2: book A and book B.

## Steps (a person's way)
1. As the regular user, sign in, open book A and press Add to Cart (cart badge 1). Sign out.
2. As a guest (no session), open book B and press Add to Cart with quantity 2 (badge 2).
3. Open Sign in and sign in as the regular user with the form.
4. Open the Cart page.

## Expected
The cart holds both books: A x1 and B x2 (owner's answer above).

## Fact
The cart holds only A x1. Book B is gone, with no message. Read back through the account's own cart after the merge (a channel other than the sign-in form): `{"74":1}` (only A) in the API case; `{"77":1}` (only A) after the browser form sign-in. Evidence: out/evidence/bug-merge-diag-1.txt (lines "DIAG account A1, guest B2 C1" and "DIAG form") and out/evidence/bug-merge-red-run.txt (the failing assertion: expected `{57: 1, 59: 2}`, received `{57: 1}`).
Steps 1-4 were then walked by hand in the browser tool by the report stage (guest book 28 x2, account book 3 x1): the cart page shows only "1984" x1, no message; GET /api/cart as the signed-in user returns only book 3. Evidence: out/evidence/bug-merge-hand-walk.txt, out/evidence/bug-merge-hand-walk-cart.png. Reproduced by hand 1 of 1.

## Manifestations (one cause, `!accountHasCart`)
1. Guest B x2, account A x1, `POST /api/cart/merge` -> only A x1 (test: CHK-9 "the guest holds a book the account cart does not have", red in RUN-5 and RUN-6; diagnostic).
2. Two guest books B x2 and C x1, account A x1 -> only A x1; both guest books lost (diagnostic, bug-merge-diag-1.txt).
3. Mixed: guest A x3 and B x2, account A x1 -> A becomes 3 (the same-book rule runs) but B is lost in the same merge, so one merge both applies the owner's rule and drops a book.
4. The login form path (browser: guest adds B, signs in with the form, account holds A) -> server cart A x1 only (diagnostic). The login form calls the same endpoint, so one fix covers both; no separate test is red for it, because CHK-20 covers only the empty-account and same-book starts.

Control: the same steps with an empty account cart move both guest books (`{"75":2,"76":1}` for guest B x2 and C x1, bug-merge-diag-1.txt), and CHK-9 "only the guest holds the book" passes. So the loss depends only on the account cart not being empty.

## Red test
`tests/api/cart/account-cart-merge.spec.ts` :: "CHK-9 the guest holds a book the account cart does not have: it is moved, the account books stay" (also fails with the assertion `CHK-9.1 the account cart holds its own book and the moved guest book`).
Command: `PW_TEST_HTML_REPORT_OPEN=never npx playwright test --project chromium --retries=0 tests/api/cart/account-cart-merge.spec.ts -g "does not have"`
Red 2 of 2 (RUN-5, RUN-6); it stays red until the product is fixed.

## Links, duplicates, look around
- Links: none. Duplicates: this story's bugs, none (no other bug is drafted); no tracker reachable (KN-66), so not searched there.
- Look around: same book in both carts (higher quantity wins, one line, second merge changes nothing, stock cap): passes. Guest cart empty: nothing changes (passes). Account empty: the guest cart moves whole (passes). Several guest books and the mixed case: fail by the same cause (manifestations 2 and 3). A guest book with no stock is dropped by design and the docs say "capped at stock": not judged as a defect. Other paths that merge a cart: none (the login form and `POST /api/cart/merge` are the only callers; checked by searching ../MyBooks/src for "merge").
