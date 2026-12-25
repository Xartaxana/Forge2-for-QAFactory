# Code review: the launcher's tail (314774a9 on 94aa39ee)

critic t-11040WZE, 25.12.2026.

verdict: fit_with_fixes -- five fixes before merge, none blocks: no price, no kept comparison and no card load changes
failure_class: spec (fixes 1 to 3 are siblings the dispatch did not list; fix 4 is two edges its `test:` line left out)

## Findings

All five were applied together on a copy: 794 passed (the four DoD files and `test_prompt_templates.py`), 21 cards load as before, highest complexity of a touched function 11. The five new rows of fixes 1 to 3 fail on 314774a9 (run). No new row fails on import.

1. **`arm.py::fill_prompt`: a UTF-16 template is a `UnicodeDecodeError`** (snag 1, reproduced through `prepare`). Exact text:
   ```python
   except (OSError, ValueError):
       raise Refuse("prompt template %s: unreadable or not UTF-8 text" % card["prompt_template"])
   ```
   In the same function `text.replace(k, str(v))` becomes `text.replace(k, v)`: item 1 made `str` dead. Row in `test_prepare_refuses_and_leaves_no_clone`:
   ```python
   ("free", lambda t: (t / "tmpl.md").write_text("x", encoding="utf-16"), {}, "prompt template tmpl.md: unreadable or not UTF-8 text"),
   ```

2. **`arm.py::card_texts`: a YAML date in `name`, `truth_version` or `profile` breaks `prepare`** (snag 2, now run). All three give `TypeError: Object of type date is not JSON serializable`; `truth_version` does so in a dry run too. `profile` is the builder's miss: arm `free` never checks it, but `launch_fields` records it. No clone is left. Exact text, in place of `optional = (...)`:
   ```python
   optional = [("stand.%s" % f, card["stand"].get(f)) for f in ("script", "root")]
   optional += [(f, card.get(f)) for f in ("knowledge_store", "name", "truth_version", "profile")]  # the last three go into prepare.json
   ```
   Rows: add `"name", "truth_version", "profile"` to the field list of the new generator row in `test_load_card_refusals`. No card in the repository holds a non-text value there.

3. **`arm.py::install_factory` and `place_command`: a project file that is not UTF-8 is a traceback** (the sibling walk; both run). The clone's `CLAUDE.md`, or its file at the command place, in UTF-16 ends `prepare --arm free+factory` in `UnicodeDecodeError`. Exact text in `install_factory`:
   ```python
   try:
       old = open(target, encoding="utf-8").read() if os.path.isfile(target) else ""
   except UnicodeDecodeError:
       raise Refuse("the project's %s is not UTF-8 text; door: save it as UTF-8 and commit it, then `prepare` again" % place)
   ```
   In `place_command`, compare bytes, so the existing refusal answers: `if os.path.isfile(target) and Path(target).read_bytes() != block.encode("utf-8"):`. Row in `test_prepare_refuses_and_leaves_no_clone`, with a helper beside `entry_source`:
   ```python
   def utf16_source(tmp):
       (tmp / "src" / "tests" / "CLAUDE.md").write_text("x\n", encoding="utf-16")
       gitrun(tmp / "src" / "tests", "add", "-A")
       gitrun(tmp / "src" / "tests", "commit", "-qm", "utf16")
   ```
   ```python
   ("free+factory", utf16_source, {}, "the project's CLAUDE.md is not UTF-8 text"),
   ```

4. **Two named edges have no row.** The code is right in both.
   - An unknown key inside `cache_creation`: probe 1 removed that branch of `unknown_keys` and the tests stayed green. Row in `test_session_money_reads_usage`:
     ```python
     ([msg(cache_creation={"ephemeral_5m_input_tokens": 0, "ephemeral_1h_input_tokens": 0, "ephemeral_1d_input_tokens": 9})],
      (0.006, ["cache_creation.ephemeral_1d_input_tokens"])),
     ```
   - An unreadable `prepare.json`. Row in `test_compare_reads_the_tool_lists`: `(["h"], b"{", 0, "comparable; tool list unknown: {1}"),` and the write becomes `open(..., "wb").write(harness if isinstance(harness, bytes) else json.dumps({"harness": harness}).encode())`.

5. **`test_arm_prepare.py`: the new test took another table's comment.** It was inserted between the two lines `# expected from: note 20261225-arm-usage-reader-note ... A text = the reason.` and `PRICED`, which they explain. Move those two lines back directly above `PRICED = {`. Test row: none, text only.

## Verdict lines

item 1: fit_with_fixes -- 2; every listed field refuses by name for a number, a list, a date and a boolean; on the base all of them loaded
item 2: fit -- UTF-16 and a cut character refuse in `objects` and `check`, at head and at the base commit; the command prints `refused:`, exit 2
item 3: fit_with_fixes -- 4; behaviour as ruled in 15 cases
item 4: fit_with_fixes -- 4; price kept, key named on the row and in the line
snag 1, UTF-16 template: a fix of this round -- 1
snag 2, YAML date: a fix of this round -- 2
removed `knowledge_store: 3` row and `isinstance` branch: fit -- dead; `prepare` is the only caller of `check_factory` and loads the card first; the refusal is now a load row
logic beyond the four items: none -- `utf8` and `file_lines` replace three copies of one read
Tests: fit_with_fixes -- 4 and 5; expected values come from the rulings; no duplicate row
one road: fit -- no project or language name; the harness's key names are one data list with a default (named, not voided)
factory node: none -- no `factory/` file changes
otherwise: fit_with_fixes -- tried: unknown key at each level, empty, 90 characters, lone surrogate; harness list absent, text, empty, reordered; card values of four types; three fields fall through (2)
VARIETY: fit -- an unknown key or list stops nothing and is said
similar and friction: fit -- complexity figures reproduced (16, 13, 11, the rest under 10)
Architecture: fit -- `money.not_priced` has one producer, and `emit` reads it; `harness` is written by `prepare` and read by `launch` and `compare`; `compare` and the fingerprint code are untouched
DUPLICATION AND CONSISTENCY: none found -- `read_doc`, `shown`, `emit` reused; read: every `open(`, `read_text` and `decode` of both tools
CODE QUALITY: fit_with_fixes -- the dead `str` of 1; no function over 60 lines
Ratchets: not measured -- `gh run list --branch w/t-11039WZE` printed nothing; the diff changes no ratchet file
class completeness: walked value type, encoding, cut character, empty, absent, nesting; leftovers are fixes 1 to 3

## Sibling walk: files named by a card

- the card itself: refused already (`ValueError` is caught)
- prompt template: fix 1
- entry place and command place in the project: fix 3
- answers folder, `.env`, knowledge store: read or copied as bytes; UTF-16 passes, no traceback
- stand script: copied as bytes; a UTF-16 one is refused by the precheck
- output of git and the tools: decoded with `replace`
- `mcp_config`: only its path is used

## Not defects

- `prompt_values` of `0`, `""` or `false` loads as "none given", as on the base; nothing is filled.
- `factory` as a date loads for arm `free`: not read there and not recorded; `free+factory` refuses it.
- A top-level key literally named `cache_creation.ephemeral_5m_input_tokens` counts as known: no key in the census has a dot.
- New keys inside `output_tokens_details` or an `iterations` entry are not named: the dispatch lists two nested maps, and these break down counts already priced.
- On a line that makes the price unmeasured, unknown keys are not collected: there is no price to qualify. Names met on earlier lines stay on the row.
- `stage_cost.py` does not print the names: a non-goal of the node, and the run row it reads holds them.
- `--allow` does not open a tool-list difference. So `card-hook.yaml` and `card-check.yaml` (different `--settings`) now refuse against each other and against the other cards. This follows from ruling 21 as read in row 25. The other 18 cards outside ao3 share one list, so the `# comparable` lines of both runbooks hold.

## Measured (before the code was read closely)

- **Prices.** Frozen copy, 30 transcripts, 1446 usage lines: 56.2279059 USD on both commits; the total and all 30 single-file results are byte-equal; no `not_priced`, no `unmeasured`. My own census gives the same 16 key names (top level and the two maps), plus `output_tokens_details.thinking_tokens`.
- **Usage forms.** 16 forms, old against new: prices equal. A non-zero `web_search_requests` stays unmeasured, also beside an unknown key.
- **compare.** Different lists: exit 1, both named. Absent, torn, UTF-16, empty, non-map, deeply nested, no key, text: `comparable; tool list unknown: <row>`, exit 0. A fingerprint difference is printed alone.
- **Kept rows.** 29 files under `measure` with a fingerprint, all 841 pairs: same exit and same reason on both commits.
- **Cards.** 21 load to the same dict.
- **price.py.** CRLF, lone CR, BOM, U+2028, a deleted rates file, removed rows: same answers on both commits.

## Probe

`python -B forge/tools/mutate_once.py --root <clone> --target measure/tools/arm.py`; the two test files were green there before (389 passed), and `git status --porcelain` was empty before and after.
1. `cache_creation` dropped from `unknown_keys`: `outcome: survived` -- finding 4.
2. `if lists[0] != lists[1]` -> `if False`: `outcome: killed`, on the "tool lists differ" row.
3. `path` dropped from the source fields: `outcome: killed`, on the `sources.path` row.

I did not re-run probe 1 with the new row (three runs are the cap).

## Trail

Read: the header; the builder's dispatch; decisions rows 18 to 26; the earlier review; the whole diff; `arm.py` card loading, `prepare` to `launch_fields`, the money road, `compare_cli`, `main`; `price.py` readers and `main`; `stage_cost.py` readers of `arm`.

Run, in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-tail-1` (clones `old`, `new`, `mut`, `trial`, `redb`): `money.py`, `census.py`, `items.py`, `pr.py`, `fields.py`, `test_snag.py` (14 `prepare` runs), `tr.py` (applies the five fixes), `loads.py` of the earlier review.
- DoD command in the worktree: `777 passed in 44.55s` (the builder's 405 + 372); `git status --porcelain` empty.

Not checked: the builder's `ci.py --local`; Windows.
