# BUG-10. A sold-out book stays in the account cart after sign-in

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work. Stand: the same one local stand throughout.

Severity: minor: needs a book to sell out while it sits in an account cart; checkout still refuses the order
Impact: The shopper keeps a line that cannot be ordered and blocks checkout until they remove it.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. Sign in, add book X, sign out. 2. As a guest add X and another book. 3. Admin sets X stock to 0. 4. Sign in. 5. Open the cart.

## Expected
X is not in the cart after sign-in.
Source: the product owner's answer: "книги, которой нет в наличии, после входа в корзине быть не должно"

## Actual
X stays in the cart. cartService.ts:131-135: when the account already has the line and the wanted quantity is 0, the account line is left as it was.

## Reproduction
Repeated: suite and probe. npx playwright test tests/e2e/cart/sign-in-cart.spec.ts -g "holding the sold-out book" --project chromium --workers=1 --retries=0
Evidence: out/evidence/run-final.txt, out/evidence/reds/soldline.log
Red test: tests/e2e/cart/sign-in-cart.spec.ts :: a book sold out before sign-in is dropped and the shopper is told: an account cart holding the sold-out book

## Manifestations
- guest also had X (suite and probe)
- guest did not have X: the account line stays too (probe); answer 7 is worded for any cart after sign-in

## Look around
Over-stock quantity on an existing account line is cut to the stock by the same code (not 0).
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
