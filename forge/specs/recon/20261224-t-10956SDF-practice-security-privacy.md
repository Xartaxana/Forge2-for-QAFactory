# t-10956SDF: testing SECURITY and PRIVACY of one story -- practice study (second pass)

Fetched 2026-12-24. Scope: one change of the team's own product; not a penetration test, not a compliance audit.
Web: reachable. Short keys (IDOR, GDPR...) resolve to the URL in the Sources list.
Web gaps follow. Gaps: ico.org.uk (403), GitHub-hosted ASVS 5.0 text (not enabled), see Trail.
`[synthesis]` = my inference. Every other practice line rests on a URL listed under Trail.
Base: forge/specs/recon/20261211-t-10113PKP-nfr-practice-security-privacy.md; its load-bearing pages were re-fetched and its claims used here still stand. Its talk summaries were NOT re-read and are not repeated.

# A. SECURITY

## A. Sources (fetched this session)
Short keys used below; full URL after each.
- IDOR: WSTG v4.2 testing for insecure direct object references (whole). https://owasp.org/www-project-web-security-testing-guide/v42/4-Web_Application_Security_Testing/05-Authorization_Testing/04-Testing_for_Insecure_Direct_Object_References
- BYPASS: WSTG v4.2 bypassing authorization schema. https://owasp.org/www-project-web-security-testing-guide/v42/4-Web_Application_Security_Testing/05-Authorization_Testing/02-Testing_for_Bypassing_Authorization_Schema
- INTRO: WSTG v4.2 introduction (negative requirements, limits of tools). https://owasp.org/www-project-web-security-testing-guide/v42/2-Introduction/
- REP: WSTG v4.2 reporting. https://owasp.org/www-project-web-security-testing-guide/v42/5-Reporting/
- PS: PortSwigger, access control. https://portswigger.net/web-security/access-control
- AUTHZ: OWASP cheat sheet, authorization testing automation. https://cheatsheetseries.owasp.org/cheatsheets/Authorization_Testing_Automation_Cheat_Sheet.html
- TOP10: OWASP Top 10:2025 (index). https://owasp.org/Top10/2025/
- ASVS-P: OWASP ASVS project page (5.0.0, 30 May 2025). https://owasp.org/www-project-application-security-verification-standard/
- ASVS-D: OWASP Developer Guide on ASVS (levels; its chapter list is the 4.0.3 one). https://devguide.owasp.org/en/03-requirements/05-asvs/
- SWM: SoftwareMill, what is new in ASVS 5.0 (secondary). https://softwaremill.com/whats-new-in-asvs-5-0/
- CTSEC: ISTQB Advanced Security Tester syllabus 2016 (PDF, passages 2.2, 3.4, 3.5, 5.2.2). https://www.istqb.org/wp-content/uploads/2024/11/ISTQB-CT-SEC_Syllabus_v1.0_2016.pdf
- STE: ISTQB Security Test Engineer syllabus v1.0.1 (PDF, 7.1, 8.2). https://www.istqb.org/wp-content/uploads/2025/02/ISTQB_STE_v1.0.1-Syllabus.pdf
- ISO: ISO/IEC 25010 summary (third-party site, not the standard). https://iso25000.com/index.php/en/iso-25000-standards/iso-25010?start=3
- N115: NIST SP 800-115 (PDF, technique selection, rules of engagement). https://nvlpubs.nist.gov/nistpubs/Legacy/SP/nistspecialpublication800-115.pdf
- ZAPB / ZAPM / ZAPA / ZAPS: ZAP baseline scan, modes, authentication, active scan. https://www.zaproxy.org/docs/docker/baseline-scan/ ; https://www.zaproxy.org/docs/desktop/start/features/modes/ ; https://www.zaproxy.org/docs/desktop/start/features/authentication/ ; https://www.zaproxy.org/docs/desktop/start/features/ascan/
- JUICE: OWASP Juice Shop. https://owasp.org/www-project-juice-shop/
- DISC: disclose.io core terms. https://disclose.io/llms-full.txt

## A. Practices worth carrying
1. List what the story adds: operations, object ids, roles, inputs, uploads, redirects, data shown; match against Top 10:2025 (A01 broken access control first; A10 mishandled exceptional conditions). TOP10 [the listing step: synthesis]
2. Use at least two (often more) users owning different objects, plus a user with other privileges; swap the identifier and see whether the other's object comes back. IDOR
3. Ask of every new function: reachable without login? after logout? by the same role for another's resource? by a lower role? BYPASS
4. Cover horizontal, vertical and context-dependent access (e.g. changing a cart after payment). PS
5. Write the access rules as a role x operation matrix; automate tests that read the matrix as input. AUTHZ
6. Test positive requirements (control works) and negative ones (what must not happen); negatives come from threat scenarios since there is no expected behaviour to look for. INTRO
7. Be risk-driven: name the threat before the check. INTRO ; extent follows business and security risk. CTSEC 2.3
8. Define security acceptance criteria before testing; without them coverage may miss the objective. STE 7.1
9. Read the source when available: dynamic testing hardly reaches all nested paths. INTRO
10. Weed out false positives before reporting: verify each scanner alert. INTRO
11. Passive scan first: ZAP baseline spiders 1 minute (default), passive rules only, no attacks; a config sets each rule WARN/FAIL/IGNORE. ZAPB
12. For an authenticated scan set a logged-in or logged-out indicator so the tool knows its session state. ZAPA
13. Keep ZAP in Safe or Protected mode (Protected: dangerous actions only on in-scope URLs). ZAPM
14. Report per finding: test environment, steps to reproduce, nature, extent, impact, suggested remediation; restrict who can read security reports. CTSEC 3.5
15. Mask sensitive data (passwords, personal data, card numbers) inside the finding. REP

## A. The four depths, one story
- Quick look: from story and diff list new surface and ids (TOP10 mapping); glance at response headers, cookie flags and error bodies of requests you make anyway; run nothing active. [synthesis]
  Output: threats named, what was not probed.
- Manual check: two accounts plus another role; replay the story's requests with swapped ids (IDOR); without login and after logout (BYPASS); steps out of order (PS); request a lower role should not have, by hand-made request, not only by screen (BYPASS). One wrong input per new field, watching the error shown [synthesis].
- Written test cases: matrix rows (role, operation, own/other object, expected refusal) (AUTHZ); positive and negative requirement cases from a named threat (INTRO); each with precondition "owner can do it" [synthesis]; acceptance criteria stated first (STE 7.1).
- Autotests: matrix-driven integration tests (AUTHZ); security cases in the unit-test framework, positive and negative (INTRO); ZAP baseline in CI (ZAPB); SAST/dependency scan only if the project has one [synthesis].

## A. Where the norm comes from
1. The project's own: its security requirements, threat model, the ASVS level and version it names; security requirements carry their own acceptance criteria (STE 7.1). Security testing starts from what the organisation's security policy asks. CTSEC 2.4.1
2. Public candidate when the project names none: ASVS levels -- "Level 1: First steps, automated, or whole of portfolio view; Level 2: Most applications; Level 3: High value, high assurance, or high safety"; "Most applications will aim for Level 2". ASVS-D
   Requirement ids are chapter.section.requirement; quote them with the version (5.0.0). ASVS-P
3. What one story takes from ASVS [synthesis]: only the requirements of the named level that touch the story's surface, each cited by id; never "meets Level N" for the product.
4. In 5.0 the levels were rebalanced to make Level 1 easier to reach (v4.0.3 L1 had 131 controls); so do not carry 4.x level contents into 5.0. SWM (secondary)
5. ISO/IEC 25010 security, as a vocabulary of what a story may touch: confidentiality, integrity, non-repudiation, accountability, authenticity, resistance. ISO (third-party summary)
6. "Secure"/"safe" with no level, control or threat named is unmeasurable: say so, ask once; meanwhile test the story's own roles and data as a labelled default. [synthesis]
Verified twice: the ASVS level wording (ASVS-D, re-grepped in the saved page: three lines, same text). NOT verified against the ASVS 5.0 document itself (unreachable): re-check before quoting it as 5.0 wording.

## A. Positive control
- Scanner or script: run it once on a deliberately vulnerable app (Juice Shop is offered as a "guinea pig for your security tools"); it must report something before a clean result elsewhere counts. JUICE [the rule: synthesis]
- Access probe: first the owner gets the object with the very same request shape; only then does the other user's refusal mean anything. [synthesis]
- Authenticated scan: indicator shows logged in (ZAPA); an unauthenticated run is reported as such [synthesis].
- A passed test suite shows only that the attack vectors tried did not work. STE 8.2

## A. Limits that need the person's word
- Active scanning is an attack on the target; never on an application you do not own. ZAPS
- Authorization before security testing: who authorises, what statement of work, dates, accounts; without it a tester may breach policy or law. CTSEC 3.4.2
- Rules of engagement are agreed before technical testing (template in appendix B). N115
- Anything that may cause denial of service goes to a non-production system; where testing could expose sensitive PII use a non-production system with test data. N115
- Production, third-party or partner systems, other people's accounts, fuzzing, password guessing: only by explicit word, in scope. N115, CTSEC 3.4.2 [the list: synthesis]. CTSEC 5.2.2 names brute force and injection as tests; a one-story agent does not run them without that word [synthesis].
- Real vulnerability found: stop at the first proof, touch the minimum data, do not alter or keep it, report promptly and privately to the owner. DISC (written for outside researchers: avoid privacy violation, disruption, data destruction; in-scope only) [applying to own product: synthesis]

## A. False conclusions to avoid
- "Secure" / "no vulnerabilities": security testing cannot guarantee safety from attack. CTSEC 2.2
- A passed suite proves the vector cannot be exploited: it does not. STE 8.2
- A superficial review called complete gives false confidence; so does trusting tool results alone. INTRO
- A point-in-time result covers later builds or environments: it does not. REP
- A clean passive scan covers access control or logic: passive rules only observe traffic. ZAPB [the inference: synthesis]
- One account tried = access checked: it is not. IDOR [synthesis]
- Honest report line [synthesis]: per check held / broken / not measured (why) / not applicable (why); plus "passive|active; roles and accounts; environment and build; operations covered". E.g. "Held: B cannot read or delete A's booking (test stand, build X, two member accounts, passive only). Not measured: injection (no permission for active tests)."

# B. PRIVACY

## B. Sources (fetched this session)
- GDPR: Regulation 2016/679, Art. 5, 25, 32. https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX:32016R0679
- EDPB: Guidelines 4/2019 on Art. 25, v2.0 (PDF, 2.1.4, 2.2, 3.7, 3.8). https://www.edpb.europa.eu/system/files/documents/files/file1/edpb_guidelines_201904_dataprotection_by_design_and_by_default_v2.0_en.pdf
- CNIL-T: CNIL developer guide sheet 11, test your applications. https://www.cnil.fr/en/sheet-ndeg11-test-your-applications
- CNIL-R: sheet 13, people's rights. https://www.cnil.fr/en/sheet-ndeg13-prepare-exercise-peoples-rights
- CNIL-K: sheet 14, retention. https://www.cnil.fr/en/sheet-ndeg14-define-data-retention-period
- CNIL-G: developer guide, anonymisation passages. https://lincnil.github.io/GDPR-Developer-Guide/
- NISTPF: NIST Privacy Framework 1.0 core (PDF, CT-P). https://nvlpubs.nist.gov/nistpubs/CSWP/NIST.CSWP.01162020.pdf (1.1 announced: https://www.nist.gov/privacy-framework)
- OPR: OWASP Top 10 Privacy Risks v2.0. https://owasp.org/www-project-top-10-privacy-risks/
- LINDDUN: privacy threat types. https://linddun.org/
- MASVS: OWASP MASVS privacy controls 1-4 (mobile). https://mas.owasp.org/MASVS/12-MASVS-PRIVACY/
- LOG: OWASP logging cheat sheet, data to exclude. https://cheatsheetseries.owasp.org/cheatsheets/Logging_Cheat_Sheet.html
- AUD: auditzo, runtime GDPR website checks (vendor blog, dev.to). https://dev.to/auditzo/gdpr-website-audit-what-developers-should-check-beyond-the-cookie-banner-875
- COOKIE: manual cookie audit in Chrome DevTools (vendor guide). https://cookie-script.com/guides/manual-cookie-audit-chrome-devtools
- CTSEC (above, 5.7.2) and N115 (above).

## B. Practices worth carrying
1. List personal data the story collects, shows, stores, logs or sends out, with the purpose of each. GDPR Art. 5(1)(b,c) [the list: synthesis]
2. Ask of each field: adequate, relevant, limited to what the purpose needs? less detail enough? GDPR Art. 5(1)(c); EDPB para 49
3. Check defaults on a fresh account: amount collected, extent of processing, retention, accessibility -- the four dimensions of Art. 25(2). GDPR; EDPB para 48
4. By default nothing personal is visible to an indefinite number of people without the person's own action. GDPR Art. 25(2); EDPB para 56
5. Each role sees only the attributes its task needs. EDPB 3.8 (access limitation)
6. Do the story's copies follow deletion and retention: database, logs, backups, mail, temporary stores, processors? EDPB 3.7; CNIL-R
7. After deletion, try to get the data back or re-identify it. EDPB 3.7 ("should test whether this is possible")
8. Where rights features exist, check access, rectification, erasure, export in a machine-readable format, objection (stops new collection). CNIL-R
9. "Archived" must not mean only flagged in the active database. CNIL-K
10. Search logs for data that should not be there: session ids, access tokens, passwords, sensitive PII, card data, sensitive query values, session-replay fields. LOG
11. In a browser: clean state, then no choice / reject all / accept all / granular; compare cookies and third-party requests. AUD, COOKIE
12. Look for email, ids or tokens in URLs and Referer headers. AUD
13. Treat a hashed email as still a risk signal, not as anonymous. AUD; never assume a raw dataset is anonymous. CNIL-G
14. Prompt threats with LINDDUN: linking, identifying, non-repudiation, detecting, data disclosure, unawareness, non-compliance. LINDDUN
15. Prompt risks with OPR: web vulnerabilities, operator-side leakage, consent on everything, insufficient deletion, session expiry, inability to access or modify, collection beyond consented purpose. OPR
16. Mobile: minimal access to data and resources, no identification, transparency, user control. MASVS-PRIVACY-1..4
17. Test with a made-up data set shaped like the real one; anonymise personal data in imported configuration. CNIL-T
18. Privacy checks recur: the duty continues while processing runs, and retention procedures are tested regularly. EDPB para 37, 3.7

## B. The four depths, one story
- Quick look: read story, form and responses; list personal data and recipients; flag fields with no purpose, new third parties, public-by-default. [synthesis from GDPR Art. 5, 25]
- Manual check: fresh test account; defaults (EDPB 2.2); what another role sees (EDPB 3.8); devtools network and storage across consent states (AUD); URLs (AUD); logs you can reach (LOG); delete or export your own test account and look for leftovers (CNIL-R, EDPB 3.7).
- Written test cases: minimisation (response and storage hold only listed fields), default visibility, deletion leaves no copy in named stores, export completeness, objection/consent stops collection, retention expiry by controlled clock [synthesis, each from the practices above]; NIST PF CT.DM-P1..P5, P8 as headings: review, transmission, alteration, deletion, destruction by policy, logs minimised. NISTPF
- Autotests: no third-party analytics request before consent or after reject; seeded marker absent from logs and URLs; API response field allow-list; deletion then lookup returns nothing. [synthesis]

## B. Where the norm comes from
1. The project's own: privacy notice, cookie declaration, vendor list, records of processing, data map, retention schedule; compare runtime behaviour with them. AUD [data map, retention: synthesis]
2. Law where it applies (the project says which): GDPR Art. 5(1)(c) "adequate, relevant and limited to what is necessary"; Art. 25(2) "by default, only personal data which are necessary for each specific purpose of the processing are processed"; Art. 32(1)(d) "regularly testing, assessing and evaluating the effectiveness" of security measures. GDPR
3. EDPB 4/2019 gives design elements per principle; it says they are "neither exhaustive nor binding" (para 62). Cite as candidates.
4. NIST PF is voluntary, a candidate outside legal duty. NISTPF
5. "GDPR compliant", "privacy-friendly" with no purpose list or inventory: unmeasurable; ask; legal judgement is the person's counsel's. AUD; [synthesis]
Verified twice: Art. 25(2) content (EUR-Lex text and EDPB paras 48, 56).
Sources disagree on test data: CNIL-T says "'Real' production data should not be used during the development and testing phase"; CTSEC 3.4.1 lists as environment data "engineered test data or production data that has been obfuscated". N115: "test data instead of actual PII". The shipped test-data page already rules this (below).

## B. Positive control
- Seed a unique marker (fake name/email) in a test account; the same search must find it where it must be (profile response, database) before "absent from logs/third parties" counts. [synthesis]
- Network capture: it shows a known first-party request before "no third-party request" counts; start from a clean profile (COOKIE) [first half: synthesis].
- Log search: confirm the log holds this very run's request (request id, time) before reading silence. [synthesis]
- Consent: accept-all must produce the expected requests; if reject and accept traffic are near identical, enforcement may be absent. AUD
- Deletion: the lookup finds the record before deletion and the same lookup is used after. [synthesis]

## B. Limits that need the person's word
- Real personal data, any production copy or log, production itself: only by the project's word; non-production with fake PII preferred (CNIL-T, N115).
- Delete/export/objection flows only on accounts the tester created [synthesis; DISC terms: own or permitted accounts].
- Meeting someone's real data by accident: stop, do not copy it into evidence, report where it is. DISC [synthesis for own product]
- Captures (HAR, logs) hold tokens and data: keep local, mask before sharing. LOG, REP [synthesis]
- Legal questions (lawful basis, DPIA need, transfers) go to the person as open questions, not verdicts. AUD

## B. False conclusions to avoid
- "GDPR compliant" / "lawful": a technical check gives risk signals; legal reading belongs to legal or compliance people. AUD
- "No personal data leaks": only the flows, stores and consent states observed. [synthesis]
- "The banner offers Reject" = reject works: check behaviour, not text. AUD
- "Deleted" because the screen no longer shows it: copies in logs, backups, processors. EDPB 3.7, CNIL-R
- "Anonymised" because names are gone or hashed. CNIL-G, AUD
- One run holds after the next release or a new script. [synthesis]
- Honest report line [synthesis]: held / broken / not measured (why) / not applicable (why), naming data flows, stores looked at, consent states, account, build. E.g. "Held: no member email in the app log for this run (marker seen in the profile response). Not measured: backups (no access). Legal basis: not assessed."

# Overlap with shipped pages (factory/craft) -- point at, do not repeat
- api-and-contract.md: "with two accounts, the second reads, changes and deletes the first one's object by its id"; "Without a second account, ask for one or say this was not checked"; "Who may call"; section "Where security testing begins": "Attacks in depth (injection, tampered tokens, ...) are security testing, not covered here" -- the security page is where that pointer lands.
- test-data.md: "keep real data out"; "never a global admin"; "A saved signed-in state (cookies, tokens) is a secret"; "A copy of production data reaches a test stand only by the project's word"; "Masked is not anonymous"; troublesome strings are "no security test".
- manual-pass.md: "a secret-free request or command"; "Real personal data in what you write is masked as the `test-data` page says".
- bug.md: "you never write to a tracker yourself"; "A real person's data in a quoted value is masked". Not there: restricted audience for a security finding (practice A14).
- report.md: the not-proven line with its cost ("if it fails in production, ...").
- questions-to-person.md: what "may be done" on a stand and permissions become project knowledge.

# Trail
Searches (WebSearch): CT-SEC syllabus PDF; ICO testing with personal data; EDPB 4/2019 PDF; ASVS 5.0 level definitions; CNIL developer guide testing; ISO 25010:2023 security.
Fetched and read (by grep/passage unless said): every URL under both Sources lists; also https://www.edpb.europa.eu/our-work-tools/our-documents/guidelines/guidelines-42019-article-25-data-protection-design-and_en (link to PDF), https://istqb.org/certifications/certified-tester-security-tester-ct-sec/, https://www.cnil.fr/en/gdpr-developers-guide. LINDDUN: WebFetch only.
Refused or failed:
- ico.org.uk data protection by design, data minimisation, anonymisation, synthetic data: 403 (curl; WebFetch too on the first). No ICO claim above.
- github.com ASVS 5.0.0 PDF and markdown: 403 "access to this repository is not enabled"; raw.githubusercontent and jsdelivr copies, asvs.dev: 404.
- linddun.org by curl: no answer (WebFetch worked).
- security-guidance.service.justice.gov.uk live data page: 404. datatilsynet.no guide: 404. cnil.fr/en/test-your-applications: 404 (sheet 11 URL used).
- iso.org standard text: not fetched (paid); third-party summary used.

# Not done
- ASVS 5.0 text itself and its per-level requirement counts not read; no story-to-requirement mapping checked.
- ICO guidance absent (regulator view taken from EDPB and CNIL).
- ISTQB STE/CT-SEC read by passage, not whole. EDPB read in parts (2.1.4-2.2, 3.1, 3.6-3.8).
- No security/privacy talk catalogue re-read; no tool was run against a vulnerable target.
