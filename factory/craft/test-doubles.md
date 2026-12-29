# Test doubles: the real side first, a sourced double where it cannot serve, the substituted side named

## Outcome

Each check runs against the real side wherever the real side can serve it. A double stands in only for a side outside the product that is slow, costly, unreachable, unsafe to touch or unable to show the state the check needs, and it is the simplest kind that serves. It lives in the project's mock base, gives only answers a named source supports, refuses what it does not know and is kept in step with the real side. Every result says which sides were real, substituted or absent, and a result seen only on a double never stands for the real side. How the work is judged: a double with no reason, an answer with no source, a double that cannot make its check fail, or a substituted side reported as real is a defect of the work. Forms named here (the kinds, the order of choice, where doubles live, how answers are recorded) are defaults under the index's common rule; any tool named here is an example, never a condition.

## Craft

### Choose: the real side first

- Use, in this order, the first that serves the check: the real dependency, when it is fast, deterministic and safe to use; the real thing started fresh for the run (the same database or broker in a throwaway container, a local copy of the service); a fake; a stub; a mock or a spy last. Why: a failure of the real side is the signal the check exists for, each step down tests less of what ships, and a check that reads state survives a change of the code where a check of calls breaks.
- A lookalike is not the real thing: an in-memory database standing in for the product's own lacks its features, so a query passes on it and fails in production. Use one only where the check touches nothing that differs, and say so.
- Kinds, each for one need: a dummy fills a parameter nobody reads; a stub returns set answers to drive the product into a state (an error, an empty list, a slow reply); a spy is a stub that also records the calls it got; a mock fails the check when the expected calls do not come; a fake is a working shortcut of the real thing (an in-memory store, a local service). A stub or a fake drives state; a spy or a mock observes an output no state shows. Name the kind you used: calling every double a mock hides which need it served.
- A mock or a spy is used only where the call itself is what the check must see; when a call is asserted is on the `test-code` page. A mock expects only calls that change something (save, send, pay), never reads, unless the read itself is the requirement (a cache hit: no read reaches the store). Why: expected reads fix the code's inside, so the check breaks on a harmless change and still passes when the product is wrong.
- Only what is outside the product is substituted (with the one exception below), never the product itself and never the part the check verifies: a mock of the unit under test proves only the mock. Why: what is substituted is not tested.
- Keep at least one check without the double for each substituted side the work leans on, run where the real side is reachable; where no stand reaches it, that side is said unchecked and handed on, as the `automate` page says for a check this stand cannot run. Why: a suite that always substitutes a side tests a system other than the one that ships.
- Substitute at a boundary the project owns: the wire between the product and the service, or, in a check of the code above it, the project's own client or adapter for the third party, the one part of the product a double may stand for; that adapter is itself checked against the real side or the simulated service. Never mock the types of a library you do not own: such a mock repeats your guess about the library and stays green when the library changes. Where the product has no client of its own, the wire serves, with no change of the product; a seam the product lacks is a question to the team, never a product edit by you. The exception is a failure the real library cannot be made to show on demand, such as a timeout, said as such.
- A check that depends on a third party answering differently each time is automated against a double for the product's own side only; the third party's own behaviour stays a check walked by hand, or handed to a person with the reason. Why: a double makes the check deterministic, not the third party.

### The project's mock system

- Use the project's own mock base when it keeps one (a mocks folder, a stub-server configuration, recorded fixtures, a shared fake), found by looking, recorded and proposed with the place tests go, or, with no plan in the work, named in the one question or in the report. Reading and running a found base needs no word; a write into it outside every tests root waits for the approval of its root. A double outside a base is never written. A double, a recording or a base you add or change reaches the project's repository only after the person approves: at the delivery stop on a flow, by their word on a free request. This holds for a double of a side outside the product; a dummy, stub or spy one test builds for its own collaborator lives in that test, the project's way, and its answers are the test's input. Why: one base serves every check alike; a private second one drifts from it unseen.
- When the work needs a double and the project has none, say so and ask once, proposing one base by the project's own test stack; a yes creates it in the tests root. A project without a tool this page names gets the same practice by the means it has. Why: a base outlives the work, so its form is the team's to agree.
- A new base is one place that answers the same way for the tests, for local work and for a manual pass: a stand-in over the wire (a stub server, a recording proxy) or a request interceptor inside the product's process, chosen by the project's stack. Why: one set of answers reused everywhere is one thing to keep honest; a copy per suite is many.
- Build the double at the lowest level that serves (one fake of the store, not a fake of every class that talks to it), and only as faithful as the checks that use it need. Where the real side keeps state (the same read answers otherwise after a write), the double keeps it as named scenarios with their moves, never a fixed answer the next step contradicts. Why: each extra double is one more thing to keep in step, and fidelity no check reads is code nobody checks.
- Match a request by what the real side tells apart (the method, the path, the fields that change the answer) and no more. Why: a match so loose that a wrong request gets the right answer hides the defect the check aims at.
- A request the double does not know never gets success: it fails at once with a message naming the request. Why: a double that answers anything turns a wrong call into a green check.
- The base has one check of its own, run before the tests that use it: it starts, gives a known request its recorded answer and refuses an unknown one. A double that does not start is a stand block for the checks that use it, never their failure. Why: a broken double turns its checks red or green for a reason that is not the product's.

### Where each answer comes from

- Every answer a double gives has a named source: the other side's contract or documentation, a recorded real answer, or the person's word; any other source is written out in words. Nothing that stands on invention, common logic or the product's own code. A side with no source is not written; ask, and leave that side unchecked until the answer. Why: a double answers as its writer believes the real side answers; only a source makes that belief evidence.
- A recorded answer (traffic to the real side saved through a recording proxy, or taken from the provider's sandbox) is realistic, but it goes stale, replays only the order it saw and can carry secrets or personal data: mask those as the `test-data` page says before the recording is stored, and keep its date. A written answer covers what the real side will not give on demand (an error, an edge, a slow reply) and names its source like any other answer. Re-record when the real side changes its version or a check against it disagrees with the recording.

### Keeping a double honest

- A fake has its own checks, written against the interface it shares with the real side and run against both: the same input gives the same result and the same error on each. A fake fails at once on a path it does not support. A fake its owners keep is preferred; build your own fake of another team's service only when you can keep it in step, and say when you cannot. Why: an unchecked fake is a second product nobody tests.
- When the change alters what the product sends to a substituted side or reads from it, the double's answers are brought to the new form from a source before a check on it counts. Why: a double still answering the old form passes a product that the real side would refuse.
- Drift between a double and the real side is caught by checks against the real side on the real side's own rhythm of change, outside the usual run; a failure there opens a task to bring the double back in line, never a red product check. Contract checks against a provider are on the `api-and-contract` page. Why: a double that slowly stops resembling the real side keeps every check green while production breaks.

### Failures on demand

- A double is how the product meets a failure the real side will not give on demand: an error answer, a delay and a timeout, an empty or cut answer, garbage after a success status, a reset connection, the dependency down. For messages: the same message delivered twice, messages out of order (shipped before paid), a crash between the write and its acknowledgement. Assert the product's outcome (what the person sees, what is stored, what is retried, one outcome for a duplicate), never only that a handler ran. Why: a payment provider cannot be made to time out for an hour on request, and a call count says nothing about what the person got.
- Each failure is set up before the action and has its source like any answer (the provider's documented error, a timeout the contract allows). Why: a failure the real side cannot return asks nothing of the product.

### Time and randomness

- Control time through the project's own clock hook or a clock passed into the code, never by changing the machine's time. Choose the clock on purpose: a fixed clock hangs code that waits for time to move; a clock that moves only when the check moves it is exact; an offset clock keeps ticking. Restore a replaced clock after the check; compare dates in UTC or in a time zone the check sets; measure a duration with a clock that never goes back; never mix a real sleep with a controlled clock. The expected value itself is chosen as the `test-code` page says. Why: each of these is a check that passes on one day, in one zone or on one machine only.
- Set the seed of the product's randomness through the project's seed hook and print and replay it as the `test-data` page says for generated data; a seed fixed forever can hide what varied ones would find, so say which you chose. Why: a failure that cannot be replayed cannot be narrowed down.

### Over-substitution

- Signs that a check proves only its doubles: the unit under test is a double; a call nobody needs is asserted; a whole contract is stubbed and never checked against the real side; changing the double's answer leaves the check green. Each makes the check one that cannot fail, as the `test-code` page describes; remove the double or narrow it until the check can go red on its defect.
- A check that failed on the real side is never pointed at a double to turn green; that is masking, said as such. Why: the red was the information the check exists for.

### A double in a manual pass

- A walk by hand uses the same base as the tests: a debugging proxy or the stub server swaps one answer to show an error, a slow answer or a state the stand cannot reach. The pass says which side was swapped and with which answer; the walk itself is on the `manual-pass` page. Why: a person decides on what was real.

### Saying what was substituted

- Say for each check which side is real, substituted or absent, and for each Then which side it speaks about: on a mocked backend, the interface, not the backend. A result that came only from a substituted side never stands for the real side: where the work keeps its results (on a flow, the story record), it says "checked only on a mock" and what the real side still needs. Why: a person decides on the result, and a green seen only on a double is a claim about the double.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- Does each double give the reason the real side could not serve, and is it the simplest kind that serves?
- Does each answer it gives name its source, and does it refuse a request it does not know?
- Change one answer of the double: does its check go red? If not, the double hides the defect.
- Does each result say which sides were real, substituted or absent?

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (it opens no round); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for the plan critic; on test-code and on the case author's page, each self-check line is a criterion for the tests critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each substituted side gives the reason the real side could not serve and the kind of double; a side the work leans on keeps a check without the double or is said unchecked
- a double that answers an unknown request with success, stands in for the product or the unit under test, mocks a library's own types, or whose changed answer leaves its check green is a finding
- every answer a double gives names its source; a recording carries its date and no secret or personal data
- each result says which side was real, substituted or absent; a result seen only on a double and reported as the real side's is a finding

## Examples

A parking permit portal that takes payment through an outside provider. The tools named are examples; the project's own decide.

- Choosing. The renewal fee rounding needs no double: the fee code runs as it is. The permit list after a declined payment needs one: the provider is outside the product and its sandbox cannot decline on demand, so a stub server in the project's mocks folder gives the "declined" answer. One check per release goes through the provider's sandbox without the double.
- A double with sources: "Payment provider stub: the 'declined' answer is recorded from the provider's sandbox on 3 December, card numbers masked; the 'timeout' answer comes from its documentation; an unknown request gets an error naming it, never success."
- Weak: the provider's SDK charge call mocked to return success. Good: the provider simulated over the wire with its recorded answers; the portal's own payment client stays real.
- Weak: "assert charge() was called once" for "a paid permit appears in the list". Good: read the permit list after the payment returns, through another route than the payment call.
- A stateful answer: "GET /payments/42 answers pending until the scenario moves to paid; after that move it answers paid."
- A failure: the provider's "paid" notice delivered twice gives one permit and one receipt, read back from the stored permits.
- A clock: the nightly expiry job, with a clock the check moves past midnight in the permit's time zone, restored after the check.
- Drift: the sandbox check, run when the provider announces a new version, finds a new field in declines; a task to re-record opens, and no product check goes red.
- A result line: "Declined payment leaves no permit: passed, checked only on a mock (provider simulated from the sandbox recording of 3 December); the real decline is in the release check by a person."
