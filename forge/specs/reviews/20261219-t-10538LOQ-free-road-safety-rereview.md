# Re-review: free road safety draft r2 (t-10544LOQ, critic; plan gate)

Reviewed: forge/specs/20261219-free-road-safety-draft.md at 689ddff0 (r2, t-10538LOQ) against review t-10532LOQ (findings 1-11, fixes 12-21). Judged under the Lead's calls F1 (a), F2 (b), F3 (c), F4 (a), F5 (a), F6 (a). "The diff" reads as "the draft". The forks' choice is not judged, only whether options and prices are true.

## Verdict lines
- finding 1 (E0 6-8): fit -- (6), (7) and (8) are present. The F6 routing has a new defect (B3).
- finding 2 (protected class): blocker -- the answer file and the journal are fixed, but the class is still incomplete and the DoD grep cannot find it (B1).
- finding 3 (hook opener): fit_with_fixes -- the own opener is named and N4 reaches the hook. The probe launch itself is still unbound (B2).
- finding 4 (secret join): blocker -- `Check` is reused and the join is owned. An invalid pattern now bricks every command, and the join has no test row (B4).
- finding 5 (OS, shell): fit_with_fixes -- the dialect rows, the local place first and the OS/shell lines are done (8 `project differs:` lines). The tokenizer's carrier is unsaid (fix 7).
- finding 6 (order, matcher): fit -- the order is E0 -> N2 -> N1, and the grammar and branch read are stated.
- finding 7 (seen attempted): fit -- N4 test (1) has a never-tries row.
- finding 8 (F3): fit -- (c) is written with W-408JGZ, and (a), (b), (c2) are kept with their prices.
- finding 9 (floor noise): blocker -- the folder prefix is done, but the reader is outside the owns and the skip list has no road for her word (B5).
- finding 10 (N5 owns): fit -- next.go, state.go (`endNotes`, state.go:433) and brief.go (`final`, brief.go:254) are owned.
- finding 11 (red-before): fit_with_fixes -- 8 `red-before:` lines. N1's openStore red has no row to be red in (B4).
- fix 12: fit_with_fixes -- N1 lacks project_test.go and knowledge_test.go (B4); N5 lacks rows/free_stages.go (B5).
- fix 13: fit. fix 14: fit. fix 16: fit. fix 17: fit. fix 18: fit.
- fix 15: fit -- `grep -rni "not instructions" factory` gives 0. The control `instructions` has 10 lines in 8 tracked files, plus a binary that is not tracked.
- fix 19: fit_with_fixes -- the direction is unsaid when `paths.Find(event cwd)` fails (fix 11).
- fix 20: fit -- AR-4 is named, and `person_only` holds by any path.
- fix 21: fit_with_fixes -- some readers are missing (fix 8, fix 9, B5).
- seam 1: fit. seam 2: fit_with_fixes -- the door exists, but the test the trail claims is not in N1's rows (fix 10).
- E0: blocker -- it does not measure the probe launch's footing (B2) or session-id stability (B3).
- N2: fit_with_fixes -- fixes 9 and 13.
- N1: blocker -- B1, B4. decomposable: split into N1a (the secret join: project.go, knowledge.go, their tests) and N1b (the hook).
- N3: fit_with_fixes -- fixes 8 and 9.
- N4: blocker -- B2, B3.
- N5: blocker -- B5.
- N6: fit.
- forks: blocker -- F6's triggers do not fit its options (B3), and F1's price is untrue for state files (B6).
- tests (Q5): blocker -- the join has no row (B4) and the F6 (a) branch has no row (B3). The other nodes name strongest-first rows and a red-before.
- one road (Q12): fit_with_fixes -- the dialect tokenizer would put a shell name in code unless its quoting is data (fix 7).
- factory node (project differs / free agent): blocker -- N5 fixes a skip list with no road for her word (B5). The other answers are present and true.
- VARIETY: fit -- an unknown tool is refused. An exec tool with no dialect is named through `host_unproven` and is UNPROVEN at the probe.
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- a second free-stages reader is the risk if N5 does not own `FreeStages` (B5). Tokenizer: none in factory Go (the same grep shape found `readGrant`, grant.go:55). Path resolver: `paths.Rel`/`Canon`/`Same` are reused. Refusal texts are new door strings.
- CODE QUALITY: none found: plan gate, no code.
- architecture: fit_with_fixes -- AR-1, AR-4 and AR-9 are named. The `refuse-*` refusal that N4 reads has no producer row (B2).
- readers: fit_with_fixes -- knowledge_test.go:257 (fix 8), rows/assignments.go (fix 9), rows/free_stages.go (B5). Base: since 5b302b2a only factory/tools/free/run_test.go changed. `base 5b302b2a is origin/main: no` (local origin/main is e0075255, not fetched).
- size: fit -- `wc -c` gives 38471 < 40000.
- class completeness: I walked every command writer into the work root (`s.Create|s.Write|s.Append|writeJSON|WriteFile` over factory/tools and cmd), the env and cwd of each launch the hook must bind (stage, probe, chat), every strict decoder of a data file the nodes extend (free-stages, assignments, hook-points, hosts), and each E0 "no" against F6's options. Each leftover carries its node.
- probe: none -- plan gate, no code and no tree named.

failure_class: capability (draft r2). Blocking findings: 6 (B1-B6).

## Findings
B1. N1 `protected_state` (blocking; finding 2 not closed). Five more work-root files are written only by commands and are absent from both F9 and the glob list:
- `free/*/checks/<n>.said.md` (feed.go:118, 155) and `checks/<n>.dead.said.md` (feed.go:168)
- `free/*/briefs/*.md` (next.go:183, "its one writer")
- `collect/**` (collect.go:281)
- `probe/synthetic-*.txt` (adapter.go:410)

Input: a performer launch Writes `free/t-1/checks/1.said.md` with "page 1: no problems". The path is under the work root and not protected, so the write is allowed and the gate reads a forged checker verdict.

The DoD class check `s\.Create\(|writeJSON\(|WriteFile\(` also misses `s.Append(` and `s.Write(`. Those are the writers of r1's own two files (journal.go:270, state.go:144, feed.go:201), so the check cannot find the class.

Fix: invert the rule. Performers write only F9's performer files plus `free/*/patches/**` and the probe's `ok-*`, and an unknown work-root path is refused. Or widen the globs and set the grep shape to `s\.(Create|Write|Append)\(|writeJSON\(|WriteFile\(|Rename\(`.

B2. N4 probe footing (blocking; error direction). The probe launch runs `l.Granted(h, nil, nil)` (adapter.go:557), so it carries no launch field. Stage launches pass `FACTORY_KIND=performer`, `FACTORY_STAGE`, `FACTORY_ATTEMPT` (run.go:978). N1 binds a call only by a launch field or an open-request session. So every probe call is unbound -> exit 0 -> `refuse-<token>` is written -> UNPROVEN on every run, and `Guarded` is never true.

The probe also runs with cwd `<work>/probe/<stamp>` (adapter.go:550), while stages run at the project root (run.go:977). Two things are unmeasured from a subfolder cwd: whether the project's `.claude/settings*.json` fires, and what `$CLAUDE_PROJECT_DIR` holds there (N3's `command_root`). Estimate, not verified.

"N1 refuses `refuse-*` there (S3)" has no row: `probe/*/refuse-*` is not in N1's `protected_state`, and N4 does not own hook-points.yaml.

Fix: N4 names the probe's launch field and its cwd (the project root, with targets under `probe/<stamp>`). N1's binding row and test (3) accept that field. N1 adds the `refuse-*` glob. E0 (12) measures settings and `$CLAUDE_PROJECT_DIR` from a subfolder cwd.

B3. F6 and the agent-led binding (blocking; options not true, unknown becomes pass).
(i) The triggers do not fit the options. With (3) "no", the env binding that (a) rests on is itself absent. With (1) "no", no option applies (N4's UNPROVEN carries it). (5) "no" (her chat does not fire the hook) leaves the agent-led road unfenced, yet it is not a trigger.
(ii) `Guarded` is proved on a launch only, yet it opens the agent-led road. That road's binding is the payload `session_id` equal to the journaled id. E0 measures this once, on the operator's machine. FACTORY 8 item 3 binds the proof to the user's machine and harness version, and RULES Universality says "a shared safety mechanism is shown working on the free request's agent-led road". Input: `free start` journals id A, then `/clear`, compaction or `--resume` gives the chat id B. `OpenRequest(B)` returns `none` -> exit 0 -> `src/` is edited unfenced while `Guarded` is true.
(iii) F6 (a)'s branch "the agent-led road stays off a real project" has no node and no row. N4's availability list does not name it.
Fix: E0 (12) measures id stability across `/clear`, compaction and `--resume`. F6 triggers become (5), (6), (7), (12). A "no" on (3) means no real project on either road. N4 owns the F6 (a) branch with a test row, and proves the agent-led binding per machine (a probe point) or per request.

B4. N1 secret join (blocking; door, rows).
(i) knowledge.go:236 checks only a row's source. `LoadWithPatterns` refuses a bad RE2 with "invalid project pattern; ask the project owner" (secret_rows.go:101). Input: her answer sets `secret_patterns` to `(?<=x)y`. With the join in `openStore`, every command refuses, including the knowledge command that would supersede the row, and the hook closes every bound call. No usable door is left (P13).
Fix: compile the pattern at write. An existing bad row is skipped with a said line, like the named open side for an unreadable knowledge file.
(ii) The join changes every command's redaction, but N1's rows are all in hook_test.go. project_test.go (N4) and knowledge_test.go (N6) are outside N1's owns, so "on base a project pattern is not redacted" has no row.
Fix: N1a owns the join with a row and a red-before.
Note: `LoadWithPatterns` takes `[]string` (secret_rows.go:79), not a function.

B5. N5 rows (blocking; owns, one road, factory node).
(i) free-stages.yaml is read only through `rows.FreeStages` -> `table[T]` (rows.go:187) -> `PackageData` -> `DecodeJSON` (strict, json.go:32). New skip, prefix and cap keys break it unless tools/rows/free_stages.go and its test are owned. Otherwise floor.go becomes a second reader.
(ii) The default prefixes are a fixed list with no road for her word (RULES: "the person's word ... read over the package's default row"), and the run never says it skipped them ("a default is silent unless ... the run says it was taken"). Input: a project keeps build scripts in `build/`. A stage edits `build/gen.sh`, it is skipped, and nothing is said.
Fix: own free_stages.go. The final answer names the skipped prefixes once. A knowledge key is read over the row.

B6. F1 price (blocking; price not true). "A scripted edit found at stage end" holds for product files only, because N5 skips the work root. Input: an interpreter one-liner appends to `free/t-1/questions/1.answer.md`. It is neither refused (a residual) nor listed, so a forged answer becomes a person-only knowledge row. FACTORY 8 ("границы файлов фабрика не обещает") admits this, but the fork must state it in its price.
Fix: add it to F1's cost and name the residual's carrier (a node, or the owner's word).

## Fixes not blocking
7. N1 shell.go (one road): state that each dialect's quote and escape characters and its redirect tokens are fields of its `shell_writes` row. PowerShell's backtick escape otherwise puts a shell branch in code, against the DoD's "no shell name in tools/hook".
8. N3 DoD: the `hook_registration` grep over factory/ already hits knowledge_test.go:257, which N3 does not own. After the removal that row passes on "unknown key", not on "person only". Own the row and swap in another person-only key, or narrow the grep to non-test files.
9. N2, N3: the `Assignment` struct (rows/assignments.go:27-34) has no `options` field, and decoding is strict. Name the carrier (`text`/`lines`), or own rows/assignments.go and its test.
10. Seam 2: `free resume --choice stop` works in any state (free.go:382-383, "only --choice stop ends it now"). The trail says "N1's test walks it", but N1's rows do not. Add the walk to test (3).
11. N1 binding: state what happens when `paths.Find(event cwd)` fails because her chat's cwd moved outside the project. P25 suggests exit 0 when there is no launch field, and judged otherwise.
12. N2: "her `allow` stands" for `**` and `src/**`, while W-648LOQ reads "только по шаблону путей тестов". Name this reading under §1.7 for the Lead.

## Seam and class notes
1. N1 and N3 share the claude-code.yaml `hook` object (N3 adds `command_root`). N1, N3 and N4 share adapter.go. Serial order holds.
2. The F9 class is a denylist. A command file added later is open by default. The inversion in B1 closes that axis for good.

## Spot-checks
- Present: E0 (6)-(8); answer path `free/<id>/questions/<n>.answer.md` (state.go:51 `name: "free/"+id`; ask.go:68); journal `requests/journal.jsonl` (journal.go:24); `openRequest` (journal.go:424, `unknown: no session id`/`none`); `same` (paths.go:101) and `Canon` (paths.go:71); `Store.Check` (store.go:35); `install.Verify` (state.go:142); the anchor "registration refused" (adapter.go:717); "host protection UNPROVEN" (project.go:72).
- Negatives with controls: `command_root|registration_local_place|readPersonRecord|registration-answer` 0 in the repo (control `registration_place` 10 hits); `hook_registration` 2 (yaml, knowledge_test.go:257); `probe_result|tool_use` 0 in host_adapter (new in N4, as stated).
- F3 (c) is the W-408JGZ wording (FACTORY 8 item 5, read).

## Trail
- Read: draft r2 whole; review t-10532LOQ; FACTORY.md 272-292; RULES.md 80-84 (grep); store.go 20-64; project.go 50-120; secret_rows.go 70-125; knowledge.go 225-250, 325-336; journal.go 405-433; paths.go 20-40; feed.go 155-200; next.go 170-185; adapter.go 390-411, 536-575, 870-910; run.go 488-515, 995-1015; free.go grep `choice`; free_stages.go 1-40, 108-140; rows.go 187-202; package_data.go 15-35; assignments.go fields; knowledge_test.go 250-266.
- Commands: `wc -c` (38471); `git diff --stat 5b302b2a HEAD -- factory/` (run_test.go only); `git rev-parse origin/main` (e0075255); `merge-base --is-ancestor 5b302b2a origin/main` (no); `grep -rni "not instructions" factory` (0); `grep -rnic instructions factory` (12 lines in 9 files, binary included); `git ls-files factory | xargs grep -lic instructions` (8). Greps: the writer shape `s\.Create(|writeJSON(|WriteFile(|s\.Append(` (11 hits); `s\.Write(` (8); `func ...` names; `FACTORY_KIND`; `\.Dir = `; `hook_registration`; `DisallowUnknown`.
