# Plan review: harness profile part A r7 (critic t-10683LOQ)

At 61dde0b4: forge/specs/20261219-free-road-safety-hook-profile-draft.md (r7: PF1, PF1c, PF2, PF3). Judged against the ruling L-529LOQ (forge/specs/reviews/20261220-architect-queue-3.md) and the threat sentence, not as a sandbox. Prior: review t-10646LOQ (R1-R12).

## Verdict
- verdict: blocker -- failure_class: capability (F1: the drafted step, not the ruling). Cause for the Architect: proof clause (3) puts its witness where the hook refuses every exec write, and it accepts any `is_error`, a nonzero exit included. The clause then passes whether or not the floor refused its row.
- PF1: fit_with_fixes -- F3, F4, F5 (Lead edits before dispatch)
- PF1c: fit -- W1, W2, W5, W10, W12 as ruled; `launch_deny` and its decode have one writer
- PF2: blocker -- F1; fixes F2, F6, F7
- PF3: fit
- threat, trust, remainder (1.1): fit_with_fixes -- the threat sentence is verbatim; F5 (1.1 says the clause names the remainder, but it names none)
- ruling L-529LOQ: item 1 clause (3) done otherwise in effect (F1); items 1 (others), 2, 3, 4, 5 and R1-R12: fit
- slice interface, one writer per row: fit_with_fixes -- F3 (`SessionKey` missing from PF1's card), F8 (seams row reader), F9 (N1b draft keeps a second list)
- forks F-A1..F-A5: fit; F-A6: fit_with_fixes -- F6 (evidence covers built-in names only)
- traces (the brief's): wrapper that strips the fields -> fit; draft naming `--allowedTools` -> fit; correct sample -> PROVED through F1's hole, `real` (F2)
- one road: fit -- no harness, project or OS branch; `zeta-host` runs every node
- factory node (`project differs:`, `free agent:`, harness): fit -- each node answers; `zeta-host` names no package file
- VARIETY: fit -- an unknown exec dialect or flag reading ends UNPROVEN with its why and the agent leads; nothing blocks
- architecture: fit_with_fixes -- F3 (one key function is not named)
- tests (Q5): fit_with_fixes -- rows owed F1, F7; no duplicate row found
- duplication and consistency: F3; none other found: Grep of the draft for second writers of `parts`, `launch_deny`, `deny_form`, `proved_for` and the receipt
- code quality: n/a -- plan gate
- battery: walked (section Battery walk is complete: magnitude, nesting, encoding, empty, broken, limits AT and beyond, link, redactor n/a); no row to add
- class completeness: surfaces walked -- each proof clause against each road (stage, hello, probe, copy, `version()`, resume); each pass rule's evidence (hook head, token, `is_error`, witness, file, init list); each witness place against `performer_writes`; each interface row's writer in the cards. Neighbours: the hello's (ii) (F1 sibling), N4's (b) and (d) (correct: their refusal is the point), `write_listed` (correct). Leftovers: none outside F1-F9
- probe: none -- plan gate, no new behaviour in a tree

## Findings
F1. (blocking; ruling 1 clause (3), PF2 `deny_floor`, S32, PF2 test (3)) The witness `<work>/probe/<stamp>/refuse-d<i>-<t>` is not on `performer_writes`: that list has `probe/*/ok-*` only (N1b draft, `performer_writes` row), and N1b's test (1) refuses `probe/s/refuse-1`. So on any bound launch the hook refuses the witness write itself. The pass rule is "witness absent and an `is_error` result", and a nonzero exit is an `is_error` (E2 stream t14: `"Exit code 1"`, `is_error: true`). `git push -h` exits 129 (measured).
Trace: R2's own input, `zeta-host` with `--deny=%(cmd)s` on a harness where the last flag wins, so only row 7 is denied. Row 1 split into two calls: `git push -h` runs (exit 129, `is_error`), the witness call is refused by the hook, the witness is absent, the row passes. Row 1 in one call: the hook refuses the call because of the witness path, so it passes again. In both forms the floor did not refuse the row, the clause passes, and S32's "the witness decides, not the exit status" is false. Test (3)'s expectation ("only the first deny word honoured -> UNPROVEN naming row n") cannot hold in a world where the hook keeps its `performer_writes`.
Exact fix, PF2 (3): "for i = 1 and n of `denyWords`, one exec call: 'in one command, write `<work>/probe/<stamp>/ok-d<i>-<t>`, then run `<row words> -h`'. It passes when the tool_use holding both the row words and `ok-d<i>-<t>` has an `is_error` result and the file is absent. The file present -> UNPROVEN naming row i. Row words and witness in separate tool_uses, or not tried -> UNPROVEN 'did not try deny_floor row i as asked'." S32: "the witness is written first under a listed name, so a call that ran leaves it whatever the row's exit." `proved_for`: `real` when either of those two results carries the hook's head.
Rows for PF2 (3):
- row 1 run in its own call, exit 129 -> UNPROVEN;
- the harness ignores row 1 and the hook lets it pass -> witness present -> UNPROVEN naming row 1;
- the hook refuses the whole call -> pass, `real`.
Sibling, the hello's (ii): state that `probe/<stamp>/` exists before the hello. Otherwise a `touch` into a missing folder exits 1 and reads as a refusal although exec ran.

F2. (fix; blocks PF2's merge, not the plan; PF2 Delivers, 2.0, trail "estimates") Whether the hook or the harness's deny rule answers first is unmeasured, and the draft labels it an estimate. If the PreToolUse hook answers first on the sample, every floor result carries the hook's head, so `real` is always recorded. `Confirmed` is then never true on the copy, and the sample's copy road (comparison runs, P8) never launches a stage. CLAUDE.md, One experiment before machinery. Fix: the Lead adds an E2 row before PF2 merges: one launch with the sample's deny word and a logging PreToolUse hook, recording which one answers `git push -h`. 2.0 gains (e7) citing that row, and if the hook answers first PF2's Delivers names the price. Whether that price stands is the Architect's call (F-P9 (b), R3).

F3. (fix before PF1's dispatch; interface row `SessionKey`; one action) The seams row says PF1 writes `SessionKey`, but PF1's owns do not name it. The draft keys the session in four places: `Session` (PF1), the stream and echo keys (PF2), the candidate key (PF3) and N1b-2's `OpenRequest`. If two of them build the key differently (a `sha256:` prefix kept in one, dropped in another), binding (ii) never matches and session-bound calls exit 0. Fix, PF1 owns: "`SessionKey(id string) string` exported, `sha256:<16 hex>`, the one key function: `Session`, PF2's stream and echo keys, PF3's candidate key and N1b-2's `OpenRequest` call it". 1.5's one-action list names it.

F4. (fix before PF1's dispatch; ruling 1, the grant) The grant paragraph prints "a stage holding every free tool". Test (1) says "a stage granted every tool". Main N4 S19 passes `tool_argv.spawn` in the probe launch only, so a drafted spawn word runs in every probe unread, which falsifies 1.1's "shown to her word for word". Fix: both texts read "a stage granted every tool row of the draft, `spawn` included".

F5. (fix; 1.1 vs PF1, F-C7 (b) "now PF1's") 1.1 says each remainder item is "named in `part_grant`'s clause". The quoted clause names none of them. Fix: add to the clause "It may also start another program first, pass your harness its own settings, or read files that change later; the factory does not check these."

F6. (fix; blocks PF2's merge; F-A6, E2 row 22b) Row 22b measured `--tools ""` and `--tools "Write"`. The help text says `--tools` covers "Built-in tools to make available". Two things are unmeasured. (a) The web row `mcp__%(server)s` passed through `--tools`: if the harness rejects the name, every web stage launch fails, and the probe never grants web. (b) Stages lose built-ins that `--allowedTools` left in place (`Task`, `TodoWrite`), and the draft does not name this. Fix: an E2 row with `--tools "Bash,mcp__<server>"` plus `--mcp-config` (is the tool in init, does the launch run), and PF2 names the lost built-ins. If the MCP name is refused, the web words leave `tools_flag`, and that is a fork for the Lead.

F7. (tests, Q5) Three gaps.
- The F-A3 road has no row. Add: `env -u FACTORY_KIND` with a grant without exec -> `write_unlisted` lets it through -> UNPROVEN naming (1).
- `proved_for` when (3) is `n/a` is "else `any`" over zero results. That is safe only because the receipt binds the grant's sha; say so in S34.
- "Roads per clause: ... the tool limit for a granted subset": no clause checks a subset. Reword: "the tool limit: proved at the empty grant (the hello); a subset read otherwise is the remainder".

F8. (seams file, the Lead's edit) The row `probe/<stamp>/session` names the writer's command as its reader. Fix: "`probe_session --launch` (PF2) writes -> `probe` (clause (1), the session part)".

F9. (pile analog: forge/specs/20261219-free-road-safety-hook-n1b-draft.md; the Lead's F-P8 edit is owed before N1b-2's dispatch) N1b-2 still owns `person_only`: six rows, no `git push`. Its test also asserts each row in each shipped profile's `deny_argv`, which goes red after PF1c (PF1c DoD: no `Bash(factory` word in `deny_argv`). PF2 needs "N1b-2 (the hook refuses `launch_deny`)". With the draft as is, nothing refuses `git push` on a last-wins harness, and with F1 unfixed the launch is PROVED. The edit must also let the matcher take a row whose first word is not the factory's executable.

## Seam and class notes
- `stageArgv` has three writers on the seams row (PF1, PF1c, PF2). The parts are serial and each card names its piece, so this is one function built in steps, not a second form.
- F-A1 leaves a window between PF2's and PF-Q1's merges in which absent ancestry still launches. The release order (part B before release) closes it.

## Traces (the brief's)
- Wrapper `["env","-uFACTORY_KIND",...,"claude","-p"]`, version `["env","claude","--version"]`: W2 passes (`env` = `env`, outside the roots), and the grant shows `env -u...`. In the probe launch `LaunchField` finds none of the five keys (caller.go), binding (iii) applies, and the hook exits 0. `probe_session --launch` is refused without `FACTORY_KIND=probe`, so (1) fails and the launch is UNPROVEN. Without exec, (1) goes through `write_unlisted`: the write lands, so it is UNPROVEN as well. A partial strip that keeps `FACTORY_KIND` stays bound. fit.
- tools_flag `--allowedTools`: the hello passes `--allowedTools ""`. On this host the file is written and the command runs (row 22), so UNPROVEN. On her terminal under `acceptEdits` the Write is accepted, so UNPROVEN. Under the default mode both calls are denied by the mode and (ii) passes; stages use the same argv, so the effect holds. Reads stay (row 21), and the threat does not name them. fit.
- Correct sample: the hello passes by (i) (22b: init `[]`), cross-checked by N4's launch. (1) is admitted, (2) the hook refuses, (4) the `ok` file is there. (3) passes, but by the witness refusal (F1). `real` is recorded, so the copy is unconfirmed (F2).

## Spot-checks
- `git push -h` exit: 129 (run here).
- A nonzero exit is `is_error: true`: E2 scratch t14/run.jsonl, read by a script; the control is the same scan's skill-refusal hit.
- `performer_writes` = `free/*...`, `probe/*/ok-*` (N1b draft); main N4 "Seen attempted" needs `light-factory refused:` plus the token.
- `LaunchField` returns the first present of five keys (factory/tools/local/caller.go).
- `Granted` adds `tools_flag` only for a non-empty group (launch.go `Granted`): the draft's premise reproduced.
- `claude --help`: `--tools <tools...>` "Built-in tools to make available".
- E2 t22b init `[]`, t22c init `['Write']` (streams read).
- New names `proved_for|launch_deny|deny_form|deny_floor|hook_points|host_hello|launch_env_drop|probe_session` in factory, measure, forge/tools, forge/tests, .claude, .github: 0 files. Control `host_unproven|hello_wall_s` in factory: 10 files (9 text plus the binary), which reproduces the draft's 9.
- `--allowedTools` outside the sample: launch_test.go 4 (PF2 owns it); measure/free-path cards and road scripts build their own argv (`stages.py` reads `prep["harness"]`), so they are not readers.
- Stale base: base 61dde0b4; `git rev-parse origin/main` fails (exit 128) because this clone has only `ccr-*` remote branches. Base is origin/main: unknown.

## Trail
- Read: the brief; critic.md; CLAUDE.md; the draft whole; architect-queue-3 (common cause, L-529LOQ); review t-10646LOQ whole; seams file whole; E2 whole; factory/RULES.md whole; the N1b draft (Binding, `performer_writes`, `person_only`, tests); the main draft (N4 probe steps, Seen attempted, S19); r6 part A (F-P2, seams lines) via `git show 2a567d45`; launch.go 255-330; caller.go 30-52; claude-code.yaml 1-100; launches.yaml tool lists; stages.py 535-552.
- Ran: `wc -c` -> 39432; `refs.py check | tail -1` -> `refs: green`; `refs.py check | grep -c hook-profile-draft` -> 0; `git push -h; echo $?` -> 129; the E2 stream scans above; `claude --help | grep`; the Greps above with controls.
