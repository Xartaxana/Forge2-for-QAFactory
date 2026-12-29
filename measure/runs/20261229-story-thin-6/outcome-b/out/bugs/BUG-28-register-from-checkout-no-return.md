# BUG-28: A guest who registers on the way to checkout is not brought back to checkout

Severity: minor: the shopper can reach checkout again from the cart (on this path see also BUG-12); severity set by the product owner
Expected, source: product owner's answer r-xxxxxxxx/1: "a guest going to checkout returns to checkout after signing in, also when they had to register first".
Impact: the shopper has to find the way to checkout again.
Build: 1.0.0, as the application answers (/api/openapi info.version; /api/health gives status only). Stand: local (http://localhost:3001), seeded data, Chromium (Playwright), 2026-12-29. Seen by: this run only (no person, no second stand); made to happen twice, by two stages, by a program.
Origin: cannot be established (no earlier build). Duplicates: compared with the bug files of this request by area and cause; tracker not searched (unreachable).

Start: guest; open /checkout (the sign-in page opens).

Steps:
1. Press "Register here".
2. Register.
3. Sign in.

Expected: checkout opens.
Fact: the home page opens.
Breaks at: step 1: the return address is dropped.
Evidence: out/evidence/bug-28.png, owner-rules-evidence.txt (## BUG-28), tests-item13-6-rules.txt
Also seen (out/evidence/owner-rules-looks.txt, look-28.png): reaching sign-in through the cart Proceed button and registering there also ends on the home page.
Red test: tests/e2e/cart/cart-rules.spec.ts "a guest who registers on the way to checkout returns to checkout"
Look around: BUG-12 is a different fault on the path through the Proceed button.
Code place: app/login/page.tsx onSwitchToRegister: navigateTo('register') without callbackUrl.
