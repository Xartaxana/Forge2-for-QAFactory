# Review of the node draft of N6, two registries (L-705ZSB, t-11252ZSB)

Under review: `forge/specs/20261227-forge-standalone-n6-two-registries-spec.md` at e71a583431fb (the working file is the same, `cmp`). Gate: plan. Run on this Windows machine, git 2.56.0.windows.2, with a prototype of section 5 on copies of `words.py` and `worklist.py`.

## Verdict

node draft N6: blocker -- six fixes block (F1-F5, F7); each has a ready text below. The design holds: the byte test passes, and moves are seen in merge, rebase and cherry-pick as section 5.2 says.
failure_class: capability

| Question | Verdict |
| --- | --- |
| Q1 fit to the frame | fit_with_fixes -- F4: a duty the frame's notes give to N6 is not in the draft |
| Q2 points left silent | fit_with_fixes -- F1, F5, F6, F12: the builder would have to choose |
| Q3 seams | fit_with_fixes -- F4: `test_home.py` belongs to N13, so the order matters |
| Q4 class completeness | fit_with_fixes -- F7: a second reader by path, `serve.py::snapshot` |
| Q5 tests, volume | fit_with_fixes -- F13. Code: 300 needed + 0 on the branch (not cut). Tests: the draft says 270 + 0; my estimate, not measured, is 330-390 |
| Q6 duplication and consistency | fit -- none found beyond F7: `GENERAL`, `parse_bytes`, `git_list`, `covers` are reused; grep of `owner-words.yaml` and `read_registry` over `forge/tools`, `forge/board`, `forge/hooks` |
| Q7 code quality | not applicable: no code yet |
| Q8 hygiene | fit -- the draft has LF only |
| Q9 ratchets | fit -- no raise planned; F6 removes a baseline row that is not needed |
| Q10 architecture | fit_with_fixes -- I4 (one reader) by F7; I1 by F3; I2, I3, I6 hold |
| VARIETY | blocker -- F3: a product that is the whole repository has `product_root` null, and its own words become red everywhere |
| Q11 judgment moved into code | fit -- which records are general stays with the Lead |
| Q12 one road | fit_with_fixes -- F3; no product name reaches the mechanism |
| factory node | not applicable: nothing under `factory/` changes; `project differs:` is F3 |
| otherwise | blocker -- cases tried: git command: revert (F2), stash pop, checkout -m, octopus (F8); id state: new on one side and moved on the other (F9); scope: product word with no product root (F3); promote arguments: both forms or none (F12); chat language: `en`, passes; a git fault: unknown side, not green |

class completeness: axis 1 walked. The rule "moved" on the draft's siblings (merge driver, `store_loss`, `landing.py`) and on one it does not list (`board/serve.py::snapshot`, F7). Neighbours walked: `memory.py::registries`, `refs.py::words_findings` (N3), `journal.py::clone_ids` (N7), `answers.py`, `check_coverage.py`, `carry.py`, `replay.py`: calls hold.
exclusions that stay: `PLAN` in `words.py` (two baseline rows, until N14 adds `plan_page`); `STRICT = False` (until N14).

## Findings

**F1. `merge3` cannot write its own texts. Blocks.** The texts of 5.1 and 5.3 name `<other file>`, but the signature does not say which file is being merged. The prototype could not be written without one more parameter.
Section 5.1, the words `` `merge3(base, ours, theirs, others=(None, None), inner=False)`; `others` holds `` becomes:
````
`merge3(base, ours, theirs, others=(None, None), inner=False, rel=REG)`; `rel` is the file being merged, and `OTHER[rel]` is the `<other file>` of every text below; `others` holds
````
Section 5.2, the words `` passes `others` only to a store with `other`. `` becomes:
````
passes `others=others, rel=path` only to a store with `other`.
````

**F2. The door sends a person to a command that refuses. Blocks.** Input: a promote is committed, both files change later, then `git revert <promote>`. The driver stops on `forge/forge-words.yaml` with W-1 gone on theirs. The door says `promote W-1`, which section 3 step 4 refuses. The new door was tried to the end: exit 0, W-1 stands only in the project's file.
Section 5.3, the words `` The driver exits 1, and `stop` adds `` becomes:
````
That door is for `rel == REG`. For `FORGE_REG` `promote` refuses (the record is already there), so its text ends: `(door: a revert of a promote: see that <id> stands in forge/owner-words.yaml, take its line out of forge/forge-words.yaml keeping the form of words.render, git add both files, continue; if it does not stand there, abort)`. Measured: a `git revert` of a promoting commit stops here when both files changed since. The driver exits 1, and `stop` adds
````
Section 7, G2, the words `` the same command passes or git reports an empty commit `` becomes:
````
the rebase drops the commit and the cherry-pick stops as empty; a `revert` of a promoting commit after both files changed: exit 1 with the door of the forge's file
````

**F3. With no product root every citation of a product word is red. Blocks.** The table turns the condition into "`rel` under `product_root`; false when null". Then `(scope == "forge") == False` is true for each product word. Input: `product_root` null, `product_scope` `crumb`, a word of that scope named by the owner, cited in `CLAUDE.md`: exit 1, and no file exists where the citation would be legal. `project.py` refuses `.` as a path, so a product that fills its repository has to write null. Outside the home with a root set the same word is red in `CLAUDE.md`, against I1. T9 hides this, since it sets all three keys to null. This repository's output does not change.
Section 4, first table, the row that begins `` | `rel.startswith("factory/")` in `cite_findings` | `rel` un ... `` becomes:
````
| `rel.startswith("factory/")` in `cite_findings` | a mismatch is: scope `forge` and `rel` under `product_root`; or, at home with `product_root` not null, any other scope and `rel` not under it. Outside the home a page may cite a word of the product's scope. `both`, `unknown` and the work list: as today |
````
Section 7, T9, the words `` `product_root`, `product_scope`, `product_design` null: no mismatch, `` becomes:
````
`product_root` null while `product_scope` is `crumb`, an owner-scoped `crumb` word cited in `CLAUDE.md`: 0; the same outside the home with `product_root` set: 0; all three keys null: 0,
````

**F4. Two duties of the frame's notes are missing. Blocks.** Part 2, "Found by the drafts of N13 and N6": `test_worklist.py` takes an invented `worklist-rows.yaml`, and its test of `check_coverage.py` goes to `test_home.py`. The draft has neither. N13 creates that file, while the frame's row of N6 says "after N1"; N3 and N7 already wait for both nodes. The changed order is the Architect's to confirm.
Section 1, Owns, the words `` `test_landing_store.py`, and the rows `` becomes:
````
`test_landing_store.py`, `test_home.py` (N13 creates it, so N6 goes after N13), and the rows
````
Section 7, Fixtures, the words `` `test_worklist.py::box` writes the same file. `` becomes:
````
`test_worklist.py::box` writes the same file. By the frame's notes, the three places that copy the real `worklist-rows.yaml` write one invented rows file from a shared helper, and `test_check_coverage_live_rule` moves whole to `test_home.py`.
````

**F5. `words_at` loses the name of the broken file. Blocks.** `landing.py::stored` prints `<file> at <point>: <text>`, and `test_landing_store.py` pins `forge/owner-words.yaml at head` and `... at the merge base`. An `(..., error)` with one text does not say which of two files failed when git itself fails.
Section 6, words_at, the sentence or words that begin `` - `words_at(root, ref)` -> `({path: records}, error)`: both  ... `` becomes:
````
- `words_at(root, ref)` -> `({path: records}, None)` or `(None, (path, text))`, `text` being `git_list`'s error: both registries at a ref; a path absent there is left out. `left_behind` returns the text as its `why`; `landing.py::stored` keeps its form `<path> at <point>: <text>`.
````

**F6. The vulture line is wrong. Does not block.** The tool scans `forge/tools`, `forge/hooks`, `forge/board` and `measure/tools`, never tests, so "the tests' use" cannot help, and its baseline is not in the owns. Measured with vulture on two stubs: neither `create_empty` is reported, because one calls the other's name.
Section 10, DoD, the words `` `vulture_ratchet.py`: `create_empty` has no caller until N7, so it needs the baseline's road or the tests' use, as the tool says `` becomes:
````
and `vulture_ratchet.py` with no new row: it counts by name, and `worklist.py::create_empty` calls `words.create_empty`
````

**F7. The board loses promoted words without a word. Blocks (a reader's answer is wrong).** `board/serve.py::snapshot` parses the project's file by path and keeps a decision only `if k in words`. With today's closure, 59 cards name in `owner_ids` a record that N14 would move; all are closed. The draft and part 2 section 8 of the frame both say "unchanged". The file is N15's.
Section 9, the row that begins `` | `board/serve.py` (runs `words.py add`; reads the project's ... `` becomes:
````
| `board/serve.py` | Its `add` call: unchanged. `snapshot` reads the project's file by path, a second reader, and drops a card's decision that is not there without a word: after N14 that is 59 cards of today, all closed. N15 reads through `words.read_registry` and puts both files' bytes into `revision`, before N14 |
| `replay.py` (`REG`, `render`, `driver_keys`) | Unchanged |
````
Section 11, question 3, the words `` N5 `RECORDS`; N9 `` becomes:
````
N5 `RECORDS`; N15 `serve.py::snapshot` (section 9); N9
````

**F8. The table of 5.2 can now be measured, and one sentence claims too much. Does not block.** Results stand under Spot-checks. A stale `GITHEAD_` of another commit with the same bytes at the path let a lost record through a cherry-pick, exit 0. It needs a variable inherited from outside, and fork 2 covers the loss.
Section 5.2, the sentence or words that begin `` The byte test is what makes a name trustworthy: `git merge-t ... `` becomes:
````
The byte test refuses a commit whose copy of this path differs (`git merge-tree` in `landing.py::auto_merge` runs with a `HEAD` that may be no side). It cannot refuse another commit with the same bytes at this path: a `GITHEAD_` variable inherited from an outer process could pass a lost record as moved. Git set none in a rebase or cherry-pick, and fork 2 is red on such a loss.
````
Section 5.2, table, the row that begins `` | any other (`pull`, octopus, `stash pop`, `checkout -m`, `r ... `` becomes:
````
| `pull`, `merge --squash`; `rebase --apply`, `rebase -r`, `pull --rebase` | as `merge`; as `rebase` | the same | the same | the same |
| `revert`, `stash pop` | `HEAD` | unknown | judged | the door |
| `checkout -m`, `merge-tree` | `HEAD` when the byte test passes, else unknown | unknown | judged, or the door | the door |
| any other, an older git | `HEAD` when the test passes | one `GITHEAD_` that passes it; two: unknown | judged, or the door | judged, or the door |
| octopus | the driver is not called: git stops on the conflict | | | |
````

**F9. One state is not named. Does not block.** An id added after the base on one side and moved on the other ends in both files (measured). The result is safe, but its door does not run in a linked worktree, where merges are made.
Section 5.1, the words `` After the union, `registry_findings `` becomes:
````
An id that is not at the base, added on one side and already moved on the other (a squash landing between them), stays in the union: it then stands in both files, `check` is red and `promote` finishes. It is not left out: where the other side reverted a promote, the two merges together would lose it.

After the union, `registry_findings
````
Section 4, second table, the words `` (door: words.py promote <id> finishes the move) `` becomes:
````
(door: words.py promote <id>, in the main checkout, finishes the move)
````

**F10. A count is wrong. Does not block.** "Four test files outside the owns": three are outside, the fourth is `test_worklist.py`.
Section 2, id_cause, the words `` (four test files outside the owns pin them) `` becomes:
````
(`test_budgets.py`, `test_hooks.py`, `test_ratchets.py` and `test_worklist.py` pin them)
````
Section 12, the words `` four test files pin it `` becomes:
````
the tests pin it
````

**F11. The DoD misses the tests that justify the late imports. Does not block.** `test_hooks.py` and `test_dispatch_line.py` copy `words.py` without `project.py`; `test_budgets.py` pins a cause.
Section 10, DoD, the words `` forge/tests/test_serve.py forge/tests/test_ties.py `` becomes:
````
forge/tests/test_serve.py forge/tests/test_ties.py forge/tests/test_hooks.py forge/tests/test_dispatch_line.py forge/tests/test_budgets.py
````

**F12. `promote` with both argument forms or none, and what a dry run checks, are open. Does not block.**
Section 3, step 1, the words `` 1. `--dry-run` reads and prints only: no gate, no lock. Otherwise `barred`, then the rest under `locked`. `` becomes:
````
1. Ids together with `--cited`, or neither: a usage error, exit 2. `--dry-run` takes no gate and no lock and writes nothing; steps 2 to 5 and 7 hold for it too. A real run takes `barred`, then the rest under `locked`.
````

**F13. The order of the rows cuts the wrong ones. Does not block.** Read top-down across three files, the first rows lost are G4-G6 and S1, which guard the driver and `landing.py`. T6 and T10 stay, though `test_check` already holds most of T6's parser rows. The order below cuts T6, G5, T10, T9 first.
Section 7, Fixtures, the words `` Rows stand strongest first; write top-down until the test lines reach the code lines, and name each row left out. `` becomes:
````
Write the rows in this order until the test lines reach the code lines, and name each row left out: T1, G1, T3, G2, T2, G3, S1, T4, T5, T7, T8, G4, G6, T9, T10, G5, T6.
````

**F14. Room for the fixes. Does not block.** With F1-F13 alone the draft is over 40,000 bytes. Two cuts bring it to 38017 bytes (applied to a scratch copy): section 13 without its last two lines (`similar:`, `friction:` stay), and section 11 from "In each, (a) is recommended" up to "Questions for the Lead:", which becomes:
````
All ruled (a).

1. A moved record whose successor stays behind: the pair is printed, the successor is not followed.
2. A record deleted by an ordinary commit: red in `landing.py`, cleared by a `kept:` line.
3. Theirs in a rebase or cherry-pick: only by `GITHEAD_`; a replayed `promote` stops with a door.
4. `executed_in` is in the closure.
````

replacement texts: F1-F14 re-read in place, in a copy with all of them applied; not re-read: none. Traced: F2's door (revert, exit 0; a cherry-pick of a hand deletion falls to "abort"); F3 at home (product word in the product, forge word in the product, product word in a forge page: as today), with a null root, and outside.

## Seam and class notes

- Moves are red-leaning as asked: a copy with one field changed stops the merge; a record in no file stops it; an unreadable registry is "unknown", hence the door.
- A promote cut between its writes: by the text, `check` is red on equal copies and step 5 takes them out on the second run. Read, not run: there is no code.
- A branch cut before N6 is not broken: the driver's command stays the same and the new file is only on main's side. After N14 it must merge N6 first; the draft says so.
- `resolve_id` still answers "live" for an id in both files, while `id_cause`, `show` and `resolve` name the fault. `check` is red then, so no finding.

## Spot-checks

| Claim | Result |
| --- | --- |
| `cat-file blob` equals the driver's bytes | true in every real merge, with `core.autocrlf=true`; also from a subfolder and in a linked worktree (git sets `GIT_DIR` there) |
| One `GITHEAD_<sha>` in a merge | true; upper case on Windows; also in `pull`, `merge --squash` and for an annotated tag |
| Rebase, cherry-pick, `rebase --apply`, `rebase -r`, `pull --rebase` | no variable; `HEAD` is ours |
| A replayed commit that promotes | exit 1 with the door, in rebase and cherry-pick. After a promote on the receiving side the rebase drops the commit and the pick is empty |
| `merge-tree` as `auto_merge` calls it | no variable; `HEAD` passes the test only when it holds ours' bytes; the path ends as conflicted, so it is not judged there |
| Criss-cross | exit 0, both when one and when two records moved |
| Two successors, one promoted | exit 1 naming both, in both directions and in a rebase |
| Closure of today's general citations | 130 cited, 184 of 1050 records move, none dangling, no successor left behind; the same count without `executed_in` |
| `executed_in` 9 lines, `supersedes` 78 | true |
| Attributes of section 6 | `forge-store` for the new file, `lf` for `factory/go.mod` |
| Positive control of the driver | the same merge with the record in no file: exit 1, "gone on theirs" |

probe: none -- plan gate, no new code

## Trail

- Read whole: the draft, part 2 of the frame, the measurement and its two scripts, `words.py`, `landing.py`, `project.py`, `ties.py`, `project.json`, `test_landing_store.py`, `answers.py`. In part: part 1 (sections 1, 3-9), `worklist.py` (stores, question, base check, merge), the readers file, `serve.py::snapshot`, `memory.py::registries`, `vulture_ratchet.py`, `test_worklist.py` (fixtures), `test_words.py::world`. By grep: N13's draft; N1's draft was not opened, its built code was read.
- Scripts and prototype: `<scratchpad>/t-11252ZSB-1` (`patch.py`, `run.py`, `a.py` to `f.py`, `cited.py`, `fixes.py`).
- `python -B -m pytest forge/tests/test_words.py forge/tests/test_landing_store.py -q -p no:cacheprovider`: `131 passed in 74.08s`.
- `python -B forge/tools/project.py check`: `project: green, 23 keys`.
- `a.py`, the main lines:
```
=== merge prom into addr: rc=0 own=['W-2', 'W-3'] forge=['W-1']
=== merge addr into prom: rc=0 own=['W-2', 'W-3'] forge=['W-1']
=== rebase adder onto promoter: rc=0 own=['W-2', 'W-3'] forge=['W-1']
=== pick adder on promoter: rc=0 own=['W-2', 'W-3'] forge=['W-1']
=== rebase promoter onto adder: rc=1  problem: W-1: present at the base, gone on theirs; git names no commit ...
=== pick promoter on adder: rc=1  the same problem
```
- `b.py`, `d.py`, `e.py`, `f.py`:
```
=== revert promote: rc=1 own=['W-2', 'W-3', 'W-1'] forge=['W-1', 'W-9']
=== revert after the new door: rc=0 own=['W-2', 'W-3', 'W-1'] forge=['W-9']
=== merge (id new on one side, moved on the other): rc=0 own=['W-1', 'W-3', 'W-5', 'W-4'] forge=['W-3']
=== b<-a (copy with one field changed): rc=1  W-1: ... gone on theirs; forge/forge-words.yaml holds other bytes
=== pick of a lossy commit, stale GITHEAD of the promote: rc=0 own=['W-2', 'W-4'] forge=[]
unreadable forge file on theirs: rc 1  W-1: ... git names no commit ... (the door)
CLAUDE.md (['CLAUDE.md:1: W-1 scope mismatch (record scope: factory)'], [])
```
