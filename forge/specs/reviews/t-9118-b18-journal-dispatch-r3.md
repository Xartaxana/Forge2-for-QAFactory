# Re-review of card B18 fix round 3 on w/t-9118 (`git diff 3aae2f8 7c6fa8f`)

verdict: fit_with_fixes -- 0 blocking findings; 2 fix before merge (N7, N8); N1-N6 fixed

## Verdict lines

- N1: fixed -- dispatch.py collect() keeps a task's earlier closed owns. Replayed in-process on `git archive 7c6fa8f` (t-9118-7/p1.py, real git repos, `new` through dispatch.main): prep(owns x), accept, prep(no owns), reject, w/t-2 ahead -> `held: x/f.py by t-2 (closed, not in main)`; the same with three prepares (prep(), accept added) -> held; closed twice (prep x, accept, accept) -> held; prep x, reject, prep y, accept, accept -> x held and y held; the first input with w/t-2 at main -> exit 0, free; closed then re-prepared bare and still open -> x held plus `held owns: 1 open dispatches carry no owns`; at main -> free. Positive control at 3aae2f8 (same script): the first, the three-prepare and the x-of-two-closes inputs exit 0, nothing held (the r2 defect reproduces on the old code)
- N2: fixed -- dispatch.py candidate(): `` `<root>/spec.md` -- prose `` passes through `new`; `` `<root>/no/n2.md` -- prose `` -> `given missing: <root>/no/n2.md` (ticks gone). The whole-text branch is still tried first (judge(); `<root>/a b/spec.md` passes). Own edges: `` `### B18` in <root>/spec.md `` -> `not a path, not checked` (the leading span is no path; the prose path is not looked for: the card's first-word rule, as at 3aae2f8); an empty span `` `` <root>/spec.md `` -> note (TICKS needs one character; the first word is two ticks); a given of punctuation only `,;:` -> note; new finding on the same surface: N7 (a), N8
- N3: fixed -- `<root>/spec.md; <root>/spec.md; card C1-5` and `<root>/spec.md,` pass; `<root>/no/n3.md;:` -> `given missing: <root>/no/n3.md`; drive form `C:/...` keeps its colon (`<root>/spec.md: the frame` passes, `<root>` is `C:/...`). Own edges: a first word ending in `.` passes here only because Win32 drops a trailing dot (`<root>/spec.md.` exists for os.path.exists on this host); `<root>/spec.md) more` and `(<root>/spec.md)` -> `given missing` while the file exists: N7 (b), (c)
- N4: fixed -- row `@/a b/spec.md` in GOOD; the builder's m4 (whole-text branch dropped) killed; my trace agrees (candidate `<root>/a` does not exist -> code 1, row expects 0)
- N5: fixed -- test_token_tools.py test_accept_run_reads_no_stdin (Popen, stdin an open pipe, wait 10 s); the builder's m5 killed by the timeout. Not re-run (73 s file; the row alone was measured green in r2 at 0.72 s with the same shape, scratch t-9118-5/test_m5.py)
- N6: fixed -- test_dispatch_paths.py holds one parameterised table (test_held_owns, 21 rows) plus test_duties. Row sets compared by expected strings: all 13 old test_held_owns rows present (the reject row now via `REJ`, same tuple); test_given_through_new's three `ok` givens are GOOD entries, its refusal `given missing: @/no/spec.md -- <door>` is the first BAD line; test_no_owns_line: the two-bare row is a row with the exact line, the `[PREP]` side is asserted on every row by `out.count("carry no owns") == ("carry no owns" in word)`; test_held_owns_no_journal's `held owns: no journal` with exit 0 is in test_duties (fresh(), a subprocess). Nothing dropped; the BAD row is stricter (three lines, consecutive)
- deviation 1 (in-process dispatch.main, module fixture copying one .git per row): fit -- argv is the same list the subprocess got (`--root` first, BASE, `--given` replaced as argparse does in both); main() returns the code, no sys.exit below `__main__` and no stderr print in dispatch.py or journal.py (grepped `stderr|sys.exit|os._exit|cache|global`: only `__main__` exits and git_text's captured stderr), so capsys.out holds every line a row asserts; cwd is unused (`--root` given); FORGE_SESSION cannot reach (`--session s1`); no module-level state in either module. The fixture never lets a row touch a cached repo: each cached shape is mutated once at creation and only copied after, each row writes its own tmp_path; the `{}` shape (`branch -D w/t-2`) equals the old `repo()` with no branch, `trunk` equals `main="trunk", branch="ahead"`. The process road stays in test_duties and test_token_tools
- deviation 2 (test_held_owns_no_journal folded into test_duties): fit -- the assertion and its exit code are kept, one python start fewer
- test-line count (+25 net test against +8 code): stands -- +10 net in test_dispatch_paths.py is 5 N1 rows, GOOD/BAD (7 + 3 entries in 2 rows for N2-N4), the 17-line fixture the 10 s needs; +15 is the N5 row, which needs Popen with an open stdin and cannot be a row of test_accept_witness. No row is a duplicate: the `V` x.py row guards the re-prepare-with-owns sibling (r2), the bare row the no-owns case; k2 kills only the `V` v.md row, m1 kills the bare and `V` x.py rows
- time: my runs of test_dispatch_paths.py in the worktree: 11.27 s, 12.08 s, 13.58 s, then later 8.88 s, 9.39 s, 10.68 s. Side by side under the same load (git archive copies): old 19.81 s / 24.16 s, new 15.27 s / 13.25 s. The host was loaded; the fold cut the file by about a third, the builder's ~7 s is not reproduced here and the 10 s holds only on a quiet host. Not a finding (CI time is the canon); the margin is thin, and N7/N8 add entries to existing rows, not rows
- TESTS (Q5): fit_with_fixes -- N8 (my k1 survives); expected values cite card (d), (e), K4, K5 and t-9118 N1-N4; one world per row, one table
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- candidate() is a second path-word cutter beside refs.py words_of() (`.rstrip(".,;:)")`): same job, a narrower set (`,;:`). Reuse across modules is not asked; the set should match: N7 (b), (c). Grepped `rstrip(` and `strip("`")` over forge/tools/*.py (positive control: the hits in crap_ratchet.py, journal.py, refs.py, dispatch.py related())
- CODE QUALITY: fit -- candidate() 3 lines, collect() unchanged in shape; the builder's complexity numbers not re-measured (judge 13, collect 11, candidate 3 are plausible from the diff: one call replaced, one expression changed)
- ONE ROAD: fit -- none found: no language, project or runner name in the diff
- VARIETY: fit -- N1 closes the r2 hole (a closed task's path reads as free); every unknown in the diff reads toward refusal (N7's shapes are false refusals, never a pass)
- ARCHITECTURE: fit -- held owns producer (prepare owns) and reader (collect) walked both ways (p1.py, with the 3aae2f8 control); the commit names its invariant in prose and `axes: not a mechanism`; AR-9, AR-14, AR-20 named by the earlier commits of the card, no new invariant touched
- hygiene: fit -- the three files i/lf w/crlf (`git ls-files --eol`)
- class completeness: the given-entry axis walked whole (leading span, span not at the start, empty span, two spans in a hand-written header, trailing `,;:.)`, leading `(`, drive colon, punctuation only, spaced existing path, the whole-text branch); the held axis (re-prepare bare, with owns, three prepares, double close, open after close, merged); 66 stored spec files replayed through header()+check() of the head (t-9118-5/p1.py over the scratch s-*.json): 9 `given missing`, all genuinely absent files (carry.py, price.py, test_irreversible.py), none from punctuation or ticks
- probe: k1 survived (N8), k2 killed, k3 killed; control green; restore sha equal after each
- similar: the builder names none; refs.py words_of() is the near twin (N7)
- friction: no `--root` mutant runner in forge 2; my byte-copy runner t-9118-7/mut.py ran on a `git archive 7c6fa8f` copy, never on the worktree

## Findings

N7 (fix before merge). dispatch.py candidate() and entry(): N2/N3's class is fixed for the shapes named, not whole. (a) A hand-written header read by `check`: given `` `<root>/x/y` and `z` `` with x/y existing -> `given missing: <root>/x/y`` -- entry() strips the first and last tick as if one wrapping pair, candidate() then takes the first word with its trailing tick (the same at 3aae2f8: not a regression; through `new` the shape passes). (b) `(<root>/spec.md)` and `<root>/spec.md) more` -> `given missing` while the file exists. (c) `<root>/spec.md. Then` passes on Windows only through the Win32 trailing-dot rule; on a POSIX host it is refused (estimate, not verified: no POSIX host here). All are false refusals (the safe direction), 0 of 66 stored spec files. Smallest fix: the first word loses its surrounding backticks and brackets and the trailing `.,;:)` of refs.py words_of(); one GOOD entry per shape (a), (b), (c) in the existing row.

N8 (fix before merge, tests). Mutant k1 (candidate(): `TICKS.match` -> `TICKS.search`) survives all 21 rows. It is not equivalent: given `<root>/no/x.md heading `### B18`` -> head `given missing: <root>/no/x.md`; under k1 `not a path, not checked` and exit 0 -- a missing path passes (t-9118-7/p2.py). Fix: that entry as a fourth BAD line (`given missing: @/no/x.md`).

## Seam and class notes

candidate() is reached only from judge() for givens; owns keep the whole text (r2). collect()'s merge means a task's closed list only grows: a task merged, then re-opened on a new w/t-2 that is ahead, holds its old paths too -- over-holding, the safe direction, the card's per-task branch rule.

## Mutants (on t-9118-7/new = `git archive 7c6fa8f forge`; dispatch.py sha256 a84dccf2 equal to the worktree's; control `21 passed`)

- k1 `m = TICKS.match(t)` -> `TICKS.search(t)`: survived, 21 passed (N8); restore ok a84dccf2
- k2 `closed[t] = closed.get(t, []) + live.pop(t)` -> `closed.setdefault(t, live.pop(t))`: killed, test_held_owns `V` v.md row; restore ok
- k3 `.rstrip(",;:")` -> `.rstrip(",;")`: killed, the BAD row (n3.md;: kept); restore ok

## Spot-checks

- builder "N1 fixed": reproduced, with the old code as positive control
- builder "ten spec files, none given missing": widened to 66 files; no false refusal
- builder "7 s": not reproduced on this host (8.88-13.58 s), see time
- builder m1-m5 killed: not re-run (cap); m4 and m1 traced against the rows, k2/k3 cover the same lines

## Trail

Read: r2 verdict; part9 B18 (d), K4, K5; TESTING.md (10 s line); `git diff 3aae2f8 7c6fa8f` (3 files); dispatch.py entry, problems, reach, candidate, judge, collect, judge_held, held_by, clash_of, prepared, main; refs.py words_of; test_token_tools.py run, seeded, put, BASE, new; t-9118-6/mut.py. Ran (scratchpad t-9118-7): pytest test_dispatch_paths.py x6 in the worktree, old/new copies x2 each, `--durations=8`; p1.py on new and old copies; p2.py; t-9118-5/p1.py over 66 spec files (r51.txt); mut.py k1-k3; `git status --porcelain` empty before and after.
