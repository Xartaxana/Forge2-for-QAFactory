# Plan review: phase 1 frame, the project's layer apart from the forge (t-11237ZSB)

Reviewed: `forge/specs/20261227-forge-standalone-phase1-frame-spec.md` at ac713097b9d5. Gate: plan, frame.

phase 1 frame: blocker -- seven findings block (F1 to F7): the join function does not fit the tables, the "zero ties" measure cannot be reached with the node list, and two rules make a later update or a project's own edit turn the project's checks red
failure_class: capability
blocking: 7; not blocking, fixed in the same round: 8 (F8 to F15)

The direction holds; the findings are places where the frame promises more than the code allows.

## Findings

**F1. One `rows()` "by id" does not fit the six split tables and cannot read a base commit.** Blocks. Sections 2, 3, 6; node N1.
- Shapes, read in the files. Rows with an id: `mechanisms.json`, `ci-jobs.json`. `budgets.json` is a dict keyed by name. `carriers.json` is a list with no id. `rule-cuts.json` is a `files` list plus scalars. `refs.json` holds nine lists and one scalar. "Same id in both: exit 2" and "the joined rows equal the old rows by id" have no meaning for four of the six.
- One row can hold both sides. `budgets.json::forge_code` counts `forge/tools`, `forge/hooks`, `forge/board` and `measure/tools` in one number. It can be neither split (same key twice is exit 2) nor left whole (it names the project).
- Four checks also read these tables at a base commit through `ratchets.base_doc`: `size_ratchet.py` (`ids`, `gaps`, the raise check), `rule_cuts.py`, `refs.py`. `rows(root, table)` has no commit argument. After N8 either a second joiner appears (against I4) or the base side lacks the project's rows.
- Fix: state per table its key and which fields join; give `rows` a commit argument; say that a row holding both sides takes its project paths from the key `code`.

**F2. General files that name the project have no class or no node, so the ties check cannot reach zero.** Blocks. Sections 2, 3 and 7 (N14).
- `forge/tests/` has no class in section 2, so by the default rule it is general. Four test files are only about project tools: `test_factory_build.py` (52 tied lines), `test_go_checks.py`, `test_install_smoke.py`, `test_carry.py`; so are the `universality.py` tests inside `test_budgets.py` and the fixtures `go_control/` and `crap4go/`. N8 takes the `go_checks` and `carry` tests for table reads only; nobody decides their class.
- `forge/board/board.js` uses the product's name as a condition in code: `areas = {factory, forge}`, the default area `"factory"`, and three `scope==="factory"` tests. `index.html` links `#factory/board`. The draft calls board assets general and says the name is a condition "in four places", all in tools. No node owns the board.
- Also unowned: `.gitignore` (`factory/bin/`, not classified) and `forge/mods/.claude-plugin/marketplace.json`.
- N14 takes only "leftover names in comments", and these are not comments.
- Fix: add a `forge/tests` row to section 2 (project tests listed in `project_files`), classify the two root files, and give the board and the plugin file to a node.

**F3. One bad or missing key stops every tool, and a release that adds a key stops every project.** Blocks. Section 3 ("A tool prints the problems and exits 2", "A missing key is an error"); section 5 has no edge for it.
- Input: a project updates to a release whose schema has one new key. Its `project.json` lacks the key. `dispatch.py new`, `words.py check`, the ratchets and `ci.py` all exit 2 until someone edits the file by hand. Section 5 covers a dropped key; an added one is only a test row name with no outcome.
- The same rule lets a fault in `rates` stop `dispatch.py`, which never reads it. Hooks already have the better rule ("uses its own key when that key is sound"). P1: work that does not depend on the fault goes on.
- Fix: tools follow the hooks' rule, stopping only on a key they read and printing the rest; `project.py check` in CI judges the whole file; add the edge "a key a newer release adds" with its door.

**F4. `forge/baselines/ties.json` is written by every node, and nodes run in parallel.** Blocks. Section 7, "Shared files".
- `ratchets.conclude` returns red when a baseline row is stale, not only when a site is new. So each of N2 to N12 that removes a name must shrink this file in its own commit. After N1, N4, N6 and N13 may run together; after N13, so may N2, N3 and N5.
- The file is absent from the shared list, so "owns are disjoint" is false and each landing conflicts with, or reds, the next.
- Fix: list the file with its rule (each node drops only rows of its own files, one landing at a time, `--update` rerun after merging main), or key the baseline so that one node's removal does not touch another's row.

**F5. The frame resolves W- and D- citations but not L-, `plan` and card citations in the same shipped files.** Blocks. Section 4.
- Probe: general files copied to an empty repository with one spec heading, then `refs.py check`: exit 2, `plan copy absent: cannot judge 'plan 3.11' in CLAUDE.md`. The plan copy sits in `forge/archive/`, a project folder. `siblings.md` cites `plan 3.8`.
- Behind that, `refs.py::key_findings` is red for each `L-` id not in the project's own work list. General `.md` files hold 54 such citations (`calibration.md` 40, `CLOUD.md` 4, `TESTING.md` 4, `COORDINATOR.md` 3, skills 3).
- "An id never means two records" also breaks here: a new project's work list issues its own `L-` numbers.
- Fix: decide the class once, as R8 does for old-forge pointers: the pointer moves to `rule-origins.md`, or outside the forge's home `refs.py` lists it and does not judge it. The first leaves clean shipped text.

**F6. A project's word that replaces a forge word turns the project's own check red.** Blocks (I1, W-875ZSB). Section 4, "`superseded` is computed over both, so a project's word can replace a forge word at home".
- `words.py::cite_findings` is red for any citation of a superseded id. Probe: a record superseding W-875ZSB makes a citation in `COORDINATOR.md` red, "cite the newer record named here".
- So replacing one forge word obliges the project to edit every shipped file that cites it, code and tables included. Those files then count as edited, and by the goal document an update leaves an edited tool file alone and only shows the difference. That makes phase 3 harder.
- Fix: where `forge_home` is false, a general file's citation of a forge record superseded from the project's registry is listed, not red.

**F7. `band.py` needs a second key, and the ties check would not see the miss.** Blocks: N1 writes every key. Section 3.
- `band.py` puts `measure/tools` on `sys.path` and imports `price`; the table gives it only `rates`. After phase 1 it still reaches into the project by a fixed path.
- The path is written `os.path.join(ROOT, "measure", "tools")`, so the pattern `measure/` does not match. Section 8 names this blind spot for readers, not for `ties.py`. The phase's own measure would read zero with a live tie.
- Fix: add a key for the price module (nullable, the band then shows tokens only, as today) and have N1's patterns match a folder name written as its own string.

**F8. `promote` breaks the append-only merge.** Not blocking; settle it in N6's row. Section 4, "Moving". `words.py::merge3` reports a base record gone on one side as a problem. Probe: base W-1 and W-2, ours promoted W-1, theirs added W-3: `W-1: present at the base, gone on ours`; the control without the move is clean. Every open branch that added a word stops at its merge. It is a loud stop, not a loss. N6's draft must say how the merge knows the record moved, with one test row.

**F9. The first task id contradicts the reader table.** Not blocking. Section 4 avoids the tracked files because shipped texts cite this repository's t- ids. Section 8 sends `journal.clone_ids` to N7 as a reader of the word registry. The registry holds t-11213; if `clone_ids` reads `forge-words.yaml`, a new project starts near t-11214. Say that `clone_ids` reads it only where `forge_home` is true.

**F10. `start_project.py` writes a file the reader may refuse, and its project cannot commit.** Not blocking. It writes "the rest `null` or `[]`", but section 3 names as nullable only four keys, plus `product_root`, `carry_ledgers` and `first_task` in passing. `product_rules`, `product_design`, `product_scope` and `secret_patterns` are not stated. With `secret_patterns` null, F5's "cannot judge" is a refusal: `git/pre-commit` returns `refuse_git` on it, so every commit is refused until phase 2. The ruled fork may stand; the draft must state this effect and mark every key nullable or not.

**F11. Moved lines and new tables leave two existing checks.** Not blocking. (a) `budgets.json` caps rule bytes for `CLAUDE.md`, the role files, `COORDINATOR.md` and `BOOT.md`. Lines moved to `forge/project/*.md` are still read at start but no longer counted. (b) `size_ratchet.MECH` matches one path level, so `forge/project/*.json` matches nothing and owes no mechanism row; `forge/forge-words.yaml` matches and owes one, yet N6 is not among the writers of `mechanisms.json`. Name both in N8 and N6.

**F12. The test move misses three joints.** Not blocking. Section 7, N13. (a) `test_arm_prepare`, `test_collect_rank`, `test_score` and `test_tree_tools` import `symlink_to` from `forge/tests/conftest.py`, which also turns off git's background maintenance for the run; the draft names only the helpers of `test_codex_arm`. (b) `ci-jobs.json::crap` takes its coverage from the row `tests`, which runs `forge/tests` alone. `measure/tools` stays a crap root, so its coverage must still come from the moved tests. (c) After N8 that general pair would need a project path in its command. Decide the form of the row here.

**F13. The hook cost is measured in a node that changes no hook.** Not blocking. Sections 3 and 7. N1 owns the reader; N4 makes the hooks call it. "Before and after" exists only in N4. Also "in place of the `protected-roots.json` read" holds for `foreign_write.py` only; `secret_scan.py`, `session_start.py` and `pre-push` gain a read.

**F14. Two results of the spike have no decision.** Not blocking. `refs.py check` exits 2 on a project with no card heading, and `memory.py find` refuses with no `memory-archive` folder beside the repository. The goal document lists both under "a new project cannot be started". Give each to a node (N3, N5) or to phase 2 by name.

**F15. `chat_language` other than `ru` has no stated outcome.** Not blocking. The one check that reads it refuses text that "holds no Russian". For `en` or `de`, say the check is not judged, or `worklist.py` refuses every question field of such a project.

## Verdict lines

- Q1 fit to the dispatch: fit_with_fixes -- all asked parts present, 33,485 bytes under the cap; edges undecided or contradicted: F3, F5, F9
- Q2 silent points: fit_with_fixes -- F10, F15
- Q3 seams: blocker -- F4
- Q4 class completeness: blocker -- F2 (tests, board), F5 (sibling id kinds)
- Q5 tests: n/a -- a frame, no test table; F12 on the move
- Q6 duplication and consistency: blocker -- F1 (a second joiner at a base commit)
- Q7 code quality: n/a -- no code
- Q8 hygiene: fit -- `.gitattributes` keeps bytes as committed
- Q9 ratchets: fit_with_fixes -- F11; no raise proposed
- Q10 architecture, VARIETY: blocker -- F3: an unknown state stops work that does not depend on it
- Q11 role and code: fit -- which records and principles are general stays with roles and the owner
- Q12 one road: fit_with_fixes -- the product as a condition stays in `board.js` (F2)
- factory node: n/a -- no factory path changes
- otherwise: fit_with_fixes -- tried: a key added later (F3), a language not `ru` (F15), a superseding project word (F6), a table row on both sides (F1), a role with no section in `ROLES.md` (handled), a store that exists (handled), a word id in both registries (red, handled)
- forks F2 to F6 as ruled: fit -- F5 with F10's effect stated; F1 correctly left to the owner; no other fork decided silently
- invariants, principles and rules touched: I1 (F6), I2 (F12), I4 (F1), I7 (F3, F10); P1, P15; siblings axis 1 (F1); W-875ZSB; COORDINATOR Parallel writers (F4), Cost of a mechanism (F11)
- probe: none -- plan gate, no new behaviour
- replacement texts: none (fixes are directions, not ready text)

class completeness: surface of F5 is "an id cited in a shipped file": W, D, L, plan, card and P walked (P1, P13, P18, P27, P31 confirmed general). Surface of F2 is "a tracked file under the boundary": every tracked general file scanned. Surface of F3 is "a key's state": absent, null, bad, dropped, added.

## Spot-checks

- Reproduced: 32 tools as 5 + 10 + 17; 36 hook and data files; 156 mechanism rows, 86 tied; 35 CI jobs; 48 test files; 84 citations leaving with two files; the four roots; the three general lines kept from Package changes and Release.
- Collected tests now: 4169.
- Not reproduced: "18 files, 53 hits" for `owner-words.yaml`. I got 16 files over tools, hooks, board, `measure/tools` and `forge/*.json`; the draft's search scope is not stated. The named readers are all in my list.

## Trail

Read whole: the draft, the goal document, maps t-11217ZSB and t-11218ZSB, the spike report, `PRINCIPLES.md`, `siblings.md`, `.gitattributes`, `budgets.json`, `rule-cuts.json`, `carriers.json`, `ci-jobs.json`, `conftest.py`. In part: map t-11219ZSB (first 150 lines), the readers list (head), `ratchets.py`, `size_ratchet.py`, `refs.py`, `rule_cuts.py`, `words.py`, `journal.py`, `dispatch.py`, `band.py`, `foreign_write.py`, `secret_scan.py`, `_io.py`, `git/pre-commit`, `COORDINATOR.md` (Measuring runs to Release).

Commands (outside the repository's files, nothing written in the tree but this review):
- a scan of tracked general files for project names, less those a node owns: 51 files, 43 of them `forge/tests/test_*.py` (the script was typed inline, not kept)
- `python -B <scratch>/t-11237ZSB-1/p.py` (merge3, `refs.py check` on a copy): `merge3 promote vs add: ['W-1: present at the base, gone on ours']`; `control add/add: []`; `refs exit 2`; `Counter({'L': 54, 'plan': 2})`
- `size_ratchet.glob` over `forge/project/*.json`: `[]`; control `forge/budgets.json`: `['forge/*.json']`
- `words.cite_findings` with a superseding record: red, `superseded by W-9999ZZZ`
- largest t- id in `forge/owner-words.yaml`: 11213
- `python -m pytest forge/tests --collect-only -q`: `4169 tests collected in 3.02s`

Not checked: the claim that `estimate` of a millisecond per hook holds; the other vendor's review; the 114 rule lines one by one against R1 to R10.
