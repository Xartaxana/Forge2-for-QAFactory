# Critic t-9254: J1 fix round r2, `git -C C:/QAFactory/forge2-wt/t-9251 diff 68223e4 41f189e` (reviewed commit 41f189e)

Given: verdict t-9252 (forge/specs/reviews/t-9251-judge-reason-j1.md); Lead decisions under W-355: a spaced em or en dash folds to `--`; HEAD_DIGEST covers JUDGE_HEAD plus the intact preamble.

## Verdict lines

- 41f189e (J1 r2): blocker -- new finding N1: the em dash fold rewrites the quote too, so a right quote of an output that holds ` — ` now reads `unsure` (caught at 68223e4); failure_class: capability
- t-9252 blocker 1 (quote_in greedy): fit -- `(.+?)`; a clause that quotes the key -> `caught` (computed below); JUDGE row "AR-1"
- t-9252 blocker 2 (backtick head in parse_marks): fit -- MARK takes `` `? `` after the word; `` `caught` `` -> `caught`; JUDGE row "AR-2"
- t-9252 finding 3 (4-letter and order rules unkilled): fit -- rows `boundary check ... is` and `one extra time ... boundary check` both read `unsure` today; under either mutant the first judge's quote passes, asked 1 not 2, want `missed` fails (by trace)
- t-9252 finding 4 (EXAMS.md Part A step 6): fit -- the five marks and ` -- <reason>` as proposed
- t-9252 finding 5 (docstrings name the head): fit_with_fixes -- `reusable` fixed; `keyed`'s docstring still names the key only (N3)
- t-9252 finding 6 (`marks_of` default): fit -- dropped; the one caller `ask_judge` passes `text` (Grep `marks_of` over the tree: one call)
- t-9252 finding 7 (AR-27 named): fit -- both commit messages name AR-27
- class note B (preamble in HEAD_DIGEST, W-355): fit_with_fixes -- `INTACT_PREAMBLE` is one constant read by `judge_prompt` and the digest (no second form); the rest of `judge_prompt`'s frame is not digested (N4); the test row is a pin on source (N2)
- em dash fold (W-355): blocker -- separators fold (rows 3, 4 below); the same `re.sub` runs over the quote (N1)
- tests (Q5): fit_with_fixes -- N2; 5 JUDGE rows cost 0.01-0.02 s each (`--durations`), no new file, no duplicate row (each new row tests one rule no other row holds)
- DUPLICATION AND CONSISTENCY: fit -- none found: Grep `—|–|\\u2014|\\u2013` over measure/tools, forge/tools, forge/hooks: only the new seeded.py line (positive control: Grep `“` same paths hits seeded.py quote_in); no tokenizer, refusal-text builder or path resolver touched
- CODE QUALITY: fit_with_fixes -- N1's comment says "between parts" while the body folds the whole reason (a comment that claims less than the body does); no function over 60 lines or 3 levels; committed blobs LF (0 CR at 68223e4 and 41f189e, all three files)
- one road: fit -- one judge reading for every arm and set; no language, project or harness name
- factory node: fit -- n/a: no factory/ file
- VARIETY: fit -- an unparsed line still goes unmarked -> `unsure` -> second judge; nothing blocks or defaults silently
- architecture (AR-n): fit -- AR-27 named; producer `score_rows` writes `head` = HEAD_DIGEST, reader `keyed` compares it; both read the same constant
- ratchets: fit -- no ratchet row
- class completeness: surface = the judge line's reason text. Walked on 41f189e: quoted clause (caught), word in backticks (caught), spaced em and en dash separators (caught), unspaced em dash separator (unsure; W-355 says spaced), em dash inside the quote with `--` or em dash separators (unsure, N1), judge `--` where the output has ` — ` (unsure, as at base), bold `**caught**` (unmarked, as at base), curly quotes (caught), quote at line end (caught), CRLF (as at base). Neighbour in the artifact: the judge_prompt frame outside the digest (N4)
- probe: none -- no runner with `--root` in forge 2 (`ls forge/tools | grep -i -E "mutat|probe"` empty; control `grep -i -c trim` 1); N1 shown by computing the pure functions at both commits

## Findings

N1. **blocks.** measure/tools/seeded.py::parse_marks, `rest = re.sub(r"\s[—–]\s", " -- ", rest)` runs over the whole reason, the quote included, while `quote_in` folds only the reason side (`fold(output)` keeps `—`). Input: output `The check — the loop runs one extra time — is wrong`, judge line `T1.D1: caught -- "check — the loop runs one extra time" -- names it`: 41f189e -> `unsure`; 68223e4 -> `caught` (both computed below). Twice -> `missed`: a false LOSS on a right answer, the same class as t-9252 blocker 1, now from text a bare arm writes often. Fix: one dash pattern used on both sides, e.g. a module `DASH = re.compile(r"\s[—–]\s")` read by `parse_marks` and by `quote_in` on the output before `fold` (or inside `fold`, which both sides already share); plus a JUDGE row: output holding ` — `, quote holding ` — ` -> `caught`. Then the judge's `--` against an output ` — ` also meets.

N2. **fix before merge.** forge/tests/test_seeded.py::test_the_intact_preamble_is_in_the_head_digest restates seeded's formula (`sha(JUDGE_HEAD + INTACT_PREAMBLE)`): a pin on script source (Q5 listed). The door is reuse: replace it by one REUSE row `{"head": hashlib.sha256(seeded.JUDGE_HEAD.encode()).hexdigest()}` -> `[]` (source: W-355 decision (2)), which kills the same mutant (digest of JUDGE_HEAD alone) at `keyed`.

N3. **fix before merge.** measure/tools/seeded.py::keyed docstring: "judged against today's key; a row written before `key` fails closed" -- the head check sits only in the trailing comment (t-9252 finding 5 named both docstrings). Add "and today's judge head (HEAD_DIGEST)".

N4. **does not block; fix in this round (seeded.py is owned), the scope being the Lead's W-355 call.** `judge_prompt` adds judge text outside the digest: `"catch: "`, `"- %s: %s\n"`, `"\n## Output %s\n\n%s\n"`; a change there changes judgments and ends no reuse, the same class as note B. Fix: digest the frame as one text (constants for the three pieces folded into HEAD_DIGEST), or the Lead records that only JUDGE_HEAD and the preamble count.

## Seam and class notes

A. Seam: edits stay local (MARK, one line in `parse_marks`, `quote_in` regex, `judge_prompt` constant, HEAD_DIGEST); nothing reordered. L-124 keeps `marks_of(..., output)` now positional, and `INTACT_PREAMBLE` in `judge_prompt`.
B. HEAD_DIGEST change: every prior score row's `head` no longer matches, so all earlier runs relaunch once; this is the card's own effect of a head change, intended.

## Spot-checks

- Builder's figure reproduced: 269 passed (below); tree clean at 41f189e before and after every command.
- Red-before lines: attached by the Lead as figures (2 failed, 2 failed); not re-run.
- Test at test_seeded.py line 862 still pins the preamble literal through `judge_prompt`, so the constant extraction kept the bytes.

## Trail

Read: verdict t-9252 whole; the diff and both commit messages; seeded.py `parse_marks`..`judge_prompt`, `keyed`, `reusable`; test_seeded.py REUSE and JUDGE tables; W-355 record (main checkout).

`python -B -m pytest forge/tests/test_seeded.py -q -p no:cacheprovider` (t-9251, 41f189e):
```
269 passed in 131.60s (0:02:11)
```
`-k "judge_reason or preamble" --durations=6`: `13 passed, 256 deselected in 1.15s`; slowest call 0.02 s.

Pure functions on 41f189e (import, no write):
```
clause quoting the key                      -> caught
`caught` in backticks                       -> caught
em dash separators / en dash separators     -> caught / caught
-- "check — the loop runs one extra time" -- (output holds ' — ') -> unsure
— "check — the loop ..." —                 -> unsure
caught—"..."—names it (unspaced)            -> unsure
"boundary check ... is" / "one extra time ... boundary check" -> unsure / unsure
```
Same em dash quote on `git show 68223e4:measure/tools/seeded.py` copied to scratchpad/t-9254-1: `caught`.
CR bytes in committed blobs (git show | count): 0 in all three files at both commits.
