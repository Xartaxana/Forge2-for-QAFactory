# Add to Cart: a cart line can grow past 999 copies by repeated adds

Status: draft, not filed. Build: Next.js buildId alnxZD0cg8VnGQiJxBjwf.

## Steps
Start: a book with stock 1500 (made by an admin), a guest session.
1. `POST /api/cart {"bookId":B,"quantity":999}` -> 201 (line = 999).
2. `POST /api/cart {"bookId":B,"quantity":1}`.
Variant: add 998, then add 2.

## Expected
A cart line holds at most 999 copies; an add that would make it more is refused with a clear message and the cart stays. Source: the product owner's answer (question 2: "не больше 999 на строку... Количество вне этого отклоняется с понятным сообщением"); the code and openapi already limit a single call to 999.
## Actual
Step 2 answers 201; the line holds 1000 (the second variant: 1000 as well). A single call with 1000 is refused, so the limit is checked only per call, not per line. Cause: `addToCart` checks the sum against stock only (`fitsInStock`), the 999 maximum lives only in the request schema. PUT /api/cart/:id with 1000 is refused (same schema), so the cart page cannot make the line over 999 but the add can.
## Evidence
`evidence/runs/run-all-2.txt` failures 1 and 2; `run-api-2.txt`.
Red tests: tests/api/cart/add-to-cart.api.spec.ts "per-line limit 999: 999 is taken, one more is refused, 1000 in one call is refused" and "per-line limit 999: 998 then +2 (cart+add = 1000) is refused".

## Record
Severity: low. Needs a book with stock above 999 and more than 999 copies in one cart; very rare; the harm is an over-limit line that the cart page cannot create itself.
Impact: all add paths (they share POST /api/cart).
Origin: unknown: the merge history is not in the folders (one commit), so the introducing change is not known.
Reproduced: always; confirmed: repeated.
Manifestations: 999 + 1 = 1000 accepted; 998 + 2 = 1000 accepted.
Duplicates: none: no bug is filed yet; the person files them.
Look around: PUT /api/cart/:id has the same schema max 999 and refuses 1000 (read in code); merge takes the higher of two lines each at most 999, so it cannot pass 999 (by code).
Evidence copies (this report's folder): out/evidence/runs/run-all-2.txt, out/evidence/runs/run-api-2.txt.

Nobody outside this run has read this draft; nothing is filed. The person files it.
