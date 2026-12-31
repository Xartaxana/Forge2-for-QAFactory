# Fix review: the stops of the story (t-11805CWD)

Diff `e74e49847..841500fd`, against `20261231-stop-digest-code-review.md`.

stop-digest fix: fit_with_fixes -- all six are done and the code holds on every edge; two small new points, none blocks

## The six
- N1: fixed -- `stop.go:165-168`; `Write` goes through a temporary name.
- N2: fixed -- "in a digest of a few lines" (`assignments.yaml:468`).
- N3: fixed -- "go on with what is printed after this question, without waiting".
- N4: fixed as the first review worded it; that wording is N6.
- N5: fixed -- `q := stops[0]` is now killed.
- F4: fixed -- "in their language" in all four rows, "in your language" in `story.md:51`.

## Findings
**N6. Fix before merge, does not block. The docs sentence became too narrow.** `factory/docs/story.md:58`, "a row of it". The second stop's list leaves out a requirement agreed at the first stop, yet the code shows it when it changes there (`stands` and `stopShown` go by every live row). "A row you saw" covered it. The slip is the first review's.
Fix: "a row of it or of a list you agreed to before gets other words or is ended".

**N7. Fix before merge, does not block. Two test lines over the volume rule** (`forge/TESTING.md` item 5). The branch adds 27 test lines to 25 of code, rewritten lines left out.
Cut in `TestTheStopsListLiesBeside` the look with `1.txt` removed; N5's new lines hold that healing:
- files `{"1.txt", "2.txt"}`, comment "the first look, a repeat"; `1+i/2` becomes `1+i`;
- the `if i == 0 {` branch with its `os.Remove` goes, and `} else if i == 1 {` becomes `if i == 0 {`.

## Edges (run in scratch, Windows)
- Absent: written whole. Whole: left alone.
- Short from an older cut: stays short (40 of 256 bytes). Only `e74e49847` could leave one, and it is on no remote branch. No fix.
- Unreadable: `next` refuses and names the file; readable again, it goes on. `Create` refused the same here. By reading, on Linux `Create` let it pass; now it refuses. Accepted: the person could not read it either.
- Two at once: 300 rounds of two looks and 300 of two direct writes: no error, no short file.
- Held open by the person: shared for reading, `next` passes; held exclusively, it refuses, as `Create` did. Left: two `next` at once and the file opened between their writes gives one "Access is denied"; the next `next` passes.
- Carried or answered: `listBeside` returns first, nothing is written.
- A leftover `.tmp` of a cut write: no reader takes it for a question.

## Verdict lines
- Tests: fit_with_fixes -- N7. A mutant that always rewrites the file survives; it matters only on Windows with the file held open. Test not written: over budget.
- Duplication and consistency: none found: `questions/` over `tools/**/*.go`; the store's own `Write` is used.
- Code quality: none found: the function kept its size.
- One road, harness, otherwise, variety: fit -- the fix adds no name, choice or default.
- Hygiene: fit -- no CR in the diff.

class completeness: surface = the file's write and the four rows' wording; walked absent, whole, short, unreadable, held, raced, leftover; four rows, `story.md`.
replacement texts: N6, N7 re-read; N7 run in scratch: `ok`, and with the healing call emptied `TestAChangeIsShownByItsWords` fails; not re-read: none

## Trail
- Control, clean clone of `841500fd`, four stop tests: `ok factory/tools/free 3.937s`.
- `mutate_once.py --root` on that clone, tree clean after each: `q := stops[0]`: `outcome: killed`; the look before the write dropped: `outcome: survived`.
- Scratch: `C:/Users/i_mas/AppData/Local/Temp/claude/s/836300341564/scratchpad/t-11805CWD-1` (`repo` for probes, `exp` for edges). The builder's tree: status empty.
- Read: the fix diff, the code review it answers, the spec, `stop.go`, `local/store.go:343-527`, `ask.go:63-85, 396-415, 735-765`, `next.go:95-150`, stops in `free-stages.yaml`, `story.md:49-58`, ROLES `## critic`.
- Not done: no CI run to read, the branch is on no remote; the ratchets are the Lead's word in the dispatch.
