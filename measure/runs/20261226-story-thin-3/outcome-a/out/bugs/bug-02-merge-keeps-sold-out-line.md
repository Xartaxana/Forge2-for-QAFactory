# BUG-2: A book with no stock stays in the account cart after sign-in

Requirement: After sign-in a book that is not in stock is not in the cart.  
Source of the expectation: product owner: "книги, которой нет в наличии, после входа в корзине быть не должно"  

Severity: minor: needs a book to sell out while it sits in the account cart and the customer to sign in; checkout then refuses the order, so no wrong sale  
Impact: The customer keeps a line that blocks checkout until they find and remove it.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: an account cart with 1 copy of a book; an admin then sets that book's stock to 0.  
Steps:  
1. Sign in (with the same book also in the guest cart, or with a guest cart that does not have it).
2. Open the cart.

Expected: After sign-in a book that is not in stock is not in the cart.  
Fact: The sold-out book is still in the cart with its old quantity.  

Manifestations:  
- Same book in the guest and account carts, stock 0 (test "merge: stock is now 0")
- Only the account cart holds it, stock 0 (test "merge: only the account holds it and stock is now 0")

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/chromium-rerun.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/walks/cart-changed-by-sign-in.log, out/evidence/walks/cart-changed-by-sign-in-cart.png  
Reproduced: red in chromium in two runs and in firefox; walked by hand once  

Red test: tests/e2e/cart/cart-merge.spec.ts -- npx playwright test tests/e2e/cart/cart-merge.spec.ts -g "stock is now 0" --project=chromium  
Links: BUG-1, BUG-3  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: A book only in the guest cart with stock 0 is dropped correctly. Code: mergeGuestCart updates the account line only when the merged quantity is above 0 and never looks at account lines the guest cart lacks.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
