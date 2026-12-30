# Do the readers answer the same on cut rows? (M1 of forge/specs/20261230-exam-prices-private-spec.md, task t-11759QAK)

**Answer: yes, the records of the two bases may be cut without breaking a reader measured here. `price.py --run` alone answers differently, as section 6 of the spec says: `unmeasured: no tokens`, never 0.**
**Two things rest on a stand-in: no real row is reused today (cut or not), and the `--resume` pick of new runs is proven on `main` only.**

## What was compared

Bases: `measure/runs/forge-roles/all` and `.../main` (real folders, for example `all/20261202-6` and `main/20261225-10`), each in two copies under the session's scratch folder: as it stands, and with every file passed through `run_share.cut`. No network, no harness launch, no tracked byte of a result changed. The cut changed only `runs.jsonl` and `scores.jsonl` (28 files in `all`, 54 in `main`) and left no file with a hit. `ASIS` and `CUT` below are the two copy roots; before comparing output, each root's path was replaced by one word.

## Readers marked M1

| Reader, command | Folders | Result | Positive control |
|---|---|---|---|
| `seeded.py score --root ROOT --set S --date D --rule all` and `--rule majority` | every day folder of both bases | same (all outputs and exit codes) | a `caught` mark set to `missed` by hand in the cut copy changes every output of a finished folder. The 12 folders of `main` without `finished.txt` answer `incomplete exam` on both copies; a `finished.txt` added by hand changes that answer in all 12 |
| `seeded.py score --root ROOT --set S --table --rule all` and `majority` | both bases | same | the same changed marks change all four outputs |
| `arm.py compare A.json B.json` | every row of both `runs.jsonl` sets, each against the first row and against the row before it, by `arm.fingerprint_of` and `arm.compare`; the command itself once per base | same (answers, and the command's output and exit code) | `effort` changed by hand in the cut rows changes answers |
| `price.py --run FOLDER --at 2026-12-30` | every day folder of both bases | differs, see below | not needed: the outputs differ |
| `seeded.reusable` (reuse of `old` and `bare`), real rows | both bases, every role, every judge model seen | same, but both empty: **not proven** | none possible: no score row of either base carries today's judge head |
| `seeded.reusable`, stand-in: today's head written into the `head` field of both copies alike | both bases | same run ids picked, and the picks are not empty | `status` changed by hand in the cut rows: every pick is gone, in `all` and in `main` |
| `--resume` (`seeded.resume_runs`), folders as they stand | both bases | same refusals: **not proven** that rows matter, a finished folder is refused before its rows decide | none |
| `--resume`, stand-in: one folder at a time given `cut.txt` in place of `finished.txt`, in both copies; then `reusable` for `new` and `check_drift` (harness version and rules digest stubbed), with the stand-in head | both bases | same run ids, same picks, same drift answers | the changed `status` changes the answers in both bases; picks of new runs are non-empty on `main`, and empty on both copies of `all`: the pick there is **not proven** |

The calls of `reusable`, `resume_runs` and `check_drift` were made in a script of the builder's own (scratch folder, not committed): `seeded.Exam` with its root set to a copy, arms and keys read from the worktree.

### The differing line of `price.py --run`

Every line of a run row. As it stands, with sums left out:

- `run N: <sum> USD (tariff <dates>; agree: yes)`, or `from <sum> to <sum> ... agree: no`, or `unmeasured: no rate for <model>`

Cut:

- `run N: unmeasured: no tokens`

No cut line gives a figure. The number of lines is the same. A row that had no price for want of a rate now says `no tokens` in place of `no rate for <model>`. The private copy holds the bytes as they stand, so it answers as before.

## Readers the spec calls an estimate, and `outcomes.py`

Confirmed by reading; the files they do read from the tree were also passed through `cut` in memory.

| Reader | What it opens | From the tracked tree | After `cut` |
|---|---|---|---|
| `mybooks/seeded/stage_cost.py --prepared D` | the arm folder and its transcripts, outside the tree | `measure/rates.yaml` (kept) | nothing to change |
| `runs/20261225-story-thin-2/tools/kind_price.py` | run folders by a fixed path outside the tree | nothing under `runs/forge-roles` | nothing to change |
| `mybooks/traps/trap_scan.py` | the arm folder; a traps folder it refuses inside the repository; `tree` also reads the standard prompts under `measure/mybooks` | those prompts, `traps.sha256` | prompts and the 6 files of `mybooks/traps`: unchanged |
| `free-path/road/*.py` | the arm folder and files beside the script; `lens.py` also `road/knowledge.json`, `install.py` a card given to it | those under `free-path` | 29 `json` and `yaml` files: unchanged |
| `ao3-wrapper/after.ps1` | the arm folder under a fixed path outside the tree; it only appends to the results folder | nothing | nothing to change |
| `ao3-wrapper/outcomes.py --res R` | `R/questions.md`, reply files, `R/tests-<run>/`, `ao3-wrapper/answers` | tracked copies of these names | `answers` unchanged; `questions.md`, run answers and `tests-*` files are kept or unchanged |

## Not measured

The readers section 6 gives to N2 (`status.py`, `summarise.py`, the writer of `seeded.py`), and `due` and `live`, which read no run row. A reader that builds a path at run time stays the blind spot the spec names.
