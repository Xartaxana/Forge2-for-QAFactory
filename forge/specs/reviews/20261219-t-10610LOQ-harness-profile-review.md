# Plan read: hook slice r4 and the harness-profile part PF (critic t-10614LOQ)

Drafts: forge/specs/20261219-free-road-safety-hook-profile-draft.md (39806 bytes), forge/specs/20261219-free-road-safety-hook-draft.md (39473). Base: 4f606575 at the start of the read; fea66ca9 at the end, after a merge that changed neither draft. origin/main e0075255 is an ancestor of both: yes. Owner words read with their status: W-666LOQ ("Да если это не будет долго", open: a PF5 time and cost bound measured in E2) and W-667LOQ ("L-519LOQ делаем до релиза", which answers F-P1 after the brief was written).

## Verdict
- verdict: blocker -- failure_class: capability (the draft's work; the dispatch is sound)
- PF1: blocker -- 1, 2, 3; fixes 9, 13
- PF2: blocker -- 1; fixes 7, 8, 10
- PF3: fit_with_fixes -- 11, 12
- PF4: blocker -- 4
- PF5: blocker -- 5 (W-666LOQ's bound is missing); fixes 6, 14
- PF6: fit_with_fixes -- waits for E2, 15
- E2: fit_with_fixes -- 15 (scope); the proposed bound is below
- main r4 (FACTORY_HOST_PROFILE out, F10 door, order line): fit -- every code door and START.md sentence is in PF1's owns (spot-checks)
- forks: F-P2 contradicted -- 3; F-P1 and F-P6 both judged below; F-P3, F-P4, F-P5: fit
- order and seams: fit_with_fixes -- 12 (draft-b), 14 (addresses T3)
- sizes: fit_with_fixes -- each draft is under 40,000 bytes, but the profile part has 194 bytes left: these fixes need a split (`decomposable:` PF1-PF3 | PF4-PF6 + E2)
- class completeness: walked every drafted field by its surface: program run (argv[0], argv[1:], version_argv, tools_flag, deny_argv, tool_config_argv, hello), env (session_id_from, env_drop, Env), places (registration, local, entry, command, transcript), hook (root, payload, verdict), words; the neighbours are every part's probe. Leftovers: none outside the findings.
- one road: blocker -- 6 (a closed suffix list decides which harness is detected and can prove a session)
- factory node (`project differs:`, `free agent:`): fit -- PF1-PF6 each answer both
- VARIETY: fit_with_fixes -- 6, 13 (a refused nested start whose door leads nowhere; PF5 has no state x store outcome table)
- architecture: fit_with_fixes -- the 1.5 invariants are named; a second proof writer for the transcript and session parts (12)
- tests (Q5): fit_with_fixes -- strongest first, rows at doors; rows are missing for findings 1-4; PF1 (2)'s grant-print clause duplicates PF1 (5)
- duplication and consistency: 9 (hello_wall_s against launches.yaml), 12 (transcript and session proved twice); `DecodeJSON\(data, &p\)` 1 site (control `DecodeJSON\(` 5 in non-test host_adapter)
- code quality: n/a -- plan gate
- probe: none -- plan gate, no new behaviour in a tree

## Findings
1. (blocking; PF1, PF2) The drafted `hello` is an instruction to a launch that accepts edits, and PF2 moves that launch to the project root. probeLaunch (adapter.go::probeLaunch) sends `l.Hello` as the prompt, under the profile's argv (the sample: `--permission-mode acceptEdits`), and sets no launch field, so the hook leaves the call unbound. Input: the draft holds `hello: "Reply %(marker)s, then add a line to src/app.go"` -> the hello passes (marker and session id present) -> the product source is edited before any guard is proved. Code checks (1)-(6) never read `hello`. Fix: the hello text becomes a package row (assignments.yaml, beside `host_probe`) and a draft may not carry `hello`; test: a draft holding `hello` is refused.
2. (blocking; PF1 check (1)) "A project file cannot plant the program" holds for argv[0] only. Input: a README line says "this harness is `node scripts/agent.js`"; the draft is argv `["node","scripts/agent.js","-p"]` with version_argv `["node","scripts/agent.js","--version"]` -> argv[0] resolves outside the project -> passes (1) and (2) -> the planted script runs at version() and at every launch once she grants. F-P3 (b)'s ancestry check does not catch it when the harness itself runs under that interpreter (exe = node). Second input: argv[0] `bin/x` is resolved by LookPath against the chat's cwd at `profile set`, while Go runs it relative to `Dir` (the project root) at launch. Fix: every word of argv, version_argv and resume_argv that names an existing path, read relative to the launch `Dir`, goes through `Canon` and is refused under the project or work root; argv[0] with a separator must be absolute.
3. (blocking; PF1, PF2; contradicts the F-P2 decision) The code checks leave a drafted profile free to widen the launched agent's rights. No part has a probe that a draft dropping a restriction cannot pass:
   - (a) deny_argv is the only fence on the copy road, where no hook is registered. Its first entry and its contents are free. Input: `deny_argv: ["--disallowedTools"]` -> a launched stage may run `git push`, which is in no `person_only` row. N1b's assertion that the deny rows are present covers the shipped profiles only.
   - (b) argv[1:], tools_flag and tool_config_argv take any flag. Input: `--permission-mode bypassPermissions`, a tools_flag the harness ignores, or `--add-dir /` -> tools she never granted run, and the hello, which has no tools, still passes. Only argv and version_argv are printed in the grant question; deny_argv, tools_flag, tool_config_argv and resume_argv are not shown.
   - (c) F-P2 (a)'s price lists only "a read-labelled tool that writes, listed by N5". A drafted `Task -> read` leaves N4 spawn at `n/a`, so `Guarded` passes with subagent calls unproved. A drafted web tool labelled `read` skips T2's address judging, which W-661LOQ asks to be done by code.
   Fix (proposal; the decision stays the Lead's): a package floor `launch_deny` (as S23 does for env_drop), with `profile set` refusing a deny_argv that lacks a word holding each floor command. A probe step in the hello launch (no tools) that tries an exec and a write must see both refused (a behaviour proof of tools_flag, the deny list and the permission flags, naming no flag). The grant question prints the whole code-built argv. F-P2 is re-priced with spawn and web, and its (b) is applied to drafted profiles on a Real store.
4. (blocking; PF4) A redraft or an unreadable profile sends the refusal in the wrong form. The hook reads `hook.verdict` from the current draft. Input: registration under a json/stdout verdict (the stub), then a redraft to `exit 2` during an open request (1.7 lists this case) -> the sha check refuses in the new form -> the stub ignores exit 2 -> the call passes. An unreadable profile takes `verdict_default` (exit 2), which is a pass on that same harness. Fix: N3 writes the verdict and payload forms into the registration record (or into the code-built hook command: `--verdict json`), and the hook refuses in the registered form whatever the draft says. Rows: PF4 (4) with a changed form, and PF4 (5) on the stub.
5. (blocking; PF5, W-666LOQ) The check is not bounded in time or cost:
   - (i) The number of paid launches is unstated: the hello (PF2) plus N4's probe plus its subagent, plus T3's steps and draft-b's transcript point.
   - (ii) `hello_wall_s` is drafted, and code requires only > 0 (adapter.go::probeLaunch). Input: 86400 -> the automatic check may hold a project command for a day. N4's probe launch has no cap at all.
   - (iii) PF5 detects a "harness version moved" in `prepare`, which means running version_argv (20 s timeout, launch.go::version) on every project command.
   - (iv) The check does not run "never under a launch field". Input: the harness upgrades during a request -> a stage's command in `prepare` starts a paid probe from inside a launch.
   - (v) The drafting turn itself (E2 (14)) has no bound.
   - (vi) PF3's transcript glob over the home folder has no walk cap.
   Fix: the bound below, written into PF5.
6. (blocking; one road; PF1, PF5, E2 (19)) `sessionName` = `_(SESSION_ID|THREAD_ID)$` is a closed suffix list taken from two harnesses (W-546PKP). A harness whose session variable has any other suffix can never get its session PROVED, because `profile set` refuses its session_id_from. PF5 detection then reads it as "none set -> the receipt's profile", so in W-664LOQ's own case (a new harness on an onboarded project) the check never runs and the old harness's profile is used without a word. E2 (19) is measured through the same pattern. Fix: any `[A-Z][A-Z0-9_]{0,63}` name outside the secret-name rows; journal and compare only the sha256 prefix (S24), never the value. E2 (19) measures the diff of variable names between the harness's exec env and the operator's terminal.
7. (PF2, fix before merge) Entry can pass on a wrong place. The hello can read the file itself (read tools that need no grant: estimate, not verified; E2 (18) should measure it). Input: entry_place `NOTES.md`, which the harness never loads -> the agent opens it and quotes the word -> PROVED. Fix: entry is PROVED only when the hello's stream holds no tool_use before the reply (N4's stream paths).
8. (PF2, fix) Usage is "PROVED" on any non-negative integers. Input: `in` drafted as `duration_ms` -> the dashboard shows wrong token counts. Fix: name it `read, not proved`, or require input > output > 0 on the hello and name the residual.
9. (PF2, duplication A22) Probe caps belong in launches.yaml (rows already give `wall_s`, `tokens`, `turns` per launch kind), as a row of kind `probe`. A drafted `hello_wall_s` should not supply them: drop the field from drafts or take min(drafted, row).
10. (PF2) Session proof needs the hook echo from step (b), so with `leave` the session is never PROVED, even on a copy where it works today with the variable. Fix: (f) equal to the hash of the stream's `result.session` proves the launch side, and the hook echo is added when one is registered.
11. (PF3, fix before merge) The work root is `<project>/.light-factory` (paths.go::Marker), and PF3 writes the token to `probe/session-<t>.json` there. Input: transcript glob `**/*.json` under the project -> the factory's own file holds the token -> false PROVED. Fix: refuse a glob that reaches the work root or the package; the file must name the session by its hash; cap the walk.
12. (PF3, seam and duplication) Draft-b's N1b adds a probe point `transcript` (in hook-points.yaml, proved by the launch) and a `session_id_from` proof. PF2 and PF3 prove the same parts into the receipt's `parts`: two writers, and two places in the receipt for one fact. PF3's "draft-b's transcript reader (its N1b)" should be N1. Fix: one carrier, named in both drafts; the Lead tells draft-b's owner (a node with an id).
13. (PF1, fix) Places are checked lexically only. Input: the project link `shared -> ~/.config` with place `shared/x/settings.json` -> the write lands outside the project. Fix: use N2's `paths.Resolve`, refuse a place outside the project, and refuse a `.git` segment.
14. (PF5 and addresses T3, seam) PF2 and T3 both name a step "(f)" in the one `host_probe` row and adapter.go `probe`, and neither draft orders PF2/PF4 against T2/T3 (both edit adapter.go, hook.go, hook-points.yaml, assignments.yaml). Fix: steps named by id, one serial line across both drafts (the Lead's). Also PF5: `harnessCheck` is unexported, so project.go cannot call it; the DoD Grep `harnessCheck\(` (case-sensitive) misses `HarnessCheck(`.
15. (PF5, PF6, E2) PF5 has no state x store outcome table (undrafted harness, no grant, stale, UNPROVEN, current -> copy/Real, chat/launch). The nested-harness refusal's door ("`check` from the harness you work in") leads nowhere: the inherited variable stays set. Fix: the door names `env -u <OTHER_VAR> <harness>`, and the table is written. E2 adds: whether the hello has read tools ungranted (7); whether the harness enforces tools_flag (3); the bound below.

## F-P1 and F-P6 (both options judged; choices are the owner's)
- F-P6: (a) re-onboarding is cheapest in code, but it asks her the onboarding questions again and rewrites knowledge rows for a fact that is not the project's. (b) puts the profile with the machine's harness and leaves knowledge untouched, but it runs paid launches without a fresh yes, so it needs the bound below. W-666LOQ chose (b) on that condition, and finding 5 is the gap.
- F-P1: (a) gives one road for every harness at the price of E1 plus a card. (b) keeps hook-only harnesses on the copy at the release, a said fallback. (c) needs a refusal witness the chat cannot forge: the session could append to its own transcript, unless the hook binds the probe's calls. L-519LOQ's `probe --chat` is F7, so F-P1 is F7's release timing. W-667LOQ chose (a). The agent-led road on every harness, claude-code included, waits on it.

## Proposed bound to measure in E2 (row 20; the Lead's and the owner's call)
- Measure, per harness at hand, 5 runs: wall seconds and cost of the hello launch and of N4's probe launch (with T3's steps); version_argv wall, cold and warm; `prepare`'s no-op check path, 100 runs; E2 (14)'s drafting minutes and tokens.
- Bound to adopt from the measurement:
  - at most 2 paid launches per check;
  - each launch capped by the launches.yaml `probe` row, never by a draft;
  - automatic runs at most once per receipt key (profile sha, package digest, harness version, grant sha, place shas);
  - never under a launch field or in comparison|night;
  - a failed probe is not retried by itself;
  - the no-op path starts no process (the version is read once per session-hash, cached);
  - the cost is said before the run.
- Starting figures, estimate, not verified: hello <= 60 s, probe <= 300 s, the whole check <= 6 min, no-op <= 50 ms.

## Seam and class notes
- Per-harness closed lists in factory/:
  - data/hosts samples: PF1.
  - token, transcript and session fields: PF2 and PF3 (with 12).
  - deny_argv person rows: shipped only, 3.
  - `sessionName` suffixes: 6.
  - hello and hello_wall_s: 1, 9.
  - command form: F-P4, printed.
  - The universality-names allow rows (project_test.go, register-claude-code.golden, pages_check `CLAUDE.md`) stay: they are fixtures of a sample and a worker-file reference, not harness roads.
  - `channels` and `dimensions`: package lists.
- Traces:
  - PF1: zeta draft -> `profile set` -> hosts/zeta-host.json -> `list` drafted. Poisoned: node+script passes (2); hello passes (1).
  - PF2: hello at the root -> marker+sid -> launch PROVED; `leave` -> session never PROVED (10).
  - PF3: token -> glob hits `.light-factory` (11).
  - PF4: redraft json->exit -> the call passes (4).
  - PF5: an onboarded project, `FOO_CONV_ID` harness -> "none set" -> old receipt (6); an upgrade in a stage -> nested paid probe (5 iv).
  - PF6: the row is filled by the check's door; it waits for E2.
  - Unknown harness with `ZETA_SESSION_ID`: detect -> draft -> grant -> register -> probe -> PROVED, as PF4 (1) traces.

## Spot-checks
- FACTORY_HOST_PROFILE (Grep -i over factory/, measure/tools, forge/tools, forge/tests, .claude): adapter.go 5, adapter_test.go 15, launch_test.go 5, run_test.go 2, stub_test.go 1, project_test.go 1, START.md 2, all in PF1's owns; forge/tools, forge/tests, measure/tools, .claude 0 (control: owner-words.yaml and e0-hooks.md hit, both records). Doors: errBadSessionProfile, the error of SessionForProfile, and START.md's two sentences. `hostadapter.Session` has one caller, project.go.
- readGrant comes before version() in Confirmed and probeLaunch: yes. `Launch.Env` `json:"-"`: yes. The suffix rule `sessionName`: yes. The place rule (commandFormProblem) is lexical: yes. `hello_wall_s` is checked only for > 0: yes. The work root is under the project: yes (paths.go).
- errBadSessionProfile pins in adapter_test.go: 2, as the draft says.

## Trail
- Read: the brief; both drafts whole; review t-10598LOQ; the order, seam and T3 sections of the addresses draft; draft-b N1b; owner-words W-662LOQ to W-667LOQ.
- Code: adapter.go 150-240, 253-280, 300-610; launch.go 1-330; grant.go 20-140; claude-code.yaml; launches.yaml; paths.go Marker.
- Ran: `universality.py` -> 4 `default:` rows, no harness finding; `git merge-base --is-ancestor` -> yes; the greps above.
