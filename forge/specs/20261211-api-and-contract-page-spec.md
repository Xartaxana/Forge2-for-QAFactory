# Spec: the API and contract craft page (t-10147PKP, designer draft r0)

Brief: the dispatch of t-10147PKP; intent forge/specs/20261211-stage-task-and-pages-plan.md (owner's "now" list W-518PKP, kind word, scope factory; index rows 15, 23, 24). Recon (world practice): forge/specs/recon/20261211-t-10142PKP-api-and-contract-practice.md. Model of form: forge/specs/20261211-test-design-page-spec.md. Text in A-D is English ASCII, LF. Every OLD quote below hit once in its file before this draft (trail).

designer: this file (draft for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (designer draft of a craft-page spec, no card carry).

## 1. Scope, nodes, invariants, variety

Goal: one page tells the agent what to check at an interface programs call (any style) and how to judge a change others consume; it links every rule another page holds and restates none; the contract bullet of `levels` moves here, `levels` keeps a pointer.

Nodes (disjoint owns; one PR):
- N1 page, row, levels, cost. owns: /home/user/Forge2-for-QAFactory/factory/craft/api-and-contract.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml, /home/user/Forge2-for-QAFactory/factory/craft/levels.md, /home/user/Forge2-for-QAFactory/forge/mechanisms.json (the craft-pages row's `cost` only, re-measured; it says "15 pages" now). Text: A, B, C.
- N2 map line (F6 (a)). owns: /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (one line, C2-1 statement map). Text: D.
- N3 witness. owns: scratchpad/<task>-1/ only; `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261211-api-and-contract-page-spec.md`, unchanged, over E.
- ORDER across specs: craft-pages.yaml and mechanisms.json are also owned by t-10139PKP N1 and the sibling page specs (t-10146PKP, t-10148PKP, test-doubles); part2b by t-10139PKP N2. One writer per file at a time (the Lead sequences); the later one rebases, keeps the others' rows, re-measures the cost (F2).

DoD (each node): each OLD hits once with `grep -cF` before, 0 after; witness PASS; craft-pages.yaml loads with `json.load`, ids unique, rows before + 1 (N1); `wc -c` of the three factory files before/after in the report; `python -B forge/tools/universality.py` green (no name of forge/universality-names.json on the page); `git diff --stat` only the node's owns.

test: (strongest first) witness over E, all touched files (N3) | expected from: this spec E, the brief's DoD, the recon's section 8 (what our pages already hold); `python -B forge/tools/universality.py` | C1-2. A live role run on an API story is outside this spec (plan phase 3 walk, C4-7).

Invariants (frame section 1 and factory/RULES.md lines touched) -> check:
- One home per rule (forge/BOOT.md provision 2) -> the page links `levels`, `automate`, `test-design`, `test-code`, `regression` and restates none of their rules (E global counts: `same credentials` stays 1 on test-code; `consumer pacts` 0 everywhere; the levels contract line gone, its pointer present).
- Each page says how the work is judged (BOOT 2) -> How checked placeholder (generated later, C2-1) and the row's four critic criteria (C).
- Every form is a default; a practice found is followed; tools are examples (RULES Universality; AR-1, AR-2, P31) -> page Craft bullets 2-3, E `tools named here are examples, never conditions`; universality.py green.
- Expectation never from code (P20; RULES Continuity, requirements as the unit) -> E `never from what the interface answers today`.
- No id or forge reference in a page or criterion (W-496PKP, C2-1) -> E `absent_re`.
- One road for every API style (one road, AR-2) -> the checks of "One operation" hold for every style; the style notes are examples of where each style carries the answer, never a branch (E `examples, never a list`).
- A path a role needs is given to it (RULES Contracts) -> the page reaches a launch only through the pointer's `read_when` (t-10139PKP) and, for its criteria, a stage set (F2, F3).
- Every field produced has a reader (RULES Continuity) -> the row's `critic_criteria` are read only through a set naming the page (F3); the mechanisms.json cost names the page count (N1).
- Text read at every stage is added tersely (RULES Writing factory code) -> the page is read on its action, not at start (W-515PKP (c)); sizes reported.
- Security depth belongs to plan L-409PKP -> the page's last Craft section draws the line in words (F4).

Checks added and their owners: E keys -- data (the witness), presence and xref; the row's critic criteria (C) -- judgment, by the critic of each stage whose set names the page (F3), accepted by the Lead; their class judgment (P27). No check altered. Direction of error (advice to gate: a page rule becomes a critic finding): toward a finding answered in a fix round; no code reads the page. Adversarial: a GraphQL check asserting only status 200 -> finding (criterion 4); an access rule checked with one account where the requirement names owners -> finding (criterion 1); a renamed response field called compatible -> finding (criterion 3); expected body copied from today's answer -> finding (criterion 2); a project with no description and the weaker comparison said -> no finding; a project with no contract tool, checks done by hand -> no finding.

Variety walk (frame section 1): axis 2 (surface kind) held by role -- the page's checks hold for every interface style; HTTP, GraphQL, remote procedure calls and messages are named as examples; an unknown style -> the performer applies the same list where that style carries its answer (page: "the checks above hold for every style"). Axis 3 (runner, tools) held by role -- contract, diff and generation tools are examples, never conditions; none present -> the same checks by hand. Axis 12 held by role -- functional API craft by the owner's "now" list (W-518PKP); security depth left to L-409PKP. Axes 1, 4-11, 13: variety: none -- the page reads no language, readiness, source route, destination, stand, host, stop, document language, grouping or onboarding state.

project differs: its interface description, error model, versioning and deprecation policy, contract tests and tools -> its practice, found by the performer, read fresh at each use and followed; one against testing logic -> a question with the reason (A, Craft bullet 2); a project with none of the tools -> the same checks by its means or by hand (Craft bullet 3); no published description -> the requirement and the interface's owners are the source, the build-to-build comparison is said to be weaker (A); the page's sections and the row -> n/a -- package-internal craft; examples -> a start, never a list.
free agent: no -- a free agent has no such page; the page adds what a free agent tends to miss (a second account for another user's object, a repeated create, paging under change, the compatibility list, the limit of a description diff, errors inside a success answer; recon t-10142PKP sections 1-6; `estimate, not verified` until a live run).

Edges (the brief's): a project's own practice -> its form wins (Craft bullet 2); a project without the tools -> tools are examples (bullet 3); overlap with an existing page -> linked, never restated (section "What this page covers", E global counts); an absent page (test-case, onboarding; also security and test-doubles, both absent today) -> named only in words, no page id (F4).

Contradictions noticed in the brief:
- K1 "the line form comes from spec t-10139PKP (in flight)" vs the DoD's row "(id, file, title, statements, critic_criteria)": today's index also requires `stages`; t-10139PKP deletes `stages`, adds `read_when` and pins "15 pages, 20 actions" (its K7) and `"pages": 15` (its E). Whichever lands second must change those counts. -> F2.
- K2 plan rows 15, 23 and 24 all name this page; row 15 says "see 23-24". -> F1.
- K3 the brief asks for a link to the security page of plan L-409PKP, and its edges say a page absent today is named only as absent; the security page is absent (Glob factory/craft: 15 pages, no security.md). The same holds for test-doubles, which owns keeping fakes in line with the real service (recon t-10143PKP item 6). -> F4.
- K4 "no stage-set design" vs a critic criterion needing a reader: How checked and the critic read a page only through a stage set (C2-1, C4-2; t-10139PKP F4). -> F3.
- K5 the recon's "delete high-level tests that add no confidence": not the agent's decision on a project suite (test-code: a removed component never authorizes deleting a required test). Not carried.

## 2. Read-when (plan index rows served)

Rows 23, 24 and 15 (15 points to 23-24), in English words, each read after "before you" (t-10139PKP's form, ids and `read_when` field theirs; F1, F2):
- row 23 (and 15): `check an API: its requests, answers and errors`
- row 24 (and 15): `check a contract between services, or whether an interface change breaks its users`

## A. factory/craft/api-and-contract.md (whole file, N1)

```
# API and contract: check what an interface answers, and that a change keeps faith with those who use it

## Outcome

Each changed operation of an interface that programs call (an HTTP endpoint, a GraphQL field, a remote procedure, a message a service sends or takes) is checked at that interface against what its requirement and its published description promise: the result code, the shape, the error answer, who may call it and what it does when called again, including calls no screen of the product would make. Each change to an interface others consume is named compatible or breaking, with the consumers it reaches, and is checked against the project's contracts or description where the project keeps them. What could not be checked (no description, no second account, consumers unknown) is said with the reason, never passed over. Forms and tools named here are defaults and examples under the index's common rule.

## Craft

### What this page covers and where its neighbours begin

- This page says what to check at an interface and how to judge a change to it. The level a check sits at is the `levels` page's rule, whether it earns test code is the `automate` page's, how its values are chosen is the `test-design` page's (a limit the page enforces and the server does not is a hidden edge there), and how its assertions are written is the `test-code` page's. Reason: each rule lives in one place, so a change to it is made once.
- Read the project's own practice first, fresh at each use: its interface description (an OpenAPI or AsyncAPI file, a protobuf or GraphQL schema, a written page), its error model, its versioning and deprecation policy, its contract tests and the tools that run them. Follow it; a practice that contradicts testing logic (no negative calls, a breaking change shipped with no notice) is asked about with the reason. Reason: the consumers depend on the project's rules, not on a default.
- Tools named here are examples, never conditions. A project without them still gets every check, by its own means or by hand: a client that sends a request and reads the answer is enough. Reason: the checks protect the consumers whatever the tooling.
- The expected answer comes from the requirement and the published description, never from what the interface answers today. Where the two disagree, ask, quoting both. Where the running service disagrees with its description, that is a finding: every consumer built from the description will fail. Where nothing is published, the requirement and the people who own the interface are the source, and the report says the description is missing.

### One operation: what to check

For each changed operation take each item that fits it, and say why an item that does not fit is left: a silent gap reads as checked.

- Result code: the documented one and the most specific one (created, not a bare success; not found, not a server error). A success code that carries an error, or a server error for a bad request, is a defect. Reason: clients branch on the code, not on the text.
- Shape: the body against the published schema, the content type and the documented headers; each required field present, each type as described, no undocumented field a client could come to rely on. Reason: drift between the description and the code breaks clients silently.
- Error answer: one machine-readable shape the project documents (for example a problem-details body with a type, a title, the status and a detail), the status inside it equal to the real code, a detail that tells the caller what to fix, and no stack trace, query, file path or internal name. Reason: callers parse errors, and leaked internals help an attacker.
- Who may call: with no credentials or bad ones, the "not authenticated" answer (in HTTP 401, with the header that says how to authenticate); with valid credentials that lack the right, the "forbidden" answer (403), or "not found" where the project hides that the thing exists, as its practice says. Assert each refusal with its control, as the `test-code` page says. Reason: a role check that only the screen enforces is no check.
- Another user's object: with two accounts, the second reads, changes and deletes the first one's object by its id, reads a field only another role may see, and calls an operation meant for an administrator. Each is refused, and the object reads back unchanged. Without a second account, ask for one or say this was not checked. Reason: interfaces hand out object ids, and serving any id to any caller is the most common interface defect.
- A repeated call: a call repeated after a timeout must not do its work twice where the operation promises otherwise. Reads, PUT and DELETE are idempotent by the HTTP rule; a create is safe to repeat only through the project's mechanism, often an idempotency key: the same key and body give the first result and create nothing; the same key with another body is refused; a key past its expiry acts as new. Count what was created through another read. Reason: clients retry on timeout, and a second order or payment is the damage.
- A list: walk every page to the end marker and count that nothing is missing or repeated; add or remove an item between pages and check what the paging promises (offset paging skips or repeats, cursor paging keeps its place); send the largest page size allowed and one above it; use a cursor only as given, never built by hand. Each filter alone and combined, a filter that matches nothing, each sort. Reason: paging bugs lose or double data without an error.
- Limits: past the documented rate the answer is "too many requests" (429 in HTTP) with when to retry, and not before that rate; a page, a body or an upload over its limit is refused in words, not a crash or a timeout. How the service holds under load is performance testing, not this page's work. Reason: an unbounded request costs money and takes the service from other users.
- Across calls: what a create made reads back at once through the read operation and the list; what a delete removed is gone from both; what an update changed reads back changed through another operation than the one that wrote it. Reason: each call can pass alone while the life of the object is broken.

### Input the screens never send

- Call the interface directly with what the screens forbid or cannot produce: a value past the page's limit, a field the form hides, another type, a required field or header missing, an unsupported method or content type, a body that does not parse. Each is refused in words with the documented error, never accepted, stored or answered with a server error. The values come from the `test-design` page, one invalid value per attempt. Reason: anyone can call the interface without the screens, so the server's checks are the real ones.
- Valid input in every documented form is accepted: an optional field absent, values at the documented edges, extra fields where the description allows them. Reason: a validator stricter than its description turns real clients away.
- Input generated from the description (schema-based or property-based generation, where the project has such a tool) finds shape violations cheaply but knows only what the description states, never the business rules: those negatives are still designed by hand. Reason: a generated run that passes says nothing about rules it was never told.

### A change others consume: compatible or breaking

- Before a change to an interface ships, name who consumes it (other services, released mobile or desktop versions still in use, partners, the product's own screens) and name each change compatible or breaking. Finding the places a change reaches is the `regression` page's work; here each consumer gets how it may break. Reason: the consumer nobody named is the one that breaks.
- Breaking, unless the project's policy says otherwise: removing or renaming a field, an operation, a parameter or an enum value; adding a required field or parameter to a request; changing a type or a format, even to one the wire still accepts; changing a default, a unit or a limit; tightening validation; changing a code or status a client branches on; in a numbered binary schema (protobuf and the like), reusing or changing a field's number or type. Also a change of meaning with the same shape (an amount now in cents, a list now sorted otherwise): no tool sees it, so name it from the code change and the requirement. Reason: each breaks a client that did nothing wrong.
- Usually compatible: an added optional field, operation or optional parameter. A new value of a returned enum breaks a client that rejects unknown values: check how the consumers treat it, or name it breaking. A consumer the project owns ignores unknown fields and handles an unknown enum value; check that where the change adds them. Reason: "only added" is safe only for a tolerant reader.
- How the project versions its interface (in the path, a header, the media type, a dated version, not at all) and how it retires old forms are its own choices, followed as found. A breaking change follows the project's road (a new version, a deprecation notice, the old form kept for its stated time); one with neither a new version nor a notice is a finding. Reason: consumers plan around the notice.

### Finding breaking changes

- Where the project keeps a machine-readable description, compare the description before the change with the one after it, against the main branch, by the project's tool or by reading both (for example an OpenAPI diff, a protobuf breaking-change check, a GraphQL schema inspector). Each break it shows is a finding or a planned break with its version and notice. Reason: a review misses a removed field; a diff does not.
- A diff sees only the description: a description that drifted from the code, or a change of meaning, passes it. Pair it with the shape checks above against the running service. Reason: the diff is only as true as the description.
- Where no description exists, compare the answers of the build before the change and the build after it to the same requests, field by field, where both can run, and say that this comparison is weaker than a description and why. Reason: the old answers are then the only record of what consumers were given.

### Contracts between services

- A published description says what a provider offers; a consumer contract says what one consumer uses. Where the project keeps consumer contracts (consumer-driven contract tests, Pact being one example), a change to a provider is verified against every consumer's contract before it ships, and a deploy waits for that where the project gates on it. Reason: the provider learns which obligations are real and which consumer a change breaks.
- A consumer contract tests the consumer's own client of the interface, not its screens. It states only what the consumer reads and what would change its behaviour if it changed, matches values by type, and uses an exact value only where the value changes what the consumer does; each interaction names the provider state it needs. The provider's business rules stay out: they are the provider's own functional checks. Reason: a contract that asserts more than the consumer uses breaks on harmless changes.
- A provider is verified against the contracts while it runs locally; what it calls downstream is replaced only after the request is parsed and validated, or a malformed request passes unseen. A new consumer expectation the provider does not meet yet is marked pending by the project's practice, not a red build; a failure on an existing one is red. Reason: the check must block a real break and nothing else.
- Contracts fit services inside one organisation whose teams both change them. They do not fit a public interface with unknown consumers (there the published description and the compatibility rules above carry the weight), a pass-through gateway, load, or the provider's own behaviour. Keeping a team's fakes of another service in line with the real one is test-double work, not covered here. Reason: a contract proves the message format between two known parties, nothing more.

### Where each style carries the answer (examples, never a list)

The checks above hold for every style; what differs is where the answer sits. Reason: a check that reads where the style does not put its errors passes on a failure.

- GraphQL: an error often comes with a success status: the response holds data, errors or both, and a failed field is null while the others still resolve. Assert on the errors and the nulls, not on the status alone. Check the documented depth, size or cost limit with one query past it, and access on each field and on every path that reaches an object (a lookup by id, a nested edge), not only the top query.
- A remote procedure call (gRPC and the like): the result is the status the application returns (invalid argument, not found, failed precondition, permission denied, unauthenticated); check each documented one as a result code above. A deadline shorter than the work ends in the deadline status on the caller; which statuses a client retries is the project's policy: check that policy, never a guessed one.
- Messages and events: the message's schema and headers are checked like a body; a consumer given the same message twice, or two messages out of order, keeps the promise it makes (handled once, the latest wins); a malformed message goes where the project parks such messages, never lost without a trace.

### Where security testing begins

- This page holds the access checks a functional check needs: who may call, another user's object, a field another role may see, refusals in words, no internals in an error, the documented limits. Attacks in depth (injection, tampered tokens, batching or aliases used to slip past a rate limit, a schema browser or debug endpoint left open in production) are security testing, not covered here. Reason: a functional check proves the rule is enforced; an attack proves there is no way around it.

## How checked

Not generated yet: the rules your work is checked against will be listed here.

## Examples

A made-up parking permit portal with a public interface and a mobile app. The examples are a start, never a list.

- A repeated create. Weak: "POST /permits twice: both answer created." Good: "POST /permits with an idempotency key, then the same request with the same key: the same permit id both times, and GET /permits shows one new permit. The same key with another zone: refused with the documented error. With no key, the documentation says what a repeat does; that is checked."
- Another user's object. Weak: "GET /permits/{id} as its owner: 200." Good: "Accounts A and B. B asks for A's permit by its id: the portal hides others' permits, so not found, and nothing of A's permit in the body; B's change and delete of it are refused, and A reads it back unchanged; B reads its own permit with the same token: allowed."
- A change named. Weak: "The answer's `expires` was renamed `expiresAt`; the new field is checked, all green." Good: "Breaking: the two released app versions read `expires`. The description diff against the main branch shows the removal. Asked: keep both fields for the stated time with `expires` marked deprecated, as the project's policy says, or ship a new version?"
- A list. "45 permits, page size 20: three pages, 45 distinct ids, 5 on the last with the end marker; a permit added between the first and second page appears once or not at all, never twice; page size 101 where 100 is the maximum: refused or capped, as documented."
- GraphQL. Weak: "status 200 asserted." Good: "`errors` is empty and `permit.fee` is not null; with a token lacking the fee right, `fee` is null with an error naming it, and the other fields still resolve."
```

## B. levels.md: old/new pairs (N1, the allotted page)

Form: OLD is verbatim (in a double-backtick span, the text between the outer spaces); NEW replaces it; untouched text stays byte-identical.

### Pair b1: levels.md, Craft, the contracts bullet (whole line)

OLD: `- Where the change alters an interface other services use and the project keeps contracts (consumer pacts, a schema), check the change against them at that boundary.`
NEW: `` - Where the change alters an interface other programs use, check it at that interface, below the screens that call it, where every consumer meets it; whether the change breaks them, against the project's contracts or published description where it keeps them, is judged as the `api-and-contract` page says. ``

### Pair b2: levels.md, Craft, the lowest-rung bullet (inside the line, F5)

OLD: `and say why when you go higher; a check at a high rung names its risk, and a level with no reason is a finding.`
NEW: `and say why when you go higher; a check at a high rung names its risk, and a level with no reason is a finding. When a check at a high rung fails and no lower check fails with it, a lower check is missing: add it where the cause shows, so the next failure points at the cause and not only at the path.`

Unchanged, answered (analogs): levels Examples (level words); automate (contract boundary pulls automation), test-code (endpoint client, refusal control, assert strictness, read-back), test-design (hidden edge, roles, the second time), regression (consumers as places) -- linked from the page; check-selection (contracts in the radius, idempotency at critical depth) -- untouched, another designer's set.

## C. craft-pages.yaml row (N1)

Insert after the `automate` row, in the neighbours' JSON form; on a base with t-10139PKP: no `stages`, `"read_when": ["check-api", "check-contract"]` after `file`, plus section 2's two `actions` rows (F2).
```
    {
      "id": "api-and-contract",
      "file": "factory/craft/api-and-contract.md",
      "title": "API and contract: check what an interface answers, and that a change keeps faith with those who use it",
      "stages": [],
      "statements": [],
      "critic_criteria": [
        "each changed operation's checks take each item of the page's list that fits it (result code, shape, error answer, who may call, another user's object, a repeated call, a list, limits, across calls) or say why it is left; an access rule checked with one account where the requirement names roles or owners is a finding",
        "an expected answer comes from the requirement or the published description, never from what the interface answers today; a disagreement between the description, the requirement and the running service is a question or a finding that quotes both",
        "each change to an interface others consume is named compatible or breaking with its consumers; a breaking change with no new version, no notice, or no check against the consumers' contracts where the project keeps them is a finding",
        "a check that asserts only the status where the style can carry an error inside a success answer (a GraphQL response, a batch) is a finding"
      ],
      "seeded_set": null
    },
```
`statements: []`: no digest row (S2, F6). `seeded_set: null`: as the 15 rows.

## D. Spec edit d1: part2b, C2-1 statement map (N2, F6 (a))

After the line `  - test-design (W-505PKP): no digest row; the techniques of `requirements`, `check-selection` and `deep-look` moved to one page` insert: ``  - api-and-contract (W-518PKP): no digest row; craft from recon t-10142PKP; the contract bullet of `levels` moved to it`` (two leading spaces).

## E. Acceptance keys (witness, N3)

`present`: lowercase substring of the lowercased file (`\n` a newline); `gone`: exact case-sensitive substring absent; `absent_re`: Python regex, no match; every touched factory file ASCII only, no CR. Global counts: lines matching the key as a case-insensitive regex, per factory/craft/*.md. The row keys hold on both index forms (F2); the `read_when` check is t-10139PKP's K7.

```json
{
 "factory/craft/api-and-contract.md": {
  "headings_in_order": [
   "## Outcome",
   "## Craft",
   "## How checked",
   "## Examples"
  ],
  "present": [
   "# api and contract: check what an interface answers, and that a change keeps faith with those who use it\n",
   "not generated yet: the rules your work is checked against will be listed here.",
   "never from what the interface answers today",
   "tools named here are examples, never conditions",
   "is the `levels` page's rule",
   "assert each refusal with its control, as the `test-code` page says",
   "the values come from the `test-design` page, one invalid value per attempt",
   "is the `regression` page's work",
   "the second reads, changes and deletes the first one's object by its id",
   "the same key with another body is refused",
   "offset paging skips or repeats, cursor paging keeps its place",
   "never the business rules",
   "safe only for a tolerant reader",
   "a diff sees only the description",
   "where no description exists, compare the answers of the build before the change",
   "it states only what the consumer reads",
   "a failed field is null while the others still resolve",
   "which statuses a client retries is the project's policy",
   "are security testing, not covered here",
   "is test-double work, not covered here",
   "the checks above hold for every style",
   "with an idempotency key, then the same request with the same key"
  ],
  "absent_re": [
   "[A-Z]+-[0-9]+",
   "forge/",
   "amend:",
   "\\b(A[0-9]+|P[0-9]+|G[0-9]\\.[0-9])\\b"
  ]
 },
 "factory/craft/levels.md": {
  "present": [
   "- where the change alters an interface other programs use, check it at that interface",
   "is judged as the `api-and-contract` page says.",
   "a level with no reason is a finding. when a check at a high rung fails and no lower check fails with it",
   "- mapping the project's words: the project says \"smoke\", \"contract\" and \"ui-flow\"",
   "an api-level check plus one hand check"
  ],
  "gone": [
   "consumer pacts, a schema",
   "check the change against them at that boundary"
  ]
 },
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"id\": \"api-and-contract\",\n      \"file\": \"factory/craft/api-and-contract.md\",",
   "\"title\": \"API and contract: check what an interface answers, and that a change keeps faith with those who use it\",",
   "\"statements\": [],\n      \"critic_criteria\": [\n        \"each changed operation's checks take each item of the page's list that fits it",
   "\"an expected answer comes from the requirement or the published description, never from what the interface answers today;",
   "\"each change to an interface others consume is named compatible or breaking with its consumers;",
   "(a graphql response, a batch) is a finding\"\n      ],\n      \"seeded_set\": null\n    },\n    {\n      \"id\": \"regression\",",
   "\"id\": \"automate\","
  ]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": [
   "moved to one page\n  - api-and-contract (w-518pkp): no digest row; craft from recon t-10142pkp"
  ]
 },
 "global_counts": {
  "idempotency key": {
   "api-and-contract.md": ">=1",
   "others": 0
  },
  "compatible or breaking": {
   "api-and-contract.md": ">=1",
   "others": 0
  },
  "consumer contract": {
   "api-and-contract.md": ">=1",
   "others": 0
  },
  "paging": {
   "api-and-contract.md": ">=1",
   "others": 0
  },
  "consumer pacts": {
   "others": 0
  },
  "same credentials": {
   "test-code.md": 1,
   "others": 0
  },
  "just below, at and just above": {
   "test-design.md": 1,
   "others": 0
  }
 }
}
```

Key notes: `gone` "consumer pacts, a schema" and the global `consumer pacts` 0 pin b1; the levels `present` keys pin b2 and the untouched Examples; the craft-pages keys pin the row's place after `automate` and before `regression` (the `"id": "automate",` key is the positive control of the row form); the part2b key pins D after the test-design line. A run with the third argument (`only`) skips global counts: run without it.

## Readers (the Lead's list answered, then the blind spots)

Lead's list (`dispatch.py context --all --owns factory/data/craft-pages.yaml`: forge/mechanisms.json, forge/tests/test_carry.py):
- forge/mechanisms.json -> its `factory/data/craft-pages.yaml` row's `cost` pins "329 nonblank lines, 15059 bytes ... all 15 pages' How checked (90 lines, about 13.2 KB ...)": changes in N1 (re-measured; one more page, 6 more common lines in How checked once generated). Its other fields (the page critic gate, review alone) unchanged.
- forge/tests/test_carry.py -> a fixture `"pages: []\n"` for the file's presence; reads no row: unchanged.
- Unbuilt readers of the row: `pages_check.py` (C2-1: page<->row both ways; sections; no id in a page or criterion) -> holds, N1 lands page and row together; `context.py` (the pointer, t-10139PKP) -> reads `read_when` when that spec lands (F2); the critics through a set (F3).
- factory/craft/api-and-contract.md (new): Grep `api-and-contract` -i over the repo: 10 hits in 4 files, all records (forge/owner-words.yaml, the plan, the recon, a journal) -> no reader in READER_ROOTS less RECORDS today. Control, same tool and flags, `test-design`: 239 hits in 45 files, among them factory/craft (5 files), factory/data/craft-pages.yaml, forge/mechanisms.json. After this spec: levels.md (b1) and the craft-pages row.
- factory/craft/levels.md: Grep `craft/levels|levels\.md|`levels` page|the levels page` -i: 82 hits in 41 files; outside RECORDS and forge/archive: factory/craft/check-selection.md (1, "as the levels page asks": the lower-level line of its self-check, unchanged and still true), factory/craft/levels.md (self), factory/data/craft-pages.yaml (its row, unchanged). The part2b C2-3 K5 phrase "checking at the lowest rung where the behaviour shows" stays (b2 appends after a later sentence).
- part2b (N2): forge/refs.json names the file only: unchanged; t-10139PKP N2 edits other lines of C2-1 (c1-c7), none of the map: no overlap, ORDER by the Lead.
- Blind spots (critic.md, Review form and plan gate): transitive -- pages linked from the new page (levels, automate, test-design, test-code, regression) are not changed by it; levels' readers listed above. Built path or name -- no factory tool reads a craft page (factory/tools has no pages_check.py, context.py; t-10139PKP trail: no built code under factory/tools). Pinned value -- "15 pages" in forge/mechanisms.json (changes, N1) and in t-10139PKP's E `"pages": 15` and K7 "15 pages, 20 actions" (F2); the levels contract line quoted in recon t-10141PKP and older reviews (records, history: unchanged). Short stem -- `pact` would hit "impact" (check-selection), so the count key is `consumer pacts`; `breaking` hits deep-look's "breaking the flow", so the key is `compatible or breaking`. Prose out of scope -- forge/specs recon, reviews, reports name the levels line: history. Stale base -- environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (questions; the draft follows each recommendation)

- F1 read-when actions (K2). (a) two actions, row 23 `check an API: its requests, answers and errors` and row 24 `check a contract between services, or whether an interface change breaks its users`; row 15 is served by both; ids proposed `check-api`, `check-contract` in t-10139PKP's S1 form [recommended: a release-time compatibility check and an endpoint check are different moments]; (b) one action for rows 15, 23, 24 (a shorter pointer; the contract moment is no longer named apart).
- F2 the row's form and the counts (K1). (a) the builder writes the row in the form its base holds: without t-10139PKP, `"stages": []` as section C, and t-10139PKP's builder later gives this row `read_when` and the two `actions` rows, its K7 and E counts becoming 16 pages and 22 actions; with t-10139PKP landed, `read_when` and the two `actions` rows now, `stages` absent, and that spec's witness keys re-counted by the Lead [recommended: no wait, one writer per file at a time]; (b) this page waits until t-10139PKP lands (then one form only; the "now" page is delayed).
- F3 a reader for the criteria (K4). (a) the stage sets that judge API work name the page: `plan` (classifying a change, choosing API checks) and `tests` (writing and walking them), placed by the owner of the sets (t-10139PKP or its follow-up), in the commit that adds the page or after [recommended: a criterion with no reader is a field nobody reads, RULES Continuity]; (b) no set: the page is read by the pointer only and the row's `critic_criteria` stay empty (no critic judges API work by it).
- F4 absent pages named by the boundary sentences (K3). (a) the page names security testing and test-double work in words, with no page id; when the security page (plan L-409PKP) and the test-doubles page land, their designers get this page in their allotted set for one pointer pair each (the "not covered here" sentences become links) [recommended: no link to a page the pointer cannot name]; (b) name `security` and `test-doubles` now (links to nothing until they land; a role told to read a page it cannot find, RULES Contracts); (c) as (a) for security, and the test-doubles designer, in the same "now" batch, gets the pair now.
- F5 the new levels sentence b2 (recon section 7: when a high check fails and no lower one does, write the lower one). (a) add it to `levels`, its only home [recommended: no page holds it; it is a level rule, not an API rule]; (b) leave it out (the page keeps only its own scope).
- F6 a statement-map line for the page (C2-1). (a) one map line `no digest row`, as exploration, regression and test-design carry (D, N2) [recommended: the map lists every page]; (b) none: C2-1 maps ids only, a row with no ids needs no line (the map then omits one page of 16).

## Small choices closed

- S1 the row after `automate`, before `regression` (its neighbours in a plan: levels, automate); H1 equals the title.
- S2 `statements: []`, `seeded_set: null` as test-design (no digest row; no seeded set built).
- S3 messages and events: three checks (schema, duplicate and order, malformed parked) from general practice; the recon covers them only by query (t-10143PKP trail: idempotent consumers with duplicates and reordering) -- `estimate, not verified` as world practice beyond that trail.
- S4 not carried from the recon: deleting high-level tests (K5); vendor specifics (a 24-hour key expiry, saved server errors, a broker's deploy commands, dated per-account versions); the spec-to-implementation runner of unknown maintenance; standards cited by number (no ids on a page: the HTTP rule and the problem-details shape are named by content).
- S5 security-adjacent items the recon lists (introspection, aliases, batching) are named only in the boundary sentence; the functional access checks (401/403/404, another user's object, field and admin access) stay, as the brief says.
- S6 examples on the parking permit portal, the product of `levels`, `automate` and `regression`.
- S7 refusal control and read-back are linked to `test-code`, never restated (global count `same credentials`).

## Sizes (estimate, not verified: no shell; `wc -c` before and after in N1's report)

api-and-contract.md 0 -> about 13.5 KB; levels.md 3852 (Lead's fact) -> about 4.15 KB; craft-pages.yaml about +1.2 KB. The page is read on its action (W-515PKP (c)), not at a stage's start.

## Reading trail

Read whole: the dispatch; recon t-10142PKP; the plan (stage task and pages); factory/RULES.md; factory/data/craft-pages.yaml; the test-design page spec; factory/craft levels, automate, test-code, test-design, regression; the stage-task pointer spec (t-10139PKP); td-1/witness.py; forge/universality-names.json. In part: part2b C2-1 (Delivers, statement map, keys, edges); frame section 1 variety walk; part3 C3-2 `plan` and `tests` set rows (Grep -o); check-selection Ground and Hypothesis sections; red-analysis look-around line; requirements line 40; stand head; forge/BOOT.md provision 2; critic.md readers lines; dispatch.py READER_ROOTS, RECORDS; mechanisms.json `cost` fields; test_carry.py fixture; owner-words W-518PKP (kind word, scope factory); recon t-10143PKP (contract lines), t-10141PKP (levels quote); nfr-pages plan (security page id). Greps: `api-and-contract` (10/4, records only) with control `test-design` (239/45); the levels readers pattern (82/41); `craft-pages` over non-record roots (6/5); `consumer pacts|lowest rung where the behaviour shows` (15/11); `idempotency key|breaking change|consumer contract|same credentials|pagina|paging|idempoten|tolerant reader|problem.details|rate limit` over factory/craft (3 lines: `idempoten` twice as control, `same credentials` once); the two levels OLDs (one line each); `"id": "automate",` and `"id": "regression",` (one each). Not run (no shell): wc -c, git, the witness, universality.py.
