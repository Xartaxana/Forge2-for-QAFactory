# Cart page: typing a quantity of two digits ends at 1 because the page reloads after every key

Status: draft for the person (nothing filed)
Severity: medium: a shopper cannot type 12 or 25 (everyday action on the cart page); the arrows and a single-digit value still work, so the order is not wrongly placed
Impact: A shopper who wants more than 9 copies and types the number in the cart line gets 1 (typing 12 gives 1) and must click the spin arrow many times.
Requirement and source: the cart rule (cart page: "changing quantity ... keep the stock rule") and plain logic: a number field keeps what is typed in it. No written source gives the typing behaviour; the person has not been asked because no reading makes losing the typed digits intended.
Build and stand: Next.js buildId alnxZD0cg8VnGQiJxBjwf (home page payload; the product names no version), stand local http://localhost:3001
Origin: Cannot be established whether it is older than the story: both repositories hold one commit, so there is no older build to run.
Start: stand after `bash ../reset-stand.sh`, seeded data (38 books, '1984' id 3 stock 15), guest or the seeded regular user as the steps say.

Steps: 1. As a guest add a book (1 copy) and open /cart. 2. Click the quantity field of the line, select its value and type 1, then 2 (to make 12). 3. Read the field and the cart.

Expected: as the requirement says above.
Fact: After each keystroke the field is replaced and loses focus; the second digit goes nowhere: value 1, cart line quantity 1. A value typed as a single key (2) is kept (line becomes 2); pasting 5 works.
Repro: By hand (out/evidence/manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt CHK-48: focused=false at +30..+900 ms after each key; 'typed 2 (of 12): value 1') and by test (out/evidence/run-chk48-2.txt: expected 12, received 1). Control: filling 5 in one step is kept (no second key to lose). Code place (read after): CartPage.tsx onChange sends PUT per keystroke and loadCart() calls setLoading(true), which swaps the whole page for a skeleton and re-creates the input.
Evidence: out/evidence/run-chk48-2.txt, out/evidence/manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt
Red test: CHK-48 in tests/e2e/cart/guest-cart.spec.ts (out/evidence/run-chk48-2.txt). Command: npx playwright test tests/e2e/cart/guest-cart.spec.ts --project chromium --retries 0 --grep "CHK-48"
Manifestations: typing 12 into a line of 3 ends at 1; focus lost after every key; erasing the value leaves 1
Looked around: Neighbours: the API PUT /api/cart/{id} rules are green (CHK-47); the detail-page field is a different cause (BUG-1). Over-stock typing (16 of 15) is refused with 'Only 15 in stock' (works).
Seen by: this run only (the same stand twice is not a second reading).
