# Review of the ao3 launcher spec (t-11027WZE, plan gate)

verdict: blocker -- fixes 1 to 4 block; all are local text, no redesign, every fork stands
failure_class: spec

I built the plan as written on a scratch clone (nodes N1 to N4, no tests). 21 cards load, the existing tests stay green unedited (285 passed), and both project cards fill clean prompts.

## Findings and fixes

1. **Blocks. N2, `load_card`: a stand map with no `script`.** With `script` left out of the ao3 card and `reset_action` and `precheck_expect` kept, the card loads (run). `stand_row` then returns `none`: no precheck of the real site, and a paid run on a stand nobody checked. `stand: {}` and `stand: {root: ...}` load too. Text for N2: "`stand` as a map must hold `script`. Absent or null -> refused: ``project card <path>: `stand.script` absent; door: name the script, or write `stand: none` ``. `script: none` beside any other stand key -> refused, naming that key." All 19 cards with a stand name a script (counted), so none is lost.
2. **Blocks. Section 6 step 7: the search for the forbidden host.** `curl[^"]*archiveofourown` misses a quoted URL: in the raw file `curl -s \"https://archiveofourown.org/...` has a `"` before the host (run: 0 hits). It also misses other tools and subagent transcripts. F5 rests on this check. Replace the last command by:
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
   "Read each line; a request to the host voids the run, a fixture or a search of the code does not." (Its loop, without the assert, prints the quoted case; run.)
3. **Blocks. Section 6, first line: "the window prepared by 'Once'".** "Once" of `U3/runbook-win.md` also holds steps 1 and 2: they build a package, apply the U3 seed patch to the MyBooks stand and rebuild it. Text: "run only the first code block of 'Once' (the lines before its step 1), without its `$s` and `$app` line".
4. **Blocks. N1 to N3: `load_card` goes over the CRAP limit.** `crap_limit` is 20 (`forge/budgets.json`). By my own count `load_card` has complexity 15 today and 44 with the plan in one body. Text: "the checks go into helpers `card_fields_why`, `stand_why` and `card_values_why`, each returning None or the tail of a refusal, as `env_why` does; `load_card` only calls them". The ratchet itself was not run to its end.
5. **Fix before merge. N3: names arm.py reads from its own environment.** `CLAUDE_CONFIG_DIR` in card `env` is accepted. The harness would write its transcripts there, while `transcripts` and `own_space` read the parent's value. The leak scan would then see no subagent transcript and still print `none`. Text: "also refused, ignoring case: `CLAUDE_CONFIG_DIR`, `HOME`, `USERPROFILE`, `TEMP`, `TMP`, `TMPDIR`".
6. **Fix before merge. N3: two card names that differ only in case.** `PATH` and `Path` both pass `env_why`, and both stand in the result (run). Text: "two names equal ignoring case -> ``env <name>: named twice (Windows folds case)``".
7. **Fix before merge. Section 9, `prepare.json`.** The designer's line is half right. A whole read already voids the run, because the phrases are searched in tool results too. A partial read (`grep stand_script ../prepare.json`) gives no leak (run). Smallest rule, in `leaks`:
   ```
   own = arm + "/prepare.json"
   roots.append(own)
   outside = sorted(p for p in found if not under(p, arm) or under(p, own))
   ```
   With it the partial read is a leak and the 285 tests stay green (run). Residual, for the docstring: `cd .. && head -5 prepare.json` names no path and stays unseen.
8. **Fix before merge. Section 6 step 6: `bash` in PowerShell.** The carrier named (MyBooks runs) used the agent's own Bash tool, not her PowerShell, where `bash` may be WSL's or absent. Text: `$bash = Join-Path (Split-Path (Split-Path (Get-Command git).Source)) 'bin\bash.exe'; Test-Path $bash` prints True; then `& $bash ../reset-stand.sh` and `& $bash ../status-stand.sh`.
9. **Fix before merge. N4, `precheck_expect`.** The prompt promises `emulator-5554`; the check takes any emulator. Text: `"DEVICE: emulator-5554"`.
10. **Fix before merge. N1, the pin's door.** `stand.sh clone` takes the remote's newest commit, so a fresh Linux stand may stand off the pin. Text: ``door: git -C <path> checkout <pin>; another pin needs a truth table made for it``. A source with a detached HEAD prepares well (run).
11. **Fix before merge. N1, the edge "A placeholder renamed".** The check does not see a NEW placeholder that has no key, so "the agent never reads an unfilled placeholder" claims too much. Text: "a key with no place is refused; an unfilled placeholder is caught by T7 for the two project cards only".
12. **Fix before merge. Tests**: see (9).
13. **Not blocking. F2's cost line** names only ao3's comment. MyBooks' `stand.ps1` also says "comparison run" and `-Arm factory`, and its copy now lies where reading it voids nothing. Add that.
14. **Not blocking. `recount` refuses when a card `env` reference does not resolve** (run), though it only reads kept files. Text: "`recount` takes the dropped names without resolving `card_env`".
15. **Not blocking. Section 6 step 7 checks plugins and servers after the money is spent.** One short session with the same flags in an empty folder, read at its `init` line, answers it before.

## Verdict lines

N1: fit_with_fixes -- 4, 10, 11
N2: blocker -- 1; the scripts, the copy, exit codes and "no `harness` folder after a refusal" ran as written
N3: fit_with_fixes -- 5, 6, 14
N4: fit_with_fixes -- 9; the MyBooks prompt equals LOCAL-1's (4204 characters each); the phrase count gives `truth.yaml` and `disputed.md` only
N5: fit_with_fixes -- 12
N6: blocker -- it copies section 6, so 2, 3 and 8

F1: fit -- A; the equality T7 asks for holds. Rows of this card differ from LOCAL-1's in `env` and `truth_version`, so `compare` refuses them: say so in the card
F2: fit_with_fixes -- A; 13
F3: fit_with_fixes -- A; 10
F4: fit -- A; `run_arm.py` in `measure/runs/20261222-memory-recall` has the strict flag and no `--mcp-config`, and its `result.md` reports finished runs
F5: blocker -- A stands only with fix 2

(1) fit -- 17 free-path cards and both D-4 cards load; the two lists refuse no top-level key and no `stand` key of theirs. Refused today and by the plan: the two project cards (`source`, `allowed_tools`; `stand.mcp_config`, `stand.commands_per_arm`, `stand.expected_status`), which N4 rewrites.
(2) fit_with_fixes -- the pin changes `prepare`, `prepare --seed` and `--dry-run` (run: refused, nothing made). A seed goes into the clone, so the seeded cards pass. `launch`, `answer`, `recount` and `collect` read prepare.json and never the card: unchanged. All 19 cards pin the same two full ids and leave no source unpinned, so no past form is refused; a source that moved is (fix 10).
(3) fit -- neither MyBooks script uses its own folder or name. The working folder becomes the arm folder; both scripts call npm with an absolute `--prefix`. On her computer the command keeps `-Action seed -Arm free -StandRoot ...`; only the script path changes. An old prepare.json gives the same (run). `lens.py` copies the whole arm folder, so its reset still works.
(4) fit_with_fixes -- the text of N2 came out exactly; `reset` and `status` are in the script's ValidateSet. Three of the four strings are printed literally by `stand.ps1`; `dev-27` can only come from the installed version name (not proven). Fix 9.
(5) fit_with_fixes -- `{env:GH_TOKEN}`, the three token names and the effort names are refused; `KEYSTORE` passes, since only references are tested. `{env:GH_PAT}` passes: the known limit of `CREDENTIAL`. Fixes 5, 6.
(6) fit -- the old value gives exactly `/c/QAFactory/forge2-repo/measure/ao3-wrapper/stand/stand.ps1`; backslashes are seen only with `WINDOWS` True (False gives `[]`), so T2 must set it as T1 does.
(7) fit_with_fixes -- closed in this node by fix 7.
(8) fit -- not now. `compare` reads an absent field as different, so every kept row would stop comparing with new ones. prepare.json already records the list, so nothing is lost. Proposed node (id from the Lead, owner Lead): `compare` reads the two harness lists from the prepare.json files.
(9) fit_with_fixes -- weakest first: T8 (its card is mostly replaced by the wrapper), T5's text half (T4 runs the same code). Add, before T8:
   - T1 also globs `measure/mybooks/seeded/card*.yaml`; today's patterns miss the D-4 cards;
   - T6: a stand with no `script`; `env` with `PATH` and `Path`; `env` with `CLAUDE_CONFIG_DIR`;
   - a record with a root and no `stand_reset` still gives `seed` and the arm (an N2 edge with no row);
   - `grep x ../prepare.json` is a leak, `bash ../reset-stand.sh` is not;
   - prepare.json holds the `env` templates, not resolved values; two cards that differ in `env` compare unequal in `env`.
(10) blocker -- 2, 3 and 8. The rest reads as valid PowerShell; no PowerShell here, so by reading only.

one road: fit -- the projects differ only in data (`root`, `mcp_config`); no project name reaches the code
factory node: none -- no `factory/` file changes
otherwise: blocker -- cases tried: absent script (fix 1), unknown card field, action `wipe`, one missing status line, bad exit, off-pin source, `None` for `none`, new placeholder (fix 11)
VARIETY: fit_with_fixes -- unknown values refuse before a clone; fix 1 is the one that passes
similar and friction: fit_with_fixes -- the prepare.json line is corrected by fix 7; the friction (prompt equality) is now measured
DUPLICATION AND CONSISTENCY: fit -- `env_why`, `resolve`, `script_argv` and `launch.family_names` are reused. The case-folding merge of `harness_env` repeats two lines of `child_env`; that function also applies `local_why`, so no shared helper is asked
CODE QUALITY: fix 4
class completeness: stand map (absent, empty, root only, `none`), env names (case, credential, effort, own-space), prepare.json reads (whole, part, relative, glob), pin (moved, dry run, seed, detached)

## Seams

L-641HJZ edits `transcript_calls`, `session_money` and, by its note, `tool_inputs` and `result_of`. This plan edits none of them. Fix 7 is in `leaks`, which calls `tool_inputs` through `scan_paths`: no shared function. Both change `test_arm_prepare.py` (there `test_recount`); merge one after the other. `seeded.py` uses `resolve` and `child_env`: no change; `test_seeded.py` is green on the scratch build.

## Not proven without her computer

- `dev-27` and the status exit: `powershell -NoProfile -ExecutionPolicy Bypass -File measure/ao3-wrapper/stand/stand.ps1 -Action status; $LASTEXITCODE`
- the phrases absent from the product, the pin, a clean source: the three commands of section 6 step 2
- `task/` not ignored by the product: `git -C C:/QAFactory/ao3-wrapper check-ignore task/LOCAL-1.md` prints nothing
- Git Bash and the two scripts: section 6 step 6 with fix 8
- user plugins dropped while login is kept: section 6 step 7, or fix 15 before it

## Trail

Read: the spec, decisions rows 10 to 16, record L-642CWD; `arm.py` (card, prepare, launch and leak code); both cards, prompts and stand scripts; LOCAL-1's card, prompt and runbook; `U3/runbook-win.md`; the D-4 cards and runbook; `run.sh`, part of `lens.py`; the arm.py tables of both test files; `run_arm.py`; greps of the L-641HJZ note.

Run (copies in `scratchpad/t-critic-launch-1`: `patch.py`, `cards.py`, `p1.py` to `p4.py`):
- the DoD command on the untouched tree: `285 passed in 25.07s`
- the plan built, with `test_seeded.py` added: `657 passed in 40.21s`; with fix 7: `285 passed in 25.09s`
- `test_thin_pass.py` and `test_prompt_templates.py` of `int-b` on the scratch build: `18 passed`
- `p1.py`: 19 of 21 cards load today, no key refused by the lists in those 19
- `p2.py`: `loaded 21`; no leak path and no phrase in any prompt; `T7 equal True 4204 4204`

probe: none -- a plan gate, no new behaviour in the tree
