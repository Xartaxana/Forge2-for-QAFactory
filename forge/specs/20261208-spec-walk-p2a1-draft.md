# Spec walk phase 2, row p2a, part 1 of 2: card C4-1 with passages in C3-2, C3-3 and frame 2a; seams О1, О3 (designer t-9608, 08.12.2026)

## Revision r1

Fix round t-9626 (review t-9621; rulings U1, U11 of `forge/specs/20261208-spec-walk-p2-4-seams.md`): section 11, one line each. Split by ruling U15 (draft over the cap): this file holds C4-1, C3-2, C3-3, frame 2a and forks P2A-1, -2, -6; C4-2, C4-3 and forks P2A-3, -4, -5 are in `forge/specs/20261208-spec-walk-p2a2-draft.md` (p2a2). Text moved, no logic added; a C4-2.*, C4-3.* or P2A-3..5 id cited here lives in p2a2.

Brief: `forge/specs/20261208-spec-walk-p2-4-brief.md` (row p2a of section 2, its section 3 lines for C4-1..C4-3, seams T1, T2, T6 of section 4). Base: branch `w/merge-20261208`, commit cd2b6e0 (phase 1 applied); every "Old" below is quoted from that tree and was found on exactly one line of its file (trail, section 9). Rulings А-Л, decisions 1-10, D-38 and S1-S12 are applied, not re-decided. The applier carries each passage; card ids and headings stay; no heading here starts with a card id.

Contradictions in the brief, answered here:
- О1 and О3 are partly applied already (frame 2b `supplied`, C3-2 "Supplied `tests` inputs", A23's `live_ref`, C4-1's pass lines, C4-3's withdrawal line). Written here only what is open: a supplied row's authorship and applicability, no debt owed by an unentered stage, the agent-path entry and kept output (О1); the pass binding, the `after_critic` return, trusted revocation (О3).
- О3's control "D1 finds the critic-read document over its size" is gone: caps left (decision 2), D1 has no `passes` door (S4); kept as "a pass naming D1 lifts nothing; the door is a fix round".

## 1. Scope, variety walk, invariants

Scope: C4-1 (part 3b) and, for О1/О3 only, passages in C3-2, C3-3 (part 3) and the frame 2a `refused` row. Changes needed elsewhere are forks (section 10).

Variety walk (frame section 1 axes):
- axes 1 (language, commands), 2 (surface), 4 (code readiness), 12 (craft by risk): untouched; axes 3 (runner forms), 6 (destinations), 10 (document language): untouched here (C4-2, C4-3: p2a2).
- axis 5 (sources): touched -- supplied material keeps its supplier and applicability (О1).
- axis 7 (rights): touched -- a pass and its revocation are the person's word only; the agent path keeps caps and write scope.
- axis 8 (harness): touched -- `start --route none` works with no host profile.
- axis 9 (stops, forms, who answers): touched -- the waiver move (decision 1).
- axis 11 (groups): touched -- key `parallel_max` (S2).
- axis 13 (no onboarding): kept -- every key read here has a default.

Invariants touched (frame section 1; `factory/RULES.md`), with the change check for the builder's DoD:
- AR-9, RULES "Refusals and doors": every refusal names a usable door -- check: each `refused` clause of C4-1 carries one.
- P13: a person's pass continues the work, never in `comparison|night` (Ж) -- check: C4-1 edge.
- D-38, decision 1: G6.P and a `critical` question never waived -- check: C4-1 K9.
- AR-27, AR-28: a passed debt stays unproven -- check: C4-1 K8.
- AR-1: `refusal_relaunch_max` and the kinds are data rows -- check: no such literal in `run_stage.py`.
- AR-8: the agent-path brief is handed by code -- check: C4-1 K6. P26, AR-7: unchanged.

## 2. Passages

**C4-1** (part 3b, card "Launcher, states, conductor seam")

C4-1.1. Old: "- amended by: A1, A2, A3, A4, A5, A12, A13, A14, A19, A24, A36, A27, A28, A29, A30, A34 (cards"
New: "- amended by: A1, A2, A3, A4, A5, A12, A13, A14, A19, A24, A36, A27, A28, A29, A30, A34, C4-9 (cards"

C4-1.2. Old: "-> journal event (C4-6) -> the performer's return = it asks exit."
New: "-> journal event (C4-6; the launch's `docs_given` event carries `context.py`'s `knowledge_given:` ids, X7) -> the performer's return = it asks exit. `start --story <id> --route none --mode <m>` (О1): the agent-led path, taken when no route row fits the request or the host profile or a capability the request needs is missing: `record.py init` with route `none` (fork P2A-1), one `decisions` row (decision `agent_path`, reason naming the missing route, profile or capability, option `agent_path`, target state none) and the brief printed -- the request verbatim, the record path, the craft page index, the tool command lines (AR-8; the last `record.py bind --all`), the applicable caps and the write scope; nothing is launched through `host_adapter`, no stage is entered or exited."

C4-1.3. Old: "Work with independent inputs can continue while a dependent group waits."
New: "Work with independent inputs can continue while a dependent group waits; groups launch up to key `parallel_max` (C3-6; the stage row's value is its default; S2, ruling К)."

C4-1.4. Old: "Validate supplied prerequisites at the receiving stage. Skipped stages stay unentered."
New: "Validate supplied prerequisites at the receiving stage (C3-2): a supplied row lands through `record.py` with the receiving stage as its `stage` and `obtained_by` naming its supplier, its original id and words kept; a case with an explicit expected effect grounds its check's requirement (G4.1, C3-3); a case with none leaves that conclusion open by the reason "no reliable expectation source" while other work goes on. Skipped stages stay unentered: no `exits` row, and no debt or shortfall is ever owed by a stage that did not run (О1)."

C4-1.5. Old: "met -> `docs_build.py --preview` if the stage has a document (N4), then `in_critic`, or (no critic) build -> after_critic rules;"
New: "met -> `docs_build.py facts` if the stage has a document (written by the performer before its exit rules ended; frame 2c ORDER), then `in_critic`, or (no critic) after_critic rules;"

C4-1.6. Old: "The pass question references this refusal. On a matching trusted live pass, re-check that step, keep the evidence gap and continue if other debts are met. Relaunch for remaining debts; repeated refusal -> `no_move`."
New: "The pass question references this refusal. A pass matches (О3) when its row names the same stage and group, the same rule (its `when` fixes the phase, `exit` or `after_critic`) and the debt's rows, no row it names changed after its answer (each `seq` <= the answer's), it is live (not revoked, C4-3) and its answer is trusted (C4-3). On a match re-check that step: the pass lifts that debt only, every other debt of the step stays, the result stays unproven in the report (the evidence gap kept); a step left with no debt continues where it was refused (`exit` -> `in_critic` or after_critic rules; `after_critic` -> on, the critic's findings and round rows kept, no new round unless the document changed). A pass for another rule, another row or changed inputs, a revoked pass, an answer written under a launch env (C4-3), or a pass naming D1 (no `passes` door, frame 2c) lifts nothing. Relaunch for remaining debts; after `refusal_relaunch_max` (data, 2; a loop threshold, ruling К) relaunches of the same set, its next refusal (K2: the third) -> `no_move`: the written rows stay, the open debts are named, a person's word relaunches past the threshold (frame 2a)."

C4-1.7. Old: "return -> exit rules, preview rebuilt, then the critic re-checks those findings;"
New: "return -> exit rules, facts rewritten (`docs_build.py facts`), then the critic re-reads the document and re-checks those findings;"

C4-1.8. Old: "At a critic-less stage (a person's "fixes"): relaunch with the words, then build -> after_critic -> back to `at_stop` (N5)."
New: "At a critic-less stage (a person's "fixes"): relaunch with the words, the performer revises the document, facts rewritten -> after_critic -> back to `at_stop` (N5)."

C4-1.9. Old: "`at_stop`: document built and after_critic rules met (N4), `ask.py`;"
New: "`at_stop`: document written and after_critic rules met (D1 incl.), `ask.py`;"

C4-1.10. Old: "old-intent rows staled, `sources` or `plan` reopened; stop -> `stopped`."
New: "old-intent rows staled, `sources` or `plan` reopened; stop -> `stopped`. Waiver (S1; the C3-6 `stops_waived` note): a stop whose `stops_waived.<stop id>` row is `waived` with source `answer:<qid>` (P2A-5) is not waited on -- `run_stage.py` moves to `exited` but confirms nothing (frame 2a by p2d: it stays "awaiting your word" until G6.P), so a waived G3.P leaves `approved_plan_seq` `null`; it writes a journal line and the report line "stop waived by your word <answer id>", that stop's own answer; the document is still written, critic-seen and given to the person (frame 2c ORDER). Never waived: G6.P (D-38) -- asked, with the line "G6.P is never waived (W-374); your word <answer id> waived <ids>", the X5 permission per write unchanged; a question asked as `critical` (a question, not a stop; decision 1). In `mode: comparison|night` the key is read as at launch (N9). A later answer revoking a stop's waiver (its row `asked`) holds from the next stop on."

C4-1.11. Old: "`no_move`: conductor seam. A trusted pass resumes the triggering refused step, including `after_critic`. Missing route, profile or capability permits agent-led work with relevant craft, available inputs and authorized tools. Keep applicable caps and write scope. Report unmeasured guards and preserve results through the existing writer when available."
New: "`no_move`: conductor seam. A matching pass (the `refused` rule above) resumes the triggering refused step, including `after_critic`. Missing route, profile or capability -> the agent-led path (`start --route none`, Delivers): relevant craft, available inputs and authorized tools; applicable caps and write scope kept; unmeasured guards reported. Its output is kept even when the usual launch refuses: rows go through `record.py` as on any road; a tool refused by a busy record keeps its artifact with `bind.yaml` (C4-4, T5, p2b), and no stage exit runs X3 on this path, so the brief's last step is `record.py bind --all`; what stays unbound, and any file the agent made without a tool, is named in the agent's closing print and, when the record takes a write, in one `findings` row (path, why); never discarded, never read as a closed stage. One journal line `no_move` (`journal.py write --event no_move`, fields `stage`, `group`, `error` text) when `next` computes `no_move` for a story or group; none when the story's last journal line for this stage and group is already `no_move` with the same error text (read for this dedupe only; the state is computed from C4-1's own inputs, never from that line; C4-9)."

C4-1.12. Old: "what it never does (run commands, cut a context, pass a gate); its rows."
New: "what it never does (run commands, cut a context, pass a gate, offer the person an edit of the factory, write the person's answer (C4-3)); its rows: `decisions` (F43); a seam fallback (a question without a class refused twice, K5) -> one `factory_findings` row `kind: conductor_fallback` with the refused question id, through `record.py`; a person's request to change the factory -> one `factory_findings` row `kind: person_words`, her words verbatim, never an offer to edit the factory; with no story open (no record) -> her words verbatim through `collect.py words` (C4-9), never dropped. Kinds by p2c's list (T1). Option `agent_path` when the route, profile or capability is missing (О1)."

C4-1.13. Old: "- deps: C3-1..C3-5, C4-3, C4-5, C4-6;"
New: "- deps: C3-1..C3-6 (C3-6: `stops_waived`, `parallel_max`), C4-3, C4-4 (output kept while the record is unavailable, T5), C4-5, C4-6;"

C4-1.14. Old: "- edges: host launch error or timeout -> `no_move` with the error text;"
New: "- edges: host launch error or timeout -> `no_move` with the error text; context over the window -> never `no_move` (rows by reference, `context.py` exit 0; C3-2, frame 2b);"

C4-1.15. Old: "mode `comparison|night`: no pass or outward permission (frame 2a);"
New: "mode `comparison|night`: no pass or outward permission, door "stop named in the report; the gate stays" (frame 2a, ruling Ж); night rows wait for the night-mode card;"

C4-1.16. Old: "standard route for a full story."
New: "standard route for a full story; a request no route fits -> `--route none` (the agent-led path), never a refusal; `record.py` unavailable on the agent path -> files kept under the story folder, the story never marked exited."

C4-1.17. Old: "An unfamiliar request with authorized native tools can reach its outcome without a matching route or launch profile."
New: "An unfamiliar request with authorized native tools can reach its outcome without a matching route or launch profile. K6 (О1) `start --route none`, no host profile: one `decisions` row `agent_path`, nothing launched, the brief printed, the agent's rows land; a run refused by a busy record -> `bind.yaml` kept, the closing `bind --all` binds it, or the closing print and a `findings` row name it; no stage exited. K7 (О1) direct `tests` entry, supplied Z-14 (explicit effect) and Z-15 (none): Z-14's check meets G4.1 through its sourced requirement, `obtained_by` names the supplier, `sources` and `plan` unentered (no `exits` row, no shortfall); Z-15 open by its reason, the rest goes on. K8 (О3) G4.2 debts on CHK-7 and CHK-8, a pass for CHK-7: that debt lifted and unproven in the report, CHK-8's stays; a pass for another rule, row, changed inputs, an answer under a launch env, a revoked pass, a pass naming D1 lift nothing; an `after_critic` pass resumes there, round rows kept. K9 waived G3.P: no wait, journal and report lines, `approved_plan_seq` stays `null`; G1.P waived by Q-1, then G3.P by Q-5: both skipped, each report line cites its own answer; G6.P listed: asked, W-374 line; `critical` with a waiver: asked. K10 `no_move` computed twice -> one journal line; a move, then `no_move` -> a second. K11 `docs_given` holds the `knowledge_given:` ids."

C4-1.18. Old: "conductor in/out | 2a seam."
New: "conductor in/out, fallback and `person_words` rows | 2a seam, C4-9; agent-led entry and kept output | О1; supplied case with and without effect | О1, C3-2; pass binding, its controls, `after_critic` return | О3, C4-3; waiver, G6.P, `critical` | S1, D-38; `no_move` line dedupe | C4-9; refusal max and its door | 2a, К.
- project differs: route and stage order -> one for all (P31); no route fits, or no host profile -> `--route none`, never a refusal; parallel groups -> key `parallel_max` (stand practice or the person's word, К); stops -> `stops_waived` (decision 1; never G6.P or `critical`); `refusal_relaunch_max` -> a loop threshold whose door keeps the work (К); supplied material -> the receiving stage, supplier and applicability kept (О1); state names, conductor files, journal lines -> n/a -- package-internal (И); `comparison|night` -> no pass, door named (Ж).
- free agent: no -- one context needs no launcher; `run_stage.py` adds fresh contexts, gates and stops (positions 1, 4, 7) and with no route, profile or capability gives way to the agent path for one `decisions` row.
- third question: `run_stage.py` -- plan position 1, kept by the owner (W-353); also the one entry to the agent-led path; stays.
- error direction (a pass now lifts a debt by its binding; a waiver skips a wait): toward the debt and the wait. Adversarial inputs, inert: a pass naming the debt row plus another (lifts only that debt); an input revised after the answer; `speaker: person` in a performer batch; a pass naming D1; a revoked pass; a `found:` waiver; G6.P in `stops_waived`."

C4-1.19. Old: "G4.5 -> `critic.py` for the unprobed tests only,"
New: "G4.5 -> `critic.py` for the unprobed tests and the agent-command runs with no counted re-run only (C4-4),"

**C3-2** (part 3, card "Stages, routes, loader, W1, context (2b)"; seam О1 only)

C3-2.1. Old: "(runtime readiness still requires applicable material);"
New: "(runtime readiness still requires applicable material; a supplied row's producer is the receiving stage writing through `record.py`, never an earlier stage marked done; О1);"

C3-2.2. Old: "Use the existing writer and keep the original case ID and source."
New: "Use the existing writer and keep the original case ID and source: a supplied row lands with the receiving stage as its `stage`, `obtained_by` naming its supplier (the person's answer id, the case store and its case id, or the file path) and the supplier's words verbatim; the build, environment or version the material states stays in the row as its applicability, judged at use (C4-4 evidence rules for old-build evidence); no `exits` row or other mark is written for a stage that did not run (О1)."

**C3-3** (part 3, card "Gate rules, reasons, red causes, exit check"; seam О1 only)

C3-3.1. Old: "G4.1 live requirement (A23);"
New: "G4.1 live requirement (A23) -- for a supplied case (C3-2) the requirement its supplier stated, the link reaching the row whose `obtained_by` names the supplier; a case with no explicit effect -> the reason "no reliable expectation source", never a requirement made up to meet G4.1; debts on a supplied row fall on its `stage`, the receiving stage, never on an unentered one (О1);"

C3-3.2. Old: "K12 `doc_seen`: a document changed after the critic's last read -> D1 debt."
New: "K12 `doc_seen`: a document changed after the critic's last read -> D1 debt; K13 direct `tests` entry: supplied Z-14 with an explicit effect meets G4.1 through its sourced requirement, no debt or shortfall owed by `sources` or `plan`; supplied Z-15 without one -> its check closed by the reason "no reliable expectation source", no G4.1 debt on an invented row (О1)."

**Frame 2a** (stage states table, row `refused`; seam О3)

F-2a.1. Old: "| `refused` | exit or `after_critic` with open debts | apply a trusted, applicable pass to its named debt and re-check that step (C4-1); relaunch for remaining debts; same set refused `refusal_relaunch_max` (2, a loop threshold) times -> conductor:"
New: "| `refused` | exit or `after_critic` with open debts | apply a trusted live pass bound to the same step (stage, group, rule) and the same rows, no row it names changed since its answer: it lifts that debt only, the step is re-checked (C4-1), the result stays unproven; a pass for another rule, row or changed inputs, or one revoked by the person's later answer through `ask.py` (C4-3; history kept), lifts nothing; relaunch for remaining debts; after `refusal_relaunch_max` (2, a loop threshold) relaunches of the same set, its next refusal -> conductor:"

## 3. Ruling table (t-9212 rows C4-1..C4-3: rows 1-4 of 14 here, rows 5-14 in p2a2)

| # | inventory row (card, field: quote) | ruling | kept / changed / left: why |
|---|---|---|---|
| 1 | C4-1 Delivers: `<story>/runs/conductor-<n>-in.yaml` | И | kept: internal, no person reads it |
| 2 | C4-1 edges: `comparison\|night`: no pass or outward permission | Ж | kept with its reason; changed: door "stop named in the report; the gate stays" named (AR-9), night rows wait (C4-1.15) |
| 3 | C4-1 edges: standard route for a full story | hard list row 1 (P31) | kept; changed: a request no route fits takes `--route none`, never a refusal (C4-1.16, О1) |
| 4 | C4-1 `no_move`: missing route, profile or capability -> agent-led work | З | kept as `run_stage.py`'s free-agent fallback; changed: verifiable entry and kept output (C4-1.2, .11; О1, T5) |

## 4. Third question (ruling З), per factory tool these cards own

In the card's `third question:` line (C4-1.18); `conductor.md` (craft) is not a tool.

## 5. Amend lines of brief section 3, taken

- C4-1: p1a (facts; waiver) -> C4-1.5, .7-.10, every "preview"/"build" replaced (Fix the class); p1b (`knowledge_given:`, waiver move, `parallel_max`) -> .2, .10, .3; p1c (F14 door, F16) -> .6, .14, door text frame 2a's; C4-9 (`conductor_fallback`, `person_words`, `no_move` line and dedupe) -> .12, .11, K10, kinds by p2c (T1).

## 6. Edges and invariants

C4-2 and C4-3 places named below are in p2a2.

| edge (dispatch) | where | invariant kept |
|---|---|---|
| supplied case with an explicit expected effect -> bound to its source, authorship and applicability kept, no earlier stage marked done | C4-1.4, C3-2.1-.2, C3-3.1, K7, K13 | AR-26, P23 (traceability); C4-1 "skipped stages stay unentered" |
| supplied case with no expected effect -> conclusion open | C4-1.4, C3-3.1, K13 | AR-27, AR-28 (unknown never passes) |
| request with no route -> agent path, output kept even when the usual launch refuses | C4-1.2, .11, .16, K6 | P22 (one seam), AR-8, RULES "the run must not suffer" |
| person's pass binds to the same step and row, lifts that debt only | frame 2a, C4-1.6, C4-3.4, K8, C4-3 K6 | P13, AR-27 (result stays unproven) |
| answer under any launch env -> refused with a door; the session writes the reply | C4-3.5, .12, C4-1.12, C3-1 N6 (unchanged), K7 | AR-9, RULES "Refusals and doors" |
| agent-path run refused by a busy record -> closing `bind --all`, the rest named | C4-1.2, .11, K6 | AR-14, AR-28 |
| two waivers -> each stop its own row and answer | C4-3.2, C4-1.10, K9, C4-3 K5 | S1 |
| the third identical refusal -> `no_move` | C4-1.6, frame 2a, K2 | К |
| revocation by the person only, through `ask.py` | C4-3.6, fork P2A-2 | P13; history kept (frame 2a "Derived") |
| G6.P never waived | C4-1.10, C4-3.2, K9, C4-3 K5 | D-38 |
| a critical question never waived | C4-1.10, C4-3.2, K9 | decision 1 |
| pass naming D1 | C4-1.6, C4-3.4 | S4 (D1's door is the critic's read) |
| `comparison\|night` | C4-1.15, C4-3.2 | Ж, P8 |
| `no_move` twice on one state | C4-1.11, K10 | C4-9 N2 (one line per entry) |

## 7. Readers of every touched file

Lead's facts: `python -B forge/tools/dispatch.py context --all --owns <spec files>` -> `forge/board/plan.json`, `forge/refs.json` (ids and headings stay). Answers:
- `forge/board/plan.json`: unchanged (no card id or heading renamed).
- `forge/refs.json` / `refs.py check`: unchanged (no heading added; body text cites ids only).

Blind spots (critic.md readers-search line), Grep case-insensitive over `dispatch.py::READER_ROOTS` less `RECORDS`, run in the base tree:
- pattern `forge2-light-factory-spec(-part3b?)?\.md` over `forge/`: 91 hits in 37 files; outside RECORDS only `forge/board/plan.json` (19) and `forge/refs.json` (1) -- both answered above.
- pattern `forge2-light-factory-spec|run_stage|ask\.py|questions\.yaml|conductor\.md` over `factory/`, `.claude/`, `measure/tools/`, `.github/`: 0 hits each; over `forge/` less `specs/`: 3 hits, all in RECORDS (`owner-words.yaml`, `worklist.yaml`). Positive controls of the same shape: adding `universality` hits `factory/RULES.md` (2); adding `critic` hits 5 files in `.claude/` (22).
- transitive and code readers: none -- the factory has no code (Lead's fact `ls factory`).

Spec readers (prose), each "unchanged / changes in stream X":
- part 3b (C4-1..C4-3): A1-A5, A12-A14, A19, A24, A25, A27-A30, A34, A36 (amended-by lines) -- unchanged here, their own designers take their rows (p2d, p2e, p2f, p3a, p3c); A3 cites T6 (p2d); C4-9 (p2c) reconciles its `amends:` line against C4-1.11, .12 and C4-3.2, .3; C4-4 (p2b) writes the T5 rule C4-1.11 cites.
- part 3 (C3-2, C3-3): C4-1 (reads both, changed here), A23 (G4.1 text, unchanged), A3 (additions after approval, unchanged).
- frame 2a: C4-1, C4-3, C3-3 (passes), C3-1 (writer line, unchanged; fork P2A-2).
- `forge/specs/20261126-forge2-amended-by-map.md`: changes in phase 5 (C4-9 joins C4-1's and C4-3's amenders).

Factory files this card owns (not built; readers by the cards): `run_stage.py` -- the session and the person (C4-1), `test_run_stage.py`; `conductor.md` -- conductor launches via `context.py`. All change in this stream only in text.

## 8. Small choices closed (no design weight)

- The agent-path entry reuses `decisions` (frame 2a, F43) rather than a new section or journal kind: one existing writer, no change to C4-6's closed kind list.
- A pass's step is (stage, group, rule): the rule's `when` already fixes the phase, so no new field.
- "Inputs unchanged" is read as A28 reads "settled": each named row's `seq` <= the answer's.
- C4-9 is added to the amended-by lines of C4-1 and C4-3 (its `amends:` line names both).
- New K ids continue each card's own numbering (C4-1 K6-K11, C3-3 K13).
- An unbound leftover on the agent path goes in a `findings` row (C3-1 `bind`'s gap form), not the `agent_path` decisions row (it records the start's choice).

## 9. Trail

Read whole or in the named ranges: the brief; plan v6 sections "Что меняется" to "Что осталось"; seams S1-S12; the manual review (table and "Открытые стыки"); p1a/p1b/p1c section 5 lines for C4-1..C4-3 and p1c F14-F16, F21, C8-C13; L-15 drafts (problems-apart PL table and events E1-E11, collector C4-9 card); t-9212 summary and rows C4-1..C4-3; tools table t-9587; base tree: part 3b (C4-1..C4-4), part 3 (C3-1..C3-3, C3-6 `stops_waived`), frame 1, 2a-2g, 3 (head), A23 (part 4-2), A28 (part 8, by grep), `factory/RULES.md` (refusals, text shown, delivery); `forge/tools/dispatch.py` (READER_ROOTS), `forge/tools/refs.py` (heading form).
Old checks: all 39 Olds of the unsplit draft (part 3b 34, part 3 4, frame 1; 23 of them here: part 3b 18, part 3 4, frame 1) searched with Grep in their base files (escaped literals joined by `|`, `-o`, 6 calls): each printed exactly one match on one line. `grep -F -c` itself and `refs.py check` with the draft in place: `estimate, not verified` -- the Lead runs `git -C /home/user/wt/merge-20261208 grep -F -c "<old>" <file>` per Old and `python -B forge/tools/refs.py check` (no shell in this role).
Fix round t-9626: the review t-9621, the seams file, p2b (P10 `bind`, F2), the collector card (Q21, Delivers), `forge/owner-words.yaml` (W-379); base: C3-1 writer-bound line, C3-6 `stops_waived` note and `set`, C4-1..C4-3, frame `refused` row, every `approved_plan_seq` and `refusal_relaunch_max` hit. New Olds (here: F-2a.1 widened, P2A-2, C4-1.19) Grep'd as escaped literals: one hit each in base `forge/specs`, 0 in sibling drafts `20261208-spec-walk-p[234]*` (control: this draft hits).

## 10. Forks (last)

P2A-1 and P2A-2 are decided (U11), P2A-6 (U15); kept here as the texts to apply (phase-1 or other drafts' files; the Lead applies them); the options not taken stand in the r0 draft at 0a0e410.

P2A-1 (a). Route `none` for the agent-led path is a data row in `routes.yaml`, `none: []` (no stage; no special value in code, AR-1). Frame 2b Old "Route: `id`, `stages`; only `story` now." -> "Route: `id`, `stages`; `story`, and `none` (no stage: the agent-led path, C4-1)."

P2A-2 (a). Revocation stales a `passes` row (C4-3.6); C3-1 writer-bound line, after Old "`passes` only through `ask.py`'s call naming a question whose answer row is tool-written;", gains " `stale` of a `passes` row likewise only through `ask.py` (a revocation, C4-3); a performer's `stale` of it refused, door "ask the person (ask.py)";" -- "revocation by the person only" holds in code.

P2A-6 (review N14; other drafts' zones; decided (a), U15: the Lead applies). "Refused `refusal_relaunch_max` times" stands in A1 (part 4 cut invariant; p2d), A26 (part 6 K12; p3b), A28 (part 8 `factory_refusal`; p3c), while C4-1 K2, C4-1.6 and frame 2a count relaunches (the third refusal -> `no_move`). Options: (a) each reads "after `refusal_relaunch_max` relaunches, the next refusal"; (b) leave -- A28 classes `factory_refusal` one refusal before C4-1's `no_move`. Taken (a).

## 11. Fix log (r1, t-9626)

- N1 -> C4-1.10, C4-1 K9: one `stops_waived.<stop id>` row per stop (C4-3.2, K5 and P2A-5: p2a2).
- N2 -> C4-1.2, .11, K6: the brief ends with `record.py bind --all`; leftovers in a `findings` row (section 8).
- N9 -> C4-1.12, C4-1.6, K8: an answer under any launch env lifts nothing; the conductor never writes an answer (C4-3.5, .12, K7: p2a2).
- N10 -> C4-1.10, K9: a waived stop confirms nothing (U5), `approved_plan_seq` stays `null`.
- N14 -> C4-1.6, F-2a.1 (Old widened: the frame row is this draft's passage); analogs A1, A26, A28: fork P2A-6.
- U11 -> section 10 (P2A-1, -2 decided; P2A-2 given its Old). U15 -> split into p2a1 / p2a2, P2A-6 marked decided.
- p2b F2 (U1 class, routed by the Lead) -> new C4-1.19: the G4.5-unmet relaunch also covers agent-command runs with no counted re-run, P17's words (C4-4); a `record` run without evidence does not relaunch the critic (kept, marked "by the agent's word, no proof", C4-4, W-383).
- Not fixed: none. Sections 4, 5 compressed for the size cap; section 1 cut to this file's cards.
