# Test design: choose the examples by technique, for a reason the story gives

## Outcome

Every example a check, a case, a test or a live try uses was chosen for a reason the story or the product gives. Each technique used names its occasion in the story; for each datum the behaviour depends on, entered or not, each class the story touches has an example or is set aside with a reason; each edge of an ordered range is taken with its three values or left with a reason; each invalid value is tried on its own; what the techniques used leave out is said. The techniques are prompts for judgment, never a list to finish.

## Craft

### How to use the techniques

- A technique earns its place by an occasion in the story: a range, a set of classes, combined conditions, a status, options that combine, an object with operations, a flow, a claim, an area that broke before, a date or a clock, an action two people or two requests can take at once, a flag, roles, an amount of money, an older version the change must match. Name the occasion; a technique with no occasion is not used. Covering the list of techniques is never a goal, and neither is coverage of the code: it cannot see a requirement nobody implemented.
- Each technique says when it pays, its rule, what it misses and its common mistake. Combine them: one technique ruling your thinking is a blind spot.
- Any technique runs from a plan or in a live exploratory run (the first wide, shallow look uses none), and each work uses it its own way: reading the requirements, what the text does not fix is a question; the plan chooses the examples, depth by risk; cases and tests take the values; a live run takes what to try next, where the product shows limits the text never named.
- The values to try come from the requirements and from the product itself (its field types, stored lengths, its own checks), never from a template; what each value must give comes from the requirements, never from what the code happens to do.
- One invalid value per attempt: send each invalid value on its own, every other input valid, with its own assertion, so a first refusal never hides a missing second one; such attempts may live in one case. Valid classes may share one attempt when each outcome is observable and its failure distinguishable.
- The project's own technique list, checklist or test-idea catalogue is its practice: read it fresh at each use and follow it; each entry handed to you gets its outcome (used, or not applicable with why). A list that contradicts testing logic is asked about with the reason. A checklist stays short and grows from the bugs it missed.

### Equivalence classes

- Pays when any datum the behaviour depends on falls into groups the product treats alike, whether a person enters it, it is read from a store or another service, is computed, adds up over several acts, or is a count or a time; the outputs too: kinds of account, ranges of amounts, types of file, an empty, single or full result.
- Rule: name the data the behaviour depends on first, those nobody enters here among them, then the classes of each; one example per class that behaves differently, invalid classes included. Two inputs share a class only when the same Then holds for both; when a Then differs, split it. The same refusal alone does not make one class: a negative number, zero and a text are three, for the product can treat each apart, also when one fault lets all of them in. Inputs with the same steps that differ only in the value entered and expected are one check with a table of values.
- Misses: a bug inside a class at a value nobody chose; the edges between classes.
- Mistake: skipping the classes that end in an error message; classes drawn only for what is entered on the screen; classes drawn from a name, not from the outcome.

### Boundary values

- Pays when a class is an ordered range: a number, a length, a count, a date, a size, a position in a list, wherever the value comes from.
- Rule: at each edge of the range, three values: just below, at and just above; name the class of each. Only an ordered range has edges: a set of names, a choice of kinds or the content of free text has classes, not edges. Zero, empty and the largest are edges of a value that is stored, computed or added up as much as of one that is entered; a limit on what adds up is reached by several acts, not only by one. Edges and refusals are chosen by meaning and risk, not every edge of every datum.
- Hidden edges: the edge the text names is one of several. Look for the product's own: the type the value is kept in (the largest number it holds, a number that rolls over), the stored length (a column that cuts), time (a leap day, a month end, daylight saving, a far date), what the page checks against what the server checks, and what a system downstream accepts.
- Misses: a bug away from every edge; an edge nobody found.
- Mistake: an edge copied from a number in the text, plus and minus one, without learning the product's limits; edges on data with no order; edges only of what is entered; one fixed list of values for every datum.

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

### Flags, settings and configurations

- Pays when the change touches a toggle, a switch, a feature flag, a configuration value or a tenant's settings.
- Rule: check the changed setting in every state it can take. For a flag, the states that matter: the one production has now, the one planned for the release, the default the product falls back to when the flag or the configuration cannot be read, and any state that broke before. Flags that act on the same behaviour are combined: two in all their joint states, three or more as Combinations of options below says; never every combination of every flag.
- Misses: a setting changed while a flow is under way; flags that interact where nobody knew they did.
- Mistake: only the state the story's text shows; the off path is the one nobody tests; the fallback never tried.

### Combinations of options

- Pays when three or more independent options combine (a role, a state, a setting, a platform) and a failure can be told from a pass.
- Rule: cover every pair of values; say that combinations of three or more stay unchecked; for the factors judged risky raise the strength (triples and up), not the full product unless it is small.
- Misses: a bug that needs three values at once; dependencies between options.
- Mistake: pairs taken as complete; pairs used with two factors, known dependencies or no way to judge the result.

### Create, read, update, delete

- Pays for every object the story writes or shows.
- Rule: for each object, is each of the four operations said, and tried, by each role that may do it; the unsaid one is a branch or a question. Follow the object past its update and delete where the product keeps it: a soft delete and its restore, an archive, a retention period, and its copies in exports, search and caches.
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

### Time and the clock

- Pays when the story has a date, a deadline, an expiry, a schedule, a timer, or people in more than one time zone.
- Rule: control the clock rather than wait for it (how to fake one is on the `test-doubles` page). Whose time zone counts (the person's, the server's, the place's) comes from the requirements; silence is a question. Beside the hidden edges of dates under Boundary values, take the minute before and after midnight, a local date unlike the UTC date, both daylight saving changes (the hour that is skipped and the hour that repeats, so days of 23 and 25 hours), a zone with a half-hour or 45-minute offset, and a client clock ahead of or behind the server's. A scheduled job on a changeover night runs once, never zero or two times; a future local event keeps its local time when the zone's rules change.
- Misses: zone rules that change after the release; clocks that drift on real devices.
- Mistake: a test green only in the tester's zone and on today's date; the expected time computed with the library the product uses.

### Concurrent and repeated actions

- Pays for a one-time action, a limit, a balance, a stock count, a submit, and a record two people edit.
- Rule: send the requests one after another first to learn the normal result, then the same requests at once, at the API and not only through the button. A requirement that says "while" is checked with the two acts overlapping, and the proof shows that they did; one after the other is another check. Read the stored state back and count what happened: records, charges, messages, stock. A retry is checked as the `api-and-contract` page says for a repeated call. Two people saving one record: the requirements say who wins; silence is a question.
- Misses: a race window narrower than the stand lets you hit; load that only production has.
- Mistake: a disabled button taken as proof that the server refuses the second request.

### Permission matrix

- Pays when the story names roles, owners of records, tenants or shared links.
- Rule: write the matrix from the requirements and the product's roles: each role, on records it owns, on another account's of the same role and on another tenant's, against each action. Every deny cell is a check, at the API and not only on screen; the cells of one action are rows of one test, as the `test-code` page says; an action the matrix lacks is a question, its expected result open until answered; meanwhile an access the product grants there is reported as a risk, never as a pass. Take a role changed in the middle of a session, and what runs outside the request: background jobs, exports, files and links. How a refusal is checked is on the `check-selection` page, and its control on the `test-code` page.
- Misses: a role nobody listed; a path to the data the matrix never named.
- Mistake: only the allowed cells tested; a hidden button taken as proof.

### Calculations and money

- Pays when the story computes an amount: a price, a tax, a discount, a fee, a share, a total.
- Rule: the expected value comes from the requirement's rounding rule (where it rounds: per item, per line or on the total; how: half up, half to even, down), worked by hand or by a second means, never with the product's own rounding. Take a half exactly, per line against on the total, a currency with no minor unit and one with three decimals, the smallest and the largest amount, and parts (instalments, prorations, refunds, splits) that must add back to the whole. A rule the text does not give is a question.
- Misses: a currency or a tax nobody named.
- Mistake: an expected value copied from the code; only a two-decimal currency tried.

### An older version as the oracle

- Pays when the change must keep behaviour: a refactor, a migration, a replacement with no change of requirement.
- Rule: the same inputs to the old and the new version; values that change by themselves (stamps, ids, an order that does not matter) masked; the differences the change intends written before the comparison, and every other difference judged against the requirements: a defect of the new version, an old defect the new one fixed, or one more intended difference the person confirms; one the requirements do not settle goes to the person, before and now shown, and unanswered stays a gap. Never run a write twice against shared data. Where the old version comes from and what counts as its working answer are on the `check-selection` page.
- Misses: a defect both versions share; behaviour the old version never had.
- Mistake: the old version's bug kept as expected; intended differences left unlisted, so a new one hides among them.

### Where bugs hide (a start for every technique, never a list to finish)

- Edges of the data: the limits and the classes the type allows, of what is entered and of what is only read or adds up (a stored amount of zero, a record with an empty name, none or very many of a thing, a total past its limit after several acts). For what is entered: empty, one character, a long value, zero, a negative number, spaces only, a value with a separator, a pasted value, a multi-digit value typed one key at a time.
- Partial input: a field that goes to the server or redraws the page on each key loses what was typed: "12" becomes "1", or the focus leaves.
- Empty, many, repeated, reordered: nothing, one, a page and a half; the same action twice; the steps in another order.
- The interrupted operation: cancel halfway, reload or back in the middle of a save, a second click before the first answer, the back button after submit: the change lost, applied twice, or shown as saved when it was not.
- The state after an error: a form that kept or cleared what was typed, a half-saved record, a retry that creates a second one, a stale message.
- Failure of a dependency: each request the flow makes can fail; the other parts must still show and the person be told in words what is missing. An error answer from the server and a connection cut with no answer are two failures: a product that copes with one may stay silent on the other, so each is tried.
- A session that ends in the middle: it expires, or the person signs out in another tab or on another device, and the next action goes out signed out; the action is lost without a word, or what the product shows is no longer true.
- State held before sign-in and merged on sign-in (a guest basket, a draft): lost or doubled at the merge.
- Permissions and roles: a new action is checked for the role that asked and forgotten for the others; the refusal path is the test; roles come from the requirements and the product, never from the code.
- Time: what "today" and "after" mean moves; the Time and the clock technique above says where to look.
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

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does each technique you used name its occasion in the request or the product, and each class it touches have an example or a reason to leave it?
- Are the classes and edges drawn for every datum the behaviour depends on, what is read, computed or adds up included, and not only for what is entered?
- Is each edge of an ordered range taken with its three values, or left with a reason?
- Is each invalid value tried on its own, every other input valid?
- Have you said what the techniques you used leave out?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each technique a plan uses names its occasion in the story, and a case or test that adds a technique its check did not name names its own; a technique with no occasion, or a list of techniques covered for its own sake, is a finding
- the data the behaviour depends on are named, entered or not, and each has its classes and, where it is ordered, its edges; a plan that draws them only for what is entered is a finding
- a boundary check stands on an ordered range only, with the values just below, at and just above each edge it takes; an edge copied from the text with no look for the product's own limits is a note
- each invalid value is tried on its own, every other input valid; two invalid values in one attempt is a finding
- the decision-table columns the plan left out are named

## Examples

A made-up seat-booking form: 1 to 8 seats per booking, at most 8 seats of one event a member, a seat class (economy, business, first), members and guests, a sale flag. The examples are a start, never a list.

- Boundary values. Weak: "seats 8 and 9." Good: "Seats is an ordered range 1 to 8: 0, 1, 2 and 7, 8, 9, each its own attempt with the rest valid. Hidden edge: the page caps the field at 8 and the API takes any number, so 9 and 99999 go to the API too: a page check is not a server check."
- Data nobody enters. Weak: "the form has one number, seats, so its edges are the edges." Good: "The booking also depends on the event's price and on its free seats, both only read here. Price: 0 (a free event, booked through to the end), the smallest and the largest the store can hold. Free seats: 0, 1, and exactly as many as are booked. A member may hold 8 seats of one event: 5, then 3, then 1 more."
- Classes, not edges: "Seat class has three classes and no order: one booking each, and one unknown class sent to the API."
- One invalid value per attempt. Weak: "0 seats, an empty name and a past date in one submit: refused." The first refusal hides whether the other two are checked at all. Good: three attempts, each with one invalid value and the rest valid, each with its own expected refusal.
- A decision table: member or guest, total over 100 or not, sale or not: eight columns. The plan keeps the four where a discount applies or must be refused and names the four left out, with why: no discount rule reaches them.
- A state model: a booking is held, paid or cancelled. Allowed: held to paid, held to cancelled, paid to cancelled with a refund. Forbidden: pay a cancelled booking. From the end state: cancel it again. Outside the model, named and not checked: two tabs paying one held booking.
- Time: a booking at 02:30 local on the night the clocks go forward names a time that does not exist: the product refuses or moves it as the requirements say; on the night the clocks go back, the reminder job runs once, not twice.
- Concurrent actions: two requests for the last seat at once, at the API: one booking stored, one refused, the seats left read back as 0, one payment taken.
- Money: three seats at 10.05 with 15% off: rounded per seat (half up), 3 x 8.54 = 25.62; rounded on the total, 30.15 x 0.85 = 25.6275, so 25.63. The requirement's rule decides which; the expected total is worked by hand.
