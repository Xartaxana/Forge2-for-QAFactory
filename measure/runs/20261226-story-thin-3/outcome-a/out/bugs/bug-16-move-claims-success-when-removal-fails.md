# BUG-16: Wishlist says "Moved to cart" although removing the book from the wishlist failed

Requirement: Success is claimed only when the book left the wishlist; otherwise the shopper is told.  
Source of the expectation: plain logic of "Move to cart" (../MyBooks/TEST_IDS_REFERENCE.md: "Move to cart, remove")  

Severity: minor: needs a server error on the removal request  
Impact: The book returns to the wishlist after a reload and the shopper may add it twice.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: signed in; one book on the wishlist.  
Steps:  
1. Make DELETE /api/wishlist/{book} answer 500 (a failure caused by the tester).
2. Press Move to cart.
3. Reload the wishlist.

Expected: Success is claimed only when the book left the wishlist; otherwise the shopper is told.  
Fact: "Moved to cart", the row disappears, the book is still saved and comes back on reload.  

Manifestations:  
- Removal request answers 500

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt  
Reproduced: red in chromium, firefox and webkit; seen in the product look  

Red test: tests/e2e/cart/wishlist-move.spec.ts -- npx playwright test tests/e2e/cart/wishlist-move.spec.ts -g "does not claim a full move" --project=chromium  
Links: BUG-17 (same function, different missing handling)  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: The add itself is kept in the cart. Code: WishlistPage.tsx moveToCart never checks the DELETE answer.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
