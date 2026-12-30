# Phase 1, the fix round after the other vendor's review (L-705ZSB)

Verdict and marks: `forge/specs/reviews/20261228-forge-standalone-phase1-other-vendor-review.md`. This round holds the real findings on code. The rule texts are the Lead's, on the same branch after the builder. Eleven small items; each is a few lines, no new module, no new key.

Invariant of the round: a refusal names the thing that is wrong and a door that works, in a project that is not this one too. No item changes what is accepted today, except A3, F and H, which say so.

| # | Place | Today | Wanted |
| --- | --- | --- | --- |
| A1 | `words.py::id_cause` | an unreadable registry gives `not in forge/owner-words.yaml or the registry is unreadable`; the reader's error and its file are lost | the cause is `the registry cannot be read: <the text read_halves gave>`; an id that is in neither file: `not in <either file's name> nor <the other's>` |
| A2 | the doors after that cause: `worklist.py::resolve_refusal`, `ratchets.py::resolve`, `pre-push::clearance_refusal` | each tells the reader to cite another id or to record one | for the unreadable cause one door, a constant beside `NO_RECORD_DOOR`: repair the file the text names (`words.py check` lists what is wrong), then run again. One helper in `words.py` picks the door from the cause, so the three callers do not each compare strings; `ratchets.RESOLVE_DOOR` stays for the other causes |
| A3 | `words.py::resolve_id` | an id that both files hold with different records gives one of the two | None, as for an absent id. An equal copy left by a cut promote still resolves |
| B | `ratchets.py::suffixed` | a path that ends in the suffix is taken for a file: a folder `checks.py/` loses its files | such a path gives both patterns, the path itself and `<path>/**/*<suffix>`; `files_of` drops what is no file |
| C | `project.py::DOOR` | `restore it from git, or write a new one with forge/tools/start_project.py` | `restore it from git; start_project.py writes one only in a folder that has no project yet` |
| D | `dispatch_line.py::body` | a busy journal gets the door "prepare it" | `journal busy` in the cause: the door is the whole command to run again, `python -B forge/tools/journal.py --event dispatch --task <task> --session <sid> --by lead --note="<text>"`, filled. Every other cause keeps today's door |
| E | `refs.py::card_states` | a shipped file of the forge with `# card: B1` answers for the project's own card B1 | outside the home a file that `shipped(own, rel)` names is no evidence; at home nothing changes |
| F | `journal.py::BLOCKER` | `blocker: none -- all fit` counts as a blocker | `none` or `0` followed by blanks and `--` is clear too; `blocker: none of the fixes hold` still counts |
| G | `band.py::rates_tag` | the cache tag tells only that a price module is loaded | the tag holds the module file's path, time and size as it holds the rates file's; no module: as today |
| H | `rule_cuts.py::changed` | a file deleted in the range is listed as changed, so `rule-to-code:` may name a file that is gone | a deleted file is not listed. Look at the function's other callers first: where one needs deletions, say so in the report and keep its list |
| I | `pre-push::DOORS`, `read_cfg`, `other_remote`, `release_refusal` | the door of the remote file names two of its three fields; the doors show `owner-word: <words> <date>` though the reader wants the marks | the door names `origin`, `measure_cleared` (`null` until the owner answers) and `old_roots` (`[]` when none); every text that shows the line shows it as `owner-word: «<words>» <YYYY-MM-DD>` |
| J | `pre-push::step_irreversible` | a repository with no `refs/heads/main`: git's own error and the door "fix git" | the refusal `no branch main here`, door: a forge project's trunk is named `main`: `git branch -m <your trunk> main`, or in a clone that has only another branch `git fetch origin main:main` |
| K | `start_project.py` | nothing says the trunk's name; the refusal of a linked worktree prints a command without its arguments | the closing text gets one line when the current branch is not `main` (an unborn branch counts, `git symbolic-ref --short -q HEAD`; a detached HEAD gives no line): the forge reads `main` as the trunk, `git branch -m main`. The refusal ends with: with the same arguments |

Edges:
- A1, A2: the first file broken, the second broken, both absent, the id superseded, the id of the wrong kind: each cause keeps its own door. `git grep` the old text of A1 in tests and pages, and change what pins it.
- D: the journal's cause reaches the hook cut at 200 characters: the word `journal busy` stands at its start.
- G: a module file that cannot be read by `os.stat`: the tag as for no module, no exception.
- I, J: a push hook refuses still where it refuses today; J is a clearer text and never a pass.
- K: git absent: no line, exit unchanged.

Tests: rows in the tables that stand (`test_words.py`, `test_worklist.py`, `test_ratchets.py`, `test_dispatch_line.py`, `test_refs.py`, `test_journal_dispatch.py`, `test_band.py`, `test_rule_cuts.py`, `test_irreversible.py`, `test_start_project.py`), a new function only where no table takes the row. Each expected value cites this table. No more test lines than code lines on the branch; a row that does not fit is named, not squeezed in.
