# Sign-in: guest cart books are lost when the account cart already holds other books

Status: draft for the person (nothing filed)
Severity: major: a returning shopper with a saved cart loses every book chosen as a guest, silently, on a common path (sign-in with a non-empty account cart)
Impact: A returning shopper who picks books as a guest and then signs in finds only the old account cart; the books just chosen are gone and nothing says so.
Requirement and source (answer quoted in translation from Russian): product owner's answer 3 (out/questions.md): both books stay when the account cart holds other books (the guest cart moves into the account; for the same book the larger quantity is taken); "If a guest's book disappears at sign-in, that is a bug." Also README "Guest cart that follows you into your account at sign-in" and AUTH.md (merge: higher quantity wins, capped at stock).
Build and stand: Next.js buildId alnxZD0cg8VnGQiJxBjwf (home page payload; the product names no version), stand local http://localhost:3001
Origin: Cannot be established whether it is older than the story: both repositories hold one commit, so there is no older build to run.
Start: stand after `bash ../reset-stand.sh`, seeded data (38 books, '1984' id 3 stock 15), guest or the seeded regular user as the steps say.

Steps: 1. As a user, add Sapiens x2 to the account cart, sign out. 2. As a guest add The Great Gatsby x3 and The Hobbit x1. 3. Sign in on the login page. 4. Open /cart.

Expected: as the requirement says above.
Fact: The cart holds only Sapiens x2; Gatsby and Hobbit are gone. POST /api/cart/merge reports the merged count of the guest lines although they were deleted.
Repro: By test (out/evidence/run-g2-e2e-1.txt, out/evidence/run-g2-e2e-2.txt: CHK-34 (c) received [[25,2]]); by API and UI in the first look (the first look). Controls in the same test file, green: account cart empty (a), same book in both (b), quantity capped at stock (d), stock-0 book dropped (e). Code place (read after): CartService.mergeGuestCart, branch `else if (wanted > 0 && !accountHasCart)` else deletes the guest line.
Evidence: out/evidence/run-g2-e2e-1.txt, out/evidence/run-g2-e2e-2.txt
Red test: CHK-34 (c) in tests/e2e/cart/account-cart.spec.ts (out/evidence/run-g2-e2e-1.txt, out/evidence/run-g2-e2e-2.txt). Command: npx playwright test tests/e2e/cart/account-cart.spec.ts --project chromium --retries 0 --grep "CHK-34 .c."
Manifestations: guest books of a different title vanish when the account cart is not empty (UI sign-in); same by POST /api/cart/merge; merge answer counts lines it deleted
Looked around: Neighbours: same book in both carts (higher wins) green; empty account green; stock-capped and stock-0 branches green; API merge without cookie green (CHK-38). Worse consequence looked for: the lost lines are not recoverable after reload.
Seen by: this run only (the same stand twice is not a second reading).
