# BUG-15: Two first adds of a brand-new guest at once: both succeed, one book is lost

Requirement: Both successful adds are in one cart, or one is refused.  
Source of the expectation: product owner: "Добавление, которое корзина не учла, должно получить явный отказ с ошибкой"  

Severity: minor: the page reads the cart on load and so creates the guest cookie first; only requests made before that hit it  
Impact: One of two confirmed books is not in the cart.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: a browser with no cookies for the shop.  
Steps:  
1. Send two adds of two different books at the same moment before any other cart request (a program step).
2. Read the cart.

Expected: Both successful adds are in one cart, or one is refused.  
Fact: Both answer 201; the cart holds one book. Not tried by hand: the page creates the guest cookie on load, so a person cannot send both adds before it.  

Manifestations:  
- Two parallel POST /api/cart without a guest cookie

Evidence: out/evidence/runs/chromium-full.txt, out/evidence/runs/rerun-all-assertions.txt  
Reproduced: red in chromium and firefox after the test waited for the page to settle  

Red test: tests/api/cart/cart.spec.ts -- npx playwright test tests/api/cart/cart.spec.ts -g "two first adds" --project=chromium  
Links: BUG-14 (also concurrency, different code)  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Code: src/lib/session.ts getOrCreateSessionId makes a new id per request when no cookie is there. Two earlier green runs of this test were false: the page set the cookie again after it was cleared.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
