# BUG-13. On the book page the second of two quick clicks is ignored

**Severity:** Low

**Steps:** 1 copy of a book in the cart; on its page double-click "Add to Cart".

**Expected:** 3 copies. **Source:** product owner, answer 3: two presses are two additions.

**Actual:** 2 copies and one success message (6 of 6). With 300 ms of added latency a second click up to 300 ms later is ignored too.

**Cause (read in code):** the button is disabled while the first request runs (BookDetailPage, `adding`).

**Evidence:** evidence/po-answers-probe.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-13".
