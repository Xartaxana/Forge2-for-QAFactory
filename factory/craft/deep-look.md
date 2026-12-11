# Deep look: breaking the flow the way the world breaks it

## Outcome
You try to break the story's flow the way a user's world does -- a dependency fails, a field is keyed one character at a time, the page is reloaded in the middle of a save -- and leave each look as a row made as you go. Every place you opened is answered before you return. A look that finds nothing says what was tried. It ends with what slowed or blocked it and what was left unwalked, as the manual-pass Outcome says.

## Craft
The Craft is a set of techniques you choose by the surface and the story's risk; none is owed by count.
- Write the hypothesis before the route: the breakage you expect, the oracle, and the observation that would refute it, all before you capture. A hypothesis with no refuting observation cannot fail: rewrite it until it can.
- Take one cell per call, with an undisturbed control: change one thing, and look at the same step with no change first. A page that looks the same without the change says nothing about it.
- Start from the first look's rows (the stage-2 rows): they are observations, never oracles. Go deep where one shows an odd answer or a place it could not reach; do not repeat its pass.
- Before the look, write its mission in one sentence: what you explore and what you want to find out. Besides the mission, a usage scenario may lead the look: a long route a person takes through several features, crossing their seams, where state built in one feature meets another. Invent the scenarios from this product's features; the examples are a start, never a list.
- The oracle is a requirement or another named source (the product elsewhere, an earlier version, its docs, a standard; the requirements page says where to look), quoted. Where the requirements and those sources are silent, the "what must hold" of the closest example tells you what to expect, and the silence is a question for the person.
- Invent the ways to break the flow from what you see in this product: its requests, fields, saves, sessions and its own specifics. The examples below are a start, never a list. A list of such ways the project keeps is read fresh as its practice, and each entry handed to you gets its outcome (done, or not applicable with why).
- Boundary values come from the field's ordered range in the requirements: one value inside, one at the limit, one beyond. Empty, long, pasted, zero and negative values are other classes: take those that fit the field's type. Where the requirements give no limit, ask, and try the values the field's type suggests. A silent clamp and a refusal in words are different behaviours: the oracle decides, never what the code happens to do.
- Capture the state before the action under test and the state that proves the outcome.
- Go a step at a time: act, look at what is really there (a disabled control, a missing row, an error message are in the page itself, not in a summary of it), then decide the next step.
- Set up the broken answer (for example, the server's 500) before the action that sends the request: the button you press or the call you make. If the broken answer never reached the product, write "not tried: the broken answer never reached it", never "the page coped".
- Vary the start on odd input. When a field behaves oddly, repeat the same keys from another start: empty and filled, selected and erased, a previous value, a different stock; write the start in the row.
- A probe copies the client's call. When you imitate an SDK or API call by hand, name the call you imitate and send it in that call's shape: another shape tests another request, not the product.

Where bugs hide in a live flow, one place each:
- A field whose value goes to the server on every change (a quantity, an amount). The page saves after the first character and redraws, and the second digit lands nowhere: "12" becomes "1". Setting the whole value at once hides it; key it one character at a time, reading the value and the focus after each.
- A dependency that fails. A page is built from several requests; when one fails, the other parts must still show and the person must be told in words what is missing. One error boundary around the whole page takes it all down. Each request the flow makes can fail: what does the person see?
- The state after an error: a form that kept or cleared what was typed, a half-saved record, a retry that creates a second one, a stale message.
- Reload or back in the middle of a save: the change is lost, applied twice, or shown as saved when it was not. Reload right after the action that saves.
- State held before sign-in and merged on sign-in (a guest basket, a draft). Build it as a guest and sign in through the page, once plain and once with the merge request failing, then compare what the account holds with what you built. A merge that fails while the sign-in still says success loses the person's state without a word: a defect of impact even when no requirement names the merge.
- Seams between features: where changed code hands data to code that did not change, such as a new field the old consumer ignores or a format the reader does not expect. Two features nobody walked together are a seam.
- Shared mutable state: caches, singletons, counters, a record two screens edit. The bug appears only when two paths touch it.
- Permissions and roles: a new action is checked for the role that asked for it and forgotten for the others; the refusal path is the test. Check an access rule per role the requirements name; never invent a role from the code.
- Concurrency and order: double submit, two tabs, a retry after a timeout, a background job racing the request.
- The second time and the undo: run the flow twice, or undo it, to find idempotency and cleanup bugs.
- What the flow leaves behind: data it creates (a draft, a file, a scheduled job) and never removes grows until a limit trips.
- Counts computed twice: totals, percentages and page counts built in two places drift apart by one. Compare them.
- A value that is entered in one place and shown or used in others: follow a value you entered to the places that later show or use it (a list, an export, a message, another role's view) and compare.
- Error messages: bring up each error message the requirements name (never every message the world could produce) and read it as a person would, by the manual-pass rule on what a person must perceive.

- An exploratory check planned for `tests` names its box (time or steps) and what counts as a finding.
- A cell that violates its oracle is answered as the place's outcome allows: a bug where your stage writes bugs, otherwise asked. It is never left in prose only, and the deep look files no bug on its own. Before you hand a breach on, cut it, repeat it and say its worst effect, by the manual-pass rule.

## How checked
Not generated yet: the rules your work is checked against will be listed here.

## Examples
A hypothesis written before the capture (a made-up gym-class booking app with a seats field):
- Weak: "Try the seats field with big numbers and see what happens."
- Good: "H: a value over the 4-seat limit is clamped silently. Oracle: requirement 'more than 4 seats is refused with a message', so 5 must be refused in words. Refuted if: the page shows a refusal message and the booking is not made. Control: the same booking with 4 seats first."

One cell with its control, and a broken answer that never reached the page:
- "Control: a booking with the class list loading normally shows 12 classes. Cell: the class-list request fails with an error status, set before the click that opens the list. Seen: the page stays blank, no message -- violated; asked, since the requirements do not say what a failed list shows."
- "The request failure was set after I opened the page, so the list had already loaded: not tried, the broken answer never reached the page. Set it before the open and rerun."

Four ways to break a flow, each with what must hold (a start, not a list):
- A failed request: the server answers 500, or never answers. The page stays alive, the error is told in words, and nothing is lost silently.
- Keyed input: type 12 one character at a time, erase the whole value, paste it, type past the limit, try 0 and -1. The value is kept whole, focus stays, and a refusal is in words.
- A reload right after a save: the page shows what was saved and nothing else.
- State built as a guest, then sign in: nothing the guest built is lost or doubled.

Usage scenarios, each a long route across features with what must hold (a start, not a list):
- A first visit: find the way to a first done thing and sign up on the way. Nothing chosen before the sign-up is lost or doubled.
- A forgetful person: forgot the password, forgot the email, forgot they changed the password. Each way back works and says in words what happened, and nothing the account held is lost.
- Does something, changes the settings, goes on with something else. What was done before the change is neither lost nor doubled, and what follows is shown under the new settings.
- As a guest adds to the cart and marks items as interesting, only then registers, changes the settings and goes on buying or adding to the cart. Every cart item and every mark survive the registration, none doubled, all shown under the new settings.
