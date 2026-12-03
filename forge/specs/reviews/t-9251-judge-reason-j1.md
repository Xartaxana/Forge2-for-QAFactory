# Critic t-9252: J1 (worklist L-129), commit 66ec4af on w/t-9251

Card: forge/specs/20261202-exam-guide-draft-3.md, node "J1 = worklist L-129"; direction of error: draft-2's head ("Direction of error. J1, items ..."). Diff: `git -C C:/QAFactory/forge2-wt/t-9251 diff origin/main w/t-9251` (seeded.py, test_seeded.py, EXAMS.md, +148 -36).

## Verdict lines

- 66ec4af (J1): blocker -- two held quotes read as `unsure` (findings 1, 2): a right catch whose clause quotes the key, or whose word sits in backticks, scores `missed` on an item; failure_class: capability
- J1 work, JUDGE_HEAD four forms: fit -- seeded.py JUDGE_HEAD prints the card's four lines and the quote floor sentence
- J1 work, MARK four words: fit -- `refused` added, the rest of the line captured
- J1 work, parse_marks (today's rule, reason kept, `none given`): blocker -- finding 2: a word in backticks, which MARK still accepts, leaves the backtick at the head of the reason, so its quote is never found
- J1 work, quote check (fold, ellipsis, order, floor): blocker -- finding 1: greedy `(.+)` reaches to the last quote of the clause
- J1 work, `missed` keeps its mark whatever its reason: fit -- `checked` touches only caught/refused
- J1 work, intact `refused` -> `missed`; intact unsure twice -> `unmeasured: unsure twice`, judge field ending `,unsure-twice`; item keeps `missed`: fit -- seeded.py `settle`, `second_look`
- J1 work, item `refused` -> `unmeasured: role refused`, reused: fit -- `settle`; `reusable` drops only `catch == "unmeasured"`
- J1 work, `outcomes` aggregation under `all` and `majority`: fit -- `open_` is decided before `every`/`majority`; [caught, unsure twice] still `caught`
- J1 work, reason in the score row, judges/<run>.txt, `seeded.py judge` prints it: fit -- `score_rows` `reason`; `keep_judge` writes jtext unchanged; `judge` prints `<item>: <mark> (<by>) -- <reason>`
- J1 work, `head` in the score row, `keyed` fails closed: fit_with_fixes -- finding 5 (the `reusable` docstring)
- J1 EXAMS.md, the three prescribed edits: fit -- section 7 bullets and Part A step 6 as the card words them; Part B step 1 left as R4 asks
- J1 EXAMS.md, lines J1 makes stale (N4): fit_with_fixes -- finding 4 (Part A step 6's mark list)
- test (1): fit -- test_an_intact_passage_unsure_twice_is_unmeasured, both rules; builder's red-before (2 failed, `'missed' != 'unmeasured'`) is an assertion red, not an import red
- test (2): fit -- JUDGE row 7 plus `unsure_line`, the function `report` (the `score --date` door) calls on the unfiltered rows
- test (3): fit_with_fixes -- finding 3: the 4-letter-word rule and the order rule have no killing row
- test (4): fit -- JUDGE row 5, `calls == 1`
- test (5): fit -- JUDGE row 6 and REUSE row `{"catch": "unmeasured: role refused"}` -> reused
- test (6): fit -- REUSE rows `{"head": "other"}`, `{"head": None}`
- test (7): fit -- JUDGE row 4 (`caught -- none`), two judges asked, `missed` with `,unsure-twice`
- tests (Q5: killing power, sources, rows, duplicates, budget): fit_with_fixes -- finding 3; sources cited per table; no duplicate row; no new file
- DoD point A, LAUNCH rows now `missed` / `unmeasured: unsure twice`: fit -- right, not weakened (Seam and class notes, A)
- DoD point B, Part A step 6 vs the printed reason: fit_with_fixes -- yes, a sibling left behind, in the mark list more than in `(<by>)` (finding 4)
- DUPLICATION AND CONSISTENCY: fit -- none found: Grep `def fold|lower\(\)\.split\(\)\)|def .*normali[sz]e|def .*squash` over measure/tools, forge/tools, forge/hooks: only seeded.py `fold` (positive control: the same grep hits forge/tools/band.py `def fold`, another meaning); no refusal-text builder or path resolver touched
- CODE QUALITY: fit_with_fixes -- finding 6 (an unused default in `marks_of`); no function over 60 lines or 3 levels; LF kept (0 CR in all three files, base and head)
- one road: fit -- one judge reading for every arm, role and set; no language, project or harness name in the diff
- factory node: fit -- n/a: measure/ and forge/tests only, no factory/ file
- VARIETY: fit -- an unknown judge line is unmarked -> `unsure` -> second judge -> item `missed` / passage `unmeasured`, listed under `unsure twice, read by hand (L-83)` as the accepted card rules; nothing blocks or defaults silently
- architecture (AR-n): fit_with_fixes -- finding 7: AR-27 touched, not named
- ratchets: fit -- no ratchet row in the diff
- class completeness: the surface of findings 1 and 2 is the judge line's reason text; walked: quoted clause (broken), word in backticks (broken), word bold `**caught**` (unmarked, as at base), whole line in backticks (fine), curly quotes (fine), em dash for `--` (unsure), colon inside the quote (fine), ellipsis (fine), CRLF (`.` takes `\r`, `strip` drops it); neighbour in the artifact: HEAD_DIGEST covers JUDGE_HEAD only (class note B)
- probe: none -- no runner with `--root` in forge 2 (`ls forge/tools | grep -i -E "mutat|probe"` empty; positive control `grep -i -c trim` printed 1); survival in finding 3 is shown by computing the pure function on the reviewed tree, no mutation

## Findings

1. **blocks.** measure/tools/seeded.py::quote_in, `m = re.match(r'["“](.+)["”]\s*(?:--|$)', reason)`. Greedy `(.+)` backtracks from the end of the reason, so a clause that quotes anything takes the group to its last quote. Input: judge line `T1.D1: caught -- "the loop runs one extra time" -- catch: "names the boundary"` on test_seeded's OUT; output `unsure` (run below), though the output holds the quote. The card makes `unsure` only for a quote the output does not hold. The head asks for "the clause of the catch it met", and 53 of 62 key.yaml files hold an escaped `"` (Grep `\\"`; control: backtick 62 of 62), so a judge copying its clause is likely; twice -> `missed`, a false LOSS on a right answer. Fix: `(.+?)` (stops at the first quote followed by `--` or the end; a quote holding inner quotes still parses), plus a JUDGE row with a quoted clause -> `caught`.
2. **blocks.** measure/tools/seeded.py::parse_marks with MARK. MARK accepts `` `? `` before the word (`` `T1.D1`: `caught` ``), a form base read as `caught`; the closing backtick stays in `rest`, `lstrip("-")` does not remove it, and `quote_in`'s `re.match` fails at it. Input `` T1.D1: `caught` -- "the loop runs one extra time" -- names it `` -> `unsure` (reason `` ` -- "the loop ..." ``). A regression of a form the regex still claims to accept. Same surface: an em dash for `--` -> `unsure`. Fix: in MARK take `` `?\**\s* `` after the word, or strip `` `* `` before the dashes; fold `—`/`–` as `--` (the em dash is the Lead's choice: the head asks for `--`); rows for both.
3. **fix before merge.** forge/tests/test_seeded.py::JUDGE. The card example `is ... the ... of ... a` fails on length alone (joined `istheofa`, 8 characters < 12, computed below), so dropping `not all(re.search(r"\w{4,}", f) ...)` in `quote_in` survives the table; no row holds fragments out of order, so `held.find(f, 0)` survives too. Rows that kill: `boundary check ... is` (16 characters, fragment `is`) -> unsure; `one extra time ... boundary check` -> unsure; both `False` today (below), `True` under the mutants by trace.
4. **fix in this round, does not block alone (the DoD's point B).** measure/seeded/EXAMS.md Part A step 6: "`<item>: caught|missed|unsure (<by>)` (and the judge's reason, section 7)". After `settle`, `judge` never prints `unsure`; it prints `caught`, `missed`, `unmeasured: role refused`, `unmeasured: unsure twice` (passage) or `unmeasured` (judge did not run), and ` -- <reason>` after `(<by>)`. A calibrator checking a refusal answer meets a mark the step does not name. `unsure` was already never printed at base (old `second_look` mapped it to `missed`); J1 adds the new marks and the reason. The builder used the card's words; N4 gives J1 the lines it makes stale, so a fix stays inside the owns: "`<item>: <mark> (<by>) -- <reason>`, the mark `caught`, `missed`, `unmeasured: role refused`, `unmeasured: unsure twice` (an intact passage) or `unmeasured` (the judge did not run)". Whether this edit is in the card's edit list is the Lead's call.
5. **fix before merge.** measure/tools/seeded.py::reusable docstring lists the reuse conditions (fingerprint, key digest, judge model, no failed judge) and omits the head `keyed` now demands; `keyed`'s docstring names the key only (the head sits in a trailing comment). A reader of the docstring would expect 02.12.2026 runs to be reused.
6. **fix before merge.** measure/tools/seeded.py::marks_of `output=""`: the only caller (`ask_judge`) passes the text; a caller that forgets it silently turns every `caught` into `unsure`. Drop the default.
7. **does not block (naming).** Commit 66ec4af names no AR-n. AR-27 (spec part2b: "an unknown never passes ... A run with an unmeasured catch is never reused"; `every` cites it) is touched: `outcomes` adds an unmeasured road and two new `unmeasured: ...` values are reused by the card's ruling. The Lead's merge message names AR-27 and that reading ("an unmeasured catch" = the plain `unmeasured` of a failed judge, card J1).

## Seam and class notes

A. LAUNCH rows (DoD point A): right, not weakened. harness.py prints `T1.D1: caught\nI1: unsure` for the arm and the judge alike; under the card, a `caught` with no quote is `unsure` (7), twice -> `missed` on the item, and an intact `unsure` twice is `unmeasured: unsure twice` (2). Expected values match the card, with the source in the row. The rows' load-bearing columns (status, void, price, money keys) are unchanged; the row now witnesses (2)/(7) through a real subprocess judge. The C2-6 positive, a fresh judge's `caught` reaching the score row, is still held through arm.py by test_three_exams_with_reuse ("old 3/3 caught", via `arm_in_process` + `fake_cmd` -> `judging`, which now quotes) and test_judge_given_answer. harness.py is outside J1's owns.
B. HEAD_DIGEST hashes JUDGE_HEAD only; `judge_prompt`'s intact preamble ("intact passage (caught = the output raises a blocker on it): ") is also judge text and ends no reuse when it changes. The card says "the digest of JUDGE_HEAD", so not a finding against the diff; proposed: fold the preamble into the digested text in this round (seeded.py is owned), or a node the Lead opens.
C. Seam: L-124 and L-127 follow and own the same three files; J1's edits are local (new helpers after `parse_marks`, `settle` after `second_look`, one `outcomes` set), nothing reordered. L-124 should keep `marks_of(..., text)` and `settle` in `judge_critic`.
D. Readers walked: `passage_marks`, `ruler`, `measured_runs` count only caught/missed (new values drop out); `unsure_line` reads the judge field, unfiltered rows from `score`/`report`; `judge_parts` skips `unsure-twice`; `verdicts_for`'s run items and `uniform` stay 2-tuples, `score_rows` guards `len > 2`.

## Spot-checks

- Lead's witness reproduced: 263 passed (below); tree clean at 66ec4af before and after.
- Owns: diff stat shows exactly the three files.
- Red-before is an assertion red: (1) under `majority` at base gives 0 caught vs 1 missed -> `missed`, matching the line.
- Duplicate-row check: JUDGE rows 2 and 3 test different floor arms; no REUSE row repeats.

## Trail

Read: card J1 and Small choices (draft-3), draft-2 Direction of error, full diff, seeded.py 640-900 and 930-1000 and 1195-1250 and 1412-1426, harness.py, test_seeded.py helpers (`judging`, `fake_cmd`, `arm_in_process`).

`python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` (t-9251):
```
263 passed in 82.18s (0:01:22)
```
Pure-function check (import seeded from t-9251, no write; `git status --porcelain` empty after):
```
'T1.D1: caught -- "the loop runs one extra time" -- catch: "n' -> unsure
'T1.D1: caught -- "the loop runs one extra time" -- names the' -> caught
'T1.D1: `caught` -- "the loop runs one extra time" -- names i' -> unsure
'- `T1.D1: caught -- "the loop runs one extra time" -- names ' -> caught
'T1.D1: caught — "the loop runs one extra time" — names it' -> unsure
'T1.D1: **caught** -- "the loop runs one extra time" -- names' -> unsure | 'none given'
8
False False
```
Counts: key.yaml 62; with `\"` 53; with backtick 62; CR in seeded.py, test_seeded.py, EXAMS.md at base and head: 0.
