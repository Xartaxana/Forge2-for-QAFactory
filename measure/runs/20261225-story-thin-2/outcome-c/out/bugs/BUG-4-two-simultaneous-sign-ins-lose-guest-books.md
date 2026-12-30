# BUG-4. Two sign-ins at the same moment lose guest books: only one book survives the merge (not reproduced by hand)

Severity: minor - cart items are lost with no message, but it needs two sign-ins into one account carrying the same guest cart at the same instant (two tabs or a double submit); items can be added again. Different cause from BUG-1.
Status: draft. Found by checker 1; not repeated by the last stage (evidence shows the claim). 3 of 3 runs with an empty account; the non-empty-account case once.
Build: the product names no build. Stand: local.

## Expected and source
Written: README line 8 "Guest cart that follows you into your account at sign-in"; the single merge moves all three lines (control). Plain logic: a second merge of the same guest cart must not make the first one lose lines.

## Steps (start: reset stand; guest cart {book 3 x2, book 6 x1, book 7 x1}; user account with an empty cart)
1. Open the sign-in page in two tabs of one browser (same guest cookie).
2. Press Sign in in both at the same instant (a program: two parallel POST /api/cart/merge with the same guest cookie). By hand at a person's pace: not tried.

## Actual
Both answer `{"merged":3}`; the account cart holds only book 3 x2, books 6 and 7 are gone (3 of 3). With a non-empty account one answer is 404 `{"error":"Not found","code":"NOT_FOUND"}`. Control: one merge moves all lines {3x2, 6x1, 7x1}.

## Evidence
out/evidence/checks/looks3-merge-race.txt.
Red test: no red test: needs two requests in the same instant; not written. Origin: cannot be established. Duplicates: not searched: tracker unreachable; BUG-1 is a different cause (the non-empty-account rule), fixing it does not remove this. Look around: delayed (3 s) merge leaves no stale badge.
