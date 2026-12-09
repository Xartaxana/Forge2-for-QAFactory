# Code review t-9742: ids N2 (branch w/t-9740, diff bd4c2ae0...926b86c7)

critic: t-9742. Spec: node N2 of forge/specs/20261208-parallel-sessions-ids-draft.md (owns, does, edges, test, DoD) and its section 1 invariants. Tree: /home/user/wt-t-9740, `git status --porcelain` empty before and after.

## Verdict lines

- N2 refs LIST_ID + key_findings: fit -- id-like token `(?<![\w-])L-[0-9][A-Za-z0-9]*(?![\w-])` judged by `journal.id_form("L")`, malformed red `malformed id <tok>`, URL.sub first (test_refs URL row green with a malformed token inside the URL).
- N2 refs Forms.both + card_line_findings: blocker -- behaviour fit, but the token text is copied (finding 2).
- N2 refs list_ids: fit -- whole lines, fullmatch on id_form; live `worklist.py ids` prints 158 lines, 0 fail id_form (spot-check 2).
- N2 forge/refs.json allow rows: fit -- one row (forge/worklist.yaml, L-157KQZ); dropping the t-9158 row is right (spot-check 1).
- N2 carry DECIDER + L home: fit -- both through `words.journal.id_form`.
- N2 pre-push measure_refusal: fit -- mechanism judgement under Seam notes.
- N2 serve snapshot/change: fit -- code; its test is finding 1.
- tests: blocker -- finding 1 (lying name, a negative half that kills nothing, change() unguarded), finding 3 (red-before layer missing).
- duplication and consistency: blocker -- finding 2; analog words.py:47 named for the Lead (Seam notes).
- code quality: blocker -- finding 1 (test name says change(), body never calls it).
- one road: fit -- all 7 base sites reach the one grammar `journal.id_form` (refs, serve: import; carry: `words.journal`; pre-push: `HIO.tool_module("journal")`, the one lazy import of _io.py); no language, project or case branch.
- factory node: fit -- not a factory node: no factory/ path in the diff (diff --stat, 9 forge files); the draft's section 1 walks variety (none on factory axes 1-13; forge variety by data).
- VARIETY: fit -- unknown token -> red with a named message, never skipped; a `worklist.py ids` line off the grammar is dropped but cannot turn a verdict green (every cite and card id is judged by id_form before list_has); a broken journal.py in pre-push raises into `HIO.guard(..., "refuse")` (fail closed).
- architecture: fit_with_fixes -- finding 4 (AR-20 and AR-9 touched, not named), not blocking: no reader starved.
- ratchet rows: forge/refs.json allow (forge/worklist.yaml, L-157KQZ): absent -> present; reason "record L-158's text quotes the tagged example of the new id form (W-390) ...". Spec-authorised (N2 owns "two allow rows"); judged by ratchets.judge_list (stale, no reason). No other ratchet row added or raised.
- class completeness: base grep `[WDL]-(\d|[0-9]|[1-9])` over forge/tools, forge/hooks, forge/board, measure/tools, factory/tools, factory/hooks, .github (tests excluded) -> 7 hits at bd4c2ae (serve x2, pre-push, carry x2, refs Forms, refs list_ids; LIST_ID by its own shape), 0 old-form hits at 926b86c; char-class sites -> words.py:47 CITE_RE only (N1, stays); board.js no id literal (control: 28 `function`, 71 `id` lines); check_coverage.py and plan.json ownerIds opaque (spec). Neighbours in refs.py: list_has/card_line_findings callers walked (refs.py:476, carry.py:260).
- probe: none -- no runner with `--root` in forge 2 (role text: tool none yet; `ls forge/tools | grep -i -E "mutat|probe|refs"` -> refs.py only); killing power judged by trace against base code (Spot-checks 4).
- overall: blocker -- 3 blocking findings (1, 2, 3), each a small fix; failure_class: capability (tests and copy), plus spec findings 6 under failure_class spec that do not block the builder.

## Findings

1. BLOCKS. forge/tests/test_serve.py:61-76 `test_snapshot_keeps_a_tagged_l_task_and_change_priority_takes_it`.
   (a) The name claims `change` priority; the body never calls `serve.change`. Input: mutant serve.py:199 back to `r"L-\d+"`; the pane's priority on task L-9KQZ then writes `plan.json` priority instead of `worklist.py owner-set` (a second writer); no row is red.
   (b) The negative half (lines 74-76) kills nothing. Under base `L-\d+`, `L-9KQ` does not fullmatch -> no `original` -> KeyError at the test's `["original"]`. Under a too-loose mutant (`L-[0-9][A-Za-z0-9]*`), `L-9KQ` fullmatches and serve.py:72 `records[task["id"]]` raises KeyError inside `snapshot()`. Both satisfy `pytest.raises(KeyError)`. The builder's "weak" is right; it is worse: no distinguishing power.
   Fix: either add the change() row (monkeypatch `subprocess.run` as `call` does; assert the owner-set argv names L-9KQZ), or rename and record `tests not written: serve.change -- <why>`. Make the negative half real (store holds an `L-9KQ` record, assert `"original" not in snapshot()["tasks"][0]`) or cut it.
2. BLOCKS (copy-paste). forge/tools/refs.py:32 and refs.py:53 hold the same L token text `L-[0-9][A-Za-z0-9]*` twice; the spec says `both` "takes the same token". A later edit to one (e.g. the token end) leaves card lines and cites reading different shapes. Fix: one module constant used by LIST_ID and Forms.
3. BLOCKS acceptance (mechanical layer owed, not executed by the critic). The spec marks the findall row "red before the fix"; the builder ran no red-before. Request: the builder attaches the red-before line of test_refs row `cites L-7` / `print('L-7KQZ')` on base bd4c2ae. Trace expectation: base `re.findall(r"L-\d+")` turns `L-7KQZ` into `L-7`, `cites L-7` resolves, exit 0 against expected 1 -> red (assertion, not import).
4. NOT BLOCKING. Commit 926b86c names "AR I3" (the draft's I3). It does not name frame AR-20 (the diff adds an allow row) or AR-9 (new refusal texts `malformed id <tok>`, `card line names <id>: malformed id`). Fix: name both in the merge commit.
5. NOT BLOCKING. forge/tests/test_carry.py:97: the spec row "a tagged L home resolves" became `where="L-1KQZ"` -> "cannot resolve". It still kills the reverting mutant: base message is "card L-1KQZ gone or twice" (carry.py where_findings, card_once branch). Membership of a tagged id is guarded by test_refs (listed L-7KQZ green through list_ids). Fix: the report names the row under `tests not written` (or as replaced).
6. Against the spec (failure_class spec; not the builder's): (a) the N2 edge "reviews/t-9158 1" in the refs-scanned tree is wrong: scan globs reach no reviews/ file (spot-check 1), so the second allow row would be a row on an unscanned file. (b) The adversarial input "a tag then -2" has no expected output for refs. The builder kept today's token end: `L-7KQZ-2` is skipped, as `L-7-2` always was. That errs green, but the scanned tree holds 1 such token (forge/worklist.yaml `L-102-r`; control `L-<n>` 686). words.py:47 CITE_RE (`\b` end) reads `W-401KQZ-2` as a cite of W-401KQZ, so the two readers disagree on the token end. (c) `malformed id <tok>` is the spec's verbatim text; it names neither the expected form nor a door (AR-9). Siblings `cannot resolve <id>: not in the list` lack one too. Proposed node (owner: the Lead opens it): one token end for id-like tokens across refs and words, and a door on the malformed/cannot-resolve texts.

## Seam and class notes

- Owns respected: all 9 files are N2 owns; test_hooks gains only `test_pre_push_measure_tagged`; serve.py only the two fullmatches (N1's answer_question untouched); refs.json one row added at the head of `allow`, nothing reordered. LF kept (CR count 0 base and head in the 6 code files).
- pre-push (mechanism path, mechanisms.json row forge/hooks/git/pre-push "measure clearance"): one line. Every input still refuses; only the message moves. `W-401KQZ`: malformed -> "cannot resolve ... words.py not built (B3)", the spec's fix. A zero-led `W-0`/`W-012`: "cannot resolve" -> "malformed" (W from `[1-9]`, as the spec says). The live `measure_cleared` is an owner-word line and returns at the line above, so live pushes are unchanged. journal.py is already imported on every push by `HIO.is_main_checkout`, so no new dependency class. A crash refuses via guard. Row cost "326 nonblank lines" unchanged.
- Analog outside N2 owns (N1 zone): the id-like token shape now has two homes, refs.py:32 (`[0-9][A-Za-z0-9]*(?![\w-])`) and words.py:47 (`[1-9][A-Za-z0-9]*\b`); convergence would be one token builder beside `journal.id_form`. Named for the Lead; not this node's fix.
- `re.fullmatch(journal.id_form(p), x)` repeats at 6 sites across the diff. N1's convention; journal has no is-id helper to reuse.

## Spot-checks

1. Builder's claim "refs.json scans forge/specs/*.md, not reviews/": `ratchets.files_of(root, ["forge/specs/*.md"])` -> 90 files, 0 under reviews/; positive control `forge/specs/**/*.md` -> 513, 313 under reviews/. refs `matching` uses this reader (glob.glob, `*` stops at `/`). The t-9158 token `L-74b` would be red malformed if scanned; refs check is green without a row: consistent. Verified.
2. `worklist.py ids` format: one id per line (`L-1`, `L-2`, ...), 158 lines, 0 fail `id_form("L")`.
3. Lead witness reproduced (DoD below): 301 passed, 40 passed, refs green, exit 0.
4. Kill trace on base code (no mutation run). test_refs: 7 of the 10 new rows red on base: plain twin (findall), L-7KQ, L-7kqz, L-07KQZ, and the 3 card-line rows (base `both` cannot take `L-7KQZ`, so the line reads as no card line); the L-7KQZ green and L-7KQZ-2 green rows pass on base, and the URL/PL-12 row guards the new URL exemption. test_carry: `owner W-401KQZ` red on base ("is in no form"); `L-1KQZ` red on base (other message). test_hooks: `W-401KQZ` red on base ("malformed"). test_serve: positive half red on base; negative half: finding 1(b).

## Trail

- Read: draft sections header, 1 and N1/N2/N4/N5 cards; `git diff bd4c2ae...926b86c` (9 files); refs.py glob_match, matching, check, judged_reds, main; ratchets.py files_of, judge_list header; carry.py where_findings, card_once, DECIDER use; serve.py snapshot, change; pre-push measure_refusal, owner_word; _io.py tool_module, guard; journal.py id_form, idnum, next_id; frame spec section 1 AR list; mechanisms.json pre-push row; remote.json measure_cleared.
- DoD in the worktree, `FORGE_SESSION=critic-t-9742`, `-p no:cacheprovider`:
  - `python -B -m pytest forge/tests/test_refs.py forge/tests/test_carry.py forge/tests/test_serve.py -q -p no:cacheprovider` -> `301 passed in 3.49s`
  - `python -B -m pytest forge/tests/test_hooks.py -q -k pre_push -p no:cacheprovider` -> `40 passed, 289 deselected in 7.20s`
  - `python -B forge/tools/refs.py check` -> `refs: green`, exit 0
- A `python3 -c` import (no -B) of mine left forge/tools/__pycache__ (ignored, created 16:55:56) in the worktree; removed it; `git status --porcelain --ignored` then empty.
