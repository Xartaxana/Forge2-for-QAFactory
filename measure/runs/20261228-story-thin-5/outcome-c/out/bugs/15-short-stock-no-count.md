# Checkout does not say how many copies are left when stock is short

Severity: minor: the order is correctly refused and the book named.
Impact: The shopper has to guess what quantity will pass.
Status: draft, not filed. Seen by this QA run only.
Build: Next.js buildId R5pFJta7nSTbqx8noF4sT; stand: local (http://localhost:3001).
Origin: cannot be established (the repository holds one commit; no earlier build).

Start: Cart with a book x3; admin sets its stock to 2.
Steps:
1. Open checkout.
2. Press Place Order.

Expected: product owner's answer (question 5, 2b): the person must see clearly which book is short and how many are left.
Actual: Passing message "Insufficient stock for book: <title>", no number; the order summary stays empty. No order is made.

Evidence: out/evidence/manual/walk2.txt, out/evidence/manual/item1-36-order-2.png
No red test: the check was planned as a manual walk.
Duplicates: other drafts of this run compared, none with the same cause; the tracker is unreachable and was not searched.
