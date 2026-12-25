# BUG-2: Adding a book to the cart from a filtered/paged catalog resets the category filter

**Severity:** medium (illogical behaviour)

## Steps
1. Open /?category=fantasy (or go to catalog page 2).
2. Click "Add to Cart" on any book.

## Expected
Book is added, badge increments, the shopper stays on the same list (same category/page). Source: plain logic; the home page code comment says "Everything the shopper chooses lives in the URL"; adding to cart is not a navigation. (If this is intentional, PO to confirm — see Q2 in report.)

## Actual
Badge increments but the URL becomes `/` and the list reverts to all books (the handler calls `go({ category: undefined })` when a category or page>1 is active), so the shopper loses their place and cannot add a second fantasy book without re-filtering.

## Evidence
Automated test `tests/e2e/cart/add-to-cart.spec.ts` ("keeps the category filter") fails; manual run: URL after click = http://localhost:3001/.
