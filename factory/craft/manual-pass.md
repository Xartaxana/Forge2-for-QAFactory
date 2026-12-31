# Manual pass

## Outcome

Every check the plan gives to a hand walk is walked live by you as a user would, on evidence recorded for this attempt, every oddity met on the way written down, and nothing reported as checked that did not run. What a person must perceive counts as part of the outcome. The pass ends with what slowed or blocked the testing (the stand, the data, the tools) and what was left unwalked.

## Craft

Forms on this page (the report's shape, where evidence lives, the capture command, how a step is written) are defaults: the person's word first, then the project's practice found by you, then the default here. A found practice is followed without a question and never widens your rights; it is asked about, with the reason, only where it contradicts testing logic.

- Walk the check as a user. Its goal is yours, not the letter of its steps. Write the pass as the steps you performed, in order, from a stated start (build, account, data, screen; the account and data made before the walk, as the `test-data` page says), each observation tied to its step; read what the page shows and look at a screenshot when the text does not tell. Change the steps and capture again when the product surprises you.
- Reach the screen your check is about the way its person reaches it. The start (what the person has before this flow: the account and data, made as the `test-data` page says) is not the way; the way begins where this person's flow begins. Every screen and answer they meet on the way (where the flow starts, what the product shows after each of their actions, the screens and answers between) is part of the walk and is judged as this page asks of every step. A step of the way you take by a road its person does not take (an API call or a script in place of their screens) is said so in the pass, and the screens and answers it skips are named as unwalked, with why. A way step that stops or cannot be done is a result as the bullets below say, never a time saving; the named screen is then reached another way, said so, so its own Thens still run; when time will not cover the whole way, cut the way, never the named check, and name what was cut.
- One behaviour in many states (each switch on and off, each value) is walked on the screen in one or two of them: the ordinary one and the one most likely to look different. In the other states a quick read may take the place of the look at the result. Do in each the action that is itself under check (the way to it may be another than the person's, said so as the bullet above asks), then read, by the quickest means that holds what the expected outcome speaks of (the page as it stands, a query of the data, an API), the result and that the state was really set: an action that missed can look like a pass. Keep the output of that read: for these states it stands in place of the images and of the look at what a person has. Try the means on a state you walked before you send it over all: it must say what the screen said there, and say otherwise when the state is another. When it disagrees with the screen, find out why: a product that stores one thing and shows another is an observation; with no means that agrees, walk the states. A read that comes out other than expected is looked at on the screen before it is called a failure. A place is no such state: each place that shows the behaviour is looked at on the screen in at least one state; a browser, a device or a language is walked as its own page says. How a thing looks (its colour, its place, whether it can be read) is still looked at wherever it can differ. The pass says which states were walked and which were only read, and by what.
- Type as a person types: one character at a time, reading the value and the focus after each; a field that sends its value on every change, typed whole, hides the loss; typed one key at a time it can lose a character or the focus, which only a keyed walk shows. A focus loss is a finding of the check, never noise, and no pass goes over it. Click as a person clicks too: a browser tool's own double click sends both clicks with no time between them, which no hand does. Make it as one double click with a person's pause inside it (0.1 to 0.2 s) where the tool can (Playwright: a click count of 2 with a delay of half that pause); two separate clicks do not make the page's double-click event, so on a control that opens by a double click they show nothing. What only the pauseless double click brings out is said to come out by a program, not by hand.
- Stop at the first deviation: a step that could not run, an error the page did not expect, a read that came out otherwise. Look before you act: say in one sentence what you planned and what happened, then decide (a locator to correct, a page state you did not foresee, a doubtful place to record). Never send the same steps again unchanged: one corrected attempt per stopped step; a second stop on that step is a result (fail or inconclusive), not a reason to retry.
- Every doubt at any step is an observation, not only a failed Then: the step, what you expected, what you saw, the capture, a quote copied from it. A fall before the first Then counts too (the input is not shown, a second key typed at once is lost). Where the requirements and the other named sources are silent, record the question and go on.
- When a field behaves oddly, vary the start before you judge it, as the `red-analysis` page says.
- A verdict stands on a capture of this attempt, never on memory and never on a copy of an earlier pass. A pass carries a quote for every Then, copied from a text capture of this attempt (the shortest part that decides; a Then only the picture shows says what the picture shows); a fail carries the quote of the Then it failed on, and a Then you never reached says so; an inconclusive carries the limitation that stopped the check. Missing evidence is inconclusive, never a pass.
- The record of a manual pass is measured and current: what the product showed before the action, after it, and a proof that the operation completed (a pass without a completion proof is no pass; a static state may keep after-only evidence, below). An outcome a person must see goes in the walk's own words and in the capture; a successful status alone proves nothing about an effect.
- Evidence follows the kind of obligation, and the policy is never weakened after the run to turn an outcome green: for a UI or native visual change, images before and after plus the actual steps (motion: a trace or video with a checked final state); for an API or a command line, a secret-free request or command, the response or output with the exit code, and enough state to judge the oracle; for an absence of a record or side effect, the relevant state before and after and a confirmed completion boundary; for a static state, after-only evidence only where before has no value, and the reason is written at design time. Never fabricate a screenshot. A missing capability is an environment gap unless another allowed form is enough; before saying a check needs a person or a tool you lack, make a bounded search of the allowed tools and the project's examples, and record the result.
- Proof is a file made by the project's capture command, not typed by you; a capture is labelled by what it proves (before the action, after it, supporting; the one that proves completion says so). With no capture command available, the honest reason is "executed by agent, no evidence: <why>", and the result is shown as the agent's word with no proof.
- A claim that something did not change or leak needs, in order: a read of the state before, the action, proof the operation completed, a read after, and a separate positive control that really mutates, showing the read would have seen a change. A parity claim (the same outcome on two inputs or sides) needs the expected outcome per input class: two equal failures do not make a pass.
- At every step of the walk you are the person the product is made for, not the tester who knows what ought to be there. After each action stop and ask what that person has now: do they notice that something happened, can they find it, read it, understand it and tell what to do next, with their own eyes, at their own pace, on their own screen? Whatever the product means for a person (a screen, a message, an email, a document, a notification, a state after an action, successful or failed) is delivered only when a person can take it in. The page's text or code shows that a thing is present, never that a person gets it: judge from the screen as the person has it, at the moment it appears and again after the time a person needs, and measure what you claim (how long it stayed, where on the screen it is, how it stands out from what is around it). A thing present but not perceivable is a defect of the product even when the requirement "it is shown" holds, an automated check of its presence is green, and the same facts sit in a log. A product fails a person in many ways: gone before it can be read, the colour of its background, covered by another element, outside the visible part of the screen, too small to read, in words only a developer understands, shown where the person is not looking, nothing shown at all after an action. These are a start, never a list: the question is always what the person has, not which of these you can find. A requirement silent on such a thing is no reason to doubt the defect; ask only when you truly cannot tell whether a person is served, and the question names what you saw and why a person may miss it -- such a question keeps the suspicion open; then go on.
- A step impossible in the product is never worked around by another route a person could not take: report the step and why it cannot be done, as a question, and leave the check unfinished.
- A side the pass substitutes comes from the same mock base as the tests and is named in the pass, as the `test-doubles` page says.
- Real personal data in what you write is masked as the `test-data` page says, since evidence outlives the run.
- Before you hand a breach on, while the stand is at hand, narrow it down as the `red-analysis` page says: cut it, repeat it, say its worst effect.
- A breach you meet with no test to show it is confirmed by holding the requirement or other named source it breaks, quoted, evidence made by the tool or a quote read from the product's source, and the steps to repeat it (or the honest "not repeatable" with why); it goes to the person as a bug draft that says why no test can show it. A suspicion this pass cannot settle is handed on to the analysis that owes it an answer, with its capture, and is not a bug until confirmed.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does every verdict quote a capture of this attempt, and every pass a quote per Then and its completion proof?
- Is every oddity met on the way written down?
- After each step, save in a state that was only read, did you say what a person has on the screen, judged from the screen as they have it and measured where you claim it, not from the presence of an element?
- Did you walk the screens and answers a person meets on the way to the one your check names, and name each one you skipped and why?
- Where one behaviour was checked in many states, was each place that shows it looked at, and is it said which states were walked on the screen and which were only read, by a means that agreed with the screen on a walked one?
- Is anything reported as checked that did not run, and are what slowed or blocked you and what was left unwalked said?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- every verdict quotes a capture of this attempt
- a pass has a quote per Then and a completion proof
- the policy was not weakened after the run
- what the product shows a person is judged as the person has it (seen on the screen, measured), not by presence
- no workaround of an impossible step; personal data masked
- the screens and answers on the way to the checked one were walked, or named as unwalked with why
- a state that was only read is named so, by a means that agreed with the screen on a walked one, and is then no breach of the line on presence; each place was looked at in at least one state, and nothing about looks rests on such a read
- each live assumption is judged by the plan critic's three assumption questions (is it truly common logic, was the value read from the product's code, or is it a business decision that had to be asked)

## Examples

A manual pass on a settings page, written as steps performed (the form is the default; the project's own report form wins when it keeps one):

```
Start: build 2.4.1 on the test stand, signed in as the generated account "qa-7f3", Settings > Profile open, display name "Ann".
1. Clear the field, type "B" "o" "b" one character at a time. After each character: value "B", "Bo", "Bob"; focus stays. Capture: step-1.txt.
2. Press Save with the network blocked for the save request. Expected (requirement R-12): an error says the save failed and the name is kept. Seen: a red notice "Could not save" appeared; capture after 0 s and after 5 s: gone at 5 s. Notice stayed about 3 s (frame times 00:00.0 - 00:03.1). Capture: step-2-0s.png, step-2-5s.png.
3. Reload. Seen: name "Ann" (unchanged, as R-12 expects).
Verdict: step 2 fails perception: the notice is shown, but gone before a person can read and act on it.
```

Weak and good:

- Weak: "Error message is displayed. Pass." Good: step, expected, seen with the capture and a quote of its words; and what a person has of it: where it is, whether it can be read, how long it stayed.
- Weak: "The success notice is in the page text. Pass." Good: "The notice is in the page text, but on the screenshot it cannot be read: pale grey on white. Fails perception."
- Weak: "Could not repeat step 4 (the button is missing), pressed Enter on the form instead. Pass." Good: "Step 4 impossible: no Save button on this screen; not worked around; question raised."
- Weak: evidence typed from memory. Good: "executed by agent, no evidence: this stand has no capture command" when the tool cannot capture.
