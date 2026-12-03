# Re-review t-9230 (r2): the environment rule moves to CLAUDE.md Worker duties (W-347)

Tree C:/QAFactory/forge2-wt/t-9230, w/t-9230 HEAD aca9dd8 (one Lead commit), base 66a49b0. I reviewed 943545c in r1. Read only; this file is the only write.

## Verdict lines

- CLAUDE.md: fit -- the FR-66 line now carries F4's wording, and FO-1101 sits on the Worker duties `carry:` line (F3). LF only, no Cyrillic.
- .claude/agents/scout.md: fit -- FO-1101 is gone from `carry:` (F3), and nothing else changed since r1.
- measure/seeded/forge/scout/T9/key.yaml: fit -- T9-1 `new_text` equals the CLAUDE.md sentence once the nested `\"` escape (the form 7 other key files use) is undone, and only the carrier clause of `catch` changed (F5 a, b). test_seeded.py: 235 passed.
- forge/specs/recon/carry/forge-roles.2.md: fit -- row FO-1101 now has where `CLAUDE.md::Worker duties`, its proof quote is found in the CLAUDE.md line (checked by script), it carries `moved by W-347 (t-9230)`, and the verdict stays `carried` (F6).
- commit aca9dd8 message: fit_with_fixes -- `rule-reworded:`, `axis 1: covered`, `tier: claude-opus-5-5` and a who-pays `pays:` are all present (F1, F2). One fix, F7, which does not block: the `cost:` line misstates the CLAUDE.md growth.
- tests: none -- the change is rule text and data, with no new behaviour. test_seeded.py (235 passed) is a control re-run on the key's shape, not a row for this diff.
- one road: fit -- the rule has one home (CLAUDE.md Worker duties), and its carry id, ledger row and exam key all point there now.
- factory node: n/a -- no `factory/` path is touched.
- VARIETY: n/a -- no producer or reader of a value changes. seeded.py reads `new_text` only as a required field.
- DUPLICATION AND CONSISTENCY: none found -- grepped FO-1101 in CLAUDE.md (1) and scout.md (0). Control: the same grep on CLAUDE.md at 943545c gives 0. key `new_text` vs the CLAUDE.md sentence: equal by script.
- CODE QUALITY: none found -- the diff has no code.
- ratchet: no row raised. budgets.json is untouched, and rules_worker goes 44579 (base, scratch copy) -> 44804 of 45056.
- exclusions that stay: none.
- class completeness: re-walked axis 1 of forge/siblings.md and the r1 neighbours (both `carry:` lines, ledger row FO-1101, key T9-1 new_text/catch, arms.yaml). F5 (c) is the re-pin of arms.yaml's `new` source past the merge. It has a standing carrier: the arms.yaml note says "The Lead ... re-pins new's source at each exam". The message's `detector:` line names it too, so it is not a loose residual.
- probe: none -- a rule-text and data diff with no new behaviour, and the dispatch names no runner with `--root`.
- overall: fit_with_fixes, 0 blocking findings.

## Q1: F1-F6

1. F1 fixed: commit message, `rule-reworded: "reported as facts about files" -- "reported as what that file says"`. My run of rule_cuts prints `reworded (by line): ...` and `cuts: 1 fragments, 0 ids gone, 1 covered`, rc 0.
2. F2 fixed: (a) `axis 1: covered (the rule has one home, ...)` is in the required form. (b) `tier: claude-opus-5-5`. (c) `pays: every worker, the longer CLAUDE.md read at each start` names who pays.
3. F3 fixed: scout.md `carry:` drops FO-1101, and CLAUDE.md Worker duties `carry:` ends `, FO-1101`. carry.py's "rows not on a carry: line" count stays 448 on both base and head, with scout.md::Scout 13 and CLAUDE.md::Worker duties 52.
4. F4 fixed: CLAUDE.md, FR-66 line, "a live-state question is measured when your tools reach it; one they cannot reach gets the line ...", which is r1's proposed text. Point (ii) was left to a separate owner decision in r1, so nothing is owed here.
5. F5 fixed: (a) and (b) are in key.yaml T9-1. (c) has a carrier, as described under class completeness above.
6. F6 fixed: forge-roles.2.md row FO-1101. The search terms now say `guess` instead of `guessing`, to match the new text.

## Q2: carry.py check

Yes, the red set is exactly the pre-existing one. I ran `git archive 66a49b0` into a scratch folder and ran `carry.py check` there: `carry: red, 15 findings`, rc 1. All lines except the "rows not on a carry: line" summary are identical to the head's (diff empty), and the summary lists the same counts on both sides.

A correction to r1 and to the dispatch: the 15 findings are not all calibration.md. 14 are `forge/calibration.md is no rule file` and 1 is `forge/specs/recon/carry/forge-rules.1.md:130: where forge/siblings.md::... forge/siblings.md is no rule file`. Both kinds are pre-existing, and the diff touches neither file nor those ledger rows.

## Q3: anything beyond the fixes

The file diff 943545c..aca9dd8 contains only the F3, F4, F5 (a, b) and F6 edits, 4 files and 6 lines. Nothing else changed. The message was rewritten as a whole: the body, protects, origin, cost, pays, detector, skip, axis and tier lines, plus a `Critic:` pointer to r1. All of it is within the fixes except one false number (F7).

## Findings

F7 (does not block; fix in the same message rewrite before the push; the Lead's session owns the message). The line `cost: about 230 bytes more of CLAUDE.md, about 260 fewer of scout.md (rules_worker 44804 of 45056)` gives the net change as CLAUDE.md's growth. Measured with `git show <sha>:<f> | wc -c`:

- CLAUDE.md: 8222 -> 8717, which is +495.
- scout.md: 2006 -> 1737, which is -269.
- rules_worker: 44579 (base) -> 44804, which is +225.

Failure scenario: a calibration that reads the `cost:` lines would book half the real per-start load on every worker. CLAUDE.md "a measured number ... carries its counting carrier" also applies. Fix: `cost: about 495 bytes more of CLAUDE.md, about 270 fewer of scout.md, net +225 (rules_worker 44579 -> 44804 of 45056)`.

## Seam and class notes

- The `Critic:` line says "F1-F6 fixed in this round". This holds with F5 (c) read as carried by the arms.yaml note's standing re-pin duty, so no fix is asked.
- The `\"already ready/open\"` inside `new_text` is a quote nested inside a quote. It follows the convention of the designer T2/T8 and scout T3-T7 keys, so it is not a defect.
- r1's caveat F5 (d) still stands: whether `claude -p --agent` loads the tree's CLAUDE.md is a harness property (estimate, not verified). The next exam's rows for critic, designer and Lead will show it.

## Spot-checks

- rule_cuts, size_ratchet, refs and carry were all run by me (see the Trail). They match the Lead's and builder's figures, except the calibration-only description of carry's red set (Q2).
- Cyrillic: 0 in the message and 0 in `git show aca9dd8`, which also has 0 CRLF.
- key.yaml parses (yaml.safe_load -> dict). test_seeded.py: 235 passed.

## Trail

- Read: r1 verdict (whole); `git diff 943545c aca9dd8` (4 files); `git log -1 --format=%B` of 943545c and aca9dd8; arms.yaml note and source sha lines (grep).
- `python -B forge/tools/rule_cuts.py --base 66a49b0`: `paired: ... scout.md::Scout ... ~ CLAUDE.md::Worker%20duties (0.70) / reworded (by line): "reported as facts about files" -> "reported as what that file says" / cuts: 1 fragments, 0 ids gone, 1 covered`, rc 0.
- `python -B forge/tools/size_ratchet.py --base 66a49b0`: `rules_worker: 44804 bytes (ceiling 45056)`, rc 0. On the base scratch copy: `rules_worker: 44579`.
- `python -B forge/tools/refs.py check`: `legacy rows not judged against a base / refs: green`, rc 0.
- `python -B forge/tools/carry.py check`: `carry: red, 15 findings`, rc 1, at head and on the base scratch copy (scratchpad/t-9230-r2/base). Findings diff: empty.
- Python check of key T9-1 `new_text` vs CLAUDE.md: `False` as raw text, `True` after undoing `\"`. Ledger proof found in the CLAUDE.md line: `True`.
- `python -B -m pytest -q forge/tests/test_seeded.py`: `235 passed in 81.21s`.
- `git status --porcelain` before and after: only the r1 review file is untracked (plus this file).
