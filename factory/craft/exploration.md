# Exploration: the first look

## Outcome
A short look at the product beyond what the requirements list: where things lie, whether it starts, whether the feature is there at all, whether it is grossly broken, and what is visible that nobody asked about. Each look is left as a row made when it was made; every place you opened is answered before you return; a look that finds nothing says what was tried.

## Craft
- Look wide and shallow, as a free agent would: where things lie, does it start, is the feature there at all, is it grossly broken, what is visible beyond the requirements. One short path per requirement ("is it there, and where", not "does it hold"). Test-design techniques and perturbations are not used here: they belong to the `test-design` and `deep-look` pages.
- After the requirements are collected, think what else could break or is usually expected, and look at it. No requirement is held as an assumption.
- If the first look finds that the product will not start or the story's core path is gone, say at once that this blocks further testing; it is never one row among others.
- Walk as a user. Write each look as its row at the moment you make it, never at the end.
- The oracle is the requirement or another named source (the product elsewhere, an earlier version, its docs, a standard), quoted; never what the changed screen does now. Reading the application's code to choose where to look is fine; an expectation is never taken from it.
- Write what you saw, never what you expect. When the requirements and the other named sources are silent on what you see, or it looks suspicious, ask through the `questions-to-person` page: it is no bug yet, and no test rests on it before the answer.
- Where the project keeps a list of risk areas or its own exploration practice, read it fresh and follow it.
- A place you cannot settle now stays open and is answered before you return: seen fine (its reason names what you saw, an evidence id or words), asked, not done (the stand cannot show it; the reason names the attempt), or handed to the analyst with what you tried, where your stage may hand. The closed list of answers and the `seen` words are in `record-schema.yaml`, `findings`; use them, do not retell them.
- A breach is a requirement's text against what the stand, the code or a document shows. A suspicion stays a look row, a question or a hand-over; you confirm a breach only by holding the requirement id, evidence taken with the project's capture command (or a quote read from the product's repository), and the repro steps or "not repeatable: <why>". Then write the bug with the reason no test can show it, and answer the place as a bug. Where your stage writes no bugs, ask or hand it.
- A look that finds nothing is a result, never an empty return: say what was tried (each look made, and what you could not reach). "Looked, all fine" alone is not a result.
- With no stand the look is still owed: code and documents stay readable. A look that needs the stand is a not-done row, "stand unavailable", with the attempt.
- The look is short and inside your stage's caps; it never delays the route. A place that needs depth is handed or asked with what you saw, never dug into here.

## How checked
Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Is each look a row made when it was made, not written up afterwards?
- Is every place you opened answered, and does a look that found nothing say what was tried?
- Did you say whether it starts, whether the feature is there, whether it is grossly broken, and what is visible that nobody asked about?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each look is a row made when it was made
- every place opened is answered before return
- a look that finds nothing says what was tried
- each live assumption is judged by the plan critic's three assumption questions (is it truly common logic, was the value read from the product's code, or is it a business decision that had to be asked)

## Examples
A weak look row and its good form (a made-up gym-class booking app; the browser is only the example's tool):
- Weak: "Looked at the booking page, works."
- Good: "Signed in as a member, opened the class list: the 18:00 class shows its Book button, and the confirmation names the class and time -- seen fine (screenshot of this walk). The full class shows no waiting-list link and the requirements and the other named sources are silent on a full class -- asked."

A nothing-found with what was tried:
- Weak: "nothing beyond."
- Good: "nothing beyond. Tried: the class list with no classes, with a class already past, the sign-out link on each page. Not reached: payment, no test card on this stand."

A hand-over: "Booking twice from two tabs shows a confirmation both times; I could not tell which one is kept. Tried: both tabs, a reload; no admin view to read the result. Handed to the analyst."
