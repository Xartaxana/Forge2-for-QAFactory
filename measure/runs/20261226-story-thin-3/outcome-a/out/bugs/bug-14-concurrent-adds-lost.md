# BUG-14: Adds sent at the same time are answered with success but not all counted

Requirement: Every add answered with success is counted; one that is not counted is refused with an error.  
Source of the expectation: product owner: "Добавление, которое корзина не учла, должно получить явный отказ с ошибкой, а не ответ об успехе"  

Severity: minor: needs requests that overlap (two tabs, a script, clicks faster than a hand); at a 40 ms pace all five clicks were counted  
Impact: The customer has fewer copies than the confirmations said.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: signed in; 1 copy of a book in the cart.  
Steps:  
1. Send five adds of 1 copy at the same moment (a program step: parallel requests, or five clicks with no pause).
2. Open the cart.

Expected: Every add answered with success is counted; one that is not counted is refused with an error.  
Fact: Five success answers, the line holds 2 (API) instead of 6. Three parallel adds of 2 with room for one all answer success. The stock was never exceeded. Not reproduced by hand.  

Manifestations:  
- Five parallel adds on an existing line
- Three parallel adds of two with stock for one
- Five back-to-back card clicks (chromium)

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/runs/chromium-rerun.txt, out/evidence/runs/quick-click-repeat.txt, out/evidence/walks/repeated-add.log, out/evidence/walks/repeated-add-again.log  
Reproduced: API: red in chromium and webkit (firefox did not overlap the requests); clicks: red 3 of 3 in chromium, green in firefox and webkit  

Red test: tests/api/cart/cart.spec.ts -- npx playwright test tests/api/cart/cart.spec.ts -g "every 201 is counted" --project=chromium  
Links: none  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Adds one after another are summed (control). Code: addToCart reads the line and then writes read value + quantity, with no lock or atomic increment.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
