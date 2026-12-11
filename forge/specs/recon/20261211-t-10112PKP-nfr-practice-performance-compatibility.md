# t-10112PKP digest: performance and compatibility testing of ONE story

Scout survey for the non-functional pages plan (forge/specs/20261211-nfr-pages-plan.md, W-504PKP). Labels: [talk, by summary] = a giftsofprometheus.com talk read through its page summary only (the full transcript needs a login, a non-goal). [snippet] = search snippet only. [inference] = my reasoning, not a source. Everything else was fetched as full text.

Catalogue result: the catalogue is mostly about AI engineering. No talk on cross-browser or device compatibility (queries `compatibility`, `sovmestimost (RU)`, `krossbrauzern (RU)`, `k6` gave nothing relevant or 0 hits; positive control: `browser` and `testing` returned lists of talks on the same page). Seven performance or verification talks were usable.

## A. Performance

### (1) Depths for one story
- **Quick look**: walk the story once with the browser's Performance/Network panels open and note any step that feels slow or loads very large payloads. ISTQB notes that slowness at every load level shows up in functional testing, so a tester should report it (https://www.istqb.org/wp-content/uploads/2024/11/ISTQB-CT-PT_Syllabus_v1.0_2018.pdf, section 1.5). No load generation at this depth.
- **Manual check**: repeat the measurement several times on a stated device and network profile. Lighthouse says to "run Lighthouse multiple times and beware of variability" (https://raw.githubusercontent.com/GoogleChrome/lighthouse/main/docs/variability.md). Calibrate CPU throttling to low- or mid-tier phones (https://developer.chrome.com/docs/devtools/settings/throttling). Compare with a baseline taken the same way: before the change, or production.
- **Test cases**: derive cases from the story's operational profile, meaning the user's step-by-step flow (ISTQB CT-PT 4.2.3). Each case names the metric, the percentile, the load, the environment and the threshold. Write a passing case next to each failing one; the SLO talk warns that otherwise only one side gets checked (https://giftsofprometheus.com/talks/from-works-on-my-prompt-to-production-slos-building-agent-observability [talk, by summary]).
- **Autotests**: write thresholds as code. In k6, thresholds "codify their SLOs", and a failed threshold gives a non-zero exit code (https://grafana.com/docs/k6/latest/using-k6/thresholds/). "Start with smoke tests", then raise load and duration (https://grafana.com/docs/k6/latest/testing-guides/test-types/). Measure the whole job, not one request: retries, tool calls and rework count too (https://giftsofprometheus.com/talks/is-a-faster-model-actually-faster-test-the-whole-job [talk, by summary]).

### (2) Where the norm comes from; the vague wish
- First the project's SLA, SLO or NFR. SRE frames an SLO as "SLI <= target" (https://sre.google/sre-book/service-level-objectives/). ISO 25010 defines time behaviour and capacity only as meeting requirements, so the standard itself points back to the project's number (https://www.sonarsource.com/resources/library/iso-iec-25010-explained/ [snippet]).
- With no project number, public references serve as a candidate norm, never as the verdict:
  - Core Web Vitals at the 75th percentile, split by mobile and desktop: LCP 2.5 s, INP 200 ms, CLS 0.1 (https://web.dev/articles/vitals).
  - Nielsen's 0.1 s / 1 s / 10 s response limits (https://www.nngroup.com/articles/response-times-3-important-limits/).
  - ISTQB's seven-second "general industry rule of thumb" (CT-PT 1.5).
- A vague wish ("fast", "no lag", "handles Black Friday") has no number. ISTQB lists requirements "not defined in measurable terms" as a project risk (CT-PT 2.1.1). The report says "not measurable as stated", proposes a number with its source and asks the owner. The pass line is set before the run; setting it afterwards is a named mistake (https://loadfocus.com/blog/2026/06/performance-testing-mistakes-how-to-avoid).

### (3) Hard safety boundaries
- Do not load-test production unless the project allows it. ISTQB says the risks of production testing "must be discussed" (CT-PT, Test Environment).
- Traffic meant to overwhelm a target counts as a DDoS test, not a stress test (https://aws.amazon.com/ec2/testing/). AWS allows DDoS simulation only through pre-approved partners (https://aws.amazon.com/security/ddos-simulation-testing/).
- Never load third-party endpoints or a shared staging environment without its owner's word. Start with a smoke test, and cap rate and duration (k6 `abortOnFail`). [inference from the sources above]
- Paid side effects (SMS, email, payments) get mocked or need permission. [inference]

### (4) Tools and the positive control
- Lab tools: DevTools, Lighthouse, k6, JMeter, Locust. Field data (RUM or CrUX) only where the project has it.
- Lighthouse cannot measure INP because there is no user input, so it uses TBT as a proxy (https://web.dev/articles/vitals). A lab number therefore cannot stand in for a field metric.
- A device emulator is a "first-order approximation" (https://developer.chrome.com/docs/devtools/device-mode).
- Positive controls:
  - The k6 smoke test exists to check "that your script works" (k6 test types).
  - Watch the load generator's CPU: when it saturates, it reports its own slowness as the system's (LoadFocus #7). One talk measured a single-process client giving 38 QPS where 200 were asked; its fix records how late each request was sent (https://giftsofprometheus.com/talks/are-llm-performance-benchmarks-reliable [talk, by summary]).
  - Watch for coordinated omission: a closed-loop client skips the outliers (https://www.scylladb.com/2021/04/22/on-coordinated-omission/).
  - [inference] Measure one known-slow page or an artificially delayed endpoint first, and check that the tool reports it.

### (5) Report
- One line per criterion: met / violated / not measured. Each line carries the value, the percentile, the sample size, the environment, the tool and its version, and whether the data is lab or field.
- "Not measured" covers three cases: the tool cannot see the metric (INP in the lab), load was not permitted, or there is no norm.
- Limits: put every known difference between the test environment and production "next to the results" (LoadFocus #2). A staging number is not a production promise.
- Give "healthy" only on evidence: an empty value is not zero, and missing data earns "watch" (SLO talk [talk, by summary]).

### (6) Common mistakes
- Averages instead of percentiles; SRE: averages "obscure these tail latencies" (sre.google).
- Drawing a conclusion from one run (Lighthouse variability).
- A test environment unlike production; repeated test data that the cache serves; no think time; testing late and once (LoadFocus; CT-PT 2.1.1).
- The load generator becomes the bottleneck. Benchmark parameters skew results: temperature 0 gave +20% throughput (benchmarks talk [talk, by summary]).
- Timing one request instead of the whole flow (faster-model talk [talk, by summary]).
- Raw traces too big to read; an agent reads a summary of LCP and INP instead (https://giftsofprometheus.com/talks/building-agent-interfaces-lessons-from-chrome-devtools-mcp-for-agents [talk, by summary]).

## B. Compatibility

### (1) Depths for one story
- **Quick look**: walk the story in one browser other than the developer's, plus one narrow viewport. Look for blocked functions, not pixel differences. GOV.UK says services "do not have to look perfect in every browser", but every feature must stay usable (https://www.gov.uk/service-manual/technology/designing-for-different-browsers-and-devices).
- **Manual check**: walk the story through each top-tier row of the project's matrix, on a real device where touch or mobile Safari matters, and watch the console. In MDN's graded tiers, lower-tier browsers still need full access to core content (https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Testing/Testing_strategies).
- **Test cases**: one case per cell of story x browser/OS/viewport. The expected result is "works" or "acceptably degraded". Any new web API the story uses is checked against Baseline or caniuse.
- **Autotests**: Playwright projects for Chromium, Firefox and WebKit plus emulated devices (https://playwright.dev/docs/browsers, https://playwright.dev/docs/emulation). Attach screenshots. Emulation results carry their own label (see 4).

### (2) Where the norm comes from; the vague wish
- First the project's supported-browser list, the `browserslist` config in its repo, or its analytics. Browserslist offers `defaults` and `> 0.5% in my stats` (https://raw.githubusercontent.com/browserslist/browserslist/main/README.md).
- Next, published matrices as references:
  - GOV.UK's list covers about 98% of GOV.UK traffic.
  - Baseline "Widely available" means 30 months after all core browsers ship a feature (https://web.dev/baseline).
- ISO 25010 uses "compatibility" for co-existence and interoperability (sonarsource [snippet]). The page should therefore say which sense the project means.
- A vague wish ("works everywhere", "on all phones") gets the answer that you "can't test every combination" (MDN strategies). Ask for the matrix, or derive one from analytics. Analytics carry a bias: a browser the site was broken on shows no users (MDN).

### (3) Hard safety boundaries
[inference throughout; the sources do not state these]
- A device cloud means uploading the build and test data to a third party, so it needs the project's consent.
- No real user accounts or personal data on shared devices.
- Do not install browsers or emulators, or create accounts, without permission.
- Co-existence checks must not disturb other software on a shared machine.

### (4) Tools and the positive control
Tools:
- Playwright, DevTools device mode, the Android emulator, the iOS simulator, real devices or device clouds, caniuse, Baseline, browserslist.
- Physical devices give "the greatest accuracy" (MDN strategies).

Positive controls:
- Record the engine and version that actually ran (Playwright `browser.version()`, https://playwright.dev/docs/api/class-browser).
- Playwright uses open-source Chromium, not branded Chrome, by default. Its WebKit "doesn't work with the branded version of Safari" (playwright.dev/docs/browsers).
- Emulators miss battery, interrupts and similar device effects (https://www.browserstack.com/guide/test-on-real-devices-vs-emulators-simulators; vendor source, read with care).
- [inference] Feed the tool a page that uses a feature known to be unsupported in one target, and check that the run reveals the difference.

### (5) Report
- One status per matrix cell: met / violated / not measured, with the engine, version, OS, and whether it ran on a real device or under emulation.
- "Not measured" is written for cells the environment cannot reach, for example real Safari on Linux CI.
- Limits: any emulated pass is labelled as emulated.

### (6) Common mistakes
- Testing only in your own browser; trusting emulation as a real device (device-mode limits; BrowserStack).
- Building the matrix from biased analytics (MDN).
- Demanding pixel-identical rendering (GOV.UK).
- Ignoring older versions, WebViews and assistive technology. MDN makes accessibility a top-tier requirement (https://developer.mozilla.org/en-US/docs/Learn_web_development/Extensions/Testing/Introduction).
- Testing late (MDN intro).

## Note for the page
- Both types fit "quick look by default": a quick look needs no tools beyond the browser and makes no claim at all about load.
- A behaviour test should prove its own result (https://giftsofprometheus.com/talks/warning-this-pull-request-contains-graphic-content and https://giftsofprometheus.com/talks/beyond-code-coverage-functionality-testing-with-playwright [talks, by summary]).

## Trail
Catalogue searches (`https://giftsofprometheus.com/?q=`): performance, load testing, latency, proizvoditelnost (RU), nagruzochnoe (RU), nagruzka (RU), compatibility, sovmestimost (RU), browser, testing, testirovanie (RU), web vitals, lighthouse, frontend, mobile devices, SLO, regression, k6, krossbrauzern (RU).

Talk pages read by summary (7):
- is-a-faster-model-actually-faster-test-the-whole-job
- help-we-re-deep-in-latency-debt (not cited: inference hardware)
- building-agent-interfaces-lessons-from-chrome-devtools-mcp-for-agents
- are-llm-performance-benchmarks-reliable
- beyond-code-coverage-functionality-testing-with-playwright
- warning-this-pull-request-contains-graphic-content
- from-works-on-my-prompt-to-production-slos-building-agent-observability

Web searches:
- ISO 25010 definitions (snippet)
- ISTQB CT-PT syllabus
- cross-browser testing mistakes
- performance testing mistakes

Full text fetched (24):
- web.dev vitals; web.dev baseline
- k6 test types; k6 thresholds
- MDN testing strategies; MDN introduction
- GOV.UK browsers
- Lighthouse scoring; Lighthouse variability
- Playwright emulation, browsers, Browser API
- Chrome device mode; Chrome throttling
- SRE SLO chapter
- AWS EC2 testing policy; AWS DDoS policy
- Microsoft playbook, performance testing
- ISTQB CT-PT pdf
- ScyllaDB on coordinated omission
- NNg response times
- browserslist README
- LoadFocus mistakes
- BrowserStack real devices vs emulators

Refused or failed:
- WebFetch could not resolve any host (giftsofprometheus.com, web.dev, grafana.com); curl through the proxy worked.
- techbeacon.com: TLS name mismatch.
- iso25000.com: HTTP 409.
