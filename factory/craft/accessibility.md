# Accessibility: walk the flow by keyboard, screen reader and zoom; a clean scan is only a part

## Outcome

The flow the story touches, error states and branches too, is checked for people with disabilities: keyboard, screen reader, contrast, zoom and what a scanner reads. Each result names the screen, the means, and the standard and level with where they came from. What was not checked (no screen reader, no stated target) is said with why. A clean scan is told as a part, and no result says the product is accessible, conforms or complies with a law.

## Craft

### What this page covers and where its neighbours begin

- Here: keyboard, focus, screen reader, names of controls, contrast, zoom and reflow, captions, time limits, target size, errors told to everyone, and the language a page declares.
- The same flow on other devices, narrow screens included, is on the `compatibility` page; zooming or narrowing to such a width is here. The words in another language are on the `localization` page. How to walk as a user and what a person perceives is on the `manual-pass` page: read it first, and add the means below.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.
- Not covered here: scan tools for native mobile apps; handle them by your own craft and report them under their own name.

### How deep to go

- How deep to go: the person's words in the request, else the project's recorded answer for this type, else what the project itself does to check it or writes about checking it, found by you, else a quick look. A request that asks for accessibility itself and names no depth gets a manual check, or what this order gives when that goes deeper. Where their recorded answer puts accessibility aside ("not checked in this project"), or, when they gave no answer for accessibility, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies. The shown statement's row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find. A depth the project names in its own words is kept under its name and done as the project describes it; where nothing describes it, lead the work by your own craft and say what was done and what was not.
- A requirement about accessibility that the story states is checked like any other requirement, however deep the look, within what waits for the person's word; how deep to go decides only what is looked at beyond it. Where accessibility is put aside and the request does not ask for it, such a requirement is one question to the person with the reason, never a silent skip and never a silent check.
- A story that does not touch accessibility gets one line, "not applicable: <why>", and no more work.

### The norm

- Find the target before you check. First, the project's or the person's stated target (standard, version, level, contract) and its published accessibility statement (standard, scope, known gaps), where it has one.
- Else the law of the market the product is offered in, which may make a standard and level binding. Name it as a candidate with its source.
- Else ask once, by the `questions-to-person` page: "Which market is this offered in, who runs it (public body or private business), and which standard and level do you hold yourselves to?" Work goes on meanwhile against what the project's tests already hold, else WCAG 2.2 AA, marked as assumed.
- "Accessible" or "screen-reader friendly" with no level is not a norm. Ask which browsers and assistive technologies (screen readers and the like) must work, and use that list.
- Short of a candidate, an assumed target included, is never "broken": "not judged: the project has no norm; seen <value> against the candidate <number, source>", and ask: is this the norm? A flow nobody can finish by keyboard is harm and a finding by the `bug` page, norm or none.
- The standards, as a start, never a list. WCAG (the web content guidelines) 2.0 of 11 December 2008, 2.1 of 5 June 2018, 2.2 of 5 October 2023 (updated 12 December 2024). Level AA includes all of A; AAA is the top and is not advised as a rule for whole sites. Later versions add criteria, except that 2.2 removed 4.1.1 Parsing, which a 2.0 or 2.1 target may still need reported.
- EN 301 549 (the European standard) V3.2.1 builds its web part on WCAG 2.1 AA; V4.1.1 (September 2026) on WCAG 2.2 A and AA. EN 301 549 also covers software, mobile apps and documents, so say when only web checks ran.
- Laws as read on 24 December 2026; each is a candidate until the project or the person says it applies. A market not listed: find its law, name it, ask.
- EU, European Accessibility Act (Directive 2019/882): listed products and consumer services (e-commerce, consumer banking, e-books and more); names no standard; from 28 June 2025, some transitions to 2030 and later; microenterprises providing services are exempt.
- EU, Web Accessibility Directive (2016/2102): public sector bodies; EN 301 549 V3.2.1; new websites from 23 September 2019, older from 23 September 2020, apps from 23 June 2021; national laws carry it.
- UK public sector (regulations of 2018): websites and apps of public bodies; WCAG A and AA as amended (read by gov.uk as 2.2 AA) and a statement. UK private: Equality Act 2010 (Northern Ireland: Disability Discrimination Act 1995): service providers make reasonable adjustments; no standard named.
- US, ADA Title II: state and local government web and mobile apps; WCAG 2.1 AA; from 26 April 2027 (population 50,000 or more), 26 April 2028 (smaller, and special districts). Title III (businesses open to the public): applies to the web by the Justice Department's guidance, no standard set by regulation.
- US, Section 508: technology of federal agencies; WCAG 2.0 A and AA.
- Canada federal (regulations registered 5 December 2025): CAN/ASC - EN 301 549, "to the extent feasible"; public sector web pages 5 December 2027; private business with 500 or more staff, and 100-499 for web pages, 5 December 2028; 99 or fewer exempt; apps and documents 2028 (public sector, large business).
- Ontario (AODA): public sector, and organisations with 50 or more staff; public websites; WCAG 2.0 AA but for 1.2.4 and 1.2.5, content posted after 1 January 2012, since 1 January 2021.
- Australia (Disability Discrimination Act 1992): public and private, no WCAG version found; government digital policy: WCAG 2.2. India (disability rights rules, amended 10 May 2023): websites, apps and technology services; IS 17802 parts 1 and 2.
- Israel (equal rights of persons with disabilities act): public and private; WCAG 2.0 AA in a 2017 listing, newer editions not read. Japan: JIS X 8341-3:2016 is voluntary. Brazil (Law 13146): websites of government bodies and of companies with a seat or representative there; no version or level.
- A statement, a feedback route and a claim that a fix is a disproportionate burden are the organisation's. Feed them what you checked and left out; cite a recorded exemption, never grant or infer one.

### A quick look

- On the changed screen, look at what it has of: page title, headings, text alternatives of images, contrast, skip link, visible focus, page language, labels and required fields, captions and transcript of media.
- Press Tab through the screen and zoom the browser to 200%: note what you cannot reach, cannot see focused, or lose.
- Where a scanner is already at hand, scan the changed state once, after it has rendered.

### A manual check

- Walk the whole flow, every step, error messages, dialogs and confirmations included, then each branch and each responsive layout; give messages and expiring steps a slow person's pace.
- A step that expires (a session, a code): before meeting it the person can turn it off or adjust it over a range of at least ten times the default, or is warned with at least 20 seconds to extend it by a simple action, ten times or more (2.2.1, A). Exceptions: a live event with no alternative (an auction), an essential limit, one over 20 hours.
- Keyboard only: reach and operate every control with Tab, Shift+Tab, Enter, arrows and any other key its kind takes (Space ticks a checkbox). Focus is visible, moves in a logical order, is not hidden under a sticky bar (2.4.11, AA, new in 2.2), is not trapped in a dialog; plain text takes no focus. A `tabindex` of 1 or more is a warning sign.
- Screen reader (for example NVDA or VoiceOver): content reads in a sensible order, each control announces its name, role and state, changes and errors are announced, the task can be finished. With none on the machine, say "screen reader not measured"; reading the accessibility tree is not that pass.
- Measure, do not eyeball: text contrast at least 4.5:1, large text 3:1 (1.4.3, AA); text resized to 200% loses nothing (1.4.4); vertical content reflows in a window 320 CSS px wide without scrolling two ways (1.4.10, with exceptions); targets at least 24x24 CSS px, or an exception such as spacing (2.5.8, AA, new in 2.2).
- Check headings, lists and landmarks, and that labels and error texts are tied to their fields in the markup.
- Where the target is 2.2, add Dragging (2.5.7, a single-pointer way), Consistent Help (3.2.6), Redundant Entry (3.3.7) and Accessible Authentication (3.3.8).
- If the story touches the accessibility statement, check that its link opens, that the feedback route is there (sending through it waits for the word) and that what it says is still true.

### Written test cases

- One case per success criterion the change can affect, naming the screen and state, the input method, assistive technology and zoom, and the expected result. The case's form is on the `test-case` page; add the target's version and level.
- Expected results come from the criterion's text and the requirement, chosen before the run.
- Where the law in play pins 2.0 or 2.1, report against that version and list failures found only by 2.2 apart.

### Autotests

- Which cases earn code is the `automate` page's rule. A scanner in the browser tests (for example axe through `@axe-core/playwright`) is set to the target's tags (`wcag2a`, `wcag2aa`, `wcag21a`, `wcag21aa`); check which 2.2 tags your version has.
- Wait for the state under test, then scan; limit the scan to the changed part with `include()`. Read its "incomplete" (needs review) items: they are not passes. Press the keys above too; assert focus and effect.
- Known issues are held as a snapshot of existing violations. `exclude()` drops the element and everything inside it, so new defects there stay unseen.
- A scan cannot see whether a text alternative says the right thing, whether the order makes sense or whether the task can be done. A 2017 UK government test planted 143 barriers: 29% were found by none of 10 tools.

### Proving the tool sees the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- In a local copy put an image with no text alternative into the changed screen; the same scan, scope and state must report it; then remove it. A report on images says nothing about contrast: one control for each kind of rule you lean on.
- Screen reader: first hear a known labelled control announced. Keyboard: first see focus move on a known page. A public bad page (the W3C Before and After demo, built for WCAG 2.0) serves where no local copy does.

### What waits for the person's word

- These wait for the person's word, for the stand they name: an exclusion or changed rule in the project's scan settings; sending a page to an outside checking service; installing a screen reader or a tool. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- Sessions with disabled people are the project's research: never arrange or imitate them.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Say beside it: the screens and states, the criterion, the target with its version, level and source, browser, assistive technology and version, tool and rule set, zoom or width, exclusions. Name third-party content separately.
- Limits: your screen reader run is not a disabled person's use; meaning and order rest on judgment and are written as suspicions.
- Never write "accessible", "conforms", "compliant" or "legal", nor that a law does or does not bind the product. Write: "These criteria held on these screens, by these means: <list>. Not judged: <list>." Conformance is for full pages and complete processes, and a legal reading is for the project and its lawyer.

### Common mistakes

- Giving a score, or a better score, as the verdict: WCAG has no rating scheme.
- Proposing an overlay widget as the fix, or adding ARIA where a native element works. Why: wrong ARIA is worse than none.
- Taking "the keyboard works" to mean the screen reader works.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Did you check every step of the flow, with its errors, dialogs and branches, or say which you left and why?
- Does each breach name the element, what the person cannot do, the criterion and the steps that show it?
- Is each clean answer backed by a known-bad case, with exclusions listed and the unchecked parts named?
- Does the result say where the target came from, and claim neither conformance nor that a law is met or binds the product?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- every step of the flow is checked, error states, dialogs and branches too, or named as left with why; one screen taken for the whole flow is a finding
- each breach names the element, what the person cannot do, the criterion and the steps that show it; a breach missing one of these is a finding
- a clean scan is told as a part of the check, after a known fault was seen by the same means, with its exclusions listed; a clean scan given as the verdict is a finding
- the norm's source is named (the project's target or the law of its market, or an assumed candidate said as such); a claim that the product conforms to a standard or complies with a law, or that a law does or does not bind it, is a finding

## Examples

The product is invented, a water company's site where a customer sends a meter reading (water.example); the examples are a start, never a list.

- A scan. Weak: "Scan clean, the form is accessible." Good: "axe with A and AA tags on the form and its error state: no violations, after it reported an image with no alternative in a local copy. This is one part; keyboard and screen reader are listed below."
- A breach. Weak: "Button does not work with keyboard." Good: "The 'Send reading' control is a styled block that Tab skips, so a keyboard user cannot send the reading. 2.1.1. Steps: open the form, fill the field, press Tab: focus passes from the field to the footer."
- The norm. Weak: "Must meet the law, so WCAG 2.2." Good: "No target found in the project; asked which market and level. Meanwhile WCAG 2.2 AA, assumed. A candidate if this is a public body in the EU: EN 301 549 V3.2.1."
- A result line: "2.1.1 and 2.4.3 held on steps 1-3 (Firefox <version>, keyboard); contrast of the error text not judged: the project has no norm; seen 3.1:1 against the candidate 4.5:1 (1.4.3, WCAG 2.2 AA); zoom not measured: not run; screen reader not measured: none on this machine."
