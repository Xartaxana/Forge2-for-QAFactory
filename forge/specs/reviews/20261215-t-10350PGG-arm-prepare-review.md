# Review t-10350PGG: arm.py prepare for `free` and `free+factory` (critic, 15.12.2026)

Diff: /home/user/wt/t-10350PGG `git diff a7990099..06a53fd3` (measure/tools/arm.py +293, forge/tests/test_score.py +188). Read against plan 20261215-thin-pass-cloud-plan decisions 3-6, part2 C0-4, spec 20261212-c04-new-arms-spec sections 2, 4, K8-K10.

verdict: blocker

failure_class: spec (F1, F2 come from the dispatch's env edge: a regex wider than plan decision 4, and "listed in the run row" before any code drops them); the rest are capability, none blocking.

- measure/tools/arm.py prepare/install_factory/compare_cli: blocker -- the env filter breaks git once applied (F1), and the run row reports names as dropped although nothing drops them (F2); the other findings are fixes in this round
- forge/tests/test_score.py prepare rows: fit_with_fixes -- collect's re-read (`prepared_fields`) has no test row (F10)
- one road: fit -- ARMS rows are data; the arm names are the only branch; `stand_as` sits in a constant beside ARMS (F11)
- factory node: n/a -- forge measuring tool; spec section 1 carries `project differs:` and `free agent:`
- VARIETY: fit_with_fixes -- four silent defaults on unknown input (F3, F4, F5, F8); none stops a stage
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- second tree-hash form (F6); `git` wrapper twin noted
- CODE QUALITY: fit_with_fixes -- `prepare` is 88 lines (F9); unclosed handles (F6)
- class completeness: walked the "unknown input read into the fingerprint or record without a presence check" surface across every card field prepare reads (answers_dir, truth_version, stand, stand root .env, context exit code, register exit code, knowledge key form, factory, seed); also env names against the measured container env. `truth_version` absent gives `null` in the fingerprint (the card allows it; noted, not a finding).
- probe: none -- the one runner, forge/tools/mutate_once.py, runs Go tests only (`--package` under factory/, `go test`); no runner with `--root` exists for a Python target. The dispatch asked for mutants on a COPY, but the critic rule forbids copies made by hand, so no mutant ran. In their place, behaviour spot-checks S1-S9 ran the UNMODIFIED arm.py from a scratch test file. The worktree `git status --porcelain` was empty before and after.

## Findings

F1 (blocks; spec) measure/tools/arm.py::SECRETISH (line 51), ::arm_env. Plan decision 4 names three variables: GH_TOKEN, GITHUB_TOKEN and CLOUDSDK_AUTH_ACCESS_TOKEN. The dispatch widened that to the regex TOKEN|SECRET|KEY|CREDENTIAL. In this container the regex drops GIT_CONFIG_KEY_0..2 but keeps GIT_CONFIG_COUNT=3. Input: `arm.arm_env(os.environ)[0]` used as the env of `git status --porcelain` -> `rc 128 error: missing config key GIT_CONFIG_KEY_0 / fatal: unable to parse command-line config`. So when the launch node applies this filter as designed, every git call in the arm fails. The regex also drops CLAUDE_SESSION_INGRESS_TOKEN_FILE and CLAUDE_CODE_MESSAGING_TOKEN, and the plan measured `claude -p` working with the full env (whether the harness needs those two: estimate, not verified). Fix (no new logic): `SECRETISH` becomes the exact-name tuple of plan decision 4, `arm_env` keeps a name unless it is in that tuple, and the `test_env_drop_and_listing` row changes with it. The Lead rules between the dispatch edge and the plan.

F2 (blocks; spec) measure/tools/arm.py::prepare line 772 and ::prepared_fields line 790. `env_dropped` is computed from `os.environ` and copied into the run row by `collect`, but no code drops those names. `launch` line 238 passes `os.environ` minus only the effort names. `install_factory` line 676 runs the factory with `{**os.environ, ...}`. S2: with GH_TOKEN=tok, prepare.json `env_dropped` lists GH_TOKEN, while the fake factory logged `install --digest GH_TOKEN=tok` and `install --project ... GH_TOKEN=tok`. The thin pass's run rows would then show decision 4 as met when it is not. The named deviation ("launch does not yet read prepare.json") causes the gap; it does not excuse a record that says the opposite. Fix (no new logic): drop the `env_dropped` key from `prepared_fields`' dict, and record it in prepare.json as `env_to_drop`, until the launch node applies the filter (that node gets the F1 tuple).

F3 (fix before merge) measure/tools/arm.py::install_factory line 689. A failing `context --free` with `knowledge: []` passes silently as the empty block. S1: the fake context exits 1 -> prepare exit 0, fingerprint `knowledge` = sha256(b""). The `register` exit code is read (through `parse_register("")`), but this one is not. Fix: `if code: raise Refuse("factory context --free failed")` before the cut, the form of the `knowledge add` refusal at line 685.

F4 (fix before merge) measure/tools/arm.py::prepare line 755. A missing per-arm `.env` is skipped silently. S3: delete stand/arm-free/tests/.env -> prepare exit 0, no `env_file` in the record, no .env in the clone. The clarification says the .env IS copied. Fix: when `stand.root` is named and the file is absent, refuse naming `env_src`.

F5 (fix before merge) measure/tools/arm.py::prepare line 729 with ::tree_sha. A missing `answers_dir` hashes as an empty tree. S4: `answers_dir: nowhere` -> exit 0, `answers` = sha256(b""), so two arms with the same typo compare equal. Fix: refuse when `os.path.exists(...)` is false, before the hash.

F6 (fix before merge) measure/tools/arm.py::tree_sha line 565. The hash concatenates name and raw bytes with no length or digest, so two different trees collide. S9: tree {a:"1", b:"2"} and tree {a:"1b\0" "2"} -> `tree_sha` equal: True. The `package` and `answers` cells rest on it. The repo already has a sound form: measure/tools/seeded.py::digest (line 427), `name\0` + sha256(data). seeded.py imports arm, so arm cannot import it back; use the same form here. Same line: `open(full, "rb").read()` leaves the handle open; read inside `with`.

F7 (fix before merge) measure/tools/arm.py::prepare line 704. The knowledge-key form misses three cases. (a) A row `-` (C3-6's stdin mark) is accepted. S5: `knowledge: ["-"]` -> exit 0, `knowledge add --text - ...` called. The card says refused "as a map row is". (b) `knowledge:` null, a string or a map -> "row 0 is not a string". S6. The card asks for a refusal naming the KEY, with door "write `knowledge:` as a list of strings, `[]` for none". (c) A row refusal has no door. The card's door is "quote the row as one string". Fix: add `or r == "-"` to `bad`, and split the message in two with the card's door texts.

F8 (non-blocking; card edge, not a dispatch edge) measure/tools/arm.py::stand_row line 639. `stand: none` crashes. S8: `AttributeError 'str' object has no attribute 'get'`, a traceback rather than a refusal, while the card names `stand: none` a legal value. Fix: read `card["stand"]` as `{"script": "none"}` when it is the string `none`.

F9 (fix before merge; quality) measure/tools/arm.py::prepare, lines 694-781, 88 lines (over 60). Fix: move the clone loop plus the seed (lines ~742-752) and the record tail (lines ~766-776) into two helpers, without changing behaviour.

F10 (fix before merge; tests) forge/tests/test_score.py. No row reaches `prepared_fields`. That leaves the card's test line "source changed -> unscored" and the dispatch edge "names listed in the run row" unpinned. Reasoned, not run: flipping `!=` in `moved`, or returning `{}`, survives the whole file. S7 shows the behaviour holds today: `trace: source changed: MyBooks` after an untracked file in the source. Fix: one row. A prepared `free` run, then the source made dirty, then `arm.prepared_fields({"prepare": p})["trace"] == "source changed: MyBooks"`, plus the unchanged case.

F11 (non-blocking) measure/tools/arm.py line 536 `ARMS_STAND`. `stand_as` is a column of spec section 2's ARMS table, but here it is a module constant beside ARMS. Fix: add a `stand_as` cell to both ARMS rows and read it from `ARMS[arm]` (not in CELLS, since it is not a fingerprint cell).

F12 (non-blocking) measure/tools/arm.py::install_factory. The card's KNOWLEDGE WRITE says the cut block is kept "as `knowledge.md` in the run folder". It is not written; free+pages+knowledge (later) reads it. Fix: write the cut bytes to `<arm_dir>/knowledge.md` beside prompt.md.

F13 (non-blocking) The commit message names no invariant, although the diff touches P8 (no trace), P31 (one road, ARMS) and AR-1 (`stand_as` default). The builder's report was not attached to my dispatch, so if it names them this is void.

## Dispatch edges

| edge | held/broken | pinned by |
|---|---|---|
| dirty source refused before clone | held | test_prepare_refuses_and_leaves_no_clone[free-dirty] |
| clone folder exists refused | held | [free-"again"] |
| seed not applying -> refused, no clone; applying -> folded, clean | held | [free-seed bad]; test_free_factory_positive_path (1 commit, status "", app.txt two) |
| key.yaml never copied | held (prepare reads only patch.diff from the seed; copies only .env) | positive path `not list(d.rglob("key.yaml"))` |
| free clone with .light-factory or entry line refused | held | [free-pkg_source]; the clone entry-line branch is reachable only on a source race (the source check fires first): unpinned |
| source with entry line refused, both arms | held | [free-entry_source], [free+factory-entry_source] |
| register --print no line / no place refuses | held | test_free_factory_refuses_bad_prints rows 1-3 |
| `knowledge:` absent refused with door | held | [free+factory-knowledge DEL] |
| `[]` -> empty block sha256 | held, but also on a failed context (F3) | test_empty_knowledge_is_the_empty_block |
| non-string row refused naming it | held by index; null/non-list misnamed (F7) | [knowledge a,3] |
| source HEAD+status equal before/after | held | `state()` asserts in the refusal table and the positive path |
| env names dropped except two, listed in run row | broken (F1, F2) | test_env_drop_and_listing (pure function only); run-row listing unpinned |
| other arm refused not built | held | [factory] |
| fixtures only | held (bash fake factory, echo stand) | all rows |
| clarification: app+tests side by side, tests = work with package/entry, seed -> app, .env -> tests | held; a missing .env passes silently (F4) | positive path |

Named deviations against the plan: installing from the card's factory executable matches decision 3 ("factory install from main"). The fixed FENCE and COMMON strings are carried by the measured print (fence at its line 13, common line at line 16, read). `--by session` is left open by the plan and accepted. `launch` not reading prepare.json matches decision 6, but makes F2.

## Seam and class notes

- ENTRY_MARK twin: factory/data/craft-pages.yaml `common.entry_line` ends "(light-factory entry)" (read), and adapter.go:490 prints `entry place: %s\n%s` (read). The fixture REG mirrors that form. If the factory changes the suffix, `holds_entry` passes a contaminated source silently (unsafe direction), while `parse_register` refuses (safe). No reader check binds the twin. That belongs to the launch/C4-13 owner as a node; it is not fixed here.
- Both thin-pass arms take stand arm `free` (stand.sh knows `factory|free`). So the 2+2 runs share one app and database and must run in series, with a reseed between runs. That is the Lead's run order, step 5.
- Cross-arm compare behaves as spec a3: free vs free+factory may differ in package, entry_line, skills and knowledge; `--allow prompt` is refused. An old row missing a field is named by `compare`'s `a.get != b.get`.
- Duplication: arm.py::git vs measure/tools/seeded.py::git (line 347) differ in form (-C vs cwd, with an identity config). Convergence is not required here because seeded imports arm. Tokenizer: none; refusal text uses the existing `Refuse`; path resolver: none.
- CI: the branch is not on origin (`git ls-remote` empty, `gh run list` empty), so the ratchets were not read.

## Spot-checks

- The narrow test is green (tail below). The fixture's REG and CTX forms match adapter.go:490 and the measured print, which serves as the positive control that the fixtures are realistic.
- S1-S9 (scratchpad/t-10350PGG-1/test_spot.py, test_spot2.py; outputs quoted in F1-F8, F10).
- A negative claim, "no Python tree hash besides tree_sha", was checked with `grep -rn "os.walk\|def tree_sha\|def digest"` over measure/ and forge/tools. That grep found seeded.py::digest (positive control: it matched arm.py:560 too).

## Trail

- Read: plan 20261215 whole; C0-4 card lines (prepare, No trace, Fingerprint, keys, edges, test); new-arms spec lines 50-108, 116-130, 220-234; arm.py diff whole, lines 238, 259-302, 339-345; seeded.py 345-440; install.go 22-121; adapter.go 470-495; craft-pages.yaml line 13; stand.sh grep; measured print grep.
- `python -B -m pytest -q forge/tests/test_score.py` (worktree): `191 passed in 6.25s`.
- `python -B -m pytest -q -s -p no:cacheprovider test_spot.py test_spot2.py` (scratch): `7 passed`, `2 passed`; lines S1 `0 ... knowledge True`; S2 `env_dropped [... 'GH_TOKEN' ...]`, log `install --digest GH_TOKEN=tok`; S3 `0 False False`; S4 `0 True`; S5 `0 ... knowledge add --text -`; S6 `2 refused: ... row 0 is not a string`; S7 `trace: source changed: MyBooks`; S8 `raised AttributeError`; S9 `True`.
- `arm_env(os.environ)` + `git status --porcelain`: `rc 128 error: missing config key GIT_CONFIG_KEY_0`.
- Before and after every run: `git -C /home/user/wt/t-10350PGG status --porcelain` printed nothing.
