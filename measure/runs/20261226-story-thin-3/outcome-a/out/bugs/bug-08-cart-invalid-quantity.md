# BUG-8: Cart page does not reject 0, -1 or 1.5 with a message: 0 and -1 are ignored silently, 1.5 becomes 1

Requirement: A quantity of 0, a negative or a fraction is rejected with a clear message and the line does not change.  
Source of the expectation: product owner: "Количество вне этого (0, отрицательное, дробное) отклоняется с понятным сообщением, и строка не меняется"  

Severity: minor: needs an invalid entry; 1.5 changes the saved line without asking  
Impact: The customer does not know why nothing changed, or finds the line changed to 1.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: signed in; one line in the cart with 2 copies.  
Steps:  
1. Open the cart.
2. Select the quantity and enter 0, then leave the field. Reload.
3. The same with -1, then 1.5.

Expected: A quantity of 0, a negative or a fraction is rejected with a clear message and the line does not change.  
Fact: 0 and -1: no message about the value, nothing happens. 1.5: the line is saved as 1 copy. (101 above stock is refused in words.)  

Manifestations:  
- 0
- -1
- 1.5

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/walks/invalid-quantity-on-the-cart-page.log, out/evidence/walks/invalid-quantity-on-the-cart-page-v1.5.png  
Reproduced: red for 0, -1 and 1.5 in chromium, firefox and webkit; walked by hand  

Red test: tests/e2e/cart/cart-page.spec.ts -- npx playwright test tests/e2e/cart/cart-page.spec.ts -g "on the cart page is rejected" --project=chromium  
Links: BUG-7  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: PUT /api/cart/{id} itself refuses 0, -1, 1.5 and 1000 with a message, so only the page is at fault: CartPage.tsx returns silently when quantity < 1 and parseInt cuts the fraction.  
Person's answer: asked about 0 and answered as quoted  

Status: draft; nothing was filed anywhere.  
