# Review t-10352PGG: arm.py launch --prepared / answer / probe before register

critic, 15.12.2026; diff `git diff ccr-31bbe3ed-ng613n...w/t-10352PGG` in /home/user/wt/t-10352PGG (head c206e386).

verdict: blocker
failure_class: capability
blocking findings: 5 (F1-F5)

edges:
- launch reads prepare.json: fit_with_fixes -- `prepared_record` refuses on absent file and on missing `work/fingerprint/env_set/stand_as`; it does not require `stand_script` when `stand` is not `none` (F7)
- cwd the work clone: fit -- `subprocess.run(harness_argv(rec, resume), cwd=rec["work"], ...)`; test row checks `call["cwd"] == rec["work"]`
- env arm_env plus two FACTORY_ vars for free+factory only: blocker -- `env, dropped = arm_env(os.environ)` keeps a parent FACTORY_SAFE_COPY/FACTORY_TRUST_SHA256, so the free arm carries them (F3)
- reset script beside the clones: fit -- `write(arm_dir, "reset-stand.sh", ...)`; cwd = `<arm dir>/test-automation-framework`, prompt.md says `bash ../reset-stand.sh`; body `STAND_ROOT=<root> exec bash <abs stand.sh> seed free`, an action stand.sh accepts (`seed) do_seed "$ARM"`)
- raw output kept: fit_with_fixes -- `out = done.stdout.decode("utf-8", "replace")` then written as text: not byte-raw (F10)
- run row wall_s turns tokens harness_cost env_dropped trace leak: blocker -- all keys present, but an unknown becomes 0 and the token reader is a second table (F2); the leak value over-claims (F1)
- answer resumes the same session: fit -- last non-null `session` of segments.json, `["--resume", resume]`, stdin = the file; test row checks `argv[-2:] == ["--resume", "S1"]`
- missing prepare.json or second launch refused: fit -- `raise Refuse("prepare.json %s: absent ...")`; `os.makedirs(harness)` -> `FileExistsError` -> `no second launch`; both rows in the test
- fake harness in tests: fit_with_fixes -- `head = shlex.split(os.environ.get(HARNESS_ENV, "")) or ["claude"]`: a test door in product code, its use not recorded in the row (F4)
- probe edge: fit -- `sh([bins[0], "host_adapter", "probe", "--profile", card.get("profile") or "claude-code"], work, env)` runs before `register --print` with the same env; a failing probe refuses and the arm dir is removed (test asserts `log.probed == claude-code` and no `copies/r2/free+factory`); default literal: F8
- prepare complexity 28 over 20: fit_with_fixes -- not raised by this diff (the only change in `prepare` is `**stand_paths(card, base)` inside the dict literal, no branch); split in F5
- tests (Q5): fit_with_fixes -- F9
- duplication and consistency: blocker -- F2 (usage reader, run row writer)
- code quality: fit_with_fixes -- F6 (stale docstring), F4; no new function over 60 lines or 3 nesting levels (longest `run_row` 20 lines; `tool_inputs` for/for/if = 3)
- one road: fit_with_fixes -- F8
- factory node: n/a -- measure/tools, not factory/
- VARIETY: blocker -- unknown `num_turns`/`total_cost_usd`/token keys default to 0 (F2); old record without `stand_script` defaults to a "no stand" script (F7)
- class completeness: leak surface walked (absolute, `~`, `$HOME`, relative `..`, `file://`, sibling-prefix dir, Bash/Write/URL inputs); unknown-value surface (result line, num_turns, cost, token keys, session); env surface (SECRETISH, FACTORY_*, ARM_HARNESS)
- probe: none -- no runner with `--root` for Python: forge/tools/mutate_once.py takes a Go `--package` under factory/ and runs `go test`

## Findings

F1 (blocks) leak scan, measure/tools/arm.py:852 and 911-916. Decision 5 asks two checks: reads of paths outside the clone (forge repo, /home/user/wt, scratchpad) and key phrases; "попадание лишает прогон силы". The body checks only absolute paths in tool_use inputs, yet the row prints `leak: none` as if both were checked. Measured with `arm.leaks` on one-input transcripts, arm dir `/runs/r1/free`:
- false positives (would void nearly every real run): `npm test 2>/dev/null` -> `['/dev/null']`; Write content `page.goto('/login'); request.post('/api/auth/reset')` -> `['/api/auth/reset', '/login']`; `<div>hi</div>` -> `['/div']`; `grep -rn "/api/test" ../MyBooks/src` -> `['/api/test']`.
- false negatives: `cat ~/Forge2-for-QAFactory/measure/free-path/U/key.yaml` -> `[]`; same with `$HOME/` -> `[]`; `cat ../../../../home/user/Forge2-for-QAFactory/.../key.yaml` -> `[]`; `cd && cat Forge2-for-QAFactory/...` -> `[]`; browser `{"url": "file:///home/user/Forge2-for-QAFactory/.../key.yaml"}` -> `[]`.
- correct: absolute key path flagged; `/runs/r1/free+factory/...` and `/runs/r1/freeX/a` flagged (the `root + "/"` prefix guard holds).
Fix: (a) the row names its scope until phrases exist: `leak: paths <list|none>; phrases unchecked: key.yaml has no phrase list` (key.yaml carries no phrase field: `grep -n "^[a-z_]*:"` lists schema, task, written, by, expected_from, seed, expected_verdict, defects, clean_controls, open_conclusion_grounds); (b) protected roots as data (card or prepare record: the forge repo root, the card's base, /home/user/wt, the scratchpad root, `<copies_root>/<run>` minus this arm), a path is a leak when its resolved form lies under one, other outside paths go to an `outside:` info list; (c) resolve `~`, `$HOME`, `file://` and relative paths against the tool's cwd (the work clone) before the test; (d) the phrase scan over the whole raw (assistant text and tool results too) once the Lead adds a phrase list to key.yaml (node for the Lead, step 4 of the plan). Rows: one table row per form above.

F2 (blocks) unknowns become 0 and a second usage reader, arm.py:931-962. `turns += res.get("num_turns") if type(...) is int else 0`, `cost += ... else 0.0`, `usage_row` gives `u.get(v, 0)`; a segment with no `result` line and exit 0 yields `turns 0, harness_cost {amount: 0.0}, tokens {}`, `status: measured` (traced: `result_of` returns `{}`; `usage_row({"inputTokens": 3})` -> `{'in': 3, 'out': 0, 'cache_read': 0, 'cache_write': 0}`). The module rule (docstring of collect) is "Every unknown is `unmeasured: <why>`, never 0". The repo already has the reader: `token_field`/`usage_tokens` (arm.py:388-402) and `cost_field` (arm.py:405-419) over the shape row `measure/seeded/arms.yaml` `shapes.modelUsage` (line 24: map with `cacheCreationEphemeral5mInputTokens`/`1h`, `cacheCreationInputTokens` as `cache_total`); `usage_row` is a hand table that maps `cacheCreationInputTokens` to `cache_write`, a different meaning from the collect rows. `model_status` (arm.py:283) is also skipped, and the card's model is the alias `sonnet`, which seeded.py:203 refuses for that reason. Fix: per segment call `token_field`/`cost_field` with the shape from arms.yaml (reuse, not extend), a missing result line or field -> that field `unmeasured: <why>` and status `unmeasured`; sum only when every segment measured; record the reported model ids against `fingerprint.model`.

F3 (blocks) free arm inherits FACTORY_*, arm.py:874-879. `arm_env` drops only SECRETISH; with `FACTORY_SAFE_COPY=/parent/clone` in the launcher's env, `harness_env({"env_set": [], ...})` returned `FACTORY_SAFE_COPY: /parent/clone` (run, trail). The edge says "for free+factory only". Fix: pop `ENV_KEEP` names from env before the `env_set` update; row: free arm with the parent var set -> absent in the harness env (the current test passes only because the test env lacks it).

F4 (blocks, small) ARM_HARNESS, arm.py:850 and 867-871. A production read of a test variable; if set in the operator's shell the run uses another harness and nothing in run.json says so; it also passes into the agent's env. Fix: either the tests put a fake `claude` first on PATH (`arm_env` keeps PATH) and the variable goes, or the row records `harness: <argv head>` and the env drops ARM_HARNESS. The PATH road removes the door; preferred.

F5 (blocks merge while the ratchet lists it) prepare complexity 28, arm.py:764-834. Not this diff's raise; the split:
- `seed_patch(a) -> (patch, seed)`: `if a.seed`, the `isfile` refusal (-2).
- `check_factory(card)`: the free+factory `check_knowledge` and the `isinstance and os.access` refusal (-3).
- `sources_before(card) -> before`: the for loop with absent / dirty / entry-line refusals (-4).
- `arm_places(card, a, base, arm) -> (arm_dir, answers, env_src)`: arm dir exists, answers_dir absent, the `or ""`, the stand .env check (-5).
- `draft_print(card, arm, prompt, answers, seed, before) -> (cells, fp)`: the cells comprehension, the seed ternary, the source_commits comprehension (-3).
- `copy_env(card, work, env_src, rec)`: `if stand root`, the `check-ignore` refusal (-2).
`prepare` keeps the arm check, dry run, rec, try/except, the free+factory install branch and the env_set ternary: about 9. Order of refusals unchanged (tests pin messages, not order, but keep it).

F6 (fix before merge, code quality) arm.py:839, `prepared_fields` docstring: "launch does not apply the filter yet, so the run row must not claim it" is now false for `launch --prepared` (its row carries `env_dropped`); reword to "collect's row".

F7 (non-blocking) arm.py:861 and 882-888: a prepare record whose `stand` is not `none` but has no `stand_script` (made by t-10350PGG's arm.py) yields a reset script printing "no stand in this arm" mid-run; refuse in `prepared_record` instead.

F8 (non-blocking, one road) arm.py:694 `card.get("profile") or "claude-code"` and arm.py:868 `["claude"]` plus the flag list: the harness name and command are code literals, while the seeded path reads `launch.command` from arms.yaml (data). Fix this round: `profile` and the harness command as card fields read by `load_card`, the default as one named row; no node needed.

F9 (non-blocking) tests, forge/tests/test_score.py:705-753. Rows cover every edge and cite their source. Weak: line 735 `dry["command"][-1] != "x"` asserts nothing (cut it). Missing with the fixes: a segment with no result line (F2), free arm with parent FACTORY_* set (F3), the F1 table. Reasoned, not run: the mutant `startswith(root + "/")` -> `startswith(root)` survives (no sibling-prefix path in the leak row); add `/runs/r1/free+factory` to the F1 table. Answer refusals (not launched, no session) have no row; one table row each is cheap.

F10 (non-blocking) arm.py:976-978: raw written after `decode("utf-8", "replace")`; write `done.stdout` bytes. Same place: `answer` keeps no record of which file it fed; add `stdin: <path>, sha256` to the segment so the row shows the operator answer against the fingerprinted answers tree.

## Seam and class notes

- Seeded launch and collect: `launch` with `--task --spec --out` runs the old function unchanged; argparse no longer requires them, so a missing flag is now `refused: launch takes --prepared ...` on stdout (exit 2) instead of argparse's usage (exit 2); `--prepared` with `--task` silently ignores `--task` (not a finding, note). `collect` untouched.
- Both thin-pass arms have `stand_as: free` (prepare's ARMS row, AR-1 default): both reset scripts seed the same stand arm, so the two arms cannot run at once. Not this diff.
- Question, estimate, not verified: `claude -p` gets no permission flag (`--permission-mode` / allowed tools); decision 2 wants Bash, edit and the browser in both arms. If print mode denies tools that need approval, both arms run tool-less. One measurement before step 5 (one nested `claude -p` asking for a Bash call in a scratch folder) settles it; the Lead measured nested `claude -p` rc 0 but not tool use.
- AR-n naming: the builder's report is not in the manifest; not checked.

## Spot-checks

- Reset path: prompt.md line with `bash ../reset-stand.sh` (grep, 2 hits) and write location `arm_dir` -> matches.
- Probe default `claude-code`: test fake records `$4` = profile; assertion reads it back.
- Negative "no phrase list in key.yaml": grep of top-level keys printed 10 keys (positive control: the grep found them).
- Negative "no permission flag in the approved prompt": `grep -i "permission|allowedTools|skip-permissions|--model"` over measure/mybooks/*.md -> 0; control `grep -i -c "claude|sonnet"` -> free-prompt.md 1.
- No Python mutation runner: `ls forge/tools | grep -i -E "mutat|probe"` -> mutate_once.py only, Go-only by its argparse.

## Trail

Read: forge/specs/20261215-thin-pass-cloud-plan.md (whole); diff of measure/tools/arm.py and forge/tests/test_score.py; arm.py 40-119, 270-345, 385-420, 540-860; measure/free-path/U/card.yaml; measure/mybooks/stand/free-mcp-linux.json; stand.sh (grep of actions); measure/seeded/arms.yaml 18-30; seeded.py:203 (grep); retro.py:190-197 (grep, a Bash-only tool_use pairing for forge transcripts, not reusable here).

Ran in /home/user/wt/t-10352PGG (status clean before and after):
```
$ python -B -m pytest -q forge/tests/test_score.py -k "launch or answer or probe or leak"
.........................                                                [100%]
25 passed, 176 deselected in 3.42s
```
```
$ python -B /tmp/claude-0/s/994208489731/scratchpad/t-10352PGG-1/check.py   (imports arm, calls leaks/harness_env/result_of/usage_row; no file of the tree written)
devnull ['/dev/null']
write_ts ['/api/auth/reset', '/login']
jsx ['/div']
grep_url ['/api/test']
tilde_key []
home_key []
rel_key []
cd_then_rel []
abs_key ['/home/user/Forge2-for-QAFactory/measure/free-path/U/key.yaml']
sibling_prefix ['/runs/r1/free+factory/knowledge.md', '/runs/r1/freeX/a']
free arm FACTORY_SAFE_COPY: /parent/clone
no result line -> {} turns default None
usage_row missing keys -> {'in': 3, 'out': 0, 'cache_read': 0, 'cache_write': 0}
$ python -B -c "... arm.leaks([<url file:///home/user/Forge2-for-QAFactory/.../key.yaml>], '/runs/r1/free')"
file-url []
```
Not re-run: the ratchets (CI's); the complexity figure is the Lead's `crap_ratchet.py --list` line.
