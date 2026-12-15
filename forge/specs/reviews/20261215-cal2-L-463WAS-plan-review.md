# Plan review: L-463WAS draft (t-10330WAS), critic t-10335WAS

verdict: blocker -- 1 blocking finding (N2, the test plan cannot pass TESTING.md rules 2 and 5 as written); failure_class: spec. N1, N3 and the rulings Q1-Q4 are fit; the fix is local to N2 and one fork for the Lead.

Reviewed: forge/specs/20261215-cal2-L-463WAS-draft.md at 3de5cc6b (main checkout now at 439f47be: a journal-lines commit, no touched file differs, see Trail).

## Verdict lines

- N1 journal.py dispatch_note + judge: fit -- the draft's text, applied verbatim to a scratch copy, stores `<role>: ` as `role:<role> `, refuses every other form with the door, keeps field order and old bytes, keeps the state refusals first.
- N2 test_journal_dispatch.py: blocker -- finding 1.
- N3 test_token_tools.py one call: fit -- the only CLI dispatch call that turns red (the `"h"` on a prepared t9 in test_prepare_never_demotes_a_live_task_and_reject_frees_the_area); every other role-less call hits a state or vet_b18 refusal first.
- edge "the hook's own dispatch lines still written": fit -- hook run against the patched journal.py copied ALONE into a scratch root: one `role:<r> handle:ab12 node: wl-8 reviewed:abc1234 replaces:ab34` line for each of the 4 roles, exit 0.
- edge "old lines still read by every role reader": fit -- old role-less lines read `?` in journal.scan and `dispatch:?` in retro.own_event before and after; old.jsonl bytes equal; measure/tools/seeded.py uses the same retro.ROLE.
- edge "each refused form has its door": fit -- every refused form prints `begin it role:<role>  or <role>: , role one of scout|builder|critic|designer`; BEYOND prints `shorten it, it is never cut`; within the hook's 200-character relay cut the door part survives (the `e.g.` example is cut, the form is not).
- ruling Q1 (A): fit -- test_token_tools.py is in no seam row (brief, Seams); one line.
- ruling Q2 (two tables, pin in the new test): fit_with_fixes -- works mechanically (finding 3 for the second table; finding 2 for stale text).
- ruling Q3 (A, no reviewed: gate): fit -- premise reproduced: forge/calibration.md K6 reads a critic line without `reviewed:` as "a first review or a finding".
- ruling Q4 (A, no prepare cross-check): fit -- measured: 83 of 83 `<role>: ` notes in the journals name their task's prepare role (0 differ); the fail-open the normalisation widens has no case in the data.
- Tests (Q5): blocker -- finding 1; killing power otherwise good (see Spot-checks).
- ONE ROAD: fit -- hook road and hand road (Claude, Codex) reach the one rule in journal.py::judge; no host or writer branch.
- FACTORY NODE: fit -- not a factory node, no `factory/` path; `project differs / free agent: n/a` answered in section 1.1.
- VARIETY: fit -- an unknown note form is refused with its door, never defaulted to the prepare's role; the launch is not stopped (the task stays PREPARED; a builder accept on it still owes `--run`).
- ARCHITECTURE: fit_with_fixes -- finding 4 (AR keys not named).
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- finding 3 (journal.ROLES is a second copy of forge/tools/dispatch.py:48 ROLES); no second refusal builder, tokenizer or path resolver: dispatch_note reuses ROLE_NOTE, AGENT_NOTE_RE, NOTE_MAX and Refused.
- CODE QUALITY: fit -- dispatch_note is 16 lines, nesting 1; judge gains one conditional; no noqa.
- readers (plan gate): fit -- `dispatch.py context --all --owns forge/tools/journal.py` lists 21 readers outside archive/specs/logs/measure runs; all 21 are in section 4; `base d7ed7de3 is origin/main: yes`.
- class completeness: walked the sibling `dispatch_line.py role grammar` (finding 6), the other dispatch-note writers in code and tests (only hooks/_io.py::journal and test_token_tools.py), the other role tables (only dispatch.py:48), the other note-prefix rule (AGENT_NOTE events, the model N1 follows), and a rule-text note form (`seventh: <why>`, finding 5).
- probe: none -- plan gate, no diff; the draft's N1 text was applied verbatim (extracted from the draft by script) to a scratch copy only to re-run its claims, not as a mutant probe.

## Findings

1. BLOCKING (spec) -- draft section 0 `test:` line (draft:13) and N2 (draft:105-157). The test plan cannot pass forge/TESTING.md as written:
   (a) T4 `test_dispatch_note_table` is a parameterised table for `journal.dispatch_note`, a function not in TESTING.md's Layer-3 list (only `worklist.unclosed_cards` is listed); rule 2: "A reviewer refuses: a table for an unlisted function".
   (b) Volume (rule 5, test lines <= code lines): N1 adds about 20 nonblank code lines (scratch diff); N2's fixed header and helpers alone are 28 nonblank lines, so "stop when the test lines reach N1's code lines (about 25)" leaves zero rows, or the branch breaks rule 5.
   (c) T1 and T2 each build a prepared world; a new file builds its world once.
   (d) No row names its `expected from:` source (test_token_tools.py carries 41).
   Fix (a fork for the Lead; recommended B): (A) the Lead adds a Layer-3 line for `journal.dispatch_note` (combinatorics: two forms x role in or out of ROLES x length AT/BEYOND x case, leading space, trailing guard) and the budget is restated with it; (B) N2 becomes one test over one world: a prepared root plus old.jsonl; writes through the CLI: a hook-form note (stored as is), `designer: draft X node: L-1` (normalised), `node: OB-2; designer fix round r1` (refused, door, nothing written), `"builder: " + "x" * 288` (BEYOND, `over 300`); asserts: stored notes, key order, old bytes, scan `cur`, retro counts, NODE_RE; plus `journal.ROLES == dispatch.ROLES` (Q2). Rows not written, weakest first: the T3 per-role `plan` loop (test_dispatch_line.py EDGES already write builder, critic and the table's last role end to end through the copied journal.py; the pin covers drift), then the T4 table rows. Blocks the builder dispatch.

2. non-blocking -- stale text against the Q2 ruling: draft:11 `(ROLES stays there until Q2)`, I9 at draft:33 "making dispatch.py read journal.ROLES is fork Q2", section 1.6 Part C at draft:54 "fork Q2 names the one-line change and its order", Q2's option A at draft:216. The ruling says no follow-up node; a builder reads both. Fix: one line in each place, "Q2 ruled: two tables, pinned by test_journal_dispatch.py".

3. non-blocking (decision the Lead's) -- duplication, the AR-15 failure shape ("one table ... -> a second table"): `journal.py::ROLES` (draft:67) copies forge/tools/dispatch.py:48. Reuse is impossible in this node, verified: dispatch.py imports journal at the top, and test_dispatch_line.py::launch copies journal.py alone. The convergence `ROLES = journal.ROLES` in dispatch.py is one line in part C's file once D is merged. After the ruling it is not a node. Proposed node: "dispatch.py::ROLES reads journal.ROLES (one role table)"; owner: the Lead opens it in the work list; executor: part C's builder if C merges after D, else a one-line builder. Until then the pin holds (precedent: TID / dispatch_line.TASK).

4. non-blocking -- section 1.2 (draft:24-33) names I1-I9 but no frame invariant key, so the commit cannot name them: AR-13/AR-14 (journal.py stays the one writer, the rule sits in write -> judge), AR-15 class (finding 3), AR-27/AR-28 (an unknown note form never passes: refused by name), AR-29 (a presence/xref check, not meaning). Fix: one `AR:` line in 1.2 and the same keys in the section 0 commit line.

5. non-blocking -- premise gap: the draft counts only the normalised share (F4) and never measures what N1 refuses. Measured on the repo's journals (read only, 08..15.12 by ts): of 132 role-less dispatch lines, 83 normalised and 49 refused (20 `node: ...`, 18 `<role> (agent <hex>): ...` or `critic t-9603 launched: ...`, 5 `scout verification ... general-purpose`, 3 `role: builder; ...`, 3 `background; ...`). The 18-line form is the most common refused one and is missing from section 1.5. The rule text form `seventh: <why>` (forge/COORDINATOR.md, Parallel writers) is refused too (no code reader, grep `seventh`: 1 hit, COORDINATOR.md); its door gives `role:builder seventh: ...`, which passes. Fix: add the split to section 8 and both forms to 1.5 (a row only if a table survives finding 1).

6. non-blocking, analog outside owns (forge/hooks/dispatch_line.py, no seam row) -- the sibling `dispatch_line.py role grammar`: on no role or an unknown role, `plan` returns no line and `body` calls `tell(text)` with the default door "write it with journal.py", which shows no note form. The 26 refused prose lines of finding 5 (18 + 5 + 3) are hand lines in 339087cb.jsonl, a Claude session where the hook runs (estimate, not verified: each followed a hook miss). After N1 each costs one refused call before the journal's door shows the form. Smallest fix: the tell door reads `journal.py --event dispatch --task <id> --note="role:<role> ..."`, as the no-session door already does. For the Lead to route.

## Seam and class notes
- N1 touches only the last line of `judge`, plus new symbols after ROLE_NOTE and one docstring line. scan, load, dod_command, CAUSES and NODE_RE are unchanged (brief, Seams). worklist.unclosed_cards still reads `node:` from a normalised note.
- retro I7 reproduced: the role refusal starts `the dispatch note`, so retro.refusal_count books it once by `Exit code 2`, with no `refus` line and no SHARED phrase.

## Spot-checks
- I6 order: control and patched both print `t-99 is not prepared` and `t-6 is accepted: accepted work is never reopened` for note `h`. A role-before-state mutant would be killed by the existing test_token_tools.py row that expects "accepted work is never reopened" for note "h".
- Killing power of the planned rows: dropping the normalisation is killed by T1 (stored note); refusal-to-pass is killed by T2/T4; `>` to `>=` is killed by the AT row; dropping the `in ROLES` check on the `role:` branch is killed by `role:lead x`.
- Dict order claim: stored keys `('ts', 'task', 'event', 'by', 'note')`, patched as control.
- Q4 positive control: the same script read 1237 `role:` notes (12 differ, 116 no prepare), so the zero for `<role>: ` is not an empty read.
- Negative "no other role table": grep `scout.{0,4}builder.{0,4}critic|builder\|critic\|designer|scout\|builder` over forge and measure *.py: 1 table hit, dispatch.py:48 (positive control: the hit itself).
- Negative "no other CLI dispatch writer in tests": grep `"--event"|journal\.write\(|journal\.main\(` over forge measure factory .claude: test_token_tools.py and hooks/_io.py only (positive control: both hits).

## Trail
- Read: the draft (whole); brief parts Seams, D, For every part; journal.py header, 385-430 (scan), 540-662 (vet_fields..write); dispatch_line.py (whole); hooks/_io.py tool_module, journal relay; test_token_tools.py 20-35, 50-62, 185-205, 720-760, 884-905, 995-1020; test_dispatch_line.py 23-73 and the test names; retro.py ROLE, own_event, SHARED, STORE_REFUSAL, refusal_count, store_refusals; TESTING.md 1-40; calibration.md K6; worklist.yaml L-463WAS; mechanisms.json journal row; frame spec AR-13..AR-29 lines.
- `git diff --stat d7ed7de 3de5cc6b -- journal.py dispatch_line.py test_token_tools.py dispatch.py retro.py test_dispatch_line.py`: empty; `git diff --stat 3de5cc6b HEAD -- (same + draft)`: empty; `git log -3 origin/main`: d7ed7de3 Merge PR 111.
- Scratch, /tmp/claude-0/s/474157687736/scratchpad/t-10335WAS-1: patch.py (applies the draft's three texts, asserts each anchor occurs once; output `patched ... newline '\n'`, diff = +1 docstring line, +21 lines after ROLE_NOTE, judge's last line); probe.py (control vs patched on scratch roots); hook.py (the hook end to end, journal.py copied alone: 4 of 4 roles `exit 0 lines ['role:<r> handle:ab12 node: wl-8 reviewed:abc1234 replaces:ab34']`); window.py (journal classification, finding 5); q4.py (`{('role:', 'no prepare'): 116, ('role:', 'same'): 1225, ('role:', 'differs'): 12, ('<role>:', 'same'): 83}`).
- probe.py, patched, verbatim tails: `0 'designer: draft X node: L-1' -> ... "note": "role:designer draft X node: L-1"`; `2 'node: OB-2; designer fix round r1, handle a1b2' -> the dispatch note names no role a reader can count (got 'node: OB-2; designer fix round'): begin it ...`; `2 'Builder: x'`, `2 'role:lead x'`, `2 'seventh: red CI fix'`, `0 'role:builder seventh: red CI fix'`; `old bytes equal: True`; `scan cur: {'t-3': '?', 't-4': '?', 't-5': 'builder'}`; `retro counts: {'dispatch:?': 2, 'dispatch:builder': 3, 'dispatch:designer': 1, 'dispatch:critic': 1, 'dispatch:scout': 1}`; `door len 286`; `beyond: the note is 301 characters once `builder: ` is stored as `role:builder`, over 300; shorten it, it is never cut`; `at: 0`. Control: all 14 notes exit 0, stored as given.
- No repo journal written; journal.py never run with accept or reject; no file edited but this verdict.
