# A deleted book disappears from the cart without telling the shopper

Severity: minor: needs an admin deletion while the book is in a cart.
Impact: The shopper can order without a book they meant to buy.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: A never-ordered book in the cart.
Steps:
1. Admin deletes the book.
2. Open the cart and checkout.

Expected: product owner's answer (question 5, 3b): the shopper must be told which book was removed.
Actual: The line is gone with no message.

Evidence: out/evidence/manual/walk2.txt, out/evidence/manual/item1-37-cart.png
No red test: the check was planned as a manual walk.
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
