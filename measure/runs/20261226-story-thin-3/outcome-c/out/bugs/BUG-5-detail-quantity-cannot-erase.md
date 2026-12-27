# BUG-5: Quantity on the book page cannot be erased: typing 3 after Backspace gives 13

- Requirement / expectation: Story: 'Given I select quantity = 3 ... the cart should show quantity = 3'; plain logic: a field takes what is typed. Product owner: a line holds 1 up to the stock and at most 999; a quantity outside that is refused with a clear message and nothing reaches the cart (typing 0 and pressing Add breaks this).
- Severity: major: everyday editing puts a different number of copies in the cart
- Impact: The shopper adds 13 copies when they typed 3.
- Origin: cannot be established: the repository holds one commit and no earlier build is available
- Build: the app answers API version 1.0.0 (/api/openapi), no build number. Stand: local (http://localhost:3001), seeded data
- Start: any book with stock 10 or more.

## Steps
1. Open the book page (Quantity 1).
2. Click the field, press End, Backspace.
3. Type 3.

## Expected
Field shows 3.

## Actual
The field jumps back to 1 on erase, so it shows 13. Keyed '-1' becomes 11 and '2.5' becomes 15. Workaround: select all, then type.

## Evidence
out/evidence/walk.txt, out/evidence/detail-qty-typed-3.png

## Red test
`tests/e2e/cart/add-to-cart.spec.ts` — `npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "takes what the shopper types" --project chromium`

For typing 0: `npx playwright test tests/e2e/cart/cart-rules.spec.ts -g "0 on the book page" --project chromium`

## Duplicates and links
Duplicates: the other bugs of this run have different causes; the project's tracker was not searched (not reachable).

## Look around
'0' becomes 1; values above stock are accepted in the field and refused by the server on Add.

Also: typing 0 turns the field into 1, and Add then puts a copy in the cart with "Book added to cart" (out/evidence/ui10.txt). Seen in WebKit too: erase and type 3 gives 13 (out/evidence/probe-webkit.txt).

Erasing the field (which turns it into 1) or typing 0, then Add to Cart, puts 1 copy in the cart with "Book added to cart" (out/evidence/check-look.txt).

Status: draft, not filed; seen only by this run.
