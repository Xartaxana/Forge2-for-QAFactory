# Part PF-B of the hook slice: the hook in the registered form, the harness check and its bound, the request text, E2 (t-10617LOQ, r5 part B)

designer: forge/specs/20261219-free-road-safety-hook-profile-b-draft.md (this part, new in r5; split from r4's profile part on review t-10614LOQ's `decomposable:`; part A, PF1-PF3, is forge/specs/20261219-free-road-safety-hook-profile-draft.md, rewritten in parallel by t-10616LOQ; both with the main file forge/specs/20261219-free-road-safety-hook-draft.md; Lead acceptance before any dispatch uses it)
card: L-343JGZ (release set, W-661LOQ); C4-13's Go first-release slice, as part A says.
manifest-skip: owns -- the brief's `owns:` line is `(none; the handoff file only)`.
manifest-skip: carry L-343JGZ -- `skipped: draft revision` in the brief.

## Revision r5 (part B; section 1 new, so the whole part is written new; r4's PF4-PF6 and E2 text is in git at HEAD)
- review 4 -> refusal in the form recorded at N3; record unreadable: F-B1 -> PF4, S35.
- review 5 -> bound B1-B8; caps in launches.yaml `probe` rows (D1); figures E2 (20), estimate until then -> PF5, E2, 4.
- review 6 (PF5, E2) -> detection by drafted names only (ii); receipt variable unset -> `elsewhere` -> PF5, E2 (19).
- review 14 -> `HarnessCheck` exported, 2 callers, case-proof Grep; steps by id; one order line -> PF5, 2.
- review 15 -> outcome table; `env -u` door; E2 (21), (22) -> PF5, E2.
- review 3 (Lead) -> F-P2 (b) per call in the hook -> PF4 (D6); the rest is part A's.
- review 10 -> the echo and its read -> PF4 (D2). W-666LOQ -> F-B2. W-667LOQ -> PF5 table.
- own -> r4 PF4 test (1) walked `check` (PF5's): walks `probe` (CB3) -> PF4.

## 0. Interface with part A (the Lead's, quoted; both drafts state it the same way)
- (i) probe caps live in a launches.yaml row of kind probe, never in a draft; the hello text is a package row in assignments.yaml beside host_probe; a draft carrying hello or hello_wall_s is refused (part A, PF1/PF2).
- (ii) session_id_from: any `[A-Z][A-Z0-9_]{0,63}` name outside the secret-name rows; journal and compare only its sha256 prefix (part A, PF1); part B uses the same rule for detection (PF5) and E2 row 19.
- (iii) probe steps are named by id, never by letter. (iv) the receipt parts have one writer, PF2/PF3 (part A); dashboard draft-b N1b reads the receipt. (v) the hook refuses in the form registered at N3, recorded in the registration record (part B, PF4). (vi) the time and cost bound is part B's (PF5). (vii) order: PF1, PF2, PF3, PF4, then addresses T2/T3, then PF5, PF6 (section 2).
- Part B's demands on part A (checked at acceptance):
  - D1 one `probe` row per paid launch of the check: the hello and N4's hook-point launch (F-B3); rows/walk_data.go admits kind `probe` (today it refuses an unknown stage and a row without an assignment: CB9).
  - D2 PF2's session proof stands without the hook echo (review 10); PF4 adds the echo and its read.
  - D3 PF3's transcript walk has an entry cap (review 5 vi); section 4 names it.
  - D4 step ids: part B names N4's steps by what they do ("the off-list write step") until part A's id table (in `host_probe`, PF2's owns) exists; then the builder uses the ids.
  - D5 PF1's `active` keeps its signature; PF5 replaces its body (detection).
  - D6 F-P2 (b)'s per-call refusal is PF4's hook line; part A carries the fork text and its price only.
  - D7 `probe` (the receipt's writer) records `took_s` and `cost` of the run; PF5 adds that write inside the one writer.

## 1. Frame (narrows part A's section 1 and the main file's section 1)

### 1.1 Owner's words held (forge/owner-words.yaml, kind `word`, status read: open each)
- W-664LOQ: "Онбординг повторять нельзя, но новый профиль харнеса запустить нужно ... либо придумываем отдельную команду которая будет оценивать новый харнес" (open: a new harness on an onboarded project gets its profile without re-onboarding).
- W-666LOQ, on F-P6 (b): "Да если это не будет долго" (open: "PF5 ... with a time and cost bound measured in E2").
- W-667LOQ, on F-P1: "L-519LOQ делаем до релиза" (open: L-519LOQ in the release milestone; F-P1 (a)).
- Held as part A says: W-113, W-114, W-546PKP, W-523PKP, W-619LOQ, W-652LOQ, W-662LOQ, W-663LOQ.

### 1.2 Goal of part B
The hook refuses on every harness in the form that harness reads, fixed when she registered it; the harness check is its own step, run by the factory where her chat starts or continues work and by the session on call, bounded in launches, time and cost, never inside a launch, said before it pays; the session's request text tells it how to draft. Code names no harness (AR-1).

### 1.3 Invariants touched (main 1.4, part A, factory/RULES.md) and the check each demands (in each node's DoD)
- One action, one way: one verdict writer (hook.go), one registration reader (`readRegistration`), one version read (`harnessVersion`), one copy|real decision (`local.CopyRoot`, S34), one check function (`HarnessCheck`); checks: Grep `os\.Exit\(2\)|return 2` in tools/hook outside the writer 0; Grep `\.version\(\)` non-test in host_adapter: `harnessVersion` only (control `Confirmed\(`); Grep `FACTORY_SAFE_COPY` non-test in factory/tools, factory/cmd: local only (control `FACTORY_TRUST_SHA256`); Grep `[Hh]arnessCheck\(` callers 2.
- Universality: a harness no package file names walks end to end (PF4 test (1)); an unknown form -> `unknown`, said, the copy; `python3.12 -B forge/tools/universality.py`.
- Every config key has a default: the check reads and writes no knowledge or onboarding row; Grep `knowledge\.` in the check's code 0 (control free/record.go).
- Continuity: each field read has a producer: `hook_forms` <- N3's register (PF4); `took_s`, `cost` <- `probe` (D7); `probe/version.json` <- `harnessVersion`; `probe/auto-<key>.json` <- `HarnessCheck`.
- Refusals and doors (P13, P15): each refusal of PF4 and PF5 names a door; a test walks each.
- A ban is never a dead end: a redraft refuses bound calls only (P25); the nested and elsewhere doors name a command that works.
- A validator writes nothing: the hook writes stderr or stdout per form, no file; `HarnessCheck` writes only its two caches.
- Measurement and money (RULES): a cache keyed by what it measured and said when used (S27); an unknown cost prints `unknown`.

### 1.4 Owners and classes of the checks added or altered
- data, safety: the hook's refusal in the registered form (PF4); F-P2 (b)'s per-call refusal of an unproved drafted kind on a Real store (PF4); the redraft refusal.
- data, xref: the record's `profile_sha256` against the draft (PF4); the echo hash against the step file and the stream (PF4); the receipt key against now (PF5).
- data, presence: a drafted variable set (detection), a receipt, her answers, the auto-run marker (PF5).
- judgment (the session, AR-2; accepted by code's probe, a tier above): the drafted forms and kinds; intent (her): grant and registration, asked once per profile sha (C16 of part A).

### 1.5 Direction of error, adversarial inputs (gate roles: the hook's form choice, detection, `HarnessCheck`, `harnessVersion`, `CopyRoot`)
- Direction: the hook refuses in the registered form when the draft moved or cannot be read; a broken record -> `verdict_default` and the record door (F-B1 residual); detection with no drafted variable set -> `elsewhere`, said, a Real start refused, never a silent old profile; two set -> refused; a stale receipt -> at most one automatic run per key, else said; a cache that cannot be read -> the process runs (never "unchanged").
- Adversarial: a redraft from json to `exit 2` during an open request; a profile truncated mid-request; the record deleted by an indirect write (F1 residual); a draft naming a variable another harness also sets; an outer harness's variable inherited by a harness started in its exec tool (main N1b edges: nested `claude -p` is F1's residual); a harness binary replaced during a launch; `version.json` forged (F1, F8 L-520LOQ); `hello_wall_s: 86400` (refused, part A); a session that never runs `check`; arm.py's sessions; a drafted `Task` or web tool labelled `read` on a Real store; a JSON template whose reason holds `"`, `\`, a newline or U+2028.

### 1.6 Variety walk (frame spec section 1 axes)
- axis 8: held by role and proof -- forms and kinds drafted, proved or refused per call on a Real store; detection by the drafted variable only; unknown -> copy, said.
- axis 13: held by key -- onboarding never repeated (W-652LOQ); the check is its own step.
- axis 9 (stops): held by table -- comparison|night never probe (C0-4), say "harness unchecked".
- axes 1, 2, 3, 4, 5, 6, 7, 10, 11, 12: variety: none -- not read by PF4-PF6.
- narrows: a harness with no session variable cannot be told from an operator terminal (said in the door); a harness with hooks and no headless launch stays on the copy until L-519LOQ (F-P1 a); drafted read tools on a Real store cost a refused turn each (F-P2 b).

### 1.7 Contradictions (reported; CB = part B)
- CB1 The addresses draft's order line (N4, then T1 -> T2 -> T3, then PF2 ...) and its seam "PF4 rewrites the payload read in hook.go after T2" against (vii): T2/T3 land after PF4 and read the payload through PF4's decode (`hostadapter.Event`). The Lead edits the addresses draft.
- CB2 T3's steps "(f)-(h)" by letter against (iii). The Lead edits the addresses draft.
- CB3 r4 PF4 test (1) walked `check`, a PF5 command, while PF4 lands first: it walks `probe`.
- CB4 r4 1.5 "`harnessCheck(` callers: adapter.go `check` and project.go `prepare`" against review 5 (iii), (iv): `prepare` runs on every command, launches included; the check runs at the three road-reading sites instead (PF5).
- CB5 W-664LOQ "before any project work" against B4 "never under a launch field": project work inside a launch is never checked; its chat start and continuation are.
- CB6 (v) "recorded in the registration record" against an unreadable record: F-B1.
- CB7 r4 PF5 "a set variable no draft names -> an undrafted harness" against (ii): a session variable cannot be told by its name; replaced by `elsewhere`.
- CB8 F-P2 (b) "on a Real store" against N1b-2's opener ("Skipped: ... `FACTORY_SAFE_COPY`"): the hook needs the copy|real decision; S34 extracts the one decision.
- CB9 rows/walk_data.go refuses a launches.yaml row whose stage is unknown or has no assignment, so a `probe` row needs the walker's change (D1, part A).
- CB10 N4's DoD control "Grep `FACTORY_SAFE_COPY` in tools/free 0 (control project.go)": after S34 the control is tools/local.

## 2. Nodes
Order (one serial line across the hook slice, its parts and the addresses draft; shared: adapter.go, hook.go, hook-points.yaml, assignments.yaml, free.go, next.go, project.go): E2 (the Lead) first; N1a -> N2 -> N1b-1 -> PF1 -> N1b-2 -> N3 -> N4 -> T1 -> PF2 -> PF3 -> PF4 -> T2 -> T3 -> PF5 -> PF6; NH before N4; PF3 also after draft-b's transcript reader (its N1, review 12); PF6 also after E2's file; O2 after T3 and N1c; O1 after O2 and N1c; L-519LOQ (F7, release set by W-667LOQ) its own card after N4; E3, M1 any time. One narrow `go test` per node; full sets on CI (go-test, go-windows).

### E2 Measurement: drafting unaided, session variables, the check's time and cost (the Lead, Bash; no code)
- Output: `measure/runs/phase4/free-path/safety/e2-profile.md`, one row per property: answer, command, trimmed output (E0's form); a value of a session variable never printed (sha256 prefix only), a variable matching a secret-name row named by row id, never by name.
- (14)-(18): as r4 (git HEAD).
- (19) (review 6) Per harness at hand, two sessions: env names of the exec tool minus the operator terminal's; names whose value differs between the sessions are the candidates; no suffix filter.
- (20) (review 5) 5 runs each: wall s and cost of the hello and of N4's hook-point launch (T3's steps in); `version_argv` wall cold and warm; `factory host_adapter check` on a current receipt, 100 runs: wall, and no child process (`strace -f -e trace=execve`; another OS `unknown`); (14)'s minutes and tokens. Feeds D1's figures, F-B2, B6.
- (21) (review 7) Does the hello, no tools granted, read a file?
- (22) (review 3) Is `tools_flag` enforced: a launch with no tools told to write and run a command -> both refused by the host?
- (23) (F-P2 b) Read-tool calls per stage in one recorded free request (transcript count): the turns (b) refuses on a drafted profile.
- Waits on it: PF6 on (14)-(16), (19); the probe rows' figures and F-B2 on (20); F-P3 (b) on (17); part A's entry rule on (18), (21).

### PF4 The hook speaks the registered form; the any-harness road end to end
- owns: `factory/tools/hook/hook.go` (the one verdict writer `refuse(form, lines)`; the payload read in the recorded form; the redraft and unreadable-profile rules below; F-P2 (b); on a `FACTORY_KIND=probe` refusal the line `session-sha <16 hex>` = sha256 prefix of the payload's session field), `hook_test.go`, `factory/cmd/factory/hook_test.go`, `factory/cmd/factory/anyharness_test.go` (new: the stub harness), `factory/tools/host_adapter/register.go` (the record gains `hook_forms` {payload form, verdict form with its code, stream and template, the session field path}, copied from the profile at `--option write`; `readRegistration` exported for the hook), `factory/tools/host_adapter/adapter.go` (decode of `hook.payload`, `hook.verdict` against the rows; a template without exactly one `%(reason)s` or not JSON after a sample substitution refused at decode, field named; `probe`'s session part also requires the echo equal when a `write` record stands, D2), `adapter_test.go`, `factory/tools/local/store.go` (`CopyRoot(project string) (bool, error)`: the one copy|real decision, S34), `factory/cmd/factory/project.go` (`openStore` calls `CopyRoot`), `project_test.go`, `factory/data/hook-points.yaml` (`verdict_forms`: `exit` {code, stream} and `json` {code, stream, template}; `payload_forms`: `stdin_json`; `verdict_default`: exit 2, stderr; `drafted_kinds`: `write`, `exec`, `spawn`, `refused`).
- The hook's order, each step one function:
  - (1) record: `readRegistration`; absent or unreadable -> refuse every call (bound or not, as every unreadable input in N1b-2) in `verdict_default`, door "the factory's registration record is missing or broken: `factory host_adapter register --print`, then answer its question again" (F-B1).
  - (2) profile `--profile <id>` unreadable, `unknown:` or no `hook` object -> refuse every call in the recorded form with N1b-2's unreadable-input door.
  - (3) the draft's sha256 differs from the record's `profile_sha256` -> the payload read with the recorded form and session field; a bound call refused in the recorded form, door "the harness profile changed since it was registered: `factory host_adapter register --print`, then `factory host_adapter probe`"; an unbound call exit 0 silent (P25).
  - (4) else the profile's forms, which equal the recorded ones.
  - (5) F-P2 (b) (the Lead's call on review 3): profile origin `drafted` and `CopyRoot` false (a Real store) and the call's tool kind outside `drafted_kinds` (or `web` while T4 has not proved it) -> refused per call, door "this harness's profile was drafted here and no probe shows what <tool> does: use a tool of a proved kind (<names of write, exec, spawn tools>), or work on the approved copy". Samples and the copy: as today (F-P2 a).
- The verdict writer: `exit` -> its stream gets the lines, exit its code; `json` -> the template with `%(reason)s` replaced by the JSON encoding of the lines (S32) on its stream, exit its code; a form outside the rows -> `unknown` at decode: no hook served, `register` prints only, the copy, said.
- The stub harness: as r4 (test binary re-run by env; `zeta-host`, `.zeta/hooks.json`, payload `{"ev","sid","call":{"kind":"put_file","args":{"target","body"}}}`, refusal stdout `{"block":true,"why":..}` exit 0, exit 2 ignored, `ZETA_SESSION_ID`, root `$ZETA_DIR` / `%ZETA_DIR%`).
- edges: redraft during a request -> (3); profile deleted -> (2); a well-formed record of another sha -> (3), the register door; `leave` -> no hook runs; an empty reason -> the head alone, valid JSON; comparison|night -> as N1b-2.
- test (strongest first; the brief's rows first):
  - (1) redraft json -> `exit 2`, a request open: a bound stub call refused in the registered form (stdout JSON, exit 0) with the redraft door; unbound -> exit 0, no output; the door walked -> refused in the new form;
  - (2) profile truncated, deleted or `unknown:` -> refused in the registered form; record deleted -> `verdict_default`, record door; record at 1 MiB read, one byte beyond -> record door;
  - (3) the stub end to end, the package's samples removed: draft file -> `profile set` -> `register --option write` -> grant -> `probe --profile zeta-host` -> launch, usage, session (echo), hook points PROVED -> `free start` on a Real store runs;
  - (4) F-P2 (b): a drafted `Task` labelled `read` on a Real store refused per call, its door's tool runs; on the copy as today; a sample's `Read` allowed;
  - (5) `hook: "unknown: none found"` -> UNPROVEN, Real `free start` refused with the copy door, said once; the copy runs;
  - (6) a wrong draft (`exit 2` where the stub reads stdout; `target` named `path`) -> UNPROVEN -> the copy door;
  - (7) echo: a probe refusal carries `session-sha` equal to the payload's prefix, others none; unequal -> session UNPROVEN naming the variable; `leave` -> PF2's proof alone;
  - (8) writer: a reason with `"`, `\`, newline, U+2028, non-ASCII decodes on the stub; a template with no slot or two refused at `profile set`.
- red-before: (1), (2) against N1b-2's fixed exit-2 verdict (the stub sees no refusal); (4) on base a drafted `read` tool passes; (7) on base no echo.
- project differs: payload and verdict forms -> rows plus drafted parameters, another form -> `unknown`, copy, said; tool kinds -> drafted rows, judged per call on a Real store; OS: the stub and its root per OS on go-windows; record and stub forms: n/a -- package-internal and test-internal.
- free agent: no -- a free agent has no fence on any harness; the factory fences each harness in the form it registered there.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/ ./tools/local/ ./cmd/factory/` green; `python3.12 -B forge/tools/universality.py` (the stub names no harness); `python3.12 -B forge/tools/go_checks.py crap`; `python3.12 -B forge/tools/go_checks.py cognitive`; Grep `os\.Exit\(2\)|return 2` in tools/hook 0 outside the writer (control: the writer); Grep `FACTORY_SAFE_COPY` non-test: tools/local only (control `FACTORY_TRUST_SHA256`); each door walked.
- estimate: code about 200 nonblank lines (hook 110, register 25, adapter 35, local and project 30); tests about 320.

### PF5 The harness check: one function, run where her chat starts or continues work, callable, bounded (W-664LOQ, W-666LOQ)
- owns: `factory/tools/host_adapter/adapter.go` (`check` subcommand, `Usage`; exported `HarnessCheck(s, mode) (Result, error)`, mode `run|say`; `active` by detection (D5); the probe-door text names `check`; `probe` writes `took_s`, `cost` (D7) and counts its launches (B1)), `launch.go` (`harnessVersion(s, l)`, the one cached version read, called by `Confirmed`, `probeLaunch` (fresh), the check, `Guarded`), `adapter_test.go`, `launch_test.go`, `factory/tools/free/road.go` (`roadOpen(s, road, mode)` calls `harnessGate` first; `harnessGate` calls `HarnessCheck`), `road_test.go`, `free.go` (`startLocked`'s and `resume`'s `roadOpen` lines: the mode), `next.go` (`next`'s line), `factory/cmd/factory/project_test.go` (the end-to-end rows), `factory/data/hook-points.yaml` (top-level `harness_check` {`max_paid_launches`: 2, `auto_wall_s`: 360, `figures`: "estimate, not verified: E2 row 20"}), `factory/data/assignments.yaml` (`lines`: each state's sentence and door; `unset_door` per OS, S30).
- Detection (`active`; AR-1, no harness name; (ii)): for each draft in id order, `os.LookupEnv` of its `session_id_from` (a name `profile set` already checked); the value never read here.
  - one set -> that draft;
  - two or more -> `nested`: refused naming the ids and variables, each door `env -u <OTHER_VAR> <harness argv[0]>` (S30);
  - none, a receipt -> its profile, state `elsewhere` when that profile names a variable; a profile naming none -> its profile, said once "<id> names no session variable: the check cannot tell which harness runs here";
  - none, no receipt -> the only draft, else `undrafted`.
- `HarnessCheck`, in order, each state said once (S29): under a launch field -> returns at once, no read, no process (B4); `nested`; `undrafted` -> "draft its profile (START.md's harness check), then `factory host_adapter profile set --file <f>`"; `elsewhere`; `unanswered` -> her question printed (once per profile sha); `stale` (receipt absent or a key part moved) -> mode `run`, live, no marker, within the ceiling: cost said, marker written, `probe` runs, then its result's state; else the door "`factory host_adapter check` (about <took_s> s, <cost> last time here)"; `tried` -> "the check failed here at <at>: <why>; fix the draft (`profile set`), then `check`"; `unproven` -> each fallback said; `current` -> nothing.
- `factory host_adapter check`: `HarnessCheck(s, run)`, printing state and next step; an explicit call runs past a marker (B5 bounds the automatic run only), cost said first; refused under a launch field (as every `adapter` command).
- The bound (W-666LOQ; review 5; the Lead adopted the critic's proposal; figures from E2 (20)):
  - B1 at most `max_paid_launches` (2) paid launches per check: the hello and N4's hook-point launch (T3's steps, N4's spawn step and draft-b's transcript point inside it); `probe` refuses a third `Call` (test).
  - B2 each launch's wall capped by its launches.yaml `probe` row (D1) through `Call`'s timeout, never by a draft; its tokens and turns are declared, not enforced, as for every launch today (run.go reads only `Wall`): said in the cost line.
  - B3 automatic runs at most once per receipt key (profile sha, package digest, harness version, grant sha, place shas): the marker `probe/auto-<16 hex of the key>.json`, create-once (S28).
  - B4 never under a launch field (`local.LaunchField`, `InLaunch`) and never in comparison|night (the start flag, else `modeOf` of the request): "harness unchecked".
  - B5 a failed probe is not retried by itself (B3's marker).
  - B6 the no-op path starts no process: the key is read from files; the version through `harnessVersion`'s cache (S27).
  - B7 the cost is said before the run: "the harness check starts <n> paid launches, at most <wall> s each (launches.yaml); last time here <took_s> s, <cost>" (`unknown` when none).
  - B8 the automatic run only when the last `took_s` here (else the sum of the rows' walls) is at most `auto_wall_s` (F-B2); else offered with its time.
- Outcome table (callers: chat = her session's `free start`, `free resume`, `free next`, `check`; launch = a launched stage's commands):

| state | chat, copy store | chat, Real store | launch, either store |
|---|---|---|---|
| undrafted (no receipt, no draft) | every project command refused by `prepare` with the check door; `check` names the drafting step | the same | unreachable: no launch without a receipt |
| elsewhere (a receipt, no drafted variable set) | proceeds on the receipt's profile, said: "<id>'s session variable <NAME> is not set here: in another harness run `factory host_adapter check`" | `free start`, `resume`, `next` refused with that door (F10 also refuses a printed session) | no check (B4); `prepare` and `Guarded` as N4 |
| nested (two drafts' variables set) | refused, `env -u` doors | the same | no check |
| unanswered (grant or registration open) | question printed; no grant -> the agent leads (W-523PKP), one agent without subagents (W-619LOQ), said; no registration -> hook unproved, said; proceeds | refused: "answer the printed question, then `check`, or work on the approved copy" | no check |
| stale, within the ceiling, untried | cost said, one run, then its row | the same | no check, no process (B4, B6); `Checked` refuses a moved profile or package; `Guarded` false on a moved version -> refused (Real) |
| stale over the ceiling, or tried | said with the `check` door; proceeds as unproven | refused with the `check` door | as above |
| unproven (parts UNPROVEN) | proceeds; each fallback said once (launch -> agent leads; session -> printed; hook -> nothing on the copy; transcript -> cost unmeasured) | `Guarded` decides (N4, T3); printed session refused (F10); hooks with no headless launch -> copy until L-519LOQ's `probe --chat` (F-P1 a, W-667LOQ) | as above |
| current | proceeds, nothing said | `Guarded` decides (`led`, `solo` false until F7) | as above |
| any, comparison or night | no run, "harness unchecked", then the state's row without a run | the same | no check |

- edges: a new harness on an onboarded project -> `elsewhere` until drafted, then the check; onboarding not repeated (W-652LOQ); a harness upgrade -> one automatic run per key; a harness upgrade inside a launch -> no probe (B4); grant `none` -> launch UNPROVEN, the agent leads; two harnesses in turn (F-P5 a) -> each switch re-asks the grant and re-probes, each within B1-B8; a probe failing -> marker stands, `tried`; arm.py's sessions (copy store, a harness variable set) -> as a chat; `version.json` unreadable -> the version read again.
- test (strongest first; the brief's rows first):
  - (1) onboarded project (knowledge hashed), receipt for `zeta-host`, only `FOO_CONV_ID` set: Real `free start` refused with the elsewhere door, the copy proceeds saying it; `check` names drafting; after a draft naming `FOO_CONV_ID` and her answers `check` proves it; hashes unchanged, onboarding not rerun;
  - (2) harness binary replaced inside a launch: a stage's `free ask` starts no probe and at most one version process (the stat moved; counting stub); Real refused by `Guarded` with its door; the copy proceeds;
  - (3) stale, grant standing: cost line before any launch, two stub launches, a third `Call` refused; after a failed run the same key -> no launch, `tried` door; `auto_wall_s` at the figure runs, one second beyond -> the `check` door with `took_s`;
  - (4) current receipt, `check` 100 times -> version calls 0 after the first per session hash; a new hash -> one;
  - (5) `nested` -> refused naming both; doors quote a harness path with a space, a quote, non-ASCII (S30); each door, run, leaves one set;
  - (6) comparison, night -> no launch, "harness unchecked"; (7) `check` with an argument, `--x` twice, an empty argument -> usage, exit 2; (8) each door walked.
- red-before: (1) on base `free start` uses the receipt's profile in any harness; (2) on base `Confirmed` runs `version_argv` on every call; (3) on base no launch count and no marker.
- project differs: harness -> detected by its drafted variable; a harness with no variable -> the receipt's profile, residual said; a harness inside another's exec tool -> F1's residual (main N1b edges), said in `host_unproven`; OS: `LookupEnv` folds names on Windows, the door per OS (S30); cache and marker forms: n/a -- package-internal.
- free agent: no -- a free agent never notices it moved to another harness and pays no check; the factory checks each harness before relying on it, at most two paid launches, said first.
- DoD: `go test ./tools/host_adapter/ ./tools/free/ ./cmd/factory/` green; universality.py; go_checks.py crap and cognitive; Grep `[Hh]arnessCheck\(` non-test callers: adapter.go `check`, free/road.go only (control `Confirmed\(`); Grep `\.version\(\)` non-test: launch.go `harnessVersion` only; Grep `knowledge\.` in road.go and the check's code 0 (control free/record.go).
- estimate: code about 190 nonblank lines (check 90, detection 30, cache 35, road 20, lines 15); tests about 260.

### PF6 The harness check's request text and START.md (stops until E2's file is in given)
- owns: `factory/data/assignments.yaml` (row `host_profile`), `factory/START.md` (the setup section becomes the harness check; C14 of part A: "never runs it" narrowed to grant and register, hers), `factory/tools/rows/testdata/briefs/golden.json` (if reached).
- Drafted now, written after E2 (14)-(16), (19): find your harness from your instructions, `--help`, settings schema, documentation; start from a sample `list` names when one fits; every field filled or `unknown: <what you tried>`, never a guess; the session variable is set in your exec tool and not in a terminal (E2 (19)); then `profile set`, `check`; call `check` in another harness; the cost and two-launch bound (B1, B7); START.md names the `env -u` door and the copy road.
- test: the row's slots filled by the check's door; golden; START.md's commands each exist in `Usage`.
- project differs: harness -> the check; none of its fields found -> every part unproved, the copy and one agent, said once.
- free agent: no -- a free agent guesses its harness each time; the factory writes its finding once and proves it.
- DoD: `go test ./cmd/factory/ ./tools/rows/` green; universality.py.
- estimate: text about 30 lines; tests about 30.

## 3. Battery (each row: where it is a test row, or n/a with why)
- generic, magnitude: empty reason (PF4 edges), 0, 1, 2 drafted variables set (PF5 (1), (5)), a 1 MiB record (PF4 (2)); very large draft: part A.
- generic, nesting deeper than expected: a harness inside another's exec tool -> PF5 project differs (F1 residual); JSON depth of the payload: N1b-2's 1 MiB cap, unchanged.
- generic, encoding: a reason with non-ASCII, U+2028, `"`, `\` (PF4 (8)); a record with a BOM or CRLF -> `readRegistration`'s strict decode refuses -> the record door (PF4 (2)); a non-UTF-8 harness path in the door (PF5 (5)).
- generic, empty or absent: record absent (PF4 (2)); profile deleted (PF4 (2)); no receipt (PF5 table, undrafted); `version.json` absent (PF5 edges).
- generic, broken: record truncated, profile truncated (PF4 (2)); a marker file broken -> read as present (B3 errs to no run, said; PF5 (3)).
- generic, limits AT and BEYOND: 2 launches and a third (PF5 (3)); `auto_wall_s` at and one beyond (PF5 (3)); the record at 1 MiB and one byte beyond (PF4 (2)); a probe row's wall reached -> the launch killed (launch_test.go's sleep stub, PF5 (3)).
- cli-args, quotes, spaces, non-ASCII: the harness path in the `env -u` door (PF5 (5)); `check` takes none (PF5 (7)).
- cli-args, an empty argument, a flag given twice: PF5 (7); `profile set`'s flags: part A.
- PF6: n/a -- text; its golden row is the check.

## 4. Siblings: every place the check can start a paid launch or a process, with its cap
- Hello launch (`probeLaunch` -> `Call`; part A's probe step inside): paid; wall by the `probe` hello row (D1; 60 s, estimate, not verified).
- N4's hook-point launch (T3's steps, N4's spawn step and subagent, draft-b's transcript point): paid; wall by its `probe` row (D1; 300 s, estimate, not verified).
- `version_argv`: a process, unpaid; 20 s timeout (launch.go); once per cache key through `harnessVersion`, never on the no-op path (B6).
- `LookPath`, `Canon`, F-P3 (b)'s `/proc` read, PF3's walk (cap D3): no process.
- The drafting turn (E2 (14)) and PF3's chat steps, L-519LOQ's `probe --chat`: the session's own calls, no launch, not capped by code; the drafting cost is said in PF6's row (review 5 v); `probe --chat`'s cap is its card's.
- The hook per tool call: N1b-2's, not the check's. arm.py's runs: a chat on a copy store, within B1-B8.
- Whole check 6 min, no-op 50 ms: estimate, not verified (review's figures; E2 (20)).

## 5. Forks (each with a recommendation)
- F-P6 DECIDED (b) by W-666LOQ (1.1): PF5 with the bound; what is long is F-B2.
- F-P1 DECIDED (a) by W-667LOQ (1.1): a harness with hooks and no headless launch stays on the copy until L-519LOQ's `probe --chat` (PF5 table); L-519LOQ in the release set.
- F-P2 DECIDED by the Lead, re-priced: (a) for samples; (b) for drafted profiles on a Real store, per call in the hook (PF4 step (5), D6). Price of (b): every read-tool call of such a session costs a refused turn until it reads through exec (E2 (23) counts them); price of (a) where it stands: a mislabeled write, spawn or web tool on a sample (N5 lists it).
- F-P3, F-P4, F-P5: as decided in r4 (part A).
- F-B1 (the Lead; CB6) The registration record is missing or broken while the hook runs. (a) `verdict_default` and the record door, residual named in `host_unproven`: on a harness whose verdict is not exit 2 every call passes until she registers again; reaching it needs an indirect write to the work root (F1 residual), F8 (L-520LOQ) closes it. (b) The verdict form id also goes into the code-built hook command (`--verdict <form>`), the host can only run the hook by reading it; price: a drafted template does not fit a command line, so (b) covers `exit` forms only, and the form then has two carriers. Recommended (a), as (v) says; (b) when F8 slips past the release.
- F-B2 (to the owner through the Lead; W-666LOQ) What "long" means for the automatic run. (a) A data ceiling `auto_wall_s` (starting 360 s, estimate) against this machine's last check, else the rows' walls; above it the check is offered with its time, not run. (b) Never automatic: always offered with its time (against W-664LOQ's "by itself"). (c) Always automatic, time said. Recommended (a), the figure set by the Lead from E2 (20) and shown to her.
- F-B3 (the Lead; D1) The writer of the hook-point launch's `probe` row. (a) Part A's PF2, with the hello row (one writer, interface (i)); PF5 reads both. (b) PF5 adds it. Recommended (a).
- F-B4 (the Lead) `elsewhere` on the copy store. (a) Proceed on the receipt's profile, said (an operator terminal looks the same; arm.py keeps running). (b) Refuse until `check`. Recommended (a); price: a session that ignores the sentence launches the receipt's harness on the copy.

## 6. Small choices closed
- S27 `harnessVersion`'s cache `probe/version.json`: key = canonical argv[0] path, size, mtime, `version_argv` sha, and in a chat the session value's sha256 prefix (in a launch none); one writer, said as "harness <v> (read at <at>)".
- S28 The auto-run marker `probe/auto-<key16>.json`, create-once, `{key, at, result}`.
- S29 "Said once": at `free start` and `check`; at `resume` and `next` only with a refusal or a run.
- S30 The unset door per OS from an `unset_door` row keyed by the OS word, posix default `env -u %(var)s %(harness)s`; the harness path single-quoted with `'\''` when it holds anything but `[A-Za-z0-9_./-]`.
- S31 `HarnessCheck` called by `check` and `harnessGate` only; `roadOpen` gains the mode.
- S32 The json template's reason is `json.Marshal` of the lines, so quotes, controls and U+2028 stay valid.
- S33 T1 keeps its place after N4.
- S34 `local.CopyRoot(project)`: the one copy|real decision (`FACTORY_SAFE_COPY` equals the project root through `paths.Rel`); `openStore` and the hook call it.
- S35 The record's `hook_forms` is a snapshot of what was registered, bound by `profile_sha256`.

## 7. Readers of each file part B changes
Search (Grep -i, count) `hook-points|registration-answer|host-probe|FACTORY_SAFE_COPY|launch-grant|\.version\(\)` over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS` and forge/archive: factory/ 80 in 16 files (adapter_test.go 27, adapter.go 13, launch_test.go 9, project_test.go 7, run_test.go 6, grant.go 3, project.go 2, ask_test.go 2, next_test.go 2, stub_test.go 2, rows/package.go 2, START.md, free_launch_test.go, hook-points.yaml, launch.go, walk_test.go 1 each); forge/tools 2 (install_smoke.py); forge/tests 6 (test_score.py 5, test_install_smoke.py 1); measure/tools 4 (arm.py); .claude 0 (control: the pattern plus `|hook`: 22 in 6 files); .github 0 (control `factory|go`: 13 in 2). Names new in N3 and part B (`registration-answer`, `took_s`, `probe/version`, `auto-`): 0 in factory (control: the same pattern plus `|launch-grant`: 24 in 9).
- `hook.go` (N1b-2) -- main.go's `hook` row, hook tests: changes in PF4.
- `register.go`, `registration-answer.json` -- `readPersonRecord` (grant.go), N4's probe (`write` read), the hook (PF4), `register --print` golden: changes in PF4; grant unchanged.
- `adapter.go` -- free (`Confirmed`, `Subagents`, `Grant`), cmd/factory (`Checked`, `Session`, `Run`), rows (`HookTable`, `CheckProfile`): `active`, `check`, the door text change in PF5, the forms decode in PF4; callers' signatures unchanged.
- `launch.go` (`version` behind `harnessVersion`) -- `Confirmed`, `probeLaunch`, N4's `Guarded`: changes in PF5; launch_test's version stubs count calls.
- `local/store.go` (`CopyRoot`) -- project.go `openStore`, the hook: PF4; install_smoke.py and arm.py set `FACTORY_SAFE_COPY` the same way: unchanged.
- `project.go` -- every command: `openStore` in PF4; `prepare` unchanged by part B.
- `free/road.go`, `free.go`, `next.go` -- the three `roadOpen` sites: PF5; NH's lines untouched.
- `hook-points.yaml` -- `HookTable`, `HookRules`, rows package, walk_test pin (point bytes kept): PF4 (forms, default, `drafted_kinds`), PF5 (`harness_check`); T1, T2 add their keys (serial).
- `host-probe.json` -- `checkedReceipt`, `state`, dashboard draft-b N1b: `took_s`, `cost` added by `probe` (D7); a receipt without them reads `unknown`.
- `assignments.yaml` -- rows/assignments.go, free/brief.go, golden.json, verbs_test.go: PF5 `lines`, PF6 `host_profile`.
- `START.md` -- the operator and the session; FACTORY.md's pointer: PF6.
- `arm.py`, `test_score.py`, install_smoke.py -- copy-store runs: the check as in the table; arm's sessions set the harness variable: unchanged.
Blind spots (critic.md Review form): transitive -- free reads `Confirmed` and `Subagents` through `active` (PF5's detection); built names `host_adapter check`, `HarnessCheck`, `verdict_default`, `drafted_kinds`, `harness_check`: 0 hits in factory (Grep -i; control `host_adapter probe` 11 in 5); pinned values -- the probe-door text in adapter_test.go (PF5 rewrites the pins it moves); short stem `check` -- too wide, the named readers above; prose -- START.md (PF6), FACTORY 8 (the Lead's edit); stale base -- `environment check is outside this role's tools -- a tier with Bash is needed`.

## 8. Trail
- Read: the brief and the Lead's later constraint; part A r4 whole (HEAD copy in this checkout); review t-10614LOQ whole; the main draft 1-142 (N3, N4, forks); the N1b part 40-59; the addresses draft 67-166 (order, seams, E3, T1-T3); factory/RULES.md 53-107; owner-words W-664LOQ to W-669LOQ with status; launches.yaml whole; adapter.go 340-618; launch.go 140-249; project.go 38-177; rows/walk_data.go 135-189.
- Measured (Grep): the readers counts above; `version()` 20 s timeout and its caller `Confirmed`; `HelloWallS` checked only `> 0`; run.go caps only `Wall` (`CallCancel` with `lrow.Wall`); `sessionName`'s suffix rule; `modeOf` in free/state.go, `ModeWord` in record/mode.go; no `roadOpen` on base (N4's new); no `tools/hook` on base (N1b-2's new).
- Estimates (no shell): line counts; the starting bound figures; this file's size (`wc -c` by the Lead).
- Not done: part A's r5 text (written in parallel; D1-D7 are the demands to compare); `Guarded`'s code (not on base).
