# BUG-20: Checkout with too little stock shows an Order Summary that loads for ever

Requirement: When the total cannot be calculated the page says why instead of loading for ever.  
Source of the expectation: plain logic  

Severity: minor: only on a cart that exceeds stock; the refusal toast appears first  
Impact: After the toast fades the customer sees a page that seems to be loading and gives no reason.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: a cart with 2 copies of a book; an admin then sets its stock to 1.  
Steps:  
1. Open checkout.
2. Wait until the message fades.

Expected: When the total cannot be calculated the page says why instead of loading for ever.  
Fact: The Order Summary stays a grey skeleton.  

Manifestations:  
- Open or reopen checkout with a short line

Evidence: out/evidence/screens/shot-order-short.png, out/evidence/walks/checkout-stock-shortage.log, out/evidence/walks/checkout-stock-shortage-reopened.png  
Reproduced: seen twice (product look and hand walk)  

Red test: none: no automated test was written; this was walked by hand  
Links: BUG-19  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Code: CheckoutPage.tsx shows a toast on a refused quote and leaves the quote empty, which renders the skeleton.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
