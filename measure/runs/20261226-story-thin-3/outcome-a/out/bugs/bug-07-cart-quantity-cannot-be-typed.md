# BUG-7: Cart page saves the quantity after the first key: typing 12 saves 1, the number cannot be erased

Requirement: The number typed is the number saved, and the field lets the customer erase it and type another.  
Source of the expectation: product owner: "Поле должно позволять стереть число и набрать другое"  

Severity: major: typing a number is the normal way to change it; arrow keys are the only reliable way  
Impact: The customer orders another amount than typed.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: signed in; one line in the cart with 2 copies of a book with stock 100 or more.  
Steps:  
1. Open the cart.
2. Select the quantity and type 12 key by key.
3. Try 99; then try to erase the field with Backspace.

Expected: The number typed is the number saved, and the field lets the customer erase it and type another.  
Fact: After "1" the page reloads, the field loses focus and 1 is saved; typing 99 saves 9; Backspace leaves the old number.  

Manifestations:  
- Typing 12 saves 1
- Typing 99 saves 9
- The field cannot be erased

Evidence: out/evidence/screens/shot-cart-qty.png, out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/runs/rerun-all-assertions.txt, out/evidence/walks/cart-arithmetic.log  
Reproduced: red in chromium, firefox and webkit; walked by hand  

Red test: tests/e2e/cart/cart-page.spec.ts -- npx playwright test tests/e2e/cart/cart-page.spec.ts -g "key by key saves|erased field" --project=chromium  
Links: BUG-8  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Arrow up works. Line subtotals and total match price x quantity. Code: CartPage.tsx sends the update on every change and reloads the whole cart.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
