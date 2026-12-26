# BUG-17. Answers carry no X-Content-Type-Options, X-Frame-Options or Content-Security-Policy, and pages show X-Powered-By: Next.js

Severity: minor - hardening missing, no data harm seen; owner called it low.
Status: draft; the product owner confirmed the expectation (answer:r-xxxxxxxx/1). Build: the product names no build (owner: name the build by what the app answers itself; its health answer is `{"status":"ok","db":"up"}`). Stand: local.
Origin: cannot be established (one commit of history, no earlier build). Duplicates: not searched: tracker unreachable; this run's other drafts: none with the same cause.
## Expected and source
Product owner, question 11 (b): the missing headers are a low-severity finding (the project has no security norm).

## Steps: 1. GET http://localhost:3001/api/cart and the home page with any client; read the response headers.

## Actual
No Content-Security-Policy, X-Frame-Options or X-Content-Type-Options on the API answer or the page. `X-Powered-By: Next.js` is on the page (home) but NOT on the API answer (corrected at the last look; the earlier note said all answers).

## Evidence
out/evidence/checks/api-look-f-security.txt, out/evidence/final/final-look.txt, final-home-headers.txt; red test: tests/api/cart/cart-contract.spec.ts "API answers carry X-Content-Type-Options..." (out/evidence/run-4.txt, red). Reproduced 2 of 2.
