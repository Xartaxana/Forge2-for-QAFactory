# Brief: twelve new craft pages, one form (t-10954SDF)

For the twelve writers (one page each) and their critics. Read it whole, then your study, then three shipped pages as models: `factory/craft/test-doubles.md` (sub-headings, "Why:"), `api-and-contract.md` (neighbours, weak and good examples), `levels.md` (short). On form this brief beats a study; on a fact of testing practice the study wins, and you say so in your hand-back.

Never copy into a page: this brief's section, S and F numbers, task or record ids, paths under the forge folder. The sentences marked S1-S7 are copied word for word, without the number, angle brackets filled.

Rulings, closed:
- Depths are four, as the owner said on 11.12.2026 (record W-504PKP): a quick look, a manual check, written test cases, autotests. The plan's reading of three is replaced (decided by the Architect, until the owner's word).
- Load and active scanning run only with the person's word and never on production. No truth-table row is touched.
- The six non-functional pages (performance, security, accessibility, privacy, localization, compatibility) are organised by the four depths. The six system pages (event-driven, command-line, concurrency, background-processes, no-environment, data-migrations) are organised by what can go wrong and how it is checked, and use a depth word only where a check's cost differs by depth (decided by the Lead, until the owner's word).
- Each page is grounded in its study (record W-783CWD, 24.12.2026); examples are a start, never a required list.
- Bugs, reports and manual passes go by their shipped pages; no new page brings its own form of any of them.
- The owner's words of 24.12.2026 (record W-785CWD, relayed by the Architect's session): all twelve pages are written now, the ones that were to wait for a gap in practice included; the accessibility page takes norms and legislation into account (section 2, "Accessibility: norms and legislation").

## 1. Depth vocabulary

For you, not copied into a page; a page says only what each depth means for its own type.

| depth | what it is | what it adds | what it can say |
|---|---|---|---|
| a quick look | a look with the type in mind along the flow the work walks anyway, with what is at hand: no new tool, no load, no attack | the start | what was seen on the path walked; a suspicion with what would settle it |
| a manual check | a pass made for this type over the whole flow the story touches, by the type's own means (a second account, keyboard only, repeated measurement, another device), evidence kept | purpose, whole flow, repetition, error branches | a result word per item |
| written test cases | the checks written before they run, each with norm, data, conditions and expected result, so another person can repeat them | norm and values chosen beforehand | the same, comparable between builds |
| autotests | those of the cases that earn code by the `automate` page, kept running | a guard on every later build | what the code can see, no more |

- Each depth includes the ones before it. Autotests never replace the part only a person can judge; the page names that part.
- A depth is no permission: "autotests" does not allow load or an active scan.
- At a quick look a suspicion is followed only far enough to say what was seen and what would settle it; the deeper depth is proposed, never taken silently. A clear fault is written as a bug at any depth.
- `check-selection` already uses "depth" for critical, normal or low depth of one check, by risk. In a new page write "how deep to go for <type>" or the depth's name, never a bare "depth".

S1 (non-functional pages, first bullet under "How deep to go"):

> How deep to go: the person's words in the request, else the project's recorded answer for this type, else what the project itself does or writes for it, found by you, else a quick look. A request that asks for <type> itself and names no depth gets a manual check. A depth the project names in its own words is kept under its name and done as the project describes it; where nothing describes it, lead the work by your own craft and say what was done and what was not.

A page never names the knowledge key, the file of the answer or the onboarding question.

S2 (non-functional pages, next bullet):

> A requirement about <type> that the story states is checked like any other requirement, however deep the look, within what waits for the person's word; how deep to go decides only what is looked at beyond it.

S3 (every page: next bullet on a non-functional page, last bullet of the first sub-heading on a system page; the inner "<why>" stays, it is the reader's slot):

> A story that does not touch <type or kind of system> gets one line, "not applicable: <why>", and no more work.

## 2. Norms, result words, limits

### Norm order

Non-functional pages carry this under "The norm"; a system page takes expected results from the requirements and the project's rules, and uses a public source only the same way.
1. The project's own norm: a target, a browser list, a conformance level, a list of locales, a privacy notice.
2. The project's practice, found by the agent: limits its tests hold, what its pipeline runs, what earlier releases were held to.
3. A public number or standard as a named candidate: "candidate norm: <number>, source: <name>". Never a verdict.

Rules a page keeps:
- Short of a candidate is not "broken". It is "not judged: the project has no norm; seen <value> against the candidate <number, source>", plus one question: is this the norm?
- Harm to a person needs no number: another account's data shown, a flow nobody can finish by keyboard, data lost or doubled, a secret in a log. That is a finding by the `bug` page, at any depth.
- A vague wish ("fast", "secure", "works everywhere") is said unmeasurable, answered with one candidate and its source, and asked once by the `questions-to-person` page; work goes on.
- A norm from a source the page does not list is taken, its source named. The norm is set before the run.
- A public number stands in a page only when the study sources it; name the source in words, with a standard's version.

### Accessibility: norms and legislation

The owner's word (record W-785CWD). Only the accessibility page carries this, under "The norm", from the study `20261224-t-10967SDF-practice-accessibility-norms-and-law.md`; nothing the study does not source.
- The norm is found in this order: the project's own stated target (standard, version, level) and its accessibility statement where it has one; else the law of the market the product is offered in, which may make a standard and level binding; else one question to the person, once: which market, and which standard and level, does the project hold itself to?
- The page names the standards with their versions and levels, and the main laws that point at them, as a start, never a list: each law in one line with whom it binds, the standard and level it points at, and since when, as the study gives them. Each is a candidate norm with its source, until the project or the person says which applies. A jurisdiction the page does not name is handled the same way: its law is found, named and asked about.
- What a law asks beyond the technical standard (a statement, a way to send feedback, a decision that a fix is a disproportionate burden) is the organisation's to make; the reader's work feeds it: which criteria were checked, on which screens, by which means, with what left out.
- The reader never writes that the product complies with a law or conforms to a standard, and never that a law does or does not bind the product: that is a reading for the project and its lawyer. The forbidden-conclusions row for accessibility holds.
- The accessibility page may use the whole 15,000 bytes.

### Result words

S4 (every page, first bullet under "What the result says"):

> Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.

Then one bullet with the conditions without which this page's result cannot be read (compatibility: engine, version, real or emulated), and one with the limits of the method, said beside the result.

On the `report` page held is "checked and clean", broken is "checked and found something", not measured is "could not check". On the `manual-pass` page held is its pass, broken its fail, not measured its inconclusive. Point to them; do not redefine their parts or the delivery word.

What a page does not cover: its first sub-heading says which page holds it (section 6), or, where none does, "not covered here: <what>; handle it by your own craft and report it under its own name". The reader's work names what was not looked at, with why, beside what was.

### Conclusions no page may let its reader write

Each page names its own once, under "What the result says", with the wording that stands instead. The forbidden words never stand as a verdict, examples included, except after "Weak:".

| forbidden from one story | what stands instead |
|---|---|
| "secure" | "In this flow, with these accounts, these checks found nothing: <list>. Not looked at: <list>." |
| "accessible", "conforms" | "These criteria held on these screens, by these means: <list>. Not judged: <list>." |
| "compliant", "legal", "anonymous" | "What the product does matches or differs from what the project says it does: <where>. A legal reading is for the project's lawyer." |
| "fast", "handles the load" | "<value> at <percentile> over <n> runs on <stand>, against <norm>." A test stand promises nothing for production. |
| "translated correctly" | "No raw key, cut text or wrong format seen in <locale> on <screens>. The wording needs a native reader." |
| "works everywhere" | "Works on <engine, version, device or emulation>. Not run on: <list>." |
| "thread-safe" | "<n> attempts with <this overlap> gave no wrong outcome; a narrower window is not ruled out." |
| "the migration is safe" | "On this copy, of this size and age, counts and compared values match; the way back was or was not tried." |
| "events are never lost" | "These failures were made at these points; the outcome after each: <list>." |
| "the program works" | "These calls, in this shell and system, gave these codes and outputs." |
| "the job is reliable" | "These runs, this interruption, this repeat: <outcome of each>." |
| "tested" with no environment | "Shown by reading, by <n> local checks and by a double of <side>; never seen running: <list>." |

## 3. What needs the person's word

Common to all pages:
- Load is more requests, at once or per second, than the people of this flow would make by hand, sent to see how the product stands it.
- Active scanning is a tool that by itself sends attack inputs, guesses addresses, names or passwords, or changes data to see what happens.
- Both need the person's word for the named stand, asked once at the first need; neither ever runs on production or against a side the project does not own, whatever the word.
- Without the word stay with what one person does by hand and with tools that only read what the product already sent. A handful of parallel requests at one own record, to show a race, is no load: say how many, and only where the `stand` page lets you break things.
- Destructive actions go by `stand`, real people's data by `test-data`. Writes outside the project, uploads to an outside service, installs and new accounts wait for the word.
- At the first proof of a hole stop: the least data that proves it, none of it in artifacts, then report.

S5 (every page, under its safety sub-heading; drop the last sentence only where nothing on the page can be load or a scan):

> These wait for the person's word, for the stand they name: <the page's own list>. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.

| id | own list (the study may add) |
|---|---|
| performance | any load; a measurement that costs money or messages people |
| security | an active scan; password guessing; anything that may stop the service |
| accessibility | an exclusion or changed rule in the project's scan settings. Sessions with disabled people are the project's research, never arranged or imitated by the agent |
| privacy | opening real people's records; deletion or export on an account not its own; sending captured traffic out of the environment |
| localization | writing to translation files or a translation service; changing the language of a shared machine or device |
| compatibility | uploading a build to a device service; installing browsers, systems or emulators |
| event-driven | publishing to a topic or queue others read; purging or replaying a shared queue |
| command-line | a command that deletes, overwrites or sends, outside a scratch folder |
| concurrency | more than a handful of parallel requests; holding a lock on a shared stand |
| background-processes | starting, stopping or rescheduling a job on a shared stand; moving its clock |
| no-environment | bringing up a paid or shared environment; reading production in place of the missing one (writing to it never) |
| data-migrations | a migration or its way back anywhere but on a throwaway copy; a copy of production data |

## 4. Page form

### File, title, sections

- `factory/craft/<id>.md`, ASCII only, LF line ends, one newline at the end. Line 1: `# <title>` of section 7, word for word.
- Exactly four level-two headings, in this order: `## Outcome`, `## Craft`, `## How checked`, `## Examples`. No other line starts with `## `, inside a code block either: the checker reads it as a section.
- Outcome is one paragraph of at most 600 characters: the factory copies it into the index every request reads. It says alone what the finished work holds, and what is said when something could not be checked.
- Craft holds `### ` sub-headings with bullets of one to four sentences.

Non-functional page, in this order:
1. `### What this page covers and where its neighbours begin` (seams, S6)
2. `### How deep to go` (S1, S2, S3)
3. `### The norm` (order, the type's vague wishes with candidates)
4. `### A quick look`
5. `### A manual check`
6. `### Written test cases`
7. `### Autotests` (and what they cannot see)
8. `### Proving the tool sees the fault` (S7)
9. `### What waits for the person's word` (S5)
10. `### What the result says` (S4, conditions, limits, the forbidden conclusion)
11. `### Common mistakes` (three to six, none already said above)

System page, in this order:
1. `### What this page covers and where its neighbours begin` (seams, S6, S3)
2. `### Before you check` (the promises this system makes, where its state can be read)
3. three to six sub-headings named after what goes wrong, in plain words (`### The same message comes twice`), each saying how the fault looks to a person, how to make it happen, what to read to judge it, what hides it, and its own control: how the reader shows that this fault, made on purpose, is seen by the same means (for a second delivery: a trace that it happened; no trace is "not measured")
4. `### Proving the check can see the fault` (S7; it points back to the controls above and adds none)
5. `### What waits for the person's word` (S5)
6. `### What the result says` (S4, conditions, limits, the forbidden conclusion)

S6 (every page):

> Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.

S7 (every page, then one or two bullets with its own known-bad case):

> A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.

Known-bad cases, replaced by a better one from the study (on a system page the case below is one of several: each fault sub-heading has its own):
- performance: an answer delayed on purpose by a known time shows in the measured value;
- security: the first account reads its own object by the call then refused to the second; for a scanner, a target made vulnerable on purpose;
- accessibility: an image with no text alternative, put into a local copy, is reported;
- privacy: an invented email is found where it must appear before it is said absent elsewhere;
- localization: a string known to be translatable changes under the test language;
- compatibility: the run prints its engine and version; a feature one target lacks fails there;
- event-driven: a message known to be bad is seen in the place for parked messages;
- command-line: a call known to fail gives a non-zero code through the same wrapper;
- concurrency: the check goes red on a copy with the guard removed or a wait in the gap;
- background-processes: a job made to fail is seen as failed where the result is read;
- no-environment: the local check goes red when the changed line is broken on purpose;
- data-migrations: a record changed on purpose in the target copy is reported.

### How checked: what you write, what is added

You write, a blank line between parts:
1. `## How checked`, then this line exactly:
   `Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:`
2. Three to five bullets beginning `- `: questions the reader answers from their own work with this page alone.
3. This line exactly:
   `A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.`
4. This line exactly, then a blank line and `## Examples`:
   `Where your work has a critic, it also reads your work against these:`

The generator, run by the index's builder, replaces line 4 and all after it up to the next heading by that same line, the index's six common criteria and your row's criteria. So:
- without line 4 it refuses ("missing generated block"); do not type criteria yourself;
- after line 4 only blank lines and `- ` bullets are allowed before `## Examples`;
- no heading of any level, and no line starting `# `, inside How checked: the section would end there;
- lines 1 and 3 stand exactly once.

### Examples, voice, size

- First a line saying the product is invented and the examples are a start, never a list. Then four to eight, weak and good side by side ("Weak: ... Good: ..."), one of them a result line in the words of S4 with conditions and limits.
- One invented product per page, none the shipped pages use (parking permits, library, gym, room and seat booking). No real company or person; hosts end in `.example`.
- Write to "you", in short plain sentences. End a rule with `Why: <one sentence>` where the reason is not plain. Say what to do, how to see it worked, what hides the fault. A list of names is not craft.
- Every open list says "a start, never a list" or what happens to a case it does not name.
- At most two tools per purpose, "for example"; none is a condition. Explain a term at first use in half a sentence.
- Before generation 8,000 to 13,000 bytes, never over 15,000: every request that opens the page pays for it. Cut what a good tester does unasked; keep the traps.

### Tokens the checks refuse

In a page and in a row:
- Any byte outside ASCII: long dash, curly quote, arrow, accented or foreign letter. Name the character instead: "a letter with an accent (U+00E9)", "an Arabic string". Never write a backslash followed by u and four digits.
- W, D, L, FR, AR or FH in any case, then a hyphen and a digit. Traps: the locale tag of world Arabic (`ar` hyphen 001), a style class (`w` hyphen 100), a requirement id (`FR` hyphen 1). Use ids like `R-4`.
- C, digits, hyphen, digits (C4 hyphen 12). `C-9` is allowed.
- The capital tokens X1 to X7, D1 to D4, W1, OB.1; G1 to G6 with a dot and a number, C or P. Traps: "D1" for a day, "W1" for a week, "X1" for a device. Say "day 1", "user A".
- `refs:`, `slices:`, `amend:` followed by A or D and a number; the word `forge` followed by a slash, also after a hyphen; AGENTS, CLAUDE, COORDINATOR, BOOT, PRINCIPLES with `.md`, in any case.
- A line shaped like a tool's refusal: a word in capitals, then `(exit; ...):`, some text, two hyphens and `doors:`. Describe such a line in words.
- Any file name ending `.yaml` (or `.yml`): say "the interface description", "the pipeline's file". Any `factory/data/` or `factory/craft/` path: name a page by its id in backticks. No factory command or role.
- What looks like a secret: a quoted value of 16 or more letters after `password`, `api_key` or `access_token`; Bearer with a long value; key prefixes; a line starting `Authorization:`, `Proxy-Authorization:`, `Cookie:`, `Set-Cookie:`, `X-Api-Key:` or `X-Auth-Token:` with a value; `secret_key` with a value; a signed web token (three parts joined by dots, the first beginning `eyJ`); the first line of a private key. Write `<token>` or say it in words: security and privacy pages meet these most.

In a row also avoid words another check counts in the index: integration, e2e, exploratory; critical, major, minor, trivial, blocker; "actual result", "steps to reproduce", "product bugs", "look first", "left to you".

## 5. Rules that already have a home

Point in one clause ("as the `test-data` page says") and add only what the type changes. The pointer never replaces the instruction: your sentence must say what to do.

| rule | home | what a new page may add |
|---|---|---|
| who may call, another user's object, a repeated call, paging, limits, error shape, breaking change, contracts; a consumer given the same message twice or two out of order keeps its promise; where a malformed message goes | `api-and-contract` | attacks beyond an access rule; for messages only what that page lacks: late, lost, replayed, the state that comes right later, chains, counts on both sides |
| own data, names, cleanup, masking, odd strings | `test-data` | data this type needs (a second tenant, old-shape records) |
| classes, edges, state models, combinations, permission matrix, clock, concurrent actions, old version as oracle | `test-design` | the technique the type leans on, its values |
| walking as a user, evidence, what a person perceives, control behind "nothing changed" | `manual-pass` | the type's way of walking, its known-bad case |
| report parts, proven or not, delivery word | `report` | conditions and limits beside the result |
| form of a bug, severity, origin | `bug` | evidence a bug of this type needs |
| when and how to ask, assumptions | `questions-to-person` | the one question this type usually needs |
| hypothesis, impact, depth of a check by risk, oracle, refusal, absence | `check-selection` | typical hypotheses |
| real side first, kinds of double, failures on demand (the duplicate, the wrong order, a crash between the write and its acknowledgement), fake clock | `test-doubles` | which side is usually substituted, what that hides |
| safe to break, blocks and owners, another stand, shared resources | `stand` | what of the stand changes the result |
| what earns code, disposition, no test base | `automate` | which checks of the type repeat well, which never |
| lowest level that shows it | `levels` | the level where the type's faults show |
| reading a red, control run, flaky, how many runs | `red-analysis` | the type's usual false reds |
| asserts, waits, no sleep, can a test fail | `test-code` | what to assert |
| form and place of a case | `test-case` | fields the type needs (norm, conditions) |
| what a change touches | `impact-analysis` | places a code search misses |
| places at risk, running a regression | `regression` | a pointer only |
| breaking a flow live, one cell with a control | `deep-look` | this system's ways to break |

Attacks in depth and load, which `api-and-contract` leaves out, now live on `security` and `performance`.

## 6. Seams between the twelve

Studies stand in `forge/specs/recon/`; the writer's dispatch gives the exact names, never searched for. A, B, C are a pair each: the study of 11.12 and its second pass of 24.12, both read. A: `20261211-t-10112PKP-nfr-practice-performance-compatibility.md` and `20261224-t-10955SDF-practice-performance-compatibility.md`. B: `20261211-t-10113PKP-nfr-practice-security-privacy.md` and `20261224-t-10956SDF-practice-security-privacy.md`. C: `20261211-t-10114PKP-nfr-practice-accessibility-localization.md` and `20261224-t-10957SDF-practice-accessibility-localization.md`; the accessibility page also has `20261224-t-10967SDF-practice-accessibility-norms-and-law.md`. Where two studies differ on a fact, the one of 24.12 wins (its sources were fetched that day) and the hand-back says so. "new" is one study of 24.12, `20261224-<task>-practice-<subject>.md`.

| id | owns | leaves to a neighbour | study |
|---|---|---|---|
| performance | time a person waits, percentiles, repeated measurement, load, size sent, duration of any work | wrong outcome in overlap: concurrency; a job missing its window: background-processes; the documented call limit: `api-and-contract` | A |
| security | ways around a rule: tampered input, tokens and sessions, uploads, redirects, injection, secrets in logs, answers and code, weak settings | the plain access check and another user's object: `api-and-contract`; personal data the product may hold: privacy; a secret in program arguments: command-line | B |
| accessibility | keyboard, focus, screen reader, contrast, zoom and reflow, captions, time limits, target size, errors told to everyone; which reader goes with which browser | the same flow on other devices: compatibility; the words in another language: localization | C |
| privacy | personal data: what is asked and why, consent, outside requests, copies in logs and exports, retention, deletion, a person's own copy | an attacker's way to it: security; masking test data: `test-data` | B |
| localization | languages, scripts, direction, text growth, formats, plurals, sorting, untranslated text, input in other scripts, how a time zone is shown | which moment is meant, clock changes: `test-design`; screen width as such: compatibility | C |
| compatibility | engines, browsers, devices, screen sizes, systems, input kinds, upgrade of an installed client; other software side by side where the project names it | zoom, contrast, readers: accessibility; an interface's old consumers: `api-and-contract`; shells and pipes: command-line | A |
| event-driven | delivery: twice, out of order, late, lost, malformed, replayed, parked; the state that comes right later; chains across services | the life of the handling program: background-processes; two handlers on one record: concurrency; message schema: `api-and-contract` | new |
| command-line | arguments, help, exit codes, output and error streams, pipes, machine output, files, interruption, order of settings, prompts with no terminal | a program that keeps running: background-processes; the supported systems: compatibility | new |
| concurrency | two actions on one thing in overlap: lost update, double spend, check then act, deadlock, stale read; how to force the overlap, what a count of attempts says | one call repeated later: `api-and-contract`; many users at speed: performance; order of messages: event-driven | new |
| background-processes | a job's or worker's life: schedule, missed or doubled run, overlap of runs, crash and restart midway, retry and giving up, stop, who learns of a failure | delivery to it: event-driven; forcing an overlap: concurrency; duration: performance; clock changes: `test-design` | new |
| no-environment | what to do when nothing runs: what reading proves, what runs locally or in a throwaway copy, what a double proves, in which order, how each result is labelled, what is handed over | finding and blocking stands: `stand`; building the double: `test-doubles`; disposition of a check: `automate` | new |
| data-migrations | moving or reshaping stored data: counts and values, old and odd records, old and new program side by side, stop and resume, a second run, the way back, real size | making records: `test-data`; the job as a job: background-processes; speed: performance; two versions as an oracle: `test-design` | new |

Contested rules, one home each:
- one outcome for a message handled twice: event-driven; background-processes says "a retried job goes by the same rule";
- two runs of one job overlap: background-processes; concurrency gives how to force it;
- a job resumes after a crash: background-processes; data-migrations adds its counts;
- old and new program on one shape of data: data-migrations;
- logs and exports: personal data privacy, secrets and tokens security;
- session end and token reuse: security;
- narrow screen: compatibility for devices, accessibility for zoom to that width; each names the other once;
- right-to-left layout and text growth: localization;
- encoding and language of program output: command-line;
- a state that comes right later: event-driven for the bound and its source, `test-code` for how to wait;
- a result seen only on a double: `test-doubles`; no-environment gives the label;
- a message given twice, two out of order, a malformed one: the rule and the promise are `api-and-contract`'s, making them on a double is `test-doubles`'s; event-driven points to both in a clause and teaches only what they lack (late, lost, replayed, proof that the second delivery happened, counts on both sides, chains);
- retries that run out, the parked or dead item, the backlog after a stop: background-processes for a job, event-driven for a message; each names the other once;
- work queued or an event sent inside a transaction that then rolls back, or committed with nothing sent: event-driven; background-processes points;
- locks a migration takes while the product runs: data-migrations; concurrency gives how to force an overlap, performance how long it lasts;
- the language a page declares for readers: accessibility; localization points;
- "in sequence first, then at once, count what is stored": `test-design` already teaches it; concurrency points, and adds how to force the overlap and what a count of attempts says.

Any other rule that fits two pages goes where its reader looks first; name it in your hand-back.

## 7. Index rows

Each page gets one new action of its own and no shipped action. Why: the planner of a request picks actions and gets their pages; twelve pages under a wide action such as `choose-checks` would be offered to every request. No writer adds or rewords an action.

| id | title | read_when (new action id) | action text |
|---|---|---|---|
| performance | Performance: measure many times against a stated number, and say where | check-performance | check how fast a flow answers or how it holds under load |
| security | Security: look for a way around the rules, within what is allowed, and stop at the first proof | check-security | look for a way around the access, input or session rules of a flow |
| accessibility | Accessibility: walk the flow by keyboard, screen reader and zoom; a clean scan is only a part | check-accessibility | check that people with disabilities can use a flow: keyboard, screen reader, contrast, zoom |
| privacy | Privacy: follow personal data from where it is asked to where it ends | check-privacy | check what personal data is asked for, shown, logged, sent out, kept or deleted |
| localization | Localization: check the flow in another language, script, format and time zone | check-localization | check a flow in another language, script, regional format or time zone |
| compatibility | Compatibility: the same flow on the browsers, devices and versions the project supports | check-compatibility | check a flow on other browsers, devices, screen sizes, systems or versions |
| event-driven | Event-driven systems: judge the outcome when messages repeat, swap, stall or get lost | check-events | check a flow that runs on messages or events: repeated, out of order, late, lost |
| command-line | Command-line programs: check what a person and a script each get back | check-command-line | check a command-line program: arguments, exit codes, output, pipes, interruption |
| concurrency | Concurrency: overlap two actions on one thing and read what is left | check-concurrency | check what happens when two actions touch one thing at the same time |
| background-processes | Background processes: check the work nobody is watching | check-background-process | check a scheduled job, a worker or other work that runs with nobody watching |
| no-environment | No environment at hand: show what can be shown, and name what was never seen running | test-without-environment | test when no environment runs the product: what can still be shown and what cannot |
| data-migrations | Data migrations: account for every record before, during and after the move | check-data-migration | check a data migration, a backfill or a change of how data is stored |

### critic_criteria

Four per page (three or five with a reason in the hand-back), one on each subject below, worded by the writer from the study. Shape: lower case, no full stop, one line, a thing a critic finds in the work's output, the fault named "... is a finding". A model: "each number carries its percentile, the count of runs, the stand, the device and network, and the tool; an average alone or a conclusion from one run is a finding".

| id | subjects of the four |
|---|---|
| performance | conditions of each number; norm sourced and set before the run; load only by the word; the slow answer was seen |
| security | rule, accounts and control per check; proof of least data, no unread alert; active work only by the word; tried and not tried, no "secure" |
| accessibility | whole flow, error states too; element, harm, criterion, steps; clean scan told as a part, exclusions listed; the norm's source named (the project's target or the law of its market) and no claim of conformance or of compliance with a law |
| privacy | each kind of data followed to its end; done against said, both quoted; absence by a marker from a clean start; no real data, no legal verdict |
| localization | language, region, real or test text; each area looked at or left with why; the switch took effect; wording as a suspicion only |
| compatibility | target list from the project or asked; engine, version, real or emulated per target; broken means a function lost; targets not run |
| event-driven | each delivery failure made or left with why; outcome read in state or screen; bounded wait with a source; counts on both sides |
| command-line | command, code and both streams quoted; failures tried, error as success; run as a script runs it; files read back, scratch folder |
| concurrency | shared thing, actions, allowed outcome; overlap shown; stored state counted; attempts and what they leave open |
| background-processes | judged by what it left; repeat, miss, overlap, stop tried or left with why; who learns of failure; shared job only by the word |
| no-environment | how each result was got; what was tried and is missing; a reading is a suspicion with its requirement; hand-over ready to run |
| data-migrations | comparison by other means; old, empty, odd records, size and age; second run, stop, way back; old program on new shape |

### The row file

`forge/specs/20261224-craft-rows/<id>.json`, one JSON object, ASCII:

```json
{"action": {"id": "<new action id>", "text": "<action text>"},
 "page": {"id": "<id>", "file": "factory/craft/<id>.md", "read_when": ["<new action id>"], "title": "<title>",
  "statements": [], "critic_criteria": ["...", "...", "...", "..."], "seeded_set": null}}
```

No other key: the index reader refuses unknown ones. The index's builder appends each `action` to `actions` and each `page` to `pages`, in the table's order, and changes nothing else there.

## 8. The two factory questions and the otherwise, once for all twelve

`project differs:` its depth words, norms, result and severity words, case and report forms, found by the performer or given by the person, are followed, the page's are defaults (S1, S4, S6); its own tools are used and named; a type or system no page names is handled by the agent's craft under its own name; the page's path, headings and generated block: n/a -- package-internal.

`free agent:` no worse. A page is advice opened only when its action is picked; it blocks nothing. On a free request it gives the known-bad control, the forbidden conclusion and what waits for the word. It is text alone, so it works on a harness no package file names.

`otherwise:`
- depths: kept under the project's word, led by the agent, what was done said;
- the twelve subjects: the agent's own craft, reported under its own name;
- norm sources: taken, source named; tools: the project's own, named;
- result words: plain words, kept; kinds of fault: tried and reported the same way;
- what waits for the word: closed for load and active scanning on production (a safety limit); any other act of unclear harm is asked.

`variety:` axes as the plan of 11.12 numbers them: 2 surface (what does not fit gets S3), 3 test framework (examples only), 5 sources (norms), 7 stand (section 3), 10 language of documents (English), 12 craft by risk or request, 13 first story with no onboarding (a quick look). None narrowed.

Checks added: none in code. Critic criteria are judgment, owned by the critic; the form is data, held by the shipped tests.

Invariants of `factory/RULES.md` touched and kept: Minimal code (pages only); every form a default; every choice has an otherwise; "added tersely" (size limit); no tool a condition.

Readers of `factory/data/craft-pages.yaml` and `factory/craft/`:
- `factory/tools/pages_check` tests: hold the form; unchanged;
- `factory/tools/free` (record, gates, brief, save): copies pages, prints actions, titles and Outcome paragraphs; unchanged, its print grows by twelve entries;
- unchanged: `factory/tools/collect` (resolves ids), `host_adapter` (`common` only), `rows` walk check (its own named pages), `factory/cmd/factory/verbs_test.go` (commands named in pages; new ones name none);
- `forge/tools/universality.py` with `forge/universality-names.json`: counts level and severity words in the index; unchanged if section 4's row words are avoided;
- `forge/hooks/secret_scan.py`: scans every text; unchanged;
- `forge/factory-build.json`, `forge/tools/carry.py`, `forge/tools/go_checks.py`, `forge/mechanisms.json`, `factory/START.md`: name the folder, package or index, not single pages; unchanged.

## 9. Writer's checklist, and the forks

Owns of one writer: `factory/craft/<id>.md` and its row file. Before you hand back:
1. Every factual claim (a number, a tool's limit, what a standard says) stands in the study with a source; else cut it.
2. The sub-headings of your group are there, in order; the S sentences your group needs are word for word, numbers absent, brackets filled but S3's slot.
3. Your seams row, the contested rules and section 5 are kept: at each neighbour's subject you point, not teach.
4. The page tells its reader what to do first, what with no tool, what to say when a check could not run.
5. These print nothing, for P your page and then your row file (the last grep: the page only):

```
LC_ALL=C grep -nP '[^\x00-\x7F]' P
grep -niP '\b((refs|slices|amend):[AD][0-9]+|(W|D|L|FR|AR|FH)-[0-9]+[A-Z]*|C[0-9]+-[0-9]+|(AGENTS|CLAUDE|COORDINATOR|BOOT|PRINCIPLES)\.md)\b|\bforge/' P
grep -nP '\b(X[1-7]|G[1-6]\.([0-9]+|C|P)|D[1-4]|W1|OB\.1)\b' P
grep -nP '[\w./-]+\.ya?ml|factory/(data|craft)/' P
```

6. `grep -c '^## ' P` prints 4; `wc -c P` at most 15000.
7. The real check runs on a throwaway copy, since your branch holds no index row. From anywhere:

```
bash /tmp/claude-0/s/875860551284/scratchpad/lead/check_page.sh <your worktree root> <id>
```

It checks ASCII, the four headings, the size, the Outcome paragraph's length, the Craft sub-headings of your group in order, the S sentences word for word (taken from this brief), lines that look like a secret, the row file against section 7, and runs `TestShippedIndex` and `TestShippedTextsNameFilesThatExist` on the copy with your row injected and the generated block written; it changes nothing in your worktree. Its last line must be `page check: ok`; its whole output goes into the hand-back. (Run by the Lead on a trial page, good and seeded bad, before the writers started.) It does not judge a fact, a seam, a taught-twice rule or an example: those are yours and the critic's.

The critic of a group, beyond the form: follow the page's riskiest instruction as a weaker agent would (a wrong verdict, harm on a stand, a claim beyond the evidence?); read the group side by side for one rule taught twice or two ways, then the seams with other groups; open the study at three factual claims.
### Forks, ruled (decided by the Lead, until the owner's word, 24.12.2026)

- F1, the order: the person's words in this request, then the project's recorded answer, then what the project itself does or writes for the type, found by the performer, then a quick look (S1 as written; the depth spec's E6 carries the same order). Why: `factory/RULES.md` and every shipped page put the person's word first, and "just a quick look this time" must not be overruled by an old answer; a form the project keeps is followed without a question. The owner's default (record W-504PKP: "do not know" or no answer means a quick look) is kept for a type the project has no practice for; where it has one, the practice stands. This is the one case her words do not name.
- F6, a request about the type itself that names no depth ("check the security of sign-in"): a manual check (S1's second sentence). Why: the person asked for the check itself, not a look along the way, and a free agent would test it; the recorded default is about the onboarding question, not about such a request. Load and active scanning still wait for the word.
- F2, who tells the planner to look at the types: no bullet is added to `check-selection` in this work; that rule is drafted with the onboarding question in `forge/specs/20261224-nfr-depth-onboarding-spec.md` (its E6) and applied with it. Until then a new page opens when the planner of a request picks its action. Why: a bullet that sends every story to six pages changes every story's cost and is accepted only by a measured run.
- F3, the control of a tool's clean answer: no sentence is added to `manual-pass`; S7 carries the rule on each page and is true as written. Dropped knowingly: an edit of a shipped page outside the twelve is outside this work.
- F4, pull requests: the pages, their rows and the generated blocks land in one pull request; a page file with no index row turns `TestShippedIndex` red.
- F5, the `onboarding` sentence that forbids asking for non-functional kinds of checks: named and lifted by the spec above (its E3); not changed here.

### Small choices closed by the designer

- Short of a candidate norm is "not judged: the project has no norm" (section 2), never "broken" and never one of the four result words alone; a few parallel requests are no load (section 3); a stated requirement is checked at any depth (S2); one action per page, the proposed ids kept.
- S6 states the order in full, with the exception for a practice that contradicts testing logic: eight shipped pages say "the index's common rule", and the index's `common` holds no such rule today.
- The owner's words are cited by record, not quoted: this file must be ASCII.

### Reading trail

- Whole: `factory/RULES.md`; the plan and studies of 11.12; the index; the `pages_check` package; `verbs_test.go`; `free/record.go`; `universality.py` and its names; `secret-patterns.yaml`; seventeen shipped pages. In part: `onboarding.md`, `forge/FACTORY.md` (1, 2, 7), `assignments.yaml`. Not read: exploration, requirements, test-case, the studies of 24.12.
- Readers: Grep for `craft` in `factory/` (go, md, yaml, json) and for `craft` and `pages_check` in forge tools, tests and data, `.claude/`, `.github/`.
