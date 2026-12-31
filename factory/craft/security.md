# Security: look for a way around the rules, within what is allowed, and stop at the first proof

## Outcome

The finished work names what was tried against the story's access, input and session rules, on which stand and build, with which accounts, and by hand, passive tool or active scan. Each check has one result word and its evidence; a refusal counts only after the allowed user got through by the same request. A hole is proven with the least data and reported at once. What could not be checked (no second account, no permission, a tool never seen to find anything) is said with the reason, and the product is never called secure.

## Craft

### What this page covers and where its neighbours begin

- This page is about ways around a rule: tampered input, tokens and sessions, uploads, redirects, injection (input the product runs as a command), secrets in logs, answers and code, and weak settings. It checks one change the team asks you about; it is not a penetration test of the whole product.
- Who may call, another user's object, another role's field and internals in an error message are on the `api-and-contract` page: run those checks as it says, then come here for the ways around them.
- Personal data the product may hold, in logs and exports too, is on the `privacy` page; secrets and tokens there are yours. A secret passed in a program's arguments is on the `command-line` page.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.

### How deep to go

- How deep to go: the person's words in the request, else the project's recorded answer for this type, else what the project itself does to check it or writes about checking it, found by you, else a quick look. A request that asks for security itself and names no depth gets a manual check, or what this order gives when that goes deeper. Where their recorded answer puts security aside ("not checked in this project"), or, when they gave no answer for security, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies. The shown statement's row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find. A depth the project names in its own words is kept under its name and done as the project describes it; where nothing describes it, lead the work by your own craft and say what was done and what was not.
- A requirement about security that the story states is checked like any other requirement, however deep the look, within what waits for the person's word; how deep to go decides only what is looked at beyond it. Where security is put aside and the request does not ask for it, such a requirement is one question to the person with the reason, never a silent skip and never a silent check.
- A story that does not touch security gets one line, "not applicable: <why>", and no more work.
- How deep to go is never a permission: asking for autotests does not allow an active scan.

### The norm

- Take the project's own first: its security requirements, its threat model (the list of who could attack what), the standard, level and version it names. Then its practice: what its tests refuse and its pipeline scans. Why: a public list does not know which data this product must protect.
- With none, name a candidate: the OWASP Application Security Verification Standard (ASVS) 5.0.0, level 2, which the OWASP Developer Guide describes as the level for most applications (the guide was written for an earlier version). Take only the requirements that touch the story, each by its number and the version; never carry the content of a 4.x level into 5.0. Quote a number only from the opened text; else describe the requirement in words and say the text was not opened. A standard not named here is taken the same way, with its source.
- A candidate is never a verdict: write "not judged: the project has no norm; seen <what> against the candidate <requirement, source>" and ask whether it is the norm. Harm needs no norm: another account's data shown or a secret in a log is a finding by the `bug` page.
- "Make it secure" cannot be measured. Say so, ask once which threats or which level, as the `questions-to-person` page says, and meanwhile check the story's own roles and data, labelled as your default.

### A quick look

- Do first: from the story and the change, list what is new: operations, object ids, roles, input fields, uploads, redirects, data shown and to whom. Name the threat to each; the OWASP Top 10:2025 is a prompt for it, with broken access control first.
- On the requests you make anyway, look at response headers, cookie flags and error bodies, and at addresses for ids or tokens (they leak to other sites through the Referer header, the address of the previous page). Run nothing active.
- Report what you saw, the threats named and what was not probed. A suspicion gets one sentence on what would settle it, and the deeper pass is offered.

### A manual check

- Get at least two test accounts that own different objects, and one with another role; use only accounts you own or were given for this. With one account, say access between users was not checked.
- Before any call that changes or deletes, make sure the object is your own test object on a stand the `stand` page lets you break. Why: if the refusal fails, the call really does it.
- For each refusal, first send the request as the allowed user and see it work, then change only the thing under test: the identity, the id or the session. Why: a malformed request is refused for everyone. For a refusal by identity or role, also see the refused account make an allowed call with the same session: an expired session refuses everything.
- Send requests by hand, not only through screens: without sign-in; after sign-out with the old session or token; steps out of order (confirm before paying, a protected page before the second sign-in factor is done); an allowed action in a state that should forbid it (changing an order after payment).
- Try to give yourself what you must not have: add a role or owner field the screen never offers. Send one wrong input per new field and read what comes back.
- For a new upload, redirect or place where input is run or shown, write down what must not happen, then try that with harmless data by hand. What you do not know how to probe is named as not looked at.
- By hand, on your own data, try for example, as a start and never a list: change one character in the middle of your own token's signature (usually the last part of a token whose parts are joined by dots; the whole value only where it has no parts) and resend it; put a harmless mark-up tag in a new text field and see it shown as text; give a redirect an address at an outside `.example` host; upload a harmless file whose name and content disagree; send a webhook with a wrong signature; open the debug or schema page the project's own documents name.
- Search the logs you may read, the answers and the change itself for passwords, session ids, access tokens and keys. First find this run's request in the log (time, request id), or its silence means nothing. Quote a found secret masked.
- Read the source of the changed rule when you have it. Why: calls from outside rarely reach every branch.
- At the first proof of a hole stop on that hole: do not walk further ids, read more records or alter anything to show how far it goes. Keep the least that proves it, tell the person who gave you this request at once, and go on with the other checks.

### Written test cases

- Before running, state what counts as passed, from the norm and the story.
- Write access rules as rows of role, operation, own or another's object and expected answer; the technique is the permission matrix of the `test-design` page.
- For each named threat write both sides: the control works (the owner gets in) and the thing that must not happen does not. Why: the second has no expected behaviour to look for unless the threat names it.
- Each refusal case carries its precondition "the allowed user succeeds with the same request" and, for a refusal by identity or role, "the refused account makes an allowed call with the same session", the accounts, the stand and the norm, in the form the `test-case` page gives.

### Autotests

- What repeats well: the rows of the access matrix as data for one test, the refusal after sign-out, and a secret marker absent from the log. What earns code is on the `automate` page, the level on the `levels` page.
- A passive scan can run in the project's pipeline, for example the ZAP baseline scan: by default it follows links for one minute and applies passive rules, no attacks, each rule set to warn, fail or ignore. It crawls by itself, so a run outside a pipeline that already has it waits for the person's word, for the stand they name; adding it to the pipeline needs the team's yes.
- Run a code scanner or dependency scanner only where the project has one.
- Autotests see the attempts you wrote and nothing else: a new way in, a flaw of business logic or of design, and whether something is a threat at all stay with a person.

### Proving the tool sees the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- For a hand probe the known case is the allowed call: the first account reads its own object by the very request then refused to the second, and the second reads its own with the same session. For a log search, a harmless value you know was written is found by the same search.
- For a scanner, run it the same way on a target made vulnerable on purpose (for example OWASP Juice Shop, installed only with the person's word): it must report something. For a signed-in scan, set the tool's logged-in or logged-out indicator so it knows its session is alive.

### What waits for the person's word

- These wait for the person's word, for the stand they name: an active scan or fuzzing (a tool sending attack or random inputs); password guessing; anything that may stop the service; a crawling scan; installing a scanner; any probe of production, of a partner's or third party's system, or of an account that is not a test account. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- With the word, agree the scope, dates and accounts before starting, and keep a scanning tool limited to the addresses named (ZAP has Safe and Protected modes for this). Anything that could deny service or expose real personal data goes to a non-production system with test data.
- Meeting real people's data by accident: stop, copy none of it into evidence, say where it is.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside the results put: by hand, passive tool or active scan; the accounts and roles; signed in or not; the stand and build; the operations covered.
- Say the limits: a passed check shows only that the attempts tried did not work, on this build. A clean passive scan says nothing about who may reach what.
- A finding carries the environment, steps, what it is, how far it was seen to reach, the harm and a suggested fix, with secrets and personal data masked, in the form of the `bug` page. Ask who may read it before it goes anywhere widely read.
- Never write "secure" or "no vulnerabilities" from one story. Write: "In this flow, with these accounts, these checks found nothing: <list>. Not looked at: <list>."

### Common mistakes

- Passing a scanner's alert on as a bug. Check each by hand first; an alert you could not reproduce is reported as unverified.
- Reporting a scan that lost or never had its sign-in as if it covered the signed-in pages.
- Taking a raised library version as proof a known flaw is gone. Reproduce it on the old version, then run the same attempt on the new one, under the same permissions as any probe.
- Marking an operation checked with no request and answer to show for it.
- Writing that the product meets a standard's level when you checked the few requirements one story touches.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- For each check, can you name the rule or threat, the accounts used, and the allowed call that succeeded before the refusal counted?
- Did anything active, on production or on a side the project does not own, run without the word it needs, or at all where no word can allow it?
- Is each finding reproduced by you, proven with the least data, with no secret or real person's data in what you wrote?
- Does the report say what was tried, what was not and why, and nowhere call the product secure?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each security check names the rule or threat it tries, the accounts used and its control, the allowed call that succeeded by the same means; a refusal or a clean scan with no control is a finding
- each hole is shown with the least data that proves it, with no secret or real person's data in the artifacts; data gathered past the first proof, or a tool's alert passed on without being verified, is a finding
- an active scan, fuzzing, password guessing or anything that may stop the service runs only by the person's word for the named stand; any such act without it, or load or active scanning on production or on a side the project does not own, is a finding
- the result says what was tried and what was not with why, by hand, passive or active, on which build and accounts; calling the product secure or free of vulnerabilities is a finding

## Examples

A made-up portal where cafes order bread from a wholesale bakery. The examples are a start, never a list.

- A changed token. Weak: "Edited the token, got an error, tokens are fine." Good: "Cafe B reads its own order 600; the same request with one character in the middle of the signature of B's token changed is refused with nothing of the order in the body; the unchanged token reads order 600 again."
- After sign-out. Weak: "The Sign out button works." Good: "The request listed orders before sign-out; sent again with the old session after sign-out: refused."
- A field no screen offers. Good: "Added role=admin to the profile update of test cafe A on the test stand, then read the profile: role unchanged; another field sent in the same update was saved."
- A proof. Weak: "Changed the id from 1 to 900 and saved every invoice." Good: "One invoice of my second test cafe opened from the first; stopped there; told the person who gave the request at once, with both account names and the masked request."
- A vague wish. Weak: "The story says secure: checked, secure." Good: "'Secure' names no threat or level; asked whether ASVS 5.0.0 level 2 is the norm; meanwhile checked the cafe and driver roles, my default."
- A result line. "Held: cafe B cannot read or delete A's order (test stand, today's build, two cafe accounts, by hand). Not measured: injection by scanner (no permission for an active scan); the log (no access)."
