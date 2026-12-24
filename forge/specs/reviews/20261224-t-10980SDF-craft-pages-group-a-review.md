# Review: craft pages, group A (t-10980SDF)

Reviewed at c1b71fdd: performance, security, privacy, compatibility and their row files. "Brief" is the 24.12 craft-pages brief; study A2 = t-10955SDF, B2 = t-10956SDF.

## Verdicts

performance: blocker -- a few runs' median can be called "held" against a percentile target (1); bulk data on a shared stand has no guard (2)
security: blocker -- its control lets an expired session pass for a refusal (6); a crawling scan runs without the word (7); norm wording (8)
privacy: blocker -- moving the clock on a shared stand can purge others' records (12); an invented address may be a real person's (13)
compatibility: blocker -- a stated look can never be "broken" (17); old build over a person's own install (18); norm wording (19)
group: blocker -- 10 blocking findings, each closed by a sentence or two; structure, sourcing and most seams are sound
failure_class: capability; for 17 partly spec (brief section 7 gives the criterion as "broken means a function lost", with no exception)
rows (criteria): fit_with_fixes -- all on the brief's subjects, none repeats a common one; one changes with 17
one road: fit -- no project, language or tool is a condition (S6)
project differs / free agent / harness: fit -- brief section 8; the pages are text alone
otherwise: fit_with_fixes -- tried: a project's own depth word (kept), an odd result (kept), no second browser (named), an unlisted norm (no door on security, 10)
variety: fit_with_fixes -- no stage stops; two checks end "not measured" though a move exists (4, 16)
duplication and consistency: fit_with_fixes -- 6, 8, 9, 15, 19
code quality, tests: n/a -- texts only; probe: none -- no new behaviour in code
class completeness: harm on a stand, false "held", false "broken", norm wording and dead ends walked on all four pages

## Findings

### Performance

1. BLOCKS. L38 "Run the same flow several times as one user and give the median and the spread, with the count." Nothing says what to do when the target is a percentile. Input: target "95th percentile under 1 s", 7 runs, median 0.9 s, slowest 1.9 s. Output by the page: "held". That is a claim beyond the evidence (brief section 2; A2 practice 6). Add: "A target set at a percentile is judged only at that percentile. A handful of runs cannot give a 95th: give the median and spread, and write not measured, too few runs, with how many it needs. Where runs fall on both sides of the line, say so; that is not held."

2. BLOCKS. L42 "Time the flow with a large data set too, on an own account as the `test-data` page says". `test-data` says to make data through the product's API, so a weaker agent loops thousands of creates on a shared stand. The page's definition of load does not catch it: the purpose is data. Add: "Use a large set that exists, or make it by the project's seed on a stand only you use; filling a shared stand waits for the word." Add the same to the L71 list.

3. L28 "write "not measured" with "not judged: ..."". A value was measured, and the page's own Outcome and How checked say "not judged". Fix: drop `"not measured" with`.

4. L64 "Delay an answer on purpose ... (a double's slow reply ..., a test copy with a pause) ... By hand, the same clock or method times it." With only a deployed stand neither exists, so by S7 every good time becomes "not measured"; the last sentence is unclear. Replace it: "With only a deployed stand, time a wait of known length by the same means, such as a scratch page that answers after three seconds."

5. Smaller, in the same round:
   - L40 "the build before the change, for one": add "on a stand that already runs it or in a local copy, never by putting an old build on a shared stand".
   - L42 "Vary users and data between runs" sits against L39 "Keep the conditions the same": add "use the same set of varied data for both builds".
   - L87 "decay over time needs a long run, which is load" contradicts the page's definition of load. Fix: "needs an endurance run, which is planned and waits for the word like load".
   - L108, the good "measured step", names no stand, device, network or tool, gives the baseline no spread and no judgement, against L79. Add "test stand, desktop browser, office network; before: median 0.8 s, from 0.7 to 1.0 s; not judged: the project has no norm".
   - L112: "held, median 0.9 s" has no norm for 0.9 s, no build, and does not say what 2.1 s is (median?). Add them.

### Security

6. BLOCKS. L40 "first send the request as the allowed user and see it work, then change only the thing under test", and L65 "the first account reads its own object by the very request then refused to the second". This proves the request is well formed, not that the second account works. Input: B's session has expired, so B is refused. Output by the page: "held", the hole untested. The shipped pages teach the other half: `check-selection` "a permission refusal needs an allowed call by the same account", `test-code` "the same credentials making an allowed call". Add to L40: "For a refusal by identity or role, also see the refused account make an allowed call with the same session: an expired session refuses everything." Add B's own read to L107 and L65.

7. BLOCKS. L58 "It still sends requests, so point it only at a stand you may use; adding it to the pipeline needs the team's yes." A crawler follows links by itself, and on a signed-in stand a link can delete or sign out. Without the word, brief section 3 allows only "tools that only read what the product already sent"; here the word is asked for the pipeline, not for the run. Fix: "It crawls by itself, so a run outside a pipeline that already has it waits for the person's word, for the stand they name"; add "a crawling scan; installing a scanner" to the L70 list.

8. BLOCKS. L27 "write "not measured: the project has no norm; seen <what> against the candidate <requirement, source>"". Against the ruling: something was seen. Fix: replace "not measured" with "not judged".

9. L11 claims "tampered input, tokens and sessions, uploads, redirects, injection ... weak settings", and `api-and-contract` sends here "injection, tampered tokens, batching or aliases used to slip past a rate limit, a schema browser or debug endpoint left open"; `event-driven` sends "attacks on a webhook address". The page teaches one general bullet (L43), and its first example is the plain access check that `api-and-contract` owns. Add a bullet: "By hand, on your own data: change one character of your own token and resend it; put a harmless mark-up tag in a new text field and see it shown as text; give a redirect an address at an outside `.example` host; upload a harmless file whose name and content disagree; send a webhook with a wrong signature; open the debug or schema page the project's own documents name." The list is mine, not the study's: mark it a start. Swap L107 for one of these, weak and good.

10. L26 "ASVS 5.0.0, level 2, which the OWASP Developer Guide describes as the level for most applications". B2 marks the guide's chapter list as that of 4.0.3 and the wording as "NOT verified against the ASVS 5.0 document itself". L26 also asks for "each by its number"; an agent that cannot open the text will quote 4.x numbers from memory. Add: "(the guide was written for an earlier version). Quote a number only from the opened text; else describe the requirement in words and say the text was not opened. A standard not named here is taken the same way, with its source." (Brief section 2.)

11. Smaller, in the same round:
   - L46 "At the first proof of a hole stop ... report at once, privately to whoever answers for the product": an agent may write to an outsider, or drop the remaining checks. Fix: "stop on that hole, tell the person who gave you this request at once, and go on with the other checks."
   - L108 good example has no allowed call before sign-out, against the page's own rule. Add "listed orders before sign-out;". L109 likewise: add "another field sent in the same update was saved".

### Privacy

12. BLOCKS. L52 "Retention time is moved with the project's clock hook as `test-doubles` says". On a shared stand, moving the clock past the limit makes the purge job delete everyone's old records. `background-processes` puts "moving its clock" on a shared stand under the word; this page does not. L44 "Delete your own account" also never points to `stand` (brief section 3: "Destructive actions go by `stand`"). Fix L52: "only on a stand no one else uses; on a shared one it waits for the word". Add to L69: "moving the clock or running a purge on a shared stand; restoring a backup". Add to L44: "where the `stand` page lets you". L44's "Try to get the data back" needs "by the product's own means".

13. BLOCKS. L39 "Create a fresh account with an invented name and email that no other run uses". An invented address at a public mail provider can belong to someone, who then receives the product's mail: a real person's data and a message sent. `test-data` has no rule on this (searched, 0 hits). Add: "Use an address at a reserved name (ending `.example`) or a mailbox the project owns, never an invented one at a public provider."

14. L45 "the export holds all the account's data in a machine-readable form". B2 practice 8 sources the format, not "all"; completeness stands only under a `synthesis` tag. Read as a norm it gives a false "broken". Fix: "the export holds what the product says it holds, in a machine-readable form".

15. Taught twice inside the group: security L33 looks for "email" in addresses and L44 for "card data" in logs; privacy L42 looks for "tokens" and L43 for "card data". Brief section 6 gives personal data to privacy, secrets and tokens to security. Fix: drop "email" and "card data" from security, "tokens" from privacy L42.

16. L52 "with no hook it is not measured": there is a move first. Add "look for a test record already older than the limit; else not measured".

### Compatibility

17. BLOCKS. L78 "A difference in looks is not broken unless it makes content harder to understand or use", with the Outcome and row criterion 3. Input: the story says the banner is green with the logo at the left in every supported browser; one shows it grey. Output by the page: "held". This contradicts the page's own S2 (a stated requirement is checked like any other) and overrides a project that keeps visual baselines, which L57 allows. Add to L78: "or a requirement or the project's own visual baseline sets the look". Criterion 3: "... a difference in looks alone reported as broken where no requirement or baseline sets the look, or a lost function passed as cosmetic, is a finding".

18. BLOCKS. L44 "put the previous version on the target, make data with it, upgrade, and open that data ... and the way back where one exists". On the person's own machine this replaces the client they use and moves or loses their data; the L69 list guards only "shared" software. Add to L44: "Use a separate install or a throwaway profile, never the copy a person uses." Add to L69: "replacing an installed client on a machine or device a person uses".

19. BLOCKS. L29 "write "not measured: the project has no list; seen <what> against the candidate <list, source>"". The target did run. Fix: "not judged: the project has no list; seen ...".

20. L42 "add emulators and virtual machines for breadth. Why: an emulation is a browser pretending to be a device, and your code never runs on the phone". The source (A2, DevTools device mode) says this of a browser's device mode only; A2 states that "a virtual device that runs the OS and a resized desktop viewport are different things". Fix: "Why: a browser's device mode only pretends to be the device; a system emulator runs the system but not the phone's own hardware. Say which one ran." Add "system emulator" to the kinds in L75.

21. Examples against L75, which says a result without version, system and screen "cannot be read": L110 gives "(versions from the run log, real)", with no system or screen; L107's broken item names neither the version nor a target without the fault, as L78 asks. Write invented versions, systems and screens into both.

## Seam and class notes

- The norm wording also departs from the ruling in accessibility L28 and localization L25: for the Lead to give to their groups in this round.
- Seams that hold: performance with concurrency, data-migrations and background-processes (duration); compatibility with accessibility (narrow screen), command-line and data-migrations.
- Size: performance 13,330 and security 13,217 bytes before the fixes; the cap is 15,000.

## Spot-checks

- Performance (A2), all match: Web Vitals 2.5 s, 200 ms, 0.1 at the 75th percentile; the seven-second rule of thumb, syllabus v1.0 2018; a failed k6 threshold exits non-zero.
- Security (B2): ZAP baseline, one minute, passive rules only; Top 10:2025, access control first; Safe and Protected modes: match. ASVS level wording: finding 10.
- Privacy (B2): Art. 5(1)(c) quote; Art. 25(2); EDPB "neither exhaustive nor binding"; the seven LINDDUN types: match. Export: finding 14.
- Compatibility (A2): GOV.UK list, February 2026, 98%; Baseline 30 months; 320 CSS pixels; Playwright engines not branded: match. Emulation: finding 20.
- Negative, for 9: webhook, signature, forged, debug, schema browser, alias, batch: 0 hits in security; control "token" in the same search hit.
- Negative, for 13: @, e-mail, .example, domain: 0 hits in `test-data`; control "large|bulk|volume" in the same file hit.

## Trail

- Read whole: dispatch header, brief, the four pages and rows, the four studies, `api-and-contract`, `stand`; RULES.md with some long lines of its first half cut.
- By search only: `test-data`, `test-doubles`, `test-code`, `check-selection`, `manual-pass`, `bug`, and the eight other new pages at the seams.
- Not looked at: the web sources behind the studies.
- Commands: `git status --short` (empty at the start), `git log --oneline -3` (head c1b71fdd), `check_page.sh` per page: `page check: ok` four times. Nothing but this file was written.
