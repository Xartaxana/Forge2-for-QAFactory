# Wishlist "Move to cart": nothing is shown when the request cannot reach the server

Status: draft, not filed. Build: Next.js buildId alnxZD0cg8VnGQiJxBjwf.

## Steps
Start: signed-in user with an in-stock book in the wishlist; the connection to `/api/cart` is cut (the test aborts the POST in the browser).
1. Open the wishlist.
2. Press "Move to cart" on the book.
## Expected
An error message is shown, no success message, cart and wishlist unchanged. Source: plain logic and consistency: book page, card and cart page show "Failed to add book to cart"/an error in the same case; a failed action must not stay silent. No written requirement (REQ-12 is a suspected-bug expectation); no product-owner question was asked because no reading of "no feedback at all" looks intended.
## Actual
No toast at all (the click ends in an unhandled promise rejection). `moveToCart` in WishlistPage.tsx has no try/catch around its `fetch` calls. Same code shape in `remove` (wishlist delete) was found by reading, not run. When the server answers 500 the error is shown (that test passed).
## Evidence
`evidence/runs/run-all-2.txt` failure 14, `run-signed-3.txt`.
Red test: tests/e2e/cart/add-to-cart-signed-in.spec.ts "wishlist Move to cart when the server cannot be reached: an error is shown, never success, cart unchanged".

## Record
Severity: low. Only when the network fails; the shopper sees nothing and may think the page is stuck; no data harm.
Impact: wishlist page.
Origin: unknown: the merge history is not in the folders (one commit), so the introducing change is not known.
Reproduced: always (2 launches); confirmed: repeated.
Manifestations: Move to cart with the server unreachable: silent; wishlist remove has the same code shape (read in code, not run).
Duplicates: none: no bug is filed yet; the person files them.
Look around: Cart page quantity change, card add, book page add and wishlist with 500 answer all show an error (tests pass).
Evidence copies (this report's folder): out/evidence/runs/run-all-2.txt, out/evidence/runs/run-signed-3.txt.
The failure is one the tester caused (the browser request to /api/cart is aborted before the click); it is not shown with a real outage.
Nobody outside this run has read this draft; nothing is filed. The person files it.
