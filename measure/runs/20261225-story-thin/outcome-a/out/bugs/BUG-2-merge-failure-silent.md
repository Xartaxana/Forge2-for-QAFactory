# BUG-2: When merging the guest cart fails at sign-in, the page says "Successfully logged in!" and does not tell the person the cart was not carried over

Requirement: product owner, Q4: "If merging the guest cart at sign-in fails, the user must be told so in words."
Severity: medium - the guest items stay under the old guest cookie and come back after sign-out, so nothing is destroyed; but the shopper sees an empty cart with no explanation and re-adds the books. The merge call fails only when the request fails (network blip, server error), so it is occasional; not a main-function loss.
Impact: a shopper who signs in with a guest cart sees it vanish without a word and may leave or re-buy.
Origin: cannot be established (no earlier build).
Build: unknown (stand runs merged code), stand: local.
Cause (read): `MyBooks/src/components/pages/LoginPage.tsx` lines 34-38: `await fetch('/api/cart/merge', {method:'POST'})` - the status is never checked, the catch only does console.error; then `showToast('Successfully logged in!')`.

Start: reset stand; browser as guest with 1 book in the cart.
Steps:
1. Open /books/1, press Add to Cart (badge 1).
2. Make POST /api/cart/merge answer 500 (a failure I caused with a Playwright route before signing in - only a program can do this).
3. Open /login, sign in as user@bookstore.com (empty account cart).
Expected: a message in words that the guest cart could not be carried over.
Actual: toast "Successfully logged in!"; no badge; no other message.
Evidence: out/evidence/ui-merge-fails-login.png. Control: same flow without the broken answer carries the item (S1). Reproduced 1 of 1 (checker 1 did not repeat it).
Red test: no red test: it needs a forced server answer, not added.
Links: none. Duplicates: this request's bugs, none. Look around: BUG-13 is the same kind of unchecked response on the cart page (different place and cause).
