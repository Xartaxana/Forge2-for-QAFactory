# BUG-4: When moving the guest cart fails at sign-in, the customer sees success and an empty cart

Requirement: A failed step is told to the customer, and no success is shown for it.  
Source of the expectation: product owner on a failed or refused add ("Сообщение об отказе человек должен успеть прочитать") applied to the sign-in move; plain logic  

Severity: minor: needs a server error on one request; the books are kept and appear after signing out and in again  
Impact: The customer believes the books are lost and may not add them again.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: an account with an empty cart; one book in the guest cart.  
Steps:  
1. Make the cart merge request (POST /api/cart/merge) answer 500 (a failure caused by the tester: intercepted in the browser).
2. Sign in.
3. Open the cart.

Expected: A failed step is told to the customer, and no success is shown for it.  
Fact: "Successfully logged in!", the cart is empty, no error message. After signing out and in again the book appears.  

Manifestations:  
- Merge request answers 500 at sign-in

Evidence: out/evidence/screens/shot-merge-500.png, out/evidence/walks/merge-request-fails.log, out/evidence/walks/merge-request-fails-cart.png  
Reproduced: seen twice (product look and hand walk)  

Red test: none: no automated test was written; this was walked by hand with an intercepted request  
Links: BUG-3  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Code: LoginPage.tsx only catches a network exception of the merge request and never checks its status.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
