# Localization: check the flow in another language, script, format and time zone

## Outcome

The flow the story touches is checked outside its default language and region: translatable text, room for longer and right-to-left text, dates, numbers and other formats, plurals, sorting, input in other scripts and the time zone shown. The result names each locale (language and region), says real or test text, how the switch was confirmed, what each area gave and what was left with why. Wording is reported only as a suspicion for a native reader. What could not be checked is not measured, with what it needs.

## Craft

### What this page covers and where its neighbours begin

- Covered: languages, scripts, text direction, text growth, formats, plurals, sorting, search and letter case, untranslated text, input in other scripts, and how a time zone is shown. Internationalization (the product can take any language) is checked before localization (one language is done right), since much of it shows with no translation at all.
- Which moment is meant and clock changes are on the `test-design` page; screen width and devices on `compatibility`; the language a page declares for screen readers on `accessibility`; the encoding and language of program output on `command-line`. Names and odd strings come as the `test-data` page says, which also warns that length in characters is not length in bytes.
- Market features, local contacts, cultural fit and legal texts are risk areas: flag what you see with the screen and string, and do not judge it.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.

### How deep to go

- How deep to go: the person's words in the request, else the project's recorded answer for this type, else what the project itself does to check it or writes about checking it, found by you, else a quick look. A request that asks for localization itself and names no depth gets a manual check, or what this order gives when that goes deeper. Where their recorded answer puts localization aside ("not checked in this project"), or, when they gave no answer for localization, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies. The shown statement's row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find. A depth the project names in its own words is kept under its name and done as the project describes it; where nothing describes it, lead the work by your own craft and say what was done and what was not.
- A requirement about localization that the story states is checked like any other requirement, however deep the look, within what waits for the person's word; how deep to go decides only what is looked at beyond it. Where localization is put aside and the request does not ask for it, such a requirement is one question to the person with the reason, never a silent skip and never a silent check.
- A story that does not touch localization gets one line, "not applicable: <why>", and no more work. A product with one language still takes names in other scripts and shows dates and numbers, so look for those before you write that line.

### The norm

- First the project's own: supported locales and variants, style guide, terminology, any reference translation. Then its practice, found by you: the locales its tests and pipeline run and earlier releases shipped. Take expected values for the version of the locale data the project ships, since platforms may carry different versions and print differently.
- Then public sources as named candidates: CLDR (Unicode's locale data) for plural categories and formats, the W3C internationalization quick tips, the conventions and user settings of the operating system. Write "candidate norm: <rule>, source: <name>". A result short of a candidate alone is written "not judged: the project has no norm; seen <value> against the candidate <rule, source>", with one question: is this the norm? A source not listed here is taken and named; set the norm before the run.
- "Multilingual" or "translated properly" with no locale list or reference text cannot be measured: say so, offer one candidate with its source, ask once as the `questions-to-person` page says, which locales does the project support?, and go on.
- A name stored garbled, input lost, or a flow nobody can finish in a supported language needs no norm: it is a finding by the `bug` page at any depth.

### A quick look

- First find the locales and how the product chooses one: an in-app setting, the account, the browser, the device. Switch for your own session only, then confirm the switch took effect before judging anything: see a value whose form differs between the two locales change, such as a day above 12 in a date, or 1234.5.
- Walk the story's screens in a test language (pseudolocalization: a build that turns each original string into accented, longer text between start and end marks) where one exists, else in a supported language with long words. Look for unchanged text, raw keys (such as `checkout.total.label`), cut or overlapping text and sentences in pieces. Then, in one real locale other than the default, check that dates, numbers and money follow it.
- With no other locale and no way to switch, type a name in another script, read it back, and report the rest as not measured with what it needs.

### A manual check

- Walk the whole flow, error messages, empty states and confirmations included. In test text, unchanged text never went through translation, a missing end mark shows a cut, and marks split apart show a string glued from pieces. Sentences built from fragments break in languages with other word order, gender or agreement, even where English reads well.
- Room for text: lengthening English by 40 percent is only a heuristic, real cases reach 200 to 400 percent, and short strings grow most. W3C quotes IBM's expected expansion: up to 10 characters 200 to 300 percent, 11 to 20 characters 180 to 200, over 70 characters 130.
- Plurals go by the CLDR categories of each locale (zero, one, two, few, many, other), not just one and other: in CLDR 49 English has one and other, French one, many and other, Polish and Russian one, few, many and other, Arabic all six, Japanese only other. Pick a count in every category, with teens, different last digits and fractions, since 1 and 1.0 may differ.
- Formats follow the target market: dates, times, numbers, currency, names, addresses, phone numbers, paper size, units. Set your own session to another zone and read one known moment again: the shown time moves with it, or names the zone it stays in, as the requirement says.
- Sorting, comparison, search and case change follow the locale; the Turkish dotted and dotless letter i is the classic trap.
- Type accented and non-Latin text, also through an input method editor (the keyboard helper that composes characters), then store it, show it, search it and read it back under another app language. Empty boxes in place of letters mean a missing font. Export and import a file that carries regional delimiters or formats.
- Right-to-left, where supported or planned: the layout mirrors, and a left-to-right name inside right-to-left text, and the reverse, keeps its order. A mirrored test language shows the layout with no translation.

### Written test cases

- One case per supported locale in scope and area: function (does it work as in the default language), visual, formats, plurals, sorting, input; wording goes to a reviewer.
- Each case names locale, build, real or test text, how the locale is set, the screen and state, the data and the expected value written out from the norm. A plural case has one row per category of that locale.

### Autotests

- Run the existing suite on the localized builds; this works only where the tests do not depend on English text. Which checks earn code is the `automate` page's rule.
- A browser tool can set locale and time zone per test (for example Playwright's locale and timezoneId): that changes the browser only, so server text, mail and files need their own check.
- A lint (a check that reads the source files) can catch hard-coded strings and missing or broken placeholders in each locale file.
- Autotests see what they assert: they do not judge wording or whether a screen reads well, so those stay with a person.

### Proving the tool sees the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- Before "no hard-coded strings", see a string known to be translatable change under the test language in this build. Before "no cut text", put a fixed narrow box into a local copy, see the check flag it, and revert.
- Before "plurals held", show that a count in few or many reaches a different string from other, in a locale that has them.

### What waits for the person's word

- These wait for the person's word, for the stand they name: writing to translation files or a translation service; changing the language of a shared machine or device. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on.
- Changing the language of an Apple device or simulator changes the whole system; prefer the app language and region of the run scheme. On Android, the pseudolocales en-XA (long accented text) and ar-XB (right-to-left) need the build setting pseudoLocalesEnabled and are then chosen in the device settings. Windows has three pseudolocales for format testing.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Conditions, without which it cannot be read: locale, real or test text, build, how the locale was set and confirmed, screens, who reviewed the language.
- Limits: test text does not replace a check of the translated product, and a real translation can outgrow its padding. Grammar, meaning, tone and terminology need a native speaker, best one in the country: report "suspected mistranslation" with the string and its context.
- Never write "translated correctly". Write: "No raw key, cut text or wrong format seen in <locale> on <screens>. The wording needs a native reader."

### Common mistakes

- Taking translated strings for a localized product: formats, sorting, input and market features are separate work.
- Taking one or two languages for all of them: each new one can reveal faults the others did not.
- Computing the expected date or plural with the same library the product uses, so both are wrong together, as the `test-design` page says.
- Giving a test language the tag of a real locale: the builds break when the two collide. Tags from qaa to qtz are set aside for private use.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does each result name its locale, real or test text, and the value that showed the switch took effect?
- Was each area (untranslated text, room and direction, formats, plurals, sorting, input, time zone shown) looked at, or left with why?
- Did each clean answer first meet a known fault of the same kind, or is it written as not measured?
- Is every remark on wording written as a suspicion for a native reader?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each result names its language, region and build and says whether the text was real or a test language; a result without them is a finding
- each area (untranslated text, room and direction, formats, plurals, sorting, input, time zone shown) is looked at or left with why; an area silently absent is a finding
- the locale switch is shown to have taken effect by a value that differs between the locales; a clean answer with no such value or no known fault seen is a finding
- a remark on wording stands only as a suspicion with its string and context for a native reader; a translation certified as right or wrong is a finding

## Examples

An invented online shop selling garden seeds, at seeds.example. The examples are a start, never a list.

- The switch. Weak: "Chose German, looks fine." Good: "Account set to German (Germany): the delivery date changed from 12/23/2026 to 23.12.2026, so the switch took effect; then the cart and checkout were walked."
- Untranslated text. Weak: "No English seen in French." Good: "Under the test language every label on cart and checkout turned accented except the button 'Apply code': hard-coded, broken. The product name from the catalogue did not change, as expected of data."
- Room. Weak: "Layout checked in English." Good: "Test text: the delivery button loses its end mark on a narrow window, broken; screenshot and string key attached."
- Plurals. Weak: "Checked 1 packet and 2 packets." Good: "Polish, one count from each CLDR category, a teen and a fraction among them: at the count for few the cart shows the form for many, broken (the project's Polish file has its own text for few)."
- Input. Weak: "Special characters accepted." Good: "A recipient name in Greek letters and one with accents were saved, shown in the order mail and found by the admin search."
- Wording. Weak: "The Spanish is correct." Good: "Suspected mistranslation on checkout: the word for a plant seed is used for the discount code field; for a native reader."
- A result line: "German (Germany), Polish and the test language, build <number>, account setting, cart to confirmation in Chrome <version>: formats held in German; one hard-coded button and one cut label broken; Polish plurals broken for few, held for the rest; sorting, input and time zone not looked at (quick look); right-to-left not applicable (no such locale); wording not measured (no native reader)."
