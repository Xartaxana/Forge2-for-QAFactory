<!-- card: C2-4 -->
# Deep look: breaking the flow the way the world breaks it

## Outcome
You try to break the story's flow the way a user's world does -- a dependency fails, a field is keyed one character at a time, the page is reloaded in the middle of a save -- and leave each look as a row made as you go. Every place you opened is answered before you return. A look that finds nothing says what was tried.

## Craft
The Craft is a set of techniques you choose by the surface and the story's risk; none is owed by count. (amend:A26)
- Write the hypothesis before the route: the breakage you expect, the oracle, and the observation that would refute it, all before you capture. A hypothesis with no refuting observation cannot fail: rewrite it until it can. (refs:A20, amend:A26)
- Take one cell per call, with an undisturbed control: change one thing, and look at the same step with no change first. A page that looks the same without the change says nothing about it. (refs:A20, amend:A26)
- Start from the first look's rows (the stage-2 rows): they are observations, never oracles. Go deep where one shows an odd answer or a place it could not reach; do not repeat its pass. (amend:A26)
- The oracle is a requirement, quoted. Where the requirements are silent, the oracle sentence of the axis tells you what to expect, and the silence is a question for the person. (amend:A26)
- The perturbation axes are in `perturbations.yaml`, handed with this page; use them, do not copy them. For each request and field you take, judge which axis fits the surface. A list of axes or an exploration practice the project keeps is read fresh beside them, and each such entry handed to you gets its outcome row (done, or not applicable with why). (amend:A26)
- Boundary values and classes on every field you meet: one value inside, one at the limit, one beyond, empty, long, 0, a negative, a pasted value. The limit comes from the requirements; where they give none, ask and try 0, -1 and a long number anyway. A silent clamp and a refusal in words are different behaviours: the requirement decides, never what the code happens to do. (amend:A26)
- Capture the state before the action under test and the state that proves the outcome. (amend:A26)
- Go a step at a time: act, look at what is really there (a disabled control, a missing row, an error message are in the page itself, not in a summary of it), then decide the next step. (amend:A26)
- Make the failure before the action that sends it. A failure that never fired is "not tried: the request was not sent", never "held". (amend:A26)
- Vary the start on odd input. When a field behaves oddly, repeat the same keys from another start: empty and filled, selected and erased, a previous value, a different stock; write the start in the row. (amend:A33, amend:A26)
- A probe copies the client's call. When you imitate an SDK or API call by hand, name the call you imitate and send it in that call's shape: another shape tests another request, not the product. (amend:A26)

Where bugs hide in a live flow, one place each:
- A field whose value goes to the server on every change (a quantity, an amount). The page saves after the first character and redraws, and the second digit lands nowhere: "12" becomes "1". Setting the whole value at once hides it; key it one character at a time, reading the value and the focus after each. (amend:A26)
- A dependency that fails. A page is built from several requests; when one fails, the other parts must still show and the person must be told in words what is missing. One error boundary around the whole page takes it all down. Each request the flow makes can fail: what does the person see? (amend:A26)
- The state after an error: a form that kept or cleared what was typed, a half-saved record, a retry that creates a second one, a stale message. (amend:A26)
- Reload or back in the middle of a save: the change is lost, applied twice, or shown as saved when it was not. Reload right after the action that saves. (amend:A26)
- State held before sign-in and merged on sign-in (a guest basket, a draft). Build it as a guest and sign in through the page, once plain and once with the merge request failing, then compare what the account holds with what you built. A merge that fails while the sign-in still says success loses the person's state without a word: a defect of impact even when no requirement names the merge. (amend:A26)
- Seams between features: where changed code hands data to code that did not change, such as a new field the old consumer ignores or a format the reader does not expect. Two features nobody walked together are a seam. (amend:A26)
- Shared mutable state: caches, singletons, counters, a record two screens edit. The bug appears only when two paths touch it. (amend:A26)
- Permissions and roles: a new action is checked for the role that asked for it and forgotten for the others; the refusal path is the test. Check an access rule per role the requirements name; never invent a role from the code. (amend:A26)
- Concurrency and order: double submit, two tabs, a retry after a timeout, a background job racing the request. (amend:A26)
- The second time and the undo: run the flow twice, or undo it, to find idempotency and cleanup bugs. (amend:A26)
- What the flow leaves behind: data it creates (a draft, a file, a scheduled job) and never removes grows until a limit trips. (amend:A26)
- Counts computed twice: totals, percentages and page counts built in two places drift apart by one. Compare them. (amend:A26)

- An exploratory check planned for `tests` names its box (time or steps) and what counts as a finding. (amend:A26)
- A cell that violates its oracle is answered as the place's outcome allows: a bug where your stage writes bugs, otherwise asked. It is never left in prose only, and the deep look files no bug on its own. (amend:A26)

## How checked
Generated by pages_check.py --write-how-checked (C2-1); not generated yet.

## Examples
A hypothesis written before the capture (a made-up gym-class booking app with a seats field):
- Weak: "Try the seats field with big numbers and see what happens."
- Good: "H: a value over the 4-seat limit is clamped silently. Oracle: requirement 'more than 4 seats is refused with a message', so 5 must be refused in words. Refuted if: the page shows a refusal message and the booking is not made. Control: the same booking with 4 seats first."

One cell with its control, and a failure that never fired:
- "Control: a booking with the class list loading normally shows 12 classes. Cell: the class-list request fails with an error status, set before the click that opens the list. Seen: the page stays blank, no message -- violated; asked, since the requirements do not say what a failed list shows."
- "The request failure was set after I opened the page, so the list had already loaded: not tried, the request was not sent. Set it before the open and rerun."

## Seeded tasks
seeded_set: none yet -- C2-6 not built
