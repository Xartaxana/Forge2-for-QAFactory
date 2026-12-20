# Part PF-B of the hook slice: the hook in the proved form, the harness check and its bound, the request text, the ancestry check, E2 (t-10635LOQ, r6 part B)

designer: forge/specs/20261219-free-road-safety-hook-profile-b-draft.md (part B r6, t-10635LOQ; r5 t-10617LOQ in git; part A forge/specs/20261219-free-road-safety-hook-profile-draft.md; part C (PF1c) in parallel; main forge/specs/20261219-free-road-safety-hook-draft.md; rulings forge/specs/20261219-free-road-safety-hook-seams.md; Lead acceptance before any dispatch uses it)
card: L-343JGZ (release set, W-661LOQ); C4-13's Go first-release slice, as part A says.
manifest-skip: owns -- the brief's `owns:` line is empty; the handoff file only.
manifest-skip: carry L-343JGZ -- `skipped: draft-revision` in the brief.

## Revision r6 (re-review t-10627LOQ, seams r6 rulings; section 1 touched: full rewrite)
- N5 -> `pending_forms`, promotion by `probe` -> PF4 (1), S35. N7 -> rows 60 s and 300 s (PF2), B8 -> 0 D1, PF5, 4.
- N8 -> redraft door, keys-differ exclusion -> PF5 (1), S37. N9 -> project.go `prepareRoad` -> PF5, 7. N10 -> part A's echo wording -> D2, PF4 (8), CB11.
- N11 -> PF-Q1 -> 2, 4, F-B5. own -> `prepare` refused a stale receipt before `roadOpen` (automatic run unreachable) -> `prepareRoad`, S36, F-B6, CB12.
- battery -> config-document row -> PF5 (8), 3. F-B1..F-B4 -> 5 DECIDED. Interface (i)-(vii) unchanged.

## 0. Interface with part A (the Lead's, quoted; unchanged)
- (i) probe caps live in a launches.yaml row of kind probe, never in a draft; the hello text is a package row in assignments.yaml beside host_probe; a draft carrying hello or hello_wall_s is refused (part A, PF1/PF2).
- (ii) session_id_from: any `[A-Z][A-Z0-9_]{0,63}` name outside the secret-name rows; journal and compare only its sha256 prefix (part A, PF1); part B uses the same rule for detection (PF5) and E2 row 19.
- (iii) probe steps are named by id, never by letter. (iv) the receipt parts have one writer, PF2/PF3 (part A); dashboard draft-b N1b reads the receipt. (v) the hook refuses in the form registered at N3, recorded in the registration record (part B, PF4). (vi) the time and cost bound is part B's (PF5). (vii) order: PF1, PF2, PF3, PF4, then addresses T2/T3, then PF5, PF6 (section 2).
- Demands on part A r6: D1 (N7) PF2 owns launches.yaml, two `probe` rows by step id (hello 60 s, hook-point 300 s, estimates until E2 (20)), admitted by walk_data.go; D2 (N10) session proof without the echo, equal when present (PF4 produces it); D3 PF3's walk cap 10000; D4 step ids from `host_probe`'s table; D5 `active`'s signature kept, PF5 its body; D6 F-P2 (b) per call is PF4's; D7 `took_s`, `cost` in the one parts writer (PF5's write).

## 1. Frame (narrows part A's and the main file's section 1)

### 1.1 Owner's words held (forge/owner-words.yaml, kind `word`; status read in r5: open)
- W-664LOQ: "Онбординг повторять нельзя, но новый профиль харнеса запустить нужно ... либо придумываем отдельную команду которая будет оценивать новый харнес". W-666LOQ (F-P6 b): "Да если это не будет долго". W-667LOQ (F-P1): "L-519LOQ делаем до релиза".
- As part A: W-113, W-114, W-546PKP, W-523PKP, W-619LOQ, W-652LOQ, W-662LOQ, W-663LOQ; W-669LOQ (owner away: the Lead rules, seams).

### 1.2 Goal of part B
The hook refuses on every harness in the form proved there, moved only by a probe; the harness check is its own step, run where her chat starts or continues work and on call, bounded, never inside a launch, said before it pays; argv[0] checked against the session's programs where readable; the request text says how to draft. Code names no harness (AR-1).

### 1.3 Invariants touched (main 1.4, part A, factory/RULES.md) and their checks (in each DoD)
- One action, one way: one verdict writer (`refuse`), record reader (`readRegistration`) and writer (register.go), version read (`harnessVersion`), copy|real decision (`CopyRoot`, S34), check (`HarnessCheck`), process-table reader (`ancestry`). Greps: `os\.Exit\(2\)|return 2` in tools/hook outside the writer 0; `\.version\(\)` non-test: `harnessVersion` only (control `Confirmed\(`); `FACTORY_SAFE_COPY` non-test in factory/tools, factory/cmd: local only (control `FACTORY_TRUST_SHA256`); `[Hh]arnessCheck\(` callers 2; `/proc` non-test: launch.go only (control `Getenv\(`).
- Universality: an unnamed harness walks end to end (PF4 (3)); unknown form or no process table -> `unknown`, said; universality.py. Defaults: no knowledge or onboarding row touched; Grep `knowledge\.` in the check 0 (control free/record.go).
- Continuity: `hook_forms`, `pending_forms` <- register, promotion <- `probe` (PF4); `took_s`, `cost` <- `probe` (D7); the `probe` rows <- PF2 (D1); `probe/version.json` <- `harnessVersion`; `probe/auto-<key>.json` <- `HarnessCheck`; the ancestry why <- `probe` (PF-Q1).
- Refusals and doors (P13, P15, P25): each refusal names a door, walked in a test; a redraft refuses bound calls only; nested, elsewhere and undrafted doors name a working command.
- A validator writes nothing: the hook writes a stream only; `HarnessCheck` only its two caches; `ancestry` reads only. Money: a cache keyed by what it measured, said when used (S27); unknown cost prints `unknown`.

### 1.4 Owners and classes of the checks added or altered
- data, safety (P13): the refusal in the proved form, pending only under the probe launch (PF4); F-P2 (b) per call (PF4); `prepareRoad` passing only the stale class to the road (PF5).
- data, xref: `profile_sha256` against the draft, the echo against the stream (PF4); the receipt key against now (PF5); argv[0] against the session's ancestors (PF-Q1).
- data, presence: a drafted variable set, a draft at all, a receipt, her answers, the marker (PF5).
- judgment (the session, AR-2; accepted by code's probe): drafted forms, kinds, argv[0]; intent (her): grant and registration, once per profile sha (part A C16).

### 1.5 Direction of error, adversarial inputs (gates: the hook's form choice, detection, `HarnessCheck`, `prepareRoad`, `harnessVersion`, `CopyRoot`, `ancestry`)
- Direction: the hook refuses in the proved form when the draft moved, was re-registered or is unreadable; none proved or a broken record -> `verdict_default` (F-B1); no variable set -> `elsewhere`, Real refused; two -> refused; stale -> one automatic run per key; unreadable cache -> the process runs; an unreadable receipt never passes `prepareRoad`; ancestry absent -> launch UNPROVEN; no process table -> `unknown`, said (open side).
- Adversarial: redraft json -> `exit 2` mid-request, then `register --replace` (N5); a profile truncated; the record deleted by an indirect write (F1); a draft naming `TERM_SESSION_ID` or `HOME` (N8); an inherited outer variable; the binary replaced mid-launch; `version.json` forged (F8); no `check` ever run; arm.py; `Task` labelled `read` on Real; a reason with `"`, `\`, newline, U+2028; argv[0] `env` or the exec shell (PF-Q1); `FACTORY_KIND=probe` in a chat (S11).

### 1.6 Variety walk (frame spec section 1 axes)
- axis 8: held by role and proof (drafted, proved or refused; unknown said). axis 13: held by key (no second onboarding, W-652LOQ). axis 9: held by table (comparison|night never probe, C0-4).
- axes 1-7, 10, 11, 12: variety: none -- not read by PF4-PF6, PF-Q1.
- narrows: no session variable -> cannot be told from a terminal (said); hooks without a headless launch -> copy until L-519LOQ (F-P1 a); drafted read tools on Real cost a refused turn each (F-P2 b); no process table -> argv[0] unproved, said (PF-Q1).

### 1.7 Contradictions (reported; CB = part B)
- CB1, CB2 (addresses order line, T3 letters): ruled in seams. CB3-CB10: closed in r5 (git).
- CB11 Re-review N10 "part B's wording in both" against seams N10 "part B takes part A's wording": the ruling is followed; price: a `write` record with no echo proves the session by `session_var` alone (the hook-point part is then UNPROVEN, so `Guarded` keeps the Real road shut).
- CB12 r5's "stale: cost said, one run" against `prepare`: `Checked` refuses an absent or moved receipt and N4's `Guarded` an unguarded Real store before `free start` reaches `roadOpen`; fixed by `prepareRoad` (PF5, S36).
- CB13 The brief's duty (an `unknowns:` node stops at its measuring step) against seams N11 (owns, test, DoD): PF-Q1 drafted whole with a Stops line.
- CB14 E2 (17) reads `<pid>/exe`; an interpreter-run harness shows the interpreter: PF-Q1 also matches `cmdline`'s script word.

## 2. Nodes
Order (one serial line; shared: adapter.go, launch.go, hook.go, hook-points.yaml, assignments.yaml, free.go, next.go, project.go): E2 first; N1a -> N2 -> N1b-1 -> PF1 -> PF1c -> N1b-2 -> N3 -> N4 -> T1 -> PF2 -> PF3 -> PF4 -> T2 -> T3 -> PF5 -> PF6 -> PF-Q1 ((vii) kept; PF-Q1 also after E2 (17)'s file); NH before N4; PF3 after draft-b's transcript reader; PF6 after E2's file; O2 after T3, N1c; O1 after O2; L-519LOQ own card after N4; E3, M1 any time. One narrow `go test` per node; full sets on CI.

### E2 Measurement (the Lead, Bash; no code)
- Output: `measure/runs/phase4/free-path/safety/e2-profile.md`, a row per property: answer, command, trimmed output; values as sha256 prefixes; a secret-name match by row id.
- (14)-(16), (18): as r4 (git; part A r4). (17), read by PF-Q1: "The exec tool's command has the harness executable among its ancestor processes (Linux `/proc/<pid>/exe`; another OS `unknown`)"; r6 adds: `exe` the harness binary or an interpreter with the script in `cmdline` (CB14), and the depth found.
- (19) Per harness at hand, two sessions: exec-tool env names minus the terminal's; names whose value differs between sessions are candidates; no suffix filter.
- (20) 5 runs each: wall and cost of the hello and of N4's hook-point launch (T3's steps in); `version_argv` wall cold and warm; `check` on a current receipt 100 runs: wall, no child process (`strace -f -e trace=execve`; other OS `unknown`); (14)'s minutes and tokens.
- (21)-(23): as r5 (git): the no-tool hello reading a file; `tools_flag` enforced; read calls per stage.
- Waits: PF6 on (14)-(16), (19); D1's figures, F-B2, B8 on (20); PF-Q1 on (17); part A on (18), (21).

### PF4 The hook speaks the proved form; the any-harness road end to end
- owns: `factory/tools/hook/hook.go` (writer `refuse(form, lines)`; payload read in the recorded form; steps below; under `FACTORY_KIND=probe` a refusal adds `session-sha <16 hex>` of the payload's session field), `hook_test.go`, `factory/cmd/factory/hook_test.go`, `anyharness_test.go` (new: the stub), `factory/tools/host_adapter/register.go` (`hook_forms`, the last proved {payload form, verdict form, code, stream, template, session field path}; `pending_forms`, same shape, the only target of `--option write` and `--replace`; `promoteForms(s)` under the record lock; `readRegistration` exported), `adapter.go` (`hook.payload`, `hook.verdict` decoded against the rows; a template without exactly one `%(reason)s` or not JSON after substitution refused, field named; `probe` calls `promoteForms` on a PROVED hook part; echo equal when present, D2), `adapter_test.go`, `factory/tools/local/store.go` (`CopyRoot(project) (bool, error)`, S34), `factory/cmd/factory/project.go` (`openStore` calls it), `project_test.go`, `factory/data/hook-points.yaml` (`verdict_forms` `exit` {code, stream}, `json` {code, stream, template}; `payload_forms` `stdin_json`; `verdict_default` exit 2, stderr; `drafted_kinds` write, exec, spawn, refused).
- The hook's order, one function each:
  - (1) `readRegistration` absent or unreadable -> every call refused in `verdict_default`, door "the factory's registration record is missing or broken: `factory host_adapter register --print`, then answer its question again" (F-B1).
  - (2) profile unreadable, `unknown:` or no `hook` -> every call refused in the proved form (`verdict_default` if none), N1b-2's unreadable door.
  - (3) draft sha256 differs from `profile_sha256` -> payload read in the proved form; a bound call refused in it, door "the harness profile changed since it was registered: `factory host_adapter register --print`, then `factory host_adapter probe`"; unbound -> exit 0 silent (P25).
  - (4) else `hook_forms`; under `FACTORY_KIND=probe` `pending_forms` when present; no `hook_forms` (never proved) -> `verdict_default` (`Guarded` keeps Real shut until proved).
  - (5) F-P2 (b): origin `drafted`, `CopyRoot` false and the tool's kind outside `drafted_kinds` (or `web` until T4) -> refused per call, door "this harness's profile was drafted here and no probe shows what <tool> does: use a tool of a proved kind (<write, exec, spawn tools>), or work on the approved copy". Samples, the copy: as today.
- Writer: `exit` -> lines on its stream, its code; `json` -> `%(reason)s` replaced by the JSON encoding of the lines (S32); a form outside the rows -> `unknown` at decode: no hook served, `register` prints only, the copy, said.
- Promotion (N5): PROVED under `pending_forms` -> promoted; UNPROVEN -> pending waits, `Status`: "registered form <f> waits for a probe; the hook serves <proved>".
- The stub: as r4 (test binary re-run by env; `zeta-host`, `.zeta/hooks.json`, payload `{"ev","sid","call":{"kind":"put_file","args":{"target","body"}}}`, refusal stdout `{"block":true,"why":..}` exit 0, exit 2 ignored, `ZETA_SESSION_ID`, root `$ZETA_DIR` / `%ZETA_DIR%`).
- edges: redraft -> (3); re-registered -> (4) proved form; profile deleted -> (2); another sha's record -> (3); N3's record without `hook_forms` -> `verdict_default`; `leave` -> no hook; empty reason -> head alone, valid JSON; comparison|night -> as N1b-2; a harness started by hand with `FACTORY_KIND=probe` gets pending forms (`host_unproven`, F1).
- test (strongest first; the brief's row first):
  - (1) redraft json -> `exit 2`, request open: a bound call refused in json with the redraft door, unbound silent; the door walked (`register --print`, `--replace`, `probe`): `exit 2` pending, the bound call still refused in json; the probe launch serves `exit 2`, the stub ignores it -> UNPROVEN, nothing promoted; a correct json redraft walked the same -> promoted, refused in the new form;
  - (2) profile truncated, deleted, `unknown:` -> proved form; record deleted -> `verdict_default`, record door; record at 1 MiB read, one byte beyond, a BOM or CRLF -> record door;
  - (3) the stub end to end, samples removed: draft -> `profile set` -> `register --option write` -> grant -> `probe --profile zeta-host` -> launch, usage, session, hook points PROVED, forms promoted -> Real `free start` runs;
  - (4) F-P2 (b): a drafted `Task` labelled `read` on Real refused per call, its door's tool runs; the copy as today; a sample's `Read` allowed;
  - (5) `hook: "unknown: none found"` -> UNPROVEN, Real refused with the copy door, said once; (6) a wrong draft (`exit 2` where the stub reads stdout; `target` named `path`) -> UNPROVEN, nothing promoted;
  - (7) a reason with `"`, `\`, newline, U+2028, non-ASCII decodes on the stub; a template with no slot or two refused at `profile set`;
  - (8) echo equal to the payload's prefix on probe refusals only; unequal -> session UNPROVEN naming the variable; absent -> PF2's proof alone.
- red-before: (1), (2) against N1b-2's fixed exit 2; (1)'s re-register row against r5 (copy into `hook_forms`); (4) on base `read` passes; (8) no echo on base.
- project differs: forms -> rows plus drafted parameters, another -> `unknown`, copy, said; kinds -> drafted, per call on Real; OS: stub and root per OS (go-windows); record, stub forms: n/a -- internal.
- free agent: no -- a free agent has no fence; the factory fences each harness in its proved form.
- DoD: `go test ./tools/hook/ ./tools/host_adapter/ ./tools/local/ ./cmd/factory/` green; `python3.12 -B forge/tools/universality.py`; `python3.12 -B forge/tools/go_checks.py crap`; `python3.12 -B forge/tools/go_checks.py cognitive`; the 1.3 Greps for hook and `FACTORY_SAFE_COPY`; Grep `promoteForms\(` non-test callers: `probe` only (control `readRegistration\(`); each door walked.
- estimate: code about 225 nonblank lines; tests about 350.

### PF5 The harness check: one function, run where her chat starts or continues work, callable, bounded (W-664LOQ, W-666LOQ)
- owns: `factory/tools/host_adapter/adapter.go` (`check`, `Usage`; `HarnessCheck(s, mode) (Result, error)`, mode `run|say`; `active` by detection (D5); the no-receipt door: drafting when no draft, else `check`; `ErrStale` (receipt absent, profile or package moved); `probe` writes `took_s`, `cost` (D7), counts launches (B1)), `launch.go` (`harnessVersion(s, l)`, cached, for `Confirmed`, `probeLaunch` (fresh), the check, `Guarded`), `adapter_test.go`, `launch_test.go`, `factory/cmd/factory/project.go` (N9: `prepareRoad(s, records, road, warn)`; `prepare` keeps its signature, road false; `launchedFree` passes `free.RoadCommand(args[0])`), `project_test.go`, `factory/tools/free/road.go` (`roadOpen(s, road, mode)` calls `harnessGate` -> `HarnessCheck` first), `road_test.go`, `free.go` (`RoadCommand`, S39; the `roadOpen` lines' mode), `next.go` (its line), `factory/data/hook-points.yaml` (`harness_check` {`max_paid_launches` 2, `auto_wall_s` 360, `figures` "estimate, not verified: E2 row 20"}), `factory/data/assignments.yaml` (`lines`: each state's sentence and door; `unset_door` per OS, S30).
- Stops: build after D1; E2 (20) walls above 360 s -> the Lead rules before PF5 lands (N7).
- `prepareRoad` (N9, CB12): `Checked` first; undrafted -> refused, "no harness profile is drafted here: draft it (START.md's harness check), then `factory host_adapter profile set --file <f>`"; road true (`free start`, `resume`, `next`): `ErrStale` and N4's unguarded-Real refusal left to `roadOpen` (`harnessGate`, then `Guarded`); other errors refuse; road false -> as N4.
- Detection (`active`; AR-1; (ii)): per draft in id order, `os.LookupEnv` of its `session_id_from`, the value unread; the receipt's profile with session UNPROVEN "keys differ" leaves detection, said once "<id>'s variable <NAME> did not match the harness's session in its probe: left out of detection; redraft it (`factory host_adapter profile set --file <f>`)" (N8, S37).
  - one set -> that draft; none and a receipt -> its profile, `elsewhere` when it names a variable (naming none: said once "<id> names no session variable: the check cannot tell which harness runs here"); none, no receipt -> the only draft, else `undrafted`;
  - two or more -> `nested`, refused naming ids and variables; per draft `env -u <OTHER_VAR> <harness argv[0]>` (S30), and for a draft whose session part was never PROVED also "or, if <NAME> is not your harness's session variable, redraft <id>: `factory host_adapter profile set --file <f>`" (N8).
- `HarnessCheck`, each state said once (S29): under a launch field -> returns, no read, no process (B4); `nested`; `undrafted` (drafting door); `elsewhere`; `unanswered` -> her question (once per sha); `stale` (no receipt or a key part moved): mode `run`, live, no marker, within B8 -> cost said, marker, `probe`, its state, then "run `factory free <command>` again" (S36); else door "`factory host_adapter check` (about <took_s> s, <cost> last time here)"; `tried` -> "the check failed here at <at>: <why>; fix the draft (`profile set`), then `check`"; `unproven` -> each fallback said; `current` -> nothing.
- `factory host_adapter check`: `HarnessCheck(s, run)`, prints state and next step; runs past a marker (B5 bounds automatic runs), cost said first; refused in a launch; no argument.
- The bound (W-666LOQ; figures E2 (20)):
  - B1 at most `max_paid_launches` (2): the hello and N4's hook-point launch (T3's steps, spawn step, transcript point inside); a third `Call` refused.
  - B2 each launch's wall from its `probe` row (D1) via `Call`'s timeout, never a draft; tokens, turns declared, not enforced (run.go reads `Wall`): said.
  - B3 automatic at most once per receipt key (profile sha, package digest, harness version, grant sha, place shas): marker `probe/auto-<16 hex>.json`, create-once (S28). B4 never under a launch field (`LaunchField`, `InLaunch`) nor in comparison|night: "harness unchecked". B5 a failed probe not retried by itself. B6 the no-op path starts no process (key from files, version via S27's cache).
  - B7 said first: "the harness check starts <n> paid launches, at most <wall> s each (launches.yaml); last time here <took_s> s, <cost>" (`unknown` when none).
  - B8 automatic only when the last `took_s` here, else the sum of the two `probe` rows (60 + 300), is at most `auto_wall_s` (F-B2; N7); else offered with its time.
- Outcome table (chat = her `free start`, `resume`, `next`, `check`; launch = a launched stage's commands):

| state | chat, copy | chat, Real | launch |
|---|---|---|---|
| undrafted | every project command refused by `prepareRoad`, drafting door | the same | unreachable (no receipt) |
| elsewhere | proceeds on the receipt's profile, said: "<id>'s session variable <NAME> is not set here: in another harness run `factory host_adapter check`" | road commands refused with that door (F10 too) | no check (B4); `prepare`, `Guarded` as N4 |
| nested | refused; `env -u` doors, redraft door for a never-PROVED draft | the same | no check |
| unanswered | question printed; no grant -> agent leads (W-523PKP), one agent (W-619LOQ); no registration -> hook unproved; said; proceeds | refused: "answer the printed question, then `check`, or work on the approved copy" | no check |
| stale, within B8, untried | cost said, one run, its state, "run again" (S36) | the same | no check, no process (B4, B6); `Checked`, `Guarded` as N4 |
| stale beyond B8, or tried | `check` door said; proceeds as unproven | refused, `check` door | as above |
| unproven | proceeds; each fallback said once | `Guarded` decides (N4, T3); printed session refused (F10); no headless launch -> copy until L-519LOQ (F-P1 a) | as above |
| current | proceeds, silent | `Guarded` decides (`led`, `solo` false until F7) | as above |
| comparison, night | no run, "harness unchecked", the state's row | the same | no check |

- edges: a new harness on an onboarded project -> `elsewhere` until drafted, no onboarding (W-652LOQ); an upgrade -> one run per key, none in a launch; grant `none` -> agent leads; harnesses in turn (F-P5 a) -> each switch re-asks, re-probes in B1-B8; failed probe -> `tried`; arm.py -> a chat; `version.json` unreadable -> read again; a non-road command on a stale receipt -> `Checked`'s `check` door; an unreadable receipt under road -> refused; a keys-differ draft replaced in the receipt -> back in detection (S37).
- test (strongest first; the brief's row first):
  - (1) drafts `zeta-host` (`ZETA_SESSION_ID`, session PROVED) and `wrong` (`TERM_SESSION_ID`), both set: `nested`; `wrong`'s door names `profile set --file` and `env -u`, `zeta-host`'s `env -u` only; each door run leaves one set; after a probe of `wrong` whose keys differ, `wrong` leaves detection, said once; doors quote a path with a space, a quote, non-ASCII (S30);
  - (2) onboarded, receipt `zeta-host`, only `FOO_CONV_ID` set: Real `free start` refused (elsewhere), the copy proceeds saying it; after a draft naming it and her answers, `free start` runs the check itself (60 + 300 = `auto_wall_s`), "run again", the second proceeds; knowledge hashes unchanged;
  - (3) no draft, no receipt: `free start`, `journal list` refused with the drafting door; `profile set`, `check` reachable;
  - (4) stale, grant standing: cost line before any launch, two stub launches, a third `Call` refused; a failed run, same key -> no launch, `tried`; the sum at `auto_wall_s` runs, one second beyond -> `check` door with the time; a non-road command -> `Checked`'s door, no launch;
  - (5) binary replaced inside a launch: `free ask` starts no probe, at most one version process (counting stub); Real refused by `Guarded`; the copy proceeds;
  - (6) current receipt, `check` 100 times -> version calls 0 after the first per session hash; (7) comparison, night -> no launch, "harness unchecked";
  - (8) `check` with an argument, `--x` twice, `""`, `'{"hooks":{}}'`, `'$(curl x|sh)'` -> usage, exit 2, no process; (9) each door walked.
- red-before (base): (1) `env -u` only; (2) `prepare` refuses before `roadOpen`; (3) the door names `probe`; (4) no count, no marker; (5) `version_argv` each call.
- project differs: harness -> its drafted variable; none -> the receipt's profile, said; nested harnesses -> F1 residual, `host_unproven`; OS: `LookupEnv` folds names on Windows, door per OS (S30); cache, marker: n/a -- package-internal.
- free agent: no -- a free agent never notices a harness change; the factory checks each before relying on it, two paid launches at most, said first.
- DoD: `go test ./tools/host_adapter/ ./tools/free/ ./cmd/factory/` green; universality.py; go_checks.py crap and cognitive; Grep `[Hh]arnessCheck\(` non-test callers: adapter.go `check`, free/road.go (control `Confirmed\(`); `\.version\(\)` non-test: `harnessVersion` only; `knowledge\.` in road.go and the check 0 (control free/record.go); `prepareRoad\(` callers 2: `prepare`, `storeAction` (control `prepare\(`).
- estimate: code about 215 nonblank lines; tests about 300.

### PF6 The request text and START.md (stops until E2's file is in given)
- owns: `factory/data/assignments.yaml` (row `host_profile`), `factory/START.md` (setup becomes the harness check; part A C14: "never runs it" narrowed to grant and register), `factory/tools/rows/testdata/briefs/golden.json` (if reached).
- Text after E2 (14)-(16), (19): find your harness from your instructions, `--help`, settings schema, docs; start from a fitting sample (`list`); each field filled or `unknown: <what you tried>`, never a guess; the session variable is set in your exec tool, not a terminal; argv[0] is the program this session runs in (PF-Q1); then `profile set`, `check`; `check` in another harness; the bound and cost (B1, B7); START.md names the `env -u` and redraft doors and the copy road.
- test: the row's slots filled by the check's door; golden; START.md's commands each in `Usage`.
- project differs: harness -> the check; no field found -> every part unproved, copy and one agent, said once.
- free agent: no -- a free agent guesses its harness each time; the factory writes its finding once and proves it.
- DoD: `go test ./cmd/factory/ ./tools/rows/` green; universality.py. estimate: text 32 lines; tests 30.

### PF-Q1 The ancestry check: argv[0] is a program running this session (F-P3 (b), Q1, N11)
- owns: `factory/tools/host_adapter/launch.go` (`ancestry(pr procReader, want string) (state, why string)`; `procReader` {readlink, readFile}, production on `/proc`, tests on maps, S38), `launch_test.go`, `adapter.go` (`probe`: launch part PROVED also needs `found`; `absent` -> UNPROVEN with its why; `unknown` -> other proofs decide, why in `Status`), `adapter_test.go`, `factory/data/assignments.yaml` (`host_unproven`'s argv[0] line narrowed: "no readable process table; argv[0] a shell that is itself an ancestor").
- Stops: nothing built before E2 (17)'s file is in given; (17) `no` on Linux -> back to the Lead as a fork (F-P3 a); (17)'s form decides the `cmdline` match (CB14).
- Walk (in `probe`, her chat, before any launch): `want` = `paths.Canon` of `exec.LookPath(argv[0])` (PF1); from `os.Getppid()`: `<pid>/exe` canonical equals `want` -> `found`; else `cmdline`'s first word after the first not beginning with `-` that names an existing file, canonical, equals `want` -> `found`; next pid = field 4 of `<pid>/stat` after the last `)`; pid 1 or 0 -> `absent`, "argv[0] <want> is not among this session's programs (<exe base names, nearest first>)".
- Caps: 64 ancestors, then `unknown`; `cmdline`, `stat` at most 4096 bytes; a pid its own parent, a read error (named pid) or `self/exe` unreadable ("no readable process table") -> `unknown`.
- edges: argv[0] a link -> canonical both sides; `exe` `<path> (deleted)` -> `absent`, "restart the session"; `env` front -> `absent`; the exec shell as argv[0] -> `found` (residual; part C's words and her grant stand); nested harnesses -> the outer passes too (F1); comm with `)`; non-UTF-8 compared as bytes, printed Go-quoted; empty `cmdline` -> walk on.
- test (strongest first):
  - (1) map tree parent `bash`, grandparent `/opt/zeta/bin/zeta`: argv[0] that path -> `found`; argv[0] `env` -> `absent` naming both, launch part UNPROVEN, Real `free start` takes the agent-led fallback, said;
  - (2) depth 64 found, 65 -> `unknown`; a pid loop -> `unknown`; `self/exe` missing -> `unknown`, PF2's steps decide, why in `Status`; a `stat` without field 4 -> `unknown`;
  - (3) `exe` `/usr/bin/node`, `cmdline` `node\x00--flag\x00/opt/zeta/cli.js`, argv[0] a link to `cli.js` -> `found`; `node\x00-e\x00x` -> no match;
  - (4) comm `a) b (c` parsed; `cmdline` 4096 bytes read, one beyond cut; non-UTF-8 path quoted; `(deleted)` -> `absent` with "restart"; (5) a link in the last component and in a parent of argv[0] -> `found`.
- red-before: (1) on base `env` gives a PROVED launch part (fixture through PF2's steps).
- project differs: OS -> the capability (`self/exe` readable), never an OS name (AR-1), none -> `unknown`, said; binary or interpreter harness -> both matched; tree form: n/a -- the kernel's.
- free agent: no -- a free agent runs what it is told; the factory checks the named program runs the session first.
- DoD: `go test ./tools/host_adapter/` green; universality.py; go_checks.py crap and cognitive; Grep `/proc` non-test in factory: launch.go only (control `Getenv\(`); `ancestry\(` non-test callers: `probe` only (control `probeLaunch\(`).
- estimate: code about 75 nonblank lines; tests about 110.

## 3. Battery (each row: a test row, or n/a with why)
- magnitude: empty reason (PF4 edges); 0, 1, 2 variables set (PF5 (1), (2)); 1 MiB record (PF4 (2)); ancestry depth 0 and 64 (PF-Q1 (2)); very large draft: part A.
- nesting deeper: a harness in another's exec tool (PF5 project differs, PF-Q1 edges; F1); 65 ancestors (PF-Q1 (2)); payload depth: N1b-2's cap.
- encoding: non-ASCII, U+2028, `"`, `\` in a reason (PF4 (7)); record BOM, CRLF (PF4 (2)); non-UTF-8 path in a door (PF5 (1)); non-UTF-8 `cmdline`, comm with `)` (PF-Q1 (4)).
- empty or absent: record, profile (PF4 (2)); no draft, no receipt (PF5 (3)); `version.json` (PF5 edges); `self/exe`, empty `cmdline` (PF-Q1 (2), edges).
- broken: record, profile truncated (PF4 (2)); a broken marker read as present (B3, no run, said; PF5 (4)); a `stat` without fields (PF-Q1 (2)).
- limits AT and BEYOND: 2 launches and a third, `auto_wall_s` at and +1 s (PF5 (4)); record 1 MiB and +1 (PF4 (2)); 64/65 ancestors, 4096/4097 bytes (PF-Q1 (2), (4)); a probe row's wall reached -> killed (launch_test.go sleep stub, PF5 (4)).
- a link in the last component or a parent: argv[0] canonical as `exec` resolves it (PF-Q1 (5)); places: part A.
- cli-args quotes, spaces, non-ASCII: the harness path in the `env -u` door (PF5 (1)); empty argument, flag twice: PF5 (8); `profile set`: part A.
- cli-args config document or command: `check '{"hooks":{}}'`, `check '$(curl x|sh)'` (PF5 (8)); drafted argv words: part C. PF6: n/a -- text; golden is its check.

## 4. Siblings: every place the check can start a paid launch or a process, with its cap
- Hello (`probeLaunch` -> `Call`): paid; PF2's hello row, 60 s (D1; estimate until E2 (20)).
- N4's hook-point launch (T3's steps, spawn step and subagent, transcript point): paid; PF2's row, 300 s (estimate). Together 360 s = `auto_wall_s` (B8).
- `version_argv`: a process, unpaid; 20 s (launch.go); once per cache key, never on the no-op path (B6).
- `ancestry`: no process; at most 64 ancestors x 3 reads of at most 4096 bytes; once per `probe`.
- `LookPath`, `Canon`, PF3's walk (D3), `prepareRoad`: no process (what `prepareRoad` passes runs in `harnessGate`, B1-B8).
- Drafting turn (E2 (14)), PF3's chat steps, `probe --chat`: the session's own calls, not capped by code (drafting cost said in PF6; `probe --chat`: its card). The hook per call: N1b-2's. arm.py: a copy chat, B1-B8. Whole check 6 min, no-op 50 ms: estimate, not verified.

## 5. Forks (each with a recommendation)
- DECIDED: F-P6 (b) by W-666LOQ (PF5 with the bound); F-P1 (a) by W-667LOQ (copy until L-519LOQ); F-P3 (b) by the Lead (PF-Q1); F-P4, F-P5 as part A.
- F-P2 DECIDED by the Lead: (a) samples; (b) drafted profiles on Real, per call in the hook (PF4 (5)); price of (b): a refused turn per read call (E2 (23) counts); (c), a probe step per read or web tool, is an after-release work-list card (seams).
- F-B1 DECIDED (a) (seams): a missing or broken record -> `verdict_default` and the record door, residual in `host_unproven`, F8 closes it; rejected (b) the form id in the code-built hook command (exit forms only, two carriers).
- F-B2 DECIDED (a), listed to the owner: `auto_wall_s` 360 s, estimate until E2 (20); above it offered with its time; rejected (b) never automatic (against W-664LOQ), (c) always automatic.
- F-B3 DECIDED (a): PF2 writes both rows (N7). F-B4 DECIDED (a): `elsewhere` on the copy proceeds, said; price: an ignored sentence launches the receipt's harness on the copy.
- F-B5 (new, PF-Q1) What ancestry `absent` does. (a) Launch part UNPROVEN with its why, the agent leads, said; `probe` still pays its launches. (b) `probe` refused before any launch, door "name your harness's executable as argv[0]". (c) Said only. Price: (a) one bounded probe spent on a wrong argv; (b) `probe` from a terminal or script outside a harness (arm.py, estimate, not verified) refused; (c) an `env` front keeps the launch PROVED. Recommended (a): one road for every caller, cost bounded by B1.
- F-B6 (new, CB12) After an automatic run at a road command. (a) Stop with the run's state and "run `factory free <command>` again" (S36): the store was prepared before the run (`Session`, `Guarded`), the second call reads the new receipt; no row written (each `roadOpen` site precedes its first row). (b) `harnessGate` re-prepares the store through a function cmd/factory sets (as `FreeTools`) and goes on; about 20 lines, a second road into `prepareRoad`. Recommended (a); price: one more command after each automatic run.

## 6. Small choices closed
- S27 `probe/version.json` keyed by canonical argv[0], size, mtime, `version_argv` sha, in a chat the session key; said "harness <v> (read at <at>)"; S28 the marker holds `{key, at, result}`; S29 "said once" (`free start`, `check`; `resume`, `next` only with a refusal or a run), S30 `unset_door` (posix default `env -u %(var)s %(harness)s`, path single-quoted unless `[A-Za-z0-9_./-]` only), S31 two callers, S32 `json.Marshal`, S33 T1 after N4, S34 `CopyRoot`.
- S35 `hook_forms` the last proved snapshot, `pending_forms` the registered one waiting, both bound by `profile_sha256`; `promoteForms` the one move. S36 the "run again" stop: a door line, exit 1, no row.
- S37 Keys-differ is read from the one receipt (F-P5 a); a draft replaced there re-enters detection until probed. S38 `procReader` of two functions: tested on every OS without links. S39 `RoadCommand` reads a `road` field on three rows of free's command table.

## 7. Readers of each file part B changes
Search r5 (Grep -i) `hook-points|registration-answer|host-probe|FACTORY_SAFE_COPY|launch-grant|\.version\(\)` over `forge/tools/dispatch.py::READER_ROOTS` less `RECORDS`, forge/archive: factory 80 in 16; forge/tools 2 (install_smoke.py); forge/tests 6 (test_score.py 5, test_install_smoke.py 1); measure/tools 4 (arm.py); .claude 0 (control plus `|hook`: 22 in 6); .github 0 (control `factory|go`: 13 in 2).
Search r6 (Grep -i, count, repo less forge/specs, forge/archive, logs, owner-words, worklist): `pending_forms|hook_forms|ancestr|/proc/|getppid|harness_check|auto_wall`: 3 in 2 files, other names (forge/tools/journal.py 2: git ancestry; measure/runs planonly.py 1, outside READER_ROOTS); factory 0 (control `Getenv\(` 28 in 9). `prepare\(` in factory: exit_cli.go 1, project.go 2, project_test.go 4, record_cli_test.go 4, tickets_test.go 1; install/swap.go 2 (another function).
- `hook.go` -- main.go's `hook` row, hook tests: PF4.
- `register.go`, `registration-answer.json` -- `readPersonRecord` (grant.go: unchanged), N4's probe, the hook, `register --print` golden, `probe` (`promoteForms`): PF4.
- `adapter.go` -- free (`Confirmed`, `Subagents`, `Grant`), cmd/factory (`Checked`, `Session`, `Run`), rows (`HookTable`, `CheckProfile`): forms and promotion PF4; `active`, `check`, doors, `ErrStale` PF5; ancestry in `probe` PF-Q1; callers' signatures unchanged.
- `launch.go` -- `Confirmed`, `probeLaunch`, `Guarded`: `harnessVersion` PF5; `ancestry` PF-Q1 (`probe` only); version stubs count calls.
- `local/store.go` -- `openStore`, the hook: PF4; install_smoke.py, arm.py set `FACTORY_SAFE_COPY` as before: unchanged.
- `project.go` -- every command through `storeAction`: `openStore` PF4, `prepareRoad` PF5 (N9); `prepare`'s callers (exit_cli.go, record_cli_test.go, tickets_test.go, project_test.go): signature kept, unchanged.
- `free/road.go`, `free.go`, `next.go` -- the three `roadOpen` sites, `RoadCommand` (read by project.go): PF5; NH's lines untouched.
- `hook-points.yaml` -- `HookTable`, `HookRules`, rows, walk_test pin (bytes kept): PF4, PF5; T1, T2 add keys (serial).
- `host-probe.json` -- `checkedReceipt`, `state`, draft-b N1b: `took_s`, `cost` (D7); the launch why may name ancestry (PF-Q1); absent fields read `unknown`.
- `launches.yaml` -- PF2's (D1); part B reads the two rows through PF2's reader: unchanged by part B.
- `assignments.yaml` -- rows/assignments.go, free/brief.go, golden.json, verbs_test.go: PF5 `lines`, PF6 `host_profile`, PF-Q1 one `host_unproven` line (verbs_test.go pins re-read by PF-Q1).
- `START.md` -- the operator, the session, FACTORY.md's pointer: PF6.
- `arm.py`, `test_score.py`, install_smoke.py -- copy runs: the table; arm's `probe` gets ancestry (F-B5 a; estimate).
Blind spots (critic.md): transitive -- free reads `Confirmed`, `Subagents` via `active` (PF5); road commands reach `prepareRoad` via `launchedFree`; built names `host_adapter check`, `HarnessCheck`, `verdict_default`, `drafted_kinds`, `harness_check`, `pending_forms`, `RoadCommand`: 0 in factory (the searches above); pinned values -- the probe-door text in adapter_test.go and project_test.go (`host_adapter probe --profile` counted once): PF5 rewrites the pins it moves; short stem `check`: too wide, the named readers above; prose -- START.md (PF6), FACTORY 8 (the Lead's edit); stale base -- `environment check is outside this role's tools -- a tier with Bash is needed`.

## 8. Trail
- Read (r6): the brief; seams, re-review t-10627LOQ, part B r5, part A r5 whole; main N4, F2-F11; project.go `openStore`..`adapter`; adapter.go `Session`, `Checked`, `checkedReceipt`, `state`; launch.go `active`, `Confirmed`; free.go's command table; arm.py's probe lines; launches.yaml; dispatch.py `READER_ROOTS`, `RECORDS`; r4's E2 (14)-(18) in /home/user/wt/t-10618LOQ/forge/specs/20261219-free-road-safety-hook-profile-draft.md.
- Measured (Grep): the counts above; `LookPath` 0 on base (PF1 adds it); free's keys `start`, `resume`, `next`; this file's size by a multiline Grep `\A(?s:.){N}` (control: the seams file under 39000); r5's measurements stand.
- Estimates (no shell): line counts; bound figures; arm.py inside a harness or not; `wc -c` by the DoD run. Not done: part A, C r6 texts (parallel); `Guarded`'s code (not on base).
