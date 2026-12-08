# Spec walk phase 2, row p2a: cards C4-1, C4-2, C4-3 and seams О1, О3 (designer t-9608, 08.12.2026)

Brief: `forge/specs/20261208-spec-walk-p2-4-brief.md` (row p2a of section 2, its section 3 lines for C4-1..C4-3, seams T1, T2, T6 of section 4). Base: branch `w/merge-20261208`, commit cd2b6e0 (phase 1 applied); every "Old" below is quoted from that tree and was found on exactly one line of its file (trail, section 9). Rulings А-Л, decisions 1-10, D-38 and S1-S12 are applied, not re-decided. The applier carries each passage; card ids and headings stay; no heading here starts with a card id.

Contradictions in the brief, answered here:
- О1 and О3 are partly applied already (frame 2b `supplied`, C3-2 "Supplied `tests` inputs", A23's `live_ref`, C4-1's pass lines, C4-3's withdrawal line). Written here only what is open: a supplied row's authorship and applicability, no debt owed by an unentered stage, the agent-path entry and kept output (О1); the pass binding, the `after_critic` return, trusted revocation (О3).
- О3's control "D1 finds the critic-read document over its size" is gone: caps left (decision 2), D1 has no `passes` door (S4); kept as "a pass naming D1 lifts nothing; the door is a fix round".

## 1. Scope, variety walk, invariants

Scope: C4-1, C4-2, C4-3 (part 3b) and, for О1/О3 only, passages in C3-2, C3-3 (part 3) and the frame 2a `refused` row. Changes needed elsewhere are forks (section 10).

Variety walk (frame section 1 axes):
- axes 1 (language, commands), 2 (surface), 4 (code readiness), 12 (craft by risk): untouched.
- axis 3 (runner forms): touched -- a probe's outcome needs no `runner-forms.yaml` row; the critic judges the raw output (Е).
- axis 5 (sources): touched -- supplied material keeps its supplier and applicability (О1).
- axis 6 (destinations): touched -- the critic reads the document at its `delivery` row's `path` (S3).
- axis 7 (rights): touched -- a pass and its revocation are the person's word only; the agent path keeps caps and write scope.
- axis 8 (harness): touched -- `start --route none` works with no host profile.
- axis 9 (stops, forms, who answers): touched -- waiver choice (decision 1), form `collect`, a performer's answer refused.
- axis 10 (document language): untouched in meaning; a form with no `chat_language` version is asked in English, named (PL20).
- axis 11 (groups): touched -- key `parallel_max` (S2).
- axis 13 (no onboarding): kept -- every key read here has a default.

Invariants touched (frame section 1; `factory/RULES.md`), with the change check for the builder's DoD:
- AR-9, RULES "Refusals and doors": every refusal names a usable door -- check: each `refused` clause of C4-1..C4-3 carries one.
- P13: a person's pass continues the work, never in `comparison|night` (Ж) -- check: C4-3 K3, C4-1 edge.
- D-38, decision 1: G6.P and a `critical` question never waived -- check: C4-1 K9, C4-3 K5.
- AR-27, AR-28: a passed debt stays unproven -- check: C4-1 K8.
- AR-1: `refusal_relaunch_max` and the kinds are data rows -- check: no such literal in `run_stage.py`, `ask.py`.
- AR-16, RULES "Text shown to a person": texts only through `ask.py` form rows -- check: no question text outside `questions.yaml`.
- AR-8: the agent-path brief is handed by code -- check: C4-1 K6. P26, AR-7: unchanged.

## 2. Passages

**C4-1** (part 3b, card "Launcher, states, conductor seam")

C4-1.1. Old: "- amended by: A1, A2, A3, A4, A5, A12, A13, A14, A19, A24, A36, A27, A28, A29, A30, A34 (cards"
New: "- amended by: A1, A2, A3, A4, A5, A12, A13, A14, A19, A24, A36, A27, A28, A29, A30, A34, C4-9 (cards"

C4-1.2. Old: "-> journal event (C4-6) -> the performer's return = it asks exit."
New: "-> journal event (C4-6; the launch's `docs_given` event carries `context.py`'s `knowledge_given:` ids, X7) -> the performer's return = it asks exit. `start --story <id> --route none --mode <m>` (О1): the agent-led path, taken when no route row fits the request or the host profile or a capability the request needs is missing: `record.py init` with route `none` (fork P2A-1), one `decisions` row (decision `agent_path`, reason naming the missing route, profile or capability, option `agent_path`, target state none) and the brief printed -- the request verbatim, the record path, the craft page index, the tool command lines (AR-8), the applicable caps and the write scope; nothing is launched through `host_adapter`, no stage is entered or exited."

C4-1.3. Old: "Work with independent inputs can continue while a dependent group waits."
New: "Work with independent inputs can continue while a dependent group waits; groups launch up to key `parallel_max` (C3-6; the stage row's value is its default; S2, ruling К)."

C4-1.4. Old: "Validate supplied prerequisites at the receiving stage. Skipped stages stay unentered."
New: "Validate supplied prerequisites at the receiving stage (C3-2): a supplied row lands through `record.py` with the receiving stage as its `stage` and `obtained_by` naming its supplier, its original id and words kept; a case with an explicit expected effect grounds its check's requirement (G4.1, C3-3); a case with none leaves that conclusion open by the reason "no reliable expectation source" while other work goes on. Skipped stages stay unentered: no `exits` row, and no debt or shortfall is ever owed by a stage that did not run (О1)."

C4-1.5. Old: "met -> `docs_build.py --preview` if the stage has a document (N4), then `in_critic`, or (no critic) build -> after_critic rules;"
New: "met -> `docs_build.py facts` if the stage has a document (written by the performer before its exit rules ended; frame 2c ORDER), then `in_critic`, or (no critic) after_critic rules;"

C4-1.6. Old: "The pass question references this refusal. On a matching trusted live pass, re-check that step, keep the evidence gap and continue if other debts are met. Relaunch for remaining debts; repeated refusal -> `no_move`."
New: "The pass question references this refusal. A pass matches (О3) when its row names the same stage and group, the same rule (its `when` fixes the phase, `exit` or `after_critic`) and the debt's rows, no row it names changed after its answer (each `seq` <= the answer's), it is live (not revoked, C4-3) and its answer is trusted (C4-3). On a match re-check that step: the pass lifts that debt only, every other debt of the step stays, the result stays unproven in the report (the evidence gap kept); a step left with no debt continues where it was refused (`exit` -> `in_critic` or after_critic rules; `after_critic` -> on, the critic's findings and round rows kept, no new round unless the document changed). A pass for another rule, another row or changed inputs, a revoked pass, a performer-written answer, or a pass naming D1 (no `passes` door, frame 2c) lifts nothing. Relaunch for remaining debts; the same set refused `refusal_relaunch_max` (data, 2; a loop threshold, ruling К) times -> `no_move`: the written rows stay, the open debts are named, a person's word relaunches past the threshold (frame 2a)."

C4-1.7. Old: "return -> exit rules, preview rebuilt, then the critic re-checks those findings;"
New: "return -> exit rules, facts rewritten (`docs_build.py facts`), then the critic re-reads the document and re-checks those findings;"

C4-1.8. Old: "At a critic-less stage (a person's "fixes"): relaunch with the words, then build -> after_critic -> back to `at_stop` (N5)."
New: "At a critic-less stage (a person's "fixes"): relaunch with the words, the performer revises the document, facts rewritten -> after_critic -> back to `at_stop` (N5)."

C4-1.9. Old: "`at_stop`: document built and after_critic rules met (N4), `ask.py`;"
New: "`at_stop`: document written and after_critic rules met (D1 incl.), `ask.py`;"

C4-1.10. Old: "old-intent rows staled, `sources` or `plan` reopened; stop -> `stopped`."
New: "old-intent rows staled, `sources` or `plan` reopened; stop -> `stopped`. Waiver (S1; the C3-6 `stops_waived` note): a stop listed in key `stops_waived` with source `answer:<qid>` is not waited on -- `run_stage.py` moves as on approved, writes a journal line and the report line "stop waived by your word <answer id>"; the document is still written, critic-seen and given to the person (frame 2c ORDER). Never waived: G6.P (D-38) -- asked, with the line "G6.P is never waived (W-374); your word <answer id> waived <ids>", the X5 permission per write unchanged; a question asked as `critical` (a question, not a stop; decision 1). In `mode: comparison|night` the key is read as at launch (N9). A later answer revoking the waiver holds from the next stop on."

C4-1.11. Old: "`no_move`: conductor seam. A trusted pass resumes the triggering refused step, including `after_critic`. Missing route, profile or capability permits agent-led work with relevant craft, available inputs and authorized tools. Keep applicable caps and write scope. Report unmeasured guards and preserve results through the existing writer when available."
New: "`no_move`: conductor seam. A matching pass (the `refused` rule above) resumes the triggering refused step, including `after_critic`. Missing route, profile or capability -> the agent-led path (`start --route none`, Delivers): relevant craft, available inputs and authorized tools; applicable caps and write scope kept; unmeasured guards reported. Its output is kept even when the usual launch refuses: rows go through `record.py` as on any road; when `record.py` is unavailable the files stay under the story folder and are bound later by C4-4's rule for evidence obtained while the record is unavailable (T5, p2b); never discarded, never read as a closed stage. One journal line `no_move` (`journal.py write --event no_move`, fields `stage`, `group`, `error` text) when `next` computes `no_move` for a story or group; none when the story's last journal line for this stage and group is already `no_move` with the same error text (read for this dedupe only; the state is computed from C4-1's own inputs, never from that line; C4-9)."

C4-1.12. Old: "what it never does (run commands, cut a context, pass a gate); its rows."
New: "what it never does (run commands, cut a context, pass a gate, offer the person an edit of the factory); its rows: `decisions` (F43); a seam fallback (a question without a class refused twice, K5) -> one `factory_findings` row `kind: conductor_fallback` with the refused question id, through `record.py`; a person's request to change the factory -> one `factory_findings` row `kind: person_words`, her words verbatim, never an offer to edit the factory; with no story open (no record) -> her words verbatim through `collect.py words` (C4-9), never dropped. Kinds by p2c's list (T1). Option `agent_path` when the route, profile or capability is missing (О1)."

C4-1.13. Old: "- deps: C3-1..C3-5, C4-3, C4-5, C4-6;"
New: "- deps: C3-1..C3-6 (C3-6: `stops_waived`, `parallel_max`), C4-3, C4-4 (output kept while the record is unavailable, T5), C4-5, C4-6;"

C4-1.14. Old: "- edges: host launch error or timeout -> `no_move` with the error text;"
New: "- edges: host launch error or timeout -> `no_move` with the error text; context over the window -> never `no_move` (rows by reference, `context.py` exit 0; C3-2, frame 2b);"

C4-1.15. Old: "mode `comparison|night`: no pass or outward permission (frame 2a);"
New: "mode `comparison|night`: no pass or outward permission, door "stop named in the report; the gate stays" (frame 2a, ruling Ж); night rows wait for the night-mode card;"

C4-1.16. Old: "standard route for a full story."
New: "standard route for a full story; a request no route fits -> `--route none` (the agent-led path), never a refusal; `record.py` unavailable on the agent path -> files kept under the story folder, the story never marked exited."

C4-1.17. Old: "An unfamiliar request with authorized native tools can reach its outcome without a matching route or launch profile."
New: "An unfamiliar request with authorized native tools can reach its outcome without a matching route or launch profile. K6 (О1) `start --route none`, no host profile: one `decisions` row `agent_path`, nothing launched, the brief printed, the agent's rows land; `record.py` failing -> files kept, no stage exited. K7 (О1) direct `tests` entry, supplied Z-14 (explicit effect) and Z-15 (none): Z-14's check meets G4.1 through its sourced requirement, `obtained_by` names the supplier, `sources` and `plan` unentered (no `exits` row, no shortfall); Z-15 open by its reason, the rest goes on. K8 (О3) G4.2 debts on CHK-7 and CHK-8, a pass for CHK-7: that debt lifted and unproven in the report, CHK-8's stays; a pass for another rule, row, changed inputs, a performer-written answer, a revoked pass, a pass naming D1 lift nothing; an `after_critic` pass resumes there, round rows kept. K9 waived G3.P: no wait, journal and report lines; G6.P listed: asked, W-374 line; `critical` with a waiver: asked. K10 `no_move` computed twice -> one journal line; a move, then `no_move` -> a second. K11 `docs_given` holds the `knowledge_given:` ids."

C4-1.18. Old: "conductor in/out | 2a seam."
New: "conductor in/out, fallback and `person_words` rows | 2a seam, C4-9; agent-led entry and kept output | О1; supplied case with and without effect | О1, C3-2; pass binding, its controls, `after_critic` return | О3, C4-3; waiver, G6.P, `critical` | S1, D-38; `no_move` line dedupe | C4-9; refusal max and its door | 2a, К.
- project differs: route and stage order -> one for all (P31); no route fits, or no host profile -> `--route none`, never a refusal; parallel groups -> key `parallel_max` (stand practice or the person's word, К); stops -> `stops_waived` (decision 1; never G6.P or `critical`); `refusal_relaunch_max` -> a loop threshold whose door keeps the work (К); supplied material -> the receiving stage, supplier and applicability kept (О1); state names, conductor files, journal lines -> n/a -- package-internal (И); `comparison|night` -> no pass, door named (Ж).
- free agent: no -- one context needs no launcher; `run_stage.py` adds fresh contexts, gates and stops (positions 1, 4, 7) and with no route, profile or capability gives way to the agent path for one `decisions` row.
- third question: `run_stage.py` -- plan position 1, kept by the owner (W-353); also the one entry to the agent-led path; stays.
- error direction (a pass now lifts a debt by its binding; a waiver skips a wait): toward the debt and the wait. Adversarial inputs, inert: a pass naming the debt row plus another (lifts only that debt); an input revised after the answer; `speaker: person` in a performer batch; a pass naming D1; a revoked pass; a `found:` waiver; G6.P in `stops_waived`."

**C4-2** (part 3b, card "Critic, probes, fix rounds")

C4-2.1. Old: "the document preview of G3/G6 (`docs_build.py --preview`, N4);"
New: "at G3/G6 the document file at its `delivery` row's `path` and its facts (`docs_build.py facts`, C3-5; N4);"

C4-2.2. Old: "re-check round sees only the open findings and the rows they name."
New: "re-check round sees only the open findings and the rows they name. C4-2: `critic.py` reads the document file at its `delivery` row's `path` and its facts; on the `critic_findings` round row of that document it writes `doc_sha256`, the sha256 of the file it read -- one round row per document read, a finding or none; a re-read of a changed document is a new round row; it judges that the document agrees with its facts and holds the kept-fixed content rows (P27, G6.C)."

C4-2.3. Old: "run through `run_tests.py`; restore from the copy;"
New: "run the project's test command through `run_tests.py` (it binds the run to the record; any runner); the critic reads that run's result and raw output and judges whether the probed test failed on the planted break (a `runner-forms.yaml` summary helps, never decides; ruling Е, P27); cannot tell -> `impossible` with why; restore from the copy;"

C4-2.4. Old: "- deps: C4-1 (launch road), C4-4, C3-5 (preview);"
New: "- deps: C4-1 (launch road), C4-4, C3-5 (facts), C3-1 (`delivery` row, `doc_sha256`);"

C4-2.5. Old: "K4 round 3 never launched (F8)."
New: "K4 round 3 never launched (F8); K5 each document read yields one round row with `doc_sha256` equal to the read file's sha256, with a finding or none; a re-read of a changed document is a new round row (S3); K6 a probe whose output matches no runner form -> the critic's verdict from the raw output, or `impossible` with why, never `failed` by default."

C4-2.6. Old: "round count, context equality | frame 2c ORDER, 3 G4.C/G4.5, F8, plan V25."
New: "round count, context equality, `doc_sha256` per read, unmatched runner output | frame 2c ORDER, 3 G4.C/G4.5, F8, plan V25, S3, ruling Е.
- project differs: test runner and command -> the project's (a probe runs the project's command; an output no runner form knows is judged by the critic from the raw output, Е); a project lacking the command a probe needs -> `impossible` with why, "not proven" in the report; the document's form and place -> the project's (read at its `delivery` path, S3); gates G3/G4/G6 and fix rounds -> one for all (plan positions 4, 5; F8 a loop threshold whose exit `to_report` keeps the work, К); probe folder -> n/a -- package-internal (И).
- free agent: no -- a free agent reviews its own work in the same context; a fresh critic reading the shown file and probing each autotest is the gate the owner keeps (positions 4, 5; P30); the product is touched only by a probe restored and compared by hash.
- third question: `critic.py` -- a gate; stays."

**C4-3** (part 3b, card "Stops, question forms, `ask.py`")

C4-3.1. Old: "- amended by: A3, A4, A5, A6, A25, A27, A28 (cards"
New: "- amended by: A3, A4, A5, A6, A25, A27, A28, C4-9 (cards"

C4-3.2. Old: "`bug_or_not` (body by `docs_build.py`, C3-5); `conductor` (state in plain words, what was tried)."
New: "`bug_or_not` (body written by the `reds` performer from the bug-draft rows, every draft awaiting G5.P whole; default form `q-bug-or-not.md`; frame 2d); `conductor` (state in plain words, what was tried); `collect` (the collector's two questions, C4-9: asked with `--scope project`, no story needed, answers stored byte-equal under `<work_root>/collect/words/`). No option of any form offers the person an edit of the factory (W-242); an install on her side stays an option (W-231). `approve` gains the closed choice "approve, and do not stop here again" (decision 1, S1): offered at a stop a C3-2 `stop` cell names, never at G6.P (D-38), never on a `critical` question, never in `mode: comparison|night` (N9); on it `ask.py` stores the answer and writes `knowledge.py set stops_waived --value <stop id> --source answer:<qid>`; a waiver or a revocation said in free words elsewhere is confirmed by one question `about: knowledge:stops_waived` before anything is written; a word naming G6.P is stored as said and never applied (S1). A factory-cause question's pass option reads as A28 (b) gives it (PL24, written there)."

C4-3.3. Old: "`ask.py ask --story --form <f> [--doc <id>] --batch <file>` writes the question row and the message;"
New: "`ask.py ask --story <id>|--scope project --form <f> [--doc <id>] --batch <file>` writes the question row and the message (`--scope project`: form `collect` only, no record needed; C4-9 FK5 (a)); a form with no version in `chat_language` is asked in English, never silently (A6 gives the report line, PL20), and `ask.py` writes a `factory_findings` row `kind: template_missing` through `record.py` (PL20's `ask.py` half; under `--scope project` no record exists: fork P2A-4);"

C4-3.4. Old: "a person's tool-written answer that passes a named debt -> `passes` row (rule, rows, words, speaker, stop = question id);"
New: "a person's tool-written answer that passes a named debt -> `passes` row (rule, rows, words, speaker, stop = question id; `stage` and `group` those of the refused step the question references, C4-1), bound to that step and those rows and lifting that debt only (О3); a pass over D1 is never written (no `passes` door, frame 2c): the answer is stored and the person told the door, a fix round;"

C4-3.5. Old: "A performer-provided `--speaker`, quoted document or untrusted import grants no authority."
New: "A performer-provided `--speaker`, quoted document or untrusted import grants no authority: `ask.py answer` run under a performer's launch env (C4-5) is refused, door "put the question to the person with `ask.py ask`; your own view goes in a `findings` row" (О3)."

C4-3.6. Old: "Withdrawal or replacement for the same refusal keeps the old answer for history and invalidates its pass for future work."
New: "Withdrawal or replacement (О3) is the person's only, through `ask.py answer` on the pass's question or on a question `about: pass:<id>` (a revocation said in free words elsewhere is confirmed by that one question first); `ask.py` stales the pass row (`record.py stale <id> --why "revoked: answer <qid>"`; fork P2A-2) and, for a replacement, writes the new pass: the old answer and pass stay for history and lift nothing from then on; the debt shows again at the next exit check that covers it (frame 2c), work done meanwhile keeps its rows, and an outward write the pass allowed and not yet made waits for a new answer."

C4-3.7. Old: "K4 `docs_given` event per message (id, bytes)."
New: "K4 `docs_given` event per message (id, bytes); K5 "approve, and do not stop here again" at G3.P writes `stops_waived` with `answer:<qid>`; at G6.P, on a `critical` question and in comparison it is not offered; K6 a pass row carries the refused step's stage, group, rule and rows; a pass over D1 not written, the door told; K7 `ask.py answer` under a performer launch env refused with its door; a revocation stales the pass and keeps answer and pass in history; K8 form `collect` with `--scope project` and no record; K9 a form with no `chat_language` version -> English and one `template_missing` row; no option text of any form offers an edit of the factory."

C4-3.8. Old: "`holds` naming a missing id -> refused naming it."
New: "`holds` naming a missing id -> refused naming it, door "name a live row id"; a pass answer for a step with no matching refusal -> stored, no pass written, door "answer the question that names the refusal"; a revocation of a revoked pass -> no-op, named."

C4-3.9. Old: "forms x modes, D3 refusal, repeat question, verbatim |"
New: "forms x modes (`collect` and `--scope project` included), D3 refusal, repeat question, verbatim, waiver choice, pass binding and D1, performer-env refusal, revocation, `template_missing` |"

C4-3.10. Old: "quotes and newlines) | rule 11."
New: "quotes and newlines) | rule 11.
- project differs: question forms and V4 options -> the factory's own stop language (И; plan position 7); the person's free words are always accepted and classed by the conductor (the `other` of this vocabulary, Д); stops -> waived by the person's word (decision 1), never G6.P or a `critical` question; the project's approval practice (approvals given in an MR, a chat) -> counts when the trusted ingress relays the person's answer; a found practice never answers a stop or grants a pass (frame 2g); message language -> `chat_language` (A6), a missing version -> English, named (PL20); a body's form (`bug_or_not`) -> the project's or the default (А); `comparison|night` -> no pass or outward option, the stop named in the report (Ж).
- free agent: no -- a free agent asks in chat and keeps no typed answer; `ask.py` keeps the verbatim answer, its scope and the one road for passes, which no found text or performer can forge.
- third question: `ask.py` -- a helper of the record form (plan position 7) and a gate on writers: the only writer of `passes` and of the waiver's source; stays.
- error direction (the waiver choice writes a key that skips a wait; `answer` refuses a performer env): toward asking -- an answer not relayed by the trusted ingress passes nothing; a forged env errs toward refusing (C3-1). Adversarial inputs: `--speaker person` from a performer; a waiver option at G6.P; a free-words "stop asking me" unconfirmed; a performer's revocation."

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

F-2a.1. Old: "| `refused` | exit or `after_critic` with open debts | apply a trusted, applicable pass to its named debt and re-check that step (C4-1); relaunch for remaining debts;"
New: "| `refused` | exit or `after_critic` with open debts | apply a trusted live pass bound to the same step (stage, group, rule) and the same rows, no row it names changed since its answer: it lifts that debt only, the step is re-checked (C4-1), the result stays unproven; a pass for another rule, row or changed inputs, or one revoked by the person's later answer through `ask.py` (C4-3; history kept), lifts nothing; relaunch for remaining debts;"

## 3. Ruling table (t-9212 rows C4-1..C4-3, 14 rows)

| # | inventory row (card, field: quote) | ruling | kept / changed / left: why |
|---|---|---|---|
| 1 | C4-1 Delivers: `<story>/runs/conductor-<n>-in.yaml` | И | kept: internal, no person reads it |
| 2 | C4-1 edges: `comparison\|night`: no pass or outward permission | Ж | kept with its reason; changed: door "stop named in the report; the gate stays" named (AR-9), night rows wait (C4-1.15) |
| 3 | C4-1 edges: standard route for a full story | hard list row 1 (P31) | kept; changed: a request no route fits takes `--route none`, never a refusal (C4-1.16, О1) |
| 4 | C4-1 `no_move`: missing route, profile or capability -> agent-led work | З | kept as `run_stage.py`'s free-agent fallback; changed: verifiable entry and kept output (C4-1.2, .11; О1, T5) |
| 5 | C4-2 Probe: byte copy into `<story>/runs/probes/<probe-id>/` | И | kept: internal; protects the product (restore by hash) |
| 6 | C4-2 Probe: run through `run_tests.py` | Е | changed: any runner; the outcome is the critic's judgment from the raw output, the runner form a helper; cannot tell -> `impossible` (C4-2.3, K6) |
| 7 | C4-2 edges: command the project lacks -> `impossible` with why | Е | kept: debt with continuation, "not proven" (AR-27); the project's command (key `commands` or found) closes it |
| 8 | C4-2 Delivers: `critic.py ... --gate G3\|G4\|G6` | З (gate) | kept: positions 4, 5; reads the file at its `delivery` path (S3) |
| 9 | C4-3 Delivers: forms `critical`, `approve`, `bug_or_not`, `conductor` | И, Д | kept closed (data rows, AR-1) with its `other`: free words never refused, classed by the conductor; changed: `collect` added, no factory edit offered (C4-3.2) |
| 10 | C4-3 `approve`: approved / fixes / partial / intent changed / stop | Д | changed: + "approve, and do not stop here again" (decision 1, S1), not at G6.P or `critical` (C4-3.2) |
| 11 | C4-3 Modes: message to `<story>/runs/questions/<id>.md` | И | kept: comparison and night only, read by the launching model |
| 12 | C4-3 Modes: options never include a pass or outward permission | Ж | kept with its reason; the stop named in the report is the door (frame 2a) |
| 13 | C4-3 `bug_or_not`: body by `docs_build.py` (C3-5) | А | changed: written by the `reds` performer, every draft whole, default form; facts by `docs_build.py facts` (T3) |
| 14 | C4-3 K2: door "cite a document id; put the content in the record" | А | kept: explicit door (d); ids stay ids whatever the project's form (frame 2d) |

## 4. Third question (ruling З), per factory tool these cards own

Written in each card's `third question:` line: `run_stage.py` (C4-1.18: position 1, kept by the owner W-353, entry of the agent path; stays), `critic.py` (C4-2.6: gate; stays), `ask.py` (C4-3.10: record-form helper and gate on writers; stays). `conductor.md` (a craft page) and `questions.yaml` (data) are not tools.

## 5. Amend lines of brief section 3, taken

| card | amend line | taken in | how |
|---|---|---|---|
| C4-1 | p1a C4-1 (facts; waiver per S1) | C4-1.5, .7-.10 | as given; every "preview"/"build" of the card replaced (Fix the class) |
| C4-1 | p1b C4-1 (`knowledge_given:`; waiver move; `parallel_max` key) | C4-1.2, .10, .3 | as given |
| C4-1 | p1c C4-1 (`refusal_relaunch_max` door F14; no window `no_move` F16) | C4-1.6, .14 | as given; door text frame 2a's |
| C4-1 | C4-9 (`conductor_fallback`, `person_words`; `no_move` line, dedupe) | C4-1.12, .11, K10 | as given; kinds by p2c (T1) |
| C4-2 | p1a C4-2 (S3 line verbatim) | C4-2.2 | verbatim; context item and deps adapted (C4-2.1, .4: the preview is gone) |
| C4-3 | p1a C4-3 (`bug_or_not` by `reds`; waiver per S1) | C4-3.2 | as given, applied frame 2d wording |
| C4-3 | p1b C4-3 (waive choice, `knowledge.py set`, confirmation) | C4-3.2 | as given; G6.P, `critical`, comparison exclusions from S1, D-38, N9 |
| C4-3 | C4-9 (`collect`, `--scope project`, `template_missing` PL20, PL24, no factory edit) | C4-3.2, .3 | as given; PL24 cited (A28 writes it); story-less `template_missing` -> fork P2A-4 |

## 6. Edges and invariants

| edge (dispatch) | where | invariant kept |
|---|---|---|
| supplied case with an explicit expected effect -> bound to its source, authorship and applicability kept, no earlier stage marked done | C4-1.4, C3-2.1-.2, C3-3.1, K7, K13 | AR-26, P23 (traceability); C4-1 "skipped stages stay unentered" |
| supplied case with no expected effect -> conclusion open | C4-1.4, C3-3.1, K13 | AR-27, AR-28 (unknown never passes) |
| request with no route -> agent path, output kept even when the usual launch refuses | C4-1.2, .11, .16, K6 | P22 (one seam), AR-8, RULES "the run must not suffer" |
| person's pass binds to the same step and row, lifts that debt only | frame 2a, C4-1.6, C4-3.4, K8, C4-3 K6 | P13, AR-27 (result stays unproven) |
| performer's forged answer -> refused with a door | C4-3.5, C3-1 N6 (unchanged), K7 | AR-9, RULES "Refusals and doors" |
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

Factory files these cards own (not built; readers by the cards): `run_stage.py` -- the session and the person (C4-1), `test_run_stage.py`; `conductor.md` -- conductor launches via `context.py`; `critic.py` -- `run_stage.py`; `questions.yaml` -- `ask.py`, A28's forms, `conductor.md`, C4-9's skill; `ask.py` -- `run_stage.py`, the conductor, C4-9's skill. All change in this stream only in text.

## 8. Small choices closed (no design weight)

- The agent-path entry reuses `decisions` (frame 2a, F43) rather than a new section or journal kind: one existing writer, no change to C4-6's closed kind list.
- A pass's step is (stage, group, rule): the rule's `when` already fixes the phase, so no new field.
- "Inputs unchanged" is read as A28 reads "settled": each named row's `seq` <= the answer's.
- C4-9 is added to the amended-by lines of C4-1 and C4-3 (its `amends:` line names both).
- New K ids continue each card's own numbering (C4-1 K6-K11, C4-2 K5-K6, C4-3 K5-K9, C3-3 K13).

## 9. Trail

Read whole or in the named ranges: the brief; plan v6 sections "Что меняется" to "Что осталось"; seams S1-S12; the manual review (table and "Открытые стыки"); p1a/p1b/p1c section 5 lines for C4-1..C4-3 and p1c F14-F16, F21, C8-C13; L-15 drafts (problems-apart PL table and events E1-E11, collector C4-9 card); t-9212 summary and rows C4-1..C4-3; tools table t-9587; base tree: part 3b (C4-1..C4-4), part 3 (C3-1..C3-3, C3-6 `stops_waived`), frame 1, 2a-2g, 3 (head), A23 (part 4-2), A28 (part 8, by grep), `factory/RULES.md` (refusals, text shown, delivery); `forge/tools/dispatch.py` (READER_ROOTS), `forge/tools/refs.py` (heading form).
Old checks: all 39 Olds (part 3b 34, part 3 4, frame 1) searched with Grep in their base files (escaped literals joined by `|`, `-o`, 6 calls): each printed exactly one match on one line. `grep -F -c` itself and `refs.py check` with the draft in place: `estimate, not verified` -- the Lead runs `git -C /home/user/wt/merge-20261208 grep -F -c "<old>" <file>` per Old and `python -B forge/tools/refs.py check` (no shell in this role).

## 10. Forks (last)

P2A-1. Route value for the agent-led path (C4-1.2 writes `route none`; frame 2b says "only `story` now"; C3-1 `init --route <id>`). Options: (a) a data row in `routes.yaml`: `none: []` (no stage), frame 2b "Route: `id`, `stages`; only `story` now." -> "Route: `id`, `stages`; `story`, and `none` (no stage: the agent-led path, C4-1)." -- no special value in code (AR-1); (b) a header value `route: none` outside `routes.yaml` (C3-1 schema enum) -- a special case in code; (c) no record on the agent path -- output in loose files, the one writer lost. Recommended (a). Writers: frame 2b and C3-2 are phase-1 files; the Lead routes.

P2A-2. Revocation stales a `passes` row (C4-3.6); C3-1 gates `add` of `passes` to `ask.py` but not `stale`. Options: (a) C3-1 writer-bound line gains: "; `stale` of a `passes` row likewise only through `ask.py` (a revocation, C4-3); a performer's `stale` of it refused, door "ask the person (ask.py)"" -- the edge "revocation by the person only" holds in code; (b) no gate -- a performer's stale only reopens a debt (errs toward the debt) but erases the person's decision without her word. Recommended (a). Writer: C3-1 (phase 1).

P2A-3. Frame 2d lists the question forms `critical`, `approve`, `bug_or_not`, `conductor`; C4-3 now adds `collect` (C4-9). Options: (a) frame 2d "Question forms, not documents: `critical`, `approve`, `bug_or_not`, `conductor`." -> "Question forms, not documents: `critical`, `approve`, `bug_or_not`, `conductor`, `collect` (C4-9, project scope)." (b) leave 2d as is -- two lists of forms disagree. Recommended (a). Writer: frame 2d (phase 1) or p2c with C4-9; the Lead routes.

P2A-4. `template_missing` for a form asked with `--scope project` (no story, no record to hold the row). Options: (a) the operator line `template_missing: <form> <lang>` on stderr only -- the person still sees "asked in English" in the message; the factory row is lost; (b) `ask.py` writes one line file `<work_root>/collect/words/<stamp>-template_missing.txt` that `collect.py pack` takes with her words -- needs a set row in C4-9's `collect-sets.yaml` (p2c); (c) no project-scope form without every language version -- blocks the collector. Recommended (b); cost: one set row and one K row in C4-9. Until decided C4-3.3 points here.
