# Build review t-11001AQF: store revert check (L-642HJZ), node N1 at 9827b28c

build as a whole: fit_with_fixes -- the rule works on the recorded scenario and on all real history; four small fixes belong in this round, none blocks the merge

E1: fit -- compared by field, a missing field reads as null; the plain return reds `open` only
E2: fit -- one row per field, title, values and door as the spec's text; the cut at 120 characters works
E3: fit -- R is the newest commit in topo order; early line red, later line green, `kept: W-10` does not clear W-1
E4: fit_with_fixes -- all four guards give exit 2 and name the point; a store with conflict markers should not reach them (F1)
E5: fit -- absent at the merge base or at head: green, no crash; equal bytes: not parsed, no history call
E6: fit -- the note is reworded for the registry only; other driver paths keep theirs (test_landing.py green)
E7: fit -- both new `git log` calls carry the flag, and the old one kept it
dev: fit_with_fixes -- `--root` is right and needed; the merge-base text is right; exit 2 for conflict markers is wrong (F1)
unproven: fit_with_fixes -- one row is owed, the conflict-marker store (F1); none of the five listed items owes one
row: fit_with_fixes -- true to the code, but the cost leaves out three calls and the skip leaves out the repair road (F4)
safety: fit -- 0 red and 0 cannot judge in 4382 real pairs; no green revert found outside the spec's stated errors

tests: fit_with_fixes -- 2 of 3 mutants killed, the third is equivalent; one row to add (F1)
one road: fit -- forge store only; no language, project or case branch
factory node: n/a -- a forge tool, not a factory node
VARIETY: fit -- unknown values are named in exit 2; the broken merge base names its way out
otherwise: fit_with_fixes -- tried: a conflicted store (F1), a squash landing (F3), a store absent at one point, a stacked branch, sixteen local git settings
DUPLICATION AND CONSISTENCY: fit_with_fixes -- `stored` is a second reader of a store at a git ref (F2)
CODE QUALITY: none found -- longest new function 27 lines, complexity 15 of 20, no dead branch
class completeness: walked: merge with the real driver, `-s ours`, hand mix, plain commit, squash, side branch, stacked branch, absent, broken and conflicted store, shallow clone, local git config. Not run: criss-cross, octopus, rebase

## Findings

**F1. Conflict markers in the registry now give exit 2 and hide the marker report. Fix in this round; does not block the merge.**
`forge/tools/landing.py:265` (`judge`).
Input: a branch commits `forge/owner-words.yaml` with git's conflict markers, and also a `doc.md` with one.

| code | result |
|---|---|
| before 9827b28c | exit 1, names `doc.md:1`, `owner-words.yaml:2`, `owner-words.yaml:6` and the door |
| 9827b28c | exit 2, `cannot judge: forge/owner-words.yaml at head:2: broken syntax`; `doc.md` is not named |

The landing is refused either way, so nothing unsafe passes. But the docstring says markers are exit 1, and the header says the exit codes keep their meaning. The marker judgment can judge this file, and its answer is lost.
Fix: replace the `return` of `judge` with

```python
    marked = markers(root, mb, head)
    back = [] if words.REG in dict(marked) else reverted(root, mb, head)  # a marked store cannot parse: red by its lines, not exit 2
    return [(p, merges.get(p)) for p in lost], marked, kept(root, mb, head), back
```

This cannot open a green: the skip happens only when a marker row is already red. A store broken without markers stays exit 2.
Test row, in `test_landing_store.py`: the world gets `commit(on=("marked", "main"), text="<<<<<<< x\n")`, the table gets `("marked", "main", 1, ["conflict marker line(s)", REG + ":1"])`.

**F2. `stored` repeats an existing reader. Fix in this round; does not block the merge.**
`forge/tools/landing.py:193-201`. `forge/tools/worklist.py:1493` `git_list(root, ref, rel, parse)` calls itself "One blob reader for any store", and `worklist.py` already uses it for this registry. Import `worklist` and write:

```python
def stored(root, rev, point, door=""):
    """{id: record} of the registry at rev; an unreadable one is "cannot judge", never an empty store."""
    records, error = worklist.git_list(root, rev, words.REG, words.parse_bytes)
    if error:
        raise Refuse("%s at %s: %s%s" % (words.REG, point, error, door))
    return words.by_id(records)
```

The two calls pass `mb` and `head` instead of the object ids. `worklist.py` is only imported, as the spec already plans for N2. Test: both params of row 9 cover it.

**F3. The docstring is now wrong about squash landings. Fix in this round; does not block the merge.**
`forge/tools/landing.py:23-24` says "a squash landing is green (the PR run is the gate)". Run: a squash of a reverted record onto main is red without the `kept:` line and green with it, as the spec's Edges table says.
Text: "a squash landing is green for lost paths and kept sides (the PR run is the gate), and a reverted field in it is red unless its message has the line `kept: <record id>`."
No test row: it is text, and the code path is the one rows 3 and 6 use.

**F4. The mechanisms row is incomplete. Fix when the row is written; does not block the merge.**
`forge/mechanisms.json`, row `forge/tools/landing.py`. Protects, origin and detector are right as handed back. Two fields need these texts:
- cost: "two `ls-tree` for the registry; when its bytes changed, a read of both versions; when a record field changed, one `rev-parse` and one history `git log -p` (0.80 s, 3.6 MB, measured 25.12.2026), plus one `git log` per field that went back"
- skip: "a deliberate return of a record's value only by a `kept: <record id>` commit; a registry broken at the merge base is exit 2, and its repair lands by the Lead over it"

No test row: it is a description.

I ran F1, F2 and F3 together in a scratch clone: 38 passed, the F1 input gives exit 1 with all three lines, both broken-store cases still give exit 2, `judge` has complexity 8. Volume becomes +86 -13 code against +84 test lines, inside the rule. I read each replacement text against the question it answers; F4's texts were checked by reading only.

## The two deviations and the unproven list

- `--root`: with `log.showRoot=false` git shows 1 version of W-1 without the flag and 2 with it. Without it a revert to the first value could pass green on such a machine.
- "if this branch is the repair": right, because any branch that changes the store meets this exit 2, not only the repair.

| not held by a test | what I saw | row owed |
|---|---|---|
| cut at 120 characters | works; two values that differ only later print alike, but the row still names the field | no, display only |
| the flag on the two log calls | with `log.showSignature=true` the result is right; commits were unsigned | no |
| absent store | green at either point | no, the registry always stands in main |
| revert through a side branch | red | no, same path as row 3 |
| squash push | red, or green with the line | no, same path as rows 3 and 6 |
| the real driver | red, see below | no, the driver has its own tests |

## Safety

Built code replayed over real history, all green:

| pairs | count | history calls |
|---|---|---|
| landing PR head against main's tip | 163 | 1 |
| main's previous tip against the merge | 161 | 1 |
| every merge against each parent | 1813 | 3 |
| every commit that touched the registry against its parents | 2245 | 10 |

What can still turn a legal history red, all with the `kept:` door:
- a deliberate return, and a main rewrite of the record's line after the declaration (both in the spec; the second was run: red);
- a declaration on a stacked branch: the return and its line were made on top of M's own branch, then M landed by a merge commit. After taking main, R is that merge commit, so the line must be written again (run: green, then red). The spec does not name this case. Add it to its "Errs red" line.

What can still give exit 2: an in-place change in a shallow clone (in the spec), and a future change of the registry's schema name, because the old version then no longer parses. The second is from reading `words.parse_bytes`, not run; it has not happened yet.

## The scenario of L-642HJZ, with the real driver

Branch cut before M adds W-3; main changes W-1. `git merge main` with `worklist.py merge` configured: exit 1, status `UU`. After `git add` and commit, landing.py exits 1 with both rows, `executed_in` and `open`, and the door. An empty commit with `kept: W-1` makes it green.

## Probes

Run with `mutate_once.py --root /home/user/wt/t-11001AQF`; the control was green each time.

| mutant | outcome | row that failed |
|---|---|---|
| the declaration never clears (`if True:`) | killed | door |
| R is the oldest version, not the newest | killed | early |
| `--full-history` removed | survived | none |

The survivor is equivalent on git 2.43.0: `--diff-merges=first-parent` already keeps the side branches. The history call returns 2773 record lines with or without the flag. Keep the flag, no row is owed.

## Seam and class notes

- The three older judgments are untouched, and `test_landing.py` is green. `judge` is unpacked only in `main`; a search for importers in `*.py` found no other.
- `declared_in` was taken out of `uncleared` and is shared by both doors: good reuse.
- The ratchets have not run on CI: the branch has no pull request and is not pushed. It needs a draft pull request before acceptance.
- The builder's `similar:` and `friction:` lines were not in my input, so I did not check them.

## Trail

Read: landing.py, test_landing_store.py, the spec, the header, the plan review and n1.diff whole; in part words.py, worklist.py (`driver`, `git_list`), test_landing.py, the mechanisms row.
Control: `pytest test_landing.py test_landing_store.py` -> `37 passed in 5.65s`; `landing.py --base origin/main --head HEAD` -> green, rc 0; `ci.py --local --head HEAD` -> rc 0. History call: 0.67 s, 3,613,709 bytes.
After the probes the tree is clean at 9827b28c, and landing.py has the same sha256 as in the commit.
Scripts: replay2.py, build.py, sc.py, sc2.py and the clone `fixtree` with F1-F3 applied, in `/tmp/claude-0/s/045743435767/scratchpad/t-11001AQF-c1`.
