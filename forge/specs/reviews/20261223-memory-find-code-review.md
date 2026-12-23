verdict: fit_with_fixes

# Review t-10862VHO: `forge/tools/memory.py` (L-97), `main...06c3b4bf`

All fixes below are "before merge" (no later queue). F1-F4 are silent losses of text, reproduced on made-up copies. On today's real data F2-F4 have no
case; F1 will hit 9 real texts as soon as the already planned `# AGENTS.md` fix lands.

memory.py: fit_with_fixes -- F1-F8, F11
test_memory.py: fit_with_fixes -- F10
session_start.py WHERE: fit -- 10 lines, 910 bytes, measured
idea-goal SKILL.md: fit -- the search, the queries and the miss are all asked for (the step is number 3 in the file, the spec says 2)
dispatch.py designer line: fit_with_fixes -- F9
calibration.md K20: fit_with_fixes -- F9
mechanisms.json: fit -- only the already known time

## Findings

**F1. A new text form never reaches a conversation that is only in the archive.** `memory.py:306-309`, `one`. Fix before merge.
Scenario: FORM is raised because the new form leaves something out. For an archived source the old text is longer than the new body, so `len(old) > len(body)` keeps the old one, and the state is then
stamped with the new form. Probe P2: the old host block is still in the text after the form changed. Real data: 9 Codex conversations in the contents come only from the archive, and all 9 texts hold the
`# AGENTS.md instructions` line, so the planned fix with FORM = 3 will leave them as they are.
Fix: keep the longer old text only when it was written in the current form (compare with the form read from the state; after a broken state the form is unknown), or compare the
number of messages or the last source line `n`, not characters. Add a row: archive only, old form, longer old text, the block is gone.

**F2. The smaller of two sources of one session overwrites the text of the larger.** `memory.py:102, 351-355, 310-311`, `refresh` / `one`. Fix before merge.
Scenario: a session stands in two project folders (the case the code's own comment names). The larger is unchanged, the smaller grows. Only the smaller is read, and it writes `<sid>.txt`. The larger stays "fresh"
and is never read again. Probe P1: the contents line still says 20 messages, the text holds only the small file, `find` on a word of the larger prints `nothing found`, and later refreshes do not repair it.
Real data: 0 sessions with two sources today.
Fix: decide the winner per session id before writing (when any source of a sid changed, rebuild from the largest), or join the sources. Add a row.

**F3. Two parallel runs can lose the end of a conversation for good.** `memory.py:343-364`, `refresh`. Fix before merge.
Scenario: run A reads the transcript; a message is added; run B reads it, writes text and later its state; A writes its older text between those two. The state now carries B's size and mtime over A's
text, so the source counts as fresh. Reproduced by forcing that order: the last message is still missing after a later refresh. It heals only if the transcript grows again. The window is small: 48 real parallel
runs (4 at a time) gave no error, but that run did not check for this order.
Fix: one lock file in `text/` around the refresh (a run that cannot take it searches what is there and says so), or store in the text's own first line or name the source size it was made from and check that in `fresh`.

**F4. A conversation leaves the contents and the search when its repository is gone from the disk.** `memory.py:157, 303-305, 318, 338`. Fix before merge.
Scenario: `inside` asks the disk for `.git` at every re-read. A repository in P is deleted or renamed, then its transcript changes or FORM is raised: the entry becomes `outside`, the text file stays, but `conversations`
skips it and `orphans` does not take it, since the sid is "known". Probe P6: in the contents before, absent after, the text file still there. No message says so.
Fix: a session that already has a text is not turned to `outside` because the folder vanished; or `orphans` takes every text whose sid has no entry that is in.

**F5. The duplicate rule drops her real words.** `memory.py:229, 237-242`, `convert`. Fix before merge.
Scenario: she types "continue" while the agent works (queued), and days later types "continue" again. The second is dropped, because the match has no time limit. Probe P3: two typed, one kept.
Real data: of 325 queued messages none has an equal user row, so today the rule removes nothing and can only harm.
Fix: treat two as one only when their stamps are close (for example 60 s), or remove the rule. Section 7 confirms "duplicates dropped", so keep the bounded form.

**F6. History of the work-list cards is not searched, and nothing says so.** `memory.py:487`, `record_hits` through `words.judged_texts`, which skips `history`. Fix before merge.
R6 makes the record the unit. 401,703 of 970,479 characters of the cards are history (notes on what was decided and why); 204 of 602 cards have more than 8 long words that stand only there. A search by such a word prints
`nothing found for`. In the other direction, service fields are matched: the term `open` matches every open card by its `state` (with `слово`: 250 records cut).
Fix: add the history notes to the text; leave `state`, `kind`, `scope` and similar one-word fields out.

**F7. Russian quotes and a comma make a false miss.** `memory.py:406`, `terms_of`. Fix before merge.
Real query: `«векторы»` gives `nothing found for`, while `векторы` finds records and conversations. In `векторы, индекс` the comma is part of the first word and also blocks the stem.
Fix: read `«...»` and curly quotes as quotes; strip `,.:!?()` at the ends of an unquoted word when a letter or digit remains, except where E4 needs it (`C++`, `(x)` stay literal). Add rows to `test_matching`.

**F8. A state file held by another program ends the command with a traceback.** `memory.py:255-261, 363`. Fix before merge.
Probe P7: with `state.json` open elsewhere, `find` raises PermissionError after about 1.3 s, gives no answer, and leaves `state.json.<pid>.tmp`. The texts were already read, so the search could go on.
Fix: on the last failure remove the temp file, print one line on stderr and continue, as `forge/hooks/budget.py::save` does.

**F9. The rule for a spec does not make anyone write the miss down.** `dispatch.py:745-747`, `calibration.md` K20. Fix before merge.
(a) The line is printed to the Lead's console among the fact lines, not in the brief, and the designer has no Bash (`.claude/agents/designer.md`, `tools: Read, Glob, Grep, Write, Edit`), so the designer cannot run it.
(b) The line does not ask for the `Память:` line. Only the idea-goal template does, yet K20 counts every spec without it as a finding. A spec written without idea-goal is never told.
Fix: the printed line says that the Lead runs it and puts `Память: <ru> / <en> -- <found | ничего>` in the brief's facts, and that the draft carries that line. Same words in `designer.md` or in the K20 row's first catcher.

**F10. Tests.** `test_memory.py`. Fix before merge.
- No row for F1, F2, F4, F5: those behaviours can break with the file green. `test_story` covers only an archive copy that is truly older and shorter.
- `test_matching` (12 rows) and `test_refusals` (9 rows) build a new world with `git init` for every row; the file takes 8.0 s of its 10 s. One module-wide world for `test_matching` pays for the rows above.
- `test_start_tools.py::test_where_names_the_memory_search`, last line, repeats the limits already held by `test_hooks.py:1365`. Cut that line.

**F11. Second copies of helpers.** Fix before merge.
- `memory.py:473` rebuilds the map that `words.superseded` (`words.py:134`) gives. Call it.
- `memory.py:91` takes `~/.claude` directly; `band.config_base` (`band.py:172`) also honours `CLAUDE_CONFIG_DIR`. With that variable set, memory.py finds no live transcripts and says nothing. Use `band.config_base`.

## Verdict lines

DUPLICATION AND CONSISTENCY: F11. Other transcript readers (`band.py`, `retro.py::transcript_rows`, `budget.py`) read other things (tokens, tool blocks) without line numbers; no merge asked.
CODE QUALITY: no function over 60 lines, no dead branch found; F2 and F5 are the comments that promise more than the code does.
Tests: fit_with_fixes -- F10; expected values come from the spec; 217 test lines against 636 code lines.
One road: fit -- hosts are told apart by their file format only; no project name in the code.
Factory node: n/a -- a forge tool, nothing under `factory/`.
VARIETY: fit -- an unknown source is counted or named and the run goes on, except F8.
Architecture: no AR-n is named in the commit; the transcript road AR-13 (`band.py`) is touched by F11.
class completeness: walked source (live, archive, gone, two sources, unreadable), text (old form, shorter, longer), state (broken, held, parallel), place (inside, outside, repository gone), term (quotes, comma, digits, `C++`).
Ratchets: no raised row in the diff.

## Seam notes

- One conversation whose first folder is a worktree (`forge2-wt/t-2109`) is left out. This is R2 as written, since `forge2-wt` is not a repository.
- The records come from the checkout the tool runs in, so a worktree searches its own, maybe older, registries.

## Spot-checks

- R1: `text/`, `--memory` inside a repository and an absent folder are refused (test rows green). By reading: every write goes through `write_atomic` or `makedirs` under `text/`; there is no delete call. `git status` of the worktree is clean after real runs.
- Replaced records: 76 records carry `supersedes`, all as a string, and the map is built before `--since`, so none is shown as live. No work-list card has the field.
- A2: 395 of 605 carriers with a session-like token do not open a text. Many of those tokens are dates (`20261125`). The eight real session ids checked are in neither the live store nor the manifest, so the answer `not on this machine` is true for them.
- `C++` on real data: nothing found, and a plain count over all texts is also 0. The test row with `C++` present is green.
- The trial query runs; the withdrawn expectation was not judged. `find` took 5.4 s once and 0.7 to 3.1 s after that (A1 asks under 5 s).
- Second refresh reads 0 sources, 0.45 s.
- A3 was not run: the six questions are the Lead's acceptance.

## Probe

Runner `mutate_once.py --root C:/QAFactory/forge2-wt/t-10860VHO`, target `forge/tools/memory.py`; control `pytest forge/tests/test_memory.py`: 26 passed in 8.02 s, tree clean before and after.
- 1: `--test` without a row name: outcome: invalid (my call).
- 2: the 200-character limit removed, `test_near_and_card`: outcome: killed (AssertionError).
- 3: the "older archive copy does not shorten" branch turned off, `test_story`: outcome: killed (AssertionError).

## Requests

- The branch has no pull request (`gh pr list --head w/t-10860VHO` is empty), so no CI run or ratchet result was read.
- The builder's report with its `similar:` and `friction:` lines was not in the dispatch, so it was not checked.

## Trail

Read whole: the spec, `memory.py`, `test_memory.py`, the rest of the diff, `siblings.md`; in part: `words.py`, `worklist.py`, `band.py`, `retro.py`, `budget.py`, `dispatch.py`, `designer.md`, `TESTING.md`. `COORDINATOR.md` was not opened.
Probe scripts are in the session scratchpad: `t-10862VHO-1/p.py` (P1, P2, P3, P6, P7), `t-10862VHO-2/c.py` (parallel runs), `t-10862VHO-3/r.py` (F3), `m1.py` to `m3.py` (counts on real data, read only).
Output, verbatim: `P1 after False` / `P1 later False` / `P3 kept 1` / `P2 old block still there True` / `P7 raised PermissionError` / `P6 in True` / `P6 after False True` /
`runs 48 bad 0` / `race: last message in the text after a later refresh: False` / `queued 325 with an equal user row 0`.
