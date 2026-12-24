# t-10955SDF practice study: performance and compatibility testing of ONE change or story

Scout study, 2026-12-24, second pass over 20261211-t-10112PKP-nfr-practice-performance-compatibility.md. The web was reachable.
Tags: `synthesis` = my reading of the sources or plain reasoning, no page says it; every other line carries a fetched URL (fetch record in Trail).
A [KEY] on a line is the URL written once beside that key under Sources; a number after CTPT is its section.

# A. PERFORMANCE

## Sources
- [CTPT] syllabus; read 1.1-1.5, 2.x, 4.x. https://istqb.org/wp-content/uploads/2024/11/ISTQB-CT-PT_Syllabus_v1.0_2018.pdf
- [CTFL] syllabus; read 2.2 levels and test types. https://istqb.org/wp-content/uploads/2024/11/ISTQB_CTFL_Syllabus_v4.0.1.pdf
- [ISO] ISO 25000 portal on 25010 (site's summary, not the paid standard). https://iso25000.com/index.php/en/iso-25000-standards/iso-25010
- [SRE] Google SRE book, SLOs: percentiles, targets. https://sre.google/sre-book/service-level-objectives/
- [VITALS] web.dev Web Vitals: thresholds, lab vs field. https://web.dev/articles/vitals
- [LHVAR] Lighthouse variability doc. https://raw.githubusercontent.com/GoogleChrome/lighthouse/main/docs/variability.md
- [K6T] [K6S] [K6TH] Grafana k6 docs: test types, smoke, thresholds. https://grafana.com/docs/k6/latest/testing-guides/test-types.md ; https://grafana.com/docs/k6/latest/testing-guides/test-types/smoke-testing.md ; https://grafana.com/docs/k6/latest/using-k6/thresholds.md
- [NNG] NN/g response time limits (practitioner). https://www.nngroup.com/articles/response-times-3-important-limits/
- [CO] ScyllaDB on coordinated omission (vendor engineering). https://www.scylladb.com/2021/04/22/on-coordinated-omission/
- [DEVMODE] [THROTTLE] Chrome DevTools device mode, throttling. https://developer.chrome.com/docs/devtools/device-mode ; https://developer.chrome.com/docs/devtools/settings/throttling
- [AWS] [DDOS] AWS EC2 testing and DDoS simulation policies. https://aws.amazon.com/ec2/testing/ ; https://aws.amazon.com/security/ddos-simulation-testing/

Standard anchors:
- ISO 25010 portal: performance efficiency = performs "within specified time and throughput parameters" and efficient with resources; subcharacteristics time behaviour, resource utilization, capacity, each "meet requirements". ([ISO])
- CTFL: ISO 25010:2023 non-functional list includes performance efficiency and compatibility; non-functional testing is "how well the system behaves". ([CTFL])
- CTPT: performance testing covers responsiveness "under different volumes of load": load, stress, scalability, spike, endurance, concurrency, capacity. [CTPT 1.2]

## Practices worth carrying
1. While checking function, watch for slowness "under all load levels" and report it; it is not only a performance-test finding. [CTPT 1.5]
2. Derive non-functional checks from the functional ones: same steps, plus a constraint checked while they run. [CTFL]
3. Decide the metric before measuring; risks named: requirements "not defined in measurable terms", results judged by "subjective opinion". [CTPT 2.1.1]
4. Define a response time with its conditions: time of day, concurrent users, data volume. [CTPT 2.1.2]
5. State an SLO with how it is measured and under what conditions it holds. [SRE]
6. Read percentiles, not the mean; an average "can obscure these tail latencies". [SRE]
7. Do not adopt current performance as the target without reflection. [SRE]
8. Run a lab measurement several times and take the median (or another aggregate), never one result. [LHVAR]
9. Hold the exact same build across runs; do not run two Lighthouse collections at once on one machine; avoid shared-core/burstable hosts. [LHVAR]
10. Take a baseline (e.g. before the change) measured the same way; a baseline is what current results are compared with. [CTPT 4.1.2]
11. Parameterize users and data: reused data gets cached (results too good) or locks (too bad). [CTPT 4.2]
12. Check that all virtual users completed their tasks and read failures before times: a failed transaction is faster than a completed one. [CTPT 4.4]
13. Write down how the environment differs from production; performance is "a non-linear function of the environment". [CTPT 4.2.8]
14. Run a smoke (minimal) load first for every new or changed script; only then raise load. [K6S]
15. Put pass/fail criteria in the script as thresholds; a failed k6 threshold gives a non-zero exit code. [K6TH]
16. Do not infer field interactivity from a lab run: a tool with no user cannot measure INP; TBT is only a proxy. [VITALS]
17. Under load, check the generator does not wait for slow answers before sending the next (closed model hides outliers, "coordinated omission"). [CO]
18. No single load test type finds everything; name which type ran. [K6T]

## The four depths
Quick look (no load generated; one user; `synthesis` as a packaging):
- Walk the story once and note steps slow enough to notice; report them ([CTPT 1.5]).
- Sense scale: 0.1 s feels instant, 1.0 s keeps flow of thought, 10 s loses attention; over 1 s show that work goes on, over 10 s percent-done and a way to interrupt. [NNG]
- Glance at the network panel for failed, repeated or very large requests. `synthesis`
- Claims nothing about load, percentiles or "fast". `synthesis`

Manual check (measured, one user, stated conditions):
- Same story, several runs, stated device/network profile, median and spread; same for the baseline. ([LHVAR]; [CTPT 4.1.2])
- Throttle to a phone-like profile when the users are on phones; DevTools has mid-tier (CPU 4x, fast 3G) and low-end (6x, slow 3G) presets, relative to your machine. [DEVMODE]
- CPU presets can be calibrated to the machine. [THROTTLE]
- For a web page, lab LCP, CLS and TBT (not INP). [VITALS]
- Look at server side signs where access exists: logs show high CPU, memory warnings, deadlocks, SQL timeouts. [CTPT 2.3]
- Try the story with a large data set, since large result requests are a named failure mode. [CTPT 1.5]

Written test cases:
- Each case: flow (operational profile), metric, percentile, load, data volume, environment, threshold, source of the threshold. ([CTPT 4.1.2, 4.2.3]; [SRE]) -- the field list is `synthesis`.
- Define up front what is measured in each run. [CTPT 4.4]
- A 90th percentile is often used as a goal; 100% compliance is not recommended. [CTPT 4.4]
- Include behaviour at and beyond the limit (error handling degrades there) only as cases that need permission to run. [CTPT 1.5]; the permission part `synthesis`.

Autotests:
- Thresholds as code, non-zero exit on failure ([K6TH]); `abortOnFail` stops the run when a threshold fails, `delayAbortEval` waits for enough data. [K6TH]
- Smoke level on every relevant code change ([K6S]); k6 suggests 2-20 virtual users, 30 s to 3 min. [K6S]
- CI runs must detect deviation and alert by themselves; easier for regression where behaviour is known. [CTPT 4.3]
- In CI use stable dedicated hosts; free and burstable ones are "quite volatile". [LHVAR]
- Assert against the baseline or budget with a stated tolerance; tests must be reproducible "within a specified tolerance". [CTPT 1.1]

## Where the norm comes from
1. The project's own target: SLA/SLO, performance budget, NFR in the story, or its baseline. [CTPT 4.1.2] lists SLAs and baseline values; an SLO is "SLI <= target" ([SRE]).
2. No target: a public number as a CANDIDATE, named with its page, never as the verdict (`synthesis` for the handling):
   - Core Web Vitals: LCP 2.5 s, INP 200 ms, CLS 0.1, at the 75th percentile of page loads, mobile and desktop apart. [VITALS]
   - NN/g 0.1 / 1.0 / 10 s. [NNG]
   - CTPT: no response within seven seconds, "a general industry rule of thumb". [CTPT 1.5]
3. These disagree in what they measure (page load vs any response vs field percentile); quote which one and why. `synthesis`
4. A vague wish ("fast") is reported as not measurable as stated, with a proposed number and a question to the owner; the line is fixed before the run. `synthesis` (ground: [CTPT 2.1.1, 4.4])

Verified twice: "LCP 2.5 s, p75" read by curl and again by WebFetch on [VITALS] ; both match.

## Positive control
- A smoke run first shows the script works and collects a baseline. [K6S]
- Cross-check a protocol-level load result by walking the same flow by hand or GUI script beside it; times should differ only by client-side time. [CTPT 4.3]
- Confirm errors are counted: failed transactions make throughput look better. [CTPT 4.4]
- Measure a known-slow or artificially delayed step and see the tool report it above the threshold; a threshold set impossibly tight must give a non-zero exit. `synthesis` (exit code behaviour: [K6TH])
- The measuring itself must not disturb: metric collection has a "probe effect". [CTPT 2.3]

## Limits that need the person's word
- Testing in production: the risks "must be discussed", and mitigation of impact on users "communicated and accepted". [CTPT 4.1.2]
- A shared environment: the run must be scheduled and announced. [CTPT 4.1.2]
- Large runs are expensive and can hit other systems; watch and be ready to stop. [CTPT 4.3]
- Traffic meant to overwhelm a target is a DDoS test, not a load test; AWS forbids volumetric network DDoS simulation under this policy [AWS] and lets DDoS simulation be done by pre-approved partners or on request 14 days ahead. [DDOS]
- Third-party endpoints, paid side effects (mail, SMS, payments), cloud load services cost: ask or stub. `synthesis`
- Anything above one user on a stand not marked for load: ask. `synthesis`

## False conclusions to avoid
- "Fast" / "no performance problem": one story's runs speak only for that flow, data, load and environment. `synthesis` on [CTPT 2.1.2]
- "Scales" / "will hold the peak": scalability and stress are separate test types needing load ([CTPT 1.2]); one user proves neither.
- "No leak": degradation over time is an endurance question ([CTPT 1.2, 1.5]).
- "Meets Core Web Vitals": the thresholds are field p75; a lab run is not field data, INP is not measurable in the lab. [VITALS]
- A score from one Lighthouse run: scores vary with no code change. [LHVAR]
- A staging number as a production promise. [CTPT 4.2.8]
- A good average: tails hide in it. [SRE]
- A throttled desktop as a phone: mobile CPU architecture differs. [DEVMODE]
Honest report line, one per criterion (`synthesis`): held / broken (value, percentile, number of runs, load, data, environment, tool, lab or field) ; not measured, why (no permission, no norm, tool cannot see it, no environment) ; not applicable, why.
Example: "LCP on search: 1.9 s median of 5 lab runs, throttled mid-tier profile, stand X, 1 user; budget 2.5 s; held in lab. Load and field data: not measured, not permitted / none."

## Overlap with shipped pages (factory/craft; point to these, do not restate)
- manual-pass: "nothing reported as checked that did not run"; "Never fabricate a screenshot".
- report: "Never report \"no bugs\". Report one of three outcomes"; "\"not run on this stand, and why\" says more than silence".
- check-selection: "A check with no hypothesis is at most a smoke check"; "each check names the one it runs on"; "A reference (an etalon) is an optional source" (baseline); "Risk chooses the depth of checking".
- stand: "A stand is unsafe to break until the project marks it safe"; "Tell the stand from the product by a second route"; "A check that fails and then passes on a rerun is never a pass".
- automate: "Automate what runs many times"; "A check is automated only when it is observable and deterministic" (timing needs a tolerance to be so: `synthesis`).
- test-design: "Misses: a race window narrower than the stand lets you hit; load that only production has"; "used, or not applicable with why".

# B. COMPATIBILITY

## Sources
- [CTFL], [ISO], [DEVMODE] as above: non-functional list, compatibility definition, emulation limits.
- [GOVUK] GOV.UK service manual on browsers and devices, updated 30 January 2026. https://www.gov.uk/service-manual/technology/designing-for-different-browsers-and-devices
- [MDNSTRAT] [MDNINTRO] [MDNFEAT] MDN testing strategies, introduction, feature detection. https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Testing/Testing_strategies ; https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Testing/Introduction ; https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Testing/Feature_detection
- [BASE] [MDNBASE] web.dev Baseline, MDN glossary. https://web.dev/baseline ; https://developer.mozilla.org/en-US/docs/Glossary/Baseline/Compatibility
- [BLIST] Browserslist README. https://raw.githubusercontent.com/browserslist/browserslist/main/README.md
- [PWB] [PWE] [PWAPI] Playwright browsers, emulation, Browser API. https://playwright.dev/docs/browsers ; https://playwright.dev/docs/emulation ; https://playwright.dev/docs/api/class-browser
- [ANDS] [ANDE] Android: screen sizes, emulator. https://developer.android.com/training/testing/different-screens ; https://developer.android.com/studio/run/emulator
- [REFLOW] W3C, WCAG 2.2 Understanding Reflow. https://www.w3.org/WAI/WCAG22/Understanding/reflow.html
- [AIP] Google AIP-180, backwards compatibility. https://google.aip.dev/180

Standard anchors:
- ISO 25010 portal: co-existence = performs its functions while sharing environment and resources "without detrimental impact on any other product"; interoperability = exchange information and use it. Browser/device/OS spread is closer to what 2023 calls flexibility (formerly portability; CTFL lists "Portability (also known as flexibility)"); calling it "compatibility" is industry usage. (`synthesis` from "Browser/device/OS" on; a page should say which sense it means.)

## Practices worth carrying
1. Require that users can "access and use all the information and features they need", not identical looks. [GOVUK]
2. Small visible differences are fine unless they make content harder to understand or use. [GOVUK]
3. Do not try every combination; test the ones that matter to the target audience. [MDNSTRAT]
4. Grade the matrix: top tier tested thoroughly; a lower tier gets core information and services; a rare tier is not tested but assumed capable. [MDNSTRAT]
5. Choose from analytics of OS, browser, version, screen size, device. [GOVUK]
6. Read analytics with care: a browser the site was broken on shows no users. [MDNSTRAT]
7. Prefer a real device; it "provides the greatest accuracy"; add emulators and VMs for coverage. [MDNSTRAT]
8. Label device-mode results as approximation: "You don't actually run your code on a mobile device". [DEVMODE]
9. Check each new web feature the change uses against Baseline; newly available is not widely available. [BASE]
10. Baseline does not cover all targets (e.g. operating system web views) and is not a substitute for other testing. [MDNBASE]
11. Expect feature detection, not browser sniffing, so unsupported browsers still work. [MDNFEAT]
12. Check narrow width: content should reflow at 320 CSS px (equal to 1280 px at 400% zoom) without two-way scrolling; some content is excepted. [REFLOW]
13. On Android, check compact, medium and extended window sizes, rotation, resizing and foldable postures. [ANDS]
14. Record the browser engine and version that ran (`browser.version()`). [PWAPI]
15. Playwright's Chromium and WebKit builds are not branded Chrome or Safari; say which ran, and use branded channels where needed. [PWB]
16. Versions of clients and APIs: old clients must work against newer servers of the same major version. [AIP]
17. Check source, wire and semantic compatibility apart; removed or renamed fields and changed types break clients. [AIP]
18. Support lists change: recheck them, and give users a way to report problems. [GOVUK]

## The four depths
Quick look:
- The story once in one engine other than the one it was built in, plus one narrow width (320 px); look for blocked functions and unreadable content, watch the console. ([GOVUK], [REFLOW]; packaging `synthesis`)
- Says only which two environments were seen. `synthesis`

Manual check:
- Walk the story through every top-tier row of the project's matrix, real device where touch or mobile Safari matters. ([MDNSTRAT]; row choice `synthesis`)
- Narrow width, zoom, rotation; on phones, soft keyboard over fields. ([REFLOW], [ANDS]; keyboard `synthesis`)
- Low-capability tier: core information and service still reachable. [MDNSTRAT]
- Change touches stored data or an API: old client or old data against new build, and the reverse if rollback is possible. ([AIP] for the first; data and rollback `synthesis`)
- Co-existence: after the change, neighbouring things sharing the environment still work (other app, plugin, global CSS/script). ([ISO]; example `synthesis`)

Written test cases:
- One case per cell that matters: story x OS x browser and version x viewport/device, expected "works fully" or "degrades this way", tier and source named. ([MDNSTRAT]; template `synthesis`)
- A row for each new web feature with its Baseline status and fallback. ([BASE], [MDNFEAT])
- Version cases: previous client with new server; saved data from previous version. ([AIP]; data `synthesis`)

Autotests:
- Playwright projects for Chromium, Firefox, WebKit, plus emulated devices (default config gives the three). [PWB]
- Emulation sets userAgent, screen, viewport, touch, locale, timezone, geolocation; it is a browser simulating a device, not the device. [PWE] (the "not the device" part: [DEVMODE], `synthesis`)
- Run WebKit on macOS when the closest-to-Safari result matters; codecs etc. differ on Linux and Windows. [PWB]
- Android emulator runs chosen API levels and device profiles. [ANDE]
- Assert function, not pixels, unless the project wants visual baselines. `synthesis`

Disagreement on emulators, both quoted: Android -- "In most cases, the emulator is the best option for your testing needs" ([ANDE]); MDN -- "generally better to have a real device" ([MDNSTRAT]); Chrome -- device mode is a "first-order approximation" ([DEVMODE]). A virtual device that runs the OS and a resized desktop viewport are different things. `synthesis`

## Where the norm comes from
1. The project's own list: supported-browsers document, `browserslist` config, store minimum OS version, contract; else its analytics. ([BLIST]; [GOVUK]; store minimum is `synthesis`)
   - Browserslist default when no config: `> 0.5%, last 2 versions, Firefox ESR, not dead`; queries such as `> 0.5% in my stats` use own statistics. [BLIST]
2. No list: a public one as a candidate, asked of the owner:
   - GOV.UK, from February 2026, latest stable: iOS Chrome, Safari, Edge; Windows Edge, Chrome, Firefox; Android Chrome, Samsung Internet, Firefox; macOS Safari, Chrome, Firefox; about 98% of browsers used on GOV.UK (that audience, not yours). [GOVUK]
   - Baseline Widely available: "30 months have passed since the newly interoperable date"; core set Chrome, Edge, Firefox, Safari. [BASE]
3. "Works everywhere / on all phones": answer with a matrix proposal; every combination cannot be tested. [MDNSTRAT]

Verified twice: "30 months" read by curl and again by WebFetch on [BASE] ; both match.

## Positive control
No fetched source states one for compatibility. All `synthesis`:
- Before trusting a clean matrix run, run a probe that must fail in one target (a feature known unsupported there, or a layout with a fixed 600 px block at 320 px) and see the run show it.
- Confirm each run really used the intended target: print engine, version, viewport, user agent ([PWAPI]).
- If all projects give identical results, check they are not the same engine under different names (e.g. an emulated "Mobile Safari" is still Playwright WebKit).

## Limits that need the person's word
No fetched source rules on permission; all `synthesis`:
- Sending builds, URLs or test data to a third-party device cloud; paid services.
- Installing browsers, emulators, profiles, or creating accounts on the person's or a shared machine.
- Real user accounts or personal data on lent or shared devices.
- Co-existence or upgrade checks that change shared software, or downgrade/migrate shared data.
- Calling another system's API to test interoperability.

## False conclusions to avoid
- "Works in all browsers/devices": only the cells listed ran. [MDNSTRAT]
- "Works on iPhone / Safari" from WebKit on Linux or a resized window: not branded Safari, not a phone. ([PWB], [DEVMODE])
- "Responsive" from one width. `synthesis`
- "Baseline, so compatible": web views and other targets are outside it. [MDNBASE]
- "Compatible with old versions" from one old client call: wire, source and semantic are separate. [AIP]
- "Not used" from empty analytics. [MDNSTRAT]
- "Accessible" from a reflow look: one criterion only. `synthesis`
Honest report line per cell (`synthesis`): held / broken (OS, browser+version, viewport, real or emulated or resized) ; not checked, why ; not applicable, why.
Example: "Checkout: held on Chromium N and Firefox N desktop; held on emulated iPhone profile (WebKit, emulation, not a device); real iOS Safari not checked, no device."

## Overlap with shipped pages (factory/craft)
- check-selection: "When the project declares several environments, each check names the one it runs on"; "A reference (an etalon) is an optional source" (earlier version as reference).
- test-design: occasion list includes "an older version the change must match"; "clocks that drift on real devices"; "used, or not applicable with why".
- manual-pass: "Reach the screen your check is about the way its person reaches it"; "with their own eyes, at their own pace, on their own screen".
- report: the three outcomes and "\"not run on this stand, and why\" says more than silence".
- stand: "A case states what it needs from the stand before step 1" (devices, browsers); "A block that never ends is a finding about the stand's setup".
- automate: "written but run by a person elsewhere, when this stand cannot run it" (real Safari, real phone).

## Trail
Queries (WebSearch):
- ISTQB CT-PT performance testing syllabus pdf istqb.org
- ISO/IEC 25010:2023 performance efficiency compatibility interaction capability flexibility characteristics revision changes
- ISTQB CTFL v4.0.1 syllabus pdf non-functional testing "performance efficiency" "compatibility" test types
Fetched (HTTP 200) and used: every URL keyed under the two Sources sections. vitals and baseline also read by WebFetch.
Fetched, not used: https://developer.chrome.com/docs/lighthouse/performance/performance-scoring ; https://istqb.org/certifications/certified-tester-foundation-level-ctfl-v4-0/ ; https://browsersl.ist/ (interactive, no text) ; https://caniuse.com/ (not read) ; https://developer.android.com/training/testing/fundamentals/strategies ; https://firefox-source-docs.mozilla.org/devtools-user/responsive_design_mode/
2026-12-11 links re-fetched: all of its load-bearing ones answered 200 and the numbers stood (LCP/INP/CLS p75; 0.1/1/10 s; 7 s; Baseline 30 months; GOV.UK 98%). Changed: iso25000.com answered (was HTTP 409); GOV.UK list is now dated "from February 2026".
Refused or failed:
- No request was refused. k6 pages read as .md (HTML is script-built).
- Not re-fetched from the old study: the giftsofprometheus talks (read then by summary only), loadfocus, BrowserStack, Microsoft playbook, techbeacon. Claims that rested only on them were dropped.

## Not done
- ISO/IEC 25010:2023 standard text itself (paid); the portal summary and CTFL stand in for it. What 2023 changed inside performance efficiency and compatibility is not established.
- CTPT newer than v1.0 2018 not looked for beyond the search (which showed v1.0 as current).
- No source for: compatibility positive control, permission limits, OS upgrade/install testing, email clients, screen resolution/DPI beyond device mode.
- Native iOS simulator limits not fetched.
- Overlap: the six craft pages were searched and partly read, not read whole.
