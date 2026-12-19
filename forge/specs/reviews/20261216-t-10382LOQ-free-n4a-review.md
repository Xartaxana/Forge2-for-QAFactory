# Review t-10382LOQ -- N4a launcher, feed, carry (8b03e1fa..e4bdbd49)

Critic t-10382LOQ, 16.12.2026. Spec: part B "N4a", "Common to every code card"; part C "**N4a.**" delta; part A; factory/RULES.md; forge/TESTING.md. Tree: clone t-10382LOQ-1 at e4bdbd49.

verdict: blocker -- 10 blocking findings (failure_class: capability)

## Verdict lines

- free.go (start, spawn, parse): fit_with_fixes -- `start` is 74 lines (F7); otherwise fits the spec: request bounds, mode, road rows, claim before spawn, one spawn.
- state.go (appendRow, claim, Stale, readRows): fit_with_fixes -- the claim check works (probe 1 killed); `lookup` builds the record path a second time (F9).
- run.go (runStages, gate, call, deadEnd): blocker -- gate_return on a profile with no resume_argv (F1), FACTORY_ATTEMPT form (F2), knowledge left out of the one return (F4), the beat goroutine stops on any error (F5), the tool word taken from an error string (F8).
- feed.go (feed, writeSaid): blocker -- the said header's wording is copied into a regex (F6).
- record/mode.go: fit -- flag, then FACTORY_MODE, then live; words come from the schema; a fifth word is refused naming the three.
- rows/launches.go: blocker -- launches.yaml now has a second parser (F3).
- assignments.yaml, amend-rows.txt, mechanisms.json, main.go: fit -- additive and localized; the owns of round 2 (journal line 217) cover them.
- tests (Q5): blocker -- spec rows missing on the runner's claim road (F10); killing power on the three probed places is good (2 killed, 1 invalid).
- one road: fit -- led/solo comes from the profile's `subagents`, the mode from the schema, launch caps and tools from launches.yaml, the stage ids from the table (grep of code found 0 stage, harness or model literals; positive control: the same grep finds 6 in run_test.go).
- VARIETY: blocker -- a host profile with no `resume_argv` (a value the feed handles) turns every gate problem into a dead end (F1).
- factory node (project differs / free agent): fit_with_fixes -- both commits answer both questions, but S8F is not carried whole and the card's S8P clauses are not named (N3).
- DUPLICATION AND CONSISTENCY: blocker -- F3, F6, F9; non-blocking N2, N4.
- CODE QUALITY: blocker -- F7 (free.go:89-162, 74 lines), F8, F5.
- class completeness: walked (a) the cwd-relative record path: every caller of Gates/readPlan/readObject/readRecord (run.go:130, 225, 229 pass rec.Dir; spawn's log is filepath.Join(rec.Dir); the briefs read through the Store) -- none left; the contract stays open (N5). (b) Resume: feed checks canResume, gate does not (F1). (c) The launch counter: FACTORY_ATTEMPT and stage_start.attempt share r.n (F2). (d) Rendered text parsed back in code: feed.go:82 (F6), run.go:343 (F8). (e) Readers of package tables: launches (F3), mode words (N2).

## Findings

F1 (blocking; run.go:253). gate sends gate_return whenever `r.lastSession != ""` and never checks `r.canResume`. Scenario: a profile whose result maps `session` but has no `resume_argv`, and an executor that leaves a missing evidence path. `call(..., session)` writes stage_start (r.n++), then `Launch.Call` -> `Command` returns "no resume: the profile has no resume_argv" (launch.go:301-302). That is neither ErrCap nor nil, so it becomes `dead{launch:true}`, a `dead` row, and a live `dead_end` whose why is part_why_launch ("it failed twice and the host could not start it the second time: no resume ..."). The spec says T2 should leave a debt row and the run should go on. The feed handles the same profile (feed.go:37). Fix: `session != "" && r.canResume`. Without resume there is no return: leftovers go straight to their kind. Add a stub row with a profile that has no resume_argv.

F2 (blocking; run.go:339, 350). FACTORY_ATTEMPT is `<stage>/<group>/<r.n+1>`, where r.n counts every stage_start of the request. The frame form (light-factory spec: "n = 1 + the earlier launches rows of the same story, stage and group"; part C cites "the frame spec's form, frame 2f") counts per stage and group. Witness from probe 3's rows: attempts 1..5 across five stages. The second checker gets `free_check/2/4`, and run_test.go:95 pins that value; the frame form is `free_check/2/1`. stage_start.attempt carries the same global number, and N4b's takeover and relaunch read stage_start. Fix: count stage_start rows with the same stage and group, and correct the test pin.

F3 (blocking; rows/launches.go:14-23 vs rows/walk_data.go:121-142). ReadLaunches is a new parser of launches.yaml. walkLaunches still decodes the same bytes inline through `local.PackageData` into its own struct and does its own schema check. The doc comment says "the build-time walk and the free runner read the same strict parse", which is false while the walk does not call it. RULES (One action, one way): "a second parser of the same bytes is a defect even when it agrees today". Sibling question: yes, it must become one reader in this card. Make it `launchesOf(r *os.Root)` (= `table[launch](r, "launches")`), have walkLaunches and ReadLaunches call it, and widen owns to walk_data.go (additive, about 10 lines).

F4 (blocking; run.go:226-227). problems returns `know = nil` whenever T1's form has problems, so checkKnowledge joins only a clean form. Scenario: plan.json fails one form rule and names [KN-999]. The one return lists only the form problem. The second check finds the form clean, and KN-999 is dropped without the planner ever seeing it. Part C asks that `checkKnowledge` be joined to T1's problems for the one return. Fix: on a readable plan (readPlan's problem empty), join both. Add a mixed-case row.

F5 (blocking; run.go:92). The beat goroutine returns on any appendRow error. Spec is silent; the choice goes the unsafe way. A transient error, for example `releaseLock`'s rename failing (store.go:255, joined into the result after the row was written), or ErrBusy, stops all later beats while the stages go on. After 3 x Heartbeat the request reads Stale, a person's `run` (N4b) takes over, and the stage still running under runner A is relaunched beside it. Fix: return only on `errors.Is(err, ErrClaimLost)`; on any other error keep ticking.

F6 (blocking; feed.go:82). writeSaid finds earlier blocks with the regex `### Checker n after page (\S+)\n\n`, a copy of `part_said_header`'s text (assignments.yaml, part_said_header row). Reword the row, for example to "### Checker %(id)s, after page %(pg)s", and page 2's write finds no block, so page 1's reply is lost from the file. The text is data, and code holds a second form of it. Fix: locate each block by the rendered `header(pg)` string for every page of the plan.

F7 (blocking; free.go:89-162). `start` is 74 lines, over the 60-line limit. Split it at the front prints (112-136) and at the launched road (144-161).

F8 (blocking; run.go:343). The tool word is cut out of `err.Error()` with TrimPrefix on ErrNotGranted's text, which couples the runner to fmt's wording in launch.go:260. Fix: a typed error carrying the tool in host_adapter (NP's file, additive), or `slices.IndexFunc(tools, not in g.Tools)` in the runner.

F9 (blocking; state.go:37-49 vs record.go:34-52). `lookup` rebuilds Open's record place (`s.Work + "/free/" + id`, where Open uses filepath.Join) and skips Open's `journal.ValidTicket` check. Scenario: `free run --task ../x --claim c` reads `<work>/x/stages.jsonl`. Fix: one `place(s, id)` helper that validates the id, used by Open and lookup.

F10 (blocking; Q5). Spec rows that are not written:
- (a) 13.3/M3 at runner level: a takeover after A's claim; A's gate row returns ErrClaimLost, A exits 0, no launch.
- (b) Ruling 5: a runner spawned with a claim that is no longer the last `running` row exits 0 with no row and no launch.

Traced: removing `errors.Is(err, ErrClaimLost) ||` at run.go:101, or the claim test at run.go:59, fails no test, so both mutants survive. A takeover already passes appendRow's check (probe 1 kills it). Lower rows, non-blocking:
- "rows reordered and renamed in a fixture table -> same runs"
- the stub step `run factory free status` -> "only factory free ask"
- a missing request file
- readRows on a broken line and on an oversized file (Common: every new read states missing, broken, empty, oversized)

The test lines (about 780) are under the code lines (about 880), so budget is not why these rows are missing.

## Non-blocking

N1 (run.go:334-335). When the grant is missing or `none`, the road `why` is Confirmed's reason ("no grant recorded") rather than part C's "the grant changed after this run started". The more precise reason is better. The Lead decides; if it is kept, part C's text should follow.
N2 (mode.go:23 vs record/storage.go:85). Two splits of `Header["mode"]`. Part C allowed "as storage.go does" but also says "one reader". Proposal: `modeWords` in mode.go, called by storage.go, in this round (same package; owner NM if not).
N3 (commit messages). S8F is paraphrased, not carried whole as Common asks. The S8P clauses the card names (the grant's tool config, `parallel_max`) are missing from `project differs:`. Fix in the squash message at NX.
N4 (free.go:75). A bounded read of a file outside the Store, the same shape as host_adapter launch.go:222 `readCapped` and collect.go:84. No exported helper exists to reuse. Converging them would be a new node (owner: Lead).
N5 (gates.go:25-31, 99-101, NG). The Gate contract takes a `record` that readRecord resolves against the cwd. Every caller now passes rec.Dir. Proposal: readRecord joins a relative record to `root`, or the doc says "absolute". Owner: this round if gates.go is widened for N6, else N4c, which joins `next` to the T1 step.
N6 (open question, run.go:283). Recommend part B/C's form: `knowledge_dropped` names the dropped id, or the literal "field" for a non-list. N4b prints "the dropped ids" and N4c hands them on, and a problem sentence would make both parse prose. The problem text can stay as a second field. Take the ids from one computation, for example `droppedKnowledge(p, live, indexEmpty)` in gates.go, which checkKnowledge then renders, so the runner does not repeat the gate's loop. Do it in this round, before N4b builds the reader.
N7 (Lead ruling, part_why_died "ended twice", part_why_launch "failed twice"). No change now: the series lands as one squashed commit and N4b adds the relaunch. Seam note for N4b: its "dying once -> relaunched, done" row makes both texts true. Until then N4a's die and launch tests pin a text that says "twice" after one death.

## Seam and class notes

- The Lead rulings are kept: `runStages` (free.go:186); a first death goes straight to deadEnd (run.go:174-175); predicate = exit rule id -> gate-rules -> Gates[predicate] (run.go:203-216).
- NG callers: all in run.go and all pass rec.Dir (walk above). `rows.ReadLaunches` has one caller (run.go:318).
- N4b keeps: appendRow/claim as the only writers, the stateKinds list, the entry error at run.go:62-63, choicesFor, and deadEnd's signature. N4c keeps: the gate()/problems() T1 step, which `next` must call.

## Spot-checks

- No stage id, harness or model in the code: grep `free_plan|free_execute|free_check|free_final|claude|opus|sonnet|codex|gpt` (case-insensitive) on run.go, free.go, state.go, feed.go, mode.go, launches.go: 0 hits. Positive control: the same grep on run_test.go finds free_check, 6.
- Stub `run`: stub_test.go:118 lets through only argv[0:3] = factory free ask; anything else is logged as refused; free.Run adds no refusal of its own. Fits 13.2.
- Empty and oversized request: free.go:76-82 refuses both; run_test.go:202-208.
- wall_s: the cap comes from lrow.Wall (run.go:326, 357); the sleep row with wall_s 1 gives `dead` and then `dead_end` (run_test.go:185-195).
- T1 in live, comparison, night: deadEnd at run.go:396-414; test run_test.go:151-174.
- Mode switch not probed (cap of 3 reached). Traced instead: mutating `!= "live"` to `== "night"` sends comparison to dead_end, and run_test.go:164 fails.
- CI and ratchets of e4bdbd49: not read (the dispatch names no CI run). The builder's report with its `similar:` and `friction:` lines was not attached, so it was not checked.

## Trail

- Read: part B N4a and Common, part C N4a/N4b/N4c deltas, RULES Universality and One action. Code: free.go, state.go, run.go, feed.go, mode.go, launches.go, record.go:20-112, gates.go:18-41 and 86-330, brief.go:248-330, walk_data.go:121-142, rows.go:187-203, free_stages.go, launch.go:150-200, 230-365, grant.go:60-90, store.go:231-269, project.go:50-135. Tests: run_test.go, state_test.go, stub_test.go, mode_test.go, launches_test.go, testdata/stub/*.json. Journal lines 214-221 (owns of both rounds).
- Control run: `GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/record/ ./cmd/factory/ ./tools/rows/` -> `ok factory/tools/free 7.417s; ok factory/tools/record 1.460s; ok factory/cmd/factory 0.856s; ok factory/tools/rows 0.787s`. `git status --porcelain` printed nothing before and after the probes.
- probe 1: state.go appendRow `i < 0 || str(rows[i]["claim"]) != claim` -> `i < 0`; TestClaimsAndRows -> `state_test.go:33: old claim's row: <nil>` ... `outcome: killed`.
- probe 2: run.go `case !granted || g.FileSHA256 != ...` -> `case !granted:` -> `declared and not used: last` -> `outcome: invalid`.
- probe 3: the same line -> `case !granted || last == nil:`; TestGrantChangeLeadsTheRequest -> `run_test.go:142: changed after the claim: [... stage_start attempt:1 ... attempt:4 group:2 stage:free_check ...]` -> `outcome: killed`.
