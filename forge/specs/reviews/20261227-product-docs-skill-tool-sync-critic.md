# Review: the skill, K24, Release and the docs fact line follow the finished tool (t-11190ZSW)

Reviewed: `git diff dbed5219..841b04b6`. During the review `26a335f0` landed on the branch (`forge/siblings.md` only); the reviewed files are the same in it.

## Verdict

**blocker** -- F1: the CI row `crap` is red on this diff. F2 to F6 do not block; they belong to the same round. failure_class: capability

- skill product-docs: fit_with_fixes -- F3, F4, F5
- calibration K24: fit_with_fixes -- F2
- COORDINATOR Release: fit -- each clause names a command that exists; COORDINATOR and BOOT hold 63173 of 63187 bytes; no fix here touches them
- dispatch.py: blocker -- F1
- product_docs.py: fit -- `on_code` 2, `code_of` 5, `owed` 4, `changes` 16 by the ratchet's count
- forge/mechanisms.json: fit_with_fixes -- F6
- E1 sentences true of the tool: fit_with_fixes -- F2 to F5; the other sentences on the tool that the diff changes held in the scratch runs
- E2 the tool as it was: fit -- no conditional sentence is left in the skill, K24 or Release
- E3 page edit taken from main: fit -- no line: miss; `docs: docs/a.md`: miss, `names docs/a.md, not edited`; `docs: none -- <the page already says it>`: good 1 of 1, also when the branch made the same edit itself
- E4 conflict answered in mapped code: fit -- bare merge commit: miss that names it; with the line: good
- E5 `--write` with one block not judged: fit -- exit 2, no page changed
- E6 `unpaged` against `map`: fit -- `src/h.py` in both: miss for its page; `lib/u.py`: `no page owed`; `lib/n.py`: `not in the map`
- E7 fact line: fit -- 477 inputs on this repository (each file and folder under `factory`, 200 with `(new)`, a mixed list): old and new words equal. 13 kinds of bad data file: each `not judged by`. Two odd data files, whose `except` fits an owned folder that holds a root, differ: see F1
- E8 `changes` before and after: fit -- byte-equal for two dates on two refs (HEAD, origin/main)
- E9 K24 by its words: fit_with_fixes -- F2
- Q1 fit to the task: fit_with_fixes -- F1 to F6
- Q2 silent points: fit -- a map row with no page, and an `unpaged` row with no `why`, are now said as not judged, the loud side
- Q3 seams: fit -- local edits, nothing reordered
- Q4 class completeness: fit_with_fixes -- see the line below
- Q5 tests: fit -- one value added to an existing table, its source named; no duplicate row; three probes killed
- Q6 DUPLICATION AND CONSISTENCY: none found: grepped `docs_map`, `product_owns`, `code_of`, `product-docs.json` over `forge` and `.claude`; one reader of `code` is left
- Q7 CODE QUALITY: blocker -- F1, dispatch.py:886-903
- Q8 hygiene: fit -- no CR in the changed files
- Q9 ratchet raises: none in the diff; F1 must not be answered by one
- Q10 architecture: fit -- the commits name no AR-n; I did not walk the frame spec for one. VARIETY: fit -- an unknown data file is one said line, the dispatch is still prepared
- Q11 role's judgment in code: fit
- Q12 one road: fit -- the change removes a second road; no project or language name added
- Factory node (`project differs:`, `free agent:`): n/a -- no package file
- otherwise: cases tried: a red `blocks` that is no difference (F4); a data file with empty `kinds` in a sweep (F3); a miss whose guilty commit is off mapped code (F2); a README that already stands (F5); a shallow clone and an empty range (exit 2, `good 0 of 0`, both named by K24); a data file of another shape (said)
- class completeness: axis 1 (one road for one action) walked: the second reader is gone. Neighbours walked: builder.md and critic.md docs lines, COORDINATOR Dispatch form, idea-goal step B, siblings.md: true, unchanged; mechanisms.json: F6
- replacement texts: F1 to F6 re-read; not re-read: none
- probe: 3 mutants, 3 killed, see Trail

## Findings

**F1. blocks. `forge/tools/dispatch.py:886` `docs_lines`. Surface: the limit on a function's complexity.**
With `product_owns` folded in, `docs_lines` stands at 22; the limit is 20 (`crap_limit`, forge/budgets.json). Before the diff it was 17. Run in a scratch clone:
`crap_ratchet.py --root <clone> --base dbed5219 --local` -> exit 1, `new: forge/tools/dispatch.py::docs_lines complexity 22 (limit 20)`. This part needs no coverage, so CI gives the same. The branch has no CI run yet, so nothing has shown it.

Fix: put the filter back into its own function, over the one reader. Before `docs_lines`:

```python
def product_owns(root, rels, code):  # [(path, directory flag)] of the owns that are product code; code: what product_docs.code_of gives
    import product_docs  # late, as ci in ci_lines
    owns = [(q, os.path.isdir(os.path.join(root, q))) for q in (NEW.sub("", r) for r in rels)]
    return [(q, d) for q, d in owns if product_docs.on_code(q + "/" * d, code)
            or d and any(r.startswith(q + "/") and product_docs.on_code(r, code) for r in code[0])]  # a folder that holds a root holds product code
```

In `docs_lines` the two lines `owns = ...` become `owns = product_owns(a.root, rels, code)`.

Run in a copy: `docs_lines` 16, `product_owns` 8; test_dispatch_checks.py 62 passed; the 477 inputs and the bad data files give the same lines. One input changes, on purpose: root `factory/testdata/cmd/` with `except` `/testdata/`, owns `factory/testdata`. The old code said nothing, the diff asks for a page, though `changes` never counts such a path; the block says nothing again. Its neighbour, `except` `^factory/testdata/$`, still asks for a page where the old code was silent: rightly, `changes` counts the files under that root.

**F2. fix in this round, does not block. `forge/calibration.md:87`, K24 (a): "(the lines under the `miss:`)". Surface: which commits the tool lists.**
The lines under a miss are only the commits on mapped code with no `docs: none`. A commit off that code whose `docs:` line names a page not edited is at fault by K24's own words and is not printed. Run: a bare code commit, then a commit of `t.txt` with `docs: docs/a.md -- x`, one landing:

```
miss: 279dabde land: docs: names docs/a.md, not edited
  no "docs: none -- why": 2feae122 bare code
```

If the bare commit is older than the merge that brought the line and the other is newer, a reader who takes the printed lines as the full list excuses the miss; K24 calls it a finding. Replace the bracket with:

> (the second kind stands under the `miss:`; the first is read in the messages: `git log -i --grep='^docs:' <M>^1..<M>`, M the commit of the `miss:` line)

Run on that landing: the command lists `later test only`.

**F3. fix in this round, does not block. `.claude/skills/product-docs/SKILL.md:135` with step D.2 (line 141). Surface: a data file only partly filled.**
The introduction of D lets a sweep of a built product start with `kinds` not filled. Step 2 now says `inventory` prints the live texts. In that state it prints none. Run, `built` true, `kinds` `{}`, `texts` named: exit 2, one line, `cannot judge: kinds: empty, and the product is marked built`. Neighbours: one bad kind among good ones, and `built` false, still print the texts (run). Replace the last sentence of the introduction with:

> The `kinds` of a built product are filled by A.1; until then `inventory` is "cannot judge" and stops before the texts, so step 2 reads the key `texts` by hand.

**F4. fix in this round, does not block. `SKILL.md:122`, C.6: "a red one is answered by `blocks --write`". Surface: the kinds of a red `blocks`.**
`--write` mends one kind, a block that differs. Run with a page that lost its marks and one never closed: `blocks --write` -> exit 1, `opened and never closed`, `missing: the data file places it here`, `0 written`. With an unknown kind: exit 2, nothing written. The old sentence covered these; the new one does not. Replace with:

> 6. CI runs `blocks`; a red one is answered by what it prints: a block that differs by `blocks --write` and a reading of
>    the words around it, any other line by mending what it names.

**F5. fix in this round, does not block. `SKILL.md:126`, C.7: "and `readme` runs again". Surface: a second run over the same output.**
Run twice with the same `--out`: the second is exit 2, `README.md exists; door: name a file that does not exist`. That door leads to a second README beside the package. The publishing steps (forge/specs/20261222-first-release-notes.md, step 6) say to delete the file first; the skill does not. Replace the last sentence with:

> The README is never edited by hand: a wrong line is mended where it came from, the old file is deleted, and `readme` runs again.

Run: after the deletion, exit 0.

**F6. fix in this round, does not block. `forge/mechanisms.json`, three rows. Surface: numbers and readers in the rows.**
- `forge/tools/product_docs.py`, `cost`: `715 nonblank lines of code` -> `718 nonblank lines of code`. The row was equal to the file at each of its last five commits before this one.
- `forge/product-docs.json`, `cost`: a second tool reads the file -> `82 nonblank lines of data, read on each run of product_docs.py and by dispatch.py new for a builder's dispatch with owns and no --docs.`
- the same row, `skip`: `and one under `code` by `changes`, which no job runs;` -> `and one under `code` by `changes`, which no job runs (a misformed one by `dispatch.py new` too);`
- `.claude/skills/product-docs/SKILL.md`, `cost`: `about 160 lines` -> `about 170 lines` (172 now).

## Seam and class notes

- K24 names the merge commit of pull request 335. It is open today (`merged` false), and its head is inside this branch. The words are true once 335 is merged before this branch; if this branch lands first, the landing that brought the line is this one and K24's words must name it.
- No CI run exists for `w/product-docs-part2`, so the other ratchets are not judged here. The branch owes a draft pull request.
- The dispatch.py row of mechanisms.json says 680 nonblank lines, the file has 995. It was 1004 before the diff, so the diff did not cause it.
- Two refusals name the file twice (`not judged by forge/product-docs.json: forge/product-docs.json: absent or unreadable`). It reads clumsily and is true; no fix asked.

## Spot-checks

- "`docs_map` and `product_owns` are gone": grep over `forge` and `.claude` finds them only in old reviews and reports; positive control: the same grep finds those.
- "starts git at most seven times": counted by a wrapper on PATH, 7.
- `inventory` on this repository: exit 0, 139 texts, 18 documents of records, no `no`; positive control: the scratch repository prints `text: gone/*.md: no` and `specs/no.md: no (L1)`.
- Success number 4 of the plan speaks of landings, as the skill says.

## Trail

- Read: the diff; SKILL.md whole; product_docs.py 1-815; K24; dispatch.py `docs_lines`; the docs rows of mechanisms.json; first-release-notes steps 4 to 7; tool spec 6.3, 6.4, 6A.5; crap_ratchet.py; earlier verdicts in part.
- DoD in the tree before the probes: `130 passed in 5.92s`; `git status --porcelain` empty.
- Scratch: `/tmp/claude-0/s/486228436032/scratchpad/t-11190ZSW-1` (old tool, comparison, fix copy), `-2` (`run.py`, E1 to E6), `-3` (readme, F2, probes), `-4` (clone for the probes and the ratchet).
- Probes ran in the clone `-4`, since a commit landed in the named tree during the review. `mutate_once.py`, test `test_dispatch_checks.py::test_docs_fact_line`; control `11 passed` each time; each kill is an assertion failure of one row:
  - product_docs.py, `if not all(owes ...)` -> `if False:` -> `outcome: killed` (data5)
  - dispatch.py, the clause for a folder that holds a root dropped -> `outcome: killed` (data6)
  - product_docs.py, `on_code` without the `except` test -> `outcome: killed` (data8)
- The clone's `git status --porcelain` printed nothing after them.
- The ratchet was run once by me, its complexity part only, because the branch has no CI run to read.
