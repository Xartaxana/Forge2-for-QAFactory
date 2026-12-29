# Plan review: one file names the model of every role (t-11553ZSB)

Draft: `forge/specs/20261229-models-one-file-draft.md`. Read and run at 6d97f9d5d; `origin/main` is 76a79a8e4 now.

plan: blocker -- two promises of the draft fail on a run: a changed model is refused at the push (F1), and an update can still stop on a model name (F2). failure_class: spec

## Verdict lines

- node 1: blocker -- F1; also F3, F6, F7, F8, F11
- node 2: fit_with_fixes -- F4, F5, F11, F12
- node 3: blocker -- F2; also F10
- section 0: fit -- the three points hold in the code
- section 1: fit_with_fixes -- the seams table changes with F2
- section 2: fit_with_fixes -- F3, F11
- section 3: blocker -- F1
- section 4: fit_with_fixes -- F4, F5, F11, F12
- section 5: blocker -- F2
- section 6: fit_with_fixes -- the rows named in F2
- section 7: fit_with_fixes -- F9
- section 8: fit_with_fixes -- F1 of the draft (called "fork F1" here) is answered below
- section 9: fit -- item 1 gets the limit of F3

class completeness: axes walked: format of the place (JSON, TOML, role page), line ends, UTF-8 mark, nesting, a `model` elsewhere in the file, a place with no model; act of the update (new, replace, recorded, join, yours, absent); readers of the twelve files. Left out: none known.

## Findings

**F1. Blocks the merge. A changed model turns the CI row `rule-cuts` red in a person's project, and the push is refused.** `forge/tools/rule_cuts.py::read` takes the `model:` line of a role page for rule text. The draft's reader list does not name this file.
Run: release built from 6d97f9d5d, installed into an empty repository, committed; then the builder's line changed from `sonnet` to `vendor-x/mid-1`, committed:

```text
new: .claude/agents/builder.md::(top) cut "model: sonnet" -- needs rule-cut: "model: sonnet" -- <W-n>, or rule-reworded: ...
exit 1
```

So "change a line, run one command, and it is so" ends in a demand for a recorded owner's word. At the home the same change is green only because other pages there hold the words "model" and "sonnet" in one sentence. With the fix below the same commit gives `cuts: 0 fragments`, exit 0, and `test_rule_cuts.py` with `test_carry.py` stay green (320 passed).

Replacement: add `forge/tools/rule_cuts.py`, `forge/tests/test_rule_cuts.py` to the owns of node 1, and a section 3.6:

> ### 3.6 `rule_cuts.py::read`, a reader that would refuse the change
>
> The `model:` line in the head of a page is no rule text. Beside the other patterns:
>
> ```python
> HEAD_MODEL = re.compile(r"\A(---\r?\n(?:(?!---)[^\n]*\n)*?)model:[^\n]*\n")  # no rule text: forge/project/models.json names it
> ```
>
> and in `read`: `parse(rel, HEAD_MODEL.sub(r"\1", files[rel]), p)`. A line `model: x` below the head stays rule text.
>
> test: in `test_rule_cuts.py`, one table: the head's `model: sonnet` becomes `model: x/y`: no cut; a body line `model: one two three` is taken out: a cut.

Add `forge/tests/test_rule_cuts.py` to the DoD of node 1.

**F2. Blocks the merge. The update of 5.3 breaks I5 for a role with `null`, and treats one case in two ways.** The draft puts the file's value into the kept and the released text. With `null` there is no value, so both go in raw. Kept `haiku`, released `sonnet`, and the project has taken the line out or has another model there: `page_merge` gives 1 clash for a role page and 1 for `settings.json`; the run stops on a model name. An untouched page with `null` would get the new default, so the model changes by the update. And, as the draft says itself, a joined page keeps an unapplied model while a replaced one takes the file's.

One rule does it all and is smaller: the release's text gets the model that its own base names. Then the release never changes a model, and what stands in the project stays. `install.py` need not read the values of `models.json` at all.
I ran this code: 14 of 14 scratch cases green (model own, default or taken out; file there or not; an own line beside it; a second update; a Codex file that first joins `lines`; an uncommitted `models.json`). `test_install.py` with `test_install_joins.py`: 131 passed, 7 failed. All seven are of the kinds 5.5 foresees: no `models.json` in the stand's project, or `model` as the sample of a clash.

Replacement for the whole of 5.3:

> ### 5.3 `install.py`
>
> - `project_of`: `models.REL` and `*models.PLACES` join the paths read.
> - Before `judge_file`:
>
> ```python
> def model_in(path, raw):
>     """The model a place names; None for any other file, for no file and for one that cannot be read."""
>     try:
>         return models.stands(path, raw) if path in models.PLACES else None
>     except project.Broken:
>         return None
>
>
> def carried(path, raw, held):
>     """The release's text with the model that held names: a release's default is no change of the project's file."""
>     want = model_in(path, held)
>     try:
>         return raw if raw is None or want is None else models.swapped(path, raw, want)
>     except project.Broken:
>         return raw
> ```
>
> - `judge_file`. The digests are judged over the raw texts, as today. After the line `since = ...`:
>
> ```python
>     if act == "replace":
>         after = carried(path, after, mine)
>         act = "recorded" if after == mine else act
> ```
>
>   In the call of `join`, `theirs` becomes `carried(path, theirs, kept)`; `kept` and `mine` go in as they are. After the line `note = ...`:
>
> ```python
>     was, now, stays = (model_in(path, raw) for raw in (mine if kept is None else kept, theirs, mine))
>     if stays and now and now not in (was, stays):
>         said.notes.append("the release's default model in %s is %s, yours stays %s" % (path, now, stays))
> ```
>
>   The manifest row and the kept text stay the release's own bytes (`kept_rows`, unchanged).
> - `models_rows`, called in `rows_of` in a line of its own after `data_rows`, `rows += models_rows(proj, rows, said)`:
>
> ```python
> def models_rows(proj, rows, said):
>     """The row of forge/project/models.json: made once, of the models that stand after the run; the start makes a new project's."""
>     raw = proj.files[models.REL]
>     if raw is not None or proj.files[project.REL] is None:
>         return [] if raw is None else [change(models.REL, raw, raw)]
>     files = {**proj.files, **{row.path: row.after for row in rows}}
>     said.notes.extend("%s names no model that can be read: null in %s" % (path, models.REL) for path in models.PLACES
>                       if files.get(path) is not None and model_in(path, files[path]) is None)
>     return [change(models.REL, None, models.made(files))]
> ```
>
> An update keeps the model that stands in each file, applied or not. It does not judge `models.json`: a fault there, or a difference, is older than the update, and the row `models` names it. The row of `change(REL, raw, raw)` writes nothing and lets `place_faults` see an uncommitted edit.

With it, in the draft:

- Section 1, seams: `parse` is called by `load` alone, `wanted` by `models.py` alone.
- Section 3.1, `made`: a word that `_id` refuses gives `null`; the note above says so only where nothing can be read, which is enough.
- Section 5.5, test 1: the place has X, the file says X. Test 4 becomes: `An uncommitted models.json: refused as changed, nothing written.` New: `test: 5. A role page whose model: line the project took out, null in the file: the release changes the default; no clash, the line stays out, the release's other line comes.`
- Section 6: row "empty, cut, not JSON": `one line, exit 1 (serve: 2); nothing written; an update leaves the file as it is`, nodes 1, 2. Row "a role page edited around the model line": `apply: only the value; update: joined, the release's text with the model of its base`. Row "file absent" stays.

**F3. Fix before merge. `null` in one of `claude` and `api` alone leaves a wrong model behind a green check.** `claude.scout` is `null`, `api.scout` is `second/small-1`: after `in_use` goes to `api`, `apply`, back to `claude`, `apply`, the page still holds `second/small-1`, and `check` says green. The other way round leaves `haiku`, which the gateway answers with 404.
Replacement, added to the joints of `parse` in 3.1:

> where `api` is not `{}`, a role is `null` in both `claude` and `api`, or in neither: `scout: null in one of claude and api; write null in both, or a model in both`.

In 3.4, `null for a role leaves its file as it is.` becomes ``> `null` for a role leaves its file as it is. If you use `api`, write it in both `claude` and `api`.`` Add the case to test 2 of node 1.

**F4. Fix before merge. The last edit of 4.2 is written against an older page.** On `origin/main` (the branch `w/api-real` is merged) the last line of `What was measured` has no `an id in .claude/settings.json;`, and the line on the stand-in service already stands. A builder would search in vain and add it twice.
Replacement for the paragraph that begins "`What was measured`: take":

> `What was measured`: the last line, `- Not measured: an interactive session; an id with a colon or @.`, becomes `- Not measured: an interactive session; two real services in one run; an id with a colon or @.` (`@` in backticks, as now). The other lines stay. When the Lead has made the run of section 7, the Lead changes that line.

In section 1, `Node 2 also needs the branch w/api-real merged: its forge/api.md is the text to change.` becomes `All nodes are cut from origin/main at 76a79a8e4 or later: it holds the forge/api.md to change.`

**F5. Fix before merge. The commands of the new `api.md` section fail for a person who starts there.** `serve` opens the log and refuses when `logs/budget` is absent (`log file is not openable for append`); the line that makes the folder stands only in "Run it".
Replacement for the block of terminal 1:

> ```sh
> read -rs FIRST_API_KEY && export FIRST_API_KEY
> read -rs SECOND_API_KEY && export SECOND_API_KEY
> python -c "import os; os.makedirs('logs/budget', exist_ok=True)"
> python -B forge/tools/chat_gateway.py serve --port 8787 --models --log logs/budget/gateway.jsonl
> ```

**F6. Fix before merge. The only door of a difference undoes the person's change.** Someone who edits the `model:` line by hand, as the page taught until now, reads `door: ... apply`, and `apply` puts the old model back.
Replacement for the first line of the `check` example in 3.1 (one line; the table is the one the place carries):

> ```text
> .claude/agents/scout.md: has opus, forge/project/models.json says haiku; door: python -B forge/tools/models.py apply writes haiku; to keep opus, write it for scout in the table claude first
> ```

**F7. Fix before merge. `swapped`: right on the real files, too narrow on three TOML forms.** Twelve real files, LF and CR LF, three ids (`a/b/c:free`, `@x/y`, `opus[1m]`): 72 swaps, one line changed in each, all bytes right. Of the rows of test 1 all pass. Beyond them, refused though sound: a UTF-8 mark with `model` on the first line; an indented `model`; a multi-line string that closes on a line `model = """`, where the error of `_doc` leaves the loop before the right match. Deep nesting raises `RecursionError` out of `tomllib`, a traceback in the installer. None writes a wrong byte. A TOML with a value `nan` is refused too, before and after the fix: safe, and no Codex key takes one.
Replacement for the code block of 3.1 (run on the same 72 swaps and rows):

> ```python
> FORMS = {".json": rb'"model"\s*:\s*("(?:[^"\\]|\\.)*")',
>          ".toml": rb'''(?m)^(?:\xef\xbb\xbf)?[ \t]*model[ \t]*=[ \t]*("[^"\r\n]*"|'[^'\r\n]*')''',
>          ".md": rb'''(?m)^model:[ \t]*("[^"\r\n]*"|'[^'\r\n]*'|[^\s#"']\S*)'''}
>
>     want = dict(_doc(path, raw), model=value)
>     for found in re.finditer(FORMS[os.path.splitext(path)[1]], raw):
>         new = raw[:found.start(1)] + written + raw[found.end(1):]
>         try:
>             if _doc(path, new) == want:  # a `model` of a hook, of a table or of the page's body changes something else
>                 return new
>         except Broken:  # this match closed a text elsewhere: the next one may be the right one
>             continue
>     raise Broken("its model cannot be changed in place")
> ```

In `_doc`, `(its errors and UnicodeDecodeError are ValueError, turned into Broken)` becomes `(ValueError, which its errors and UnicodeDecodeError are, and RecursionError are turned into Broken)`. The draft is silent on `model:` with nothing after it in a role page; add: `a model: with no value counts as no model`. Add the three TOML forms to test 1.

**F8. Fix before merge. 3.4 leaves the builder to find the commit line.** Measured on the draft's own text: one red gist, not several, and the page gets 24 bytes shorter (396 to 372). Replacement for the three sentences from `The commit needs` to `"own model comes from none of these"`:

> The commit needs one line: `rule-reworded: "In Claude Code, the Lead model is set in" -- "Each role's model is set in"`. With it `rule_cuts.py` is green (`1 covered`); the other sentences pair by themselves.

**F9. Fix before merge. Readers left out of section 7.** Rows to add:

> | `forge/tools/rule_cuts.py` | node 1, section 3.6: the `model:` line of a page's head is no rule text |
> | `forge/budgets.json`, `rules_worker` (the bytes of the role pages) | unchanged; a new project has about 43500 of 50000 bytes. This repository has 49997 of 50000: long ids of `api` in its own role pages would turn `size` red here |
> | `measure/tools/seeded.py::role_model`, `measure/tools/arm.py` (`ROLE_FILE`) | unchanged; they read a role page at a commit, the place and not the file |
> | `forge/other-vendor.md`, the skill `other-vendor` (`critic.toml` names the model) | unchanged; still true |

`Stale base: not checked` becomes `Stale base: the main checkout (6d97f9d5d) is behind origin/main (76a79a8e4); see section 1, Order`.

**F10. Fix before merge. `start_project.py::look_problem` would send an older project to a file git never held.** With `models.json` in `TARGETS`, a second start in a project from before this change prints `not there: forge/project/models.json -- in a project that has begun: git checkout HEAD -- <path>`. Replacement, added to 5.2:

> In `look_problem` the tuple `(BESIDE, REMOTE)` becomes `(BESIDE, REMOTE, models.REL)`: a project begun before this file has none in git.

**F11. Fix before merge. Three choices are left to the builder in section 2 and 4.1.**

- The address. Replacement for the line `upstream`:

> - `upstream`, whole: `https://[A-Za-z0-9.-]+(:[0-9]{1,5})?(/[A-Za-z0-9._~/%:+-]*)?`, or `http://127\.0\.0\.1` with the same port and path. So no `@`, `?`, `#`, backslash, space or letter outside ASCII. Fault: `<service>: upstream must be https://host/path (http only for 127.0.0.1)`, the value not printed.

- The unknown service. Add to the joints of 3.1: `its text: builder: its service does not stand in services; the id is not printed`.
- One key value at two addresses. Two paths of one host are one service's; the draft refuses them with no way out. In 4.1, `two services with different addresses may not have one key value (...)` becomes: `two services on different hosts (urlsplit(...).netloc) may not have one key value (FIRST_API_KEY and SECOND_API_KEY hold one value: a key goes to its own service alone; door: make a key at each service)`.

**F12. Fix before merge. The 404 does not name its likeliest cause:** `in_use` still `claude`, or `apply` not run. Replacement for the text of `Fail(404, ...)` in 4.1:

> `no service for the model id <asked>: an id is <service>/<model id>, the services here: first, second; door: "in_use": "api" in forge/project/models.json, then models.py apply, then a new session`

## Fork F1: recommendation

Option a), with one change: the run is made before 1.0.0, and Anthropic's address is one of its two services, since that is the owner's own example. No code waits for it.

What Anthropic's page says, read 29.12.2026: the address is `https://api.anthropic.com/v1/`; `stream`, `stream_options`, `tools`, `parallel_tool_calls` and the Bearer header are supported, which is what the gateway sends. Against it: no prompt caching, so a long Lead session pays its whole context at each call; a forced `tool_choice` gives 400 on some models; system messages from the middle of a session move to its top; a key bound to the whole organization needs a header with the workspace, which the gateway does not send. The page calls the layer a tool for testing. Whether a Claude Code session passes is not measured.

Replacement for the last cell of the row F1:

> a), and the Lead's run of section 7 takes this address as one of its two services, before 1.0.0, with a key made for one workspace. It passes: `forge/api.md` gets the line below. It fails: the page says that the Lead on Anthropic beside a worker on another service does not work yet, and the owner is told, since it is her example.
>
> `- Measured with Anthropic's Chat Completions address, https://api.anthropic.com/v1, as one of two services in one run. Anthropic calls it a tool for testing, not a long-term solution, and it has no prompt caching: a long session costs more there than in Claude Code without the gateway.`

In section 7, `The run on two real services: the Lead, after the merge` becomes `The run on two real services, Anthropic's address one of them: the Lead, after the merge and before 1.0.0`.

## Standing questions

- Q1, fit to the brief: fit_with_fixes -- rulings 1 to 8 are carried; ruling 3 ("and it is so") fails by F1, ruling 5 by F2.
- Q2, silent points: fit_with_fixes -- F3, F7, F11.
- Q3, seams: fit -- node 2 and node 3 share no file; the import of `models` inside the function keeps the one-service run alone.
- Q4, class: fit_with_fixes -- F1 and F9 are the readers left out.
- Q5, tests: fit -- by the draft's estimates about 206 test lines (110 + 50 + 40, about 6 for F1) against about 270 code lines (180, 55, 35); the branch adds none yet. No row to cut.
- Q6, duplication: none found: `models.py` reuses `project._parse`, `_row`, `_repeats`, `_bytes`. `install_joins._edited` also changes a JSON value in place, but only a top-level key of the data file; it cannot serve TOML or a role page.
- Q7, code quality: fit -- no function of the plan nears 60 lines.
- Q8, line ends: fit -- F7's run covers CR LF.
- Q9, ratchets: none raised. `rules_coordinator` falls by 24 bytes.
- Q10, VARIETY and invariants: fit_with_fixes -- I1, I3, I4 hold by reading; I2 by the run; I5 by F2. An unknown model id is refused by the gateway, never guessed.
- Q11, judgment in code: fit -- code judges shape and equality only.
- Q12, one road: fit -- both hosts by one table; one service and several by one `route`.
- A factory node: n/a -- nothing under `factory/`.
- otherwise: fit_with_fixes -- tried: a role with `null` (F2, F3), an id with no service (F12), a model edited by hand (F6), a place that cannot be read (check red with a door, apply writes nothing).
- Too heavy for the request: the update's own reading of `models.json` (F2 takes it out). The rest is needed: one file, one program with three words, one check, one option of the gateway.

## Spot-checks

- "The gateway sends one key to one address": read `chat_gateway.py`. `srv.key` and `srv.upstream` leave only in `fetch_reply`; redirects are refused; scrub stands at `http_error`, `stream_error`, `call_retrying`, `Log.write`, `send`, `send_error_json`, `messages`. The draft names every one. The latch, the kept reasoning and the served-model check are per asked id or per service after the change.
- "The one-service tests stay unchanged": no test calls `scrub`, `Log`, `read_stream` or `http_error`, or reads `srv.key` (Grep `cg\.|srv\.|\.key`; control: `cg.make_server` hits 5 lines).
- "All six Codex files have LF ends": `grep -c` for CR gives 0 in each.
- First install beside a `.claude` of the project's own: a role page stays the project's, `settings.json` is joined by key, the start reads after the write; so the made file names what stands.
- A project that never runs `apply`: the made file equals the places, so `check` is green until someone edits one of the two.

replacement texts: F1 to F12 and the fork re-read; not re-read: none. Run as code: F1 (the commit above, both suites), F2 (inputs: replaced, recorded, joined role page, JSON and TOML, with own, default and no model), F7 (72 swaps and 21 rows), F8 (the commit line).

probe: none -- a plan gate, no code of the plan exists.

Not done: `forge_build.py prove` with the change; a prototype of node 2 (read only); the key-like pattern of section 2 on real ids; `vulture`.

## Trail

- Whole: the brief, the draft, `chat_gateway.py`, `install.py`, `install_joins.py`, `start_project.py`, `project.py`, `page_merge.py`, `rule_cuts.py`, `forge-build.json`, `api.md`, `roles.md`, `project.md`, `install.md`, `checks.md`. Part: `forge_build.py`, `size_ratchet.py`, `spend.py`, `budget.py`, `seeded.py`, `arm.py`, the tests of install, start and gateway.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11553ZSB-1` (`m.py`, `run.py`: the draft's code; `v2/`: F7's; `mkmodels.py`, `test_scen.py`: F2; `clash.py`; `clone`, `rel`, `proj`).
- `run.py`: `twelve files x LF/CRLF x 3 ids, bad: 0`; `test_scen.py`: `14 passed`; `clash.py`: the draft with `null`: 1 clash in each of three cases, F2: 0.
- Anthropic's page: `https://platform.claude.com/docs/en/cli-sdks-libraries/libraries/openai-sdk`, read with curl; no model service was called.
