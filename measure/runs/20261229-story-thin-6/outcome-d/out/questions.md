# Questions to the product owner

## Answered

| Question | Answer |
|---|---|
| Is a disabled "Out of Stock" button enough for a sold-out book? | Yes. |
| Must adding keep the category and page in the catalog? | Yes. |
| At sign-in, do books that are only in the guest cart stay when the account cart already has others? | Yes, all stay. |
| Is 999 the most one cart line may hold? | Yes, also when added in parts. Not a realistic case. |
| Must the cart page warn when stock falls below the cart? | Yes; a missing warning is a minor bug. Refusal at checkout is right. |
| Must the shopper be told when sign-in lowers a quantity or drops a sold-out book? | Yes; a silent change is a low-severity bug. |
| Are the 22 linked issues available? | They will not be sent; go on and say so in the report. |
| Connection lost during an add? | The system must complete the add; a message is not enough. |
| Two presses of "Move to cart"? | One copy; two copies are a minor bug. |
| Book page field: erase and type 3 gives 13? | Bug: 3 must give 3. |
| Add after sign-out, expiry or deactivation goes to a guest cart? | Bug: ask to sign in; a deactivated account gets no success. |
| Changing a line already removed in another tab? | A refusal message is enough. |
| Double press on "Add to Cart" and "Remove"? | Two clicks are two adds; a second "Remove" must show no error. |
| Price changes while checkout is open? | A charge of a sum not on the screen, without warning, is a bug. |
| Quantity 0, -1, 1.5 or "abc" on the book page? | Rejected with a clear message, nothing added. |
| A slow book page takes only one of two clicks: acceptable? | Yes. |
| Failed cart load shown as "empty"? | Bug: say it could not be loaded. |
| Pop-up message covers the navigation? | Minor bug if it hides the Cart link or counter, phone width too; covering only Home is fine. |
| Short stock at checkout? | Show which book and how many are left, and why there is no total. |
| One book's data fails to load, whole cart page shows an error with "Try again"? | Acceptable. |
| A cart the shopper filled whose total is above $100,000? | It must check out or be refused with a clear reason. |
| How does this project name a build? | It has no name of its own: use what the application answers. It answers `oZHyxVFlv-Zuxu_f-vXcm`, the Next.js buildId in the home page HTML (`/api/version` is 404). |

## Still open

1. **How long must a guest cart live?** The ticket asks that guest carts persist and names no period. Seen in the code only: a cookie of 30 days counted from its creation, not renewed. (a) that is fine; (b) 30 days from the last activity; (c) another period. No decision yet; recorded as open at your request.
