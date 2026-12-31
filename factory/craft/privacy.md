# Privacy: follow personal data from where it is asked to where it ends

## Outcome

Each kind of personal data the story touches (name, email, anything that points to a person) is followed from where it is asked, through where it is shown, stored, logged and sent, to where it ends, and what the product does is set against what the project says it does. A difference is quoted from both sides. "Absent" counts only after the same search has found an invented marker where it must be. A store or flow you could not reach is said as not measured, with why. No real person's data goes into your work, and you give no legal verdict.

## Craft

### What this page covers and where its neighbours begin

- This page holds: what is asked and why, consent, requests to outside parties, copies in logs and exports, retention, deletion, and a person's own copy of their data.
- An attacker's way to the data, secrets and tokens in logs, and session end are the `security` page's. Another user's record read by its id, or a field another role may see, is checked as `api-and-contract` says (two accounts, the second is refused); here you add which personal fields each role's task needs, and report a field shown beyond it.
- Making, masking and removing test data goes by the `test-data` page: use invented data shaped like real data. A production copy reaches a stand only by the project's word; whether the law allows it is for the project to say, not you.
- Not covered here: the legal reading (the lawful basis, whether an impact assessment is needed, transfers between countries). Pass such a point to the person as an open question, with what you saw.
- Forms and tools named here are defaults and examples: the person's word first, then the project's practice found by you, then this page. A found practice never widens your rights, and it is asked about, with the reason, only where it contradicts testing logic. Without a tool named here the check is still done, by the project's own means or by hand; what no means reaches is said.

### How deep to go

- How deep to go: the person's words in the request, else the project's recorded answer for this type, else what the project itself does to check it or writes about checking it, found by you, else a quick look. A request that asks for privacy itself and names no depth gets a manual check, or what this order gives when that goes deeper. Where their recorded answer puts privacy aside ("not checked in this project"), or, when they gave no answer for privacy, the project's written statement whose row says it was shown to them at onboarding does, it is checked only when the request asks for it. Beyond their own words nothing else puts it aside: a statement of that kind you find yourself is named in your report, and the next step of this order applies. The shown statement's row may not be among the rows handed to you: look in the whole list of project knowledge before you call a statement your own find. A depth the project names in its own words is kept under its name and done as the project describes it; where nothing describes it, lead the work by your own craft and say what was done and what was not.
- A requirement about privacy that the story states is checked like any other requirement, however deep the look, within what waits for the person's word; how deep to go decides only what is looked at beyond it. Where privacy is put aside and the request does not ask for it, such a requirement is one question to the person with the reason, never a silent skip and never a silent check.
- A story that does not touch personal data gets one line, "not applicable: <why>", and no more work.

### The norm

- First the project's own: its privacy notice, cookie declaration, list of vendors, data map or records of processing, retention schedule. Read them fresh and compare what the product does with them.
- Then what the project does: the fields its tests expect to be masked, the cleanup its jobs run, what earlier releases removed on account deletion.
- Then law where it applies, and the project or the person says which. A candidate, with its source: GDPR (Regulation 2016/679) Art. 5(1)(c), data "adequate, relevant and limited to what is necessary"; Art. 25(2), by default only the data needed for each purpose, and nothing made visible to an indefinite number of people without the person's own action. Other candidates: the EDPB Guidelines 4/2019 on that article (which call their own list of design elements neither exhaustive nor binding) and the NIST Privacy Framework 1.0 (voluntary). A source not named here is taken and named the same way.
- "Compliant" or "privacy-friendly" with no list of data and purposes cannot be measured: say so, offer one candidate (each field has a stated purpose, GDPR Art. 5(1)(b) and (c)), ask once as `questions-to-person` says, and go on.
- Short of a candidate is not "broken": write "not judged: the project has no norm; seen <what> against the candidate <rule, source>" and ask whether it is the norm. A person harmed needs no norm: another person's data shown, data still shown after they were told it is deleted. That is a `bug`, at any depth.

### A quick look

- Start from the story, its form and the answers you receive on the way: list each personal field collected, shown or sent, its purpose, and who receives it. Fields nobody listed hide in responses and addresses, not on the screen, so open one response. Why: a screen shows a part of what was sent.
- Flag a field with no purpose you can name, more detail than the purpose needs (a full birth date where an age band would serve), a new outside party, and anything public by default.
- A suspicion is said with what would settle it, and the deeper pass is proposed.

### A manual check

- Create a fresh account with an invented name and email that no other run uses: that email is your marker. Use an address at a reserved name (ending `.example`) or a mailbox the project owns, never an invented one at a public provider. The same holds for a phone number: one the project owns, or none, and then the phone is not measured; where the form demands one and the project has none, ask, and go on with what needs no account. Then walk the whole flow as the `manual-pass` page says, error branches too.
- Before touching any setting, read the defaults: what is collected, what is done with it, how long it is kept and who can see it. Why: the default is what happens to a person who chooses nothing.
- In a browser, start from a clean profile and run these consent states, clearing between them: no choice, reject all, accept all, a partial choice, and any other the product offers. For each, keep the cookies, the browser storage and the requests to other hosts (the developer tools' network and storage panels are one means). Without a banner, say so and capture the one state.
- Search addresses and the Referer header for the email and ids. A hashed or encoded value will not match a plain search: look for those forms too; a hashed email still points to a person.
- Read the test stand's logs you can reach for the marker and for sensitive personal data, card data, sensitive query values and fields recorded by session replay.
- Delete your own account where the `stand` page lets you, or use the product's erasure or export, then look again in each store you listed (database, logs, backups, mail, temporary stores, outside processors: a start, never a list). Try by the product's own means to get the data back, or to tie what remains to the person. "Archived" that is only a flag in the live database is still kept. A store you cannot open is not measured, with who could open it.
- Where the product offers access, correction, export or objection, check each: the export holds what the product says it holds, in a machine-readable form, and after an objection no new collection happens.
- For a mobile app, also look at what access it asks of the device and whether the person can see and control it (the OWASP MASVS privacy controls are one list).

### Written test cases

- One case per promise, written before the run: the response and the store hold only the listed fields; a new account shows nothing to others; deletion leaves no copy in the named stores; the export holds what the product says it holds; after reject or withdrawal the collection stops; a record past its retention time is gone.
- A case names its norm, the account and marker, the consent state, each store searched and the expected result in each. Why: "data is deleted" passes for one tester who reads the screen and fails for one who reads the log.
- Retention time is moved with the project's clock hook as `test-doubles` says, never the machine's clock, and only on a stand no one else uses; on a shared one it waits for the word. With no hook, look for a test record already older than the limit; else not measured, with what is needed.
- To think of cases the story does not state, run the data past LINDDUN's threat types (linking, identifying, non-repudiation, detecting, disclosure, unawareness, non-compliance) or the OWASP Top 10 Privacy Risks. They are prompts, a start and never a list.

### Autotests

- Those that repeat well, chosen as `automate` says: no analytics request before consent or after reject; the marker absent from logs and addresses; a response holds only the allowed fields; after deletion the lookup returns nothing.
- Each asserts first that the capture or log holds this run's own request, and fails when it cannot read it. Why: an empty capture passes every "absent" check.
- They cannot judge whether a purpose justifies a field, whether a person understands the notice, or what sits in a store the test cannot read. Those stay with a person, and the result names them.

### Proving the tool sees the fault

- A clean answer counts only after the same means, used the same way, has shown this kind of fault where it is known to be: the positive control the `manual-pass` page asks of a claim that nothing changed or leaked. Where no such control can be made, the answer is not measured, and why.
- Find the marker where it must appear (the profile response, the record) with the same search before saying it is absent from logs or requests. For a log, find this run's request by its id or time first. For a deletion, the same lookup finds the record before and is run again after.
- For a network capture, see a known request to the product's own host before reporting "no request to another party"; for consent, accept all must produce the expected requests. Reject and accept with near identical traffic suggests the choice is not enforced.

### What waits for the person's word

- These wait for the person's word, for the stand they name: opening real people's records; reading production, its copy or its logs; deletion, export, objection or a consent change on an account you did not create; sending captured traffic out of the environment; moving the clock or running a purge on a shared stand; restoring a backup. Until the word comes, or where it cannot be given, the check stays open as not measured, with what it needs, and the rest goes on. Load and active scanning are never run on production or against a side the project does not own, whatever the word.
- A capture or a log holds tokens and data: keep it where it was made and mask it before anyone else sees it.
- If you meet a real person's data by accident, stop there, copy none of it into your evidence, and report where it is.

### What the result says

- Each item gets one word with its reason: held, broken, not measured (why), or not applicable (why); a result none of these fits is written in plain words and kept. The project's own result words win when it has them.
- Beside them, the conditions: build, stand, account, browser or app and profile state, region, consent states run, data flows followed, stores searched.
- The limits: only these flows, stores and consent states were observed, once; a browser capture shows what left the browser, not what the server sends on; a later release or a new script can change the answer.
- Never write "compliant", "legal" or "anonymous". Write: "What the product does matches or differs from what the project says it does: <where>. A legal reading is for the project's lawyer." Data with names removed or hashed may still point to a person, as `test-data` says.

### Common mistakes

- Reading what the notice or banner says in place of what the product does: a Reject button on screen proves nothing about the requests.
- Looking only at fields the story adds: a new use of a field already held is a change too, checked against the purpose it was asked for.
- Taking one tick that covers every purpose for a choice: ask which purposes it covers.
- Trusting a masked value on the screen while the response, the stored record or the log still holds it whole.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Is each kind of personal data the story touches followed to its end, with each store you could not open named as not measured?
- Is every "absent" backed by the same search finding the marker, or this run's request, where it must be?
- Does each difference quote what the project says and what the product did?
- Is there any real person's data in your evidence, or any legal verdict in your words?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each kind of personal data the story touches is followed from where it is asked to where it ends, or a store not reached is named with why; a kind or a copy dropped silently is a finding
- each difference between what the project says about personal data and what the product does quotes both sides; a verdict from the notice or banner text alone is a finding
- each claim that data is absent or gone rests on an invented marker found by the same means where it must be, from a clean start; an absence with no such control is a finding
- no real person's data is in the work's output and no legal verdict is given; real data copied into evidence, or a word such as compliant, lawful or anonymous used as a result, is a finding

## Examples

An invented meal-box subscription at boxes.example. The examples are a start, never a list.

- A quick look. Weak: "The signup form asks only for sensible things." Good: "Asked: name, email, address (delivery), birth date (no purpose in the story or the notice). The signup response also returns the phone of the household's other member: another person's data shown, written as a bug. New outside host on the payment step. To settle: what is the birth date for, and is the host on the vendor list?"
- Consent. Weak: "The banner offers Reject. Held." Good: "Clean profile each time; accept all sends the expected request to the analytics host, and after reject the same request is still sent (quoted). The notice says analytics runs 'only with your consent'. Broken, both quoted."
- Absence. Weak: "Searched the log for the email, nothing found." Good: "Marker qa-r41@mail.example is in the profile response; the log holds this run's signup by request id; the same search finds no marker in it. Held for this log."
- Deletion. Weak: "Account deleted, the profile page shows 'not found'." Good: "Lookup found the order record before deletion. After it, the profile is gone but the order export still lists the name and address; the notice says both are removed on deletion. Broken. Backups: not measured, no access; the operations owner could look."
- A result line. "Held: no marker in addresses or the application log. Not measured: mail provider (no access). Build 5.2, test stand, fresh account, clean browser profile, four consent states, one run; legal basis not assessed."
