# Questions to the product owner: all answered (answer:r-xxxxxxxx/1)

| # | Question | Answer | Effect |
|---|---|---|---|
| 1 | Add after the session ended or the account was deactivated goes to a guest cart | Bug in both cases | BUG-22 (Medium) |
| 2 | Stock below the quantity in the cart | No order is right; checkout must name the book and how many are left, and show the sum or say it could not load | BUG-23, BUG-24 (Medium); no cart-page warning and active Place Order are not bugs |
| 3 | Silent cart changes | Deleted book and sign-in changes: bugs; new price: correct | BUG-25, BUG-26 (Low) |
| 4 | Disabled "Out of Stock" button instead of the story's message | Correct | No bug; test now asserts the disabled button |
| 5 | Double click adds two | Correct | No bug |
| 6 | Two tabs | Old number until reload is fine; last chosen quantity stays and is shown | No new bug |
| 7 | Free shipping at exactly $50.00 | Bug | BUG-27 (Low) |
| 8 | 999: per line or per request | Per line, repeated adds too | BUG-21 updated |
| 9 | sessionId in cart responses | Bug | BUG-28 (Medium) |
| 10 | Keyboard focus after adding | Must stay | BUG-29, BUG-30 (Low) |
| 11 | How a build is named | What the application answers | NextBookstore API 1.0.0 (GET /api/openapi) |

No question is open.
