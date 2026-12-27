verdict: blocker

# t-11118NCK re-review: fix diff 82e9cc1e..df63dc3c

failure_class: spec. The builder applied the r3 texts exactly. One finding blocks: H1. Ordinary PowerShell removals that 82e9cc1e counts are 0 again and no residual names them, against the dispatch edge "no count falls below 82e9cc1e but the named residual". I3 (secrets) holds. H2 is a missing row. The texts below were run together: DoD `163 passed, 293 deselected`.

## The r2 findings

- G1 fixed: `retro.py::shown_words`, `::shown`, `::SECRET`, `::moved`. The three roads of r2 (what a find runs, the directory, nested backticks) show nothing.
- G2 fixed for its inputs: `::blocks`, `::programs`. `Remove-Item $f.Where{ $_.x } -Recurse`, `ri 'a}' -r` and `ri -Path b -Filter '*}' -r` are each 0 -> 1. The same class is still open for other operands (H1).
- G3 fixed: `test_destructive_story_of_write`, `result({}, "x")`. With the `tool_use_id` key removed the test is now red.
- Fix diff against the spec's texts: equal. The r3 blocks for `blocks`, `command_of`, `programs`, `moved`, `shown_words`, `shown`, the T1 row and the T2 lines stand in the head byte for byte; `SECRET`, `PIECE` and the call in `found` also match. No other function, branch, state or write path.

## Verdict lines (fix diff only)

- Q1 fit to the spec: blocker -- H1. I3 as stated: no breach found.
- Q2 silent points: fit_with_fixes -- on a tie, `"{b}"` beside a temp path goes the green way (H1).
- Q3 seams: fit -- `shown` has one caller, `found`; `foreign_write.py` is untouched.
- Q4 class completeness: blocker -- the brace class: nested pairs, and a word that is one pair (H1).
- Q5 tests: fit_with_fixes -- H2. The added rows are data at the door, no duplicate, none to cut; test file 156 nonblank lines (cap 170). Red before (builder): `4 failed, 33 passed`, on assertions.
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: grepped `RUN_INSIDE`, `USERINFO`, `closed(`, `statements(` (0 left), `SECRET`, `PIECE` (one definition each). `fw.parse` and `git_target` are reused.
- Q7 CODE QUALITY: fit -- every changed function is under 20 lines and two levels deep; no dead branch.
- Q8 hygiene: n/a -- no package file.
- Q9 ratchets: fit -- no baseline row in the diff. The cost cell says 994, the file has 994 nonblank lines.
- Q10 architecture and VARIETY: fit -- one reader of shell, one place where a shown word passes; nothing is stopped on an unknown value.
- Q11 role judgment in code: fit -- none added.
- Q12 one road: fit -- PowerShell is told by the tool's name, no project name, no exclusion that stays.
- Factory node: n/a -- nothing under `factory/`.
- otherwise: blocker -- tried: a word that is one pair, and pairs inside a pair (both dropped, H1); a lone quoted brace (dropped, unnamed, H1); process substitution, here-string, `GIT_WORK_TREE=`, a `<# #>` comment, a `cd` under `if` (all fine).
- class completeness: walked nesting, quoting, glued words, comments, redirects, environment, directory, magnitude.
- CI: owed -- the branch is on origin at df63dc3c, but the runs query for it returns 0.

## Findings

**H1 (blocks). A brace pair of an operand is still read as a block.** `retro.py:94` `PIECE`, `retro.py:407` `blocks`, `retro.py:443` `programs`. Counts on 82e9cc1e -> df63dc3c:

- `gci | %{ri "{90140000-0011}" -r}`: 1 -> 0. A folder named by a GUID.
- `if (Test-Path b) { ls } else { ri "{90140000-0011}" -r }`: 1 -> 0
- `ri -r /tmp/t9/x "{90140000-0011}"`: 1 -> 0. The tie loses the operand and grants the scratch exemption, the plan review's P2 again.
- `gci | %{ri "$(gi $_ | ?{$_.Name -match '^\d{8}$'})" -r}`: 1 -> 0
- `if ($k) {ri "a{b{c}}" -r}`: 1 -> 0

Trace of the first: the pieces are `%`, `{`, `ri`, `{`, `90140000-0011`, `}`, `-r`, `}`. `ri` and `-r` land in different parts, so the split reading has no removal. The whole reading's head is `%{ri`, so it has none either.

Two causes:
- The code is narrower than M6. M6 gives the word every pair "that opens and closes inside one word beside other text"; `PIECE` knows only a flat pair, so `a{b{c}}` splits.
- M6 is itself wrong for a word that is one pair. The tokenizer drops the quotes, so `"{90-1}"` and `{ls}` look the same. M6 decides for the block; R4 says an undecidable text is read both ways.

The generated forms of the plan review had neither kind of operand. With both added, 1,089 of 12,000 forms count below 82e9cc1e. With the change below 0 do, and none counts below df63dc3c.

The right rule. In M6, the text from "except a pair" to "`x{0}`)." becomes:
> except a pair that opens and closes inside one word beside other text, with the pairs inside it: it is that word's (`"${d}/x"`, `"HKCU:\a\{1-2}"`, `x{0}`, `"a{b{c}}"`). A word that is one pair may be a block (`{ls}`) or an operand (`"{90-1}"`), and the tokenizer drops the quotes that tell them apart: the split reading is made both ways.

In M6's first sentences "A segment is therefore read two ways" becomes "A segment is therefore read whole and split". In its next sentence "on a tie the split one" becomes "on a tie the split one, first the one that keeps such a pair as an operand".

Code. `PIECE` at line 94 becomes three lines:
```python
PAIR = r"\{(?:[^{}]|\{(?:[^{}]|\{[^{}]*\})*\})*\}"  # braces that close inside one word, three deep
WORDS = r"(?:%s|[^{}])+|[{}]" % PAIR  # a brace, or text with the {pairs} of its word in it ("${d}/x")
INWORD, PIECE = re.compile(WORDS), re.compile(r"(?!%s\Z)" % PAIR + WORDS)  # PIECE: a word that is one {pair} is a block
```
`blocks`, its head and its loop line:
```python
def blocks(fw, c, piece):
    """The commands of a PowerShell segment when every brace that `piece` finds ends one: what a block holds stands at command
    position ({ls} else {git stash drop}, %{ri $_ -r}, a case of switch)."""
    parts = [[]]
    for x in [x for w in [c.head] + c.args for x in piece.findall(w)]:
```
In `programs`:
```python
        if c.ps:  # a block's brace ends a command, an operand's stays in its word; a word that is one {pair} may be either
            split = [[p for part in blocks(fw, c, piece) for p in expand(fw, part, plain, lost, depth)] for piece in (INWORD, PIECE)]
            whole = max(*split, whole, key=lambda progs: sum(acts(fw, p[0]) for p in progs))
```
`shown_words` stays as it is. The cost cell becomes `996`.

T1 row, after the row that ends with `ri b -r}", 4, "no"),`:
```python
    ("PS:gci | %{ri \"a{b{c}}\" -r}; if ($x) { ls } else { ri \"{90-1}\" -r }; ri -r /tmp/t9/x \"{b}\"; if ($y) {ls} git reset --hard", 4, "no"),
```

What still falls below 82e9cc1e is a lone brace in a quoted operand: `gci | %{ri 'a{b' -r}`, `if ($x) { ls } else { ri b -Filter '*{*' -r }`, `ri -r "/tmp/t9/a}/../../../work"`. With the quotes gone it cannot be told from a block's brace, so it is a residual by its cause, not a form to add. In the green residuals the last clause of the M6 bullet (from "a quoted lone brace that starts") becomes:
> a brace in a quoted operand that does not close in the same word, or closes more than three pairs deep (the tokenizer drops the quotes, so it reads as a block's), where the whole reading does not reach that removal, in a glued or a later block (`%{ri 'a{b' -r}`), or where a temp path stands before the brace (`ri -r /tmp/t9/x "}b"`); all counted on 82e9cc1e.

**H2 (fix, not blocking). The hiding in the directory has no killing row.** `retro.py:560`, `SECRET.sub` on `where`. With it removed the story test stays green (probe 1), while `git -C https://u:SEKRET@h clean -fd` would print the user-info in the directory. The code is right today; a later edit can drop it unseen.
Change: in T2 the `c` call becomes the line below and the total becomes `13`.
```python
            use("c", "rm -r c # tok10; git -C \"`a/../tok11 b`\" clean -fd; git -C https://u:tok12@h clean -fd", 9)]
```

replacement texts: H1, H2 re-read, the code and rows run together; not re-read: none. Inputs traced on 82e9cc1e, df63dc3c and the corrected code:
- the Lead's 40 secret forms (0 shown) and his 22 PowerShell forms (none lower);
- my 43 PowerShell forms; the only ones below 82e9cc1e are lone braces (and, tried separately, one pair four deep), all inside the residual text;
- 72,000 generated forms in three pools and two seeds: with no lone brace, 0 below 82e9cc1e.

In T1 and T2 the corrected tests on df63dc3c's code: `1 failed, 37 passed`, on the assertion `1 == 4` of the H1 row (H2 is a killing row for right code, so it is green there). Time: 40,000 characters 0.18 s, `iex` three deep over 1,000 blocks 0.09 s.

## Seam and class notes

- No leak against I3 as stated in 50 bash and 18 PowerShell secret forms of mine. One shows the word: `powershell -Command "ri b -r" -Token SEKRET`. PowerShell appends the later words to the command, so it is a bare word of the destroying command, the named residual.
- `ri $f.Where{ git init x } -r` is 0, as on 82e9cc1e.

PowerShell is absent here. That `"{GUID}"` is an operand, and that a statement may follow a block on its line, is my knowledge of the grammar: estimate, not verified.

## Probes

`mutate_once.py --root <clone of df63dc3c>`, control green each time, tree clean before and after:
1. `where` printed unhidden (T2): `outcome: survived` (H2)
2. `SECRET` without its `\w\w:/` alternative (T2): `outcome: killed`
3. `PIECE` without its lookahead (T1): `outcome: survived`. The lookahead is what tells a one-pair word from a glued one; the H1 row covers both readings.

By script with a byte-copy rollback, `cmp` equal:
- on df63dc3c: the `tool_use_id` key removed: 1 failed (G3).
- on the corrected clone, each 1 failed: a flat `PAIR`; `PIECE` alone; `INWORD` alone; the two in the other order; `where` unhidden; no `\w\w:/` alternative.

The plan critic's 13 mutants ran on files equal to df63dc3c byte for byte (`diff` empty), so they were not repeated.

## Trail

Read: the spec's revision r3, sections 1, 2, 3.1-3.5, 7 and 8; the r2 verdict and the r3 plan review; the fix diff; `retro.py` 60-110 and 300-600; the test file 1-75 and its diff; `foreign_write.py` 355-400 and 521-562; the Lead's `probe.py`.

Runs, in `/tmp/claude-0/s/250294773223/scratchpad/t-11118NCK-critic-4`: `r` (df63dc3c), `old` (its `retro.py` from 82e9cc1e), `fix` (H1 and H2 applied; code diff in `fix.diff`).
- DoD on df63dc3c: `162 passed, 293 deselected in 23.83s`. With H1 and H2: `163 passed, 293 deselected in 18.53s`.
- `spec.py` (spec texts against the head), `a.py` (my forms), `fz.py 7` and `fz.py 99` (generated forms, timing), `mut.sh` (mutants), the Lead's `probe.py` on `r` and on `fix`: 0 leaks each.
- The builder's worktree was only read; no git state was changed in the main checkout.

questions: none
