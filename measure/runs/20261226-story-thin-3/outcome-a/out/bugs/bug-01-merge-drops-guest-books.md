# BUG-1: Books added as a guest disappear at sign-in when the account cart already holds another book

Requirement: Every book the guest added is in the account cart after sign-in.  
Source of the expectation: ../MyBooks/README.md: "Guest cart that follows you into your account at sign-in"  

Severity: critical: everyday road (a returning customer adds books before signing in) and the loss happens every time the account cart is not empty; nothing tells the customer  
Impact: The customer loses the books they chose; an order placed afterwards misses them.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: an account whose cart holds one book (Book A); signed out, guest cart empty.  
Steps:  
1. As a guest, add Book B (2 copies) and Book C to the cart.
2. Sign in from the header.
3. Open the cart.

Expected: Every book the guest added is in the account cart after sign-in.  
Fact: Only Book A is in the cart; B and C are gone. The only message is "Successfully logged in!". With an empty account cart the guest books do arrive (control).  

Manifestations:  
- Sign-in from the header, account holds another book (test "sign-in from the navbar, account cart holding another book")
- Sign-in after a password reset (test "sign-in after a password reset keeps the guest books")
- Sign out, add as guest, sign in again (test "after sign-out the account cart is hidden, and a guest book joins it at the next sign-in")
- Guest has the same book as the account plus a new one: the shared book is merged, the new one is lost (test "merge: a book only the guest has joins an account cart")
- Session expired, book added without knowing it, sign in again: the book is gone (analysis probe, see the session bug)

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/runs/merge-rerun.txt, out/evidence/walks/merge-as-the-shopper-sees-it.log, out/evidence/walks/merge-as-the-shopper-sees-it-cart.png, out/evidence/probes/probe3.txt  
Reproduced: red in chromium and firefox in the full run and in a rerun; walked by hand once; guest cases cannot run on webkit on this plain-http stand  

Red test: tests/e2e/cart/cart-merge.spec.ts -- npx playwright test tests/e2e/cart/cart-merge.spec.ts -g "holding another book" --project=chromium  
Links: BUG-13 (an add with an expired session ends in a guest cart, which this defect then deletes); BUG-2 (same function, different condition)  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Account cart empty: books arrive. Same book in both: the higher quantity wins, capped at stock (correct). Code: src/lib/services/cartService.ts mergeGuestCart moves a guest-only line only when `!accountHasCart`, otherwise deletes it.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
