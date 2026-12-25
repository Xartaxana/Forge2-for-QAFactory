# Re-review t-11001AQF: fix round of node N1, 9827b28c..ae1d42cc (L-642HJZ)

fix round as a whole: fit_with_fixes -- F1-F4 are applied as prescribed; two text replacements remain (`text` (a), `cost`), neither blocks the merge

F1: fit -- fixed word for word (code block, world commit and table row all found in the files); no logic beyond it
F2: fit -- fixed word for word; the callers pass `mb` and `head`, `worklist` is imported as prescribed; no logic beyond it
F3: fit -- fixed word for word, only re-wrapped; text only
F4: fit -- the row in the file equals n1-row.json byte for byte and holds both prescribed texts; the prescribed cost text was itself inexact, see `cost`
text: fit_with_fixes -- (a) replace two docstring lines, text below; (b) stays, reason below
cost: fit_with_fixes -- the builder is right: my first text undercounts; corrected clause below
safety: fit -- F1 opens no green; F2 turned nothing red or exit 2 in 2111 real pairs

tests: fit -- the F1 mutant is killed by the row `marked`, for the right reason (exit 2 instead of 1); no row is owed for the texts
one road: fit -- forge store only, no language, project or case branch
VARIETY: fit -- a conflicted store is now named by its lines; other unreadable stores are still named in exit 2
otherwise: fit -- tried: markers at head, broken without markers, broken base with a clean head, broken base with markers at head
DUPLICATION AND CONSISTENCY: fit_with_fixes -- the second reader is gone; the docstring contradicts the code in one case (`text` (a))
CODE QUALITY: none found -- read the whole fix diff; no dead branch, no unread result
class completeness: walked the four store states above and the carriers of the "unparsable is exit 2" sentence: docstring, mechanisms row, spec

## Findings

**1. `text` (a). Fix before merge, does not block.** File `forge/tools/landing.py`, lines 19-20 (docstring).

Old:

```
value; a commit of M..head descending from R with the line `kept: <record id>` clears the record. A shallow repository, a store
unparsable at M or head, or M's record not found in the history is "cannot judge"; a store unchanged since M is not read.
```

New:

```
value; a commit of M..head descending from R with the line `kept: <record id>` clears the record. A shallow repository, a store
unparsable at M or head, or M's record not found in the history is "cannot judge"; a store unchanged since M is not judged here,
nor is one that holds a conflict marker at head: it is red by its marker lines, exit 1.
```

Applied in a scratch clone: 38 passed. The text is also true when the merge base is broken and head has markers: that run gives exit 1.

**2. `cost`. Fix before merge, does not block.** File `forge/mechanisms.json`, row `forge/tools/landing.py`, field `cost`. The old text occurs once.

Old: ``when its bytes changed, a read of both versions; when a record field changed``

New: ``when its bytes changed, one `rev-parse`, one `ls-tree` and one `show` for each of the two versions; when a record field changed``

Measured with `GIT_TRACE` on a commit that changes one record field: two `ls-tree` first, then `rev-parse`, `ls-tree`, `show` per version, then `rev-parse --is-shallow-repository` and one history `git log`. With the replacement the file still parses as JSON.

**3. The spec has the same old sentence. Proposed, does not block.** File `forge/specs/20261225-store-revert-check-spec.md`, the Edges row that starts "store changed and unparsable at `mb` or `head`". This file is outside the fix diff, so the change is the Lead's decision. Insert this row directly after it:

```
| store with a conflict marker at `head` | exit 1 by its marker lines, fields not judged | the marker judgment can name it; exit 2 would hide its lines |
```

### Why `text` (b) stays

The refusal reads `forge/owner-words.yaml at head: forge/owner-words.yaml@HEAD:2: broken syntax`. The two halves come from different places:

- The first half is `stored`'s own. It is the only one that names the point ("head", "the merge base"), and the only one that names the file when `git_list` returns `cannot read ref ...` or git's own message.
- The second half is `git_list`'s. It carries the ref and the line number.

Dropping the first half loses the file on git errors and breaks both `broken` test rows. Cutting the second half means matching `git_list`'s name format inside `landing.py`. The repeat is only longer to read; nothing in it is wrong.

## Safety

F1. `reverted` is skipped only when `marked` contains the registry, and `main` turns any `marked` row into exit 1. So the skip cannot end green.

| scratch input | result |
|---|---|
| markers inside the real registry | exit 1, both lines named |
| broken without markers | exit 2, names head |
| broken merge base, repaired head | exit 2, names the merge base and the way out |
| broken merge base, markers at head | exit 1 |

A field that also went back in a marked store is not named until the markers are resolved; the next run judges it.

F2. Markers and `reverted` replayed over the history of origin/main:

| pairs | count | red | cannot judge | store versions read |
|---|---|---|---|---|
| landing PR head against main's tip | 164 | 0 | 0 | 154 |
| every merge against each parent | 1231 | 0 | 0 | 484 |
| every commit that touched the registry against its parents (`reverted` only) | 716 | 0 | 0 | 988 |

No pair had a marked store, so F1's skip was exercised only by the test row and the scratch inputs. The first review's larger count (4382) came from all refs; this one is origin/main only. The lost-path and kept-side judgments were not replayed: the diff does not touch them.

## Probe

`mutate_once.py --root /home/user/wt/t-11001AQF`, the F1 skip removed (`back = reverted(root, mb, head)`): `outcome: killed`, 1 failed, 13 passed, failing row `marked-main-1`, `assert (2 == 1)`. An earlier call was `invalid`: I gave `--test` a file without a test name.

## Texts re-read

I read the replacements of findings 1, 2 and 3 again before hand-back. 1 was run in the scratch clone; 2 was checked against the trace and parsed as JSON; 3 was checked by reading, against the scratch results.

## Trail

- Read: n1-fix.diff, n1-row.json, the first review, landing.py and test_landing_store.py whole; `git_list` and `git` of worklist.py, `parse_bytes` of words.py; the spec's lines on unreadable stores.
- Control in the worktree: `pytest forge/tests/test_landing.py forge/tests/test_landing_store.py -q -p no:cacheprovider` -> `38 passed in 8.34s`. With finding 1 applied in the clone: `38 passed in 7.96s`.
- After the probe the worktree is clean at ae1d42cc, and landing.py has the commit's sha256 (`cd90e330...`).
- The CI run of the ratchets was not in my input and I did not check it.
- Scripts `replay.py`, `doc.py`, the trace and the clone `cl`: `/tmp/claude-0/s/045743435767/scratchpad/t-11001AQF-c2`.
