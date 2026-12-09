# Code re-review t-9748: ids N2 fix round (branch w/t-9740, diff 926b86c7..944238a)

critic: t-9748. Against: verdict forge/specs/reviews/20261208-ids-n2-code-review.md (t-9742, findings 1-6) and the Lead's fix-round edges (6 (c) doors on malformed and cannot-resolve texts; 6 (b) dropped). Tree: /home/user/wt-t-9740, `git status --porcelain --ignored` empty before and after my runs.

## Verdict lines

- finding 1 (test_serve): fit -- split into `test_snapshot_keeps_a_tagged_l_task` and `test_change_priority_of_a_tagged_l_task_goes_through_owner_set`; the negative half is now real and the change() row exists (kill traces under Spot-checks 2, 3). The new row has a dead line, finding C.
- finding 2 (one L token): fit -- `L_TOKEN` at refs.py:32 is read by LIST_ID (refs.py:33) and `Forms.both` (refs.py:55). Exact-text grep over forge/tools, forge/hooks, forge/board, measure/tools, factory gives 1 hit, the constant itself, which is also the positive control.
- finding 3 (red-before): fit -- the Lead relays the builder's line: base bd4c2ae, 7 failed, 78 passed, test_refs[35] among the failures. 7 + 78 = 85, which is the head collect count of test_refs. Row [35] is the requested row: `cites L-7` with `print('L-7KQZ')`, expected exit 1, `L-7: not in the list`. 7 reds matches my t-9742 trace (7 of the 10 new rows). I did not see the verbatim tail; it is outside my manifest.
- finding 4 (AR naming): fit -- commit 944238a names AR-9, AR-20 and I3. The merge commit should carry the same line.
- finding 5 (test_carry row): fit -- the commit names the replaced row ("test_carry L-1KQZ 'tagged L home' replaced ... guarded by test_refs list_ids"). test_carry is not in the diff (diff --stat: 2 files).
- 6 (c) doors: blocker -- all four texts now carry an expectation or a door: cite malformed (refs.py:283), cite cannot-resolve (refs.py:285), card-line malformed (refs.py:227), card-line not-in-list (refs.py:228). The allow-row door is real: `allow_key` is (file, token), and for both the `list` and `cardline` kinds the token is the id, which `judged_reds` skips when (rel, tok) is not open. The fix copies the door phrase three times (finding A, blocking). The expectation is vague (finding B, not blocking).
- border: fit -- the diff does only what the findings prescribe: test_serve (F1; `pane` and `rec` are the setup the two rows share), L_TOKEN (F2), L_DOOR plus the four doors (6 (c)), commit lines (F4, F5). refs.json, test_refs and test_carry are untouched. No reader outside tests parses these texts (grep of the four phrases over forge, .github, measure, factory: only test rows and other tools' own `cannot resolve W-/D-` texts).
- tests: blocker -- finding C. Otherwise each behaviour has one row with an `expected from` source. The rows run in-process (no subprocess per check). No duplicate row. test_serve stays one file with one world builder (`pane`).
- duplication and consistency: blocker -- finding A (door phrase at refs.py:34, :228, :285; refs.py:342 already writes doors as `(door: ...)`). Tokenizer: one L token (F2). Refusal-text builder: none in refs.py to reuse. Path resolver: not touched.
- code quality: blocker -- finding C (test_serve.py:90 dead monkeypatch). No new function over 60 lines or 3 nesting levels.
- one road: fit -- no language, project or case branch. The doors are one text on every L id path.
- factory node: fit -- not a factory node: no factory/ path in the diff.
- VARIETY: fit -- an unknown token is still red with a named message and now a door. Nothing is skipped and there is no silent default.
- architecture: fit -- AR-9 is touched and named (refusal texts). AR-20 is named, but the fix diff adds no ratchet row (refs.json untouched). I3 is named (one grammar, one token text).
- ratchet rows: none added or raised in the fix diff.
- class completeness: the sibling map is "refs.py refusal texts naming an id". The four L texts are fixed. Four refs.py texts still have no door: refs.py:230 card line `no heading` / `headings in`, refs.py:274 `card id <k> has no heading`, refs.py:280 `plan key ... does not resolve exactly once`, refs.py:578 `card <k> has two status lines`. Outside the map: carry.py:300 `<where>: <tok> cannot resolve` (an N2-owned file), words.py:205 and words.py:238 `malformed id` (N1 zone; it now differs from the refs.py text for the same defect), pre-push:126. See finding D.
- probe: none -- no runner with `--root` exists in forge 2 (role text: tool none yet). The dispatch allows mutation only on a scratch copy, and the role forbids copy, edit and restore by hand. Killing power is judged by tracing head code (Spot-checks 2, 3). The builder reports its own scratch-copy mutants.
- overall: blocker -- 2 blocking findings (A, C), each a one-line fix; failure_class: capability.

## Findings

A. BLOCKS (copy-paste, the class of F2). The text "add the record or an allow row in forge/refs.json" appears three times: in L_DOOR (refs.py:34) and as literals in refs.py:228 and refs.py:285. Failure scenario: a later edit of the door (e.g. naming the tool that adds a record) changes one copy, and the cite and card-line refusals then name different doors for the same defect. That is the scenario F2 removed for the token. The file already has a door form: refs.py:342 `(door: write the path, or an allow row)`, and the same `(door: ...)` form appears 7 times in forge/tools and forge/hooks. Fix: one constant for the resolve door, used by L_DOOR and both cannot-resolve texts, written in the file's `(door: ...)` form.

B. NOT BLOCKING. L_DOOR's expectation "expected L-<n> or L-<n><tag>" does not say what a tag or a number is. The grammar is "number from 1, optional 3-capital tag" (journal.py id_form docstring; `TAG_RE = [A-Z]{3}`, `NUM_TEXT = [1-9]\d*`). Input `L-9KQ` or `L-07KQZ` -> "malformed id L-9KQ; expected L-<n> or L-<n><tag> ...". A party who reads `KQ` as a tag, or `07` as a number, still cannot see why the id was refused (AR-9: "names the expectation"). Fix: say "<n> from 1, <tag> 3 capitals A-Z".

C. BLOCKS (dead code). forge/tests/test_serve.py:90 `seen = call(monkeypatch, 0, b"")`. It installs `call`'s fake `subprocess.run`, and line 91 replaces that fake at once. The only thing kept is the empty dict. A reader takes `call`'s fake (which needs `kw["input"]`) for the door under test, but it never runs. Fix: `seen = {}`, or make `call`'s fake accept a call with no input and drop line 91.

D. NOT BLOCKING this round (the dispatch's non-goal: text the fix diff did not touch). AR-9 class leftovers, listed under class completeness: four refs.py texts naming an id with no door, plus carry.py:300, words.py:205, words.py:238 and pre-push:126. Proposed node (owner: the Lead opens it and issues its id; executor: a builder for refs.py and carry.py (N2 files) and a builder for words.py (N1 zone)): one door form on every refusal that names an id. This verdict proposes it; opening it is the Lead's decision.

## Seam and class notes

- Owns: test_serve.py and refs.py only. LF kept (CR count 0 in both files at 944238a). Nothing reordered: L_TOKEN and L_DOOR are added beside LIST_ID.
- Commit text has no Cyrillic (read).

## Spot-checks

1. Allow door (6 (c)): `allow_key(row) = (row["file"], row["token"])`. card_line_findings returns `(rel, i, "cardline", ...)` and key_findings returns `("list", m.group(0), ...)`, so in both the token is the id. judged_reds `continue`s when (rel, tok) is not open. The door is true for both kinds.
2. Snapshot row, traced on serve.py:71. Base mutant `L-\d+`: `L-9KQZ` does not fullmatch, so there is no `original`, and line 80 raises KeyError -> red. Too-loose mutant `L-[0-9][A-Za-z0-9]*`: `L-9KQ` fullmatches and is joined to `rec("L-9KQ")`, so `original == "t"` and line 82 is red. Head: `L-9KQ` fails id_form, there is no `original`, and the row is green.
3. Change row, traced on serve.py:199. Mutant `L-\d+`, or the branch dropped: `task["priority"]="P1"` and then `save(plan)`, so the fake is never called and `seen["cmd"]` raises KeyError -> red. If save reached PLAN, the plan bytes would differ as well. Mutant with the argv order or name changed: `cmd.index` raises ValueError -> red. The revision is taken from `snapshot()`, so the guard at serve.py:160 passes at head. Builder claim "serve L-\d+ gave 2 red": consistent when both sites are mutated.
4. Lead witness reproduced: 302 passed; refs green.

## Trail

- Read: t-9742 verdict; `git diff 926b86c..944238a` (2 files) and the commit body; test_serve.py helpers (Done, call); serve.py snapshot, save, change; refs.py allow_key, card_line_findings, list_ids, Ctx.list_has, key_findings, judged_reds; journal.py id_form, TAG_RE, NUM_TEXT; words.py cite texts; carry.py and pre-push refusal texts; frame spec AR-9 and AR-20 lines.
- Greps: L token text exact (1 hit); door phrase in forge/tools (3); `(door: ` in forge/tools and forge/hooks (7); reader texts across forge, .github, measure, factory (test rows only); line length >140 in refs.py (4 lines, 2 already at base; no line-length gate found in ci-jobs.json, ci.yml or ratchets.py).
- In the worktree, `FORGE_SESSION=critic-t-9748`, `-p no:cacheprovider`:
  - `python -B -m pytest forge/tests/test_refs.py forge/tests/test_carry.py forge/tests/test_serve.py -q -p no:cacheprovider` -> `302 passed in 3.28s`
  - `python -B -m pytest forge/tests/test_refs.py -q -p no:cacheprovider --collect-only` -> `85 tests collected in 0.04s`; row [35] read from the parametrize table (cites L-7, print('L-7KQZ'), exit 1, `L-7: not in the list`)
  - `python -B forge/tools/refs.py check` (worktree) -> `refs: green`, exit 0
