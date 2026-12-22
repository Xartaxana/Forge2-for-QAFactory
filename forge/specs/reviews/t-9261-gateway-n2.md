# Critic t-9265: N2 of the Savant gateway plan (t-9261 at b77dc66)

Reviewed: `git -C C:/QAFactory/forge2-wt/t-9261 diff w/merge-1203b...w/t-9261` (b77dc66, 7 files, 302+ 26-) against plan part 2 section 4 and part 1 (1.2-1.7, R1-R7, Lead amendment W-357).

## Verdict lines

- N2 b77dc66 as a whole: blocker -- two safety checks pass inputs they claim to refuse (F1, F2); failure_class: spec (plan 4.1's `://` trigger and env-only credential scope), the fix is local to arm.py
- 4.1 arm.py: fit_with_fixes -- resolve, env_why, endpoint_why, read_spec, child_env, launch, run_cmd and fingerprint as written; local_why's trigger misses slash-less URLs (F1); hello is outside the credential test (F2)
- 4.2 seeded.py: fit_with_fixes -- LAUNCH/LAUNCH_TYPES, load_arms, projects_dir, endpoint_check order, run placement, spec_for, ALWAYS as written; dead `or` and an env-NAME collision with `hello` (F3); "env hello" text (F4)
- 4.3 arms.yaml: fit -- two equal rows as written; note added
- 4.4 sets.yaml: fit -- canary row appended last; check_set and set_folders accept it (Spot-checks)
- 4.5 fixtures/harness.py: fit -- mode `env` as written
- 4.6 T1: fit -- covers R6, C6, R4 as written; case-insensitive strip unguarded (F5)
- 4.6 T2: fit -- seven keys asserted, compare names `endpoint`
- 4.6 T3: fit_with_fixes -- all 12 listed rows present; no row for a missing X-Gateway-Timeout, a lowercase key (F5, F6)
- 4.6 T4: fit -- three rows, collect and launch --dry-run alike
- 4.6 T5: fit -- door arm.main, `start` absent, one version call
- 4.6 T6: fit -- five rows as listed
- 4.6 T7: fit -- both rows, canary == [builder/T1] within positive, ALWAYS list carries test_chat_gateway.py
- tests (Q5): fit_with_fixes -- killing power read row by mutant; two load-bearing mutants survive (F5, F6); expected values sourced; no duplicate row; no new file
- builder note `hello` tuple: fit -- chat_gateway.py `hello` returns `(status, info)` on both returns; coding to the tuple is right, the dispatch was wrong
- builder note `{env:A}` resolves when set: fit -- plan 4.1's ENV_REF has the default optional; committed sessions_dir carries `|~/.claude`, unaffected; T6 row 1 holds it
- builder note two refusal texts (non-dict env, non-list unset): fit -- spec-silent values, safe direction; a finding against the spec only (no T row names them), no builder fix
- builder note `hello` through local_why: fit_with_fixes -- the check is right, its text names an env variable that does not exist (F4)
- key and credential paths: fit -- traced below; the key never reaches a spec, launch.json, the judge, version or dry-run
- J1 reader parts / HEAD_DIGEST: fit -- untouched; HEAD_DIGEST equal in both trees (3e100b4f...)
- DUPLICATION AND CONSISTENCY: fit -- one resolver (seeded's ENV_REF gone), is_local and hello reused; the `[0-9a-f]{64}` literal also in refs.py:147 and seeded.py endpoint_check (three copies of a one-line pattern, no shared constant in measure/tools): no finding, below a helper
- CODE QUALITY: fit_with_fixes -- F3 (dead branch, collision); no function over 60 lines or 3 nesting levels (endpoint_check 26 lines)
- one road (Q12): fit -- the endpoint is a data row by model id, default no row = today's launch; no model, provider or harness name in code; no exclusion added or kept
- factory node: fit -- not a factory node (part 1 header: `factory/` untouched; `project differs:`/`free agent:` do not apply)
- architecture / VARIETY: fit -- I1, I2, I7, K2, Reuse, Judge (part 1 1.3) walked both ways below; an unknown value refuses before claim_dir or gives `unmeasured`, never a silent default
- seams: fit -- additive; sets.yaml row appended; seeded.py hunks outside L-124's `fresh`/`attempt`/tree paths and J1's readers
- hygiene: fit -- blobs LF in base and b77dc66 alike (autocrlf true), unchanged convention
- class completeness: R1's surface (Python's test vs Node's URL reading) walked: `\`, `@`, scheme, slash-less (F1); credential-reference surface walked over every template field of the row: env yes, hello no (F2); case of names walked: key, unset (F5); digest inputs walked (F6); dry-run, judge, version env walked (fit)
- probe: none -- no mutation runner with `--root` in forge 2 (tool: none yet) and the dispatch forbids mutating a copy (L-116); T rows read against named mutants instead

## Findings

F1 arm.py::local_why -- blocks. The trigger `"://" in value` misses URLs Node reads without `//`. Input: `ANTHROPIC_BASE_URL: "https:/api.anthropic.com"` -> local_why returns None (measured); Node `new URL("https:/api.anthropic.com").href` = `https://api.anthropic.com/` (measured); same for `http:\\evil.example` and `http:evil.example` -> `http://evil.example/`. The refusal text claims "not an http URL on 127.0.0.1" while the body passes a non-local URL: R1's own class (Python and Node read different hosts), a sibling form left. The examinee then calls a non-gateway endpoint while endpoint_check (which probes the separate `hello` template) passes and the fingerprint carries a gateway digest; plan 1.5 asks every new check to err toward a refusal. Fix: trigger on any scheme, e.g. `re.match(r"[A-Za-z][A-Za-z0-9+.-]*:", value)` (or `urlsplit(value).scheme`), then require `http` and `chat_gateway.is_local`; a value such as `gateway-local` stays free. One REFUSALS row `https:/api.anthropic.com`. failure_class: spec (plan 4.1 wrote the `://` trigger); the change widens it in the plan's own error direction, the decision is the Lead's.

F2 arm.py::endpoint_why / env_why -- blocks. The credential-reference test reads only `env`; `hello` is a template of the same row. Input: hello `http://127.0.0.1:1/api/hello?t={env:ANTHROPIC_API_KEY}` -> endpoint_why returns None (measured); endpoint_check resolves it with the shell's ANTHROPIC_API_KEY (allowed there by R6), the closed port gives `Refuse("endpoint M: no gateway answer at <url> ...")`, which prints the credential to stdout and into whatever captures seeded.py's output (run_exam.py logs). Part 1 1.4's row reads "`endpoints` row and spec env: ... `{env:X}` naming a credential refused". Fix: run the same CREDENTIAL test over `hello` in endpoint_why (one loop over the row's templates); one REFUSALS row.

F3 seeded.py::endpoint_check -- fix before merge. (a) `chat_gateway.hello(url, 5) or (None, None)`: hello returns a 2-tuple on both paths, the `or` arm is dead. (b) hello's URL is stored in `env` under the key `hello` and popped: a row whose env holds a NAME `hello` (ENV_NAME allows it) is overwritten, then removed, so the digest omits that variable and a changed value reuses earlier runs. Fix: keep the hello URL in its own variable; drop the `or`.

F4 seeded.py::endpoint_check (local_why call for hello) -- fix before merge. Text "endpoint M: env hello is not an http URL on 127.0.0.1" names an env variable `hello` that does not exist. Fix: let local_why take the label (`"env %s" % name` vs `"hello"`), or prefix in the caller.

F5 forge/tests/test_seeded.py::GW / REFUSALS -- fix before merge. Mutants `k == row["key"]` in endpoint_check and `k not in set(spec["unset"])` in child_env (case-sensitive) survive every row: all names are upper case and Windows os.environ keys are upper too. Load-bearing: P13 (plan 4.2 and 4.1 say case-insensitive). Fix: GW's second unset name `gw_test_other` with `GW_TEST_OTHER` setenv'd (T1 then kills the child_env mutant on both OSes); one REFUSALS row with key and unset `gw_test_secret` and `GW_TEST_SECRET` in the shell.

F6 forge/tests/test_seeded.py (digest and timeout) -- fix before merge. (a) A mutant digesting `[env, unset]` only (sha, upstream, timeout dropped) survives: T1 needs 64 hex, T2 feeds literal digests. Plan section 9: "a changed gateway or provider ends reuse" rests on it. (b) Dropping the `X-Gateway-Timeout missing` arm survives: no stub row omits it. Fix: `gateway()` takes the upstream value; one row compares endpoint_check's digest under two upstreams (differ); one REFUSALS row `"stub": "X-Gateway-Timeout"`. Both are spec-silent rows (T2/T3 did not list them): a finding against the spec's T list as much as the build.

## Seam and class notes

- L-124 and L-127 next touch seeded.py and sets.yaml: keep `ex.endpoint = endpoint_check(doc, model)` between `Exam(...)` and `claim_dir`, and the `command_key == "command"` guard in spec_for; the canary row is last in sets.yaml `sets`.
- N3 (EXAMS 10.3) should quote the refusal texts as merged after F1-F4.
- Missing mechanical layer: the witness given carries pytest only; plan 4.6 DoD's `subprocess` Grep and refs.py run are not attached (request to the builder; I read the diff: no new subprocess call site in measure/, only `env=env` added to run_cmd's existing call).

## Spot-checks

- Key path: spec_for adds only env, unset, endpoint (never `key`); T1 asserts `"key" not in` launch.json; env templates cannot reference a credential name (env_why, T3/T4); seeded.py refuses while the key is in its shell (case-insensitive), so call_arm's arm.py child, the judge and version calls inherit no key; child_env strips it again (T1 subprocess shows None).
- Credential path (ANTHROPIC_API_KEY): stays in seeded.py's env for the judge (env None = parent); stripped from the examinee by child_env (`unset`), never refused (R6, T1's GW_TEST_OTHER).
- Dry-run: launch returns before child_env; judge specs never get the row (`command_key` guard, judge at seeded.py judge/score paths uses `judge_command`); `judge` command builds an Exam without endpoint_check but calls spec_for only with `judge_command`.
- Reuse: fingerprint without `endpoint` is the 7 keys (T2); the dry-run probe (seeded.py arm_rows) gets the endpoint through spec_for, so reuse compares it.
- Red-before consistency: new rows 1+1+1+5+1+12+3 = 24, plus 3 test_tree_per_arm rows newly failing on the old ALWAYS = 27, matching the builder's 27; 442+27 = 469.
- `resolve` vs old projects_dir: same precheck and substitution; old regex required `|`, so `{env:A}` now resolves (note 2); double expanduser kept as before.
- canary: `check_set('canary')` -> canary, `set_folders` -> ['builder'] (measured).

## Trail

- Control run (DoD), t-9261, tree clean before and after: `python -B -m pytest forge/tests/test_seeded.py forge/tests/test_score.py -q -p no:cacheprovider -k "endpoint or resolve or refus or committed_data or fingerprint"` -> `131 passed, 338 deselected in 19.12s`.
- HEAD_DIGEST: merge-1203b and t-9261 both `3e100b4fc82162af5264fe632180832b1617d6c103b12154d7db06ee6ff923e4`.
- `node -e new URL(...)`: `"https:/api.anthropic.com" -> https://api.anthropic.com/`, `"http:\\evil.example" -> http://evil.example/`, `"http:evil.example" -> http://evil.example/`.
- `arm.local_why` on those three -> None; on `https://api.anthropic.com` -> the refusal (positive control). `arm.endpoint_why` with a credential in hello -> None; with a lowercase key in unset -> None.
- Line endings: committed blobs 0 CRLF in base and b77dc66 (git show | count), core.autocrlf true.
- Read: plan part 2 sections 4, 7-9; part 1 revision r2, Lead amendment, 1.2-1.7; chat_gateway.py is_local and hello; seeded.py run, spec_for, endpoint_check, judge, check_set; arm.py read_spec and the diff hunks; test_seeded.py and test_score.py diff hunks, cx fixture, TREE rows.
