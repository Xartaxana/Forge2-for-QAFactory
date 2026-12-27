# BUG-19: Checkout refusal for too little stock does not say how many copies are left

Requirement: The customer clearly sees which book is short and how many are left.  
Source of the expectation: product owner: "человек должен ясно видеть, какой книги не хватает и сколько осталось"  

Severity: minor: every time stock falls below the cart quantity  
Impact: The customer cannot tell what quantity to set.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: a cart with 2 copies of a book; an admin then sets its stock to 1 (or 0).  
Steps:  
1. Open checkout, fill the form and press Place Order (or open checkout).

Expected: The customer clearly sees which book is short and how many are left.  
Fact: "Insufficient stock for book: <title>" with no number.  

Manifestations:  
- 1 copy left
- 0 copies left

Evidence: out/evidence/screens/shot-order-short.png, out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/walks/checkout-stock-shortage.log, out/evidence/walks/checkout-stock-shortage-reopened.png  
Reproduced: red in chromium, firefox and webkit; walked by hand  

Red test: tests/e2e/cart/cart-checkout.spec.ts -- npx playwright test tests/e2e/cart/cart-checkout.spec.ts -g "copies left no order" --project=chromium  
Links: BUG-20  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: No order is made (correct). Code: orderService quote builds the message without the stock.  
Person's answer: answered as quoted  

Status: draft; nothing was filed anywhere.  
