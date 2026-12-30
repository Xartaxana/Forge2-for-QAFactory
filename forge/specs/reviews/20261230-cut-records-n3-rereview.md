# Re-review of N3's fixes, first review of N4 (row F33, t-11774QAK)

Read at 53e71e9b3 of `w/run-sums-20261230`.

A, the fixes F1 to F9 (a18981790): fit_with_fixes -- all nine close their findings; three words of my own texts need mending (R1 to R3)
B, node N4 (the CI row `run-sums`): fit_with_fixes -- red and green where it must be; its door line leaves two people stuck and says what the check does not do (R4), two rows of mechanisms.json (R5, R6)

## Findings (all: fix before merge, none blocks)

**R1. The runbook, exit 1** (`measure/mybooks/seeded/runbook.md`:214). A file another program holds while `strip` reads it is printed as `<path>: absent`, with no `left` (tried with an exclusive handle). The page names only `left` and `changed or not writable`, so the operator has no line for it. And `[private]` put without quotes into a JSON row gives `torn row, left`; with quotes the file is clean. Exits 0 and 3 read right.
**R2.** `20261227-story-walk-price/README.md`:24: `the same` puts one end of the range on the public estimate exactly.
**R3.** `20261226-story-thin-3/README.md`:80: two empty lines, from my text.
**R4. The door line** (`measure/tools/run_share.py`:78). (a) `this check reads the last one alone` is not so: it reads the files on disk. In a scratch clone `ci.py --local --head HEAD --only run-sums` was green on a commit with sums whose cut was not committed. The pre-push hook judges a linked worktree in place (its own text; the hook was not run), so there the sums would go out. (b) For a file `strip` cannot cut (`left`) and for a stop somebody set, the line names no road.
**R5.** `forge/project/mechanisms.json`, row `measure/tools/run_share.py`: `skip` still says the job `is not built`. R4 adds one line to the script, so its count becomes 469.
**R6.** Same file, row `ci:run-sums`: the check took 24 to 31 s here in three runs, 49 s in a new clone; the detector does not name its blind spots.

## Asked

1. Red on a tracked file with a sum: yes. In a scratch clone one priced row, one `.csv` and one unknown key were committed: `FAIL run-sums (exit 1)`, each file named with its line, no value printed. Green on this tree.
2. Enough for a person at a push: not yet, R4. The hook prints the whole output on red, the door last.
3. No setting, no network: safe. With an empty home and no remote `check` ran to the same answers; only `strip` stops there, exit 3, nothing cut.
4. The coordinator's page still says the rule: the brackets name tokens, money and limit readings, so `spend` alone loses nothing; `a file` for `a tracked file` is only stricter; shares and request counts stay. The three pages stand at 63,186 of 63,187 bytes: no word can be added.
5. The speed change: every amount, limit and decimal pattern needs a digit, so a line without one had no hit before; the KEEP matchers are the same, built once. Your comparison of 12,636 files was not repeated.

## Texts

R1
Replace in `measure/mybooks/seeded/runbook.md`:
````
Exit 1: the lines with `left` name the files not cut. `changed or not writable`: close
````
with:
````
Exit 1: the lines with `left` or `absent` name the files not cut. `absent` or `changed or not writable`: close
````

R1
Replace in `measure/mybooks/seeded/runbook.md`:
````
in place of each sum by hand, then run `strip` again
````
with:
````
in place of each sum by hand (in a `.json` or `.jsonl` file with its quotes, `"[private]"`), then run `strip` again
````

R2
Replace in `measure/runs/20261227-story-walk-price/README.md`:
````
| leading agent | the same or a little above |
````
with:
````
| leading agent | about the same or a little above it |
````

R3
Replace in `measure/runs/20261226-story-thin-3/README.md`:
````
their share of the price in the reading under it.


| kind of brief
````
with:
````
their share of the price in the reading under it.

| kind of brief
````

R4
Replace in `measure/tools/run_share.py`:
````
DOOR = ("door: python -B measure/tools/run_share.py strip <folder>, before the folder's first commit; a branch whose earlier commit holds "
        "the sums is rebuilt without that commit before the push: this check reads the last one alone")
````
with:
````
DOOR = ("door: python -B measure/tools/run_share.py strip <folder or file>; a file it still names: `send <file> --as <its path>` by the same tool, then "
        "`[private]` by hand for each sum; a stop or a made-up number, no sum of a run: a row in STOPS or KEEP of run_share.py. This check reads the files "
        "as they stand here, never the commits: commit the cut, and rebuild the branch so that none of its commits holds the sums, before the push")
````

R5
Replace in `forge/project/mechanisms.json`:
````
run by hand, on discipline alone; the job `run-sums` that runs `check` before a push is not built (spec node N4).
````
with:
````
`strip` is run by hand; a skipped run is caught by the job `run-sums` (row ci:run-sums), but for a sum in a form the tool does not know and a sum that stands only in an earlier commit.
````

R5
Replace in `forge/project/mechanisms.json`:
````
468 nonblank lines (read: grep -c .)
````
with:
````
469 nonblank lines (read: grep -c .)
````

R6
Replace in `forge/project/mechanisms.json`:
````
about 20 s of each push on Windows (19 s measured by hand, 30.12.2026)
````
with:
````
20 to 30 s of each push on Windows (19 to 31 s in four runs of 30.12.2026, 49 s in a first run of a new clone)
````

R6
Replace in `forge/project/mechanisms.json`:
````
holds the check itself: a folder with sums gives exit 1"
````
with:
````
holds the check itself: a folder with sums gives exit 1; none for a sum in a form the tool does not know or only in an earlier commit"
````

replacement texts: R1 to R6 re-read. Applied together in the scratch clone: each old text stands once, `24 passed`, `check` exit 0 on the tree and exit 1 with the new door on a sum put back, `refs` green, `ci.py check` ok.

## Standing questions

- Spec (Q1): fit; the sentence the spec wanted on the page is the door line, as you ruled. Silent points (Q2): R4. Seams (Q3): fit, one row added at each list's end or beside its kind
- Class (Q4) completeness: surface, what each exit and red line tells a person; walked: held file, unknown kind, unknown key, torn row, a set stop, no setting, an uncommitted cut, an earlier commit
- Tests (Q5): fit; the one word added to a standing row (`door: `) is enough, no new row needed
- Duplication (Q6): none found: read the five files' diff and `glob_match`. Code quality (Q7): fit. Hygiene (Q8): `git diff --check` clean on my texts
- Ratchets (Q9): no ratchet row in the diff; the CI run was not attached, not judged
- Architecture (Q10): the commit names no AR-n; I saw none touched. VARIETY: an unknown file kind is red and named; its road is R4. Roles and code (Q11), one road (Q12): fit
- Factory node: n/a -- `measure/` and `forge/project/` are this project's own
- otherwise: a stop somebody set, met by the row: red, no road before R4

## Trail

Read: the dispatch, the first verdict, the measuring part of a18981790, the N4 diff, spec N4, `run_share.py`, parts of `ci.py` and of the pre-push hook. Nothing written in the worktree, nothing sent, the setting not opened. Ratios of F4 not recounted.
Control: `measure/tests/test_run_share.py`, `24 passed`.
probe: none -- three calls of `mutate_once.py` in the scratch clone ended `outcome: invalid`: I gave `--test` a file with no `::name`, so no mutant was written; the cap of three is spent. By reading, dropping the door or its `changed` half fails the test's `"door: " in out`.
