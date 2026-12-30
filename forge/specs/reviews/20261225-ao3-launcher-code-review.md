# Code review: the launcher ready for ao3-wrapper (4ae0c7bc on 5c33c87e)

critic t-11037WZE, 25.12.2026.

verdict: fit_with_fixes -- four fixes before merge, none blocks: no price is wrong, no leak is missed, no unsafe stand passes
failure_class: capability

## Findings

All four are "fix before merge". Fixes 2 and 3 were tried together on a copy: 738 passed (both arm files, `test_seeded.py`, the price and stage-cost tests), all cards load as before.

1. **`measure/ao3-wrapper/runbook.md`, step 7: the forbidden-host script cannot be pasted.** The here-string is indented by four spaces. Extracted as it stands, Python stops with `IndentationError: unexpected indent` (run). PowerShell also accepts the closing `'@` only at the start of a line (language rule, not run here). Fork F5 rests on this check. It fails loudly, and the transcripts stay, so it does not block. With the indent removed, the script finds the quoted `curl -s "https://archiveofourown.org/x"` in a subagent transcript (run, also with a BOM in front). The launch command also shares a line with "7.", so that line cannot be pasted whole. Exact text, from step 7 to "Read each line", with the here-string at column 0:

   ````
   7. The paid run:
       python -B measure/tools/arm.py launch --prepared $d
      No server and none of the plugins qa-factory, backlog, cost-band:
       (Select-String -Path $d/harness/raw-0.jsonl '"mcp_servers":\[[^\]]*\]|"plugins":\[[^\]]*\]' -AllMatches).Matches.Value
      Every tool input that names the forbidden host, subagents included (paste from column 0, without the ``` lines):
   ```
   @'
   import pathlib, sys; sys.path.insert(0, "measure/tools"); import arm
   d = sys.argv[1]; files = [*pathlib.Path(d, "harness").glob("*.jsonl"), *arm.transcripts(arm.prepared_record(d)["work"])]
   assert len(files) > 1, "no transcript found"
   for f in files:
       for t in arm.tool_inputs(f.read_text(encoding="utf-8", errors="replace")):
           if "archiveofourown" in t: print(f.name, repr(t[:300]))
   '@ | python -B - $d
   ```
   ````
   (The three-space offset of this list item is not part of the text.) Test row: none, a runbook has no door; the file stays under 60 lines.

2. **`measure/tools/arm.py`, `card_values_why` and `env_why`: a value that is not text passes or ends in a traceback.** This is the builder's silent choice on `model`, and it went the unsafe way.
   - `model: 5` or `model: [a]`: the card loads and `prepare` returns 0. `launch` then dies with `TypeError: expected str, bytes or os.PathLike object, not int`, after the `harness` folder is made. The next launch says "launched already", so the prepared arm is lost. No money is spent. Older than this diff, but the new check hides it with `str(...)`.
   - `env: {1: x}`: `load_card` itself ends in `TypeError`. New road. YAML reads the names `NO` and `ON` as booleans, so an ordinary card can reach it.
   - `stand.script: 5` and `stand.root: 5` load.

   Exact text, at the top of `card_values_why`:
   ```python
   for name, v in (("model", card["model"]), ("stand.script", card["stand"].get("script")), ("stand.root", card["stand"].get("root"))):
       if v is not None and not isinstance(v, str):
           return "`%s` must be text" % name
   ```
   then `card["model"].lower()` in place of `str(card["model"]).lower()`; in `env_why`: `all(type(n) is str and ENV_NAME.fullmatch(n) and type(v) is str for n, v in env.items())`, the form its `unset` check already has.
   Test rows in `test_load_card_refusals`: `model: 5` -> `` `model` must be text ``; `stand: {"script": 5}` -> `` `stand.script` must be text ``; `env: {1: "x"}` -> `env must be a non-empty map of NAME to text`.

3. **`measure/tools/price.py`, `read_rows`: a rates file that is not UTF-8 is still a traceback.** A UTF-16 copy (what `>` of Windows PowerShell writes) gives `UnicodeDecodeError` through `session_money`. Every other damage tried now ends as `unmeasured`. `read_rows` serves the money road, the collect road and `stage_cost.py`, so the fix belongs there. The file is outside this node's owns: the Lead widens the round. Exact text:
   ```python
   try:
       with open(path, encoding="utf-8") as f:
           lines = f.read().splitlines()
   except UnicodeDecodeError as exc:
       raise ratchets.Refuse("%s: not UTF-8 text (%s)" % (path, exc))
   ```
   Test row: beside `test_damaged_rates_leave_the_money_unmeasured`, a UTF-16 file read by the real `read_rows` -> `ratchets.Refuse`, `not UTF-8 text`.

4. **`measure/tools/arm.py`, docstring of `leaks`: the residual is understated.** `head -5 ../*.json`, `head -5 ../prep*` and `grep -rn stand ..` do name a path and are not seen either (run). The code follows C7 as written; only the sentence is wrong. Exact text: "a read that does not spell the file's path (`cd .. && head -5 prepare.json`, `../*.json`, `grep -r x ..`) stays unseen unless it prints a phrase". Test row: none, text only.

## Verdict lines

N1: fit_with_fixes -- 2; unknown field, `unknown` value, family name, pin form, pin mismatch with the C10 door, and a key with no place all refuse as written; a dirty source is refused before the pin
N2: fit_with_fixes -- 2 (`stand.script`); every edge of the table ran as asked
N3: fit_with_fixes -- 2 (`env` names); C5, C6 and C14 hold; no resolved value in any file of the arm folder or any captured output
N4: fit -- both cards load; the MyBooks prompt equals LOCAL-1's, 4204 characters; the ao3 prompt has no open placeholder and no forge path
N5: fit_with_fixes -- T1 to T10 and the C12 rows are there; fixes 2 and 3 add four rows
N6: fit_with_fixes -- 1 (C2); C3, C8, C9 and C15 stand as amended; 53 lines, ASCII only
fix A (session id): fit -- exact text of the review, with its row
fix B (`use_of`): fit -- exact text of the review; the raising and the wrong-type rows are there
rates fix: fit_with_fixes -- 3; row damage is `unmeasured: rates refused (...)`, on the base it was a traceback
card_env_why, with_card_env, expected_lines, priced: fit -- each is a part of a named check, cut out for the complexity limit; `with_card_env` is one road for launch and answer
silent choice, a numeric `model` compared as text: fit_with_fixes -- 2
silent choice, `commit: {}` loads: fit -- it pins nothing, the same as no `commit`, which the spec passes; `commit: null` is refused
logic beyond the spec and the amendments: none -- the four helpers carry only specified behaviour
Tests: fit_with_fixes -- three mutants killed; each row's expected value has a named source; test lines (183) stay near the code lines; no duplicate row found
one road: fit -- the projects differ in card data only; no project name is in `arm.py`; the two new lists (`CARD_FIELDS`, `RESET_ACTIONS`) refuse with a door
factory node: none -- no `factory/` file changes
otherwise: fit_with_fixes -- tried: card field `foo` and `5`; action `wipe`, null, a list; status with a missing line, a bad exit, no output, another emulator; `mcp_config` `None`, ` none`, `NONE`; stand empty, root only, `script: none` with a root; model as number or list (2); env name as number (2); rates as UTF-16 (3)
VARIETY: fit_with_fixes -- unknown values refuse before a clone, except 2
similar and friction: fit -- the complexity figures agree with my own count within two (highest `session_money` 19, unchanged from the base, and `load_card`, `stand_why`, `leaks` 18; limit 20)
Architecture: fit -- prepare.json gains `stand_reset` and `card_env`; the producer (`prepare`) and the readers (`write_reset`, `harness_env`) were run both ways; an older record with a root still gives `seed` and the arm
DUPLICATION AND CONSISTENCY: none found -- `env_why`, `resolve`, `script_argv`, `strings`, `family_names` are reused; read: the whole diff, grep of `rates refused` and `read_rows` over `measure` and `forge/tools`
CODE QUALITY: fit -- longest changed function 31 lines (`load_card`), no dead branch
Ratchets: not measured -- `gh run list --branch w/t-11036WZE` printed nothing; the diff changes no ratchet file
class completeness: walked value type, null, empty, case, spaces, nesting for each new field; damage forms of the rates file (15); spellings of a `prepare.json` read (10)

## Measured

- **Loads.** Base against new: 17 free-path cards and both D-4 cards give the same dict. The two project cards were refused on the base (`sources` absent) and load now.
- **Prices.** A frozen copy of today's transcripts (26 files, 434 calls): 48.9920333 USD on both commits; totals, per-file figures and token sums are byte-equal.
- **Rootless stand, end to end** (temporary source, stand script and harness): exit 1, `boot_completed: 0`, `NO DEVICE` with exit 2, `emulator-5556` and empty output are all refused, no clone left. Unresolved reference: `env ADB does not resolve`; script gone: refused; neither leaves a `harness` folder, and a later launch works. The harness got the resolved values and no `--mcp-config`. `reset-stand.sh` passes the script's exit code (7) on. `recount` passes with the reference gone.
- **Reset text for ao3**: `test_write_reset_names_the_copy_only` holds the spec's three lines, green.
- **Leaks.** Of 18 commands, old against new differ only where the arm's own `prepare.json` is spelled out. `../stand.ps1`, `../prompt.md`, `../harness/...`, `../reset-stand.sh` are no leak.
- **Stand scripts.** None of the three uses its own folder, so the copy works. None holds a leak phrase of any of the 21 cards.
- **Arm `free+factory` on ao3** is refused: `a free+factory card gives knowledge_store`.
- An alias outside `family_names` (`opusplan`, `sonnet[1m]`) loads: the spec asks for that list, the one `seeded.py` uses. Both project cards hold exact ids.

## Seams

- `test_seeded.py`: 372 passed in the worktree. `resolve` and `child_env` are not edited; fix 2 touches `env_why`, which also reads `launch.endpoints`: `test_seeded.py` is green with it.
- `stage_cost.py`: the functions it reads are unchanged except the `use_of` split; prices are equal.
- `measure/free-path/road/stages.py` and `lens.py` pass `mcp_config` of prepare.json on as a path. They read records of their own cards, which name a file; no fix is owed.

## Unproven without the owner's computer

PowerShell from the root of `C:/QAFactory/forge2-repo`, with `$s`, `$d`, `$w`, `$bash` as in the runbook:
- the four status strings, `dev-27` above all: `powershell -NoProfile -ExecutionPolicy Bypass -File $s -Action status; $LASTEXITCODE`
- the pin, a clean source, no phrase in the product: the three `git -C C:/QAFactory/ao3-wrapper` commands of step 2
- `task/` is not ignored by the product: `git -C C:/QAFactory/ao3-wrapper check-ignore task/LOCAL-1.md` prints nothing
- both cards on the real paths: the two `prepare ... --dry-run` commands of step 3 (here both stop at `source ...: absent`, as they must)
- the variables and the command: `python -B measure/tools/arm.py launch --prepared $d --dry-run`
- Git Bash and the copied script: `Push-Location $w; & $bash ../reset-stand.sh; $LASTEXITCODE; & $bash ../status-stand.sh; $LASTEXITCODE; Pop-Location`
- a login without user plugins, and the host search as fixed: step 7, or the short session of step 6 before it

## Probe

`python -B forge/tools/mutate_once.py --root <clone> --target measure/tools/arm.py`, three runs. The same tests were green unmutated before. Each mutant failed on an assertion, not on import; `git status --porcelain` was empty after. My output filter cut the runner's `outcome:` line, so "killed" is read from the FAILED lines.
1. `or under(p, own)` dropped in `leaks`: `test_the_past_reset_value_and_the_arm_record_are_leaks` fails (`[] == ['/x/r/free/prepare.json']`).
2. `if missing or code` -> `if missing`: `test_a_rootless_stand_is_prechecked`, the exit 1 row, fails.
3. `recount` resolves `card_env`: `test_the_card_env_is_recorded_as_templates` fails (`2 == 0`).

## Trail

Read: the header; the spec with section 11; the plan review; decisions rows 10 to 16, 20 to 22; findings A and B; the whole diff; `arm.py` from `resolved` to `main`, `load_card`, `prepare`; `price.py::read_rows`; the ao3 `stand.ps1`; `U3/runbook-win.md`.

Run, in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-launch-2` (clones `old`, `new`, `mut`, `trial`): `loads.py`, `prompt.py`, `fz.py` (field values), `e2e.py`, `lk.py` (leaks), `rates.py`, `rates2.py`, `cx.py` (complexity), `tr.py` (the trial of fixes 2 and 3); `real.py` of the usage re-review for the prices.
- DoD command in the worktree: `392 passed in 29.93s` (the builder's 366 is the first two files: 83 + 283); `git status --porcelain` empty at the end.

Not checked: the builder's red-before run (36 failed) and its `ci.py --local`.
