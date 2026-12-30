# Book page: the quantity field rewrites what is typed, so 0, empty and abc add one copy and -2 adds 12

Status: draft for the person (nothing filed)
Severity: medium: a wrong number of copies reaches the cart on an everyday action (typing in the field) and the success message hides it; the shopper can still fix it on the cart page or at checkout, so no money is taken unseen
Impact: A shopper who types 0, clears the field, mistypes letters, -2 or 1.5 gets a wrong number of copies (1, 1, 1, 12 or 15) in the cart with a green success message instead of a refusal; if unnoticed they order the wrong quantity.
Requirement and source: product owner's answer 6 (out/questions.md): "Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart." (limit: 1 to the stock, at most 999 per line.)
Build and stand: Next.js buildId alnxZD0cg8VnGQiJxBjwf (home page payload; the product names no version), stand local http://localhost:3001
Origin: Cannot be established whether it is older than the story: both repositories hold one commit, so there is no older build to run.
Start: stand after `bash ../reset-stand.sh`, seeded data (38 books, '1984' id 3 stock 15), guest or the seeded regular user as the steps say.

Steps: 1. Open any in-stock book page (e.g. /books/3 '1984') as a guest. 2. Click into the quantity field and type 0 (or clear it, or type abc). 3. Press Add to Cart. 4. Repeat on a fresh page typing -2, then 1.5 key by key.

Expected: as the requirement says above.
Fact: 0, empty and abc are replaced by 1 and one copy is added with the toast 'Book added to cart'. Typing -2 gives 12 (the '-' is dropped) and 12 copies are added; 1.5 gives 15 and 15 are added. The field cannot be emptied (Backspace on '1' leaves '1').
Repro: Repeated by hand (out/evidence/manual/chk4-walk.txt, cells 0, empty, -2, 1.5, abc) and by test (out/evidence/run-e2e-detail-1.txt, out/evidence/run-g1-full-1.txt: rows 0, -1, 1.5 red). Control: the API POST /api/cart refuses 0, -1, 1.5, '2' and null (CHK-21 green in out/evidence/run-api-1.txt; out/evidence/run-g1-full-1.txt), and quantity 3 typed on the same page adds 3 (CHK-3 green): the API rule exists, the page field rewrites the value before sending. Code place (read after the runs): src/components/pages/BookDetailPage.tsx:166 onChange={(e) => setQuantity(Math.max(1, parseInt(e.target.value) || 1))}.
Evidence: out/evidence/run-e2e-detail-1.txt, out/evidence/run-g1-full-1.txt, out/evidence/manual/chk4-walk.txt
Red test: CHK-4 rows 'quantity 0', 'quantity -1', 'quantity 1.5' in tests/e2e/cart/add-from-detail.spec.ts (out/evidence/run-e2e-detail-1.txt, out/evidence/run-g1-full-1.txt). Command: npx playwright test tests/e2e/cart/add-from-detail.spec.ts --project chromium --retries 0 --grep "CHK-4"
Manifestations: quantity 0 typed: 1 copy added, success toast; empty field: 1 copy added; abc: 1 copy added; -2 typed key by key: 12 copies added; 1.5 typed key by key: 15 copies added; field cannot be emptied
Looked around: Neighbours: cart-page quantity field has its own handler (parseInt, ignores <1) and is a different cause (BUG-3); card Add sends a fixed 1; API refuses all of these values; wishlist Move sends 1. Same sanitiser nowhere else (grep parseInt / Math.max(1 in src/components).
Seen by: this run only (the same stand twice is not a second reading).
