# Review: craft pages, group B (t-10981SDF)

Pages at c1b71fdd. Brief: t-10954SDF. "Norms study" = t-10967SDF, "second study" = t-10957SDF. `P:n` = line n of the page.

## Verdicts

- accessibility: blocker -- an assumed candidate is judged "broken" in the model result line (F1); the key list yields false keyboard bugs (F2). failure_class: capability
- localization: fit_with_fixes -- facts match; the quick look judges formats under a test language, and the model result line breaks the page's own rules (F10-F13)
- command-line: blocker -- "nothing changed" is demanded of a partial failure (F14); a system-wide settings file is to be edited with no guard (F15). failure_class: capability
- no-environment: blocker -- existing tests and the local start are run with no look at what they connect to (F22). failure_class: capability
- group: blocker -- 5 blocking findings, each closed by a sentence; no page needs a rewrite

Every other finding is non-blocking and to be fixed in this round.

## Findings

### accessibility

1. **Blocks.** Line 118: "1.4.3 broken on the error text (3.1:1 against 4.5:1) ... Target WCAG 2.2 AA, assumed." An assumed target is a candidate, so "broken" breaks the brief (section 2, Norm order) and the ruling. Line 28 garbles the same rule: `is "not measured", not judged: "the project has no norm...` drops "not judged" from the wording to copy. The line also names no browser and is silent on zoom.
   - Line 28: `Short of a candidate, an assumed target included, is never "broken": "not judged: the project has no norm; seen <value> against the candidate <number, source>", and ask: is this the norm?`
   - Line 118: `2.1.1 and 2.4.3 held on steps 1-3 (Firefox <version>, keyboard); contrast of the error text not judged: the project has no norm; seen 3.1:1 against the candidate 4.5:1 (1.4.3, WCAG 2.2 AA); zoom not measured: not run; screen reader not measured: none on this machine.`
2. **Blocks.** Line 52: "operate every control with Tab, Shift+Tab, Enter and arrows". A native checkbox is ticked with Space, not Enter. Followed literally, a sound checkbox is reported as unusable by keyboard, which line 28 makes a bug with no norm needed. (The list is the second study's practice 6; Space is my general knowledge.) Fix: `with Tab, Shift+Tab, Enter, arrows and any other key its kind takes (Space ticks a checkbox).`
3. The snag, "time limits". Line 11 claims them; line 51 only says "give messages and expiring steps a slow person's pace", so nothing can be judged. Ruling: keep the seam. The norms study gained the criterion during this review (its section "Added by the Lead", commit 3f4c5a9d). Fix, a bullet after line 51: `A step that expires (a session, a code): the person can turn the limit off, or set it to ten times the default, or is warned with at least 20 seconds to extend it by a simple action, ten times or more (2.2.1, A). Exceptions: a live event such as an auction, an essential limit, one over 20 hours.`
4. Line 11: "and which screen reader goes with which browser". The page never says, and no study gives pairs. Fix: drop the clause; line 27 already takes the list from the project, and line 87 names what ran.
5. Line 52: "is not hidden under a sticky bar" stands as a rule for every target. It is 2.4.11, new in 2.2 (norms study, line 41), so against a 2.1 target it is no breach (line 63). Fix: add `(2.4.11, AA, new in 2.2)`.
6. Line 57: "check that its link and feedback route work". Sending through it reaches real staff. Fix: `check that its link opens, that the feedback route is there (sending through it waits for the word) and that ...`
7. Line 104: "claim no conformance and nothing about the law?" contradicts lines 25 and 117, which name the law as the candidate's source, and criterion 4. Fix: `and claim neither conformance nor that a law is met or binds the product?`
8. Laws, two lines looser than the norms study.
   - Line 35: Title III "applies to the web" drops "per DOJ" (study line 65). Fix: `applies to the web by the Justice Department's guidance`.
   - Line 37: "apps and documents 2028" drops for whom (study line 67), so a firm of 200 reads itself in. Fix: add `(public sector, large business)`.
9. Room. The page is 14,836 bytes of 15,000. F1-F8 fit if these go: the ACT sentence (line 62), the ISO/IEC 40500 sentence (line 30), the first common mistake (line 93; add another if three are wanted) and the example "A name" (line 116; four remain). Measured on a scratch copy; size in the trail.

### localization

10. Line 32: "Walk the story's screens in a test language ... and check that dates, numbers and money follow the locale." A test language has no expected format, so a date there is judged against nothing. The second study (line 143) adds a real locale for this. Fix: `Then, in one real locale other than the default, check that dates, numbers and money follow it.`
11. Line 105, the model result line, lists "German (Germany) and the test language", then judges Polish. It is silent on sorting, input and time zone, which line 87 and criterion 2 call a finding. Fix: `German (Germany), Polish and the test language, build <number>, account setting, cart to confirmation in Chrome <version>: formats held in German; one hard-coded button and one cut label broken; Polish plurals broken for few, held for the rest; sorting, input and time zone not looked at (quick look); right-to-left not applicable (no such locale); wording not measured (no native reader).`
12. Lines 25 and 102. Line 25 says short of a candidate "is not measured", then quotes "not judged": two words for one state; the ruling has one. Fix: `A result short of a candidate alone is written "not judged: ...`. Line 102 calls a plural "broken" by CLDR, a candidate on this page. Fix: add `(the project's Polish file has its own text for few)`.
13. Line 40: "Where a time is shown, read which zone it is in or implies" is all the page has on time zones, though title, action and criterion 2 promise them. Fix: `Set your own session to another zone and read one known moment again: the shown time moves with it, or names the zone it stays in, as the requirement says.` Also line 79 repeats `test-design` (its "library the product uses" line) with no pointer: add `as the test-design page says`.

### command-line

14. **Blocks.** Line 27 lists "one failing file among several" and then says "Expect ... a non-zero code and nothing changed." A copy or import that handles the good files, names the bad one and exits non-zero is commonly right; the page makes it a bug. The study asks "nothing changed" only for bad arguments (practice 3) and gives partial failure only an exit code (practice 5, `synthesis`). Fix: move that case out of the list and add `One failing file among several: a non-zero code and the file named; whether the others are done or all are left is the project's rule, else a question.`
15. **Blocks.** Line 52: "Give one setting a different value at each level", with "system file" among the levels. Line 79 holds back user configuration but not a system-wide file, so an agent edits one on a shared machine. Fix, line 52: `Set the user level through the home folder you made in scratch; the system file only in a throwaway container or by the person's word, else not measured.` Line 79: `an edit of shell profiles, user or system configuration`.
16. Line 67: "Rerun the old calls found in documents, pipeline jobs and the project's scripts on the new build". Pipeline jobs deploy, push and delete. Line 79 covers it, twelve lines later. Fix: `Read each first; run it on scratch data, and one that deletes, sends or deploys waits for the word.`
17. Line 18: "A departure from a public convention is a question, its source named", yet the page names no source, and states conventions as facts (lines 26, 28, 34, 36, 44, 46, 68). A reader will write "broken" or cannot cite. Fix, at line 18: `Conventions on this page come from the POSIX utility conventions, the Command Line Interface Guidelines and no-color.org.`
18. Line 55: "If nothing changes, your values never reached the program." The program may also ignore the next level, which is the fault sought. Fix: `If nothing changes, find which value was read before you judge: yours may not have arrived, or the program ignores that level.`
19. The first sub-heading does not name what no page holds; the study (line 126) lists it. Fix: `Not covered here: full-screen terminal programs, shell completion, installers; handle them by your own craft and report them under their own name.`
20. Row, criterion 2: "each with a non-zero code and nothing changed, or left with why" carries F14 and has no place for a failure that did not behave so. Fix: `the failures tried are named, each with its code, its message and what changed; an error that ends as success and passes unreported is a finding`. Criterion 4 asks a file listing of read-only commands too: begin it `for a command that writes, files are listed ...`.
21. Line 24 on, and no-environment line 24 on: the kinds of fault are a closed list, against `factory/RULES.md` (Every choice has an otherwise) and the brief (section 8, kinds of fault). Fix on both, last bullet of "Before you check": `The faults below are a start, never a list: another kind is tried, judged and reported the same way.`

### no-environment

22. **Blocks.** Line 19: "ask what can run here: the existing build, lint and unit tests", and line 18, "the project's own local start". A checked-in setting may point these at a shared database that a test's cleanup empties. Line 75 holds back "pointing a build or test at a shared or production service", but the agent points nothing: it runs what exists. Fix, at line 19: `Before any of these runs, read where its settings point (database, broker, outside service): one that reaches a shared or production side waits for the word.`
23. Line 53: "One large firm reports them as the top cause of its major outages." "Them" covers configuration, launch scripts, the pipeline's file, schema changes and settings; the study (practice 16) says configuration changes only, and names Google. Fix: `Google reports configuration changes as the top cause of its major outages.`
24. Line 14: "A story that does not touch anything you cannot run gets one line ... and no more work." Here that can read as "all of it runs, so stop testing". Add after the fixed sentence: `Such a story is then checked running, by the other pages.`
25. Lines 26-31 give no "what hides it", which the brief (section 4, system page, item 3) asks of each fault. Fix: `What hides it: you know what the code is meant to do and read that; a branch you skipped leaves no trace unless you list it.` Lines 69 and 75 also lack the leading `- `.

## Seam and class notes

- one road: fit -- no project, language or tool is a condition; S6 stands on all four.
- factory node: fit -- `project differs:` and `free agent:` are answered for all twelve in the brief's section 8; text alone, so any harness.
- otherwise: cases tried -- market not listed (accessibility 31, kept); norm source not listed (localization 25, kept); a way of getting a result not listed (no-environment 80, kept); fault kind not listed (dropped: F21); expiring step (no rule: F3).
- variety: fit -- no unknown value stops a stage; F24 is the one sentence that could.
- DUPLICATION AND CONSISTENCY: one unpointed repeat (F13). Zoom against narrow device, 320 px, tag and reader seams agree with `compatibility`; secrets in arguments agree with `security`; stand and double seams point and do not teach.
- tests, CODE QUALITY, architecture: not applicable -- text pages, no test, code, producer or reader in the diff.
- rows: accessibility, localization and no-environment fit, on subject, no repeat of a common criterion; command-line see F20.
- class completeness: the candidate-norm wording was walked over all six non-functional pages. Siblings outside this group, for the same fix round by their pages' writers: `security` line 27 and `compatibility` line 29 write "not measured: the project has no ..." without "not judged"; `performance` line 28 wraps the right wording in "not measured". The closed fault list was grepped in the system pages: `event-driven`, `concurrency` and `data-migrations` show no such line either (grep only, those pages not read whole).

## Spot-checks

Accessibility, every standard and law line (29-40) against the norms study, lines 36-74: WCAG dates, levels, 4.1.1, ISO, EN versions, EAA, WAD, UK, Title II, 508, Ontario, Australia, India, Israel, Japan and Brazil agree. No wrong date or level; F8 holds the two loosenings.
- accessibility: Title II dates (study 63), Canada dates (67), 143 barriers and 29% (second study 90): agree.
- localization: IBM expansion figures (126), CLDR 49 categories (128), Android pseudolocales (145): agree.
- command-line: codes 127, 126, above 128 (58), negative signal number (61), Bats pipe and `! cmd` (74): agree. The writer's own controls are craft; none states an unsourced tool fact; F14 and F18 are wrong inferences.
- no-environment: weak areas of code scanners (59), one half of a contract (50), outages (60: F23). The labels are craft and match the study's three states (83).

No page invites a claim of conformance or law.

probe: none -- text pages, no new code behaviour.

## Trail

- Whole: the dispatch header, the brief, four pages, four rows, the five studies (norms study re-read after its 22:03 UTC addition), `stand`, `manual-pass` (Craft).
- In part: `factory/RULES.md` (to Writing factory code, Universality, One action, Continuity), `test-doubles`, `automate`, `compatibility`, `report`, `bug`, the other seven new pages (safety and autotest sub-headings, or grep at the seams), `craft-pages.yaml` (common).
- `git status --porcelain`: empty before writing. `check_page.sh` on the four pages: `page check: ok` each.
- F9: replacements applied to text in memory by a scratch script (`scratchpad/t-10981SDF-1/a.py`); the page was not edited. Result: 14,989 bytes, four examples left.
- Not looked at: web sources behind the studies; the pages in use by an agent.
