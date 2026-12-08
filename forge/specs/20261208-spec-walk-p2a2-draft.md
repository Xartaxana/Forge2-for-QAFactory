# Spec walk phase 2, row p2a, part 2 of 2: cards C4-2, C4-3; seam О3 (designer t-9608, 08.12.2026)

## Revision r1

Fix round t-9626 (review t-9621; rulings U1, U11 of `forge/specs/20261208-spec-walk-p2-4-seams.md`): section 11, one line each. Split by ruling U15 (draft over the cap): this file holds C4-2, C4-3 and forks P2A-3, -4, -5; C4-1, C3-2, C3-3, frame 2a and forks P2A-1, -2, -6 are in `forge/specs/20261208-spec-walk-p2a1-draft.md` (p2a1). Text moved, no logic added; a C4-1.*, C3-2.*, C3-3.*, F-2a.* or P2A-1, -2, -6 id cited here lives in p2a1.

Brief: `forge/specs/20261208-spec-walk-p2-4-brief.md` (row p2a of section 2, its section 3 lines for C4-1..C4-3, seams T1, T2, T6 of section 4). Base: branch `w/merge-20261208`, commit cd2b6e0 (phase 1 applied); every "Old" below is quoted from that tree and was found on exactly one line of its file (trail, section 9). Rulings А-Л, decisions 1-10, D-38 and S1-S12 are applied, not re-decided. The applier carries each passage; card ids and headings stay; no heading here starts with a card id.

Contradictions in the brief, answered here:
- О1 and О3 are partly applied already (frame 2b `supplied`, C3-2 "Supplied `tests` inputs", A23's `live_ref`, C4-1's pass lines, C4-3's withdrawal line). Written here only what is open: a supplied row's authorship and applicability, no debt owed by an unentered stage, the agent-path entry and kept output (О1); the pass binding, the `after_critic` return, trusted revocation (О3).
- О3's control "D1 finds the critic-read document over its size" is gone: caps left (decision 2), D1 has no `passes` door (S4); kept as "a pass naming D1 lifts nothing; the door is a fix round".

## 1. Scope, variety walk, invariants

Scope: C4-2, C4-3 (part 3b). Changes needed elsewhere are forks (section 10).

Variety walk (frame section 1 axes):
- axes 1 (language, commands), 2 (surface), 4 (code readiness), 12 (craft by risk): untouched; axes 5 (sources), 8 (harness), 11 (groups): untouched here (C4-1, C3-2: p2a1).
- axis 3 (runner forms): touched -- a probe's outcome needs no `runner-forms.yaml` row; the critic judges the raw output (Е).
- axis 6 (destinations): touched -- the critic reads the document at its `delivery` row's `path` (S3).
- axis 7 (rights): touched -- a pass and its revocation are the person's word only.
- axis 9 (stops, forms, who answers): touched -- waiver choice (decision 1), form `collect`, a performer's answer refused.
- axis 10 (document language): untouched in meaning; a form with no `chat_language` version is asked in English, named (PL20).
- axis 13 (no onboarding): kept -- every key read here has a default.

Invariants touched (frame section 1; `factory/RULES.md`), with the change check for the builder's DoD:
- AR-9, RULES "Refusals and doors": every refusal names a usable door -- check: each `refused` clause of C4-2, C4-3 carries one.
- P13: a person's pass continues the work, never in `comparison|night` (Ж) -- check: C4-3 K3.
- D-38, decision 1: G6.P and a `critical` question never waived -- check: C4-3 K5.
- AR-1: the kinds are data rows -- check: no such literal in `ask.py`.
- AR-16, RULES "Text shown to a person": texts only through `ask.py` form rows -- check: no question text outside `questions.yaml`.
- P26, AR-7: unchanged.

## 2. Passages

**C4-2** (part 3b, card "Critic, probes, fix rounds")

C4-2.1. Old: "the document preview of G3/G6 (`docs_build.py --preview`, N4);"
New: "at G3/G6 the document file at its `delivery` row's `path` and its facts (`docs_build.py facts`, C3-5; N4);"

C4-2.2. Old: "re-check round sees only the open findings and the rows they name."
New: "re-check round sees only the open findings and the rows they name. C4-2: `critic.py` reads the document file at its `delivery` row's `path` and its facts; on the `critic_findings` round row of that document it writes `doc_sha256`, the sha256 of the file it read -- one round row per document read, a finding or none; a re-read of a changed document is a new round row; it judges that the document agrees with its facts and holds the kept-fixed content rows (P27, G6.C)."

C4-2.3. Old: "run through `run_tests.py`; restore from the copy;"
New: "run the project's test command through `run_tests.py` (it binds the run to the record; any runner); the critic reads that run's result and raw output and judges whether the probed test failed on the planted break (a `runner-forms.yaml` summary helps, never decides; ruling Е, P27); cannot tell -> `impossible` with why; restore from the copy;"

C4-2.4. Old: "- deps: C4-1 (launch road), C4-4, C3-5 (preview);"
New: "- deps: C4-1 (launch road), C4-4 (`--rerun-of`; a `record` run's evidence or its "no proof" mark; T5, W-383), C3-5 (facts), C3-1 (`delivery` row, `doc_sha256`);"

C4-2.5. Old: "K4 round 3 never launched (F8)."
New: "K4 round 3 never launched (F8); K5 each document read yields one round row with `doc_sha256` equal to the read file's sha256, with a finding or none; a re-read of a changed document is a new round row (S3); K6 a probe whose output matches no runner form -> the critic's verdict from the raw output, or `impossible` with why, never `failed` by default; K7 a `command_from: agent` run -> one re-run row (`rerun_of`) before the probes and the critic's verdict on both outputs; a `record` run -> its evidence opened, no re-run; a `record` run with no evidence -> kept, marked "by the agent's word, no proof" (C4-4), no relaunch; a probe counted as neither."

C4-2.6. Old: "round count, context equality | frame 2c ORDER, 3 G4.C/G4.5, F8, plan V25."
New: "round count, context equality, `doc_sha256` per read, unmatched runner output, re-run, `record` evidence and its "no proof" mark | frame 2c ORDER, 3 G4.C/G4.5, F8, plan V25, S3, ruling Е, T5, W-383.
- project differs: test runner and command -> the project's (a probe runs the project's command; an output no runner form knows is judged by the critic from the raw output, Е); tests code cannot reach (CI, a remote stand) -> a `record` run, its evidence opened by the critic, or with none kept and marked "by the agent's word, no proof" (C4-4, T5, W-383); a project lacking the command a probe needs -> `impossible` with why, "not proven" in the report; the document's form and place -> the project's (read at its `delivery` path, S3); gates G3/G4/G6 and fix rounds -> one for all (plan positions 4, 5; F8 a loop threshold whose exit `to_report` keeps the work, К); probe folder -> n/a -- package-internal (И).
- free agent: no -- a free agent reviews its own work in the same context; a fresh critic reading the shown file and probing each autotest is the gate the owner keeps (positions 4, 5; P30); the product is touched only by a probe restored and compared by hash.
- third question: `critic.py` -- a gate; stays."

C4-2.7. Old: "relaunched for the unprobed tests only, counted in F8 (N5)."
New: "relaunched for the unprobed tests and the agent-command runs with no counted re-run only (C4-4), counted in F8 (N5). Re-run and evidence (C4-4 names the runs, T5; owner word W-379): for a run with `command_from: agent` the critic, before its probes, re-runs one test it picks on the intact tree (`run_tests.py run --rerun-of <run-id>`) and judges the two outputs (the tool prints only same / differs / unknown per test; P27); for a `record` run it opens the linked evidence that exists (G4.C) and owes no re-run; a `record` run with none is never dropped: kept and shown marked "by the agent's word, no proof" (C4-4, owner word W-383); a probe replaces neither: it shows a test can fail, not that a pass happened."

**C4-3** (part 3b, card "Stops, question forms, `ask.py`")

C4-3.1. Old: "- amended by: A3, A4, A5, A6, A25, A27, A28 (cards"
New: "- amended by: A3, A4, A5, A6, A25, A27, A28, C4-9 (cards"

C4-3.2. Old: "`bug_or_not` (body by `docs_build.py`, C3-5); `conductor` (state in plain words, what was tried)."
New: "`bug_or_not` (body written by the `reds` performer from the bug-draft rows, every draft awaiting G5.P whole; default form `q-bug-or-not.md`; frame 2d); `conductor` (state in plain words, what was tried); `collect` (the collector's two questions, C4-9: asked with `--scope project`, no story needed, answers stored byte-equal under `<work_root>/collect/words/`). No option of any form offers the person an edit of the factory (W-242); an install on her side stays an option (W-231). `approve` gains the closed choice "approve, and do not stop here again" (decision 1, S1): offered at a stop a C3-2 `stop` cell names, never at G6.P (D-38), never on a `critical` question, never in `mode: comparison|night` (N9); on it `ask.py` stores the answer and writes `knowledge.py set stops_waived.<stop id> --value waived --source answer:<qid>` (one row per stop, each with its own answer; a revocation writes `asked`; fork P2A-5); a waiver or a revocation said in free words elsewhere is confirmed by one question `about: knowledge:stops_waived` before anything is written; a word naming G6.P is stored as said and never applied (S1). A factory-cause question's pass option reads as A28 (b) gives it (PL24, written there)."

C4-3.3. Old: "`ask.py ask --story --form <f> [--doc <id>] --batch <file>` writes the question row and the message;"
New: "`ask.py ask --story <id>|--scope project --form <f> [--doc <id>] --batch <file>` writes the question row and the message (`--scope project`: form `collect` only, no record row: the question and its answers are files under `<work_root>/collect/words/`, C4-9 FK5 (a)); a form with no version in `chat_language` is asked in English, never silently (A6 gives the report line, PL20), and `ask.py` writes a `factory_findings` row `kind: template_missing` through `record.py` (PL20's `ask.py` half); under `--scope project` the same fact as one line file `<work_root>/collect/words/<stamp>-template_missing.txt`, packed with her words (C4-9 keeps `collect/words/*` taken; P2A-4 (b));"

C4-3.4. Old: "a person's tool-written answer that passes a named debt -> `passes` row (rule, rows, words, speaker, stop = question id);"
New: "a person's tool-written answer that passes a named debt -> `passes` row (rule, rows, words, speaker, stop = question id; `stage` and `group` those of the refused step the question references, C4-1), bound to that step and those rows and lifting that debt only (О3); a pass over D1 is never written (no `passes` door, frame 2c): the answer is stored and the person told the door, a fix round;"

C4-3.5. Old: "A performer-provided `--speaker`, quoted document or untrusted import grants no authority."
New: "A performer-provided `--speaker`, quoted document or untrusted import grants no authority: `ask.py answer` run under any launch env (performer, critic or conductor: the `FACTORY_*` env of a C4-1 launch, C4-5) is refused, door "put the question to the person with `ask.py ask`; your own view goes in a `findings` row"; the session, the trusted ingress, writes the person's reply, the conductor only classes a free-words reply (C4-1; О3)."

C4-3.6. Old: "Withdrawal or replacement for the same refusal keeps the old answer for history and invalidates its pass for future work."
New: "Withdrawal or replacement (О3) is the person's only, through `ask.py answer` on the pass's question or on a question `about: pass:<id>` (a revocation said in free words elsewhere is confirmed by that one question first); `ask.py` stales the pass row (`record.py stale <id> --why "revoked: answer <qid>"`; fork P2A-2) and, for a replacement, writes the new pass: the old answer and pass stay for history and lift nothing from then on; the debt shows again at the next exit check that covers it (frame 2c), work done meanwhile keeps its rows, and an outward write the pass allowed and not yet made waits for a new answer."

C4-3.7. Old: "K4 `docs_given` event per message (id, bytes)."
New: "K4 `docs_given` event per message (id, bytes); K5 "approve, and do not stop here again" at G3.P writes `stops_waived.G3.P` with `answer:<qid>`; G1.P waived by Q-1, then G3.P by Q-5 -> both rows live, each its own answer; at G6.P, on a `critical` question and in comparison it is not offered; K6 a pass row carries the refused step's stage, group, rule and rows; a pass over D1 not written, the door told; K7 `ask.py answer` under a performer, critic or conductor launch env refused with its door, the same reply from the session stored; a revocation stales the pass and keeps answer and pass in history; K8 form `collect` with `--scope project` and no record: question and answers as files under `collect/words/`, no record row; K9 a form with no `chat_language` version -> English and one `template_missing` row (under `--scope project` the line file); no option text of any form offers an edit of the factory."

C4-3.8. Old: "`holds` naming a missing id -> refused naming it."
New: "`holds` naming a missing id -> refused naming it, door "name a live row id"; a pass answer for a step with no matching refusal -> stored, no pass written, door "answer the question that names the refusal"; a revocation of a revoked pass -> no-op, named."

C4-3.9. Old: "forms x modes, D3 refusal, repeat question, verbatim |"
New: "forms x modes (`collect` and `--scope project` included), D3 refusal, repeat question, verbatim, waiver choice, pass binding and D1, launch-env refusal, revocation, `template_missing` |"

C4-3.10. Old: "quotes and newlines) | rule 11."
New: "quotes and newlines) | rule 11.
- project differs: question forms and V4 options -> the factory's own stop language (И; plan position 7); the person's free words are always accepted and classed by the conductor (the `other` of this vocabulary, Д); stops -> waived by the person's word (decision 1), never G6.P or a `critical` question; the project's approval practice (approvals given in an MR, a chat) -> counts when the trusted ingress relays the person's answer; a found practice never answers a stop or grants a pass (frame 2g); message language -> `chat_language` (A6), a missing version -> English, named (PL20); a body's form (`bug_or_not`) -> the project's or the default (А); `comparison|night` -> no pass or outward option, the stop named in the report (Ж).
- free agent: no -- a free agent asks in chat and keeps no typed answer; `ask.py` keeps the verbatim answer, its scope and the one road for passes, which no found text or performer can forge.
- third question: `ask.py` -- a helper of the record form (plan position 7) and a gate on writers: the only writer of `passes` and of the waiver's source; stays.
- error direction (the waiver choice writes a key that skips a wait; `answer` refuses any launch env): toward asking -- an answer not written by the trusted ingress passes nothing; a forged env errs toward refusing (C3-1). Adversarial inputs: `--speaker person` from a performer; an answer from a conductor launch; a waiver option at G6.P; a free-words "stop asking me" unconfirmed; a performer's revocation."

C4-3.11. Old: "`ask.py answer --question <id> --words "<verbatim>" --speaker <who> [--option <id>]` stores the answer byte-equal with `executor` (the stage that acts);"
New: "`ask.py answer --question <id> [--scope project] --words "<verbatim>" --speaker <who> [--option <id>]` stores the answer byte-equal with `executor` (the stage that acts); with `--scope project` (form `collect`) her words go byte-equal to the files C4-9 names (`<work_root>/collect/words/<stamp>-problems.txt`, `-suggestions.txt`), no record row;"

C4-3.12. Old: "the conductor relays the person's verbatim reply to this writer;"
New: "the session (the trusted ingress) writes the person's verbatim reply through this writer, the conductor only classes a free-words reply (C4-1);"

## 3. Ruling table (t-9212 rows C4-1..C4-3: rows 5-14 of 14 here, rows 1-4 in p2a1)

| # | inventory row (card, field: quote) | ruling | kept / changed / left: why |
|---|---|---|---|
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

In each card's `third question:` line (C4-2.6, C4-3.10); `questions.yaml` (data) is not a tool.

## 5. Amend lines of brief section 3, taken

- C4-2: p1a (S3 line) -> C4-2.2 verbatim; .1, .4 adapted (the preview is gone).
- C4-3: p1a (`bug_or_not` by `reds`; waiver) and p1b (waive choice, `knowledge.py set`, confirmation) -> C4-3.2, exclusions from S1, D-38, N9; C4-9 (`collect`, `--scope project`, `template_missing`, PL24, no factory edit) -> .2, .3, .11, PL24 cited (A28 writes it), story-less `template_missing` by P2A-4 (b).

## 6. Edges and invariants

C4-1 and frame 2a places named below are in p2a1.

| edge (dispatch) | where | invariant kept |
|---|---|---|
| person's pass binds to the same step and row, lifts that debt only | frame 2a, C4-1.6, C4-3.4, K8, C4-3 K6 | P13, AR-27 (result stays unproven) |
| answer under any launch env -> refused with a door; the session writes the reply | C4-3.5, .12, C4-1.12, C3-1 N6 (unchanged), K7 | AR-9, RULES "Refusals and doors" |
| two waivers -> each stop its own row and answer | C4-3.2, C4-1.10, K9, C4-3 K5 | S1 |
| agent-command run / `record` run at G4 -> one re-run / evidence opened, none -> kept, marked "no proof"; never a probe | C4-2.7, K7 | AR-27, P26, W-383 |
| revocation by the person only, through `ask.py` | C4-3.6, fork P2A-2 | P13; history kept (frame 2a "Derived") |
| G6.P never waived | C4-1.10, C4-3.2, K9, C4-3 K5 | D-38 |
| a critical question never waived | C4-1.10, C4-3.2, K9 | decision 1 |
| pass naming D1 | C4-1.6, C4-3.4 | S4 (D1's door is the critic's read) |
| `comparison\|night` | C4-1.15, C4-3.2 | Ж, P8 |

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
- C4-2.7: C4-4, G4.5, C3-3 predicate line (p2b) name the runs; A34 (p4), A28 (p3c), A9 (p2e) cite C4-4 -- unchanged here.
- C4-3.3, .11: C4-9 (p2c) reads them, no text of its own (Q21).
- C3-6 `stops_waived` note and K, p2e's adversarial line: change by P2A-5 only.
- `forge/specs/20261126-forge2-amended-by-map.md`: changes in phase 5 (C4-9 joins C4-1's and C4-3's amenders).

Factory files these cards own (not built; readers by the cards): `critic.py` -- `run_stage.py`; `questions.yaml` -- `ask.py`, A28's forms, `conductor.md`, C4-9's skill; `ask.py` -- `run_stage.py`, the conductor, C4-9's skill. All change in this stream only in text.

## 8. Small choices closed (no design weight)

- C4-9 is added to the amended-by lines of C4-1 and C4-3 (its `amends:` line names both).
- New K ids continue each card's own numbering (C4-2 K5-K7, C4-3 K5-K9); r1 passages C4-2.7, C4-3.11, .12 likewise.

## 9. Trail

Read whole or in the named ranges: the brief; plan v6 sections "Что меняется" to "Что осталось"; seams S1-S12; the manual review (table and "Открытые стыки"); p1a/p1b/p1c section 5 lines for C4-1..C4-3 and p1c F14-F16, F21, C8-C13; L-15 drafts (problems-apart PL table and events E1-E11, collector C4-9 card); t-9212 summary and rows C4-1..C4-3; tools table t-9587; base tree: part 3b (C4-1..C4-4), part 3 (C3-1..C3-3, C3-6 `stops_waived`), frame 1, 2a-2g, 3 (head), A23 (part 4-2), A28 (part 8, by grep), `factory/RULES.md` (refusals, text shown, delivery); `forge/tools/dispatch.py` (READER_ROOTS), `forge/tools/refs.py` (heading form).
Old checks: all 39 Olds of the unsplit draft (part 3b 34, part 3 4, frame 1; 16 of them here, all part 3b) searched with Grep in their base files (escaped literals joined by `|`, `-o`, 6 calls): each printed exactly one match on one line. `grep -F -c` itself and `refs.py check` with the draft in place: `estimate, not verified` -- the Lead runs `git -C /home/user/wt/merge-20261208 grep -F -c "<old>" <file>` per Old and `python -B forge/tools/refs.py check` (no shell in this role).
Fix round t-9626: the review t-9621, the seams file, p2b (P10 `bind`, F2), the collector card (Q21, Delivers), `forge/owner-words.yaml` (W-379); base: C3-1 writer-bound line, C3-6 `stops_waived` note and `set`, C4-1..C4-3, frame `refused` row, every `approved_plan_seq` and `refusal_relaunch_max` hit. New Olds (here: C4-2.7, C4-3.11, .12, P2A-5) Grep'd as escaped literals: one hit each in base `forge/specs`, 0 in sibling drafts `20261208-spec-walk-p[234]*` (control: this draft hits).

## 10. Forks (last)

P2A-3 and P2A-4 are decided (U11), P2A-5 (U15); kept here as the texts to apply (phase-1 files; the Lead applies them); the options not taken stand in the r0 draft at 0a0e410.

P2A-3 (a). Frame 2d Old "Question forms, not documents: `critical`, `approve`, `bug_or_not`, `conductor`." -> "Question forms, not documents: `critical`, `approve`, `bug_or_not`, `conductor`, `collect` (C4-9, project scope)."

P2A-4 (b). `template_missing` under `--scope project` is one line file `<work_root>/collect/words/<stamp>-template_missing.txt` that `collect.py pack` takes with her words (C4-3.3); cost one K row in C4-9 (p2c), no set row: the collector card's Q21 keeps `collect/words/*` taken.

P2A-5 (review N1; C3-6 is phase 1's; decided (a), U15: the Lead applies). `set stops_waived --value <stop id>` writes one value row: a second waiver replaces the first and its answer (G1.P by Q-1, then G3.P by Q-5: G1.P asked again, Q-5 cited for it). Options: (a) a map through the existing `set <key>[.<field>]` (field = the stop id after the first dot): C3-6 note Old "`stops_waived` (S1): a list of stop ids (C3-2 `stop` column);" -> "`stops_waived` (S1): a map stop id -> `waived|asked` (C3-2 `stop` column), one `set stops_waived.<stop id>` row per stop, each with its own `answer:<qid>`;"; C3-6's K `set stops_waived --value G6.P` and p2e's adversarial `set stops_waived --value G3.P` take that form; (b) `ask.py` rewrites the whole list each time -- one source for all, the report cites the wrong answer; (c) a new `knowledge.py` verb -- a second road for one key. Taken (a); C4-1.10, C4-3.2, K9, C4-3 K5 are written to it.

## 11. Fix log (r1, t-9626)

- N1 -> C4-3.2, C4-3 K5: one `stops_waived.<stop id>` row per stop; C3-6's text: P2A-5 (C4-1.10, K9: p2a1).
- N7 (p2a part) -> C4-2.7: the critic's act only, C4-4 names the runs (T5).
- N8 -> C4-3.3, C4-3.11, C4-3 K8: `--scope project` question and answers as C4-9's files, no record row.
- N9 -> C4-3.5, .12, K7: any launch env refused; the session writes, the conductor classes (C4-1.12, .6, K8: p2a1).
- U1 -> C4-2.7, .4, .5 (K7), .6. U11 -> section 10 (P2A-3, -4 decided), C4-3.3, K9. U15 -> split into p2a1 / p2a2, P2A-5 marked decided.
- p2b F2 (U1 class, routed by the Lead) -> C4-2.7's first clause: the G4.5-unmet relaunch also covers agent-command runs with no counted re-run, P17's words (C4-4); a `record` run without evidence does not relaunch the critic (G4.5 covers re-runs only).
- W-383 -> C4-2.7, .4, .5 (K7), .6 (test row, project differs), section 6: a `record` run without evidence is never dropped, kept and shown "by the agent's word, no proof" (C4-4); the critic opens the evidence that exists, owes no re-run.
- Not fixed: none. Sections 4, 5 compressed for the size cap; section 1 cut to this file's cards.
