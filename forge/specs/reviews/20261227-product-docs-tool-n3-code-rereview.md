# Code re-review: node N3 of the product documentation tool (t-11188JZI, critic, 27.12.2026)

Reviewed: `git diff 632b8cc4 94f8db61` (builder t-11185JZI) against the first verdict (t-11186JZI).

## Verdict

- fix round of N3: fit_with_fixes -- 0 findings block, 2 to fix before the merge (F9, F10)
- F1: fit_with_fixes -- its three forms are closed; a fourth stands, missed by the first verdict's own text too (F9)
- F2: fit -- text as given; mutant killed (builder's run)
- F3: fit -- the same
- F4: fit -- the same
- F5: fit -- my mutant that forgives an edited page: killed
- F6: fit -- (a) and (b) stand as rows, by reading
- F7: fit -- `TIMEOUT_S` in both places
- F8: fit -- the docstring names the sections
- beyond the verdict's texts: fit -- only `symlink_to(..., skip=None)` and the number 637, which I counted again
- link test where no link can be made: fit -- only winerror 1314 skips the assertions; by reading
- Q5 tests: fit_with_fixes -- F9's row
- Q6 DUPLICATION AND CONSISTENCY: fit -- none found: `ratchets.files_of` drops what the second `glob.glob` must see; `symlink_to` is reused
- Q7 CODE QUALITY: fit_with_fixes -- `files_of` nests four levels (for, for, try, if); F9's text has three
- Q10 VARIETY, otherwise: fit_with_fixes -- 16 trees by 17 patterns; F9 is the case without a door
- Q12 one road: fit -- no name added
- class completeness: the roads by which a listed file vanishes, walked in those 272 cells; after F9 only F10's limit stands
- replacement texts: F9, F10 re-read; F9 run; not re-read: none

## Findings

**F9. `forge/tools/product_docs.py`, `files_of`: a folder that lists its names and cannot be entered still loses files.** When the pattern ends in a plain name, `glob` asks `lexists`, which answers no. Folder `docs/shut` with mode `r--`:

- `docs/*/a.md`: the answer is `docs/open/a.md`, nothing said of `docs/shut/a.md`
- `docs/**/a.md` (no folder inside `shut`) and `*/shut/a.md`: the same

No pattern in `product-docs.json` ends so; hence no block. The fix also answers question 1: three levels, still 637 lines.

```python
                names.clear()
            there(root, os.path.join(os.path.relpath(folder, root), os.curdir))  # a folder may list its names and not be entered
        found = ...                                 # as now
        for path in (os.path.join(root, rel) for rel in found if there(root, rel)):
            try:
                os.stat(path)
            except OSError as exc:
                refuse(exc)
```

Over the 272 cells the loop alone changes none. The `there` line changes only trees with an `r--` folder: a quiet loss becomes exit 2, or the refusal names the folder, not an entry in it. Its test, 9 lines, asserts only where the folder refuses entry, so not under root. Both: `/tmp/claude-0/s/594797086082/scratchpad/t-11188JZI-1/fix9.patch`, applies to 94f8db61.

**F10. The spec on dangling links (question 3).** The limit in the revisions is true but too narrow: a page under `docs/*/a.md` or `docs/**/*.md` also reads as absent below a dangling folder link, while the `files_of` row says "a dangling link is no absence". Code that closed it would refuse links the pattern never asked for, so keep the limit and say it whole:

- row, last clause: "a dangling link the pattern finds is no absence"; with F9 add "each folder walked must also let itself be entered"
- revisions: "Limit: a dangling link to a folder is `Refuse` only where the pattern finds the link itself, or where it is the folder the walk starts from; otherwise what stood below it reads as absent. A role's list below one always reads as absent."

## Named edges

- Question 2, `docs/.#a.md`: right, keep. The lock stands only while the page has unsaved edits, the line names it, and a `--write` would collide with them.
- Refused now, read before: a dangling or self-looping link the pattern finds; a link to a closed folder; an `r--` folder; a path with a NUL. All rightly. Also a link to the parent under `docs/**` or `docs/**/*` (too many levels), where the old tool listed one page 41 times: acceptable, no real pattern has that form. The builder's "alike" holds for `docs/**/*.md`.
- Two parent links: no answer in 10 s, old, new and F9 alike.

## Trail

- Read: the first verdict, the diff, `files_of` and its callers, `ratchets.py` in parts, `symlink_to`, the spec's rows on links.
- Two of my three mutant runs were invalid (`--test` without a row name), so `lexists` and `followlinks` are unprobed; no row has a link to a folder.
- Not done: Windows; `ci.py --local`, taken from the builder. GitHub shows 0 workflow runs for 94f8db61: the ratchets are unread.
- Scratch: `/tmp/claude-0/s/594797086082/scratchpad/t-11188JZI-1` (`world2.py`, `links.py`, `d.py`). The worktree's status prints nothing.

```
43 passed in 0.81s                                   (control, clone of 94f8db61)
blocks: 1 compared, 0 different | inventory 0 | 637 nonblank lines
mutate_once: len(fit) > 1 and not edited...          outcome: killed
mutate_once: lexists; followlinks                    outcome: invalid (twice)
cells 272 new != flat: 0
F9 applied: 43 passed (root), 43 passed (without CAP_DAC)
F9's test on the reviewed tool, without CAP_DAC:     1 failed, 42 passed
```
