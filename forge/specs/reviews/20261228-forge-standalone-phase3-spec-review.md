# Review of the phase 3 spec (L-705ZSB, task t-11400ZSB, plan gate)

Reviewed: `forge/specs/20261228-forge-standalone-phase3-spec.md` at fe7661f98, in `C:/QAFactory/forge2-wt/read-ph3` (HEAD 53b7b6a9b, phase 2's N6 in it). Replacement texts R1 to R12 stand at the end.

## Verdict

spec: blocker -- eight blocking findings, each closed by a paste; the one tool, the manifest, the merge by git and the kept text hold
failure_class: spec

| Thing | verdict |
| --- | --- |
| N1 | verdict: fit_with_fixes -- `order` and `kept_name` have no caller yet, so they move to N3a (7); it takes the executable bit (9) |
| N2 | verdict: blocker -- 3, 7 |
| N3 | verdict: blocker -- 4, 5; two builders' tasks (7) |
| N4 | verdict: fit_with_fixes -- the paragraph Start is needed one node earlier (7) |
| N5 | verdict: blocker -- 1, 2, 5, 6 |
| N6 | verdict: blocker -- 8 |
| U1 | verdict: fit_with_fixes -- 10 |
| U2 | verdict: blocker -- 3 |
| U3 | verdict: fit_with_fixes -- 12 |
| U4 | verdict: fit |
| U5 | verdict: blocker -- 4 |
| U6 | verdict: fit_with_fixes -- F14 (12) |
| U7 | verdict: blocker -- 1 and 2 |
| U8 | verdict: fit -- a project's copy aimed at a neighbour fails on its own digests |

Edges:

1. verdict: fit_with_fixes -- the edit is never lost; 10 is the one gap.
2. verdict: blocker -- the person sees the three texts at the stop, but is not told that the page then holds two rules or loses the neighbour's wording; `lost` ("clashes apart") is blind there (3).
3. verdict: blocker -- five doors run, all open (1, 2). Of the four red checks three are confirmed by a run; `refs` judged nothing (no cards), so it is read only.
4. verdict: fit_with_fixes -- `.gitattributes`, `.gitignore`, settings hold and a second run of the same version ends at once; `AGENTS.md` does not (6).
5. verdict: blocker -- finding 4; the re-read before each write is right.
6. verdict: blocker -- 7.
7. verdict: fit_with_fixes -- `--settled CODE` is a second code for what the plan code already holds (11).
8. verdict: fit_with_fixes -- one function in `release_manifest.py` (9).

**Edge 1, updates 1.1, 1.2, 1.3.** Rule edited, the release rewords it in 1.2: row and kept text are the release's each time; the page keeps yours in 1.1, stops in 1.2 (kept: yours), keeps it in 1.3, or stops with 1.2's text as base if 1.3 changes it (both ran). Tool edited: row 1.0's digest with `from 1.0`, no kept text, the file yours, its difference shown each time. File deleted: the same row, the kept text as it was, the file away; the row goes when the release drops the file.

## Findings

Surface of 1 and 2: the revision at which a delivered text is read. Neighbours walked: `by` page, other page, deleted page, table, manifest edited, absent, brought back.

1. **`brought` excuses the project's own cuts with no update at all. Blocks (N5).** For a page that is not `by`, the draft counts the page "where it has its row's digest". Edit `forge/TESTING.md`: at the base it counts, at the head it does not, so every line of it is "the release's own cut". Ran: one rule deleted in an ordinary commit: today exit 1, draft `by the release: 1 lines`, exit 0. The skill `evidence` deleted whole: `95 lines`, exit 0. It holds for `forge/TESTING.md` and six skill pages. The same for a `by` page when its kept text is edited beside it, manifest untouched: exit 0. R1.
2. **`delivered` opens a raise. Blocks (N5).** Ceiling 50000 -> 90000 with the row's digest edited by hand: today red, draft exit 0. The manifest deleted in one commit (`project.py check`, `size_ratchet.py`, `rule_cuts.py` stay 0) and brought back with the raise: exit 0, by the words "or is absent". Another `version` and a row on both sides close both; an update's own commit stays green. Left: version and digest forged together, visible in the diff. R1.
3. **The guard is wrong in both directions. Blocks (N2).** (a) "none that a side took out is back" refuses clean merges: the project deleted a rule and the release moved it within the page, or the reverse. Git exits 0, the guard says `cannot join`, and its door asks for a hand merge at every release. (b) "Clashes apart" makes it silent after a kept clash: L6 leaves the rule twice, L10 and L4 leave the new wording out. One count over the whole text does both (ran: 14 cases, a planted loss). For L6 a better answer exists: move your line to the release's place first, then one copy remains (ran). R2.
4. **A cut run is not refused by the second one. Blocks (N3, U5).** Step 7 looks at paths "to write or delete". A path already written has P = N: F4 (`the person took the new text by hand`) or F12 (`recorded`), so it is not to be written and is never looked at. The run goes on over uncommitted files, against section 2 ("refuses on the dirty paths") and two rows of section 8. The temporary `<name>.forge-new` is in no undo. In a repository with no commit `git diff HEAD` ends with 128 (ran), and no row says what then. R3.
5. **A split table that does not join is met after the writing. Blocks (N3, N5).** The release takes over a row that the project's twin holds: `refs.py` exit 2, `both hold the row docs/*.md`, while `project.py check`, the closing check, is green. For `ci-jobs.json` that stops all of CI. The mirror in section 7: the project drops its twin row in the update's commit, and the base read (new general half, old twin) is exit 2, with no line that could answer it; today exit 0. So is a `ceilings` key whose row the release drops. R4, R1.
6. **A joined `AGENTS.md` is red. Blocks (N5).** `refs.py::agents_findings` allows pointer lines only: two lines of a project's text gave `AGENTS.md holds text, not a pointer`, with no door. It shows late: `refs` judges nothing before the first card or record. R5.
7. **Order and size of the nodes. Blocks (N1 to N4).** (a) `main` is not green after N2: a stub of `page_merge.py` with its row and test gave `vulture_ratchet.py` exit 1, `new: forge/tools/page_merge.py::function::merge`; control at the base 0. N1's `order` and `kept_name` have the same fault. (b) N3 is two tasks: 15 file cases, five version rows, about 30 refusals, a writer. Phase 2's N2 was estimated at 190 lines for `forge_build.py` and landed at 317; at that rate N3 is about 430. (c) N3's DoD installs into an empty repository, but Start stands in N4's section. The split gives seven nodes where the brief says 5 or 6; that is the Lead's to accept. R6.
8. **`prove` loses the parts. Blocks (N6).** An install without `--part` brings the core alone, so `release-tree` would test what `release-tree-core` tests, and the tests of `api` and `other-vendor` would run in no release. R7.
9. **The executable bit is left to a printed line. Fix before merge.** The measurements say such a line is missed, and the start in this tree still gives 100644 for both git hooks (ran on Windows). `git add -N`, then `git update-index --chmod=+x` keeps 100755 through a later `git add -A` (ran). One function for the start, the install and the update; it also mends a project that lost the bit. R8.
10. **A rule moved into a page that stays yours disappears. Fix before merge.** The release moves a line from `CLAUDE.md` to `forge/TESTING.md`; the project edited `TESTING.md` (F7) or deleted it (F8). By the tables the line leaves the first page and never comes to the second; section 7 then calls it the release's cut. Traced, not run. R9.
11. **`--settled CODE` is more than the need. Fix before merge.** The plan code covers the release's digest and each row's bytes before and after, so it already refuses a write over clashes that changed. A plain word `--keep-mine` on the dry run does the same: the plan shows each clash, and only that plan gives the code. Loss: the word can be typed before the clashes were seen; writing still needs the code printed beside them. `code_of` and one form of text go. R10. Also cut: "all of its files deleted: the part has left"; F8 and `is not whole` already tell it. Loss: two rows stay in the manifest, and the person sets the part's key to null. The rest answers a named need.
12. **Small gaps a builder would guess. Fix before merge.** The start's targets and options are not in the plan; F14's row must not get `by`; `forge/delivered/*.txt` is ignored in a project with `*.txt` (ran) and is no "release path"; "the release's text taken: L3" is untrue for L10, which stops again (ran). R11.

## Seam and class notes

class completeness: axis 1 walked: manifest readers (start, build, install, `project.py`, `rule_cuts.py`), base readers of split tables (`size_ratchet.run`, `rule_cuts.run`, `ci.check`, `refs.base_findings`; `crap_ratchet`, `go_checks`, `carry`, `snapshot` read the head alone). Moves walked: within a page, to another page, into a held-back page.

- Q1, Q2: blocker -- 1 to 5. Q3: fit. Q4: fit_with_fixes -- R1, R9. Q8, Q9, Q11, Q12: fit.
- Q5: fit_with_fixes -- 460 test lines against 735 code lines, both estimates, no branch cut yet (adds 0); no row covers the doors of 1 and 2 (R12).
- Q6: fit -- none found: `merge-file` over `forge/` finds only records. Q7: fit_with_fixes -- 7.
- Q10: fit -- no frame spec touched; variety: a project built otherwise is refused with a door or stays its own, except 6.
- Readers: fit_with_fixes -- `refs.py::agents_findings` is missing (R5). Base fe7661f98 is on local main; `origin/main` was not fetched.
- Forks: Q1 (a) fit; Q2 (a) fit in the form of R10; Q3 (a) fit (M2). Rulings of the brief: none proved wrong.

## Spot-checks

- An update's commit that drops a rule, raises a ceiling and drops a CI row: today `rule_cuts` 1, `size_ratchet` 1, `ci check` 1; draft 0, 0, 0; R1 0, 0, 0. With the project's cuts beside it: the draft names `CLAUDE.md` and misses `TESTING.md`; R1 names both.
- With `forge/delivered/` in a project `refs`, `words`, `size`, `lint`, `clone`, `suppress`, `vulture`, `landing`, `worklist` end with 0. The general table has the cost row of `forge/project/budgets.json`.

probe: none -- plan gate, no product code; the drafts of section 7 and of the guard were emulated in scratch.

## Trail

Read whole: the spec, the brief, the measurements, `start_project.py`, `forge_build.py`, `project.py`, `rule_cuts.py`, `size_ratchet.py`; in part: the plan, the phase 2 spec (sections 4, 10), `ratchets.py`, `ci.py`, `refs.py`, `ties.py`, `words.py`, `session_start.py`.

Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/255155151051/scratchpad/t-11400ZSB-1`: a release (151 files), projects `P` and `Q`, a clone `H`; `sec7.py` lays section 7 over the project's tools (`FIX=1` is R1), `mrg.py` and `lost.py` the merge, `guard.py` R2's count. Runs: `python -B ../sec7.py rule_cuts --base base` and `size_ratchet`, `ci check` alike. Lines printed:

```
draft, TESTING.md rule deleted: by the release: 1 lines | cuts: 0 fragments, 0 ids gone, 0 covered | exit 0
R1, the same:                   by the release: 0 lines | cuts: 1 fragments, 0 ids gone, 0 covered | exit 1
draft, twin row taken over:     cannot judge: 2f85df60eeff:forge/budgets.json and forge/project/budgets.json: both hold the row docs | exit 2
guard.py, last run:
kept L6: plain exit 1; does not come []; stands though one side took it out ['r2']
kept L10: plain exit 1; does not come ['N4']; stands though one side took it out ['r4']
planted loss of N4: does not come ['N4']; stands though one side took it out []
```

## Replacement texts

replacement texts: R1 to R12 re-read; not re-read: none. R1 (`delivered`, `brought`) and the count of R2 were run on the inputs above. The rest was traced by reading, R1's fallback for halves that do not join among it.

**R1. Section 7, the first three bullets.**

- `project.delivered(root, base, head, rel)`: true when both revisions hold a manifest, its `version` differs between them, both manifests have a row of `rel` with different digests, and the bytes of `rel` at `head` give the digest of the head's row. Anything else is false. No manifest at the base is false too: an install has no general half there to compare.
- `project.rows(root, table, rev, brought_to=None)`: with a head given and `delivered` true, the general half is read there, the project's half at `rev`. Where these two do not join (`Broken`), both halves are read at `rev`, as today: a change is then asked for, and the check never ends with 2 because of the mix. No general file at `rev`: None, as today. Passed on by `ratchets.table` and `ci.jobs`; used by the base reads of `size_ratchet.run`, `rule_cuts.run`, `ci.check`, `refs.base_findings`. The project's own change of a twin, and a general table it edited, are judged as before.
- `rule_cuts.py::brought(root, base)`: empty when a manifest is absent at the base or at the head, or when both have one `version`: a commit without an update is judged as today. Else the delivered text of a page of the rule set at a revision is its kept text (a row with `by`) or the page itself (any other row), and only when those bytes give the digest of its row there. A page that has a row at the head but no such text there (edited, or deleted by the project) is left out on both sides, so its cuts are the project's. Lines (normal form, casefolded) and carry ids of the base's delivered texts that the head's lack are the release's own cuts: skipped, and counted in one line, `by the release: <n> lines, <m> ids`.

Section 1, the end of "Direction of error": Adversarial inputs: a hand edit of `forge/delivered/` (the next update refuses on its digest, and a range without a new version excuses nothing); a hand edit of the manifest (a digest alone excuses nothing; a version and digests forged together would, and stand in the diff of a file only the tool writes: discipline, detector: the review of the pull request).

**R2. Section 4, "The guard", its first sentences up to "For the JSON files also".**

**The guard.** `lost(mine, base, theirs, text)` counts each line in the whole result and does not take git's word. For a line that stands x times in the project's page, y in the base, z in the release's: it must stand at least max(x, z) times where both sides added it, else at least x + z - y (never below 0). It may stand at most min(x, z) times where both sides took it out, else at most x + z - y.

- Fewer: on a page with no clash the update stops, `cannot join <page>`; `door: put your lines into the release's file, commit, run again`. With `--keep-mine` a line of the release that belongs to a clash is expected here, and the plan names it: `does not come: <page>: <line>`; any other missing line stops the update.
- More, where a side had taken the line out: never a stop. The plan names it: `stands, though one side took it out: <page>: <line>`. This is a rule that one side deleted and the other moved, and a rule you changed and the release moved (L6): the page then holds both.

Row L6, its last column: as L5, and `the release has the delivered text in <page>`, found by equal text over its line pages; `to keep one copy, move your line to that place first`.

Row L8a: the project deleted it, the release moved it within the page, or the reverse | it stands at the new place | `stands, though one side took it out`.

**R3. Section 2, step 7 and the end of "The writer"; section 8.**

7. `place_faults(target, rows)`: links, folders, names, git's state (section 8). The clean check covers every path that the standing manifest names, every path of the incoming one that belongs to the core or to a part that is here or is named by `--part` (never the part `page`: `README.md` and `LICENSE` are the project's), `forge/delivered/`, the data file and the manifest, not only the paths to write: a run that was cut leaves files that F4 and F12 would take for text brought by hand. The same version with the same digest and no `--part` ended in step 3.

An `OSError` stops it: `not finished: <path>: <why>; written: <n> of <m>`, then the undo: `git restore --source=HEAD --worktree -- <the paths HEAD has>`, and `remove: <the new paths, and each <name>.forge-new>`. The manifest is still the old one. The next run finds the paths dirty and refuses with two doors: `commit what is yours, or, after a run that was cut:` and the same undo.

Section 8, the row "a path to write or delete that is changed, ...": a path of step 7 that is changed, staged, untracked or ignored by git, or a `<name>.forge-new` beside one | refused, all named. A path is clean when `git ls-files` has it and `git diff --name-only HEAD` does not name it, or when neither the disk nor git has it | U5

Section 8, the row "a dirty path the plan does not touch": a dirty path outside the list of step 7 | nothing | --

Section 8, a new row: a repository with no commit where a path of the release stands or is staged | refused; door: make the first commit of your files | U5

**R4. Section 2, step 4.**

4. `stores_fault(target)`: `worklist.read_store`, `words.read_halves` and `project.load` of the incoming tools on the project's files, those that stand; then each table of `project.TABLES`: the text that will stand after the run, joined with the project's half under `forge/project/`. An error is a refusal. For a store the line holds the schema the file names and the one the tool expects; for a table, the reader's own line (it names both files and the row or key), `door: change forge/project/<file> there, commit, run again`.

**R5. Section 7, a new bullet; section 11, a new row.**

- `refs.py::agents_findings` judges `AGENTS.md` at the forge's home only. Elsewhere the page holds the project's own text beside the forge's pointers, and one line says `AGENTS.md not judged: a page of the project`.

| `refs.py::agents_findings` | `refs.check`; `test_refs.py` | N5: outside the home a note, no red |

**R6. Section 12, the nodes.**

N1's list of functions: `fault(doc)`, `read(raw)`, `digest_of(rows)`, `rendered(head, rows)`, `mark_exec(root, rows)`. `order` and `kept_name` come with their first caller, in N3a.

N2, added at the end: The node is accepted on its branch and lands in one pull request with N3a, its first caller: alone, the row `vulture` is red on `merge`.

| Node | Code | Tests |
| --- | --- | --- |
| N3a the plan | 150 | 90 |
| N3b the writing | 110 | 60 |

**N3a. The plan.** owns: `forge/tools/{install,release_manifest}.py`, `forge/tests/test_install.py`. given: N2's branch.
Steps 1 to 6 and 8 of section 2, sections 3 and 6, `order`, `kept_name`. The tool prints the plan and its code; `--write` is not there yet. Until N4 every F12 whose bytes differ and every missing key is refused by name, `--part` is not there, and a new project gets the core. Read, judge, rows and print are functions apart. DoD also: the plan of an install into an empty repository and of an update, on Windows, output in the report. Otherwise: a case none of F1 to F15 names -> the file stays the project's, is shown and reported.

**N3b. The writing.** owns: `forge/tools/install.py`, `forge/tests/test_install.py`.
Steps 7 and 9, the writer, the closing check, section 8, and the paragraph Start of section 5. DoD also: an install into an empty repository, an update of it, and an update cut at a file held open, undone by the printed lines, on Windows, output in the report. Otherwise: a refusal section 8 does not name -> nothing is written, the line says what was met.

N4's text gains: without the paragraph Start, which N3b built.

**R7. Section 10, the paragraph on `prove`, its first sentence.**

`forge_build.py prove`: its first commit is made by `install.py` into an empty repository, with `--part` for each part the built release holds, so `release-tree` still runs the tests of all parts and `release-tree-core` those of the core;

**R8. Section 2, closing check (d); section 8, the row "the executable bit"; section 12, N1.**

(d) `not judged: tests, CI rows, your own tools; run python -B forge/tools/ci.py --local`, and the command to stage: `git add -A -- <top names>`.

Before (d) `release_manifest.mark_exec(root, rows)` runs: for the rows with `exec` whose files stand, `git add -N -- <those the index lacks>`, then `git update-index --chmod=+x -- <all of them>`. It sets a mode in the index and stages no content, and a later `git add -A` keeps the mode on Windows too. What git refuses is printed with the command to run by hand.

| the executable bit | set in the index by `mark_exec`, on every system, at the start, the install and each update; so a bit lost earlier comes back. On Linux the writer sets it on the disk too | -- |

N1 gains: `mark_exec` moves here from `start_project.py`, where phase 2's N6 puts it; `start_project.py` calls it after its last write.

**R9. Section 3, a new point under the table.**

- A line that leaves a page because the release moved it into a file that stays the project's (F7) or stays away (F8) is named: `leaves <page>; the release has it in <file>, which stays yours: put it there by hand if you want it`. Found by equal text (normal form) of each line that goes from a line page over the release's files that do not come.

**R10. In place of `--settled`.**

Section 2, the command: `python -B RELEASE/forge/tools/install.py PROJECT [--part ID]... [--keep-mine] [--write PLAN]`

Section 4, the heading of the merge: `page_merge.merge(mine, base, theirs, keep_mine)`; its step 5: With `keep_mine` the call has `--ours`: each clash keeps the project's lines, all else merges as before.

Section 4, "The answer", from "The next run" to the end of the two points: The next run:

- the release's text taken, no other clash at that place: L3, nothing waits;
- a line kept or rewritten, or a clash of the kind L10: it stops again and says `to keep your pages as they are at these places, add --keep-mine`. With that word the plan shows every clash with its three texts, what does not come and what stands twice (the guard), and gives the plan code; `--keep-mine --write <code>` writes it. A page or a release that changed since gives another code, so nobody settles a line that was not shown.

"After that run the kept text ..." stays. N2 gives N3a `merge`, `lost`, `counts`. In section 10 `--settled` becomes `--keep-mine`. Section 13, Q2 (a): The page holds the text, the word `--keep-mine` on the dry run shows every clash beside the plan code -- recommended: no new file, no second code.

Section 5, Parts, the row "all of its files deleted" goes; the row "one of its files deleted" becomes: one or all of its files deleted | F8; `part <id> is not whole: <paths>`; a key of the data file that names one of them is named too, the person sets it to null. The row "a part gone from the release" then reads: F9, F10; the id goes, and its keys that name its files become null.

**R11. Small texts.**

- Section 2, step 8, added: On an install the plan also lists the files the start will make (`start_project.targets_of`), and its code covers them and the options handed to it.
- F14, the last column: D stays, and the row gets no `by` until the project's file equals a delivered text.
- Section 8, the row "a release path that git ignores": a path the run will write that git ignores, `forge/delivered/` among them (`.claude/` or `*.txt` in the project's `.gitignore`) | the plan names it (`git check-ignore --no-index`): `not in your commits; change that line, or git add -f` | U2

**R12. Section 10, added to the row of `test_rule_cuts.py`, `test_budgets.py`, `test_project.py`.**

With no update in the range, each red as today: a rule cut in a page that is not `by`; a rule cut in a page and in its kept text; a ceiling raised with its digest in the manifest edited; the manifest taken out at the base and brought back with a raise. A twin row dropped in the update's commit because the release took it over: not exit 2.
