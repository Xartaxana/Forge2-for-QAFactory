# Review t-11080RIL: store tools, nodes t-11080RIL (a1bedd41) and t-11081RIL (175f924f)

Base: `origin/main` b5327136, both branches. Code gate; decisions file read: D4 (18 edges).

## Verdict lines

- t-11080RIL journal.py: fit -- E1 to E6 hold as written; the skip cannot create a pass; both mutants of intent (the builder's) and mine are killed.
- t-11081RIL worklist.py, words.py, dispatch.py: fit_with_fixes -- W1 to W3, R1, D1, D3 hold; the D2 text sends an in-repo path to an unchecked form that slips past held owns (F1); no fix blocks the merge, all are for this round.
- tests: fit -- expected values come from the statements; red-before lines are assertion failures or the missing subcommand, none an import error; one row per behaviour, no duplicate row found; branch lines 9/9 and 40/40 (builders' counts).
- duplication and consistency (Q6): none found: `cmd_show` reuses `read_store` and `find`; `add_help` has no second text (grep `executed_in` over forge/tools: only words.py).
- code quality (Q7): fit -- no new function over 60 lines or 3 nesting levels, no dead branch.
- role judgment moved into code (Q11): none -- help, one read command, one data filter.
- one road (Q12): fit -- no language, project or case name reaches a mechanism. Factory node: not applicable, only forge/ files change.
- VARIETY (Q10): fit -- an unknown owns stays `not judged`, a warning; no new block.
- otherwise: fit -- cases tried: owns `null` (not judged), all prepares keyless (not judged), unknown, malformed and empty record id (exit 2, named), an owns path in a worktree not yet cut (F1).
- ratchets and exclusions (Q9): none raised or added in either diff.
- class completeness: axis walked: closed lists and limits learnt only from a refusal, over the help of all four tools; two leftovers, F3.
- probe: 3 runs, 3 killed (Spot-checks).

## Findings

**F1 (not blocking, fix this round). forge/tools/dispatch.py::problems, the D2 text advertises the wrong move for an in-repo path.**
Input: owns `/home/user/wt-f/t-99999RIL/forge/tools/x.py`, a path in a worktree that is not cut yet. Output: `... -- a file outside passes as file:///home/user/wt-f/t-99999RIL/forge/tools/x.py (new)`. Following it passes `problems`, and `judge_held` against an open task owning `forge/tools/x.py` answers None (free); the repo-relative form of the same file answers `held:`. So the advice opens a double hold of one file. Replace the string in the `return` of `problems` (arguments unchanged):

```
"owns path not inside the root or a linked worktree of it: %s -- a path of this repository: write it repo-relative; a file outside it: file://%s (new), not checked and held only against other file:// entries"
```

The prefix pinned in test_token_tools.py::test_dispatch_new and the regex of the new D2 test still match (regex run on the new text for three paths).

**F2 (not blocking). forge/tools/dispatch.py::REQUIREMENTS, the edges line claims more than the code.**
It stands under `requirements of dispatch.py new` as "a builder header carries at most 18 edges", while `new` counts nothing (D4). Only a source comment says it is advice. Replace the entry (191 characters, ASCII):

```
"- a builder header: at most 18 edges, advice `new` does not count (19 to 21 cut two builders at their cap, retro 01ef0c08): "
"split by owns or seams first; send no new edge to a running builder",
```

**F3 (not blocking, siblings of the class).** Two closed lists are still absent from the option's own help:
- `dispatch.py new --help` prints `--role ROLE` alone; the four roles are told by the refusal. In `main`: `n.add_argument("--role", required=True, help="one of: " + ", ".join(ROLES))`.
- `worklist.py set --help` and `list --help` print `--state STATE` alone. In `option_help`, before `if cmd == "add"`: `out["--state"] = "one of: " + ", ".join(STATES)`.

**F4 (not blocking). forge/tools/words.py::add_help, optional fields are a hand-written tuple.**
`("id", "supersedes", "open", "basis")` is typed in the function. A future optional field added to `FIELDS` would be printed as required, and the new test would not notice, because a record that carries an optional field is accepted. Instruction: move the tuple beside `FIELDS` as `NOT_ALWAYS = ("id", "supersedes", "open", "basis")  # a new optional field goes here too: add --help prints the rest as required` and use it in `add_help`.

## Answers to the coordinator

- **(a) No false pass.** The check compares changed paths with the union of known owns. Leaving out an unknown list can only shrink that union, so it can cause a false `beyond the owns` warning, never a false `nothing beyond`. The case is also absent from the data: of 1129 builder prepare lines in the main checkout's journals, 0 lack `owns`; keyless ones are critic 818, designer 150, scout 174. `prepare` is refused outside `dispatch.py new`, and `new` refuses a builder with no owns. No fix.
- **(b) Naming the form is right, the present text is not.** It must put the repo-relative form first and say that `file://` is unchecked: F1 has the text. The builder's snag is slightly too strong: `related` compares by components, so `file:///a/b` does hold `file:///a/b/c.md`; it never meets a repo-relative path.
- **(c) Partly.** Derived from constants: the kinds, scopes, the three-name list (`scope_by`, `decided_by`), the 8192 limit and the required-field names, less the hand tuple of F4. Hand-written: the head line (no id, unknown fields refused), `date`, `asked, carrier`, `executed_in`, `open`, the wording of `words` and `text`, `rests_on`, `basis`, `supersedes`. I read each against the validator: all true today. The test guards the required names and five phrases; the other hand lines can drift.

## Seam and class notes

- `prepared_owns` has one caller, `beyond`; `dispatch.py::collect` (held owns) reads a missing key as an empty list, unchanged and consistent with the skip.
- The all-keyless answer still says "an owns field ... is not a list of paths", inexact but required by E5.
- `journal.py` module docstring types `300` and the four causes by hand beside the derived help. Older than this diff; the derived lines stand in the same output.
- `show` is additive in the parser and in `COMMANDS`; nothing was reordered.
- AR-n: neither commit subject names an invariant. I found none touched: no store format, event or exit code changes.

## Spot-checks

- E1: `journal.py --help` lists all of `EVENTS` and `CAUSES`. E2: the pinned prefix in test_token_tools.py::test_journal_return_next_line still passes (it was outside the builder's run).
- E6: the diff touches no `return` of `write` and no field of the written line.
- W1: `show L-649EEQ` with no session printed the record, exit 0; the code path only reads. W2: `L-99999`, `zzz` and an empty id gave exit 2. W3: `view L-649EEQ` names `show L-649EEQ`.
- R1: the existence claim is right: `executed_problems` tests only for non-empty strings.
- Probes, by `mutate_once.py --root <tree>`, trees clean before and after, heads unchanged:
  1. journal.py `if "owns" in o` -> `if o.get("owns")`: killed, row `owns1`.
  2. words.py `rests_on` dropped from the required line: killed, `assert 2 == 0`.
  3. worklist.py `show` without `history`: killed, `test_show_one_record`.
- replacement texts: F1, F2, F3, F4 re-read; not re-read: none. F1 was formatted for an absolute, a relative and a not-yet-cut worktree path. None was run as a patch in the tree.

## Trail

Read: both diffs whole; journal.py (events, `prepared_owns` to `mechanism_line`, `note_problems` to `write`, `main`); dispatch.py (`REQUIREMENTS`, `rel_owns`, `parse` to `landed`, `owns_forms`, `clash_of`); words.py (constants to `add_help`, `parse_record` to `main`); worklist.py (`read_store`, `find`, `option_help` to `main`); test_token_tools.py::test_dispatch_new; forge/siblings.md; 20261225-forge-fixes-lead-decisions.md.

Control runs: node 1 test_journal_dispatch.py `75 passed in 9.33s`; test_token_tools.py `-k "return_next_line or owns"` `11 passed, 242 deselected in 3.79s`; node 2 test_words.py `116 passed in 1.76s`. test_worklist.py and test_dispatch_paths.py were not re-run whole; the builder's `564 passed` stands for them.

CI: neither branch is on origin (`git ls-remote origin 'refs/heads/w/t-1108*'` printed nothing; the same command prints `main`), so there is no pull-request run and no ratchet result to read. That run is still owed before the merge.

Base: `base b5327136 is origin/main: no` -- the remote's main is ad75c787 at the time of this review; the merge with it is not judged here.
