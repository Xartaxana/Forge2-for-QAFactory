# API and contract: check what an interface answers, and that a change keeps faith with those who use it

## Outcome

Each changed operation of an interface that programs call (an HTTP endpoint, a GraphQL field, a remote procedure, a message) is checked at that interface against what its requirement and published description promise: result code, shape, error answer, who may call it and what a repeated call does, including calls no screen would make. Each change to an interface others consume is named compatible or breaking, with the consumers it reaches, and is checked against the project's contracts or description where the project keeps them. What could not be checked (no description, no second account, consumers unknown) is said with the reason. Forms and tools named here are defaults and examples under the index's common rule.

## Craft

### What this page covers and where its neighbours begin

- This page says what to check at an interface and how to judge a change to it. The level a check sits at is the `levels` page's rule, whether it earns test code is the `automate` page's, how its values are chosen is the `test-design` page's, and how its assertions are written is the `test-code` page's. Reason: each rule lives in one place, so a change to it is made once.
- Read the project's own practice first, fresh at each use: its interface description (an OpenAPI or AsyncAPI file, a protobuf or GraphQL schema, a written page), error model, versioning and deprecation policy, contract tests and their tools. Follow it; a practice that contradicts testing logic (no negative calls, a breaking change shipped with no notice) is asked about with the reason. Tools named here are examples, never conditions: without them every check is still done, by the project's means or by hand with a client that sends a request and reads the answer. Reason: the consumers depend on the project's rules, whatever its tooling.
- The expected answer comes from the requirement and the published description, never from what the interface answers today. Where the two disagree, ask, quoting both; where the running service disagrees with its description, that is a finding, since every consumer built from the description will fail; where nothing is published, the requirement and the interface's owners are the source, and you say the description is missing. Reason: an expected answer copied from the running service can only agree with it.
- A change to the project's contracts, description or published verification results reaches the project only after the person approves it, by their word in the request or in an answer; the tests you write go where the `automate` page says. Reason: other teams build on those files.

### One operation: what to check

For each changed operation take each item that fits it, and say why one that does not fit is left: a silent gap reads as checked.

- Result code: the documented one and the most specific one (created, not a bare success; not found, not a server error). A success code carrying an error, or a server error for a bad request, is a defect. Reason: clients branch on the code, not on the text.
- Shape: the body against the published schema, the content type and the documented headers; each required field present, each type as described, no undocumented field a client could come to rely on. Reason: drift between the description and the code breaks clients silently.
- Error answer: one machine-readable shape the project documents (for example a problem-details body with a type, a title, the status and a detail), its status equal to the real code, a detail that tells the caller what to fix, and no stack trace, query, file path or internal name. Reason: callers parse errors, and leaked internals help an attacker.
- Who may call: with no credentials or bad ones, the "not authenticated" answer (in HTTP 401, with the header that says how to authenticate); with valid credentials that lack the right, the "forbidden" answer (403), or "not found" where the project hides that the thing exists. Design each refusal as the `check-selection` page says and assert it with its control as the `test-code` page says. Reason: a role check only the screen enforces is no check.
- Another user's object: with two accounts, the second reads, changes and deletes the first one's object by its id, reads a field only another role may see, and calls an operation meant for an administrator; each is refused and the object reads back unchanged. Without a second account, ask for one or say this was not checked. Reason: interfaces hand out object ids, and serving any id to any caller is the most common interface defect.
- A repeated call: a call repeated after a timeout must not do its work twice where the operation promises otherwise. Reads, PUT and DELETE are idempotent by the HTTP rule; a create is safe to repeat only through the project's mechanism, often an idempotency key: the same key and body give the first result and create nothing; the same key with another body is refused; a key past its expiry acts as new. Count what was created through another read. Reason: clients retry on timeout, and a second order or payment is the damage.
- A list: walk every page to the end marker and count that nothing is missing or repeated; add or remove an item between pages and check what the paging promises (offset paging skips or repeats, cursor paging keeps its place); send the largest page size allowed and one above it; use a cursor only as given. Each filter alone and combined, a filter that matches nothing, each sort. Reason: paging bugs lose or double data without an error.
- Limits: past the documented rate, and not before, the answer is "too many requests" (429 in HTTP) with when to retry; a page, body or upload over its limit is refused in words, not a crash or a timeout. Load itself is performance testing, not this page's work. Reason: an unbounded request costs money and takes the service from other users.
- Across calls: what a create made reads back at once through the read operation and the list; what a delete removed is gone from both; what an update changed reads back changed, read as the `test-code` page says. Reason: each call can pass alone while the life of the object is broken.

### Input the screens never send

- Call the interface directly with what the screens forbid or cannot produce: a value past the page's limit, a field the form hides, another type, a required field or header missing, an unsupported method or content type, a body that does not parse. Each is refused in words with the documented error, never accepted, stored or answered with a server error. The values come from the `test-design` page, one invalid value per attempt. Reason: anyone can call the interface without the screens, so the server's checks are the real ones.
- Valid input in every documented form is accepted: an optional field absent, values at the documented edges, extra fields where the description allows them. Reason: a validator stricter than its description turns real clients away.
- Input generated from the description (where the project has such a tool) finds shape violations cheaply but knows only what the description states, never the business rules: those negatives are designed by hand. Reason: a generated run that passes says nothing about rules it was never told.

### A change others consume: compatible or breaking

- Before a change ships, name who consumes the interface (other services, released app versions still in use, partners, the product's own screens) and name each change compatible or breaking. Finding the places a change reaches is the `impact-analysis` page's work; here each consumer gets how it may break. Reason: the consumer nobody named is the one that breaks.
- Breaking, unless the project's policy says otherwise: removing or renaming a field, operation, parameter or enum value; adding a required request field or parameter; changing a type or a format, even to one the wire still accepts; changing a default, a unit or a limit; tightening validation; changing a code or status a client branches on; in a numbered binary schema (protobuf and the like), reusing or changing a field's number or type. Also a change of meaning with the same shape (an amount now in cents): no tool sees it, so name it from the code change and the requirement. Reason: each breaks a client that did nothing wrong.
- Usually compatible: an added optional field, operation or parameter. A new value of a returned enum breaks a client that rejects unknown values: check how the consumers treat it, or name it breaking. A consumer the project owns ignores unknown fields and handles an unknown enum value; check that where the change adds them. Reason: "only added" is safe only for a tolerant reader.
- How the project versions its interface (path, header, media type, dated version, none) and retires old forms is its own choice, followed as found. A breaking change follows the project's road (a new version, a deprecation notice, the old form kept for its stated time); one with neither a new version nor a notice is a finding. Reason: consumers plan around the notice.

### Finding breaking changes

- Where the project keeps a machine-readable description, compare the description before the change with the one after it, against the main branch, by the project's tool or by reading both (for example an OpenAPI diff, a protobuf breaking-change check, a GraphQL schema inspector). Each break shown is a finding or a planned break with its version and notice. Reason: a review misses a removed field; a diff does not.
- A diff sees only the description: a description that drifted from the code, or a change of meaning, passes it. Pair it with the shape checks above against the running service. Reason: the diff is only as true as the description.
- Where no description exists, the build before the change is the record of what consumers were given: compare the two builds' answers to the same requests as the `test-design` page says for an older version used as the oracle. For consumers, each difference is a change some consumer may feel, never taken as expected; sameness proves the change compatible, not correct. Say that this is weaker than a description. Reason: without a description, the old answers are all a consumer was promised.

### Contracts between services

- A published description says what a provider offers; a consumer contract says what one consumer uses. Where the project keeps consumer contracts (consumer-driven contract tests, Pact being one example), a change to a provider is verified against every consumer's contract before it ships, and a deploy waits for that where the project gates on it. Reason: the provider learns which obligations are real and which consumer a change breaks.
- A consumer contract tests the consumer's own client of the interface, not its screens. It states only what the consumer reads and what would change its behaviour if it changed, matches values by type, and uses an exact value only where the value changes what the consumer does; each interaction names the provider state it needs. The provider's business rules stay out: they are the provider's own functional checks. Reason: a contract that asserts more than the consumer uses breaks on harmless changes.
- A provider is verified against the contracts while it runs locally; what it calls downstream is replaced only after the request is parsed and validated, or a malformed request passes unseen. A new consumer expectation the provider does not meet yet is marked pending by the project's practice, not a red build; a failure on an existing one is red. Reason: the check must block a real break and nothing else.
- Contracts fit services inside one organisation whose teams both change them; not a public interface with unknown consumers (there the description and the compatibility rules above carry the weight), a pass-through gateway, load, or the provider's own behaviour. Keeping a team's fakes of another service in line with the real one is on the `test-doubles` page. Reason: a contract proves the message format between two known parties, nothing more.

### Where each style carries the answer (examples, never a list)

The checks above hold for every style; what differs is where the answer sits. Reason: a check that reads where the style does not put its errors passes on a failure.

- GraphQL: an error often comes with a success status: the response holds data, errors or both, and a failed field is null while the others still resolve. Assert on the errors and the nulls, not on the status alone. Check the documented depth, size or cost limit with one query past it, and access on each field and on every path that reaches an object (a lookup by id, a nested edge), not only the top query.
- A remote procedure call (gRPC and the like): the result is the status the application returns (invalid argument, not found, failed precondition, permission denied, unauthenticated); check each documented one as a result code above. A deadline shorter than the work ends in the deadline status on the caller; which statuses a client retries is the project's policy: check that policy, never a guessed one.
- Messages and events: the message's schema and headers are checked like a body; a consumer given the same message twice, or two messages out of order, keeps the promise it makes (handled once, the latest wins); a malformed message goes where the project parks such messages, never lost without a trace.

### Where security testing begins

- This page holds the access checks a functional check needs: who may call, another user's object, a field another role may see, refusals in words, no internals in an error, the documented limits. Attacks in depth (injection, tampered tokens, batching or aliases used to slip past a rate limit, a schema browser or debug endpoint left open in production) are security testing, not covered here. Reason: a functional check proves the rule is enforced; an attack proves there is no way around it.

## How checked

Ask these of your own result before you pass it on, whatever asked for the work; they need nothing beyond this page:

- For each changed operation, did you take each item of the list (result code, shape, error answer, who may call, another user's object, a repeated call, a list, limits, across calls) or say why not?
- Does each expected answer come from the requirement or the published description, never from what the interface answers today?
- Is each change to an interface others use named compatible or breaking, with the consumers it reaches?
- Weak: an access rule checked with one account where roles or owners are named; a status-only check where an error can ride in a success answer.

A question you cannot answer from your work is said, with why and what would answer it; it never counts as checked.

Where your work has a critic, it also reads your work against these:

- an empty list (no findings, no questions, nothing_beyond) is a claim: take the riskiest requirement and look for the author's attempt to break it in the tried list or the rows; none found is a finding
- name what you did not look at and why, in the critic's note (the note alone sends nothing back); name the one fact that, if false, voids the author's approach, and look for it; read what the author doubted (an open question, an unverified row, a cannot-tell) and check the work goes on safely
- answer each How checked criterion, weighed or rejected, in the critic's note
- on check-selection, each self-check line is a criterion for whoever judges the plan; on test-code and on the case author's page, each self-check line is a criterion for the critic
- a file that will not open is never guessed and never approved
- quote, do not paraphrase: a return that cannot quote the line has not located the defect
- each changed operation's checks take each item of the page's list that fits it (result code, shape, error answer, who may call, another user's object, a repeated call, a list, limits, across calls) or say why it is left; an access rule checked with one account where the requirement names roles or owners is a finding
- an expected answer comes from the requirement or the published description, never from what the interface answers today; a disagreement between the description, the requirement and the running service is a question or a finding that quotes both
- each change to an interface others consume is named compatible or breaking with its consumers; a breaking change with neither a new version nor a notice, or with no check against the consumers' contracts where the project keeps them, is a finding
- a check that asserts only the status where the style can carry an error inside a success answer (a GraphQL response) is a finding

## Examples

A made-up parking permit portal with a public interface and a mobile app. The examples are a start, never a list.

- A repeated create. Weak: "POST /permits twice: both answer created." Good: "POST /permits with an idempotency key, then the same request with the same key: the same permit id both times, and GET /permits shows one new permit. The same key with another zone: refused with the documented error. With no key, the documentation says what a repeat does; that is checked."
- Another user's object. Weak: "GET /permits/{id} as its owner: 200." Good: "Accounts A and B. B asks for A's permit by its id: the portal hides others' permits, so not found, and nothing of A's permit in the body; B's change and delete of it are refused, and A reads it back unchanged; B reads its own permit with the same token: allowed."
- A change named. Weak: "The answer's `expires` was renamed `expiresAt`; the new field is checked, all green." Good: "Breaking: the two released app versions read `expires`. The description diff against the main branch shows the removal. Asked: keep both fields for the stated time with `expires` marked deprecated, as the project's policy says, or ship a new version?"
- A list. "45 permits, page size 20: three pages, 45 distinct ids, the end marker on the last; a permit added between pages appears once or not at all, never twice; page size 101 where 100 is the maximum: refused or capped, as documented."
- GraphQL. Weak: "status 200 asserted." Good: "`errors` is empty and `permit.fee` is not null; with a token lacking the fee right, `fee` is null with an error naming it, and the other fields still resolve."
