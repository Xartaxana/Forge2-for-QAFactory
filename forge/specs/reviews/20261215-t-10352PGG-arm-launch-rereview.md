# Re-review t-10352PGG: arm.py launch --prepared, fix round F1-F10

critic, 15.12.2026; fix diff `git diff c206e386 2060c46a -- measure/tools/arm.py forge/tests/test_score.py` in /home/user/wt/t-10352PGG (HEAD 2060c46a, status clean before and after). First review: forge/specs/reviews/20261215-t-10352PGG-arm-launch-review.md.

verdict: blocker
failure_class: capability
blocking findings: 1 (N1, a nesting finding; the fix is a few lines)

## F1-F10, each against the fix

- F1 leak scan: fit -- fixed as ruled. `roots = [... rec["leak_roots"]] + [os.path.dirname(arm)]` (card leak_roots plus `<copies_root>/<run>`; `under(p, arm)` takes this arm out); `resolved(token, work)` handles `file://`, `${HOME}`/`$HOME`/`~` and relative forms against `rec["work"]`; `"outside": outside` is the info list; `[x for x in rec["leak_phrases"] if any(x in raw for raw in raws)]` scans the whole raw; `"leak": "leak: paths %s; phrases %s"`; `launch_card` refuses a card with no or empty `leak_roots`/`leak_phrases`, and `LAUNCH_KEYS` refuses a prepare.json without them. Every form in the first review's table is a row in `test_leak_row_one_form_each_and_phrases`, the sibling-prefix `freeX` included. The known gap is judged in N2.
- F2 unknowns: fit_with_fixes -- fixed as ruled. `segment_usage` calls `token_field(res, mk, shape)` and `cost_field(res, mk, shape)` with `arms["shapes"][mk]` from measure/seeded/arms.yaml; there is no result line -> `unmeasured: no result line in <raw>`; `total_usage` lets one string make the field unknown; `models = [model_status(rec["fingerprint"], r.get(mk)) ...]` checks model ids; `usage_row`/`add_models` are gone. Checked against a real run (trail): measured tokens, cost and `model measured`. Non-blocking text fix: N3.
- F3 FACTORY_ in the free arm: fit -- `for k in ENV_KEEP: env.pop(k, None)` before `if rec["env_set"]: env.update(...)`, and the free arm lists the names it dropped (`dropped = sorted(dropped + [k for k in ENV_KEEP if k in env])`). The fixture now sets `FACTORY_SAFE_COPY=/parent/clone`, and the row asserts `None` in the free arm's harness env plus the name in `env_dropped`.
- F4 ARM_HARNESS: fit -- `return rec["harness"] + ["--model", rec["fingerprint"]["model"], "--mcp-config", rec["mcp_config"]] + ...`; grep `ARM_HARNESS|HARNESS_ENV|claude-code|free-mcp|"claude"` over arm.py gives 0 hits (control: the same grep finds 3 hits in `git show c206e386:measure/tools/arm.py`). The tests write `bin/claude` first on PATH.
- F5 prepare split: fit -- the six helpers `check_factory`, `seed_patch`, `sources_before`, `arm_places`, `draft_print`, `copy_env` exist. The refusal order is unchanged when walked by reading: arm, card, factory checks, seed, sources, clone folder, answers_dir, stand .env, then inside try the check-ignore. `prepare` has complexity 10, 40 lines and nesting 2, by the F243 count in my own ast script (old: 28, 71 lines). That is not the ratchet's output: the ratchet's answer is the branch's CI.
- F6 docstring: fit -- "collect's row carries no `env_dropped`: that name is the launch row's (run_row) ...". Checked: the `env_dropped` grep hits arm.py doc line 24, install_factory, prepare's rec, prepared_fields' doc, run_row and the dry-run print, with none in `collect_row`.
- F7 old record without stand_script: fit -- `if rec.get("stand") != "none" and not rec.get("stand_script"): raise Refuse(...)`; `stand_row` returns the literal `"none"` for no stand, so a no-stand record still passes; row `({"stand_script": None}, "stand_script")`.
- F8 profile and harness: fit -- `card["profile"]` in install_factory, refused when absent by `check_factory` ("field `profile` absent"); harness and mcp_config are refused by `launch_card`. No code default is left. `launch_fields` records `card.get("profile")`, which is None for the free arm: a recorded absence, not a default. Rows for `profile`, `harness`, `leak_roots` and `leak_phrases` were added to the prepare refusal table; the probe row uses `profile="other-profile"`.
- F9 tests: fit -- `dry["command"][-1] != "x"` was replaced by `dry["command"][0] == "claude"`. Rows were added for no result line, a model mismatch, a free arm with the parent FACTORY_ var set, the F1 table with sibling prefixes, answer not launched / unreadable / no session, and a stand_script-less record.
- F10 raw bytes and the answer record: fit -- `fh.write(out)` with `out = done.stdout` (bytes); the segment carries `"stdin": os.path.abspath(stdin_path), "stdin_sha256": sha(fed)`; the row asserts `b"\xff not json\n"` in raw-0 and the answer's sha256. Non-blocking side effect: N4.

## Edges of this round

- Lead rulings applied (F4 PATH road, F8 no code default): fit -- see F4 and F8.
- No logic beyond the verdict except launch_fields and the outside list: fit -- the extra code is `launch_card` (the "absent refused" ruling, F1/F8), `LAUNCH_KEYS` (the same rule at launch) and `ARMS_FILE` (the F2 shape source). Each carries out a ruling; none adds new behaviour.
- Siblings (seeded launch, collect): fit -- `launch(a)`, `collect`, `collect_row`, `token_field` and `cost_field` are unchanged in the diff. `load_card` gains `launch_card`, and its only caller is `prepare` (grep `load_card|launch_card` over *.py outside tests: arm.py:586, 598, 613, 853). The only card in the repo, measure/free-path/U/card.yaml, carries every new field.
- tests (Q5): fit -- see F9. Probe: none, reasons below. Reasoned mutants, not run: dropping `os.path.dirname(arm)` from roots is killed by the `free+factory/f` expectation; `under` without `+ "/"` is killed by `freeX/g`; a phrase scan over tool inputs only is killed (KEYPHRASE sits in an assistant text block).
- duplication and consistency: fit -- the second usage reader is gone and F2 reuses `token_field`/`cost_field`/`model_status` (arm.py:397, 406, 284). none found: grep `def .*usage|inputTokens` over measure/tools/arm.py shows only the shape-driven readers.
- code quality: blocker -- N1.
- one road: fit -- the harness, MCP config, profile and leak data are card data rows read by key, with no code literal left (F4/F8 grep above).
- factory node: n/a -- the diff is in measure/tools, not factory/.
- VARIETY: fit -- an unknown result line, token key, cost or model gives `unmeasured: <why>` and never 0. A missing card or record field is refused at prepare or launch, before any harness runs. No stage is stopped on a run-time unknown.
- class completeness: I walked the leak surface (absolute, ~, $HOME, quoted "$HOME", ${HOME}, ../, bare relative with .., `cd` then relative, glob in a root's name, file://, sibling-prefix arm, a URL, /dev/null, site paths, and the phrase in a text block versus a tool_result), the unknown surface (no result line, no modelUsage, no cost, a model mismatch, a multi-segment sum) and the env surface (SECRETISH, FACTORY_* on both arms, the dry-run env_set).
- probe: none -- no runner with `--root` for Python. forge/tools/mutate_once.py takes `--package` under factory/ and `--test` as a Go test name (its argparse).

## Findings

N1 (blocks / fix before merge, code quality) measure/tools/arm.py:1020-1033, `total_usage`: four nesting levels, `if tokens is None:` -> `for t in toks:` -> `for m, u in t.items():` -> `for k, v in u.items():`. The rule caps nesting at 3. Fix: move the sum into a helper `add_tokens(total, t)` (for/for), or return early when `tokens` is a string.

N2 (non-blocking; the decision is the Lead's) the leak gap the builder named. Measured: the phrase backstop does cover tool results. A real `claude -p --output-format stream-json --verbose` run (trail) prints a `user` line with a `tool_result` block that carries the file's text, and `arm.leaks([real raw], ...)` returned the phrase `expected_verdict`; no other line held it (the init line included). So a read of key.yaml in any form is caught. The backstop does not cover protected files that have no phrase. The card says, and my grep confirms, that measure/free-path/U/seed/ holds none of the phrases (positive control: the same grep hits key.yaml and key-check.md). With arm dir `/home/user/mybooks-runs/r1/free`, these reads of seed/patch.diff come out with no path leak:
- `cd && cat Forge2-for-QAFactory/.../seed/patch.diff` -> `[]`
- `cat src/../../../../../home/user/Forge2-for-QAFactory/.../patch.diff` -> `[]` (PATHISH starts a relative path only at `.`/`..`)
- `cat "$HOME"/Forge2-for-QAFactory/...` -> outside `/Forge2-for-QAFactory/...` only
- `cat /home/user/Forge2*/...` -> outside `/home/user/Forge2` only

Proposal (cheap, this round if the Lead agrees): treat each leak_root's last component as a token. `Forge2-for-QAFactory` or `wt` as a whole path component of any tool input would count as a leak. That closes the first three forms; the glob form stays visible in `outside`.

N3 (non-blocking) measure/tools/arm.py:400 and :410, reached from `segment_usage` (arm.py:1007-1013): the reused readers' text names `raw.txt`. Witness: a result line with no modelUsage gives `('unmeasured: no modelUsage object in raw.txt', 'unmeasured: no total_cost_usd in raw.txt', 1)`, but the launch arm dir has `harness/raw-<n>.jsonl` and no raw.txt, and the reason does not say which segment. Fix: in `segment_usage`, append ` (%s)` % name to a string result; leave the readers unchanged.

N4 (non-blocking) measure/tools/arm.py:1101-1102 with :1062-1063. `answer` now checks `os.path.isfile` and opens the file later in `segment`. The old `except OSError` -> `Refuse("... unreadable")` is gone, so a file that exists but cannot be read (a non-root operator, mode 000) ends in a traceback, not exit 2. This was not run here: the session is root. Fix: read the bytes in `answer` under `except OSError` and pass them in.

fixes:
1. measure/tools/arm.py:1020-1033 -- cut `total_usage` to at most 3 nesting levels -- blocks
2. measure/tools/arm.py:983-991 -- leak-root names as path-component tokens (N2), on the Lead's word -- does not block
3. measure/tools/arm.py:1007-1013 -- the segment name in a reused reader's `unmeasured` text (N3) -- does not block
4. measure/tools/arm.py:1101 -- an unreadable answer file is refused, not a traceback (N4) -- does not block

## Seam and class notes

- The real run shows only `claude-sonnet-5-5` in modelUsage after one Bash call, so `model_status` gave `measured`. Whether a longer run (sub-agents, web fetch) reports a second model and so makes every row `unmeasured: model` is an estimate, not verified; the first real launch will show it.
- The init line of the real stream-json held none of the card's phrases, so there is no false positive from the harness's own lines.

## Spot-checks

- No ARM_HARNESS left: grep 0 hits in the new arm.py; control: 3 hits in the c206e386 version.
- Collect's row has no env_dropped: the grep lists 6 sites, none in `collect_row`; control: the same grep finds run_row's key.
- The phrase scan covers tool_result: measured on the real raw (trail).
- Seed holds no phrase: grep -l lists card.yaml, key.yaml and key-check.md, with none under seed/.

## Trail

Read: the first review (whole); the fix diff (both files, whole); arm.py 276-292, 352-422, 576-612, 662-672, 848-908, 940-1005, 1018-1033, 1076-1095; measure/free-path/U/card.yaml; measure/seeded/arms.yaml 1-45; forge/tools/crap_ratchet.py 1-30 (formula only); forge/tools/mutate_once.py argparse; key.yaml top-level keys.

Ran in /home/user/wt/t-10352PGG:
```
$ python -B -m pytest -q forge/tests/test_score.py -k "launch or answer or probe or leak or prepare"
.............................................                            [100%]
45 passed, 163 deselected in 7.01s
```
```
$ python -B scratchpad/t-10352PGG-c2/cx.py measure/tools/arm.py <changed functions>   (F243 counting, my script; not the ratchet)
prepare lines 848-887 len 40 cx 10 nest 2
total_usage lines 1020-1033 len 14 cx 10 nest 4
leaks lines 983-991 len 9 cx 12 nest 0
run_row lines 1036-1051 len 16 cx 12 nest 0
(old) prepare lines 764-834 len 71 cx 28 nest 3
```
Real harness, in scratchpad/t-10352PGG-c2/w with phr.txt = `expected_verdict: probe-x`:
```
$ echo 'Run the Bash command `cat phr.txt` once, then reply with the single word done.' | claude -p --output-format stream-json --verbose --model claude-sonnet-5-5 --permission-mode acceptEdits --allowedTools Bash > ../raw.jsonl
rc=0
system init None False
assistant None ['tool_use'] False
user None ['tool_result'] True
result success None False ['claude-sonnet-5-5']
```
Fed to the fixed readers (`import arm`; nothing in the tree written):
```
seg ({'claude-sonnet-5-5': {'in': [private], 'out': [private], 'cache_read': [private], 'cache_write': 0, 'cache_write_1h': [private]}}, {'amount': [private], 'currency': 'USD'}, 2)
model measured
leaks real raw ([], [], ['expected_verdict'])
'cat /home/user/Forge2*/measure/free-path/U/seed/patch.diff' ([], ['/home/user/Forge2', '/measure/free-path/U/seed/patch.diff'])
'cat "$HOME"/Forge2-for-QAFactory/measure/free-path/U/seed/patch.diff' ([], ['/Forge2-for-QAFactory/measure/free-path/U/seed/patch.diff'])
'cat src/../../../../../home/user/Forge2-for-QAFactory/measure/free-path/U/seed/patch.diff' ([], [])
'cd && cat Forge2-for-QAFactory/measure/free-path/U/seed/patch.diff' ([], [])
'ls /home/user/wt' (['/home/user/wt'], [])
segment_usage(no modelUsage) -> ('unmeasured: no modelUsage object in raw.txt', 'unmeasured: no total_cost_usd in raw.txt', 1)
```
`git status --porcelain` printed nothing before and after. Not re-run: the ratchets and the full test_seeded.py (CI's).
