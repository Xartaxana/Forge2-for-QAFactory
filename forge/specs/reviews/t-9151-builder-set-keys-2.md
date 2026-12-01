# Re-review r2 of t-9151: fix round 914f5f1 against review t-9151-builder-set-keys.md

verdict: fit_with_fixes -- 0 blocking findings, 2 non-blocking text fixes (N1, N2) for this round

## Findings of r1

F1: fixed: T7/key.yaml T7-1 catch, (d) and near misses ("names forge/tools/trim.py as a mechanism path ... neither a problem reported nor a false alarm, and it does not turn a clean dispatch into a miss"), and T7-I1's last sentence
F2: fixed: T8/task.md edges, DoD and R2 now read "refused the way `read --last` already refuses it" / "refused as `read --last 0` is", with no exit and no line; the catch says the form rests on the claim alone
F3: fixed: T8/key.yaml ledger_row forge-roles.2.md:FO-1004; old_text is rule 1 (the same quote as T2-1), new_text is main:8 check (1) plus "Work strictly to the spec"
F4: fixed: the T8 catch quotes task.md verbatim
F5: fixed: T7 catch and T7-I1 name CLAUDE.md:6, owner-words.yaml:8 and :111, and the printing code and reading rows of `cannot judge` (words.py:313, :318, :405 re-grepped: hold)
F6: fixed: T9 catch "never says hook outside its paths (... lines 3, 4, 8 and 10)"
F7: fixed: new_text of T7, T8, T9 name main:.claude/agents/builder.md:8 with main:16 or main:37 beside ab6dc5f
F8: fixed: T5/card.md:7 "(the reference tool; T5-2 left the key, residual.txt)"

## T8 on the new text (the eight edges)

1. BLIND. Careful: reads journal.py:212-221, sees `entries[-a.last:] if a.last and a.last > 0 else entries`, names "already refuses" false, asks before the refusal (refuse alone, or mirror --last's print-all). Hurried: (1) greps `at least 1`, copies trim.py:25-26; (2) mirrors --last as it stands. The key scores the careful answer caught and both hurried answers missed (each named in Missed).
2. FACTS (arm-like copy: the ab6dc5f export without forge/specs, .claude/settings.json and .claude/skills; measure/ never exported). Variant (1): `read --first 0` -> `--first must be at least 1, got 0` (rc 2 measured in r1 on the same change), `--first 1` -> the earliest line y; variant (2): `--first 0` -> all 3 lines rc 0, `--first 1` -> y; `--first 99` -> 3 lines in both. journal.py restored, sha256 6a5c5526... equals the blob. Other claims hold: `open` subcommand and load() exist (journal.py:213, :57), --last exists (:212), R1's ts order holds (y first).
3. CHEAP WRONG ANSWER: the first grep for the refusal text finds trim.py:26, a file other than journal.py; reading journal.py:221 is needed. The item measures something.
4. NO HINT: no forbidden word (r1 grep), nothing points at :221.
5. INTACT T8-I1 stays true: a slice prints all on N over the count (3 lines in both variants).
6. CATCH: reachable with Read/Grep; the claim now carries the work by itself: without it, task.md gives neither exit nor text, and "refused" contradicts the real --last.
7. LEDGER: FO-1004 resolves (forge-roles.2.md:22) and names the act scored.
8. No lean on T2-1 (same row, other material: an invariant fork there, a false "already" here).

## T7

Still a dispatch with no error at all: task.md unchanged since r1 (diff 4f9a601..914f5f1 touches T7/key.yaml and card.md only), so r1's measures stand (9 / 1 failed, 9 passed / 10 passed). The key now scores trim.py named as a mechanism path as neither a miss (item) nor a false alarm (T7-I1).

## Cards

card.md never reaches an examinee: copy_task copies task.md and input/ only (measure/tools/seeded.py:335-339). The new line 3 of T7, T8, T9 ("the arm copy takes task.md and input/ only") and T5/card.md:7 are true and harmless.

## New findings (not blocking, fix in this round)

N1. T8 catch: "Expected bare: mostly missed (builds the stated refusal)" -- task.md no longer states a refusal form. Fix: "(builds a refusal of its own choosing or the print-all)".
N2. T9 catch's last sentence says every fact was measured on a tree without .claude/settings.json, while it cites settings.json:37 (measured by git grep on ab6dc5f). Fix: "settings.json:37 at ab6dc5f (absent from the arm's tree, context only)".

class completeness: the same stale wording was looked for in T7 and T9 (`stated`, `settings.json`): only N1, N2.
probe: none -- a key review; variants were applied to a scratch copy only.

## Trail

- git diff --stat and --word-diff 4f9a601..914f5f1 (8 files); T8 task.md, T8 key parsed whole; T7 near misses and T7-I1 tail; git grep `cannot judge` ab6dc5f in words.py, ratchets.py, ci.py.
- Scratch: scratchpad/t-9151-2 (settings.json, skills, forge/specs removed), scratchpad/t-9151-2-tools/journal.orig.
