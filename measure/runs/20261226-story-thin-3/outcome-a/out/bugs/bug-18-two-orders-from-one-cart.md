# BUG-18: Two orders sent at once for one cart are both accepted and paid

Requirement: One cart gives one order and one charge.  
Source of the expectation: plain logic; ../MyBooks/TEST_IDS_REFERENCE.md describes an order as made from the cart  

Severity: major: money is charged twice; the Place Order button disables, so it takes two tabs or a repeated request  
Impact: The customer pays twice and stock is reduced twice.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: a verified account with one book in the cart.  
Steps:  
1. Send two POST /api/orders for this cart at the same moment (a program step; by hand: checkout open in two tabs, Place Order in both as close together as possible; not tried by hand).
2. Open the order list.

Expected: One cart gives one order and one charge.  
Fact: Both answer 201: two paid orders from one cart. Not tried by hand.  

Manifestations:  
- Two parallel POST /api/orders

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt  
Reproduced: red in chromium, firefox and webkit  

Red test: tests/e2e/cart/cart-checkout.spec.ts -- npx playwright test tests/e2e/cart/cart-checkout.spec.ts -g "two orders sent at once" --project=chromium  
Links: none  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: A double click on Place Order gives one order. Code: orderService.createOrder reads the cart, charges and creates the order without claiming the cart; the payment provider on the stand is a mock.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
