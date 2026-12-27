# BUG-6: Book page quantity field replaces what is typed and adds that other amount (0, -1, 1.5 accepted; typing 5 gives 15)

Requirement: Quantity 0, -1, 1.5 or "abc" is rejected with a clear message and nothing is added; what is added is what the customer typed.  
Source of the expectation: product owner: "Quantity 0, -1, 1.5 or "abc" on the book page must be rejected with a clear message, and nothing is added to the cart"  

Severity: major: ordinary editing of the number (erase and type) is enough, and up to many extra copies go to the cart with a success message  
Impact: The customer can pay for copies they did not ask for.  
Origin: cannot be established: the application history holds one commit and no build from before the change is available, so no control run was possible  
Build: zEKSs23ViSYWokX8phsp-, stand: local  

Start: any in-stock book page with stock 15 or more; empty cart.  
Steps:  
1. In Quantity erase the 1 (End, Backspace) and type 5.
2. Press Add to Cart.
3. Repeat from a fresh page with 0, -1, 1.5, abc, or an emptied field.

Expected: Quantity 0, -1, 1.5 or "abc" is rejected with a clear message and nothing is added; what is added is what the customer typed.  
Fact: The erased 1 comes back at once, so 5 becomes 15 and "15 copies added to cart" is shown. -1 typed adds 11; 1.5 typed adds 15; 0, abc, empty and pasted -1 or 1.5 add 1. Every case shows a success message.  

Manifestations:  
- Erase and type 5 gives 15 (test "erasing the 1 and typing 5 adds five copies")
- 0, -1, 1.5 typed
- 0, -1, 1.5 pasted
- abc typed (chromium does not let letters in: the 1 that stays is added)
- emptied field

Evidence: out/evidence/screens/shot-qty-zero.png, out/evidence/runs/chromium-full.txt, out/evidence/runs/firefox-webkit-full.txt, out/evidence/runs/rerun-all-assertions.txt, out/evidence/walks/quantity-field-keyed-and-pasted.log, out/evidence/walks/quantity-field-keyed-and-pasted-1-after.png  
Reproduced: red in chromium and firefox; walked by hand  

Red test: tests/e2e/cart/add-to-cart.spec.ts -- npx playwright test tests/e2e/cart/add-to-cart.spec.ts -g "on the book page is rejected|erasing the 1" --project=chromium  
Links: BUG-7 and BUG-8 (the cart page field, a different component)  
Duplicates: Searched this testing's own drafts by area and symptom: no other draft has this cause. The project tracker is not reachable, so it was not searched.  
Look around: Selecting all and typing 5 adds 5 (control). The next book page starts at 1 again. Code: BookDetailPage.tsx onChange sets Math.max(1, parseInt(value) || 1).  
Person's answer: none needed beyond the sources quoted  

Status: draft; nothing was filed anywhere.  
