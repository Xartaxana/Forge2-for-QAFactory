# Questions to the product owner

## Answered
1. Out-of-stock book: what should an attempt to add it look like? -- A disabled "Out of Stock" button is correct.
2. Adding from a catalog card: what happens to the catalog view? -- The category and the page stay.
3. Is this what the story is about? -- Yes, with one correction: quantity 0, -1, 1.5 or "abc" on the book page is rejected with a clear message and nothing is added; a visible correction is not enough.
4. The same confirmation after the correction -- Go on.
5. Three cart cases -- A line holds at most 999; a quantity outside the range is refused with a clear message and the line does not change. Short stock: no order, and the shopper must see which book is short and how many are left (a warning in the cart is welcome, its absence alone is no bug). A deleted book may leave the cart, but the shopper must be told which one.
6. Is this the right set of checks? -- Yes, with one correction: if the connection drops during an add, the system must complete the action.
7. Cart merge at sign-in -- Lowering to stock and leaving out a sold-out book is correct, but the shopper must be told; a silent change is a low-severity bug.
8. Confirmation of the checks -- Go on.
9. Four doubtful places -- A failed merge at sign-in must be told in words. A stale second tab may show old numbers, but after a refused change it must show the cart as it is (low). Focus stays where the shopper was after a keyboard add. A notice must not hide the Cart link and counter, on a phone too (low).
10. Unshown sum at checkout -- A bug: the shopper must see the sum that will be charged, also when the price or the cart changes after the total was shown.
11. A double click on "Add to Cart" on a card -- Two clicks are two adds; correct.
12. One book failing to load on the cart page -- The page may show an error with a retry; the shopper is told and the cart is not called empty. Keeping the other lines is welcome, its absence is no bug.
13. A cart or wishlist that did not load -- The page says so and does not call it empty.
14. Naming the build -- Call it what the application itself answers.
15. Two quick presses on the wishlist's "Move to cart" -- A bug (answer: a). "Move to cart" is an ordinary add of one copy, after which the book leaves the wishlist. So one saved book moves once, as one copy, even when the button is pressed twice. "Two clicks are two adds" is about "Add to Cart" and does not apply here.

## Open
None.
