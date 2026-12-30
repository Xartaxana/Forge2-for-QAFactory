# Questions to the product owner: "Add to Cart"

## Answered

| # | Question | Answer |
|---|---|---|
| 1 | Is a disabled "Out of Stock" button enough, instead of an "Out of stock" message after a click (as the old ticket words it)? | Yes. |
| 2 | What must the cart show when stock drops below the quantity already in it? | No order is made. The shopper must see clearly which book is short and how many are left. A warning in the cart would be better, but its absence alone is no bug. |
| 3 | Is the list of normal cart behaviour right (failures shown, no copy lost, catalog state kept, badge, ownership, wishlist move, admin, exact prices)? | Yes, except a lost connection: the add must be completed. |
| 4, 5 | Is this the right list of requirements? | Yes, with: a lost connection as above; quantity 0, -1, 1.5 or "abc" on the book page is rejected with a clear message and nothing is added. |
| 6.1 | Must the shopper be told when sign-in lowers a quantity or removes a sold-out book? | Yes; silence is a low bug. |
| 6.3 | Must an interrupted add also complete after a reload or on the next visit? | Yes. |
| 6.4 | Is there a limit per cart line? | At most 999, refused with a clear message. |
| 6.5 | Add after a sign-out in another tab? | No success into a guest cart; ask to sign in. |
| 6.6 | A cart or wishlist that did not load? | Says so; never "empty". |
| 7, 8 | Is this the right set of checks? | Yes. |
| 9.1 | Lower the account's own lines at sign-in too? | Yes and say so; not lowering is no bug by itself if checkout shows book and count. |
| 9.2 | A notice covers the Cart link on a phone for a few seconds? | Low bug. |
| 9.3 | Registration on the way to checkout ends on the catalog? | Low bug. |
| 9.4 | A stale cart page keeps a line removed elsewhere after a refused action? | Low bug. |
| 9.5 | A double click on "Move to cart" adds two copies? | Bug: one saved book moves once. |

## Open, asked and left undecided

- **How long must a guest's cart be kept?** (6.2) No decision yet. Seen: the guest cart cookie lasts 30 days (`out/evidence/part1/p2-api-merge.txt`). Nothing is judged against it.

## Answered after the report

| # | Question | Answer | What it changed |
|---|---|---|---|
| 10.1 | A price or the cart changes while checkout is open | The shopper must see the sum that will be charged. | BUG-21 stands. |
| 10.2 | Two orders at once from one cart | One cart makes one order. | BUG-04 stands. |
| 10.3 | Failed merge; summary stays loading | Both are bugs. | BUG-13, BUG-17 stand. |
| 10.4 | Focus lost after a keyboard add | Low bug. | BUG-27, BUG-28. |
| 10.5 | "Internal server error" | Low bug. | BUG-29. |
| 10.6 | "Valid quantity is required" for -1 | Clear enough. | Tests loosened. |
| 10.7 | How a build is named | What the application answers. | Nothing. |
