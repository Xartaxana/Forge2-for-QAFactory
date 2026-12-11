# t-10113PKP digest: security and privacy testing, world practice for one-story pages

Scope: what a tester agent testing ONE story does per depth (quick look, manual check, test cases, autotests). Catalogue talks were read by summary only: transcripts on giftsofprometheus.com need a login (tagged "by summary"). Lines tagged "synthesis" are my inference, not a source claim.

## A. Security

### A1. Per depth, one story
- Quick look: from the story, list what it touches: new endpoints, IDs in URLs or bodies, roles, uploads, redirects, data shown to whom. Map each to an OWASP Top 10 2025 category (A01 Broken Access Control first; A10 Mishandling of Exceptional Conditions is new). Glance at response headers and cookie flags; run nothing active. https://owasp.org/Top10/2025/
- Manual check: for any object reference the story adds, use two (often more) test users owning different objects plus a higher-role user, swap the identifier, and check whether another user's object comes back. https://owasp.org/www-project-web-security-testing-guide/v42/4-Web_Application_Security_Testing/05-Authorization_Testing/04-Testing_for_Insecure_Direct_Object_References
  Check horizontal, vertical and context-dependent access (example given: changing a cart after payment). The last one fits cross-feature scenarios. https://portswigger.net/web-security/access-control
  Talk (by summary): checking the token is not enough; check the requested ID belongs to the caller. IDOR exposed other users' profiles, chats and documents. https://giftsofprometheus.com/talks/how-we-hacked-yc-spring-2025-batch-s-ai-agents
  Talk (by summary): logic flaws template SAST misses: self-set `role` field bypassing an admin check, protected routes reachable before MFA completes. https://giftsofprometheus.com/talks/ai-that-hunts-logic-bugs-before-attackers-do
- Test cases: write positive requirements (expected control, e.g. lockout) and negative requirements (what must not happen). Negative requirements come from threat scenarios, since there is no expected behaviour to look for. https://owasp.org/www-project-web-security-testing-guide/v42/2-Introduction/
- Autotests: WSTG advises DAST/SAST in CI for a baseline and "low hanging fruit" (same URL). ZAP baseline scan spiders for 1 minute and runs passive rules only, no attacks; a config file sets each rule to WARN, FAIL or IGNORE. https://www.zaproxy.org/docs/docker/baseline-scan/ Plus story-level access-matrix tests (user A cannot read B's object): synthesis from the IDOR method above.

### A2. Where the norm comes from; vague wishes
- Order: the project's own security requirements, threat model or chosen level first, then a standard. WSTG derives security tests from standards, regulations, and positive and negative requirements (WSTG intro URL).
- Standard: OWASP ASVS. Level 1 "first steps, automated"; Level 2 "most applications"; Level 3 for high value or high safety. Most applications aim for Level 2. https://devguide.owasp.org/en/03-requirements/05-asvs/ ASVS 5.0.0 is the current release. https://owasp.org/www-project-application-security-verification-standard/
- Vague wish: "secure" or "safe" with no level, control or threat named. Synthesis: report it as an unmeasurable norm, ask once which level or which threats, and meanwhile test against the story's own data and roles, labelled as the factory's default, not the project's norm.

### A3. Hard safety boundaries
From disclose.io core researcher terms (https://disclose.io/llms-full.txt):
- do not disrupt systems, destroy data, harm user experience or violate others' privacy;
- test in-scope systems only;
- if data is exposed, access only the minimum needed for a proof of concept, then stop and report on meeting any user data (PII, PHI, card data);
- use only test accounts you own or have explicit permission for.
- No denial of service: ToS;DR's own policy bans DDoS and volumetric attacks (search snippet only, not read in full).
- Tool safety: ZAP "Safe" mode allows no potentially dangerous operations; "Protected" mode allows dangerous actions only on in-scope URLs; ATTACK mode scans actively as soon as nodes appear. https://www.zaproxy.org/docs/desktop/start/features/modes/
- Plan and rules of engagement before technical testing: NIST SP 800-115 (abstract read only). https://csrc.nist.gov/pubs/sp/800/115/final
- Synthesis for the agent: passive only unless the project allows active scanning on a named non-production target. Never brute force or flood. Stop at the first proof.

### A4. Tools and positive control
- Tools: ZAP (passive baseline; active scan only when allowed), browser devtools / HAR, SAST and SCA if the project has them. Talk (by summary): feed SAST/DAST results to agents as hints on where to look. https://giftsofprometheus.com/talks/ai-hackers-are-faster-than-your-pen-test
- Positive control for the scanner: run it on a known-vulnerable target first. OWASP Juice Shop is meant to be a "guinea pig for security tools" (https://owasp.org/www-project-juice-shop/). OWASP Benchmark measures tool speed, coverage and accuracy (WSTG intro; https://owasp.org/www-project-benchmark/).
- Positive control for authenticated scans: set a logged-in or logged-out indicator so the tool can tell when it is authenticated. https://www.zaproxy.org/docs/desktop/start/features/authentication/
- Positive control for an IDOR probe: user A must first be able to read A's own object; only then does B being refused mean anything (synthesis).
- Talk (by summary): the agent marked endpoints checked without checking them; the authors moved result recording into the framework, based on evidence. https://giftsofprometheus.com/talks/never-send-a-human-to-do-a-machine-s-job

### A5. Report
- Per check: met (control held, with evidence), violated (proof of concept: request, response, the two accounts used), not measured (why: scope forbade active testing, no second account, tool unverified). Synthesis on top of WSTG, which says to weed out false positives before reporting and to record what was done, by whom and when (intro URL).
- Findings carry a risk level and enough detail for the engineer to act. https://owasp.org/www-project-web-security-testing-guide/v42/5-Reporting/
- Limits: state the depth used, passive vs active, environment, accounts. WSTG warns a superficial review gives false confidence (intro URL).

### A6. Common mistakes
- Trusting the scanner alone. Black-box scanners miss logic and custom-scheme flaws, and static tools miss design flaws (WSTG intro URL).
- Reporting unverified scanner alerts as bugs (WSTG intro URL). Talk (by summary): require proof of exploitability, not a flag. https://giftsofprometheus.com/talks/ai-hackers-are-faster-than-your-pen-test
- Testing access with one user only (WSTG IDOR URL).
- Taking a bumped version as proof a CVE is gone. Talk (by summary): reproduce the exploit on the old version, then rerun it on the new one. https://giftsofprometheus.com/talks/shipping-ai-into-5-major-banks-without-a-12-month-compliance-wait
- Claiming coverage that was never run (Agent Smith talk above).
- An unauthenticated scan reported as a full scan (ZAP auth URL; synthesis).

## B. Privacy

### B1. Per depth, one story
- Quick look: what personal data the story collects, shows, logs or sends to third parties. Compare against the stated purpose. OWASP Top 10 Privacy Risks lists P10 "Collection of data not required for the user-consented purpose", P6 insufficient deletion, P9 inability to access or modify data, P4 "Consent on everything". https://owasp.org/www-project-top-10-privacy-risks/
- Manual check: in devtools, load with no consent, then reject all, accept all, and granular choices; compare cookies, storage and third-party requests. Clear state between runs. Look for email, IDs or tokens in URLs (they leak via Referer). https://dev.to/auditzo/gdpr-website-audit-what-developers-should-check-beyond-the-cookie-banner-875 https://cookie-script.com/guides/manual-cookie-audit-chrome-devtools
  Check logs the story writes: exclude session IDs, access tokens, sensitive PII, keys and card data. https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
  Talk (by summary): redaction in the UI does not help if stored reasoning or logs keep PII. https://giftsofprometheus.com/talks/shipping-ai-into-5-major-banks-without-a-12-month-compliance-wait
- Test cases: minimisation, deletion, export or correction, session expiry (P8), consent enforcement. Mobile: MASVS-PRIVACY 1-4 (minimise access, prevent identification, transparency, user control). https://mas.owasp.org/MASVS/12-MASVS-PRIVACY/ Threat prompts: LINDDUN types (Linking, Identifying, Non-repudiation, Detecting, Data Disclosure, Unawareness, Non-compliance). https://linddun.org/
- Autotests: per release, a consent-gating check (no analytics or ad requests before consent or after reject) and a canary check (no seeded marker in logs or URLs). Vendor guides advise re-checking after each release, since new scripts appear silently (search snippet only, thehackernews CISO guide; not read in full).

### B2. Norm; vague wishes
- Order: the project's privacy notice, cookie declaration, vendor list, records of processing and DPA first; then the applicable law. The audit guide compares runtime behaviour against those documents (auditzo URL).
- Law, where it applies: GDPR Art. 5(1)(c) data minimisation ("adequate, relevant and limited to what is necessary"). Art. 25(2) by default only data necessary for each purpose. Art. 32(1)(d) requires regular testing of security measures. https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX:32016R0679
- Vague wish: "GDPR-compliant" or "privacy-friendly" with no purpose list or data inventory. Testers do not decide legality. The guide is explicitly not legal advice and reports "risk signals" for legal review (auditzo URL).

### B3. Hard boundaries
- Never use, export or copy real personal data. Synthetic test accounts only. Stop on meeting real user data (disclose.io terms above; GDPR minimisation).
- Deletion and export tests only on your own test accounts (disclose.io: own accounts only).
- Do not ship captured HARs with tokens out of the environment (synthesis from the Logging cheat sheet exclusions).

### B4. Tools and positive control
- Tools: browser devtools (Network, Application/Storage), HAR export, log grep, proxy (ZAP passive).
- Positive control: seed a unique marker (fake email) in a test account. Confirm the search finds it where it must appear, e.g. the profile response. Only then does "not found in logs or third-party requests" count (synthesis). For consent capture, confirm the capture records a known first-party request first, and start from a clean profile (cookie-script URL).

### B5. Report
- Per check: met / violated (evidence: HAR, request headers, Set-Cookie, screenshot; auditzo URL) / not measured (no log access, no consent tool, jurisdiction unknown). Phrase legal questions as risk signals for review, not verdicts (auditzo URL).
- Limits: browser and profile state, region (transfer signals depend on it), which consent states were run.

### B6. Common mistakes
- Checking what the site says, not what it does (auditzo URL).
- Leftover cookies from an earlier run distort the result (cookie-script and auditzo URLs).
- Assuming a hashed email is anonymous (auditzo URL).
- Reject and accept give near-identical traffic, and nobody notices that consent is not enforced (auditzo URL).
- Trusting UI redaction while logs keep PII (Cisco talk above). Talk (by summary): secrets leak through logs, model context and tool calls; a sandbox does not close these paths. https://giftsofprometheus.com/talks/how-secrets-leak-through-ai-agents-and-how-to-stop-it
- The tester declaring legal compliance (auditzo URL).

## Trail
Catalogue searches (giftsofprometheus.com/?q=): security testing (35 hits), penetration (1), privacy (29), OWASP (7), pentest (2), "testirovanie bezopasnosti" in Russian (96), GDPR (7), "personalnye dannye" in Russian (46), DAST (1), security QA (1), PII (25), "utechka dannykh" in Russian (31), IDOR (2), "avtorizatsiya" in Russian (113), secrets (33), privacy testing (7), access control (85). The catalogue is AI-centred: no talk on classic web security or privacy QA was found.
Talks read by summary (7): ai-hackers-are-faster-than-your-pen-test; ai-that-hunts-logic-bugs-before-attackers-do; never-send-a-human-to-do-a-machine-s-job; how-we-hacked-yc-spring-2025-batch-s-ai-agents; how-secrets-leak-through-ai-agents-and-how-to-stop-it; a-valid-key-let-an-ai-agent-delete-production (read, not used); shipping-ai-into-5-major-banks-without-a-12-month-compliance-wait.
Web searches (3): ASVS 5.0 levels; disclose.io DoS and minimum-data terms; privacy testing checklist (consent, trackers).
Open pages fetched whole and read by extraction (21): WSTG v4.2 IDOR, intro, reporting; devguide ASVS; ASVS project; Top 10 2025; ZAP modes, baseline, authentication; NIST 800-115 abstract; Juice Shop; Benchmark; disclose.io llms-full; Privacy Top 10; Logging cheat sheet; GDPR (EUR-Lex); LINDDUN; MASVS-PRIVACY; auditzo (dev.to); cookie-script; PortSwigger access control.
Refused or failed: gdpr-info.eu (403 from the site firewall; replaced by EUR-Lex); WebFetch could not resolve giftsofprometheus.com, but curl through the proxy worked; GitHub raw and API (OWASP/wstg, OWASP/ASVS, disclose/dioterms) not enabled for this session; WSTG "latest/stable" pages render client-side, so v4.2 was used; devguide old path 404.
