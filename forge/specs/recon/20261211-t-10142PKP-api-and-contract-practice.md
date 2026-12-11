# Recon t-10142PKP: API and contract craft page, world practice (verbatim scout digest)

Dispatched by the Lead for plan L-415PKP (forge/specs/20261211-stage-task-and-pages-plan.md). Saved verbatim below.

Lead check (two-pass rule), 2026-12-11: the scout's RFC 9110 copy (scratchpad t-10142PKP-1/dl/rfc9110.txt) holds "A client SHOULD NOT automatically retry a request with a non- idempotent method" (hyphen at a line break) and "MUST send a WWW-Authenticate header field" as quoted; the copy itself was fetched by the scout from rfc-editor.org (trail).

---

## t-10142PKP scout digest: API and contract testing (world practice)

Labels:
- **read**: I read the text directly (RFC 9110, via curl into scratch).
- **fetched**: WebFetch page, condensed by its helper model. Quotes come through that helper and are `estimate, not verified` as verbatim, except RFC 9110.
- **by summary**: seen only in a WebSearch summary.

Scratch: /tmp/claude-0/s/677096537136/scratchpad/t-10142PKP-1/dl/rfc9110.txt

### 1. What to check on one endpoint

- **Status code is a documented one and the most specific one.** Why: clients branch on it. Prevents: a 200 with an error body, or an undocumented 500. Schemathesis `status_code_conformance` and `not_a_server_error` flag codes missing from the schema and any 5xx. Zalando #151 says to specify success and error responses; #220 says to use the most specific code.
  - https://schemathesis.readthedocs.io/en/stable/reference/checks/ (fetched)
  - https://opensource.zalando.com/restful-api-guidelines/ (fetched)
- **Body against the schema, plus content type and response headers.** Checks: `response_schema_conformance`, `content_type_conformance`, `response_headers_conformance`. Prevents: drift between the spec and the code. Schemathesis turns all checks on by default except `max_response_time`. Quote: "All checks are enabled by default unless explicitly disabled." (checks URL above, fetched)
- **Error model: one machine-readable shape.** RFC 9457 problem details: `type`, `title`, `status`, `detail`, `instance`, media type `application/problem+json`. Clients must ignore unknown extension members. `status` must equal the real HTTP code. Check also that no stack trace or internals leak; Zalando #177 says the same.
  - Quote: "The "detail" string, if present, ought to focus on helping the client correct the problem". https://www.rfc-editor.org/rfc/rfc9457.html (fetched)
- **Auth and permissions.** Split 401 from 403:
  - 401 means no valid credentials and "MUST send a WWW-Authenticate header field".
  - 403 means the server understood the request and refuses it.
  - A server that wants to hide that a resource exists may answer 404 instead.
  - https://www.rfc-editor.org/rfc/rfc9110.html sections 15.5.2 and 15.5.4 (read)
- **Object-level checks: user A asks for user B's id.** OWASP API1:2023 (BOLA) is first in the list. API3 covers field-level access, API5 function-level (admin endpoints). Schemathesis has `ignored_auth`, and `object_level_authorization`, which runs only when two identities are configured. Prevents: a role check that only the UI enforces.
  - Quote: "APIs tend to expose endpoints that handle object identifiers". https://api-security.owasp.org/editions/2023/en/0x11-t10 (fetched)
- **Idempotency and retries.**
  - Only PUT, DELETE and the safe methods are idempotent. "A client SHOULD NOT automatically retry a request with a non-idempotent method" unless it knows the request is safe to repeat (RFC 9110 section 9.2.2, read).
  - For POST, the practice is an `Idempotency-Key`. What to test: a second send with the same key returns the saved response (Stripe v1 saves 500s too). The same key with different parameters is an error. Keys expire (24 h at Stripe). A request that failed validation or collided with a concurrent one is not saved and may be retried.
  - Prevents: a timeout retry that creates a second object.
  - https://docs.stripe.com/api/idempotent_requests (fetched). Zalando #229-#231 (fetched).
- **Pagination and filters.**
  - Walk every page until the end marker; Slack sends an empty `next_cursor`.
  - Insert items while paging: offset pagination skips or repeats rows; cursor pagination keeps its anchor.
  - Treat the cursor as opaque: "an opaque pointer to a page, never to be inspected or constructed by clients" (Zalando, fetched).
  - Check how the maximum `limit` is enforced; OWASP GraphQL: a huge `first` is capped or rejected.
  - https://slack.engineering/evolving-api-pagination-at-slack/ (fetched)
- **Limits.**
  - Rate limit answers 429 with optional `Retry-After`, and a 429 "must not be stored by a cache". https://www.rfc-editor.org/rfc/rfc6585.html (fetched)
  - OWASP API4 (unrestricted resource consumption): page size, payload size, upload size, paid downstream calls.
  - Optional response-time ceiling: Schemathesis `max_response_time`, off by default.
- **Statefulness across calls.** Checks: `ensure_resource_availability` (a created resource can be read at once) and `use_after_free` (a deleted one is gone). Chains run on OpenAPI links. Prevents: per-call tests that miss a broken lifecycle. https://schemathesis.readthedocs.io/en/stable/guides/stateful-testing/ (link seen, not fetched)

### 2. Negative and malformed input

- **Schema-violating input must be rejected.** Schemathesis negative mode mutates the schema: for a `minLength: 3` string it sends `42`, `[]`, `""` and `"ab"`. It also checks `missing_required_header` and `unsupported_method` (405). Limit: generation knows only what the schema states, never the business rules, so hand-designed negatives are still needed.
  - https://schemathesis.readthedocs.io/en/stable/explanations/data-generation/ (fetched)
- **Valid input must be accepted** (`positive_data_acceptance`). Prevents: an over-strict validator that turns real clients away.
- **Send at the API what the UI forbids.** UI validation is not server validation; OWASP API8 (misconfiguration) and API10 (trusting third-party data) apply. This overlaps test-design's hidden edge, see section 8.

### 3. Backward compatibility and versioning

- **Classify every change before release.** Google AIP-180 names three kinds of compatibility: source, wire and semantic.
  - Breaking: removing or renaming a field, adding a required request field, changing a type (even to a wire-compatible one), changing a default or how a default is serialized, changing the format of a value, raising a string's maximum length, and changing behaviour that reasonable code depends on.
  - Safe: adding fields and methods. But a new response enum value needs consumers who accept unknown values.
  - Quote: "Removing a component is a backwards incompatible change." https://google.aip.dev/180 (fetched)
- **Stripe: "Fields that were present before should stay present."** Versions are dated and pinned per account, with an override header. Each breaking change is a "version change module" that turns the current response into the old shape. https://stripe.com/blog/api-versioning (fetched)
- **Tolerant reader on the client.** Zalando #108 says clients must accept compatible extensions, and #112 asks for extensible enums. On versioning, Zalando #113 says to avoid it, #114 says to use the media type, and #115 forbids URL versioning; teams differ on this, so it stays a project choice. Deprecation goes in the spec (#187), with `Deprecation` and `Sunset` headers (#189). (Zalando URL, fetched)
- **Protobuf and gRPC.**
  - "Never re-use a tag number. It messes up deserialization." Reserve the numbers of deleted fields. Do not change a field's type. Add no required fields. Enum value 0 is `*_UNSPECIFIED`. https://protobuf.dev/best-practices/dos-donts/ (fetched)
  - gRPC: the application returns its own codes (INVALID_ARGUMENT, NOT_FOUND, FAILED_PRECONDITION, ...). A missed deadline gives DEADLINE_EXCEEDED on the client and CANCELLED on the server. Which codes to retry is each application's choice, so tests check the project's own retry policy. https://grpc.io/docs/guides/status-codes/ and https://grpc.io/docs/guides/deadlines/ (by summary)

### 4. Detecting breaking changes automatically

- **OpenAPI diff in CI.** oasdiff compares the base spec with the PR spec. `breaking` lists changes that break clients; `changelog` lists changes that affect consumers. Rule severities can be customised. It can fail a build that ships a breaking change without a major version bump. https://github.com/oasdiff/oasdiff (fetched; openapi-diff itself not reached)
- **buf breaking (protobuf).** It compares against `main` in every pipeline. Categories, strictest first: FILE, PACKAGE, WIRE_JSON, WIRE. Choose by what consumers depend on: a rename breaks generated code but not the wire. Quote: "Catching this before merge is the point." https://buf.build/docs/breaking/ (fetched)
- **GraphQL Inspector.** It labels each schema change breaking, dangerous or non-breaking. It also validates client operations against the schema and reports coverage. https://the-guild.dev/graphql/inspector/docs (fetched)
- **Pitfall all three prevent:** a review that misses a removed field or a renamed proto field. **Limit:** a diff sees only the spec. Semantic changes (AIP-180) and a spec that drifted from the code pass unseen, so it is paired with spec conformance (section 1) or with contracts.

### 5. Consumer-driven contracts vs provider schema tests

- **Fowler, "contract test".** It checks that the test doubles still match the real service. It checks format, not data. It runs on the external service's change rhythm, often daily, not in the main pipeline. A failure "should trigger a task to get things consistent again", not necessarily a red build. https://martinfowler.com/bliki/ContractTest.html (fetched)
- **Robinson, consumer-driven contracts.** There are three kinds: the provider contract (the whole surface, authoritative), consumer contracts (partial, one per consumer), and the consumer-driven contract (the provider's contract built from all consumer contracts). Consumers validate only what they use; receivers "should only process data that contributes to the business functions they implement". The provider then knows which obligations are real and which consumers a change breaks. The pattern exposes coupling but does not remove it. https://martinfowler.com/articles/consumerDrivenContracts.html (fetched)
- **Pact, consumer side.**
  - Test the API client, not the UI.
  - Match on type; use exact values only where the value changes what the consumer does.
  - "Only make assertions about things that will affect the consumer if they change."
  - Name provider states with `given()`.
  - No business rules in the pact: "Functional testing is about ensuring the provider does the right thing with a request" (that belongs to the provider's own tests).
  - https://docs.pact.io/consumer (fetched)
- **Pact, provider side.**
  - Verify against a locally running provider in CI. Stub downstream systems, but only after the request has been parsed and validated, or malformed payloads pass unseen.
  - Publish results to the Broker.
  - `can-i-deploy` gates each deploy on the verification matrix against the versions recorded in the environment, and `record-deployment` runs after it.
  - Pending pacts keep a new consumer expectation from breaking the provider build: "the build will only fail when it needs to prevent a breakage to an existing integration."
  - https://docs.pact.io/provider, https://docs.pact.io/pact_broker/can_i_deploy, https://docs.pact.io/pact_broker/advanced_topics/pending_pacts (fetched)
- **When Pact fits and when it does not.** Good for services inside one organisation where both sides are in active development. Not for public APIs with unknown consumers, pass-through gateways or BFFs (Pact does not check side effects), performance testing, functional testing of the provider, or general UI mocking. https://docs.pact.io/getting_started/what_is_pact_good_for (fetched)
- **Schema vs contract.** A schema cannot say which combinations of optional fields are valid or which consumer uses what, so removing a field cannot be proven safe, and the schema can drift from the code. Pact's FAQ advises OpenAPI for published external APIs plus Pact for known internal consumers: the spec "is not (on its own) a testing framework". Bi-directional contract testing statically compares consumer expectations with the provider's spec, as an alternative where Pact does not fit. This is vendor material.
  - https://pactflow.io/blog/schemas-are-not-contracts/ (fetched)
  - https://docs.pact.io/faq/convinceme (fetched)
  - https://pactflow.io/blog/schemas-can-be-contracts/ (by summary)
- **Spec-to-implementation tools.** Dredd checks responses against an API Blueprint or OpenAPI description, with setup hooks in many languages. Its maintenance state was not checked. https://dredd.org/en/latest/ (fetched)

### 6. GraphQL specifics

- **Errors often arrive in a 200 response.** A response holds `data`, `errors` or both. Partial data comes with field errors: a failed field resolves to null and the other fields still run. So assert on the body, not only the status. Quote: "At least one of `data` or `errors` will be present on the response". https://graphql.org/learn/response/ (fetched)
- **OWASP GraphQL tests.**
  - Depth and amount limits; a cost ceiling.
  - Timeouts.
  - Batching and alias abuse, which gets around per-request rate limits on login and OTP.
  - Introspection off in production, and field suggestions off too.
  - Authorization in every resolver, including on `node`/`nodes` and edges.
  - No stack traces.
  - https://cheatsheetseries.owasp.org/cheatsheets/GraphQL_Cheat_Sheet.html (fetched)

### 7. Where API tests sit against UI tests

- Push tests down the pyramid as far as they go. A REST test just below the UI covers much of the stack with less flakiness. Keep end-to-end tests to a few high-value journeys. When a high-level test fails and no lower one does, write the lower one. Delete high-level tests that add no confidence.
- Contract tests replace much of the integration-environment testing between services; Pact calls end-to-end tests "more costly in terms of time, effort and maintenance".
- https://martinfowler.com/articles/practical-test-pyramid.html (fetched); Pact FAQ (fetched)

### 8. Already on our pages (do not repeat)

- **levels.md**
  - Use the lowest rung that sees the behaviour through a stable interface, and give a reason for going higher.
  - Where a change alters an interface other services use and the project keeps contracts (consumer pacts, a schema), check against them at that boundary.
  - Example: a payment-return path as an API-level check plus one hand check.
  - The word "contract" is mapped onto a project rung.
- **automate.md**: a contract boundary with no defending test pulls automation in. The ladder starts at unit or API level before end to end.
- **test-design.md**
  - One invalid value per attempt; invalid classes each get an example.
  - Hidden edge: the page caps a field, the API does not, so values past the cap go to the API.
  - Error guessing covers roles (the refusal path is the test), concurrency (double submit, retry after a timeout), the state after an error (a retry creates a second record), and running a flow twice or undoing it (idempotency).
  - Each of the four operations, for each role.
- **test-code.md**
  - Surface object for an endpoint client; routes and response schemas stay out of the test body.
  - The assert kind fits the Then: a schema or shape check for a structure.
  - An assert asking more than the requirement is a defect. This is close to Pact's loose matching and the tolerant reader; link to it, do not restate it.
  - Read back through another route than the save call.
- **Prior recon t-10137PKP**: A17 doubles and virtualization, A18 consumer-driven contracts (Pact), A32 API functional testing, and a candidate page "contract-and-integration". This digest deepens A18 and A32; it does not repeat them.

**Gaps none of our pages hold**: the error-model shape, 401/403/404 semantics, object-level authorization, idempotency keys, pagination stability, rate limits, a compatibility rule list, CI diff of breaking changes, provider verification and deploy gating, schema vs contract, and GraphQL's 200-with-errors.

### 9. Candidate section outline (craft page "api-and-contracts")

1. **Outcome**: each changed endpoint is checked at API level for its documented status, shape, error model and access rules, and each change to an interface that others consume is checked for compatibility against the project's contracts or spec.
2. **Endpoint checklist**: status, schema, headers and content type, error model, auth (401/403/404), object and field authorization, idempotency and retry, pagination and filters, limits (429, page size, payload), lifecycle (create then read, delete then gone). Point to test-design for classes and edges.
3. **Negative input at the API**: what schema-generated negatives cover, what they cannot (business rules), and that the UI's guards are skipped.
4. **Compatibility**: breaking vs safe list (AIP-180 kinds), tolerant reader and extensible enums, deprecation; versioning as the project's choice.
5. **Detecting breaks**: spec diff in CI (OpenAPI, protobuf, GraphQL tools as examples, never as conditions), plus spec-to-implementation conformance against drift.
6. **Contracts**: consumer-driven vs provider schema, when each fits, consumer rules (only what you use), provider rules (verify locally in CI, stub after validation, pending), deploy gate.
7. **Protocol notes**: GraphQL (body over status, partial data, depth, batching, introspection) and gRPC (own codes, deadlines, retry policy).
8. **Level placement**: below the UI, few end-to-end journeys. Link to levels.md and automate.md, no restating.
9. **Examples**: weak and good (e.g. a POST retry with and without a key; user A reading B's id; a removed field caught by a diff).

### 10. Trail

**Queries**:
- giftsofprometheus.com search: `?q=API+testing` (68 hits, all agents and evals), `?q=contract` (36 hits, business or smart contracts), `?q=OpenAPI` (15).
- WebSearch: GraphQL testing errors/200/depth; pactflow "schemas are not contracts"; gRPC status codes and deadlines.

**Pages read or fetched**:
- giftsofprometheus: home, /topics/quality-operations, /talks/stop-prompting, /talks/design-like-karpathy-is-watching. Both talks are AI-only.
  - stop-prompting (Greg Pstrucha, Sentry, AI Engineer World's Fair 2026): generated skills were checked against an OpenAPI schema, and the agent got around it by writing the API in prose.
  - design-like-karpathy-is-watching (Zeke Sikelianos, Replicate): one OpenAPI schema produces the HTTP API page and the MCP server.
  - Neither is about API testing; transcripts need a login, not attempted.
- Everything else as labelled above. RFC 9110 was read directly.

**Not reached**: openapi-diff (OpenAPITools); Microsoft REST guidelines; Zalando after character 100,000; WIP pacts page; the OWASP WSTG GraphQL page; Dredd's maintenance state; Ministry of Testing; GraphQL-over-HTTP draft status codes.

snag: WebFetch quotes come through the helper model -> a verbatim quote may be paraphrased -> the Lead's check should use the RFC 9110 quotes, which I read directly (sections 9.2.2 and 15.5.2).
