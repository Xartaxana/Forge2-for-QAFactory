# t-9118 B18 journal dispatch -- critic review r5 (re-review of fix fb3a43b against r4)

verdict: blocker -- 1 blocking finding (N11); 1 work list (W3); N9, N10, W1, W2 and the cut-once line fixed; failure_class: capability

- N9: fixed -- dispatch.py judge() (`os.path.exists(w) or os.path.isfile(c)`). Replayed through judge() of `git archive fb3a43b` and `35acee1` (scratch t-9118-10/edges.py, one temp root with folder `x/dir`): `<root>/x/dir#gone.md`, `<root>/x/dir/#gone.md`, `<root>/x/dir::f -- prose`, `<root>/#gone.md`, `<root>/x/::f`, `` `<root>/x/dir#gone.md` -- prose `` -> old `ok`, new `given missing: <uncut word>` each (e.g. `given missing: <root>/x/dir::f`). Other side of the line (reading (2), the uncut word through exists): `<root>/x/dir#v` and `<root>/x/dir#v -- prose` with a real folder `dir#v` -> ok both (it exists: no false pass); `<root>/x/dir. Then`, `<root>/x/dir:: x` -> ok old and new (an existing folder behind trailing punctuation, unchanged); `<root>/x/f#d/ x` with folder `f#d` -> old missing, new ok (true); `<root>/x/dir# x` -> old ok, new `given missing` (safe). No input found where reading (2) accepts what was missing.
- N10: fixed -- test_dispatch_paths.py GOOD `[@/spec.md]`, `@/spec.md#h x`; replay `[<root>/spec.md]` and `<root>/spec.md#h x` -> ok old and new; the builder's r1-r3 kills not re-run (the Lead's mechanical layer).
- W1: fixed -- `<root>/h#a.md -- prose` and `<root>/x/q#r.md the reader` -> old `given missing: <root>/h` / `<root>/x/q`, new ok; row `@/d/h#a.md -- prose` in GOOD.
- W2: fixed -- `` `(<root>/spec.md)` x `` and `` `[<root>/spec.md]` x `` -> old `given missing: (<root>/spec.md)` / `[...]`, new ok; `` `[<root>/no/s.md]` x `` -> new `given missing: <root>/no/s.md` (brackets gone from the name).
- cut once: fixed -- dispatch.py candidate(): one `re.split(r"::|#", w)[0]` over one strip `w = (span or first word).lstrip("`([").rstrip("`.,;:)]")`.
- disagreement (path-likeness reads the cut c, existence reads w and c): slash only after the cut -- `spec.md#a/b`, `x::a/b`, `nospec.md#a/b`, `` `nospec.md#a/b` x `` -> `not a path, not checked` old and new alike (the path is a bare relative name; unchanged, not a regression of this diff). The URL test is the one reading that moved to w, and it disagrees: N11.
- TESTS (Q5): fit -- three mutants of mine killed (below); N9 rows `@/#gone.md`, `@/d#gone.md`, `@/d::f -- prose` beside the folder `d` made by the W1 file; entries added to existing rows, no new row, no duplicate; the changed expectation `no/x.md::f` follows the r4 edge (a missing given is named by its uncut word). No row holds `://` after a cut (N11).
- DUPLICATION AND CONSISTENCY: fit -- the cut now written once in dispatch.py; the regex is still a copy of refs.py words_of (named in r4, routed to the refs.py branch); none found new: grepped `re.split(r"::|#"` over forge/tools (dispatch.py 1, refs.py 1).
- CODE QUALITY: fit -- candidate() 3 statements, judge() unchanged in shape (nesting 2); names `w` / `c` read as word / cut and the docstrings say so.
- VARIETY: blocker -- N11: an unknown value (a URL fragment after an anchor) turns a missing path into a note, exit 0.
- one road: fit -- no language or project branch; the reading is one for every given.
- time: note, not finding -- my three runs of the test file in the worktree: 13.25 s, 10.26 s, 8.36 s; the scratch control 8.88 s; machine: 20 claude.exe, 4 node_repl.exe, 2 node.exe, 3 python.exe running (tasklist). forge/TESTING.md: "A new test file runs in at most 10 seconds." The fix adds entries to existing rows only (21 rows before and after); the 8.3-8.9 s floor matches the Lead's runs; the over-10 s runs track load. CI's timing is the canon.
- class completeness: the readings walked on missing file / existing folder / folder with `#` in its name / file with `#` in its name / empty prefix / trailing punctuation before and after the cut / span and word branch / NTFS stream syntax (`spec.md:f`, `spec.md::$DATA`, `dir::$INDEX_ALLOCATION`: ok old and new, unchanged) / relative / URL before and after the cut; neighbour W3 found on the strip-then-cut order.
- probe: m1, m2, m3 killed; control `21 passed in 8.88s`; restore sha cc7d0f09 equal after each
- similar: refs.py words_of (the cut and the URL test read the same token there)
- friction: no mutation runner with `--root` in forge 2; a scratch script on a byte copy of `git archive fb3a43b` stood in

## Findings

N11 (blocks merge). dispatch.py judge(): the URL test now reads the uncut word `w` (`"://" in w`) where r4's code read the cut word. A missing absolute path whose anchor or symbol holds `://` becomes a note, exit 0. Input: given `<root>/no/x.md#see-https://e.org` (no `no/x.md`) -> new `not a path, not checked: <root>/no/x.md#see-https://e.org`; old (35acee1) `given missing: <root>/no/x.md`. The same for `<root>/no/x.md::http://e` and `` `<root>/no/x.md#u://v` x ``. A false pass the edge names (a missing path silently turned into a note) and a regression of this diff. No live spec holds it (the builder's 78-file replay differs in 0). Smallest fix: test `"://" in c` -- a real URL keeps `://` in its cut (`https://example.org/a#b` cuts to `https://example.org/a`, still a note); one BAD entry `@/no/x.md#u://v` in the existing row.

W3 (work list). The strip now runs before the cut, so a trailing `,;:` before the cut is no longer cut: `<root>/spec.md;#h` (file exists) -> old ok, new `given missing: <root>/spec.md;#h`. A false refusal, the safe direction, of a form no rule file prescribes; no live spec holds it (the 78-file replay). Fix when touched: strip `c` with the same trailing set.

## Seam and class notes

judge() stays the only reader of candidate(); owns keep the whole text. The `exists(w) or isfile(c)` pair is scoped to one word (w is c plus its cut tail), not a cross-match. refs.py Judge.word's directory acceptance stays the other branch's (r4).

## Spot-checks

- builder "78 spec files, files differing 0": not re-run; consistent with N11 and W3 (no live spec holds either input), and a replay counting refusals cannot show a note turned from a refusal unless notes are diffed.
- builder "mutants r1, r2, r3, n9, w1, w2 killed": not re-run (my cap spent on m1-m3, different places).
- the changed BAD expectation `given missing: @/no/x.md::f`: the r4 edge says a missing given is named by its uncut word; m1 (`% w` -> `% c`) is killed by exactly that row.
- negative "no row holds `://` after a cut": grep `://` in test_dispatch_paths.py; positive control: the same grep finds `://` in dispatch.py judge().

## Trail

- `git diff 35acee1 fb3a43b` (dispatch.py candidate()/judge(), test_dispatch_paths.py GOOD/BAD and the `d/h#a.md` file); r4 verdict items N9, N10, W1, W2, CODE QUALITY.
- `git archive 35acee1 forge` -> scratch t-9118-10/old, `git archive fb3a43b forge` -> t-9118-10/new; `python -B edges.py` (42 inputs, old and new side by side; DIFF lines as quoted above).
- `python -B -m pytest forge/tests/test_dispatch_paths.py -q -p no:cacheprovider` x3 in the worktree: `21 passed in 13.25s`, `21 passed in 10.26s`, `21 passed in 8.36s`; `git status --porcelain` empty before.
- `python -B mut.py` (scratch copy of new/, CRLF kept, byte copy in bak/): `control (0, '21 passed in 8.88s', [])`; m1 `% w` -> `% c` in the given-missing line: `killed 1 failed, 20 passed` (rows19, BAD); m2 `return w, re.split(...)[0]` -> `return w, w`: `killed 1 failed, 20 passed` (rows18, GOOD); m3 `os.path.exists(os.path.join(root, w)) or` -> `... c)) or`: `killed 2 failed, 19 passed` (rows18, rows19); each `restore ok cc7d0f09`.
- door.py (the `new` door on a temp root) exited 2 at `first issue: pass --seed-from` for old and new alike -- not used; the judge() replay is the evidence, judge() being what reach() calls per entry.

tier: critic (Opus 5.5); the decision to merge or route is the Lead's
