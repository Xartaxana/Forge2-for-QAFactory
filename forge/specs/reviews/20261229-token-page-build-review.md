# Review of the build: the token spend page (t-11501ZSB)

Reviewed: 6bc0e9ad194f0e1ca8e71271c708e9fd1b985518, `w/t-11497ZSB`, `git diff origin/main...6bc0e9ad1`, 11 files.

forge/tools/spend.html: blocker -- F1: a period whose tokens have no price shows `$0.00`, which the spec forbids
forge/tools/spend.py: fit_with_fixes -- F2, F3, F4, F5, F8, F9
forge/tools/spend-texts.json: fit_with_fixes -- F1 (label), F10
forge/tools/band.py: fit -- same output and same speed for the pane
forge/tools/project.py, project.json: fit_with_fixes -- F11
forge/docs/spend.md, README.md: fit_with_fixes -- F7
forge/tests/test_spend.py: fit_with_fixes -- F6
forge/mechanisms.json, forge/tests/test_project.py: fit

failure_class: capability. Blocking: one, F1. Both patches below apply and were run.

- Fixes, F1 to F11: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11501ZSB-1/fix.patch`, applies to 6bc0e9ad1, 6 files, +98 -40, sha256 `6130edc0...f0c98`.
- Cuts, edge 12: `.../t-11501ZSB-1/cuts.patch`, applies on top of the first, 3 files, sha256 `5e5a927c...2e045`.

## Findings

All lines are of the reviewed head. "Before merge" means: not a blocker alone, goes in the same round.

**F1. No price shown as zero dollars. Blocks.** `spend.html:355, 365, 382, 392`. `money` starts at 0 and the dash hangs on `D.currency`, which belongs to all time, not to the period.
- One priced reply in February, today only `model-b` with no rate, period 30 days: tile `$0.00`, note `total $0.00`.
- Local tokens unpriced, cloud ones priced: `local $0.00, cloud $80.00`.
- A rate table that has no row for the models used: the tile says `no price table`, which is false.
- Patch: null until a priced row is met, separately for local; the label reads "no price for these tokens".

**F2. A fault of the project's price module loses the whole run. Before merge.** `spend.py:194-200, 464`. `compute` without `at`, `bucket` or `compute` raising anything but `Refuse`, or a result without `currency`: a traceback after the pass of minutes, no page. The reason of a missing price (`band.prices().why`, a refused table) is also never told. Patch: those replies get no price (never the base rate), the reason is printed once on stderr.

**F3. A reply with no readable time vanishes uncounted. Before merge.** `spend.py:352, 440`. Three such replies in a file: absent from the sum and from the damaged count. The spec's direction: "not counted and its number is printed". Patch: counted as damaged, in Codex files too.

**F4. A worker's file outside `<session>/subagents/` makes a false session. Before merge.** `spend.py:232` takes the second folder up.
- `subagents/workflows/w/agent-3.jsonl` becomes a session `workflows`; a file beside the sessions becomes `projects`. All sessions' such workers merge into one untitled row of "Most expensive sessions" and raise the session count.
- The old script did the same, and the spec measured no such file on this computer; the tool ships to others. Token sums are not touched.
- Patch: the session is the folder under the project's folder; `group_of` uses the same helper.

**F5. "No sessions in this period" can be false. Before merge.** `spend.py:34, 544`. The page picks 12 out of the 120 dearest of all time. With 125 old large sessions and one small one today, the period of 30 days says there are none. The 120 is the spec's "as today" (section 3), so dropping it is the Lead's decision. The patch drops it, about 100 bytes a session (estimate, not verified).

**F6. The figures of the second view have no test. Before merge.** Mutant 2 below survived: `missed` with its comparison flipped. Context sizes, output kinds and session facts have no row either. Patch: one row by a hand count (cache written again, sizes, outputs, a worker in a deeper folder, a reply with no time), one for F2, and `lang` added to the label row.

**F7. `spend.md` against the tool. Before merge.**
- "What is counted once" speaks of message ids; a Codex file has none. Two files with the same history of 100 tokens are counted twice. The page now says so.
- What the price module must offer lacked the names of the token counts, so nobody could write `compute` from the page.
- The new behaviour of F2 and F3 is told.
- The other sentences hold. The one the builder left unverified, that making `memory-archive` switches on the copies, is confirmed by `forge/docs/memory.md` ("To switch it on").

**F8. The page claims a language it does not speak. Before merge.** `spend.py:587`. `texts` is never empty, so `else "en"` is a dead branch: `chat_language` `de` gives English words under `<html lang="de">`. Patch: `en` when there is no set. The labels are now read before the pass, so a cut label file is told at once and not minutes later.

**F9. Small wrong readings. Before merge.**
- `spend.html:539`: an agent named `a|b` shows `b` in the tip in place of its figure. The last bar now cuts.
- `spend.html:269`: a set of the project's own with `meta.locale` `de_DE` throws `RangeError`; the page stays empty. Falls back to `en`.
- `spend.py:334`: a first reply with no tokens sets the fixed part to 0 for the whole file, so 5,000 input tokens went to a 10-token message.
- `spend.py:482`: a journal key with no `/` became a row with an empty model name.

**F10. A fact about one owner ships. Before merge.** `spend-texts.json:223`, set `ru`: the sentence says the work runs on a subscription. The set `en` does not say it. Cut.

**F11. A comment describes the wrong line. Before merge.** `project.py:235`: `# key: (judge, nullable, means)` now stands over `_spend`, not `KEYS`. Moved.

replacement texts: F1, F2, F3, F5, F6, F7, F8, F9, F10, F11 and F4 re-read as they stand; not re-read: none. The first wording for F7 said a reason is printed whenever a price is missing; a model with no row prints none, so it was corrected. The fixed code was run on every input above and on sound input; sound rows, prices and shares stay equal.

## Edge 12: what can go

`spend.py` has 626 lines. The cut patch takes 6 (650 after the fixes, 644 after the cuts) and simplifies more than it shortens:
- the list of 14 attachment kinds that all mean `harness`, already the default;
- two columns per share and three per context size that the page only ever adds up;
- the session field `plain` and the colour `--cloud`, read by nobody.

Control: 12 invented sessions with workers, 21 blocks in three periods. One block differs, one kind by 0.1K, the rounding of two halves against one sum.

The rest is not padding: about half the file is the second view (shares, outputs, sizes, launches, sessions), carried by the spec's section 6. A real cut means dropping blocks of that view; that is the owner's choice, and I do not propose it.

## Standing questions

- Q1: spec fit: F1 and F3 break the direction of error; the other nodes stand as written.
- Q2: silent points: `tokens` with no time passed, currency that is no code printed as text, both safe. The note on `journal_tokens` false shows the cloud card even with no cloud session: harmless.
- Q3: seams: `band.py`, `project.py`, `mechanisms.json`, `README.md` touched additively; F11 only.
- Q4: class completeness: input surface walked by shape (list, number, null, cut, deep nesting, no UTF-8, lone surrogate), place of the file, time, price module, labels. Neighbours: Codex and Claude readers both mended in F3; local and cloud money both in F1.
- Q5: tests: fit_with_fixes. 8 rows, each figure a hand count, no duplicate, one file, 3 to 12 s here with other work running (a new file's limit is 10 s). Volume 228 test lines to 710 code lines; with the fixes 254 to 734. F6 is the gap.
- Q6: DUPLICATION AND CONSISTENCY: none found: grepped `agentType|meta\.json`, `total_token_usage`, `astimezone`, `def .*day|def weight` over `forge/tools`, `forge/hooks`. `budget.py:239` reads the Codex total as one number for a cap, another purpose. Positive control: each pattern finds the new code.
- Q7: CODE QUALITY: F8 (dead branch), F11 (lying comment); no function over 60 lines or 3 levels.
- Q8: hygiene: LF kept, tree clean.
- Q9: ratchets: no raised row; one new row in `mechanisms.json`, `forge/tools/spend.py`.
- Q10: architecture: one road to transcripts and to price kept in `band.py`. VARIETY: F2 stopped the run on an unknown module; mended.
- Q11: no role judgment moved into code.
- Q12: siblings axis 1: covered. Readers of `band.py`: the pane, `archive`, `calibration`, `journal`, `memory`, `retro`, `trail`; none uses a changed function but the pane. Pages that name the token count: `journal.md`, `README.md`, both true.
- otherwise: unknown model, kind of attachment, tool, language, currency and folder each followed to the page: "no price", `harness`, `service`, English, plain text, "other folders". No case is dropped after F3.

## Edges of the dispatch

| edge | result |
|---|---|
| 1 page against tool | F7 |
| 2 running total | right: 10, 3, 7 over days, list for `tokens`, a role gone in the last line, cut lines; F9 for a key with no `/` |
| 3 counted once | right; mutant 1 killed |
| 4 folder | inside, ignored, absent refused; a junction into git refused; only `spend.html` is new |
| 5 markup | nothing runs; F9 for the bar |
| 6 settings, price | broken or absent settings: one line, exit 2; F2 |
| 7 transcripts | F3, F4; the rest right |
| 8 language | F8, F9 |
| 9 the band | output equal on 30,000 invented lines; processor time of 5 runs on 6,000 lines, twice: old 4.2 to 4.8 and 3.9 to 4.5 s, new 4.2 to 4.5 and 3.8 to 4.6 s |
| 10 release | the four files and the test ship; a project started from the build refuses with the door, then writes a page with `--memory`; its own test run: 8 passed |
| 11 real sums | none found: a grep for numbers of 7 characters and more over the added lines gives one date and the borders of the context sizes; the commit texts, read whole, hold no figure |
| 12 size | above |

## Spot-checks

- Builder's "Not covered by a row: a price module that refuses": true, and worse than told, see F2.
- Lead's three mended browser faults: read in 6bc0e9ad1; the zero in the cloud row was mended there, its siblings are F1.
- Residual, ruled by the spec: a folder inside git whose `text` links outside passes. Not reopened.

## Probe

Control: `test_spend.py`, 8 passed, in the scratch clone at the reviewed head, status clean before and after. Runner: `mutate_once.py --root <clone>`.

1. `if sid in total.local` to `total.sessions`: `outcome: killed`
2. `before > 30_000` to `before < 30_000`: `outcome: survived` (F6)
3. `at=day` to a fixed day: `outcome: killed`

The new row for F6 was not probed: three runs are the limit.

## Trail

- Read whole: the spec, the build report, `spend.py`, `spend.html`, `spend-texts.json`, `spend.md`, `test_spend.py`, the diffs of the other files, `detail.py` (code only), `usage_line.py`. In part: `band.py`, `journal.py`, `memory.py`, `project.py`, `price.py`, `memory.md`, `ROLES.md` critic, `siblings.md`.
- Run, all in `scratchpad/t-11501ZSB-1` on invented data with the home variables set there: `probe.py`, `pages.py`, `link.py`, `big.py`, `pane.py`, `speed.py`; the pages on a stub DOM, `dom.js`, no browser. `spend.py` was never run over real transcripts, and no figure of real spend was seen.
- After the patches: `git apply` on a fresh clone at 6bc0e9ad1, clean; `test_spend.py` 11 passed with the first and with both; `test_band.py` and `test_project.py` 144 passed with the first, before F11 moved one comment and one sentence of the page was corrected; `project.py check` green, 28 keys.
- Not done: a real browser over the patched page; `ci.py --local` on the patched tree; `diagrams.py check` (its library is not in the clone; the diagram is unchanged).
