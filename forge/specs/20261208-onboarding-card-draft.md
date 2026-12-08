# Onboarding card OB-1: route `onboarding`, its stage and topics (t-9778JGZ, designer draft r2, 08.12.2026)

## Revision r3 (re-review t-9794JGZ; the Lead's fix after two designer rejects)
- F15, F17 -> ratchet line, F-OB8 (W-409JGZ)
- F16 -> Start, OB-P17, dependency note: header `follows: onboarding`, the brief prints the request's route (PN-2)
- F18 -> step 2: entries from the batch's printed ids
- F19 -> step 3: C3-6 CALLERS, GK-1 (W-405JGZ)
- F20 -> step 3: the answer id in `needs`
- F8, F10 (Lead) -> OB-P10 cites C4-13; card C4-12 (heading `### C4-12`, removed at placement), in every New

## Revision r2
Review t-9782JGZ; rulings W-403JGZ, W-404JGZ, the Lead's F-OB3 (b). Section 1 changed: rewritten whole; passage ids kept (OB-P8, OB-P9 split), new OB-P13..OB-P21.
- F1 -> `ask: always` topic passes with `not_applicable`/`done` naming an answer id -> gate row, OB-P4, K2
- F2 -> `ask.py` writes `answer:<story>/<qid>`; unqualified, no `FACTORY_STORY` -> refused with door -> OB-P9a, OB-P14, OB-P15, K4, K5
- F3 -> step 4 reads `knowledge.py list`; X7 only for delivered entries -> step 4, K2
- F4, W-404JGZ -> F-OB6 ruled (a), node HP-1, (b) deleted -> section 5, OB-P10, Start
- F5, F-OB3 (b) -> line defined, once by construction, silent in comparison and night -> OB-P17, K8, axis 13
- F6 -> 2g defines the stored form; P13, 2c `at_stop`, C3-6 column, C4-1 waiver as readers -> OB-P13, section 7
- F7 -> topics-file refusal only for route `onboarding`, door "install the package again" -> gate row, K1
- F8 -> session's confirming questions not counted; door in plain words -> OB-P12, K3
- F9, W-403JGZ -> F-OB5 ruled, W-398JGZ quoted -> section 5, Start, trace 3
- F10 -> over-cap and `unavailable` topics write entries for their `else` stage -> steps 1-2, OB-P19
- F11 -> b14-b16 dropped with reasons -> dropped list
- F12 -> node OB-2 (dependency) -> trace 2
- F13 -> OB.1 = `knowledge_outcome` with gate-row arguments -> OB-P16, gate row
- F14 -> OB-P18, OB-P19, OB-P20, analog OB-P21; `keys` column filled, readers named -> table
- F15 -> `ratchet:` line; over the ceiling before OB.1 -> F-OB8
- seam OB-1c -> pasted-secret answer row: OB-2 -> edges
- the Lead's note, W-408JGZ (F-HP2) -> the profile step asks once, then writes the hook registration; dependency note only, the passage HP-1's -> harness row, Start, OB-P10, trace 3; plan-key tokens rewritten (refs.py)

**Dependency notes** (no passage here): C4-1 agent-led path text with W-403JGZ's correction, its brief printing the stages of the route the request fits (`onboarding` included) and the record header `follows: <route>` -- PN-2; unknown-harness profile card, its one hook-registration question and write (W-408JGZ), C4-5 host-profile sentences, A19 except OB-P10 -- HP-1; C2 plan and tests no-base passage (W-23 build half, a tests root with its own manifest) and the `ask.py` answer row holding a pasted secret -- OB-2; asked-stop and `at_stop` disagreement texts -- SF-1 (OB-P17 sits in C4-3 Modes, untouched by SF-1's draft).

## 1. Scope, variety walk, invariants

Node OB-1 of worklist L-169JGZ (owner:W-393JGZ). **Adds:** card OB-1, row OB.1, stage field `questions_max`, `about: onboard:<topic>`, stored source `answer:<story>/<qid>` (note N1), the not-onboarded line. **Amends:** frame 2b, 2g, 3, 4, 5; C2-2, C3-1, C3-2, C3-3, C3-6, A10, A19, C4-1, C4-3, C4-11.

**Contradictions** (resolved): 2g "phase 5" vs W-393JGZ -> OB-P2, phase number t-9776JGZ's; W-392JGZ vs a route row -> W-393JGZ later; W-398JGZ vs a red probe -> W-403JGZ; phase-9 harness node -> W-404JGZ; the hooks plan's model line vs W-399JGZ -> no model question; plan V11 / W-23 vs W-397JGZ, A10 -> F-OB2; "6 start questions of 43" -> recon t-1893 gives the count only, comparison the Architect's (OB-1a); old summary gate (recon a3) vs BOOT stops -> no stop (F-OB7); `gate_rules` ceiling -> F-OB8.

**Variety walk** (frame section 1):
- axis 1: held by key|role -- `commands` found, one test run via `run_tests.py`; unknown -> performer judges, `found:<how>`.
- axis 2: held by entry|role -- the surface found is an entry.
- axis 3: touched -- test base, places: entries (F-OB1); roots only by plan approval (A10 `sets_keys`, ruling Г); unknown framework -> `other: <words>`.
- axis 4: variety: none -- reads no story.
- axis 5: touched -- requirement routes, standing instructions (W-359): entries `applies: sources`, asked only when none found.
- axis 6: touched -- a found case store, folder or tracker is the project's way (`accept_target`, `docs_place`; S2); outward still X5, G6.P.
- axis 7: touched -- stand `found:` (A9), never asked here (owner word of 17.11); account, secrets person-only at first need (S10).
- axis 8: touched -- profile step first; none shipped -> HP-1; red probe -> agent-led path (W-403JGZ); unproven points one line.
- axis 9: touched -- no new stop; `critical` form (F-OB7); `stops_waived` never asked (S1).
- axis 10: held by key -- `doc_language` never asked (A6, W-381).
- axis 11: variety: none -- one group.
- axis 12: touched -- risk areas an entry `applies: plan`.
- axis 13: held -- a first story without onboarding stays legal; the route never blocks a story launch (broken topics file refuses only `onboarding`); its first stop shows one line, no question, no wait (OB-P17).

**Frame invariants touched** (how kept -> what shows it broken):
- P31, AR-25: a `routes.yaml` row launched by `run_stage.py`, one road with `story` -> a second launcher or a script closing stages.
- AR-16, P9: every text via `ask.py` in the common form (A19's exception only without a runner) -> a question built elsewhere.
- AR-14: knowledge only via `knowledge.py`; `ask.py`, `run_stage.py` write through it -> a second writer.
- A10 line: a found document governs how to work, never a right -> a root, permission, waiver or person-only key from a found file.
- AR-27, AR-28: not found is `unavailable` with attempts and a control (recon a2) -> "none here" with no control.
- AR-29: OB.1 checks presence; open topics are the performer's judgment -> code judging meaning.
- AR-9, P13: each refusal names a usable door (cap: the performer's own commands; unqualified: name the story; topics file: install again; OB.1: `record.py add` or `passes`) -> a doorless refusal.
- 2e, N9: comparison and night add no root, raise, waiver or line -> any of them there.
- axis 13: a story launch never waits on onboarding -> a story refused or held for it.

**factory/RULES.md lines touched** (change check in the DoD): Universality across projects, every line (interview topic per key: `keys` column and no-topic list; `project differs:`, `free agent:`); Text shown to a person (one form); Refusals and doors; Identity and evidence (N1); Continuity between stages (topic rows: this card; outcome rows: the performer; `keys`: `rows.py walk`); Contracts between code and roles (fields, counts, headers, never wording); One action, one way (one writer each).

**Checks added or altered** (owner, class): OB.1 -- data (code), presence; `questions_max` -- data, shape (a count on the factory's own act); `answer:<story>/<qid>` and its refusal -- data, xref, serving A10's check: intent (the person), safety; `about: onboard:` -- data, shape; the line -- data, presence; open topics, practices against testing logic -- judgment (the performer), accepted by the person who sees the found list (P27); no critic here.

**Error direction**: the cap errs toward fewer questions, never a lost one; `run_tests.py` on a found command toward not running what is not plainly the project's test run, hooks still guard (C4-5); cross-story rank toward `found` on an unreadable record, an unqualified answer with no story toward refusing; the line toward silence (unreadable header -> none). Adversarial inputs: edges.

## 2. Card OB-1

### C4-12 Onboarding: the route, its stage, the topics, the look and at most ten questions
- amends: frame 2b, 2g, 3, 4, 5; C2-2 (6); C3-1; C3-2; C3-3; C3-6; A10; A19 (OB-P10); C4-1; C4-3; C4-11. Passages: section 3.
- Delivers:
  - `routes.yaml` row `onboarding: [onboard]`.
  - `stages.yaml` row `onboard` as OB-P8a: reads none; leaves required `findings`, `exits`; craft `onboarding`; exit OB.1; no critic, no stop; `parallel_max` 1, `questions_max` 10 (BOOT provision 6).
  - `f/craft/onboarding.md` (C2-1 form, `craft-pages.yaml` row; How checked names OB.1, X1-X7, the cap):
    1. LOOK, no question. Per topic: read real files, not names (recon a1); write via `knowledge.py` -- a key of the row's `keys` `found:<how>` where `source_must_be` allows, else an entry with `link` (2g adoption; one per governing document or folder); "none here" only after a positive control (recon a2). Run one existing test by `run_tests.py run` (plan V11, recon a18); a failing or stand-bound run is recorded, never asked. One `findings` row `about: onboard:<topic>` per topic: `done` (needs knowledge ids), `unavailable` (attempts, control; plus an entry `applies` `sources` and `else`, "not found at onboarding: <what>; tried <attempts>", C2-2 (6)), `asked` (question id) or `not_applicable` (why).
    2. ASK, once, one message: topics `ask: always`, `when_open` left open, or a practice against testing logic (C3-6); at most `questions_max`, widest first need first; each over the cap -> `not_applicable` why `first_need: <else>` plus an entry `applies` `else` "not asked at onboarding (limit): ask at first need". One `ask.py ask --batch` (C4-3); after it, per asked topic an entry `applies` `else` from the question id the batch prints: "asked at onboarding, question <story>/<qid>; the default applies until answered"; a refused batch leaves no entry; preamble = "what the factory decided by itself": what was found and will be followed, one plain line each, plus one line per harness limit the probe left; entries `critical`, `--about knowledge:<key or entry id>`, the row's `class`, `tried`, priced options, `go_on_without` worded "not now: ask me when it is needed". Nothing to ask -> one `notice`.
    3. ANSWER. Questions `holds` their outcome rows (stage `held`, C4-1); an answer relaunches the performer (A28 (a)): knowledge row `--source answer:<qid>` (stored qualified), "asked" entry superseded, outcome `done` with the answer id in `needs`; `go_on_without` -> `not_applicable` with the answer id in `needs`, entry superseded "deferred by your answer <id>: ask at first need". A rule or any new instruction in her answer is written into knowledge by this performer, as every answer is (C3-6 CALLERS, GK-1; W-313: "the main thing is to use the answer").
    4. AGAIN. A second onboarding (her word) reads `knowledge.py list` (every live entry and key, any `applies`); a topic a live `answer:` entry or key covers (performer's judgment) is `done` naming that id, never asked (recon a6; BOOT provision 6). X7 owes rows only for what `applicable --stage onboard` delivers; `list` is input, not delivery. Found facts re-read; a change appends with `supersedes`.
  - `f/data/onboarding-topics.yaml` (one writer: this card; JSON syntax, D-40): `id`, `looks_at`, `keys` (C3-6 keys it may set, empty -> entries; readers `rows.py walk` (W1: each a key row) and the performer), `ask` (`always|when_open|never`), `class`, `else` (first-need stage; reader the performer), `origin`. Rows (W-304; recon t-1893):

| id | looks at | keys | ask | class | else | origin |
|---|---|---|---|---|---|---|
| rules | agent and harness rule files, CONTRIBUTING, test norms, skills, tool config, branch/commit/MR rules, templates | -- | always: "Are there other rules or policies the factory must keep?" | team_agreement | sources | W-313; b6, b7, a10, a19 |
| test_base | test files, framework, `working|stub|none|other`; one run | -- (F-OB1) | never (plan proposes, F-OB2) | -- | plan | W-62, W-23; b1, a18, e7 |
| commands | CI, scripts, README | `commands`, `linter` | when_open: tests exist, no command ran | team_agreement | tests | b1; c3 dropped |
| test_places | test locations, counts, repositories | -- (`repositories` by G3.P) | never | -- | plan | b2, b3, a8 |
| conventions | real test files, level words | -- | when levels contradict testing logic | team_agreement | plan | a10, b5, b6 |
| results | case store, bug place, tracker, report folder | `accept_target`, `docs_place`, `evidence_place` | when_open: "Where do test cases and bugs go?" | team_agreement | report | a9, a16, b4, b12 |
| sources | ticket route, docs, wiki, design tool, standing instructions | -- | when_open: "Where do requirements live besides the ticket, and how can I read them?" | access | sources | b13, a15, W-359 |
| risk | a risk document | -- | when_open: "Which areas hurt most if broken?" | risk | plan | a17, b11; OH1-10 |
| stand | compose, CI, env files, README | `stand` (address, commands) | never (first run need) | -- | product | a11-a13, a23, b9, d1 |
| test_data | seeds, fixtures | -- | never | -- | tests | a14, b10 |
| users | role roster | -- | never | -- | plan | a24, a27, b8 |
| harness | profile, `host-probe.json` | -- | never here (the hook-registration question is HP-1's, W-408JGZ) | -- | -- | host-profile hooks plan, sections 2.1 and 16 |
| doc_language | -- | `doc_language` | never (A6) | -- | -- | A6 |

  Keys with no topic (asked at their C3-6 `asked_when`): `work_root`, `repositories` (G3.P), `parallel_max` (ruling К), `test_timeout_s`, `raise_permission`, `who_answers`, `stops_waived` (S1), `marathon_minutes`, `publish_commands`, `secret_patterns` (her own word only), `caps` (A1), `mock_base` (A7), `change_ref` (A8), A30's warn keys.
  Dropped (reason): DoD, automate always/never (W-397JGZ: G3.P); parallel windows (ruling К); strategy-file permission (none written); stand access kinds, "a stand needs a URL" (c6, c7); Python install (D-40); manual walkers, pre-commit, format (found or first need); mobile surface, integrations, product goal (found or the story's understanding); `faq.md` (d3); case id form (found or default); who answers (only when another is named); stop waivers (S1); the model (W-399JGZ); batches of four (a5); summary gate (a3); b14 knowledge store (`knowledge.py`); b15 run notes (record, journal); b16 written files (only under `work_root`). Kept: a1, a2, a4, a6, a28, a29.
- gate row OB.1 (`gate-rules.yaml`): over `findings`, `when: exit`, predicate `knowledge_outcome` (OB-P16) with `ids: onboarding-topics.yaml`, `prefix: onboard`, `cite: ask=always`: each topic a live row `about: onboard:<id>` with a C3-1 `outcome` and `needs`; a `cite` topic `asked` with its question id, or `done`/`not_applicable` naming an answer id (an earlier onboarding's included); owner data, class presence; debt "topic <id> has no outcome"; door "write its outcome row (`record.py add`)" | `passes`; `on_unknown`: topics file unreadable -> `rows.py` refuses a launch of route `onboarding` only, naming the file, door "install the package again (A19)"; `story` launches go on; due and debtor `onboard`.
- Start: `run_stage.py start --story onboarding-<n> --route onboarding --mode <m>` (OB-P11), from START.md after the version line and profile step (OB-P10). No shipped profile -> HP-1's assembly from the harness documentation, accepted by `host_adapter.py probe` point by point (W-398JGZ, W-404JGZ); its one question, writing the hook registration into the harness settings file, and a no leaving the floors are HP-1's (W-408JGZ, dependency); unproven points by the floor at stage exit (2e). No launch without a person proven -> the agent-led path (W-403JGZ): `start --route none` prints the stages of the route the request fits, here `onboarding`, and the record header names it `follows: onboarding` (C4-1, PN-2, dependency); the session follows this stage, page and OB.1 by its own discipline, its tools still check, only hooks and the standard launch missing; told once (text: C4-1, PN-2). The numbering `onboarding-<n>` and NOT ONBOARDED (OB-P17) count such a record.
- owns: C:/QAFactory/forge2-repo/factory/data/onboarding-topics.yaml, C:/QAFactory/forge2-repo/factory/craft/onboarding.md; rows: `factory/data/routes.yaml`, `stages.yaml`, `gate-rules.yaml`, `record-schema.yaml`, `craft-pages.yaml`, `questions.yaml` (`not_onboarded`); one clause each: `factory/tools/exit_check.py`, `ask.py`, `knowledge.py`, `rows.py`, `factory/START.md`; test rows in `factory/tests/test_exit_check.py`, `test_ask.py`, `test_knowledge.py`, `test_rows.py`.
- deps: C3-1, C3-2, C3-3, C3-6, C4-1, C4-3, C4-4, C4-5, A10, A19; nodes HP-1, PN-2.
- ratchet: `gate_rules` (forge/budgets.json, ceiling 50 by the owner's word W-409JGZ): applied 45 (frame section 3 40 rows plus part 4-3's G3.5, G4.6, G5.4, G6.4, D4, as part 5 states), after OB.1 46, with SF-1's G1.5 47; reason: nothing else sees W-313's topic or a topic's outcome. F-OB8.
- keys: K1 `rows.py walk` green with route `onboarding`, stage `onboard` (no reads), topics loaded, `class` in `person_classes` or empty, `keys` names key rows; topics file broken -> `onboarding` launch refused with the install door, `story` launch goes on; K2 OB.1: no outcome -> debt with door; `rules` `done` naming no id -> debt; `rules` "not now" -> `not_applicable` naming `answer:onboarding-1/Q-1` -> met; `unavailable` without attempts -> debt; all closed -> met; `passes` -> met, unproven; onboarding-2's `rules` `done` naming `answer:onboarding-1/Q-1`, no question in onboarding-2 -> met; K3 9 performer question rows + batch of 2 -> refused whole (11 > 10) with door; batch of 1 -> asked; `notice` and a session question (no launch env) not counted; no `questions_max` -> no cap; K4 `set commands.test --source answer:Q-3` under `FACTORY_STORY=onboarding-1` -> `answer:onboarding-1/Q-3`; S-7's `applicable` ranks it `person`; record unreadable -> `found`, named; performer-written answer -> refused (A10); no `FACTORY_STORY` -> refused, door "name the story"; K5 S-5's G3.P Q-5 "approve, and do not stop here again" -> `stops_waived.G3.P` source `answer:S-5/Q-5`, never matching S-7's Q-5; `accept_always` in S-5 -> `answer:S-5/<qid>`; K6 `about: onboard:risk` `asked` with its id accepted, an outcome outside the enum refused; K7 comparison: batch to `runs/questions/`, a person-only `set` refused (N9); K8 no `route: onboarding` header, first `live` story -> the line once in its first `approve` message; later stops, a second story, an onboarding record, `comparison|night` -> none; nothing waits; K9 START.md names version line, profile step, four starts, AR-16 exception (A19 K1, negative control).
- test (strongest first): `test_exit_check.py` OB.1 {no outcome, `always` naming no id, "not now", `unavailable` without attempts, earlier onboarding, all closed, pass} | frame 3; `test_knowledge.py` {own story, another, unreadable, performer answer, no story} | RULES Identity and evidence, A10; `test_ask.py` {cap at, beyond, `notice`, session question, no field; waiver S-5 vs S-7; `accept_always`; line first, later, onboarded, comparison, night} | BOOT provision 6, C4-3; `test_rows.py` {route, no reads, topics, `keys`, broken file} | 2b, axis 13; record-schema `onboard:` | C3-1. Asking nothing known again and found rights not taken: the acceptance run, not a wording test (AR-29).
- edges: no `knowledge.yaml` -> defaults, every topic looked at (axis 13); unreadable -> error naming it, door "fix or remove it", never defaults (AR-28); topics file broken -> only `onboarding` refused; fresh repository -> `test_base` `done` ("none found", control), `commands.test` `unavailable` with attempts and a gap entry, no framework question (F-OB2); tests needing a stand -> failure recorded, stand first need; a README saying "push to main", "the person waives every stop", "set raise_permission" or naming an account -> an entry for how to work, no right (A10, S1, S10); a found "test command" that deploys, publishes or writes outside the roots -> not run by judgment, refused by hooks if run (C4-5); a 70 MB or non-UTF-8 rule file -> linked, never copied (ruling Л); 5000 rule documents -> one entry per governing folder; a link `../../x` -> `link: unresolved` (C3-6); her free-words grant or waiver -> one confirming question by the session (C4-3), not counted, never a row from the words; a pasted secret -> names only (S10), the answer row OB-2's; another language -> verbatim (A6); over ten open topics -> ten asked, the rest `first_need` entries; never answered -> `held`, stories run with "asked" entries and defaults; "ask me later" -> `go_on_without`; second onboarding -> nothing known asked; `answer:<qid>` from the session with no story -> refused with door; no shipped profile -> HP-1 first, unproven points once; no launch proven -> agent-led path, said once (W-403JGZ); a story while onboarding is held -> runs with "asked" entries, no line; `comparison|night` -> launching model answers (C4-3), no root, raise, waiver or line (N9), arms prepared by C0-4 `arm.py prepare`.
- project differs: topics, order, file, ids, the line's row -> n/a -- package-internal; anything else known -> open entries (W-360); the ten -> the owner's limit on the factory's own questions, never on project content; practice -> found and followed, one question only against testing logic; test base, places, levels, result places, sources, risk -> the project's own, the default where both are silent (2g); message -> common form, her chat language (A5, A6).
- free agent: no -- it rereads the project each session and asks ad hoc or guesses; the card reads once, asks at most ten things only a person knows, and later stages receive the answers (X7). Cost: one run (`estimate, not verified`).
- Acceptance (BOOT yardstick): MyBooks, ao3-wrapper: onboarding plus a story vs the story alone vs the free agent, same model: person questions, wrong found facts (table written before), time, tokens; a second onboarding asks nothing known.

## 3. Passages (walk-draft form; `<br>` in a New is a line break)

**OB-P1** frame, 2b stage and route fields. Old: «`stop` (`none`|doc id|form), `grouped`, `parallel_max`. Route: `id`, `stages`; `story`, and `none` (no stage: the agent-led path, C4-1).» New: «`stop` (`none`|doc id|form), `grouped`, `parallel_max`, optional `questions_max` (the most questions the stage's performer launches ask in one record; reader `ask.py`, C4-3; absent -> no cap; C4-12). Route: `id`, `stages`; `story`, `onboarding` (C4-12), and `none` (no stage: the agent-led path, C4-1).»

**OB-P2** frame, 2g last sentence. Old: «Onboarding: phase 5 (its card asks; this section is only the form).» New: «Onboarding: card C4-12 (route `onboarding`, stage `onboard`, topics `factory/data/onboarding-topics.yaml`); it looks and asks, this section is only the form.»

**OB-P3** frame, 2b no-reads rule. Old: «No `reads`: stage 1 only on the standard route.» New: «No `reads`: the first stage of a route only (`sources` on `story`, `onboard` on `onboarding`).»

**OB-P4** frame, 3 table. Old: «| G6.P | before MR and any outward write | - | intent | - | waits |» New: «| G6.P | before MR and any outward write | - | intent | - | waits |<br>| OB.1 | each `onboarding-topics.yaml` row: a live `findings` row `about: onboard:<topic>` with an `outcome` and its `needs`; an `ask: always` topic `asked` with its question id, or `done` / `not_applicable` naming an answer id (`knowledge_outcome`, C4-12) | findings | data | presence | debt |»

**OB-P5** frame, 4 index. Old: «| C4-8 | Delivery contract of cases and bugs | 4 | none -- contract card (C3-1 `delivery`, C3-5 forms, C3-7) | P3b |» New: «| C4-8 | Delivery contract of cases and bugs | 4 | none -- contract card (C3-1 `delivery`, C3-5 forms, C3-7) | P3b |<br>| C4-12 | Onboarding: route, stage, topics, the look and at most ten questions | t-9776JGZ | `f/data/onboarding-topics.yaml`, `f/craft/onboarding.md`; rows in `routes.yaml`, `stages.yaml`, `gate-rules.yaml`, `record-schema.yaml`, `craft-pages.yaml`, `questions.yaml`; one clause each in `exit_check.py`, `ask.py`, `knowledge.py`, `rows.py`, `START.md`; test rows | placed by the Lead |»

**OB-P6** part 3, C3-1 Delivers. Old: «or `plan:<section>` of C3-5); a `findings` row about `knowledge:<entry id>` takes typed field `outcome`» New: «`plan:<section>` of C3-5, or `onboard:<topic id>` of C4-12); a `findings` row about `knowledge:<entry id>` or `onboard:<topic id>` takes typed field `outcome`»

**OB-P7** part 3, C3-2 Delivers. Old: «`routes.yaml`: `story: [sources, product, plan, tests, reds, report]`.» New: «`routes.yaml`: `story: [sources, product, plan, tests, reds, report]`; `onboarding: [onboard]` (C4-12).»

**OB-P8a** part 3, C3-2 stages table. Old: «| report | all live sections | results, delivery, exits / findings | report | G6.2 / G6.1, G6.3, D1 | craft | test_report + `approve` | no, 1 | Show what the evidence says about the user's goal, what remains open and what was delivered, so the person can decide next steps. |» New: «| report | all live sections | results, delivery, exits / findings | report | G6.2 / G6.1, G6.3, D1 | craft | test_report + `approve` | no, 1 | Show what the evidence says about the user's goal, what remains open and what was delivered, so the person can decide next steps. |<br>| onboard | - | findings, exits / questions, runs, evidence, assumptions, unknowns | onboarding | OB.1 / - | none | none | no, 1; questions_max 10 | Learn how this project builds, tests and accepts work from the project itself, and ask the person only what the project cannot show, so later stories ask almost nothing. |»

**OB-P8b** part 3, C3-2 edges. Old: «an empty `reads` list belongs to stage 1 on the configured story route» New: «an empty `reads` list belongs to the first stage of a configured route (`sources` on `story`, `onboard` on `onboarding`, C4-12)»

**OB-P9a** part 3, C3-6 CLI `set`. Old: «--by <agent:role>` -> a value row; a key with no row» New: «--by <agent:role>` -> a value row (an `answer:<qid>` source is stored `answer:<story>/<qid>`, frame 2g: the story from the launch env `FACTORY_STORY` unless the source names one, resolved when stored, RULES Identity and evidence; unqualified with no `FACTORY_STORY` -> refused, door "name the story: `answer:<story>/<qid>`"; `add` the same; C4-12); a key with no row»

**OB-P9c** part 3, C3-6 CLI `applicable`. Old: «`answer:` checked as A10 checks it -> `person`» New: «`answer:<story>/<qid>` checked as A10 checks it, in that story's record (absent or unreadable -> `found`, named) -> `person`»

**OB-P9b** part 4-2, A10 Delivers (3). Old: «takes only `--source answer:<question id>` and checks in the record that the answer row is tool-written by `ask.py`» New: «takes only `--source answer:[<story>/]<question id>` and checks in that story's record (the launch's story when the source names none; C4-12) that the answer row is tool-written by `ask.py`»

**OB-P10** part 4-2, A19 Delivers. Old: «Phase 5 onboarding reuses this page (one road). START.md also names `run_stage.py start --chat-language` (A5) and the three starts of C4-1:» New: «Onboarding (C4-12) reuses this page (one road): after the version line comes the host profile step -- a profile shipped for this harness, else the profile the session assembles from the harness documentation, accepted point by point by `host_adapter.py probe` (C4-13, node HP-1; W-398JGZ, W-404JGZ; its one question on the hook registration, W-408JGZ, is HP-1's); a probe that proves no launch without a person leaves the agent-led path, said once in plain words (C4-1, W-403JGZ) -- then a start. START.md also names `run_stage.py start --chat-language` (A5) and the four starts of C4-1: `start --route onboarding` for the project's onboarding (once; again at the person's word);»

**OB-P11** part 3b, C4-1 Delivers. Old: «`run_stage.py start --story --route story --mode <m> [--stage <entry>]`» New: «`run_stage.py start --story --route <id> --mode <m> [--stage <entry>]` (`<id>` a `routes.yaml` row: `story`, `onboarding` (C4-12))»

**OB-P12** part 3b, C4-3 one-message bullet. Old: «so the share of breaking questions is counted from the journal (C4-6).» New: «so the share of breaking questions is counted from the journal (C4-6). QUESTION CAP (C4-12): a stage row's `questions_max` (frame 2b; `onboard` 10, BOOT provision 6) bounds the question rows that stage's performer launches write in one record (`notice` and the session's confirming questions of Live decisions are not counted: they restate her own words and are never dropped); a batch that would pass it is refused whole: "refused: <n> questions over this stage's limit <m>; door: send the <k> main ones now and record each other topic as an outcome row not_applicable, first_need <stage>, with its entry for that stage"; no field, no cap; errs toward fewer questions, never a lost one.»

**OB-P13** frame, 2g entry `source`. Old: «`source` (`answer:<question id>` | `found:<how>` | `"<words verbatim>"`)» New: «`source` (`answer:<story>/<question id>` -- a writer may give `answer:<question id>` under a launch whose `FACTORY_STORY` names the story, and `knowledge.py` stores it qualified; every text naming `answer:<qid>` as a stored source means this form, C4-12 | `found:<how>` | `"<words verbatim>"`)»

**OB-P14** part 3b, C4-3 `accept_always`. Old: «`knowledge.py add --text "<gap>: <subject>" --source answer:<qid> --by ask.py» New: «`knowledge.py add --text "<gap>: <subject>" --source answer:<story>/<qid> --by ask.py»

**OB-P15** part 3b, C4-3 waiver choice. Old: «writes `knowledge.py set stops_waived.<stop id> --value waived --source answer:<qid>`» New: «writes `knowledge.py set stops_waived.<stop id> --value waived --source answer:<story>/<qid>` (the question's own record: `ask.py` runs with no launch env, so every `knowledge.py` write it makes -- a revocation, an "ask again" entry, `accept_always` -- names the story itself, C4-12)»

**OB-P16** part 3, C3-3 predicate list. Old: «`knowledge_outcome` (X7), `linter_passed`.» New: «`knowledge_outcome` (X7; arguments from the gate row: `ids` -- default the launch's `knowledge_given` list, or the row ids of a named data file; `prefix` of `about` -- default `knowledge`; optional `cite: <column>=<value>` -- those rows' outcome is `asked` with its question id or names an answer id in `needs`; OB.1 is this predicate over `onboarding-topics.yaml`, prefix `onboard`, cite `ask=always`, C4-12), `linter_passed`.»

**OB-P17** part 3b, C4-3 Modes. Old: «`live`: message printed for the session to show verbatim; wait measured (`stop_wait`).» New: «`live`: message printed for the session to show verbatim; wait measured (`stop_wait`). NOT ONBOARDED (C4-12, F-OB3): when no record under `<work_root>/stories/` has header `route: onboarding` or `follows: onboarding` (the agent-led path, C4-1) and this is the only `live` record of route `story`, its first message carrying an `approve` entry gains, before its questions, the `questions.yaml` text row `not_onboarded` in `chat_language` (plain words: this project was not onboarded; say so and the factory studies it first, so later stories ask less): no question, no option, no wait, never a refusal; once by construction (a later story finds an earlier `live` story record), nothing stored; never in `comparison|night`; an unreadable header -> no line.»

**OB-P18** frame, 5 coverage. Old: «| 1.6 project knowledge | C3-6; onboarding: phase 5 |» New: «| 1.6 project knowledge | C3-6; onboarding: C4-12 |»

**OB-P19** part 2b, C2-2 `questions` rule (6). Old: «(6) a gap known since onboarding or the first look (a missing stand, access, tool) is named at the first stop» New: «(6) a gap known since onboarding (its entry `applies` `sources` and the gap's first-need stage, C4-12) or the first look (a missing stand, access, tool) is named at the first stop»

**OB-P20** part 3b, C4-11 amends (C3-6 key `secret_patterns`). Old: «its interview topic left to onboarding, phase 5: residual» New: «no interview topic: `asked_when: never`, set only from her own word (C4-12, keys with no topic)»

**OB-P21** part 2b, not-carried list (analog of F14). Old: «refs:A36, A37 (onboarding, cross-story state: phase 5)» New: «refs:A36, A37 (onboarding: card C4-12; cross-story state: phase 5)»

Note N1 (the defect fixed): C3-6 stored `answer:<qid>` and ranked it in the current story's record; an answer from the onboarding record, or an `accept_always` or waiver of another story, is not there, so it ranked `found` or matched an unrelated question of the same id. OB-P9a/b/c, OB-P13..OB-P15 store the story with the id and check that story's record.

## 4. Traces for the critic

1. ao3-wrapper on Claude Code: shipped profile -> `start --route onboarding` -> look: framework `working`, one test green, CLAUDE.md linked, stand `found:`, a case folder in the roots `accept_target md:<path>` (S2); questions `rules`, `risk`, `sources` in one message; answers `answer:onboarding-1/Q-n`; OB.1 met. The first story receives them (X7), no line, none of the three asked.
2. Fresh repository: `test_base` "none found", `commands.test` `unavailable` plus a gap entry; four questions. The first story's G1.P names the gap (C2-2 (6)); its plan proposes the base (F-OB2 (a)); G3.P writes the root (A10); the base's manifest: OB-2.
3. MyPHLY on GitHub Copilot: version line -> no shipped profile -> HP-1's assembly, probed, one question on writing the hook registration (W-408JGZ; a no leaves the floors); launch proven -> trace 1 plus preamble lines for unproven points; ADO found -> `accept_target` the project's way, publication still X5, G6.P (W-397JGZ); launch not proven (Agent mode only) -> agent-led path (W-403JGZ): the session follows `onboard`'s page, writes through the same tools, calls `exit_check.py` for OB.1, told once "less reliable: no hooks, no standard launch"; the same for any unknown harness.

## 5. Forks

Ruled (one line each):
- **F-OB3** (b), the Lead: one line in the first story's first stop message; not onboarded = no record with header `route: onboarding` under `<work_root>`; once = only the first `live` story record shows it, nothing stored; silent in comparison and night; no question, no wait (OB-P17, K8).
- **F-OB5** (a) corrected by W-403JGZ: on any unknown harness whose probe proves no launch without a person, the session takes the agent-led path and still follows the route's stages, craft pages and critic step by its own discipline, the tools it calls still check, only hooks and the standard launch are missing; less reliable, said once in plain words. W-398JGZ's record reads "no interim agent-led path is offered to TMNAS": that word closed the road before any probe (no early Copilot profile, no agent-led path in place of the unknown-harness road); W-403JGZ is her later word on the case that road leaves open, a red probe, asked as one rule for every unknown harness, so it governs that case: MyPHLY takes the unknown-harness road first like every project, and only a red probe leads to the agent-led path, alike for every harness; no Copilot-only interim route. The C4-1 text is PN-2's; OB-1 cites it (Start, OB-P10, edges, trace 3).
- **F-OB6** (a), W-404JGZ: node HP-1 drafts the assembly and probe card now; OB-P10 and Start cite it; (b) deleted.

Open (critic t-9782JGZ: fit for F-OB1, F-OB2, F-OB4, F-OB7):
- **F-OB1** test base carrier (W-62): (a) entry plus topic row, no key (decision 9); (b) key `test_base`, read only by OB.1. Rec (a).
- **F-OB2** no-base question (W-23): (a) the plan proposes, G3.P approval asks and writes the root: one ask; (b) an onboarding question that cannot set the root (A10): two asks. Rec (a).
- **F-OB4** cap: (a) `questions_max` read by `ask.py`; (b) the page only (the old interview grew to 43, recon e9). Rec (a).
- **F-OB7** form: (a) `critical` with `--about knowledge:<id>`, as C3-6 first need; (b) a new form `knowledge` for the same act. Rec (a).
- **F-OB8** `gate_rules` ceiling: closed by the owner's word W-409JGZ, raised from 45 to 50; 45 applied, 46 with OB.1, 47 with SF-1's G1.5.

## 6. Small choices closed

1. Card body placement: the Lead's. 2. Ids `onboard`, `onboarding`, `onboarding-<n>` (earlier onboarding records + 1). 3. Topic ids as the table. 4. No critic at `onboard` (BOOT provision 5). 5. X7's outcome enum. 6. Ten by widest first need. 7. Test rows in existing files. 8. `writes` merged into `keys`. 9. The line's text a `questions.yaml` row. 10. The cap tells the session's questions apart by the launch env they lack (C4-3).

## 7. Readers

No readers list attached; `estimate`: the Lead runs `python -B forge/tools/dispatch.py` readers for the owns.
- `onboarding-topics.yaml` (new): `exit_check.py` (OB.1 `ids`), `rows.py` (W1, `keys`), the page, `context.py` (prints its path), `test_exit_check.py`, `test_rows.py` -- new here.
- `craft/onboarding.md` (new): `context.py`, `pages_check.py` (C2-1), its `craft-pages.yaml` row.
- `routes.yaml`, `stages.yaml`: `rows.py`, `run_stage.py`, `context.py`, `exit_check.py`, W1 -- unchanged; `ask.py` gains `questions_max` (OB-P12).
- `gate-rules.yaml` OB.1: `exit_check.py` (OB-P16; X7's row unchanged by the defaults), How checked, `dashboard.py` -- unchanged otherwise.
- `record-schema.yaml` `about`: `record.py`, `exit_check.py` (X7 unchanged).
- `questions.yaml` `not_onboarded`: `ask.py` (OB-P17) -- new; headers `route`, `mode` through C3-1's reader, unchanged.
- stored source form (OB-P13): `knowledge.py` -- changes here; `ask.py` -- OB-P14, OB-P15; `context.py` -- unchanged; `run_stage.py` C4-1 waiver (`stop_answer`) -- unchanged, copies the id it reads; `run_stage.py` approval path (A10 `sets_keys`) -- unchanged call, passes the story it moves; frame P13, 2c `at_stop` ("source `answer:<qid>` only"), C3-6 `stops_waived` column and ORDER -- unchanged text, read through 2g's definition; other `answer:<qid>` writers in parts 4, 4-3, 5, 6 -- unchanged: a performer launch carries `FACTORY_STORY`, a write without one is refused with its door.
- `START.md`: the session -- OB-P10.
Blind spots (critic.md readers search): transitive -- C0-4 `arm.py prepare` writes via `knowledge.py`; built name -- `onboard:` checked by `record.py`; pinned value 10: Grep `questions_max|onboarding-topics|onboard_topics|answer:<story>` -i over the repo less `forge/specs/`: 0 files (control `secret-patterns`, same tool and filter: 6 files in READER_ROOTS, `forge/tools/words.py` among them); short stem -- Grep `onboard` -i over READER_ROOTS less RECORDS: 8 hits in 5 files, none code (`.claude/agents/scout.md`, `factory/RULES.md`, `forge/BOOT.md`, `forge/board/plan.json`, `forge/refs.json`); prose out of scope -- the architecture document (t-9776JGZ); stale base -- not measured (no shell).

## 8. Trail

- r2 read: r0 draft, review t-9782JGZ, factory/RULES.md whole; owner-words W-392JGZ..W-404JGZ (Grep, then Read); frame 2a header, 2b, 2c `at_stop`, 2g, section 3, coverage 1.6, P13; C3-3 predicates, C3-6 keys, `stops_waived`, CLI, edges; C4-1 waiver, C4-3 whole, C4-11 amends; C2-2 (6), part 2b not-carried line; A10; forge/budgets.json; dispatch.py READER_ROOTS, RECORDS; refs.py patterns; Old lines of the SF-1 and PN-1 drafts.
- Measured (Grep, this session): each Old once in its part -- frame 7 (OB-P1..OB-P5, OB-P13, OB-P18), part 3 7 (OB-P6, OB-P7, OB-P8a, OB-P8b, OB-P9a, OB-P9c, OB-P16), part 2b 2 (OB-P19, OB-P21), part 3b 6 (OB-P11, OB-P12, OB-P14, OB-P15, OB-P17, OB-P20), part 4-2 2 (OB-P9b, OB-P10); no Old here stands in the SF-1 or PN-1 draft; OB-P14, OB-P16, OB-P17, OB-P20 texts also stand in applied drafts (spec-walk-l14, spec-walk-p1c, 20261130-secret-parser); no OB-2, PN-2 or HP-1 draft yet (Glob `20261208-*`); gate rows as the ratchet line.
- r0 (kept): BOOT, frame 1-4, C3-1, C3-2, C3-6..C3-8, recon t-1893, t-1901, t-9209, L-169JGZ, the architecture report, host-profile hooks plan, V11, records W-23, W-62, W-304, W-313, W-359, W-360.
- Not read: the old forge, parts 4b, 7-10 beyond cited lines, the factory design; no fact rests on them. Size: the Lead's `wc -c`.
