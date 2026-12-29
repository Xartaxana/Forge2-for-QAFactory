# A book added while an order is being paid disappears: not in the order, not in the cart (not tried by hand; brought out by program timing)

- Severity: major: a chosen book is lost (grave), but the add must land within tens of milliseconds of the order, from a second tab or device, so one step down from critical; not tried by hand, brought out by program timing.
- Impact: the shopper was told the book is in the cart; it is neither bought nor kept.
- Requirement: API: "Pay for the signed-in user cart and turn it into an order" (only the cart that was paid becomes the order).
- Expectation from: plain logic: an accepted add is either ordered or still in the cart
- Build: Next.js buildId oZHyxVFlv-Zuxu_f-vXcm (read after testing, see out/evidence/build.txt); local stand, chromium
- Origin: cannot be established: the source repository holds one commit and no earlier build is at hand to compare.
- Duplicates: searched this work's 19 drafts, no other with this cause; the tracker is not reachable, so it was not searched.

## Start
A confirmed account with one book in the cart; a second book in stock.

## Steps
1. Signed-in account with one book in the cart
2. Send the order (POST /api/orders, or press Place Order)
3. Within a few tens of milliseconds add another book (another tab or device)
4. Read the order and the cart

## Expected
The second book is in the order or still in the cart.

## Actual
The add answers 201, and the book is in neither: 7 of 10 attempts at offsets 0 to 40 ms (1 of 4 in the first look, offsets 0 to 600 ms).

## Breaks at
the timing of step 3: 100 ms or more after the order request the book stays in the cart.

## Cause (from reading the code)
Code reading (orderService.ts, CartService.clearCart after the order): the whole cart is cleared, not the ordered lines.

## Looked around
Without overlap an add after the order stays in the cart (the order test adds anew). Offsets of 100 ms and more kept the book in the cart.

## Red test
no red test: the window is a few tens of milliseconds and the outcome depends on timing; a test would pass by luck. The log of 10 attempts is the proof.

## Evidence
- out/evidence/p3-add-during-payment.txt
- out/evidence/p1-add-during-payment.txt
