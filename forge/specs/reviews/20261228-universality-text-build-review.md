# Build review: `universality.py text` (t-11316CWD, of t-11312CWD, head a610f18bb)

Judged: 975eb2b4f and a610f18bb against sections 1 and 4 (rows 1 to 4) of `forge/specs/20261228-text-and-complexity-commands-spec.md`. The merge between them is not judged. `T` below is `python -B forge/tools/universality.py text`.

## Verdict lines

Section 1:
- sources: fit_with_fixes -- FILE, `-`, `--range`, files and range together, no source: all as written; one revision in place of `A..B` is read as its whole history (F3)
- the class is `CYRILLIC`: fit -- the one pattern is used; no second one in the module
- output: fit -- path, `stdin`, ten characters of the id, at most five letters, the count line; ASCII for a Cyrillic path, revision and git error
- exits 0, 1, 2: fit -- absent, a folder, not UTF-8 (file, stdin, a message git could not re-encode), unknown revision, no git, a foreign cwd: 2 each, no traceback
- empty input: fit -- no bytes, only a byte order mark, an empty range, an empty message alone: `0 lines read`, exit 2; an empty source beside a full one is 2 too, but its test does not hold the order (F4)
- bytes, never the console's code page: fit -- PowerShell 5.1 behaves as the spec says; the usage line tells it, the rule text does not (F2)
- the scan without the word `text`: fit -- the diff adds only an `argv[:1] == ["text"]` branch before the old call; the scan exits 0; `--root text` still goes to the scan. Old and new output were not compared byte by byte

Section 4:
- row 1: fit -- `test_text`, row 1, under cp1252
- row 2: fit -- `test_text_range`, rows 1 and 2, body only
- row 3: fit_with_fixes -- all five are there; F4
- row 4: fit -- accents, typographic quotes and a byte order mark

Others:
- carry.py: fit -- the old pattern was U+0400 to U+04FF by code point, the same as `CYRILLIC`; `carry.py check` green, 122 row tests pass; no reader of `carry.CYR` is left
- rule text of CLAUDE.md: fit_with_fixes -- one sentence is false (F1), one road it leaves open gives a false pass (F2)
- tests (Q5): fit_with_fixes -- F4; no duplicate row found in the diff
- duplication and consistency (Q6): fit -- `ratchets.git`, `root_of` and `Refuse` are reused; `landing.py:229` reads messages with no id, so it is no replacement; other patterns: see Seam and class notes
- code quality (Q7): fit_with_fixes -- F5
- hygiene (Q8): fit -- no file outside the four is touched
- class completeness: walked source kind, encoding, line ends, NUL, emptiness, order of sources, revision form, git options, size, shell

## Findings

No finding blocks the merge by itself. All five are to be fixed in this round, before the merge.

**F1. CLAUDE.md:8, "no gate reads a commit message or PR text" is false.** The CI row `rule-cuts` reads every message of the branch (`rule_cuts.py:408`, `--format=%B`); so do `ratchets.py:245` and `product_docs.py:599`. `python -B forge/tools/rule_cuts.py --base main` answers `1 covered` by reading the message of a610f18bb itself. A worker who believes the sentence can drop a `rule-reworded:` or `docs:` line. The old text spoke of Cyrillic only. Fix: with F2.

**F2. CLAUDE.md:8, "on both" lets a PowerShell worker pipe the text and get a false pass.** In PowerShell 5.1 with its default settings, a string holding U+0436 piped to `T -` gives `text: 1 lines read, 0 with Cyrillic`, exit 0; `git log --format=%B | T -` over three messages with Cyrillic gives exit 0 too. The warning is only in the usage line, which a well-formed call never prints. As a file the same text is exit 1 (`Out-File -Encoding utf8`) or exit 2 (`>`, `Set-Content`), never a pass. Fix for F1 and F2, replacing the clause:

```
no gate seeks it in a commit message or PR text: before a push run `python -B forge/tools/universality.py text` on both (PR text as a file);
```

Measured with it: CLAUDE.md with .claude/agents is 49999 bytes of 50000; `rule_cuts.py --base 69433122c` exits 0, and no new `rule-reworded:` line is needed.

**F3. universality.py:173-175, `--range` with one revision reads the wrong commits.** `T --root <scratch> --range clean`, where `main` holds three messages with Cyrillic after `clean`: `1 lines read, 0 with Cyrillic`, exit 0. The slip is likely: the neighbour tools take `--base origin/main`. In this repository `--range origin/main` reads 31071 lines and exits 1 on four old commits, none of them the worker's. Fix, after the `returncode` check:

```python
        if ".." not in span:  # git reads one revision as its whole history: the commits after it would pass unread
            raise ratchets.Refuse("--range %s: not A..B" % span)
```

and a row in `test_text_range`, after `[""]`: `(["{2}"], 2, ": not A..B"),`

**F4. test_universality.py:257, the order of an empty and a full source is not held.** The mutant `empty = read == before` (only the last source counts) survives `test_text`: the one mixed row has the empty source last. With that mutant a failed pipe followed by a clean file passes. Fix, the same row with its order turned, no row added:

```python
    (["-", NAME], b"", 2, "text: 1 lines read, 1 with"),  # the empty source first: a later one does not clear it
```

**F5. universality.py:198-207, five nesting levels in `text_main`** (try, for, for, for, if; the limit is 3). Fix: a function before `text_main`,

```python
def text_judge(a):
    """(lines read, lines with Cyrillic, whether some source held no line); each hit is printed as it is found."""
    read, hits, empty = 0, 0, False
    for texts in text_sources(a):
        before = read
        for name, raw in texts:
            lines = text_lines(name, raw)
            read += len(lines)
            for n, found in ((n, CYRILLIC.findall(line)) for n, line in enumerate(lines, 1) if CYRILLIC.search(line)):
                hits += 1
                say("%s:%d: %s" % (name, n, " ".join("U+%04X" % ord(c) for c in found[:5])))
        empty = empty or read == before
    return read, hits, empty
```

and in `text_main` lines 197 to 208 become `try:` with `read, hits, empty = text_judge(a)`.

replacement texts: F1, F2, F3, F4, F5 re-read; not re-read: none. All were applied in a scratch clone. `test_universality.py` there: 80 passed, 1 failed; the failure is `test_universality_planted`, a FileNotFoundError while it copies files (the clone is sparse and holds no `factory/`; the test passes in the real worktree). The 47 probe calls below gave the same exits and texts before and after, commit ids aside, except the three one-revision calls (`clean`, `HEAD`, `^clean`), now refused. The F4 mutant is killed there.

## Seam and class notes

- Other patterns for Cyrillic: `worklist.py:65` `RUSSIAN_RE` (`[а-яё]`) asks whether a text for the owner holds some Russian; another question, it stays. A pattern in `measure/runs/20261226-story-thin-3/tools/thin_outcomes3.py:89` is one word of a finished run. No other in tracked .py, .go, .sh, .yml, .toml, .ps1, .json.
- Other rules or skills that tell a role to read a message for Cyrillic by hand: none in `.claude`, `forge/COORDINATOR.md`, `forge/BOOT.md`, `factory` (case-insensitive `git grep`; the same call finds CLAUDE.md:8 and :24). Old dispatch files only say "English, no Cyrillic".
- Not findings, with their condition: a message with a NUL is read up to the NUL, as `git log` prints it; git refuses to commit one, only a hand-written object can hold it. A UTF-16 file with no byte order mark passes (`utf16nobom.txt`, exit 0); none of the PowerShell roads tried makes one. A text of blank lines only is exit 0. Letters beyond U+04FF (U+0500, U+1C80) are outside the class the spec names.

## Spot-checks

- Messages: CRLF, no trailing newline, a merge with its side branch, an empty message among others, cp1251 with its header: found at the right line. An unknown encoding header: exit 2.
- Repository options set together: `log.showSignature`, `log.mailmap`, `log.follow`, `log.diffMerges`, `log.graph`, `log.decorate`, `color.ui`, `format.pretty`, `i18n.logOutputEncoding=cp1251`, `notes.displayRef`: the same answer.
- Revisions `--all`, `-n0`, `--output=pwn`, a folder's name, two revisions in one: exit 2, no file written by `--output`.
- Size: a 108 MB file 3.4 s (memory not measured); 5101 commits, 31403 lines: 0.7 s, peak 26 MB in the Python process, git's own not counted.
- Bash: a failed `git log` piped, `/dev/null`: exit 2.

Probe (runner `mutate_once.py`, 3 runs; status clean before and after; control: 80 passed):
- `empty = read == before`, `test_text`: survived (F4); in the scratch clone with the new row: killed
- `return 1 if hits else 0`, `test_text_range`: killed

## Trail

Read: the spec, both commits whole, `ratchets.py` 37-172 in parts, `ci-jobs.json` rows. Ran: `test_universality.py` (80 passed, 33 s), `test_carry.py -k "cells or rows or row"` (122 passed), `carry.py check`, `rule_cuts.py`. Scripts: `probe.py`, `p.ps1`, `big.py`, `fix.py` in the task's scratch folder. Not run: `ci.py --local`, CI, the whole `test_carry.py` (219 passed is the builder's witness).

fit_with_fixes
