# BUG-12: Book page: the "not enough stock" message disappears after half a second

Requirement: A refusal message stays long enough to be read (at least a second).  
Source of the expectation: product owner: "Сообщение об отказе человек должен успеть прочитать; меньше секунды — это не сообщение"  

Severity: major: every above-stock attempt on the book page; the shopper is likely to miss the refusal  
Impact: The shopper believes the copies were added when they were not.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: a book with 4 copies in stock; empty cart.  
Steps:  
1. On the book page set Quantity to 5.
2. Press Add to Cart and watch for the message.

Expected: A refusal message stays long enough to be read (at least a second).  
Fact: "Only 4 in stock" is on screen for about 0.5 s and is gone.  

Manifestations:  
- Quantity above stock
- Add when the whole stock is already in the cart

Evidence: out/evidence/screens/shot-refusal-visible.png, out/evidence/screens/shot-refusal-gone.png, out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/walks/failure-feedback.log, out/evidence/walks/failure-feedback-refusal-later.png, out/evidence/walks/low-stock.log  
Reproduced: red in chromium and firefox; timed by hand at 556 ms  

Red test: tests/e2e/cart/add-to-cart.spec.ts -- npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "read for at least a second" --project=chromium  
Links: none  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Card and wishlist refusals and server errors stay about 3.4 s (control). Code: BookDetailPage.tsx dismisses all toasts 500 ms after INSUFFICIENT_STOCK.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
