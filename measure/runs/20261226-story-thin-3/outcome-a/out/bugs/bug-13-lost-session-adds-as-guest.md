# BUG-13: With an expired session or a deactivated account, Add to Cart reports success and puts the book in a hidden guest cart

Requirement: The application asks the customer to sign in and adds nothing.  
Source of the expectation: product owner: "If the session has expired when a product is added, the application must ask the user to sign in" (given to the question about a deactivated user)  

Severity: major: sessions do expire on open pages; the book is not in the account cart and can be deleted at the next sign-in  
Impact: The customer is told the book is in their cart when it is not, and can lose it.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: signed in, an account cart with one book; a book page or the home page open.  
Steps:  
1. Let the session end (remove the session cookie, or have an admin deactivate the account).
2. Without reloading press Add to Cart (or Move to cart).
3. Sign in again and open the cart.

Expected: The application asks the customer to sign in and adds nothing.  
Fact: "Book added to cart" / "Moved to cart"; no sign-in request; the book goes to a guest cart. After signing in again the account cart does not hold it (it already had another book).  

Manifestations:  
- Expired session: card, book page, wishlist
- Deactivated account: card, book page, wishlist

Evidence: out/evidence/walks/deactivated-and-expired-session.log, out/evidence/walks/deactivated-and-expired-session-expired.png, out/evidence/runs/session-rerun.txt, out/evidence/probes/probe3.txt  
Reproduced: 18 of 18 red in chromium, firefox and webkit; walked by hand  

Red test: tests/e2e/cart/cart-session.spec.ts -- npx playwright test tests/e2e/cart/cart-session.spec.ts -g "asks to sign in" --project=chromium  
Links: BUG-1 (why the book is then deleted)  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: The account cart itself is not changed through the dead session. Code: src/lib/session.ts getCartOwner falls back to a guest cart whenever no user is found, and no page checks for it.  
Person's answer: answered as quoted  

Status: draft; nothing was filed anywhere.  
