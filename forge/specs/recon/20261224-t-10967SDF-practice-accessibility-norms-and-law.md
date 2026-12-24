# t-10967SDF: accessibility norms and law, one change (synthesis)
- Fetched 2026-12-24; web reachable. Adds to t-10957SDF. Not legal advice. synthesis

## Sources
[KEY] = URL; [P x/] = P + x/.
- [W] https://www.w3.org/TR/WCAG22/ -- WCAG 2.2
- [OV] https://www.w3.org/WAI/standards-guidelines/wcag/ -- WCAG overview
- [NEW] https://www.w3.org/WAI/standards-guidelines/wcag/new-in-22/ -- New in WCAG 2.2
- [ICT] https://www.w3.org/WAI/standards-guidelines/wcag/non-web-ict/ -- WCAG2ICT overview
- [P] https://www.w3.org/WAI/policies/ -- W3C policy listings
- [EN4] https://www.etsi.org/deliver/etsi_en/301500_301599/301549/04.01.01_60/en_301549v040101p.pdf -- V4.1.1: contents, cl. 9, 14, annex notes
- [EN3] https://www.etsi.org/deliver/etsi_en/301500_301599/301549/03.02.01_60/en_301549v030201p.pdf -- V3.2.1: cl. 9.0
- [DQ] https://www.deque.com/blog/en-301-549-v4-1-1-is-final-what-changed-what-it-means-and-what-you-should-do/ -- Deque on V4.1.1 (vendor)
- [HS] https://eur-lex.europa.eu/eli/dec_impl/2021/1339/oj -- Decision
- [EAA] https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX:32019L0882 -- EAA
- [WAD] https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX:32016L2102 -- WAD
- [ST] https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX:32018D1523 -- model statement
- [MON] https://eur-lex.europa.eu/legal-content/EN/TXT/HTML/?uri=CELEX:32018D1524 -- monitoring method
- [EC] https://digital-strategy.ec.europa.eu/en/policies/web-accessibility-directive-standards-and-harmonisation -- Commission WAD standards page
- [UKG] https://www.gov.uk/guidance/accessibility-requirements-for-public-sector-websites-and-apps -- gov.uk accessibility requirements
- [UK18] https://www.legislation.gov.uk/uksi/2018/952/made -- SI 2018/952 as made
- [UK22] https://www.legislation.gov.uk/uksi/2022/1097/made -- SI 2022/1097
- [EQ] https://www.legislation.gov.uk/ukpga/2010/15/section/20 -- Equality Act 2010 s.20
- [ADA] https://www.ada.gov/resources/2024-03-08-web-rule/ -- DOJ Title II web rule fact sheet
- [ADW] https://www.ada.gov/resources/web-guidance/ -- DOJ web guidance
- [FR] https://www.federalregister.gov/documents/2026/04/20/2026-07663/extension-of-compliance-dates-for-nondiscrimination-on-the-basis-of-disability-accessibility-of-web -- abstract via API
- [S508] https://www.access-board.gov/ict/ -- Access Board ICT standards
- [GAZ] https://gazette.gc.ca/rp-pr/p2/2025/2025-12-17/html/sor-dors255-eng.html -- Canada Gazette SOR/2025-255
- [CAS] https://www.canada.ca/en/employment-social-development/programs/accessible-canada/regulations-summary-act/amendment.html -- ESDC summary of the amendment
- [ON] https://www.ontario.ca/page/how-make-websites-accessible -- Ontario how-to page
- [IN] https://www.voiceofsap.org/wp-content/uploads/2023/05/RPWD-Amendment-Rules-2023-ICT-Products-and-Services.pdf -- G.S.R. 359(E), unofficial mirror of the gazette
- [BR] https://www.planalto.gov.br/ccivil_03/_ato2015-2018/2015/lei/l13146.htm -- Brazil Law 13146
- [CONF] https://www.w3.org/WAI/WCAG22/Understanding/conformance -- Understanding conformance (skimmed)

## The standards and their levels
- WCAG dates: 2.0 11 Dec 2008; 2.1 5 Jun 2018 (updates to May 2025); 2.2 5 Oct 2023, update 12 Dec 2024. None supersedes another; W3C advises the latest. [OV]
- Later versions only add criteria; 2.2 conformance also meets 2.1 and 2.0. Exception: 4.1.1 Parsing is removed in 2.2, and a policy on 2.0/2.1 may still need it reported. [OV] [W]
- Levels: A = all A criteria; AA = all A and AA; AAA = all three (or a conforming alternate version). AAA is not recommended as a general policy for whole sites. [W]
- Five conformance requirements: (1) level met in full; (2) full pages only, every responsive variant included; (3) complete processes: every step conforms or none in the series does; (4) only accessibility-supported uses of technology relied on; (5) non-interference; 1.4.2, 2.1.2, 2.2.2, 2.3.1 apply to all content. [W]
- Uncontrolled third-party content, or a language lacking AT support, allows only a "statement of partial conformance". [W]
- New in 2.2, met in one story: A: 3.2.6 Consistent Help, 3.3.7 Redundant Entry. AA: 2.4.11 Focus Not Obscured (sticky bars), 2.5.7 Dragging (single-pointer alternative), 2.5.8 Target Size 24x24 CSS px, 3.3.8 Accessible Authentication. AAA: 2.4.12, 2.4.13, 3.3.9. [NEW]
- ISO/IEC 40500:2025 = WCAG 2.2 of October 2023; an edition of the Dec 2024 text is expected (40500:2026). ISO/IEC 40500:2012 = WCAG 2.0. [OV] [EN4]
- EN 301 549 V4.1.1 (2026-09): web clause 9 = all WCAG 2.2 A and AA plus the five conformance requirements (9.6); AAA informative. [EN4]
- V3.2.1: the same built on WCAG 2.1 AA (and 4.1.1). [EN3]
- Beyond web: 9.7 (pages must not block user preference settings); generic (closed functions, biometrics, key repeat); two-way voice; video; hardware; non-web documents (10) and software (11, where mobile apps and their web views fall); product/service information and accessibility documentation (12); relay/emergency (13). So WCAG alone is not EN 301 549 conformance. [EN4] [EC]
- Which EN version counts in law: V3.2.1 is the one cited in the EU OJ under the Web Accessibility Directive (Decision 2021/1339); a new version has no legal effect until cited. [HS] [EC]
- V4.1.1 citation: not found in my search. A vendor says "has been changed to January 22, 2027" (expected, not official). [DQ]
- Non-web: WCAG2ICT is a W3C Group Note on applying WCAG to documents and software; "not a standard". The US Title II rule and EN 301 549 use or reference it. [ICT]

## Laws that make a standard binding
- EU, EAA 2019/882. Binds: economic operators of listed products and consumer services: e-commerce, consumer banking, e-books, electronic communications, access to audiovisual media, parts of air/bus/rail/water passenger transport, and listed hardware and terminals. From 28 June 2025; some transitions to 2030 and later. [EAA]
- EAA exemptions: microenterprises providing services (under 10 persons and turnover or balance sheet up to EUR 2 million); fundamental alteration or disproportionate burden (assessed, documented, kept 5 years, authorities informed); some old media, files, maps, third-party content, archives. [EAA]
- EAA standard: the directive names none: web and apps must be "perceivable, operable, understandable and robust", plus Annex I requirements (information, support services, per-sector functions). Conformity is presumed via harmonised standards cited in the OJ; I found no EN citation under the EAA. V4.1.1 adds the EAA mapping (Annex ZB). [EAA] [EN4]
- EAA beyond the standard: service information on how requirements are met, in the general terms or equivalent, accessible; procedures to stay conformant; corrective action and notice to authorities on non-conformity. [EAA]
- Sources differ: W3C says most organisations use WCAG and EN 301 549 for the EAA (practice, not a legal level); the W3C listing shows "WCAG 2.2" for the EAA, which the directive text does not say. [OV] [P] [EAA]
- EU, WAD 2016/2102. Binds public sector bodies (state, regional, local, bodies governed by public law); excludes public broadcasters and some NGOs; intranets and some old content excepted. Applies: new websites 23 Sep 2019, older ones 23 Sep 2020, apps 23 Jun 2021. National laws transpose it. [WAD]
- WAD standard: presumption via harmonised standard = EN 301 549 V3.2.1, i.e. WCAG 2.1 A/AA plus the EN requirements in its Annex A. Commission page: WCAG 2.1, not 2.2, until a new version is cited (page predates V4.1.1). [WAD] [HS] [EC]
- WAD extras: accessibility statement (model: fully / partially / not compliant; non-accessible content and reasons; date; method: self-assessment or third party), feedback mechanism, enforcement link; Member State monitoring. Disproportionate burden allowed, stated in the statement. [WAD] [ST]
- WAD monitoring sample (a model for scope): home, login, sitemap, contact, help, legal, each service type incl. search, statement and feedback pages, distinct layouts, documents, random pages at least 10 percent; all steps of any process. [MON]
- UK public sector (SI 2018/952): websites and apps of public bodies; presumption = WCAG A and AA "as amended from time to time" (SI 2022/1097); gov.uk reads this as WCAG 2.2 AA plus a published statement. [UK22] [UKG]
- UK extras: exempt: most NGOs, public broadcasters; schools and nurseries partly; disproportionate burden after assessment (lack of time, knowledge or priority do not count); GDS monitors a sample yearly; failure counts as failure to make a reasonable adjustment. [UKG] [UK18]
- UK private sector: Equality Act 2010 (NI: DDA 1995): all service providers must make reasonable adjustments; the Act names no technical standard. [UKG] [EQ]
- US Title II (state and local government web content and mobile apps): WCAG 2.1 AA. Dates after the Interim Final Rule of 20 Apr 2026: population 50,000 or more: 26 Apr 2027; smaller and special districts: 26 Apr 2028. [ADA] [FR]
- US Title II also: listed exceptions (archived, old documents, third-party posts, password-protected individual documents); undue burden / fundamental alteration; conforming alternate versions only in narrow cases; the fact sheet showed no statement duty. [ADA]
- US Title III (businesses open to the public): ADA applies to the web per DOJ, but DOJ "does not have a regulation setting out detailed standards"; WCAG and 508 are "helpful guidance". Page dated 18 Mar 2022. [ADW]
- US Section 508 (ICT of federal agencies): WCAG 2.0 A and AA (E205.4, E207.2); non-web documents and software skip 2.4.1, 2.4.5, 3.2.3, 3.2.4; functional performance criteria where technical ones are silent; undue burden documented, alternative access still owed. [S508]
- Canada federal (Accessible Canada Regulations, SOR/2025-255, registered 5 Dec 2025): CAN/ASC - EN 301 549 "as amended from time to time". Public sector web pages and their statements: 5 Dec 2027. Private with 500+ employees, and 100-499 for web pages: 5 Dec 2028; 99 or fewer exempt. Mobile apps and documents: 2028, public sector and large business. "To the extent feasible". [GAZ] [CAS]
- Canada extras: yearly accessibility statement (500+ and public sector), staff training, conformity assessment with gap analysis at procurement, records kept. The W3C listing (2017) still says WCAG 2.0 AA: outdated against the Gazette. [GAZ] [CAS] [P canada/]
- Ontario AODA (O. Reg. 191/11): public websites of public sector bodies and organisations with 50+ employees: WCAG 2.0 AA except 1.2.4 and 1.2.5, content posted after 1 Jan 2012, since 1 Jan 2021; intranets excepted (not the provincial government). [ON]
- Australia: Disability Discrimination Act 1992, public and private; the listing gives no WCAG version for the Act; government Digital Experience Policy: WCAG 2.2. Commission guidance not read (403). [P australia/]
- India: RPwD Rules rule 15 as amended (G.S.R. 359(E), 10 May 2023): websites, apps and ICT services shall comply with IS 17802 parts 1 (2021) and 2 (2022), as amended. Later changes not verified. [IN]
- Israel: Equal Rights of Persons with Disabilities Act, public and private; WCAG 2.0 AA (W3C listing dated 2017; newer IS 5568 editions not read). [P israel/]
- Japan: JIS X 8341-3:2016 is voluntary, recommended to the public sector; the anti-discrimination Act names no standard (listing dated 2019). [P japan/]
- Brazil: Law 13146 art. 63 makes accessibility mandatory for websites of companies with a seat or representation in Brazil and of government bodies, per internationally adopted practice; no version or level named. [BR]

## What a tester takes from them for one story
- Order: (1) the stated target of the project or the person: level, version, contract; its published accessibility statement (standard, scope, known gaps). (2) Else ask once, in the story words, with choices and what hangs on it. (3) Else test against a named default, marked as assumed. synthesis
- Question shape: "Who uses this and where? (a) public body in the EU / UK / US / Canada; (b) private service sold to consumers there; (c) US federal; (d) internal or none of these; (e) you name the target." Work goes on. synthesis
- Default when nothing is stated: WCAG 2.2 AA, offered not assumed. Basis: gov.uk for UK public services, EN 301 549 V4.1.1 web clause, W3C advice to use the latest. It also covers 2.1 and 2.0 except 4.1.1. [UKG] [EN4] [OV]
- If the law in play pins 2.0 or 2.1 (508, AODA, Title II, WAD today), report against that version; 2.2-only failures are listed apart, not as failures of the legal target. synthesis
- Mobile apps and documents: the target is not only the web criteria: EN 301 549 clauses 10-11, or Title II / 508 wording; say when only web-style checks ran. [EN4]
- Story checks can feed a statement or audit: criteria checked and their results, pages and states incl. all process steps, method (manual, tool, AT, versions), date, known limitations and non-accessible parts. [ST] [MON]
- If the story touches them: statement, its link and feedback route still work and are true. [ST] [GAZ]
- Disproportionate burden, undue burden, fundamental alteration, "not feasible", microenterprise and other exemptions are the organisation's documented decisions. The tester reports the failure and cites a recorded exemption; never grants or infers one. [EAA] [S508]

## What a tester may not conclude
- Story results are not conformance, which is per full page and complete process at a whole level. [W]
- A conformance claim is optional and made by the author; if made it carries date, version, level, pages covered and technologies relied on. [W]
- Compliance status in an EU statement is the public sector body's, from self-assessment or third party; monitoring is the Member State's; checking service compliance under the EAA belongs to authorities. [ST] [WAD] [EAA]
- A sample is no whole-site or app claim. In-depth monitoring verifies all requirements on a defined page sample; simplified monitoring only detects non-compliance. [MON]
- EN 301 549 conformance means all applicable requirements; Annex C tests are sufficient, not the only way. [EN4]
- Meeting WCAG alone does not ensure presumption under the WAD. [EC]
- The reader reports: per criterion held / broken / not measured / not applicable, for named pages, states, method and target version and level, and where the target came from; no "compliant", "conformant" or "legal". synthesis

## Trail
- WebSearch: EN 301 549 V4.1.1 publication and OJ citation (2 queries); Accessible Canada amendment; AHRC guidelines; India rule 15; Israel IS 5568. synthesis
- fetched (all 200): every URL under Sources, plus the listings [P] + canada/ australia/ israel/ japan/ india/ brazil/ https://www.w3.org/WAI/policies/
- fetched, not relied on: https://digital-strategy.ec.europa.eu/en/policies/latest-changes-accessibility-standard
- Dates checked twice: US Title II (ada.gov and Federal Register); Canada (ESDC summary and the Gazette's 24/36 months from registration). [ADA] [FR] [CAS] [GAZ]
- Refused or failed: AHRC guidelines page, release and docx (403) https://humanrights.gov.au/sites/default/files/document/publication/Guidelines-on-equal-access-to-digital-goods-and-services.docx
- Failed: Canada Act text (403; regulations read instead) https://laws-lois.justice.gc.ca/eng/acts/A-0.6/
- Failed: India official gazette (no connection; mirror used) https://egazette.gov.in/WriteReadData/2023/247515.pdf
- Failed: AODA regulation text (script-only page; official how-to used) https://www.ontario.ca/laws/regulation/110191

## Not done
- National laws transposing EAA and WAD; US state laws; Japan, Israel official texts (W3C summaries only); Australia Commission guidance; all other jurisdictions. synthesis
- EN 301 549 requirements one by one; Annex ZA/ZB tables; ISO 40500 itself; WCAG2ICT body; Title II rule text; Accessible Canada Act text; India IS 17802 itself. synthesis
- No direct OJ search for a V4.1.1 citation. synthesis

## Added by the Lead (24.12.2026, one target read after the page writer's snag)

Source fetched by `curl`: https://www.w3.org/TR/WCAG22/ , success criterion 2.2.1 (anchor `timing-adjustable`).
- WCAG 2.2, 2.2.1 Timing Adjustable, Level A: for each time limit set by the content, at least one holds: the user can turn the limit off before meeting it; or adjust it before meeting it over a range of at least ten times the default; or is warned before time expires and given "at least 20 seconds to extend the time limit with a simple action", and may extend it at least ten times. Exceptions named there: a real-time event with no alternative (an auction), a limit that is essential, a limit longer than 20 hours.
- For a tester of one story (synthesis): a step that expires (a session, a held booking, a code) is walked at a slow pace; the check is whether the person is warned and can extend or switch the limit off, or the limit is one of the exceptions.
