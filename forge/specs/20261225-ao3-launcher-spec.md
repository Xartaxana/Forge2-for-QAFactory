# The launcher ready for ao3-wrapper: rootless stand, one card form, leak roots (L-642CWD, card C0-4)

designer t-11018WZE, 25.12.2026. Status: draft, for the Lead's acceptance and a plan critic.
Memory: stand with no root; project card; leak roots -- not available (the archive is absent in the cloud container). Owner words on ao3: W-787CWD, W-788CWD.

## 0. Result

`measure/tools/arm.py` reads ONE card form. Both `measure/ao3-wrapper/project.yaml` and `measure/mybooks/project.yaml` are written in it. The ao3 agent gets `bash ../reset-stand.sh` and `bash ../status-stand.sh`, which name no path of the forge. Six nodes, one builder, one worktree, in the order N1, N2, N3, N4, N5, N6.

| Brief item | Nodes | Forks |
|---|---|---|
| a. reset and status for a rootless stand | N2, N4 | F2 |
| b. leak roots and phrases of ao3 | N4 | none |
| c. reader gaps, one card form | N1, N3, N4 | F1, F3, F4, F5 |
| d. a filled prompt names no protected path | N5 | none |

## 1. Scope

owns: `measure/tools/arm.py`, `measure/ao3-wrapper/project.yaml`, `measure/ao3-wrapper/runbook.md` (new), `measure/mybooks/project.yaml`, `forge/tests/test_arm_prepare.py`, `forge/tests/test_score.py`.

Not touched: `measure/tools/seeded.py`, `forge/tools`, `forge/hooks`, `.claude/agents`, `factory/`, `measure/ao3-wrapper/truth.yaml` (frozen), `measure/ao3-wrapper/free-prompt.md`, both `stand.ps1` and `stand.sh` (byte copies pinned in SOURCES.md), every `measure/free-path/*/card*.yaml`, the seeded road (`launch --task`, `collect`).

Variety walk (frame spec, section 1):
- axis 1 (repositories): held by key `sources`, one or many; a project with one source is a list of one.
- axis 7 (stand): held by keys `stand.root`, `stand.reset_action`, `stand.precheck_expect`; no code reads a project's name. A stand outside these forms is refused with its door.
- axis 8 (harness): held by keys `harness` and `mcp_config`; `none` is a value for every project.
- the other axes: none -- the change is in the forge's own measuring launcher.

Checks added, with owner and class: card fields, stand form, commit pin, prompt keys = data (code), shape and presence. Status lines = data (code), safety (the real site stays unreachable). Prompt against leak roots = data (code), xref.

Direction of error: every doubt refuses BEFORE a clone or a paid session. No branch turns an unknown into a pass or into a default.

## 2. Nodes

### N1. One card form (`load_card`, `launch_card`, `sources_before`, `fill_prompt`)

Two constants beside `ARMS`:

- `CARD_FIELDS` (read by code): name, sources, work, seed_target, commit, copies_root, model, profile, harness, mcp_config, leak_roots, leak_phrases, prompt_template, prompt_values, answers_dir, truth_version, factory_mode, factory, knowledge_store, knowledge, stand, env.
- `CARD_DATA` (operator data, never read by code): schema, story, truth, arm_order, forbidden_hosts, machine_notes.

`load_card`, right after the "not a map" check, in this order:
1. A top-level field in neither list is refused: ``project card <path>: field `<f>` is not read; door: <door>``. The door comes from one small dict: `source` -> ``write `sources: [{name, path}]` and `work` ``; `allowed_tools` -> ``name the tools in `harness` after --allowedTools``. Any other field -> `remove it, or add it to arm.py CARD_FIELDS or CARD_DATA`.
2. A top-level field whose value is the text `unknown` is refused with today's words ``field `<f>` absent or unknown``, the first one in card order.
3. The present required-field loop, unchanged.

`launch_card` additions, after the present checks (texts start `project card <path>: `):
- `mcp_config: none` with no `--strict-mcp-config` in `harness` -> ``mcp_config is `none` but `harness` lacks --strict-mcp-config``. Without the flag the person's own MCP servers would reach the arm.
- `mcp_config` is `none` in any other case or with spaces (`None`, ` none`) -> ``write `none` ``. Otherwise it would be joined into a file path.

`load_card` additions, after the `sources` checks:
- `model` in `launch.family_names` of `ARMS_FILE` (compare lower case, as `seeded.py::run_model` does) -> ``model `sonnet` is a family name; write the exact id the harness reports``. `model_status` compares the reported id, so an alias makes a paid run `unmeasured: model`.
- `commit`, when present, is a map; every key is a source name; every value fully matches `[0-9a-f]{40}` (quoted or not, it must be a string). Else refused naming `commit`.
- `env`, when present: see N3.
- `stand`: see N2.

`sources_before`: when `card.get("commit")` pins the source and its `head` differs -> `source <name> is at <head>, the card pins <pin>; door: bring the source to the pin; another pin needs a truth table made for it`. A card with no `commit`, or a source not named in it, passes as today. (Fork F3.)

`fill_prompt`: a key of `prompt_values` that is not in the cut text -> refused, ``prompt value `<first 60 characters of the key>` is not in the template``. Check each key just before its replace.

Edges:

| Edge | Expected | Invariant protected |
|---|---|---|
| Any of the cards under `measure/free-path/*/card*.yaml` | loads; same dict as before | those cards load unchanged |
| `knowledge: []` | loads | `check_knowledge` owns that field |
| A new project adds a field nobody reads | refused, named | a field is never thought to be enforced when it is not |
| `source` as one string | refused with its door | one form |
| `commit: unknown` | refused by step 2 | a copy of unknown bytes never scores |
| A pin of a source that is dirty as well | the dirty refusal comes first, as today | no order change for old refusals |
| A placeholder renamed in the template | refused, key named | the agent never reads an unfilled placeholder |

### N2. The stand with no root (`load_card`, `stand_row`, `stand_paths`, `write_reset`, `launch_prepared`)

Card fields in `stand`: `script`, `root`, `reset_action`, `precheck_expect`. Any other key -> ``project card <path>: `stand.<k>` is not read; door: `` + ``put it at the top level (mcp_config, forbidden_hosts, machine_notes) or in `stand.precheck_expect` ``.

- `reset_action`: closed list `RESET_ACTIONS = ("seed", "reset")`. Another value -> refused naming `stand.reset_action` and the two words; door: `add the script's word to arm.py RESET_ACTIONS`.
- `precheck_expect`: a non-empty list of non-empty strings, else refused naming the field.
- A script and no `root`: both fields are required. Text: ``a stand with no `root` needs `stand.reset_action` and `stand.precheck_expect` ``.
- A script with `root` and no new field: today's form, unchanged (action `seed`, the `arm <stand_as>` status row). A new field given beside `root` is used as given.
- `stand: none` or `script: none`: as today, no new field is asked for.

`stand_row`:
- With `precheck_expect`: run `status` (`script_argv` already leaves out `-Arm` and `-StandRoot` when they are absent). Refuse when the exit code is not 0 or an expected string stands in no output line. Text: ``stand precheck: `<first missing string>` is not in the status of <script> (exit <n>); door: start the stand, or reset it, then `prepare` again``. With every string found and a bad exit: `stand precheck: status of <script> gave exit <n>; ...`.
- Return the matched output lines joined with a newline. Never return the word `none`.
- Without `precheck_expect`: today's code.
- `prepare` calls it before `os.makedirs(arm_dir)`, so a refusal leaves no clone. Do not move the call.

`stand_paths`: add `"stand_reset": card["stand"].get("reset_action")`.

`write_reset(arm_dir, rec)`:
1. `action = rec.get("stand_reset") or ("seed" if rec.get("stand_root") else None)`. An older prepare.json has no `stand_reset` and always had a root.
2. No `stand_script` or no `action`: today's failing script, unchanged.
3. Copy the stand script's bytes to `<arm_dir>/stand<.ps1|.sh>`. An `OSError` -> `Refuse("stand script <path>: unreadable; door: restore it, then launch again")`.
4. Write `reset-stand.sh`: the shebang; `cd "$(dirname "$0")" || exit 1`; then the present `exec` line built by `script_argv("./stand" + ext, root, action, rec["stand_as"] if root else None)`. The `STAND_ROOT=<root> ` prefix stays for a non-ps1 script WITH a root only.
5. When there is no root, also write `status-stand.sh` the same way with the action `status` and no arm. A stand with a root gets none: its status prints the other arm's row, which would tell the agent of the comparison.

Exact text for the ao3 card:

```
#!/usr/bin/env bash
cd "$(dirname "$0")" || exit 1
exec powershell -NoProfile -ExecutionPolicy Bypass -File ./stand.ps1 -Action reset
```

`launch_prepared`: call `write_reset` before `os.makedirs(<arm dir>/harness)`, only when that folder is absent. A refusal must not leave the arm dir marked as launched. The "launched already" refusal stays as it is.

Edges:

| Edge | Expected | Invariant protected |
|---|---|---|
| ao3 status exits 1 (`CHECK FAILED`) with the other lines present | prepare refused | the real site stays unreachable |
| Exit 0, `boot_completed: 0` | refused, that string named | no paid run on a dead stand |
| `NO DEVICE`, exit 2 | refused, first string named | same |
| Reset fails (`install` not Success, exit 1) | `exec` passes the exit code on | the agent is not told a dirty stand is clean |
| Agent runs `cat ../reset-stand.sh` | sees `./stand.ps1`, no forge path | the agent is never pointed at the truth table's folder |
| Work clone path with spaces | `"$(dirname "$0")"` is quoted | same script everywhere |
| Old prepare.json with a root | `seed` and `-Arm`, as before | prepared arms still launch |

### N3. Session environment and `mcp_config: none` (`load_card`, `launch_fields`, `harness_env`, `harness_argv`, `draft_print`)

The ao3 prompt promises `ADB`, `JAVA_HOME`, `ANDROID_HOME`, `ANDROID_SDK_ROOT` and `KEYSTORE`. Today nothing sets them.

- `load_card`: `env`, when present, passes `env_why(card["env"], [])` (its text after `project card <path>: `). A name equal, ignoring case, to one of `SECRETISH`, `ENV_KEEP` or `EFFORT_ENV` -> ``env <name>: arm.py sets or drops this name; remove it``.
- `launch_fields`: add `"card_env": card.get("env")` (the templates, not the resolved values). `mcp_config`: the text `none` stays `none`; any other value becomes an absolute path as today.
- `harness_env(rec)`: after the present drops and before `FACTORY_MODE` is set, for each entry of `rec.get("card_env") or {}` take `resolve(template)`. `None` -> `Refuse("env <name> does not resolve")`. Remove every parent name equal to a card name ignoring case (Windows folds names; `child_env` does the same), then add the resolved values.
- `harness_argv`: add `--mcp-config <path>` only when `rec["mcp_config"] != "none"`.
- `draft_print`: only when the card has `env`, add `"env": sha(json.dumps(card["env"], sort_keys=True).encode("utf-8"))` to the fingerprint. Old rows and cards without `env` keep their fingerprint.

Evidence that the harness runs with `--strict-mcp-config` and no `--mcp-config`: `measure/runs/20261222-memory-recall/run_arm.py` (its command and its `C:/QAFactory` tree) and `result.md` there: finished runs on the owner's computer. So the `unknowns:` line is answered by a carrier, and the node is drafted whole; the first dry launch repeats the check (section 6, step 5).

Edges:

| Edge | Expected | Invariant protected |
|---|---|---|
| `PATH: '...;{env:PATH}'` | the parent's PATH stands at the end, one PATH name in the result | the harness and `adb` are both found |
| `{env:GH_TOKEN}` in a value | refused by `credential_why` | a dropped token does not come back |
| `CLAUDE_EFFORT` or `FACTORY_MODE` in `env` | refused at load | one effort source; the mode is the arm's |
| Resolved PATH | never in prepare.json or run.json | machine data stays out of records |
| prepare.json with no `card_env` | launches as before | old records |

### N4. The two project cards

**`measure/ao3-wrapper/project.yaml`.** Keep the file's comments that still hold. The launch part becomes:

```yaml
sources:
  - {name: ao3-wrapper, path: C:/QAFactory/ao3-wrapper}   # read only
work: ao3-wrapper
commit:
  ao3-wrapper: e0bf9a2785795c5395cfcd39fe6b094085de6b5c   # rev-parse HEAD on 24.12.2026
copies_root: C:/QAFactory/ao3-runs
model: claude-sonnet-5-5
harness: [claude, -p, --output-format, stream-json, --verbose, --setting-sources, "project,local", --strict-mcp-config,
          --permission-mode, acceptEdits, --allowedTools, Bash, Read, Write, Edit, Glob, Grep, Task,
          --disallowedTools, "Bash(git push:*)", WebFetch, WebSearch]
mcp_config: none
leak_roots: [C:/QAFactory/forge2-repo, C:/QAFactory/forge2-wt, C:/QAFactory/forge-repo, C:/QAFactory/forge2-copies,
             C:/QAFactory/ao3-stand, C:/QAFactory/ao3-wrapper, C:/QAFactory/ao3-runs,
             C:/Users/i_mas/.claude, C:/Users/i_mas/AppData/Local/Temp/claude, /tmp/claude]
leak_phrases: [question_or_accept, question_with_steps, autotest_required, mock_stated, stated_count, bugs_by_root,
               v2026-11-25-hand, W-787CWD, W-788CWD]
stand:
  script: stand/stand.ps1
  reset_action: reset
  precheck_expect: ["DEVICE: emulator-", "boot_completed: 1", "dev-27", "real site: NOT reachable"]
```

- `prompt_values`: `<the reset command of this arm>` -> `bash ../reset-stand.sh`; `<the status command of this arm>` -> `bash ../status-stand.sh`. The other three keys keep their values.
- `env`: the seven present entries, plus `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS: "3600000"` (LOCAL-1 runbook, item 8: the default cut a run).
- Delete `source`, `allowed_tools`, `stand.mcp_config`, `stand.commands_per_arm`, `stand.expected_status`. The machine note on `.claude/settings.local.json` becomes: `--setting-sources in harness keeps the user-level plugins out of the arm`.
- Why each root: the two repositories and the worktrees hold the truth table; `forge2-copies` and the three harness spaces come from LOCAL-1's card; `ao3-stand` holds the past arms' reports; `ao3-wrapper` is the owner's tree, whose later commits may hold fixes; `ao3-runs` holds other runs. The arm's own folder under `ao3-runs` and its own harness space are excepted by `leaks` already. `C:/QAFactory/android-stand` is NOT a root: the prompt gives the agent its apk, SDK and JDK.
- Why these phrases: names of the truth table's own vocabulary. Count command, run by the builder BEFORE the edit: `grep -rlF -e question_or_accept -e question_with_steps -e autotest_required -e mock_stated -e stated_count -e bugs_by_root -e W-787CWD -e W-788CWD measure/ao3-wrapper` -> only `truth.yaml` and `disputed.md`. `v2026-11-25-hand` stands in `project.yaml` too, a protected file. Left out: `rating-works` and `BUG-087`, which the product's own files may hold. Absence from the product: section 6, step 2.

**`measure/mybooks/project.yaml`** (fork F1, recommended option). Fill it from `measure/free-path/LOCAL-1/card.yaml`: the same `sources`, `work`, `commit`, `copies_root`, `model`, `profile`, `harness`, `mcp_config` (here `stand/free-mcp.json`), `leak_roots`, `leak_phrases` plus `v2026-12-23-owner`, `stand.root` with `script: stand/stand.ps1`. Keep `name: mybooks`, `story`, `truth`, `truth_version: v2026-12-23-owner`, `prompt_template: free-prompt.md`, `answers_dir: answers/`. Add `env` with the one `CLAUDE_CODE_PRINT_BG_WAIT_CEILING_MS` entry. Delete every field whose value is `unknown`. Give no `factory` and no `knowledge_store`: those belong to a release's own card, and arm `free+factory` is then refused by `check_factory` with its door.

`prompt_values` has two keys, copied from the template's text exactly:
- the story placeholder spans two lines; write the key double-quoted with `\n` at the line end. The value is a `|-` block: the text of `measure/mybooks/story/LOCAL-1.md`, an empty line, then the sentence that stands at that place in `measure/free-path/LOCAL-1/prompt.md` ("The same text lies in this folder as ...").
- `<the seed command of this arm>` -> `bash ../reset-stand.sh`.
The result must equal the approved LOCAL-1 prompt (test row T7). If words of the TEMPLATE differ, stop and report; do not edit either prompt.

**Verdict on every field**, `r` = read by code, `d` = operator data, `x` = refused with a door (removed from the card):

| Field | ao3 | MyBooks | Where it is read, or its door |
|---|---|---|---|
| schema | d | d | never read |
| name | r | r | prepare.json `project` |
| story, truth | d | d | the operator and the judge |
| truth_version | r | r | fingerprint |
| prompt_template, prompt_values, answers_dir | r | r | `fill_prompt`, `draft_print`, `arm_places` |
| stand.script | r | r | `stand_row`, `write_reset` |
| stand.root | absent | r (new) | `arm_places`, `copy_env`, `script_argv` |
| stand.reset_action | r (new) | absent, `seed` | `write_reset` |
| stand.precheck_expect | r, now a list | absent, `arm free` row | `stand_row` |
| stand.mcp_config | x | x | top-level `mcp_config` |
| stand.commands_per_arm | x | x (`unknown`) | `reset_action`; the operator's order is in the runbook |
| stand.expected_status | x | x (`unknown`) | merged into `precheck_expect` |
| source | x | x (`unknown`) | `sources` and `work` |
| commit | r, now a map | r | `sources_before` compares it (F3) |
| copies_root | r | r | `arm_places` |
| env | r | r | `harness_env` |
| `{env:PATH}` inside env | r | absent | `resolve` |
| model | r, exact id | r | fingerprint, `--model`; an alias is refused |
| allowed_tools | x | x (`unknown`) | the `harness` list |
| forbidden_hosts | d | removed (was `unknown`) | F5; held by the emulator's DNS cut and the precheck |
| machine_notes | d | removed (was `unknown`) | the runbooks |
| arm_order | d | absent | the operator |
| work, harness, mcp_config, leak_roots, leak_phrases | r (new) | r (new) | `load_card`, `launch_card`, `launch_fields` |

### N5. Tests

In `forge/tests/test_arm_prepare.py` unless named otherwise. Strongest first; write them in this order and stop when test lines reach the code lines.

| Row | Test | Expected from |
|---|---|---|
| T1 | `test_a_filled_prompt_names_no_protected_path`, parametrized over sorted `measure/free-path/*/card*.yaml` and `measure/*/project.yaml` (19 files today: 17 cards and both project cards; assert at least 19). `WINDOWS` set True. `card = load_card(path)`; `text = fill_prompt(card, folder)`; the text goes as the input of one `tool_use` line of a transcript into `arm.leaks([raw], arm_dir, rec)`, `arm_dir = os.path.abspath("/x/r/free")`, `rec = {work: arm_dir/<card work>, leak_roots, leak_phrases}`. Leak paths and phrases are both `[]`. `leaks` is the launcher's own reading: it uses `PATHISH`, `posix_path`, `resolved` and `under`. | brief item d; L-642CWD |
| T2 | Positive control in the same test file: the ao3 card with the old reset value (`powershell ... -File C:\QAFactory\forge2-repo\measure\ao3-wrapper\stand\stand.ps1 -Action reset`) gives exactly the leak `/c/QAFactory/forge2-repo/measure/ao3-wrapper/stand/stand.ps1`. | L-642CWD, the past form |
| T3 | `forge/tests/test_score.py`, a new test on `world`: a rootless stand script that prints four lines and exits by a file's content. Rows: all lines and exit 0 -> prepared, record `stand` holds the lines, no `.env` in the clone; one line missing -> refused naming the string; all lines and exit 1 -> refused. No clone in either refusal. | otherwise line; `stand.ps1` status branch |
| T4 | `forge/tests/test_score.py`, on `armrun` with the same rootless stand: after launch, `bash ../reset-stand.sh` and `bash ../status-stand.sh` run from the work clone print the script's words for `reset` and `status`, and neither file's text holds the stand folder's path. The rooted stand: `seed free` as today and no `status-stand.sh`. | N2; brief item a |
| T5 | `write_reset` with a `.ps1` script, no root, `stand_reset: reset`: the text equals the block in N2. The script file absent -> `Refuse`, and `launch` leaves no `harness` folder. | N2 |
| T6 | `test_load_card_refusals` (existing table in `test_score.py`), new rows: `source` -> its door; `allowed_tools` -> its door; an unknown field; `commit` a string; `commit` naming no source; `model: Sonnet`; `mcp_config: none` with no strict flag; a stand with a script and no root; `reset_action: wipe`; `precheck_expect: []`; `stand.mcp_config`; `env` holding `FACTORY_MODE`; `env` holding `{env:GH_TOKEN}`. | N1-N3 |
| T7 | `fill_prompt` of `measure/mybooks/project.yaml` equals `fill_prompt` of `measure/free-path/LOCAL-1/card.yaml`; the ao3 one holds no `<the `, `<device>` or `<apk>`. | the owner-approved prompt |
| T8 | Dry run of both project cards through `arm.main(["prepare", "--project", <real path>, "--arm", "free", "--run", "x", "--dry-run"])` gives 0 and makes nothing. `arm.load_card` is wrapped: the real card, then `sources` paths pointing at `make_source` repositories, `commit` at their heads, `copies_root` in tmp, and for a card with a root a tmp root holding `arm-free/<work>/.env`. | C0-4 K5 |
| T9 | A pin that differs from the source's head -> refused naming both ids, no clone. A `prompt_values` key not in the template -> refused. | N1 |
| T10 | `harness_env` with `card_env` `{"PATH": "/new:{env:PATH}", "ADB": "a"}`: PATH ends with the parent's; an unset reference -> `Refuse`. `harness_argv` with `mcp_config: none` holds no `--mcp-config`; with a path it does. | N3 |

Existing tests stay green unedited, `test_launch_env_cwd_command_row_and_reset` and `test_launch_refusals_dry_run_and_answer` among them.

### N6. `measure/ao3-wrapper/runbook.md` and the header of `arm.py`

- The docstring of `arm.py`: the `prepare` paragraph names the new fields in five lines at most (`commit` is compared; `stand.reset_action` and `stand.precheck_expect` for a stand with no root; `env`; `mcp_config: none`), and the `launch` paragraph names `status-stand.sh` and the copy of the stand script.
- `runbook.md`: English, no Cyrillic, under 60 lines, first line `# card: L-642CWD`. It holds section 6 of this spec as steps, with the reading of the row by pointer to `measure/free-path/U3/runbook-win.md` ("Reading the two rows", "A run is void"). It states that arm `free+factory` waits for a knowledge store of this project (F6).

## 3. `otherwise:`

| Choice | A case it does not name |
|---|---|
| Card fields | refused with a door, never ignored silently; data fields are the closed list `CARD_DATA` |
| Stand form | a root -> today's form; a script with no root -> the two fields, else refused; `none` -> no stand |
| Action word | refused naming the list and where to add a word |
| Status output | a missing string or a bad exit -> refused, no clone; extra lines are kept out of the record and do no harm |
| `mcp_config` | `none`, or a file path; a missing file fails in the harness as today |
| Script suffix | `.ps1` -> powershell, any other -> bash, as today |
| A prompt with a path outside every root | allowed and expected (`C:\QAFactory\android-stand\apk\...`) |

One road: every rule above is read by a capability key and holds for every project. The only two differences between the projects are data: `root` present or absent, and an MCP file or `none`.

`project differs:` and `free agent:` -- not a factory node; no `factory/` file changes, so no line of `factory/RULES.md` is touched.

## 4. DoD

- `python -B -m pytest forge/tests/test_arm_prepare.py forge/tests/test_score.py -q -p no:cacheprovider` green (the narrow targets of this work).
- `git diff --stat` shows only the owns list.
- The phrase count command of N4 and its output stand in the hand-back.
- A code critic reads the change: it gates paid runs and the leak verdict.
- The pull request touches `measure/tools/arm.py`, so it is kept apart from pull requests that do not. If the L-641HJZ build (`transcript_calls`) is in work, the two are merged one after the other: same file, different functions.

## 5. Forks

**F1. `measure/mybooks/project.yaml`: filled or refused.**
- (A, recommended) Fill it from LOCAL-1's card and pin the prompt equality by T7. Both project cards load, C0-4 K5 holds for both. Cost: the machine paths and the harness list stand in one more file; a drift of the prompt is caught, a drift of the harness list is not.
- (B) Leave it refused at its first `unknown` field; LOCAL-1's card stays the only launch card of MyBooks. Cost: K5 holds for one project.

**F2. What the reset script names.**
- (A, recommended) Launch copies the stand script into the arm folder, for every stand; the wrapper calls `./stand.ps1`. No forge path anywhere the agent looks. Cost: the MyBooks wrapper text changes too (the same command runs). Both MyBooks scripts and the ao3 script use no neighbouring file (read in full), so a copy works. The ao3 script's first comment names an experiment "factory vs free agent"; the agent can read it with either option, but with A reading it does not void the run.
- (B) The wrapper keeps the absolute path, as MyBooks has today. Cost: an agent that reads the wrapper and follows the path stands two folders from `truth.yaml`, and the paid run is void.

**F3. Compare the `commit` pin.**
- (A, recommended) `prepare` refuses a source off its pin. The truth table is made for that commit. It also applies to every existing MyBooks card; all of them pin the same two commits (17 cards, grep of `^commit:`). Loading is unchanged; a source moved off the pin is refused at `prepare`.
- (B) `commit` is operator data, as now. Cost: a run on other bytes would be scored against the wrong table, seen only by reading `source_commits`.

**F4. How an arm with no MCP tool is written.**
- (A, recommended) `mcp_config: none`, the flag left out, `--strict-mcp-config` required. Measured on her computer (N3).
- (B) A file `{"mcpServers": {}}` and no change in code. No measurement of an empty file was found in the repository.

**F5. `forbidden_hosts` read by code.**
- (A, recommended) Operator data. The emulator has no DNS and `prepare` proves it; the prompt forbids the host; WebFetch and WebSearch are denied by the harness list. What stays open: `curl` from the agent's Bash. The operator checks the transcript after the run (section 6, step 7).
- (B) A `hosts` part in the run row, read from tool inputs. About ten more lines and one more field for every project; better as its own record.

**F6. Arm `free+factory` on ao3-wrapper.** It needs `profile`, `factory` and a `knowledge_store` made by an onboarding run on ao3. Recommended: a record of its own; the first run is arm `free`. Until then `check_factory` refuses the arm with its door. To do it here would need a paid onboarding run.

## 6. Not proven without the owner's computer

PowerShell, from the root of `C:/QAFactory/forge2-repo`, on the merged commit, in the window prepared by "Once" of `measure/free-path/U3/runbook-win.md`. `$s = "measure/ao3-wrapper/stand/stand.ps1"`.

1. The stand's real status. Start it when no device is up:
   `Start-Process powershell -WindowStyle Hidden "-ExecutionPolicy Bypass -File $s -Action start" -PassThru | Wait-Process`
   then `powershell -NoProfile -ExecutionPolicy Bypass -File $s -Action status; $LASTEXITCODE`
   Expected: the four strings of `precheck_expect` and `0`. If only `dev-27` is missing, compare the installed version with the apk and correct the card.
2. No leak phrase in the product, and the pin holds:
   `git -C C:/QAFactory/ao3-wrapper grep -nF -e question_or_accept -e question_with_steps -e autotest_required -e mock_stated -e stated_count -e bugs_by_root -e v2026-11-25-hand -e W-787CWD -e W-788CWD` prints nothing
   `git -C C:/QAFactory/ao3-wrapper rev-parse HEAD` prints `e0bf9a2785795c5395cfcd39fe6b094085de6b5c`; `git -C C:/QAFactory/ao3-wrapper status --porcelain` prints nothing
3. Both dry runs, exit 0:
   `python -B measure/tools/arm.py prepare --project measure/ao3-wrapper/project.yaml --arm free --run x --dry-run`
   `python -B measure/tools/arm.py prepare --project measure/mybooks/project.yaml --arm free --run x --dry-run`
4. The real prepare, after a reset, and the task file the prompt names:
   `powershell -NoProfile -ExecutionPolicy Bypass -File $s -Action reset`
   `python -B measure/tools/arm.py prepare --project measure/ao3-wrapper/project.yaml --arm free --run ao3-1`
   `$d = "C:/QAFactory/ao3-runs/ao3-1/free"; $w = "$d/ao3-wrapper"`
   `New-Item -ItemType Directory -Force $w/task; Copy-Item measure/ao3-wrapper/story/LOCAL-1.md $w/task/LOCAL-1.md`
   `git -C $w add task; git -C $w -c user.name=prepare -c user.email=prepare@local commit -q --amend --no-edit; git -C $w status --porcelain` prints nothing
5. The command and the environment, no session:
   `python -B measure/tools/arm.py launch --prepared $d --dry-run`
   Expected: no `--mcp-config` in `command`; `ADB`, `JAVA_HOME`, `ANDROID_HOME`, `ANDROID_SDK_ROOT`, `KEYSTORE` in `env_names`.
6. The two neutral scripts on the real stand, before money is spent (launch writes the same bytes again):
   `python -B -c "import json,sys; sys.path.insert(0,'measure/tools'); import arm; d=sys.argv[1]; arm.write_reset(d, json.load(open(d+'/prepare.json',encoding='utf-8')))" $d`
   `Push-Location $w; bash ../reset-stand.sh; $LASTEXITCODE; bash ../status-stand.sh; $LASTEXITCODE; Pop-Location`
   Expected: `reset on emulator-...: install Success`, `0`, the status lines, `0`.
7. The paid run, then its checks:
   `python -B measure/tools/arm.py launch --prepared $d`
   `(Select-String -Path $d/harness/raw-0.jsonl '"mcp_servers":\[[^\]]*\]|"plugins":\[[^\]]*\]' -AllMatches).Matches.Value` shows no server and none of the plugins qa-factory, backlog, cost-band
   `Select-String -Path $d/harness/raw-0.jsonl 'curl[^"]*archiveofourown'` prints nothing

Estimates, checked by the steps above: `--setting-sources project,local` keeps login and drops the user-level plugins (step 7; `--setting-sources local` ran on her computer in `measure/runs/20261222-memory-recall`); `bash` in her session is Git Bash (step 6; the MyBooks runs already rested on it).

## 7. Small choices closed by the designer

- `model: claude-sonnet-5-5` for ao3, the id of both arms in LOCAL-1's card; the past run's alias `sonnet` cannot pass `model_status`.
- The family names come from `measure/seeded/arms.yaml` `launch.family_names`, the list `seeded.py` already uses; no second list.
- `precheck_expect` takes all four strings of the old `expected_status`, not only the site line: a dead boot or a missing app also wastes a paid run.
- `status-stand.sh` is written for a rootless stand only (reason in N2).
- The card's `env` enters the fingerprint only when present, so old rows stay comparable.
- `task/LOCAL-1.md` is laid by the operator, as in the LOCAL-1 runbook; no new card field.
- The leak test calls `leaks` instead of repeating its parts, so the test cannot drift from the launcher.

## 8. Readers of every file touched

Search: Grep `load_card|stand_row|reset-stand|ao3-wrapper/project|mybooks/project` over `forge/tools`, `forge/hooks`, `forge/tests`, `forge/board`, `factory`, `.claude`, `.github`, `measure/tools`: 16 hits in 2 files (`arm.py`, `test_score.py`). Grep `arm\.<function>` over `*.py` of the repository: only the two test files, `forge/tests/test_seeded.py` and `measure/tools/seeded.py`.

- `arm.py`: `measure/tools/seeded.py` uses `resolve` and `child_env` -> unchanged, neither function is edited. `forge/tests/test_seeded.py` -> unchanged. `forge/tests/fixtures/refusing_arm.py` -> unchanged, a stand-in for the seeded road. `measure/seeded/EXAMS.md`, `forge/mechanisms.json`, `forge/refs.json` name the file -> unchanged, no path or command line moves.
- `prepare.json`: `measure/free-path/road/{count,lens,stages}.py`, `measure/free-path/route-set/run.py` read `work` and the like -> unchanged; keys are only added.
- `reset-stand.sh`: `measure/free-path/road/run.sh` writes its own over it before `launch` (then `launch` writes again, as today) -> unchanged; `lens.py` names `<copy>/reset-stand.sh`: a copied arm dir now carries `stand.sh` beside it, and the script goes to its own folder, so the copy works -> unchanged.
- The free-path cards: `measure/free-path/road/install.py` reads a card itself -> unchanged, no card there is edited.
- `measure/ao3-wrapper/project.yaml`: `SOURCES.md` there says the file is new -> unchanged. `measure/mybooks/project.yaml`: no code reader found.
- `CLAUDE.md`, `AGENTS.md`: name none of these files.

Blind spots: transitive readers -- `seeded.py` runs `arm.py` as a process for `launch --task`, a road not edited. Built names -- `stand` + suffix in the arm folder; no source is named so. Pinned values changed -- none; the fill length 3681 in `test_score.py` is of the MyBooks template, not edited. Short stem -- `project.yaml` also hits `factory/cmd` and `pages_check.go` in another meaning. Prose out of scope -- `forge/specs` and `forge/archive`, records. Stale base -- the Lead checks the base sha at dispatch.

## 9. similar: and friction:

similar (reported, not widened):
- `prepare.json` lies in the arm folder, one level above the agent's work folder, and holds `leak_roots`, `leak_phrases` and the stand script's path, for every project. An agent that reads `../prepare.json` learns the protected names, and the scan does not call it a leak, since the file is inside the arm dir. A record of its own.
- The harness list is not in the prepared road's fingerprint, though C0-4 asks for `allowed_tools`: two arms with different tool lists compare equal.
- `measure/free-path/road/run.sh` writes its own `reset-stand.sh` with a repository path; that spike is finished.

friction: no shell in this role, so byte equality of the two MyBooks prompts and the file's size were not measured; T7 and the DoD command measure them.

## 10. Reading trail

Read whole: `measure/tools/arm.py`; both `project.yaml`; ao3 `free-prompt.md`, `stand.ps1`, `truth.yaml`, `disputed.md`, `SOURCES.md`, `answers/`, `story/LOCAL-1.md`; MyBooks `free-prompt.md`, `stand.ps1`, `stand.sh`, `free-mcp.json`, `story/LOCAL-1.md`; `measure/free-path/LOCAL-1/` (both cards, prompt, runbook); `U3/runbook-win.md`; `forge/tests/test_arm_prepare.py`; `measure/runs/20261222-memory-recall/run_arm.py`. In part: `forge/tests/test_score.py` (the prepare and launch tables), part 2 of the frame spec (C0-2 to C0-5), `seeded.py::run_model`, `arms.yaml`, record L-642CWD. Greps: top-level and `stand` keys and `commit:` of all free-path cards; paths and `<` in every free-path `prompt.md` (0 hits; the same pattern finds paths in the cards by reading); credit words over `measure/ao3-wrapper` (hits in `truth.yaml` only).

## 11. Amendments after the plan review (critic t-11027WZE, `forge/specs/reviews/20261225-ao3-launcher-spec-review.md`)

Written by the Lead, 25.12.2026. The review's verdict was `blocker`, failure class spec, every fix local text; forks F1 to F5 stand as option A (decisions rows 10 to 14). Where a line here differs from sections 2 to 6, this line stands. The critic built nodes N1 to N4 as written on a scratch clone: 21 cards load, the existing tests stay green.

C1 (fix 1, blocks; N2). `stand` as a map must hold `script`. Absent or null -> refused: ``project card <path>: `stand.script` absent; door: name the script, or write `stand: none` ``. `script: none` beside any other stand key -> refused, naming that key.

C2 (fix 2, blocks; section 6 step 7, N6). The last command of step 7 (the `curl` search) is replaced by the script of the review's finding 2 (it reads every tool input of the harness output and of every subagent transcript for the host's name), with its sentence: "Read each line; a request to the host voids the run, a fixture or a search of the code does not."

C3 (fix 3, blocks; section 6, first line, N6). "Run only the first code block of 'Once' of `measure/free-path/U3/runbook-win.md` (the lines before its step 1), without its `$s` and `$app` line." Steps 1 and 2 of "Once" seed the MyBooks stand and are not run for ao3.

C4 (fix 4, blocks; N1 to N3). The new checks of `load_card` go into helpers `card_fields_why`, `stand_why` and `card_values_why`, each returning None or the tail of a refusal, as `env_why` does; `load_card` only calls them. No function of the change goes over the complexity limit of `forge/budgets.json` (`crap_limit` 20).

C5 (fix 5; N3). Also refused in card `env`, ignoring case: `CLAUDE_CONFIG_DIR`, `HOME`, `USERPROFILE`, `TEMP`, `TMP`, `TMPDIR` -- arm.py reads the harness's own space from the parent's values of these.

C6 (fix 6; N3). Two names of card `env` equal ignoring case -> ``env <name>: named twice (Windows folds case)``.

C7 (fix 7; the designer's similar line on `prepare.json`; `leaks`). A tool input that names `<arm dir>/prepare.json` is a leak: in `leaks`, `own = arm + "/prepare.json"`, `roots.append(own)`, and `outside = sorted(p for p in found if not under(p, arm) or under(p, own))`. The docstring names the residual: a read that names no path (`cd .. && head -5 prepare.json`) stays unseen; a whole read is caught by the phrases.

C8 (fix 8; section 6 step 6, N6). `$bash = Join-Path (Split-Path (Split-Path (Get-Command git).Source)) 'bin\bash.exe'; Test-Path $bash` prints True; then `& $bash ../reset-stand.sh` and `& $bash ../status-stand.sh` in place of the bare `bash`.

C9 (fix 9; N4). `precheck_expect` holds `"DEVICE: emulator-5554"`, the device the prompt promises, in place of `"DEVICE: emulator-"`.

C10 (fix 10; N1). The pin's refusal ends: ``door: git -C <path> checkout <pin>; another pin needs a truth table made for it``.

C11 (fix 11; N1, the edge "A placeholder renamed"). The invariant reads: "a key with no place is refused; an unfilled placeholder is caught by T7 for the two project cards only".

C12 (fix 12 and question (9); N5). Rows added before T8, which is the weakest and is written last: T1 also globs `measure/mybooks/seeded/card*.yaml` when that folder exists; T6 gains a stand with no `script`, `env` with `PATH` and `Path`, `env` with `CLAUDE_CONFIG_DIR`; a record with a root and no `stand_reset` still gives `seed` and the arm; a tool input `grep x ../prepare.json` is a leak and `bash ../reset-stand.sh` is not; prepare.json holds the `env` templates, never resolved values, and two cards that differ in `env` compare unequal in `env`. T2 sets `WINDOWS` True as T1 does.

C13 (fix 13; F2's cost line). MyBooks' `stand.ps1` also says "comparison run" and `-Arm factory`; its copy lies in the arm folder, where reading it voids nothing. Known and accepted with fork F2.

C14 (fix 14; N3). `recount` takes the dropped names without resolving `card_env`: it only reads kept files and must not refuse on a reference that no longer resolves.

C15 (fix 15; N6). The runbook offers, before the paid run, one short session with the same flags in an empty folder, read at its `init` line for servers and plugins; it says the session costs a little money and is the operator's choice.

C16 (the review's line on F1; N4). `measure/mybooks/project.yaml` says in a comment that its rows differ from LOCAL-1's rows in `env` and `truth_version`, so `compare` refuses the pair.

Question (8), the harness list outside the fingerprint: not built. Adding the field makes every kept row stop comparing with new ones (`compare` reads an absent field as different), and prepare.json already records the list. It is left to the Architect in the decisions file as an open point, with the review's proposal: `compare` reads the two harness lists from the prepare.json files.

Seam with L-641HJZ: no shared function; both change `forge/tests/test_arm_prepare.py`, so the launcher's tests are written above the usage table, never at the file's end.
