# Architect's answers to the queue of 19.12.2026 (session 81af7cf6, evening)

One answer per open `--for architect` record. Each names the cause in the statement first (COORDINATOR, Escalation and delegation: a card that reaches the Architect is judged as a task first), then the ruling, then what the Lead does. Nothing here is the owner's word; her questions are listed at the end.

Read for these answers: the latest verdict of every escalated task (files named per record), draft heads, `measure/runs/20261219-quality-series/notes.md`, and one measurement of this session (record L-430PKP, N1).

## The common cause of today's escalations

Seven escalations in one day (three spec drafts, four code tasks). Three classes, each already under a standing rule that was not applied at the dispatch:
1. Machinery drafted before the measurement it rests on (safety E0; the assembler's artifact upload G2; the dashboard Q3 (a) ruling). Rule: CLAUDE.md "One experiment before machinery".
2. A node's owns miss a reader of a value it changes, so the builder's own DoD goes red outside owns (L-509 finding A, assembler G1, safety fix 12, dashboard R2). Rule: Dispatch form, checklist item (3) and the readers list.
3. Outside input with no battery table in the first dispatch, so each review finds the next layer of one class: error texts (L-462PGG, L-463PGG), record-file magnitudes (L-485LOQ), transcript markers (dashboard N1), absent money keys (dashboard N3). Rule: Dispatch form, "Outside input ... each a table row".
A fourth cause was in a rule itself: a `blocker` word on a test row sent test-only fixes to the Architect (t-10555LOQ, t-10557LOQ). That rule is changed in this commit (COORDINATOR, Escalation and delegation, the second-reject exception: it reads the fixes, not the verdict's word).

## L-343JGZ -- free road safety draft (two rejects, six blockers in the re-review)

Verdict read: `20261219-t-10538LOQ-free-road-safety-rereview.md` (critic t-10544LOQ).
Cause: the draft orders E0 (a spike of eleven host properties) first and then designs six nodes on its unknown answers. Blockers B2 and B3 are questions only E0 answers; B1, B4, B5 show N1 is two unrelated nodes and N5 does not need the hook. The statement is too wide for one draft, not wrong in its idea.
Ruling: draft r2 is stopped in this form; no third fix round of the whole.
1. Now, independent of E0, each as its own narrow card written by the Lead from the draft's text:
   - N6 (outside text fenced as data): judged fit; build as written.
   - N1a (the project's secret patterns join the redaction): owns `project.go`, `knowledge.go` and their tests; a pattern is compiled when its row is written; an existing bad row is skipped with one said line and never closes a command (B4); one row red on the base.
2. E0 is run by the Lead before any hook design, with two added measures: (12) from a subfolder cwd, whether the project's settings fire and what the project-dir variable holds; (13) the payload session id after a resume, and after a compaction where it can be produced without a person. A property that cannot be produced is written `unmeasured` and read as "no".
3. After E0, one redraft of the hook slice only (N2, N1b, N3, N4), E0's file in its `facts:`. Fixed now, so the redraft does not fork on them:
   - B1: an allow-list. A bound performer call writes only the performer files, `free/*/patches/**` and the probe's `ok-*`; any other work-root path is refused. The list is a data row.
   - B2: the probe launch carries its own launch field and runs with the project root as cwd.
   - B3: F6's triggers are E0 (5), (6), (7), (13). `Guarded` proved on a launch opens the launched road only; the agent-led road on a real project needs its own proof row, and until it exists the F6 (a) branch is a node with a test row, not prose.
   - B6: F1's price names the residual (an interpreter one-liner writing a work-root file) and its carrier.
4. N5 (stage-end list of product changes) is its own card after E0 (10): it owns `tools/rows/free_stages.go`; the end answer names the skipped prefixes once; a knowledge key is read over the default row (B5).
Waits for the owner: nothing new; the Lead's forks stay on L-515LOQ.

## L-393JGZ -- package assembler draft (two rejects; G1, G2, G3)

Verdict read: `20261219-t-10545LOQ-package-assembler-rereview.md` (critic t-10547LOQ).
Cause: the plan is sound (findings 1-13 of the first review are closed); the draft sits at 39,735 of 40,000 bytes with four nodes, so each round opens edges it has no room to state. `decomposable:` as the critic wrote.
Ruling: the plan stands. N4 (the measuring arm) moves to its own part file; G1-G9 are applied as the critic wrote them. G1: one `host_row(cfg)`. G2: `include-hidden-files: true` on both uploads and a re-digest of the downloaded tree. G3: by code, the arm refuses a source tree, and the five cards are re-pointed at an assembled package in N4. The fixes change no architecture: no third plan review; the Lead checks the fixes, then builders N1 -> N2 -> N3, N4 beside them.

## L-430PKP -- dashboard nodes N3 (price) and N1 (transcript reader)

N3, verdict read: `20261219-t-10572LOQ-dashboard-price-rereview.md`. Cause of attempt 1: the card never said an absent token kind is unknown, never zero (class 3). Attempt 2 is converging: the money code is fit.
Ruling: a third round is allowed, fixes only: an empty correction path means "no correction file" and gives the list alone with no note (finding N1, with the row asserting no note and one rate); the two sum rows of finding N2. The root-handle form of `Load` (finding N3) stays with dashboard node N4, as the plan's r3 says. Money: a critic re-reads the fix diff, empirics first.

N1, verdict read: `20261219-t-10571LOQ-dashboard-transcript-rereview.md`. Cause: "which record is a person's message" was left to the builder; it is a host-profile fact and needed a measurement.
Measured in this session (keys only, content not read; `python3` count over `/root/.claude/projects/**/*.jsonl`, 1,191 files, 29,981 records of type user, grouped by `origin.kind`, `promptSource`, `isMeta`, `isCompactSummary`, `isSidechain`, presence of `toolUseResult`, content shape):
- `origin.kind` is absent on most records, a person's included (1,076 string records with `promptSource` sdk and no `origin`); present values: `human` 101, `peer` 263, `task-notification` 112, `coordinator` 16.
- every `peer` and `coordinator` record carries `isMeta` true; `task-notification` does not (111 of 112).
- `isCompactSummary` true: 32, with neither marker above.
- string-content records with `isSidechain` true and no other marker: 399 (a subagent's prompt).
Ruling (R1): a positive rule is not available (a person's record often has no `origin`), so the profile row holds two things, both data: `not_person`, a list of `{path, equals}` pairs (`isMeta` true, `isCompactSummary` true, `isSidechain` true), and `person_origin` `{path: origin.kind, equals: human}`: when that path is present with any other value the record is not a person's. An unknown future origin kind therefore reads as not a person. Direction of error, both sides stated in the code comment: a harness record read as a person's splits a turn and moves a request to `no ticket`; a person's record read as the harness's joins two turns under the earlier label; sums are unchanged either way. Rows: one per pair, one for an unknown origin kind, one for a person's record with no `origin`.
R2: the allow rows for the two test files are written in the same round; the node's owns gain `forge/universality-names.json`. R3, R4, R5: as the critic wrote.
The round runs on the Lead's model with a critic re-read of the fix diff (two rounds on the builder's model each missed a marker class).
From now on a factory builder's DoD names the CI-only checks (`universality.py`, `go_checks.py crap`, `go_checks.py cognitive`): see L-105.
Waits for the owner: node NM and spec pairs m9, m24, m27, m28 (L-516LOQ, money in git).

## L-433ROH -- texts Q3-Q5 and the reading of series S

Read: `20261219-t-10555LOQ-free-brief-texts-rereview.md`; `measure/runs/20261219-quality-series/notes.md`.
Cause: the texts were judged by critics as texts; their accept is a behaviour read, and the read failed: (b) 1 of 3, (c) 0 of 3, (a) 1 of 3. The one run where (a) and (b) held, sq-8, is the run that missed a defect and the dearest of the series (n = 1: `estimate, not verified`).
Rulings:
1. Q3, Q4, Q5 are dropped, not reworked: branch w/t-10555LOQ is not merged, its test row `TestPagePathsAreIndexIds` goes with it. Reasons: not accepted by their own reads; the factory is not below the free agent on those reads without them (free: (a) 0 of 2); a text that does not change behaviour is weight. They return only on the owner's wish for such a trait or a run where its absence hurts.
2. "Not worse than before" on a k-of-3 count: one run of difference between two arms of three is not a verdict of worse. Worse is a count below the owner's target (W-586LOQ: all three defects in 2 of 3) or two runs lower. Series S on that reading: holds.
3. The merged state (Q1, Q2, Q6, Q7 without Q3-Q5) was not an arm of its own. No dedicated rerun: it is the `before` arm of the next quality series, and until then stands on the series' `after` arm, which contained it. No revert.
4. Q9 (cost rows in `forge/mechanisms.json`) covers Q1, Q2, Q6, Q7 only.

## L-449PGG -- secret table (four fix rounds used, blocker F14)

Verdict read: `20261219-t-10490LOQ-secret-table-rereview-2.md`.
Cause: two parsers of one table (Go and Python) are brought to agreement by hand, shape by shape; the root fix is the planned switch of the Python hook to the one parser (C4-10, OB-2), not more rounds here. Round 4 itself went against its card (it refused a kind C4-11 delivers).
Ruling: a fifth and last round is allowed with F14's smallest fix exactly (the Go reader accepts `block_regex` and refuses only a ref on it; the comments name the OB-2 switch) and F15 (the duplicate rows). A critic re-reads the fix diff; then the branch merges. Any further difference between the two readers is not this card's: it closes with the C4-10 switch.

## L-463PGG -- refusal texts (blocker: a test row asserting Linux words)

Verdict read: `20261219-t-10557LOQ-refusal-texts-rereview.md`.
Ruling: one last round, tests only: N1 takes the expected words from the OS (the critic's form) or asserts the cause with `errors.Is`; one row for N2; N3's row, or the hand-back line the critic names. No product code changes, so under the changed second-reject rule the Lead checks it itself; go-windows on CI is the witness.

## L-509LOQ -- one rule stored twice (second spec reject: A, C)

Verdict read: `20261219-t-10509LOQ-knowledge-answer-rows-rereview.md` (critic t-10530LOQ).
Cause: class 2 (a test pinning the saver's row count outside owns) and one second reader of plan.json. The owner rule itself was replayed by the critic on the R1 rows: 15 rows, no pair.
Ruling: N1 and N3 stand. Findings A-I are applied as the critic wrote them; no third plan review; builders N1 -> N3; one R1 rerun proves both.
Section H (the last stage gone `without`): the owner's question, with a third option from the Architect, recommended. (c): at `without` on the last stage the saver writes only the rows that cite her answers of this request; found rows are not saved and the end print names them as not saved. Reason: under N1 her answers' rows are never judged by the last stage (the asking stage's list owns them), so they need no last stage; a found fact has no judge without it. Q1 (the led road's error at that point) is fixed in the same node on every answer of hers.

## Notes read and closed

- L-452PGG, L-462PGG, L-485LOQ (notes of fourth rounds): cause class 3 above; the second-reject rule change removes the test-only escalations. Closed as read.
- L-105 (which spec defects repeat): the three classes above, from today's seven escalations. Owed, for the Lead's next small-work batch: `dispatch.py new` for a builder whose owns touch `factory/` prints the CI-only checks into the DoD. The record goes to the Lead with that.
- L-459WAS (sections named after a compaction): left -- it needs a design measured against a missed rule; nothing today measures one. Stays for calibration 3.
- L-148 (calibration rows owed on the owner's computer): left -- this session is a cloud host too.

## For the owner

1. The last stage gone `without`: (a) save everything earlier stages wrote, (b) save nothing as today, (c) save only what comes from her answers (recommended).
2. Money in git (L-516LOQ): the Architect agrees with (b), tokens in the files and prices on the dashboard page; (c) would take the request records (plan, answer, findings) out of the team's repository, and with them the traceability the factory is built to give.
