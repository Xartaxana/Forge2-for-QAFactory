# Book page: the 'Only N in stock' refusal disappears after 0.5 s, too short to read

Status: draft for the person (nothing filed)
Severity: low: the shopper sees the add was refused but cannot read why at the stock limit; no data is lost and the cart page shows what is in the cart
Impact: A shopper who asks for more than the stock (or clicks Add twice on the last copy) gets a message that is gone before it can be read, and any other toast on screen is dismissed with it.
Requirement and source: product owner's answer 6 (out/questions.md) ("rejected with a clear message") and product owner's answer 5 (out/questions.md) (failed add is shown to the shopper as a failure). No source gives a minimum time: a message on screen for 0.50 s is not a clear message to a person; the success toast stays 3 s and the 999 refusal 4 s.
Build and stand: Next.js buildId alnxZD0cg8VnGQiJxBjwf (home page payload; the product names no version), stand local http://localhost:3001
Origin: Cannot be established whether it is older than the story: both repositories hold one commit, so there is no older build to run.
Start: stand after `bash ../reset-stand.sh`, seeded data (38 books, '1984' id 3 stock 15), guest or the seeded regular user as the steps say.

Steps: 1. Open the book page of 1984 (stock 15). 2. Type 16 in the quantity (or open the Last Copy page in two tabs and press Add in both). 3. Press Add to Cart and watch the message.

Expected: as the requirement says above.
Fact: The refusal toast 'Only 15 in stock' (or 'Only 1 in stock and 1 already in your cart') is on screen 0.50 s, measured by a toast recorder; success toast 3.01 s, 999 refusal 4.01 s.
Repro: Hand walks (out/evidence/manual/chk4-walk.txt cell 16: 'Only 15 in stock [error, 0.50s]'; out/evidence/manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt CHK-31 tab 2: 0.50 s). Code place (read after): BookDetailPage.tsx:61 if (data?.code === 'INSUFFICIENT_STOCK') window.setTimeout(() => toast.dismiss(), 500). Repeated in two walks, 3 of 3.
Evidence: out/evidence/manual/chk4-walk.txt, out/evidence/manual/chk5-18-31-39-45-27-29-48-43-53-walk.txt
Red test: none: no source gives a minimum time on screen, so a threshold in a test would be invented by the tester
Manifestations: quantity above stock on the book page: toast 0.50 s; second add on the last copy: toast 0.50 s; dismiss() also removes toasts of other actions
Looked around: Neighbours: the only toast.dismiss() in src/components is BookDetailPage.tsx:61 (grep), so card and wishlist refusals are not cut by code (their duration was not measured). Tab 2 badge stays 'none' after a refused add while tab 1 put the copy in the cart: not judged a defect (no source asks tabs to sync), listed as seen.
Seen by: this run only (the same stand twice is not a second reading).
