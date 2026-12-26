# Sign-in: the guest cart is thrown away when the account already has a cart with another book

Status: draft, not filed. Build: Next.js buildId alnxZD0cg8VnGQiJxBjwf.

## Steps
Start: reset stand; regular user has book B in the account cart; a guest session of the same browser has book A (other book).
1. As a guest add book A (quantity 2) from the card.
2. Sign in as the user through the login page (it calls `POST /api/cart/merge`).
3. Open the cart.
## Expected
Both books stay; for the same book the higher quantity wins. Source: the product owner's answer (question 3: "Остаются обе книги... Если книга гостя пропадает при входе, это баг."); AUTH.md "the higher quantity wins when both carts hold the same book".
## Actual
Only book B is in the cart; book A is gone (the guest line is deleted). Manual walk: account 38x3+17x1, guest 17x3 + book 6x1 -> after sign-in 38x3, 17x3, book 6 dropped (cart showed 6 copies). Cause: `mergeGuestCart` moves a guest line into the account only when `!accountHasCart`; otherwise the guest line is deleted (`else { delete }`). This also drops every other guest book regardless of stock.
## Evidence
`evidence/runs/run-all-2.txt` failure 5, `run-api-2.txt`; screenshot `evidence/manual/chk46-after-signin.png`; `evidence/manual/walk-logs.txt`.
Red test: tests/api/cart/cart-merge.api.spec.ts "account holds book B, guest holds book A: both books stay in the account".

## Record
Severity: major. A shopper who filled a cart as guest and has an old account cart loses the new choices silently at sign-in; common path (guest browses, then logs in) for returning customers.
Impact: sign-in with a guest cart, also by callbackUrl; checkout from the merged cart.
Origin: unknown: the merge history is not in the folders (one commit), so the introducing change is not known.
Reproduced: always; confirmed: repeated.
Manifestations: guest book different from account books is deleted; every guest book is deleted when the account has any cart, whatever its stock; same book in both carts is handled correctly (not affected).
Duplicates: none: no bug is filed yet; the person files them.
Look around: Read mergeGuestCart: the else-branch deletes when accountHasCart. Other merge cases (empty account, higher, lower, capped at stock) pass in the suite; the out-of-stock-dropped case rests only on the code (no source) and is carried to the report.
Evidence copies (this report's folder): out/evidence/manual/chk46-after-signin.png, out/evidence/manual/walk-logs.txt (walk 6), out/evidence/runs/run-all-2.txt.

Nobody outside this run has read this draft; nothing is filed. The person files it.
