# Review of stage_cost.py on the new transcript_calls form (L-641HJZ)

Critic t-11034WZE, 25.12.2026. Reviewed: de6623cb on `w/t-11033WZE`, base c41f6a99.

**Verdict: fit_with_fixes.** failure_class: capability. Blocking: 0. All five changes are in and no world gave a wrong price. Two fixes before merge: one traceback, and missing test rows.

## Prices (by hand before the code was read)

Sonnet 5.5, USD per million: in 2, out 10, cache read 0.10, 5-minute write 2.50, 1-hour write 4.

| row | by hand | script |
|---|---|---|
| sources | 0.27002 + 0.03600 = 0.30602 | 0.306020 |
| report | 0.20000 | 0.200000 |
| the leading agent | 0.13200 | 0.132000 |
| total | 0.63802 | 0.638020 |

"Old" below is 1dec9a08, the old script with the old arm.py. U = `unmeasured:`, exit 0.

| world | old | new |
|---|---|---|
| hand fixture, with and without `run.json` | hand table | same text |
| helper naming no brief | own row 0.200000, total 0.838020, lower-bound line | same text |
| torn transcript line | hand table, no warning | U `agent-a.jsonl:4: unreadable line` |
| one id in two transcripts of a stage, smaller copy last | sources **0.256030** | 0.306020 |
| the same, larger copy last | 0.316020 | 0.316020 |
| the same, counts cross | 0.316010 | U `counts of one message cross` |
| one id in two stages | U `the rows sum to` | same reason |
| output count absent / null | U | U `...lacks a token count` / `damaged usage`, file and line named |
| raw U+2028 in a transcript | sources **0.036000** | hand table |
| raw U+2028 in `stages.jsonl` | U, no `kind` | hand table |
| `usage_line.py` absent or with a syntax error | not read | U `cannot load forge/hooks/usage_line.py` |

Same text in old and new: torn `stages.jsonl`, a harmless kind, a stage with no start row, two briefs, no rate, `<synthetic>`, a helper with no calls, a helper sharing the leader's id, a brief named in a tool result.

## Findings

1. **`stage_cost.py:161`: a damaged `measure/rates.yaml` ends in a traceback when there is no `run.json`.** Fix before merge, not blocking. The old script did the same, but the diff edits this very `except`, and it is the same class as change 1.
   - Measured: exit 1, `ratchets.Refuse: ...rates.yaml:1: not a rate row`. With `run.json` the same file gives U, because `split` catches it.
   - Exact text: `except (Unmeasured, arm.Unreadable, arm.Refuse, price.ratchets.Refuse) as exc:`. Tried on a copy: U, exit 0.
2. **Four of the new behaviours have no test.** Fix before merge, not blocking. With any one of them taken out on a copy, the committed file still gives 14 passed: `keep_call` back to `.update`, no `arm.Refuse`, `splitlines()` in `user_text`, `splitlines()` in `request_rows`. All are named edges, and a temporary probe does not guard them. Exact changes to `test_thin_pass.py`:
   - `brief` and the `stages.jsonl` line of `run_dir`: add `ensure_ascii=False` to `json.dumps`.
   - `SUBAGENTS["a"]`: the brief text ends `1-sources.md\u2028now`. First row of `test_split`: `row("critic_note", 62, text="a\u2028b")`.
   - `HAND["b"]`: append `line("w1", 10, 1, 200000, 0, 50000)`, an earlier copy of w1; the hand table stays.
   - `test_unmeasured`, new row: `(None, lambda s: dict(s, c=[s["a"][0], line("m1", 900, 1)]), {"money": {"price": 0.01181}, "start": "2026-12-25T00:00:00Z"}, "counts of one message cross")`.
   - New test `test_reader_refused`: `monkeypatch.setattr(arm, "by_path", refuse)`, where `refuse(rel)` raises `arm.Refuse("cannot load %s" % rel)`; `main` returns 0 and prints `unmeasured: cannot load forge/hooks/usage_line.py`.

   Tried: each removal then turns at least one row red.
3. **`stage_cost.py:88`: the crossing reason names no file or stage**, unlike every other reason. Fix before merge, not blocking: `raise Unmeasured("%s: %s" % (owner, why))`. The new row's text then becomes `"sources: counts of one message cross"`. With this and finding 2 on a copy: 16 passed.

## The five changes

1. `calls_of`, the `transcripts` line inside `try`, `arm.Refuse` caught: fit_with_fixes -- done as listed; finding 1 is its sibling.
2. `arm.keep_call` per call: fit_with_fixes -- larger copy stands, crossing is U; finding 3.
3. `arm.counts_of`: fit -- the hand table holds, and a missing count stops in arm.py.
4. `split("\n")` in both readers: fit -- both U+2028 worlds give the hand table.
5. Test fixture and `damaged usage`: fit -- the type and four fields are there. The row's `None` count is damaged; an absent one says `lacks a token count`.

**Logic beyond the five changes: none.** Only docstrings, one comment and the torn-line row.

## Verdict lines

- Decisions row 18: fit -- the row and the lower-bound line print as before.
- Tests: fit_with_fixes -- finding 2. Red before: new file on the base script, 8 failed, 6 passed, by ValueError in the run, none at import. The old file there: 7 failed, 6 passed, as the builder says. No row to cut.
- DUPLICATION AND CONSISTENCY: fit -- the second usage mapping is gone. The short sum loop still mirrors `session_money`, which gives only the whole.
- CODE QUALITY: fit -- no long function, nesting within 3, no CRLF.
- One road / factory node: n/a -- nothing under `factory/`.
- otherwise / VARIETY: fit_with_fixes -- finding 1; every other unknown ends as a reason with exit 0.
- Architecture: fit -- AR-27 (an unknown never passes) is served; the commit message does not name it.
- Ratchets: not measured -- no CI run was looked up.
- class completeness: walked line cut, encoding, repeats in and across stages, count form, reader file, rates and arms files.

## Seam

An empty or renamed `usage_line.py` still ends in an AttributeError here, because this branch lacks d530f0ac (`w/t-11025WZE`). With that commit's arm.py and fix 1 on a copy, all four such forms give U, and all my worlds print the same text. Merge d530f0ac before landing.

## Trail

- Read: the header, the three reviews, decisions row 18, the diff, both files, arm.py's readers, `usage_line.py`.
- DoD, in the worktree: `14 passed in 0.35s`; `git status --porcelain` empty.
- probe: none -- the runner refuses this target (`outcome: invalid`, one try). In its place, scripted variants in a scratch clone (`var.py`), unchanged control 14 passed. Ignoring the `why` in `calls_of` turned 2 committed rows red.
- Not seen: the builder's `similar:` and `friction:` lines.
- Scripts `w.py`, `var.py`: `/tmp/claude-0/s/707928842598/scratchpad/t-critic-adapt-1`.
