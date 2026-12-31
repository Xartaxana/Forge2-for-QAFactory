# Performance: measure many times against a stated number, and say where

## Outcome

Each number about speed, duration or size says what was measured, how many times, on which stand, device and network, with which tool, and against which norm, set before the run and named with its source. A slow answer is shown to be seen by the same means before a fast one is trusted. Load is sent only with the person's word, never on production. Without a norm the value is reported as not judged; whatever could not be measured is said with why and what it would need. Nothing says the product is fast beyond the runs made.

## Craft

### What this page covers and where its neighbours begin

- This page covers the time a person waits, the duration of any work (a report, an export, an import, a data move, a lock held), the size of what is sent, percentiles, repeated measurement and load. Start by writing down which flow or work the story touches and where the waiting starts and ends for the person or the next step. Why: one request can be quick while the whole flow is slow.
- A wrong result when two actions overlap is on the `concurrency` page; a job that misses its time window is on the `background-processes` page; the documented call limit and its refusal are on the `api-and-contract` page. How long such work takes is measured here.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.

### How deep to go

- How deep to go: the person's words in the request, else the project's recorded answer for this type, else what the project itself does to check it or writes about checking it, found by you, else a quick look. A request that asks for performance itself and names no depth gets a manual check, or what this order gives when that goes deeper. Where their recorded answer puts performance aside ("not checked in this project"), or, when they gave no answer for performance, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies. The shown statement's row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find. A depth the project names in its own words is kept under its name and done as the project describes it; where nothing describes it, lead the work by your own craft and say what was done and what was not.
- A requirement about performance that the story states is checked like any other requirement, however deep the look, within what waits for the person's word; how deep to go decides only what is looked at beyond it. Where performance is put aside and the request does not ask for it, such a requirement is one question to the person with the reason, never a silent skip and never a silent check.
- A story that does not touch performance gets one line, "not applicable: <why>", and no more work.
- Each depth includes the ones before it, and no depth is a permission to send load.

### The norm

- Take the norm in this order: the project's own target (a service level objective or agreement, a performance budget, a number in the story); else its practice found by you (limits its tests hold, what its pipeline runs, its baseline); else a public number as a named candidate, "candidate norm: <number>, source: <name>", never a verdict. A norm from a source not listed here is taken and its source named.
- Fix the metric, the percentile, the conditions and the pass line before the first run. A percentile is the value that this share of the measurements does not exceed; an average hides the slow tail.
- Candidates, a start and never a list: Nielsen Norman Group response limits (0.1 s feels instant, 1 s keeps the flow of thought, 10 s loses attention; past 1 s the screen should show work going on, past 10 s also how far it is and a way to stop it). Web Vitals from web.dev, judged at the 75th percentile of real page loads, mobile and desktop apart: largest contentful paint (when the main content shows) 2.5 s, interaction to next paint (delay after input) 200 ms, cumulative layout shift (how much the page jumps) 0.1. The ISTQB performance testing syllabus, version 1.0 of 2018, gives no response within seven seconds as a general industry rule of thumb.
- These measure different things, so say which one you chose and why. A vague wish ("fast", "no lag", "handles the sale day") is said to be unmeasurable as stated, answered with one candidate and its source, and asked once by the `questions-to-person` page; work goes on.
- Short of a candidate is not "broken": write "not judged: the project has no norm; seen <value> against the candidate <number, source>", and ask whether this is the norm.

### A quick look

- Walk the story once as its person does, with no new tool and no load, and note each step slow enough to notice. A clear fault (a step that hangs, a spinner that never ends) is written as a bug.
- Where the browser's network panel or the program's own log is at hand, glance for failed, repeated or very large requests and answers.
- For a suspicion say what was seen and what would settle it, and propose the deeper look. One walk gives no percentile and says nothing about "fast" or about load.

### A manual check

- Run the same flow several times as one user and give the median and the spread, with the count. Why: results vary with no change of code, and one run can be the lucky one.
- A target set at a percentile is judged only at that percentile. A handful of runs cannot give a 95th: give the median and spread, and write not measured, too few runs, with how many it needs.
- Say before the run whether the line is for the median, a percentile or every run; where the target does not say, ask, and meanwhile give the values as not judged. For a median or a percentile, a handful of runs on both sides of the line is neither held nor broken: give the count on each side and write not measured, too few runs. A limit every run must meet is broken by one successful run past it. A line of another kind, such as the average, is judged on that value over all the runs, given beside the median and spread; with a handful of runs on both sides of the line it is not measured, too few runs.
- Keep the conditions the same: the same build, the same stand, one measurement at a time, on a host that does not share or burst its processor. State the device and network profile.
- Measure a baseline the same way (the build before the change, for one, on a stand that already runs it or in a local copy, never by putting an old build on a shared stand) and report both numbers. Without it you cannot say the change made anything slower.
- Where users are on phones, slow the browser down with its throttling presets (processor and network), and say the preset. The slowdown is relative to your machine, and a slowed desktop is not a phone.
- Time the flow with a large data set too, on an own account as the `test-data` page says, since requests with large results are a known way to fail. Use a large set that exists, or make it by the project's seed on a stand only you use; filling a shared stand waits for the word. Vary users and data between runs: reused data may come from a cache and look too fast, or hit locks and look too slow; use the same set of varied data for both builds.
- Before reading a time, check that the run succeeded: a failed action is often faster than a finished one.
- For a web page, take largest contentful paint, layout shift and total blocking time from a lab tool (browser developer tools or Lighthouse, for example). Where you may read server logs, look for high processor use, memory warnings, deadlocks and database timeouts.

### Written test cases

- Each case names the flow, the metric, the percentile or median, the count of runs, the load, the data volume, the stand, device and network, the tool, the pass line and the line's source. Another person can then repeat it and compare builds. The case's form is on the `test-case` page.
- Behaviour at and past a limit (error handling gets worse there) is written as a case that waits for the person's word.
- A load case says which kind it is (load, stress, spike, endurance, scalability, capacity, a start and never a list), since no one kind finds everything. One user's runs prove nothing about peaks, scaling or slow decay over hours.

### Autotests

- What to keep running is chosen by the `automate` page. Put the pass line in the script as a threshold that fails the run with a non-zero exit code (k6 thresholds do this), and give a stated tolerance.
- Run it on a steady dedicated host; free and burstable hosts give volatile times.
- A load script is first run with the smallest load to show it works, then raised. Any load, a scheduled run included, needs the word below.
- Check that your load tool sends on its own schedule, or say that it does not. Why: a tool that waits for each answer before sending the next sends less when the system slows, and so hides the slowest cases.
- Under load, read the count of failed and unfinished actions before the times, and check that every simulated user completed its task.
- Autotests cannot see what real users on real devices get: a lab run has no user, so interaction to next paint is not measured there, and total blocking time is only a proxy. A person judges whether the wait is shown well and bearable.

### Proving the tool sees the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- Delay an answer on purpose by a known time (a double's slow reply as the `test-doubles` page says, a test copy with a pause) and see the measured value grow by that time. With only a deployed stand, time a wait of known length by the same means, such as a scratch page that answers after three seconds.
- For a threshold in a script, set it impossibly tight once and see the run fail. For a load result, walk the same flow by hand beside the run: the times should differ only by what the browser itself adds.
- Measuring can slow the thing measured (heavy logging, a profiler). Say what was switched on.

### What waits for the person's word

- Load is more requests, at once or per second, than the people of this flow would make by hand, sent to see how the product stands it.
- These wait for the person's word, for the stand they name: any load; a measurement that costs money or messages people; filling a shared stand with a large data set. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- When you ask, name the stand, the kind of run, the number of users or requests per second, the duration and what stops it. On a shared stand the run is scheduled and announced; watch it and stop it when errors climb or others are hit. Whether the stand may be broken is on the `stand` page.
- Replace paid or message-sending sides with a double, as the `test-doubles` page says, and say that their time is missing from the number.
- Traffic meant to overwhelm a target is a denial-of-service test, not a load test: it is not part of this work, and a cloud provider has its own rules for it.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside each number put: flow and metric, median or percentile, count of runs, load, data volume, build, stand, device and network (throttled or real), tool, lab or real users, and the norm with its source. List how the stand differs from production.
- The limits of the method go beside the result: these runs speak only for this flow, data, load and stand, and a test stand promises nothing for production.
- Never write "fast" or "handles the load". Write "<value> at <percentile> over <n> runs on <stand>, against <norm>". The parts of the report are on the `report` page, the form of a bug on the `bug` page.

### Common mistakes

- Taking today's speed as the target without asking whether it is good enough.
- Demanding that every single request meet the line; a goal is usually set at a percentile such as the 90th.
- Calling a short run "no leak": decay over time needs an endurance run, which is planned and waits for the word like load.
- Reading a lab score as meeting a norm that is defined on real users' page loads.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does each number say the flow, the count of runs, the median or percentile, the stand, device and network, data, load and tool?
- Was the pass line fixed before the run, with its source, or is the value reported as not judged?
- Did the same means show a delay you put there on purpose?
- Was any load sent only with the person's word, and never on production?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each number says the flow, the metric, its median or percentile, the count of runs, the stand, device and network, data, load and tool; an average alone or a conclusion from one run is a finding
- each pass line was fixed before the run and names its source; a public number given as the verdict, a line chosen after the result or a vague wish reported as met is a finding
- load was sent only with the person's word for a named stand and never on production or a side the project does not own; load sent otherwise, or load not sent and not reported as not measured with what it needs, is a finding
- before a time is reported as held, the same means showed a delay of known size put there on purpose; a clean answer with no such control, or with failed actions counted among the times, is a finding

## Examples

An invented plant nursery sells online at shop.nursery.example. The examples are a start, never a list.

- A first walk. Weak: "The order history is slow." Good: "Order history showed a spinner long enough to notice, on the test stand, one walk; the network panel shows one very large answer. To settle it: timed runs with a large order history."
- A measured step. Weak: "Search takes 1.2 s, it is fast." Good: "Search for 'fern', 7 runs as one user, test stand, desktop browser and its developer tools, office network: median 1.2 s, from 1.0 to 1.9 s; the build before the change, same way: median 0.8 s, from 0.7 to 1.0 s; not judged: the project has no norm."
- A vague wish. Weak: "Checked that checkout is fast enough." Good: "'Fast' cannot be measured as stated. Candidate norm: 1 s per step, source: Nielsen Norman Group response limits. Is this the norm?"
- A control. Weak: "All thresholds green." Good: "With the price service's double answering 3 s late the same script measured the step 3 s longer and failed; without the delay it passed."
- Load without the word. Weak: "200 users on the live shop for a minute, no errors." Good: "Behaviour at sale-day traffic: not measured, needs your word for a named test stand, the user count and the duration."
- A result line: "Product search, build 42: held, median 0.9 s (from 0.8 to 0.95 s) over 7 lab runs against the project's target of a 1 s median, largest contentful paint median 2.1 s (from 1.9 to 2.3 s) against the project's budget of a 2.5 s median, test stand with 5000 products, throttled phone preset, browser developer tools, 1 user. Under load: not measured, no word given. Real users' page loads: not measured, no data."
