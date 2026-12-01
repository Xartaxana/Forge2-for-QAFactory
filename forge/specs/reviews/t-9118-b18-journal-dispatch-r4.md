# Re-review of card B18 fix round 4 on w/t-9118 (`git diff 06048cb 6bf4159`)

verdict: blocker -- 1 blocking finding (N9); 1 fix before merge (N10); 2 work list (W1, W2); N7, N8 fixed; failure_class: capability

## Verdict lines

- N7: fixed -- dispatch.py candidate() word branch (`.lstrip("`([")`, `.rstrip("`.,;:)]")`). Replayed through judge() of `git archive 6bf4159` (scratch t-9118-8/c4/edges.py, every file under a temp root): `` `<root>/x/y.py` and `z` `` ok; `(<root>/spec.md)` ok; `[<root>/spec.md]` ok; `<root>/spec.md. Then` ok (the dot is cut by the code now, not by Win32); `<root>/spec.md, more` / `; more` / `: the frame` / `) more` / `] more` all ok; `(<root>/no/s.md)` -> `given missing: <root>/no/s.md`
- N8: fixed -- `<root>/no/x.md heading `### B18`` -> `given missing: <root>/no/x.md` (also the new fourth BAD line); `see `<root>/spec.md`` and `see `<root>/no/x.md`` -> `not a path, not checked` (a span not at the start is prose, never the candidate)
- the cut (path::symbol, path#anchor): not fixed -- the cut turns a missing file into a pass when its prefix is an existing directory: N9 (edge (a) broken)
- edge (a) INVARIANT: broken. `<root>/no/y.py::f the reader` -> `given missing: <root>/no/y.py`; `<root>/no/y.md#heading` -> `given missing: <root>/no/y.md`; `` `<root>/no/y.py::f` -- prose `` -> `given missing: <root>/no/y.py`; `<root>/x/none.py::f` -> `given missing: <root>/x/none.py` -- but `<root>/x/dir#gone.md`, `<root>/x/dir/#gone.md`, `<root>/x/dir::f -- prose`, `<root>/x/#gone.md` and `<root>/x/::f` -> `ok` while no such file exists (t-9118-8/c4/dirpass.py, edges.py): N9
- edge (b): holds. `<root>/h#a.md` (existing) -> ok through the whole-text branch; `<root>/x/q#r.md` (existing) -> ok. `::` inside a file name cannot be made on NTFS (the colon is the stream separator); not replayed. With prose after it, `<root>/h#a.md -- prose` -> `given missing: <root>/h` while the file exists: W1
- edge (c): holds. `<root>/x/y.py::f` ok, `<root>/x/y.py#L3` ok (`<root>` is `C:/...`, the drive colon kept); `<root>/x/none.py::f` -> `given missing: <root>/x/none.py`
- edge (d): holds. `#heading`, `::entry`, `` `#heading` -- prose ``, `` `::entry` ``, `#`, `::`, `#heading in <root>/no/z.md` -> each `not a path, not checked` (empty candidate, no slash, never os.path.join(root, "") judged)
- edge (e): holds. `issue#12` and `C# code` -> `not a path, not checked`; `https://example.org/a#b` -> note (`://`); `github.com/o/r#readme` -> `given missing: github.com/o/r` (refused at 06048cb too, the door says prose without a slash); `x/y.py#f` (relative, exists) -> ok
- edge (f): agree on the prescribed forms. `<root>/x/y.py::f the reader` and `` `<root>/x/y.py::f` the reader `` -> ok both; the missing pair -> `given missing: <root>/no/y.py` both; `path#h x` both ok. They disagree on brackets: `(<root>/spec.md) x` ok, `` `(<root>/spec.md)` x `` -> `given missing: (<root>/spec.md)`: W2
- time: my three runs of test_dispatch_paths.py in the worktree: 8.18 s, 8.42 s, 8.52 s (limit 10 s); control in the scratch copy 9.01 s
- TESTS (Q5): fit_with_fixes -- N10: my r1, r2, r3 survive; the builder's k1, n1, n2, c1 not re-run (cap of 3 is mine); expected values cite N7, N8 and refs.py words_of; entries added to existing rows, no new row, no duplicate
- DUPLICATION AND CONSISTENCY: fit_with_fixes -- the cut copies refs.py words_of (`re.split(r"::|#", x)[0]`) in two branches of candidate(); the strip sets now match words_of plus `` ` `` `(` `[` `]`. The span branch keeps the narrow set (W2). The directory-prefix acceptance has a twin in refs.py Judge.word (`any(r.startswith(f + "/") ...)`): `forge/tools#x` in a backticked token passes refs check -- an analog outside this node's owns, file forge/tools/refs.py, for the Lead to route
- CODE QUALITY: fit_with_fixes -- candidate() is one return over a backslash continuation with the cut written twice (`re.split(r"::|#", ...)[0]` in both arms); cut once (`w = m.group(0)[1:-1] if m else first word; return cut(w)...`) when N9 is fixed, fix before merge with N9, dispatch.py candidate()
- ONE ROAD: fit -- none found: no language, project or runner name in the diff
- VARIETY: blocker -- N9: on a given whose cut prefix is a directory the check reads pass, not refusal
- ARCHITECTURE: fit -- given producer (header / `new --given`) and reader (judge) unchanged in shape; no AR-n touched beyond those the card's earlier commits name
- hygiene: fit -- `git diff --stat` 2 files; CRLF unchanged (no whole-file rewrite in the diff)
- class completeness: the cut walked on missing file / missing dir prefix / existing dir prefix / empty prefix / drive / relative / URL / prose word / both branches; the strip walked on `` ` `` `(` `[` `.` `,` `;` `:` `)` `]` in the word branch and `(` `.` `#` `::` in the span branch; N9's neighbour in refs.py named above
- probe: r1, r2, r3 survived (N10); control `21 passed`; restore sha fd81cb00 equal after each
- similar: refs.py words_of (the cut source) and Judge.word (the same directory-prefix acceptance)
- friction: no `--root` mutant runner in forge 2; my byte-copy runner t-9118-8/c4/mut.py ran on `git archive 6bf4159`, never on the worktree

## Findings

N9 (blocks merge). dispatch.py candidate()/judge(): a cut never may turn a missing path into a pass, and it does. Input: given `<root>/x/dir#gone.md` with `<root>/x/dir` a directory and no file `dir#gone.md` -> head `ok`, exit 0; at 06048cb (positive control, same script on `git archive 06048cb`) -> `given missing: <root>/x/dir#gone.md`. The same for `<root>/x/dir/#gone.md`, `<root>/x/dir::f -- prose`, and in the test world `@/#gone.md` (the root itself is the prefix). A regression of this diff: judge() checks os.path.exists on the cut prefix, and a symbol or anchor names a place in a FILE, never in a directory. Smallest fix: when the cut removed a `::` or `#` tail, the prefix must be os.path.isfile, else the given is missing (naming the prefix or the whole word); one BAD entry `@/#gone.md` (or `@/x#gone.md` beside an existing folder) in the existing row.

N10 (fix before merge, tests). Three mutants of the fix diff survive all 21 rows: r1 `.lstrip("`([")` -> `.lstrip("`(")`, r2 `.rstrip("`.,;:)]")` -> `.rstrip("`.,;:)")`, r3 the word-branch `re.split(r"::|#", ...)` -> `re.split(r"::", ...)`. None is equivalent: under r1/r2 `[<root>/spec.md]` is refused while the file exists; under r3 `<root>/spec.md#h x` is refused -- the path#anchor form the Lead's note names. Fix: GOOD entries `[@/spec.md]` and `@/spec.md#h x`.

W1 (work list). A given whose existing file name holds `#`, followed by prose: `<root>/h#a.md -- prose` -> `given missing: <root>/h`. A false refusal, the safe direction; no live spec holds such a name.

W2 (work list). The span branch strips only `,;:`: `` `(<root>/spec.md)` x `` -> `given missing` while `(<root>/spec.md) x` passes. A false refusal; no live spec writes brackets inside the span.

## Seam and class notes

candidate() stays reached only from judge() for givens; owns keep the whole text. The N9 fix belongs in judge()/candidate() of dispatch.py; refs.py Judge.word's directory acceptance (`forge/tools#x`) is the same class in another node's file.

## Mutants (t-9118-8/c4/new = `git archive 6bf4159 forge`; dispatch.py sha256 fd81cb00 equal to the worktree's; control `21 passed in 9.01s`)

- r1 lstrip without `[`: survived, 21 passed; restore ok fd81cb00
- r2 rstrip without `]`: survived, 21 passed; restore ok fd81cb00
- r3 word-branch cut without `#`: survived, 21 passed; restore ok fd81cb00

## Spot-checks

- builder "21 passed in 8.42s": reproduced (8.18-8.52 s)
- builder "k1, n1, n2, c1 killed": not re-run (my 3 mutants spent on r1-r3); c1 (cut dropped) is consistent with the `::` entries in GOOD/BAD
- builder "75 spec files, ten given missing all really absent": not re-run; N9 is a false pass, which a replay counting refusals cannot show

## Trail

Read: r3 verdict; `git diff 06048cb 6bf4159`; dispatch.py entry, reach, candidate, judge; refs.py words_of, Judge.word, path_like; COORDINATOR.md Dispatch form (`path::symbol`). Ran (scratch t-9118-8/c4): edges.py on new (47 inputs), dirpass.py on new and on old (`git archive 06048cb`), mut.py r1-r3; pytest test_dispatch_paths.py x3 in the worktree; `git status --porcelain` empty before.
