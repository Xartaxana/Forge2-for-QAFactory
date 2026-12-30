# Recon t-10961CWD: what the story-flow design (L-579IMT) can stand on

The scout's final message, verbatim (24.12.2026). Spot check by the acceptor is in the journal's accept line.

DIGEST t-10961CWD (scout, read-only; nothing written; no edits, so no verification run; journal.py not run, no accept/reject)

Scope note: the story code (route, stage, record, exit_check) lives only on origin/w/story-flow, which I cannot read (FACTORY.md section 2 says so, W-748IMT). Nothing below is a claim about that branch.

Common facts. Records: all twenty cards below are state `open` in forge/worklist.yaml, except DELIVER, whose stage is `idea`. Most 23.12 history notes say "moved to the epic of the story flow (W-716IMT)". Free-request code: factory/tools/free/next.go::next runs lookup, readRows, refuseRunnerLed, agentLed, goOn, endWaiting, newRunner, then lead -> leadOn -> gateHanded -> hand (writes briefs/<n>-<stage>.md, appends a stage_start row, prints the door), with gate in run.go. Stage table: factory/data/free-stages.yaml (free_plan T1, free_onboard T5, free_execute T2, free_check T3 groups_max 2, free_final T4). Gate rules: factory/data/gate-rules.yaml T1-T5, all on_unknown "ask".

(1) led by `factory free next`: C4-1 (L-334JGZ), C4-2 (L-335JGZ), A36 (L-359JGZ), all open.
a) next.go::next, leadOn, gateHanded, handCut, hand, door (already in the common facts); run.go::stages, overGate, gate, problems. Rows: stage_start, gate, dead_end, resumed, waiting kinds.
b) C4-1 note 2026-12-23: "no child process, no launch line; stands: factory free next leads the story's stages and groups". C4-2: "no critic started by code; stands: critic briefs, probe, rework rounds with a limit (A13), probe breaks the test not the product (A22), notes that open no round (A34)". A36: "no launch, no caps; stands: one more brief when the analyst names a goal, each look a row".
c) C4-1 "Launcher, states" and C4-2 "Critic, probes, fix rounds" in forge/specs/20261125-forge2-light-factory-spec-part3b.md; A36 "The explore launch (plan v1.10 F8)" in part4-3.
d) No numbers in the 1.2.0 folder that bear on this group; see (3).
e) Fork: C4-2 wants a separate critic per gate; the free request has checker groups (free_check) and a final stage, no separate critic. Architect-queue-5 item 1 puts C4-2 under "mostly data rows".

(2) stops and answers: C4-3 (L-336JGZ), A3 (L-329JGZ), A28 (L-357JGZ), all open.
a) ask.go::ask, writeQuestion, saidQuestion, saidWrite, park, endWaiting, carry, listNext, saidNext; feed.go::writeSaid, writeReply, saidPages; next.go::said, saidFlags, readReply; answers.go::AnswerOf.
b) C4-3: "no permission grants for launches; stands: approval of understanding (A5), plan and report, bug or not, the move by the answer". A3: "no launcher asking at exit; stands: a late requirement gets its question, checks and an unconfirmed mark". A28: "stands: answers that move the story, a suspicion handed to the red analysis".
c) C4-3 "Stops, question forms, `ask.py`" in part3b; A3 "A requirement from any stage" in part4; A28 "The person's time..." in part8.
d) The 1.2.0 runs: "answers at once" and "later" worked (README, What was seen, L-614IMT); one answer became a bug (README).
e) Fork: FACTORY.md section 3 has six stops (sources, test plan, bug-or-not, before outward write). The free request has no fixed stop table in free-stages.yaml; stops are questions. A5 was merged into C4-3 (dropped record L-344JGZ).

(3) a run and its proof: C4-4 (L-337JGZ), A9 (L-345JGZ), A29 (L-358JGZ), all open.
a) gates.go::evidenceProblems, evidenceDoor, evidenceFault, notDoneProblems, testingProblems; run.go::exitProblems, problems. No test runner and no evidence recorder function found under factory/tools/free. The knowledge key `stand` (factory/data/knowledge-keys.yaml) has observed_fields build_identity, variants, sharing, reset; no function here reads them for a run.
b) C4-4: "no attempt id of a launch; stands: raw output kept, unknown never green, evidence with build and stand". A9: "no launch ids; stands: stand check with secrets masked, build of each run and capture". A29: "no leases or claims; stands: groups on one stand go one after another, a broken run means a reset first".
c) C4-4 "Test runner, evidence recorder" in part3b; A9 "Stand probe and build identity" in part4-2; A29 "One launch, one stand" in part8.
d) README: story-3 (one full request) had 8 bugs, five with a severity and no reason (item 4, the doing stage never opened the bug page); cut-4 double order "critical, lowered in practice" (item 5). Money and time: see (7).
e) Fork: craft/automate.md and craft/manual-pass.md name "the factory's test runner" and "the factory's evidence tool"; per the review cards-after-one-road-b (snag), the package lacks them. I did not re-check that. A29 may never run two groups at once (review a, open question).

(4) what changed, by git: C3-4 (L-324JGZ), A16 (L-351JGZ), A8 (L-331JGZ), all open.
a) factory/tools/changes/changes.go::Take, Since, git, list, hash, Base.Valid; factory/tools/free/changes.go::takeBaseline, readBaseline, exitChanges, standing, testPlaces, tooMany, byPath; r.changes and r.debt in the same file.
b) C3-4: "no hook log, no snapshot per launch; stands: files changed (tools/changes) against the record's paths". A16: "no hook log; stands: test files at the red against now, each change with its ground". A8: 23.12 note asks "is a hunk list by code worth it when craft/check-selection.md already asks for it (W-688IMT)" (a question, not a stands).
c) C3-4 "World diff per group (X3)" in part3; A16 "Stage-5 gate: a test's expectation after a red" in part4-2; A8 "Change grounding" in part4-2.
d) No run number bears on it.
e) Fork: C3-4 compares with "the record's paths"; exitChanges compares with the baseline and with the opened places/work root (opened.Match, opened.Allowed). The `diff_hunks` record section does not exist (zero hits, see (5)).

(5) where an expected value comes from: C3-8 (L-328JGZ), A7 (L-330JGZ), both open.
a) No code found for either. factory/data/knowledge-keys.yaml holds four keys: commands, stand, secret_patterns, areas. Free gates that touch knowledge: gates.go::knowledgeRowProblems, droppedKnowledge, learnedLeftovers. Negative search `mock_base|reference_from|diff_hunks|found_while|lower_layer` (-i, Grep) over factory/: no matches. Positive control, same tool and flags: `build_identity|mock_base|...` over factory/ gave 1 hit (knowledge-keys.yaml). Also `stand|mock` over knowledge-keys.yaml gave 2.
b) C3-8: "from A15: the reference product as an optional source; one vocabulary with craft/requirements.md". A7: "no refusal before a write; stands: key mock_base, real or substituted side on tests and evidence". A Lead note of 23.12 12:54 says mock base needs no mechanism of its own (it is a knowledge row).
c) C3-8 "Expectation-source kinds" in part3; A7 "Mocks" in part4-2.
d) None.
e) Fork: A7 wants a key `mock_base`; the 23.12 Lead note says no mechanism is needed. Architect-queue-5 item 5 puts this group into craft and data.

(6) documents and delivery: C3-5 (L-325JGZ), C3-7 (L-327JGZ), DELIVER (L-368JGZ, stage idea), all open.
a) free/save.go (save_form, T4); gates.go::gateSave, wordProblems (run.go exitProblems calls it with dashboard.Scales for save_form). factory/tools/collect/collect.go::Run, Path, writeRow, Doubt, Return (path rows for the factory's own collect skill). Craft: factory/craft/report.md, bug.md.
b) C3-5: "no launcher and no permission lines; stands: which document is due when, numbers from the record; from A35 severity fields, facts list". C3-7: "no delivery by a launch; stands: default place, state per item; from C4-8 writing case ids changes nothing else in a test"; 23.12 12:54 note: tracker's own markup, attachments by a policy (B-240, B-241). DELIVER: "from SEC-4: the exact text approved once, a receipt, no blind retry".
c) C3-5 "Person documents", C3-7 "Delivery targets (default `md`)" in part3. DELIVER's doc field is archive/20261125-forge2-light-factory-plan.md (no spec heading).
d) No run number bears on delivery; FACTORY.md and architect-queue-5 say the first release sends nothing.
e) Fork: C4-8 was merged into C3-7 (dropped L-341JGZ); DELIVER is a separate record in stage idea. FACTORY.md section 2: delivery outward stays behind the owner's word.

(7) the comparison: C4-7 (L-340JGZ), A27 (L-279JGZ), both open.
a) No comparison code under factory/tools/free. factory/tools/dashboard (price.go, archive.go, capture.go) exists; I did not read it. measure/tools/arm.py (cited by the review) is outside my reading.
b) C4-7: "one road only: the led story against the free agent, after the story flow; from C2-8: the chain against one agent". A27: "no thin launcher; stands: one led story to a checkable report with three seeded defects, against the free agent".
c) C4-7 "Main measurement, closes phase 4" in part3b; A27 "The thin pass..." in part7.
d) Measured on disk: forge/../measure/runs/20261223-release-1.2.0/README.md (the only file in that folder). Raw runs at C:/QAFactory/mybooks-runs (outside the repo, read): story-3 free+factory/run.json wall_s 2313.826, turns 17, harness_cost [private] USD; cut-3 wall_s 1190.218, turns 18, harness_cost [private] USD; cut-4 wall_s 1044.609 (README 990+55 s). README: cut-3 [private] of [private] USD outside the chat (item 1); bugs per run: cut-3 6, story-3 8, cut-4 9. 1.1.0 reference per README: [private] USD, 2694 s average (measure/runs/20261223-local-1/, not read).
e) Fork: architect-queue-5 item 2 says the first measurement is a free request on 1.1.0 as it stands, before any story-stage design; cards-a and C4-7 want the led story measured. Architect-queue-5 also says a measuring run is done by the Lead.

Trail.
Read: forge/specs/reviews/20261223-cards-after-one-road-b.md (lines 1-84 and the Settled section); 20261223-cards-after-one-road-a.md (grep); 20261223-architect-queue-5.md (lines 1-30); forge/FACTORY.md (sections 2-3, lines 33-130); forge/worklist.yaml (records via Read at the 20 keys); factory/tools/free/next.go (whole); factory/tools/free/changes.go (lines 36-145); factory/tools/free/gates.go (287-306, 534-573); factory/tools/free/run.go (417-476); factory/data/free-stages.yaml; factory/data/gate-rules.yaml; factory/data/knowledge-keys.yaml; measure/runs/20261223-release-1.2.0/README.md; C:/QAFactory/mybooks-runs/story-3/free+factory/run.json and cut-3/free+factory/run.json (lines 20-50 and grep); cut-4 run.json (grep).
Searches (ripgrep/Glob, positive control where a negative is stated): worklist `"key": "(C4-1|...|C4-7)"` with -o -n (found all 20); `2026-12-23` count; `^func (\([^)]*\) )?\w+` in factory/tools/free, factory/tools/changes, factory/tools/collect/collect.go; headings `^#+ .*\b(C4-1|...|DELIVER)\b` in forge/specs; `factory free|free next|tools/free` in worklist; `deliver` -i in factory; `mock_base|reference_from|diff_hunks|found_while|lower_layer` -i in factory (control: build_identity hit 1); `stand|mock` -i in knowledge-keys.yaml (control 2); Glob factory/**, factory/tools/*, measure/runs/20261223-release-1.2.0/**, mybooks-runs run.json and operator-log.md.

Not done.
- Story code on w/story-flow: outside my tools; not guessed. Needed from it: the story gate rules (G1-G6), the routes/stages data, record/contract.go, exit_check/trace.go, record-schema.yaml (the 23.12 notes cite data/record-schema.yaml, which is not in the factory/ Glob listing).
- ask.go, free.go, entry.go, brief.go, state.go, onboard.go, save.go, run.go bodies not read (names only); factory/tools/rows/free_stages.go not read; factory/tools/dashboard not read; measure/tools/arm.py not read; measure/runs/20261223-local-1 not read; the bug lists and operator log of the cut and story runs not read; DELIVER's archive plan not read; cards-after-one-road-a.md read by grep only.
- craft "factory's test runner" absence: taken from the review, not re-checked.
- No live-state check (no processes, hooks or CI were in scope); no measurements taken.
- Token count not measured by me; wall time not measured.
- Verdict: none written (no accept or reject).
