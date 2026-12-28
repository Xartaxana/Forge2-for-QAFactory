phase 1 fixes: fit_with_fixes -- all seven do what their findings ask and no more; one small test fix (finding 1), it does not block the merge.

- fix 1 (`test_band.py`): fit -- the assert stands as asked.
- fix 2 (`words.py::id_cause`, `worklist.py::done_fields`): fit_with_fixes -- the code is right on every edge; its row guards one direction only (finding 1).
- fix 3 (`start_project.py`, trunk): fit -- run on `add-forge` with trunk `master`: `master` became `main`, the feature branch stayed.
- fix 4 (`journal.py::door`, worktree refusal): fit -- main checkout `My Proj`: the printed command started in POSIX bash and in PowerShell; with no main checkout the quoted `<main checkout>` stands.
- fix 5 (`critic.md`, Q6): fit.
- fix 6 (`critic.md`, no remote): fit -- in a clone with no remote, `ci.py --local` printed `base: none`, with `--base-fallback main` it printed `base: b80528ca8... (merge-base with main)`.
- fix 7 (session-handoff page): fit -- agrees with `session_start.py::neighbours`.
- tests (Q5): fit_with_fixes -- finding 1.
- class completeness: axis 1 walked over all callers of `id_cause`, `door`, `both_text`; no neighbour left to fix.
- DUPLICATION (Q6): none found: grepped `both_text|id_cause|door(` over all .py files. CODE QUALITY (Q7): none found in the changed functions.
- one road (Q12): fit -- no project or language enters a shared mechanism.

failure_class: none, no blocker.

## Finding

1. `forge/tests/test_words.py:688-690`. Does not block; fix in this round.
   - No row closes a question with an id held twice in equal copies. If `got is None and` is lost from the new branch, a right answer is refused during a cut promote. By reading, not by a probe: the tests' two direct calls of `done_fields` use different copies and a broken file.
   - The branch carries 79 added test lines against 78 code lines (`git diff --numstat origin/main...e5db779c6`, .py files and pre-push); TESTING item 5 allows no more than the code.

   Both are cured by dropping line 688 and `import types`, and writing under the `with`:
   ```python
        worklist.done_fields({"kind": "question"}, worklist.argparse.Namespace(answer="W-1"), "s", "t", two(tmp_path / "d", [A], [A2]))
    assert worklist.done_fields(q := {"kind": "question"}, worklist.argparse.Namespace(answer="W-1"), "s", "t", root) is None and q["answer"] == "W-1"
   ```
   Line 688's two checks of `resolve_id` are then held through the door. Count: 78 against 78.

## Edges

- `done_fields`, 18 inputs run on b80528ca8 and e5db779c6. Only different copies changed: refused before and now, the text now names both files and the way out. Unchanged: equal copies, held once and a single decision accepted; absent, no answer and free text refused with the old door; a broken or missing registry refused with the repair door.
- `words.py resolve <id>`, the way out, prints a fitting door for different and for equal copies.
- Readers of the cause: `resolve_refusal`, `owner_ids_value`, `done_fields`, `ratchets.py::resolve`, `pre-push::clearance_refusal`. None compares it whole; code tests only prefixes, which stand. The second door misleads in none.

## Trail

- probe 1: worklist.py, new branch off -> `test_a_cut_promote_is_red_and_the_same_command_finishes_it` -> killed, wrong message.
- probe 2: worklist.py, `got is None and` dropped -> outcome invalid: I gave a whole file, not a row. The cap of three is used, so not repeated.
- probe 3: journal.py, quotes dropped -> `test_door_names_main_checkout_and_falls_back` -> killed, AssertionError.
- Probes ran by `mutate_once.py` in my scratch clone at e5db779c6, status empty before and after. Control before them: `test_words.py` `183 passed in 12.87s`.
- replacement texts: 1 re-read in place and run in the clone: `183 passed in 11.04s`; not re-read: none. It was not run against a mutant.
- CI, pull request 361, head 6438cb05f: `suite`, `quick-a`, `quick-b`, `quick-c` pass; `go-race` still pending.
- Scratch: `scratchpad/t-11376ZSB-1`, mine.
