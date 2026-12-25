# Questions to the product owner — all answered

Q1. Same book in guest and account cart on merge: larger quantity stays (docs/AUTH.md). -> Intended, NOT a bug. (My earlier open doubt is closed; BUG-1 is unaffected.)
Q2. Add-to-cart from a filtered/paged catalog resets category/page. -> Defect (BUG-2 confirmed).
Q3. Stock gone while item is in cart: order not created is right, but the checkout must clearly and persistently show which book is short and how many remain; the grey empty summary is wrong. A cart warning would be nicer but its absence is not a bug if checkout is clear. -> Checkout does not do this: BUG-4.
Q4. Disabled "Out of Stock" button on a zero-stock product is correct. -> Not a bug.
Q5. Registration does not sign in; guest cart moves at sign-in. -> Acceptable.

No open questions.
