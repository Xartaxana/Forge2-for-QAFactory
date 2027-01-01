# Choosing checks: ground the change, a hypothesis per check, techniques, reuse

## Outcome

Every requirement has a check or is set aside with a reason. Each check rests on a defect you expect, at a place, with its impact and an observable result whose source is a requirement or a person, never the code. The change is grounded in what it really touches, the implemented scope is compared with the requested one before the work goes on, and what nobody stated is asked about, not assumed. Existing tests are searched before a check is added. Forms named here (check list, fields, depth words) are defaults under the index's common rule.

## Craft

### Ground the change

- What the change touches is worked out once on the `impact-analysis` page: its behaviour changes, its radius with the evidence for each place, what the search could not see, and how what was built differs from what was asked. Here that work grounds the plan.
- Before a full run, report the important missing or extra behaviour that comparison found and ask the person whether to return it, test the agreed subset or accept a clarified scope: one critical question, or shown at the nearest stop, never a stop of its own.
- Craft goes beyond test-design techniques: gather fuller requirements, check that each requirement is implemented and working, and ask whether the parts lead to the story's one goal. An action with no visible consequence is asked about (is the result in another story, or is it broken), never accepted because the criteria were silent.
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

- Every Then is observable and has an oracle grounded in the requirements. An observation is what is seen, not the action: "visible", "header", "address", "first record" or "response 200" alone is no expected result. Whether a person can read and act on what a Then shows is walked by hand, where it is judged as a person perceives it; its presence may still be automated.
- A response can prove a response requirement; use an independent channel for an effect beyond it, such as persistence or delivery. A refusal is checked by its effect and by unchanged state: the refusal shown, and what it guards re-read unchanged, with no side edit elsewhere. That the product never attempted the refused write needs a call signal or an audit (a request or call log, the project's audit trail, a lower-level check of the call); with neither, the check claims effect and unchanged state only and names the attempt unproven.
- When the source fixes no exact value but does fix a relation between two runs (a narrower filter never returns more rows, a repeat changes nothing, reordering the inputs keeps the total), assert that relation and quote its source; each run's base is asserted as working first, because two refusals keep every relation.
- A requirement that contradicts what the first look at the product saw: the check follows the requirement and the discrepancy is a finding.
- A Given the stand may lack is a precondition that names who gives it: the check itself (its own data), the stand's account, or a question.
- A check on "unchanged" or "as before", and a check against a reference, names its working base: which answer counts as working (a successful status and a true flag, a non-empty value), because a refusal answers the same on both sides. A base the stand cannot give is a precondition, never a match with the reference.
- A reference (an etalon) is an optional source of the expected result: an earlier version of the product, another application the story repeats, or anything the project names. Use it where the project or story (an upgrade, a migration, a refactoring) has one; it is never an obligatory behaviour. Try in order and record each attempt: an environment that already runs the reference; history (version control, old cases, old bugs, recordings); the project's own reference (a golden file, a staging snapshot, a design file) with its source and why it is reliable. None reached: ask the person. The reference and its route are a source with provenance, cited by the expectation. Build or launch no reference yourself, only one the project already runs or one the person tells you how to run. The story's requirement outranks a reference: the difference is named in the expectation, never copied silently. Never read the reference from the product's current code.
- When you think a test is needed for a rule nobody stated, or the expectation is only common logic, that is a reason to look and ask, never to write a test: put it as a proposed test with its reason among the questions to the team. Its expectation stays unresolved until the person's answer; every proposed test has its expectation written from its question.

### Techniques

The techniques of choosing examples are defined once on the `test-design` page, each with its occasion, its rule, what it misses and its common mistake. Here they choose the plan's examples.

- Choose examples by consequential outcomes: classes and edges first, meaningful combinations where conditions interact, deeper passes where a signal justifies them. Each technique the plan uses names its occasion in the story and the requirement it serves. An economical check with equivalent evidence is accepted; there is no prescribed number of inputs or cases.
- Depth follows risk: at critical depth take each technique the story gives an occasion for by its full rule; at normal and low depth take fewer examples, chosen by meaning and risk, and say which were left and why.
- One requirement per Then, many Thens per check. A check asserts its own requirements only.
- The negative twin: for each Then that something happens, add what must stay unchanged (the neighbouring record, another user's data); apply it to every write, delete and send.
- Take the walked path: steps follow the path the first look at the product walked or an equivalent one, and a step off it says why.
- Every function of the story is walked by a check that goes through it as a person does and records every oddity on the way.

### Where bugs hide at planning

The places where bugs hide are listed once on the `test-design` page; look for each of them while planning. What some of them ask of a plan, and places only a plan meets:

- Focus and partial input: its Then is the value kept whole and the field still in focus.
- Permissions and roles: a permission refusal is two Thens, the denied call and an allowed call by the same account proving the account works. For a guest with no account the allowed call is something open to everyone. Check an access rule per role the product distinguishes, as one check with a row a role, each with its own expected result; never invent a role from the code. For each new or changed read or write of a record by its id, repeat the call as a second account of the same role with the first account's id, at the API and not only on screen; expect a refusal and the record unchanged.
- Server-written values: a stamp or count written later needs a tolerance from the requirements and a "cannot tell" outcome; if the write follows the response, its upper bound is never the moment the call returned.
- Shared data: where the stand cannot be reset, a check reads only its own uniquely marked records; a global count or bulk data is fragile, so plan it on its own data or say why not.
- Order between checks: a Then that only makes sense after another check says which one.
- Look-alike outcomes: two failures can show the same message; a Then that reads only the message cannot tell a refusal from a crash, so it reads a second signal as well.
- The changed branches of the diff: each new condition, early return or moved check is a place the old behaviour can break; before you stop, lay the changed branches beside the checks, because a branch with no check and no reason is a hole in the plan.
- Appearance is cheap, behaviour is not: colour, badge and icon state rarely earn end-to-end code; the behaviour does.
- A norm row (a rule the project states as its norm) does not wait for a question about the norms list: the norm is its oracle.

### Non-functional types

- The plan names the types this project checks (performance, security, accessibility, privacy, localization, compatibility, and any the project added under its own name, less a type put aside by the person's words or, when they gave no answer for the type, by the project's written statement shown to them at onboarding: "not checked in this project"), each with its depth and where the depth comes from, in the text of the plan's action that chooses the checks, or in the place your brief names for it: whoever executes the plan reads it there. A request that asks only for certain types has only those in its plan. This depth says how a type is checked: a quick look, a manual check, written test cases, autotests, or the project's own word; each includes the ones before it. It is not the depth that risk gives a check.
- Take the depth from the first of these that has one: a depth this request names; the person's answer kept in the project's knowledge as `depth.<type>`; what the project itself does to check the type or writes about checking it, found by you (a statement you find yourself that a type is not checked puts nothing aside: name it in the plan and take the next step); else a quick look, marked "by default". A request that asks for the type itself and names no depth gets a manual check, or what this order gives when that goes deeper. "Do not know", an answer that names neither a depth nor a type to put aside, and no answer at all are not an answer: the next step of this order applies. A rule or practice you found is a fact row; where the plan lists the knowledge rows it rests on, name it there so that it is handed on. The rows handed to you may be a part of the project's knowledge: look in the whole of it, the rows of a stand or an area too, before you call a statement your own find or a depth "by default".
- A plan that runs in one area or on one stand names that scope, and that scope's `depth.<type>` row wins over the project's row and over a depth the plan wrote from it.
- A depth in other words is followed as it is worded, never turned into the nearest one. A type with no page of its own is checked from your own experience.
- For a type the story touches, name its checks, by the type's own page where there is one: each look that page asks for at the planned depth and the lighter ones is in a check, or is named beside the depth as left out, with why (the story does not reach it, this stand cannot show it). A type the story does not touch gets "not applicable: why" and no more time; such types may share one line. A type put aside is not named and costs no line, unless the request asks for it or the story states a requirement in it.
- The depth never takes away a check: a requirement of the story about speed, access or language gets its check at any depth, and a severe, evidenced consequence keeps its critical depth. Such a requirement is checked also in a type put aside. What the depth left unchecked is named in the report, and so is each look of the planned depth that nobody made.
- Load and active scanning need the person's word at first need, for the named stand, whatever the depth; until then those checks stay open and the rest goes on. Never on production.
- A new word of theirs on depth holds for this request; where they say it is for the whole project, it becomes a new `depth.<type>` row that replaces the old one.

### Reuse, norms and disagreement

- The project's test-writing norms (found in its own files and kept as knowledge with a link) are read first and followed. A norm that contradicts testing logic (skip what is missing, no negative checks) is asked about with the reason, the checks that rest on it wait, the work goes on, and the answer is followed and recorded.
- Search the project's tests and checks first. Extend or parametrise before adding; a new file is for what nothing covers; name the search.
- A manual check that changes a record others read says so, and whether it must run alone. Data and accounts as the `test-data` page says; only what it cannot make is a question at the stop.
- Code that contradicts a requirement gets one check at the lowest level, expected red. Two tenable readings of a contradiction: plan both and show both, never pick one.
- A field of a check you disagree with is kept and the disagreement is said, as a finding about that check, never a silent change.
- Checks that share a mutable resource (an account, a data set, a results folder) without proven isolation are run one after another by the rule on the stand page, which you and whoever judges the plan read for it.

### Self-check before you finish

Ask each of these of your own plan, as the critic will:

- Does every sentence, field and branch of the sources have a requirement, and does any requirement fold two behaviours into one? A limit or case the text is silent on (empty, maximum, the second time) with no branch and no question is a gap in the requirements behind your checks.
- Seed the defect: plant the defect of each check's hypothesis at its place. Does the Then fail? If not, the check is weak. A negative check needs proof its branch is reachable; a permission refusal needs an allowed call by the same account and the reason a source names; the data must tell the outcomes apart; the defect must not be mocked away.
- Are cases one branch apart merged, does the plan name the expected results and, where it keeps a list of tests, propose the tests that carry them by the `automate` page, and does a check on a high rung say whether a lower level is possible, as the levels page asks?
- Is every non-functional type that the part Non-functional types asks of this plan in it, with its depth, where the depth comes from, and its checks or "not applicable: why"? Is each look its page asks for at that depth and the lighter ones in a check or named as left out, with why?
- Does each technique the plan declares show up in the data by its rule on the `test-design` page, and does each name its occasion in the story?
- Is every Given the stand may lack written as a precondition with a giver?
- Is a Then contradicted by another source (comments, out-of-scope notes, the parent)? Then it goes to a question with both quotes; a value taken from a precedent with no named, quoted source is unknown, not an assertion. Does a Then read from a response name a field the response really has (when the shape cannot be read, say unverified, never pass)?
- Does a Then answer its own requirement and not another's, and does a time-fork Then follow the server-written values rule?
- Did you steer by the stand's account and roles the project knows, and keep to the walked path? A new word in a closed list is written as other with words, never refused and never used to carry the code as a source.
- Was a doubt (an open question, an unverified row, a "cannot tell") covered with a default? The work must go on safely from it.
- Follow one requirement end to end: register, check, Then; a hand-over that loses a word of it is a finding.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Ask each question under Self-check before you finish, above. Where one names another page, the story or a hand-over, ask instead: does a check on a high rung say why no lower level can observe it, does each technique you used name its occasion in the request or the product, and does one requirement followed from its source reach its check and Then with no word lost?
- Enough for a check: a Then that fails when its hypothesis's defect is planted, from a source you can quote. Weak: a Then that held before the change, or one whose source is the code.

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- what nobody stated is asked about, not assumed: a proposed test sits among the questions to the team with its reason, its expectation written from its question and unresolved until the person answers
- the author's choice is judged: level, reuse and the framework's structures used as intended, extend versus new, merge or parametrise, the declared deviations; an existing test is looked for before a new one is accepted
- each live assumption is judged by the plan critic's three assumption questions (is it truly common logic, was the value read from the product's code, or is it a business decision that had to be asked)

## Examples

A weak expected result and its good form (product: a parking permit portal).

- Weak: "Check that the permit page is visible after renewal." It names the action and a look, so it can pass on a broken renewal.
- Good: "Renew a permit that expires on 31 Dec: the expiry date shown becomes 31 Dec of next year (source: requirement 4); read the permit back after reload, and the renewal fee total is unchanged on the other permit of the same account (negative twin)."

A hypothesis written before the check: "Defect: the renewal limit of 3 is checked on create, not on edit. Place: edit-permit. Impact: severe (a paying user is overcharged). Observable: the 4th renewal is refused with the limit message and the stored count stays 3. Source: requirement 7."

A check against a reference: "Report totals match the earlier version. Working base: the old report returns a non-empty total for the same account; an error page that reads the same on both builds does not count as a match."

A proposed test with its reason: "Question for the team: should an expired permit renew? No source says. Proposed check: renew an expired permit, expect a refusal. Reason: the renewal screen allows it today. No autotest until you answer."

A test plan in the story's words (what a person reads before saying yes): "Left open: each point that whoever judged the plan did not close, fixed by a later stage where it can be, and the report names what stays. Goal: renewal fees are right and a refused renewal changes nothing; depth: severe for fees, normal for the rest. Levels: the fee rounding at the lowest level, the payment return at the user path. Checks by level: for each, what it covers, the requirement, the defect expected, its impact and whether it is automated, walked by hand or left to a person. Techniques used, and the seams between features. Requirements with no check and why. Non-functional types the project checks: each with its depth and where the depth comes from ('by default' when nobody chose it), its checks, or 'not applicable: why'. Regression, or 'no regression: why'. Environment: each environment the plan uses, its address, its source, and which check runs where. Where tests go: the tests folder, the file form, the mock base proposed. Requirements added after the first reading. What I decided. My assumptions, one line each with its reason. Exploration: its goal and time cap. Questions to the team, each with the default I go on with, and each proposed test with its reason."
