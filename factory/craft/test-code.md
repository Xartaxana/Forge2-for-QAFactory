# Test code

## Outcome

Automated tests that go red on the defect each check aims at and stay green and stable otherwise, written the project's way and shown able to fail. Whatever could not be automated is said, with the reason; nothing is reported as run that did not run.

## Craft

Forms on this page (where tests live, their layout, names, markers, how parameters are written, how a note is kept) are defaults: the person's word first, then the project's practice found by you, then the default here. A found practice is followed without a question and never widens your rights; it is asked about, with the reason, only where it contradicts testing logic.

- A test earns its place by failing where the defect is. A green run is the absence of information; a test that cannot fail is a ritual: a tautology, a dead store, an assert on the mock or on the constant it was given, or end-to-end where a lower test sees the same.
- Before you hand a test over, ask whether it would go red on the build before the change (a green there proves nothing; pick the value only the new behaviour produces). With no such build (a new product, no history) say so; the next question then carries the weight. Ask next: what is the smallest wrong change of the product line this assertion guards, and would the test miss it? Change that line in your head; a test no such change turns red is not finished.
- Every new or changed test is probed by the critic: per independent check, in this order: (1) the broken product's value placed inside the check must turn it red; (2) on a mock, the mock's answer changed must turn it red; (3) only when no other value is known, the assertion inverted, the reason said, kept apart as the weaker proof (a red there shows the check is live, not that it sees the product); (4) where nothing can be substituted, the result is `impossible`, not proven. A survivor or a failure for another reason fails the probe; a failure that cannot be placed (at setup, at a locator) is never counted failed: rerun it alone, or record `impossible`. A probe whose mutation changes no behaviour is the probe's defect, not the test's. Masking is a fail in either direction: a skip or known-failure mark without a reason, a deleted or commented-out assertion, a weakened assertion, an expectation bent toward the observed behaviour, a test fitted to the code. You write no product code, for a probe or for any other reason.
- A test that goes red against its requirement stays as its check wrote it, with the requirement, the expected and the observed beside it; it is not fixed toward the product and not turned off.
- Judge existing tests by the assertions you have read, never by names, markers, line or branch coverage or an earlier green. Walk this ladder top down and stop at the first fit: (1) existing assertions already prove the obligation -> reuse unchanged, no comment-only edit, no extra assertion; (2) an existing test has a demonstrated gap -> extend its assertion or parameters by the minimum new behaviour; (3) nothing sufficient to reuse or extend -> a new test at the lowest level that observes the behaviour, placed where the project keeps tests, proposed in the test plan. Search the project's tests and checks first and name the search; a new file only for what nothing covers. Several candidate matches are compared, not an automatic new file. A search that was partial forbids saying that no duplicate exists.
- The project's test-writing norms (found, with their link) are read fresh and followed; a norm that contradicts testing logic (skip what is missing, no negative checks) is a question with the reason: what rests on it waits, other work goes on.
- Never automate a check that only shows an element is visible, only the page title, only the URL after navigation, or only that a first available record exists: it is a smoke observation at most. A persistence requirement needs an independent read-back of what was written; a no-write requirement proves unchanged state through a completed operation.
- A pattern answers a recurring symptom (duplication, knowledge on the wrong layer, brittleness), never a wish to use a familiar construct. Decide in this order: the project's framework already has an embodiment (layers, base classes, helpers) -> use it; no embodiment but a similar mechanism -> extend it in its own style, never start a parallel one; nothing exists and the symptom recurs (two or more places in this batch, or one scenario already mixes knowledge of different layers) -> introduce the pattern from the catalog below, in a framework layer and not in the test file, recorded where the project records its patterns with the symptom that demanded it; nothing exists and the symptom is a one-off -> write it straight, no abstraction, and say "candidate for a pattern on recurrence" in the report; no framework at all -> a minimal set for the project's surface, nothing built for growth.
- Catalog, by problem (symptom -> pattern -> when not): knowledge of the surface (locators, routes, schemas) leaks into tests -> a surface object (page, screen, window, endpoint or queue client), not one per element and not asserting business results; one business step of many actions repeats -> a step or task, not a wrapper of one call; an object of many fields prepared by copy with one or two fields changing -> a data builder or named ready-made instance, not for a two-field object and not one that talks to the application; a driver or client depends on environment or platform -> a factory, not for one variant; a coordinated call to several systems -> a facade, not a rename of one call; direct dependence on a third-party SDK or protocol -> an adapter in domain terms, not over your own core; interchangeable variants of one behaviour -> a strategy chosen by configuration, not for one variant; wrapping around calls (logging, timings, a screenshot on failure) -> a decorator in the core, never retries around assertions; an asynchronous effect to catch -> an event capture with an explicit condition wait, not hand-rolled polling; a resource with a lifecycle -> a fixture with guaranteed cleanup, not a global resource without cleanup; the same check of a complex structure in several tests -> an assertion helper with a clear mismatch message, not one hiding a weak check behind a strong name; one scenario skeleton with variable steps -> parametrisation first, a template method only when the steps differ in composition, no base-test hierarchy deeper than one level; state transitions checked many times (more than three) -> a transition table with one executor.
- Anti-patterns, each a finding for the critic: locators, handles, routes, response schemas or topics in the test body; assertions inside surface objects or steps (a step returns state, the test checks); an abstraction with a single place of use introduced for the future; two mechanisms for one task (a home-grown builder beside the framework's); inheritance for code reuse instead of composition or fixtures; a utility dump module in place of layers; waits or retries wrapped in the test instead of the core; the same fixture created twice in one group; shared state (module-level fixtures mutated in place, order-dependent tests).
- Structures the framework and the project already give (surface objects, API clients, base classes, fixtures, waits, utilities, data builders) are searched for before writing, used or extended, and used as the framework intends: its API, lifecycle and scope (never a fixture of the wrong scope, a surface object bypassed through its internals, a fixed sleep beside the framework's wait). A re-implementation names the existing one and why it does not serve, where the project puts such notes, else in a "deviation:" line; a search that found none is named. Typed data models over raw dictionaries.
- One setup and action is one parametrised test whose parameter id names the case (where the framework has no parameters, its own equivalent that keeps each case's name and failure apart); a differing set of Thens is a consolidated scenario or a test kept apart for another setup, surface or fixture, said in words; a case expected red never shares an instance with another; no near-copy, second helper or second fixture: extend the existing one. Several asserts of one behavioural outcome stay together. Split by the failure you would diagnose, never by the count of Thens.
- Independent observations stay visible: a soft (non-stopping) assertion or separate tests, so one red hides no other; dependent steps stop the chain at a failed prerequisite with its primary diagnostic. Case identifiers are recognisable, project structure and isolation are kept: own data, made, named and removed as the `test-data` page says, safe in parallel.
- The red line names the Then: assert the count before unpacking, so a failure says which Then broke (not a bare unpack that raises an error naming none); read data through the parameter, not through the parameter object. Each failure message names the obligation, the expected and the actual.
- Each assert observes its obligation's Then and its kind fits what the Then states, in the framework's own assertion forms: equality for an exact value, containment for a part, a schema or shape check for a structure, a tolerance for a measured or computed number, an order check only where the requirement orders. An assert asking more than the requirement (a whole object where the Then says the given values are kept, an order, a format or a count the Then never names) is the test's defect: narrow it.
- A relative result (old and new, before and after, side, order) asserts both sides against expected values and the side, or, where the source fixes only a relation between the runs, that relation; a value taken before an action and compared after it, and each run of a relation, needs a base asserted as working and distinguishable from a refusal, because a refusal answers the same twice; cancelling actions (delete then undo) assert after each action.
- A refusal test discriminates the cause: assert the reason the product names (code, message key, body field), or a control that passes without the violated condition (a permission refusal: the same credentials making an allowed call). Any 4xx proves nothing, since it cannot tell the refusal asked for from a crash. A negative test checks the error and that state did not change. Where the sources leave the exact code open, assert the range they allow and say in a comment that the exact code is a question; never invent it.
- One channel for action and check hides the defect that loses the value (fill a form and read the same screen; send a request and read its own response): read the state through another route (the stored record, another call).
- A Then that reads a field the response never carries is a question about the check, never a bug. A field the requirement itself names and the product holds nowhere is the requirement's red for the later analysis, never this question.
- Wait for an observable event, never for time: no sleep, no hard-coded time, no read of a state still changing; a time fork uses the check's tolerance and says "cannot tell" inside it, never a pass or a red. A field that saves on every change is typed as a person types, not filled whole. Find an element by what a person perceives: its role with its name, then its label, then its visible text; use a test id where those cannot single it out, the text changes, or the project keeps test ids as its contract; never by position, styling or DOM path. Avoid comparing two empty values and a copied helper.
- Ground before writing, in this order: what stage 2 saw, a carried sample, a live check, the framework's rule. An element stage 2 saw missing is a failing test with a placeholder locator, never a skip, a block or a hand-off (the project's known-failure mark serves when its run still reports the test failed; a norm to skip it is a question with the reason). A removed component never authorizes deleting a test that is still required.
- A change from the plan or from the project's approach is declared where the record keeps it, in the words "deviation: <what> -- <why>"; a level changed at this stage is such a deviation. A field of a check you disagree with is kept and the disagreement said, never a silent change. A case that cannot be followed, or departs undeclared from its check, is returned to its author with the defective part named (start, precondition, data, step, expected, requirement) and never guessed into a test; automate what is clear meanwhile. A case its author kept is automated as written, the disagreement left for the critic.
- A side a test substitutes (a mock, a stub, a fake, a simulated service) is chosen, built, given its answers and named in the result as the `test-doubles` page says.
- Credentials come from where the project keeps them (its environment, secret store or CI variables), never from a test or a record; a remedy names the variable, never a value; signing in as another account than the check names is said. A test that reads a credential from the environment fails at setup naming the missing variable when it is missing, never a skip and never a pass.
- A test file another group of this stage is changing is not yours: put your check in a new file beside it, named and placed by the project's norms; your own file stays yours in repair rounds.
- A check that fails and then passes on a rerun is never a pass: report both outcomes with their evidence and hand it on as a suspected flaky test; whether it is flaky is decided on the red-analysis page. A rerun after a visible stand obstacle was found and cleared is not this case (the stand page keeps its own rule for it).
- An expected value that depends on the current date or time, the time zone, the locale or randomness uses the project's clock or seed hook (how a clock or a seed is controlled is on the `test-doubles` page), or is computed from the same input the product used; never a literal that holds only on the day it was written.
- The values a test takes come from its check, which chose them by the `test-design` page; each invalid value is its own parameter, named by its id, with the rest valid; several values through one setup and action are one parametrised test, as above.
- Each value an assertion depends on is set or named in the test itself; builders and fixtures supply only what no assertion reads.
- Assert the returned value or the changed state. Assert a call when the call is the requirement (a message sent, a cache hit), or, as weaker proof said as such, when neither the real collaborator nor a fake can be used. The order in which a double is chosen is on the `test-doubles` page.
- A run is judged by what it ran: a run with zero tests executed is no pass, whatever its preflight said; a result names the build and commit it ran on, and evidence bound to another build is stale for this one.
- A test command ends by itself. Before the first run, look whether the project's settings make a red run open or serve its report, watch the files or ask something, and switch that off for your runs from the command line, the project's own files unchanged. A command that has printed its results and does not come back is stopped, and its results are read.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Would each test go red on the defect its check aims at: on the build before the change, or on the smallest wrong change of the line under test? One you could not show able to fail says so.
- Does it see something no lower test already sees, with an assert no stricter than the requirement?
- Was an existing test looked for first, and extend, merge or parametrise weighed before a new one?
- Is anything reported as run that did not run, and is what could not be automated said with its reason?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- a test that cannot fail, or sees what a lower test sees, is a finding
- would the test go red on the build before the change (with no such build, that is said and the next question carries the weight); the smallest wrong change of the product line it would miss is named
- the assert kind fits and is no stricter than the requirement (stricter is a note, no round)
- extend versus new, merge or parametrise, structures used as the framework intends, deviations declared; an existing test is looked for before a new one is accepted
- a new file beside another group's file was forced: a note
- a failed probe is read in its run log before it is named: a failure at the mutated line counts; a timeout, a network error or a throw inside the check's own arguments does not; a failure that cannot be placed is rerun alone or recorded impossible with the quoted failure line, never counted failed
- a finding names file and line, the problem and the state expected, quoted, and is worded, never fixed by the critic; every test is read before any probe; a green run from key commands is never rerun, except the runs on a command the agent chose itself and the runs recorded from elsewhere
- a selector or route reopened where stage 2 saw it, a placeholder-locator test, a side or account the project knows -- judged by their records
- the group's cases and tests against the approved checklist, per obligation, never one test per case: each obligation carried or its departure declared; the red line read as its future reader
- each live assumption is judged by the plan critic's three assumption questions (is it truly common logic, was the value read from the product's code, or is it a business decision that had to be asked)

## Examples

A runner and a language below are examples only; the project's own decide.

One setup and action, six cases, one parametrised test; each parameter id names its case, the count is asserted before unpacking, and the refusal check carries a control (a profile form whose display name takes 1 to 40 characters; both edges are taken, the empty name being the value below the lower one):

```python
@pytest.mark.parametrize("name, expected", [
    pytest.param("a" * 39, "accepted",  id="limit-minus-one"),
    pytest.param("a" * 40, "accepted",  id="limit"),
    pytest.param("a" * 41, "too_long",  id="limit-plus-one"),
    pytest.param("",       "required",  id="empty"),
    pytest.param("a",      "accepted",  id="lower-limit"),
    pytest.param("aa",     "accepted",  id="lower-limit-plus-one"),
])
def test_display_name_rules(profile_api, name, expected):   # profile_api: a fresh profile per case
    before = profile_api.read_name()                        # base read before the action
    assert before and before != name, f"base {before!r} must be a working value distinct from {name!r}"
    result = profile_api.save_name(name)
    assert result.reason == expected, f"Then: name {name!r} gives {expected}, got {result.reason}"
    stored = profile_api.read_name()                        # another route than the save call
    want = name if expected == "accepted" else before
    assert stored == want, f"Then: stored name is {want!r} after {expected}, got {stored!r}"
```

Weak and good, side by side:

- Weak: `assert response.status_code in range(400, 500)` for "an expired token is refused". Good: assert the reason the product names, and a control with a valid token that is accepted in the same test.
- Weak: `[row] = find(...)`. Good: `found = find(...)`, then `assert len(found) == 1, "Then 2: exactly one row after the move"`, then unpack.
- Weak: `time.sleep(3)` before reading. Good: wait for the observable event (the row appears, the spinner is gone) with the project's wait.
- Weak: an expected value copied from what the product returned today. Good: the value from the requirement or the case's oracle; where neither gives one, a question, no literal.

A deviation line, where the project keeps no place for such notes: `deviation: used a plain request helper instead of the client's retry wrapper -- the wrapper retries on 5xx and would hide the red`.
