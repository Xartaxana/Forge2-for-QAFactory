# t-10957SDF: accessibility and localization testing for one change or story

Second pass over forge/specs/recon/20261211-t-10114PKP-...-accessibility-localization.md. All fetched 2026-12-24.
Every line without `synthesis` rests on the URL or [KEY] it carries (keys are defined under Sources). Web was reachable.
Changes since the first pass:
- WCAG-EM is now 2.0 (W3C Group Note 23 July 2026) at /TR/WCAG-EM/; 1.0 (10 July 2014) is at its dated URL.
- Microsoft localization testing page moved to .../how-to-perform-localization-testing.
- ISTQB has a Digital Accessibility Testing syllabus (CT-DAT v1.0).

# ACCESSIBILITY

## Sources
- [WCAG] https://www.w3.org/TR/WCAG22/ -- Recommendation 12 Dec 2024; read conformance 5.2, SC 1.4.3, 1.4.4, 1.4.10, 2.1.2, 2.4.3, 2.5.8, 4.1.2
- [EM2] https://www.w3.org/TR/WCAG-EM/ -- WCAG-EM 2.0; scope steps, sampling, step 4, step 5, claims
- [EM1] https://www.w3.org/TR/2014/NOTE-WCAG-EM-20140710/ -- WCAG-EM 1.0; step list, claims paragraph
- [EASY] https://www.w3.org/WAI/test-evaluate/easy-checks/ -- Easy Checks (marked [Draft], updated 21 Mar 2024); whole
- https://www.w3.org/WAI/standards-guidelines/act/ and .../act/rules/ -- ACT overview and rule list
- [DAT] https://istqb.org/wp-content/uploads/2026/11/ISTQB_CT-DAT_Syllabus_GA_v1.0.pdf -- section 3.2
- [UT] https://istqb.org/wp-content/uploads/2024/11/ISTQB-CT-UT_Syllabus_v1.0_2018.pdf -- section 1.2.3
- [ISO] https://iso25000.com/en/iso-25000-standards/iso-25010 -- ISO/IEC 25010 summary (secondary; iso.org refused)
- [GDS] https://accessibility.blog.gov.uk/2017/02/24/what-we-found-when-we-tested-tools-on-the-worlds-least-accessible-webpage/ -- GDS tool audit (2017)
- [AUDIT] https://alphagov.github.io/accessibility-tool-audit/ -- the audit's result tables (updated 13 Apr 2018)
- [DEQUE] https://www.deque.com/automated-accessibility-coverage-report/ -- vendor coverage study
- [MILLION] https://webaim.org/projects/million/ (Feb 2026), https://webaim.org/techniques/keyboard/
- [GOV] https://www.gov.uk/service-manual/helping-people-to-use-your-service/testing-for-accessibility
- [PW] https://playwright.dev/docs/accessibility-testing
- [BAD] https://www.w3.org/WAI/demos/bad/ ; https://www.w3.org/WAI/ARIA/apg/practices/read-me-first/
- [VIS] https://vispero.com/resources/basic-screen-reader-commands-for-accessibility-testing/

## Practices worth carrying
1. Name the target first: level A, AA or AAA; each level includes those below. https://www.w3.org/TR/WCAG22/
2. Name the accessibility support baseline: browsers and assistive technologies that must work. https://www.w3.org/TR/WCAG-EM/
3. Test every step of the process the change sits in; one failing page breaks conformance of the series. https://www.w3.org/TR/WCAG22/
4. Test each responsive variant; a full page includes them. https://www.w3.org/TR/WCAG22/
5. Include form entry, dialogs, confirmations, error messages and other feedback, on default and branch paths. https://www.w3.org/TR/WCAG-EM/
6. Keyboard only: reach and operate every interactive element (Tab, Shift+Tab, Enter, arrows); focus order logical. https://istqb.org/wp-content/uploads/2026/11/ISTQB_CT-DAT_Syllabus_GA_v1.0.pdf
7. Focus must be visible; non-interactive things must not take focus; no tabindex of 1 or more; watch modals for traps. https://webaim.org/techniques/keyboard/
8. Text contrast at least 4.5:1, large text 3:1 (SC 1.4.3, AA); measure, do not eyeball (`synthesis` on measuring). https://www.w3.org/TR/WCAG22/
9. Text resizes to 200% without loss (1.4.4); vertical content reflows at 320 CSS px wide without two-way scroll (1.4.10, with exceptions). https://www.w3.org/TR/WCAG22/
10. Pointer targets at least 24x24 CSS px, with listed exceptions such as spacing (2.5.8, AA, new in 2.2). https://www.w3.org/TR/WCAG22/
11. Every control has a programmatic name and role; states and values are settable and changes notified (4.1.2). https://www.w3.org/TR/WCAG22/
12. Prefer native elements; "No ARIA is better than Bad ARIA"; a role is a promise of keyboard behaviour. https://www.w3.org/WAI/ARIA/apg/practices/read-me-first/
13. Screen reader pass: content read out logically, controls announced correctly, task completable. https://istqb.org/wp-content/uploads/2026/11/ISTQB_CT-DAT_Syllabus_GA_v1.0.pdf
14. Combine automated, manual and assistive-technology activities; "Automated results therefore provide evidence, not proof". https://istqb.org/wp-content/uploads/2026/11/ISTQB_CT-DAT_Syllabus_GA_v1.0.pdf
15. Wait for the state under test before scanning; scope the scan to the changed part with include(). https://playwright.dev/docs/accessibility-testing
16. Known issues: snapshot them; exclude() drops the element and all descendants, so it hides new defects. https://playwright.dev/docs/accessibility-testing
17. No score as verdict: "aggregated scores can be misleading"; WCAG has no rating scheme. https://www.w3.org/TR/WCAG-EM/
18. Name third-party content separately; the product does not control it. https://www.w3.org/TR/WCAG-EM/

## The four depths (one story)
Choice per depth is `synthesis`; actions are sourced.
- Quick look: the Easy Checks that the screen touches: alt text, page title, headings, contrast, skip link, visible focus, page language, zoom; captions, transcript, audio description for media; labels and required fields for forms. They are "quick and easy, rather than exhaustive". [EASY]
  Add one automated scan of the changed state (`synthesis`). [PW]
- Manual check: keyboard-only walk of the whole flow (order, visibility, traps); zoom/reflow; headings, lists, landmarks, ARIA in the markup; labels and error messages programmatically tied to fields; screen-reader pass on the flow. [DAT]
  Screen-reader basics for NVDA, JAWS, Narrator, VoiceOver (article dated 2016): [VIS]
  Accessibility Insights for Web walks a manual assessment. [PW]
- Written test cases: one per success criterion the change can affect, naming page/state, steps (input method, assistive technology, zoom), expected result. Case shape `synthesis`; evaluate per criterion per sample: [EM2]
  ACT rules give ready testable rules (e.g. "Button has non-empty accessible name"); they are informative, not required for conformance. [ACT]
- Autotests: axe via @axe-core/playwright; withTags(['wcag2a','wcag2aa','wcag21a','wcag21aa']) for A/AA; assert violations empty. [PW]
  The example tag list on that page has no 2.2 tag; check which tags the project's axe version has for 2.2 (`synthesis`).
  Also assert keyboard operation and focus position in e2e tests (`synthesis`).

## Where the norm comes from
1. The project: its named level, its support baseline, any extra requirements (WCAG-EM makes these scope steps agreed with the commissioner). [EM2]
2. Law that applies to the product: UK public services need WCAG 2.2 AA at minimum, else "you may be breaking the law". [GOV]
3. Candidate public standard, offered to the person, not assumed: WCAG 2.2 AA. ISTQB recommends AA (syllabus of 2018, older WCAG). [UT]
- AAA is not recommended as a general policy for entire sites. [WCAG]
- Quality model: ISO/IEC 25010:2023 puts Inclusivity ("people of various backgrounds (such as ... ages, abilities, cultures, ethnicities, languages, ...)") and User assistance under Interaction Capability (formerly usability). It gives no pass level. [ISO]
- A wish like "accessible" with no level and no baseline is not a norm: ask once, record as not measured (`synthesis`).

## Positive control
- Run the tool first on the "Before" (inaccessible) pages of the W3C Before-After Demo and see it report; the demo targets WCAG 2.0 and does not cover every barrier. [BAD]
- Locally (`synthesis`): seed one known break of the kind claimed (image with no alt; unnamed button; grey-on-white text), run the same config, scope and state, see it fail, remove it.
- One control per rule family relied on; a scan that reports on alt says nothing on whether contrast ran (`synthesis`). Check axe's "incomplete" results too (`from memory, not verified`).
- Screen reader (`synthesis`): hear a known labelled control announced before judging the changed one. Keyboard: confirm focus moves on a known page.

## Limits that need the person's word
- Assistive-technology testing by a tester "does not substitute for feedback from people with disabilities". [DAT]
- Accessibility evaluation in ISTQB's usability sense addresses direct interaction of users with disabilities with the product. [UT]
- Do not design decisions only on your own screen-reader test: you do not experience it as a daily user does. [VIS]
- Meaning, logical order, task flow need human judgment. [DAT]
- Recruiting users who use assistive technology and ordering an audit are the project's acts. [GOV]
- `synthesis`: the agent may say "suspected: alt text does not convey purpose / order seems illogical"; it may not certify ease of use for a disabled person, legal compliance, or conformance. An agent that cannot run a real screen reader says so: an accessibility-tree read is not a screen-reader pass.

## False conclusions to avoid
- "WCAG compliant" from one story: conformance is per full page and complete process at a whole level. [WCAG]
- Site or product claim from a sample: "cannot be made for entire websites based upon the evaluation of a selected sub-set". [EM2] (1.0 says the same: [EM1])
- "Passes Easy Checks, so accessible": a page can pass "yet still have significant accessibility barriers". [EASY]
- "Scan is clean, so accessible". Figures, different metrics, do not compare:
  - GDS: 143 seeded barriers, 29% "weren't picked up by any of the 10 tools" (re-fetched twice); best tool 37% on errors and warnings, 41% with manual prompts. [GDS]
  - Audit table, later: best 40% (SortSite) on errors/warnings, 50% with potential issues (FAE); disagrees with the post because updated later. [AUDIT]
  - Deque (vendor of axe): 57.38% of issues by volume, 294,958 issues, 13,000+ pages/states, first-time audits (re-verified by a second fetch). [DEQUE]
  - WebAIM: 95.9% of one million home pages had detected WCAG 2 failures; "Absence of detected errors does not indicate that a page is accessible or conformant". [MILLION]
- "The score went up, so it is better". [EM2]
- "Keyboard works, so the screen reader works" (`synthesis`).
- Honest report line (`synthesis`): per criterion held / broken / not measured (why) / not applicable (why), with pages and states, level, browser, assistive technology and version, tool and ruleset, exclusions.
  e.g. "2.1.1, 2.4.3 held on checkout steps 1-3, Chrome, keyboard; 1.4.3 broken on the error text; screen reader not measured: none on this machine. This is not a conformance statement."
  WCAG-EM's reporting step asks to document scope, target, baseline and outcomes. [EM2]

# LOCALIZATION (with internationalization)

## Sources
- [PSEUDO] https://learn.microsoft.com/en-us/globalization/methodology/pseudolocalization -- whole
- [LOC] https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-localization-testing -- whole
- [I18N] https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-internationalization-testing -- checklist, pilot languages
- [AND] https://developer.android.com/guide/topics/resources/pseudolocales
- https://developer.apple.com/tutorials/data/documentation/xcode/testing-localizations-when-running-your-app.json -- data of the Xcode testing page
- [CLDR] https://cldr.unicode.org/index/cldr-spec/plural-rules
- [CHART] https://www.unicode.org/cldr/charts/latest/supplemental/language_plural_rules.html (redirects to charts/49)
- [UTS35] https://unicode.org/reports/tr35/tr35-numbers.html -- plural and number-format sections
- [QT] https://www.w3.org/International/quicktips/
- https://www.w3.org/International/articles/composite-messages/
- https://www.w3.org/International/articles/article-text-size
- https://www.w3.org/International/articles/inline-bidi-markup/uba-basics
- [MDNPR] https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/PluralRules
- [MDNDT] https://developer.mozilla.org/en-US/docs/Web/JavaScript/Reference/Global_Objects/Intl/DateTimeFormat
- [EMU] https://playwright.dev/docs/emulation
- [GAME] https://istqb.org/wp-content/uploads/2024/11/ISTQB_CT_GaMe_Syllabus_v1.0.1_LtrKuyi.pdf -- ch. 7, games only

## Practices worth carrying
1. Get the supported locales first; test functional parity, visual, linguistic and other risk areas (market features, legal, local contacts) as separate things. https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-localization-testing
2. Internationalization testing comes before localization testing; pseudolocalization finds much of it without a translation. https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-localization-testing
3. Pseudo text: accented/other-script letters, longer strings, start/end delimiters, string ids. Unchanged text = not exposed to translation; missing end delimiter = truncation; split delimiters = concatenation. https://learn.microsoft.com/en-us/globalization/methodology/pseudolocalization
4. Test the pseudo build as a real language: function and visuals. https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-internationalization-testing
5. For English source, lengthen by 40% as a heuristic; real cases reach 200-400%, short strings grow most. https://learn.microsoft.com/en-us/globalization/methodology/pseudolocalization
6. Expected expansion by source length (IBM figures quoted by W3C): up to 10 chars 200-300%, 11-20 180-200%, over 70 130%. https://www.w3.org/International/articles/article-text-size
7. No sentences assembled from fragments: word order, gender and agreement differ; variables must be reorderable. https://www.w3.org/International/articles/composite-messages/
8. Plurals by CLDR category, not one/other: zero, one, two, few, many, other; CLDR 49 cardinals: en one/other; ar all six; pl and ru one/few/many/other; fr one/many/other; ja other. https://www.unicode.org/cldr/charts/latest/supplemental/language_plural_rules.html
9. Pick numbers per category, include teens, last-digit cases and fractions (1 and 1.0 may differ). https://cldr.unicode.org/index/cldr-spec/plural-rules
10. Formats: dates, times, numbers, currency, names, addresses, phone numbers, paper size, units follow the target market. https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-internationalization-testing
11. Sorting, comparison, search and case mapping per locale; Turkish dotted/dotless I is the classic case. https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-internationalization-testing
12. Enter, store, display and read back data in any script, including IME input; no tofu; files with regional delimiters or formats still interoperate. https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-internationalization-testing
13. Data written under one app language reads under the others. https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-internationalization-testing
14. UTF-8 for pages, forms and storage; declare language; dir="rtl" on html for right-to-left pages. https://www.w3.org/International/quicktips/
15. Check mixed-direction text (an LTR name inside RTL text and the reverse): order depends on base direction. https://www.w3.org/International/articles/inline-bidi-markup/uba-basics
16. Right-to-left: pseudo-mirroring verifies mirroring. https://learn.microsoft.com/en-us/globalization/testing/how-to-perform-internationalization-testing
17. Never use a real locale as the pseudo one (Microsoft's tk-TM later became real and broke builds); private-use subtags qaa-qtz exist. https://learn.microsoft.com/en-us/globalization/methodology/pseudolocalization
18. Changing the language of a simulated or physical Apple device changes the whole OS; prefer the run scheme's App Language and Region (preference `synthesis`). https://developer.apple.com/tutorials/data/documentation/xcode/testing-localizations-when-running-your-app.json

## The four depths (one story)
Depth choice is `synthesis`; actions are sourced.
- Quick look: run the story's screens in a pseudolocale (or a longer supported language); look for untranslated text, clipping, split messages. [AND]
  Plus one non-default locale: does the date and number on screen follow it (`synthesis`).
- Manual check: walk the flow in pseudo (expansion, hard-coded strings, concatenation), then mirrored; type non-Latin and accented text and read it back; check formats, sort order, search; plural messages with counts per category; error and empty states. [I18N]
  Android: en-XA (accents, expansion, brackets) and ar-XB (right-to-left); enabled per app by pseudoLocalesEnabled, then chosen in device settings. [AND]
  Windows has three pseudo locales for format testing even without pseudotranslation. [PSEUDO]
- Written test cases: per supported locale in scope: parity, visual, formats, plurals, sorting, input; linguistic items go to a reviewer. [LOC]
  Plural case rows: one count per CLDR category of that locale (`synthesis`, from) [CLDR]
  Time zone and daylight-saving rows: see test-design.md (below).
- Autotests: run the existing suite on localized builds; efficient if the tests are themselves globalized (no dependence on English text). [LOC]
  Playwright: locale and timezoneId per test or context (browser side only, not the server). [EMU]
  Expected formats and categories can be computed with Intl ([MDNPR] [MDNDT]) but do not compute the oracle with the library the product uses (`synthesis`; test-design.md says so for time).
  Lint for hard-coded strings and missing or broken placeholders per locale file (`synthesis`).

## Where the norm comes from
1. The project: supported locales and variants, style guide, terminology (linguistic aspects name both). [LOC]
2. Public data and guidance as candidates: CLDR for plural categories and formats ([UTS35]), W3C quick tips ([QT]), OS conventions and user settings ([I18N]).
- Platforms may ship different CLDR versions, so exact output can differ; assert against the project's version (`synthesis`).
- "Multilingual" or "translated properly" with no locale list or reference text: ask once, else not measured (`synthesis`).

## Positive control
- Pseudo: untranslated resources "are readily apparent". Before "no hard-coded strings", see a known externalized string transformed in this build (`synthesis` on the order). [PSEUDO]
- Seed one hard-coded literal or a fixed narrow container in a local copy, see the check flag it, revert (`synthesis`).
- Locale switch: before "formats correct", see a value whose form differs between locales change (day > 12 date, 1234.5) (`synthesis`).
- Plural test: show that a count in "few" or "many" reaches a different string from "other" for a locale that has them (`synthesis`).

## Limits that need the person's word
- Linguistic validation "should be performed by native speakers", in-country reviewers highly recommended; it covers grammar, meaning, context, tone, terminology, cultural fit. [LOC]
- Cultural appropriateness, political sensitivity and legal compliance (licence, documentation, encryption) are risk areas: flag, do not judge (flag/judge split `synthesis`). [LOC]
- Localization testing is not linguistic testing (games syllabus). [GAME]
- `synthesis`: the agent reports "suspected mistranslation" with the string and context; never certifies a translation; writing to translation files or systems needs the person's word.

## False conclusions to avoid
- "Pseudo is clean, so localization is fine": it "isn't a complete replacement for validating the translated application" and misses translations longer than its growth factor. [PSEUDO] and [LOC]
- "German works, so every locale works": "localizing just one or two can't reveal every possible issue". [I18N]
- "40% room is enough": a heuristic only (re-verified by a second fetch; same page gives 200-400% extremes). [PSEUDO]
- "One/other plurals pass": see practice 8. [CHART]
- "Browser emulation shows the right date, so the product is right": it emulates the browser only (`synthesis` on server output). [EMU]
- "Strings are translated, so it is localized": formats, sorting, input, market features are separate. [LOC]
- No share figure for what automation catches in localization was found: quote none.
- Honest report line (`synthesis`): per locale and area (function, visual, formats, plurals, input, linguistic) held / broken / not measured (why) / not applicable (why); say pseudo or real translation, build, how the locale was set, who reviewed language.
  e.g. "en-XA, ar-XB on screens A-C: one hard-coded label (broken). de-DE formats held. pl plurals not measured: no pl strings. Translation quality not measured: no native reviewer."

# SHARED

## Overlap with shipped pages (point at these, do not restate)
- manual-pass.md: perception ("A thing present but not perceivable is a defect of the product", "too small to read", the background colour); "Type as a person types" with focus read after each key; "Stop at the first deviation"; "a separate positive control that really mutates"; evidence per verdict.
- report.md: "Never report \"no bugs\"", three outcomes, "Name the boundaries"; "nothing unknown is shown as passed".
- check-selection.md: "an unknown consequence stays unknown, never low"; "Enough for a check: a Then that fails when its hypothesis's defect is planted"; plan section "Non-functional wishes".
- test-design.md: "A technique earns its place by an occasion in the story"; dates and clock ("Whose time zone counts ... comes from the requirements"; a test "green only in the tester's zone and on today's date" is a mistake); "the expected time computed with the library the product uses"; rounding rules for money.
- test-data.md: "names beyond plain Latin letters", "length in characters is not length in bytes", "A list of known troublesome strings".
- None of the five names keyboard-only walks, screen readers, contrast ratios, locales, plurals or pseudolocales (keyword grep of check-selection, test-design, test-data; full read of report, manual-pass).

## Trail
WebSearch queries: "ISTQB syllabus accessibility testing and localization testing 2024 2025 usability testing syllabus internationalization portability pdf"; "ISTQB Game Testing syllabus localization testing pdf CT-GaMe; ISTQB CT-DAT digital accessibility testing syllabus pdf"; "ISTQB CT-DAT Digital Accessibility Testing syllabus v1 pdf wp-content uploads" (istqb.org only).

Fetched (curl; all 200):
- every URL listed under Sources above (CT-DAT via https://istqb.org/?sdm_process_download=1&download_id=10532)
- https://www.w3.org/WAI/test-evaluate/preliminary/
- https://www.w3.org/WAI/test-evaluate/tools/selecting/
- https://www.w3.org/WAI/WCAG22/Understanding/conformance
- https://quality.arc42.org/standards/iso-25010 ; https://quality.arc42.org/qualities/inclusivity
- https://istqb.org/certifications/certified-tester-digital-accessibility-testing/
- https://istqb.org/certifications/certified-tester-usability-testing-ct-ut/

Refused or failed:
- https://www.iso.org/standard/78176.html and iso.org/obp -- 403; the standard's text not read
- https://iso25000.com/index.php/en/iso-25000-standards/iso-25010 -- 409; the URL without index.php answered
- istqb.org/certifications/game-testing/ , .../digital-accessibility-testing/ -- 404
- istqb.org CTAL-TTA v4.0 certification page -- 404; no ISTQB general (non-game) localization text found

## Not done
- ISO/IEC 25010:2023 and 29119 primary text (paid / refused).
- CT-DAT read only around section 3.2; CT-GaMe v2.0 (seen in a search summary only) not read.
- Not re-fetched from the first pass, so not used: axe docs, EU Act page, overlayfactsheet, dev.to, talks.
- WCAG2ICT/WCAG2Mobile and native mobile tools (TalkBack, iOS VoiceOver) not researched.
- No tool was run; every positive control is a proposal, not tried.
