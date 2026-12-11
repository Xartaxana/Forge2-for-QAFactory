# Test design: choose the examples by technique, for a reason the story gives

## Outcome

Every example a check, a case, a test or a live try uses was chosen for a reason the story or the product gives. Each technique used names its occasion in the story; each class the story touches has an example or is set aside with a reason; each edge of an ordered range is taken with its three values or left with a reason; each invalid value is tried on its own; what the techniques used leave out is said. The techniques are prompts for judgment, never a list to finish.

## Craft

### How to use the techniques

- A technique earns its place by an occasion in the story: a range, a set of classes, combined conditions, a status, options that combine, an object with operations, a flow, a claim, an area that broke before. Name the occasion; a technique with no occasion is not used. Covering the list of techniques is never a goal, and neither is coverage of the code: it cannot see a requirement nobody implemented.
- Each technique says when it pays, its rule, what it misses and its common mistake. Combine them: one technique ruling your thinking is a blind spot.
- Any technique runs from a plan or in a live exploratory run (the first wide, shallow look uses none), and each work uses it its own way: reading the requirements, what the text does not fix is a question; the plan chooses the examples, depth by risk; cases and tests take the values; a live run takes what to try next, where the product shows limits the text never named.
- The values to try come from the requirements and from the product itself (its field types, stored lengths, its own checks), never from a template; what each value must give comes from the requirements, never from what the code happens to do.
- One invalid value per attempt: send each invalid value on its own, every other input valid, with its own assertion, so a first refusal never hides a missing second one; such attempts may live in one case. Valid classes may share one attempt when each outcome is observable and its failure distinguishable.
- The project's own technique list, checklist or test-idea catalogue is its practice: read it fresh at each use and follow it; each entry handed to you gets its outcome (used, or not applicable with why). A list that contradicts testing logic is asked about with the reason. A checklist stays short and grows from the bugs it missed.

### Equivalence classes

- Pays when inputs or outputs fall into groups the product treats alike: kinds of account, ranges of amounts, types of file, an empty, single or full result.
- Rule: one example per class that behaves differently, invalid classes included. Two inputs share a class only when the same Then holds for both; when a Then differs, split it. Inputs with the same steps that differ only in the value entered and expected are one check with a table of values.
- Misses: a bug inside a class at a value nobody chose; the edges between classes.
- Mistake: skipping the classes that end in an error message; classes drawn from the field's name, not from the outcome.

### Boundary values

- Pays when a class is an ordered range: a number, a length, a count, a date, a size, a position in a list.
- Rule: at each edge of the range, three values: just below, at and just above; name the class of each. Only an ordered range has edges: a set of names, a choice of kinds or the content of free text has classes, not edges. Edges and refusals are chosen by meaning and risk, not every edge of every field.
- Hidden edges: the edge the text names is one of several. Look for the product's own: the field's data type (the largest number it holds, a number that rolls over), the stored length (a column that cuts), time (a leap day, a month end, daylight saving, a far date), what the page checks against what the server checks, and what a system downstream accepts.
- Misses: a bug away from every edge; an edge nobody found.
- Mistake: an edge copied from a number in the text, plus and minus one, without learning the product's limits; edges on an unordered field; one fixed list of values for every field.

### Decision tables

- Pays when conditions combine and the combinations lead to different outcomes.
- Rule: write the table: each column is one combination, a branch of the requirement, with its outcome; an empty cell is a question, never a guess. The plan keeps columns by risk and names the columns left out. For a changed condition joined by and/or, take a pair of examples per condition where only that condition flips and the outcome flips.
- Misses: a condition nobody listed; the order of events.
- Mistake: a column merged into another because its outcome looked alike; columns dropped without a name.

### State transitions and the order of events

- Pays where a status, a mode, a retry, a resume or two writers of one thing make the result depend on order.
- Rule: model it before choosing examples: the start state, the events, the transition conditions and the property that must hold. Take each allowed move, the forbidden moves and a move from the end state; enumerate the orders inside the model's bound with the shortest sequence that would show a failure; check the fitting sequences with the project's own means; say what the model enumerated and which combinations stayed outside it. Reading the requirements, each arrow is a requirement and each missing arrow a question.
- Misses: a state the model left out; the data inside a state.
- Mistake: every state visited but not every move; a model too coarse to tell which move failed.

### Settings with a few states

- Pays when the change touches a toggle, a switch or another setting.
- Rule: check the changed setting in every state it can take.
- Misses: two settings that act together; a setting changed while a flow is under way.
- Mistake: only the state the story's text shows; the off path is the one nobody tests.

### Combinations of options

- Pays when three or more independent options combine (a role, a state, a setting, a platform) and a failure can be told from a pass.
- Rule: cover every pair of values; say that combinations of three or more stay unchecked; for the factors judged risky raise the strength (triples and up), not the full product unless it is small.
- Misses: a bug that needs three values at once; dependencies between options.
- Mistake: pairs taken as complete; pairs used with two factors, known dependencies or no way to judge the result.

### Create, read, update, delete

- Pays for every object the story writes or shows.
- Rule: for each object, is each of the four operations said, and tried, by each role that may do it; the unsaid one is a branch or a question.
- Misses: what an operation does to other objects: a delete that leaves orphans, an update another view never shows.
- Mistake: create checked, update and delete forgotten.

### The negative of every rule

- Pays for every "can" and every "must" in the sources.
- Rule: for each "can", who cannot and what they see; for each "must", what happens when it is not met.
- Misses: a rule nobody wrote down; a refusal for another reason that looks like the right one.
- Mistake: the refusal assumed from the success path.

### Flows and usage scenarios

- Pays when the story is a sequence of steps toward a goal, or crosses features.
- Rule: the main flow, then each alternate and exception flow from the same start; an alternate the requirements name that no check walks is a gap. A usage scenario is a long route a person takes through several features, crossing their seams, where state built in one feature meets another; invent it from this product's features.
- Misses: one input in depth.
- Mistake: only the main flow walked.

### Claims

- Pays when the product says something about itself: the story, its help text, its messages, its documents.
- Rule: each claim is a candidate check; where a claim and the story disagree, ask, quoting both.
- Misses: what the product never claims.
- Mistake: only the story read; the help text, the messages and the documents left unread.

### Error guessing

- Pays as a complement to every other technique, most where the area broke before.
- Rule: from the area's earlier bugs, the check's hypothesis and the places below: the input that broke before, the forgotten refusal, the double submit.
- Misses: a bug unlike any the area had before.
- Mistake: guessing alone, with no technique that covers the rest.

### Where bugs hide (a start for every technique, never a list to finish)

- Edges of input: the field's limits and the classes its type allows: empty, one character, a long value, zero, a negative number, spaces only, a value with a separator, a pasted value, a multi-digit value typed one key at a time.
- Partial input: a field that goes to the server or redraws the page on each key loses what was typed: "12" becomes "1", or the focus leaves.
- Empty, many, repeated, reordered: nothing, one, a page and a half; the same action twice; the steps in another order.
- The interrupted operation: cancel halfway, reload or back in the middle of a save, a second click before the first answer, the back button after submit: the change lost, applied twice, or shown as saved when it was not.
- The state after an error: a form that kept or cleared what was typed, a half-saved record, a retry that creates a second one, a stale message.
- Failure of a dependency: each request the flow makes can fail; the other parts must still show and the person be told in words what is missing.
- State held before sign-in and merged on sign-in (a guest basket, a draft): lost or doubled at the merge.
- Permissions and roles: a new action is checked for the role that asked and forgotten for the others; the refusal path is the test; roles come from the requirements and the product, never from the code.
- Time: what "today" and "after" mean moves at midnight, month ends, time zones, daylight saving.
- Silent loss: a saved value quietly trimmed, a second record overwritten, a notification never sent. Read the stored state back, not the screen that confirmed it.
- A value entered in one place and shown or used in others: a list, an export, a message, another role's view.
- Seams between features: where changed code hands data to code it did not change, such as a new field the old consumer ignores or a format the reader does not expect; two features nobody walked together.
- Shared mutable state: caches, singletons, counters, a record two screens edit; the bug appears only when two paths touch it.
- Concurrency and order: double submit, two tabs, a retry after a timeout, a background job racing the request.
- Migrations and old data: records written before the change meet the new code.
- Flags and configuration: each switch doubles the paths and the off path is the one nobody tests.
- The second time and the undo: running the flow twice, or undoing it, finds idempotency and cleanup bugs.
- What the flow leaves behind: data it creates (a draft, a file, a scheduled job) and never removes grows until a limit trips; check what is left once the flow ends.
- Counts computed twice: totals, percentages and page counts built in two places drift apart by one; compare them.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A made-up seat-booking form: 1 to 8 seats per booking, a seat class (economy, business, first), members and guests, a sale flag. The examples are a start, never a list.

- Boundary values. Weak: "seats 8 and 9." Good: "Seats is an ordered range 1 to 8: 0, 1, 2 and 7, 8, 9, each its own attempt with the rest valid. Hidden edge: the page caps the field at 8 and the API takes any number, so 9 and 99999 go to the API too: a page check is not a server check."
- Classes, not edges: "Seat class has three classes and no order: one booking each, and one unknown class sent to the API."
- One invalid value per attempt. Weak: "0 seats, an empty name and a past date in one submit: refused." The first refusal hides whether the other two are checked at all. Good: three attempts, each with one invalid value and the rest valid, each with its own expected refusal.
- A decision table: member or guest, total over 100 or not, sale or not: eight columns. The plan keeps the four where a discount applies or must be refused and names the four left out, with why: no discount rule reaches them.
- A state model: a booking is held, paid or cancelled. Allowed: held to paid, held to cancelled, paid to cancelled with a refund. Forbidden: pay a cancelled booking. From the end state: cancel it again. Outside the model, named and not checked: two tabs paying one held booking.
