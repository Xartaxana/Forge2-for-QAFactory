# Phase 3: the two JSON pages, joined by key and hook (t-11444ZSB, L-705ZSB)

designer: this file. variety: none -- the factory's package does not change. No shell: every count of lines is an estimate.
Checks: shape and read-back -- data (code), shape; a thing both changed -- intent (the person).
Direction of error: it may stop where a person sees no clash; it joins past one only as "Can run twice" says.

## 1. Replaces section 4's paragraph "For the JSON files also"

**The two JSON pages** (`page_merge.JSON_PAGES`) are not compared by lines: `merge`, `lost` and `counts` never see them. `merge_json(mine, base, theirs, keep_mine, page)` gives `(Merged, Counts)`, both types as they are. They stay in the key `lines` and keep `by`, for the delivered text.

1. **Read.** Each page is parsed (no key twice, no NaN) and judged by `ratchets.hook_entries`.
2. **Keys.** Objects on both sides are joined key by key. Any other value, a list too, is one unit: changed by one side, that side's; by both alike, that; by both differently, or changed here and deleted there, a clash.
3. **Hooks.** The unit is the hook's own object (command, type, timeout, all of it). Compared is the list of places it stands at: its event, and what its group says beside `hooks`, the matcher among it.
   - Another place: the same hook, moved. Rule 2 holds for the list of places.
   - Another command or timeout: one hook taken out and one added; the file says no more. So what the release took out and what it added **at one place** is one change. It is a clash when the project gave one of the hooks taken out other places, or took one out too while the page lacks an added one, or took one out and put its own there while the release added none.
   - A clash holds the whole change: an old hook never goes while its new wording waits.
4. **Clash.** Without `keep_mine` no text; with it the project's side stands there and all else is joined.
5. **Write.** The project's document is changed in place. A hook that comes goes to the end of the first group of its place, else into a new group at the end of its event; new keys go last; a group or event the join empties goes, after the additions, so a reworded group keeps its position. The project's indent (2 where none is seen), non-ASCII as it is, LF, no UTF-8 mark. Where nothing comes, the project's bytes are returned.
6. **Read back.** The new text must hold each hook exactly where step 3 put it, else `Cannot`.

A place is always taken from one page, so no hook stands where neither has it. A hook the release adds comes under the release's matcher, also where the project chose another for its neighbour.

**Shown.** Such a `Clash` has `line` 0 (the plan then prints no line number) and one line for each key, or hook and place: `model: "opus"`, `PreToolUse {"matcher": "Bash"}: {"command": ...}`; an empty side prints `(deleted)`. With `--keep-mine` each release line the project's side lacks is named: `does not come: <page>: <line>`. The count is of keys and hooks, a reworded hook as one: `by key and hook: .claude/settings.json: 1 come, 2 are yours, 0 wait`; the closing sum of rule lines leaves it out. A written page gets `written anew, line breaks and escapes may change: <page>`.

**A way through.** `--keep-mine` never refuses a clash; only a broken page stops it (B1 to B3). The kept text is then the new release's, so the clash returns only when the release changes that hook or key again.

**Can run twice.** (a) The release changes a hook's command and matcher at once: if the project had reworded it, it stops, and with `--keep-mine` both run; if it had deleted it, the new one comes without a stop. (b) At the first meeting the project has the same script in other words. (c) The project put a reworded copy beside ours. The plan's hook lines show the new one as `added`; the door is to delete one.

### Decision table

`Bash[a t]`: one event, matcher Bash, hooks a and t; a1, a2: a reworded; keep: the page after `--keep-mine`. The first column is the id of the row in `test_json`; B rows are in `test_json_refused`.

| Id | Base | Project | Release | Outcome |
| --- | --- | --- | --- | --- |
| H1 | Bash[a] | Bash[a own] | Bash[a2 t] | Bash[own a2 t] |
| H2 | Bash[a] | Edit[a] | Bash[a t] | Edit[a] Bash[t] |
| H3 | Bash[a] | Edit[a] | Bash[a2], or none | stops; keep Edit[a] |
| H4 | Bash[a] | Edit[a] | Agent[a] | stops; keep Edit[a] |
| H5 | Bash[a] | Edit[a] | Edit[a] | nothing waits |
| H6 | Bash[a] | Bash[a own] | Agent[a] | Bash[own] Agent[a] |
| H7 | Bash[a] | none | Bash[a2], or Agent[a] | stops; keep none |
| H8 | Bash[a] | none | Bash[a t] | Bash[t] |
| H9 | Bash[a] | none | none | nothing waits |
| H10 | Bash[a] | Bash[a1] | Bash[a2], or none | stops; keep Bash[a1] |
| H11 | Bash[a b] | Bash[b] | Bash[a2 b2] | one stop; keep Bash[b], a2 and b2 named |
| H12 | none | Bash[t] | Bash[t] | once |
| H13 | none | Edit[t] | Bash[t] | stops; keep Edit[t] |
| H14 | Bash[a] | Bash[a2 own] | Bash[a2] | nothing waits: taken by hand |
| H15 | Bash[a] | none | Bash[t], no kin of a | stops, though a person sees no clash; keep none, t named |
| H16 | Bash[a] | Bash[a a] | Bash[a t] | Bash[a a t] |
| H17 | Bash[a] | Bash[a a] | none | stops; keep Bash[a a] |
| G1 | -- | an empty group | -- | stays where it is |
| G2 | -- | -- | an empty group, or hooks in a new order | does not come, not named: no hook in it |
| G3 | a third key in a group | -- | that key changed | its hooks moved: H4, H6 |
| K1 | `model` | changed | changed otherwise | stops; keep the project's |
| K2 | `permissions.allow` | changed | changed otherwise | K1, the whole list (J2) |
| K3 | a key | deleted | changed, or the reverse | stops; keep the project's |
| K4 | -- | -- | a new key | comes, last in its object |
| K5 | -- | an object | another kind of value | one unit, K1 |
| B1 | -- | a key twice, no JSON, empty, not UTF-8, wrong hook shape | -- | refused, exit 1; door: mend it, commit, run again |
| B2 | the same | -- | -- | refused; door: put the release's file in whole, commit, run again (F4), then your changes |
| B3 | -- | -- | the same | refused; door: take another release |
| W1 | -- | own order, tabs, Cyrillic | something comes | order, indent, letters stay |
| W2 | -- | CR LF, one-line lists | nothing comes | byte for byte |
| M1 | `{}` | own hooks and keys | any | first meeting, section 2 |

An absent page is F8, one nobody changed F2 or F5: not read here.

## 2. Replaces section 5's JSON row

| `.claude/settings.json`, `.codex/hooks.json` | `merge_json(mine, b"{}", theirs, True)`: all of the project stays, the keys and hooks it lacks come (section 4). No stop: what both have differently stays the project's and is named, `stays yours: <page>: <line>` and `does not come: <page>: <line>`. Every hook is in the plan. `disableAllHooks` stays, and is named |

Left for N4: this call, the two notes, the word on `disableAllHooks`: about 8 lines, not 30. New: a list is one unit (J2).

## 3. Other sentences of the spec

Section 4: in "The list", `they are joined by key and hook`; in the guard, `, not for the two JSON pages` goes. Section 10: `test_lost` loses "a hook taken out"; the three tests below come. Section 12: N2b comes, N4's code 150 -> 130.

## 4. Calls of install.py

| Where | Change | Lines |
| --- | --- | --- |
| `join` | for `JSON_PAGES`: `got, count = merge_json(...)` in the same `try`, its count line and two notes; no `said.pages`, no `check_join` | +9 |
| `check_join` | the JSON half goes | -5 |
| `moved_notes` | the skip in the loop over `said.pages` goes, the one in `pages` stays | -2 |
| `clash_lines` | `, line N` only when not 0 | +1 |
| `hook_lines` | reads `page_merge.hooks(raw)[1]`, `{hook text: places}`; catches `page_merge.Cannot` | 0 |

`plan_code` is unchanged: it covers a clash by its three sides.

## 5. Card N2b

owns: `forge/tools/{page_merge,install}.py`, `forge/tests/{test_page_merge,test_install}.py`, `forge/mechanisms.json` (cost row). tier: builder. Starts when N3a is handed back, lands in its pull request. Without the critic's patch, but with its blank-line row of `test_lost` (finding 3).
Otherwise: a case the table does not name -> a clash; a shape -> `Cannot`; complexity over 19 -> split where step 3 forms the changes.

test: `test_json`: the table, each stop also with `keep_mine`: text, sides, counts.
test: `test_json_random`, 300 seeded pages, `keep_mine`: never refused; what the project added or moved stands at its places; what the release added stands or is in a `Clash.theirs`; nothing where neither page has it; the same release again changes no byte.
test: `test_json_refused`: B1 to B3.
test: `test_install.py`: one stop, then `--keep-mine`; the lines of "Shown".

| | Comes | Goes |
| --- | --- | --- |
| `page_merge.py` | 115: read 20, keys 20, hooks 25, write 25, the function 25 | 24: `_hooks`, `json_fault` |
| `install.py` | 10 | 7 |
| tests | 102 | 9: `hooks()`, the six `json_fault` lines of `test_lost` |

## 6. Forks

- **J1. Structure or the critic's patch?** The join is over the brief's 70 lines. (a) This draft: 91 more in `page_merge.py`, about 20 fewer in N4, one join for both moments -- **recommended**. The patch must guess from clash lines why a hook is missing, the spot where two rounds failed, and it still refuses H2 and H6, plain joins here. (b) The patch: 24 lines more, run on 740 random pages; N4 writes its own join; a page answered by hand may stop again (23 of 740).
- **J2. `permissions.allow`, `deny`, `ask`: one unit or by item?** (a) By item: the project's, less what the release took out, then the release's new ones; a clash only when both took out one item and each added another -- **recommended**, 8 lines more. As one unit, a project with its own list gets none of our items at the install (today's section 5 gives them) and stops at each change. (b) One unit, as the brief says and the text has it.
- **J3. Name the keys that come?** The plan shows hooks, but not a right in `permissions` or a `model` that comes, by F1 too. (a) `comes: <page>: <line>`, 4 lines in `install.py` -- **recommended**: no right should come unseen. (b) Leave it to the git diff.

The text stands on J1 (a), J2 (b), J3 (b).

**Small choices closed:** the code stays in `page_merge.py`, whose types it shares; the order of hooks in an event is not compared (that a host runs them side by side: estimate, not verified).
**Left out:** the project's matcher with the release's new command (H3 as `Edit[a2]`): no page has that hook. The person writes it, then `--keep-mine`.

## 7. Readers

- `install.py`, the one caller of `json_fault`, `_hooks`, `JSON_PAGES`: section 4. `test_page_merge.py`, `mechanisms.json`: the card.
- Unchanged: `ratchets.py::hook_entries` (one more use); `size_ratchet.py`, `session_start.py` (read the page on disk, same shape); `forge-build.json`, `forge_build.py`, `release_manifest.py` (`lines`, `by`); `forge/docs/session.md` (names the files).
- Blind spots: transitive, `size_ratchet.py` in CI, no change; built path, `kept_name`, unchanged; pinned value, none; prose, section 3; base, N3a's worktree is still being written: the builder greps again.
- Who else writes these pages: the person; perhaps the host's own dialogs (estimate, not verified), which count as the project's change. `start_project.py` does not name them.

## 8. Trail

Whole: the fix review, `page_merge.py` and its tests, `install.py`, both JSON pages, the phase 3 spec. In part: `ratchets.py`, `dispatch.py::READER_ROOTS`.
Grep: `JSON_PAGES|json_fault|page_merge|hook_entries|settings\.json|hooks\.json` over `forge/**/*.{py,json,yml}` of ph3; `json_fault|JSON_PAGES|page_merge|settings\.json` over `.claude/`, `.github/` of t-11440ZSB: 0 hits (control `budget\.py`, `all-green`: 3 and 2).
Cited: the Lead's facts, the review's counts. No code was run.

similar: `project.rows` joins two halves with no base: another join.
friction: none.
