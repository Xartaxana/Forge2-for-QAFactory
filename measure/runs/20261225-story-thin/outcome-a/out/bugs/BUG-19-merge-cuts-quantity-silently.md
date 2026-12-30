# BUG-19: When the guest cart is merged at sign-in and a quantity is cut down to the stock, the person is not told

Requirement: product owner, Q9 (b): "Если количество при переносе корзины урезано до остатка, человеку нужно об этом сказать. Низкая серьёзность."
Severity: low - owner's word; the shopper ends with fewer copies than they chose and no word, but never more than exists.
Impact: a guest who chose 8 copies finds 5 in the account cart without explanation.
Origin: cannot be established. Build: unknown, stand: local.
Start: reset stand; guest with 8 copies of book 1 (stock 10); an admin lowers its stock to 5 before sign-in (program/API setup).
Steps: 1. sign in as the regular user (the page calls POST /api/cart/merge). 2. open /cart.
Expected: a message that the quantity was cut to 5. Actual: cart holds 5; the merge answers {"merged":1}; the page says only "Successfully logged in!". The cut is documented in openapi, the missing word is the defect. Seen at API level (the page ignores the merge answer, BUG-2); the UI walk was not made.
Evidence: out/evidence/probes/p8_answers.out. Reproduced 1 of 1. No red test: needs a stock change and a UI message wording not yet defined.
Links: BUG-2 (same unchecked merge answer). Duplicates: none.
Final-stage re-check: stock 5 -> cart 5 with merge answer {merged:1}; stock 8 -> 8 (no cut). Same silent answer either way.
