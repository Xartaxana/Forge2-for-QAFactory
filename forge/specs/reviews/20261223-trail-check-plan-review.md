verdict: blocker

failure_class: spec. One finding blocks (F1: CI goes red on the spec as written); the rest are wording fixes of the same round. The design itself holds.

- 1 functions, patterns, roads: fit -- all exist and behave as said; no import cycle; the premise counts reproduce
- 2 conflicts and silent edges: fit_with_fixes -- F2, F3, F4, F5, F6
- 3 can an invented name be backed: fit_with_fixes -- four roads are open, two of them closed by F7; none was used in 299 real trails
- 4 readers of the printed output: fit -- none breaks
- 5 simpler way: fit_with_fixes -- F8; the module itself is about as small as the task allows
- VARIETY: fit -- an unknown gives `trail_unchecked`, nothing is stopped
- one road: fit -- no language, project or case branch; the extension list is one table
- class completeness: sibling axes walked: matching rule, source of the text, source of the backing, output form, call order, size gates, rule and calibration twins (K4 beside K11, F9)
- probe: none -- a plan gate, no new behaviour in the tree

## Findings

**F1. blocks. `What to build` item 4: the COORDINATOR.md edit breaks the size ratchet.** `forge/budgets.json::rules_coordinator` has ceiling 63187 for COORDINATOR.md + BOOT.md; they hold 63186 bytes today (origin/main has the same ceiling and the same COORDINATOR.md size). The item adds 160 bytes to the scout line and 64 to the verdict line. A builder then either raises the ceiling unasked or cuts another rule.
Change: replace item 4 by: "In the scout-digest line, `checks one trail line against the worker's transcript (a fabricated trail)` becomes `acts on the `trail` lines of `journal.py --event return`, run first`. In the verdict line, `(tool: none yet)` becomes `(tool: trail.py)`. No ceiling is raised: `python -B forge/tools/size_ratchet.py` stays green. What to do stands in the output lines (item 2)." The first replacement is shorter than the old words, the second is the same length.
And in item 2 the lines end with the act: `trail_unbacked ... of its transcript; look each up before the report is used`, `trail_unchecked ...: <why>; check one trail line by hand`.

**F2. fix before merge. Item 1, Names: the matching rule is not stated.** "Met" can be built as a substring (the probe does) or as a whole name. With a substring an invented `check.py` is backed by `size_check.py`. Measured on 299 trails, planted names caught, substring against whole name: `check.py` 240 / 285, `test.go` 211 / 293. The cost on real trails is two extra flags, both elision debris (`.3.md`, `-285.txt`).
Change: add to Blob: "It is built from the raw string values of the inputs and results, not from `json.dumps` (there `\n` puts a letter `n` before a name)." Add to Names: "A name is met when it stands in the blob with no letter, digit or `_` directly before or after it; a name that begins with `.` or `-` is skipped."

**F3. fix before merge. Item 1, Text judged: the last fallback accuses falsely.** When the `report:` file is gone and the transcript has no `Write` of it, the spec judges the final message, a four-line pointer, and prints `no Trail section`; item 4 tells the Lead that such a verdict is returned. Two real cases: t-10820PUV and t-10825PUV (their only calls naming the report by its base name are one Bash call each and the hand-back).
Change: "With a `report:` line and neither the file nor a `Write` of it: `trail_unchecked`, why `report file not readable`." The final message is judged only when it has no `report:` line. Add that why to item 2's closed list. Also: "a relative report path is read against `root`" (0 of 258 today, but `open` would use the caller's folder).

**F4. fix before merge. Item 2: `never the word "error"` contradicts `not judged: <repr of the exception>`.** `ValueError(...)` and `UnicodeDecodeError(...)` hold it, and so may a judged file name (`errors.go`). ASCII fails the same way: `\w` admits Cyrillic names, and a repr prints them. I found no reader of the word in the hooks or in `trim.py`.
Change: "ASCII (names and the exception go through `ascii()`)"; drop the ban on the word.

**F5. fix before merge. Item 3: the wrapper's line has no role to print.** Item 2 requires `<task> <role>`; a wrapper that catches an import failure knows no role, and one unreadable transcript would swallow the good lines of the task's other dispatches.
Change: "`lines` guards each dispatch by itself and prints its role; the wrapper in `journal.py` guards the import and the window and prints `-` for the role." K11 names which of the two it raises in.

**F6. fix before merge. Tests, live witness: it gives no lines as written.** All fifteen dispatches t-10873VHO..t-10887VHO are accepted already, so "after its last `accept`" leaves an empty window and `lines` returns `[]`.
Change: "over `entries` with the `accept` lines of these tasks removed". Also say that the built module's totals differ from the probe's by design: it gives one line per handle (44 repeated critic dispatch lines collapse) and it selects roles by `journal.ROLE_NOTE`. My prototype of the spec gives 7 flagged names in 5 trails, against the probe's 8 in 6.

**F7. fix before merge. Item 1, Blob: the worker's own text can back a name through a draft.** Injected into a copy of a real transcript, an invented name was backed by: a `Write` of a draft under another name then `cp` to the report; the same through a Bash heredoc; a Grep over the reviews folder that prints the report's text; a failed `Read` of the name itself. It was not backed by: a Write, Edit, heredoc or read-back that names the report; the hand-back; a user or dispatch text.
Change: add to Left out: "of a `Write`, `Edit` or `NotebookEdit` call only its `file_path` counts, its text and its result do not." Cost on 299 real trails: 0 extra flags. Add an edge: "Still open, accepted: a draft typed in a shell command and copied, a search that prints the report's text, a failed read of the name; the check misses, it does not accuse." Extend K3 with the draft `Write`.
Not open in practice: in 299 trails no name was backed only by a copy of the trail's text. 160 workers saw a dispatch-shaped text in some result; one name (`carry-check.txt`, t-2123) rests on it alone.

**F8. fix before merge. Item 3: the `return` side can cost no extra load.** `write` states that no event but `accept` reads the journal before the lock (re-review t-10501LOQ N2), and its `return` branch already loads the journal after the write, for the `next:` line.
Change: "On `return` the lines are printed after the journal line, from the journal that branch already loads; on `accept` before the lock, beside the owns line." The exit code and the line stay unaffected, and nothing on a `return` depends on the order.

**F9. fix before merge. Item 5 and item 4: `return` is rarely written, and K4 is left behind.** Since 16.12, critic and scout tasks have 294 `accept` lines and 68 `return` lines. An accept prints the warning in the same call that closes the task, and an accepted task is never reopened, so there the warning comes too late to act on. F1's words "run first" carry this.
Change to item 5: "K11's second column no longer says `none yet`; it names `trail.py`. K4 (a verdict with no trail) gets `trail_unchecked ... no Trail section` as a catcher too." Add to item 3: "the header text of `journal.py` names the new lines beside the owns check."

**F10. fix before merge. Measured premise: say what the flags were.** I read the source of 5 of the 7 names. Three (`blind.py`, `row.json`, `stream.jsonl`) stand in a sentence saying they were NOT opened; `test_refs.py` stands as "taken from the dispatch, not checked"; `d-re-runner-2.txt` is the dispatch, inline in the message. The other two (`q2-q5.py`, `count2-5.py`) look like shortened ranges; their transcripts were not read. No fabricated trail was found.
Change: add "none of the flags read so far was a fabrication; a flag is a name to look up, never a finding by itself", and let the mechanism row's `protects` say the same.

## Seam and class notes

- The new lines touch only `write` and add one late import, as `dispatch` and `trim` are imported. No shared parser is reordered.
- `retro.py::transcript_rows` is reused. The pairing of a call with its result exists only for Bash (`bash_results`), so the module's own pairing is no duplicate.

## Spot-checks

- Import cycle: with `journal.py` run as `__main__`, `import retro` then succeeds; `retro` loads a second module object named `journal`, which is harmless (patterns and functions only). The import takes 0.11 s, one journal load 0.13 s.
- `band.transcripts` returns `[]` when the main transcript is absent; that reads `no transcript on this host`, as the spec wants.
- `transcript_rows` yields `(stamp, blocks, message)`; a string `content` gives no blocks, so a plain dispatch text never enters the blob.
- `retro.HANDLE` reads the real notes; 6 critic and 2 scout lines have no handle, so that `why` is a live case.
- Readers of the output: `retro.py::store_refusals` counts lines that start with `refus` or a result that starts `Exit code 2`; `budget.py` matches the command, not the output; tests look for substrings or run tasks with no critic or scout. The only files under forge/ (archive aside) and .claude that name the present accept or return lines are COORDINATOR.md, specs, reviews, `journal.py` and two test files.

## Trail

Read: forge/specs/20261223-trail-check-spec.md (whole), measure/runs/20261223-trail-check/probe.py and result.txt (whole); in part: forge/tools/journal.py (load, scan, witness, beyond, owns_line, judge, write, main), forge/tools/retro.py (header, transcript_rows, bash_results, store_refusals, handle_roles, HANDLE), forge/tools/band.py (find, transcripts), forge/budgets.json, forge/mechanisms.json, forge/tests/test_journal_dispatch.py, forge/tests/test_token_tools.py; by grep: forge/COORDINATOR.md, forge/calibration.md, forge/TESTING.md, forge/hooks/budget.py, .claude/agents/scout.md, .claude/agents/critic.md.

Ran:
- `python -B measure/runs/20261223-trail-check/probe.py`: equal to result.txt except `critic dispatches` 951 (was 950) and `critic no trail` 15 (was 14); the new line is this dispatch, t-10890VHO. A last run after writing this file: 262 critic trails, 2296 names, 305 planted names caught; flags unchanged. Both differences are live dispatches: this one, and t-10889IMT, whose report arrived meanwhile.
- `python -B forge/tools/size_ratchet.py`; `cat forge/COORDINATOR.md forge/BOOT.md | wc -c` = 63186.
- Scratch scripts in the session scratchpad, folder t-10890VHO-1 (nothing in the checkout edited but this file): proto.py (the spec as a prototype over every local transcript), roads.py (copies of the trail and dispatch texts in the blob), v.py (matching rules, own-text rule, planted names, return and accept counts), syn.py (roads injected into a copy of transcript a93cb0474f689942e), cyc.py (the import cycle).

Not done: no module was built, no test run; the raise procedure of the size ratchet was not walked, since F1 needs no raise.
