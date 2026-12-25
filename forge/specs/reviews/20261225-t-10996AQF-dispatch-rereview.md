# Re-review of t-10996AQF: the fix round F1-F6

Reviewed: `git diff f8cd7c02 30b76226`, on worktree head 4fe25786 (the merge on top changes neither dispatch.py nor its test files).

verdict: fit_with_fixes -- 0 blocking, 1 fix to make before the merge (a test assertion, no code)

## Verdict lines

F1: fit -- fixed as prescribed: all four texts equal the review's by script; the refusals they describe were reproduced; no added logic
F2: fit -- fixed as prescribed: the text equals the review's by script; no added logic
F3: fit -- fixed as prescribed: two calls, main then origin/main, first non-empty answer; no fetch; judge_held untouched; both rows present; probe 2 now killed
F4: fit -- fixed as prescribed: path and .tmp removed, the longer line only when path still exists, exit code kept; both rows present; probe 1 now killed
F5: fit -- fixed as prescribed: a scratch run prints the full path, the root hint and the door, exit 1; the row asserts the path
F6: fit -- fixed as prescribed: the text equals the review's by script; SIGN updated; still builders only
fold: fit_with_fixes -- the F3 and F4 rows and the A2, A3, A6 rows keep their kills; the moved requirement test lost its exact comparison (finding 1)
tests: fit_with_fixes -- 2 of 3 probes killed, the third survived (finding 1); 96 test lines added against 96 in dispatch.py
DUPLICATION AND CONSISTENCY: none found: grepped form_text, REQUIREMENTS, DUTIES, SIGN_CLAUSE over forge/tools and forge/hooks; one definition each
CODE QUALITY: fit -- landed 5, store_header 5, show_header 3, prepared 20, re-read from crap_ratchet
one road: fit -- no language, project or runner name enters the fix diff
otherwise: a missing ref, no repository -> next ref, then the refusal as before; a failed removal -> the longer line; no stored file -> two doors
VARIETY: fit -- nothing newly blocks or defaults silently
class completeness: walked the neighbours of each fix and the readers of form_text (`form`, budget.py) and of the duties line (retro.py names DUTIES in a comment only)
ratchet rows raised: none in the fix diff
CI: `gh run list` shows no run for this branch and origin has no such branch, so no CI run confirms the ratchets; a draft PR starts one

## Findings

**1. forge/tests/test_dispatch_paths.py, test_form_prints_the_section_or_the_reason, first assertion. Does not block; fix before the merge.** Surface: what `form` prints around the block.
- The deleted test compared the whole output: `form == "  - rule one\n" + block`. The folded row only asks `want in` the output.
- Probe 3 made `form_text` print the block twice, before and after the section. The test stayed green. The deleted equality would have failed on it (by reading, not run). Edge B1 asks for one block, after the section.

Replace the assertion line with this one; the line count stays the same:

`    assert dispatch.main(["--root", str(tmp_path), "form"]) == 0 and want in (out := capsys.readouterr().out) and (page != FORM or out == want)`

Read against the same question: it restores the equality for the one page that has a section, and leaves the reason rows as they were. In a scratch clone the six rows pass with it. I did not run the mutant against it, since the three allowed probes were used.

## Seam and class notes

- `form` on the worktree prints 6374 bytes, under the 10,000-character hook limit the first review names.
- With `os.remove` failing, the `.tmp` file stays too. The removal was tried, and `header` never reads it.

## Spot-checks

- Header DoD, pytest part, on 4fe25786: `63 passed, 207 deselected in 6.34s`.
- F1 against scratch runs of `new`: bare scout and critic print `missing:` for non-goals, handoff, edges, DoD, siblings; a builder prints `missing: owns`, `test`, `carry`; an invented `--task` and a newline in `--edges` are refused.
- Not re-run: the whole test files (270 passed), `ci.py --local`, the red-before counts. They are read from the dispatch.

## Trail

Read: the fix diff whole, the first review, the builder's header, form_text and the duties line in dispatch.py.

Probes, all by `python -B forge/tools/mutate_once.py --root /home/user/wt/t-10996AQF --target forge/tools/dispatch.py`; the DoD run above is the green control; `git status --porcelain` empty before and after:
1. `os.remove(stale)` -> `pass`, test_dispatch_line.py::test_header_store_edges -> `outcome: killed` (row `replace`, an assertion)
2. `"refs/heads/main"` -> `"HEAD"` in landed, test_dispatch_paths.py::test_held_refusal_names_the_commit_of_main -> `outcome: killed` (row `t-2 off main`, an assertion)
3. the block printed before the section as well, test_dispatch_paths.py::test_form_prints_the_section_or_the_reason -> `outcome: survived`

Scratch: /tmp/claude-0/s/045743435767/scratchpad/t-10996AQF-c5 (`root` for the `new` runs, `clone` for the replacement line) and /tmp/claude-0/s/045743435767/scratchpad/c5_words.py (the text comparison).
