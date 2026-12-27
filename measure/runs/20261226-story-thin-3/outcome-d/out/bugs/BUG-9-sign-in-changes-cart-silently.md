# BUG-9. Sign-in drops or cuts cart books without telling the shopper

Status: draft, not filed anywhere. Who has seen it: reproduced again by a separate pass of this work (the line cut to 2 and the other book dropped, no notice; out/evidence/replay-check.txt, out/evidence/walk/replay/chk99-cart.png). Stand: the same one local stand throughout.

Severity: minor: the product owner set it as low severity; needs stock to change between the guest add and sign-in
Impact: The shopper orders fewer copies or books than they chose without knowing.
Build: 1.0.0 (info.version of GET /api/openapi), stand: local
Origin: cannot be established: the history holds one commit and there is no earlier build to run

## Steps
1. As a guest add 3 copies of book X. 2. Admin lowers X stock to 2 (or 0). 3. Sign in through the page.

## Expected
The shopper is told which book was removed or reduced.
Source: the product owner's answer: "покупатель должен узнать, что корзина изменена: молчаливое изменение — баг низкой серьёзности"

## Actual
Only "Successfully logged in!"; the line is cut to 2 or gone. The merge answers only a count (merge/route.ts) and LoginPage.tsx:36 reads nothing of it.

## Reproduction
Repeated: suite and hand walk. npx playwright test tests/e2e/cart/sign-in-cart.spec.ts -g "told" --project chromium --workers=1 --retries=0
Evidence: out/evidence/run-final.txt, out/evidence/walk/w8.log, out/evidence/walk/chk99-after-signin.png, out/evidence/walk/chk99-cart.png
Red test: tests/e2e/cart/sign-in-cart.spec.ts :: a quantity cut to the stock at sign-in is told to the shopper

## Manifestations
- quantity cut ("a quantity cut to the stock at sign-in is told to the shopper")
- sold-out book dropped ("... an empty account cart")

## Look around
The cart page shows no notice either.
Duplicates: Searched the other bugs of this report and the exported ticket XPANBFLFA-44 by area and symptom: none. The tracker is not reachable.
