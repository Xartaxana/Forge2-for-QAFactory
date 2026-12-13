# Scout t-10249AMX: what the light factory's specified data gives the old dashboard's widgets, final message verbatim

DIGEST t-10249AMX (recon, read-only; nothing written; no journal accept or reject). Keys are file::key, no line numbers. Length is above the 2,000-character final-message cap in CLAUDE.md; the dispatch asked for about 2,200 words, so the digest is kept whole for the Lead to accept or cut.

Verdict key: full = the new data carries the counting carrier; partial = carrier exists but a named element is missing; no source = nothing specified. "2a X" = frame 2a section X (spec 20261125-forge2-light-factory-spec.md::2a); "2f" = frame 2f (::2f); "C4-6" = part3b::C4-6; "C3-1" = part3.md::C3-1.

## Q1. Widget rows (Testing 41, Factory 24, Cost 8 = 73 rows)

Testing (map Q2 count: 3 picture + 5 quality + 14 scalar + 13 trend specs as one row + details + 7 section-5 rows + 10 section-6 rows)

| # | widget | new data (key) | verdict |
|---|---|---|---|
| T1 | Test traffic light | 2a runs, results, evidence.reality, checks.mode | partial: green/yellow/red rule in no card read |
| T2 | Test pyramid | 2a checks.rung (levels + other:) x results | partial: counts full, colour as T1 |
| T3 | Remaining checks bars | 2a expectations.readiness; checks with no live case (C4-1 waiting) | partial: readiness enum, bar labels not read |
| T4 | Bug snapshot (T07) | 2a bugs; delivery.recheck | partial: no bug status or severity field |
| T5 | Area defect weight (T08) | none (understanding.area is a story word, C3-6 AREAS) | no source |
| T6 | Bug flow (T10) | 2a bugs (seq only) | partial: no time, no open/close event |
| T7 | Repeated status cycles (T14) | 2a delivery revise chain | partial: delivery state, not bug status |
| T8 | Open bug age (T09) | none: record rows have no time | no source |
| T9 | Behavior verified (T01) | 2a checks Then `<CHK>.<k>`, links, results | full (verdict enum not read) |
| T10 | Critical behavior (T02, P0/P1) | none: no priority field on requirement or check | no source |
| T11 | Manual proof completeness (T05) | 2a checks.mode manual, evidence, cases.sha256 | partial: "full evidence" undefined |
| T12 | Rejected-bug cohort (T11) | none (delivery.refused is the destination's answer per item) | no source |
| T13 | Reopen rate (T12) | none: no bug status transitions | no source |
| T14 | Time to first fix (T13) | none: no fix event, no bug time | no source |
| T15 | First-attempt pass (A01) | 2a runs (status, rerun_of) | partial: "conclusive" undefined; 2f attempt counts launches |
| T16 | Current pass rate (A02) | 2a runs x checks.mode auto | full (status enum not read) |
| T17 | Flaky evidence (A03) | 2a runs, reds.cause flaky | partial: no identity or fingerprint field |
| T18 | Retry rescue (A04) | 2a runs.rerun_of | partial: no fingerprint |
| T19 | Unexplained failure (A05) | 2a reds.cause, bugs | partial: no red_lock concept |
| T20 | Automation risk coverage (A06) | 2a links, checks.mode | partial: no P0/P1 field |
| T21 | Duplicate execution (A09) | 2a runs.rerun_of, status | partial: no pass identity |
| T22 | Reused evidence (A10) | 2a evidence.obtained_by (supplied rows) | partial: no reuse marker |
| T23 | 13 trend specs (T01, T10 opened/closed, T11-T13, A01-A05, A09, A10) | none across days: no daily store in C4-6 or frame | no source |
| T24 | All metric values, formulas, sources (details) | none: no catalogue in new cards | no source |
| T25 | Feature groups, story cards | 2a per story; no feature field read | partial |
| T26 | Story head line (instances, failures, delivery_ready, left with you, awaiting, MR, bugs) | 2a runs, reds, delivery, header stages.stop_closed, bugs | partial: delivery_ready verdict table not read |
| T27 | Level groups (unit..UI, level not recorded) | 2a checks.level + rung | full |
| T28 | Functional testing (agent) | 2a checks.mode auto; no functional field | partial |
| T29 | Blocked by the stand (ENV_ISSUE) | 2a reds cause env_missing; evidence.reality absent | full |
| T30 | With the person | 2a checks.mode person/manual; delivery.state | full |
| T31 | Not run by design | 2a checks.executable_where; reason "not executable here" | full |
| T32 | Remaining checks alert | 2a shortfalls (open); exit debts computed, not stored | partial |
| T33 | Recorded verification table (+ before/after) | 2a runs, results, evidence; rerun_of, tests_snapshot | partial: unverified, deferred undefined |
| T34 | Task lifecycle | 2a header stages (state, since, stop_closed) | full |
| T35 | Delivery blockers, related findings | 2a delivery (state, why), findings | full |
| T36 | Behaviour coverage by gap | 2a checks, links, requirements | partial: gap classes undefined |
| T37 | Manual evidence | 2a evidence (manual); C3-5 manual_pass_report | full |
| T38 | Case lifecycle proposals | 2a cases (supersedes; findings returns: case) | partial: no proposal kind |
| T39 | Environment preparation jobs | 2a evidence.prep, runs | partial: no job table |
| T40 | Projection stale alert | none: no projection store (record stale rows only) | no source |
| T41 | Case-version proof gaps | 2a cases.sha256 vs runs.tests_snapshot (A16) | partial: mapping not specified |

Testing tally: full 9, partial 23, no source 9.

Factory (24 rows)

| # | widget | new data (key) | verdict |
|---|---|---|---|
| F1 | Findings and deferred donut | 2a factory_findings (kind), decisions | partial: no open/fixed field |
| F2 | Age of open ones | none (no time on rows) | no source |
| F3 | Next actions | none | no source |
| F4 | Findings table | 2a factory_findings (what, about, lower_layer, words) | partial: no created, no status |
| F5 | Deferred decisions table | 2a decisions (by, target_stage) | partial: no marker, no trigger |
| F6 | Marathon dispatches (>80 turns) | 2f launch turns + turn_unit; marathon_minutes (C3-6) | partial: threshold is minutes; turns per unit |
| F7 | gate_block | 2f refusals (rule + label) | full |
| F8 | unsafe_completion | none as a kind | no source |
| F9 | Dispatches ended incomplete | 2f cut, no_move, claim_broken | partial: "incomplete" undefined |
| F10 | Orchestrator share of cost | 2f agent, role, tokens; money display only (F7) | no source: no orchestrator marker |
| F11 | Repair rounds | 2f fix_round; critic_findings rounds | full |
| F12 | Retries | 2f attempt n per stage/group (2a) | partial: no retry reason |
| F13 | Rejected handoffs | 2f label events | partial: no handoff-rejection row |
| F14 | Manifest bookkeeping line | none | no source |
| F15 | Recorded test health (quarantine, red_lock, DEBT, upkeep) | none in cards read | no source |
| F16 | Host mechanism receipts | 2f allow events; C4-13 probe state | partial: no receipt section |
| F17 | Long dispatches scalar | as F6 | partial |
| F18 | Rejects by role | 2f labels | partial: no history store |
| F19 | Blocked/unsafe, gate block trend | 2f refusals | partial: no history store |
| F20 | unsafe completion trend | none | no source |
| F21 | Long dispatches trend | as F6 | partial |
| F22 | Retries trend | as F12 | partial |
| F23 | Orchestrator shares, token percent | none | no source |
| F24 | Orchestrator shares, cost percent | none; money only at display | no source |

Factory tally: full 2, partial 13, no source 9.

Cost (the eight tables asked)

| # | table | new data (key) | verdict |
|---|---|---|---|
| C1 | By task | 2f launch rows per story (tokens, start, end) | partial: no session or free-request rows (L-430PKP); money display only |
| C2 | By agent | 2f launch per agent/role; C4-6 K7, K8 | partial: "transcript at catalogue rates" and "CLI charge" have no source |
| C3 | By model | 2f launch model; tokens with cache split (C4-6) | partial: money only via --rates |
| C4 | By day | 2f start/end; tokens | partial: no session; human wait via stop_wait |
| C5 | Top tools | 2f factory_tool_calls only | no source: host tool names not journaled; no observe event (2f) |
| C6 | Token composition | 2f tokens in, out, cache read, cache write | partial: 5m/1h split not in 2f |
| C7 | Human wait | 2f stop_wait (no unit or source defined) | partial |
| C8 | Sum reconciliation | C4-6 A45 token total vs per-agent counters | partial: token side full; second money source (CLI charge) none |

Other Cost widgets (summary cards, per-story cost cards, MMRE, Automation time benefit, Cost trends, estimates) are not mapped (not asked).

## Q2. What C4-6 and frame 2f promise; output form

- C4-6 `dashboard.py --story <id>|--all [--rates <file>]`: per agent and story (marathoners over marathon_minutes); rework after critic (fix rounds, critic findings); time per story and stage; tokens by model with cache split; factory tool share; refusals by label ("unknown" if unlabelled); docs given (count, bytes); working_file_opened; cuts per stage and cap; rung reached; raises (A1); from the record: shortfalls per stage, unpaired rows, passes, provisional reasons, findings per lower_layer. Story view "By agent": one row per launch, partial totals name the unmeasured launch (K7). Turns per turn_unit, never summed across units (K8). View `factory_problems` (C4-9) with two figures: live factory_findings by (kind, stage) and no_move per stage. Story spend, wall and test time (A30 (a)); view dearest_stage (A35). Config: view rows in dashboard.yaml (id, group_by, figures).
- Frame 2f: reader dashboard.py; money only at display (F7); "no carrier -> unmeasured"; absent journal -> "no journal for story X".
- Output form: stdout (default; money only there, from --rates); `--out <file>` (no money column, "display only"); `--story <id> --out` writes behaviour.json. C4-9 packs "the dashboard file of ONE dashboard.py --all --out run". File format not named.
- HTML: not named in frame 2f, C4-6, FACTORY.md, or any card read. Negative check: HTML|html over the frame and FACTORY.md = 0 hits; over part3b = 2 hits, both not a dashboard (test report files via run --report; HTML entities in secret decoding). Positive control, same glob shape: "dashboard" over part3b = 10 hits.

## Q3. Variety axes and rules

Axes (frame section 1, "Variety walk"; 13 numbered, axis 8 used twice):
1 keys: commands, repositories (C3-6). 2 surface kind: entry|role. 3 test command, roots, timeout: key|role. 4 readiness: table|role. 5 sources: role. 6 destination and form per result kind: key accept_target, docs_place. 7 stand keys, raise permission. 8 host profile (C4-5): table|role. 8' automated runner vs agent-led fallback (second "axis 8" line). 9 stops, question forms, who answers: table|key. 10 person-doc language: key. 11 stage 4 by requirement group: table|role. 12 functional craft first: role. 13 first story without onboarding: key.

RULES.md, Measurement and money (quotes, 25 words or fewer): "An unknown is never reported as a fact"; "a roll-up that cannot name its sessions says so instead of publishing a number (P18)"; "a measurement change ships with a case that fails without it"; "code that makes a role's stage dearer than without it is a defect (P11)"; "A measurement is not a finding until the raw evidence is read"; "Work moved to a deterministic tool is judged by the LLM spend it removes".
Other rules naming report, journal or measurement: Text shown to a person: "One packet shown to a person does not contradict itself: sections that could disagree are computed from one source and read the same field." Refusals and doors: "A reason owned by the factory is never put to a person as a choice and never shown in the story's report". Delivery and reporting: "the factory's own defects are never in the report (W-235)". Contracts: "if a caller parses stdout, nothing else goes to stdout". Identity and evidence: "Evidence of execution is not evidence of coverage".
D-41 (owner-words): "The journal line of the skip stays a measurement with no reader at a gate." P18 (PRINCIPLES): "Equality of two independent sources is the check of our accounting."
AR-n in frame section 1 naming measurement: AR-11 (stage start load under F9), AR-12 (friction measured each run, C4-6), AR-27/AR-28 (an unknown never passes; unmeasured). siblings.md: no AR-n rows at all (negative; positive control "axis 34" hit in the same file).

## Q4. Siblings

siblings.md has one axis: axis 1, "one road for one action": every place that does the same action, "a writer and a second writer of one store". A C4-6 change touches it at: journal.py (ONE writer, 2f; hook allow events and the tools that write them); dashboard.py (reader); host_adapter (parses the usage source, C4-6); the host profile hosts/claude-code.yaml (usage fields). Forge-side instance (worklist L-30, open): two transcript-usage scanners, forge/hooks/budget.py and forge/tools/band.py.

## Q5. Work in flight and the host profile

Specs dated 20261210+ (top-level forge/specs, not archive) that edit or cite C4-5, C4-6, C4-9, C3-2 FREE PATH or 2f:
- 20261212-cost-per-ticket-spec.md: edits C4-6 (MARKS, COUNTER, TICKET VIEW, WORK SPANS, OPEN STORIES, kinds, dashboard --all), C4-5 (transcript place, read_transcript), C4-9 (path_end mark), C3-2 FREE PATH (number, marks, TICKET block), frame 2f reader. STOPPED: D-69AMX (13.12.2026) stops r2, no r3.
- 20261212-cost-per-ticket-plan.md: same design; C4-6 per-ticket dashboard. Same status.
- 20261212-stand-substitution-spec.md: adds stand_substitute to C4-6's journal kinds.
- 20261212-page-specs-lead-rulings.md: edit y1 writes C4-6's kinds list (stand_substitute); C4-5 sentences m4-m6.
- 20261212-launch-text-form-spec.md: C4-5 Delivers, K7 launch line, field list; C3-2 FREE PATH and LAUNCH TEXT.
- 20261212-launch-text-gaps-r2-spec.md: C3-2 FREE PATH tool lines; C4-9 collect.py path in tool lines.
- 20261212-free-path-card-edits-spec.md: C3-2 FREE PATH (K17); C4-5 entry_place; C4-9 Delivers, keys, test.
- 20261212-free-path-blocks-spec.md: C4-9 PATH LINE (collect.py path, pack); C3-2 K17 and C4-13 K12 references.
- 20261212-knowledge-area-spec.md: C3-2 FREE PATH c1, c2, K13 (no-stage block).
- 20261212-c04-new-arms-spec.md: arms cite C3-2 FREE PATH, C4-5 entry line, C4-9 (collect removed from the package in arms).
- 20261212-comparison-run-spec.md: C4-6 measurement witness (phase 9); C4-7 deps add C3-2 FREE PATH, C4-9.
- 20261212-free-pdca-cards / -spec / -plan: amend C3-2 FREE PATH, C4-9 PATH LINE examples (R10-R11).
- 20261212-light-security-spec / -cards / -start / -plan / -acceptance: C4-5 K2/K3 amended; C4-9 K10/K14 amended; C4-6 owns tools/{secret_rows,collect,journal,dashboard}/ (start); cards amend C4-1/6 and frame 2b/2f.
- 20261212-audit-fixes-plan.md and 20261211-stage-task-and-pages-plan.md: cite C4-9, C4-5, C4-13 (rows only).
Not counted as specs (recon, reviews, reports): e.g. reviews/20261213-cost-per-ticket-architect.md.

OPEN worklist records (forge/worklist.yaml; state field read):
- L-10 (open): verify the By agent view and per-launch usage/turns in C4-6; live witness pending.
- L-339JGZ (open, key C4-6): build the run journal and dashboard.
- L-380JGZ (open, key METRICS): extend the factory measurement dashboard.
- L-440AMX (open, idea, W-557AMX): carry the old dashboard; replaces the base of C4-6 and METRICS; next is the owner's intent answers, then a goal document.
- L-430PKP (open, idea): time and tokens per stage and per free request; waits for the Architect.
- L-379JGZ (open): build the collect skill that packs run materials and the factory's problems.
- L-30 (open, idea, forge): converge the transcript usage readers.
- L-437PKP (open): trail check reusing the cost spec's transcript reader (L-430PKP).
- Closed or held, for reference: L-439PKP done (D-69AMX); L-23 held (rework counted from the journal); L-27 held (hook refusing hand edit of a journal).
Owner words: W-557AMX (carry the old dashboard, adapted to the light factory in Go); W-558AMX answers: (1) both audiences; (2) agrees with the recommendation (look and Cost tab whole, Testing as far as the record gives data, estimates and ROI later); (4) order Cost first, then Testing, then Factory; (3) transcript counting: her yes still owed. W-241: the old dashboard's factory-findings view is to be carried row by row.

Host profile as specified (C4-5 factory/data/hosts/claude-code.yaml, C4-13):
- Events per point: outward_write, secrets (before-tool on write/edit/exec), observe (after-tool, all tools), stage_context (launch line), person_address (none).
- Fields named: usage_stream (live|end_only|none), context_tokens, turn_cap_arg, restrict_tools, tool_kinds, trust_prompts, model_rank, a transcript place (named as C4-9's), entry_place, turn_unit (C4-13: what the harness counts as one turn in its usage output), root_from, command_root, context_window_bytes.
- A transcript path on a hook event is named in no 20261125 spec (positive control: "transcript" in part3b = 10 hits). The string transcript_path appears only in the old-factory map (recon), in forge code (hooks/budget.py, tests/test_hooks.py) and recon carry notes. The cost spec's transcript_env is in the stopped draft.
- hosts/claude-code.yaml is not in the repo (factory/data holds assignments.yaml, craft-pages.yaml, secret-patterns.yaml; no factory/tools).

## Not done
- Did not read in full: C3-2 bodies beyond FREE PATH lines; C4-1 bodies; A1, A9, A12, A19; the run status enum (C4-4); the stopped cost spec's body (grep windows only); recon and review files.
- Not checked: whether any live project runs the old dashboard; no claim about live state.
- Not mapped: Cost summary, per-story, MMRE, ROI, estimates and Cost trend cards; the Metric warnings block.
- Owner's yes on W-558AMX (3) still owed; no judgment of what to build; no accept or reject run.

Trail:
- Read: forge/specs/recon/20261213-t-10248AMX-old-dashboard-map.md; forge/specs/20261125-forge2-light-factory-spec.md (2a, 2f, section 1); 20261125-forge2-light-factory-spec-part3b.md (C4-1, C4-5, C4-6, C4-9, C4-13 bodies in windows); part3.md (C3-1, C3-2 windows); forge/siblings.md; forge/FACTORY.md (diagram and journal bullet, F7 entry); factory/RULES.md (headings, Measurement and money, Refusals, Delivery, Contracts, Identity); forge/owner-words.yaml (D-40, D-41, D-69AMX, W-557AMX, W-558AMX, W-241, W-19/W-122 windows); forge/PRINCIPLES.md (P18); forge/worklist.yaml (records L-10, L-30, L-339JGZ, L-380JGZ, L-422PKP, L-427PKP, L-430PKP, L-431PKP, L-437PKP, L-438PKP, L-439PKP, L-440AMX, L-147, L-161JGZ, L-379JGZ).
- Grep (case-insensitive where noted): "C4-5|C4-6|C4-9|FREE PATH|frame 2f|2f\b" over forge/specs/2026121[0-3]*.md (content, -o); "dashboard" and "HTML|html|\.htm\b" over the frame, part3b, FACTORY.md; "transcript_path|agent_transcript_path" over forge/specs 2026*.md; "transcript" count over forge/specs 20261125-*.md; "transcript_path" count over forge/; "quarantin|red_lock|DEBT|upkeep|orchestrator|severit|manifest" over frame specs; "lower_layer" count; "AR-[0-9]+|axis [0-9]+" over forge/siblings.md; "^- AR-" over the frame; "(?i)dashboard|C4-6|journal|usage|token" over worklist.yaml (text field, -o).
- Glob: factory/** (factory/data contents); forge/specs/2026121[0-3]*.md.
