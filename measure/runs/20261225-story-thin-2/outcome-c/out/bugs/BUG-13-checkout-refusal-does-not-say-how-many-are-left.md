# BUG-13. Checkout refuses an over-stock cart without saying how many copies are left

Severity: minor - the shopper learns which book is short but not how many to keep; one edit away from a fix; every shopper whose book sold down after adding meets it.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 2: the refusal is right, "человек должен ясно видеть, какой книги не хватает и сколько осталось". The cart page also shows nothing (the owner calls that no bug by itself when checkout is clear).

## Steps (start: reset stand; signed in as user)
1. Add 4 copies of "Moby-Dick" (book 7, stock 4). 2. As admin set its stock to 2. 3. Open the cart, press Proceed to Checkout, fill the form, press Place Order (the refusal also shows when the page loads).

## Actual
Toast "Insufficient stock for book: Moby-Dick" - the book is named, the remaining quantity (2) is not. (The cart page's own refusal says "Only 4 in stock"; the order path does not.)

## Evidence
out/evidence/checks/looks7.txt, T-checkout-over-stock.png. Red test: no red test: needs a stock change by the admin in the test; not written.
Look around: the cart page and book page refusals name the number.
