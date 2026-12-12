# Spec: the API and contract craft page (t-10147PKP, designer draft r2)

Brief: dispatch t-10147PKP (r0), r2 dispatch of 2026-12-12; intent forge/specs/20261211-stage-task-and-pages-plan.md ("now" list W-518PKP, kind word, scope factory; rows 15, 23, 24). Recon: forge/specs/recon/20261211-t-10142PKP-api-and-contract-practice.md. Review: forge/specs/reviews/20261212-api-and-contract-page-review.md. Rulings: forge/specs/20261212-page-specs-lead-rulings.md (R1-R9). Pointer spec r1: forge/specs/20261211-stage-task-pointer-spec.md. A-D: English ASCII, LF.

designer: this file (r2, for Lead acceptance)
manifest-skip: carry -- the dispatch says skipped (designer draft of a craft-page spec, no card carry).

## Revision r2 (full rewrite: section 1 and most cards touched)

- finding 1, R1 -> the row in `read_when` form only, no `stages` -> C
- finding 2, R2, R5 -> two `actions` rows; N2 owns part3 and inserts the `plan` and `tests` cells; E keys the row's `read_when`, the actions rows, the cells and 20 more page bullets -> 1, 2, C, D, E
- finding 3 -> criterion 3 matches the page ("neither a new version nor a notice") -> C
- finding 4 -> criterion 4 names no batch -> C, E
- finding 5, R1, R5 -> K1 and F2 premise replaced: no count pinned; the landing re-counts what the pointer's keys pin then and re-measures the cost -> 1, Forks
- finding 6 -> the expected-answer bullet gains its reason -> A
- finding 7 -> Across calls links `test-code` for the read-back -> A
- finding 8, seam S2, R7 -> the build-to-build bullet keeps what it proves for consumers ("never taken as expected"; sameness proves compatibility, not correctness) and links `test-design` for the method (an older version used as the oracle, landing with the page sections spec, last in R1) -> A
- finding 9, R4, R8 -> edge "free path" added; the page names no stage and no story record ("you say the description is missing") -> 1, A
- finding 10 -> b2 NEW: look for a lower rung that shows the cause -> B, E
- finding 11 -> sizes from the critic's measure (page block 15,534 B in r0) -> Sizes
- seam S1, R7 -> the idempotency-key rule's home is this page; unchanged; the global count on it leaves (test-design will link it) -> E
- seam S3, R7 -> refusals link `check-selection` (design), then `test-code` (control) -> A
- seam S4, R6 -> the "test-double work, not covered here" sentence stays for test-doubles' pair; its E key leaves -> E
- R5 -> no page count, action count or cost byte in E; N1 owns forge/mechanisms.json and re-measures `cost` by command -> 1, E
- R9 -> a change to the project's contracts, description or published results reaches it only after the person approves -> A
- no heading <Capital><digit> -> headings checked

## 1. Scope, nodes, invariants, variety

Goal: one page tells the agent what to check at an interface programs call (any style) and how to judge a change others consume; it links every rule another page holds; the contract bullet of `levels` moves here, `levels` keeps a pointer.

Nodes (disjoint owns; one PR; lands 4th in R1's order, after the pointer's N1):
- N1 page, row, actions, levels, cost. owns: /home/user/Forge2-for-QAFactory/factory/craft/api-and-contract.md (new), /home/user/Forge2-for-QAFactory/factory/data/craft-pages.yaml, /home/user/Forge2-for-QAFactory/factory/craft/levels.md, /home/user/Forge2-for-QAFactory/factory/craft/impact-analysis.md (b3 only), /home/user/Forge2-for-QAFactory/forge/mechanisms.json (the craft-pages row's `cost`, re-measured by command, R5). Text: A, B, C.
- N2 spec edits. owns: /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part2b.md (one map line), /home/user/Forge2-for-QAFactory/forge/specs/20261125-forge2-light-factory-spec-part3.md (two set-cell insertions, R5). Text: D.
- N3 witness. owns: scratchpad/<task>-1/ only; `python3 -I /tmp/claude-0/s/677096537136/scratchpad/td-1/witness.py <root> forge/specs/20261211-api-and-contract-page-spec.md`, unchanged, over E, without the third argument.
- ORDER (R1): each OLD and anchor re-grepped against the files as the earlier landings left them; the pointer spec's witness keys that pin counts then are re-counted in this commit.

DoD (each node): each OLD and insertion anchor hits once (`grep -cF`) before, the NEW once after; witness PASS; craft-pages.yaml loads with `json.load`, ids unique among pages and among actions, each `read_when` id an `actions` id; `wc -c` of the three factory files before/after and the new `cost` command output in the report; `python -B forge/tools/universality.py` green; `git diff --stat` only the node's owns.

test: (strongest first) witness over E (N3) | expected from: this spec E, the review's finding 2, R1-R9; `python -B forge/tools/universality.py` | C1-2. A live run on an API story: outside (plan phase 3, C4-7).

Invariants -> check:
- One home per rule (forge/BOOT.md provision 2; R7) -> links to `levels`, `automate`, `test-design`, `check-selection`, `test-code`, `regression`, `impact-analysis`, nothing restated (E global counts, link keys, levels `gone`).
- Each page says how the work is judged (BOOT 2) -> How checked placeholder (C2-1 generates it) and four criteria (C), read through the `plan` and `tests` sets (D).
- Every form a default; practice followed; tools examples (RULES Universality; AR-1, AR-2, P31) -> Craft bullet 2; universality.py green.
- Expectation never from code (P20) -> E `never from what the interface answers today`, `can only agree with it`, `never taken as expected`.
- No id or forge reference in a page, criterion or action text (W-496PKP, C2-1) -> E `absent_re`; action texts carry none.
- One road for every API style (AR-2) -> one list; style notes are examples (E `the checks above hold for every style`).
- A path a role needs is given to it (RULES Contracts) -> `read_when` ids and their `actions` rows (C, E).
- Every field produced has a reader (RULES Continuity) -> actions rows read by the pointer printer; criteria by the sets (D); cost re-measured (N1).
- Store writes after approval (R9) and the free path (P32, R4, R8) -> A Craft bullet 4; action texts stage-free.

Checks added: E keys -- data (witness), presence and xref; the row's criteria -- judgment by the `plan` and `tests` critics, accepted by the Lead, class judgment (P27). None altered. Direction of error (advice to gate: a page rule becomes a finding): toward a finding answered in a fix round; no code reads the page. Adversarial: GraphQL asserting only 200 -> finding (c4); one account where the requirement names owners -> finding (c1); a renamed field called compatible -> finding (c3); a breaking change with a deprecation notice and no new version -> no finding (c3, page); body copied from today's answer -> finding (c2); no description, weaker comparison said -> none; no contract tool, checks by hand -> none.

Variety walk (frame section 1): axis 2 held by role -- one list for every interface style, styles named as examples; an unknown style -> the same list where it carries its answer. Axis 3 held by role -- tools are examples; none -> the same checks by hand. Axis 12 held by role -- functional API craft by W-518PKP; security depth to L-409PKP. Axes 1, 4-11, 13: variety: none -- no language, readiness, source route, destination, stand, host, stop, document language, grouping or onboarding state is read.

project differs: its interface description, error model, versioning and deprecation policy, contract tests and tools -> its practice, found by the performer, read fresh at each use and followed; one against testing logic -> a question with the reason; none of the tools -> the same checks by its means or by hand (A, Craft bullet 2); no published description -> the requirement and the interface's owners are the source, the build-to-build comparison said weaker (A); sections, row, actions -> n/a -- package-internal; examples -> a start, never a list.
free agent: no -- it has no such page; the page adds what it tends to miss (a second account, a repeated create, paging under change, the compatibility list, a diff's limit, errors inside a success; recon sections 1-6; `estimate, not verified` until a live run).

Edges: own practice -> its form wins, tools -> examples (Craft bullet 2); overlap -> linked, never restated; an absent page (test-case, onboarding; security) -> named in words, no page id (F4); test-doubles -> its own spec turns the sentence into a link (R6); free path (P32): the page and its actions name no stage; an agent checking an API on its own path gets the same pointer line.

Contradictions noticed in the brief (r0, ruled): K1 the row form -> R1 (`read_when` only; no count pinned, R5). K2 rows 15, 23, 24 -> F1 (a). K3 a link to an absent security page -> F4 (a). K4 criteria need a set -> F3 (a), cells in D. K5 the recon's "delete high-level tests" -> not carried. r2: none new; R7's `test-design` link for the older-version method resolves when the page sections spec lands (last in R1): until then the bullet's own clauses carry what consumers need.

## 2. Actions (plan index rows 23, 24; 15 points to both)

Two `actions` rows (R2), appended after the last `actions` row at landing, the file's form (`{"id", "text"}`, text read after "before you", no stage named, R4):
```
{"id": "check-api", "text": "check an API: its requests, answers and errors"}
{"id": "check-contract", "text": "check a contract between services, or whether an interface change breaks its users"}
```
The page's `read_when`: `["check-api", "check-contract"]`; no other page names them now.

## A. factory/craft/api-and-contract.md (whole file, N1)

```
# API and contract: check what an interface answers, and that a change keeps faith with those who use it

## Outcome

Each changed operation of an interface that programs call (an HTTP endpoint, a GraphQL field, a remote procedure, a message) is checked at that interface against what its requirement and published description promise: result code, shape, error answer, who may call it and what a repeated call does, including calls no screen would make. Each change to an interface others consume is named compatible or breaking, with the consumers it reaches, and is checked against the project's contracts or description where the project keeps them. What could not be checked (no description, no second account, consumers unknown) is said with the reason. Forms and tools named here are defaults and examples under the index's common rule.

## Craft

### What this page covers and where its neighbours begin

- This page says what to check at an interface and how to judge a change to it. The level a check sits at is the `levels` page's rule, whether it earns test code is the `automate` page's, how its values are chosen is the `test-design` page's, and how its assertions are written is the `test-code` page's. Reason: each rule lives in one place, so a change to it is made once.
- Read the project's own practice first, fresh at each use: its interface description (an OpenAPI or AsyncAPI file, a protobuf or GraphQL schema, a written page), error model, versioning and deprecation policy, contract tests and their tools. Follow it; a practice that contradicts testing logic (no negative calls, a breaking change shipped with no notice) is asked about with the reason. Tools named here are examples, never conditions: without them every check is still done, by the project's means or by hand with a client that sends a request and reads the answer. Reason: the consumers depend on the project's rules, whatever its tooling.
- The expected answer comes from the requirement and the published description, never from what the interface answers today. Where the two disagree, ask, quoting both; where the running service disagrees with its description, that is a finding, since every consumer built from the description will fail; where nothing is published, the requirement and the interface's owners are the source, and you say the description is missing. Reason: an expected answer copied from the running service can only agree with it.
- A change to the project's contracts, description or published verification results reaches the project only after the person approves it (on a flow at the delivery stop, on a free path by her word); the tests you write go where the `automate` page says. Reason: other teams build on those files.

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
- Contracts fit services inside one organisation whose teams both change them; not a public interface with unknown consumers (there the description and the compatibility rules above carry the weight), a pass-through gateway, load, or the provider's own behaviour. Keeping a team's fakes of another service in line with the real one is test-double work, not covered here. Reason: a contract proves the message format between two known parties, nothing more.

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
- A list. "45 permits, page size 20: three pages, 45 distinct ids, the end marker on the last; a permit added between pages appears once or not at all, never twice; page size 101 where 100 is the maximum: refused or capped, as documented."
- GraphQL. Weak: "status 200 asserted." Good: "`errors` is empty and `permit.fee` is not null; with a token lacking the fee right, `fee` is null with an error naming it, and the other fields still resolve."
```

## B. levels.md: old/new pairs (N1, the allotted page)

Form: OLD verbatim in a double-backtick span; NEW replaces it; the rest byte-identical.

### Pair b1: levels.md, Craft, the contracts bullet (whole line)

OLD: `- Where the change alters an interface other services use and the project keeps contracts (consumer pacts, a schema), check the change against them at that boundary.`
NEW: `` - Where the change alters an interface other programs use, check it at that interface, below the screens that call it, where every consumer meets it; whether the change breaks them, against the project's contracts or published description where it keeps them, is judged as the `api-and-contract` page says. ``

### Pair b2: levels.md, Craft, the lowest-rung bullet (inside the line)

OLD: `and say why when you go higher; a check at a high rung names its risk, and a level with no reason is a finding.`
NEW: `and say why when you go higher; a check at a high rung names its risk, and a level with no reason is a finding. When a check at a high rung fails and no lower check fails with it, look for a lower rung that shows the cause; where one does, add the check there, so the next failure points at the cause and not only at the path.`

### Pair b3: impact-analysis.md, the contracts link (inside the line; R6)

OLD: ``Checking the change against the project's contracts is on the `levels` page.``
NEW: ``Checking the change against the project's contracts is on the `api-and-contract` page.``

Analogs (automate, test-code, check-selection, test-design, regression): linked from the page, unchanged.

## C. craft-pages.yaml row and actions rows (N1)

Page row, right after the `automate` row, the file's form after the pointer's N1 (no `stages`, R1):
```
    {
      "id": "api-and-contract",
      "file": "factory/craft/api-and-contract.md",
      "read_when": [
        "check-api",
        "check-contract"
      ],
      "title": "API and contract: check what an interface answers, and that a change keeps faith with those who use it",
      "statements": [],
      "critic_criteria": [
        "each changed operation's checks take each item of the page's list that fits it (result code, shape, error answer, who may call, another user's object, a repeated call, a list, limits, across calls) or say why it is left; an access rule checked with one account where the requirement names roles or owners is a finding",
        "an expected answer comes from the requirement or the published description, never from what the interface answers today; a disagreement between the description, the requirement and the running service is a question or a finding that quotes both",
        "each change to an interface others consume is named compatible or breaking with its consumers; a breaking change with neither a new version nor a notice, or with no check against the consumers' contracts where the project keeps them, is a finding",
        "a check that asserts only the status where the style can carry an error inside a success answer (a GraphQL response) is a finding"
      ],
      "seeded_set": null
    },
```
Actions rows, appended after the last `actions` row (section 2), same indent as the page rows:
```
    {
      "id": "check-api",
      "text": "check an API: its requests, answers and errors"
    },
    {
      "id": "check-contract",
      "text": "check a contract between services, or whether an interface change breaks its users"
    }
```
(The comma goes where the neighbour rows need it.) `statements: []`: no digest row (F6). `seeded_set: null` as every row.

## D. Spec edits (N2)

d1 part2b, C2-1 statement map: after the line ``  - test-design (W-505PKP): no digest row; the techniques of `requirements`, `check-selection` and `deep-look` moved to one page`` insert ``  - api-and-contract (W-518PKP): no digest row; craft from recon t-10142PKP; the contract bullet of `levels` moved to it`` (two leading spaces). If impact-analysis's map line already follows that anchor, insert after it.

d2 part3, C3-2 stage table (R5 insertions; F3 (a)):
- add `api-and-contract` to the `craft` cell of set `plan` (the row starting `| plan |`), right after `levels` (`levels, automate,` -> `levels, api-and-contract, automate,` as the cell reads today);
- add `api-and-contract` to the `craft` cell of set `tests` (the row starting `| tests |`), right after `test-code` (`test-code, manual-pass,` -> `test-code, api-and-contract, manual-pass,` today).

## E. Acceptance keys (witness, N3)

`present`: lowercase substring of the lowercased file (`\n` a newline); `gone`: exact substring absent; `absent_re`: no match; factory files ASCII only, no CR. Global counts: lines matching the key (case-insensitive regex) per factory/craft/*.md. No page count, action count or cost byte (R5).

```json
{
 "factory/craft/api-and-contract.md": {
  "headings_in_order": ["## Outcome", "## Craft", "## How checked", "## Examples"],
  "present": [
   "# api and contract: check what an interface answers, and that a change keeps faith with those who use it\n",
   "not generated yet: the rules your work is checked against will be listed here.",
   "never from what the interface answers today",
   "can only agree with it",
   "reaches the project only after the person approves it",
   "tools named here are examples, never conditions",
   "is the `levels` page's rule",
   "design each refusal as the `check-selection` page says and assert it with its control as the `test-code` page says",
   "the values come from the `test-design` page, one invalid value per attempt",
   "is the `impact-analysis` page's work",
   "reads back changed, read as the `test-code` page says",
   "as the `test-design` page says for an older version used as the oracle",
   "never taken as expected",
   "the documented one and the most specific one",
   "the body against the published schema",
   "one machine-readable shape the project documents",
   "the \"not authenticated\" answer",
   "the second reads, changes and deletes the first one's object by its id",
   "the same key and body give the first result and create nothing",
   "the same key with another body is refused",
   "offset paging skips or repeats, cursor paging keeps its place",
   "\"too many requests\"",
   "reads back at once through the read operation and the list",
   "a validator stricter than its description",
   "breaking, unless the project's policy says otherwise",
   "a new value of a returned enum",
   "safe only for a tolerant reader",
   "how the project versions its interface",
   "compare the description before the change with the one after it",
   "a diff sees only the description",
   "a deploy waits for that where the project gates on it",
   "it states only what the consumer reads",
   "what it calls downstream is replaced only after the request is parsed and validated",
   "contracts fit services inside one organisation",
   "the checks above hold for every style",
   "a failed field is null while the others still resolve",
   "a remote procedure call (grpc and the like)",
   "which statuses a client retries is the project's policy",
   "a consumer given the same message twice",
   "are security testing, not covered here",
   "accounts a and b",
   "breaking: the two released app versions read",
   "45 permits, page size 20",
   "`errors` is empty"
  ],
  "absent_re": ["[A-Z]+-[0-9]+", "forge/", "amend:", "\\b(A[0-9]+|P[0-9]+|G[0-9]\\.[0-9])\\b", "(?i)\\b(stage|story record)\\b", "\\bt-[0-9]{4,}", "\\bP[0-9]+\\b", "\\b[A-Z][0-9]+-[0-9]+\\b"]
 },
 "factory/craft/levels.md": {
  "present": [
   "- where the change alters an interface other programs use, check it at that interface",
   "is judged as the `api-and-contract` page says.",
   "a level with no reason is a finding. when a check at a high rung fails and no lower check fails with it, look for a lower rung",
   "an api-level check plus one hand check"
  ],
  "gone": ["consumer pacts, a schema", "check the change against them at that boundary"]
 },
 "factory/craft/impact-analysis.md": {
  "present": ["contracts is on the `api-and-contract` page"]
 },
 "factory/data/craft-pages.yaml": {
  "present": [
   "\"id\": \"api-and-contract\",\n      \"file\": \"factory/craft/api-and-contract.md\",\n      \"read_when\": [\n        \"check-api\",\n        \"check-contract\"\n      ],\n      \"title\": \"API and contract: check what an interface answers, and that a change keeps faith with those who use it\",\n      \"statements\": [],\n      \"critic_criteria\": [\n        \"each changed operation's checks take each item of the page's list that fits it",
   "\"an expected answer comes from the requirement or the published description, never from what the interface answers today;",
   "\"each change to an interface others consume is named compatible or breaking with its consumers; a breaking change with neither a new version nor a notice, or with no check against the consumers' contracts where the project keeps them, is a finding\"",
   "(a graphql response) is a finding\"\n      ],\n      \"seeded_set\": null\n    }",
   "\"id\": \"check-api\",\n      \"text\": \"check an api: its requests, answers and errors\"",
   "\"id\": \"check-contract\",\n      \"text\": \"check a contract between services, or whether an interface change breaks its users\""
  ],
  "gone": ["\"stages\"", "a batch) is a finding"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part2b.md": {
  "present": ["\n  - api-and-contract (w-518pkp): no digest row; craft from recon t-10142pkp"]
 },
 "forge/specs/20261125-forge2-light-factory-spec-part3.md": {
  "present": ["levels, api-and-contract, ", "test-code, api-and-contract, "]
 },
 "global_counts": {
  "compatible or breaking": {"api-and-contract.md": ">=1", "others": 0},
  "consumer contract": {"api-and-contract.md": ">=1", "others": 0},
  "paging": {"api-and-contract.md": ">=1", "others": 0},
  "consumer pacts": {"others": 0},
  "same credentials": {"test-code.md": 1, "others": 0}
 }
}
```

Key notes: the row key pins `read_when` after `file` and the field order; the part3 keys pin both insertions whatever the earlier landings added elsewhere in the cells; `absent_re` `stage|story record` holds the free-path rule on the page (R4, R8); idempotency key and "not covered here" toward test-doubles carry no key (R7, R6).

## Readers (Lead's list answered, then the blind spots)

- forge/mechanisms.json -> its craft-pages row's `cost` (lines, bytes, page count): changes in N1, re-measured by command (R5); other fields unchanged.
- forge/tests/test_carry.py -> fixture `"pages: []\n"`, reads no row: unchanged.
- craft-pages.yaml, unbuilt readers: `pages_check.py` (C2-1, K7: `read_when` ids each an `actions` row, each row named) -> holds, N1 lands both; `context.py` pointer printer (C3-2 POINTER) -> prints the two new lines; the pointer spec's E keys on the other 15 rows -> untouched (this row adds, changes no other row's `read_when`).
- factory/craft/api-and-contract.md (new): Grep `api-and-contract` -i: no reader in READER_ROOTS less RECORDS (r0: 10 hits in 4 files, all records; control `test-design` 239/45). After this spec: levels.md (b1), the row, part2b, part3 cells; later test-doubles' pair (R6), test-design's links (R7).
- factory/craft/levels.md: Grep `craft/levels|levels\.md|`levels` page|the levels page` -i (r0: 82/41); outside RECORDS and archive: check-selection (its self-check line, unchanged), the row (unchanged); part2b C2-3 K5's phrase stays (b2 appends later in the line).
- part2b (N2): forge/refs.json names the file only: unchanged; impact-analysis inserts after the same anchor (d1 handles it).
- part3 (N2): C3-2's `stages.yaml` builder and the How checked generator (C2-1, unbuilt) -> read the cells; the plan and tests critics then answer this page's criteria; forge/refs.json, FACTORY.md name the file only: unchanged; the sibling page specs insert other pages in the same cells (R1, R5 insertions).
- Blind spots: transitive -- linked pages unchanged; built path or name -- no factory tool reads a page or the index (no factory/tools); pinned value -- "15 pages" in mechanisms.json (re-measured, N1), the pointer's keys (re-counted at landing, R1); the levels contract line quoted in records (history); short stem -- `pact` hits "impact", `breaking` hits deep-look's title, so the keys are `consumer pacts`, `compatible or breaking`; prose out of scope -- specs, recon, reviews: history; stale base -- the critic measured `git diff --stat 809951e4 HEAD` empty over the owns; for this draft: environment check is outside this role's tools -- a tier with Bash is needed.

## Forks (all ruled on r0; options not taken in brackets)

- F1 -> (a) two actions, `check-api`, `check-contract` [(b) one action].
- F2 -> by R1: `read_when` form only; the landing re-counts what the pointer's keys pin then and re-measures the mechanisms.json cost [(b) wait].
- F3 -> (a) `plan` and `tests` name the page, written by this spec (D d2) [(b) no set, no criteria].
- F4 -> (a) security named in words; test-doubles' own spec makes its sentence a link (R6) [(b) ids now; (c) pair now].
- F5 -> (a) the levels sentence, reworded by finding 10 [(b) leave out].
- F6 -> (a) the map line (D d1) [(b) none].
No new fork in r2.

## Small choices closed

- S1 row after `automate`; actions after the last `actions` row; H1 equals the title.
- S2 `statements: []`, `seeded_set: null`.
- S3 messages and events: only by query in recon t-10143PKP's trail -- `estimate, not verified` as world practice.
- S4 not carried: deleting high-level tests; vendor specifics (key expiry hours, saved server errors, broker commands, per-account dated versions); a runner of unknown maintenance; standards by number.
- S5 introspection, aliases, batching: only in the security boundary sentence; functional access checks stay.
- S6 examples on the parking permit portal; the R9 sentence names no destination, so it holds on any path.

## Sizes

Page block: r0 15,534 B (critic); r2 about the same, `estimate`; levels.md 3852 -> about 4.2 KB; craft-pages.yaml about +1.4 KB.

## Reading trail

r0: the dispatch; recon t-10142PKP; the plan; factory/RULES.md; craft-pages.yaml; the test-design page spec; factory/craft levels, automate, test-code, test-design, regression; td-1/witness.py; forge/universality-names.json; part2b C2-1; frame variety walk; check-selection, red-analysis, requirements lines; BOOT provision 2; critic.md readers lines; dispatch.py READER_ROOTS; mechanisms.json costs; test_carry.py; owner-words W-518PKP. r2: the review whole; the rulings whole (R1-R9); pointer spec r1 (revision block, sections 1-2, d1, E action keys); part3 C3-2 table rows; test-data spec cell lines, test-doubles F3 line, impact-analysis F5 line; check-selection "two Thens" line; PRINCIPLES P32. Greps: craft-pages.yaml for `read_when|"actions"` (0: the pointer's N1 not landed on this base); levels OLDs (one line each); part3 `| plan |`, `| tests |` rows (one each). Not run (no shell): wc -c, git, the witness, universality.py.
