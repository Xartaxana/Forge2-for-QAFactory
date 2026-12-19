# Review t-10379LOQ -- card NP (launch from code on Claude Code), diff 6ca11173..beb3916c

Critic, 16.12.2026. Tree: /home/user/wt/t-10379LOQ (head beb3916c). Spec: card NP in `forge/specs/20261216-free-stages-plan-amend.md` (W-616LOQ), brief 5 section 13 ruling 9 (13.9, F1).

## Verdict lines

- NP diff: blocker -- 4 blocking findings (F1-F4); failure_class: capability (the dispatch was right; the question text and three load-bearing rows are the work's).
- tests: blocker -- 3 of 3 probe mutants in new load-bearing behaviour survived (F2, F3, F4); one card row is vacuous (F3); the other card rows are present.
- one road: blocker -- `part_grant` fixes one host's tool sentences in a shared row (F1).
- factory node: fit_with_fixes -- `project differs:` matches the card; `free agent:` quotes the S8F text the amendment replaced (F9).
- VARIETY: fit -- an unknown tool word, an unreadable grant, no harness version, a changed config: each is false or dropped with a named reason; nothing halts or defaults silently.
- architecture: fit_with_fixes -- AR-5 and AR-1 named in the commit and kept (`Proven` untouched; no host word in code: grep below); `readReceipt` is a fourth reader of `host-probe.json` (F6).
- duplication and consistency: fit_with_fixes -- `readReceipt` (F6); second readers of `free-stages.yaml`, `launches.yaml`, `assignments.yaml` (F7); `part_grant` copies the profile's `says` (F1).
- code quality: fit_with_fixes -- a no-op `strings.Replace(..., 0)` in a test row (F3); no function over 60 lines or 3 nesting levels (`probeLaunch` about 42, `Granted` about 47, `freeTools` about 37 lines, depth at most 3).
- builder deviations: own readers in grant.go: fit_with_fixes (cycle verified; F7 as a proposed node); `Confirmed` checks the grant before the receipt: fit (no outcome differs; `Checked` still runs first); shipped `launch.status` must start `unknown: `: fit (stricter than the card, safe way, applies to every profile); `Command` dropped its `toolConfig` parameter: fit (no caller outside host_adapter: grep below), see F5; `--mcp-config` left out on a changed config: fit (safe way: with `--strict-mcp-config` no server loads at all); server names `[A-Za-z0-9_-]{1,64}`: fit (a name goes into an argv entry; refusal is named at `grant`).
- class completeness: walked the grant's readers (`readGrant`, `Grant`, `grantAsk`, `GrantAsk`, `Confirmed`, `probeLaunch`), the launch builders (`Granted`, `Command`, `Call`, `env`, `version`), the receipt's readers (`selected`, `Checked`, `state`, `readReceipt`), the shared data rows (`part_grant`, `amend-rows.txt`, both host profiles) and the card's test rows one by one; neighbours of F2-F4 (each security check of the grant chain) are in F2-F4; F5-F8 are the rest.
- probe: 3 runs through `forge/tools/mutate_once.py --root` on the scratch clone; 3 survived (trail).

## Findings

F1 (blocks merge). `factory/data/assignments.yaml::part_grant` holds the four `says` sentences of `claude-code.yaml::launch.tool_argv` copied as fixed text, and `grant.go::grantAsk` prints the row as is. Input: any profile with an argv and other `says` (or the free `launches.yaml` rows without `web`) -> the person is asked to grant on "read files; this launch mode also accepts file edits without asking; ... use the browser tools of the config you named", which is not what `grantCmd` records (`freeTools`). The card says "with these tools (each `says`)"; the consent text must come from the set granted. TestGrantFile's "data joint" row joins only the shipped profile, so it cannot see the drift. Fix: the row holds `%(tools)s` in place of the four sentences; `grantAsk` fills it with `expand(text, "%(tools)s", joined)[0]` (the one expander), `joined` = `ToolArgv[t].Says` for `t` in `freeTools(s)` order, `"; "` between; the existing data-joint row then checks the rendered text. The rows walk checks no slots (grep below), so no rows change.

F2 (blocks merge). Probe 1 survived: `launch.go::env` with `return append(env, l.Env...)` -> `return env`. The launch fields reach the launched process only through `Granted`'s `env`; the command-level refusals of ruling 10 (`grant`, `said`, `run`, `resume`, `start` under the launch fields) rest on it. No test passes a non-empty `env` to `Granted`. Fix (launch_test.go::TestGrantedArgv): `got, _ := l.Granted(g, []string{"read"}, []string{"NP_FIELD=1"})`; `cmd, _ := got.Command(nil, "")`; fail unless `cmd.Env` ends with `NP_FIELD=1`.

F3 (blocks merge). Probe 2 survived: `grant.go::readGrant` without `g.ProfileSHA256 != hash ||`. The card's 13.9 row "`profile_sha256` of another profile -> no grant, named" is tested only by changing the `profile` field (`fixture-one` -> `codex`), and edges "a recorded `none` asks no more until the sha changes" and row 1's "profile bytes changed -> false" have no live row: in `TestProbeConfirmsOnlyWithTheGrant` the profile row writes the receipt's bytes plus `{` as the profile (unparseable, so `load` fails before any sha), after the receipt was already broken by the row above it, and its `strings.Replace(string(rec), "x", "x", 0)` does nothing. Fix: TestGrantFile case table gains `{"another profile sha", <raw with the profile_sha256 value replaced by 64 zeros>, "this profile"}`; the vacuous row is replaced by a valid profile change (launchStore's map with another `hello`, written by `pkgProfile`) after a confirmed probe, expecting `Grant` false and `GrantAsk` non-empty; the no-op `Replace` goes.

F4 (blocks merge). Probe 3 survived: `grant.go::grantAsk` without its `readGrant ... ok -> ""` step. `GrantAsk` is the door every `free start` prints through (C-10: asked while no record, asked no more after one, `none` included); the probe path never reaches that step (it calls `grantAsk` only when `readGrant` is false), and TestGrantFile calls `GrantAsk` only on a store with no record. Fix (TestGrantFile): after `grant --answer grant` and after `grant --answer none`, `GrantAsk(s)` returns `""`.

F5 (fix before merge, not blocking). `launch.go::Call` runs any `Launch` it is handed; `extra` is empty when `Granted` did not build the copy, so a caller holding `p.Launch` (or `Confirmed`'s result) launches with no `deny_argv` and no launch fields. Today the one caller, `probeLaunch`, checks the grant first, so the edge "nothing launches without the person's grant" holds by caller discipline only; the spec is silent, and the safe way is structural. Fix: `Granted` sets an unexported `granted` flag; `Command` refuses a copy without it; `probeLaunch` calls `l.Granted(g, nil, nil)` (which also puts `deny_argv` on the hello launch); NL's `TestCall` rows build through `Granted(Record{Answer: "grant"}, nil, nil)`.

F6 (fix before merge, not blocking). `adapter.go::readReceipt` is a fourth reader of `host-probe.json` (`selected`, `Checked`, `state`), and `Confirmed` reads the file twice (`Checked`, then `readReceipt`). Fix: `Checked`'s body becomes `checkedReceipt(s) (receipt, error)`; `Checked` returns its error, `Confirmed` takes the receipt from it; `readReceipt` goes.

F7 (proposed node, not blocking this merge). `grant.go::freeTools` is a second reader of `free-stages.yaml` (`rows/free_stages.go::FreeStages` says "the one reader") and of `launches.yaml`, and `grantAsk` a second reader of `assignments.yaml` (`rows.ReadAssignments`); neither runs the W-608LOQ or A1 checks. The builder's reason holds: `rows/package.go` imports host_adapter (`HookTable`, `CheckProfile`). Both cures sit outside NP's owns (`cmd/factory/project.go` is NQ -> NE; or the rows -> host_adapter edge cut). Proposed node NP-R1, owner: Lead (executor NE or the NX squash): one reader per table reachable from host_adapter, the grant's tools and question passed in.

F8 (fix before merge, not blocking). `launch_test.go::TestShippedAndFixtureProfiles` asserts only `why != ""` for codex; the card row is "codex -> false 'profile has no launch'". Fix: for codex, `why == "profile has no launch"`.

F9 (fix in the squash message, not blocking). The commit's `free agent:` line quotes S8F before the amendment ("Without launch (all hosts today)", "above 5x in cost, no gain claimed"); the amendment (section A 8 delta) replaced them with "Without a confirmed launch" and "accepted by W-614LOQ with one checker". Fix in NX's squash text.

## Could be cut without loss (485 code lines vs estimate 200)

- `readReceipt` (10 lines) by F6.
- `probeLaunch`'s no-grant branch builds its own `launchReceipt` beside `no()`: `r, shown, _ := no("no grant from the person"); return r, ask + shown, nil` (about 3 lines).
- `freeTools` and `grantAsk`'s table reads (about 50 lines) by NP-R1, outside NP.
- Nothing else found to cut: `Granted`, `version`, `readCapped` (a non-store path, so `Store.ReadBounded` does not serve it), the named reasons of `readGrant`, the `serverName` check and the probe launch point are each a card requirement or a named edge. The estimate missed the grant command, the probe launch point and `Granted` together; the size is the card's, not padding.

## Seam and class notes

- No caller yet of `Confirmed`, `Grant`, `GrantAsk`, `Granted`, `ErrNotGranted` outside host_adapter (grep below). N4a owes: `start` prints `GrantAsk` (the card's "free start twice -> part_grant both times" row cannot be written in NP: no `free` package on this base; it moves with the caller), `claim` records `Record.FileSHA256` as `grant_sha256`, the per-launch `Grant` re-read, `Granted` with the launch fields as `env`, and `Launch.Dir` = the project root (the stored relative config path resolves against `l.Dir`, plan-nodes N4b: runner cwd the project root). NQ owes the `host_adapter grant` refusal row in `free_launch_test.go`; the guard is `cmd/factory/project.go::adapter` (`local.InLaunch()` before every host_adapter verb).
- `Launch.Tools` is set by `Granted` and read by nobody in NP; the card asks for the field, N4a reads it.

## Spot-checks

- Cycle claim: `grep -rln factory/tools/host_adapter tools` -> `tools/rows/package.go`, `tools/context/context.go`; rows calls `hostadapter.HookTable`, `hostadapter.CheckProfile`. Holds.
- No host word in code: grep -i `claude|mcp|bash|playwright|codex|allowedtools|stream-json` over grant.go, launch.go, adapter.go -> one hit, the pre-existing `channels` list holding `"mcp"` (the positive control of the same grep); none in new code.
- No caller of the new API outside host_adapter: grep `hostadapter\.(Confirmed|Grant|GrantAsk|Command|...)` over factory -> empty; positive control: the same grep run inside host_adapter finds `.Call(` and `Command(` sites.
- Shipped argv, `tool_argv`, `deny_argv`, `tool_config_argv`, `resume_argv`, `result`, `hello`, `hello_wall_s`: read against the card, byte-equal. `env_drop` equals `git show eb9446b:measure/free-path/road/stages.py` lines of `Runner.env` (the four names).
- Free `launches.yaml` rows today: all four free stages carry [read, write, exec, web] (python read of both tables), so F1 is latent today, not live.
- `CheckArgs` grant branch traced: `--answer` missing, a free word, `none --tool-config x`, 4 arguments, an empty path -> refused; `grant`, `none`, `grant --tool-config <p>` -> pass.
- Line endings: `git ls-files --eol` -> i/lf w/lf on all touched files; the diff holds 0 CR, as the base.
- Rows walk checks no slots: grep `%(|slot` in rows/assignments.go, walk.go -> empty (positive control: the same grep finds `%(` in launch.go).

## Trail

- Read: CLAUDE.md, critic rules (dispatch), card NP and the amend's NP lines, brief 5 section 13 ruling 9; `git diff 6ca11173 beb3916c` all ten files; grant.go and launch.go whole; adapter.go `Checked`, `selected`, `synthetic`; project.go `adapter`; rows/free_stages.go `FreeStages`; local/store.go `ReadBounded`; local/package_data.go.
- Mechanical re-run (DoD), verbatim:

```
cd /home/user/wt/t-10379LOQ/factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/host_adapter/ ./cmd/factory/ ./tools/rows/
ok  	factory/tools/host_adapter	0.488s
ok  	factory/cmd/factory	0.641s
ok  	factory/tools/rows	0.571s
```

- Probe tree: `git clone /home/user/wt/t-10379LOQ /tmp/claude-0/s/381213511738/scratchpad/t-10379LOQ-1`, checkout beb3916c, `git status --porcelain` empty before and after every run. Runner `python3 -B forge/tools/mutate_once.py --root <clone> --package tools/host_adapter`, GOTOOLCHAIN=go1.26.12; each run's control passed green in the same tree first.
  - probe 1: target launch.go, `return append(env, l.Env...)` -> `return env`, test TestCall: control PASS 0.32s; mutant PASS 0.32s; `outcome: survived`.
  - probe 2: target grant.go, `g.ProfileSHA256 != hash || ` -> ``, test TestGrantFile: control PASS 0.02s; mutant PASS 0.02s; `outcome: survived`. (By reading: the only other row near it, the profile row of TestProbeConfirmsOnlyWithTheGrant, fails at `load` first, F3.)
  - probe 3: target grant.go, the `readGrant ... ok { return "", nil }` step of `grantAsk` removed, test TestGrantFile: control PASS 0.01s; mutant PASS 0.02s; `outcome: survived`.
- Builder's "five red-before probes all killed": no list attached, not re-derived.
