# Choosing checks: ground the change, a hypothesis per check, techniques, reuse

## Outcome

Every requirement has a check or is set aside with a reason. Each check rests on a defect you expect, at a place, with its impact and an observable result whose source is a requirement or a person, never the code. The change is grounded in what it really touches, the implemented scope is compared with the requested one before the work goes on, and what nobody stated is asked about, not assumed. Existing tests are searched before a check is added. Forms named here (check list, fields, depth words) are defaults under the index's common rule.

## Craft

### Ground the change

- Ground the blast radius in actual dependencies: callers, consumers, shared state and contracts, using code, configuration or observations appropriate to the project.
- Before a full run compare the implemented scope with the requested scope. Report important missing or extra behaviour and ask the person whether to return it, test the agreed subset or accept a clarified scope: one critical question, or shown at the nearest stop, never a stop of its own. Distinguish refactoring evidence from a changed user outcome.
- Craft goes beyond test-design techniques: gather fuller requirements, check that each requirement is implemented and working, ground the radius beyond a code grep, and ask whether the parts lead to the story's one goal. An action with no visible consequence is asked about (is the result in another story, or is it broken), never accepted because the criteria were silent.
- A file beyond the ticket's subject (a shared helper, a migration, a configuration default) widens the story: name it with the requirement it touches, or raise it as a question.
- A contradiction the late code shows against an approved check is raised as a finding or a question, never settled by editing the check.
- When the project declares several environments, each check names the one it runs on.
- A free request (a person asks to check something with no story): use the expectation sources the request states, and return the actual observations and the gaps.

### A hypothesis, impact and depth per check

- Write the bug you expect before the check: a defect class at a place, its impact, the observable result and where its expected value comes from. Think in mutations (a flipped condition, an off-by-one, a missing check); a check no such change turns red is weak. An observation from the first look at the product is evidence for what to automate as red or hand to a person, never an oracle.
- A check with no hypothesis is at most a smoke check, one per requirement.
- `impact` is how bad the consequence is if this defect ships, as a risk word (low, moderate, severe, unknown). The kind of harm (data, money, access and so on) is written in words inside the hypothesis. The order of work comes from impact and likelihood, never from a priority typed by hand.
- Risk chooses the depth of checking, not the price of the model. Judge each changed behaviour on its own: ticket priority, diff length, a component's name or missing tests alone do not decide risk, and an unknown consequence stays unknown, never low. Missing coverage raises the checking owed and lowers confidence; it does not invent a catastrophe. A budget shortage never lowers risk: offer a cheaper sufficient level or show the gap.
- Severe, evidenced consequences (unauthorized access, irreversible data loss, material financial harm, a key flow failing broadly; a one-line access change may qualify) get critical depth: positive and negative paths, boundaries, recovery, idempotency and data-integrity rules where they apply, every material branch of the expected result, and a sensitivity proof for each new assertion (see the self-check). Bounded, reversible, local effects with a clear oracle and low likelihood get low depth. The rest is normal depth. Unknown impact or oracle, or sources that disagree, never go to low; the unresolved scope is written down.
- An async negative check needs an action-completion or observation boundary. A limited list query does not prove absence without a complete search or a direct lookup.
- Rank by impact times likelihood. A few deep checks on the riskiest requirement beat one shallow check each; say which get less and why. When the flow is new end to end, one thin check on the main path comes first: if it is red, the deep checks behind it tell nothing.
- A check that something is NOT written names a control that writes; otherwise it cannot fail. An unsettled expected value stays unresolved with its question.
- When a risk is real but the result unknown, plan an exploration at the exploratory level with a goal, its box (time or steps) and what counts as a finding.

### What the expected result may rest on

- Every Then is observable and has an oracle grounded in the requirements. An observation is what is seen, not the action: "visible", "header", "address", "first record" or "response 200" alone is no expected result. What a person must read is judged on the manual-pass page.
- A response can prove a response requirement; use an independent channel for an effect beyond it, such as persistence or delivery. A refusal is checked by its effect and by unchanged state: the refusal shown, and what it guards re-read unchanged, with no side edit elsewhere. That the product never attempted the refused write needs a call signal or an audit (a request or call log, the project's audit trail, a lower-level check of the call); with neither, the check claims effect and unchanged state only and names the attempt unproven.
- When the source fixes no exact value but does fix a relation between two runs (a narrower filter never returns more rows, a repeat changes nothing, reordering the inputs keeps the total), assert that relation and quote its source; each run's base is asserted as working first, because two refusals keep every relation.
- A requirement that contradicts what the first look at the product saw: the check follows the requirement and the discrepancy is a finding.
- A Given the stand may lack is a precondition that names who gives it: the check itself (its own data), the stand's account, or a question.
- A check on "unchanged" or "as before", and a check against a reference, names its working base: which answer counts as working (a successful status and a true flag, a non-empty value), because a refusal answers the same on both sides. A base the stand cannot give is a precondition, never a match with the reference.
- A reference (an etalon) is an optional source of the expected result: an earlier version of the product, another application the story repeats, or anything the project names. Use it where the project or story (an upgrade, a migration, a refactoring) has one; it is never an obligatory behaviour. Try in order and record each attempt: an environment that already runs the reference; history (version control, old cases, old bugs, recordings); the project's own reference (a golden file, a staging snapshot, a design file) with its source and why it is reliable. None reached: ask the person. The reference and its route are a source with provenance, cited by the expectation. Build or launch no reference yourself, only one the project already runs or one the person tells you how to run. The story's requirement outranks a reference: the difference is named in the expectation, never copied silently. Never read the reference from the product's current code.
- When you think a test is needed for a rule nobody stated, or the expectation is only common logic, that is a reason to look and ask, never to write a test: put it as a proposed test with its reason among the questions to the team. Its expectation stays unresolved until the person's answer; every proposed test has its expectation written from its question.

### Techniques

Choose examples by consequential outcomes: equivalence classes and boundaries first, meaningful combinations where conditions interact, deeper passes where a signal justifies them. Valid partitions may share one check, when each outcome is observable and its failure distinguishable; invalid values never share one attempt (see invalid values below). An economical check with equivalent evidence is accepted; there is no prescribed number of inputs or cases.

- Where the order of events changes the result (a status, a resume, a retry, two writers of one thing), model it before choosing examples: name the start state, the events, the transition conditions and the property that must hold; enumerate the orders inside the model's bound with the shortest sequence that would show a failure; check the fitting sequences with the project's own means; say what the model enumerated and which combinations stayed outside it.
- Boundary value analysis: for each range, just below, at and just above each edge; name the partition of each. Boundary and negative checks go on meaningful edges and refusals, by scope and risk, at and beyond each edge.
- Equivalence partitioning: one partition per class that behaves differently. Inputs with the same steps that differ only in the value entered and expected are one check with a table of values. Equivalence by consequence: two inputs share a partition only if the same Then holds for both; when a Then differs, split it.
- State transitions: for anything with a status, each allowed move, the forbidden move, and a move from the end state.
- Invalid values: send each invalid value on its own, every other input valid, with its own assertion, so a first refusal never hides a missing second one; such attempts may live in one case.
- Decision tables: when conditions combine, one partition per column the plan kept; name the rest as left out. For a changed condition joined by and/or, choose a pair of examples per condition where only that condition flips and the outcome flips.
- Settings with a few states: a changed toggle, switch or other setting is checked in every state it can take.
- Pairwise: for options that combine (role, state, setting) cover every pair of values; say that combinations of three or more stay unchecked; for the factors marked risky raise the strength (triples and up), not the full product unless it is small.
- Use-case flows: the main flow, then each alternate and exception flow from the same start; an alternate the requirements name that no check walks is a gap.
- Error guessing: from the area's earlier bugs and the hypothesis: the input that broke before, the forgotten refusal, the double submit.
- One requirement per Then, many Thens per check. A check asserts its own requirements only.
- The negative twin: for each Then that something happens, add what must stay unchanged (the neighbouring record, another user's data); apply it to every write, delete and send.
- Take the walked path: steps follow the path the first look at the product walked or an equivalent one, and a step off it says why.
- Every function of the story is walked by a check that goes through it as a person does and records every oddity on the way.

### Where bugs hide (look for each while planning)

- Edges of input: the field's limits (the maximum, one past it) and the classes that fit its type: empty, one character, spaces only, a value with a separator, a pasted value, a multi-digit value typed one key at a time.
- Focus and partial input: a field that goes to the server or redraws the page on each key loses what was typed; its Then is the value kept whole and the field still in focus.
- Empty, many, repeated, reordered: nothing, one, a page and a half; the same action twice; the steps in another order.
- The interrupted operation: cancel halfway, reload mid-save, a second click before the first answer, the back button after submit.
- Permissions and roles: a permission refusal is two Thens, the denied call and an allowed call by the same account proving the account works. A new action is checked for the role that asked and forgotten for the others: check an access rule per role the product distinguishes, as parameters of one check where enough; never invent a role from the code. For each new or changed read or write of a record by its id, repeat the call as a second account of the same role with the first account's id, at the API and not only on screen; expect a refusal and the record unchanged.
- Server-written values: a stamp or count written later needs a tolerance from the requirements and a "cannot tell" outcome; if the write follows the response, its upper bound is never the moment the call returned. Time moves what "today" and "after" mean: midnight, month ends, time zones, daylight saving.
- Shared data: where the stand cannot be reset, a check reads only its own uniquely marked records; a global count or bulk data is fragile, so plan it on its own data or say why not.
- Order between checks: a Then that only makes sense after another check says which one.
- Look-alike outcomes: two failures can show the same message; a Then that reads only the message cannot tell a refusal from a crash, so it reads a second signal as well.
- Silent loss: a saved value quietly trimmed, a second record overwritten, a notification never sent. Read the stored state back, not the screen that confirmed it.
- The changed branches of the diff: each new condition, early return or moved check is a place the old behaviour can break; before you stop, lay the changed branches beside the checks, because a branch with no check and no reason is a hole in the plan.
- Seams between features: where changed code hands data to code it did not change, such as a new field the old consumer ignores or a format the reader does not expect.
- Shared mutable state: caches, singletons, counters, a record two screens edit; the bug appears only when two paths touch it.
- Concurrency and order: double submit, two tabs, a retry after a timeout, a background job racing the request.
- Failure of a dependency: each request the flow makes can fail; what does the person see when it does?
- Migrations and old data: records written before the change meet the new code.
- Flags and configuration: each switch doubles the paths and the off path is the one nobody tests.
- The second time and the undo: running the new flow twice, or undoing it, finds idempotency and cleanup bugs.
- What the flow leaves behind: data a flow creates (a draft, a file, a scheduled job) and never removes grows until a limit trips; plan a check for it.
- Counts computed twice: totals, percentages and page counts built in two places drift apart by one; compare them.
- Appearance is cheap, behaviour is not: colour, badge and icon state rarely earn end-to-end code; the behaviour does.
- A norm row (a rule the project states as its norm) does not wait for a question about the norms list: the norm is its oracle.

### Reuse, norms and disagreement

- The project's test-writing norms (found in its own files and kept as knowledge with a link) are read first and followed. A norm that contradicts testing logic (skip what is missing, no negative checks) is asked about with the reason, the checks that rest on it wait, the work goes on, and the answer is followed and recorded.
- Search the project's tests and checks first. Extend or parametrise before adding; a new file is for what nothing covers; name the search.
- A manual check that changes a record others read says so, and whether it must run alone. Data and accounts the project's way first; only what it cannot make is a question at the stop.
- Code that contradicts a requirement gets one check at the lowest level, expected red. Two tenable readings of a contradiction: plan both and show both, never pick one.
- A field of a check you disagree with is kept and the disagreement is said, as a finding about that check, never a silent change.
- Checks that share a mutable resource (an account, a data set, a results folder) without proven isolation share one `check_group` by the rule on the stand page, which you and the plan's critic read for it.

### Self-check before you finish

Ask each of these of your own plan, as the critic will:

- Does every sentence, field and branch of the sources have a requirement, and does any requirement fold two behaviours into one? A boundary the text is silent on (empty, maximum, the second time) with no branch and no question is a gap in the requirements behind your checks.
- Seed the defect: plant the defect of each check's hypothesis at its place. Does the Then fail? If not, the check is weak. A negative check needs proof its branch is reachable; a permission refusal needs an allowed call by the same account and the reason a source names; the data must tell the outcomes apart; the defect must not be mocked away.
- Are cases one branch apart merged, and does a check on a high rung say whether a lower level is possible, as the levels page asks?
- Does the plan's declared technique show up in the data? Where a requirement has a limit, is there a check at it and beyond it; where it has classes, one of each?
- Is every Given the stand may lack written as a precondition with a giver?
- Is a Then contradicted by another source (comments, out-of-scope notes, the parent)? Then it goes to a question with both quotes; a value taken from a precedent with no named, quoted source is unknown, not an assertion. Does a Then read from a response name a field the response really has (when the shape cannot be read, say unverified, never pass)?
- Does a Then answer its own requirement and not another's, and does a time-fork Then follow the server-written values rule?
- Did you steer by the stand's account and roles the project knows, and keep to the walked path? A new word in a closed list is written as other with words, never refused and never used to carry the code as a source.
- Was a doubt (an open question, an unverified row, a "cannot tell") covered with a default? The work must go on safely from it.
- Follow one requirement end to end: register, check, Then; a hand-over that loses a word of it is a finding.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A weak expected result and its good form (product: a parking permit portal).

- Weak: "Check that the permit page is visible after renewal." It names the action and a look, so it can pass on a broken renewal.
- Good: "Renew a permit that expires on 31 Dec: the expiry date shown becomes 31 Dec of next year (source: requirement 4); read the permit back after reload, and the renewal fee total is unchanged on the other permit of the same account (negative twin)."

A hypothesis written before the check: "Defect: the renewal limit of 3 is checked on create, not on edit. Place: edit-permit. Impact: severe (a paying user is overcharged). Observable: the 4th renewal is refused with the limit message and the stored count stays 3. Source: requirement 7."

A check against a reference: "Report totals match the earlier version. Working base: the old report returns a non-empty total for the same account; an error page that reads the same on both builds does not count as a match."

A proposed test with its reason: "Question for the team: should an expired permit renew? No source says. Proposed check: renew an expired permit, expect a refusal. Reason: the renewal screen allows it today. No autotest until you answer."

A test plan in the story's words (what a person reads before saying yes): "Left open by the critic: each point the plan critic did not close, fixed by a later stage where it can be, and the report names what stays. Goal: renewal fees are right and a refused renewal changes nothing; depth: severe for fees, normal for the rest. Levels: the fee rounding at the lowest level, the payment return at the user path. Checks by level: for each, what it covers, the requirement, the defect expected, its impact and whether it is automated or walked by hand. Techniques used, and the seams between features. Requirements with no check and why. Non-functional wishes. Regression, or 'no regression: why'. Environment: each environment the plan uses, its address, its source, and which check runs where. Where tests go: the tests folder, the file form, the mock base proposed. Requirements added after the first reading. What I decided. My assumptions, one line each with its reason. Exploration: its goal and time cap. Questions to the team, each with the default I go on with, and each proposed test with its reason."
