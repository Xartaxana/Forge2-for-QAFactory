# BUG-17: Move to cart with a lost connection does nothing and says nothing

Requirement: A failed add shows a message.  
Source of the expectation: product owner: "Сообщение об отказе человек должен успеть прочитать"  

Severity: minor: needs the connection to drop at the click; nothing is lost and the book stays saved  
Impact: The shopper does not know whether the book was moved.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: signed in; one book on the wishlist.  
Steps:  
1. Cut the connection for POST /api/cart (intercepted by the tester).
2. Press Move to cart.

Expected: A failed add shows a message.  
Fact: No message at all; an uncaught "Failed to fetch" page error. The book stays saved.  

Manifestations:  
- Move to cart with lost network
- Remove on the same page with lost network is silent too (not an add to the cart)

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/runs/rerun-all-assertions.txt, out/evidence/probes/probe.txt  
Reproduced: red in chromium, firefox and webkit  

Red test: tests/e2e/cart/wishlist-move.spec.ts -- npx playwright test tests/e2e/cart/wishlist-move.spec.ts -g "move fails .lost network" --project=chromium  
Links: BUG-16  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: A 500 answer is told correctly (control). Card and book page tell a lost network. Code: moveToCart and remove have no try/catch.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
