# BUG-9: A cart line grows past 999 copies through card, book page, Move to cart and API add, and can be ordered

Requirement: A line holds at most 999; a further copy, by any way in, is refused with a clear message and the line does not change.  
Source of the expectation: product owner: "не больше 999 на строку"  

Severity: minor: needs a book with more than 999 in stock and a line already at 999, so it is rarely reached  
Impact: The shop accepts an order above its own per-line limit.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: a book with stock 1500; signed in; 999 copies of it in the cart.  
Steps:  
1. Press Add to Cart on the card (or on the book page), or Move to cart on the wishlist.
2. Open the cart.

Expected: A line holds at most 999; a further copy, by any way in, is refused with a clear message and the line does not change.  
Fact: A success message is shown and the line is 1000, then 1001. An order with the line of 1000 is accepted (201). Setting 1000 on the cart line itself (PUT) is refused.  

Manifestations:  
- Catalogue card
- Book page
- Wishlist Move to cart (the book also leaves the wishlist)
- POST /api/cart with quantity 1
- Placing an order with the line of 1000

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/walks/999-per-line.log, out/evidence/walks/999-per-line-cart.png, out/evidence/probes/probe.txt, out/evidence/probes/probe3.txt, out/evidence/runs/wishlist-999.txt  
Reproduced: red in chromium, firefox and webkit; walked by hand  

Red test: tests/e2e/cart/wishlist-move.spec.ts -- npx playwright test tests/e2e/cart/wishlist-move.spec.ts -g "999" --project=chromium ; also tests/e2e/cart/add-to-cart.spec.ts -g "line at 999" and tests/api/cart/cart.spec.ts -g "at 999"  
Links: none  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: 998 + 1 is accepted (control); PUT 1000 is refused. Code: the schema limits one request to 999, addToCart compares the sum only with stock.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
