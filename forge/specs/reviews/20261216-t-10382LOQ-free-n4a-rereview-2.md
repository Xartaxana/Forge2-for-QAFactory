# Re-review 2 t-10382LOQ -- N4a round 4 (c2b4aee1..482592fe)

Critic t-10382LOQ, 16.12.2026. This round answers `20261216-t-10382LOQ-free-n4a-rereview.md` (F9 rest, F11, the two lower F10 rows, N8-N10). Spec: part C N4a delta (Road line), part B Common, factory/RULES.md. Tree: clone t-10382LOQ-5 at 482592fe. Scope: the fix diff only.

verdict: fit_with_fixes -- 0 blocking findings; 4 fixes, none blocks merge (R1, R2, N9, N10)

## Item lines

- F9 rest: fixed. Open runs its maxRecord check and then `place(s, req.ID)`. Open no longer holds `ValidTicket`, `"free/" +`, `filepath.Join(s.Work, "free"` or `paths.Rel`: the grep at 482592fe finds them only in state.go place, and at c2b4aee1 it also found record.go:36/43-45. place now has Open's "work folder ... not inside the project" text. TestLookupRefusesLikeOpen compares the lookup error and the Open error as exact strings for `x/y`, `../x` and a work root outside the project. Probe 3 killed.
- F11: fixed. The condition is `granted && g.FileSHA256 != stood || !granted && stood != ""`, and Go's precedence groups it as two `&&` pairs. By trace: stood set, same sha, Confirmed fails -> Confirmed's why. Stood set, other sha -> "changed". Stood set, grant gone -> "changed". No grant at the claim and none now -> why ("no grant recorded"). No grant at the claim, one now -> "changed". The new row "harness upgraded" (grant kept, receipt v1 -> v2) expects "harness version changed". Probe 1 restores the old "any !ok -> changed" and is killed by that row.
- F10 lower rows: the two Common read rows are written, and three are still not written (not blocking, as in the earlier verdict). The missing request file row is in TestStartRefusalsLedAndStubSteps; free.go readRequestFile names the path. The readRows broken line row is in TestLookupRefusesLikeOpen; state.go readRows refuses with "line %d is not a JSON object", and the row expects "line 2". Both rows reuse their test's world. No duplicate row: grep for `JSON object|cannot be read|none.txt` over free/*_test.go finds only these two. Still not written: fixture table reorder/rename, the stub step `run factory free status`, and the oversized rows file.
- N8: fixed. storage.go renders the refusal as `expected mode <modeWords joined by ", ">`, in the same form as ModeWord's own refusal (mode_test.go pins "live, comparison, night"). Readers of the old text: grep `expected mode` over the whole clone finds only storage.go:87, and `comparison or night` finds 0. No row tests this refusal before or after the change. That is not a finding: the words come from modeWords, which the mode_test rows cover.
- N9: outside owns, not fixed. walk_data.go:121 still wraps launchesOf's error a second time. **Does not block merge.** It only affects an error text. rows_test.go:54 checks Contains "launches.yaml (A1)", which still holds, and no code parses this message. Route: add factory/tools/rows/walk_data.go to the next N4a round's owns (a one-line `return err`). If the Lead merges without another round, the proposed node **N4a-tail** takes it (owner: the Lead of t-10382LOQ; executor: a builder), together with R1 and R2.
- N10: not fixed. The limit is not named: feed.go's header comment is unchanged since c2b4aee1, the commit message does not mention it, and the builder's report was not attached. Non-blocking. Fix: one sentence in the feed.go comment (feed.go:79-80) or in the report. Same route as N9.

## Verdict lines

- record.go: fit -- Open is 59 lines (awk). The `rel` -> `rec.Rel` swaps are mechanical.
- state.go: fit -- place is 15 lines. It no longer reads a `paths.Rel` error as "not inside" (the old `err != nil || !in`); the error is returned as an error, as AR-4 says (cmd/factory/project.go AR-4 comment: "an error from it refuses, never reads as outside"). The commit does not name AR-4; that is the N3 gap, which goes to the NX squash (non-goal).
- run.go: fit -- F11 as traced above.
- record/storage.go: fit -- N8.
- tests (Q5): fit_with_fixes -- R1 (run_test.go, the TestGrantChangeLeadsTheRequest table; not blocking). Probes 1 and 3 killed, probe 2 survived. Every new row comment names the source of its expected value (launch.go Confirmed; part B Common; re-review F9 rest). No new world or subprocess was added.
- one road: fit -- the diff adds no stage, harness, model or mode literal, and removes one mode list (N8). Grep `"live"|comparison|night|claude|codex` over the diff's added lines finds 0 code hits. Positive control: free.go:23 is found by the same pattern over the package.
- VARIETY: fit -- each Confirmed failure that is not a grant change now gets its own reason. A value the spec did not list (a new receipt state) still gets Confirmed's why, does not stop silently, and is not handed to a person.
- factory node (project differs / free agent): fit_with_fixes -- unchanged since the previous verdict. N3 goes to the NX squash (dispatch non-goal).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- R2 (free.go:23) and N9 (walk_data.go:121), neither blocks. The record-name builder is now a single function (F9 rest).
- CODE QUALITY: fit -- no new function over 60 lines or 3 nesting levels, no dead branch, no unread result.
- class completeness: walked (a) the record-name builders in free (grep above, 1 site); (b) the Confirmed callers that turn a failure into a road reason (grep `Confirmed(` non-test: run.go:361, which is F11; free.go:120, where `start` writes the fixed why "no confirmed launch" before any claim. That text is true, and the spec's free.go line asks only for `led` there, so it is not a finding); (c) mode word lists in code (grep `night` non-test: free.go:23 Usage, which is R2; run.go:430 is a comment about behaviour); (d) paths.Rel errors read as "outside": gates.go `shown` only displays, and `under` returns not-ok on an error, which is the refusing direction. Neither is a finding.

## Findings

R1 (tests, not blocking; the run_test.go TestGrantChangeLeadsTheRequest table). The diff adds a branch for the dispatch's "appeared" edge, "a grant present where none stood". No row covers it. Probe 2 removes it (`granted && stood != "" && g.FileSHA256 != stood`) and **survived**. A row is needed. Without the branch, a grant that appears after a claim made with no grant passes Confirmed, and the stage launches under a grant that the `running` row never recorded (part C 13.9: the claim records the grant). The branch is correct at 482592fe and refuses the safe way. Its reach is small: `start` needs Confirmed just before the claim, and the claim records any grant Grant reads, so this happens only in the window between claim and first call, or on N4b's `run`. That is why it does not block. Fix: add one table line, `{"grant appeared after the claim", "", `["read","write","exec"]`, "the grant changed after this run started"}`. Its `before` value "" removes the file before setup's claim, and `after` writes it after the claim. By trace (not run), this row kills probe 2: the mutant launches, so logFile exists.

R2 (DUPLICATION, not blocking; free.go:23). `Usage` says `[--mode live|comparison|night]`, which is a third copy of the mode words in code (the N2/N8 class). If the schema gains a `dry` row, ModeWord and storage.go would accept it, but the usage text would not list it. Fix: write `[--mode <mode>]`, because ModeWord's refusal already names the schema's words. free.go was not in this round's owns. Route: as for N9.

R3 (note, no change asked). The part C Road line lists `none` as a trigger for "changed". Under the grant-only rule in the dispatch edges, a `none` written after the claim changes the bytes and so is covered. A `none` that already stood at the claim gives "the person chose no launch" (state.go claim records a `none` file, because Grant reads it as ok). The road is the same (no launch, `led`), and the reason given is true. Whether part C's line should drop "`none`" is the Lead's decision.

Nit: the record.go:29 doc says place is "the builder `run` and `ask` share". `ask` is NQ's subcommand and is not in free.go's table at 482592fe, and the doc leaves out `start`, which is Open's own command. The doc reads as true once NQ lands. No change asked.

## Spot-checks

- No Cyrillic in the diff or the commit message: python count 0 (positive control: 8 on a Cyrillic word). No CR in the six changed files (`grep -c $'\r'`, 0 each).
- The probe 3 output shows place's outside-project text verbatim for `r1`, so the test reaches that branch.
- CI and ratchets of 482592fe were not read, because the dispatch names no run. The builder's report (`similar:`/`friction:`) was not attached, so it was not checked.

## Trail

- Read: the previous verdict in full; the diff c2b4aee1..482592fe in full and its commit message; run.go `call`; run_test.go TestGrantChangeLeadsTheRequest and TestStartRefusalsLedAndStubSteps; state.go place/lookup/readRows/claim; host_adapter launch.go Confirmed and grant.go Grant; free.go Usage, the subcommand table, readRequestFile and start's Confirmed site; record/mode.go modeWords; rows/launches.go and walk_data.go walkLaunches; gates.go shown/under; feed.go writeSaid comment; part C Road line; plan-nodes free.go and stub lines.
- `git status --porcelain` printed nothing before probe 1, after each probe, and at the end; HEAD 482592fe3bfa.
- Control: `GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/free/ ./tools/record/ ./cmd/factory/ ./tools/rows/` -> `ok factory/tools/free 8.870s; ok factory/tools/record 1.377s; ok factory/cmd/factory 0.817s; ok factory/tools/rows 0.728s`.
- probe 1 (forge/tools/mutate_once.py --root clone): run.go `case granted && g.FileSHA256 != stood || !granted && stood != "":` -> `case !ok && stood != "" || granted && ...`; TestGrantChangeLeadsTheRequest. The control passed; the mutant gave `run_test.go:155: harness upgraded: [... why:led by the session from planning: the grant changed after this run started]` -> `outcome: killed`.
- probe 2: `case granted && g.FileSHA256 != stood ||` -> `case granted && stood != "" && g.FileSHA256 != stood ||`; same test; the control and the mutant both passed -> `outcome: survived` (R1).
- probe 3: record.go `rec, err := place(s, req.ID)` -> `rec, err := place(s, req.ID); err = nil`; TestLookupRefusesLikeOpen. The control passed; the mutant gave `state_test.go:217: id "../x": lookup free: "../x" is not a request id: ...; Open free: writing /request.md: expected a relative work file` -> `outcome: killed`.
- Greps: name builders `ValidTicket(|filepath.Join(s.Work, "free"|"free/" + |paths.Rel(` (-i): state.go:43/46/47 plus gates.go:89/335 (Rel used for other purposes); at c2b4aee1, record.go:36/43/44/45 (positive control). `Confirmed(` non-test: launch.go:153, run.go:361, free.go:120. `night` non-test: free.go:23, run.go:430. `expected mode`: storage.go:87 only.
- One road: `git diff c2b4aee1 482592fe | grep '^+' | grep -v '^+++' | grep -i -c '"live"\|comparison\|night\|claude\|codex'` -> 0; the same pattern over free.go -> free.go:23 (positive control).
- Function lengths: `awk '/^func Open\(/,/^}/' record.go | wc -l` -> 59; place -> 15.
