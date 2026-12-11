# t-10114PKP digest: accessibility and localization testing for one story

For the NFR pages goal (forge/specs/20261211-nfr-pages-plan.md, W-504PKP). Claims cite source keys resolved to URLs in Sources. "by summary" = talk read only by its public summary (transcript behind a login).

Catalogue: 23 searches (Trail); hits are AI-centred, none a tester's how-to. Four talks touch accessibility (G1-G4, by summary); none touches localization testing.

## A. Accessibility

### A1. What a tester agent does at each depth (one story)
- Quick look: run the W3C Easy Checks items that the story's screen touches -- page title, alt text, headings, contrast, keyboard focus visible, page language, zoom, labels, required fields [W1, W2]. Easy Checks are "quick and easy, rather than definitive"; a page can pass them and still have serious barriers [W1]. One automated scan of the changed view is cheap [GOV1].
- Manual check: keyboard-only walk of the story's flow, link text, contrast, alt text, label association [GOV1]; browser accessibility inspectors and Accessibility Insights [GOV1, PW1]; a short screen-reader pass with basic commands [GOV1, TP1]. Test the whole process, not one screen: conformance is per full page (responsive variants included) and per complete process [W4, W3 step 3.3].
- Test cases: one per WCAG success criterion the change can affect, each a "testable statement" [W3 step 4.1]; cover the default path and error branches, with repeatable actions [W3 step 3.3].
- Autotests: axe-core via Playwright `@axe-core/playwright`, scoped with `withTags` to the agreed WCAG level; known issues handled by snapshot of existing violations rather than `exclude()` (which silences every rule on the subtree) [PW1]. Scan only after the page reaches the state under test [PW1].
- Talks (by summary): short list -- semantic HTML, ARIA only where native semantics fall short, keyboard, clear labels; manual testing stays mandatory [G1]. Missing `aria-live` means no screen-reader announcement [G2]. WCAG 2.2 used for target size and focus traps [G3]; semantics come before agent tooling [G4].

### A2. Where the norm comes from; what a vague wish is
- First the project: its stated conformance target (level) and its accessibility support baseline -- which browsers and assistive technologies must work; WCAG-EM makes both explicit scope steps agreed with the commissioner [W3 steps 1.2, 1.3]. The product team's own support list is the starting point [W3 step 1.3].
- Then law and standard: UK public services must meet WCAG 2.2 AA at minimum, or may break the law [GOV1]; the EU European Accessibility Act covers listed products and services [EU1]. WCAG itself advises against requiring AAA for whole sites [W4].
- Vague wish: "accessible", "screen-reader friendly", "usable by everyone" with no level, no criterion and no AT baseline; also an aggregate score as a target -- WCAG-EM says scores "can be misleading" and WCAG has no rating scheme [W3 step 5.4]. A vague wish is recorded as not measurable and asked once, not silently replaced (light-factory default, BOOT "every form is a default").

### A3. Hard safety boundaries
- No conformance claim for a page, site or product from a story-level sample: claims "cannot be made for entire websites" from a subset [W3]; a public statement needs every methodology requirement met [W3 step 5.3].
- Tools "can not determine accessibility" [W5]: a green scan is never reported as "accessible".
- Do not add an overlay or auto-fix widget as a remedy [OV1]; do not add ARIA as a quick fix -- "No ARIA is better than Bad ARIA" [APG1].
- Testing with disabled users goes through the project's user research, not the tester agent [GOV1]; the agent does not simulate their verdict [TP1].
- Autotest exclusions or disabled rules hide defects; list each in the report [PW1].

### A4. Tools and positive control
- Tools: axe-core (claims "zero false positives" and about 57% of WCAG issues on average) [AX1]; WAVE, ARC Toolkit, Siteimprove [GOV1]; Accessibility Insights for manual walk-throughs [PW1]; screen readers NVDA, JAWS, VoiceOver [TP1].
- Measured limits: GDS seeded 143 barriers; 29% missed by all 10 tools; best single tool 37-41% [GDS1]. Deque: axe found 57.38% of issues by volume over 13,000+ pages/states [DQ1]. Different metrics; not compared.
- Positive control: first see the tool fire on a known-bad page -- the W3C Before-After Demo's inaccessible version [W1, BAD1], or a page like GDS's audit page [GDS1]; locally, seed one known violation (an image without alt) in a fixture, confirm the scan reports it, remove it. For a screen reader, hear a known element announced before judging the changed one.

### A5. What the report says
- Met: criterion checked and true on the story's views and process. Violated: with element, criterion, steps to reproduce, severity, screenshot [W3 step 5.1 note]. Not measured: axe `incomplete` ("needs review") items, criteria outside tool reach, AT combinations not in the baseline [AX2, W5]. "Not present" is allowed for criteria with no related content [W3 step 4.1].
- Limits stated: scope (views, process), conformance target, AT baseline, tools and versions, exclusions [W3 step 5.1, PW1]; that automated coverage is partial [GDS1, AX1].

### A6. Common tester mistakes
- Zero violations read as "accessible" [W5, GDS1]. Scanning one screen instead of the process [W3, W4]. Scanning before the dynamic state renders [PW1]. Wide `exclude()` [PW1]. Score as verdict [W3]. ARIA added where native HTML works [APG1, G1]. A sighted tester's screen-reader run treated as user experience [TP1]. Overlay recommended as fix [OV1].

## B. Localization (with internationalization)

### B1. What a tester agent does at each depth (one story)
- Quick look: switch the app to a pseudo-locale or a long target language and scan the story's screens for untranslated text, truncation, broken layout and raw keys such as `auth.login.title` [MS1, AN1, DEV1]; check dates, numbers and currency on the screen in one non-default locale [MS3, DEV1].
- Manual check: pseudotranslation with expansion (+40% heuristic for English source, real cases up to 200-400%) and delimiters exposing truncation and concatenation [MS1]; pseudo-mirroring for RTL; non-Latin and accented input, sorting, case mapping, font fallback ("tofu"), time zones and DST; German and Arabic/Hebrew as pilot languages [MS3].
- Test cases: per locale the project supports -- functional parity, visual validation, formats, plural forms per CLDR categories (zero, one, two, few, many, other) [MS2, CL1], placeholders intact [DEV1], gender/formality variants where the product has them [DEV1].
- Autotests: run the existing suite on each localized build to check functional parity -- "efficient" when tests are globalized [MS2]; Playwright `locale` and `timezoneId` emulate browser locale per test [PW2]; Android debug builds enable pseudolocales (`pseudoLocalesEnabled`) [AN1].
- Talks: no catalogue talk on localization testing (Trail).

### B2. Where the norm comes from; what a vague wish is
- First the project: the list of supported locales and variants, its style guide and terminology [MS2 linguistic aspects]; market-specific facts such as support contacts [MS2].
- Then standards: CLDR plural categories [CL1]; locale conventions for numbers, currency, dates, calendars, addresses [MS3]; W3C quick tips -- UTF-8, declared language, `dir="rtl"`, local formats in forms, care with composed sentences [W6]; reserved pseudo-locale tags (qps-*, en-XA, en-XB) [MS1].
- Vague wish: "multilingual", "translated properly", "works internationally" with no locale list, no reference translation and no glossary -- recorded as not measurable and asked once (light-factory default).

### B3. Hard safety boundaries
- Linguistic correctness is judged by native, ideally in-country, reviewers [MS2]; the agent reports suspected translation errors, never certifies a translation.
- Legal and regulatory fit of localized content (licence, documentation, encryption) is a named risk area [MS2]: flag, do not judge.
- Changing device language changes the whole OS, not only the app [AP1]: prefer per-app or emulated locale on a shared or real device.
- No write to translation files or a translation system without the person's word (BOOT: the factory stops before any outward write).
- Never use a real locale tag as a pseudo-locale: Microsoft's tk-TM collision caused many bugs [MS1].

### B4. Tools and positive control
- Tools: pseudotranslation (Multilingual App Toolkit and others), Windows pseudo-locales qps-ploc/qps-plocm/qps-ploca, ICU en-XA/en-XB [MS1]; Android pseudolocales [AN1]; Xcode scheme App Language/Region [AP1]; Playwright locale emulation [PW2].
- Positive control: pseudotranslation itself marks un-externalized text -- untranslated strings "are readily apparent" [MS1], "un-pseudolocalized text points to untranslatable messages" [AN1]; before reporting "no hard-coded strings", confirm the pseudo build actually transformed a known string. Before reporting "formats correct", confirm the locale switch took effect (e.g. a known date renders in the target format).

### B5. What the report says
- Met / violated per locale and per area: functional, visual, linguistic, other risk areas [MS2]. Not measured: locales not run, linguistic accuracy without a native reviewer [MS2], issues pseudo cannot reach -- a real translation longer than the simulated growth [MS1].
- Limits stated: locales and builds used, pseudo vs real translation, reviewer type, environment (OS language, emulation) [MS2, AP1].

### B6. Common tester mistakes
- Pseudo treated as complete: it "isn't a complete replacement" for real translations [MS1]. One or two languages taken as covering all [MS3]. Plurals checked only as one/other [CL1, DEV1]. Concatenation missed [MS1, W6]. Text checked, formats/sorting/time zones not [MS3]. Literal translation passed without cultural review [MS2]. OS language changed on a shared device [AP1].

## Sources
Catalogue (by summary; transcripts gated):
- G1 https://giftsofprometheus.com/talks/the-cost-of-accessibility-in-ai
- G2 https://giftsofprometheus.com/talks/the-design-code-roundtrip-that-isn-t
- G3 https://giftsofprometheus.com/talks/local-agentic-theory-for-mobile-games-shafik-quoraishee-joanne-song-the-new-york-times
- G4 https://giftsofprometheus.com/talks/the-agent-ready-web-simplify-user-actions-with-webmcp

Open sources:
- W1 https://www.w3.org/WAI/test-evaluate/preliminary/ (full)
- W2 https://www.w3.org/WAI/test-evaluate/easy-checks/ (headings)
- W3 https://www.w3.org/TR/WCAG-EM/ (key steps)
- W4 https://www.w3.org/WAI/WCAG22/Understanding/conformance (part)
- W5 https://www.w3.org/WAI/test-evaluate/tools/selecting/ (part)
- W6 https://www.w3.org/International/quicktips/ (full)
- BAD1 https://www.w3.org/WAI/demos/bad/ (overview)
- APG1 https://www.w3.org/WAI/ARIA/apg/practices/read-me-first/ (part)
- GOV1 https://www.gov.uk/service-manual/helping-people-to-use-your-service/testing-for-accessibility (full)
- GDS1 https://accessibility.blog.gov.uk/2017/02/24/what-we-found-when-we-tested-tools-on-the-worlds-least-accessible-webpage/ (full)
- DQ1 https://www.deque.com/automated-accessibility-testing-coverage/ (part)
- AX1 https://raw.githubusercontent.com/dequelabs/axe-core/develop/README.md (part)
- AX2 https://raw.githubusercontent.com/dequelabs/axe-core/develop/doc/API.md (part)
- PW1 https://playwright.dev/docs/accessibility-testing (full)
- PW2 https://playwright.dev/docs/emulation (part)
- TP1 https://www.tpgi.com/basic-screen-reader-commands-for-accessibility-testing/ (part)
- OV1 https://overlayfactsheet.com/en/ (part)
- EU1 https://commission.europa.eu/strategy-and-policy/policies/justice-and-fundamental-rights/disability/union-equality-strategy-rights-persons-disabilities-2021-2030/european-accessibility-act_en (part)
- MS1 https://learn.microsoft.com/en-us/globalization/methodology/pseudolocalization (full)
- MS2 https://learn.microsoft.com/en-us/globalization/testing/localization-testing (full)
- MS3 https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-internationalization-testing (full)
- AN1 https://developer.android.com/guide/topics/resources/pseudolocales (part)
- AP1 https://developer.apple.com/documentation/xcode/testing-localizations-when-running-your-app.md (full)
- CL1 https://cldr.unicode.org/index/cldr-spec/plural-rules (part)
- DEV1 https://dev.to/anton_antonov/i18n-testing-a-practical-guide-for-qa-engineers-f7h (full, practitioner blog)

## Trail
- WebFetch refused (DNS) giftsofprometheus.com and www.w3.org; curl through the proxy reached every host. Text extracted from dl/ by bin/main.py under `python3 -I`.
- Catalogue talk search (`/?q=`): accessibility 18 hits, a11y 0, screen reader 12, WCAG 1, localization 3, i18n 0, multilingual 13, translation 29, RTL 1, axe 1, Playwright 23, UI testing 23, visual testing 21; Russian queries (transliterated): dostupnost 87, skrinrider 1, lokalizatsiya 2, internatsionalizatsiya 0, perevod interfeysa 17, multiyazychn 1, mnogoyazychn 3, inklyuzivn 0, lyudey s invalidnostyu 0, testirovanie 509. Zero-hit queries are valid negatives: the same form returned hits for "accessibility". Localization hits are off-topic.
- Catalogue `/articles?q=`: the parameter is ignored (same 20 articles for every query), so no claim about articles.
- Talks opened: G1-G4, ai-engineering-without-borders (off-topic).
- WebSearch: "localization testing checklist common mistakes truncation concatenation plural rules pseudo-localization guide" -- led to MS2, MS3, DEV1; vendor results (Lokalise, QAwerk, QATestLab) seen by snippet only, not cited.