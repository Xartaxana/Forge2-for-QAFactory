# t-10124PKP scout digest: bug investigation craft, world practice

Date 2026-12-11. Scope: W-508PKP (vary the start, find the exact step, check similar places, and what else world practice adds), work-list L-411PKP. Read-only scout; the Lead saved the digest. Lead check: the git-bisect claim (skip, run, old/new terms) verified against `git bisect -h` on the session host.

## (1) Techniques world practice lists, each with when it pays

1. **Replicate (make it fail).** Pays first, every time. Get a failure anyone can reproduce from the report, ideally on two machines (https://practical-testing.gitbook.io/home/bug-advocacy/investigate-with-rimgen). Agans' rule 2: go back to the start, trigger the real failure instead of simulating it, and find the uncontrolled condition (https://dwheeler.com/essays/debugging-agans.html).
2. **Isolate: fewest critical steps and conditions.** Pays before writing the report. Ask which conditions are critical and whether any steps are unnecessary; keep one failure per report (gitbook).
3. **Shrink the input and steps (delta debugging).** Pays when the failure is deterministic and runs are cheap. Halve the input repeatedly down to a "1-minimal" result, where every remaining part is needed for the error. Reduced inputs also reveal duplicates. A failure that changes its message counts as unresolved, not as still failing (https://www.debuggingbook.org/html/DeltaDebugger.html). Applies to input, user interaction and code changes (https://en.wikipedia.org/wiki/Delta_debugging).
4. **Find the step where the state first goes wrong** (the owner's "which exact step"). The visible failure ends a chain of faults; debugging traces the faults back to the step where a correct state turns faulty (https://www.debuggingbook.org/html/Intro_Debugging.html). Agans: divide and conquer, start from the known-bad state (dwheeler).
5. **Change one thing at a time; compare with a known-good.** Pays whenever several factors moved at once; ask what changed since it last worked (dwheeler).
6. **Bisection over history, builds or configurations.** Pays when it worked before. `git bisect` binary-searches between a good and a bad commit; `skip` handles untestable commits, `run` automates the check, old/new terms cover non-bug properties (https://git-scm.com/docs/git-bisect). Build-level: mozregression reports a regression range between a good and a bad nightly (https://mozilla.github.io/mozregression/quickstart.html).
7. **Vary the start and the conditions (Kaner's follow-up testing).** Pays when a failure looks minor. Four kinds of variation: your behaviour (steps, inputs, order, repeat), options and settings that persist between sessions, data the program loads at start ("often overlooked"), and the software and hardware environment (https://kaner.com/?p=290).
8. **Maximize: show the worst consequence.** Pays when a bug risks being deferred as trivial; follow-up testing tries to demonstrate a more impressive failure (kaner.com/?p=290). Case: a rounding bug became a locked shopping cart (https://techblog.topdesk.com/testing/what-happens-between-finding-and-reporting-a-bug/).
9. **Generalize: uncorner, other paths, other places.** Pays before filing: reproduce with less extreme values (a more credible report); check configuration dependence; check whether the bug is new or a side effect of a fix; search the tracker knowing it may use other wording; look for the same shared code elsewhere (kaner.com/?p=290); different paths may lead to the same failure (gitbook).
10. **Externalize: impact on stakeholders, neutral tone.** Pays when the reader must decide whether to fix (gitbook).
11. **Scientific method plus a written log.** Pays when the cause is not obvious: question, hypothesis, prediction, experiment, repeat; a log of input, expectation, output, outcome; a fix shows both causality and incorrectness (debuggingbook Intro_Debugging). Agans: keep an audit trail (dwheeler).
12. **Check the plug, test the tool.** Pays when results look impossible (dwheeler).
13. **Intermittent failures.** Pays when "sometimes".
    - Brainstorm every variable (states, durations, event order); gain control of one and iterate; the failure is intermittent, the fault is not (https://demery-pivotal.github.io/blog/diagnosing-intermittent-failures/).
    - Look for thresholds and first use; keep several models in play; read outputs, not only inputs (https://developsense.com/?p=13).
    - Run alone and repeat until failure, then with neighbour tests; shift timing (chaos mode); add a short wait at a suspect spot to test a race; record/replay; verify by many retriggers (https://source.firefox.dev/docs/testing/debugging-intermittents/index.html).
    - Top flaky root causes: async wait, concurrency, test order dependency; 24% of flaky fixes changed the code under test, 94% of those fixed a real product bug (Luo et al., https://huang.isis.vanderbilt.edu/cs8395/paper/flakytest.pdf).
    - Telling a 1% from a 2% failure rate needs over 1,000 runs (https://stb-tester.com/preconditions).
    - Bach: turn the intermittent bug into a regular one; a fixed bug and an unfixed intermittent one look the same for a while (https://satisfice.com/?p=34, by summary: 404 on fetch).
14. **Compare with a reference and vary the conditions that shape the failure.** Pays for silent wrong output (giftsofprometheus talk page, below).
15. **Fix verification.** Confirm your fix is what fixed it, and fix the cause (dwheeler).

## (2) Coverage in the craft pages

Already held:
- Reproduce, cause not established: red-analysis.md "Read the red, then the truth"; bug.md "Steps and evidence" and "What makes it a bug".
- Isolate and shrink: bug.md "Steps and evidence" (remove steps one at a time; shrink the input); manual-pass.md the same.
- Vary the start state: red-analysis.md "Root cause and the evidence that tells readings apart"; manual-pass.md and deep-look.md "Vary the start on odd input".
- Known-good comparison: red-analysis.md "The control experiment"; bug.md "Origin".
- Rival hypotheses: red-analysis.md "Root cause and the evidence that tells readings apart".
- Generalize: red-analysis.md "Look around, then one bug per root cause"; bug.md "Manifestations, links, duplicates, look around".
- Flaky: red-analysis.md "Flaky"; bug.md "Verify a filed bug's fix".
- One failure per analysis: red-analysis.md "Independent and dependent checks inside one red".
- Neutral title, impact, severity: bug.md "Form and place", "What makes it a bug".
- Check the plug: red-analysis.md "Read the red, then the truth" (positive control).
- What to vary: test-design.md "Where bugs hide", "Settings with a few states".

Lacking or partial (scout grep "worst|serious|extreme|bisect|halv|first step|thresh|timing|probe" over the five pages; positive control "environment", "setting" found):
- Maximize as an active search for a worse consequence.
- Uncorner (reproduce with ordinary values).
- The step where the state first goes wrong (read the state after each step); bug.md finds the necessary steps, not the first bad state.
- Bisection over versions or builds; halving instead of one-by-one removal.
- Varying settings, loaded data and the environment as follow-up of a red.
- Intermittent tactics beyond reruns: brainstorm variables, thresholds and first use, timing perturbation, a wait to test a race, record/replay, run counts sized by statistics.
- Probe effect (observation changes behaviour).
- A written experiment log (input, expectation, output, outcome): partial ("what you tried").
- A shared component in other products.

## (3) Common investigation mistakes

- Reporting at first sight without follow-up; reporting only the extreme value (kaner.com/?p=290).
- Treating follow-up testing as configuration mapping instead of a search for a more serious failure (kaner.com/?p=290).
- Assuming the tracker's wording matches yours when searching duplicates (kaner.com/?p=290).
- Unnecessary steps, several failures in one report, blame or sarcasm (gitbook).
- Changing code or tests at random until green, special-casing the failing input (debuggingbook Intro_Debugging).
- Changing several things at once, trusting an untested tool, theories instead of symptoms, probes that change behaviour (dwheeler).
- Reading "no failure" as "no fault"; filtering out variables too early (demery).
- Retry-until-pass as the answer; reruns and ignore are workarounds (Luo).
- Bisection: skipping commits next to the culprit leaves the result ambiguous; a dirty tree spoils later steps (git-scm).
- Confirmation bias: seeking confirming rather than refuting evidence (https://par.nsf.gov/servlets/purl/10206972, by summary).

## Talks catalogue

giftsofprometheus.com reachable; search `/?q=<term>`: 119 results for "баг", 43 for "отладка". Read: https://www.giftsofprometheus.com/talks/two-bugs-that-hid-in-plain-sight-a-vllm-debugging-detective-story (lowering memory exposed one bug and was a false lead in another). Not read: the crash-investigation talk with MCP servers.

## Trail

Queries: BBST RIMGEA; Kaner follow-up testing uncorner; Zeller Why Programs Fail delta debugging; Agans nine rules; Ministry of Testing intermittent; Bolton intermittent; Bach intermittent causes; mozregression; flaky root causes Luo; BBST slides pdf (twice); confirmation bias in debugging.

Read: kaner.com/?p=290; practical-testing gitbook RIMGEN; techblog.topdesk.com; debuggingbook Intro_Debugging and DeltaDebugger; git-scm git-bisect; dwheeler Agans review; developsense ?p=13; demery-pivotal blog; source.firefox.dev intermittents; Luo PDF; stb-tester preconditions; mozregression quickstart; Wikipedia Delta_debugging; giftsofprometheus home, two searches, one talk.

Failed: 404 satisfice ?p=34, giftsofprometheus /search, BBST slide URLs; 403 Ministry of Testing articles, O'Reilly; login wall on the UW Agans PDF; SlideShare unreadable; 503 Tatham; stackoverflow blocked; Saarland PDF not extracted; Bug Advocacy sample PDF held only contents.
