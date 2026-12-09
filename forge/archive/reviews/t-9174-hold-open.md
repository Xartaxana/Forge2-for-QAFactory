hold-open: blocker -- a closed task whose branch state git cannot read still refuses `new` (F1), against "a closed task never refuses"; docstrings lie (F2); edge 3 has no row (F3)

Critic review of t-9174 (commit 4ce9ee2, base 35de7bd; forge/tools/dispatch.py, forge/tests/test_dispatch_paths.py). failure_class: spec (edges 3 and 4 left the git unknown of a closed task unstated; the dispatch's "a closed task never refuses" decides it).

## Edges of the spec
- edge 1 (open refusal wins, no note): held -- probe (a2), test row `edge 1`.
- edge 2 (latest closed by close-line order): held -- probes (d), (d2), test row `edge 2`.
- edge 3 (closed task, owns not a list: no refusal, no note): held in code (probe (b2)); no row guards it -- F3.
- edge 4 (branch absent or in main: nothing printed): held for absent and in main (h1, h2); a git failure on a closed task still refuses -- F1.
- edge 5 (note once, after the header, same stream as `held owns:`): held -- probe (e/g): one note for two covered paths, line 18 after `duties:` at 15; both are stdout prints.
- edge 6 (rows): held -- the 5 listed rows now expect exit 0 plus the note; open rows byte-identical; 2 new rows. Red-before reproduced by me: new test file against the base dispatch.py gives `6 failed, 17 passed` (the 5 changed rows + edge 2; the edge-1 row is green on the base, as it should be -- unchanged behaviour).
- edge 7 (docstring item (e) in one sentence): F2.
- edge 8 (at most 6 net nonblank lines): held -- added 12, removed 7, net +5 (diff count below).
- edge 9 (no backslash through a shell): held -- 0 added lines hold a backslash.

## Findings
F1 (BLOCKS merge) forge/tools/dispatch.py, judge_held (`held = p is not None and (state == "open" or in_main(root, t))` / `if isinstance(held, str): return held`). in_main is only ever called for the closed group (the open group short-circuits), so this `return held` now only fires for a CLOSED task. Input: t-2 prepared forge/tools then accepted, w/t-2 ahead, trunk named `master` (any repo where `rev-list ... ^refs/heads/main` fails) -> `held owns not judged: git failed: fatal: bad revision '^refs/heads/main'`, exit 1, no prepare line (probe h3). The consequence of that branch test is now only a note, yet its unknown still stops the stage; the sibling unknown of the same finished task (owns not a list, edge 3) was made to "block nobody", this one was not (class: unknown of a closed task; axes walked: owns shape -- fixed; branch state -- not fixed). The test row `([PREP, ACC], ..., {"branch": "ahead", "main": "trunk"}, 1, "held owns not judged: git failed:")` pins the refusal. Fix in exact words: in judge_held replace the two lines `if isinstance(held, str):` / `return held` with `if isinstance(held, str):` / `note, held = "note: %s was last written by %s (closed, %s)" % (p, t, held), False` (the unknown is said, never a silent free, never a refusal); change the trunk row to exit 0 with word `(closed, held owns not judged: git failed:`. The choice of wording is the Lead's; the outcome (exit 0, unknown named) follows from the owner's "a closed task never refuses".

F2 (fix before merge, not blocking) forge/tools/dispatch.py, module docstring item (e), judge_held and collect docstrings, the comment in collect; forge/tests/test_dispatch_paths.py header comment. What breaks: lying text a reader acts on. (i) item (e) reads "a path inside another open task's owns, or refuses `new`;" -- a leftover `or`, not a sentence (edge 7). (ii) judge_held: "a closed task holds while its branch w/<task> is not in main" -- it no longer holds. (iii) collect: "an owns field that is not a list is the refusal text" -- only while the task is open. (iv) collect comment "t-9118 N1: a path once held stays held until w/<t> is in main" and the test comment "t-9118 N1 (a path once held by a task stays held until its branch is in main ...)" -- now only noted. (v) test line `ACC, REJ, BARE =("t-2", ...` lost its space: a touched line with no change of meaning. Fix in exact words: (i) "(e) held owns: a path inside another open task's owns refuses `new`; a path last written by a closed task whose branch w/<task> is not in main only prints `note: <path> was last written by <task> (closed, not in main): cut your worktree from w/<task>`, naming the latest such task;"; (ii) "...else None; a path of a closed task whose branch w/<task> is not in main prints one note naming the latest such task (W-282), never a refusal."; (iii) "...an owns field that is not a list, while its task is open, is the refusal text (an unknown never reads as free; a closed task's unknown blocks nobody)."; (iv) "t-9118 N1: a path once written stays noted until w/<t> is in main" and in the test comment "stays noted"; (v) restore `ACC, REJ, BARE = (`.

F3 (fix before merge, not blocking) forge/tests/test_dispatch_paths.py, test_held_owns table. New load-bearing behaviour with no row: a closed task whose owns is not a list neither refuses nor notes (collect: `bad.discard(t)`). Dropping `bad.discard(t)` turns probe (b2) back into `held owns not judged: journal incomplete`, exit 1, and no row would go red (reasoned from the table: the only non-list row is an open task; mutant not run, see probe line). Fix in exact words: add the row `([("t-2", "prepare", {"owns": "forge/tools"}), ACC], "forge/tools/x.py (new)", [], {"branch": "ahead"}, 0, "ok"),  # edge 3: a finished task's unknown blocks nobody` (expected from: this dispatch, edge 3).

F4 (not blocking; against the spec, the decision is the Lead's) the note's target among closed tasks: the spec names the latest closed task NOT in main. Input: t-2 closed (w/t-2 ahead), t-3 closed later and merged -> `note: ... by t-2 ...: cut your worktree from w/t-2` (probe h4), though main holds the newer t-3 bytes; likewise a REJECTED task's branch is never merged, so every later dispatch on its path is pointed at rejected bytes (row `[PREP, REJ]`). The note's own reason ("its branch holds the newest bytes") is false in both. Proposed: note only when the latest closer of the path overall is not in main, and leave rejected tasks out. Fits the spec as written; listed so the Lead decides in this round.

## Seam and class notes
- Open-task hold unchanged: refusal text, door, exit 1 and no prepare line are byte-identical to the base (probes a1, a2, f run against both trees; base control output identical for a1, a2, b).
- held_by and clash_of untouched; the note prints from inside judge_held, after check() and the `held owns:` line, so it also prints when check() refuses for another reason (exit 1); harmless, no finding.
- ARCHITECTURE: the diff touches the B18 (e) / B14 rule 6 hold; producer (journal prepare/close lines) and reader (collect) walked both ways with probes; no second reader or writer added. VARIETY: F1 is the one unknown that still stops a stage.
- ONE ROAD: no language, project or case branch; n/a.
- DUPLICATION AND CONSISTENCY: none found: grep of `last written by|closed, not in main|stays held until` over forge (py, md, outside specs) hits only the two files under review.
- CODE QUALITY: no function over 60 lines or 3 levels; `print(note) if note else None` is an expression used as a statement (style only, no finding).
- Hygiene: CRLF kept in both files (`file` output below).
- Rule-file prose about the closed hold (B14 rule 6, card B18) is out of this review (non-goal; the Lead edits it).

## Probes
probe (mutation): none -- no runner with `--root` exists in forge 2 (tool: none yet); behaviour probes below, scratch roots under scratchpad/t-9174-c1, dispatch.main with `--root`, the test file's own helpers (lines, git, BASE). `git status --porcelain` empty before and after.
- (a) open holds: a1 `[P2]` -> exit=1, prepare_written=False, `held: forge/tools/x.py by t-2 (open) -- return or accept t-2 if it is dead or done (B14 rule 6), or narrow your owns`; a2 `[P2, P3, A2]`, w/t-2 ahead -> exit=1, `held: forge/tools/x.py by t-3 (open) -- ...`, note_lines=[]; a3 `[P2, A2, P3]` -> same refusal by t-3, no note. Base tree: identical text and exit for a1, a2.
- (b) open t-3 owns "forge/tools" (a string) -> exit=1, `held owns not judged: journal incomplete`, no prepare line. (b2) same then closed -> exit=0, no note, prepare written.
- (c) `[P2, R2, P2]` -> exit=1, `held: forge/tools/x.py by t-2 (open) -- ...`. (c2) retry with narrower owns v.md -> exit=0 and the note by t-2 (its earlier owns stay noted).
- (d) `[P2, P3, A2, A3]` both ahead -> `note: forge/tools/x.py was last written by t-3 (closed, not in main): cut your worktree from w/t-3`; (d2) `[P2, P3, A3, A2]` -> names t-2.
- (e) two covered paths x.py, y.py -> duties_line=15, note_lines=[18], exactly one note, after the header.
- (f) refused `new` -> journal_lines 2->2, prepare_written=False.
- (g) `[P2, A2]` w/t-2 ahead -> exit=0, journal_lines 3->4, note line 17, prepare line `"task": "t-9", "event": "prepare"` written. Base control: exit=1 `held: ... (closed, not in main) -- ...`.
- (h) h1 branch in main -> exit=0, no note; h2 no branch -> exit=0, no note; h3 trunk `master` -> exit=1 `held owns not judged: git failed: fatal: bad revision '^refs/heads/main'` (F1); h4 t-2 ahead + t-3 merged later -> note names t-2 (F4).

## Trail
- Read: dispatch d-crit-9174.txt lines 1-17; spec d-hold-open.txt lines 1-19; `git diff 35de7bd 4ce9ee2`; forge/tools/dispatch.py lines 265-454; forge/tests/test_dispatch_paths.py lines 1-66, 96-114; grep of forge/tests/test_token_tools.py (BASE, seeded, put).
- `python -B scratchpad/t-9174-c1/probe.py` (worktree) and `probe_base.py` (base tree from `git archive 35de7bd forge`), outputs above.
- Red-before: base tree + new test file: `6 failed, 17 passed in 15.56s`.
- Net lines: `git diff 35de7bd 4ce9ee2 -- forge/tools/dispatch.py` counted nonblank: `added 12 removed 7 net 5`.
- Backslash: added lines holding `\`: `0`.
- `file`: dispatch.py "with CRLF line terminators"; test_dispatch_paths.py "with CRLF line terminators".
- Control re-run: `python -B -m pytest forge/tests/test_dispatch_paths.py -q` -> `23 passed in 20.26s`.
