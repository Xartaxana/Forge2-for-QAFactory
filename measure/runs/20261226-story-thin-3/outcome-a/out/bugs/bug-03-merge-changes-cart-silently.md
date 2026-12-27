# BUG-3: Sign-in cuts or removes guest cart quantities without telling the customer

Requirement: When sign-in changes the cart, the customer is told.  
Source of the expectation: product owner: "покупатель должен узнать, что корзина изменена: молчаливое изменение — баг низкой серьёзности"  

Severity: minor: the product owner set it low; it happens only when stock fell below the guest quantity before sign-in  
Impact: The customer can order fewer copies than they chose without noticing.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: an account with an empty cart; as a guest 3 copies of a book in the cart; an admin then sets its stock to 1.  
Steps:  
1. Sign in from the header.
2. Read the messages and open the cart.

Expected: When sign-in changes the cart, the customer is told.  
Fact: The cart holds 1 copy (the cut is right) but the only message is "Successfully logged in!".  

Manifestations:  
- Quantity cut to the stock
- Book with stock 0 removed from the guest cart

Evidence: out/evidence/screens/shot-merge-capped.png, out/evidence/walks/cart-changed-by-sign-in.log, out/evidence/walks/cart-changed-by-sign-in-cart.png  
Reproduced: seen twice (product look and hand walk)  

Red test: none: no automated test was written; this was walked by hand  
Links: BUG-4 (the same ignored merge answer, on failure)  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: The merge request answers only the number of items processed, and the sign-in page does not read it (src/app/api/cart/merge/route.ts, src/components/pages/LoginPage.tsx).  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
