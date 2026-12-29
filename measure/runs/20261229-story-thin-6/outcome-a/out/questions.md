# Questions to the product owner

## Open

5. **Guest cart lifetime. No decision yet.** Seen: the guest cookie expires 30 days after it is first created. A second add 5 s later sent no new cookie and left the expiry unchanged, so an active shopper's cart still disappears 30 days after the first visit. Should activity extend it? (evidence/po-answers-probe.txt, "Q5")
8. **Sold-out lines that the guest did not bring.** The account cart holds a book that has since sold out; at sign-in the guest brings only other books, or none. Your answer to 4 says a sold-out book should not be in the cart after sign-in. Does that include such older account lines, or only books arriving from the guest cart? Seen: the line stays (evidence/merge-soldout-account-only.png).

## Answered

| # | Question | Answer (summary) | Outcome |
|---|----------|------------------|---------|
| 1 | Cart gives no warning when stock drops | Not a bug by itself, provided checkout clearly shows which book is short and how many are left | Checkout does not: BUG-09 |
| 2 | 5 to 4 refused when 2 are in stock | Correct: allowed range is 1 to stock | Pass |
| 3 | Double click on a book already in the cart | Two clicks are two additions, none lost or doubled | BUG-03, BUG-13. My question was wrong: it said 2 copies are added, but only 1 of the 2 clicks was counted |
| 4 | Sign-in cuts or removes guest quantities silently | Cutting and removing are right; silence is a low bug | BUG-10; sold-out book that stays: BUG-11 |
| 6 | Deactivated account adds as guest | Bug: sign out or refuse | BUG-12 |
| 7 | Removal without confirmation | Acceptable | Pass |
