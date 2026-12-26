# Deep look: breaking the flow the way the world breaks it

## Outcome
You try to break the story's flow the way a user's world does -- a dependency fails, a field is keyed one character at a time, the page is reloaded in the middle of a save -- and leave each look as a row made as you go. Every place you opened is answered before you return. A look that finds nothing says what was tried. It ends with what slowed or blocked it and what was left unwalked, as the manual-pass Outcome says.

## Craft
The Craft is a set of techniques you choose by the surface and the story's risk; none is owed by count.
- Write the hypothesis before the route: the breakage you expect, the oracle, and the observation that would refute it, all before you capture. A hypothesis with no refuting observation cannot fail: rewrite it until it can.
- Take one cell per call, with an undisturbed control: change one thing, and look at the same step with no change first. A page that looks the same without the change says nothing about it.
- Start from the first look's rows, when you were given any: they are observations, never oracles. Go deep where one shows an odd answer or a place it could not reach; do not repeat its pass.
- Before the look, write its mission in one sentence: what you explore and what you want to find out. Besides the mission, a usage scenario (the `test-design` page says what one is) may lead the look. Invent the scenarios from this product's features; the examples are a start, never a list.
- The oracle is a requirement or another named source (the product elsewhere, an earlier version, its docs, a standard), quoted. Where the requirements and those sources are silent, the "what must hold" of the closest example tells you what to expect, and the silence is a question for the person.
- Invent the ways to break the flow from what you see in this product: its requests, fields, saves, sessions and its own specifics. The examples below are a start, never a list. A list of such ways the project keeps is read fresh as its practice, and each entry handed to you gets its outcome (done, or not applicable with why).
- Edges and classes are chosen as the `test-design` page says, one invalid value per attempt. A live run shows the product's own limits: a field that stops taking keys, a silent clamp, a value cut on save, a server answer that differs from the page's own check. Where the requirements give no limit, ask, and try the values the field's type suggests. A silent clamp and a refusal in words are different behaviours: the oracle decides, never what the code happens to do.
- Capture the state before the action under test and the state that proves the outcome.
- Go a step at a time: act, look at what is really there (a disabled control, a missing row, an error message are in the page itself, not in a summary of it), then decide the next step. Go a step at a time on the way to the place you break too, as the `manual-pass` page says of the way.
- Set up the broken answer (for example, the server's 500) before the action that sends the request: the button you press or the call you make. If the broken answer never reached the product, write "not tried: the broken answer never reached it", never "the page coped".
- When a field behaves oddly, vary the start before you judge it, as the `red-analysis` page says.
- A probe copies the client's call. When you imitate an SDK or API call by hand, name the call you imitate and send it in that call's shape: another shape tests another request, not the product.

Where bugs hide in a live flow: the places are listed once on the `test-design` page; in a live run, look for each of them this way:
- A field whose value goes to the server on every change (a quantity, an amount): setting the whole value at once hides the loss; key it one character at a time, reading the value and the focus after each.
- A dependency that fails: one error boundary around the whole page takes it all down; set up the broken answer before the action, as above.
- Reload or back in the middle of a save: reload right after the action that saves.
- State held before sign-in and merged on sign-in: build it as a guest and sign in through the page, once plain and once with the merge request failing, then compare what the account holds with what you built. A merge that fails while the sign-in still says success loses the person's state without a word: a defect of impact even when no requirement names the merge.
- A value you entered: follow it to the places that later show or use it and compare.
- Two paths at once and the second time: two tabs, a double submit, a retry after a timeout; then run the flow twice, and undo it.
- Error messages: bring up each error message the requirements name (never every message the world could produce) and read it as a person would, by the manual-pass rule on what a person must perceive.

- An exploratory check planned for `tests` names its box (time or steps) and what counts as a finding.
- A cell that violates its oracle is answered as the place's outcome allows: a bug where your stage writes bugs, otherwise handed on in its row, and asked too where no source says what must hold. It is never left in prose only, and the deep look files no bug on its own. Before you hand a breach on, narrow it down as the `red-analysis` page says: cut it, repeat it, say its worst effect.

## How checked
Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Did each attempt break the flow the way a user's world does (a dependency fails, a reload in the middle of a save), not only as the requirements list?
- Is each look a row made as you went, every place you opened answered, and a look that found nothing given what was tried?
- Are what slowed or blocked you and what was left unwalked said?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each look is a row made as the work went
- every place opened is answered before return
- a look that finds nothing says what was tried
- each live assumption is judged by the plan critic's three assumption questions (is it truly common logic, was the value read from the product's code, or is it a business decision that had to be asked)

## Examples
A hypothesis written before the capture (a made-up gym-class booking app with a seats field):
- Weak: "Try the seats field with big numbers and see what happens."
- Good: "H: a value over the 4-seat limit is clamped silently. Oracle: requirement 'more than 4 seats is refused with a message', so 5 must be refused in words. Refuted if: the page shows a refusal message and the booking is not made. Control: the same booking with 4 seats first."

One cell with its control, and a broken answer that never reached the page:
- "Control: a booking with the class list loading normally shows 12 classes. Cell: the class-list request fails with an error status, set before the click that opens the list. Seen: the page stays blank, no message -- violated; asked, since the requirements do not say what a failed list shows."
- "The request failure was set after I opened the page, so the list had already loaded: not tried, the broken answer never reached the page. Set it before the open and rerun."

Four ways to break a flow, each with what must hold (a start, not a list):
- A failed request: the server answers 500, or never answers. The page stays alive, the error is told in words, and nothing is lost silently.
- Keyed input, each its own attempt from the same start: type 12 one character at a time; erase the whole value; paste it; type past the limit; try 0; try -1. Each time the value is kept whole, focus stays, and a refusal is in words.
- A reload right after a save: the page shows what was saved and nothing else.
- State built as a guest, then sign in: nothing the guest built is lost or doubled.

Usage scenarios, each with what must hold (a start, not a list):
- A first visit: find the way to a first done thing and sign up on the way. Nothing chosen before the sign-up is lost or doubled.
- A forgetful person: forgot the password, forgot the email, forgot they changed the password. Each way back works and says in words what happened, and nothing the account held is lost.
- Does something, changes the settings, goes on with something else. What was done before the change is neither lost nor doubled, and what follows is shown under the new settings.
- As a guest adds to the cart and marks items as interesting, only then registers, changes the settings and goes on buying or adding to the cart. Every cart item and every mark survive the registration, none doubled, all shown under the new settings.
