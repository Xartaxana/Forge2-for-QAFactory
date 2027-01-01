# No environment at hand: show what can be shown, and name what was never seen running

## Outcome

With no running product, you first try to get one, then run what can run here, read the rest and prepare the checks that wait. Every result says how it was got: read, built or analysed, run on a double, run locally, or written and not run. A reading that finds something is a suspicion with its requirement; one that finds nothing proves nothing about behaviour. What was never seen running is listed, with what it needs, and handed over ready to run. What could not be checked is said with why.

## Craft

### What this page covers and where its neighbours begin

- Finding a stand, using another one and recording a block are the `stand` page's: go there first, try what it says, and record a block with owner and remedy. Building a double is the `test-doubles` page's, whether a check earns test code the `automate` page's, the form of a case the `test-case` page's, the report's parts the `report` page's.
- A walk as a user is the `manual-pass` page's and needs something running. Checking by reading is a desk check here, never reported as a walk or a run.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.
- A story that does not touch anything you cannot run gets one line, "not applicable: <why>", and no more work. Such a story is then checked running, by the other pages.

### Before you check

- Look first for an environment that exists or can be made: a preview app per branch or merge request, a cloud development setup described by files in the repository, the project's own local start. Ask for access early. What costs, publishes or touches shared things waits for the word, below.
- Then ask what can run here: the existing build, lint and unit tests; a local dependency; a real database or broker in a throwaway container where containers are available (Testcontainers is one example). Real side or double is chosen by the `test-doubles` page. Before any of these runs, the local start included, read where its settings point (database, broker, outside service): one that reaches production is not run; one that reaches a shared side, or whose side you cannot tell, waits for the word.
- Write down the promises: each requirement and acceptance criterion the change must keep, with where each would be seen (a screen, an answer, a stored row, a message). Expected results come from these and from other documents, never from the code under review. Why: an expected value copied from the code can only agree with it.
- Check the requirements themselves first: a contradiction, an ambiguity, a gap, a criterion nobody could test. Ask about them as the `questions-to-person` page says.
- Take the steps in this order: get an environment; run what can run; desk check the rest; write the checks that wait. A quick look reads the requirement and the change, names what could run and what would be needed, and runs the existing build or lint if one command does it.
- The faults below are a start, never a list: another kind is tried, judged and reported the same way.

### Reading the code is taken for running it

- How it looks: "works", "passes", "handles the error", said of lines nobody executed. Stepping through code in your head is still reading.
- Do the desk check: for each promise, walk the code that should keep it with concrete values, including the empty and error branches. Read every line of the change and the code around it, a small piece at a time. Note promise, place read and "found", "nothing found" or "cannot tell", and name what you did not read or could not judge.
- Read by a named way, not by drifting: a list of this project's known kinds of fault; the usage scenario step by step, watching for a step no code serves; or once each as user, tester and operator, writing the case that reader would need.
- Start from the requirement, not the code. Why: reading the code alone cannot show a requirement nobody implemented.
- A finding is written as: suspected, the requirement quoted, the file, the function and the words of the code, the value that would go wrong, what run would settle it. Whether it is filed as a bug goes by the `bug` page, saying it was found by reading.
- What hides it: you know what the code is meant to do and read that; a branch you skipped leaves no trace unless you list it.
- Its control: apply the same way of reading to a known past fault of this project (the change that held it) and see it caught. You already know the answer, which weakens it; say so. With no past fault, say the reading was not shown to catch this kind.

### A clean build or analyser is taken for behaviour

- How it looks: "no errors" from a compiler, a type check or a scanner reported as "the change is fine". Checking types runs nothing.
- Run what the project already runs, and write what each proves: the code is consistent by that tool's rules, not that it meets the requirement.
- Know the blind spots. Security scanners of source code find sign-in, access control, cryptography misuse and configuration faults poorly, give many false alarms and often need code that builds.
- A published interface description can be linted with a set of rules and serve a mock to the calling side (Spectral and Prism, for example). Neither shows that the real service follows it.
- What hides it: a wrong path, an empty rule set, zero files scanned, a rule switched off. Each prints clean: read which files were scanned and how many.
- Its control: on a copy, put in a line the tool must report (a wrong type, a broken field in the description) and keep a good line it must not. If the bad one passes, the tool is "not measured".

### A green on a double is taken for the real side

- How it looks: "the payment flow passes" where the payment provider was a stub.
- A double's green says what your code does with the answers you gave it. Label it with the side replaced and where each answer came from, as the `test-doubles` page says.
- One half of a contract is one half: a consumer's test against a mock does not show the provider conforms; only the provider's own verification does. That is on the `api-and-contract` page.
- What hides it: the answer is only what its writer believed the real side says.
- Its control: change one answer of the double and see the check go red. Whether the double matches the real side stays open until the same check runs against that side; say so.

### A local run is taken for the deployed product

- How it looks: green unit tests read as "the feature works". They check code inside one program, not how it is deployed and configured.
- Treat configuration, launch scripts, the pipeline's file, schema changes and new settings as part of the change, and desk check them: each new setting the code reads is set somewhere. Google reports configuration changes as the top cause of its major outages.
- Judge performance, load, deployment, configuration and how a screen is perceived only on something running; here they are "not measured".
- What hides it: a test that runs an old build or another branch, a test that skips itself, a count of zero tests. Read the version built, the names run and the counts.
- A log, screenshot or demo from another person is evidence about their build at their moment, never your run: record who, when and which version. Find in it the mark that tells builds apart; with none, or another build's, it says nothing about this change.
- Its control: on a copy, break the changed line on purpose and see the local check go red. Green still means that check does not see the change.

### A test that never ran is taken for coverage

- How it looks: "tests added", "cases cover it", where nothing was executed.
- Keep three states and never merge them: written and run against real code or a real local dependency; run against a double only; written and not run. For the last, say whether it at least compiles or is collected by the runner; neither is a run.
- Write what waits now: each check with its preconditions, data, expected result and source, marked "not run", and the one thing it waits for (a command, a credential, a stand setting) and who gives it. A screen label, message text or id you never saw is marked as an assumption to confirm. Why: whoever gets the environment runs it without asking you.
- What hides it: a skipped test printed green, a file the runner never collects, an assertion that cannot fail.
- Its control: for a test that did run, break the code on a copy and see it red; for one that did not, say "not shown to catch anything".

### Proving the check can see the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.

- The controls are under each fault above. Make them on a copy, never on the change itself.

### What waits for the person's word

- These wait for the person's word, for the stand they name: bringing up a paid or shared environment; looking at production in place of the missing one, changing nothing there; pointing a build or test at a shared service (at production never); installing tools or images; adding a test dependency or linter to the project; a preview that costs money or publishes code, or a push to start one; using real credentials or fetching project secrets into a file. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside each word put how it was got: read, built or analysed (tool), run on a double (side), run locally (version and what was real), or written and not run; another way, in plain words.
- "Held" and "broken" speak of what ran, and only as far as it ran. A promise only read is "not measured: never seen running", followed by what the reading found or "read, nothing found" with the list read. A fault in a document itself (two requirements that contradict) is stated as found.
- List what was tried to get an environment, what is missing and who would give it.
- The limits of the method, said beside the result: a reading or a clean tool run that found nothing is no proof of no fault.
- Never write "tested" for work done with no environment, nor "works". Write: "Shown by reading, by <n> local checks and by a double of <side>; never seen running: <list>."

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does every result say how it was got, so that nothing read, analysed or doubled reads as a run of the product?
- Is what you tried to get an environment written, with what is missing and who can give it?
- Is each finding from reading a suspicion with its requirement, and each local or tool result shown able to go red, or said not measured?
- Could someone with the environment run the waiting checks without asking you anything?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each result says how it was got (read, analysed, run on a double, run locally, written and not run); a result of reading or of a double given as seen running is a finding
- what was tried to get an environment or run a part locally is told with what is missing and who can give it; "no environment" with no attempt told is a finding
- a finding from reading is a suspicion with its requirement, the place read and what would settle it; a reading that found nothing and is reported as held is a finding
- each check left waiting is ready to run (preconditions, data, expected result with its source, marked not run, what it waits for); a list of titles alone is a finding

## Examples

An invented bakery pre-order service: customers order bread on a web page and pick it up at a set hour. The examples are a start, never a list.

- Reading. Weak: "Order after closing time is refused. Checked in code." Good: "Suspected: requirement R-4 says orders for today close at 16:00. In the order check, 16:00 exactly passes the comparison. Would settle it: place an order at 16:00 with the clock set. Not run."
- A clean tool. Weak: "Type check and lint green, the change is fine." Good: "Type check green over 14 files, and it reported the wrong type put into a copy. It says the types agree; the price rule of R-6 is not measured."
- A double. Weak: "Card payment passes." Good: "The order is marked paid on a 'success' answer from a stub of the payment provider, written from its documentation. The real provider was never called."
- Looking for an environment. Weak: "No environment, so I reviewed the code." Good: "No preview app is configured; the local start needs a mail server key I do not have (owner: the person). The database ran in a throwaway container."
- A waiting check. "C-9, not run: given an order for tomorrow, when the customer cancels before 16:00 today (R-5), then the loaf count goes back by one. The button label is assumed. Waits for: a stand with a settable clock, from the team."
- A result line: "Daily order limit: not measured, never seen running in the product. The counting rule held in 6 unit checks run locally on the built change, red when the limit line was removed on a copy; database and payment doubled. Not seen: the page, two customers at once, the deployed settings."
