# BUG-7: When the cart merge fails at sign-in the person is signed in with an empty cart and told nothing
Severity: major - a guest loses the cart they built, without a word; it needs a failing merge (outage, not everyday), so it stays one step below grave.
Impact: a shopper who built a cart as a guest signs in, sees an empty cart, and does not know why.
Build: the product names no build; local stand. Origin: cannot be established.
Expectation (product owner, answer:r-xxxxxxxx/1, reply 1): "If merging the guest cart at sign-in fails, the user must be told so in words."
Start: guest with 1 item in the cart; the stand's POST /api/cart/merge made to answer 500 (the failure is made by a program: browser route stub, set before pressing Sign in).
Steps: 1. As guest add a book. 2. Open Login, enter the user account, press Sign in. 3. Open the cart.
Actual: sign-in succeeds, the cart is empty, no message appears. Code: LoginPage.tsx calls fetch('/api/cart/merge') in try/catch and only console.errors a thrown error; a 500 answer is not even checked.
Reproduced by the earlier checker by hand with the stub (evidence/checkers/merge-fail-cart.png, deep-look-observations.txt).
Red test: none (needs a stubbed 500 in a browser; not written). Evidence: out/evidence/checkers/merge-fail-cart.png.
Duplicates: related to BUG-1 (a different cause: BUG-1 loses items on a successful merge). Not searched in a tracker.
