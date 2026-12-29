# BUG-08: Sign-in reports success when moving the guest cart fails, and the cart looks empty

Severity: minor: needs a server failure; items stay in the guest cart and are not deleted
Expected, source: README "Guest cart that follows you into your account at sign-in"; plain logic: a failure is told.
Impact: the shopper sees an empty cart with no explanation.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local, seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no second person or stand).
Origin: not established (one commit of history, no earlier build).

Start: guest with 1984 x1; POST /api/cart/merge made to answer 500 (program-injected).

Steps:
1. Sign in on /login.
2. Look at the cart badge and cart.

Expected: a message that the cart was not transferred, or a retry.
Fact: "Successfully logged in!", badge gone, account cart empty; the guest item reappears only after sign-out.
Breaks at: the failing merge.
Evidence: out/evidence/ui-walk-2.txt (## mergefail), merge-500-login.png
Also: reloading during a slow merge leaves the shopper signed in without the guest items and with no message (out/evidence/p1.txt).
Red test: no red test: what should be shown instead is not specified; the loss-of-items test is BUG-01.
Links and look around: Related to BUG-01, different cause.
Code place: LoginPage.tsx: merge response status not checked.
