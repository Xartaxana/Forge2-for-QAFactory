# Code review: node N3 of the product documentation tool (t-11186JZI, critic, 27.12.2026)

Reviewed: `git diff 03e629fb 632b8cc4` (builder t-11185JZI) against section 6A of `forge/specs/20261227-product-docs-tool-spec.md` and the parts of 4 to 6 marked N3.

## Verdict

- node N3: fit_with_fixes -- 0 findings block, 8 to fix before the merge: one behaviour (F1), five test gaps (F2 to F6), two small ones
- 6.1 escape: fit -- the four shipped tables read back through pandoc as their data
- 6.2 `blocks --write`: fit -- 6000 random runs, no byte outside the marks changed; F2 is its test
- 6.3 live texts: fit -- every row run
- 6.4 `changes`: fit -- 291 counted landings on 150 random repositories agree with a second reading; F3 to F5 are its tests
- 6A.2 edges: fit_with_fixes -- F1
- Q1 fit to the spec: fit_with_fixes -- F1
- Q2 silent points: fit -- all record answers are asked before a line prints; safe
- Q3 seams: fit -- `landing.py`, `ratchets.py`, `dispatch.py` not edited
- Q4 class completeness: fit_with_fixes -- F1 is the open sibling of the plan review's B2
- Q5 tests: fit_with_fixes -- F2 to F6; 130 test lines against 298 code lines, room for all; no duplicate row, none to cut
- Q6 DUPLICATION AND CONSISTENCY: fit_with_fixes -- F7; else none found: grepped `os.walk`, `def files_of`, the `merge.*` settings, `MERGE_TREE`; merge settings and path test are reused
- Q7 CODE QUALITY: fit -- no dead branch, no unread result; longest function 32 lines (`split`), nesting at most 3
- Q8 hygiene: fit -- no CR in the tool
- Q9 ratchet raises: none seen in the diff; the ratchets' CI result is not read, see Trail
- Q10 architecture, VARIETY: fit -- no AR-n touched; an unknown is exit 2 or a printed count, F1 aside
- Q11 role's judgment in code: fit -- it counts and lists, nothing gates
- Q12 one road: fit -- no product name in the tool (`grep -c -i factory`: 0); write and compare share `wanted` and `split`
- factory node: n/a -- nothing under `factory/` changes
- otherwise: fit -- cases tried: an unknown `from`, an id that is a list, `{}` as a records row, a document path through a file, a commit that is an octopus, a driver in `.git/info/attributes`; each ends in a named line or exit 2
- class completeness: F1 walked over closed folder, folder with no entry right, link to a closed folder, dangling link, closed file, literal path; three forms open. F3 -- its neighbour, a merge with own edits and two parents, is tested
- replacement texts: F1 to F8 re-read and run together; not re-read: none

## Findings

None blocks. All belong in this fix round.

**F1. `forge/tools/product_docs.py`, `files_of`: a file it cannot reach still disappears quietly.** The walk lists folders, then `ratchets.files_of` drops every path for which `isfile` is false. Run:

- `docs/a.md` a dangling link, `docs/**/*.md`: `blocks` exit 0, `0 compared`
- `docs/shut` readable but not enterable (`r--`): `docs/*/*.md` returns only `docs/open/b.md`; `docs/shut/c.md` written out gives exit 0 and nothing
- `docs/shut` a link to a closed folder: both globs return the rest and say nothing, because `os.walk` does not follow links and `glob` does

This breaks the 6A.2 row "a page is listed and cannot be read: exit 2 naming the page" and the new sentence in `mechanisms.json`, "never empty". It does not block: the code follows section 4 to the letter, the tree gives the same answers with and without the fix, and the forms are rare. Fix (`import glob` on top):

```python
def files_of(root, patterns):
    """ratchets.files_of drops what it cannot reach, so each folder a glob reaches is listed and each find opened to a stat."""
    def refuse(exc):
        if not isinstance(exc, FileNotFoundError) or os.path.lexists(exc.filename):
            raise ratchets.Refuse("%s: %s" % (os.path.relpath(exc.filename, root), ratchets.describe(exc)))

    for pattern in patterns:
        ...                                         # parts, first, top, below: as now
        for folder, names, _ in os.walk(top, onerror=refuse, followlinks=True):
            ...                                     # as now
        found = glob.glob(pattern, root_dir=root, recursive=True, include_hidden=True) if set(pattern) & set("*?[") else [pattern]
        for rel in found:
            try:
                if there(root, rel):
                    os.stat(os.path.join(root, rel))
            except OSError as exc:
                refuse(exc)
    return ratchets.files_of(root, patterns)
```

Spec, section 4, the `files_of` row, add: "links are followed; then each path the pattern finds must answer a stat, or it is the same `Refuse`; a dangling link is no absence". Test, at the end of `test_a_page_that_cannot_be_read_is_named`: `monkeypatch.undo()`, `os.symlink("gone", tmp_path / "docs" / "b.md")`, `blocks` gives 2 with `cannot judge: docs/b.md: FileNotFoundError`.

**F2. Test of `--write`: the order of replacement is not guarded.** Mutant `in reversed(stale):` -> `in stale:` survived. The two stale copies have as many lines as the wanted text, so no index moves. A command added to the program changes the length, and the second copy would then be written over prose. Fix: `old = BLOCK.replace("usage: tool stop\n", "")`.

**F3. Test of `changes`: "never a good over nothing" is not guarded.** In `miss_of`, mutant `(touching and all(` -> `(all(` survived. The case is reachable: mapped code edited inside a merge of three parents gives no commit with own files; the tool rightly answers `octopus: no page edited`. Fix, in `landed_branches` before the tag `landed`: two branches `six-b`, `seven-b` with one file each under `other/`, `merge --no-ff --no-commit six-b seven-b`, then `commit(root, "three parents", "src/a/three", date=...)`; the row expects ` three parents: no page edited: docs/p.md` and `good 2 of 5 (`. This also closes the builder's "merge of three parents: unproven".

**F4. Test of `changes`: the person's own attributes are not guarded.** Mutant without `-c core.attributesFile=<devnull>` survived: the fixture has only the tree's `.gitattributes`. Git alone, on a toy: without the setting `driver ran` stands in the log and the merge lists `src/a/f`; with it neither. Fix, last lines of `landed_branches`: write `src/** merge=noisy` to `.git/person`, `git config core.attributesFile` to it.

**F5. Test row "a bare name of two pages" is not the row the spec orders.** 6A.4 row 8 and 6.4 want a miss "even when one of them was edited" (vendor F5). In the row's range the commit `named` edits neither page, so a tool that forgives an edited one stays green. Fix: range `base` to `two`, and add the text `two: docs: p.md fits docs/p.md, docs/sub/p.md; write the path`; that commit does edit `docs/p.md`.

**F6. Two N3 answers no row asks (by reading).** (a) The door on `differs`, and its absence on a page with a bad mark (5.3): add `; door: product_docs.py blocks --write` to the text of `changed line`, and `"door:" not in out` to the second run of the `--write` test. (b) A failed list is also asked once (5.1): a row with `count.py` printing `start<n>`, two blocks, exit 2, `start1` present, `start2` absent. Both behave rightly today.

**F7. `output` and `sound`: the default 300 of `timeout_s` is typed twice.** `sound` judges one value and `output` uses another once somebody changes only one. Fix: `TIMEOUT_S = 300` beside `MUST`, used in both.

**F8. Docstring of `forge/tests/test_product_docs.py`:** `expected from:` omits 6.2, 6.3 and 6A.2, the source of the new rows (TESTING item 4). Fix: "sections 5.1 to 5.5, 6.1 to 6.5, 6A.2, 7 and 10".

All eight together, applied to a scratch clone: `43 passed in 0.84s`; tool +14 -5, tests +19 -7. The diff: `/tmp/claude-0/s/594797086082/scratchpad/t-11186JZI-1/fixes.patch`, applies to 632b8cc4. After it, measure the 628 of the mechanism row again.

## Named edges

- Case tables 6.2, 6.3, 6.4, 6A.2: 6.2, 6.3 and 6A.2 row by row in `cases.py` and `perm.py`; 6.4 a to e by the random repositories, step 6 and exit 2 by the builder's rows. All as written but F1.
- `--write` on hostile pages: bytes outside the marks identical in 6054 written pages (mixed CRLF and LF, U+2028, `\x0b`, `\x85`, backslash templates, nested and foreign marks); a second compare always agreed. Exit 2 from a block: no page opened, last line of 5.3. A text that cannot be encoded: no page opened. A refused open: by the builder's row.
- `changes`: my oracle asks git per landing (`rev-list M ^M^1`, `diff M^1 M`, `show --remerge-diff`) and shares no code with the tool; 0 disagree. It holds no octopus; F3's run covers that.
- Open terminal stdin: under a pty the answer comes in 0.12 s; with text piped in, the same.
- Merge drivers: the tree's, the person's file by config and by XDG, and `merge.default`: none ran. `.git/info/attributes`: ran, a loud miss, as the spec says.
- N1 and N2 behaviour changed without the spec saying so: none found; every removed line of the diff read against its section.
- Rows green with their line broken: F2 to F5, and F6 by reading.
- Code or tests that could go: none that keeps every edge. The growth is the spec's: 204 net lines against its estimate of 205. The nearest to avoidable is F7.
- The deviation `text` for a bare fence: none. 6.2 says the lines between the marks become the wanted lines, and those start with a `text` fence.

## Spot-checks

- `good 0 of 35`: an own count by `git diff M^1 M` over the same range gives 35 landings owing, 0 with a page edited.
- "at most seven" git starts: a counting shim saw 7 without `--root`.
- `100 live of 764`, 16 `text:` lines, 628 and 261 nonblank lines, 51 in the data file: reproduced.

## Trail

- Read: the spec, revisions, sections 4 to 6A; the tool and its test whole; the diff's removed lines; `landing.py` 49 to 122; `ratchets.py` 70 to 320 in parts; `journal.py::git_text`; `dispatch.py::hit`; the plan review; `TESTING.md`.
- Not done: Windows; git below 2.43; `/etc/gitattributes`; the claims `ci.py --local` and staticcheck, taken from the builder. GitHub shows 0 workflow runs for 632b8cc4, so the ratchets' result is unread: the branch needs its pull request.
- Scratch: `/tmp/claude-0/s/594797086082/scratchpad/t-11186JZI-1` (`fuzz_changes.py`, `fuzz_write.py`, `cases.py`, `perm.py`, `fix.py`, `tab.py`, `test_more.py`). The worktree's status prints nothing.

```
42 passed in 0.73s                                   (control, clean clone of 632b8cc4)
mutate_once: in reversed(stale): -> in stale:        outcome: survived
mutate_once: (touching and all( -> (all(             outcome: survived
mutate_once: core.attributesFile dropped             outcome: survived
repos 150 counted landings 291 misses 240 disagree 0
runs 6000 pages written 6054 bad 0 not converged 0
changes: good 0 of 35 (4f54aab9..refs/remotes/origin/main)   real 4.280s
## page is dangling link -> 0                        (F1; with the fix: 2)
## mode r-- (listed, not entered) ['docs/*/*.md'] -> 1, docs/shut/c.md unsaid   (with the fix: 2)
```
