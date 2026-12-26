# Questions to the product owner

All 15 questions were answered (answer:r-xxxxxxxx/1); see the section "Questions to the product owner -- answered" in out/report.md for what each answer changed. No question is open.

---- original text, for the record ----

Each question: what was seen, why nothing written settles it, the answers and what each means.

1. Merge on sign-in, same book in both carts and its stock is 0. Was (guest-only book, stock 0): dropped, the code comment says "books with no stock are dropped". Is (same book in both carts, stock 0): the account line stays, quantity 2 of an out-of-stock book. Evidence: out/evidence/checks/design11.txt C5. (a) keep as built: nothing changes. (b) drop it too: minor bug.
2. Stock falls after adding. A book is in the cart with quantity 3, then its stock drops to 2. Was: not specified. Is: the cart page shows 3 with no warning (only max=2); checkout refuses with "Insufficient stock for book: Jane Eyre". Evidence: out/evidence/api-probe-5.txt, checks/looks7.txt. (a) checkout refusal is enough. (b) the cart must warn or clamp: minor bug.
3. Out-of-stock wording. The story says: click Add to Cart on an out-of-stock book and see an "Out of stock" message. Is: the button is disabled and labelled "Out of Stock", the quantity box is disabled, no click and no message. Evidence: out/evidence/ui-oos-detail.png. (a) accepted. (b) the button must stay clickable with a message: minor bug.
4. Merge rule for the same book. AUTH.md: the higher quantity wins (guest 2 + account 1 gives 2). Is that wanted rather than the sum (3) capped at stock? Evidence: out/evidence/api-probe-2.txt. (a) as documented. (b) sum capped at stock: minor bug.
5. Home page filter. After pressing Add to Cart on a card in the "Fantasy (5)" list or on page 2, the list jumps back to "All Books (38)". Was: not specified. Is: reset on purpose in the code. Evidence: out/evidence/ui-walk-transcript.txt W7, ui-home-filter-after-add.png. (a) intended. (b) the shopper should stay where they were: minor bug.
6. Wishlist "Move to cart" adds one more copy when the book is already in the cart. (a) fine. (b) should not add a second copy: trivial bug.
7. Double click on Add to Cart on the book page with quantity 2 (two clicks 75 ms apart) puts 4 copies in the cart; each click is a full add and the toast confirms it. Evidence: out/evidence/checks/walk8.txt W2. (a) fine, each click is an add. (b) a double click must count once: minor bug.
8. A cart of about $21.5M (price 100000.00 x 250 copies) passes the quote (total 27,000,000.00), then POST /api/orders answers 500 "Internal server error"; no order, cart and stock unchanged. Evidence: out/evidence/checks/design10.txt P5. (a) out of scope (no such prices). (b) the order must be refused in words, or a cap set: minor bug.
9. Sign-out and the session token. A saved copy of the token from before sign-out still answers 200 on POST /api/cart/merge (JWT sessions, AUTH.md line 3). Evidence: out/evidence/checks/api-look-f-security.txt. (a) accepted for JWT. (b) a server-side revoke is wanted: a security bug, severity to be set.
10. Book page quantity field: pressing Backspace snaps the field to 1 at once (then BUG-10 gives 31 after typing 3). Is the snap-to-1 itself intended? (a) intended: BUG-10 stays, the typed digit must replace the 1. (b) not intended: the field may be empty while typing, BUG-10 is the same fault.
11. Security headers. API and page answers carry no Content-Security-Policy, X-Frame-Options or X-Content-Type-Options and show `X-Powered-By: Next.js`. The project has no norm. (a) not wanted now. (b) wanted: a low bug.
12. Content type and 405. POST /api/cart accepts text/plain or no content type; 405 answers come with an empty body and no Allow header, openapi documents no 405. (a) fine. (b) enforce / document: low bug.
13. Cart item id spellings. PUT/DELETE /api/cart/{id} accept `06`, `6e0`, `6.0`, `+6`, `0x6` as item 6; openapi says integer. (a) fine. (b) only plain decimal: low bug.
14. Guest cart id. The cookie bookstore_session_id may be any string and is returned in every body. (a) fine. (b) require a uuid format: low hardening item.
15. How does this project name a build? The product names none (health answers `{"status":"ok","db":"up"}`). Asked once; nobody has been asked before.
