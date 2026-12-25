# Scout digest t-10983CWD: requests, forks, collisions and costs of the five story-flow drafts

Saved verbatim from the scout's final message (24.12.2026). Section marks such as "S1 §5" name the draft's own numbered sections.

t-10983CWD scout digest (see the full digest text above in the final message; repeated here whole for delivery).

Verdict: none (no journal writes). Verification run: none, no edits made.

**1. Requests, by addressee**

To S2 (from S1, §5 "to S2"):
- storyExit(st, group) plus limit, critic and stop calls: answered differently, S2 §2 N1 storyProblems(st, rule, k) in free/story_gate.go. Gate ids differ (see Collisions).
- A problem when checks name more groups than groups_max: not answered.
- Section for stage_start.knowledge outcome: answered differently, S2 §3 N5 (one finding per id, about: knowledge:<id>).
- Critic rows of data/assignments.yaml: answered by reversal; S2 §7 "to S1" leaves the critic texts to S1.
- Empty words for delivery and knowledge_writes: not answered.
- Stages before entry in G rows: answered, S2 §3 N6 edges.

To C (from S1, §5 "to C"):
- checks.group text field: answered differently, C §3 C1 names it check_group on checks.
- cases supplier and own number: answered, C §3 C1 supplied_by, original.
- Word for the rest in checks.mode: answered, C §3 C1 (enum removed, why added).

To P (from S1, §5 "to P"):
- Groups one after another, A29 order: answered, P §6 req 1, with an exception (two at once when stand.sharing allows).
- runs against runs.jsonl: answered, P §2 (same file, same part).
- Word for the rest in results.status: answered, P §3 P1 (result enum with unknown, renamed).

To D (from S1, §5 "to D"):
- Word for the rest in delivery.target: answered differently, D §4 drops target.
- Testing page shows a story: answered, D §3 D-5 (later).
- Thin pass starts with --flow story: partly; D §6 cards do not state the flag.

To S1 (from S2, §7):
- Exit as one gate id G1 to G6; critic and stop rows: answered differently, S1 §2 S1-1 sets exit X1.
- Leader stage type taken by gate, giveBack, sendBack, hand, asked: answered, S1 §2 S1-4.
- record add/revise take stage, group, writer from the step in flight: answered differently, S1 §2 S1-2 takes explicit --stage and --group.
- Schema fields: approved_plan_seq answered (S1 S1-2). findings gate, mark, probe, method, outcome handed, and expectations/checks optional at tests and reds: not answered in S1 §2 S1-6.
- knowledge ids in stage_start: answered, S1 §2 S1-4.
- next --alone: answered differently, S1 §2 S1-12 uses --self and row self_done.
- Assignments (--bug line, critic and fix texts, stop_question, story part_dead_end, slots): not answered.
- Keep factory exit check as a command: contradicted; S1 merges exit_check into the gate and S1 §9 F-S1-1 recommends removal.

To P (from S2, §7):
- results gets why, attempts, question, where: partly; P §3 P1 has why and reason only.
- Text of P.1: answered differently; P's P.1 is another predicate (see Collisions).
- Key stops_waived in knowledge-keys.yaml: not answered; P §3 P6 says no change.

To C (from S2, §7):
- reds.cause words: answered, C §3 C1 (S2's list).
- Field of bugs for "no test can show it": not answered.
- Texts of C.1 to C.3: answered, C §3 C4 to C6, placements differ.
- checkPath for tests.path: answered differently, C §3 C1 uses text.

To D (from S2, §7):
- Report parts for travelling findings, notes, reasons, unconfirmed requirements, stops not asked, --bug without answer, silent critic: not answered in D §2 D-1.
- Text of D.1: answered, D §3 D-6.
- Operator's step of fork 1: not answered.

To S1 (from C, §7):
- C1 fields into the schema; check_group moved; rung renamed scale; manual and exploratory kept: not answered in S1 (S1 §2 S1-6 lists S1 sections only).
- Word file in about_tags: not answered.
- checkPath moves for cases.path and bugs.file: not answered.
- free/changes.go::changed passed to the exit check: not answered.
- Brief of plan: differently; S1 §2 S1-5 has no plan:change finding and no per-requirement expectation.
- Brief of tests automator, "You write no cases row": contradicted in thin; S1 §2 S1-5 tests text has the tester write cases.
- Brief of tests case author: partly (S1 S1-8, later).
- Brief of reds: differently.
- Test that every brief field is in the schema: answered, S1 §2 S1-5.

To P (from C, §7):
- evidence real, substituted, answers_from, absent: answered differently; P §3 P1 has side and answer_source only.
- runs.failed and runs.test_files: not answered.
- Key mock_base: answered differently; P §3 P6 says no key, P §6 req 11 says one row added. Internal conflict in P.

To D (from C, §7):
- Severity fields and bugs.file: answered, D §2 D-2.
- Report names (mock-only results, change_unreadable, unknown C.4 and C.5, origin existing to chat): not answered in D-1.
- Comparison counts: partly (D §8).

To S2 (from C, §7):
- change_unreadable empty outcome: answered, identical (S2 §2 N3).
- Gate rows C.1 to C.5: differently; S2 §3 N6 has G3.2, G4.5, G5.2 only; no C.4 or C.5.
- Answered-question predicate (C.5 point 3): answered, S2 §2 N2.
- Reds exit presence of acts and evidence: not answered; S2 G5.1 covers cause and root cause only.
- Critic criteria for plan and tests: not answered; S2 §3 N8 brief is generic.

To S2 (from D, §12):
- T4 as gate of report, unchanged: differently; S2 gives report the exit G6.
- D.1 rows at sources, plan, tests: differently; S2 G6.3 puts D.1 at report.
- D.2 row and a digest field on the critic round: not answered.

To S1 (from D, §12):
- Shared report text and save.json field list: differently; S1 §2 S1-5 report text says leave a file and a delivery row.
- results required at report: not answered.
- delivery fields path and doc (bounded to project): differently; S1 drops delivery from stage rows and requires it at report, no fields.
- title in the header: not answered.
- Dropping knowledge_writes: answered differently (S1 keeps it).
- First message with command and request: not answered.
- Later default file in briefs: not answered.

To P (from D, §12): results paragraph and runs.jsonl form: answered, P §4 and §6.

P's requests to others:
- To S1 §6: groups (answered); reds gets evidence and results (answered); fields and P3 lines into briefs (partly; P3 lines absent); checkPath moved to request folder (not answered); --group flag (answered).
- To S2 §6: rows P.1 to P.4 (differently; S2 has only G4.4 under the name P.1); trace.go resultGap reads result (not answered); reason words (partly); critic lines P5 and timeout question (not answered).
- To C §6: side, answer_source (answered by P's names); substituted-side key (see C above).

**2. Forks**

S1 (§9):
- F-S1-1, owner: may record start, empty, check, pause, resume, exit_check be removed? Recommended yes; S1 says removal is the Architect's word.
- F-S1-2, Architect: case author in thin pass? (a) later, one tester per group writes cases; (b) thin. Recommended (a).
- F-S1-3, Architect and her list: groups one after another, or two at once? Recommended one after another.
- F-S1-4, owner: W-417JGZ parallel repair of returned cases. (a) accept; (b) second step in flight. Recommended (a).
- F-S1-5, Architect: thin estimate over the ceiling. (a) run and measure; (b) one subagent for sources, product, plan. Recommended (a), then (b).
- F-S1-6, Architect: who chooses the flow? (a) chat's agent by command text; (b) free planner. Recommended (a).

S2 (§9):
- 1, not marked owner: can her answer arrive in time? (a) never wait, try once before runs; (b) end the turn once before report. Draft runs (a).
- 2, may need owner's word: is there a stop at report? (a) no stop now; (b) approval every report. Recommended (a).
- 3, not marked: who plans a late requirement's check? (a) the stage that found it; (b) the plan stage again. Recommended (a).
- 4, not marked: what two critic rounds counts. Recommended two fix rounds (up to three reads).

P (§7): none owner-marked.
- PF-1: extend factory record add or separate verb? Recommended (a) extend.
- PF-2: pass on unreadable-build stand: (a) stands, named; (b) never counts. Recommended (a).
- PF-3: secrets in kept output: (a) as is; (b) refuse; (c) mark. Recommended (a) thin, (c) later.
- PF-4: launch counts: (a) runs.jsonl as here; (b) count fields. Recommended (a).

C (§8):
- C-F1: no git or no baseline: (a) return then dead end; (b) named in report at once. Recommended (b); narrows spine 4, needs Architect's word.
- C-F2: C.4 per group or per stage end: (a) per group; (b) once after last group. Recommended (b).
- C-F3: who writes cases (L-419PKP): (a) brief alone; (b) writer name per row. Recommended (a).
- C-F4: is C.4 built at all? (a) build, 40 lines; (b) leave to critic. Recommended (a) after thin pass.

D (§14):
- D-F1: place already ruled: (a) send recorded word first; (b) ask every question. Draft runs (a).
- D-F2: seeds in repository: (a) committed; (b) outside until judging. Recommended and run (b).
- D-F3: old free-path C4-7 runs: (a) work-list record; (b) stays in C4-7. Recommended (a).
- Owner's list (not a fork): which story the thin pass runs (D §7); nothing starts without her word.

**3. Collisions**

1. Writing runs, evidence, results: P §2 and P2 use factory record add (CLI) with writer removed; S2 §2 N2 uses record.AddTool, no CLI verb, and says P writes through it.
2. Predicate P.1: S2 §3 N6 G4.4 (build and stand) vs P §3 P4 P.1 (kept files, sha256).
3. report gate: S2 gives G6 (G6.3 = D.1); D §2 D-1 wants T4 unchanged; D §3 D-6 puts D.1 at exit of sources, plan, tests.
4. C.2 and C.3 placement: C §3 C5 and C6 put them at exit of plan and tests; S2 §3 N6 at G4.5 (tests) and G5.2 (reds). C.4 and C.5 have no S2 row.
5. Tests performer writing cases: S1 §2 S1-5 thin tests text has the tester write cases; C §3 C1 brief says the automator writes none.
6. report brief: S1 §2 S1-5 says leave a file and delivery row; D §2 D-1 says answer file and save.json with T4.
7. delivery section: S1 §2 S1-1, S1-2 remove it from stage rows and require it at report; D §4 has it optional with doc and path.
8. Self-step flag: S1 §2 S1-12 --self with self_done; S2 §3 N8 next --alone with exits.critic not_independent.
9. Thin gate id: S1 §2 S1-4 and §5 use X1; S2 §2 N1 drops X1, makes G1 to G6 thin.
10. Story exit function: S1 §5 storyExit(st, group); S2 N1 storyProblems(st, rule, k). Predicate signature: C §4 func(in Input); S2 N6 gives none.
11. checkPath scope: S2 (story folder); P §6 req 4 (request folder); C §3 C1 (cases.path, bugs.file in story folder; tests.test and diff_hunks.path as text); D §4 (delivery.path bounded to project root). Four drafts, three targets.
12. checks.group (S1 §5) vs check_group (C §3 C1).
13. factory exit check verb: S1 merges it, F-S1-1 recommends removal; S2 §7 asks to keep it.
14. Substituted-side key: C §7 asks mock_base; P §3 P6 says no key; P §6 req 11 says one row added.
15. stage_start fields: S1 lists seq, group_name, knowledge, step; S2 adds critic round and test-file hashes, not in S1's list.
16. findings fields: S1 §2 S1-6 adds kind only; S2 N8 adds gate, mark, probe, method, outcome handed.
17. Shared code files edited by several drafts, with no owner in the frame: free/ask.go (S1 signatures; S2 N4, N10); free/run.go (S1 signatures; S2 predicates, brief, exitProblems); free/changes.go (S1 signature; C §3 C7); exit_check/trace.go (S2 N1 Result.sees; P §6 req 7); record/history.go (S2 liveSet key; P primaryRef); record/fields.go (P proofShape; checkPath items); record/files.go (P attachDigest; D delivery removal); free/free.go (S1 subcommands; S2 N7 offeredAt).

**4. Against the frame**

- Frame spine 4 says a gate checks the record; D §2 D-1 gives T4 a gate that reads save.json and the answer file.
- Frame F4 says no critic started by code; S2 §3 N8 has the leader hand the critic brief as a step. Frame should rule.
- Frame spine 4 says two critic rounds; S2 §9 fork 4 counts two fix rounds, which is three reads.
- Frame duty not carried: C gives no time or money figure (C §9 "not measured"); frame says a part that cannot name its cost is not accepted.
- Frame F8 and F10: no draft departs.
- S1 keeps knowledge_writes; frame writer table allows it.
- All five mark each node thin or later.

**5. Differs from the free request**

S1 §4 (13 rows): start (--flow story); stage table (stages.yaml, own reader, W-608LOQ); between stages (record.yaml, provision 3); pages (row's craft); groups (checks group words); group work (one brief); cut step (no new record row); stage_start (seq, group_name, knowledge, later step); performers (one, later two, W-415JGZ); plan form fails (S2 limits); collect path line and route doubt (none); late-answer second look (S2's); lasting knowledge (later knowledge_writes).

S2 §4 (11 rows): gate reads record (provision 3); one gate several rows (parts own predicates in portions); problem after return is a dead end (next stage reads the section); returns two later (spine 4); without offered (story has later stages); critic a step after the gate (F4); questions also rows (later stages read them); ask --bug (frame Success); non-blocking from unknowns; stops with more words (approval is the story's); exits row beside gate (record shows which stages were left).

P §2 (9 rows, same or differing): folder, runs.jsonl, output name, why (same); outcome word result with unknown (joins a requirement); who writes (factory record add; spine 3); run as its own row (counts cannot show build); evidence row with id (one file, several results); files that count (request folder); when checked (at write and gate); results.run as row id; results.reason beside why (A33).

C §5 (15 rows): bug names (same, frozen name bugs); bug content (fields in record; several reds per bug); severity_why (five of eight bugs had none); test row (what, test; result is a results row); level and scale (on the check; plan chooses first); old test or case (origin existing, one row); source (same forms); check (planned check, not finished-result check); changed files permission (same code); changed files naming (C.4; only story promises traceability); developer's change (diff_hunks, C.1); expectation source (expectations row, C.2); sides (four fields, C.3); test changed after red (reds row, C.5); case file field (cases.path, hashed by record/files.go).

D §9 (6 rows): report reads record, not plan.json; severity in record and save.json; severity_why a field; three stop documents and delivery (only a story stops); D.1, D.2 absent; Testing tab reads record when no plan.json (second store otherwise).

**6. Thin and later**

S1: thin S1-1 (40 code lines), S1-2 (60), S1-3 (45), S1-4 (190), S1-5 (90), S1-6 (0): about 425. Later S1-7 (35, lasting knowledge), S1-8 (70, two performers), S1-9 (35, ready cases), S1-10 (40, deep look), S1-11 (40, choice and skill), S1-12 (20, who did the step): about 240.

S2: thin N1 (75 code, 70 test, gate rows G1 to G6), N2 (75, tool rows), N3 (0, change unreadable), N4 (45, bug-or-not): about 195. Later N5 (70, limits, reasons, knowledge list), N6 (130, other predicates), N7 (30, second return), N8 (120, critic), N9 (25, probe), N10 (120, stops), N11 (60, late requirement), N12 (40, work while awaiting), N13 (45, back from report): about 640.

P: thin P1 (data), P2 (about 95 code, 90 test), P3 (brief lines, data). Later P4 (about 85 code, P.1 to P.4), P5 (critic and craft lines, data). P6 nothing.

C: thin C1 (data; 0 code; 45 test), C2 (text), C3 (craft lines, 0 code). Later C4 (C.1, 20 code), C5 (sources file, C.2, 30 + 35), C6 (C.3, 30), C7 (C.4, 40), C8 (C.5, 45): about 200.

D: thin D-1 (0 code beyond S1), D-2 (0), D-3 (seeds; key about 90 lines of data), D-4 (cards and runbook about 100 lines). Later D-5 (Testing tab, about 15), D-6 (person-docs, reader 25, D.1 20), D-7 (D.2, about 15); removal of delivery item code about 20.

**7. Cost (all estimates, not verified)**

S1 §8: basis 1.2.0 full request 2314 s, 6.46 USD over five steps (about 460 s and 1.3 USD a step); derived free agent about 410 s and 1.1 USD; ceiling about 2050 s and 5.5 USD. Thin six steps: 2800 s, 7.8 USD (about seven times the free agent). Each more group +460 s, +1.3 USD. Later case returns +500 s, +1.4 USD. Later deep look +460 to 700 s, +1.3 to 2 USD.

S2 §8 (same basis): thin gate and one return 150 s, 0.4 USD; second return the same. Critics (plan, two groups, report) 4 reads at half a step, about 900 s, 2.6 USD. Fix round about 250 s, 0.7 USD each. Stops one turn about 150 s, 0.4 USD.

P §8: tool calls about 10 per story; tokens 3,000 to 5,000 written and about 600 read per stage; time 60 to 120 s (3 to 5 percent of 2314 s); money 0.2 to 0.5 USD (against 6.46).

C §9: rows 6,000 to 12,000 output tokens; brief about 350 tokens; returns 5,000 to 15,000 tokens; a critic about 10,000 tokens. Time and USD not measured.

D §11 (basis: last stage 230 s over two LOCAL-1 runs): thin report 115 to 230 s, 0.3 to 0.6 USD (inside S1's six steps, not to be added twice); one return 60 s, 0.2 USD; late-answer turn 60 to 120 s, 0.2 to 0.4 USD; understanding and plan 60 to 90 s, 0.2 USD each; manual pass 60 s, 0.1 USD. Draft's own sum: 230 s and 0.6 USD thin; 470 s and 1.1 USD with later nodes.

Arithmetic, not netted: thin story = S1 base 2800 s + S2 return 150 s + P calls 90 s = about 3040 s; 7.8 + 0.4 + 0.35 = about 8.5 USD; against 410 s and 1.1 USD that is about 7.4 times time and 7.8 times price, over the 5x ceiling on both. Whole flow: base plus every later figure gives several thousand seconds and well over 10 USD, mainly critics, case returns and deep look; overlaps not checked.

**8. Findings about existing code, each once**

- record/fields.go::checkPath and files.go::fileShape bound path to the story folder: S2, C, P, D.
- record refuses a row with a group (history.go; Item.Group never set by Add): S1, S2, C, P.
- rows.go::checkRouteStages refuses filled exit, critic, stop: S1 and frame.
- Tool-only sections with no writer tool: knowledge_writes (S1, frame); questions and exits (S2, P); runs, evidence, results (P, S2).
- exit_check/trace.go::resultGap reads status: P only.
- exit_check checkTrace, priorResults, coverage compare row.Group: S2 only.
- history.go liveSet keys empty markers by stage and section, no group: S2 only.
- liveSet.admit allows one live expectation per requirement: C only.
- changes.Since covers commits since start only; exitChanges and its question: C only.
- dashboard runRates reads runs.jsonl: P and D. archive.go::tested reads plan.json: D only.
- save.json read by T2, T4, dashboard: D only.
- Grep counts quoted from drafts (not re-run): S1 25 files; C 23 files; P 68 hits in 25 files; D 15 files for save.json, 6 non-test.

**Not done**

- No code or search check of any draft claim (checkPath, Item.Group, checkRouteStages, liveSet, T4, resultGap).
- Not read: cited recons, reviews, FACTORY.md, RULES.md, cards, dispatch.py READER_ROOTS, free/save.go, the registry (owner words taken as drafts quote them).
- Seams file does not exist; "answered" means answered in the named draft.
- Tokens unmeasured (no usage line); wall about 0 s at start.
- Cost sums are arithmetic, not netted.

**Trail**

- Read whole: C:/QAFactory/forge2-wt/arch-1224/forge/specs/20261224-story-flow-frame-plan.md; .../20261224-story-flow-part-S1.md; .../20261224-story-flow-part-S2.md; .../20261224-story-flow-part-P.md; .../20261224-story-flow-part-C.md; .../20261224-story-flow-part-D.md.
- Searches: none run.
