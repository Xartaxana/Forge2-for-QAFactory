# Book page: quantity 0, -1, 1.5, abc or empty is silently changed to 1 and one copy is added, with no message

Status: draft, not filed. Build: Next.js buildId alnxZD0cg8VnGQiJxBjwf.

## Steps
Start: guest, book page of an in-stock book (stock >= 2).
1. Type 0 (or -1, 1.5, abc, or clear the field) into the Quantity input.
2. Press "Add to Cart".
## Expected
The value is rejected with a clear message and nothing is added. Source: the product owner's answer (question 2: "Quantity 0, -1, 1.5 or \"abc\" on the book page must be rejected with a clear message, and nothing is added to the cart.").
## Actual
No error toast; the control turns the value into 1 (`setQuantity(Math.max(1, parseInt(value) || 1))` in BookDetailPage.tsx) and the page adds one copy with the success toast. In the test the cart went from 1 to 2 copies. 1.5 becomes 1. The API itself refuses all of these values (400), so only the page converts them.
## Evidence
`evidence/runs/run-all-2.txt` failures 6-10 (one per value; "an error message about the quantity is shown" and "nothing is added" both failed); manual: `evidence/manual/chk19-keyed.png`.
Red test: tests/e2e/cart/add-to-cart-guest.spec.ts "book page quantity <0, -1, 1.5, abc, empty>: a message says it is not acceptable and nothing is added" (five data rows).

## Record
Severity: medium. The shopper gets a different quantity than typed with no warning, but only one copy more and visible in the cart; every shopper typing a wrong value meets it.
Impact: book page add only; API and cart page refuse the same values.
Origin: unknown: the merge history is not in the folders (one commit), so the introducing change is not known.
Reproduced: always, 5 of 5 values; confirmed: repeated.
Manifestations: 0; -1; 1.5; abc; empty.
Duplicates: none: no bug is filed yet; the person files them.
Look around: API refuses all five values (tests pass). Cart page quantity input: 0 sends nothing, empty shows a message (manual walk).
Evidence copies (this report's folder): out/evidence/manual/chk19-keyed.png, out/evidence/runs/run-all-2.txt.

Nobody outside this run has read this draft; nothing is filed. The person files it.
