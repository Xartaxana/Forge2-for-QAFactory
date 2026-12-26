# BUG-12. Sign-in leaves an out-of-stock book in the cart when the same book was in both carts

Severity: minor - the shopper sees an unbuyable line (checkout will refuse it); nothing is lost; needs the stock to hit 0 while the book sits in both carts. Owner called it low.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 1 (b): "Книги, которой нет в наличии, после входа в корзине быть не должно — так же, как книги только из гостевой корзины." The code comment says the same: books with no stock are dropped on merge.

## Steps (start: reset stand; user@bookstore.com; admin can set stock)
1. Sign in as user, add 2 copies of "1984" (book 3), sign out. 2. As guest add 3 copies of book 3. 3. As admin set stock of book 3 to 0. 4. Sign in as user and open the cart.

## Actual
Account line stays at 2 copies of the out-of-stock book (merge 200, account [[3,2]]). A guest-only book with stock 0 is dropped (control, C9 pattern). Read through the API (design11.txt C5); not walked in the browser: not tried by hand: the API shows the stored state.

## Evidence
out/evidence/checks/design11.txt (C5). Red test: no red test written: needs the admin to change stock in the same test; not done in this request.
Look around: merge higher-wins, stock cap and guest-only moves behave as documented.
