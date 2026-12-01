# t-9118 B18 journal dispatch -- critic review r6 (re-review of fix a10b055 against r5)

verdict: fit_with_fixes -- 0 blocking findings; 2 work list (W4, W5, by D-28: no live spec holds either input, neither is a false pass); N11 and W3 fixed

- N11: fixed -- dispatch.py judge() (`"://" in c`). Replayed through judge() of 35acee1 / fb6ddd3 / a10b055 (scratch t-9118-12/replay.py, temp root `@`): `@/no/x.md#see-https://e.org` -> `given missing: @/no/x.md` / `not a path, not checked` / `given missing: @/no/x.md#see-https://e.org`; `@/no/x.md::http://e` -> the same three; `` `@/no/x.md#u://v` then prose `` -> missing / note / `given missing: @/no/x.md#u://v`. So a10b055 names the uncut word, as the r4 edge asks. URL givens `https://e.org/page#frag`, `https://e.org/a::b`, `https://e.org/a#b://c`, `http://e.org/a::x://y`, `` `https://e.org/a#b` x `` -> note in all three. `#` before `://`: `htt#p://e.org/a` -> note in all three; `e.org/a#p://x` -> missing at 35acee1 and at a10b055 (note at fb6ddd3).
- W3: fixed -- candidate() `re.split(r"::|#", w)[0].rstrip(TAIL)`. `@/spec.md;#h`, `@/spec.md)#h` (file present) -> ok / missing / ok; `@/spec.md.#h` -> ok in all three (Windows drops the trailing dot, so `spec.md.` is a file at fb6ddd3 too). The N9 side holds: `@/x/dir;#gone.md`, `@/x/dir.::f`, `@/x/dir/.#gone.md`, `@/x/dir/;#gone.md` (`x/dir` a folder) -> ok at 35acee1, `given missing` at fb6ddd3 and at a10b055, never ok.
- two-strip order, walked one character at a time over TAIL `` `.,;:)] `` (11 forms per character, 77 inputs, in_walk.txt): from fb6ddd3 to a10b055, missing -> ok only on W3's forms (`@/spec.md<ch>#h`, `@/spec.md<ch>::f` for `` ` , ; ) ] ``; `.` and `:` were already ok). ok -> missing only on W4 (a file whose real name ends in a set character, then a cut). No missing -> note: `c` is a prefix of `w`, so `"://" in c` implies `"://" in w`, and fb6ddd3's test read `w`. The path test is unchanged.
- TESTS (Q5): fit_with_fixes -- the four new BAD entries and the GOOD `@/spec.md;#h` sit in the existing rows (no new row, no duplicate); expectations follow the r4 edge (uncut word named). m2 killed; m1 survived: W5.
- DUPLICATION AND CONSISTENCY: fit -- TAIL now names the one set both strips use (dispatch.py:45, :184, :185); none found new: grepped `rstrip(` and `.,;:)]` in forge/tools/*.py, hits dispatch.py (3, all TAIL or its docstring) and refs.py:333 (`re.split(r"::|#", x)[0].rstrip(".,;:)")`, the copy named in r4 and routed to the refs.py branch; dispatch.py now strips after the cut as refs.py does; the sets still differ by `` ` `` and `]`).
- CODE QUALITY: fit -- +4/-3, candidate() still 3 statements, judge() unchanged in shape; the name TAIL and its comment are true.
- VARIETY: fit -- an unknown text after a cut no longer turns a missing path into a note (N11); the open way out is a refusal (W4), not a pass.
- one road: fit -- no language or project branch; one reading for every given.
- architecture: AR-27 named in the commit; the reader (judge) and producer (candidate) both moved in one commit; no second reader.
- hygiene: CRLF in the worktree (dispatch.py 410/410, test 129/129), LF blobs as at fb6ddd3.
- class completeness: walked the URL test before and after the cut, `#` before `://`, the trailing set on the word, on the cut and after the cut, file vs folder before the cut, a file named with a set character, the span and the word branch. NTFS stream `@/x/dir:#g` -> ok in all three versions, the class r5 recorded as unchanged; not this diff.
- probe: m1 survived, m2 killed; control `21 passed in 9.71s` on `git archive a10b055` in scratch; restore sha 20b8a615 equal after each
- similar: refs.py:333 words_of (strips after the cut; set `.,;:)` without `` ` `` and `]`)
- friction: no mutation runner with `--root` in forge 2; a scratch script on a byte copy of `git archive a10b055` stood in

## Findings

W4 (work list). dispatch.py:185: the cut now loses the trailing set, so an existing file whose real name ends in a set character can no longer be reached through a cut. Input: file `x/f;` (also `f,`, `f)`, `f]`, `` f` ``), given `@/x/f;#h` -> fb6ddd3 ok, a10b055 `given missing: @/x/f;#h`. 35acee1 gave `given missing: @/x/f`, so a10b055 is back at the earlier answer. Also `` `@/x/f)#h` x ``: ok at 35acee1 and fb6ddd3, missing at a10b055. A false refusal (the safe way) of a form no rule file prescribes, and no live spec holds it (the builder's 86-file replay found 0 differences). Smallest fix: let the cut pass when `isfile(c)` holds before the strip or after it.

W5 (work list). test_dispatch_paths.py:41: the W3 row checks one character of the cut's set. Mutant m1 (`.rstrip(TAIL)` on the cut -> `.rstrip(";")`) survived: `@/spec.md)#h` would be refused again and no row sees it. Smallest fix: add the GOOD entry `@/spec.md)#h` (`)` is the form `(@/spec.md)#h` writes) to the same row.

## Seam and class notes

Only dispatch.py candidate()/judge() and the two existing rows of test_dispatch_paths.py were touched, additively. The URL test and the cut now read the same token as refs.py words_of does.

## Spot-checks

- builder "21 passed": my worktree run gave `21 passed in 8.77s`; scratch control `21 passed in 9.71s`.
- builder mutants n11, w3, n9 killed: not re-run (my cap went on m1 and m2, at other places).
- builder "86 spec files, differing 0": not re-run. It fits the walk: the only changed answers are on forms with `://` after a cut, or a set character before a cut, and no live spec holds those.
- negative "no missing -> note from fb6ddd3 to a10b055": checked two ways, the prefix argument and the 97 replayed inputs (0 such rows). Positive control: the same replay shows fb6ddd3 turning missing -> note on the N11 inputs.

## Trail

- `git diff fb6ddd3 a10b055 -- forge/tools forge/tests` (dispatch.py +4/-3, test +4/-4); read dispatch.py candidate()/judge() at a10b055, judge() at 35acee1, and r5 Findings.
- `python -B -m pytest forge/tests/test_dispatch_paths.py -q` (worktree) -> `21 passed in 8.77s`.
- scratch t-9118-12: `git show <rev>:forge/tools/{dispatch,journal}.py` for 35acee1, fb6ddd3, a10b055; gen.py writes in_fixed.txt (20 inputs) and in_walk.txt (77 inputs); replay.py loads each version and calls `judge("given", raw, root, [])` on a temp root holding `spec.md`, folder `x/dir`, files `x/f;` `x/f)` `x/f]` `x/f,` ``x/f` ``.
- `git archive a10b055 forge | tar -x` into scratch tree; sha256 of dispatch.py = byte copy 20b8a615; control `21 passed in 9.71s`; mutate.py m1 -> `21 passed in 9.24s`, `outcome: survived sha 20b8a615`; m2 (`"://" in c` -> `"://" in p`) -> `1 failed, 20 passed in 9.22s`, `outcome: killed sha 20b8a615`.
- grep `rstrip(` / `.,;:)]` over forge/tools/*.py; CRLF counts by python on the worktree files and `git show` blobs.
