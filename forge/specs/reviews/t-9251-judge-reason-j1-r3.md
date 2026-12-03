# Critic t-9255: J1 fix round 3, `git -C C:/QAFactory/forge2-wt/t-9251 diff e174c35 98ca24e` (reviewed commit 98ca24e)

Given: verdict t-9254 (forge/specs/reviews/t-9251-judge-reason-j1-r2.md: N1 blocks, N2-N4); Lead rulings under W-355: one DASH pattern for quote and output; a REUSE row for a head of JUDGE_HEAD alone; `keyed` names the head; the whole static judge_prompt frame in HEAD_DIGEST.

Empirics first (t-9251 at 98ca24e, `git status --porcelain` empty before and after): `python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "judge_reason or reuse"` -> pytest's summary line `33 passed, 238 deselected in 16.30s`.

## Verdict lines

- 98ca24e (J1 r3): fit_with_fixes -- t-9254 N1-N4 closed; no blocking finding; one new non-blocking finding N5 (fix in this round or the Lead's ruling)
- t-9254 N1 (dash fold on the quote only): fit -- one module `DASH = re.compile(r"\s[—–]\s")` read by `parse_marks` (reason) and by `fold` (each quote fragment and the output); the t-9254 input `caught -- "check — the loop runs one extra time" -- ...` against an output with ` — ` now reads `caught` (computed below); the judge's `--` against an output ` — ` also meets; JUDGE rows `OUT_DASH` x2
- t-9254 N2 (preamble test a pin on source): fit -- `test_the_intact_preamble_is_in_the_head_digest` deleted; its behaviour is now checked at test_seeded.py::test_reuse_by_data, REUSE last row `{"head": sha256(JUDGE_HEAD)}` -> `[]`, source cited W-355 (2), as the ruling asks
- t-9254 N3 (`keyed` docstring): fit -- names "today's judge head (HEAD_DIGEST)" and that a row before `head` fails closed
- t-9254 N4 (judge_prompt frame outside the digest): fit -- `CATCH_PREFIX`, `ITEM_LINE`, `OUTPUT_FRAME` are one constant each, read by `judge_prompt` and joined into HEAD_DIGEST with JUDGE_HEAD and INTACT_PREAMBLE; the prompt bytes are unchanged (computed below), so only the digest moves
- earlier rounds (t-9252 1-7, t-9254 rows on blockers 1-2, findings 3-7): fit -- not broken by 98ca24e: the AR-1, AR-2, em dash, 4-letter, order and refused rows all pass in the run above
- tests (Q5): fit -- two JUDGE rows, one REUSE row, one test removed; no new file, no second world; each new row holds a behaviour no other row holds (row `— "… — …" —`: verbatim quote of a dashed output; row `-- "… -- …" --`: the judge's own `--` against ` — `; REUSE: digest of JUDGE_HEAD alone); killing power by trace below; expected values from W-355 and the J1 card
- DUPLICATION AND CONSISTENCY: fit -- none found: Grep `[—–]` over measure/tools/seeded.py: the one DASH line (the two other hits are the `“`/`…` lines of `quote_in`, a byte-class artefact of grep; positive control `grep -c "“"` 1); Grep `fold(`, `HEAD_DIGEST`, `CATCH_PREFIX|ITEM_LINE|OUTPUT_FRAME` over measure, forge/tools, forge/tests: one writer each, readers `quote_in`, `score_rows`/`keyed`, `judge_prompt`; no tokenizer, refusal-text builder or path resolver touched
- CODE QUALITY: fit -- no function over 60 lines or 3 levels; the `parse_marks` comment now matches the body (the t-9254 "between parts" note); `fold` on an already folded reason is idempotent (computed); committed blobs LF (0 CR in both files at e174c35 and 98ca24e)
- one road: fit -- one judge reading and one head for every arm and set; no language, project or harness name
- factory node: fit -- n/a: no factory/ file
- VARIETY: fit -- an unknown dash form (figure dash, minus, horizontal bar) is left as is on both sides, so a verbatim quote meets and a rewritten one goes `unsure` -> second judge; nothing blocks or defaults silently
- architecture (AR-n): fit -- AR-27 producer `score_rows` writes `head`, reader `keyed` compares it, both through HEAD_DIGEST; the commit message names N1-N4 but not AR-27 by key -- the first J1 commits name it and this commit only widens the same constant, so not a finding
- ratchets: fit -- no ratchet row in the diff (two files: seeded.py, test_seeded.py)
- hygiene: fit -- no Cyrillic in the diff or the commit message (python count over `[\u0400-\u04ff]` 0 and 0; control: owner-words.yaml > 0)
- class completeness: surface = the judge's quote against the output, and the text that decides a score row. Walked on 98ca24e: em separators with em quote (caught), `--` separators with `--` quote vs em output (caught), `--` separators with em quote (caught), en quote vs em output (caught), em quote vs `--` output (caught), unspaced em on both sides (caught), dash at a `...` fragment edge (caught), newline before the dash in the output (caught), single hyphen quote vs em output (unsure, a different text), fabricated quote (unsure), plain control (caught). Neighbour in the artifact: the reader that turns judge text into a catch (`MARK`, `DASH`, `FOLD_MARKS`, `quote_in` thresholds, `settle`) is outside HEAD_DIGEST (N5)
- probe: none -- no runner with `--root` in forge 2 (t-9254 found none) and the dispatch forbids mutating a copy (L-116); the kill of each rule is shown by trace and by computing the pure functions on the unmutated tree

## Findings

N5. **does not block; fix in this round or the Lead rules it out.** measure/tools/seeded.py::HEAD_DIGEST covers the judge's prompt but not the code that reads the judge's answer. A reused run keeps the catches it was scored with, so a later change to `parse_marks`, `fold`/`DASH`, `quote_in` (12 characters, 4-letter words) or `settle` changes how fresh runs are read while reused runs keep the old reading. Example: the N1 defect itself. A bare run scored at 41f189e read a right em dash quote as `unsure`, twice -> `missed`. Without the frame change in this same commit, that row would be reused next to fresh `new` runs read by the fixed code, and the false LOSS/GAIN would stay. The digest moves this time only because N4 landed in the same commit. It is the same class as t-9254 N4 (a change that changes judgments and ends no reuse) and t-9252 note B, but the reader side was not named. The W-355 ruling names the prompt frame only, so the scope is the Lead's call. Smallest fix: one `READER` constant (for example the patterns `MARK.pattern + DASH.pattern + FOLD_MARKS.pattern` plus a hand-bumped reader version) joined into HEAD_DIGEST, with a docstring line saying that a change to the reader bumps it. Or the Lead records that the head covers the prompt only.

## Seam and class notes

A. Seam: edits are local: one DASH constant, one line in `parse_marks`, one in `fold`, three frame constants beside INTACT_PREAMBLE, the HEAD_DIGEST line, the `keyed` docstring. Nothing is reordered. `judge_prompt` still emits the same bytes. L-124 (after J1) keeps `marks_of(jrow, jtext, ids, output)` and reads the frame constants if it adds judge text: any new static judge text must join HEAD_DIGEST.
B. HEAD_DIGEST changes again: every earlier score row relaunches once. This is the card's intended effect.
C. The stored `reason` holds `--` where the judge wrote ` — ` (fold since 41f189e, closed in t-9254). It is not reopened.

## Spot-checks

- Test killing power, by trace (no probe):
  - `fold` without DASH: both new JUDGE rows go `unsure`, so asked 2 against want 1, and they fail.
  - `parse_marks` without DASH: the em separator row fails (regex wants `--` after the closing quote), and so does the earlier W-355 row.
  - HEAD_DIGEST = sha256(JUDGE_HEAD) alone: the default score row and the new REUSE row then carry the same head, so `reusable` returns `["A-1"]` against want `[]`, and the row fails.
- HEAD_DIGEST != sha256(JUDGE_HEAD) on 98ca24e: True (computed).
- Prompt bytes: `judge_prompt` on a two-row key (item + intact) equals the literal frame of e174c35. True.
- t-9254's N1 input re-run on 98ca24e: `caught` (t-9254 recorded `unsure` at 41f189e).

## Trail

Read: verdict t-9254 whole; the diff and the 98ca24e message; seeded.py JUDGE_HEAD, MARK, `parse_marks`..`judge_prompt`, `ask_judge`, `marks_of`, `judge_critic`, INTACT_PREAMBLE..HEAD_DIGEST, `keyed`, `reusable`; test_seeded.py REUSE table and `test_reuse_by_data`, JUDGE table and `test_the_judge_reason`; W-355 record (main checkout).

`python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider -k "judge_reason or reuse"` (t-9251, 98ca24e):
```
33 passed, 238 deselected in 16.30s
```
Pure functions on 98ca24e, `python -B` with import from measure/tools (no write), `checked(parse_marks(line), output)[0]`:
```
em sep, em in quote, em out        -> caught
-- sep, -- in quote, em out        -> caught
-- sep, em in quote, em out        -> caught
en in quote, em out                -> caught
em in quote, -- out                -> caught
unspaced em both                   -> caught
em at quote edge ...               -> caught
newline before em in out           -> caught
single hyphen quote vs em out      -> unsure
fabricated quote                   -> unsure
plain control                      -> caught
fold idempotent: True
HEAD!=sha(JUDGE_HEAD): True
prompt bytes as before: True
```
CR bytes (`git show <c>:<f> | tr -cd '\r' | wc -c`): 0 for seeded.py and test_seeded.py at e174c35 and 98ca24e. `git status --porcelain | wc -l` after all commands: 0.
