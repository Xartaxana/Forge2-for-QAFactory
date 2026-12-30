# Sign-in: 'Successfully logged in!' is shown and the guest cart is lost when the cart merge call fails

Status: draft for the person (nothing filed)
Severity: low: needs the merge call to fail (a server fault, rare); then the shopper loses the books chosen as a guest, a small harm
Impact: When the merge call fails the shopper is told sign-in succeeded, the guest cart is empty after it and no message says the books were not carried over.
Requirement and source: the cart rule (derived norm confirmed by product owner's answer 5 (out/questions.md): a failed call is not shown as success / no silent loss) and README "Guest cart that follows you into your account at sign-in". Plain logic: items held before sign-in must not disappear without a word.
Build and stand: Next.js buildId alnxZD0cg8VnGQiJxBjwf (home page payload; the product names no version), stand local http://localhost:3001
Origin: Cannot be established whether it is older than the story: both repositories hold one commit, so there is no older build to run.
Start: stand after `bash ../reset-stand.sh`, seeded data (38 books, '1984' id 3 stock 15), guest or the seeded regular user as the steps say.

Steps: 1. As a guest add The Great Gatsby x2. 2. Make POST /api/cart/merge answer 500 (a stubbed route, set before sign-in; a real server fault gives the same). 3. Sign in on the login page. 4. Read the toasts and open /cart.

Expected: as the requirement says above.
Fact: Toast 'Successfully logged in!' only; cart after sign-in is empty, badge none; a reload does not bring the lines back.
Repro: Hand walk (out/evidence/manual-g2/chk36-walk.txt) and test CHK-36 (out/evidence/run-reds-chk36-50-1.txt, red: cart [] and toasts [Successfully logged in!]). Control: the same sign-in without the stub keeps the cart (hand walk plain; CHK-34 (a) green). Code place (read after): LoginPage.tsx line 36 awaits fetch('/api/cart/merge') in try/catch, fetch does not throw on 500 and the success toast follows regardless. Not repeatable without a failing merge: the fault is injected.
Evidence: out/evidence/manual-g2/chk36-walk.txt, out/evidence/run-reds-chk36-50-1.txt
Red test: CHK-36 in tests/e2e/cart/account-cart.spec.ts (out/evidence/run-reds-chk36-50-1.txt); the 500 is stubbed in the browser. Command: npx playwright test tests/e2e/cart/account-cart.spec.ts --project chromium --retries 0 --grep "CHK-36"
Manifestations: merge 500: success toast, empty cart; no error or warning toast; reload does not restore
Looked around: Neighbours: wishlist Move to cart with POST /api/cart 500 shows an error and keeps the book (works, out/evidence/manual-g2/chk33-56-walk.txt); card and detail add failures show the error toast. Only the login page ignores the answer.
Seen by: this run only (the same stand twice is not a second reading).
