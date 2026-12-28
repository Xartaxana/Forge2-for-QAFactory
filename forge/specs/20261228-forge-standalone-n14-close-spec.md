# N14, the close of phase 1 (L-705ZSB)

Drafted by the Lead (`dispatch_skipped designer`): the frame fixes every choice but one, and the facts below were measured first. Base: the head of N11 joined with main. Reviewed as a plan (t-11354ZSB, `reviews/20261228-forge-standalone-n14-close-review.md`): two blocking and five more findings, all applied here by the Lead.

## 1. Scope

After N11 four things keep the general half tied to this project: the path of the plan in `words.py`, 114 records of the owner cited by general files, a few names in two tests and one hook, and the baseline that allowed them. N14 removes the four and turns the listed findings red.

Not here: citations of cards, `L-` and `t-` ids in shipped code (history: class R11, question Q2 of the frame); the packaging of a release (phase 2).

## 2. Measured, 28.12.2026, on b7a70eb48 (N10b)

| Fact | Command | Result |
| --- | --- | --- |
| records that move | `words.py promote --cited` in a scratch clone at fc63e7f8a; the dry run on main 479b20179 gives the same | 114, `forge-words.yaml` 131,801 bytes, `owner-words.yaml` 984,620 |
| strict check after the move | the same clone with `STRICT = True`, `words.py check` | exit 0 |
| a new project from the general half alone: 175 files copied, `start_project.py`, one commit | `project`, `words`, `refs`, `worklist check`, `size_ratchet`, `rule_cuts`, `ties`, `ci.py check` | exit 0, all eight |
| the same project with one card of its own (`### B1 one`) | `refs.py check` | 9 reds, `B9` in two shipped pages: section 3, the last paragraph |
| separation | every path of `project_files` deleted, `pytest forge/tests --collect-only` (at 8b519e57d) | 2940 tests collected, no error |
| ties that no node of texts owns | `forge/baselines/ties.json` | six rows, section 4 |

## 3. The plan's path becomes a key

- `project.py::KEYS`, after `product_design`: `"plan_page": (_path, True, "the plan whose items a text cites as plan <h>.<n>"),`
- `forge/project/project.json`, after `product_design`: `"plan_page": "forge/archive/20261125-forge2-light-factory-plan.md",`
- `start_project.py`: a new project gets `null`, by the road the other nullable keys take; nothing is added if the file is built from `KEYS`.
- `words.py`: `PLAN` goes. `SETTINGS_KEYS` gains `plan_page`. `plan_key_ok(root, key, page)`: `page` null or the file unreadable gives None, as an unreadable plan does today. `boot_line(root, s, page)`, `boot_findings(root, page)`. The docstring names the key.
- `refs.py`: `KEYS` gains `plan_page`; the context carries it in place of the test on `ctx.home` at the plan key.

| `plan_page` | A text cites `plan 3.2` | `words.py check`, a BOOT line `(plan 3.2)` | `refs.py check` |
| --- | --- | --- | --- |
| null, home or not | not judged, said once | listed: `forge/BOOT.md: plan keys not judged: this project keeps no plan page`, exit unchanged | the note of today, `plan keys not judged: this project keeps no plan page` |
| a path, the file absent or unreadable, home or not | cannot judge | exit 2, the path named | exit 2 |
| a path, the key not there exactly once | red | red, as today | red, as today |
| a path that leaves the repository, a wrong type | the key's own fault | exit 2, the key named | exit 2, the key named |

What changes in behaviour: outside the home a set but absent plan is now "cannot judge" (until now a note), since a project that names a plan wants it read; at home a null is a note, and there `refs.py` is then red by its one allow row of a plan key left with nothing to allow: whoever nulls the key removes the row.

The text of the unreadable plan in `refs.py` names the path: ``plan page <path> unreadable: cannot judge `plan <key>` in <file>``.

Card ids of shipped pages. A new project with one card of its own gets 9 reds for `B9`, a row of the calibration table, in `.claude/skills/session-retro/SKILL.md` and `forge/calibration.md`. Outside the home a card id, a plan key and an `L-` id in a file of the forge are another project's history: `refs.py::shipped(own, rel)` says which files these are, `owes_card` uses it, and `scan_findings` takes `own`, drops every finding but line references there, and names the file in a note. At home nothing changes.

## 4. The six ties

| Row | Change |
| --- | --- |
| `forge/tools/words.py::factory`, `::forge-2` | gone with `PLAN` |
| `forge/hooks/budget.py::old-forge` | `FH-5128: ` leaves the docstring of `shape_of`, ` (FH-5131)` that of `inner_of`; both go to `forge/rule-origins.md` by the form its other tool pointers have, or, when it has none, as two rows under a heading `## Tools`: `- forge/hooks/budget.py::shape_of: FH-5128`, `- forge/hooks/budget.py::inner_of: FH-5131` |
| `forge/tests/test_token_tools.py::old-forge` | the comment reads `# the Lead's decision t-2101 (a return never closes a dispatch); "!" = must not appear` |
| `forge/tests/test_token_tools.py::measure` | the comment says `a measuring folder is no source`, the row's path is `bakery/runs/x.md` |
| `forge/tests/test_worklist.py::measure` | the probe action `measure` is `look` in the three rows |

Any other row still in the file at the base is reported to the Lead, not worded.

## 5. The switch goes

`words.py::STRICT` is deleted, not set: with it true the listed branch is dead code. `principle_findings` returns `(red + note, [], len(cites))`; `held_back` returns the red list alone, `pair_findings` adds it to its red. The text "words.py promote --dry-run --cited names them" leaves with the branch; the door in the red line stays. The docstring of `check` says that a general file at home cites shipped records and general principles only.

At home, from then on: a new citation of a project's record in a general file is red with `words.py promote <id>`; a principle of the project cited by a general file is red with "say it in the rule's own words". Outside the home neither is judged, as today.

## 6. The move of the records

`promote` refuses in a linked worktree and writes under the stores' lock, so the Lead runs `words.py promote --cited` in the main checkout, on main that holds N8 to N11, and commits both registries whole in one commit. The builder's worktree is cut from that commit.

| State | Outcome |
| --- | --- |
| a record cited by general and project files alike | it moves; both halves are read as one, every citation resolves |
| a moved record superseded by one that stays | `promote` prints the pair; the citation stays legal here, and is red as superseded by today's rule, no new one |
| a cut between the two writes | equal copies in both files are red; the same command finishes |
| a neighbour's branch from before the move adds a record | the merge driver joins by id; the moved ids do not come back, since N6's driver judges both files (N6 spec 3; checked here by one trial merge in a clone) |
| a neighbour's branch adds a citation of a record that stayed | red on its pull request, with the door |
| a branch from before N6 that adds a record | refused by its own older driver, `present at the base, gone on theirs`; first `git merge 2e21bc6ad`, then main |
| her new word cited in a rule page | recorded in the project's file by `words.py add`, then promoted by the Lead before the commit |

The last row is a duty; it is met where it is broken, in the door of the red line: `in the main checkout words.py promote <id>, commit both registries, merge that commit into this branch`. No page line: `rules_coordinator` has 39 bytes free.

## 7. The baseline goes

`forge/baselines/ties.json` is deleted in the commit that removes its last row, with the lines `ratchet-raise: ties.json clear -- D-162ZSB` and `ratchet-raise: ties.json basis -- D-162ZSB` in the form the tool asks for; what the tool really prints decides, and is reported. From then on a new tie is red at once.

A file put back would count as born and its rows would not be judged, so a tie could be recorded again with no line asked. `ties.py::run`, after `boundary`: with a base, no `--update`, the file present and absent at the base, the exit is 1 with `the baseline is closed, none is born again (door: remove it; say the line without the name)`. The docstring says that the baseline is closed. `test_ties.py` keeps its rows on baselines: another ratchet of the same kind and a later decision may need one.

## 8. Tests

| Row | Expected | From |
| --- | --- | --- |
| `test_words.py::test_check`-table: BOOT with `(plan 3.2)`, `plan_page` null | exit 0, the listed line | section 3 |
| the row with the absent plan copy | unchanged, the path is the fixture's key | today |
| `test_refs.py`: the row of the absent plan | exit 2 also with `forge_home` false | section 3 |
| `test_project_tools.py`: the note on plan keys | unchanged, by null | section 3 |
| `test_project.py`: the table of null keys gains `plan_page` | legal | section 3 |
| `test_ties.py`: a tie recorded, then `--base HEAD` | exit 1, `none is born again` | section 7 |
| `test_project_tools.py`: `CARD`, a scan of `forge/*.md`, `forge/x.md` with a card id that has no heading, outside the home | exit 0 | section 3 |
| the two tests that set `STRICT` | red without the switch; their listed halves go | section 5 |

Fixtures: `CFG` of `test_words.py` and the data file of `test_refs.py` name an invented plan path. Estimate: about 38 lines of code changed, 28 test lines.

## 9. The builder's card

- owns: `forge/tools/{project,words,refs,ties}.py`, `forge/hooks/budget.py`, `forge/project/project.json`, `forge/rule-origins.md`, `forge/baselines/ties.json`, `forge/tests/{test_words,test_refs,test_project,test_project_tools,test_token_tools,test_worklist,test_ties}.py`; `forge/tools/start_project.py` and its test only if the new key is not taken from `KEYS`.
- one commit or two (the key; the close). `tier: builder`, `axis 1: covered`.
- DoD, each output in the hand-back, `B` the base:
  - the touched test files, with `FORGE_BASE` set to a commit that does not exist: green but the known reds of this machine (15 errors of the `foreign_cwd` fixture in `test_home.py`, rows of `test_token_tools.py` red at the base too)
  - `words.py check`, `refs.py check --base B`, `ties.py --home --base B`, `project.py check`, `size_ratchet.py --base B`, `vulture_ratchet.py`: exit 0
  - in a scratch folder: the general half alone (section 2), `start_project.py`, one commit, then the eight commands of section 2: exit 0; one card of its own, `refs.py check` again: exit 0; `pytest forge/tests --collect-only` there: no error
  - a scratch commit that writes `factory` into a general file: `ties.py --home` exit 1, the line named
  - `ci.py --local --head HEAD`: exit 0
- stop: a seventh tie; `words.py check` red on a record that `promote` left; the ratchet asks for another line than section 7 says.

## 10. Forks, ruled by the Lead until the owner's word

- F1. What holds the separation later. (a) The CI of the release tree in phase 2, which runs the general tests with nothing of this project beside them -- taken: it is the real case and costs no second run here. Carried by a line on L-705ZSB, a duty of phase 2. (b) A CI row here that builds the tree on each pull request.
- F2. `STRICT` deleted (taken) or set to true: a switch nobody may turn back is not data.
- F3. The records of scope `factory` that general pages cite move too (eight: W-305, W-421HOU, W-431HOU, W-628LOQ, W-789CWD, W-794CWD, W-830CWD, W-860CWD; six come through the closure): the citation rules, not the scope. The Architect sees the list of the 114 before a release, since those words will stand in another public repository.
