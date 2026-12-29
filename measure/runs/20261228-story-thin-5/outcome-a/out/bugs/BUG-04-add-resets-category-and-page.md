# BUG-04. Adding from the catalog throws away the chosen category and page

**Severity:** Medium

**Steps:** open a category (/?category=fantasy) or page 2 (/?page=2), press "Add to Cart" on any book.

**Expected:** the shopper stays where they were; only the badge and the message change. **Source:** README: the catalog state is in the URL; plain logic.

**Actual:** the list jumps: /?category=fantasy -> / ("All Books (38)"), /?page=2 -> /. With other filters the category and page are dropped and the rest stays (/?category=mystery&sort=price_desc&maxPrice=20 -> /?sort=price_desc&maxPrice=20; /?query=the&page=2 -> /?query=the).

**Cause (read in code):** HomePage.handleAddToCart: `if (current.category || current.page > 1) go({ category: undefined })`.

**Evidence:** evidence/context_category_fantasy-before.png / -after.png, evidence/context_page_2-before.png / -after.png, evidence/ui-probe.txt. Test: tests/e2e/cart/add_to_cart.spec.ts "BUG-04" (2 cases).
