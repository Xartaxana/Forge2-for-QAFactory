# Review t-10377LOQ: wave 1 of the free stages plan -- NL, NJ, NC

Base 842021b. NL = w/t-10377LOQ at b5b09e82, NJ = w/t-10373LOQ at 1a2362ff, NC = w/t-10374LOQ at 42be8514. Cards: part B `## NL`, `## NJ`, `## NC` and Common; part C section 2 `**NL.**`, `**NC.**`; NP (part C section 3) read as the named consumer of NL's fields.

## Verdict lines

NL: blocker -- failure_class spec: the cards disagree on what `launch.result.type` and `resume_argv` hold. NL's code keeps the result-line value `result` as a code literal (`launch.go::resultWord`) and appends the session id after `resume_argv`. NP's shipped row (`type "result"`, `resume_argv ["--resume","%(session)s"]`) then gets an empty reply from every `Call` (measured) and a broken resume argv (F1, F2)
NJ: fit -- every card row and edge holds; the unknown rule matches part A section 6 ("largest cost per session ... `unknown` where none"); `apply` needs no case now (N1)
NC: fit_with_fixes -- the e-mail backstop misses non-ASCII addresses (F6, does not block)
tests: fit_with_fixes -- NL's rows for the old string launch and for `maybe` only check that a refusal happens. The card asks for the field and the three words to be named, so a mutant that drops the named message survives (F4). NJ and NC have a row per card behaviour, with no duplicates and within budget
one road: blocker -- `launch.go::resultWord` puts a host's stream word in code. A host whose result line carries another type value (Codex `exec --json` ends with `turn.completed`) cannot be described in data and needs a code change (F1). `subagents` is a data row with the default `unknown`, read by key (pass)
factory node: fit_with_fixes -- each commit carries `project differs:` and `free agent:`. All three write `free agent: S8F; node: ...` by key, and the Common section asks for S8F "carried whole in every code commit" (F7, does not block)
variety: fit -- an unreadable or absent profile gives `Confirmed` false and `Subagents` `unknown`; nothing halts; a cost of `unknown` stays `unknown`; Spend with no sessions gives `unknown`
architecture: fit_with_fixes -- the NL commit names AR-1 and "no harness or model in code", and F1 contradicts that claim. NJ keeps one writer (`appendEvent`). NC keeps one writer per collect file (`create`). Part A section 1 "Measurement and money: spend from the journal (E8), none -> unknown" holds
duplication and consistency: none found: grepped factory/ (non-test Go) for `ParseFloat|big.Rat|Decimal`, `mail`, `bufio.NewReader|ReadLine()|exec.Command(`. All three were empty; the positive control of the same shape (`strconv\.|regexp.MustCompile|func DecodeJSON`) hit 12 lines. NC reuses the one redactor (`s.RedactText`), the path resolver (`paths.Rel`, pulled out into `projectRel`, not copied) and the refusal builder `local.Usage`. NL's `chosen` combines the existing `envProfile` and `selected`; it is not a copy
code quality: fit_with_fixes -- `Launch.Command` lets the environment through unfiltered when every variable is in `env_drop` (F5). No function is over 60 lines or nested more than 3 levels (`Call` is about 50 lines); no dead branch
hygiene: fit -- LF on the base and on all three heads; no Cyrillic in the commits
class completeness: surface = the field forms NL defines against the rows NP ships. Walked: `argv` (plain list: matches), `result.reply/session/cost/duration_ms` (key names: match), `env_drop` (names: match), `result.type` (F1), `resume_argv` (F2), and the tool config (NP replaces it by its card: no finding). Surface = the cost text between NL and NJ: F3. Surface = the e-mail backstop: ASCII upper case is masked; a Cyrillic local part, an IDN domain and a dotless domain are not (F6)
probe: none -- no runner with `--root` in forge 2 (tool: none yet); empirics ran instead on `git archive` copies with one extra test file each, no product byte changed (Trail)

## Findings

F1 (NL, blocks; failure_class spec). In `launch.go::Launch.Call`, `m[l.Result.Type] != resultWord` reads `type` as the key name and fixes the value `"result"` in code. NP ships `result {type "result", reply "result", ...}`. Input: the stub's two result lines with NP's field object. Output: `reply="" session="" cost="unknown"`, so every launch would read as "returned nothing". The card says both "field names" (NL) and `type "result"` (NP), so this goes to the Lead. Two choices: (a) `result.type` holds the value and the line key `type` is the one code word, named as a door. This keeps NP's row as written and is the critic's recommendation. (b) Add a sixth field for the key. Executor: NL's fix round, or NP if the Lead moves it there. Either way, `resultWord` leaves the code.

F2 (NL, fix before NP; does not block NL's merge). `Launch.Command` appends the session id after `resume_argv`. NP's row is `["--resume","%(session)s"]`. With NL's code the argv becomes `... --resume %(session)s <id>`: the slot goes through as text and the id lands as a stray positional argument. The fix is to fill the `%(session)s` slot and append nothing, which keeps the "no resume_argv -> error" row. NP's `%(server)s` and `%(path)s` need the same filling, so one expander should serve all three (owner: NL now, or NP with the Lead's word).

F3 (NL, does not block). `launch.go::Launch.Cost` passes any string that `ParseFloat` accepts. Measured: `Infinity`, `NaN`, `1e3`, `0x1p-2` and `-0.3` come back unchanged. `Call` then reformats them as `+Inf`, `NaN` or `-0.3`. NJ's `validCost` refuses each of these, so the runner's `StageSession` fails. The card says "decimal or `unknown`". Fix: accept a finite value >= 0 and return `strconv.FormatFloat(v,'f',-1,64)`; anything else is `unknown`.

F4 (NL tests, does not block). In `launch_test.go::TestShippedAndFixtureProfiles`, the cases `"unknown: old"` and `"subagents":"maybe"` only check `err != nil`. Card NL tests: "refused naming the field", "refused naming `yes|no|unknown`". The messages are right today (empirics: "launch must be an object", "subagents must be one of yes|no|unknown"), but the generic `not a profile` branch would also pass the row. Fix: add a `strings.Contains` check on each message.

F5 (NL, does not block). `Launch.Command` builds `cmd.Env` by appending. If every name is dropped, `cmd.Env` stays nil, and `exec` then passes on the whole parent environment, including the dropped names. Fix: `cmd.Env = []string{}` before the loop.

F6 (NC, does not block). `collect.go::emailRe` is ASCII-only. Measured: `анна@почта.рф`, `anna@почта.рф` and `анна@acme.io` are written unmasked, while `ANNA@ACME.IO` comes out as `[masked]`. The card makes the regexp a backstop for an address the planner left in, and the project people write Russian. Fix: `[\p{L}\p{N}._%+-]+@[\p{L}\p{N}-]+(\.[\p{L}\p{N}-]+)+`, plus one test row with a Cyrillic address.

F7 (all three, does not block). The commits write `free agent: S8F; ...`. Common: "S8F ... carried whole in every code commit". Fix: quote S8F in full in the commit message, or in the NX squash message if the Lead rules so.

## Builder forks and questions

- NJ `commands.go::apply` with no case for `stage_session`: confirmed by tracing. The default returns the request's state, and `projectRequests` moves `last`, so the ticket's date and its place in `OpenTickets` (sorted by last activity) follow the latest stage session. A stage running is activity on the request, so nothing reads wrong: it is not needed now. If the Lead wants the date to track filing only, the change is `case "stage_session": return nil` in `commands.go::apply` with one row. No card owns `commands.go`, so it would be an NJ widening.
- NJ unknown rule (largest known cost per session): fits part A section 6 and the card's "any `unknown` session". Measured: `[a 0.3, a unknown]` gives `0.3`, a lower bound shown as a number. That is the rule as specified, not a builder defect. An empty session is refused (measured), which leads to seam S2.
- NL resume argv: F2. NL toolConfig as one argument: fine for now; NP replaces it with `tool_config_argv` by its own card. `Confirmed` only for status `confirmed` with argv: safe, and the shipped rows stay false. A stdout line over 1 MiB is skipped: safe, because the launch then counts as "returned nothing" and is never a pass. Exit status ignored: fine, because the gates read the record files, not the reply. Old string launch refused and named: fine (F4 for its row). Receipts re-register: stated in the commit.
- NC doubt path printed to `out`: fine, the same as `path` (`finish`). E-mail mask as a backstop: F6.
- NJ's `git stash`: `git stash list` is empty, the tree is clean, and the diff from 842021b touches only `journal.go` and `journal_test.go`. The tree is right.

## Seam notes (for the next writers)

S1 (NP, on NL): `Confirmed` gains a third return value. `Launch.valid` accepts a shipped `confirmed` with an argv until NP's `load` refusal lands. `Call` returns the raw `Start` error until NP's `ErrHostLaunch`. `Process.Kill` kills only the direct child, so harness grandchildren (MCP servers) outlive the cap. The pipe is closed, so the read does not hang.
S2 (N4a, on NL and NJ): with no result line, `Result.Session` is empty, and `StageSession` refuses an empty session. N4a must state how such a launch's spend is recorded; otherwise `Spend` returns a number without it.
S3 (NS, on NC): `Path` normalises the caller's `Steps` in place and does not record the path end (that stays in `finish`).
S4 (spec): part A section 6 sums spend "per request and ticket", and NJ builds per request only. No card names who sums per ticket.

## Spot-checks

- NL commit's arm 2 quote: matches `forge/specs/20261216-free-stages-n7e.md` "Arm 2" ("stages and the record kept: 3 of 3", "all three seeded defects caught by the key: 3 of 3", "`claude-code subagents: yes` (NL) rests on arm 2").
- No other reader of the old string `launch` was found. The grep for `.Launch\b|"launch"` in factory/ found only adapter.go and launch.go (control: the hit on `hook-points.yaml` `"id":"launch"`). The `launch` keys in Python files are the seeded spec's own `launch` key and are not host profiles.
- `safeSession` refuses `""` and `unknown` for every kind, `stage_session` included (read in `journal.go::safeSession`; measured).

## Trail

Read: CLAUDE.md, `.claude/agents/critic.md`, part B Common, `## NL` to `## NC`, part C section 2 deltas, NP, build order; part A section 1 invariants and section 6; n7e "Arm 2"; diffs `git diff 842021b HEAD` in the three trees; `adapter.go` (`load`, `selected`, `envProfile`, `state`, `Status`, `Proven`, `profileArg`); `launch.go`, `launch_test.go`; `journal.go` (`read`, `safeSession`, `safeEvent`, `appendEvent`), `commands.go` (`apply`, `projectRequests`, `tickets`, `OpenTickets`, `printRequests`); `collect.go` (`Path`, `doubt`, `create`, `finish`, `normalize`); `local/store.go::Check`, `RedactText`.

Mechanical layer (GOTOOLCHAIN=go1.26.12, `-count=1`):
```
t-10377LOQ: ok  	factory/tools/host_adapter	0.407s
            ok  	factory/cmd/factory	0.696s
t-10373LOQ: ok  	factory/tools/journal	3.072s
t-10374LOQ: ok  	factory/tools/collect	0.138s
status: all three trees clean; heads b5b09e82, 1a2362ff, 42be8514; git stash list: 0
```
Empirics (scratchpad/t-10377LOQ-1/{nl,nj,nc}, `git archive HEAD factory` plus `zz_critic_test.go`, `go test -run TestCriticEmpirics -v`):
```
NP data: reply="" session="" cost="unknown" dur=0 err=<nil>
Cost("Infinity") = "Infinity" / Cost("NaN") = "NaN" / Cost("1e3") = "1e3" / Cost("0x1p-2") = "0x1p-2" / Cost("-0.3") = "-0.3"
load("unknown: old") = ... data/hosts/fixture-one.yaml: launch must be an object; ...
load(... "subagents":"maybe") = ... subagents must be one of yes|no|unknown; ...
known then unknown: "0.3"   unknown then known: "0.9"   tiny: "0.000001"
empty session: refused: check the session identity and event fields before recording
"write to анна@почта.рф" -> {... "request_masked":"write to анна@почта.рф"}
"write to ANNA@ACME.IO" -> {... "request_masked":"write to [masked]"}
"write to анна@acme.io" -> {... "request_masked":"write to анна@acme.io"}
```
