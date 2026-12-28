# Plan review of node N7, starting a project (t-11278ZSB, L-705ZSB)

N7 draft at 0d58c74a3: blocker -- F1 blocks; F2 to F8 are fixed in the same round; the design holds
failure_class: tooling (the designer had no shell; F1 shows only in a run)
class completeness: axis 1 walked (one reader, one rule "exists, refuse", one creating function for stores and starters); neighbours walked: folder, empty file, half-written file, bare repository, subfolder, CRLF clone

Method: `start_project.py` was prototyped (starters cut from the draft's own section 3) and 4.2 applied to `journal.py`, in a scratch clone of `w/t-11261ZSB` at 66689bbf8.

## Findings

**F1. Blocks. Section 5, rows 6 and 8: the commands as written are refused.** The section forbids the builder to change an expectation, so he would stop.
- Row 6, `BASE` alone: `missing: owns`, exit 1, no id. With `--owns "forge/x.py (new)"`: exit 0, `task: t-1KZK`, `"seed": "first_task 1; largest t-0 from journal"`.
- Row 8, the listed flags: `refused: text is empty`, exit 2; and `--session` after `add` is an unknown argument. With `--text` and `--session` before `add`: exit 0, `list` names the id.

Replace the command cells:
- 6: `` `dispatch.py new` for a builder (`BASE` of `test_token_tools.py`, whose session is `s1`, plus `--owns "forge/x.py (new)"`) ``
- 8: `` `worklist.py --session s1 add` with kind `task`, topic `product`, source `session:s1`, `--feature start`, `--title-ru`, `--text` and `--priority P1` ``

**F2. Section 10, commits: `ties.py --home` is a narrow command and is red from commit 2 to commit 4.** After the journal change alone: three `stale:` lines, exit 1. `ties.py --update` then removed exactly three rows.
Replace the commits line: "commits: 1) the data file in the fixtures of section 7, tools unchanged, tests green; 2) `journal.py` with J1 to J3 and H1, and `ties.py --update` in the same commit (three rows out); 3) `start_project.py`, its mechanism row, S1 to S4 and W1; 4) after main is merged in, `ties.py --home`, and `--update` only if it names a stale row."

**F3. Section 10, narrow commands: two owned test files are never run.** H1 (`test_home.py`) and the first-issue root of `test_dispatch_paths.py` (its helper `fresh`, called by `test_duties`) have no command.
Add:
- `python -B -m pytest -q forge/tests/test_home.py -k journal_home_keys` (H1 is named `test_journal_home_keys`)
- `python -B -m pytest -q forge/tests/test_dispatch_paths.py -k duties`

DoD: "the four pytest commands" becomes "the six pytest commands".

**F4. Section 7, S2 and S3: a row built from the tool's own `TARGETS` cannot fail.** Take a target out of the look and the parameter leaves with it; reorder the list and the expected order moves too.
Add after S3: "The eight paths stand in the test as a literal list in the order of 2.3, never read from `TARGETS`."

**F5. Sections 2.4 and 6: a product name can turn `words.py check` red from the data file.** `project.json` is itself judged as a rule file. `--product "Acme D-5"`: `red: forge/project/project.json:35: D-5 no such record`, and line 36; exit 1. `W-12` the same; `P5` stays green, as drafted.
- 2.4, add at the end: "In the row itself a name that holds `W-<n>` or `D-<n>` is read as a citation too: `words.py check` names the lines of `label` and `plan`. The name is not refused; the project words those two fields otherwise."
- 6, that row's outcome: "written as given in the row; `words.py check` stays green, except for a name that holds `W-<n>` or `D-<n>` (2.4)".

**F6. Section 2.3, a fault after the look: a half-written file is not named for removal.** `words.py::create_empty` opens with `xb`, then writes. A full disk leaves an empty file that `written:` omits; the person removes what is listed, and the next run is refused (read from code, not run).
Add to that bullet: "On an `OSError` the last clause is `remove what is written, and <path> if it stands, then run again`: the file may have been opened and not filled. When `create_empty` returns its text, the clause stays as above, since that file is another run's."

**F7. Section 5: N3's request to this node has no row.** N3's draft (section 14, notes for other nodes) asks that the scratch project run `refs.py check` empty, after a first record and after a first card. N7 was written before it and holds only the first.
Add row 9: "`refs.py check` after row 8, and once more after a tracked page under `forge/specs/` with one card heading `A1` | exit 0 both times; the first prints `no cards yet: card ids not judged` (N3, 3.1) **[unrun]**". In W1 "rows 1 to 8" becomes "rows 1 to 9", in the DoD "the eight rows" becomes "the nine rows".

**F8. Two statements about existing code are inexact.**
- 3, "No label is read by code; the kind `milestone` is." `worklist.py` also reads `question` (lines 700, 927, 1026) and `idea` (705). Replace: "No label is read by code; three kinds are: `milestone`, `question` and `idea`, so these ids stay."
- 7, "the roots carry N5's data file". In `test_journal_first_issue` the row with no repository makes its root by `root.mkdir()`, not by `repo`, which N5 fills. Replace: "seven roots come from `repo`, which carries N5's data file; the root with no repository gets `helpers.data_file()` from N5 or, if not, from this builder: without it the row refuses for another cause than its own."

replacement texts: F1 to F8 re-read; F1 run with exactly these arguments; F2's `--update` run; F6 traced on a full disk, a file in place of `forge/project`, and a race. Not run: F3's names (H1 does not exist yet), F7 (waits for N3).

## The walk: what waits for which node

| Row | Today, on N6 | Waits for |
| --- | --- | --- |
| 1 | exit 0, the five lines, `green, 23 keys` | nothing |
| 2 | exit 0, the BOOT page printed; also `factory design:` and `old factory repos:`, no project page | N4 |
| 3 | exit 0, `0 citations`, no `red:` | nothing |
| 4 | both exit 0; `list` prints nothing | nothing |
| 5 | exit 2, `cannot judge: ... no card heading` | N3 |
| 6 | exit 0 with F1 | N5 changes what it reads |
| 7 | exit 0, `t-1KZK@s1` | nothing |
| 8 | exit 0 with F1 | nothing |

N2 is needed only for `helpers.data_file`, if N4 has not written it. Every [unrun] row was run but 5; row 2 only in its present form.

## Edges

- Targets: a folder and an empty file named together, nothing created. Cut before writes 0, 1, 4, 7: the next run goes through at 0, else names exactly what stands.
- No folder, no repository, linked worktree: exit 2, nothing created. No commit, space and Cyrillic: work. `forge/project` or `forge` a file: exit 1, `written: none`.
- 4.2: 21 inputs, all as the table says: 1; 41; 500; 901 at home, 41 away; 71 by `--seed-from` with `null`; both refusals; `first_task` absent or `"1"` with an `issued` line: issued; `forge_home` absent or null: refused.
- Two clones: `s36` and `s49` share a tag, both get `t-1HSJ`; `open` prints the collision.
- 4.4: 28 calls (events, refusals, `open`, `read`, `rejects`) on the base's `journal.py` and the changed one, with a sound file, none, and `{`: no difference. The accept with a branch waits for N4.
- A broken file stops only a new id: exit 2, the door named, no journal line. No session here is stopped beyond the draft.
- 4.3: the largest id is 11281 in the journals, 11213 in the owner words, and `forge-words.yaml` is empty: the number is the same.
- Starters: parse, pass `words.py`, `worklist.py`, `project.py`, `digest.py`; name nothing of this repository.
- Functions of 2.6: present on N6 with these signatures; `data_file(**changes)` stands alike in N2 and N4.

## Verdict lines

- Q1 fit to the frame: fit -- `worklist-rows.yaml` is added by the ruled F1
- Q2 silent points: fit_with_fixes -- F6
- Q3 seams: fit -- `journal.py` touched locally; shared test files in sequence after N4 and N5
- Q4 class-wide: fit_with_fixes -- F5
- Q5 tests: fit_with_fixes -- F3, F4. About 147 test lines against 168 code lines (`estimate`; no branch cut, so nothing to add); within TESTING item 5. The prototype and the starters' 43 lines fit 135. Nothing to cut
- Q6 duplication and consistency: none found: grepped `clone_ids`, `create_empty`, `issue(`; one creator, one reader
- Q7 code quality: fit -- `first_number` split out; no function near 60 lines
- Q8 hygiene: fit -- the seal holds in a CRLF clone
- Q9 ratchets: fit -- three ties rows leave, none added
- Q10 architecture: fit -- I3, I4, I7 walked; VARIETY: no unknown value stops a stage; an unknown git answer is said and passed
- Q11 role judgment in code: fit -- the starters are craft pages the project rewrites
- Q12 one road: fit -- keys and pages only, no project name in general code
- factory node: n/a -- no file under `factory/`
- otherwise: fit -- tried: a subfolder and a bare repository as root (taken as given, nothing overwritten), language `de`, product `W-12` (F5), an unknown key (id issued), a cut run (named)
- builder's cap: fit -- one card; the split in section 10 is a sound exit
- readers: fit -- own search with the draft's pattern: `journal.py`, tests, `dispatch.py` three lines, `replay.py` one. Positive control: `open_tasks` over the same roots found `session_start.py` and `snapshot.py`
- probe: none -- a plan gate

## Spot-checks

- Existing rows broken by the change: 23 in `test_token_tools.py -k "issue or journal or clone or prepare"`. Each is a direct call listed in section 7 or a root whose id comes from `dispatch.py new` (N5's fixtures).
- `test_journal_dispatch.py`: no failure. `test_dispatch_paths.py`, `test_writers_model.py`: red without the data file N5 brings (its 8.1; the draft's contradiction 4).
- `refs.py check`, `size_ratchet.py`, `vulture_ratchet.py` with the new file: exit 0.

## Trail

- Read whole: the draft, `journal.py`, `project.py`, `project.json`. In part: frame part 1 (sections 1, 4, 6), part 2 (3.3 to 3.5, 5, notes), N3 (3.1, notes), N4 and N5 (by Grep, N5 3.8 and 8), N6 (by Grep), `words.py`, `worklist.py`, `dispatch.py::section`, TESTING item 5. Not read: N1's, N13's and N15's drafts.
- Run, all under `scratchpad/t-11278ZSB-1`: `walk.sh`, `walk2.sh`, `walk3.sh` (section 5), `edges.sh` (roots, cuts, names), `jt.py` (4.2), `cmp.py` (4.4), `more.sh` (clones, broken file); the pytest selections and ratchets above.
- Not run: accept with a branch and a broken file (N4), row 5 (N3), a full disk, CI.
