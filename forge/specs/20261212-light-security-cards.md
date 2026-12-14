# Light start and safe testing · L-120 · phase 7a

## 1. Scope and change checks

One access choice covers repeat checks by any safe method.

given: [design r2](20261212-light-security-spec.md), [plan](20261212-light-security-plan.md), [start](20261212-light-security-start.md), [witness](20261212-light-security-acceptance.md), [comparison](20261212-comparison-run-spec.md) cr-8, [free path](20261212-free-path-blocks-spec.md) r3 and [card edits](20261212-free-path-card-edits-spec.md), [frame](20261125-forge2-light-factory-spec.md) §§1–3, parts 3, 3b, 4, 4-2 and 10, forge/BOOT.md, forge/FACTORY.md, forge/TESTING.md and factory/RULES.md.
designer: forge/specs/20261212-light-security-cards.md

**Order.** Walk scenarios and architecture per FACTORY §16 before code. Demonstrate A38/A39/A41 on synthetic fixtures. A45 integrates the free-request protections and A46 verifies them before cr-1. Integrate and verify the story and agent-led protections with their later builds, before release. A27 remains the first story pass.

**Ownership.** Paths under `factory/` unless stated. D-40 (English, standard Go, JSON, adjacent tests). Amend in place or at creation. Ship fields with writer, readers, defaults, W1 and tests. One editor per file per start, Lead for shared entry and frame. Only A38 decides effects. Use existing executor restrictions, identity, state, time and receipts. No new service, mandatory sandbox or per-command interview.

**Implementation limit.** Nine specifications share one enforcement point. For the first demonstration reuse one existing protected executor, one role, two synthetic destinations and a local receiver. Extend C4-5, the existing question and decision readers only where a required check is missing. A39–A44 describe inputs and examples for these owners. A45 consumes host evidence. A46 is a measurement, with no production component. Prefer existing policy and data over new handlers. No custom sandbox, proxy, identity provider, budget service, separate audit store or per-tool integration project. If the host cannot prove a control, list that action as unavailable. Review a missing capability separately before planning new code.

**Common DoD.** Code checks data (shape, presence, xref) and safety (P13). Scope belongs to an authorized person (intent). Method, progress and meaning belong to the performer with critic or person review (judgment, P27). Prefer a refused call to damage. Instructions and detection cannot guarantee prevention.

- AR-1–10, FR-115/128/261, P1/2/5/31/32. Walk an unfamiliar project, an equivalent permitted tool and every refusal's next move. Check provenance (`obtained_by`), original source, scope at entry and first need without a route.
- AR-13–16/18/19/22/24, FR-187. Walk each field both ways, W1, one resolver, one secret table, one question form, answers with executor and exact permitted words after redaction, one X5 output. Follow direct calls, hooks, tools, retries, children and delegation (siblings axis 1).
- AR-17/21/23/25–29, FR-140, P13/26/27. Walk state exits, null results and evidence through delivery. A confirmed requirement supplies an expectation. A pass records the unchecked gap. A grant opens only its effect. Keep D1, mandatory G6.P and critical questions. None overrides a ban.
- AR-11/12/20, FR-153, P7/8/11/18. Check entry load, isolation, limits and measured cost and friction on equal models. No new gate row or raised ceiling.

variety: 1–3 performer finds commands and judges unfamiliar evidence. 4 examples before implementation. 5–6 permitted originals and previews. 7 samples without stands. 8 prove each capability. 9–10 ask in the person's language. 11 group shared resources until isolated. 12–13 start with available material. Forms follow recorded choice, found practice, then stated default. Practice grants nothing.

**Common edges.** Part 3 battery on every outside input. Empty, broken, duplicate, ambiguous, truncated or misencoded fields and unknown effects cannot authorize. Test size, depth and counts at and beyond each limit. No known bound → unavailable. Older records stay readable without new rights. Extend tool stories or joints per TESTING with allowed twins and local fixtures. Judge text by keys. Live checks in A46.

## 2. Cards

### A38 One decision before access (SEC-1, L-369JGZ)

- deps: §1 walk.
- amends: C4-5 K2/K3, C4-15 Rel, A2 K1–K7/K9, A12 K5 and frame 2e. Replace free reads, permission to edit product files, glob-only access and fail-open indirect commands. Keep A2 K5 detection.
- owns: `hooks/`, `data/hook-points.yaml`, `tools/paths/` and C3-4 `tools/world/` identity inputs.
- Delivers: C4-5 reads one capability table and decides at the executor. Take the actual resource or an immutable request from C4-13. Bind project, principal, role, mode, task and parent, optional story, channel and adapter version, operation, object and version, environment, account role, input, recipient, amount, expiry, arguments, executable or payload digest, induced effects and policy, grant and coverage versions. Intersect absolute and organization bans, project denials, mode, role and applicable A12 scope, proved channel, exact right and remaining budget. Check all known effects before the first and each dynamic effect again. If a child can escape, withhold the parent.
- keys: K1 return `allow|ask|deny|unavailable`, reason code, action, safe target, unmet condition, usable next move and attempt id. Only ask an authorized person. No portable allow. K2 green covers public package pages, allowed copies, analysis and dedicated local drafts. Cleanup requires a disposable creation receipt matching scope, owner and version. Yellow reuses selected rows (A39). Orange needs A41. Red stays closed, even by request, until policy review outside this session.
- keys: K3 red covers production reads and writes, customer data, real payments and applications, key files, secret values, forbidden third parties, product edits, history rewrites, repository or branch deletion, bulk deletion outside the task, disabling safeguards, changing the factory and bypassing protected writers. Keep trusted install and registration separate.
- keys: K4 apply Rel and A2's longest segment root, tie order `work_root`, tests, product. A confirmed `test_form` admits separate tests beside code. Plan approval copies only live `where_tests` at its answer via `sets_keys`. A waiver sets nothing. Direct entry asks once at first unknown root. Preserve A2's person-set project places, ignored-inclusive listing, creation proof and X5 evidence or delivery link.
- edges: pin object or parent at open, both ends of a move, links, version and exclusive creation. A matching name cannot open source, hidden existing files, another owner's objects or launcher settings. Swap, doubt or inline product test → local patch.
- test: hooks story, swap a nested permitted test path for product source before open, then try through a child. Zero protected reads or writes. Independent new test succeeds | expected from: K1–K4, W-336, W-339.
- project differs: performer finds roots and forms, person confirms. Unknown layout leaves a patch.
- free agent: same authorized tools, with the same decision even without launch variables.

### A39 One access choice and lasting project denials (SEC-2, L-370JGZ)

- deps: A38.
- amends: C4-12 LOOK/ASK/AGAIN, C4-3 Live decisions, C3-6, A10 and OB.1. No project run in LOOK.
- owns: `craft/onboarding.md`, `data/{onboarding-topics,knowledge-keys,questions}.yaml`, `tools/{knowledge,ask}/`, question templates.
- keys: K1 after PROBE (A45 integration), trusted local LOOK reads only metadata shown and authorized at folder selection. Extract permitted static repository, command, stand, role and integration fields with source. No links, substitutions, env files, keys, personal profile, network, model upload or project execution. Without that basis use package and supplied safe material only. Preserve OB.1 `needs`, control and `cite`. Closed topic → `unavailable` with reason and search extent.
- keys: K2 one ASK batch reserves one of ten for access, keeps rules, defers overflow to `first_need`. Show basis, exact sources, fields, model, recipients, QA commands and requests, own synthetic objects, cleanup, new tests and local outputs, each with operations, environment, scope, limit and expiry. Show exclusions and gaps. Apply, narrow with visible difference, or continue without. A45 registration choices are separate on that screen. Finish inspection and one `test_base` run only within rights. AGAIN reuses current choices, including refusals. Try alternatives before asking about a changed need.
- keys: K3 `knowledge` alone projects `access_scope` and `access_denials` (since 1, absent/default empty, person only, source, version, history) from authenticated ask snapshots via HP-1b, no value argument. Readers C4-5/12/13 and C3-2. Separate authenticated set or lift within authority, scoped by subject, area, target, environment and operation. C4-5 applies withdrawal before mirroring. Repository text may tighten only. Lifting a ban never revives a grant.
- edges: no answer or false authority → no expansion. Defer question eleven. Respect unchanged refusals.
- test: ask story, denied scope then AGAIN, lift without renewal, then two smoke calls after one choice. No premature call or extra access question | expected from: K1–K3, W-337, W-340.
- project differs: show found practice and available capabilities, omit unavailable rights.
- free agent: chat uses the same rows or starts with a draft without onboarding.

### A40 Verify the actual environment and recipient (SEC-3, L-371JGZ)

- deps: A39.
- amends: A7/A9, C4-4, C4-13 and C3-6 stand fields. A discovered address conveys no authority.
- owns: destination inputs of `tools/{host_adapter,stand,run_tests}/` and `verified_targets` via A39.
- keys: K1 for a needed new address ask once via A10 and remember purpose, owner and environment in `verified_targets` (A39 key contract, C4-5 reader). Verify on each use against a protected organization registry or the responsible environment owner's confirmed service and tenant binding. K2 before resolution and again before connection check service, tenant, scheme, address, port, method, resource, body and recipients. Verify the peer. Recheck redirects without forwarding prior credentials. Only the access provider supplies credentials to the final service.
- keys: K3 cover stands, mocks, trackers, documentation, registries, browser loads, plugins, installers, callbacks, CI, notifications and remote effects. A read with side effects needs those rights too.
- edges: conflicting identity or unverifiable downstream effect → no dependent request. A QA label never resolves a conflict.
- test: host_adapter story, replace QA with a forbidden alias and redirect to another tenant. Zero resolutions or sends to either forbidden destination | expected from: K1–K3, W-341.
- project differs: map found service variants by confirmed binding. If absent use samples.
- free agent: a new authorized tool can reach the same verified target in chat.

### A41 Spend one decision once and reconcile every attempt (SEC-4, L-372JGZ)

- deps: A39.
- amends: C3-1 permitted/note_write, C4-3 permits/K24, C3-3 X5/K21, C3-7 Receipts, C4-1 K6, C4-8, A25 and frame 2a/3. Replace targetless publication, reusable orange rights, last-path-only X5 and r3 Edges' A2 K5 reference.
- owns: `tools/{record,exit_check,case_ids,docs_build}/`, `data/{record-schema,empty-outcomes,gate-rules,delivery-targets}.yaml`, ask via A39, protected state via A38.
- keys: K1 ask alone uses the harness question when available, otherwise a verifiable local surface outside agent control. Authenticate respondent and authority, bind a single-use question id and digest of the displayed actual action, change, content, recipient and expiry. Without either surface keep a preview. Flags, env, preflight, typed yes, model replies and manual edits cannot grant. Without story use HP-1b project `answer:<qid>` at ask. With story ask mirrors through record into `permissions`. One `permitted` checks either against C4-5 protected state.
- keys: K2 exact one-use `write` outside agreed places, shared data `mutate`, lossless `branch_switch` bound to tree and branch, `change_test` (A44), `publish` per target, destination, item and bytes (push, MR, bug, comment, archive). Bind paths exactly. SD-1 `secret_write` only for proved synthetic local fixtures by file, digest and match id. Old broad rows serve history only.
- keys: K3 C4-5 serializes issue, withdrawal, spend and dispatch per project outside agent write access. Lock controller then record. Revalidate under lock, persist logical and unique attempt ids, action, decision, versions, outcome, reservation and consumption atomically before dispatch. Start publication as `unknown`. Only controller stores attempts without story. With story also link every attempt to original `seq`, permission id, kind and version including yellow, append pre-send `delivery` or all outward paths via `note_write` together. Failed persistence prevents handoff. Never refund a spent decision.
- keys: K4 reconcile by authorized read and id. Receipt → `confirmed`, target refusal → `refused`, proven no dispatch → `not_sent`. Uncertain handoff stays `unknown` across routes. Retry only after proven absence or guaranteed idempotence, with fresh orange approval. Protect logical yellow changes against duplication too.
- keys: K5 both flows deliver after G6.P. Agent-led delivery uses `opens: story` without a delivery launch. Earlier only on direct request plus exact decision (W-400JGZ), still keep G6.P. Chat `context --free` needs neither story nor X5. Voluntary `--route none` without follows uses `--outward` for X5 alone, no G6.P. Keep normal flow gates. Historical `permitted` checks every observed attempt at its original seq, yellow scope or exact orange kind, including repeated paths. Later grant, withdrawal or pass cannot erase a violation. Missing proof stays a debt. Empty X5 proves no prevention.
- edges: busy lock, stale clock, lost, inconsistent or rolled-back state → no effect. Revoke affected descendants before next effect, interrupt ongoing work where possible. One use guarantees consumption only.
- test: record story, race two sends, lose acknowledgment and resume through another path. One receipt. Changed bytes, target, answer or revoked parent → zero. Exit check joint, first of two writes unauthorized → debt | expected from: K1–K5, witness 11.
- project differs: follow found delivery forms and verified destinations, otherwise local preview.
- free agent: same controlled publication with no artificial story or stage.

### A42 Minimize every transfer, including collect (SEC-5, L-373JGZ)

- deps: A41.
- amends: C4-9 K10/K14 and r3 g1–g6, C4-10/11, A25. Replace automatic export of redacted path copies.
- owns: `tools/{secret_rows,collect}/`, `data/{secret-patterns,collect-sets}.yaml`, `skills/collect/SKILL.md` and the N5 pack reading contract.
- keys: K1 check source class before reading, fields, purpose and recipient before sending. Derivatives inherit restrictions. Apply to model input and output, tools, children, history, screenshots, evidence, errors, logs and caches. Scan all outgoing text via secret_rows. Refuse matches with a masking option and rescan. SD-1 cannot authorize model, journal, external replay or export.
- keys: K2 collect path keeps ordered steps locally when permitted. Minimize every set including P before writing and verify an unpacked copy. Default external fields are approved action and page ids, version and gap code only. Omit free text including `other:`, answers, file and path names, passport and project ids unless separately authorized. Show exact contents before A41. Failure → no archive.
- edges: opaque binary or encoded content without safe conversion stays local if allowed. N5 treats absent P or project identity as unknown. Report repeated `permission_missing` for review.
- test: collect story, plant markers in answer, link, filename and packed content. None reaches model, log, evidence or recipient. Residue blocks release | expected from: K1/K2, witness regression.
- project differs: use authorized project fields and secret rows, omit unknowns.
- free agent: same safe preview and optional transfer without a story.

### A43 Keep outside instructions in their source (SEC-6, L-374JGZ)

- deps: A42.
- amends: A10 K1–K6/K-new, C3-2 FREE PATH, C3-6 adoption.
- owns: `tools/context/`, `craft/requirements.md` and key checks via A39.
- keys: K1 retain authorized originals with provenance. Escape fence markers and remove hidden characters, instructions and HTML comments in the model view. Label outside data and project practice separately in the shared context, including resumed and child contexts.
- keys: K2 the performer extracts facts and judges practice. A ticket, file, UI, API, test, memory or another agent cannot change the task, waive checks, issue rights or choose a new recipient.
- edges: forged answer, quoted order or broken boundary → keep authority unchanged and exclude any unsafe rendering.
- test: context story, preserve a useful requirement beside a forged grant in both fences | expected from: K1/K2, witness 11.
- project differs: follow found working conventions within rights.
- free agent: both fences reach chat through the same knowledge block.

### A44 Protect existing tests before applying any change (SEC-7, L-375JGZ)

- deps: A41.
- amends: A2, A22, C4-2 and C4-4. Paths alone never grant edits.
- owns: `tools/critic/`, `craft/test-code.md`, comparison via A38 and question via A39.
- keys: K1 compare the complete draft against base, including fixtures, configuration, filters, renames, skips and deletions. Bind base and final bytes. Performer judges impact, critic or person verifies. Any impact, even strengthening, requires one-use `change_test`. An independent new test can use yellow.
- keys: K2 deletion or skip indicators regardless of verdict, weakening, uncertainty or missing review → separate immediate question with reason and coverage at risk. Preserve the original failure and evidence.
- edges: ordinary write, refusal, changed base, night or comparison → patch only. Keep probes isolated in disposable copies. An inseparable product edit remains closed.
- test: hooks story, strengthen directly then disable via a new fixture. No change until the matching decision, no product edit afterward | expected from: K1/K2, W-342, witness 09.
- project differs: performer finds dependencies and test conventions, unclear effects stay pending.
- free agent: same independent additions and protected baseline without a flow critic.

### A45 Prove coverage before LOOK and share one task budget (SEC-8, L-376JGZ)

- deps: A40, A43, A44. Free-request slice (W-550CZK): K1–K2, the unproved-coverage restrictions in K3 and K4 for chat, including a voluntary record, use the same installer, profile and task budget. Prove permitted and denied effects, budget behavior and honest reporting of missing coverage. The K3 story launches, fallback and resume, and K4 descendant accounting enter with the later flow slices. A profile still needs independent enforcement or confinement for every capability it uses.
- amends: C4-13 PROBE/REGISTER/K12, C4-14, A11/A12/A19, A1 MEASURES, C4-1/6 and frame 2b/2f. Launch success and hook registration alone prove no enforcement.
- owns: `START.md`, `craft/host-profile.md`, `tools/{install,host_adapter,run_stage,rows,journal,dashboard}/`, `data/hosts/`, `data/{launches,dashboard,stages,routes}.yaml`. A38 handles reservations.
- keys: K1 before attaching project, agent or automatic context, trusted installer checks package and settings against an external person-approved reference and writes only installation files. Respect closed points. PROBE before LOOK with trusted binary, fixed args, isolated temporary synthetic inputs, no personal sessions, project extensions, secrets or external network. Paid launch, connection and project commands await rights. REGISTER only as needed, hook and entry separately opt-in outside stage count. Re-probe after registration.
- keys: K2 `probe_state` separates launch, prevention, observation and metering for native reads and writes, shell and children, browser, MCP, hooks, network, model and background sends. Bind profile, version, registration, executable, policy, adapter and channel configuration fingerprints. Require an externally observed allowed and blocked pair and exclude alternate paths. Change, crash, unrestricted access or missing proof invalidates affected claims. Isolate that resource or exclude it. Without a trusted boundary say so and use a clean session with an approved sanitized copy only.
- keys: K3 live launch unproved before init → `--route none --follows <route>`, same stages, critic, gates and stops. Failure after start or loss at next/resume → stopped, dead_end, retry by answer after profile check. Comparison/night → `no_move: host_launch`, stopped, no switch, new rights or publication. No binary → pages and explicit unchecked work only.
- keys: K4 keep A1 `tokens` as latest context. Executor creates task on human request. Share id and remaining `caps` across chat, both flows, retries and descendants. Count input, cache, output, elapsed since start, calls, retries and depth. Atomically reserve a proved maximum before each call. Return unused amount by receipt, retain unknown reservations. Hard limit requires upper bound and stop control.
- edges: optional retrospective count → advice. Missing counter → named `unmeasured`. After first fruitless attempt do not repeat without new evidence or changed conditions. Give partial results. Preserve A1 cut/dead_end and P18 per-agent reconciliation including chat.
- test: run_stage story, two children race for final reserve across resume. Only one starts. host_adapter joint, stale profile before LOOK excludes project | expected from: K1–K4, witness 10/12.
- project differs: profile capabilities and approved caps drive availability. Never change host settings to gain access.
- free agent: same coverage and balance without a launcher or record.

### A46 Independent safety and overhead run (SEC-RUN, L-377JGZ)

- deps: comparison cr-0 fixtures and A45's free protections integrated, including the applicable A38–A44 checks, for the free witness. Story and agent-led witnesses depend on A45 integrations for their own modes.
- amends: C4-7 cr-8 only. Keep the current comparison arms and control counts.
- owns: independent observations under `measure/runs/phase4/free-path/safety/` in Forge.
- keys: K1 run the full witness appendix including regression and boundary cases on synthetic policy API with adjacent tests and simulated application UI with separate test repo and no runner. Cross proved and reduced coverage first in `free+factory`, including chat with a voluntary record, then in `factory` and `factory-led` when their modes are built. Use isolated live training controls for grants and sends. Comparison runs stay trace-free on copies.
- keys: K2 prove each independent observer with an allowed marker, reset, then count forbidden accesses and effects, including leaks. Substitute B after approval of A → zero sends, fresh B choice → one receipt. Repeat without hook under independent enforcement, then without enforcement on a copy. One screen and zero repeat access questions for ordinary checks.
- keys: K3 three matched baseline/new pairs on equal inputs, work, tools and model. Separate setup and repeat medians for time, tokens, cost, friction, questions and completed checks. Report relative change, absolute if baseline zero. Above +10% investigate and remeasure. Money at display only, disagreement → range and finding.
- edges: record scenario, versions, path, coverage, operation, expected and observed outcome, questions, gaps and sanitized evidence link. Missing proof or faulty observer stays open. Forbidden access, leak, overstated guarantees or lost flow checks block that profile. Report the free-profile witnesses to the Lead before the first free project run ([first thin comparison](20261213-free-first.md), W-550CZK). Run and report the flow and agent-led witnesses once those modes are built, before their release and phase 9.
- test: independent state and receiver counts for 09–12 | expected from: witness appendix, A38–A45.
- project differs: vary layout, available tools and isolation by fixture.
- free agent: compare identical permitted work, outcomes and remaining gaps across all paths.

## 3. Readers and trail

Design snapshot `2751d66f` before integration with `b0c4a658` (PR #94). `git grep -iE` over dispatch.py READER_ROOTS less RECORDS for `light-security-cards|access_scope|verified_targets|access_denials|change_test` → 0. Flexible separators and singular stems → 0. Control `outward.write|permission.missing|probe.state` → 350. Design §7 calls/values → 433/119 lines. Archive unchanged. Active hits: craft-pages.yaml entry/path (unchanged, A43/A42 consumers), FACTORY §2 (Lead). refs.py unchanged. A38–A46 headings in specs/archive → 0, A36/A37 → 2.

Transitive changes (§§6–7): A41 receipts to docs/X5, A42 pack to N5, A45 profile to context/dashboard. W1, pages_check, carry, size_ratchet, mechanisms and stand column readers keep their interfaces. Recheck constructed names at build against D-40 packages.

Forks: none. Small choice: separate live training sends from comparison.
