# BUG-17: Responses lack the usual security headers, advertise X-Powered-By, and cart writes accept a foreign Origin

Requirement: product owner, Q11: "Заголовки и чужой Origin — отдельные замечания низкой серьёзности; нормы безопасности в проекте нет." (an observation of low severity by the owner; no written norm).
Severity: low - owner's word; no harm shown, the cart relies on SameSite=lax only.
Impact: weaker browser-side protection (framing, content sniffing, cross-site form posts) for every user; no attack was demonstrated.
Origin: cannot be established. Build: unknown, stand: local.
Steps (program: curl): 1. GET any page, read headers. 2. POST /api/cart with Origin: http://evil.example and Content-Type text/plain.
Expected: X-Content-Type-Options, X-Frame-Options, Content-Security-Policy, Referrer-Policy present; no X-Powered-By; a foreign Origin refused. Actual: X-Powered-By: Next.js, none of the four headers; 201 for the foreign Origin (2 of 2).
Evidence: .work/free/r-xxxxxxxx/checks/1.md rows S6, S8 (checker 1; not copied as a file). Not tried from a real second origin. No red test: low, not automated.
Duplicates: none.
