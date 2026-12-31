# Compatibility: the same flow on the browsers, devices and versions the project supports

## Outcome

The flow the work touches is checked on the targets the project supports: browsers, devices, screen sizes, systems, input kinds and older installed versions, taken from the project or asked for. Each target gets a result with its engine or app version, system and whether it ran on a real device, an emulation or a resized window. Broken means a function or content is lost there, or a look set by a requirement or baseline is missed; a different look alone is not. Targets not run are listed with why, and no result speaks for them.

## Craft

### What this page covers and where its neighbours begin

- This page covers one flow across engines and browsers, devices, screen sizes, systems, input kinds, the upgrade of an installed client, and other software side by side where the project names it. Here "compatibility" is the everyday sense; the quality standard ISO 25010 means by it living beside other software and exchanging data with it, so say which sense the project means.
- Zoom, contrast and screen readers belong to the `accessibility` page; a narrow device screen is checked here, and zoom that narrows a page to the same width is checked there.
- Old consumers of an interface go by the `api-and-contract` page, shells and pipes by the `command-line` page, right-to-left layout and text growth by the `localization` page, and old and new program on one shape of stored data by the `data-migrations` page.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.

### How deep to go

- How deep to go: the person's words in the request, else the project's recorded answer for this type, else what the project itself does to check it or writes about checking it, found by you, else a quick look. A request that asks for compatibility itself and names no depth gets a manual check, or what this order gives when that goes deeper. Where their recorded answer puts compatibility aside ("not checked in this project"), or, when they gave no answer for compatibility, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies. The shown statement's row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find. A depth the project names in its own words is kept under its name and done as the project describes it; where nothing describes it, lead the work by your own craft and say what was done and what was not.
- A requirement about compatibility that the story states is checked like any other requirement, however deep the look, within what waits for the person's word; how deep to go decides only what is looked at beyond it. Where compatibility is put aside and the request does not ask for it, such a requirement is one question to the person with the reason, never a silent skip and never a silent check.
- A story that does not touch compatibility gets one line, "not applicable: <why>", and no more work. A change to a screen, to what the client runs, or to data or calls an installed version uses does touch it.

### The norm

- Take the target list from the project first: a supported-browsers document, a `browserslist` setting (a shared query naming the browsers a web build targets), the lowest system version the app store listing allows, a contract.
- Else take the project's practice: the targets its pipeline runs, what earlier releases were held to, then its usage analytics.
- Else propose a public list as a candidate, never a verdict. GOV.UK (from February 2026), latest stable versions: Safari, Chrome and Edge on iOS; Edge, Chrome and Firefox on Windows; Chrome, Samsung Internet and Firefox on Android; Safari, Chrome and Firefox on macOS. It covered about 98% of the browsers that site's own visitors used, which is not your audience.
- For one web feature the candidate is Baseline, a public status of web features: "widely available" means 30 months have passed since Chrome, Edge, Firefox and Safari all came to support it. It says nothing of web views (a browser inside an app).
- For "works everywhere" or "on all phones": say it cannot be checked as worded, since every combination cannot be tried, propose a short target list with its source, ask once by the `questions-to-person` page, and go on with it.
- A target that only a candidate names cannot be judged as the project's promise: write "not judged: the project has no norm; seen <what> against the candidate <list, source>". Lost data or a flow nobody can finish on a device people use is a bug by the `bug` page anyway.

### A quick look

- Walk the story once in an engine other than the one it was built in, and once at a narrow width; 320 CSS pixels is the width the WCAG 2.2 reflow criterion uses. An engine is the part of a browser that draws the page and runs its scripts, so two browsers may share one.
- Watch for a control that cannot be reached or pressed, content that cannot be read, and errors in the browser console.
- With one browser only, use its device mode for the narrow width, and write the second engine as not measured.
- Say which two environments you saw, and nothing about the rest.

### A manual check

- Walk the whole flow, error answers too, as the `manual-pass` page says, once on each top-tier target.
- Grade the targets as the project does; with no grades, propose them: the top tier is walked fully, a lower tier must still give the core information and services, a rare one is not run and is named as not run.
- Use a real device where touch or mobile Safari matters; add emulators and virtual machines for breadth. Why: a browser's device mode only pretends to be the device; a system emulator runs the system but not the phone's own hardware. Say which one ran.
- Change the screen as its owner would: rotate, resize the window, fold or unfold where the app targets such devices. On Android try a compact, a medium and an expanded window.
- An installed client: put the previous version on the target, make data with it, upgrade, and open that data. Try the previous client against the new server, and the way back where one exists. Why: people do not all update on the same day. Use a separate install or a throwaway profile, never the copy a person uses.
- Where the project names software that runs beside the product (another app, a plugin, shared page scripts), check that both still work after the change.

### Written test cases

- One case per cell that matters: story, system, browser or app and version, screen, input kind, tier, and the source that puts the target on the list. The expected result is "works fully" or how it may degrade, as the `test-case` page says for the form.
- Add a case for each new web feature the change uses: its Baseline status and what the person gets where it is missing.
- Add version cases where the change touches stored data or an interface: previous client with new server, data saved by the previous version.
- How screen sizes and settings are combined goes by the `test-design` page.

### Autotests

- Run the flow cases that earn code by the `automate` page across the engines the list names; Playwright projects for Chromium, Firefox and WebKit with emulated devices are one example, an Android emulator with chosen system versions another.
- Assert what the person can do and read, not pixels, unless the project keeps visual baselines.
- Print in every run the engine or system, its version and the screen size, and label emulated targets as emulated.
- They cannot see the real device: Playwright's Chromium and WebKit are not the branded Chrome or Safari, and WebKit on Linux or Windows differs from the one on macOS, in media formats for example. Use a branded channel or macOS where that matters, else say it was not run.

### Proving the tool sees the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- Have the run print its engine and version, then run through it a probe using a feature one target lacks: it must fail there and pass elsewhere. A pass everywhere means the targets are not what their names say or the probe is wrong.
- For layout, put into a local copy or a scratch page a fixed block wider than the narrow width, and check that your way of looking reports it.

### What waits for the person's word

- These wait for the person's word, for the stand they name: uploading a build to a device service; installing browsers, systems or emulators; creating an account on such a service; a co-existence or upgrade check that changes shared software or shared data; replacing an installed client on a machine or device a person uses. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- On a lent or shared device use made-up accounts and data, as the `test-data` page says.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside each target: engine or app and version, system, screen, and real device, system emulator, emulation or resized window. Without them the result cannot be read.
- Say the limit of the method beside the result: only the targets listed ran, an emulation is not a device, and a narrow desktop window has no touch.
- Never write that the product works everywhere or on all devices. Write instead: "Works on <engine, version, device or emulation>. Not run on: <list>."
- A difference in looks is not broken unless it makes content harder to understand or use, or a requirement or the project's own visual baseline sets the look. A lost function or unreadable content is broken, and its bug names each target that shows it and one that does not.

### Common mistakes

- Reading analytics as the whole audience. Why: a browser the site was broken on shows no users.
- Choosing what the product does by the browser's name. Look for code that tests whether the feature exists instead, so that a browser nobody listed still works.
- Taking "newly available" for a web feature as safe: older installed browsers may lack it.
- Holding to a target list nobody has rechecked: browsers and systems move, so note the date of the list and whether users have a way to report a broken target.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Where does your target list come from: the person, the project, or a candidate you asked about?
- Does each result name the engine or app version, the system, and real, emulated or resized?
- Is everything you call broken a lost function, unreadable content, or a missed look that a requirement or baseline sets?
- Did a probe that one target must fail really fail there, seen the same way as your clean results?
- Which targets did you not run, and why?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- the target list comes from the person or the project, or a public list is named as a candidate with its source and asked about; targets the author picked and passed off as supported are a finding
- each target's result names its engine or app version, system, screen and real device, emulation or resized window; an emulation or a desktop engine reported as a phone or a branded browser is a finding
- broken means a function or content lost on a named target; a difference in looks alone reported as broken where no requirement or baseline sets the look, or a lost function passed as cosmetic, is a finding
- the targets not run are listed with why; a claim that reaches past the targets run, such as that it works everywhere, is a finding

## Examples

A made-up bakery order service with a web page at orders.bakery.example and an installed phone app. The examples are a start, never a list.

- The list. Weak: "Tested in the usual browsers." Good: "The project's `browserslist` setting and its store listing give the targets; the listing still allows a system version nobody on the team has, so it is asked about."
- A quick look. Weak: "Page is responsive." Good: "Order flow seen in desktop Firefox and at 320 pixels in Chromium device mode: at the narrow width the Pay button sits under the cart panel and cannot be pressed. Other targets not looked at."
- A difference. Weak: "Broken: the date field looks different in another browser." Good: "In Firefox 131 on Ubuntu 24.04, 1280x800, real desktop, the date field looks different but takes and keeps the date: held. In WebKit 18.0 on Linux, iPhone profile at 390x844, emulated, it rejects the typed date and the order cannot be sent: broken. The same order goes through in Chromium 130 on Windows 11, 1920x1080, real desktop."
- Upgrade. "Previous app version installed, two saved baskets made, upgraded to the new build: both baskets open with their items. The way back was not tried: the store offers none."
- A control. "A scratch page calling a feature the old engine lacks fails there and passes in the current one, so the old-engine row is a real run."
- A result line: "Order and pay: held on Chromium 130 (Windows 11, 1920x1080, real desktop) and Firefox 131 (Ubuntu 24.04, 1280x800, real desktop); held on an iPhone profile (WebKit 18.0 on Linux, 390x844, emulated); not measured on iOS Safari, no device or macOS here."
