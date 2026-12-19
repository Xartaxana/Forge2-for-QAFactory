# Re-review t-10379LOQ -- card NP fix round 1, diff beb3916c..2f754f4a

Critic, 16.12.2026. Probe tree: clone /tmp/claude-0/s/381213511738/scratchpad/t-10379LOQ-4 at 2f754f4a. Earlier verdict: `forge/specs/reviews/20261216-t-10379LOQ-free-np-launch-review.md` (blocker, F1-F4). Spec: card NP in `forge/specs/20261216-free-stages-plan-amend.md` (part C), plan-nodes NL `Call`.

## Verdict lines

- F1: fixed -- `part_grant` holds `%(tools)s`; `grantAsk` fills it through `expand` from `ToolArgv[t].Says` in `freeTools` order (grant.go:106-118); a fixture row with another `web` says reads it back; the data-joint row now also refuses a left slot. One addition beyond the prescription: `cmp.Or(says, t)` (F12).
- F2: fixed -- TestGrantedArgv passes `NP_FIELD=1` through `Granted` and reads it last in `cmd.Env`; probe 1 killed.
- F3: fixed -- TestGrantFile row "another profile sha" (64 zeros); the vacuous `Replace(...,0)` row replaced by a valid profile edit after a restored confirmed receipt, expecting `Grant` false naming "this profile" and `GrantAsk` non-empty; probe 2 killed.
- F4: fixed -- after `grant --answer grant` and `--answer none`, `GrantAsk` is ""; probe 3 killed.
- F5: fixed as prescribed -- `granted` set only in `Granted` (launch.go:237), `Command` refuses without it (launch.go:289-291), `probeLaunch` goes through `Granted`; TestCall row "launch without a grant". The prescription itself leaves the Record side open (F10).
- F6: fixed -- `checkedReceipt` is the one read for `Checked` and `Confirmed`; `readReceipt` gone; `selected` and `state` stay as before.
- F7: not this round (L-478LOQ / NP-R1). Addition to that node: `grantAsk` now renders an `assignments.yaml` row with `expand`, beside `rows/brief.go::RenderBrief` (the rows' slot renderer, no production caller today); same cycle reason, same node.
- F8: fixed -- codex `why == "profile has no launch"`.
- F9: not this round (NX squash). The squash text also names AR-5 and AR-1 for the fix commit, whose message names no AR-n.
- builder deviation (hello launch passes `Granted(g, nil, nil)`, the grant's ToolConfig not passed): `Granted(g, nil, nil)` right; "ToolConfig not passed" not right as built -- it holds only for a config stored relative (F11).
- tests: fit -- 3 of 3 probe mutants on F2-F4 killed; no duplicate row; `stub()` and the two literal launches now go through `granted()`, so NL's TestCall rows keep their behaviour; no row on the hello argv with a tool config (F11).
- one road: fit -- the shared row holds a slot, each profile's `says` fills it; no host word in the new code.
- factory node: not this round (F9).
- VARIETY: fit_with_fixes -- an empty free-tool list renders "these tools: ." and records `[]` alike; a tool word without `says` shows the bare word (F12); nothing halts.
- architecture: fit -- AR-5 kept (receipt never stands for the grant; `Confirmed` order unchanged); `host-probe.json` back to three readers (`selected`, `checkedReceipt`, `state`).
- duplication and consistency: fit -- `readReceipt` removed; the `no()` reuse in `probeLaunch` as asked; `expand` vs `RenderBrief` goes to F7's node (grep: `slotRef|RenderBrief(` over factory, one definition, no non-test caller).
- code quality: fit -- `grantAsk` 34 lines, depth 3; `probeLaunch` 48 lines; the `err` from `Granted(g, nil, nil)` in probeLaunch is unreachable today (Answer checked above) but is Go's error idiom, not a dead branch; `tools, err :=` shadows the loop's `err` harmlessly.
- class completeness: walked every setter of `granted` and every `Launch{`/`Record{` literal outside tests (grep below), every `Call`/`Command`/`Granted` caller (probeLaunch alone), the receipt's readers, the readers of `part_grant` and `%(tools)s` (assignments.yaml, grant.go, amend-rows.txt id list, specs), and the surfaces of the new text: empty tool list, a `says` holding `%(`, a tool with no row.
- probe: 3 runs through `forge/tools/mutate_once.py --root` on the clone, 3 killed (trail).
- final verdict: fit_with_fixes -- 0 blocking findings; fixes F10, F11, F12 before merge.

## Findings

F10 (fix before merge, not blocking; F5's class). `Granted` (launch.go:233-237) trusts any `Record` with `Answer: "grant"`, and `Record` is exported with exported fields: a caller outside the package writes `l.Granted(hostadapter.Record{Answer: "grant", Tools: tools}, tools, env)` and gets a launch `Command` accepts, with no `launch-grant.json` read. The `granted` flag now proves "went through Granted", not "the person's file stands"; "nothing launches without the person's grant" still rests on caller discipline for the Record. The Launch side is closed: no literal outside the package can set `granted`, and `p.Launch` or `Confirmed`'s result carries false (grep below). Fix: `Record` gains an unexported field set only by `readGrant` on its ok path (grant.go:73-75); `Granted` refuses a Record without it with the existing "no grant from the person"; the test helper `granted()` sets it in-package; one row: `Granted(Record{Answer: "grant"}, nil, nil)` from a literal errs.

F11 (fix before merge, not blocking). The hello launch passes the grant whole (adapter.go:445), and `Granted` keeps `g.ToolConfig` when the file still hashes (launch.go:239-249, 274-277). Trace: `grant --answer grant --tool-config /home/u/mcp.json` (outside the project, so `readToolConfig` stores it absolute, grant.go:226-229) -> `probe` -> `Granted(g, nil, nil)` -> `IsAbs` true, `readCapped` reads it, sum equal -> `extra` = deny_argv + `--mcp-config /home/u/mcp.json`: the person's MCP servers start for a hello the card runs "no tools". The same config inside the project is stored relative, resolved against the new empty `probe/<stamp>/`, fails to read, and is dropped with the false reason "the browser config changed since the grant". So the builder's "ToolConfig not passed" holds for one storage form only. Fix: in probeLaunch pass `h := g; h.ToolConfig = ""` to `Granted` (the config branch is skipped, servers feed no tool when tools are nil); a row in TestProbeConfirmsOnlyWithTheGrant: grant with an absolute `--tool-config`, probe, the stub's call line holds no `--mcp-config`.

F12 (fix before merge, not blocking). `cmp.Or(p.Launch.ToolArgv[t].Says, t)` (grant.go:115) is logic beyond F1's prescription: a `tool_argv` row with no `says`, which `Launch.valid()` (launch.go:115-125) lets through, puts the bare tool word into the consent text without a word to anyone. Code judges data shape: `valid()` refuses a `tool_argv` row with an empty `says` (a profile defect at load, named); the fallback then serves only a free tool word the profile has no row for, which `Granted` already refuses at launch ("tool X has no argv in the profile") -- keep it for that case and say so in the comment.

## Seam and class notes

- A Launch copied after `Granted` keeps `granted = true` by design; reuse of an old copy after the person changes her answer is guarded only by N4a's per-launch `Grant` re-read (earlier seam note stands).
- `part_grant` now carries `%(tools)s`; any later renderer of all `assignments.yaml` rows (e.g. through `RenderBrief`, which errs on an unfilled slot) must pass `tools` or skip the row. Correction to my earlier spot-check: its grep for slot handling in rows covered assignments.go and walk.go only and missed `rows/brief.go::RenderBrief`; it has no production caller, so the earlier conclusion (no rows change) holds.

## Spot-checks

- Setters of `granted`: grep `granted` in launch.go -> the field, `Granted`'s assignment, `Command`'s check. Literals outside tests: grep `Launch\{` -> only zero values `Launch{}` (launch.go:147, 235, 253, 257); grep `Record\{` -> readGrant's `no`, Grant's error, grantCmd's record. Positive control: the same `Record\{` grep found grantCmd's literal (grant.go:180).
- Callers of `Call|Command|Granted` outside tests: adapter.go:445 and 449 and launch.go:339 only; positive control: the same grep over host_adapter tests counts 19.
- Readers of `host-probe.json`: adapter.go:204 (`selected`), 332 (`checkedReceipt`), 461 (`state`), one writer 406.
- Readers of the old consent sentence: grep "browser tools of the config" -> claude-code.yaml `says` and specs only; no test pins the old row text.
- Line endings: `git ls-files --eol` i/lf w/lf on all five files; 0 CR in the diff.

## Trail

- Read: dispatch; earlier verdict whole; `git diff beb3916c 2f754f4a` whole (5 files); at 2f754f4a grant.go 25-231, launch.go 60-340, adapter.go 395-460; claude-code.yaml launch object; amend card NP lines on hello, `Granted`, probe (grep `hello`); rows/brief.go 21-53 via grep.
- Control (DoD), clone at 2f754f4a, `git status --porcelain` empty before:

```
cd factory && GOTOOLCHAIN=go1.26.12 go test -count=1 ./tools/host_adapter/
ok  	factory/tools/host_adapter	0.465s
```

- Probes: `python3 -B forge/tools/mutate_once.py --root /tmp/claude-0/s/381213511738/scratchpad/t-10379LOQ-4 --package tools/host_adapter`, GOTOOLCHAIN=go1.26.12; `git status --porcelain` empty after each.
  - probe 1 (F2): launch.go `return append(env, l.Env...)` -> `return env`, test TestGrantedArgv: control PASS; mutant `launch_test.go:353: launch field not in the process env`; `outcome: killed`.
  - probe 2 (F3): grant.go `g.ProfileSHA256 != hash || ` -> ``, test TestGrantFile: control PASS; mutant `launch_test.go:432: another profile sha: {... ProfileSHA256:0000...0000 ...} true`; `outcome: killed`.
  - probe 3 (F4): grant.go `if _, ok := readGrant(s, p, hash); ok {` -> `... ok && false {`, test TestGrantFile: control PASS; mutant `launch_test.go:457: asked after grant: "The factory can start ..."` and `asked after none`; `outcome: killed`.
- F5's row not probed (cap 3); by reading, without the `!l.granted` check `Call` would exec "x" and fail with ErrHostLaunch, whose text lacks "no grant", so the row would fail.
- F11 traced by reading (no tree edit outside the runner): grant.go:201-230, launch.go:233-279, adapter.go:440-449.
