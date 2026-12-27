# BUG-5: Guest who signs in from "Proceed to Checkout" stays on the sign-in form and cannot reach checkout until a reload

Requirement: After signing in the buyer lands on checkout (the address they were sent to is /login?callbackUrl=/checkout).  
Source of the expectation: plain logic  

Severity: major: every guest who checks out from the cart takes this road; the way to checkout stays blocked until the page is reloaded, which nothing suggests  
Impact: A buyer who is ready to pay cannot get to checkout.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: signed out; one book in the guest cart; an existing account.  
Steps:  
1. Open the cart and press Proceed to Checkout.
2. Sign in on the page that opens.
3. Then open Cart again and press Proceed to Checkout.

Expected: After signing in the buyer lands on checkout (the address they were sent to is /login?callbackUrl=/checkout).  
Fact: After step 2 "Successfully logged in!" is shown but the sign-in form stays; no request for /checkout is sent. At step 3 the buyer is sent back to the sign-in form again. A full load of /checkout works.  

Manifestations:  
- Sign-in right after the redirect
- Second Proceed to Checkout without a reload

Evidence: out/evidence/screens/shot-checkout-stuck.png, out/evidence/walks/checkout-sign-in.log, out/evidence/walks/checkout-sign-in-10s.png, out/evidence/probes/probe.txt, out/evidence/probes/probe2.txt, out/evidence/probes/checkout-stuck.png  
Reproduced: red in chromium and firefox; seen by hand 3 of 3 in the product look, again in a walk and in the analysis probe  

Red test: tests/e2e/cart/cart-merge.spec.ts -- npx playwright test tests/e2e/cart/cart-merge.spec.ts -g "lands the buyer on checkout" --project=chromium  
Links: none  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Control: opening /login?callbackUrl=/checkout directly and signing in lands on checkout. So the difference is the in-app redirect from the cart: most likely the router reuses the guest redirect it already has for /checkout (src/app/login/page.tsx router.push); the mechanism inside the router was not verified.  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
