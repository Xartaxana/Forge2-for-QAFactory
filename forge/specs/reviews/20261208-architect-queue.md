# Architect session 2026-12-08: answers to the open `--for architect` records

Session 339087cb, the owner switched it to the Architect ("Разбери очередь архитектора"). One answer per record: a decision or `left: <why>`. Each number names its command.

## L-66 carry ledger forge-hooks: decided
The record named 535 rows; `python -B forge/tools/carry.py unplaced` listed 22 at the start of this session (the rest got their verdicts on 26.11 and 01.12). All 22 have verdicts now: 21 `dropped` with a reason each (decider `architect 2026-12-08`), FH-2080 `carried` at CLAUDE.md Worker duties (the token rule already named it as its case; the id joined that section's `carry:` line). After: `carry.py unplaced` prints `none`. `carry.py check` stays red on 15 rows whose home is forge/calibration.md or forge/siblings.md; they wait for L-57 (the owner's word), not for this record. Commit a9e7687.

## L-146 foreign_write, the class "a named git target judged as main": closed; N6 is no product logic
Read: forge/hooks/foreign_write.py git_chain, git_target, git_writes, main_refusal, main_rule, judged_trees at HEAD, and the verdict forge/specs/reviews/bugs-1208b-rereview3.md.
- One resolver: git_target feeds both git_writes (protected roots) and judged_trees (the main-checkout rule). No second reader of the -C chain or of --git-dir/--work-tree was found in the file.
- My own probe, 20 commands on a scratch clone, a linked worktree and the main checkout (`main_rule` called in memory; nothing written): main named by `--git-dir` (with a trailing slash, with `/.`), by `GIT_DIR=`, by `export GIT_DIR=`, by `-C`, by `cd`, by a `--work-tree` into a subfolder, each from the clone -> refused with the right letter; the clone or a worktree named from main -> not refused; `--git-dir=<clone>/.git checkout -b q` from main (main is the work tree) -> refused. 0 mismatches of 19 expected values.
- N6 (the judged_trees call is made only when the subcommand is in LETTERS): main_refusal already returns None for a subcommand outside LETTERS, so the gate repeats an existing condition one call earlier. No verdict changes on any input where journal.py loads; with journal.py broken it gives back the behaviour of before the round. It is a hoist, not a new branch: border 0 stands.
- Left as it is, knowingly: with journal.py broken, a letter command still skips judge (main_rule raises, the guard warns and passes). The hook's warn mode is its design (a hook crash never blocks work), a broken journal.py reds every store tool at once, and the guard prints `not checked`. No code.
- Wrapper forms (`env GIT_DIR=... git`) are not read: W-253, D-31.

## L-123 t-9226, second reject at the Lead's tier: the Lead's handling stands
The journal trail: reject 1 not converging, reject 2 `converging` with wording-only fixes F8, F9, one last round, accept `fixes checked by Lead ... border 0`. Verdict forge/specs/reviews/t-9226-positive-set-r2.md has no blocker line. This is the second-reject rule of Escalation applied as written. No rule change.

## L-140 gateway N3 (t-9273), four fix rounds: no new rule
left in part: the journal of t-9273 and its verdicts are not in this clone (a positive control of the same grep finds t-9226 and t-9570 in logs/journal), so the trail is read as the record tells it, estimate, not verified. Decision on what the record asks: no rule. The class it names (a guide one-liner that passes while reading nothing; a path relative to the calling shell) is already the positive-control duty of CLAUDE.md Worker duties and the absolute `owns:` of the Dispatch form. The Lead decided under W-357, which covered that week.

## L-80 the Architect's start checklist: the rule now names forge 2's own steps
forge/COORDINATOR.md Tiers and roles pointed to a frozen file on the owner's computer that no cloud session can read and whose steps name old-forge files. The line now reads: the start print, `worklist.py list --for architect`, Delegation and roles (where W-301's "takes first" rule stands). The old file's four-layer commit review is not carried as text: forge 2 reads a mechanism commit by Cost of a mechanism (outcome, origin run, cost, detector, skip, axes). Ledger row FR-1009: `carried-differently`. Cutting the line whole would have needed the owner's word (rule-cuts gate), so it is reworded. .claude/agents/architect.md needs no edit: it sends the Architect to "the checklist named there". This session ran those steps.

## L-118 records of two live sessions: one road
The shared stores (forge/worklist.yaml, forge/owner-words.yaml) are sealed over all their records, so a commit can carry them only whole. Decision: that is the road. A record is a done fact once its tool wrote it, like a journal line, and is not "another session's uncommitted path"; whichever session commits records first commits both shared stores whole and together (a record may cite a word, `worklist.py check` resolves `owner:W-<n>`). Rule text: forge/COORDINATOR.md Parallel writers, gap (4). No code.
Edges, measured in forge/tools/worklist.py::source_problem and cmd_check: a source path is checked for existence only at `add`, a commit sha not found locally is an info line, a W-id must resolve (hence "together"). If a neighbour's record names a hand-written file the neighbour has not committed and a check reds on it, the neighbour's commit clears it; the committing session never edits the record and never commits that file. A neighbour's journal file stays its own path.

## L-108 and L-121 the first calibration: read
One record twice. The reading is forge/specs/reports/20261208-calibration-1.md; the journal carries the `calibrated` line.

## t-9574 (L-88, retro counts store-tool refusals), four rejects: one last round, then closed
Journal: `journal.py rejects t-9574` prints four rejects, all capability. The remaining verdict (forge/specs/reviews/bugs-1208c-rereview3.md on w/t-9574) held one blocking finding of one expression (D1), one regex (N1) and a wrapper-head question (F1).
- Ruled: D1 and N1 are fixed exactly as prescribed; F1's unquoted mention is dropped (closing it needs a table of wrapper heads, the class W-253 cut; 0 misbooked of 858 real results by the critic's count); F1's quoted-mention row is added. Then a critic re-review (the verdict was a blocker), then the Lead's accept.
- Weighed and not taken: moving the count into the journal (each store tool writes a `refuse` line on its own refusal). It would remove the transcript reader, but journal.py cannot journal its own refused write ("a refusal writes nothing"), so two roads would remain. The transcript reader stays the one carrier that sees all the store tools; retro.py's head names it as the one exception to "counters read journal lines".
- The lesson is the Lead's dispatch form, not a new rule: the first DoD of the task did not run forge/tests/test_token_tools.py, so four red rows went unseen for a round.

## L-149 spec walk phase 1, the G6.P waiver where a story writes outward: G6.P is never waived
Judged as a task first (COORDINATOR, a card at the Architect after its rounds). The statement was wrong, not the drafts: plan decision 1 split the owner's exception "the stop before an outward write" (W-374) into two cases by a prediction the frame's data cannot give before the write. The result destinations (`accept_target`, `delivery` rows) do not cover an MR or a push of test code (t-9601 R1); hook `outward_write` sees only literal writes and shows no document (C4-5 errs green on indirect execs, the agent-led path has no hook; t-9602 N1, N2). Four rounds attacked the predicate; the fifth would have too.
- Ruled: the frame has exactly one stop before an outward write, G6.P ("before MR and any outward write"), and W-374 names it. G6.P is never waived; no predicate asks whether a story writes outward, every story reaches the report stop alike. The per-write permission (X5, a person's row) is unchanged and is no stop. A `critical` question is never waived (decision 1 (b) stands). Key `stops_waived` keeps accepting any stop id (S1, no refusal on `set`; the person's word stays verbatim in the answer); the one mover, `run_stage.py`, never skips G6.P and says so where it matters: the report stop's line "G6.P is never waived (W-374); your word <answer id> waived <ids>". One place, no second text. (D-38)
- Weighed and not taken: the critic's option A, the round-4 data test plus "the story plans any write frame 2e counts outward (the test plan's 'Where tests go', a found practice, the person's word); unknown -> asked", with the hook as a second net. It reads wording and found text (frame section 3: predicates never read wording, FR-12; no right from found text), and it saves one wait only in a story that publishes nothing, while frame 2e counts a push as publication, so a story with autotests, cases to a case manager or bugs to a tracker is outward anyway. A predicate that failed four reviews, for that saving, is growth against plan 4 and 1е.4. Option B (a C4-5 amend refusing every unproven exec while G6.P is skipped) hinders acting (provision 4) and was not taken either.
- Cost: one report wait per story; the report is what the person reads anyway. G1.P, G3.P and G5.P stay waivable, so a story runs from the person's word to the report with no stop.
- What follows (Lead-class): S1 rewritten once in the seams file and the three drafts (t-9602 N3, N4 fall with it: the texts "never G6.P in a story with an outward write" become "never G6.P"; p1c K6's MR row becomes "`stops_waived` holding G6.P -> the report stop is asked, its line names W-374"; `run_stage.py` leaves p1a 3.4's readers of the target table); a critic confirmation of the S1 texts, then the Lead's accept of t-9592, t-9593, t-9594 and the apply. Plan decision 1 is corrected (v5) so the owner reads the rule as it stands.

## L-148 calibration 1 rows owed over all sessions: left
- left: the other sessions' transcripts are on the owner's computer; this Architect session runs on a cloud host and cannot read them (`list_computer_folders` at the start of the Lead's stretch: no computer attached). The record stays open for the first Architect session on her computer, as it says.

## L-151 spec walk L-14, two rejects of the draft: the executor rule does not reach fixed option rows; the draft is split
Second Architect session of 08.12.2026 (cloud, on the Lead's branch). Judged as a task first. Read: draft r2 `forge/specs/20261208-spec-walk-l14-draft.md` whole, both reviews (t-9668, t-9675) whole, the assessment whole, W-229, W-231..W-234, W-242, W-377, C4-3 in part3b, A28 (a), (b) and A29 (b), (c) in part8, the frame's `at_stop` row, `factory/RULES.md` Refusals and doors.
- Cause, in the statement and not in the drafts: L-14 said "carry 28 details into C4-3 and C2-2", and the brief's "covered already" column asked whether the old words stand in the new spec, never whether the outcome is already held. For the craft half (C2-2) words are the product, and it passed both reviews. For the code half every detail became a new field with a check, and each round the critic joined the new fields to cards the draft does not own: r1 opened six such blockers, r2 two more from r2's own text. The draft stands at 39,869 of 40,000 bytes (rereview spot-check, `wc -c`), so the fixes of findings 13-15 do not fit either: it is `decomposable`.
- TQ-17 and TQ-38 ("an answer nobody executes is not offered") were already held twice before L-14: at design time by RULES "Everything a person decides at a gate has an executor" (the card that fixes an option states the step that performs it, the plan critic checks it), and at run time by A28 (a) (an answered blocking question yields a move `caused_by` it, an open follow-up, or the conductor seam). A29 (b), (c) state their moves (`stand.py release`, "her words journaled -> `known`"), A28 (b) its pass and stop, the frame's `at_stop` row the V4 moves. An `executor` value in those rows would be a third carrier of the same fact with no reader.
- Ruled (D-39), the answer to the question: no node for the executors of existing option rows, and no clause listing them. (1) A fixed option -- a row a form or a cause fixes: A28 (b), A29 (b), (c), `approve` V4, `bug_or_not`, and L-14's own `env_missing`, `delivery_blocked`, `prove_by_run` -- carries no `executor` field; its executor is the move its card states. r2's sentences "executor the asking stage / the delivering performer / `reds`" stay as those moves, as card text. Struck: L14-5 "a fixed option in its `questions.yaml` row", K10 "every fixed option (the A28, A29 and L-14 rows) names its executor in its row", the test row "every fixed option's executor", and the section 1 check row's second half. (2) A role-written option may name `executor`; with none it is the asking stage, whose performer is relaunched with the answer (A28 (a); the answer row keeps C4-3 K1). So "not offered: no executor" does not exist; struck with its K10 and test rows; F1-b's `executor` is optional. A default instead of a mandatory field (plan 1е.1). The Lead's ruling F3 (a) keeps its other half, fewer than two role-written options refused with its door. (3) TQ-17 and TQ-38 land as one rule of the `questions` page (L14-1 (7)): an option is written only when the asker can say who acts on it.
- Finding 14 is a gap of the applied spec, not of L-14: the frame's `at_stop` row promises the facts list "awaiting your word (C3-5)" and C3-5's facts lists do not hold it (rereview trail: `grep -i awaiting` part3). D-38 leans on that list: without it a waived stop's items never show at G6.P. Fixed in this round as the critic wrote it, clause F1-d in C3-5 with its test row; the Lead writes the `defect_found` line against the task that accepted the waiver text.
- Split (D-39): part 1 = L14-1..L14-3 (C2-2), `fit` in t-9675 -- applied now on that verdict, with TQ-17/TQ-38 added to L14-1 (7) (one clause, the Lead's own check); it leaves the draft, which frees its bytes. Part 2 = C4-3 with F1-a..F1-d and F2-a..F2-c: one r3 under the same task with exactly these fixes -- (1), (2), F1-d, finding 15 by the Lead's choice -- edited by the Lead (prescribed fixes, a resubmission), then a critic re-review of the fix diff and the verdict only (`re-review: blocker`). A blocker from text r3 did not touch returns here, not to a fourth round.
- Weighed and not taken: the critic's (a), one clause naming every executor (a second text of A28's and A29's moves, to be kept equal by hand); the critic's (b), K10 narrowed plus a node for A28/A29 (a tail for a field nobody reads, against No tails). No new rule: the Delegation rule on a spec that changes a field's meaning and the W-373 rule already cover the case; what failed was the brief's "covered already" question, which the Lead words as "is the outcome held" in the next carry brief.
- Waits: nothing but part 2's apply. Part 1 applies now.

## Factory language: Go (D-40; W-386..W-389)
Same Architect session, on the owner's question in chat. Measured before deciding: `measure/runs/20261208-language-probe/result.md`.
- Decided (D-40): factory code in Go on the standard library; the forge stays in Python. A tool name in the spec is a command name, its extension ignored (W-387, 2); Go practice, so one executable with subcommands (W-387, 3); the built executables committed in the plugin repository, no network at install (W-387, 4); unsigned (W-387, 5); data in JSON syntax (W-387, 9); no line ceiling for factory code (W-389).
- Done in this commit: the runtime line of `factory/RULES.md` (Writing factory code); `forge/budgets.json` `factory_code` ceiling `null`.
- Owed, Lead-class, one record L-154; nothing of it blocks the spec walk in flight:
  1. Spec: frame fork F10 reads Go; one line in the frame "a tool name is a command name, the extension is no language"; the invocation form `factory <tool> ...` named once (the cards' `python -B factory/tools/<x>.py` lines in `forge/ci-jobs.json` rows `w1` and the like follow at build time). `secret-patterns.yaml` and the other data files stay JSON syntax.
  2. Build and delivery: a CI job cross-builds the executables (the probe built windows/amd64, darwin/arm64, linux/amd64 at 3.1-3.2 MB each) and the repository carries them; which targets, and how a stale committed binary is caught (a rebuild compared by hash), are the designer's.
  3. Quality checks for Go (W-388: ready tools where they exist, our own where no good candidate): `gofmt`, `go vet`, `go test -cover`; `crap4go` (github.com/unclebob/crap4go, not run here, no releases: try it on the pilot before trusting it); dead code (`golang.org/x/tools/cmd/deadcode`: estimate, not verified here); import cycles are refused by the Go compiler itself; unused dependencies cannot exist with no third-party module (`go.mod` with no `require` is the check); lint suppression (`//nolint`, and in the forge's Python `# noqa`, `type: ignore`) refused. The forge's own Python: suppressions exist now (`git grep -c -i -E "# *noqa|type: *ignore|pragma: no cover"` over `forge/**/*.py`, `measure/**/*.py`: hits in at least 10 files, the three kinds not told apart) -- a baseline-and-shrink row like the other ratchets, plus vulture and deptry as candidates. Mutation: no ready tool chosen; the critic's hand probe (three mutants) is language-neutral and stays. Each new job owes its `forge/mechanisms.json` row.
  4. The owner's quoted warning (W-388): an agent picks a short patch plus a comment instead of a refactoring, and the next agent reads it as the project's norm. A critic question, not a linter: one line for `.claude/agents/critic.md` (a workaround comment in a diff is a finding unless the dispatch names it) -- a role-text change, so it owes its live run.
  5. In place of the line ceiling (W-389): the numbers that already exist say what she asks for -- the comparison table against the free agent (BOOT yardstick), `refusals` and `fix_round` per story (frame 2f), time and cost against the free agent. Which of them is read as "the factory hinders" and where it turns red is a design question, kind idea; `forge/COORDINATOR.md` (Owner's words and questions, owner away) and plan 4 still speak of the `factory_code` ceiling and are corrected with it.
  6. Hooks (the owner asked whether "hooks adapt to the harness" is worked out): yes, in frame 2e and card C4-5 -- hook points are data, one neutral event and verdict, a host profile per harness (`factory/data/hosts/claude-code.yaml`) translates, `host_adapter register --print` prints the registration fragment for that host, `probe --point` proves each point live, an unproven point falls to its floor check at stage exit. Gaps: only the first profile (Claude Code) is specified, none for Codex; the design note the frame points to (`docs/tasks/specs/20261124-host-profile-hooks-plan.md` sections 3, 8-10) is in the old repository only (`ls` in this one: absent). With Go the hooks are subcommands of the same executable and the registration fragment names it; quoting and paths on Windows are what `probe` measures.
  7. Pilot: the first Go node goes whole, spec to CI, before a stream of nodes; it measures items 2, 3 and 6. The role rules are language-neutral but for one line (`.claude/agents/builder.md`: "run with `python -B`"); no new exam is owed for the language.
- Not measured: Windows Defender and macOS Gatekeeper on an unsigned binary on an ordinary work computer (the CI Windows machine reports real-time protection off). If they block it, D-40 returns to the owner.

## L-152 L-14 part 2 at its ceiling, clause F1-d: the "awaiting your word" list reads the story record
Judged as a task first. Read: rereview 3 (t-9690) whole, the frame's section 2a (record header, Absent and Unreadable, the `at_stop` row), C4-1's waiver passage in part3b, D-38, D-39.
- Cause: three rounds looked for the list in side evidence -- the project key `stops_waived` (my own D-39 took the critic's first wording without checking that a waiver is project-wide and a skip is one story's; finding 16), then a journal line (findings 21, 22). Neither is where a story's state lives. The journal is run measurements (frame 2f), read by the dashboard; a gate label must not hang on it. The one file every stage and every fact reads is the record (provision 3), and `run_stage.py` already writes the move there.
- Ruled (D-41): how a stage's stop closed is written in the record. `run_stage.py`, in the same record write as the move to `exited`, sets in that stage's `stages` entry `stop_closed: answered | waived` and `stop_answer: <answer id>`. `docs_build.py facts` lists under "awaiting your word" the items of every stage whose `stop_closed` is `waived` (frame `at_stop` row: sources, understanding and assumptions at G1.P; the test plan, its late REQs and proposed tests at G3.P), read through `record.py`. Findings 21-23 fall with the source: no journal kind and no second journal parser (21); an absent or unreadable record keeps the frame's own rule, an error with its door, never empty (22); a stop re-asked after a reopen and approved overwrites the entry to `answered`, so its items leave the list, and a revocation after the skip changes nothing (23, and r4's own test row). A stage with no stop has no `stop_closed`. The skip's journal line stays as it is, a measurement.
- F1-d leaves the L-14 draft: it was never one of the 28 details but a gap of the waiver text (D-39 said so and still kept it in the round; that was the mistake of form). It is its own short draft under a new task: the frame's record header ("`stages` (state below + since, and how its stop closed)") and `at_stop` row ("journals it" gains "and writes `stop_closed: waived` with the answer id"), C3-1 (the two fields), C4-1's waiver passage, C3-5 facts and deps, test rows {waived -> listed; re-asked and approved -> not listed; revoked after the skip -> still listed; record unreadable -> the record's own error}. Narrow enough for the Lead to write itself with a `dispatch_skipped` note; one critic pass as a plan (it adds a field a gate label reads). L-14 part 2 gets no fifth round: removing F1-d and its section 6 row and choice 13 is a deletion the Lead checks itself; L14-6 keeps naming the list; part 2 applies together with or after the short draft.
- Waits: the apply of L-14 part 2 only.

## L-153 five-projects walk-fix draft, two rejects: the statement stands; "story-created" is established by a listing, never by absence from the VCS lists
Judged as a task first. Read: rereview t-9691 whole; the draft's section 1, P1, P3, P5 and the Lead rulings F7-F9; the frame's Places line.
- The statement is sound and is not stopped: F7 is one rule and a security line (a write into her product repository only on her word; a found folder opens nothing there until her yes at G6.P), which the light factory keeps as code (plan 1е.4: gates and security). The three blockers are not one cause. 2 and 3 are text that did not follow F7 into two more places; 1 is a real hole in a definition.
- Blocker 1, ruled: P3 infers "the story created it" from absence in the first snapshot's tracked and untracked lists; an ignored file is in neither, so silence became an allow. Existence is established positively. Before the first launch after a project place under a `product` root is person-sourced for the story (the story's start included), `run_stage.py` has `world.py` list every path present under that place by a directory walk -- paths only, ignored files included -- into the story's first snapshot of that place. A path is story-created when it is absent from that listing and from the tracked and untracked lists; a place with no listing -> every existing path there is existing (the draft's AR-28 line). The hook and X5 read it through one `world.py` function (finding 5, taken with it); A2's `amends:` names C3-4. K9 gains "an ignored existing file in her place -> refused". Not taken: reading creation from `observe` journal events (a gate fact hung on the measurements journal, the same mistake as L-152). Residual, named: an ignored file changed by a shell command is invisible to `world.py diff` in any design; the hook's refusal covers the write tools.
- Blocker 2: P1 takes the critic's wording, "or a new file of the story in a project place A2 opens (A2)". Blocker 3: one passage each for C3-7 and C4-8 `project differs:` and `free agent:`, as the critic wrote them.
- Round: one r3 with exactly these fixes and findings 4, 6, 7 (5 is in blocker 1), edited by the Lead (prescribed fixes, a resubmission), then a critic re-review of the fix diff and the verdict only (`re-review: blocker`). The draft is at 39,031 of 40,000 bytes (`wc -c`): if the fixes do not fit, section 3 (siblings, stale by finding 7) is cut to its three live lines first. A blocker from text r3 did not touch returns here.
- Waits: the walk-fix apply only.

## L-156 pre-start gaps part 1, two rejects: the statement stands; the revise row takes its run from the row it supersedes; the record road gets a stated build

Decision D-42. Judged as a task first (W-373): critic t-9708 closes "each is a one-clause fix local to its passage", and the passages read whole agree; the statement is right. Two points of design are corrected beyond R22.

- Blocker 1: R22 stands. The variant is the tool's checked `--variant` option; `variant` leaves the tool-filled lists of PG14 and K12.
- Blocker 2: no sha256 is added. `output.txt` is written by `run_tests.py` itself, the sha256 in C4-4 belongs to files copied in (`--report`, `--evidence`); a hash with no verifying reader is a field nobody reads. PG23 reads each artifact "as C4-4 keeps it".
- Blocker 3, correcting R22's "names the run it read": the critic types no run. The `revise` row takes the run of the pending row it supersedes (`record.py revise <pending id>` already names it), and that run's variant and build by A9's build rule. As the basis of a green the critic reads only evidence rows of that run's variant and build; an evidence row of another build is named in its reading and is no basis (else a run on build 43 goes green on a capture of build 42 inside one attempt).
- Finding 5 enters r3: `run_tests.py record --build <as the source states>`, written as `stated_build`, read by the build rule as a supplied row's (stated, never measured; the facts say stated). With none given the row stays as today. Without it a project whose tests run on its CI loses every recorded green once one row of the variant is measured -- worse than the free agent on that project.
- Findings 4, 6, 7, 8 by the critic's wording. Note 9 confirmed: the critic's reader is `context.py`.
- The screens class (A20, C3-5 `manual_pass_report`, frame 2d) goes as passages in part 1b in the same r3.
- Round: one r3 by the Lead (prescribed fixes), then a critic re-review of the fix diff and the verdict. Part 1 has 1,006 bytes left (`wc -c`, the verdict's note 10): new text goes to part 1b. A blocker from text r3 did not touch returns here.
- Waits: the part 1 apply, then part 2 + 2c and R21.

## L-89 parallel sessions, two rejects of the draft: the ids half goes; the landing is git's own merge with the store tool as merge driver

Decision D-43. Judged as a task first (W-373). The ids half (N1, N2, N4's id text, N5; W-390) is right and fit by the critic's lines 1-4, 9; it waits for nothing in the landing and goes as its own draft now.

The landing half grew a second git beside git: a path listing (`take`, `both`), a `merge -s ours` run by the store tool, and a hook row (N6) chasing spellings of `git merge`. R1 and R3 are properties of that road, and each fix round found new ones. The cause is one fact: a sealed whole-file store cannot be merged as text. Only that needs code.

- Shape: the three-way judge of a store (base, ours, theirs -> one sealed store) is one pure function per store. Git calls it as a merge driver: `.gitattributes` names the driver for `forge/worklist.yaml` and `forge/owner-words.yaml`; the session start hook sets the driver command in the clone's git config (idempotent).
- A neighbour's branch lands by an ordinary `git merge <ref>`. Git merges every other path, writes the merge commit, and refuses over a dirty store -- all by itself.
- No driver configured, or the driver refuses: git stops, the store is in conflict with stages 1-3 in the index. The door: the same function run by hand over those stages; or abort, `set` on one side, merge again.
- Dropped: the path listing, the tool's own `-s ours` merge, N6 whole, invariant I7. No hook row guards `git merge`.
- R2 stays and is the core of the new N3, by the critic's wording: append-only lists unioned, dicts judged key by key, a rule named for every field; a true two-sided conflict -> the driver exits non-zero. R5 (a), (c), (d) stay; R4's readers are answered for the files the two new drafts touch.
- Measured first (`measure/runs/20261208-merge-driver-probe/result.md`, git 2.43.0, the cloud host): driver and clean tree -> exit 0, both sides' records, two parents; dirty store -> exit 2, nothing changed; driver fails or is not configured -> exit 1, stages 1-3. Windows is not measured: the new draft's first test row measures it; the by-hand door holds either way.
- Rule (c) in the main checkout and a merge stopped on a conflict: the hand door ends in a commit of the merge; the designer states its one form (the Lead rules it if rule (c) must name it).
- Round: the ids draft is the existing draft cut to N1, N2, N4, N5 (a resubmission, critic re-review of the cut). The landing is a new short draft by a designer, one critic pass as a plan.

## L-154 Go follow-ups, second reject: the design stands; the host build is the run's first act, not a DoD line

Decision D-44. Judged as a task first (W-373): critic t-9734 closes N1-N10; the two blockers are one-line edits of the round's text.

- R1, worded here: the host build is the first act of the run in the run's own tree, by whoever runs it there -- never a DoD line (a DoD runs after the work) and never the Lead's tree (`factory/bin` is ignored; a fresh linked worktree holds no build). G32: «starts on a fresh host build: before its first story step `python -B forge/tools/factory_build.py host` is run in the run's tree (exit 2: the run does not start) and its `fresh` or `built` line stands in the hand-back». The same words in GQ14 (a) and the C1-8 edge.
- R2 and R3-R9 by the critic's wording; R6 with the measured figures.
- Round: the Lead's own last round, no new critic pass of the plan; the cards meet their critics at build. Proof by commands: `refs.py check` green, every Old once in its target, `size_ratchet.py` green with the G32 line as written. A finding after this round goes to the work list.

## L-159JGZ phase-5 re-walk fixes, second reject: the statement stands; one last round with the critic's fixes

Decision D-45HOU. Judged as a task first (W-373): critic t-9739 found all 93 Olds once and refs green on the applied clone; both blockers are local to their passages (RF1i and RF17 read whole here).

- Road (a): the Lead runs one last round with exactly R1-R6, then a critic re-review of the fix diff.
- R1, one addition: with the fix, any live `publish` row of the story opens the hook for any destination inside the delivery launch. The passage says it in words: the hook judges the launch and the story, never the destination (no per-tracker parsing, provision 8); the destination is judged at the launch's return by X5, per `delivery` row against a live `publish` row of that target, and a write to a destination with no such row is an X5 debt named in the report.
- R2 by the critic's wording: only her answer at `stand_busy` removes another host's lock.
- A blocker from text this round did not touch returns here.
- Waits: the re-walk apply, board O2 and O3.

## L-160JGZ the landing draft, second reject: the by-hand door of D-43 is cut; one door, abort and merge again

Decision D-46HOU, road (b). The wrong place is D-43's own: it offered a second way out of a stopped merge (the store function run by hand over the index stages). Three rounds of the draft defend that road -- `--stages`, `--base-read`, markers on every driver exit, stage readers in the write roads, a pin on `merge --continue` -- and G1 now asks it to rebuild git's recursion.

- One door for every stopped merge: `git merge --abort`, remove the cause the stop names, merge again. Driver not configured -> the config command the start hook runs, printed. A true conflict -> `set` on one side to agree. A seal failing on a side -> reseal on that side. A clash -> the Lead's Q3. Nothing reads index stages; no merge is concluded by hand.
- Dropped: `merge --stages`, `--base-read` and Q6, `words.stages`, marker writing, node N4. A refusing driver exits non-zero, leaves its file as git gave it, prints the reasons and the door.
- While a merge is in progress in the tree (MERGE_HEAD present) every store write is refused, in the one function every write passes, reseal included (G2).
- The base is read by shape only, never by its seal: it is a reference, the sides carry the seals. Criss-cross is git's own (`measure/runs/20261208-merge-driver-probe/result.md`: two merge bases, the driver called for the inner and the outer merge, exit 0, every record kept). G1 leaves.
- The Architect's finding: "base must prefix each side" refuses the ordinary second landing. A lands M ours-first: (h0, ha, hm). Then M lands A with base (h0, hm) -- no prefix of A's list. Append-only lists are judged by ordered containment (every base entry on each side and in the result, in base order), in the merge function and in `base_problems` alike. Test row: A lands M, then M lands A, `check --base` green on both.
- One loss detector stays: `check --base` red when a merge commit in range lacks an id of a parent.
- G3 falls with its row: driver-state rows read "git stops, abort, cause removed, merge exits 0". G4-G8 apply where their text survives.
- Round: the draft is rewritten short by a designer under a new task id; one critic pass as a plan. Windows stays the first test row.

## L-159JGZ reopened, blocker S1: X5 reads the moment of the send itself

Decision D-47HOU. The Lead's road goes: S1-S6 written, both drafts applied, one critic over the applied diff for the S1-S6 surfaces; a blocker there returns here before the apply is kept.

- S1, worded here without the word "attempt" (RF26 uses it for the send it records, and two sends of one delivery launch share one launch attempt): X5's `at` for a `delivery` row is the `seq` of the latest pre-send row of its chain at or before it (RF26 writes one before each send); a re-check revise writes no pre-send row and so keeps its send's; a row with no pre-send row before it uses its own `seq`. K14 gains two cases: a revocation between two sends -> `at` of the second -> none -> an X5 debt; the same inside one launch.
- S2-S6 by the critic's wording.
- One check owed in the same round, no blocker: RF1i lets X5 read "the `seq` the hook journaled for a path write"; D-41 holds that a gate reads the record. The Lead reads the clause against D-41; if X5 reads the journal there, it is a work-list record with its own node.

## L-163JGZ ids N2, second reject on two one-line quality fixes: one last round, checked by commands

No decision record: no rule or design is decided. Judged as a task first (W-373): critic t-9748 finds findings 1-5 and the border fit; A (one door phrase three times in `refs.py`) and C (a dead call in `test_serve.py`) are one line each and add no logic (read as the Lead's message states the verdict).

- The Lead runs one last round with A, B, C only in a fresh builder and checks it itself; no further critic pass.
- The check is commands, not reading, so the tier clause of D-36 has nothing to judge: the door phrase counted once in `refs.py` by Grep (control: the constant's name found at its uses); the dead call gone; N2's DoD target green; `git diff --stat` shows only the lines of A, B, C.
- A finding after this round goes to the work list. D stays L-162JGZ.

## L-160JGZ Q8 (landing r4): append-only lists by unordered containment

Decision D-48HOU: clause 5 of D-46HOU is corrected. Two writers each put their own entries first, so no order of an append-only list survives landings in both directions; only the entries do.

- `history`, `repeats`, `reseals`: every base entry, compared whole, is on each side and in the result at least as many times as in the base. The result is ours, then theirs' entries ours lacks, in theirs' order.
- The same rule in `base_problems`, so `check --base` reads a landed branch green.
- Test row: three landings (A lands M, M lands A, A lands M), `check --base` green after each. The walk was redone by hand here, not run; that row is its measurement.
- Q9 (b) and Q10 (a) are the Lead's; no objection.

## L-164JGZ an X5 debt on a write already made: her word passes it, once, and it stays named

Decision D-49HOU. Provision 4 already names the door: nothing passes until the necessary is finished or the person authorizes passage. Work cannot finish this debt.

- She is asked once, in plain words, through the existing question and pass road: what was written, where, and that no permission of hers for that destination was live at that moment. Her accepting answer is a pass over X5 for that `delivery` row, her words kept; the stage exits.
- The pass is never a permission and never back-dated; the report keeps naming the write as made without permission, accepted afterwards.
- The factory retracts nothing by itself: a retraction is another outward write with its own permission.
- Person away or comparison mode: nothing asked; the debt stays open and named; no relaunch is offered for it.

## L-165JGZ landing N2, second reject: one last round with A-D, a re-review of the diff and two probes

No decision record: no rule or design is decided. Judged as a task first (W-373), the verdict of critic t-9763JGZ read whole: findings 1, 3, 4, 5, 10 are fixed, the code of finding 4 is fit, and A-D are a test row replaced, two test rows tightened and one return shape (C) with outputs and exit codes unchanged. The card is right; the work is close.

- The Lead's proposal goes: one last round with A-D exactly as the critic writes them, then a critic re-review (`re-review: tier`).
- The re-review is bounded: the diff of the round, probe M3 (`writable` reading the store unsealed) killed by the new door row, and the probe of B (`spare[k] -= 1` dropped) killed by the changed row. Nothing else is re-read.
- A finding outside A-D after this round goes to the work list, not to another round.

## L-166JGZ refusal doors (L-162JGZ), second reject: one last round, the one cause function lives in words.py

No decision record. Judged as a task first (W-373), the verdict of critic t-9766JGZ read: the task is right; F1 and F2 are the builder's form (an inline door against B19, a second copy of `ratchets.resolve`), F3-F5 are rows.

- The Lead's proposal goes: one last round with F1-F5 and F10, then a bounded critic re-review (`re-review: tier`) of the round's diff.
- F2's open choice is closed here: the one cause function lives in `words.py` (it owns `resolve_id`); `ratchets.resolve` and the hook both call it and add their own door.
- F6: the merge commit names the widening against B8's text; no amends of B8 is owed for a refusal that only got a clearer cause.
- A finding outside these after the round goes to the work list.

## The critic's probe and the missing runner (L-116): the role text decides

The Lead's reading stands: `.claude/agents/critic.md` allows a probe only through the runner with `--root`, never by hand, and with no runner the verdict carries `probe: none -- no runner with --root`. A dispatch note cannot widen a role. Two consequences:

- Until L-116 is built no critic kills a mutant; killing power is judged by trace alone (t-9766JGZ's F3 and F4 are such traces). My answer on L-165JGZ named two probes for the re-review: read it as those two traces.
- L-116 therefore stands before the factory's code cards, Go included: the hand probe is the forge's only check of test strength (told to the owner on 08.12 as existing; it exists as a rule, not as a tool). Its priority is the owner's to set.

## L-167JGZ refusal doors, third reject on two test-row findings: a micro-round, checked by commands

No decision record. The verdict of critic t-9769JGZ read at its R1 and R2: both are consequences of F2 as ruled (one cause text), not new faults of the task.

- R1 (a): the two reader rows in `test_budgets.py` and `test_rule_cuts.py` take the single cause text; both files join the owns. Not (b): two texts for one cause is the fault F2 removed.
- R2: the `test_words.py` exist-path row asserts the whole expected string, the superseded door included.
- The Lead checks it itself, no critic round: the three test files' narrow targets green, and `git diff --stat` shows only test files.
- Cause of the third reject, for the Lead's dispatches: a card that changes a printed text names in its DoD the tests of that text's readers (`dispatch.py context` lists them), not only its own file's.

## L-177JGZ HP-1 (unknown-harness profile) after four rounds: the card stands, the draft is split by owner

Decision D-50HOU. Judged as a task first (W-373), the verdict of critic t-9817JGZ read whole: N1-N7 are fixed and the design is fit; T1 is three works under one 40,000-byte cap (39,985 used), so its fix has no room.

- HP-1a, card C4-13 proper: profile, probe, registration print and write, the launch rule, the floors (HP-P1..P15, P17, P18). The present draft, cut; T2 (the `cause` field named in the journal's field list, by its producer `run_stage.py`) and T3 go into the freed room.
- Seam of HP-1a: `register --write` reads only a person-sourced knowledge row `hook_registration.<place>`. Until HP-1b is applied no such row can exist: `register --write` refuses, `register --print` serves. The safe side; HP-1a's apply and INS-1 do not wait for HP-1b.
- HP-1b, the answer chain: HP-P19, HP-P20, HP-P21, HP-P23, with T4 and T5. Owns one clause each in `ask.py` and `knowledge.py`, rows in `test_ask.py` and `test_knowledge.py` (as OB-1 owns the same A10 (3)); applied after OB-P9b. A short draft of its own, one critic pass as a plan.
- HP-1c, the measuring side: HP-P16 and HP-P22 are a forge node on `measure/tools/arm.py` with its test row; executor the Lead's builder; after HP-1a (it reads `cause`).
- Rounds: the cut of HP-1a is the Lead's own edit, re-reviewed once and only for the cut, T2 and T3. A blocker there returns here.

## L-179JGZ HP-1b (answer chain) after two rejects: the design stands, one last bounded re-review of r2

No decision record. Judged as a task first (W-373), the verdict of critic t-9820JGZ read whole: every row of the answer chain itself is fit; the one blocker R1 was a seam fault of my split (D-50HOU named "until HP-1b is applied" as a state, and no session can observe a node id). Fix (b) of the critic, taken by the Lead in HP-1a r7, is the right one: the step keys on what `ask.py` does, so nothing has to be struck later and HP-1b needs no clause in `START.md`.

- Not a rework: R2-R8 are wording and row fixes, each with the critic's own proposed text.
- The last re-review reads only the diff 39d1a469aae7..03acbc7 of the two drafts, R1-R8 by their lines, plus the two checks below. A blocker there returns here; a `fit_with_fixes` is checked by the Lead.
- Check A (step 4's condition has two causes once HP-1b lands): `ask.py` also refuses the question in `mode: comparison|night` (K4). The behaviour is right in both (print lines, no question, key absent, floors), but HP-1a step 4's parenthesis "(HP-1b not yet applied)" names one cause only. The Lead drops the parenthesis or names both; a micro-edit, no round.
- Check B (the condition's premise): before HP-1b the refusal of `ask --scope project --form critical` rests on C4-3's "form `collect` only", and C4-3's test line holds K8 as a positive row only. If no row asserts that refusal with a non-zero exit, the Lead adds one to C4-3's K8 by a passage in HP-1a (it lands with HP-1a, which relies on it; HP-1b's K1 then flips that row). HP-1a stands at 39,370 bytes (`wc -c`), so the passage is one line.

## L-187JGZ TC-1 (cases and autotests at stage 4) after two rejects: the flow stands, the return bound counts author launches

Decision D-51HOU. Judged as a task first (W-373), the verdict of critic t-9836JGZ read whole: the owner's flow (W-415JGZ, W-417JGZ) is carried; the one blocker N1 is the counter of R9.

- The bound `case_returns_max` counts author launches that named the case's chain (the launch journal TA10 already reads), not `returns: case` rows. One launch takes every open return of each case it names; a launch that answers nothing still counts.
- Not the critic's "one row per case per launch": code would count a writing form of the executor, and a second row would lose a return silently. A32 L6 states no row count.
- N7 is (b): the G4.C fix round is concurrent; only tests automated from a case under revision wait. Written as TA10's wait-and-finish move, bounded by `fix_rounds_max`, outside `case_returns_max`.
- Test rows: three defects in one launch -> one author launch; an author launch answering nothing -> counted; a return written during an author launch -> the next launch; a fix round with a case finding and a finding on a sound case's test -> both launched.
- N2-N6 as prescribed. Size: the two Revision blocks leave TC-1a (provenance is git and the seams file); else the return loop moves by R17's rule.
- Rounds: one fix round by the Lead, one re-review of the fix diff only; a blocker returns here.

## L-188JGZ tests-row gaps draft (L-181JGZ, L-182JGZ) after two rejects: the design stands, the Lead's two fixes taken, one last round

No decision record. Judged as a task first (W-373), the verdict of critic t-9845JGZ read whole: the five blockers of r0 are fixed; N1 and N2 were opened by those fixes and each has one right fix, the one the critic and the Lead both name.

- N1: D1's sha half is narrowed by data, not by occurrence: each due document whose `when` stage has a critic (C3-2 `critic` not `none`); `understanding` presence only. C3-3 `doc_seen` is edited in the same passage set, so D1 keeps one text.
- N1, the move after the debt: an owed report written in a fix round after the rounds are spent is the same class as a document changed after the critic's last round. The K12 row names that existing road (C4-1, the last round reached); no new road, and never a pass on presence.
- N2: `group_checks(story, group)` gets its home in C3-1 (Library passage: live expectation, none -> the one group, a key and a `test_record.py` row); `context.py --group` is named as its caller in C3-2's stream. One join, no second one left "through a seam".
- N3-N6 as the critic prescribes; N5's order line (TR15 before PATHRES-1 PR-P31) goes into the Head.
- Rounds: one fix round, then one re-review of the fix diff only (N1-N6 and the K12 rows). A blocker there returns here.

## L-189JGZ PATHRES-1 (card C4-15, the one path resolver) after two rejects: the design stands, the three logic fixes taken with two additions, one last round

No decision record. Judged as a task first (W-373), the verdict of critic t-9846JGZ read whole: F1-F10 are fixed, no blocker; N3-N5 add logic and are ruled here.

- N3: `work_root` joins the granted roots (PR-P11) with its K10 row, as the Lead proposes. A2 already ranks it as a root; leaving it out refuses every store of a moved `work_root`.
- N4: an outside `observe` path is journaled as its resolved absolute path, marked `outside`, with a test_hooks row, as the Lead proposes. Dropping it would be an X5 fail-open.
- N5: `Command` refuses, it does not escape: the factory does not know which shell the harness runs a hook command in, so no escaping is right for all. Two additions. (a) The refused set is one closed list named once: the double quote, the dollar sign, the backtick and the percent sign (a `cmd` shell expands `%NAME%` inside double quotes; which shell runs it: `estimate, not verified`, C4-13's probe). The `command_root` token itself is outside the check. (b) The refusal names the character and a door: `register --print`, the lines placed by hand. K8 rows for each.
- N8 is not a question to the owner and the draft does not wait for one. Every option of F-PR1 keeps one fixed name in the project ((b) a fixed file, (c) loses a moved `work_root`), so there is no choice of hers to make; the marker is the factory's own anchor, and `work_root` moves everything else. It is told to her in this section's line below; she may cancel. No node PATHRES-1b.
- N1, N2, N6, N7, N9 as the critic prescribes.
- Rounds: one fix round, then one re-review of the fix diff only. A blocker there returns here.

## L-190JGZ tests-row gaps draft back after r2 (blocker N7): the fourth and last round, checked by the Lead

No decision record. The verdict of critic t-9847JGZ read: N1-N6 are fixed and the K12 road holds; N7 is the unlabelled group left outside the join that L-188JGZ homed in C3-1 -- a gap of that fix, not of the task.

- N7: as the critic and the Lead say -- at a grouped stage `context.py` calls `group_checks(story, g)` with `--group`, and `group_checks(story, None)` with none; other stages print no list. K12 row: no `--group` lists CHK-7, not CHK-5.
- N8 goes with N7, not after it: the group set has the same home. C3-1 states the stage's groups (each live label, plus `None` when its list is not empty) beside `group_checks`, and `run_stage.py` reads it there. Without it a check under no expectation can be owed by no group.
- N9-N11 as the critic prescribes; N11 by pointing to D1's text, with no restatement.
- Size: the draft stands at 39,643 bytes (`wc -c`). The revision tables and moved provenance in s9 leave it before the fixes go in; nothing of an applied passage is cut to fit.
- Rounds: this is round four of four. No critic round after it: each fix carries the critic's own text and the class was walked (callers of `group_checks` at each argument value). The Lead checks by commands: each Old once in its base, `refs.py check` green, the size under the cap, the rows K12 and K16 present in the card test lines (N10). A fault found then is not a fifth round: it returns here as a split.
- For the Lead's next drafts: this one grew from 36,134 to 39,643 bytes over three rounds, and each round's fixes opened the next round's blocker. A fix that adds a function or a flag names its home card, its callers at every argument value and its test line in the same round.

## L-191JGZ tests-row gaps draft over its cap after round four (42,006 bytes): split in two, as the designer proposes

No decision record. Round four drafted N7-N11 in place and the draft no longer fits its cap; the return as a split is what L-190JGZ named, not a fifth round.

- Draft 1, the group join: TR22, TR27, TR28, TR29, TR31, TR32, with C3-1 K16, C3-2 K12 and the K12 clause of TR7. Applied first (TR10 and TR12 cite `record.group_checks`). It is one meaning with one home: the join of a check to its group and the set of groups.
- Draft 2, the rest: the D1 and `delivery` leave passages with N9-N11, citing draft 1 by its key.
- The small choice is right and corrects my wording in L-190JGZ: with no label in the story `stage_groups` returns `[None]` even when that list is empty (frame 2a: none -> the one group), so a `tests` stage always has a group to launch; `None` is added beside labels only when its list is not empty.
- Review. Draft 1 holds logic no critic has read (`stage_groups`, TR32 at C4-1 `waiting`, the `None` call): one critic pass as a plan, on that draft only. Draft 2 is the remainder moved verbatim with the critic's own texts for N9-N11: the Lead checks by commands (each Old once in its base, `refs.py check` green, each file under the cap, no passage in both files and none missing, by a script over the passage ids).
- A blocker in draft 1's pass is fixed once by the Lead and checked by the Lead; it does not hold draft 2's check, only its apply.

## L-194JGZ slimming pass over C4-1, C4-3, C3-1, C4-5 (W-418JGZ): eight cuts, a draft of 33 passages

Decision D-52HOU; draft forge/specs/20261209-slimming-pass-draft.md. The four cards were read whole. Most of their weight is a gate, security or an owner's word and stays (named in the draft's section 3); eight mechanisms go: the after-G6.P repair of a changed case, the report rewrite after a write made without permission (my D-49HOU clause, amended), the build hunt at a resume, the wording check of messages, the non-UTF-8 machinery and the row cap of the record, the relaunch for an unasked unknown, and `bind`. C4-5 is not cut: it is the write fence and the secret gate.

- Estimates (`estimate, not verified`), nonblank Go production lines after the pass: C4-1 1,600; C4-3 1,100; C3-1 900; C4-5 800. The base of L-193JGZ's signal.
- The Lead: one critic pass on the draft as a plan, then the apply with the seams of its section 5.
- The pass covered 36% of the code-card text; the draft's section 7 names what a second pass would read.

## L-195HOU -- slimming draft, the critic's blocker F1-F4 (09.12.2026, D-53HOU)

Verdict read whole: forge/specs/reviews/20261209-slimming-pass-review.md (critic t-9863JGZ). Judged as a task first: the critic reversed no cut; the four blockers are a recon miss of mine (holders and one gate reader), not a wrong design. All eight cuts stand.

- F1: the `project differs:` and `free agent:` lines are in the draft's head.
- F2: section 5 names every holder with its text after the cut. C3-6 takes C3-1's form and keeps no `.bin` of its own (one form, not two); frame 2e and C4-5 keep the secret rule whole, re-aimed at a file that is not UTF-8.
- F3: cut 4 stands; the RULES clause is reworded (the asker reads its text before sending; code checks no wording). My D-52HOU item 4 said "judged by the critic": wrong, no critic reads `ask.py` messages; corrected.
- F4: the output kept on a busy record moves to `<story>/unrecorded/`, which is no run for X3; the G4.2 debt stays until a new run.
- F5-F9 fixed in the draft; F10: apply after the X5 draft's passage on the same line.

Next: one re-review of revision r1 by the critic (the fix diff and section 5), then the Lead applies. A blocker there returns to the Architect.

## L-195HOU r2 and L-197JGZ (09.12.2026)

L-195HOU, re-review t-9868JGZ (forge/specs/reviews/20261209-slimming-pass-rereview.md), read whole. F1-F10 fixed; N1 blocks, N2-N7 are text fixes.

- N1: the person's words are never refused (BOOT provision 7). The door "save the bytes as a file" is for a performer, who writes its own batch; her words are written by code, so `ask.py` takes that door itself: words that are not UTF-8 go whole to a file under the story folder, the row holds the path and sha256, the print names it. One small branch in `ask.py`, no reader in `record.py`. The three holders (C4-3 edges and battery, A28, A27) are in section 5 with their text. This refines D-53HOU's cut 5 (one form for batches and values a performer writes); it reverses nothing, so no new decision record.
- N2-N7: taken as the critic wrote them, in section 5.
- Rounds: the draft had a review and a re-review. No third critic pass: N1 is a ruling, N2-N7 are prescribed text. The Lead checks section 5 by commands (each quoted Old counted once in its carrier) and applies; a quote that does not count once comes back to me as a line, not as a round.

L-197JGZ, re-review t-9869JGZ (forge/specs/reviews/20261209-rewalk2-fixes-rereview.md), read whole. I agree with the critic: D-51HOU (4) keeps the fix round outside `case_returns_max`, and RW2-13 already reads the cause `cases returned`. The critic's text for RW2-6, RW2-12 and RW2-7 is taken as written, with its optional test cell (a fix-round author launch cut -> not counted). D-51HOU is unchanged. The Lead applies it and checks by commands; no third round.

## L-198JGZ -- gate readers draft r1, second reject (09.12.2026)

Re-review t-9870JGZ (forge/specs/reviews/20261209-gate-journal-readers-rereview.md) read whole. The critic's direction is right; the design of the draft stands.

- Finding 1 (F6): the three passages as the critic wrote them (frame 2a, C3-1 `note_write`, the C4-5 test row name world's observe log), added to S16 and section 3.
- Finding 2 (F3): the critic's first form, not the alternative: `launched` takes `ANY` and `count=True`; GJR-37 and K17 as written. Counting worker rows only would change what attempt n means and is not taken. One reader of `launches` stays.
- Finding 3: no carrier is named for `factory_tool_calls`; C4-6 prints `unmeasured` for it (frame 2f already says so). A counter is not worth a second per-call stream.
- Rounds: the Lead applies and checks by commands (each Old once); no third critic round. No decision record: nothing of an earlier decision changes.

## L-199HOU -- slimming pass 2: the conductor leaves (W-419HOU, D-54HOU; 09.12.2026)

Her words: W-419HOU. Rulings: forge/specs/20261209-slimming-pass-2-rulings.md. Recon: ten read-only scouts (nine card groups, one map of the conductor's holders). Dispatched by the Architect directly, with no dispatch line in the journal (the hook named it): a deviation, named in the retro.

Ruled: the conductor's two jobs go to who holds the work (her free words to the asking stage's performer, a dead end to one `dead_end` question); W-380 is replaced by the later word; five cuts beside it (A28 ways-out check, A30 spend warnings, A1 drift signs, A22 shared probe runs, A25 replay by reference). Kept against the scouts, with reasons: section 4 of the rulings. Open at the Architect: A29's stand reset and C4-14's crash road, each to be read whole.

Smaller candidates named by the scouts, not ruled, dropped from this pass (reason in the rulings, section 5): C3-2 `start_load_bytes`; C3-3 `--doc-presence`, the nine red causes' `who_acts`; C3-4 `touched`, `--copies`, the fold over 50 files; C3-5 the per-group manual-pass files, default form skeletons, the `sha256` and `form` fields of a document's `delivery` row; C3-6 the rank of disagreeing entries, `applies` and `--supersedes` checks, `link: unresolved`; C4-4 `evidence.py attach`, `test_timeout_s`; C4-9 `mark.json` and `--since`, transcripts by signals, archive parts, `floor_unproven` rows, `project_id`; C4-10 the JSON bridge and the test stand-in; C4-12 the told-once line, `class` and `origin` columns; C4-14 receipt tree fingerprints, `.gitignore`, the stdout contract; C4-15 the path-call scan, quoting list, `Expand`, `Within`, Windows spelling; A2 `test_form` facts; A5 the changes-since list; A6 the second templates road and `template_missing`; A7 the real-or-mock facts; A13 round marks; A17 `lower_layer` count; A19 `--preflight-words`; A21 / A34 `--write-how-checked`; A24 the closed-look line, the question count; A25 `undecoded_at`, `unclear`, replay `wall_s`; A26 / A28 the `handed` road, the `data` column, the `seen` contradiction refusal; A27 `not built` lines; A33 the reason needs; A34 `to_report`, `observed_red`; A35 `dearest_stage`, the default bug export line; A36 the second explore launch at reds; A37 `saved_copy` compare.

## Told to the owner
- L-194JGZ (D-52HOU): the slimming pass she ordered is drafted -- eight mechanisms cut from the four heaviest code cards, the rest kept as gates, security or her own words; my estimate for the four cards is about 4,400 lines of code after the cut (not verified until the first code is written).
- L-189JGZ: the factory's one path resolver -- the design stands. One thing for her to know, not a question: the factory always keeps one folder `.light-factory/` in the project root holding its knowledge file; this folder cannot be moved, everything else moves with the work-folder setting. She may cancel it.
- L-188JGZ: the gaps of the stage-4 document check (the manual-pass report) -- the design stands; two holes opened by earlier fixes are closed: a report no critic read never passes on mere presence, and the check-to-group link has one home.
- L-187JGZ (D-51HOU): test cases and autotests at stage 4 (her flow of 08.12) -- the flow stands; a hole closed: a case with several defects found at once would never have gone back to its author; now the limit counts the author's rework launches, not defect lines. Fixes after the critic also run in parallel, as she said.
- L-179JGZ: the consent part of the unknown-harness hooks (HP-1b) had two rejects; the design stands; the seam fault was mine (the split named a state no session can see); one last short review.
- L-177JGZ (D-50HOU): the design of hooks for an unknown harness (her item 8 of 08.12) stands; its draft held three works in one file and is split in three; until the consent part lands the factory only prints the registration and never writes it.
- Correction of what I told her on 08.12 about mutation tests: the critic's mutant probe is a rule in the critic's page, but the tool it must run through is not built (L-116), so today critics judge test strength by reading only. L-116 should be built before factory code; its priority is hers.
- D-48HOU: my rule for merging a record's history was wrong for a third landing and is corrected (entries are kept, their order is not judged). D-49HOU: a write that went outward without her live permission is shown to her once; her acceptance lets the story finish, and the report still names it.
- L-159JGZ again (D-47HOU): one more hole closed -- a re-send after her revocation is judged by the moment of that re-send; the Lead applies and one critic reads the applied text.
- L-160JGZ (D-46HOU): the landing design is cut again, on my own earlier offer: a stopped merge has one way out -- abort, remove the cause, merge again; the by-hand repair road and its guards are dropped.
- L-159JGZ (D-45HOU): the re-walk fixes drafts stand; one last round by the Lead with the critic's six fixes, then one review.
- L-154 (D-44): the Go follow-ups design stands; the Lead finishes it with the named text fixes, no further review round of the plan.
- L-89 (D-43): record numbers with a session tag go ahead as decided (W-390); the landing of a neighbour session's records is redone simpler -- git merges, the store tool only merges its own file; the hook against hand merges is dropped.
- L-156 (D-42): the pre-start gaps draft part 1 stands; one last round by the Lead with the fixes named; a test run recorded from the project's CI may carry the build its source states.
- L-152 (D-41): the list of what a skipped stop left unconfirmed is read from the story record, where the skip is written; its clause leaves the L-14 draft as a short draft of its own. L-153: the five-projects fix draft stands; three fixes named, one last round.
- Factory language (D-40): Go, one executable, shipped in the repository, unsigned; the forge stays in Python; the factory code line ceiling is removed (W-389). The follow-up is one record for the Lead, L-154.
- L-151 (second Architect session, 08.12): the draft of L-14 is split; the page of question rules (C2-2) applies now; the code half gets one last round with fixes named in D-39; existing answer options get no executor field and no node.
- L-149: the report stop G6.P is never waived (D-38); the spec walk phase 1 rewrites S1 once and applies. L-148 waits for an Architect session on her computer.
- forge/COORDINATOR.md stands at its ceiling: 59392 of 59392 bytes (`python -B forge/tools/size_ratchet.py`). The next rule line there needs a cut by her word or a `ratchet-raise:`.
- All six roles are due for the exam (`python -B measure/tools/seeded.py due`: 14 to 27 edits since 1d371b2). Exam work waits for her (L-122, L-124, L-125, L-72).
- L-195HOU (09.12): the critic blocked the slimming draft on four points; all eight cuts stand, the draft is revised (D-53HOU). One rule of factory/RULES.md is reworded: the wording of a question is checked by the one who asks, not by code.
- L-195HOU r2 (09.12): her words in a foreign encoding are never refused; the question tool keeps them as a file. L-197JGZ: the critic's fix is taken as written.
- L-199HOU (09.12): the conductor leaves by her word W-419HOU; her earlier word W-380 ("the conductor first" at the story time cap) is replaced: the running launch finishes, then she is asked. Five more cuts; two large mechanisms (stand reset, install crash road) are still to be read.
