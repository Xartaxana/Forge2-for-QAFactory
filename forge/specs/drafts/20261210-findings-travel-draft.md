Draft t-10039XPQ, node L-400XPQ: critic findings travel with the story (owner W-482XPQ). Designer: t-10039XPQ. Base: HEAD 398fbf94 (dispatch). Status: APPLIED to the four owned spec files with the recommended options of Q-a and Q-b; both await the Lead (Q-a needs her word).

designer: this file (accepted draft path once the Lead accepts)
manifest-skip: test -- spec only; the test rows each card's `test:` line gains are in section 4
manifest-skip: FACTORY.md -- the Lead's, after acceptance (non-goal); the lines to change are in Readers

## 1. Goal, frame, invariants

Her words (W-482XPQ, verbatim): «надо что бы агенты могли сами по пути исправлять замечания. Тогда ко мне в отчёт придёт только то что не получилось исправить».

Today: a G3.C/G4.C finding still open when `fix_rounds_max` (2) is spent goes `to_report` with its A13 mark and the stage moves on; nobody later sees it but the person (at G3.P for the plan, in the report). Change: such a finding TRAVELS. Later stages' performers get it in their context and fix what their stage can; only a critic, in a launch the route already makes, closes it (`fixed`); what is still `to_report` after the route's last critic gate is all that reaches her report, under a new facts item Left unfixed.

Design in one paragraph (one home: frame 2c TRAVEL):
- No new state, field, gate row, stage, route or launch. "Travelling" is derived (AR-10): the latest live row of a finding's chain is `to_report` WITH an A13 mark (`not_taken|taken_failed|outside_control`). A34 notes are `to_report` with NO mark (A13 edges: "a note carries none"), so notes never travel.
- One join for both sides: at a grouped stage a group gets the findings whose `about` names one of its checks (`record.group_checks`); an ungrouped stage gets every travelling finding. That join gives both the performer's context (C3-2) and the critic's context (C4-2).
- Fixer: any later performer, through its own writer. It may write one `findings` row `about` the finding as its claim. A claim never closes a finding.
- Closer: the next critic gate's critic, in its existing launch, writes a `revise`: `fixed` with words, or `to_report` with its mark. Performers cannot write `critic_findings` rows. That writer gate (N6) is made explicit for finding rows and `revise` in frame 2a and C3-1.
- A travelling finding never opens a fix round, a shortfall or a reopen by itself. It rides a round the gate's own findings open.
- G6.C (no later stage): unfixed means `to_report`, terminal, as the constraint says. A G6 finding about an exited stage's row now carries mark `outside_control`, so the facts can tell it from a note.

variety: none -- the travel reads the record (state, mark, `about`) and the route's stage rows (`critic` column, data, 2b); no project variety axis is read and no axis value is named; narrows: none.

Frame invariants touched (frame section 1) and how each is kept:
- AR-10 (derived, never stored): "travelling" is derived from state + mark. The change check (for the critic, not in the DoD): a Grep for `travels` in frame 2a and C3-1 finds no enum value or field; the word `travels` appears only as a C3-5 facts label.
- AR-21, P4 (findings whole): travellers go whole into contexts, rows by reference. Covered by test row C3-2 K14 (line byte-equal to the constant).
- AR-29, P27 (code judges presence; meaning by critic or person): code only lists and joins. The close is the critic's judgment, never a code verdict on a revise.
- P31 (one road): one join and one `context.py` constant, printed by `context.py` and by the agent-led brief (C4-1). Every route reaches it the same way. A route or stage with no critic later still hands findings on; nothing is branched on a stage name.
- W-459/460/462HOU (REPORT REOPEN, last stage only): a traveller never reopens. At G6 it stays `to_report`; a critical one keeps C4-3's existing `critical` question.
- W-461HOU (critic cost): no launch is added. The token cost of the extra context counts in the G6.C benefit measurement she left open.
- Frame 2c ORDER invariant (the person never sees an uncritiqued document): an exited stage's document file is never rewritten for a fix. A fix after approval is a late row, which goes to the next critic by name (2c Late rows).
- factory/RULES.md lines walked:
  - Identity and evidence "every state has a way out": `to_report` with a mark leaves by a critic's `fixed`, or ends in the report.
  - Contracts "a field a role must emit has a command": the claim is an ordinary `findings` row through `record.py`.
  - One action "a change finds its twins": twins are listed in section 3 and under similar.
  - Universality: answered below.

Checks added or altered (owner served; class as frame 3):

| Check | Card | Owner | Class |
|---|---|---|---|
| which findings travel and to whom (state + mark; the group join) | frame 2c, C3-2 `context.py`, C4-2 `critic.py`, C3-5 facts | data | xref |
| a traveller opens no round, shortfall or reopen by itself; it rides a round | C4-1 `run_stage.py` | data | presence |
| a traveller is fixed (closed) | C4-2 | judgment (the later gate's critic), accepted a tier above by the person reading Left unfixed at G6.P | judgment (P27) |
| a performer `add`/`revise` of `critic_findings` refused | C3-1 `record.py` (N6) | data | safety (P13: her report is not emptied by a self-close) |
| what an agent may change under a document she approved | frame 2c (Q-a) | intent (her word), judged by the fixing performer, read by the critic | judgment |
| Left unfixed listed whole | C3-5 facts | data (facts); agreement of the report: judgment (G6 critic) | presence |

Direction of error and adversarial inputs (an existing function takes a more consequential role: the critic's re-check now closes another gate's finding and decides what reaches her report):
- Error direction: toward her report. A critic unsure whether a fix holds keeps the finding `to_report` (C4-2 edges). No code verdict closes a finding.
- Adversarial inputs, each kept safe:
  - a performer `revise` of a finding to `fixed`: refused (C3-1, frame 2a);
  - a `findings` claim "fixed" with nothing changed: stays travelling, and the critic judges;
  - a performer rewrites the approved `test_plan` file: D1 debt (C3-3 K12) and the TRAVEL line forbids it;
  - a performer revises an approved expectation to make a finding moot: forbidden by TRAVEL. If it is done anyway, it is a late row: the next critic reads it beside its superseded row, and the report lists it under Added after approval;
  - a revised REQ: asked by A3 at the fixing stage's exit.

project differs: route, stage order and critic placement are data rows her word changes, never a project practice silently (P31). A project with no critic after a gate: findings still reach the later performers and end in the report, the claim beside them, unclosed. The project's review practice is knowledge entries the critic reads (C3-6). The Left unfixed item's form follows the report form taken (her word, then the project's form, then the default; C3-5). The `context.py` constant and the join: n/a -- package-internal.
free agent: no -- a free agent fixes what it notices in one context and judges its own fix; the factory hands each left-open finding to every later agent able to fix it and has a fresh critic it already launches confirm the fix, at no extra launch.

## 2. Changes per card (applied; exact new text, where it went)

FRAME (`forge/specs/20261125-forge2-light-factory-spec.md`)
- F1, 2a typed fields, the critic finding sentence. Appended after "(`findings` = performer observations, F1)": "; a `to_report` row with an A13 mark travels on with the story until a later critic marks it `fixed` (2c TRAVEL); one with no mark is a note (A34) and never travels."
- F2, 2a ONE writer bullet:
  - "`critic_findings` round rows (with `doc_sha256`, ...)" became "`critic_findings` rows (finding rows, and round rows with `doc_sha256`, one per document read, with a finding or none)";
  - "a performer's `add` there: refused" became "a performer's `add` or `revise` there (a travelling finding's close included, 2c TRAVEL): refused".
- F3, 2a Stage states, row `fix_round`: "rounds spent -> `to_report`, go on" became "rounds spent -> `to_report` with their marks, travelling on (2c TRAVEL), go on".
- F4, 2c, a new bullet TRAVEL after "Late rows". Its text, as applied: "TRAVEL (W-482XPQ; L-400XPQ): a critic finding left open when its gate's fix rounds are spent goes `to_report` with its A13 mark, as before, and travels with the story. It is TRAVELLING while the latest live row of its chain is `to_report` with a mark (`not_taken|taken_failed|outside_control`) (derived, never stored, AR-10); a note (A34: `to_report` at write, no mark) never travels. THE JOIN, one for both sides: at a grouped stage a group gets the findings whose `about` names a check `record.group_checks` gives that group (C3-1), and no other; an ungrouped stage gets every travelling finding. WHO FIXES: every performer launch of a later stage gets the travelling findings the join gives it, whole, with the rows they name by reference (`context.py`, C3-2); it fixes each where its stage can, through its own writer (a `record.py` row or `revise`), and may write one `findings` row `about` the finding (what it changed, or why it could not): its claim, never a close. WHO CLOSES: only a critic, in a launch it already has: the next critic gate on the route reads the travelling findings the join gives it (at G4 by group; the route's last critic gate every one left) beside its own work and writes a `revise` of each: `fixed` with its words, or `to_report` with its mark (the `critic_findings` writer gate, 2a: never the performer). A travelling finding never opens a fix round or a shortfall by itself and reopens no stage; when the gate's own findings open a round it rides that round (named in the relaunch block, re-checked in the round's re-check). After the route's last critic gate (its last stage whose `critic` is not `none`, 2b stage rows; G6.C on `story`) a finding still `to_report` stays for the report (C3-5 Left unfixed); with no critic gate after its own (the report's `critic` set to `none` by her word) the later performers still get it and their claim is shown beside it in the report, unclosed. APPROVED DOCUMENTS (G1.P, G3.P; fork Q-a of L-400XPQ, the recommended reading until her word): a fix never rewrites an exited stage's document file (she keeps what she was shown; D1 would owe a shortfall, frame 3); a row under it is changed only where the fix keeps what she approved in meaning: a requirement written or revised for a fix is a late requirement asked at the fixing stage's exit (A3, W-465JGZ), and an approved expectation or a check's `then` (the behaviour she approved) is not changed by an agent for a fix: that finding stays travelling and reaches her report (a critical one: C4-3's `critical` question, as today); every fix after approval is a late row (2a Derived), read by the next critic gate by name and listed in the report's Added after approval. Modes: the same in `live|comparison|night`; the travel asks nothing; A3's question in comparison or night is answered as A3 says, never as her word (D-58HOU). Cost (W-461HOU): no launch is added; travelling findings ride the launches the route already makes, and their tokens in those contexts count in the G6.C benefit measurement W-461HOU leaves open."

PART 3 (`...-part3.md`)
- P3-1, C3-1 Writer-bound sections (N6):
  - "`probes` and critic `reason_verdicts` only under a `critic.py` launch" became "`probes`, `critic_findings` (finding and round rows, a `revise` included: a travelling finding is closed by a critic only, frame 2c TRAVEL, W-482XPQ) and critic `reason_verdicts` only under a `critic.py` launch";
  - doors: added "the critic writes and closes critic findings; write your claim as a `findings` row `about` it";
  - K6 gains: "a performer `add` or `revise` of a `critic_findings` row (a travelling finding's `fixed` included) refused with its door, the critic's `revise` under its launch accepted (W-482XPQ)";
  - third question: "`critic_findings` rows (finding and round rows with `doc_sha256`, a `revise` included) only from a `critic.py` launch (N6; W-482XPQ)".
- P3-2, C3-2 `context.py`:
  - after "the line `knowledge_given: <ids>` (X7);" added the TRAVEL block: "every travelling critic finding the frame 2c join gives this launch (at a grouped stage those about a check of `record.group_checks(story, g)`; at an ungrouped one every one), whole, each with the rows it names by reference, under one line, its one home a `context.py` constant the agent-led brief prints too (C4-1)". The constant: "Critic findings left open at an earlier gate travel with the story: fix each where your stage can, through your own writer; never rewrite an earlier stage's document; a requirement you write or revise for it is asked at your exit; an approved expectation or a check's Then is not yours to change; you may write one `findings` row `about` the finding saying what you changed or why not; the next critic decides whether it is fixed." With none there is no block; a critic context gets the same set as findings to re-check (C4-2);
  - new key K14, after K13;
  - a test row (section 4).
- P3-3, C3-3 gate table, row G3.C, G4.C, G6.C, door: "finding closed in a fix round, else `to_report`: it travels to the later stages and is closed by a later critic gate's `fixed` (frame 2c TRAVEL); after the route's last critic gate it stays for the report". K1's `critic` move word `fix round` is kept.
- P3-4, C3-5:
  - `test_plan` row: `from` gains `critic_findings`; a new form item first: "Left open by the critic (each travels: later stages fix it where they can, the report names what stays; frame 2c TRAVEL)";
  - `test_report` item "Tests the critic did not accept" became "Left unfixed (critic findings no stage fixed on the way, each with what was tried; tests the critic did not accept among them; frame 2c TRAVEL)";
  - facts, after "Not critiqued (late rows, frame 2c);": "Left unfixed (frame 2c TRAVEL; W-482XPQ: each critic finding whose chain's latest live row is `to_report` with an A13 mark, by its gate, `about` and mark, with each later gate whose critic re-checked it and each `findings` row `about` it (a performer's claim, shown as such); in the `test_plan` facts each reads `travels`; a finding a later critic marked `fixed` is not listed: its fix stands in the rows, one made after approval under Added after approval; a note, no mark, stays under Not critiqued, A34)";
  - K14 and a test row.

PART 3b (`...-part3b.md`)
- P3b-1, C4-1 Delivers (agent-led brief): after C3-2's common knowledge line, added "C3-2's TRAVEL line from its one `context.py` constant (frame 2c TRAVEL: on this path the agent's own critic passes close a travelling finding as a critic gate does; W-482XPQ)".
- P3b-2, C4-1 `fix_round`: "the critic findings left go `to_report`, work goes on" became "the critic findings left go `to_report` with their marks and travel on (frame 2c TRAVEL), work goes on; a travelling finding of an earlier gate that the round's critic reads rides the round: the relaunch block names it beside the open findings, and none opens a round, a shortfall or a reopen by itself".
- P3b-3, C4-1 REPORT REOPEN:
  - "`to_report` (Not critiqued)" became "`to_report` (Left unfixed; a note under Not critiqued, A34)";
  - "the G6 critic -- a finding about a row of an exited stage is written `to_report` (C4-2 edges);" became "... written `to_report` with mark `outside_control` (C4-2 edges), and a travelling finding it re-checks and finds unfixed stays `to_report` (frame 2c TRAVEL), never a shortfall or a reopen;".
- P3b-4, C4-1: new key K22 (after K21) and a test row.
- P3b-5, C4-2 Delivers:
  - after "late rows by name (frame 2c)," added "the travelling critic findings the frame 2c TRAVEL join gives this gate (at G4 those about a check of the group; at the route's last critic gate every one left), each with the rows it names and any `findings` row `about` it, re-checked in this launch, never a round opened for them alone, each closed only by the critic's `revise` of its row (`fixed` with its words, else `to_report` with its mark; W-482XPQ),";
  - "re-check round sees only the open findings and the rows they name" became "... the open findings, the travelling ones that rode the round (frame 2c TRAVEL) and the rows they name".
- P3b-6, C4-2 To the report: "findings `to_report`" became "findings `to_report` with a mark that no later critic marked `fixed` (Left unfixed, frame 2c TRAVEL), notes under Not critiqued (A34)".
- P3b-7, C4-2: new key K12 (after K11).
- P3b-8, C4-2 edges:
  - the G6 exited-row finding is "written `to_report` with mark `outside_control` (no report round can fix it; a mark, so it is Left unfixed, never a note, C3-5)";
  - appended: "A travelling finding (frame 2c TRAVEL) is never a shortfall at any gate, even about a row of an exited stage: unfixed, it stays `to_report`; a critic unsure whether it is fixed keeps it `to_report` (error direction: toward her report, never a silent close)".
- P3b-9, C4-2: a test row (section 4).

PART 10 (`...-part10.md`)
- P10-1, checks table row "a critic note (`to_report` at write) ...": appended ", and never travels (no A13 mark; frame 2c TRAVEL, W-482XPQ)".
- P10-2, A34 edges: "NOTES: never re-checked (a re-check sees `open` findings only)" became "NOTES: never re-checked and never travel (a re-check sees `open` findings and the travelling ones, a `to_report` row with an A13 mark; a note carries none; frame 2c TRAVEL, W-482XPQ)". The old parenthesis was made false by the change (twin fixed).
- P10-3, A34 L13: "a fix round sees open findings only (C4-2)" became "a fix round sees open findings and the travelling ones that ride it, never a note (C4-2; frame 2c TRAVEL)". The same twin.

## 3. Every card and key naming `to_report` or reading `critic_findings` (verdicts)

Measured by Grep `to_report|critic_findings` over the five files. The Lead's facts give these counts for `critic_findings`: frame 3, part3 2, part3b 3, part10 5, part7 1.

Frame:
- 2a Sections list (`critic_findings`): unchanged -- the section stays.
- 2a typed field critic finding: changed (F1).
- 2a ONE writer: changed (F2) -- the closing gate rests on it.
- 2a `fix_round` row: changed (F3).
- 2c Late rows: unchanged -- late rows are a separate road. TRAVEL refers to it.
- 2c TRAVEL: new (F4).
- 2f journal `critic_findings` (count): unchanged -- a measurement, no gate reads it (D-41).
- 3 G3.C, G4.C, G6.C rows: unchanged -- they state what is judged. The door is C3-3's.
- 3 G6.3 "critic findings: report, not debt": unchanged -- still true; a traveller is no debt.

Part 3:
- C3-1 `lower_layer` on `critic_findings`: unchanged -- a view field.
- C3-1 N6 writer gate, K6, third question: changed (P3-1). This fixes a gap: finding rows were not gated by name, only round rows.
- C3-2 context: changed (P3-2).
- C3-3 gate row: changed (P3-3).
- C3-5 forms, facts, K14: changed (P3-4).

Part 3b:
- C4-1 Delivers (agent-led): changed (P3b-1).
- C4-1 `in_critic`: unchanged -- "no `open` findings -> after_critic". A traveller is `to_report`, never `open`, so it opens nothing by itself.
- C4-1 `fix_round`: changed (P3b-2).
- C4-1 REPORT REOPEN: changed (P3b-3).
- C4-1 K21: unchanged -- the G6 finding on TEST-4 still goes `to_report` with no shortfall. K22 is new.
- C4-2 Delivers: changed (P3b-5). Its "(its finding stays `to_report`)" about the critical question is unchanged.
- C4-2 To the report: changed (P3b-6).
- C4-2 K11: unchanged -- the G3.C/G4.C `open` finding about an exited row still makes a shortfall. That is the gate's own finding, not a traveller.
- C4-2 edges: changed (P3b-8).
- C4-2 project differs "F8 a loop threshold whose exit `to_report` keeps the work": unchanged -- still true.
- C4-4 two roads ("rounds spent -> the report"; "rounds spent -> not proven") and C4-4 edges (a `critic_findings` row, rounds spent -> "not proven"): unchanged -- they name where the road ends. TRAVEL is the one text for the hop; restating it here would make a second home.

Part 7 (read only):
- `critic_findings.doc_sha256` lands with C4-2: unchanged.
- critic findings among A27's portion inputs: unchanged.
- `tokens_to_report`: a different name.
- Thin pass "Not critiqued names the whole story": unchanged -- no critic, so no findings and no travellers.
- No part 7 change is needed.

Part 10:
- A34 head (a note is a `to_report` row, no new field): unchanged -- notes keep the state and still carry no mark.
- Checks row: changed (P10-1).
- A34 amends "the report prints it under Not critiqued": unchanged.
- K5: unchanged -- it is about notes.
- A34 edges: changed (P10-2).
- A34 test: unchanged.
- L3 (note home): unchanged.
- L4 "rounds append (`round`, `revise`)": unchanged -- the closing `revise` is such a row.
- L9 `outside_control` split off `to_report`: unchanged -- marked, so it travels by TRAVEL.
- L12 stuck split `to_report`: unchanged -- the round count is untouched.
- L13: changed (P10-3).

Outside the brief's five (siblings found):
- part4-2 A13 ("split off `to_report` with its mark"; "the last round reached -> each open finding goes `to_report` with its mark ... the person's word orders one more round"; "a note carries none"): unchanged and consistent. TRAVEL relies on exactly this mark/no-mark split. Not owned.
- part6 "not critiqued" (analyst cases): unrelated.

## 4. Test rows the cards gain (applied in each `test:` line)

- C4-1 `test_run_stage.py`, TRAVEL (K22): a marked `to_report` finding opens no round, shortfall or launch; it rides a round its gate's own findings open; unfixed at G6.C it stays `to_report`; night behaves the same.
- C4-2 `test_critic.py`, TRAVEL (K12): by group at G4, every one left at G6; `fixed` and `to_report` revises by the critic; no round for travellers alone; a performer's revise refused; a note absent; the G6 exited-row finding marked `outside_control`.
- C3-2 `test_rows.py`, TRAVEL block (K14): a traveller about CHK-5 of B goes to B's context and the ungrouped ones, and A gets none; a note or a `fixed` chain gives none; the line is byte-equal to the constant.
- C3-5 `test_docs_build.py`, Left unfixed (K14): `travels` in `test_plan`; a finding `fixed` on the way is absent; one re-checked at G4 and G6 is listed with its claim; the G6 `outside_control` finding is listed; a note appears under Not critiqued only.
- C3-1: K6 is widened inside the existing key; no new row.

## 5. Forks (questions, options, recommendation)

Q-a (her decision): a finding about a document she already approved at her stop (G1.P sources/understanding, G3.P plan). G1 has no critic, so findings about stage-1 rows come from G3.C or later.
- (a) Any later agent fixes in place. The fix is a late row the next critic reads; the report lists it under Added after approval. Most autonomy, closest to her words. Risk: an agent reshapes an approved expectation after her yes.
- (b) RECOMMENDED, APPLIED:
  - fix in place only where the approved meaning stays;
  - a requirement written or revised for a fix is asked at the fixing stage's exit (A3; her W-465JGZ already demands this);
  - an approved expectation or a check's Then is never changed by an agent; such a finding reaches her report unfixed (a critical one is a `critical` question, as today);
  - an exited stage's document file is never rewritten (D1 would reopen the stage).
  Cost: some G3 findings ("check not meaningful") can only be fixed through tests and cases, else they reach her.
- (c) Every fix under an approved document comes back to her as a question at the fixing stage's exit. Most control, but more questions to her, against her goal.
- If she picks (a), replace in frame 2c TRAVEL "a row under it is changed only where ... (as today);" with "a row under it may be revised for a fix; a requirement so written is asked at the fixing stage's exit (A3, W-465JGZ);", and drop the constant's "an approved expectation or a check's Then is not yours to change;" clause.
- If she picks (c), the clause becomes "a row under it is revised for a fix only after her answer to one question at the fixing stage's exit, batched with A3's", and C4-3 gains that entry. That is a C4-3 change outside these owns.

Q-b (decide, Lead acceptance): what evidence closes a travelling finding.
- (a) RECOMMENDED, APPLIED: only a critic's `revise` (`fixed` with words) in the next critic gate's existing launch. A performer's `findings` claim is read but never closes. The `critic_findings` writer gate makes a self-close impossible. Cost: none in launches; context tokens only.
- (b) The fixing stage's exit check closes it when the rows the finding names are revised after it. Rejected: a revise is not a fix, and code would judge meaning (AR-29).
- (c) Both (a) and (b), whichever comes first. Rejected for the same reason.
- With no later critic gate (her word set the report critic to `none`), nothing closes the finding; it is shown with the claim, unclosed.

Q-c (Lead, other pile): part4-2 A13 needs no change, but its `outside_control` mark now also covers a G6 finding about an exited stage's row, i.e. one that no report round can fix (C4-2 edges). Recommend: accept, since A13's enum and text stand. Alternative: a fourth mark word in A13 (part4-2 change, not owned).

Q-d (Lead): FACTORY.md wording after acceptance (the Lead's, non-goal). It names the old road in the flow node TR «Замечания уходят в отчёт, работа идёт» and in the paragraph «Замечания критика сами по себе в тупик не ведут: что не закрыто за круги правок, уходит в отчёт ... где он видит план вместе с этими замечаниями». Suggested: «Незакрытые замечания едут дальше с историей: следующие агенты исправляют их по пути, закрывает только следующий критик; в отчёт приходит только то, что не исправлено».

## 6. Small choices closed by the designer

- No new state value: "travelling" is derived from state and mark (a `travels` enum value was weighed and dropped as redundant).
- The join uses `record.group_checks`, never row `group` (N1).
- The claim is an existing `findings` row `about` the finding; no new field.
- The G6 exited-row finding is marked `outside_control`, so Left unfixed and notes stay distinguishable by data.
- "Tests the critic did not accept" is folded into Left unfixed. Grep (`did not accept`, outside forge/archive) finds no other live reader.
- The test_plan facts show travellers as `travels`, so at G3.P she sees they will be worked on.

## 7. Readers

Lead's readers line (dispatch `context`):
- frame: 27 outside owns;
- part3: 20;
- part3b: 37;
- part10: 16.

Answers:
- forge/FACTORY.md (frame, part3b): names the old road (Russian text, Q-d). It changes after acceptance, by the Lead.
- forge/archive/* (every other line shown): frozen history, unchanged.
- Readers past the first ten of each list ("and N more") are not shown to me. Those I could reach by searching for the names I change are below.

Names I touch: `to_report`, `critic_findings`, "Not critiqued", "Tests the critic did not accept", plus the new names "Left unfixed", "TRAVEL", "travelling". Grep over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, case-insensitive:
- pattern `to_report|not critiqued|critic_findings`:
  - forge/: 247 hits in 85 files. Outside RECORDS they are all forge/archive/*. forge/owner-words.yaml and forge/worklist.yaml are RECORDS.
  - factory/: 0 (control: adding `Go on the standard` gives 1, factory/RULES.md).
  - .claude/: 0 (control: adding `designer` gives 20).
  - measure/tools/: 0 (control: adding `def ` gives 298).
  - .github/: 0 (control: adding `run` gives 7).
  - CLAUDE.md: 0 (control: adding `Worker duties` gives 2).
  - Result: no code, data or rule file reads these names today. factory/ holds no `record-schema.yaml` or `critic.py` yet.
- pattern `Left unfixed|TRAVEL\b|travelling`, whole repo, case-sensitive: 0 before my edits. Control: adding `Left to you` gives 31 in forge/specs.

Blind spots:
- Transitive readers: none; every reader is a spec card the change already covers.
- A built path or name: the `context.py` constant (new, one home, C3-2).
- A pinned value: none. `fix_rounds_max` 2 is unchanged; no counts are pinned.
- Short stem: "travel" is a fresh word, Grep 0.
- Prose out of scope: FACTORY.md (Q-d); the old archive drafts stay frozen.
- Stale base: `base 398fbf94 is origin/main`: environment check is outside this role's tools -- a tier with Bash is needed.

## 8. Trail (read)

- dispatch /tmp/claude-0/s/741014938686/scratchpad/dispatch/ftr.txt
- owner-words W-459HOU..W-462HOU, W-465JGZ, W-480XPQ, W-482XPQ
- frame 1, 2a, 2b, 2c, 3
- part3 C3-1, C3-2, C3-3, C3-5
- part3b C4-1, C4-2, C4-4
- part10 head and A34
- part4-2 A13
- part7 (greps)
- part6 (grep)
- factory/RULES.md
- forge/FACTORY.md flow section
- .claude/agents/critic.md readers lines
- forge/tools/dispatch.py READER_ROOTS
- words.py and refs.py heads
- forge/budgets.json (`plan_spec` ceiling null: no size cap on spec files)

Facts I added, with their carriers:
- critic column: plan, tests and report `craft`; sources, product and reds `none` (part3 C3-2 table).
- A notes have no mark (part4-2 A13 edges).
- `test_plan` changed after G3 gives a D1 shortfall (part3 C3-3 K12).
- Today's C3-5 facts had no item for stuck findings (C3-5 facts bullet; A34 amends).

DoD: `python -B forge/tools/refs.py check && python -B forge/tools/words.py check && python -B forge/tools/size_ratchet.py`. Environment check is outside this role's tools -- a tier with Bash is needed; the Lead runs it.

## Fix round 2 (designer t-10041XPQ; verdict forge/specs/reviews/20261210-findings-travel-plan-review.md, F1-F7)

Base: the working tree over HEAD 2440c8e8 (the applied plan 2b3af32e..2440c8e8). Kept, the Lead's: Q-b (a); Q-c (part4-2 A13 unchanged); Q-a stays (b) until her word. No stage, gate, state or critic launch added (W-461HOU). part4 and part4-2 untouched. Where sections 1-6 above quote a text this round changed, the spec files and this section hold the current text; the sections above are the round-1 record.

Per finding:
- F1 fixed:
  - frame 2a ONE writer: "a performer's `add`, `revise` or `stale` there ...: refused, door a question row; the `from` cascade (Derived) never stales a `critic_findings` row (2c TRAVEL)";
  - frame 2a Derived: "its `from` dependents stale (a `critic_findings` row never: 2c TRAVEL)";
  - frame 2c TRAVEL: "A `critic_findings` row is staled only under a `critic.py` launch, never by the `from` cascade of another row's `revise` or `stale` (2a Derived): a close made by code would judge meaning (AR-29)";
  - part3 C3-1 N6: "(finding and round rows, a `revise` or `stale` included ... and the `from` cascade never stales one ...)" and "a performer `add`, `revise` or `stale` of them -> refused, door ..., each verb the same door" (sibling, the dispatch's `siblings:` line: one verb list now covers `passes`, `permissions`, `probes`, `critic_findings`, `reason_verdicts`, `outward_writes`; the separate `outward_writes` clause it replaces said the same);
  - C3-1 K6: `stale CF-1` refused with CF-1 still travelling; `add`/`revise`/`stale` of `passes`/`probes`; a `revise` of CF-1's `from` row leaves CF-1 live;
  - C3-1 third question: "a `revise` or `stale` included".
  - Test row (the verdict's missing row): C3-1 `test_record.py`, "N6 writer gate {...} (K6)", placed second.
- F2 fixed inside (b):
  - frame 2c TRAVEL APPROVED DOCUMENTS: "a fix never revises or stales an approved row and never reopens `plan`: a requirement is only written new for a fix, a late requirement asked at the fixing stage's exit (A3, W-465JGZ); a `revise` or `stale` of an approved requirement would stale its expectation by `from` and `plan` with it (2a Derived and Stage states), so an agent makes none for a fix, and changes no approved expectation or check's `then` ...: a finding that needs one stays travelling and reaches her report";
  - C3-2 constant: "a requirement you write new for it is asked at your exit; never revise or stale an approved requirement, expectation or a check's Then for it (that reopens the plan): such a finding stays for the next critic and her report;".
  - TRAVEL's "reopens no stage" and "Cost: no launch is added" now hold.
  - Test rows: C4-1 K22 gains "B writes REQ-9 new for CF-1 after approval -> asked at B's exit (A3), `plan` stays `exited`, no expectation stale, no launch added"; C3-2 K14 gains "the constant reads 'write new', never 'revise'".
  - Section 1's adversarial input "a revised REQ: asked by A3" now reads: a REQ written new: asked by A3; an approved REQ revised or staled for a fix: forbidden by TRAVEL, the finding stays travelling.
  - F2 last part, Q-a texts corrected for her (see Q-a below).
- F3 fixed: part3b C4-1 Delivers: "(frame 2c TRAVEL: on this path no `critic.py` launch runs, so no travelling finding is closed (C3-1 N6); each stays for the report with the claims beside it; W-482XPQ)".
- F4 fixed:
  - frame 2c TRAVEL WHO CLOSES: "(at a grouped gate, G4, each group's critic those the join gives its group: the join decides there; at an ungrouped gate every one left)"; "A finding the join gives to more than one group of one gate is closed only when its chain holds a `fixed` row of that gate written under each such group's critic launch (`by` and `group` read through `record.launched`, C3-1; history included, whatever order the rows landed in); a `to_report` of any one of them keeps it travelling with that mark, so no race closes it. A finding the join gives to no group of a grouped gate is read by no critic there; with no later ungrouped critic gate it stays unclosed and reaches the report with its claim";
  - TRAVELLING's derivation gains "or is a `fixed` the several-groups rule of WHO CLOSES does not yet hold", with one reader `record.travelling` (C3-1, new library function, K18; small choice below);
  - part3b C4-2 Delivers: the same join, "one given to several groups closed only by a `fixed` from each one's critic"; C4-2 To the report: "findings still travelling after the route's last critic gate";
  - part3 C3-5 facts: Left unfixed reads `record.travelling(story)`; "a finding a later critic gate closed `fixed`".
  - Test rows (the verdict's missing rows): C4-2 K12 and its `test:` row {two groups: `fixed` after `to_report` still travelling, both `fixed` closed in either order; G4 the last critic gate: a no-group finding never closed, listed}; C3-2 K14 and row {REQ-2 traced by A and B -> both; an understanding row -> no `tests` context}; C3-5 K14 and row {two groups, one `fixed`, one `to_report` -> listed}; C3-1 K18 and row.
- F5 fixed in part10 (three passages and their twins):
  - checks row: "a critic note (written `to_report` at write with no A13 mark)";
  - A34 amends: "a `critic_findings` row in state `to_report` at write time with no A13 mark -- a NOTE";
  - A34 K5: "a `critic_findings` row written `to_report` at write with no A13 mark";
  - twins: the part10 head "(a `critic_findings` row written in the existing state `to_report` with no A13 mark: no new field)", the L3 note home ("written `to_report` at write with no A13 mark"), the A34 `test:` row (note {no mark -> no round, no shortfall; with `outside_control` -> not a note (C3-5 Left unfixed)}).
  - A34 and C3-5 K14 now say one thing.
- F6 fixed: part3b C4-4 (a) "rounds spent and no later critic gate's `fixed` (frame 2c TRAVEL) -> the report, both outcomes"; (b) "... -> 'not proven'"; edges "... -> 'not proven' in the report". Siblings: the frame 3 G4.5 row "`impossible`, or rounds spent and no later critic gate's `fixed` (2c TRAVEL), = 'not proven'"; C3-5 edges "with rounds spent the re-read still runs, findings `to_report`, travelling on, frame 2c TRAVEL".
- F7 fixed by the join, not by a narrowing:
  - frame 2c THE JOIN: a group gets the findings whose `about` names a check of `record.group_checks`, that check's `requirement`, or that requirement's live expectation;
  - a finding about another row (an understanding row, a `plan:<section>`, a requirement no check traces to) goes to no group, and reaches `reds` and `report`, which write requirements too. This residual narrowing and its why are stated in TRAVEL, for the Lead to accept;
  - the unstated point is stated: "After `plan` exits a group's leaves hold no expectation or check row (C3-2 stage table), so under every reading of APPROVED DOCUMENTS a check-level finding is fixed at `tests` only through its tests and cases".
  - C3-2 TRAVEL block and K14 follow.

Q-a, corrected texts for her (F2 last part; still her decision, (b) applied):
- (a) "any later agent fixes in place" is not implementable as written. It needs two changes. First, C3-2's stage table gives `tests`, `reds` and `report` `expectations` and `checks` leaves after `plan` exits. Second, frame 2a gains a rule: a revise for a fix stales no row by `from` and leaves `plan` `exited`. Without both, a fix either is refused by the leaves or reopens `plan` (rule 7). Cost: two frame/C3-2 changes, and an approved expectation reshaped after her yes.
- (c) "each fix under an approved document asked at the fixing stage's exit" needs the same leaves change and a C4-3 entry. In `comparison|night` the launching model answers that question (A3; D-58HOU), so there (c) gives her no control. Its text says so.

Small choices closed this round:
- `record.travelling(story, stage=None, group=None)` in C3-1 is the one derivation, read by `context.py`, `critic.py` and `docs_build.py facts`. F4's several-groups rule reads launches; three readers deriving it apart would be three roads (P31). It is a library function of an existing writer card, not a stage, gate, state or launch. Alternative: each reader derives it; rejected.
- The several-groups rule reads the chain's history (superseded rows included), so the landing order of two group critics' rows decides nothing.
- A requirement's live expectation joins with its requirement, a twin of F7's requirement trace.

Questions: none new. Q-a (hers) remains open, as before.

Readers (this round): the same four spec files, readers unchanged from section 7. One new name, `record.travelling`: Grep `travelling\(` -i over the repo gives 4 hits, all this round's text (part3 3, part3b 1). Positive control: `stage_groups\(` gives 9. No code reads it; factory/ holds no `record.py` yet.

Trail (this round): dispatch ftr2.txt; the verdict; this draft; frame 2a (Row, typed fields, Derived, ONE writer), 2c TRAVEL, 3 G4.5; part3 C3-1 (N6, library, keys, test, third question), C3-2 (stage table, context, K14, test), C3-5 (facts, edges, K14, test); part3b C4-1 (Delivers, K22, test), C4-2 (Delivers, To the report, K12, test), C4-4 (a), (b), edges; part10 head, checks row, A34 amends, K5, test, L3. Not read: part4, part4-2 (not needed; Q-c as decided).

DoD: environment check is outside this role's tools -- a tier with Bash is needed; the Lead runs it.
