# Re-review: the launcher's tail, fix round (dfa7531d on 314774a9)

critic t-11042WZE, 25.12.2026. Scope: the fix diff against findings 1 to 5 of `20261225-launcher-tail-code-review.md`.

verdict: fit_with_fixes -- all five fixes are in and work; one test row is missing, it does not block
failure_class: spec (the first review changed the command-file read and gave no row for it; the builder did what it asked)

## Fixes of the first review

fix 1: fixed -- a UTF-16 template: `refused: prompt template tmpl.md: unreadable or not UTF-8 text`, exit 2, no clone; all 21 cards (both projects) fill to byte-equal prompts on both commits
fix 2: fixed -- a YAML date in `name`, `truth_version` (dry run too) or `profile` (both arms): `<field> must be text`, exit 2, no clone; a `TypeError` or a misleading "absent" before
fix 3: fixed -- a UTF-16 `CLAUDE.md` refuses with the verdict's door; a UTF-16 command file gets "holds another command"; no clone left; its row is finding 1
fix 4: fixed -- both rows are there and each kills its mutant (probes 1 and 2)
fix 5: fixed -- the two comment lines stand directly above `PRICED`

## Findings

1. **`forge/tests/test_score.py:1049`: the byte comparison of the command file has no row** (does not block; fix before merge). Probe 3 put the old text read back into `place_command` and the test stayed green; the five rows that fail on the old `arm.py` do not cover it either. Exact text, on the existing test:
   ```python
   @pytest.mark.parametrize("encoding", ["utf-8", "utf-16"])
   def test_command_place_holding_another_file_refuses_and_command_mark_contaminates(world, encoding):
   ```
   and its first write becomes `.write_text("mine\n", encoding=encoding)`. Tried on a copy: 2 passed with the new `arm.py`; with the old one the `utf-16` row fails in `UnicodeDecodeError`.

## Verdict lines

logic beyond the five fixes: none -- the `arm.py` part is the verdict's exact text; the test part is its rows and helper
Tests: fit_with_fixes -- finding 1; red before is real: 5 failed, 391 passed with the old `arm.py`, none on import
one road: fit -- no language, project or runner name added
factory node: none -- no `factory/` file changes
otherwise: fit -- command file tried absent, same, CRLF, BOM, empty, cut character, UTF-16, Latin-1: the first two prepare, the rest refuse and stay untouched
VARIETY: fit -- each new refusal names the file or the field
Architecture: fit -- readers only; no record field, producer or fingerprint cell changes
DUPLICATION AND CONSISTENCY: none found -- compared the new helper `utf16_source` with `entry_source` and `pkg_source`: the same form, other content
CODE QUALITY: fit -- 8 to 45 lines per touched function; the dead `str()` is gone
Ratchets: not measured -- `gh run list --branch w/t-11039WZE` printed nothing
class completeness: walked encoding, cut character, BOM, line ends, empty, absent; no new sibling met

## Measured before the close read

- Prices: a frozen copy of 33 transcripts (nested ones included), 61.002811 USD on both commits; the total and all 33 single-file results byte-equal.
- Cards: 21 load, to the same dicts on both commits.
- `prepare`, 14 cases on both commits: the eight with a broken input of fixes 1 to 3 changed their answer, the other six did not.

## Probe

`python -B forge/tools/mutate_once.py --root <clone> --target measure/tools/arm.py`; the control was 396 passed there, and `git status --porcelain` was empty before and after.
1. `cache_creation` dropped from `unknown_keys`: `outcome: killed`, on the new row.
2. An unreadable `prepare.json` refuses, an absent one still passes: `outcome: killed`, on the new row only.
3. `place_command` reads text again: `outcome: survived` -- finding 1.

## Trail

Read: the header; the first review; the whole diff and commit message; `arm.py` `read_doc`, `card_texts`, `card_values_why`, `place_command`, `fill_prompt`, `install_factory`, `check_factory`, `unknown_keys`, `tool_list` to `main`; the touched tests and the `world` fixture.

Run, in `/tmp/claude-0/s/707928842598/scratchpad/t-critic-tail-2` (`old`, `redb`, `new`, `mut`, `trial`): `money.py`, `loads.py`, `fill.py`, `test_snag.py`, `place.py`.
- DoD command in the worktree: `794 passed in 46.25s`; `git status --porcelain` empty.
- `git diff --check`: nothing; no CR in the diff.

Not checked: Windows; the builder's cyclomatic complexity figures; CI.
