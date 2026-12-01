# Re-review of card B18 fix round on w/t-9118 (`git diff 571e969 26c8d38`)

verdict: blocker -- 1 blocking finding (N1); failure_class: capability (N1: the F7 change in dispatch.py collect() lets a re-prepare with no owns free a path that a closed task with an unmerged branch holds; the card's direction is "an unknown never reads as free")

## Verdict lines

- F1: fixed -- dispatch.py entry()/judge(); replayed the seven spec files (s-b19, s-2123l, s-b18c, s-b18j, s-b18d, s-b18seam, s-2126j) through header()+check() of the branch: all exit 0, 0 `given missing`; the shapes `<path> -- the frame` (first word) and a wholly backticked entry pass; new findings on the same surface: N2 (regression), N3, N4
- F2 (i): fixed -- fixture: builder prepare, a broken dispatch line, return; accept with no `--run` -> exit 2 `--run is required: journal incomplete: unparsable line 2 in o.jsonl`, nothing written
- F2 (ii): fixed -- fixture: one builder prepare, no dispatch; accept with no `--run` -> exit 2 `--run is required: a builder ...`
- F2 (iii): fixed -- fixture: builder prepare, dispatch `h` (no role), return, critic prepare, dispatch `role:critic h`, return; accept with no `--run` -> exit 2; the reject count side is the row test_reject_cause_and_builder_reject_count (t-7)
- F3: fixed -- re-measured by crap_ratchet.own on the head: journal.py vet_fields 13, write 13, scan 12, witness 10, prep_line 4, vet_b18 7, extra_fields 3; dispatch.py judge 14, collect 11, judge_held 9, prepared 10, reach 7, held_by 4, owns_forms 8, clash_of 3 (problems 17 is untouched by the diff and below main's 19)
- F4: fixed -- fixture: a `--run` that itself runs journal.py `--event refuse` for t-9 (20 s cap): exit 0 in 1.4 s, the refuse line in s2.jsonl, the witness line in s1.jsonl
- F5: fixed -- dod_command(`tests green: `pytest x` and more`) -> `pytest x`; row test_accept_witness (`tests green: `echo x``, `!differs`)
- F6: fixed -- card (e) word `closed, not in main` (d2373b9), code and two rows (accept, reject)
- F7: fixed as written (the line `held owns: <n> open dispatches carry no owns`, row test_no_owns_line), but the change to collect() broke the closed group: N1
- F8: fixed -- module docstring names (d), (e), (f)
- F9: left -- work-list record L-61 (executor: the Lead dispatches a builder after B18 and W-211 land), present in forge/worklist.yaml of the main checkout
- F10: not fixed -- test_dispatch_paths.py still holds more than one parameterised table (now three: test_held_owns, test_given_through_new, test_no_owns_line) and runs 11.67 s (budget 10 s): N6
- F11: fixed -- row `(10, 81, 50, 0, [... "largest t-81 from journal"])`
- F12: fixed in code (`stdin=subprocess.DEVNULL`; the tail has no CR) -- fixture: run `print('a\r'); print('b')` stores tail `'a\nb'`; a run that reads stdin with the parent's stdin an open pipe reads 0 bytes and returns; the row for stdin is missing: N5
- deviation (late accept on an incomplete journal exits 2 `--run is required: journal incomplete`): fit -- an unparsable line can be the task's builder dispatch, so the journal cannot prove "no builder"; the door is `--run`, not a person; a critic-only task beside a broken line of another task is refused the same way (fixture `i-broken-other-task-critic-only`), which is the card's direction, not a block without a door
- m5 (stdin DEVNULL dropped): a cheap row exists -- N5 (scratch t-9118-5/test_m5.py: green 0.72 s on the head, the m5 mutant killed by its 10 s timeout)
- TESTS (Q5): fit_with_fixes -- N4 (my mutant x1 survives), N5, N6; expected values cite card (d), (e), K4 and the t-9118 findings
- DUPLICATION AND CONSISTENCY: fit -- none found: grepped `entry(`, `judge(`, `held_by`, `collect` over forge/*.py (one caller each, problems() and reach() share entry(); no second tokenizer; refusal texts and rel_owns reused); owns_forms/clash_of/extra_fields/vet_b18/prep_line are moves, not copies
- CODE QUALITY: fit -- all touched functions at or under 15, none over 60 lines or 3 nesting levels
- ONE ROAD: fit -- none found: no language, project or runner name in the diff
- VARIETY: blocker -- N1: a path of a closed task whose branch is not in main reads as free after a no-owns re-prepare and close
- ARCHITECTURE: fit -- both commits name AR-9, AR-14, AR-20; the witness stays one writer (journal.write); held owns producer (prepare owns) and reader (collect) walked both ways: N1 is the reader dropping producer data
- hygiene: fit -- the four files are i/lf w/crlf as on main (`git ls-files --eol`)
- class completeness: walked the given-entry axis (wholly backticked, first word a path, backticked path then prose, trailing punctuation, spaced existing path, URL, ` (new)`) over all 51 stored spec files; the role-of-a-window axis (broken line, prepare with no dispatch, later critic prepare, two prepares, reject between prepare and dispatch, empty journal); the held axis (open, closed by accept or reject, re-prepared then closed with and without owns); the 10^5-line journal; the note at 300/301
- similar: the builders name no similar code; the extractions are honest moves; no missed reuse found
- friction: no `--root` mutant runner in forge 2; the byte-copy runner t-9118-3/mut.py was used on a `git archive` copy (t-9118-5/M), never on the worktree

## Findings

N1 (blocks merge). forge/tools/dispatch.py collect(): `closed[t] = live.pop(t)` overwrites the task's earlier closed owns. Before the round a prepare with no `owns` was skipped; now (F7) it enters `live` as `[]`. Input (pure call, both versions): prepare t-2 owns `forge/x.py`; accept t-2; prepare t-2 role critic, no owns; reject t-2; a new dispatch owning `forge/x.py`, w/t-2 not in main. 571e969 held_by -> `held: forge/x.py by t-2 (accepted, not in main) ...`; 26c8d38 collect -> `({}, {'t-2': []})`, nothing held: two writers on one path. Sibling in the same line, older than the round: a re-prepare WITH owns (`v.md`) then a close also drops `forge/x.py` (None in both versions). Smallest fix: `closed[t] = closed.get(t, []) + live.pop(t)`; one row in test_held_owns: `[PREP, ACC, ("t-2", "prepare", {}), ("t-2", "reject", {})]`, branch ahead -> `by t-2 (closed, not in main)`.

N2 (fix before merge). dispatch.py entry()/judge(): card (d) reads an entry "as its backticked text when backticked"; a given `` `<path>` -- prose `` now judges its first word WITH the backticks. Input: given `` `C:/QAFactory/forge2-wt/t-9118/forge/tools/journal.py` -- the writer `` (the file exists) -> `given missing: `C:/.../journal.py` -- write the absolute path ...`; through `new` the same (the outer pair is stripped, the inner kept). At 571e969 TICKS.search took the span. 0 of 51 stored spec files carry the shape. Fix: in judge(), when the whole text does not exist and it opens with a backticked span, the span's inner text is the candidate, else the first word; one row in test_given_through_new.

N3 (fix before merge). Same surface, older than the round, in F1's class: the first word keeps trailing punctuation. Input: given `factory/data/secret-patterns.yaml; factory/RULES.md; card C1-5` -> `given missing: factory/data/secret-patterns.yaml;` while the file exists; the door "write the absolute path" cannot help. 3 of 51 stored spec files are refused only for this (s-2119h `;`, s-2119i `,`, s-2122h `,`). The card is silent on punctuation; the safe way keeps the path checked: strip trailing `,;:` from the candidate word; one row.

N4 (fix before merge, tests). Mutant x1 (judge: always the first word, the whole-text-exists branch dropped) survives the narrow rows. The branch is load-bearing: `new --given "<root>/a b/spec.md"` passes on the head and is refused `given missing: <root>/a` under x1. Fix: one row in test_given_through_new with a spaced existing path.

N5 (fix before merge, tests). m5 has a cheap row: accept with `--run "<py> -c \"import sys; sys.stdin.read()\""` launched by Popen with `stdin=PIPE` left open, `wait(timeout=10)`, exit 0 (scratch t-9118-5/test_m5.py; 0.72 s green; m5 killed by the timeout). Add it beside test_accept_witness.

N6 (fix before merge, tests; F10 not fixed). test_dispatch_paths.py holds three parameterised tables, 11.67 s (budget 10 s). test_given_through_new (4 rows) and test_no_owns_line (2 rows) build the same world as test_held_owns (journal lines + `new`): fold them in as rows (`extra=["--given", ...]`, the no-owns line as `word`).

## Seam and class notes

entry() has two callers, problems() (owns, whole text) and judge(); owns keep the whole text (the verdict's F1 fix; card (d) says first word for both): the refusal direction, no unknown passes. Scan edges read whole: empty journal (accept written as before), two builder prepares (refused), a reject between prepare and dispatch then a critic dispatch (the pending builder entry is popped, accept passes: correct, the builder never ran; the reject's role is None, not counted in (c)). 10^5 lines: load 0.40 s, scan 0.17 s, collect 0.04 s. Note 300 written, 301 refused.

## Mutants (byte copy t-9118-5/M = `git archive 26c8d38 forge`; control: 71 passed on the narrow -k set; restore sha equal after each: dispatch.py 7899c499, journal.py 37f5a61a)

- x1 judge whole-text branch dropped: survived, 48 passed (N4)
- x2 prep_line pending builder entry dropped: killed, test_accept_witness (F2 ii row)
- x3 entry() unwrap dropped: killed, test_given_through_new
- m5 re-run on my candidate row: first run invalid (control red, my row lacked `--by`); after the row was fixed, control green 0.72 s, mutant killed (TimeoutExpired)

## Spot-checks

- builder: "seven spec files replay with no given missing": reproduced (p1.py)
- builder complexity numbers: reproduced exactly
- positive control for N1: the old code holds (`held: forge/x.py by t-2`) on the same input
- test_dispatch_paths.py alone: `21 passed in 11.67s`

## Trail

Read: t-9118-b18-journal-dispatch.md; part9 B18 (d), (e); `git diff 571e969 26c8d38` (5 files); dispatch.py judge, check, problems, reach, related, in_main, collect, judge_held; journal.py load, builder_rejects, dod_command; crap_ratchet.py own; worklist L-61. Ran (scratchpad t-9118-5): p1.py (51 spec files), p2.py (journal fixtures in w/), the N1 old-vs-new call, the 10^5 timing, mut.py x1-x3 and m5, test_m5.py, pytest test_dispatch_paths.py.
